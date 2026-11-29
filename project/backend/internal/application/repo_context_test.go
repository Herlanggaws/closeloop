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

func TestAutoprTierForPlanScalesBySubscription(t *testing.T) {
	models := AutoprRouterModels{
		IndieModel:    "claude-3-5-haiku-latest",
		StudioModel:   "claude-sonnet-4-5",
		BusinessModel: "claude-opus-4-5",
	}
	indie := AutoprTierForPlan("indie", models)
	studio := AutoprTierForPlan("studio", models)
	business := AutoprTierForPlan("business", models)

	if indie.Model != "claude-3-5-haiku-latest" || studio.Model != "claude-sonnet-4-5" || business.Model != "claude-opus-4-5" {
		t.Fatalf("unexpected models: indie=%s studio=%s business=%s", indie.Model, studio.Model, business.Model)
	}
	if indie.CostCapCents >= studio.CostCapCents || studio.CostCapCents >= business.CostCapCents {
		t.Fatalf("expected cost caps to scale up with plan: indie=%d studio=%d business=%d", indie.CostCapCents, studio.CostCapCents, business.CostCapCents)
	}

	// Indie can select Haiku and Sonnet, but is blocked from Claude Opus and Fable.
	if _, err := ValidateAutoprModelForPlan("indie", "claude-3-5-haiku-latest"); err != nil {
		t.Fatalf("indie should allow haiku: %v", err)
	}
	if _, err := ValidateAutoprModelForPlan("indie", "claude-sonnet-4-5"); err != nil {
		t.Fatalf("indie should allow sonnet: %v", err)
	}
	if _, err := ValidateAutoprModelForPlan("indie", "claude-opus-4-5"); err == nil {
		t.Fatal("indie must not allow claude-opus-4-5")
	}
	if _, err := ValidateAutoprModelForPlan("indie", "fable"); err == nil {
		t.Fatal("indie must not allow fable")
	}
	// Studio and Business unlock Claude Opus and Fable.
	if _, err := ValidateAutoprModelForPlan("studio", "claude-opus-4-5"); err != nil {
		t.Fatalf("studio should allow claude-opus-4-5: %v", err)
	}
	if _, err := ValidateAutoprModelForPlan("business", "fable"); err != nil {
		t.Fatalf("business should allow fable: %v", err)
	}
}

