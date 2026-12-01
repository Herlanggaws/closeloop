package application

import (
	"context"
	"database/sql"
	"fmt"
	"net/url"
	"strings"
)

const migration027Needed = "migration 027_active_org.sql is not applied (users.active_org_id column missing); run server migrate or apply goose migrations first"

// ActiveOrgLostPersonal is a member of at least one workspace but owns none
// (e.g. invitee whose personal org was deleted before PR #59).
type ActiveOrgLostPersonal struct {
	UserID      string
	Email       string
	Name        string
	ActiveOrgID sql.NullString
}

// ActiveOrgStale is a user whose active_org_id points at a workspace they no longer belong to.
type ActiveOrgStale struct {
	UserID      string
	Email       string
	ActiveOrgID string
}

// ActiveOrgNoMembership is a user with no memberships.
type ActiveOrgNoMembership struct {
	UserID      string
	Email       string
	ActiveOrgID sql.NullString
}

type RepairActiveOrg struct {
	Store  *Store
	Apply  bool
	Printf func(format string, args ...any)
}

type RepairActiveOrgResult struct {
	LostPersonalListed int
	StaleActiveListed  int
	ListedNoMembership int
	RestoredPersonal   int
	ClearedStaleActive int
}

// ActiveOrgMigrationOK returns whether users.active_org_id exists (migration 027).
func ActiveOrgMigrationOK(ctx context.Context, db *sql.DB) (bool, error) {
	var exists bool
	err := db.QueryRowContext(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM information_schema.columns
			WHERE table_schema = 'public'
			  AND table_name = 'users'
			  AND column_name = 'active_org_id'
		)`).Scan(&exists)
	return exists, err
}

// DatabaseTarget returns host and dbname for logging (no credentials).
func DatabaseTarget(databaseURL string) (host, dbname string) {
	u, err := url.Parse(databaseURL)
	if err != nil {
		return "unknown", "unknown"
	}
	host = u.Host
	if h, _, ok := strings.Cut(u.Host, ":"); ok && u.Scheme != "unix" {
		host = h
	}
	dbname = strings.TrimPrefix(u.Path, "/")
	if dbname == "" {
		dbname = "unknown"
	}
	return host, dbname
}

func (r RepairActiveOrg) logf(format string, args ...any) {
	if r.Printf != nil {
		r.Printf(format, args...)
	}
}

func nullOrg(id sql.NullString) string {
	if !id.Valid {
		return "-"
	}
	return id.String
}

func (s *Store) listLostPersonalWorkspaces(ctx context.Context) ([]ActiveOrgLostPersonal, error) {
	rows, err := s.DB.QueryContext(ctx, `
		SELECT u.id, u.email, u.name, u.active_org_id
		FROM users u
		WHERE EXISTS (SELECT 1 FROM memberships m WHERE m.user_id = u.id)
		  AND NOT EXISTS (
				SELECT 1 FROM memberships m
				WHERE m.user_id = u.id AND m.role = 'owner')
		ORDER BY u.email, u.id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []ActiveOrgLostPersonal
	for rows.Next() {
		var row ActiveOrgLostPersonal
		if err := rows.Scan(&row.UserID, &row.Email, &row.Name, &row.ActiveOrgID); err != nil {
			return nil, err
		}
		out = append(out, row)
	}
	return out, rows.Err()
}

func (s *Store) listStaleActiveOrgs(ctx context.Context) ([]ActiveOrgStale, error) {
	rows, err := s.DB.QueryContext(ctx, `
		SELECT u.id, u.email, u.active_org_id
		FROM users u
		WHERE u.active_org_id IS NOT NULL
		  AND NOT EXISTS (
				SELECT 1 FROM memberships m
				WHERE m.user_id = u.id AND m.org_id = u.active_org_id)
		ORDER BY u.email, u.id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []ActiveOrgStale
	for rows.Next() {
		var row ActiveOrgStale
		if err := rows.Scan(&row.UserID, &row.Email, &row.ActiveOrgID); err != nil {
			return nil, err
		}
		out = append(out, row)
	}
	return out, rows.Err()
}

func (s *Store) listUsersWithoutMembership(ctx context.Context) ([]ActiveOrgNoMembership, error) {
	rows, err := s.DB.QueryContext(ctx, `
		SELECT u.id, u.email, u.active_org_id
		FROM users u
		WHERE NOT EXISTS (SELECT 1 FROM memberships m WHERE m.user_id = u.id)
		ORDER BY u.email, u.id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []ActiveOrgNoMembership
	for rows.Next() {
		var row ActiveOrgNoMembership
		if err := rows.Scan(&row.UserID, &row.Email, &row.ActiveOrgID); err != nil {
			return nil, err
		}
		out = append(out, row)
	}
	return out, rows.Err()
}

func applyRepairActiveOrg(ctx context.Context, s *Store, lost []ActiveOrgLostPersonal, stale []ActiveOrgStale) (restored, cleared int, err error) {
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return 0, 0, err
	}
	defer tx.Rollback()

	for _, row := range lost {
		if _, err := createOwnedFreeOrg(ctx, tx, row.UserID, row.Name); err != nil {
			return restored, cleared, fmt.Errorf("restore personal org user=%s: %w", row.UserID, err)
		}
		restored++
	}
	for _, row := range stale {
		res, err := tx.ExecContext(ctx, `
			UPDATE users SET active_org_id = NULL
			WHERE id = $1 AND active_org_id = $2`, row.UserID, row.ActiveOrgID)
		if err != nil {
			return restored, cleared, fmt.Errorf("clear stale active_org user=%s: %w", row.UserID, err)
		}
		n, _ := res.RowsAffected()
		if n == 1 {
			cleared++
		}
	}
	if err := tx.Commit(); err != nil {
		return restored, cleared, err
	}
	return restored, cleared, nil
}

// Run inspects lost personal workspaces, stale active_org_id values, and users without memberships.
func (r RepairActiveOrg) Run(ctx context.Context) (RepairActiveOrgResult, error) {
	ok, err := ActiveOrgMigrationOK(ctx, r.Store.DB)
	if err != nil {
		return RepairActiveOrgResult{}, err
	}
	if !ok {
		return RepairActiveOrgResult{}, fmt.Errorf("%s", migration027Needed)
	}

	lost, err := r.Store.listLostPersonalWorkspaces(ctx)
	if err != nil {
		return RepairActiveOrgResult{}, err
	}
	stale, err := r.Store.listStaleActiveOrgs(ctx)
	if err != nil {
		return RepairActiveOrgResult{}, err
	}
	noMembership, err := r.Store.listUsersWithoutMembership(ctx)
	if err != nil {
		return RepairActiveOrgResult{}, err
	}

	result := RepairActiveOrgResult{
		LostPersonalListed: len(lost),
		StaleActiveListed:  len(stale),
		ListedNoMembership: len(noMembership),
	}

	for _, row := range lost {
		r.logf("lost-personal-workspace user=%s email=%q active_org_id=%s (would create Free org)\n",
			row.UserID, row.Email, nullOrg(row.ActiveOrgID))
	}
	for _, row := range stale {
		r.logf("stale active_org user=%s email=%q active_org_id=%s -> NULL\n",
			row.UserID, row.Email, row.ActiveOrgID)
	}
	for _, row := range noMembership {
		r.logf("no-membership user=%s email=%q active_org_id=%s\n",
			row.UserID, row.Email, nullOrg(row.ActiveOrgID))
	}

	if !r.Apply {
		r.logf("dry-run: lost_personal=%d stale_active=%d no_membership=%d (pass --apply to write)\n",
			result.LostPersonalListed, result.StaleActiveListed, result.ListedNoMembership)
		return result, nil
	}

	result.RestoredPersonal, result.ClearedStaleActive, err = applyRepairActiveOrg(ctx, r.Store, lost, stale)
	if err != nil {
		return result, err
	}

	for _, row := range lost {
		r.logf("restored personal org for user=%s\n", row.UserID)
	}
	for _, row := range stale {
		r.logf("cleared stale active_org for user=%s\n", row.UserID)
	}

	r.logf("done: restored_personal=%d cleared_stale=%d listed_no_membership=%d\n",
		result.RestoredPersonal, result.ClearedStaleActive, result.ListedNoMembership)
	return result, nil
}
