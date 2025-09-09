package nomad

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/go-logr/logr"

	nomadpkg "github.com/chaos-mesh/chaos-mesh/pkg/nomad"
)

// Service defines handlers for Nomad operations.
type Service struct {
	client *nomadpkg.Client
	log    logr.Logger
}

// NewService creates a new Service.
func NewService(client *nomadpkg.Client, log logr.Logger) *Service {
	return &Service{client: client, log: log}
}

// Register registers Nomad routes on the given router group.
func Register(r *gin.RouterGroup, s *Service) {
	e := r.Group("/nomad")
	e.GET("/jobs", s.listJobs)
	e.GET("/nodes", s.listNodes)
}

func (s *Service) listJobs(c *gin.Context) {
	jobs, err := s.client.ListJobs(c.Request.Context())
	if err != nil {
		s.log.Error(err, "list jobs")
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, jobs)
}

func (s *Service) listNodes(c *gin.Context) {
	nodes, err := s.client.ListNodes(c.Request.Context())
	if err != nil {
		s.log.Error(err, "list nodes")
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, nodes)
}
