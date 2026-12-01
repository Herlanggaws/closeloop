package httpapi

import (
	"context"
	"database/sql"
	"fmt"
	"testing"

	"github.com/closeloop/api/internal/application"
	"github.com/google/uuid"
)

func userIDFromSeed(t *testing.T, h *reportHarness, seed seededProject) string {
	t.Helper()
	code, me := h.do("GET", "/api/me", nil, h.authHeaders(seed.AccessToken))
	if code != 200 {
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

func TestRepairActiveOrg_DryRunChangesNothing(t *testing.T) {
	h := newReportHarness(t)
	ctx := context.Background()
	seed := h.seedUserProject("free")
	userID := userIDFromSeed(t, h, seed)

	if _, err := h.db.Exec(`UPDATE users SET active_org_id=NULL WHERE id=$1`, userID); err != nil {
		t.Fatal(err)
	}

	result, err := application.RepairActiveOrg{Store: h.store}.Run(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if result.Orphans < 1 || result.Repaired != 0 {
		t.Fatalf("result = %+v", result)
	}

	active := activeOrgID(t, h, userID)
	if active.Valid {
		t.Fatalf("dry-run wrote active_org_id=%s", active.String)
	}
}

func TestRepairActiveOrg_ApplyOnlyOrphans(t *testing.T) {
	h := newReportHarness(t)
	ctx := context.Background()

	orphanSeed := h.seedUserProject("free")
	orphanID := userIDFromSeed(t, h, orphanSeed)
	if _, err := h.db.Exec(`UPDATE users SET active_org_id=NULL WHERE id=$1`, orphanID); err != nil {
		t.Fatal(err)
	}

	healthySeed := h.seedUserProject("free")
	healthyID := userIDFromSeed(t, h, healthySeed)
	if _, err := h.db.Exec(`UPDATE users SET active_org_id=$2 WHERE id=$1`, healthyID, healthySeed.OrgID); err != nil {
		t.Fatal(err)
	}

	lonelyEmail := fmt.Sprintf("lonely-%s@test.closeloop", uuid.NewString()[:8])
	var lonelyID string
	if err := h.db.QueryRow(
		`INSERT INTO users(email, name) VALUES ($1, 'Lonely') RETURNING id`, lonelyEmail,
	).Scan(&lonelyID); err != nil {
		t.Fatal(err)
	}

	result, err := application.RepairActiveOrg{Store: h.store, Apply: true}.Run(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if result.Orphans != 1 || result.Repaired != 1 || result.ListedNoMembership != 1 {
		t.Fatalf("result = %+v", result)
	}

	orphanActive := activeOrgID(t, h, orphanID)
	if !orphanActive.Valid || orphanActive.String != orphanSeed.OrgID {
		t.Fatalf("orphan active_org_id=%v want %s", orphanActive, orphanSeed.OrgID)
	}

	healthyActive := activeOrgID(t, h, healthyID)
	if !healthyActive.Valid || healthyActive.String != healthySeed.OrgID {
		t.Fatalf("healthy active_org_id=%v want %s", healthyActive, healthySeed.OrgID)
	}

	lonelyActive := activeOrgID(t, h, lonelyID)
	if lonelyActive.Valid {
		t.Fatalf("no-membership user was changed: active_org_id=%s", lonelyActive.String)
	}
}
