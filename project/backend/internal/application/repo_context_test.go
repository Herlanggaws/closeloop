package application

import (
	"testing"
)

func TestComputeCodeEmbeddingAndCosine(t *testing.T) {
	vBilling := ComputeCodeEmbedding("src/app/settings/billing/page.tsx route /settings/billing Stripe checkout subscription")
	vQuery := ComputeCodeEmbedding("billing page checkout subscription button broken")
	vUnrelated := ComputeCodeEmbedding("internal/infrastructure/email/smtp.go send welcome email template")

	simRelevant := CosineSimilarity(vBilling, vQuery)
	simUnrelated := CosineSimilarity(vBilling, vUnrelated)
	if simRelevant <= simUnrelated || simRelevant <= 0.15 {
		t.Fatalf("expected relevant similarity (%.3f) > unrelated (%.3f)", simRelevant, simUnrelated)
	}
}

func TestIsFileOffLimits(t *testing.T) {
	off := []string{"billing", "migrations", "auth"}
	if blocked, rule := IsFileOffLimits("src/app/settings/billing/page.tsx", off, ""); !blocked || rule != "Billing & Payments" {
		t.Fatalf("expected billing file blocked, got %v %q", blocked, rule)
	}
	if blocked, rule := IsFileOffLimits("db/migrations/028_repo_context.sql", off, ""); !blocked || rule != "Database Migrations" {
		t.Fatalf("expected migration file blocked, got %v %q", blocked, rule)
	}
	if blocked, rule := IsFileOffLimits("src/legacy/vault/keys.ts", off, "legacy/vault, internal/crypto"); !blocked {
		t.Fatalf("expected custom off-limits file blocked, got %v %q", blocked, rule)
	}
	if blocked, _ := IsFileOffLimits("src/components/FeedbackButton.tsx", off, "legacy/vault"); blocked {
		t.Fatalf("expected normal UI component to be allowed")
	}
}

