package httpapi

import (
	"context"
	"time"

	"github.com/gin-gonic/gin"
)

// aiStatus checks whether OmniRoute is configured and reachable, returning available model IDs.
// Internal URLs and API keys are never exposed in the response.
func (s *Server) aiStatus(c *gin.Context) {
	if s.OmniRoute == nil || !s.OmniRoute.Enabled() {
		c.JSON(200, gin.H{
			"provider":      "omniroute",
			"configured":    false,
			"ok":            false,
			"default_model": s.Cfg.OmniRouteDefaultModel,
			"models":        []string{},
		})
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	list, err := s.OmniRoute.ListModels(ctx)
	if err != nil {
		c.JSON(200, gin.H{
			"provider":      "omniroute",
			"configured":    true,
			"ok":            false,
			"default_model": s.Cfg.OmniRouteDefaultModel,
			"models":        []string{},
			"error":         "omniroute unreachable",
		})
		return
	}

	ids := make([]string, 0, len(list))
	for _, m := range list {
		if m.ID != "" {
			ids = append(ids, m.ID)
		}
	}
	c.JSON(200, gin.H{
		"provider":      "omniroute",
		"configured":    true,
		"ok":            true,
		"default_model": s.Cfg.OmniRouteDefaultModel,
		"models":        ids,
	})
}

