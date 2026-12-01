package httpapi

import (
	"context"
	"database/sql"
	"fmt"
	"net/http"
	"testing"

	"github.com/closeloop/api/internal/application"
	"github.com/google/uuid"
)

func userIDFromSeed(t *testing.T, h *reportHarness, seed seededProject) string {
	t.Helper()
	code, me := h.do(http.MethodGet, "/api/me", nil, h.authHeaders(seed.AccessToken))
	if code != http.StatusOK {
		t.Fatalf("me: %d %v", code, me)
	}
	user := me["user"].(map[string]any)
	id, _ := user["id"].(string)
	if id == "" {
		t.Fatal("missing user id")
	}
	return id
}

func activeOrgID(t *testing.T, h *reportHarness, userID string) sql.NullString {
	t.Helper()
	var active sql.NullString
	if err := h.db.QueryRow(`SELECT active_org_id FROM users WHERE id=$1`, userID).Scan(&active); err != nil {
		t.Fatalf("active_org_id: %v", err)
	}
	return active
}

func tableCounts(t *testing.T, h *reportHarness) (orgs, memberships, users int) {
	t.Helper()
	if err := h.db.QueryRow(`SELECT COUNT(*) FROM organizations`).Scan(&orgs); err != nil {
		t.Fatal(err)
	}
	if err := h.db.QueryRow(`SELECT COUNT(*) FROM memberships`).Scan(&memberships); err != nil {
		t.Fatal(err)
	}
	if err := h.db.QueryRow(`SELECT COUNT(*) FROM users`).Scan(&users); err != nil {
		t.Fatal(err)
	}
	return orgs, memberships, users
}

func ownerOrgCount(t *testing.T, h *reportHarness, userID string) int {
	t.Helper()
	var n int
	if err := h.db.QueryRow(`
		SELECT COUNT(*) FROM memberships WHERE user_id=$1 AND role='owner'`, userID).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func repairRunner(h *reportHarness, apply bool) application.RepairActiveOrg {
	return application.RepairActiveOrg{Store: h.store, Apply: apply}
}

func TestRepairActiveOrg_DryRunChangesNothing(t *testing.T) {
	h := newReportHarness(t)
	ctx := context.Background()
	seed := h.seedUserProject("free")
	userID := userIDFromSeed(t, h, seed)

	if _, err := h.db.Exec(`UPDATE users SET active_org_id=NULL WHERE id=$1`, userID); err != nil {
		t.Fatal(err)
	}

	beforeOrgs, beforeMembers, beforeUsers := tableCounts(t, h)

	result, err := repairRunner(h, false).Run(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if result.LostPersonalListed != 0 || result.StaleActiveListed != 0 || result.RestoredPersonal != 0 {
		t.Fatalf("normal signup user should not be listed: %+v", result)
	}

	afterOrgs, afterMembers, afterUsers := tableCounts(t, h)
	if beforeOrgs != afterOrgs || beforeMembers != afterMembers || beforeUsers != afterUsers {
		t.Fatalf("counts changed: orgs %d→%d members %d→%d users %d→%d",
			beforeOrgs, afterOrgs, beforeMembers, afterMembers, beforeUsers, afterUsers)
	}
}

func TestRepairActiveOrg_NormalSignupNotTouchedOnApply(t *testing.T) {
	h := newReportHarness(t)
	ctx := context.Background()
	seed := h.seedUserProject("free")
	userID := userIDFromSeed(t, h, seed)

	activeBefore := activeOrgID(t, h, userID)
	orgsBefore, membersBefore, _ := tableCounts(t, h)

	result, err := repairRunner(h, true).Run(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if result.RestoredPersonal != 0 || result.ClearedStaleActive != 0 {
		t.Fatalf("result = %+v", result)
	}

	activeAfter := activeOrgID(t, h, userID)
	if activeBefore != activeAfter {
		t.Fatalf("active_org_id changed %v -> %v", activeBefore, activeAfter)
	}
	orgsAfter, membersAfter, _ := tableCounts(t, h)
	if orgsBefore != orgsAfter || membersBefore != membersAfter {
		t.Fatalf("table counts changed")
	}
}

func TestRepairActiveOrg_OwnerPlusTeamMemberNotTouched(t *testing.T) {
	h := newReportHarness(t)
	ctx := context.Background()
	owner := h.seedUserProject("studio")
	invitee := h.seedUserProject("free")
	inviteAndAccept(t, h, owner.AccessToken, invitee.Email, "member", invitee.AccessToken)

	inviteeID := userIDFromSeed(t, h, invitee)
	if _, err := h.db.Exec(`UPDATE users SET active_org_id=NULL WHERE id=$1`, inviteeID); err != nil {
		t.Fatal(err)
	}

	result, err := repairRunner(h, true).Run(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if result.RestoredPersonal != 0 || result.ClearedStaleActive != 0 {
		t.Fatalf("owner+team member must be untouched: %+v", result)
	}
	if n := ownerOrgCount(t, h, inviteeID); n != 1 {
		t.Fatalf("want 1 owned org, got %d", n)
	}
}

func TestRepairActiveOrg_InviteeLosesPersonalGetsRestored(t *testing.T) {
	h := newReportHarness(t)
	ctx := context.Background()
	owner := h.seedUserProject("studio")
	invitee := h.seedUserProject("free")
	inviteAndAccept(t, h, owner.AccessToken, invitee.Email, "member", invitee.AccessToken)

	inviteeID := userIDFromSeed(t, h, invitee)
	orgID, _, _, _ := meOrg(t, h, invitee.AccessToken)
	if orgID != owner.OrgID {
		t.Fatalf("want active workspace owner org after accept")
	}

	var personalOrgID string
	if err := h.db.QueryRow(`
		SELECT m.org_id FROM memberships m
		WHERE m.user_id=$1 AND m.role='owner'`, inviteeID).Scan(&personalOrgID); err != nil {
		t.Fatal(err)
	}
	activeBefore := activeOrgID(t, h, inviteeID)

	if _, err := h.db.Exec(`DELETE FROM organizations WHERE id=$1`, personalOrgID); err != nil {
		t.Fatal(err)
	}
	if ownerOrgCount(t, h, inviteeID) != 0 {
		t.Fatal("setup: invitee should own no org")
	}

	result, err := repairRunner(h, true).Run(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if result.RestoredPersonal != 1 {
		t.Fatalf("result = %+v", result)
	}

	if ownerOrgCount(t, h, inviteeID) != 1 {
		t.Fatal("want restored personal org")
	}
	activeAfter := activeOrgID(t, h, inviteeID)
	if activeBefore != activeAfter {
		t.Fatalf("active_org_id should be unchanged %v -> %v", activeBefore, activeAfter)
	}
}

func TestRepairActiveOrg_ClearsStaleActiveOrg(t *testing.T) {
	h := newReportHarness(t)
	ctx := context.Background()
	owner := h.seedUserProject("studio")
	invitee := h.seedUserProject("free")
	inviteAndAccept(t, h, owner.AccessToken, invitee.Email, "member", invitee.AccessToken)

	inviteeID := userIDFromSeed(t, h, invitee)
	if _, err := h.db.Exec(`UPDATE users SET active_org_id=$2 WHERE id=$1`, inviteeID, owner.OrgID); err != nil {
		t.Fatal(err)
	}
	if _, err := h.db.Exec(`DELETE FROM memberships WHERE org_id=$1 AND user_id=$2`, owner.OrgID, inviteeID); err != nil {
		t.Fatal(err)
	}

	active := activeOrgID(t, h, inviteeID)
	if !active.Valid || active.String != owner.OrgID {
		t.Fatal("setup: stale active_org_id")
	}

	result, err := repairRunner(h, true).Run(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if result.ClearedStaleActive != 1 {
		t.Fatalf("result = %+v", result)
	}

	active = activeOrgID(t, h, inviteeID)
	if active.Valid {
		t.Fatalf("want NULL active_org_id, got %s", active.String)
	}
}

func TestRepairActiveOrg_ApplyTwiceIdempotent(t *testing.T) {
	h := newReportHarness(t)
	ctx := context.Background()
	owner := h.seedUserProject("studio")
	invitee := h.seedUserProject("free")
	inviteAndAccept(t, h, owner.AccessToken, invitee.Email, "member", invitee.AccessToken)

	inviteeID := userIDFromSeed(t, h, invitee)
	var personalOrgID string
	if err := h.db.QueryRow(`
		SELECT m.org_id FROM memberships m WHERE m.user_id=$1 AND m.role='owner'`, inviteeID).
		Scan(&personalOrgID); err != nil {
		t.Fatal(err)
	}
	if _, err := h.db.Exec(`DELETE FROM organizations WHERE id=$1`, personalOrgID); err != nil {
		t.Fatal(err)
	}

	first, err := repairRunner(h, true).Run(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if first.RestoredPersonal != 1 {
		t.Fatalf("first = %+v", first)
	}

	second, err := repairRunner(h, true).Run(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if second.RestoredPersonal != 0 || second.ClearedStaleActive != 0 {
		t.Fatalf("second apply should noop: %+v", second)
	}
}

func TestRepairActiveOrg_NoMembershipListedOnly(t *testing.T) {
	h := newReportHarness(t)
	ctx := context.Background()

	lonelyEmail := fmt.Sprintf("lonely-%s@test.closeloop", uuid.NewString()[:8])
	var lonelyID string
	if err := h.db.QueryRow(
		`INSERT INTO users(email, name) VALUES ($1, 'Lonely') RETURNING id`, lonelyEmail,
	).Scan(&lonelyID); err != nil {
		t.Fatal(err)
	}

	result, err := repairRunner(h, true).Run(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if result.ListedNoMembership != 1 {
		t.Fatalf("result = %+v", result)
	}
	if result.RestoredPersonal != 0 || result.ClearedStaleActive != 0 {
		t.Fatalf("no writes for no-membership user: %+v", result)
	}
	var memberCount int
	if err := h.db.QueryRow(`SELECT COUNT(*) FROM memberships WHERE user_id=$1`, lonelyID).Scan(&memberCount); err != nil {
		t.Fatal(err)
	}
	if memberCount != 0 {
		t.Fatal("lonely user should still have no membership")
	}
}
