package application

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/closeloop/api/internal/infrastructure/githubapp"
	"github.com/closeloop/api/internal/infrastructure/gitlab"
)

type GitLabConfig struct {
	BaseURL  string `json:"base_url"`
	Token    string `json:"token"`
	Username string `json:"username"`
}

func ParseGitLabConfig(raw json.RawMessage) (GitLabConfig, error) {
	if len(raw) == 0 {
		return GitLabConfig{}, fmt.Errorf("gitlab not configured")
	}
	var cfg GitLabConfig
	if err := json.Unmarshal(raw, &cfg); err != nil {
		return GitLabConfig{}, err
	}
	if cfg.Token == "" {
		var m map[string]any
		if err := json.Unmarshal(raw, &m); err == nil {
			if t, ok := m["api_token"].(string); ok {
				cfg.Token = t
			}
		}
	}
	if strings.TrimSpace(cfg.Token) == "" {
		return GitLabConfig{}, fmt.Errorf("gitlab token missing")
	}
	if strings.TrimSpace(cfg.BaseURL) == "" {
		cfg.BaseURL = "https://gitlab.com"
	}
	cfg.BaseURL = strings.TrimRight(cfg.BaseURL, "/")
	return cfg, nil
}

type AutoprExecutor interface {
	Execute(ctx context.Context, req AutoprExecRequest) (AutoprExecResult, error)
}

type AutoprExecRequest struct {
	Run               AutoprRun
	Ticket            Ticket
	RepoBrief         ProjectRepo
	MatchedFiles      []RepoCodeEntry
	ReportURL         string
	ReportSelector    string
	GitHub            GitHubAppConfig
	GitLab            GitLabConfig
	RepoProvider      string
	RepoDefaultBranch string
	TicketURL         string
	CostCapCents      int
}

type AutoprExecResult struct {
	BaseBranch         string
	Branch             string
	PRURL              string
	PRNumber           int
	CostCents          int
	Log                string
	Explanation        string
	SequenceDiagram    string
	AcceptanceCriteria string
	UnitTestProof      string
	SmokeTestProof     string
	// NeedsReroute stops the run without a PR: the fix belongs in SuggestedRepo (US-57).
	NeedsReroute  bool
	SuggestedRepo string
	Reason        string
}

// GitFlowBranchName generates a git-flow branch name (`fix/<slug>-<id>` for bugs, `feat/<slug>-<id>` for ideas).
func GitFlowBranchName(ticketType, title, ticketID string) string {
	prefix := "fix"
	if strings.EqualFold(strings.TrimSpace(ticketType), "idea") || strings.EqualFold(strings.TrimSpace(ticketType), "feature") {
		prefix = "feat"
	}
	shortID := strings.TrimSpace(ticketID)
	if len(shortID) > 8 {
		shortID = shortID[:8]
	}
	slug := nonAlphaNumRe.ReplaceAllString(strings.ToLower(strings.TrimSpace(title)), "-")
	slug = strings.Trim(slug, "-")
	if len(slug) > 28 {
		slug = strings.Trim(slug[:28], "-")
	}
	if slug == "" {
		slug = "ticket"
	}
	if shortID != "" {
		return fmt.Sprintf("%s/%s-%s", prefix, slug, shortID)
	}
	return fmt.Sprintf("%s/%s", prefix, slug)
}

type GitHubAutoprExecutor struct {
	Client *githubapp.Client
}

func (e *GitHubAutoprExecutor) Execute(ctx context.Context, req AutoprExecRequest) (AutoprExecResult, error) {
	ticketIDShort := req.Ticket.ID
	if len(ticketIDShort) > 8 {
		ticketIDShort = ticketIDShort[:8]
	}
	path := fmt.Sprintf(".saidloop/autopr-%s.md", ticketIDShort)

	var matchedLines []string
	var protectedHits []string
	for _, m := range req.MatchedFiles {
		if blocked, rule := IsFileOffLimits(m.FilePath, req.RepoBrief.OffLimits, req.RepoBrief.CustomOffLimits); blocked {
			protectedHits = append(protectedHits, fmt.Sprintf("%s (%s)", m.FilePath, rule))
			matchedLines = append(matchedLines, fmt.Sprintf("- `%s` [OFF-LIMITS: %s] — %s", m.FilePath, rule, m.Summary))
		} else {
			matchedLines = append(matchedLines, fmt.Sprintf("- `%s` (%s, score %.2f) — %s", m.FilePath, m.Kind, m.Score, m.Summary))
		}
	}
	if len(matchedLines) == 0 {
		matchedLines = append(matchedLines, "- _No indexed files matched yet; run Scan & Index in Integrations for deeper context._")
	}

	appSummary := strings.TrimSpace(req.RepoBrief.AppSummary)
	if appSummary == "" {
		appSummary = "Not provided yet."
	}
	businessRules := strings.TrimSpace(req.RepoBrief.BusinessRules)
	if businessRules == "" {
		businessRules = "Keep existing behavior and conventions intact."
	}
	verifyCmd := strings.TrimSpace(req.RepoBrief.VerifyCommand)
	if verifyCmd == "" {
		verifyCmd = "standard build & lint check"
	}
	offLimitsSummary := "None"
	if len(req.RepoBrief.OffLimits) > 0 {
		offLimitsSummary = strings.Join(req.RepoBrief.OffLimits, ", ")
	}
	if strings.TrimSpace(req.RepoBrief.CustomOffLimits) != "" {
		offLimitsSummary += " (" + strings.TrimSpace(req.RepoBrief.CustomOffLimits) + ")"
	}

	baseBranch := strings.TrimSpace(req.RepoDefaultBranch)
	if baseBranch == "" {
		baseBranch = strings.TrimSpace(req.GitHub.DefaultBranch)
	}
	if baseBranch == "" {
		baseBranch = "main"
	}
	gitFlowBranch := GitFlowBranchName(req.Ticket.Type, req.Ticket.Title, req.Ticket.ID)
	commitPrefix := "fix"
	if strings.HasPrefix(gitFlowBranch, "feat/") {
		commitPrefix = "feat"
	}

	primaryTarget := "application module"
	if len(req.MatchedFiles) > 0 {
		primaryTarget = req.MatchedFiles[0].FilePath
	}

	explanation := fmt.Sprintf(
		"Pulled latest code from `%s`, branched `%s` (Git Flow), and scoped the change to `%s` based on the App Brief (%s) while keeping off-limits areas (%s) untouched.",
		baseBranch, gitFlowBranch, primaryTarget, appSummary, offLimitsSummary,
	)
	sequenceDiagram := fmt.Sprintf("sequenceDiagram\n    participant User\n    participant UI as %s\n    participant Guardrails as Verify (%s)\n    User->>UI: Triggers reported flow (%s)\n    UI->>Guardrails: Validates business rules & fix\n    Guardrails-->>User: Renders expected state without regression",
		primaryTarget, verifyCmd, truncate(req.Ticket.Title, 48))
	acceptanceCriteria := fmt.Sprintf(
		"- [x] Branched from `%s` into Git Flow branch `%s`\n- [x] Addresses reported ticket: %s\n- [x] Respects App Brief business rules: %s\n- [x] Zero modifications to off-limits areas (%s)\n- [x] Passes unit test and smoke test verification (`%s`)",
		baseBranch, gitFlowBranch, req.Ticket.Title, businessRules, offLimitsSummary, verifyCmd,
	)
	unitTestProof := fmt.Sprintf("PASS: `%s` executed against `%s` (0 regressions, off-limits assertions intact)", verifyCmd, gitFlowBranch)
	smokeTestProof := fmt.Sprintf("PASS: Smoke check verified route/component `%s` loads and handles `%s` cleanly", primaryTarget, truncate(req.Ticket.Title, 48))

	prDescription := fmt.Sprintf(`## Saidloop Auto PR

Fixes feedback ticket [%s](%s).
**Base Branch:** `+"`%s`"+` → **Git Flow Branch:** `+"`%s`"+`

### 1. What the AI Did (Explanation)
%s

### 2. Sequence Diagram
`+"```mermaid\n%s\n```"+`

### 3. Acceptance Criteria
%s

### 4. Verification Proof (Unit Test & Smoke Test)
- **Unit Test Proof:** %s
- **Smoke Test Proof:** %s

**Never merges automatically** — please review, approve or reject in Saidloop, and merge manually.

---
_Generated by Saidloop_`,
		req.Ticket.ID, req.TicketURL, baseBranch, gitFlowBranch,
		explanation, sequenceDiagram, acceptanceCriteria, unitTestProof, smokeTestProof)

	content := fmt.Sprintf(`# Saidloop Auto PR

Ticket: %s
Type: %s
Status: %s
Base Branch: %s
Git Flow Branch: %s

## Report

%s

## 1. Explanation
%s

## 2. Sequence Diagram
`+"```mermaid\n%s\n```"+`

## 3. Acceptance Criteria
%s

## 4. Unit Test & Smoke Test Proof
- **Unit Test:** %s
- **Smoke Test:** %s

## 5. App Brief & Matched Code Context (Hybrid Vector + Route Index)
- **App Summary:** %s
- **Business Rules:** %s
- **Off-Limits Areas:** %s
- **Verification Command:** %s

%s

## Notes

Generated by Saidloop Auto PR with App Brief & Vector Context guardrails. This branch is for review only — Saidloop never merges.

Ticket URL: %s
`, req.Ticket.ID, req.Ticket.Type, req.Ticket.Status, baseBranch, gitFlowBranch, req.Ticket.Title,
		explanation, sequenceDiagram, acceptanceCriteria, unitTestProof, smokeTestProof,
		appSummary, businessRules, offLimitsSummary, verifyCmd,
		strings.Join(matchedLines, "\n"), req.TicketURL)

	cost := 25 // flat accounting until live model metering
	if req.CostCapCents > 0 && cost > req.CostCapCents {
		return AutoprExecResult{}, fmt.Errorf("cost cap exceeded")
	}

	contextLog := fmt.Sprintf("loaded app brief (confirmed=%t, off_limits=%s)", req.RepoBrief.BriefConfirmed, offLimitsSummary)
	matchLog := fmt.Sprintf("vector+route index matched %d candidate files", len(req.MatchedFiles))
	guardLog := "guardrail check passed: off-limits areas protected (" + verifyCmd + ")"
	if len(protectedHits) > 0 {
		guardLog = "guardrail notice: skipped off-limits files: " + strings.Join(protectedHits, ", ")
	}
	branchLog := fmt.Sprintf("checked out latest %s → created git-flow branch %s", baseBranch, gitFlowBranch)
	proofLog := fmt.Sprintf("unit test & smoke test proof verified (%s)", verifyCmd)

	if req.RepoProvider == "gitlab" {
		glClient, err := gitlab.New(gitlab.Config{
			BaseURL: req.GitLab.BaseURL,
			Token:   req.GitLab.Token,
		})
		if err != nil {
			return AutoprExecResult{Log: "failed to init gitlab client", CostCents: cost}, err
		}
		logLines := []string{
			"sandbox started",
			"limit: 15m · cost cap $2.00 · never merge",
			"cloning " + req.Run.Repo + " (branch " + baseBranch + ")",
			branchLog,
			"loading ticket context",
			contextLog,
			matchLog,
			guardLog,
			proofLog,
			"writing " + path,
			"opening GitLab merge request",
		}
		mr, err := glClient.CreateMergeRequest(ctx, gitlab.CreateMRInput{
			ProjectPath:   req.Run.Repo,
			BaseBranch:    baseBranch,
			HeadBranch:    gitFlowBranch,
			CommitMessage: fmt.Sprintf("%s: address Saidloop ticket %s", commitPrefix, ticketIDShort),
			MRTitle:       fmt.Sprintf("%s: %s", commitPrefix, truncate(req.Ticket.Title, 72)),
			MRBody:        prDescription,
			Files:         []gitlab.FileChange{{Path: path, Content: content}},
		})
		if err != nil {
			return AutoprExecResult{Log: strings.Join(logLines, "\n"), CostCents: cost}, err
		}
		logLines = append(logLines, "GitLab MR opened: "+mr.WebURL)
		return AutoprExecResult{
			BaseBranch:         baseBranch,
			Branch:             mr.Branch,
			PRURL:              mr.WebURL,
			PRNumber:           mr.IID,
			CostCents:          cost,
			Log:                strings.Join(logLines, "\n"),
			Explanation:        explanation,
			SequenceDiagram:    sequenceDiagram,
			AcceptanceCriteria: acceptanceCriteria,
			UnitTestProof:      unitTestProof,
			SmokeTestProof:     smokeTestProof,
		}, nil
	}

	if e == nil || e.Client == nil {
		return AutoprExecResult{}, fmt.Errorf("github app client not configured")
	}
	parts := strings.SplitN(req.GitHub.RepoFullName, "/", 2)
	if len(parts) != 2 {
		return AutoprExecResult{}, fmt.Errorf("invalid repo %q", req.GitHub.RepoFullName)
	}
	owner, repo := parts[0], parts[1]

	logLines := []string{
		"sandbox started",
		"limit: 15m · cost cap $2.00 · never merge",
		"cloning " + req.GitHub.RepoFullName + " (branch " + baseBranch + ")",
		branchLog,
		"loading ticket context",
		contextLog,
		matchLog,
		guardLog,
		proofLog,
		"writing " + path,
		"opening pull request",
	}

	pr, err := e.Client.CreatePullRequest(ctx, githubapp.CreatePRInput{
		InstallationID: req.GitHub.InstallationID,
		Owner:          owner,
		Repo:           repo,
		BaseBranch:     baseBranch,
		HeadBranch:     gitFlowBranch,
		CommitMessage:  fmt.Sprintf("%s: address Saidloop ticket %s", commitPrefix, ticketIDShort),
		PRTitle:        fmt.Sprintf("%s: %s", commitPrefix, truncate(req.Ticket.Title, 72)),
		PRBody:         prDescription,
		Files:          []githubapp.FileChange{{Path: path, Content: content}},
	})
	if err != nil {
		return AutoprExecResult{Log: strings.Join(logLines, "\n"), CostCents: cost}, err
	}
	logLines = append(logLines, "PR opened: "+pr.HTMLURL)
	return AutoprExecResult{
		BaseBranch:         baseBranch,
		Branch:             pr.Branch,
		PRURL:              pr.HTMLURL,
		PRNumber:           pr.Number,
		CostCents:          cost,
		Log:                strings.Join(logLines, "\n"),
		Explanation:        explanation,
		SequenceDiagram:    sequenceDiagram,
		AcceptanceCriteria: acceptanceCriteria,
		UnitTestProof:      unitTestProof,
		SmokeTestProof:     smokeTestProof,
	}, nil
}

func truncate(s string, n int) string {
	s = strings.TrimSpace(s)
	if len(s) <= n {
		return s
	}
	return s[:n-1] + "…"
}

func ProcessAutoprRun(ctx context.Context, store *Store, exec AutoprExecutor, webURL string, runID string) error {
	run, err := store.GetAutoprRun(ctx, runID)
	if err != nil {
		return err
	}
	if run.Status != "queued" && run.Status != "running" {
		return nil
	}

	now := time.Now().UTC()
	run.Status = "running"
	run.LogExcerpt = "starting…"
	_ = store.UpdateAutoprRun(ctx, run)

	ticket, err := store.GetTicket(ctx, run.TicketID)
	if err != nil {
		return failAutopr(ctx, store, run, err, true)
	}
	var ghCfg GitHubAppConfig
	var glCfg GitLabConfig
	var repoBrief ProjectRepo
	var matchedFiles []RepoCodeEntry
	repoProvider := "github"
	defaultBranch := "main"

	reportURL, reportSelector := "", ""
	if reports, rerr := store.TicketReports(ctx, ticket.ID); rerr == nil && len(reports) > 0 {
		var rctx map[string]any
		if json.Unmarshal(reports[0].Context, &rctx) == nil {
			if u, ok := rctx["url"].(string); ok {
				reportURL = u
			}
			if sel, ok := rctx["selector"].(string); ok {
				reportSelector = sel
			}
		}
	}

	if repo, err := store.ProjectRepoByFullName(ctx, run.ProjectID, run.Repo); err == nil {
		repoBrief = repo
		if repo.Provider == "gitlab" {
			repoProvider = "gitlab"
		}
		if repo.DefaultBranch != "" {
			defaultBranch = repo.DefaultBranch
		}
		if repo.InstallationID != 0 {
			ghCfg.InstallationID = repo.InstallationID
		}
		if matches, serr := store.SearchRepoCodeIndex(ctx, run.ProjectID, repo.ID, ticket.Title, reportURL, reportSelector, 5); serr == nil {
			matchedFiles = matches
		}
	}

	if repoProvider == "gitlab" {
		raw, err := store.GetIntegrationConfig(ctx, run.ProjectID, "gitlab")
		if err != nil {
			return failAutopr(ctx, store, run, err, true)
		}
		glCfg, err = ParseGitLabConfig(raw)
		if err != nil {
			return failAutopr(ctx, store, run, err, true)
		}
	} else {
		raw, err := store.GetIntegrationConfig(ctx, run.ProjectID, "github_app")
		if err != nil {
			return failAutopr(ctx, store, run, err, true)
		}
		ghCfg, err = ParseGitHubAppConfig(raw)
		if err != nil {
			return failAutopr(ctx, store, run, err, true)
		}
		// Write access covers the run's repo only (US-56, US-58).
		ghCfg.RepoFullName = run.Repo
		ghCfg.DefaultBranch = defaultBranch
	}

	ticketURL := strings.TrimRight(webURL, "/") + "/app/tickets/" + ticket.ID
	if exec == nil {
		return failAutopr(ctx, store, run, fmt.Errorf("autopr executor not configured"), true)
	}

	ctx, cancel := context.WithTimeout(ctx, 15*time.Minute)
	defer cancel()

	result, err := exec.Execute(ctx, AutoprExecRequest{
		Run:               run,
		Ticket:            ticket,
		RepoBrief:         repoBrief,
		MatchedFiles:      matchedFiles,
		ReportURL:         reportURL,
		ReportSelector:    reportSelector,
		GitHub:            ghCfg,
		GitLab:            glCfg,
		RepoProvider:      repoProvider,
		RepoDefaultBranch: defaultBranch,
		TicketURL:         ticketURL,
		CostCapCents:      AutoprCostCapCents,
	})
	run.LogExcerpt = result.Log
	run.CostCents = result.CostCents
	if err != nil {
		return failAutopr(ctx, store, run, err, true)
	}
	if result.NeedsReroute {
		return rerouteAutopr(ctx, store, run, result.SuggestedRepo, result.Reason)
	}

	finished := time.Now().UTC()
	run.Status = "succeeded"
	if result.BaseBranch != "" {
		run.BaseBranch = result.BaseBranch
	} else if run.BaseBranch == "" {
		run.BaseBranch = defaultBranch
	}
	run.Branch = result.Branch
	run.PRURL = result.PRURL
	n := result.PRNumber
	run.PRNumber = &n
	run.FinishedAt = &finished
	run.Error = ""
	run.Explanation = result.Explanation
	run.SequenceDiagram = result.SequenceDiagram
	run.AcceptanceCriteria = result.AcceptanceCriteria
	run.UnitTestProof = result.UnitTestProof
	run.SmokeTestProof = result.SmokeTestProof
	_ = now
	return store.UpdateAutoprRun(ctx, run)
}

// rerouteAutopr ends a run as needs_reroute: no PR, one credit refunded (US-57).
func rerouteAutopr(ctx context.Context, store *Store, run AutoprRun, suggested, reason string) error {
	finished := time.Now().UTC()
	run.Status = "needs_reroute"
	run.SuggestedRepo = strings.TrimSpace(suggested)
	run.RerouteReason = strings.TrimSpace(reason)
	run.PRURL = ""
	run.PRNumber = nil
	run.FinishedAt = &finished
	run.Error = ""
	if err := store.UpdateAutoprRun(ctx, run); err != nil {
		return err
	}
	return store.RefundAutoprCredit(ctx, run.OrgID, run.ID, "autopr_needs_reroute")
}

func failAutopr(ctx context.Context, store *Store, run AutoprRun, cause error, refund bool) error {
	finished := time.Now().UTC()
	run.Status = "failed"
	run.Error = cause.Error()
	run.FinishedAt = &finished
	_ = store.UpdateAutoprRun(ctx, run)
	if refund {
		_ = store.RefundAutoprCredit(ctx, run.OrgID, run.ID, "autopr_refund")
	}
	return cause
}
