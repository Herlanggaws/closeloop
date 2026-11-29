package httpapi

import (
	"errors"
	"strings"

	"github.com/closeloop/api/internal/application"
	"github.com/closeloop/api/internal/infrastructure/gitlab"
	"github.com/gin-gonic/gin"
)

// Multi-repo per project HTTP surface (D-12…D-14).

// mapRepoErr writes repo-specific error codes, falling back to the shared mapper.
func (s *Server) mapRepoErr(c *gin.Context, err error) {
	var conflict *application.PlatformConflictError
	switch {
	case errors.As(err, &conflict):
		c.JSON(409, gin.H{"error": gin.H{
			"code":     "PLATFORM_CONFLICT",
			"message":  conflict.Error(),
			"platform": conflict.Platform,
			"repo":     conflict.Repo,
		}})
	case errors.Is(err, application.ErrRepoLimit):
		msg := err.Error()
		if msg == application.ErrRepoLimit.Error() {
			msg = "This project has as many repos as your plan includes."
		}
		c.JSON(402, gin.H{"error": gin.H{
			"code":        "REPO_LIMIT",
			"message":     msg,
			"upgrade_url": s.upgradeURL(),
		}})
	case errors.Is(err, application.ErrRepoNotConnected):
		writeErr(c, 400, "REPO_NOT_CONNECTED", "That repo is not connected to this project.")
	default:
		s.mapErr(c, err)
	}
}

func (s *Server) reposPayload(c *gin.Context, projectID string) (gin.H, error) {
	repos, err := s.Store.ListProjectRepos(c.Request.Context(), projectID)
	if err != nil {
		return nil, err
	}
	plan, err := s.Store.OrgPlanForProject(c.Request.Context(), projectID)
	if err != nil {
		return nil, err
	}
	crossRead, err := s.Store.CrossRepoRead(c.Request.Context(), projectID)
	if err != nil {
		return nil, err
	}
	return gin.H{
		"repos":                 repos,
		"usage":                 application.UsageCounter{Used: len(repos), Limit: application.LimitsForPlan(plan).MaxReposPerProject},
		"plan":                  plan,
		"allow_cross_repo_read": crossRead,
		"models":                application.AutoprModelCatalog,
	}, nil
}

func (s *Server) listProjectRepos(c *gin.Context) {
	id := c.Param("id")
	if !s.requireProjectAccess(c, id) {
		return
	}
	payload, err := s.reposPayload(c, id)
	if err != nil {
		s.mapRepoErr(c, err)
		return
	}
	c.JSON(200, payload)
}

func (s *Server) addProjectRepo(c *gin.Context) {
	id := c.Param("id")
	if !s.requireTicketWrite(c, id) {
		return
	}
	var body application.RepoInput
	if err := c.BindJSON(&body); err != nil {
		writeErr(c, 400, "INVALID_INPUT", "bad json")
		return
	}
	repo, err := s.Store.AddProjectRepo(c.Request.Context(), id, body)
	if err != nil {
		s.mapRepoErr(c, err)
		return
	}
	if org, _, err := s.Store.PrimaryOrg(c.Request.Context(), c.GetString("userID")); err == nil {
		s.writeAudit(c, org.ID, "", "repo_connected", id, map[string]any{"repo": repo.FullName})
	}
	// Automatically run an initial scan & index so the App Brief is pre-filled for non-technical users.
	ghClient, _ := s.githubAppClient()
	fetcher := &application.LiveRepoSourceFetcher{Store: s.Store, GitHub: ghClient}
	if indexedRepo, _, ierr := s.Store.ScanAndIndexRepo(c.Request.Context(), id, repo.ID, fetcher, nil, nil); ierr == nil {
		repo = indexedRepo
	}
	c.JSON(201, gin.H{"repo": repo})
}

func (s *Server) patchProjectRepoBrief(c *gin.Context) {
	id := c.Param("id")
	if !s.requireTicketWrite(c, id) {
		return
	}
	var body struct {
		application.RepoBriefInput
		DefaultBranch *string `json:"default_branch"`
	}
	if err := c.BindJSON(&body); err != nil {
		writeErr(c, 400, "INVALID_INPUT", "bad json")
		return
	}
	repoID := c.Param("repoId")
	if body.DefaultBranch != nil && strings.TrimSpace(*body.DefaultBranch) != "" {
		_, _ = s.Store.UpdateProjectRepo(c.Request.Context(), id, repoID, application.RepoInput{
			DefaultBranch: strings.TrimSpace(*body.DefaultBranch),
		})
	}
	repo, err := s.Store.UpdateRepoBrief(c.Request.Context(), id, repoID, body.RepoBriefInput)
	if err != nil {
		s.mapRepoErr(c, err)
		return
	}
	if org, _, err := s.Store.PrimaryOrg(c.Request.Context(), c.GetString("userID")); err == nil {
		s.writeAudit(c, org.ID, "", "repo_brief_updated", id, map[string]any{
			"repo":      repo.FullName,
			"branch":    repo.DefaultBranch,
			"confirmed": repo.BriefConfirmed,
		})
	}
	c.JSON(200, gin.H{"repo": repo})
}

func (s *Server) listProjectRepoBranches(c *gin.Context) {
	id := c.Param("id")
	if !s.requireProjectAccess(c, id) {
		return
	}
	repo, err := s.Store.GetProjectRepo(c.Request.Context(), id, c.Param("repoId"))
	if err != nil {
		s.mapRepoErr(c, err)
		return
	}
	branches := []string{}
	if repo.Provider == "gitlab" {
		if raw, err := s.Store.GetIntegrationConfig(c.Request.Context(), id, "gitlab"); err == nil {
			if cfg, err := application.ParseGitLabConfig(raw); err == nil {
				if gl, err := gitlab.New(gitlab.Config{BaseURL: cfg.BaseURL, Token: cfg.Token}); err == nil {
					if list, err := gl.ListBranches(c.Request.Context(), repo.FullName); err == nil {
						branches = list
					}
				}
			}
		}
	} else if gh, err := s.githubAppClient(); err == nil {
		instID := repo.InstallationID
		if instID == 0 {
			if raw, err := s.Store.GetIntegrationConfig(c.Request.Context(), id, "github_app"); err == nil {
				if cfg, err := application.ParseGitHubAppConfig(raw); err == nil {
					instID = cfg.InstallationID
				}
			}
		}
		if parts := strings.SplitN(repo.FullName, "/", 2); len(parts) == 2 && instID != 0 {
			if list, err := gh.ListBranches(c.Request.Context(), instID, parts[0], parts[1]); err == nil {
				branches = list
			}
		}
	}
	// Always ensure the current default branch + common git-flow branches are selectable.
	for _, candidate := range []string{repo.DefaultBranch, "main", "dev", "develop"} {
		candidate = strings.TrimSpace(candidate)
		if candidate == "" {
			continue
		}
		found := false
		for _, existing := range branches {
			if existing == candidate {
				found = true
				break
			}
		}
		if !found {
			branches = append(branches, candidate)
		}
	}
	c.JSON(200, gin.H{"branches": branches, "default_branch": repo.DefaultBranch})
}

func (s *Server) indexProjectRepo(c *gin.Context) {
	id := c.Param("id")
	if !s.requireTicketWrite(c, id) {
		return
	}
	var body struct {
		Files []string          `json:"files"`
		Docs  map[string]string `json:"docs"`
	}
	_ = c.ShouldBindJSON(&body)
	ghClient, _ := s.githubAppClient()
	fetcher := &application.LiveRepoSourceFetcher{Store: s.Store, GitHub: ghClient}
	repo, entries, err := s.Store.ScanAndIndexRepo(c.Request.Context(), id, c.Param("repoId"), fetcher, body.Files, body.Docs)
	if err != nil {
		s.mapRepoErr(c, err)
		return
	}
	c.JSON(200, gin.H{
		"repo":    repo,
		"entries": entries,
	})
}

func (s *Server) getProjectRepoIndex(c *gin.Context) {
	id := c.Param("id")
	if !s.requireProjectAccess(c, id) {
		return
	}
	repoID := c.Param("repoId")
	repo, err := s.Store.GetProjectRepo(c.Request.Context(), id, repoID)
	if err != nil {
		s.mapRepoErr(c, err)
		return
	}
	query := strings.TrimSpace(c.Query("q"))
	pageURL := strings.TrimSpace(c.Query("url"))
	selector := strings.TrimSpace(c.Query("selector"))
	var entries []application.RepoCodeEntry
	if query != "" || pageURL != "" || selector != "" {
		entries, err = s.Store.SearchRepoCodeIndex(c.Request.Context(), id, repo.ID, query, pageURL, selector, 10)
	} else {
		entries, err = s.Store.ListRepoCodeIndex(c.Request.Context(), repo.ID, 100)
	}
	if err != nil {
		s.mapRepoErr(c, err)
		return
	}
	c.JSON(200, gin.H{
		"repo":    repo,
		"entries": entries,
	})
}

func (s *Server) addProjectRepoKnowledge(c *gin.Context) {
	id := c.Param("id")
	if !s.requireTicketWrite(c, id) {
		return
	}
	var body application.UserKnowledgeInput
	if err := c.BindJSON(&body); err != nil {
		writeErr(c, 400, "INVALID_INPUT", "bad json")
		return
	}
	entry, err := s.Store.AddUserRepoKnowledge(c.Request.Context(), id, c.Param("repoId"), body)
	if err != nil {
		s.mapRepoErr(c, err)
		return
	}
	c.JSON(201, gin.H{"entry": entry})
}

func (s *Server) deleteProjectRepoKnowledge(c *gin.Context) {
	id := c.Param("id")
	if !s.requireTicketWrite(c, id) {
		return
	}
	if err := s.Store.DeleteUserRepoKnowledge(c.Request.Context(), id, c.Param("repoId"), c.Param("entryId")); err != nil {
		s.mapRepoErr(c, err)
		return
	}
	c.Status(204)
}

func (s *Server) patchProjectRepo(c *gin.Context) {
	id := c.Param("id")
	if !s.requireTicketWrite(c, id) {
		return
	}
	var body application.RepoInput
	if err := c.BindJSON(&body); err != nil {
		writeErr(c, 400, "INVALID_INPUT", "bad json")
		return
	}
	repo, err := s.Store.UpdateProjectRepo(c.Request.Context(), id, c.Param("repoId"), body)
	if err != nil {
		s.mapRepoErr(c, err)
		return
	}
	c.JSON(200, gin.H{"repo": repo})
}

func (s *Server) deleteProjectRepo(c *gin.Context) {
	id := c.Param("id")
	if !s.requireTicketWrite(c, id) {
		return
	}
	if err := s.Store.DeleteProjectRepo(c.Request.Context(), id, c.Param("repoId")); err != nil {
		s.mapRepoErr(c, err)
		return
	}
	c.Status(204)
}

// setActiveProjectRepos picks which repos keep routing after a downgrade (S-13 vZyTd).
func (s *Server) setActiveProjectRepos(c *gin.Context) {
	id := c.Param("id")
	if !s.requireTicketWrite(c, id) {
		return
	}
	var body struct {
		Keep []string `json:"keep"`
	}
	if err := c.BindJSON(&body); err != nil {
		writeErr(c, 400, "INVALID_INPUT", "bad json")
		return
	}
	if _, err := s.Store.SetActiveRepos(c.Request.Context(), id, body.Keep); err != nil {
		s.mapRepoErr(c, err)
		return
	}
	payload, err := s.reposPayload(c, id)
	if err != nil {
		s.mapRepoErr(c, err)
		return
	}
	c.JSON(200, payload)
}

func (s *Server) patchRepoSettings(c *gin.Context) {
	id := c.Param("id")
	if !s.requireTicketWrite(c, id) {
		return
	}
	var body struct {
		AllowCrossRepoRead *bool `json:"allow_cross_repo_read"`
	}
	if err := c.BindJSON(&body); err != nil || body.AllowCrossRepoRead == nil {
		writeErr(c, 400, "INVALID_INPUT", "allow_cross_repo_read required")
		return
	}
	if err := s.Store.SetCrossRepoRead(c.Request.Context(), id, *body.AllowCrossRepoRead); err != nil {
		s.mapRepoErr(c, err)
		return
	}
	payload, err := s.reposPayload(c, id)
	if err != nil {
		s.mapRepoErr(c, err)
		return
	}
	c.JSON(200, payload)
}

// uncoveredPlatforms returns reporter counts on platforms the ticket's repo does not serve (US-55).
func (s *Server) uncoveredPlatforms(c *gin.Context, t application.Ticket) (covered, uncovered map[string]int) {
	covered, uncovered = map[string]int{}, map[string]int{}
	byPlatform, err := s.Store.TicketPlatforms(c.Request.Context(), t.ID)
	if err != nil || !t.RepoID.Valid {
		return byPlatform, uncovered
	}
	served, err := s.Store.RepoServesPlatforms(c.Request.Context(), t.ProjectID, t.RepoID.String)
	if err != nil {
		return byPlatform, uncovered
	}
	for p, n := range byPlatform {
		if served[p] {
			covered[p] = n
		} else {
			uncovered[p] = n
		}
	}
	return covered, uncovered
}

func platformList(m map[string]int) []string {
	out := make([]string, 0, len(m))
	for _, p := range application.RepoPlatforms {
		if m[p] > 0 {
			out = append(out, p)
		}
	}
	return out
}

func labelList(platforms []string) string {
	labels := make([]string, 0, len(platforms))
	for _, p := range platforms {
		labels = append(labels, application.PlatformLabel(p))
	}
	return strings.Join(labels, ", ")
}
