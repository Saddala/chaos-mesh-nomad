package nomad

import (
	"github.com/go-logr/logr"

	config "github.com/chaos-mesh/chaos-mesh/pkg/config"
	nomadpkg "github.com/chaos-mesh/chaos-mesh/pkg/nomad"
)

// Bootstrap initializes the Nomad service and its client.
func Bootstrap(conf *config.ChaosDashboardConfig, log logr.Logger) *Service {
	client := nomadpkg.NewClient(conf.NomadAddress, nil, log.WithName("nomad-client"))
	return NewService(client, log.WithName("nomad"))
}
