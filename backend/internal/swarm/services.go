package swarm

import (
	"context"

	"github.com/docker/docker/api/types"
)

func (s *SwarmManager) ScaleService(serviceID string, numReplicas uint64) error {
	ctx := context.Background()

	service, _, err := s.Cli.ServiceInspectWithRaw(ctx, serviceID, types.ServiceInspectOptions{})
	if err != nil {
		return err
	}

	service.Spec.Mode.Replicated.Replicas = &numReplicas

	// Docker Swarm hará un rolling update automáticamente
	_, err = s.Cli.ServiceUpdate(ctx, serviceID, service.Version, service.Spec, types.ServiceUpdateOptions{})
	return err
}
