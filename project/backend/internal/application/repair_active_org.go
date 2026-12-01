package application

import (
	"context"
	"database/sql"
	"fmt"
)

// ActiveOrgOrphan is a user whose active_org_id is missing or invalid
// but who still belongs to at least one organization.
type ActiveOrgOrphan struct {
	UserID        string
	Email         string
	ActiveOrgID   sql.NullString
	ChosenOrgID   string
	ChosenOrgName string
}

// ActiveOrgNoMembership is a user with no memberships at all.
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
	Orphans            int
	Repaired           int
	ListedNoMembership int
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

// ListActiveOrgOrphans returns users with memberships whose active_org_id is
// null, points at a missing org, or is not covered by a membership. ChosenOrgID
// is the membership org with the latest join (invite accepted_at, else org created_at).
func (s *Store) ListActiveOrgOrphans(ctx context.Context) ([]ActiveOrgOrphan, error) {
	rows, err := s.DB.QueryContext(ctx, `
		SELECT u.id, u.email, u.active_org_id, pick.org_id, pick.org_name
		FROM users u
		JOIN LATERAL (
			SELECT m.org_id, o.name AS org_name
			FROM memberships m
			JOIN organizations o ON o.id = m.org_id
			WHERE m.user_id = u.id
			ORDER BY COALESCE(
				(SELECT MAX(i.accepted_at) FROM invites i
				 WHERE i.org_id = m.org_id
				   AND lower(i.email) = lower(u.email)
				   AND i.accepted_at IS NOT NULL),
				o.created_at
			) DESC, o.id
			LIMIT 1
		) pick ON true
		WHERE u.active_org_id IS NULL
		   OR NOT EXISTS (SELECT 1 FROM organizations o WHERE o.id = u.active_org_id)
		   OR NOT EXISTS (
				SELECT 1 FROM memberships m
				WHERE m.user_id = u.id AND m.org_id = u.active_org_id
		   )
		ORDER BY u.email, u.id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []ActiveOrgOrphan
	for rows.Next() {
		var row ActiveOrgOrphan
		if err := rows.Scan(&row.UserID, &row.Email, &row.ActiveOrgID, &row.ChosenOrgID, &row.ChosenOrgName); err != nil {
			return nil, err
		}
		out = append(out, row)
	}
	return out, rows.Err()
}

// ListUsersWithoutMembership returns users who have no memberships.
func (s *Store) ListUsersWithoutMembership(ctx context.Context) ([]ActiveOrgNoMembership, error) {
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

func (s *Store) SetUserActiveOrgID(ctx context.Context, userID, orgID string) error {
	res, err := s.DB.ExecContext(ctx, `
		UPDATE users SET active_org_id=$2
		WHERE id=$1 AND EXISTS(SELECT 1 FROM memberships WHERE org_id=$2 AND user_id=$1)`,
		userID, orgID)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return fmt.Errorf("no membership for user=%s org=%s", userID, orgID)
	}
	return nil
}

// Run lists orphans and users without memberships. With Apply it writes active_org_id.
func (r RepairActiveOrg) Run(ctx context.Context) (RepairActiveOrgResult, error) {
	orphans, err := r.Store.ListActiveOrgOrphans(ctx)
	if err != nil {
		return RepairActiveOrgResult{}, err
	}
	noMembership, err := r.Store.ListUsersWithoutMembership(ctx)
	if err != nil {
		return RepairActiveOrgResult{}, err
	}

	result := RepairActiveOrgResult{
		Orphans:            len(orphans),
		ListedNoMembership: len(noMembership),
	}

	for _, row := range orphans {
		r.logf("orphan user=%s email=%q active_org_id=%s -> %s (%q)\n",
			row.UserID, row.Email, nullOrg(row.ActiveOrgID), row.ChosenOrgID, row.ChosenOrgName)
	}
	for _, row := range noMembership {
		r.logf("no-membership user=%s email=%q active_org_id=%s\n",
			row.UserID, row.Email, nullOrg(row.ActiveOrgID))
	}

	if !r.Apply {
		r.logf("dry-run: %d orphan(s), %d user(s) with no membership (pass --apply to write)\n",
			result.Orphans, result.ListedNoMembership)
		return result, nil
	}

	for _, row := range orphans {
		if err := r.Store.SetUserActiveOrgID(ctx, row.UserID, row.ChosenOrgID); err != nil {
			return result, fmt.Errorf("repair user=%s: %w", row.UserID, err)
		}
		result.Repaired++
		r.logf("repaired user=%s -> %s\n", row.UserID, row.ChosenOrgID)
	}

	r.logf("done: orphans=%d repaired=%d listed_no_membership=%d\n",
		result.Orphans, result.Repaired, result.ListedNoMembership)
	return result, nil
}
