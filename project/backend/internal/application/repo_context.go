package application

import (
	"context"
	"encoding/json"
	"fmt"
	"hash/fnv"
	"math"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"

	"github.com/closeloop/api/internal/infrastructure/githubapp"
	"github.com/closeloop/api/internal/infrastructure/gitlab"
)

const EmbeddingDim = 64

var OffLimitPresets = []string{
	"billing",
	"migrations",
	"auth",
	"secrets",
	"ci_cd",
}

type RepoBriefInput struct {
	AppSummary      *string   `json:"app_summary"`
	BusinessRules   *string   `json:"business_rules"`
	OffLimits       *[]string `json:"off_limits"`
	CustomOffLimits *string   `json:"custom_off_limits"`
	VerifyCommand   *string   `json:"verify_command"`
	PreferredModel  *string   `json:"preferred_model"`
	BriefConfirmed  *bool     `json:"brief_confirmed"`
}

type RepoCodeEntry struct {
	ID           string    `json:"id"`
	ProjectID    string    `json:"project_id"`
	RepoID       string    `json:"repo_id"`
	FilePath     string    `json:"file_path"`
	Kind         string    `json:"kind"`
	Source       string    `json:"source"`
	RoutePattern string    `json:"route_pattern"`
	Symbols      []string  `json:"symbols"`
	Summary      string    `json:"summary"`
	Score        float64   `json:"score,omitempty"`
	Embedding    []float32 `json:"-"`
}

type UserKnowledgeInput struct {
	Title        string `json:"title"`
	Summary      string `json:"summary"`
	RoutePattern string `json:"route_pattern"`
	FilePath     string `json:"file_path"`
}

// RepoSourceFetcher abstracts listing a repository tree and reading key manifest/doc files.
type RepoSourceFetcher interface {
	ListTree(ctx context.Context, repo ProjectRepo) ([]string, error)
	ReadFile(ctx context.Context, repo ProjectRepo, filePath string) (string, error)
}

type LiveRepoSourceFetcher struct {
	Store  *Store
	GitHub *githubapp.Client
}

func (f *LiveRepoSourceFetcher) ListTree(ctx context.Context, repo ProjectRepo) ([]string, error) {
	branch := repo.DefaultBranch
	if branch == "" {
		branch = "main"
	}
	if repo.Provider == "gitlab" {
		raw, err := f.Store.GetIntegrationConfig(ctx, repo.ProjectID, "gitlab")
		if err != nil {
			return nil, err
		}
		cfg, err := ParseGitLabConfig(raw)
		if err != nil {
			return nil, err
		}
		gl, err := gitlab.New(gitlab.Config{BaseURL: cfg.BaseURL, Token: cfg.Token})
		if err != nil {
			return nil, err
		}
		return gl.ListRepoTree(ctx, repo.FullName, branch)
	}
	if f.GitHub == nil {
		return nil, fmt.Errorf("github app client not configured")
	}
	instID := repo.InstallationID
	if instID == 0 {
		if raw, err := f.Store.GetIntegrationConfig(ctx, repo.ProjectID, "github_app"); err == nil {
			if cfg, err := ParseGitHubAppConfig(raw); err == nil {
				instID = cfg.InstallationID
			}
		}
	}
	parts := strings.SplitN(repo.FullName, "/", 2)
	if len(parts) != 2 {
		return nil, fmt.Errorf("invalid github repo %q", repo.FullName)
	}
	return f.GitHub.ListRepoTree(ctx, instID, parts[0], parts[1], branch)
}

func (f *LiveRepoSourceFetcher) ReadFile(ctx context.Context, repo ProjectRepo, filePath string) (string, error) {
	branch := repo.DefaultBranch
	if branch == "" {
		branch = "main"
	}
	if repo.Provider == "gitlab" {
		raw, err := f.Store.GetIntegrationConfig(ctx, repo.ProjectID, "gitlab")
		if err != nil {
			return "", err
		}
		cfg, err := ParseGitLabConfig(raw)
		if err != nil {
			return "", err
		}
		gl, err := gitlab.New(gitlab.Config{BaseURL: cfg.BaseURL, Token: cfg.Token})
		if err != nil {
			return "", err
		}
		return gl.GetFileContent(ctx, repo.FullName, branch, filePath)
	}
	if f.GitHub == nil {
		return "", fmt.Errorf("github app client not configured")
	}
	instID := repo.InstallationID
	if instID == 0 {
		if raw, err := f.Store.GetIntegrationConfig(ctx, repo.ProjectID, "github_app"); err == nil {
			if cfg, err := ParseGitHubAppConfig(raw); err == nil {
				instID = cfg.InstallationID
			}
		}
	}
	parts := strings.SplitN(repo.FullName, "/", 2)
	if len(parts) != 2 {
		return "", fmt.Errorf("invalid github repo %q", repo.FullName)
	}
	return f.GitHub.GetFileContent(ctx, instID, parts[0], parts[1], branch, filePath)
}

// ComputeCodeEmbedding produces a normalized 64-dim feature-hashed vector (word unigrams + bigrams + char trigrams)
// for fast, dependency-free cosine similarity in Postgres alongside exact route/symbol boosts.
func ComputeCodeEmbedding(text string) []float32 {
	vec := make([]float32, EmbeddingDim)
	tokens := tokenizeForIndex(text)
	if len(tokens) == 0 {
		return vec
	}
	addFeature := func(feat string, weight float32) {
		h := fnv.New32a()
		_, _ = h.Write([]byte(feat))
		sum := h.Sum32()
		idx := int(sum % EmbeddingDim)
		sign := float32(1.0)
		if (sum>>16)&1 == 1 {
			sign = -1.0
		}
		vec[idx] += sign * weight
	}
	for i, tok := range tokens {
		addFeature("w:"+tok, 1.0)
		if i+1 < len(tokens) {
			addFeature("b:"+tok+"_"+tokens[i+1], 1.2)
		}
		if len(tok) >= 4 {
			for j := 0; j+3 <= len(tok); j++ {
				addFeature("c:"+tok[j:j+3], 0.35)
			}
		}
	}
	var norm float64
	for _, v := range vec {
		norm += float64(v * v)
	}
	if norm > 0 {
		inv := float32(1.0 / math.Sqrt(norm))
		for i := range vec {
			vec[i] *= inv
		}
	}
	return vec
}

func CosineSimilarity(a, b []float32) float64 {
	if len(a) == 0 || len(a) != len(b) {
		return 0
	}
	var dot float64
	for i := range a {
		dot += float64(a[i]) * float64(b[i])
	}
	return dot
}

var nonAlphaNumRe = regexp.MustCompile(`[^a-z0-9]+`)
var camelBoundaryRe = regexp.MustCompile(`([a-z0-9])([A-Z])`)

func tokenizeForIndex(text string) []string {
	expanded := camelBoundaryRe.ReplaceAllString(text, "$1 $2")
	lower := strings.ToLower(expanded)
	parts := nonAlphaNumRe.Split(lower, -1)
	var out []string
	for _, p := range parts {
		if len(p) >= 2 && !isStopWord(p) {
			out = append(out, p)
		}
	}
	return out
}

func isStopWord(w string) bool {
	switch w {
	case "the", "and", "for", "with", "that", "this", "from", "are", "was", "were", "have", "has":
		return true
	}
	return false
}

// UpdateRepoBrief updates the plain-English App Brief & guardrails on a connected repository.
func (s *Store) UpdateRepoBrief(ctx context.Context, projectID, repoID string, in RepoBriefInput) (ProjectRepo, error) {
	repo, err := s.GetProjectRepo(ctx, projectID, repoID)
	if err != nil {
		return ProjectRepo{}, err
	}
	if in.AppSummary != nil {
		repo.AppSummary = strings.TrimSpace(*in.AppSummary)
	}
	if in.BusinessRules != nil {
		repo.BusinessRules = strings.TrimSpace(*in.BusinessRules)
	}
	if in.OffLimits != nil {
		cleaned := make([]string, 0, len(*in.OffLimits))
		seen := map[string]bool{}
		for _, item := range *in.OffLimits {
			v := strings.ToLower(strings.TrimSpace(item))
			if v != "" && !seen[v] {
				seen[v] = true
				cleaned = append(cleaned, v)
			}
		}
		repo.OffLimits = cleaned
	}
	if in.CustomOffLimits != nil {
		repo.CustomOffLimits = strings.TrimSpace(*in.CustomOffLimits)
	}
	if in.VerifyCommand != nil {
		repo.VerifyCommand = strings.TrimSpace(*in.VerifyCommand)
	}
	if in.PreferredModel != nil {
		plan, perr := s.OrgPlanForProject(ctx, projectID)
		if perr != nil {
			return ProjectRepo{}, perr
		}
		opt, verr := ValidateAutoprModelForPlan(plan, *in.PreferredModel)
		if verr != nil {
			return ProjectRepo{}, verr
		}
		repo.PreferredModel = opt.ID
	}
	if strings.TrimSpace(repo.PreferredModel) == "" {
		repo.PreferredModel = "auto"
	}
	if in.BriefConfirmed != nil {
		repo.BriefConfirmed = *in.BriefConfirmed
	}

	_, err = s.DB.ExecContext(ctx, `
		UPDATE project_repos
		SET app_summary=$3, business_rules=$4, off_limits=$5, custom_off_limits=$6, verify_command=$7, brief_confirmed=$8, preferred_model=$9
		WHERE id=$1 AND project_id=$2`,
		repoID, projectID,
		repo.AppSummary, repo.BusinessRules, asArray(repo.OffLimits), repo.CustomOffLimits,
		repo.VerifyCommand, repo.BriefConfirmed, repo.PreferredModel,
	)
	if err != nil {
		return ProjectRepo{}, err
	}
	return s.GetProjectRepo(ctx, projectID, repoID)
}

// ScanAndIndexRepo inspects a repository's file tree and key manifest/docs, populates the vector+route index,
// and pre-fills any blank App Brief fields so non-technical users only have to review and confirm.
func (s *Store) ScanAndIndexRepo(ctx context.Context, projectID, repoID string, fetcher RepoSourceFetcher, providedFiles []string, providedDocs map[string]string) (ProjectRepo, []RepoCodeEntry, error) {
	repo, err := s.GetProjectRepo(ctx, projectID, repoID)
	if err != nil {
		return ProjectRepo{}, nil, err
	}
	_, _ = s.DB.ExecContext(ctx, `UPDATE project_repos SET index_status='indexing' WHERE id=$1`, repo.ID)

	files := providedFiles
	docs := map[string]string{}
	for k, v := range providedDocs {
		docs[k] = v
	}

	if len(files) == 0 && fetcher != nil {
		if fetched, ferr := fetcher.ListTree(ctx, repo); ferr == nil {
			files = fetched
		}
	}
	if fetcher != nil {
		for _, candidate := range []string{"README.md", "AGENTS.md", "CLAUDE.md", "package.json", "go.mod"} {
			if _, ok := docs[candidate]; ok {
				continue
			}
			if len(files) == 0 || slices.Contains(files, candidate) {
				if content, rerr := fetcher.ReadFile(ctx, repo, candidate); rerr == nil && content != "" {
					docs[candidate] = content
				}
			}
		}
	}

	// Fallback synthetic structure when running in offline/test mode without a live GitHub/GitLab tree.
	if len(files) == 0 {
		files = synthesizeDefaultTree(repo)
	}

	stack, verifyCmd := detectTechStackAndVerify(files, docs)
	entries := buildCodeIndexEntries(projectID, repo.ID, files)
	draftSummary, draftRules, draftOffLimits := draftAppBrief(repo, stack, entries, docs)

	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return ProjectRepo{}, nil, err
	}
	defer tx.Rollback()

	if _, err := tx.ExecContext(ctx, `DELETE FROM repo_code_index WHERE repo_id=$1 AND COALESCE(source, 'code')='code'`, repo.ID); err != nil {
		return ProjectRepo{}, nil, err
	}
	for _, entry := range entries {
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO repo_code_index(project_id, repo_id, file_path, kind, source, route_pattern, symbols, summary, embedding, updated_at)
			VALUES ($1,$2,$3,$4,'code',$5,$6,$7,$8,now())
			ON CONFLICT (repo_id, file_path) DO UPDATE SET
				kind=EXCLUDED.kind, route_pattern=EXCLUDED.route_pattern, symbols=EXCLUDED.symbols,
				summary=EXCLUDED.summary, embedding=EXCLUDED.embedding, updated_at=now()
			WHERE repo_code_index.source = 'code'`,
			projectID, repo.ID, entry.FilePath, entry.Kind, entry.RoutePattern,
			asArray(entry.Symbols), entry.Summary, asFloatArray(entry.Embedding),
		); err != nil {
			return ProjectRepo{}, nil, err
		}
	}

	var totalIndexed int
	_ = tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM repo_code_index WHERE repo_id=$1`, repo.ID).Scan(&totalIndexed)
	if totalIndexed == 0 {
		totalIndexed = len(entries)
	}

	// Only overwrite summary, rules, off_limits, and verify_command if the user hasn't confirmed or filled them yet.
	appSummary := repo.AppSummary
	if strings.TrimSpace(appSummary) == "" {
		appSummary = draftSummary
	}
	businessRules := repo.BusinessRules
	if strings.TrimSpace(businessRules) == "" {
		businessRules = draftRules
	}
	offLimits := repo.OffLimits
	if len(offLimits) == 0 {
		offLimits = draftOffLimits
	}
	verify := repo.VerifyCommand
	if strings.TrimSpace(verify) == "" {
		verify = verifyCmd
	}

	if _, err := tx.ExecContext(ctx, `
		UPDATE project_repos
		SET app_summary=$2, business_rules=$3, off_limits=$4, verify_command=$5, tech_stack=$6,
		    index_status='ready', indexed_files_count=$7, last_indexed_at=now()
		WHERE id=$1`,
		repo.ID, appSummary, businessRules, asArray(offLimits), verify, asArray(stack), totalIndexed,
	); err != nil {
		return ProjectRepo{}, nil, err
	}

	if err := tx.Commit(); err != nil {
		return ProjectRepo{}, nil, err
	}
	updated, err := s.GetProjectRepo(ctx, projectID, repo.ID)
	if err != nil {
		return ProjectRepo{}, nil, err
	}
	allEntries, _ := s.ListRepoCodeIndex(ctx, repo.ID, 300)
	return updated, allEntries, nil
}

// AddUserRepoKnowledge lets a user (technical or non-technical) add custom domain/feature knowledge
// to the repository's vector index. User knowledge entries are preserved across code rescans.
func (s *Store) AddUserRepoKnowledge(ctx context.Context, projectID, repoID string, in UserKnowledgeInput) (RepoCodeEntry, error) {
	repo, err := s.GetProjectRepo(ctx, projectID, repoID)
	if err != nil {
		return RepoCodeEntry{}, err
	}
	title := strings.TrimSpace(in.Title)
	summary := strings.TrimSpace(in.Summary)
	if title == "" || summary == "" {
		return RepoCodeEntry{}, fmt.Errorf("%w: title and summary are required", ErrInvalidInput)
	}
	routePattern := strings.TrimSpace(in.RoutePattern)
	filePath := strings.TrimSpace(in.FilePath)
	if filePath == "" {
		slug := nonAlphaNumRe.ReplaceAllString(strings.ToLower(title), "-")
		slug = strings.Trim(slug, "-")
		if slug == "" {
			slug = "note"
		}
		filePath = "knowledge:" + slug
	}
	symbols := []string{title}
	embedText := strings.TrimSpace(fmt.Sprintf("%s %s %s %s", title, filePath, routePattern, summary))
	vec := ComputeCodeEmbedding(embedText)

	var entry RepoCodeEntry
	var syms StringArray
	var emb FloatArray
	err = s.DB.QueryRowContext(ctx, `
		INSERT INTO repo_code_index(project_id, repo_id, file_path, kind, source, route_pattern, symbols, summary, embedding, updated_at)
		VALUES ($1,$2,$3,'knowledge','user',$4,$5,$6,$7,now())
		ON CONFLICT (repo_id, file_path) DO UPDATE SET
			kind='knowledge', source='user', route_pattern=EXCLUDED.route_pattern,
			symbols=EXCLUDED.symbols, summary=EXCLUDED.summary, embedding=EXCLUDED.embedding, updated_at=now()
		RETURNING id, project_id, repo_id, file_path, kind, source, route_pattern, symbols, summary, embedding`,
		projectID, repo.ID, filePath, routePattern, asArray(symbols), summary, asFloatArray(vec),
	).Scan(&entry.ID, &entry.ProjectID, &entry.RepoID, &entry.FilePath, &entry.Kind, &entry.Source, &entry.RoutePattern, &syms, &entry.Summary, &emb)
	if err != nil {
		return RepoCodeEntry{}, err
	}
	entry.Symbols = []string(syms)
	entry.Embedding = []float32(emb)
	_, _ = s.DB.ExecContext(ctx, `
		UPDATE project_repos SET indexed_files_count = (SELECT COUNT(*) FROM repo_code_index WHERE repo_id=$1)
		WHERE id=$1`, repo.ID)
	return entry, nil
}

// DeleteUserRepoKnowledge removes a custom user knowledge entry from the repository index.
func (s *Store) DeleteUserRepoKnowledge(ctx context.Context, projectID, repoID, entryID string) error {
	res, err := s.DB.ExecContext(ctx, `
		DELETE FROM repo_code_index
		WHERE id=$1 AND project_id=$2 AND repo_id=$3 AND source='user'`,
		entryID, projectID, repoID)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	_, _ = s.DB.ExecContext(ctx, `
		UPDATE project_repos SET indexed_files_count = (SELECT COUNT(*) FROM repo_code_index WHERE repo_id=$1)
		WHERE id=$1`, repoID)
	return nil
}

// ListRepoCodeIndex returns the indexed code and user knowledge entries for a repository.
func (s *Store) ListRepoCodeIndex(ctx context.Context, repoID string, limit int) ([]RepoCodeEntry, error) {
	if limit <= 0 {
		limit = 200
	}
	rows, err := s.DB.QueryContext(ctx, `
		SELECT id, project_id, repo_id, file_path, kind, COALESCE(source, 'code'), route_pattern, symbols, summary, embedding
		FROM repo_code_index WHERE repo_id=$1
		ORDER BY (COALESCE(source, 'code') = 'user') DESC, file_path ASC LIMIT $2`, repoID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []RepoCodeEntry{}
	for rows.Next() {
		var e RepoCodeEntry
		var syms StringArray
		var emb FloatArray
		if err := rows.Scan(&e.ID, &e.ProjectID, &e.RepoID, &e.FilePath, &e.Kind, &e.Source, &e.RoutePattern, &syms, &e.Summary, &emb); err != nil {
			return nil, err
		}
		e.Symbols = []string(syms)
		e.Embedding = []float32(emb)
		out = append(out, e)
	}
	return out, rows.Err()
}

// SearchRepoCodeIndex performs a hybrid search (Vector Cosine Similarity + URL Route match + DOM Selector/Keyword match)
// across the target repository (and optionally sibling repos if allow_cross_repo_read is enabled).
func (s *Store) SearchRepoCodeIndex(ctx context.Context, projectID, repoID, queryText, pageURL, selector string, topK int) ([]RepoCodeEntry, error) {
	if topK <= 0 {
		topK = 5
	}
	entries, err := s.ListRepoCodeIndex(ctx, repoID, 500)
	if err != nil {
		return nil, err
	}
	if len(entries) == 0 {
		return []RepoCodeEntry{}, nil
	}

	combinedQuery := strings.TrimSpace(queryText + " " + pageURL + " " + selector)
	qVec := ComputeCodeEmbedding(combinedQuery)
	qTokens := tokenizeForIndex(combinedQuery)
	urlPath := extractURLPath(pageURL)

	for i := range entries {
		vecScore := CosineSimilarity(qVec, entries[i].Embedding)
		if vecScore < 0 {
			vecScore = 0
		}
		var routeBoost float64
		if urlPath != "" && entries[i].RoutePattern != "" {
			if routeMatchesURL(entries[i].RoutePattern, urlPath) {
				routeBoost = 0.55
			}
		}
		var keywordBoost float64
		lowerSummary := strings.ToLower(entries[i].FilePath + " " + entries[i].Summary + " " + strings.Join(entries[i].Symbols, " "))
		matchedTokens := 0
		for _, tok := range qTokens {
			if strings.Contains(lowerSummary, tok) {
				matchedTokens++
			}
		}
		if len(qTokens) > 0 {
			keywordBoost = 0.35 * (float64(matchedTokens) / float64(len(qTokens)))
		}
		var userKnowledgeBoost float64
		if entries[i].Source == "user" && (matchedTokens > 0 || routeBoost > 0 || vecScore > 0.1) {
			userKnowledgeBoost = 0.25
		}
		entries[i].Score = math.Round((vecScore+routeBoost+keywordBoost+userKnowledgeBoost)*1000) / 1000
	}

	sort.Slice(entries, func(i, j int) bool {
		if entries[i].Score == entries[j].Score {
			return entries[i].FilePath < entries[j].FilePath
		}
		return entries[i].Score > entries[j].Score
	})

	if len(entries) > topK {
		entries = entries[:topK]
	}
	return entries, nil
}

// IsFileOffLimits checks whether a file path is protected by the user's plain-English Off-Limits checkboxes or custom paths.
func IsFileOffLimits(filePath string, offLimits []string, customOffLimits string) (bool, string) {
	lower := strings.ToLower(filePath)
	for _, preset := range offLimits {
		switch strings.ToLower(strings.TrimSpace(preset)) {
		case "billing":
			if strings.Contains(lower, "billing") || strings.Contains(lower, "stripe") || strings.Contains(lower, "polar") || strings.Contains(lower, "payment") || strings.Contains(lower, "checkout") {
				return true, "Billing & Payments"
			}
		case "migrations":
			if strings.Contains(lower, "migration") || strings.HasSuffix(lower, ".sql") || strings.Contains(lower, "schema.prisma") {
				return true, "Database Migrations"
			}
		case "auth":
			if strings.Contains(lower, "auth") || strings.Contains(lower, "oauth") || strings.Contains(lower, "session") || strings.Contains(lower, "permission") {
				return true, "Login & Permissions"
			}
		case "secrets":
			if strings.Contains(lower, ".env") || strings.Contains(lower, "secret") || strings.Contains(lower, "credential") {
				return true, "Environment & Secrets"
			}
		case "ci_cd":
			if strings.Contains(lower, ".github/") || strings.Contains(lower, ".gitlab-ci") || strings.Contains(lower, "dockerfile") {
				return true, "Deployment & CI/CD"
			}
		}
	}
	for _, part := range strings.FieldsFunc(customOffLimits, func(r rune) bool { return r == ',' || r == '\n' }) {
		pat := strings.ToLower(strings.TrimSpace(part))
		if pat != "" && strings.Contains(lower, pat) {
			return true, "Custom rule (" + strings.TrimSpace(part) + ")"
		}
	}
	return false, ""
}

func synthesizeDefaultTree(repo ProjectRepo) []string {
	var paths []string
	hasWeb, hasBackend, hasMobile := false, false, false
	for _, r := range repo.Routes {
		switch r.Platform {
		case "web":
			hasWeb = true
		case "backend":
			hasBackend = true
		case "ios", "android":
			hasMobile = true
		}
	}
	if !hasWeb && !hasBackend && !hasMobile {
		hasWeb = true
		hasBackend = true
	}
	if hasWeb {
		paths = append(paths,
			"src/app/page.tsx",
			"src/app/settings/billing/page.tsx",
			"src/components/Navbar.tsx",
			"src/components/FeedbackWidget.tsx",
			"package.json",
		)
	}
	if hasBackend {
		paths = append(paths,
			"internal/interfaces/http/server.go",
			"internal/application/store.go",
			"db/migrations/001_init.sql",
			"go.mod",
		)
	}
	if hasMobile {
		paths = append(paths,
			"app/screens/HomeScreen.tsx",
			"app/navigation/RootNavigator.tsx",
		)
	}
	return paths
}

func detectTechStackAndVerify(files []string, docs map[string]string) (stack []string, verifyCmd string) {
	seen := map[string]bool{}
	addStack := func(s string) {
		if !seen[s] {
			seen[s] = true
			stack = append(stack, s)
		}
	}
	hasPkgJSON := false
	hasGoMod := false
	hasPy := false
	hasSwift := false
	hasKotlin := false
	for _, f := range files {
		base := filepath.Base(f)
		ext := strings.ToLower(filepath.Ext(f))
		switch {
		case base == "package.json":
			hasPkgJSON = true
		case base == "go.mod" || ext == ".go":
			hasGoMod = true
		case base == "pyproject.toml" || base == "requirements.txt" || ext == ".py":
			hasPy = true
		case ext == ".tsx" || ext == ".ts":
			addStack("TypeScript")
		case ext == ".swift":
			hasSwift = true
		case ext == ".kt":
			hasKotlin = true
		case strings.Contains(f, "next.config"):
			addStack("Next.js")
		}
	}
	if pkgRaw, ok := docs["package.json"]; ok {
		hasPkgJSON = true
		if strings.Contains(pkgRaw, `"next"`) {
			addStack("Next.js")
		}
		if strings.Contains(pkgRaw, `"react"`) {
			addStack("React")
		}
		if strings.Contains(pkgRaw, `"tailwindcss"`) {
			addStack("Tailwind CSS")
		}
	}
	if hasPkgJSON && !seen["TypeScript"] && !seen["React"] {
		addStack("Node.js")
	}
	if hasGoMod {
		addStack("Go")
	}
	if hasPy {
		addStack("Python")
	}
	if hasSwift {
		addStack("Swift / iOS")
	}
	if hasKotlin {
		addStack("Kotlin / Android")
	}
	if len(stack) == 0 {
		addStack("Web Application")
	}

	switch {
	case hasPkgJSON && hasGoMod:
		verifyCmd = "pnpm test && pnpm build && go test ./..."
	case hasPkgJSON:
		verifyCmd = "pnpm test && pnpm build"
	case hasGoMod:
		verifyCmd = "go test ./... && golangci-lint run"
	case hasPy:
		verifyCmd = "pytest"
	default:
		verifyCmd = "build & test check"
	}
	return stack, verifyCmd
}

func buildCodeIndexEntries(projectID, repoID string, files []string) []RepoCodeEntry {
	var out []RepoCodeEntry
	for _, f := range files {
		if shouldSkipIndexFile(f) {
			continue
		}
		kind, routePattern, symbols, summary := classifyRepoFile(f)
		embedText := strings.TrimSpace(fmt.Sprintf("%s %s %s %s %s", f, kind, routePattern, strings.Join(symbols, " "), summary))
		out = append(out, RepoCodeEntry{
			ProjectID:    projectID,
			RepoID:       repoID,
			FilePath:     f,
			Kind:         kind,
			RoutePattern: routePattern,
			Symbols:      symbols,
			Summary:      summary,
			Embedding:    ComputeCodeEmbedding(embedText),
		})
		if len(out) >= 300 {
			break
		}
	}
	return out
}

func shouldSkipIndexFile(p string) bool {
	lower := strings.ToLower(p)
	for _, skip := range []string{"node_modules/", "vendor/", ".git/", "dist/", "build/", ".next/", "pnpm-lock.yaml", "package-lock.json", "go.sum"} {
		if strings.Contains(lower, skip) {
			return true
		}
	}
	for _, ext := range []string{".png", ".jpg", ".jpeg", ".gif", ".svg", ".ico", ".woff", ".woff2", ".ttf", ".lock"} {
		if strings.HasSuffix(lower, ext) {
			return true
		}
	}
	return false
}

func classifyRepoFile(filePath string) (kind, routePattern string, symbols []string, summary string) {
	lower := strings.ToLower(filePath)
	base := filepath.Base(filePath)
	ext := filepath.Ext(base)
	stem := strings.TrimSuffix(base, ext)
	if stem != "" && stem != "index" && stem != "page" && stem != "route" {
		symbols = append(symbols, stem)
	}
	dirBase := filepath.Base(filepath.Dir(filePath))
	if dirBase != "." && dirBase != "/" && dirBase != "src" && dirBase != "app" {
		symbols = append(symbols, dirBase)
	}

	switch {
	case strings.Contains(lower, "/app/") && (base == "page.tsx" || base == "page.jsx" || base == "page.ts" || base == "page.js"):
		kind = "route"
		routePattern = extractNextAppRoute(filePath)
		summary = fmt.Sprintf("UI screen for route %s (%s)", routePattern, filePath)
	case strings.Contains(lower, "/pages/") && (ext == ".tsx" || ext == ".jsx" || ext == ".ts" || ext == ".js"):
		kind = "route"
		routePattern = extractPagesRoute(filePath)
		summary = fmt.Sprintf("Page component serving route %s", routePattern)
	case strings.Contains(lower, "components/") || strings.Contains(lower, "design-screens/"):
		kind = "component"
		summary = fmt.Sprintf("UI component %s in %s", stem, filepath.Dir(filePath))
	case strings.Contains(lower, "interfaces/http/") || strings.Contains(lower, "/api/") || strings.Contains(lower, "controllers/") || strings.Contains(lower, "handlers/"):
		kind = "api"
		routePattern = "/api/" + strings.ToLower(stem)
		summary = fmt.Sprintf("API handler and HTTP endpoint logic in %s", base)
	case strings.Contains(lower, "migrations/") || strings.HasSuffix(lower, ".sql") || strings.Contains(lower, "schema"):
		kind = "schema"
		summary = fmt.Sprintf("Database schema and migration definition (%s)", base)
	case strings.Contains(lower, "application/") || strings.Contains(lower, "services/") || strings.Contains(lower, "domain/"):
		kind = "service"
		summary = fmt.Sprintf("Core application business logic for %s", stem)
	default:
		kind = "module"
		summary = fmt.Sprintf("Source module %s (%s)", base, filepath.Dir(filePath))
	}
	return kind, routePattern, symbols, summary
}

func extractNextAppRoute(filePath string) string {
	idx := strings.Index(filePath, "app/")
	if idx < 0 {
		return "/"
	}
	sub := filePath[idx+len("app/"):]
	dir := filepath.Dir(sub)
	if dir == "." || dir == "" {
		return "/"
	}
	return "/" + strings.Trim(dir, "/")
}

func extractPagesRoute(filePath string) string {
	idx := strings.Index(filePath, "pages/")
	if idx < 0 {
		return "/"
	}
	sub := filePath[idx+len("pages/"):]
	ext := filepath.Ext(sub)
	sub = strings.TrimSuffix(sub, ext)
	sub = strings.TrimSuffix(sub, "/index")
	if sub == "index" || sub == "" {
		return "/"
	}
	return "/" + strings.Trim(sub, "/")
}

func draftAppBrief(repo ProjectRepo, stack []string, entries []RepoCodeEntry, docs map[string]string) (summary, rules string, offLimits []string) {
	offLimits = []string{"billing", "migrations", "auth", "secrets"}

	// Try extracting a friendly first paragraph from README.md or package.json description.
	if pkgRaw, ok := docs["package.json"]; ok {
		var pkg struct {
			Description string `json:"description"`
		}
		if json.Unmarshal([]byte(pkgRaw), &pkg) == nil && strings.TrimSpace(pkg.Description) != "" {
			summary = strings.TrimSpace(pkg.Description)
		}
	}
	if summary == "" {
		if readme, ok := docs["README.md"]; ok {
			for _, line := range strings.Split(readme, "\n") {
				line = strings.TrimSpace(line)
				if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, "!") || strings.HasPrefix(line, "[!") || strings.HasPrefix(line, "```") {
					continue
				}
				if len(line) > 20 {
					summary = truncate(line, 240)
					break
				}
			}
		}
	}
	var routeExamples []string
	var componentExamples []string
	for _, e := range entries {
		if e.Kind == "route" && e.RoutePattern != "" && len(routeExamples) < 3 {
			routeExamples = append(routeExamples, e.RoutePattern)
		} else if e.Kind == "component" && len(componentExamples) < 3 {
			componentExamples = append(componentExamples, e.Symbols...)
		}
	}
	shortName := repo.FullName
	if parts := strings.Split(repo.FullName, "/"); len(parts) == 2 {
		shortName = parts[1]
	}
	if summary == "" {
		summary = fmt.Sprintf("%s built with %s.", shortName, strings.Join(stack, ", "))
		if len(routeExamples) > 0 {
			summary += fmt.Sprintf(" Key screens include %s.", strings.Join(routeExamples, ", "))
		}
	}
	rules = "Keep existing UI layout and design tokens consistent. Do not change authentication flows, billing/subscription logic, or database schemas when fixing bug reports."
	if agentsDoc, ok := docs["AGENTS.md"]; ok && strings.TrimSpace(agentsDoc) != "" {
		for _, line := range strings.Split(agentsDoc, "\n") {
			line = strings.TrimSpace(strings.TrimPrefix(line, "-"))
			if len(line) > 25 && !strings.HasPrefix(line, "#") && !strings.HasPrefix(line, "<!--") {
				rules = truncate(strings.TrimSpace(line), 240)
				break
			}
		}
	}
	return summary, rules, offLimits
}

func extractURLPath(rawURL string) string {
	rawURL = strings.TrimSpace(rawURL)
	if rawURL == "" {
		return ""
	}
	if idx := strings.Index(rawURL, "://"); idx >= 0 {
		rest := rawURL[idx+3:]
		if slash := strings.Index(rest, "/"); slash >= 0 {
			rawURL = rest[slash:]
		} else {
			return "/"
		}
	}
	if q := strings.Index(rawURL, "?"); q >= 0 {
		rawURL = rawURL[:q]
	}
	if h := strings.Index(rawURL, "#"); h >= 0 {
		rawURL = rawURL[:h]
	}
	return strings.TrimSpace(rawURL)
}

func routeMatchesURL(routePattern, urlPath string) bool {
	rp := strings.Trim(strings.ToLower(routePattern), "/")
	up := strings.Trim(strings.ToLower(urlPath), "/")
	if rp == "" || up == "" {
		return rp == up
	}
	if rp == up || strings.HasPrefix(up, rp+"/") || strings.HasSuffix(up, "/"+rp) {
		return true
	}
	return false
}

