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
				Image: "traefik:v3.0",
				Args: []string{
					"--api.insecure=true",
					"--api.dashboard=true",
					// NUEVOS COMANDOS PARA V3
					"--providers.swarm.endpoint=unix:///var/run/docker.sock",
					"--providers.swarm.exposedByDefault=false",
					// ENTRYPOINTS
					"--entrypoints.web.address=:80",
					"--entrypoints.traefik.address=:8080",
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
			Mode: swarm.ResolutionModeVIP,
			Ports: []swarm.PortConfig{
				{
					Protocol:      swarm.PortConfigProtocolTCP,
					TargetPort:    80,
					PublishedPort: 80, // Tráfico de las apps
				},
				{
					Protocol:      swarm.PortConfigProtocolTCP,
					TargetPort:    8080,
					PublishedPort: 8080, // ACCESO AL DASHBOARD
				},
			},
		},
	}

	_, err := s.Cli.ServiceCreate(ctx, serviceSpec, swarm.ServiceCreateOptions{})
	return err
}
