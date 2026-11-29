package application

import "strings"

// PlanLimits mirrors PRD pricing plus seat defaults for M1 team invites.
// Zero means unlimited.
type PlanLimits struct {
	MaxProjects        int
	ReportsPerMonth    int
	MaxSeats           int
	MaxReposPerProject int
}

func LimitsForPlan(plan string) PlanLimits {
	switch strings.ToLower(strings.TrimSpace(plan)) {
	case "indie":
		return PlanLimits{MaxProjects: 3, ReportsPerMonth: 1000, MaxSeats: 2, MaxReposPerProject: 5}
	case "studio":
		return PlanLimits{MaxProjects: 0, ReportsPerMonth: 10000, MaxSeats: 5, MaxReposPerProject: 10}
	case "business":
		return PlanLimits{MaxProjects: 0, ReportsPerMonth: 0, MaxSeats: 0, MaxReposPerProject: 0}
	default:
		return PlanLimits{MaxProjects: 1, ReportsPerMonth: 50, MaxSeats: 1, MaxReposPerProject: 3}
	}
}

// ReplayAllowed is true for Studio and Business (F11 session replay).
func ReplayAllowed(plan string) bool {
	switch NormalizePlan(plan) {
	case "studio", "business":
		return true
	default:
		return false
	}
}

// ReplayRetentionDays returns how long uploaded replays are kept. Zero means no replay storage.
func ReplayRetentionDays(plan string) int {
	switch NormalizePlan(plan) {
	case "studio":
		return 7
	case "business":
		return 30
	default:
		return 0
	}
}

func ValidPlan(plan string) bool {
	switch strings.ToLower(strings.TrimSpace(plan)) {
	case "free", "indie", "studio", "business":
		return true
	default:
		return false
	}
}

func NormalizePlan(plan string) string {
	p := strings.ToLower(strings.TrimSpace(plan))
	if !ValidPlan(p) {
		return "free"
	}
	return p
}

func ValidInviteRole(role string) bool {
	switch strings.ToLower(strings.TrimSpace(role)) {
	case "member", "viewer":
		return true
	default:
		return false
	}
}

func (l PlanLimits) ProjectLimitReached(used int) bool {
	if l.MaxProjects == 0 {
		return false
	}
	return used >= l.MaxProjects
}

func (l PlanLimits) ReportQuotaExceeded(used int) bool {
	if l.ReportsPerMonth == 0 {
		return false
	}
	return used >= l.ReportsPerMonth
}

func (l PlanLimits) SeatLimitReached(used int) bool {
	if l.MaxSeats == 0 {
		return false
	}
	return used >= l.MaxSeats
}

func (l PlanLimits) RepoLimitReached(used int) bool {
	if l.MaxReposPerProject == 0 {
		return false
	}
	return used >= l.MaxReposPerProject
}

// planRank orders plans so "needs at least X" checks stay in one place.
func planRank(plan string) int {
	switch NormalizePlan(plan) {
	case "indie":
		return 1
	case "studio":
		return 2
	case "business":
		return 3
	default:
		return 0
	}
}

// PlanAtLeast reports whether plan is min or higher.
func PlanAtLeast(plan, min string) bool {
	return planRank(plan) >= planRank(min)
}

// RequiredPlanForIntegration is the lowest plan that may connect or use a provider
// (pricing update P2, US-64, US-69). Sentry, PostHog, Webhooks and the GitHub App
// stay on every plan.
func RequiredPlanForIntegration(provider string) string {
	switch strings.ToLower(strings.TrimSpace(provider)) {
	case "slack", "github_issues":
		return "indie"
	case "linear", "jira":
		return "studio"
	default:
		return "free"
	}
}

// IntegrationAllowed reports whether plan may connect or use provider.
func IntegrationAllowed(plan, provider string) bool {
	return PlanAtLeast(plan, RequiredPlanForIntegration(provider))
}

// BoardAllowed reports whether plan may publish ideas to the public board (Indie and up).
func BoardAllowed(plan string) bool {
	return PlanAtLeast(plan, "indie")
}

// SelfServePlanAllowed reports whether a plan can be picked from Billing.
// Business is hidden until M6 (D-22); orgs already on Business keep it.
func SelfServePlanAllowed(plan string) bool {
	switch strings.ToLower(strings.TrimSpace(plan)) {
	case "free", "indie", "studio":
		return true
	default:
		return false
	}
}

// AutoprModelTier holds the plan-scaled LLM model and per-run cost cap (in cents).
// Higher subscription plans unlock stronger, higher-budget reasoning models via the LLM router.
type AutoprModelTier struct {
	Plan         string `json:"plan"`
	TierLabel    string `json:"tier_label"`
	Model        string `json:"model"`
	CostCapCents int    `json:"cost_cap_cents"`
	DefaultCents int    `json:"default_cents"`
}

type AutoprRouterModels struct {
	IndieModel    string
	StudioModel   string
	BusinessModel string
}

// AutoprTierForPlan selects the LLM router model and cost cap based on the workspace's subscription plan.
func AutoprTierForPlan(plan string, models AutoprRouterModels) AutoprModelTier {
	indie := strings.TrimSpace(models.IndieModel)
	if indie == "" {
		indie = "claude-3-5-haiku-latest"
	}
	studio := strings.TrimSpace(models.StudioModel)
	if studio == "" {
		studio = "claude-sonnet-4-5"
	}
	business := strings.TrimSpace(models.BusinessModel)
	if business == "" {
		business = "claude-opus-4-5"
	}
	switch NormalizePlan(plan) {
	case "business":
		return AutoprModelTier{
			Plan:         "business",
			TierLabel:    "Flagship Reasoning (Business)",
			Model:        business,
			CostCapCents: 500, // $5.00 cap
			DefaultCents: 120, // $1.20 default estimate
		}
	case "studio":
		return AutoprModelTier{
			Plan:         "studio",
			TierLabel:    "Pro Coding (Studio)",
			Model:        studio,
			CostCapCents: 200, // $2.00 cap
			DefaultCents: 50,  // $0.50 default estimate
		}
	default:
		return AutoprModelTier{
			Plan:         "indie",
			TierLabel:    "Standard Fast (Indie)",
			Model:        indie,
			CostCapCents: 75, // $0.75 cap
			DefaultCents: 20, // $0.20 default estimate
		}
	}
}
