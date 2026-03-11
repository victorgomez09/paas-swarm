package swarm

import (
	"context"
	"fmt"

	"github.com/docker/docker/api/types/swarm"
	"github.com/victorgomez09/paas-swarm/internal/models"
)

func (s *SwarmManager) DeployApp(app models.Application, env models.Environment, networkIDs []string, authEncoded string) (string, error) {
	ctx := context.Background()

	resources := &swarm.ResourceRequirements{
		Limits: &swarm.Limit{
			MemoryBytes: parseMemory(app.MemoryLimit),
			NanoCPUs:    int64(app.CPULimit * 1e9),
		},
		Reservations: &swarm.Resources{
			MemoryBytes: parseMemory(app.MemoryReservation),
			NanoCPUs:    int64(app.CPUReservation * 1e9),
		},
	}

	var networks []swarm.NetworkAttachmentConfig
	for _, netID := range networkIDs {
		networks = append(networks, swarm.NetworkAttachmentConfig{Target: netID})
	}

	replicasUint := uint64(app.Replicas)

	createOptions := swarm.ServiceCreateOptions{
		EncodedRegistryAuth: authEncoded, // <--- ESTO permite el Pull en los nodos
	}

	serviceSpec := swarm.ServiceSpec{
		Annotations: swarm.Annotations{
			Name: app.AppName,
			Labels: map[string]string{
				"paas.managed": "true",
				"paas.app.id":  fmt.Sprintf("%d", app.ID),
				// ETIQUETAS DE TRAEFIK (Ruteo dinámico)
				"traefik.enable": "true",
				"traefik.http.routers." + app.AppName + ".rule":                      fmt.Sprintf("Host(`%s`)", app.BaseDomain),
				"traefik.http.services." + app.AppName + ".loadbalancer.server.port": fmt.Sprintf("%d", app.ContainerPort),
			},
		},
		TaskTemplate: swarm.TaskSpec{
			ContainerSpec: &swarm.ContainerSpec{
				Image: app.DockerImage,
				Env:   prepareEnvVars(env, app),
			},
			Resources: resources,
		},
		Mode: swarm.ServiceMode{
			Replicated: &swarm.ReplicatedService{
				Replicas: &replicasUint,
			},
		},
		Networks: networks,
	}

	response, err := s.Cli.ServiceCreate(ctx, serviceSpec, createOptions)
	if err != nil {
		return "", err
	}

	return response.ID, nil
}

func (s *SwarmManager) UpdateApp(app models.Application, env models.Environment, authEncoded string) error {
	ctx := context.Background()

	service, _, err := s.Cli.ServiceInspectWithRaw(ctx, app.ServiceID, swarm.ServiceInspectOptions{})
	if err != nil {
		return err
	}

	service.Spec.TaskTemplate.ContainerSpec.Image = app.DockerImage
	service.Spec.TaskTemplate.ContainerSpec.Env = prepareEnvVars(env, app)
	replicasUint := uint64(app.Replicas)
	service.Spec.Mode.Replicated.Replicas = &replicasUint

	updateOptions := swarm.ServiceUpdateOptions{
		EncodedRegistryAuth: authEncoded, // <--- ESTO permite el Pull en los nodos
	}

	_, err = s.Cli.ServiceUpdate(ctx, app.ServiceID, service.Version, service.Spec, updateOptions)
	return err
}

// Helper para transformar modelos de DB a strings de Docker "KEY=VALUE"
func prepareEnvVars(env models.Environment, app models.Application) []string {
	var finalEnvs []string

	for _, v := range env.Variables {
		finalEnvs = append(finalEnvs, fmt.Sprintf("%s=%s", v.Key, v.Value))
	}

	finalEnvs = append(finalEnvs, fmt.Sprintf("APP_NAME=%s", app.Name))
	finalEnvs = append(finalEnvs, fmt.Sprintf("ENVIRONMENT=%s", env.Name))

	return finalEnvs
}

// Helper simple para convertir "512M" a bytes
func parseMemory(mem string) int64 {
	return 512 * 1024 * 1024
}
