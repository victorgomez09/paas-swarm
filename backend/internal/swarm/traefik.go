package swarm

import (
	"context"

	"github.com/docker/docker/api/types/mount"
	"github.com/docker/docker/api/types/swarm"
)

func (s *SwarmManager) DeployTraefik() error {
	ctx := context.Background()

	serviceSpec := swarm.ServiceSpec{
		Annotations: swarm.Annotations{
			Name: "paas-proxy",
			Labels: map[string]string{
				"paas.managed": "true",
			},
		},
		TaskTemplate: swarm.TaskSpec{
			ContainerSpec: &swarm.ContainerSpec{
				Image: "traefik:v2.10",
				Args: []string{
					"--api.insecure=true", // DASHBOARD
					"--providers.docker",
					"--providers.docker.swarmMode=true",
					"--providers.docker.exposedbydefault=false",
					"--entrypoints.web.address=:80",
				},
				Mounts: []mount.Mount{
					{
						Type:     mount.TypeBind,
						Source:   "/var/run/docker.sock",
						Target:   "/var/run/docker.sock",
						ReadOnly: true,
					},
				},
			},
			Placement: &swarm.Placement{
				Constraints: []string{"node.role == manager"},
			},
			Networks: []swarm.NetworkAttachmentConfig{
				{Target: "paas-public"},
			},
		},
		Mode: swarm.ServiceMode{
			Global: &swarm.GlobalService{}, // Se ejecuta en todos los nodos
		},
		EndpointSpec: &swarm.EndpointSpec{
			Ports: []swarm.PortConfig{
				{
					Protocol:      swarm.PortConfigProtocolTCP,
					TargetPort:    80,
					PublishedPort: 80,
					PublishMode:   swarm.PortConfigPublishModeIngress, // Activa el Routing Mesh
				},
			},
		},
	}

	_, err := s.Cli.ServiceCreate(ctx, serviceSpec, swarm.ServiceCreateOptions{})
	return err
}
