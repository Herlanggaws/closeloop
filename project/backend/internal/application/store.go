package application

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/closeloop/api/internal/infrastructure/auth"
	sentryclient "github.com/closeloop/api/internal/infrastructure/sentry"
	"github.com/google/uuid"
)

var (
	ErrNotFound     = errors.New("not found")
	ErrUnauthorized = errors.New("unauthorized")
	ErrForbidden    = errors.New("forbidden")
	ErrConflict     = errors.New("conflict")
	ErrPlanRequired = errors.New("plan required")
	ErrSeatLimit    = errors.New("seat limit reached")
	ErrInvalidInput = errors.New("invalid input")
	ErrGone         = errors.New("gone")
)

type Store struct {
	DB *sql.DB
	// GitHubIssueCloser closes the linked GitHub issue when a ticket becomes fixed; nil turns it off.
	GitHubIssueCloser GitHubIssueCloser
	// BackgroundRunner runs best-effort side effects off the request path; nil means a plain goroutine.
	BackgroundRunner func(task func())
}

// sqlExec is satisfied by *sql.DB and *sql.Tx for shared write helpers.
type sqlExec interface {
	QueryRowContext(context.Context, string, ...any) *sql.Row
	ExecContext(context.Context, string, ...any) (sql.Result, error)
}

// createOwnedFreeOrg inserts a Free workspace and owner membership (same as signup).
func createOwnedFreeOrg(ctx context.Context, q sqlExec, userID, name string) (Org, error) {
	if strings.TrimSpace(name) == "" {
		name = "User"
	}
	var org Org
	err := q.QueryRowContext(ctx, `
		INSERT INTO organizations(name, plan) VALUES ($1,'free')
		RETURNING id, name, plan`, name+"'s org").
		Scan(&org.ID, &org.Name, &org.Plan)
	if err != nil {
		return Org{}, err
	}
	if _, err := q.ExecContext(ctx, `
		INSERT INTO memberships(org_id, user_id, role) VALUES ($1,$2,'owner')`, org.ID, userID); err != nil {
		return Org{}, err
	}
	return org, nil
}

type User struct {
	ID           string         `json:"id"`
	Email        string         `json:"email"`
	PasswordHash sql.NullString `json:"-"`
	Name         string         `json:"name"`
	AvatarURL    string         `json:"avatar_url"`
}

type Org struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Plan string `json:"plan"`
}

type Project struct {
	ID                 string   `json:"id"`
	OrgID              string   `json:"org_id"`
	Name               string   `json:"name"`
	Platforms          []string `json:"platforms"`
	NotifyEnabled      bool     `json:"notify_enabled"`
	BannerEnabled      bool     `json:"banner_enabled"`
	MaskTextInputs     bool     `json:"mask_text_inputs"`
	VoterNotifyEnabled bool     `json:"voter_notify_enabled"`
	SensitiveSelectors []string `json:"sensitive_selectors"`
	BoardSlug          string   `json:"board_slug"`
	// Frozen is set on projects beyond the plan's project limit (after a downgrade):
	// they keep their data but take no new reports until the org upgrades.
	Frozen bool `json:"frozen"`
}

type Ticket struct {
	ID          string         `json:"id"`
	ProjectID   string         `json:"project_id"`
	Type        string         `json:"type"`
	Status      string         `json:"status"`
	Title       string         `json:"title"`
	ReportCount int            `json:"report_count"`
	VoteCount   int            `json:"vote_count"`
	IsPublic    bool           `json:"is_public"`
	FixedAt     sql.NullTime   `json:"-"`
	FixedNote   sql.NullString `json:"-"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	// Multi-repo (D-15): the repo a ticket routes to; empty when it has none.
	RepoID       sql.NullString `json:"-"`
	RepoPath     string         `json:"-"`
	RepoFullName string         `json:"-"`
}

func (t Ticket) MarshalJSON() ([]byte, error) {
	var fixedAt any
	var fixedNote any
	if t.FixedAt.Valid {
		fixedAt = t.FixedAt.Time
	}
	if t.FixedNote.Valid {
		fixedNote = t.FixedNote.String
	}
	return json.Marshal(map[string]any{
		"id":           t.ID,
		"project_id":   t.ProjectID,
		"type":         t.Type,
		"status":       t.Status,
		"title":        t.Title,
		"report_count": t.ReportCount,
		"vote_count":   t.VoteCount,
		"is_public":    t.IsPublic,
		"fixed_at":     fixedAt,
		"fixed_note":   fixedNote,
		"created_at":   t.CreatedAt,
		"updated_at":   t.UpdatedAt,
		"repo_id":      nullableString(t.RepoID),
		"repo":         t.RepoFullName,
		"repo_path":    t.RepoPath,
	})
}

func nullableString(v sql.NullString) any {
	if v.Valid {
		return v.String
	}
	return nil
}

type Report struct {
	ID             string          `json:"id"`
	TicketID       string          `json:"ticket_id"`
	ReporterID     *string         `json:"reporter_id"`
	ReporterEmail  *string         `json:"reporter_email,omitempty"`
	ExternalUserID *string         `json:"external_user_id,omitempty"`
	Message        string          `json:"message"`
	Platform       string          `json:"platform"`
	Context        json.RawMessage `json:"context"`
	AppVersion     *string         `json:"app_version"`
	CreatedAt      time.Time       `json:"created_at"`
}

type TicketEvent struct {
	ID        string          `json:"id"`
	TicketID  string          `json:"ticket_id"`
	Actor     string          `json:"actor"`
	Kind      string          `json:"kind"`
	Payload   json.RawMessage `json:"payload"`
	CreatedAt time.Time       `json:"created_at"`
}

func (s *Store) Register(ctx context.Context, email, password, name string) (User, Org, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	if email == "" || password == "" {
		return User{}, Org{}, ErrInvalidInput
	}
	hash, err := auth.HashPassword(password)
	if err != nil {
		return User{}, Org{}, err
	}
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return User{}, Org{}, err
	}
	defer tx.Rollback()

	var user User
	err = tx.QueryRowContext(ctx, `
		INSERT INTO users(email, password_hash, name, avatar_url) VALUES ($1,$2,$3,'')
		RETURNING id, email, password_hash, name, avatar_url`, email, hash, name).
		Scan(&user.ID, &user.Email, &user.PasswordHash, &user.Name, &user.AvatarURL)
	if err != nil {
		if strings.Contains(err.Error(), "unique") {
			return User{}, Org{}, ErrConflict
		}
		return User{}, Org{}, err
	}
	org, err := createOwnedFreeOrg(ctx, tx, user.ID, name)
	if err != nil {
		return User{}, Org{}, err
	}
	if err := tx.Commit(); err != nil {
		return User{}, Org{}, err
	}
	return user, org, nil
}

func (s *Store) UpsertGoogleUser(ctx context.Context, email, name, googleSub, avatarURL string) (User, Org, bool, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	googleSub = strings.TrimSpace(googleSub)
	avatarURL = strings.TrimSpace(avatarURL)
	if email == "" || googleSub == "" {
		return User{}, Org{}, false, ErrInvalidInput
	}
	if name == "" {
		name = strings.Split(email, "@")[0]
	}

	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return User{}, Org{}, false, err
	}
	defer tx.Rollback()

	var user User
	// 1. Existing user linked by google_sub
	err = tx.QueryRowContext(ctx, `
		SELECT id, email, password_hash, name, avatar_url
		FROM users
		WHERE google_sub = $1`, googleSub).
		Scan(&user.ID, &user.Email, &user.PasswordHash, &user.Name, &user.AvatarURL)
	if err == nil {
		if avatarURL != "" && user.AvatarURL != avatarURL {
			_, _ = tx.ExecContext(ctx, `UPDATE users SET avatar_url = $1 WHERE id = $2`, avatarURL, user.ID)
			user.AvatarURL = avatarURL
		}
		if err := tx.Commit(); err != nil {
			return User{}, Org{}, false, err
		}
		return user, Org{}, false, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return User{}, Org{}, false, err
	}

	// 2. Existing user by email — link google_sub and optionally update avatar
	err = tx.QueryRowContext(ctx, `
		SELECT id, email, password_hash, name, avatar_url
		FROM users
		WHERE email = $1`, email).
		Scan(&user.ID, &user.Email, &user.PasswordHash, &user.Name, &user.AvatarURL)
	if err == nil {
		if avatarURL != "" && user.AvatarURL != avatarURL {
			_, err = tx.ExecContext(ctx, `UPDATE users SET google_sub = $1, avatar_url = $2 WHERE id = $3`, googleSub, avatarURL, user.ID)
			user.AvatarURL = avatarURL
		} else {
			_, err = tx.ExecContext(ctx, `UPDATE users SET google_sub = $1 WHERE id = $2`, googleSub, user.ID)
		}
		if err != nil {
			return User{}, Org{}, false, err
		}
		if err := tx.Commit(); err != nil {
			return User{}, Org{}, false, err
		}
		return user, Org{}, false, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return User{}, Org{}, false, err
	}

	// 3. New user registration
	err = tx.QueryRowContext(ctx, `
		INSERT INTO users(email, google_sub, name, avatar_url) VALUES ($1,$2,$3,$4)
		RETURNING id, email, password_hash, name, avatar_url`, email, googleSub, name, avatarURL).
		Scan(&user.ID, &user.Email, &user.PasswordHash, &user.Name, &user.AvatarURL)
	if err != nil {
		return User{}, Org{}, false, err
	}

	org, err := createOwnedFreeOrg(ctx, tx, user.ID, name)
	if err != nil {
		return User{}, Org{}, false, err
	}

	if err := tx.Commit(); err != nil {
		return User{}, Org{}, false, err
	}
	return user, org, true, nil
}

func (s *Store) Login(ctx context.Context, email, password string) (User, error) {
	var user User
	err := s.DB.QueryRowContext(ctx, `SELECT id, email, password_hash, name, avatar_url FROM users WHERE email=$1`, strings.ToLower(email)).
		Scan(&user.ID, &user.Email, &user.PasswordHash, &user.Name, &user.AvatarURL)
	if errors.Is(err, sql.ErrNoRows) {
		return User{}, ErrUnauthorized
	}
	if err != nil {
		return User{}, err
	}
	if !user.PasswordHash.Valid || !auth.CheckPassword(user.PasswordHash.String, password) {
		return User{}, ErrUnauthorized
	}
	return user, nil
}

func (s *Store) UserByID(ctx context.Context, id string) (User, error) {
	var user User
	err := s.DB.QueryRowContext(ctx, `SELECT id, email, password_hash, name, avatar_url FROM users WHERE id=$1`, id).
		Scan(&user.ID, &user.Email, &user.PasswordHash, &user.Name, &user.AvatarURL)
	if errors.Is(err, sql.ErrNoRows) {
		return User{}, ErrNotFound
	}
	return user, err
}

func (s *Store) SaveRefresh(ctx context.Context, userID, raw string, expires time.Time) error {
	_, err := s.DB.ExecContext(ctx, `
		INSERT INTO refresh_tokens(user_id, token_hash, expires_at) VALUES ($1,$2,$3)`,
		userID, auth.SHA256(raw), expires)
	return err
}

func (s *Store) UserByRefresh(ctx context.Context, raw string) (User, error) {
	var user User
	err := s.DB.QueryRowContext(ctx, `
		SELECT u.id, u.email, u.password_hash, u.name, u.avatar_url
		FROM refresh_tokens rt
		JOIN users u ON u.id = rt.user_id
		WHERE rt.token_hash=$1 AND rt.revoked_at IS NULL AND rt.expires_at > now()`, auth.SHA256(raw)).
		Scan(&user.ID, &user.Email, &user.PasswordHash, &user.Name, &user.AvatarURL)
	if errors.Is(err, sql.ErrNoRows) {
		return User{}, ErrUnauthorized
	}
	return user, err
}

func (s *Store) RevokeRefresh(ctx context.Context, raw string) error {
	if raw == "" {
		return nil
	}
	_, err := s.DB.ExecContext(ctx, `
		UPDATE refresh_tokens SET revoked_at=now()
		WHERE token_hash=$1 AND revoked_at IS NULL`, auth.SHA256(raw))
	return err
}

// UserOrg is one workspace the user belongs to. Plan is the workspace's plan
// (set by its owner's subscription), never the viewing user's own.
type UserOrg struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Plan   string `json:"plan"`
	Role   string `json:"role"`
	Active bool   `json:"active"`
}

// ListUserOrgs returns every workspace the user is a member of, the active one marked.
func (s *Store) ListUserOrgs(ctx context.Context, userID string) ([]UserOrg, error) {
	active, _, err := s.PrimaryOrg(ctx, userID)
	if err != nil {
		return nil, err
	}
	rows, err := s.DB.QueryContext(ctx, `
		SELECT o.id, o.name, o.plan, m.role
		FROM memberships m JOIN organizations o ON o.id=m.org_id
		WHERE m.user_id=$1
		ORDER BY m.role='owner' DESC, o.created_at, o.id`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []UserOrg{}
	for rows.Next() {
		var o UserOrg
		if err := rows.Scan(&o.ID, &o.Name, &o.Plan, &o.Role); err != nil {
			return nil, err
		}
		o.Active = o.ID == active.ID
		out = append(out, o)
	}
	return out, rows.Err()
}

// SetActiveOrg switches the workspace the dashboard shows. The user must be a member.
func (s *Store) SetActiveOrg(ctx context.Context, userID, orgID string) (Org, string, error) {
	if _, err := uuid.Parse(orgID); err != nil {
		return Org{}, "", ErrNotFound
	}
	res, err := s.DB.ExecContext(ctx, `
		UPDATE users SET active_org_id=$2
		WHERE id=$1 AND EXISTS(SELECT 1 FROM memberships WHERE org_id=$2 AND user_id=$1)`, userID, orgID)
	if err != nil {
		return Org{}, "", err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return Org{}, "", ErrNotFound
	}
	return s.PrimaryOrg(ctx, userID)
}

func (s *Store) PrimaryOrg(ctx context.Context, userID string) (Org, string, error) {
	var org Org
	var role string
	err := s.DB.QueryRowContext(ctx, `
		SELECT o.id, o.name, o.plan, m.role
		FROM memberships m
		JOIN organizations o ON o.id=m.org_id
		JOIN users u ON u.id=m.user_id
		WHERE m.user_id=$1
		ORDER BY (m.org_id = u.active_org_id) IS TRUE DESC, m.role='owner' DESC, o.created_at, o.id
		LIMIT 1`, userID).
		Scan(&org.ID, &org.Name, &org.Plan, &role)
	if errors.Is(err, sql.ErrNoRows) {
		return Org{}, "", ErrNotFound
	}
	if err != nil {
		return org, role, err
	}
	role, err = s.effectiveRole(ctx, org.ID, userID, role)
	return org, role, err
}

func (s *Store) CreateProject(ctx context.Context, orgID, name string, platforms []string) (Project, string, error) {
	if name == "" {
		return Project{}, "", ErrInvalidInput
	}
	if len(platforms) == 0 {
		platforms = []string{"web"}
	}
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return Project{}, "", err
	}
	defer tx.Rollback()

	var plan string
	if err := tx.QueryRowContext(ctx, `SELECT plan FROM organizations WHERE id=$1 FOR UPDATE`, orgID).Scan(&plan); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Project{}, "", ErrNotFound
		}
		return Project{}, "", err
	}
	var used int
	if err := tx.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM projects WHERE org_id=$1 AND deleted_at IS NULL`, orgID).Scan(&used); err != nil {
		return Project{}, "", err
	}
	if LimitsForPlan(plan).ProjectLimitReached(used) {
		return Project{}, "", ErrPlanRequired
	}

	slug, err := s.allocateBoardSlug(ctx, tx, name)
	if err != nil {
		return Project{}, "", err
	}
	var p Project
	var plats, sels StringArray
	err = tx.QueryRowContext(ctx, `
		INSERT INTO projects(org_id, name, platforms, board_slug) VALUES ($1,$2,$3,$4)
		RETURNING id, org_id, name, platforms, notify_enabled, banner_enabled, mask_text_inputs, voter_notify_enabled, sensitive_selectors, COALESCE(board_slug,'')`,
		orgID, name, asArray(platforms), slug).
		Scan(&p.ID, &p.OrgID, &p.Name, &plats, &p.NotifyEnabled, &p.BannerEnabled, &p.MaskTextInputs, &p.VoterNotifyEnabled, &sels, &p.BoardSlug)
	if err != nil {
		return Project{}, "", err
	}
	p.Platforms, p.SensitiveSelectors = []string(plats), []string(sels)
	publicKey := "pk_" + uuid.NewString()
	_, err = tx.ExecContext(ctx, `INSERT INTO project_keys(project_id, public_key) VALUES ($1,$2)`, p.ID, publicKey)
	if err != nil {
		return Project{}, "", err
	}
	if err := tx.Commit(); err != nil {
		return Project{}, "", err
	}
	return p, publicKey, nil
}

func (s *Store) ListProjects(ctx context.Context, orgID string) ([]Project, error) {
	rows, err := s.DB.QueryContext(ctx, `
		SELECT id, org_id, name, platforms, notify_enabled, banner_enabled, mask_text_inputs, voter_notify_enabled, sensitive_selectors, COALESCE(board_slug,'')
		FROM projects WHERE org_id=$1 AND deleted_at IS NULL ORDER BY created_at`, orgID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Project
	for rows.Next() {
		var p Project
		var plats, sels StringArray
		if err := rows.Scan(&p.ID, &p.OrgID, &p.Name, &plats, &p.NotifyEnabled, &p.BannerEnabled, &p.MaskTextInputs, &p.VoterNotifyEnabled, &sels, &p.BoardSlug); err != nil {
			return nil, err
		}
		p.Platforms, p.SensitiveSelectors = []string(plats), []string(sels)
		out = append(out, p)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	frozen, err := s.frozenProjectIDs(ctx, orgID)
	if err != nil {
		return nil, err
	}
	for i := range out {
		out[i].Frozen = frozen[out[i].ID]
	}
	return out, nil
}

func (s *Store) ProjectByID(ctx context.Context, projectID string) (Project, error) {
	var p Project
	var plats, sels StringArray
	err := s.DB.QueryRowContext(ctx, `
		SELECT id, org_id, name, platforms, notify_enabled, banner_enabled, mask_text_inputs, voter_notify_enabled, sensitive_selectors, COALESCE(board_slug,'')
		FROM projects WHERE id=$1 AND deleted_at IS NULL`, projectID).
		Scan(&p.ID, &p.OrgID, &p.Name, &plats, &p.NotifyEnabled, &p.BannerEnabled, &p.MaskTextInputs, &p.VoterNotifyEnabled, &sels, &p.BoardSlug)
	if errors.Is(err, sql.ErrNoRows) {
		return Project{}, ErrNotFound
	}
	p.Platforms, p.SensitiveSelectors = []string(plats), []string(sels)
	return p, err
}

func (s *Store) ProjectByPublicKey(ctx context.Context, key string) (Project, error) {
	var p Project
	var plats, sels StringArray
	err := s.DB.QueryRowContext(ctx, `
		SELECT p.id, p.org_id, p.name, p.platforms, p.notify_enabled, p.banner_enabled, p.mask_text_inputs, p.voter_notify_enabled, p.sensitive_selectors, COALESCE(p.board_slug,'')
		FROM project_keys pk JOIN projects p ON p.id=pk.project_id
		WHERE pk.public_key=$1 AND pk.revoked_at IS NULL AND p.deleted_at IS NULL`, key).
		Scan(&p.ID, &p.OrgID, &p.Name, &plats, &p.NotifyEnabled, &p.BannerEnabled, &p.MaskTextInputs, &p.VoterNotifyEnabled, &sels, &p.BoardSlug)
	if errors.Is(err, sql.ErrNoRows) {
		return Project{}, ErrUnauthorized
	}
	p.Platforms, p.SensitiveSelectors = []string(plats), []string(sels)
	return p, err
}

func (s *Store) PublicKeyForProject(ctx context.Context, projectID string) (string, error) {
	var key string
	err := s.DB.QueryRowContext(ctx, `
		SELECT public_key FROM project_keys
		WHERE project_id=$1 AND revoked_at IS NULL ORDER BY created_at DESC LIMIT 1`, projectID).Scan(&key)
	if errors.Is(err, sql.ErrNoRows) {
		return "", ErrNotFound
	}
	return key, err
}

func (s *Store) UpdateProjectSettings(ctx context.Context, projectID string, name *string, platforms *[]string, notify *bool, banner *bool, maskText *bool, voterNotify *bool, selectors *[]string, boardSlug *string) error {
	p, err := s.ProjectByID(ctx, projectID)
	if err != nil {
		return err
	}
	if name != nil {
		p.Name = *name
	}
	if platforms != nil {
		p.Platforms = *platforms
	}
	if notify != nil {
		p.NotifyEnabled = *notify
	}
	if banner != nil {
		p.BannerEnabled = *banner
	}
	if maskText != nil {
		p.MaskTextInputs = *maskText
	}
	if voterNotify != nil {
		p.VoterNotifyEnabled = *voterNotify
	}
	if selectors != nil {
		p.SensitiveSelectors = *selectors
	}
	if boardSlug != nil {
		slug, err := NormalizeBoardSlug(*boardSlug)
		if err != nil {
			return err
		}
		var taken bool
		if err := s.DB.QueryRowContext(ctx, `
			SELECT EXISTS(
				SELECT 1 FROM projects WHERE board_slug=$1 AND id<>$2 AND deleted_at IS NULL
			)`, slug, projectID).Scan(&taken); err != nil {
			return err
		}
		if taken {
			return ErrConflict
		}
		p.BoardSlug = slug
	}
	_, err = s.DB.ExecContext(ctx, `
		UPDATE projects SET name=$2, platforms=$3, notify_enabled=$4, banner_enabled=$5, mask_text_inputs=$6, voter_notify_enabled=$7, sensitive_selectors=$8, board_slug=$9
		WHERE id=$1 AND deleted_at IS NULL`,
		projectID, p.Name, asArray(p.Platforms), p.NotifyEnabled, p.BannerEnabled, p.MaskTextInputs, p.VoterNotifyEnabled, asArray(p.SensitiveSelectors), nullEmpty(p.BoardSlug))
	return err
}

func nullEmpty(s string) any {
	if strings.TrimSpace(s) == "" {
		return nil
	}
	return s
}

func (s *Store) UserIsProjectOwner(ctx context.Context, userID, projectID string) (bool, error) {
	var ok bool
	err := s.DB.QueryRowContext(ctx, `
		SELECT EXISTS(
			SELECT 1 FROM projects p
			JOIN memberships m ON m.org_id=p.org_id
			WHERE p.id=$1 AND p.deleted_at IS NULL AND m.user_id=$2 AND m.role='owner'
		)`, projectID, userID).Scan(&ok)
	return ok, err
}

func (s *Store) SoftDeleteProject(ctx context.Context, projectID string) error {
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	res, err := tx.ExecContext(ctx, `
		UPDATE projects SET deleted_at=now()
		WHERE id=$1 AND deleted_at IS NULL`, projectID)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrNotFound
	}
	if _, err := tx.ExecContext(ctx, `
		UPDATE project_keys SET revoked_at=now()
		WHERE project_id=$1 AND revoked_at IS NULL`, projectID); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `
		DELETE FROM mcp_tokens WHERE project_id=$1`, projectID); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *Store) ListProjectsDueForPurge(ctx context.Context, cutoff time.Time, limit int) ([]string, error) {
	if limit <= 0 {
		limit = 20
	}
	rows, err := s.DB.QueryContext(ctx, `
		SELECT id FROM projects
		WHERE deleted_at IS NOT NULL AND deleted_at <= $1
		ORDER BY deleted_at
		LIMIT $2`, cutoff, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}

func (s *Store) HardDeleteProject(ctx context.Context, projectID string) error {
	res, err := s.DB.ExecContext(ctx, `DELETE FROM projects WHERE id=$1 AND deleted_at IS NOT NULL`, projectID)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

type MCPClientSighting struct {
	Key        string    `json:"key"`
	Name       string    `json:"name"`
	LastSeenAt time.Time `json:"last_seen_at"`
}

type MCPToken struct {
	ID         string
	ProjectID  string
	Prefix     string
	Scopes     []string
	Clients    []MCPClientSighting
	LastUsedAt sql.NullTime
	CreatedAt  time.Time
}

func (t MCPToken) MarshalJSON() ([]byte, error) {
	var lastUsed any
	if t.LastUsedAt.Valid {
		lastUsed = t.LastUsedAt.Time
	}
	clients := t.Clients
	if clients == nil {
		clients = []MCPClientSighting{}
	}
	return json.Marshal(map[string]any{
		"id":           t.ID,
		"project_id":   t.ProjectID,
		"prefix":       t.Prefix,
		"scopes":       t.Scopes,
		"clients":      clients,
		"last_used_at": lastUsed,
		"created_at":   t.CreatedAt,
	})
}

func NormalizeMCPClient(rawName string) (key, label string) {
	n := strings.ToLower(strings.TrimSpace(rawName))
	switch {
	case n == "" || strings.Contains(n, "closeloop"):
		return "", ""
	case strings.Contains(n, "cursor"):
		return "cursor", "Cursor"
	case strings.Contains(n, "claude") || strings.Contains(n, "anthropic"):
		return "claude", "Claude Code"
	default:
		return n, strings.TrimSpace(rawName)
	}
}

func (s *Store) CreateMCPToken(ctx context.Context, projectID string, write bool) (raw string, prefix string, err error) {
	rawToken, err := auth.RandomToken(24)
	if err != nil {
		return "", "", err
	}
	raw = "cl_mcp_" + rawToken
	prefix = raw[:12]
	scopes := []string{"read"}
	if write {
		scopes = append(scopes, "write")
	}
	_, err = s.DB.ExecContext(ctx, `
		INSERT INTO mcp_tokens(project_id, token_hash, prefix, scopes) VALUES ($1,$2,$3,$4)`,
		projectID, auth.SHA256(raw), prefix, asArray(scopes))
	return raw, prefix, err
}

func (s *Store) ListMCPTokens(ctx context.Context, projectID string) ([]MCPToken, error) {
	rows, err := s.DB.QueryContext(ctx, `
		SELECT id, project_id, prefix, scopes, COALESCE(clients, '[]'::jsonb), last_used_at, created_at
		FROM mcp_tokens
		WHERE project_id=$1
		ORDER BY created_at DESC`, projectID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []MCPToken
	for rows.Next() {
		var t MCPToken
		var sc StringArray
		var clientsJSON []byte
		if err := rows.Scan(&t.ID, &t.ProjectID, &t.Prefix, &sc, &clientsJSON, &t.LastUsedAt, &t.CreatedAt); err != nil {
			return nil, err
		}
		t.Scopes = []string(sc)
		t.Clients = decodeMCPClients(clientsJSON)
		out = append(out, t)
	}
	if out == nil {
		out = []MCPToken{}
	}
	return out, rows.Err()
}

func decodeMCPClients(raw []byte) []MCPClientSighting {
	if len(raw) == 0 {
		return []MCPClientSighting{}
	}
	var clients []MCPClientSighting
	if err := json.Unmarshal(raw, &clients); err != nil || clients == nil {
		return []MCPClientSighting{}
	}
	return clients
}

func (s *Store) RecordMCPClient(ctx context.Context, rawToken, clientName string) {
	key, label := NormalizeMCPClient(clientName)
	if key == "" {
		return
	}
	hash := auth.SHA256(rawToken)
	var clientsJSON []byte
	err := s.DB.QueryRowContext(ctx, `
		SELECT COALESCE(clients, '[]'::jsonb) FROM mcp_tokens WHERE token_hash=$1`, hash).
		Scan(&clientsJSON)
	if err != nil {
		return
	}
	clients := decodeMCPClients(clientsJSON)
	now := time.Now().UTC()
	found := false
	for i := range clients {
		if clients[i].Key == key {
			clients[i].Name = label
			clients[i].LastSeenAt = now
			found = true
			break
		}
	}
	if !found {
		clients = append(clients, MCPClientSighting{Key: key, Name: label, LastSeenAt: now})
	}
	encoded, err := json.Marshal(clients)
	if err != nil {
		return
	}
	_, _ = s.DB.ExecContext(ctx, `
		UPDATE mcp_tokens SET clients=$2, last_used_at=now() WHERE token_hash=$1`, hash, encoded)
}

func (s *Store) DeleteMCPToken(ctx context.Context, projectID, tokenID string) error {
	res, err := s.DB.ExecContext(ctx, `
		DELETE FROM mcp_tokens WHERE id=$1 AND project_id=$2`, tokenID, projectID)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *Store) MCPByToken(ctx context.Context, raw string) (projectID string, scopes []string, plan string, err error) {
	var sc StringArray
	err = s.DB.QueryRowContext(ctx, `
		SELECT mt.project_id, mt.scopes, o.plan
		FROM mcp_tokens mt
		JOIN projects p ON p.id=mt.project_id
		JOIN organizations o ON o.id=p.org_id
		WHERE mt.token_hash=$1 AND p.deleted_at IS NULL`, auth.SHA256(raw)).
		Scan(&projectID, &sc, &plan)
	scopes = []string(sc)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil, "", ErrUnauthorized
	}
	if err == nil {
		_, _ = s.DB.ExecContext(ctx, `UPDATE mcp_tokens SET last_used_at=now() WHERE token_hash=$1`, auth.SHA256(raw))
	}
	return
}

func (s *Store) EnsureReporter(ctx context.Context, projectID, externalUID, email string) (string, error) {
	if externalUID == "" && email == "" {
		id := uuid.NewString()
		_, err := s.DB.ExecContext(ctx, `INSERT INTO reporters(id, project_id, email) VALUES ($1,$2,$3)`, id, projectID, nullStr(email))
		return id, err
	}
	var id string
	if externalUID != "" {
		err := s.DB.QueryRowContext(ctx, `
			INSERT INTO reporters(project_id, external_user_id, email)
			VALUES ($1,$2,$3)
			ON CONFLICT (project_id, external_user_id) WHERE external_user_id IS NOT NULL
			DO UPDATE SET email=COALESCE(EXCLUDED.email, reporters.email)
			RETURNING id`, projectID, externalUID, nullStr(email)).Scan(&id)
		return id, err
	}
	err := s.DB.QueryRowContext(ctx, `
		INSERT INTO reporters(project_id, email) VALUES ($1,$2) RETURNING id`, projectID, email).Scan(&id)
	return id, err
}

type CreateReportInput struct {
	Type       string
	Message    string
	Platform   string
	Context    map[string]any
	AppVersion string
	Email      string
	ExternalID string
}

func (s *Store) CreateReport(ctx context.Context, project Project, in CreateReportInput) (ticketID, reportID, attachmentID, uploadToken, storageKey string, err error) {
	if in.Message == "" || in.Type == "" {
		return "", "", "", "", "", ErrInvalidInput
	}
	title := in.Message
	if len(title) > 120 {
		title = title[:120]
	}
	ctxBytes, _ := json.Marshal(in.Context)
	if in.Platform == "" {
		in.Platform = "web"
	}
	if frozen, err := ProjectFrozen(ctx, s.DB, project.ID); err != nil {
		return "", "", "", "", "", err
	} else if frozen {
		return "", "", "", "", "", ErrProjectFrozen
	}
	reporterID, err := s.EnsureReporter(ctx, project.ID, in.ExternalID, in.Email)
	if err != nil {
		return "", "", "", "", "", err
	}
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return "", "", "", "", "", err
	}
	defer tx.Rollback()

	var plan string
	if err := tx.QueryRowContext(ctx, `SELECT plan FROM organizations WHERE id=$1`, project.OrgID).Scan(&plan); err != nil {
		return "", "", "", "", "", err
	}
	used, err := countOrgReportsThisMonthTx(ctx, tx, project.OrgID)
	if err != nil {
		return "", "", "", "", "", err
	}
	quotaLocked := LimitsForPlan(plan).ReportQuotaExceeded(used)

	ticketID = uuid.NewString()
	reportID = uuid.NewString()
	attachmentID = uuid.NewString()
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO tickets(id, project_id, type, status, title) VALUES ($1,$2,$3,'open',$4)`,
		ticketID, project.ID, in.Type, title); err != nil {
		return "", "", "", "", "", err
	}
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO reports(id, ticket_id, reporter_id, message, platform, context, app_version, quota_locked)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8)`,
		reportID, ticketID, reporterID, in.Message, in.Platform, ctxBytes, nullStr(in.AppVersion), quotaLocked); err != nil {
		return "", "", "", "", "", err
	}
	uploadToken = auth.SHA256(uuid.NewString())[:32]
	storageKey = fmt.Sprintf("%s/screenshot/%s", project.ID, attachmentID)
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO attachments(id, report_id, kind, storage_key, upload_token)
		VALUES ($1,$2,'screenshot',$3,$4)`, attachmentID, reportID, storageKey, uploadToken); err != nil {
		return "", "", "", "", "", err
	}
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO ticket_events(ticket_id, actor, kind, payload)
		VALUES ($1,'user','created',$2)`, ticketID, mustJSON(map[string]any{"report_id": reportID})); err != nil {
		return "", "", "", "", "", err
	}
	repoID, repoPath, routeKind, err := RouteForPlatform(ctx, tx, project.ID, in.Platform)
	if err != nil {
		return "", "", "", "", "", err
	}
	routed := map[string]any{"kind": routeKind, "platform": in.Platform}
	if repoID != "" {
		if _, err := tx.ExecContext(ctx, `UPDATE tickets SET repo_id=$2, repo_path=$3 WHERE id=$1`, ticketID, repoID, repoPath); err != nil {
			return "", "", "", "", "", err
		}
		var name string
		_ = tx.QueryRowContext(ctx, `SELECT full_name FROM project_repos WHERE id=$1`, repoID).Scan(&name)
		routed["repo"] = name
	}
	// Projects with no repos at all skip the event; routing only matters once a repo is connected.
	var anyRepo bool
	_ = tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM project_repos WHERE project_id=$1)`, project.ID).Scan(&anyRepo)
	if anyRepo {
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO ticket_events(ticket_id, actor, kind, payload)
			VALUES ($1,'system','ticket_routed',$2)`, ticketID, mustJSON(routed)); err != nil {
			return "", "", "", "", "", err
		}
	}
	if err := tx.Commit(); err != nil {
		return "", "", "", "", "", err
	}
	return ticketID, reportID, attachmentID, uploadToken, storageKey, nil
}

// reportReadableSQL is true when a report is unlocked or from a prior calendar month.
const reportReadableSQL = `(r.quota_locked = false OR r.created_at < date_trunc('month', now()))`

func countOrgReportsThisMonthTx(ctx context.Context, tx *sql.Tx, orgID string) (int, error) {
	var n int
	err := tx.QueryRowContext(ctx, `
		SELECT COUNT(*)
		FROM reports r
		JOIN tickets t ON t.id = r.ticket_id
		JOIN projects p ON p.id = t.project_id
		WHERE p.org_id = $1
		  AND r.created_at >= date_trunc('month', now())`, orgID).Scan(&n)
	return n, err
}

func (s *Store) CompleteUpload(ctx context.Context, attachmentID, token string, size int64) error {
	res, err := s.DB.ExecContext(ctx, `
		UPDATE attachments SET uploaded_at=now(), size_bytes=$3, upload_token=NULL
		WHERE id=$1 AND upload_token=$2`, attachmentID, token, size)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrUnauthorized
	}
	return nil
}

func (s *Store) AttachmentForUpload(ctx context.Context, attachmentID, token string) (storageKey string, err error) {
	err = s.DB.QueryRowContext(ctx, `
		SELECT storage_key FROM attachments WHERE id=$1 AND upload_token=$2`, attachmentID, token).Scan(&storageKey)
	if errors.Is(err, sql.ErrNoRows) {
		return "", ErrUnauthorized
	}
	return
}

func (s *Store) OrgPlan(ctx context.Context, orgID string) (string, error) {
	var plan string
	err := s.DB.QueryRowContext(ctx, `SELECT plan FROM organizations WHERE id=$1`, orgID).Scan(&plan)
	if errors.Is(err, sql.ErrNoRows) {
		return "", ErrNotFound
	}
	if err != nil {
		return "", err
	}
	return NormalizePlan(plan), nil
}

// CreateReplayAttachment reserves a replay upload slot for an existing report (Studio/Business).
func (s *Store) CreateReplayAttachment(ctx context.Context, projectID, reportID string) (attachmentID, uploadToken, storageKey string, err error) {
	attachmentID = uuid.NewString()
	uploadToken = auth.SHA256(uuid.NewString())[:32]
	storageKey = fmt.Sprintf("%s/replay/%s", projectID, attachmentID)
	_, err = s.DB.ExecContext(ctx, `
		INSERT INTO attachments(id, report_id, kind, storage_key, upload_token)
		VALUES ($1,$2,'replay',$3,$4)`, attachmentID, reportID, storageKey, uploadToken)
	return
}

type ExpiredReplay struct {
	ID         string
	StorageKey string
}

// ListExpiredReplays returns uploaded replay attachments past plan retention.
func (s *Store) ListExpiredReplays(ctx context.Context, limit int) ([]ExpiredReplay, error) {
	if limit <= 0 {
		limit = 100
	}
	rows, err := s.DB.QueryContext(ctx, `
		SELECT a.id, a.storage_key, o.plan, a.uploaded_at
		FROM attachments a
		JOIN reports r ON r.id = a.report_id
		JOIN tickets t ON t.id = r.ticket_id
		JOIN projects p ON p.id = t.project_id
		JOIN organizations o ON o.id = p.org_id
		WHERE a.kind = 'replay'
		  AND a.uploaded_at IS NOT NULL
		ORDER BY a.uploaded_at ASC
		LIMIT $1`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	now := time.Now().UTC()
	var out []ExpiredReplay
	for rows.Next() {
		var id, key, plan string
		var uploadedAt time.Time
		if err := rows.Scan(&id, &key, &plan, &uploadedAt); err != nil {
			return nil, err
		}
		days := ReplayRetentionDays(plan)
		if days <= 0 || !uploadedAt.Add(time.Duration(days)*24*time.Hour).After(now) {
			out = append(out, ExpiredReplay{ID: id, StorageKey: key})
		}
	}
	return out, rows.Err()
}

func (s *Store) DeleteAttachment(ctx context.Context, attachmentID string) error {
	_, err := s.DB.ExecContext(ctx, `DELETE FROM attachments WHERE id=$1`, attachmentID)
	return err
}

const ticketSelectCols = `id, project_id, type, status, title, report_count,
		(SELECT COUNT(*) FROM idea_votes v WHERE v.ticket_id=tickets.id AND v.confirmed_at IS NOT NULL),
		is_public, fixed_at, fixed_note, created_at, updated_at,
		repo_id, repo_path, COALESCE((SELECT pr.full_name FROM project_repos pr WHERE pr.id=tickets.repo_id), '')`

func (s *Store) ListTickets(ctx context.Context, projectID, status, typ, platform string) ([]Ticket, error) {
	return s.ListTicketsFiltered(ctx, projectID, TicketFilter{Status: status, Type: typ, Platform: platform})
}

// TicketFilter narrows the ticket list. Repo is a repo id, "none" for tickets with no
// repo, or empty for all. RepoOrNone also keeps tickets with no repo (MCP, US-52).
type TicketFilter struct {
	Status, Type, Platform string
	Repo                   string
	RepoOrNone             bool
}

func (s *Store) ListTicketsFiltered(ctx context.Context, projectID string, f TicketFilter) ([]Ticket, error) {
	status, typ, platform := f.Status, f.Type, f.Platform
	q := `SELECT ` + ticketSelectCols + `
		FROM tickets WHERE project_id=$1
		AND EXISTS (
			SELECT 1 FROM reports r
			WHERE r.ticket_id = tickets.id AND ` + reportReadableSQL + `
		)`
	args := []any{projectID}
	i := 2
	if status != "" {
		q += fmt.Sprintf(" AND status=$%d", i)
		args = append(args, status)
		i++
	}
	if typ != "" {
		q += fmt.Sprintf(" AND type=$%d", i)
		args = append(args, typ)
		i++
	}
	if platform != "" {
		q += fmt.Sprintf(` AND EXISTS (
			SELECT 1 FROM reports r
			WHERE r.ticket_id = tickets.id AND r.platform=$%d AND `+reportReadableSQL+`
		)`, i)
		args = append(args, platform)
		i++
	}
	switch {
	case f.Repo == "none":
		q += " AND repo_id IS NULL"
	case f.Repo != "" && f.RepoOrNone:
		q += fmt.Sprintf(" AND (repo_id=$%d OR repo_id IS NULL)", i)
		args = append(args, f.Repo)
	case f.Repo != "":
		q += fmt.Sprintf(" AND repo_id=$%d", i)
		args = append(args, f.Repo)
	}
	q += " ORDER BY created_at DESC LIMIT 100"
	rows, err := s.DB.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Ticket
	for rows.Next() {
		var t Ticket
		if err := rows.Scan(&t.ID, &t.ProjectID, &t.Type, &t.Status, &t.Title, &t.ReportCount, &t.VoteCount, &t.IsPublic, &t.FixedAt, &t.FixedNote, &t.CreatedAt, &t.UpdatedAt, &t.RepoID, &t.RepoPath, &t.RepoFullName); err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

func (s *Store) GetTicket(ctx context.Context, ticketID string) (Ticket, error) {
	var t Ticket
	err := s.DB.QueryRowContext(ctx, `
		SELECT `+ticketSelectCols+`
		FROM tickets WHERE id=$1`, ticketID).
		Scan(&t.ID, &t.ProjectID, &t.Type, &t.Status, &t.Title, &t.ReportCount, &t.VoteCount, &t.IsPublic, &t.FixedAt, &t.FixedNote, &t.CreatedAt, &t.UpdatedAt, &t.RepoID, &t.RepoPath, &t.RepoFullName)
	if errors.Is(err, sql.ErrNoRows) {
		return Ticket{}, ErrNotFound
	}
	if err != nil {
		return Ticket{}, err
	}
	// Merged-away shells keep status=duplicate with zero reports; always readable.
	if t.Status == "duplicate" {
		return t, nil
	}
	var readable, total int
	err = s.DB.QueryRowContext(ctx, `
		SELECT
			COUNT(*) FILTER (WHERE `+reportReadableSQL+`),
			COUNT(*)
		FROM reports r
		WHERE r.ticket_id=$1`, ticketID).Scan(&readable, &total)
	if err != nil {
		return Ticket{}, err
	}
	// Soft-block only when the ticket still has reports and all are quota-locked.
	if total > 0 && readable == 0 {
		return Ticket{}, ErrQuotaLocked
	}
	return t, nil
}

func (s *Store) TicketReports(ctx context.Context, ticketID string) ([]Report, error) {
	rows, err := s.DB.QueryContext(ctx, `
		SELECT rep.id, rep.ticket_id, rep.reporter_id, r.email, r.external_user_id,
			rep.message, rep.platform, rep.context, rep.app_version, rep.created_at
		FROM reports rep
		LEFT JOIN reporters r ON r.id = rep.reporter_id
		WHERE rep.ticket_id=$1
		  AND (rep.quota_locked = false OR rep.created_at < date_trunc('month', now()))
		ORDER BY rep.created_at`, ticketID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Report
	for rows.Next() {
		var (
			r          Report
			reporterID sql.NullString
			email      sql.NullString
			externalID sql.NullString
			appVersion sql.NullString
		)
		if err := rows.Scan(
			&r.ID, &r.TicketID, &reporterID, &email, &externalID,
			&r.Message, &r.Platform, &r.Context, &appVersion, &r.CreatedAt,
		); err != nil {
			return nil, err
		}
		if reporterID.Valid {
			r.ReporterID = &reporterID.String
		}
		if email.Valid && email.String != "" {
			r.ReporterEmail = &email.String
		}
		if externalID.Valid && externalID.String != "" {
			r.ExternalUserID = &externalID.String
		}
		if appVersion.Valid {
			r.AppVersion = &appVersion.String
		}
		if len(r.Context) == 0 {
			r.Context = json.RawMessage(`{}`)
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

func (s *Store) ListTicketEvents(ctx context.Context, ticketID string) ([]TicketEvent, error) {
	rows, err := s.DB.QueryContext(ctx, `
		SELECT id, ticket_id, actor, kind, payload, created_at
		FROM ticket_events
		WHERE ticket_id=$1
		ORDER BY created_at`, ticketID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []TicketEvent
	for rows.Next() {
		var e TicketEvent
		if err := rows.Scan(&e.ID, &e.TicketID, &e.Actor, &e.Kind, &e.Payload, &e.CreatedAt); err != nil {
			return nil, err
		}
		if len(e.Payload) == 0 {
			e.Payload = json.RawMessage(`{}`)
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

func (s *Store) TicketReporterStats(ctx context.Context, ticketID string) (total int, withEmail int, err error) {
	err = s.DB.QueryRowContext(ctx, `
		SELECT
			COUNT(DISTINCT r.id),
			COUNT(DISTINCT r.id) FILTER (WHERE r.email IS NOT NULL AND r.email <> '')
		FROM reports rep
		JOIN reporters r ON r.id = rep.reporter_id
		WHERE rep.ticket_id=$1`, ticketID).Scan(&total, &withEmail)
	return total, withEmail, err
}

func (s *Store) TicketAttachments(ctx context.Context, ticketID string) ([]struct {
	ID         string
	ReportID   string
	Kind       string
	StorageKey string
	Uploaded   bool
}, error) {
	rows, err := s.DB.QueryContext(ctx, `
		SELECT a.id, a.report_id, a.kind, a.storage_key, a.uploaded_at IS NOT NULL
		FROM attachments a
		JOIN reports r ON r.id=a.report_id
		WHERE r.ticket_id=$1`, ticketID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []struct {
		ID         string
		ReportID   string
		Kind       string
		StorageKey string
		Uploaded   bool
	}
	for rows.Next() {
		var a struct {
			ID         string
			ReportID   string
			Kind       string
			StorageKey string
			Uploaded   bool
		}
		if err := rows.Scan(&a.ID, &a.ReportID, &a.Kind, &a.StorageKey, &a.Uploaded); err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

// UpdateTicketStatus is the single status-change path. A real transition into
// fixed also closes the linked GitHub issue (best effort, in the background).
func (s *Store) UpdateTicketStatus(ctx context.Context, ticketID, status, actor, note string) error {
	return s.updateTicketStatus(ctx, ticketID, status, actor, note, true)
}

func (s *Store) updateTicketStatus(ctx context.Context, ticketID, status, actor, note string, closeGitHubIssue bool) error {
	t, err := s.GetTicket(ctx, ticketID)
	if err != nil {
		return err
	}
	_, err = s.DB.ExecContext(ctx, `
		UPDATE tickets SET status=$2, updated_at=now(),
			fixed_at=CASE WHEN $2='fixed' THEN now() ELSE fixed_at END,
			fixed_note=CASE WHEN $3<>'' THEN $3 ELSE fixed_note END
		WHERE id=$1`, ticketID, status, note)
	if err != nil {
		return err
	}
	_, err = s.DB.ExecContext(ctx, `
		INSERT INTO ticket_events(ticket_id, actor, kind, payload)
		VALUES ($1,$2,'status_changed',$3)`, ticketID, actor, mustJSON(map[string]any{"from": t.Status, "to": status, "note": note}))
	if err != nil {
		return err
	}
	becameFixed := status == "fixed" && t.Status != "fixed"
	if becameFixed && closeGitHubIssue {
		s.startGitHubIssueClose(t)
	}
	return nil
}

func (s *Store) AddNote(ctx context.Context, ticketID, actor, body string) error {
	_, err := s.DB.ExecContext(ctx, `
		INSERT INTO ticket_events(ticket_id, actor, kind, payload)
		VALUES ($1,$2,'note',$3)`, ticketID, actor, mustJSON(map[string]any{"body": body}))
	return err
}

func (s *Store) MergeTickets(ctx context.Context, parentID, actor string, childIDs []string) error {
	if len(childIDs) == 0 {
		return ErrInvalidInput
	}

	parent, err := s.GetTicket(ctx, parentID)
	if err != nil {
		return err
	}

	mergedChildren := make([]string, 0, len(childIDs))
	for _, childID := range childIDs {
		if childID == parentID {
			continue
		}
		child, err := s.GetTicket(ctx, childID)
		if err != nil {
			return err
		}
		if child.ProjectID != parent.ProjectID {
			return ErrInvalidInput
		}
		mergedChildren = append(mergedChildren, childID)
	}
	if len(mergedChildren) == 0 {
		return ErrInvalidInput
	}

	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	for _, childID := range mergedChildren {
		if _, err := tx.ExecContext(ctx, `UPDATE reports SET ticket_id=$1 WHERE ticket_id=$2`, parentID, childID); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `UPDATE tickets SET status='duplicate', updated_at=now() WHERE id=$1`, childID); err != nil {
			return err
		}
	}

	var reportCount int
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM reports WHERE ticket_id=$1`, parentID).Scan(&reportCount); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `
		UPDATE tickets SET report_count=$2, updated_at=now()
		WHERE id=$1`, parentID, reportCount); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO ticket_events(ticket_id, actor, kind, payload)
		VALUES ($1,$2,'merged',$3)`, parentID, actor, mustJSON(map[string]any{
		"child_ids":    mergedChildren,
		"report_count": reportCount,
	})); err != nil {
		return err
	}
	return tx.Commit()
}

type NotifyChannels struct {
	Email bool
	InApp bool
	// Platforms limits who gets told; empty means every reporter (US-55).
	Platforms []string
}

func DefaultNotifyChannels() NotifyChannels {
	return NotifyChannels{Email: true, InApp: true}
}

func (s *Store) EnqueueNotify(ctx context.Context, ticketID string, channels NotifyChannels) error {
	_, err := s.DB.ExecContext(ctx, `
		INSERT INTO jobs(kind, payload) VALUES ('notify_reporters', $1)`,
		mustJSON(map[string]any{
			"ticket_id": ticketID,
			"notify": map[string]any{
				"email":  channels.Email,
				"in_app": channels.InApp,
			},
			"platforms": channels.Platforms,
		}))
	return err
}

type SlackNotifyEvent struct {
	TicketID string
	Event    string // new_report | status_changed
	From     string
	To       string
	Note     string
}

var slackEventKeys = []string{"new_bug", "new_idea", "status_changed", "marked_fixed"}

func normalizeSlackEvents(raw any) ([]string, error) {
	if raw == nil {
		return append([]string(nil), slackEventKeys...), nil
	}
	var items []string
	switch v := raw.(type) {
	case []string:
		items = append(items, v...)
	case []any:
		for _, item := range v {
			s, ok := item.(string)
			if !ok {
				return nil, ErrInvalidInput
			}
			items = append(items, s)
		}
	default:
		return nil, ErrInvalidInput
	}
	if len(items) == 0 {
		return append([]string(nil), slackEventKeys...), nil
	}
	allowed := map[string]struct{}{}
	for _, k := range slackEventKeys {
		allowed[k] = struct{}{}
	}
	seen := map[string]struct{}{}
	out := make([]string, 0, len(items))
	for _, s := range items {
		s = strings.TrimSpace(s)
		if _, ok := allowed[s]; !ok {
			return nil, ErrInvalidInput
		}
		if _, dup := seen[s]; dup {
			continue
		}
		seen[s] = struct{}{}
		out = append(out, s)
	}
	return out, nil
}

func slackEventsEnabled(cfg map[string]any) map[string]bool {
	enabled := map[string]bool{}
	raw, ok := cfg["events"]
	if !ok || raw == nil {
		for _, k := range slackEventKeys {
			enabled[k] = true
		}
		return enabled
	}
	list, err := normalizeSlackEvents(raw)
	if err != nil {
		for _, k := range slackEventKeys {
			enabled[k] = true
		}
		return enabled
	}
	for _, k := range slackEventKeys {
		enabled[k] = false
	}
	for _, k := range list {
		enabled[k] = true
	}
	return enabled
}

func slackFilterKey(ev SlackNotifyEvent, ticketType string) string {
	switch ev.Event {
	case "new_report":
		if ticketType == "idea" {
			return "new_idea"
		}
		return "new_bug"
	case "status_changed":
		if ev.To == "fixed" {
			return "marked_fixed"
		}
		return "status_changed"
	default:
		return ""
	}
}

func (s *Store) EnqueueSlackNotify(ctx context.Context, projectID string, ev SlackNotifyEvent) error {
	if ev.Event == "" {
		ev.Event = "new_report"
	}
	if ev.Event == "status_changed" && ev.From == ev.To {
		return nil
	}
	var raw json.RawMessage
	err := s.DB.QueryRowContext(ctx, `
		SELECT config FROM integrations
		WHERE project_id=$1 AND provider='slack'`, projectID).Scan(&raw)
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	var cfg map[string]any
	if err := json.Unmarshal(raw, &cfg); err != nil {
		return err
	}
	ticketType := ""
	if ev.TicketID != "" {
		t, getErr := s.GetTicket(ctx, ev.TicketID)
		if getErr != nil {
			return getErr
		}
		ticketType = t.Type
	}
	filter := slackFilterKey(ev, ticketType)
	if filter == "" {
		return nil
	}
	if !slackEventsEnabled(cfg)[filter] {
		return nil
	}
	payload := map[string]any{
		"ticket_id": ev.TicketID,
		"event":     ev.Event,
	}
	if ev.Event == "status_changed" {
		payload["from"] = ev.From
		payload["to"] = ev.To
		if strings.TrimSpace(ev.Note) != "" {
			payload["note"] = strings.TrimSpace(ev.Note)
		}
	}
	_, err = s.DB.ExecContext(ctx, `
		INSERT INTO jobs(kind, payload) VALUES ('notify_slack', $1)`,
		mustJSON(payload))
	return err
}

func (s *Store) EnqueueOutboundWebhook(ctx context.Context, projectID string, ev SlackNotifyEvent) error {
	if ev.Event == "" {
		ev.Event = "new_report"
	}
	if ev.Event == "status_changed" && ev.From == ev.To {
		return nil
	}
	eventKey := outboundEventKey(ev)
	if eventKey == "" {
		return nil
	}
	var raw json.RawMessage
	raw, err := s.GetIntegrationConfig(ctx, projectID, "webhooks")
	if errors.Is(err, ErrNotFound) {
		return nil
	}
	if err != nil {
		return err
	}
	var cfg map[string]any
	if err := json.Unmarshal(raw, &cfg); err != nil {
		return err
	}
	if !outboundEventsEnabled(cfg)[eventKey] {
		return nil
	}
	url, _ := cfg["url"].(string)
	if !strings.HasPrefix(strings.TrimSpace(url), "https://") {
		return nil
	}
	payload := map[string]any{
		"ticket_id": ev.TicketID,
		"event":     eventKey,
	}
	if ev.Event == "status_changed" {
		payload["from"] = ev.From
		payload["to"] = ev.To
		if strings.TrimSpace(ev.Note) != "" {
			payload["note"] = strings.TrimSpace(ev.Note)
		}
	}
	_, err = s.DB.ExecContext(ctx, `
		INSERT INTO jobs(kind, payload) VALUES ('notify_webhook', $1)`,
		mustJSON(payload))
	return err
}

func (s *Store) OutboundWebhookConfig(ctx context.Context, projectID string) (url, secret string, err error) {
	raw, err := s.GetIntegrationConfig(ctx, projectID, "webhooks")
	if errors.Is(err, ErrNotFound) {
		return "", "", nil
	}
	if err != nil {
		return "", "", err
	}
	var cfg map[string]any
	if err := json.Unmarshal(raw, &cfg); err != nil {
		return "", "", err
	}
	url, _ = cfg["url"].(string)
	secret, _ = cfg["secret"].(string)
	return strings.TrimSpace(url), strings.TrimSpace(secret), nil
}

func (s *Store) ClaimJobs(ctx context.Context, limit int) ([]struct {
	ID      string
	Kind    string
	Payload json.RawMessage
}, error) {
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	rows, err := tx.QueryContext(ctx, `
		SELECT id, kind, payload FROM jobs
		WHERE status='pending' AND run_at<=now()
		ORDER BY created_at
		FOR UPDATE SKIP LOCKED
		LIMIT $1`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var jobs []struct {
		ID      string
		Kind    string
		Payload json.RawMessage
	}
	var ids []string
	for rows.Next() {
		var j struct {
			ID      string
			Kind    string
			Payload json.RawMessage
		}
		if err := rows.Scan(&j.ID, &j.Kind, &j.Payload); err != nil {
			return nil, err
		}
		jobs = append(jobs, j)
		ids = append(ids, j.ID)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	for _, id := range ids {
		if _, err := tx.ExecContext(ctx, `UPDATE jobs SET status='running', attempts=attempts+1, updated_at=now() WHERE id=$1`, id); err != nil {
			return nil, err
		}
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return jobs, nil
}

func (s *Store) FinishJob(ctx context.Context, id string, jobErr error) error {
	if jobErr != nil {
		_, err := s.DB.ExecContext(ctx, `UPDATE jobs SET status='failed', last_error=$2, updated_at=now() WHERE id=$1`, id, jobErr.Error())
		return err
	}
	_, err := s.DB.ExecContext(ctx, `UPDATE jobs SET status='done', updated_at=now() WHERE id=$1`, id)
	return err
}

type ReporterNotifyMail struct {
	Email       string
	Body        string
	ProjectName string
	TicketTitle string
	ReportQuote string
	ReportedAt  time.Time
	AppVersion  string
}

func (s *Store) NotifyReporters(ctx context.Context, ticketID, note string, wantEmail, wantInApp bool, platforms ...string) (int, []ReporterNotifyMail, error) {
	t, err := s.GetTicket(ctx, ticketID)
	if err != nil {
		return 0, nil, err
	}
	p, err := s.ProjectByID(ctx, t.ProjectID)
	if err != nil {
		return 0, nil, err
	}
	sendEmail := wantEmail && p.NotifyEnabled
	sendInApp := wantInApp && p.BannerEnabled
	if !sendEmail && !sendInApp {
		return 0, nil, nil
	}
	rows, err := s.DB.QueryContext(ctx, `
		SELECT DISTINCT ON (r.id)
			r.id, r.email, rep.message, rep.created_at, rep.app_version
		FROM reports rep
		JOIN reporters r ON r.id=rep.reporter_id
		WHERE rep.ticket_id=$1
		  AND (cardinality($2::text[]) = 0 OR COALESCE(NULLIF(rep.platform,''),'web') = ANY($2::text[]))
		ORDER BY r.id, rep.created_at ASC`, ticketID, asArray(platforms))
	if err != nil {
		return 0, nil, err
	}
	defer rows.Close()
	body := note
	if body == "" && t.FixedNote.Valid {
		body = t.FixedNote.String
	}
	if body == "" {
		body = "Your report was fixed."
	}
	var mails []ReporterNotifyMail
	count := 0
	for rows.Next() {
		var (
			rid        string
			email      sql.NullString
			message    string
			reportedAt time.Time
			appVersion sql.NullString
		)
		if err := rows.Scan(&rid, &email, &message, &reportedAt, &appVersion); err != nil {
			return 0, nil, err
		}
		if sendInApp {
			_, _ = s.DB.ExecContext(ctx, `
				INSERT INTO notifications(ticket_id, reporter_id, channel, body, sent_at)
				VALUES ($1,$2,'in_app',$3,now())`, ticketID, rid, body)
		}
		if sendEmail && email.Valid && email.String != "" {
			_, _ = s.DB.ExecContext(ctx, `
				INSERT INTO notifications(ticket_id, reporter_id, channel, body, sent_at)
				VALUES ($1,$2,'email',$3,now())`, ticketID, rid, body)
			version := ""
			if appVersion.Valid {
				version = appVersion.String
			}
			mails = append(mails, ReporterNotifyMail{
				Email:       email.String,
				Body:        body,
				ProjectName: p.Name,
				TicketTitle: t.Title,
				ReportQuote: message,
				ReportedAt:  reportedAt,
				AppVersion:  version,
			})
		}
		count++
	}
	return count, mails, rows.Err()
}

func (s *Store) UnseenUpdates(ctx context.Context, projectID, externalUID, email string) ([]map[string]any, error) {
	q := `
		SELECT n.id, n.ticket_id, n.body, t.title, p.name, n.sent_at
		FROM notifications n
		JOIN reporters r ON r.id=n.reporter_id
		JOIN tickets t ON t.id=n.ticket_id
		JOIN projects p ON p.id=t.project_id
		WHERE n.channel='in_app' AND n.seen_at IS NULL AND r.project_id=$1 AND p.deleted_at IS NULL`
	args := []any{projectID}
	if externalUID != "" {
		q += " AND r.external_user_id=$2"
		args = append(args, externalUID)
	} else if email != "" {
		q += " AND r.email=$2"
		args = append(args, email)
	} else {
		return nil, nil
	}
	rows, err := s.DB.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []map[string]any
	var ids []string
	for rows.Next() {
		var id, ticketID, body, title, projectName string
		var sent sql.NullTime
		if err := rows.Scan(&id, &ticketID, &body, &title, &projectName, &sent); err != nil {
			return nil, err
		}
		ids = append(ids, id)
		item := map[string]any{
			"id":           id,
			"ticket_id":    ticketID,
			"body":         body,
			"title":        title,
			"project_name": projectName,
		}
		if sent.Valid {
			item["sent_at"] = sent.Time
		}
		out = append(out, item)
	}
	for _, id := range ids {
		_, _ = s.DB.ExecContext(ctx, `UPDATE notifications SET seen_at=now() WHERE id=$1`, id)
	}
	return out, rows.Err()
}

func (s *Store) UserCanAccessProject(ctx context.Context, userID, projectID string) (bool, error) {
	var ok bool
	err := s.DB.QueryRowContext(ctx, `
		SELECT EXISTS(
			SELECT 1 FROM projects p
			JOIN memberships m ON m.org_id=p.org_id
			WHERE p.id=$1 AND p.deleted_at IS NULL AND m.user_id=$2
		)`, projectID, userID).Scan(&ok)
	return ok, err
}

type Integration struct {
	ID        string          `json:"id"`
	ProjectID string          `json:"project_id"`
	Provider  string          `json:"provider"`
	Config    json.RawMessage `json:"config"`
	UpdatedAt time.Time       `json:"updated_at"`
	// Connected before plan gating shipped; keeps working on any plan.
	Grandfathered bool `json:"grandfathered"`
}

func (s *Store) GetIntegrationConfig(ctx context.Context, projectID, provider string) (json.RawMessage, error) {
	var raw json.RawMessage
	err := s.DB.QueryRowContext(ctx, `
		SELECT config FROM integrations WHERE project_id=$1 AND provider=$2`, projectID, provider).Scan(&raw)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	if len(raw) == 0 {
		raw = json.RawMessage(`{}`)
	}
	return decryptConfigJSON(raw), nil
}

func (s *Store) ListIntegrations(ctx context.Context, projectID string) ([]Integration, error) {
	rows, err := s.DB.QueryContext(ctx, `
		SELECT id, project_id, provider, config, updated_at, grandfathered
		FROM integrations WHERE project_id=$1 ORDER BY provider`, projectID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Integration
	for rows.Next() {
		var item Integration
		if err := rows.Scan(&item.ID, &item.ProjectID, &item.Provider, &item.Config, &item.UpdatedAt, &item.Grandfathered); err != nil {
			return nil, err
		}
		if len(item.Config) == 0 {
			item.Config = json.RawMessage(`{}`)
		} else {
			item.Config = redactConfigJSON(item.Config)
		}
		out = append(out, item)
	}
	if out == nil {
		out = []Integration{}
	}
	return out, rows.Err()
}

var outboundEventKeys = []string{"ticket.created", "ticket.status_changed", "ticket.fixed"}

func normalizeOutboundEvents(raw any) ([]string, error) {
	if raw == nil {
		return append([]string(nil), outboundEventKeys...), nil
	}
	var items []string
	switch v := raw.(type) {
	case []string:
		items = append(items, v...)
	case []any:
		for _, item := range v {
			s, ok := item.(string)
			if !ok {
				return nil, ErrInvalidInput
			}
			items = append(items, s)
		}
	default:
		return nil, ErrInvalidInput
	}
	if len(items) == 0 {
		return append([]string(nil), outboundEventKeys...), nil
	}
	allowed := map[string]struct{}{}
	for _, k := range outboundEventKeys {
		allowed[k] = struct{}{}
	}
	seen := map[string]struct{}{}
	out := make([]string, 0, len(items))
	for _, s := range items {
		s = strings.TrimSpace(s)
		if _, ok := allowed[s]; !ok {
			return nil, ErrInvalidInput
		}
		if _, dup := seen[s]; dup {
			continue
		}
		seen[s] = struct{}{}
		out = append(out, s)
	}
	return out, nil
}

func outboundEventsEnabled(cfg map[string]any) map[string]bool {
	enabled := map[string]bool{}
	raw, ok := cfg["events"]
	if !ok || raw == nil {
		for _, k := range outboundEventKeys {
			enabled[k] = true
		}
		return enabled
	}
	list, err := normalizeOutboundEvents(raw)
	if err != nil {
		for _, k := range outboundEventKeys {
			enabled[k] = true
		}
		return enabled
	}
	for _, k := range outboundEventKeys {
		enabled[k] = false
	}
	for _, k := range list {
		enabled[k] = true
	}
	return enabled
}

func outboundEventKey(ev SlackNotifyEvent) string {
	switch ev.Event {
	case "", "new_report":
		return "ticket.created"
	case "status_changed":
		if ev.To == "fixed" {
			return "ticket.fixed"
		}
		return "ticket.status_changed"
	default:
		return ""
	}
}

func generateWebhookSecret() (string, error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return hex.EncodeToString(buf), nil
}

func (s *Store) existingWebhookSecret(ctx context.Context, projectID string) (string, error) {
	_, secret, err := s.OutboundWebhookConfig(ctx, projectID)
	return secret, err
}

func (s *Store) UpsertIntegration(ctx context.Context, projectID, provider string, config map[string]any) (Integration, error) {
	provider = strings.ToLower(strings.TrimSpace(provider))
	if provider != "sentry" && provider != "posthog" && provider != "slack" && provider != "webhooks" &&
		provider != "github_app" && provider != "linear" && provider != "jira" && provider != "gitlab" {
		return Integration{}, ErrInvalidInput
	}
	if config == nil {
		config = map[string]any{}
	}
	var validateSentryToken string
	if provider == "sentry" {
		if t, ok := config["token"].(string); ok {
			t = strings.TrimSpace(t)
			if t != "" && t != RedactedToken {
				validateSentryToken = t
			}
		}
	}
	cleaned := map[string]any{}
	for k, v := range config {
		if s, ok := v.(string); ok {
			s = strings.TrimSpace(s)
			if s == "" {
				continue
			}
			cleaned[k] = s
			continue
		}
		if v != nil {
			cleaned[k] = v
		}
	}
	if provider == "slack" {
		url, _ := cleaned["webhook_url"].(string)
		if !strings.HasPrefix(url, "https://hooks.slack.com/") {
			return Integration{}, ErrInvalidInput
		}
		events, err := normalizeSlackEvents(cleaned["events"])
		if err != nil {
			return Integration{}, err
		}
		next := map[string]any{"webhook_url": url, "events": events}
		// Set by "Add to Slack" (F8); a pasted webhook has none of these.
		for _, k := range []string{"channel", "team", "configuration_url"} {
			if v, ok := cleaned[k].(string); ok && strings.TrimSpace(v) != "" {
				next[k] = strings.TrimSpace(v)
			}
		}
		cleaned = next
	}
	if provider == "webhooks" {
		url, _ := cleaned["url"].(string)
		if !strings.HasPrefix(url, "https://") || strings.HasPrefix(url, "https://hooks.slack.com/") {
			return Integration{}, ErrInvalidInput
		}
		events, err := normalizeOutboundEvents(cleaned["events"])
		if err != nil {
			return Integration{}, err
		}
		secret, _ := cleaned["secret"].(string)
		secret = strings.TrimSpace(secret)
		if secret == "" || secret == RedactedToken {
			existing, err := s.existingWebhookSecret(ctx, projectID)
			if err != nil {
				return Integration{}, err
			}
			secret = existing
		}
		if secret == "" {
			secret, err = generateWebhookSecret()
			if err != nil {
				return Integration{}, err
			}
		}
		cleaned = map[string]any{"url": url, "secret": secret, "events": events}
	}
	if provider == "github_app" {
		cfg, err := normalizeGitHubAppConfig(cleaned)
		if err != nil {
			return Integration{}, err
		}
		cleaned = cfg
	}
	if provider == "linear" {
		apiKey, _ := cleaned["api_key"].(string)
		teamID, _ := cleaned["team_id"].(string)
		if apiKey == "" || teamID == "" {
			return Integration{}, ErrInvalidInput
		}
		cleaned = map[string]any{"api_key": apiKey, "team_id": teamID}
		if secret := s.trackerWebhookSecretForSave(ctx, projectID, provider, config["webhook_secret"]); secret != "" {
			cleaned["webhook_secret"] = secret
		}
	}
	if provider == "jira" {
		email, _ := cleaned["email"].(string)
		token, _ := cleaned["api_token"].(string)
		site, _ := cleaned["site"].(string)
		projectKey, _ := cleaned["project_key"].(string)
		if email == "" || token == "" || site == "" || projectKey == "" {
			return Integration{}, ErrInvalidInput
		}
		cleaned = map[string]any{
			"email": email, "api_token": token, "site": site, "project_key": projectKey,
		}
		if secret := s.trackerWebhookSecretForSave(ctx, projectID, provider, config["webhook_secret"]); secret != "" {
			cleaned["webhook_secret"] = secret
		}
	}
	if provider == "sentry" {
		baseURL, _ := cleaned["base_url"].(string)
		norm, err := sentryclient.ValidateBaseURL(baseURL)
		if err != nil {
			return Integration{}, fmt.Errorf("%w: %s", ErrInvalidInput, err.Error())
		}
		cleaned["base_url"] = norm
	}
	if provider == "gitlab" {
		token, _ := cleaned["token"].(string)
		if token == "" {
			token, _ = cleaned["api_token"].(string)
		}
		if token == "" {
			return Integration{}, ErrInvalidInput
		}
		baseURL, _ := cleaned["base_url"].(string)
		if baseURL == "" {
			baseURL = "https://gitlab.com"
		}
		baseURL = strings.TrimRight(baseURL, "/")
		username, _ := cleaned["username"].(string)
		webhookSecret, _ := cleaned["webhook_secret"].(string)
		webhookSecret = strings.TrimSpace(webhookSecret)
		if webhookSecret == "" || webhookSecret == RedactedToken {
			if existingRaw, gErr := s.GetIntegrationConfig(ctx, projectID, "gitlab"); gErr == nil {
				var existingMap map[string]any
				if json.Unmarshal(existingRaw, &existingMap) == nil {
					if prev, ok := existingMap["webhook_secret"].(string); ok {
						webhookSecret = strings.TrimSpace(prev)
					}
				}
			}
		}
		if webhookSecret == "" {
			var err error
			webhookSecret, err = generateWebhookSecret()
			if err != nil {
				return Integration{}, err
			}
		}
		cleaned = map[string]any{
			"token":          token,
			"base_url":       baseURL,
			"username":       username,
			"webhook_secret": webhookSecret,
		}
	}
	for _, field := range integrationSecretFields {
		if v, ok := cleaned[field].(string); ok && v == RedactedToken {
			var existingRaw json.RawMessage
			if qErr := s.DB.QueryRowContext(ctx, `SELECT config FROM integrations WHERE project_id=$1 AND provider=$2`, projectID, provider).Scan(&existingRaw); qErr == nil && len(existingRaw) > 0 {
				var existingMap map[string]any
				if jErr := json.Unmarshal(existingRaw, &existingMap); jErr == nil {
					if prev, ok := existingMap[field].(string); ok && prev != "" {
						cleaned[field] = prev
					}
				}
			}
		}
	}
	if provider == "sentry" && validateSentryToken == "" {
		if t, ok := config["token"].(string); ok && strings.TrimSpace(t) == RedactedToken {
			if existingRaw, err := s.GetIntegrationConfig(ctx, projectID, "sentry"); err == nil {
				var existing map[string]any
				if json.Unmarshal(existingRaw, &existing) == nil {
					prevOrg, _ := existing["org"].(string)
					newOrg, _ := cleaned["org"].(string)
					prevBase, _ := existing["base_url"].(string)
					newBase, _ := cleaned["base_url"].(string)
					if norm, err := sentryclient.ValidateBaseURL(prevBase); err == nil {
						prevBase = norm
					}
					if norm, err := sentryclient.ValidateBaseURL(newBase); err == nil {
						newBase = norm
					}
					if strings.TrimSpace(prevOrg) != strings.TrimSpace(newOrg) || prevBase != newBase {
						if tok, ok := existing["token"].(string); ok {
							tok = strings.TrimSpace(tok)
							if tok != "" {
								validateSentryToken = tok
							}
						}
					}
				}
			}
		}
	}
	if provider == "sentry" && validateSentryToken != "" {
		baseURL, _ := cleaned["base_url"].(string)
		client, err := sentryclient.New(sentryclient.Config{BaseURL: baseURL, Token: validateSentryToken})
		if err != nil {
			return Integration{}, fmt.Errorf("%w: %s", ErrInvalidInput, err.Error())
		}
		org, _ := cleaned["org"].(string)
		if err := client.ValidateOrg(ctx, org); err != nil {
			return Integration{}, fmt.Errorf("%w: %s", ErrInvalidInput, sentryTokenValidationMessage(err))
		}
	}
	if err := encryptConfigSecrets(cleaned); err != nil {
		return Integration{}, err
	}
	body, err := json.Marshal(cleaned)
	if err != nil {
		return Integration{}, err
	}

	var item Integration
	err = s.DB.QueryRowContext(ctx, `
		INSERT INTO integrations(project_id, provider, config, updated_at)
		VALUES ($1,$2,$3::jsonb, now())
		ON CONFLICT (project_id, provider) DO UPDATE
		SET config = EXCLUDED.config, updated_at = now()
		RETURNING id, project_id, provider, config, updated_at, grandfathered`,
		projectID, provider, body).
		Scan(&item.ID, &item.ProjectID, &item.Provider, &item.Config, &item.UpdatedAt, &item.Grandfathered)
	if err != nil {
		return Integration{}, err
	}
	if len(item.Config) == 0 {
		item.Config = json.RawMessage(`{}`)
	} else if provider == "webhooks" {
		item.Config = decryptConfigJSON(item.Config)
	} else {
		item.Config = redactConfigJSON(item.Config)
	}
	return item, nil
}

func (s *Store) DeleteIntegration(ctx context.Context, projectID, provider string) error {
	provider = strings.ToLower(strings.TrimSpace(provider))
	res, err := s.DB.ExecContext(ctx, `
		DELETE FROM integrations WHERE project_id=$1 AND provider=$2`, projectID, provider)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *Store) SlackWebhookURL(ctx context.Context, projectID string) (string, error) {
	var raw json.RawMessage
	err := s.DB.QueryRowContext(ctx, `
		SELECT config FROM integrations
		WHERE project_id=$1 AND provider='slack'`, projectID).Scan(&raw)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	var cfg map[string]any
	if err := json.Unmarshal(raw, &cfg); err != nil {
		return "", err
	}
	url, _ := cfg["webhook_url"].(string)
	return strings.TrimSpace(url), nil
}

type UsageCounter struct {
	Used  int `json:"used"`
	Limit int `json:"limit"` // 0 = unlimited
}

type OrgUsage struct {
	Plan                 string        `json:"plan"`
	Projects             UsageCounter  `json:"projects"`
	Reports              UsageCounter  `json:"reports"`
	Seats                UsageCounter  `json:"seats"`
	Repos                *UsageCounter `json:"repos,omitempty"` // repos in the active project (D-09)
	AutoPRCredits        int           `json:"auto_pr_credits"`
	AutoPRCreditsGranted int           `json:"auto_pr_credits_granted"`
	PeriodStart          time.Time     `json:"period_start"`
	Subscribed           bool          `json:"subscribed"`                 // live paid subscription (D-10)
	BillingInterval      string        `json:"billing_interval,omitempty"` // month | year, when subscribed
	BillingEndsAt        *time.Time    `json:"billing_ends_at,omitempty"`  // when canceled at period end
}

func (s *Store) OrgUsage(ctx context.Context, orgID string) (OrgUsage, error) {
	var plan string
	var credits int
	if err := s.DB.QueryRowContext(ctx, `SELECT plan, auto_pr_credits FROM organizations WHERE id=$1`, orgID).Scan(&plan, &credits); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return OrgUsage{}, ErrNotFound
		}
		return OrgUsage{}, err
	}
	plan = NormalizePlan(plan)
	limits := LimitsForPlan(plan)

	var projectsUsed int
	if err := s.DB.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM projects WHERE org_id=$1 AND deleted_at IS NULL`, orgID).Scan(&projectsUsed); err != nil {
		return OrgUsage{}, err
	}

	periodStart := time.Now().UTC()
	periodStart = time.Date(periodStart.Year(), periodStart.Month(), 1, 0, 0, 0, 0, time.UTC)

	var reportsUsed int
	if err := s.DB.QueryRowContext(ctx, `
		SELECT COUNT(*)
		FROM reports r
		JOIN tickets t ON t.id = r.ticket_id
		JOIN projects p ON p.id = t.project_id
		WHERE p.org_id = $1
		  AND r.created_at >= date_trunc('month', now())`, orgID).Scan(&reportsUsed); err != nil {
		return OrgUsage{}, err
	}

	seatsUsed, err := s.CountOrgSeats(ctx, orgID)
	if err != nil {
		return OrgUsage{}, err
	}

	granted, err := s.AutoPRCreditsGranted(ctx, orgID)
	if err != nil {
		return OrgUsage{}, err
	}

	live, err := liveSubscription(ctx, s.DB, orgID)
	if err != nil {
		return OrgUsage{}, err
	}

	return OrgUsage{
		Plan:                 plan,
		Subscribed:           live.Plan != "",
		BillingInterval:      live.Interval,
		BillingEndsAt:        live.EndsAt,
		Projects:             UsageCounter{Used: projectsUsed, Limit: limits.MaxProjects},
		Reports:              UsageCounter{Used: reportsUsed, Limit: limits.ReportsPerMonth},
		Seats:                UsageCounter{Used: seatsUsed, Limit: limits.MaxSeats},
		AutoPRCredits:        credits,
		AutoPRCreditsGranted: granted,
		PeriodStart:          periodStart,
	}, nil
}

// OrgUsageForProject is OrgUsage plus the repo counter for one project in the org.
func (s *Store) OrgUsageForProject(ctx context.Context, orgID, projectID string) (OrgUsage, error) {
	usage, err := s.OrgUsage(ctx, orgID)
	if err != nil || projectID == "" {
		return usage, err
	}
	var owner string
	if err := s.DB.QueryRowContext(ctx, `
		SELECT org_id FROM projects WHERE id=$1 AND deleted_at IS NULL`, projectID).Scan(&owner); err != nil || owner != orgID {
		// Unknown or foreign project: leave repos out rather than fail the whole usage call.
		return usage, nil
	}
	used, err := s.ProjectRepoCount(ctx, projectID)
	if err != nil {
		return usage, err
	}
	usage.Repos = &UsageCounter{Used: used, Limit: LimitsForPlan(usage.Plan).MaxReposPerProject}
	return usage, nil
}

func (s *Store) UpdateOrgPlan(ctx context.Context, orgID, plan, role string) (Org, error) {
	if role != "owner" {
		return Org{}, ErrForbidden
	}
	requested := strings.ToLower(strings.TrimSpace(plan))
	if !ValidPlan(requested) {
		return Org{}, ErrInvalidInput
	}
	plan = requested

	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return Org{}, err
	}
	defer tx.Rollback()

	var prevPlan string
	var prevCredits int
	if err := tx.QueryRowContext(ctx, `SELECT plan, auto_pr_credits FROM organizations WHERE id=$1`, orgID).
		Scan(&prevPlan, &prevCredits); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Org{}, ErrNotFound
		}
		return Org{}, err
	}
	if !SelfServePlanAllowed(plan) && NormalizePlan(prevPlan) != plan {
		return Org{}, ErrBusinessNotAvailable
	}

	if err := setOrgPlan(ctx, tx, orgID, plan, prevPlan, prevCredits); err != nil {
		return Org{}, err
	}
	var org Org
	if err := tx.QueryRowContext(ctx, `SELECT id, name, plan FROM organizations WHERE id=$1`, orgID).
		Scan(&org.ID, &org.Name, &org.Plan); err != nil {
		return Org{}, err
	}

	if err := tx.Commit(); err != nil {
		return Org{}, err
	}
	return org, nil
}

// ForceOrgPlan sets an org plan without a membership role check (admin CLIs).
func (s *Store) ForceOrgPlan(ctx context.Context, orgID, plan string) (Org, error) {
	plan = strings.ToLower(strings.TrimSpace(plan))
	if !ValidPlan(plan) {
		return Org{}, ErrInvalidInput
	}
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return Org{}, err
	}
	defer func() { _ = tx.Rollback() }()

	var prevPlan string
	var prevCredits int
	if err := tx.QueryRowContext(ctx, `SELECT plan, auto_pr_credits FROM organizations WHERE id=$1`, orgID).
		Scan(&prevPlan, &prevCredits); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Org{}, ErrNotFound
		}
		return Org{}, err
	}
	if err := setOrgPlan(ctx, tx, orgID, plan, prevPlan, prevCredits); err != nil {
		return Org{}, err
	}
	var org Org
	if err := tx.QueryRowContext(ctx, `SELECT id, name, plan FROM organizations WHERE id=$1`, orgID).
		Scan(&org.ID, &org.Name, &org.Plan); err != nil {
		return Org{}, err
	}
	if err := tx.Commit(); err != nil {
		return Org{}, err
	}
	return org, nil
}

// setOrgPlan is what every plan change does, manual or from billing.
func setOrgPlan(ctx context.Context, tx *sql.Tx, orgID, plan, prevPlan string, prevCredits int) error {
	if _, err := tx.ExecContext(ctx, `UPDATE organizations SET plan=$2 WHERE id=$1`, orgID, plan); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `
		UPDATE reports r
		SET quota_locked = false
		FROM tickets t
		JOIN projects p ON p.id = t.project_id
		WHERE r.ticket_id = t.id AND p.org_id = $1 AND r.quota_locked = true`, orgID); err != nil {
		return err
	}

	// Seed starter Auto PR credits once when moving free → paid with empty balance.
	seed := StarterCreditsForPlan(plan)
	if seed > 0 && NormalizePlan(prevPlan) == "free" && prevCredits == 0 {
		if _, err := tx.ExecContext(ctx, `
			UPDATE organizations SET auto_pr_credits = $2 WHERE id=$1`, orgID, seed); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO credit_ledger(org_id, delta, reason) VALUES ($1,$2,'plan_upgrade_seed')`,
			orgID, seed); err != nil {
			return err
		}
	}
	return nil
}

func sentryTokenValidationMessage(err error) string {
	var rl *sentryclient.RateLimitedError
	switch {
	case errors.Is(err, sentryclient.ErrUnauthorized):
		return "Sentry rejected the auth token. Check the token, org slug, and region."
	case errors.Is(err, sentryclient.ErrNotFound):
		return "Sentry org was not found. Check the org slug and region."
	case errors.As(err, &rl):
		return fmt.Sprintf("Sentry rate limited the request. Try again in %s.", rl.RetryAfter.Round(time.Second))
	default:
		if err != nil {
			return err.Error()
		}
		return "Sentry token validation failed"
	}
}

func normalizeGitHubAppConfig(cleaned map[string]any) (map[string]any, error) {
	var installationID int64
	switch v := cleaned["installation_id"].(type) {
	case float64:
		installationID = int64(v)
	case int64:
		installationID = v
	case int:
		installationID = int64(v)
	case string:
		_, _ = fmt.Sscan(strings.TrimSpace(v), &installationID)
	case json.Number:
		n, _ := v.Int64()
		installationID = n
	}
	if installationID == 0 {
		return nil, ErrInvalidInput
	}
	account, _ := cleaned["account_login"].(string)
	repo, _ := cleaned["repo_full_name"].(string)
	branch, _ := cleaned["default_branch"].(string)
	account = strings.TrimSpace(account)
	repo = strings.TrimSpace(repo)
	branch = strings.TrimSpace(branch)
	if branch == "" {
		branch = "main"
	}
	return map[string]any{
		"installation_id": installationID,
		"account_login":   account,
		"repo_full_name":  repo,
		"default_branch":  branch,
	}, nil
}

func normalizeWaitlistEmail(email string) (string, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	if email == "" || !strings.Contains(email, "@") || !strings.Contains(email, ".") {
		return "", ErrInvalidInput
	}
	return email, nil
}

func (s *Store) AddWaitlist(ctx context.Context, email, source string) (inserted bool, createdAt time.Time, err error) {
	email, err = normalizeWaitlistEmail(email)
	if err != nil {
		return false, time.Time{}, err
	}
	if source == "" {
		source = "landing"
	}
	err = s.DB.QueryRowContext(ctx, `
		INSERT INTO waitlist(email, source) VALUES ($1, $2)
		ON CONFLICT (email) DO NOTHING
		RETURNING created_at`, email, source).Scan(&createdAt)
	if err == nil {
		return true, createdAt, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return false, time.Time{}, err
	}
	err = s.DB.QueryRowContext(ctx, `
		SELECT created_at FROM waitlist WHERE email = $1`, email).Scan(&createdAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return false, time.Time{}, ErrNotFound
		}
		return false, time.Time{}, err
	}
	return false, createdAt, nil
}

func (s *Store) GetWaitlist(ctx context.Context, email string) (normalized string, createdAt time.Time, err error) {
	email, err = normalizeWaitlistEmail(email)
	if err != nil {
		return "", time.Time{}, err
	}
	err = s.DB.QueryRowContext(ctx, `
		SELECT email, created_at FROM waitlist WHERE email = $1`, email).Scan(&normalized, &createdAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", time.Time{}, ErrNotFound
		}
		return "", time.Time{}, err
	}
	return normalized, createdAt, nil
}

// ListWaitlistPendingEarlyAccess returns waitlist emails that have never received the invite,
// oldest first. limit <= 0 means no limit.
func (s *Store) ListWaitlistPendingEarlyAccess(ctx context.Context, limit int) ([]string, error) {
	q := `
		SELECT email FROM waitlist
		WHERE early_access_invited_at IS NULL
		ORDER BY created_at ASC`
	var rows *sql.Rows
	var err error
	if limit > 0 {
		rows, err = s.DB.QueryContext(ctx, q+` LIMIT $1`, limit)
	} else {
		rows, err = s.DB.QueryContext(ctx, q)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var emails []string
	for rows.Next() {
		var email string
		if err := rows.Scan(&email); err != nil {
			return nil, err
		}
		emails = append(emails, email)
	}
	return emails, rows.Err()
}

func (s *Store) MarkWaitlistEarlyAccessInvited(ctx context.Context, email string) error {
	email, err := normalizeWaitlistEmail(email)
	if err != nil {
		return err
	}
	res, err := s.DB.ExecContext(ctx, `
		UPDATE waitlist
		SET early_access_invited_at = now()
		WHERE email = $1 AND early_access_invited_at IS NULL`, email)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

func nullStr(s string) any {
	if s == "" {
		return nil
	}
	return s
}

func mustJSON(v any) []byte {
	b, _ := json.Marshal(v)
	return b
}

const Early50GrantLimit = 50

// early50LockKey serializes slot claims so concurrent signups cannot exceed Early50GrantLimit.
const early50LockKey int64 = 5050501

// CountEarly50Grants returns how many users have been issued the EARLY50 registration coupon.
func (s *Store) CountEarly50Grants(ctx context.Context) (int, error) {
	var n int
	if err := s.DB.QueryRowContext(ctx, `SELECT COUNT(*) FROM early50_grants`).Scan(&n); err != nil {
		return 0, err
	}
	return n, nil
}

// ClaimEarly50Grant atomically reserves one of the first `limit` EARLY50 coupon slots for a newly
// registered user. Returns granted=false once all slots are taken or if the user/email already has one.
func (s *Store) ClaimEarly50Grant(ctx context.Context, userID, rawEmail string, limit int) (granted bool, claimed int, err error) {
	if limit <= 0 {
		limit = Early50GrantLimit
	}
	addr := strings.ToLower(strings.TrimSpace(rawEmail))
	if userID == "" || addr == "" {
		return false, 0, nil
	}
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return false, 0, err
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := tx.ExecContext(ctx, `SELECT pg_advisory_xact_lock($1)`, early50LockKey); err != nil {
		return false, 0, err
	}
	var count int
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM early50_grants`).Scan(&count); err != nil {
		return false, 0, err
	}
	if count >= limit {
		return false, count, nil
	}
	res, err := tx.ExecContext(ctx, `
		INSERT INTO early50_grants (user_id, email)
		VALUES ($1, $2)
		ON CONFLICT DO NOTHING`, userID, addr)
	if err != nil {
		return false, 0, err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return false, 0, err
	}
	if err := tx.Commit(); err != nil {
		return false, 0, err
	}
	if n == 0 {
		return false, count, nil
	}
	return true, count + 1, nil
}
