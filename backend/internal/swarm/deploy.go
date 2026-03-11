package swarm

import (
	"context"
	"fmt"

	"github.com/docker/docker/api/types/swarm"
	"github.com/victorgomez09/paas-swarm/internal/models"
	"github.com/victorgomez09/paas-swarm/internal/utils"
)

func (s *SwarmManager) DeployApp(app models.Application, env models.Environment, networkIDs []string, authEncoded string) (string, error) {
	ctx := context.Background()

	dnsSafeName := utils.SanitizeForDNS(app.AppName)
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
			Name: dnsSafeName,
			Labels: map[string]string{
				"paas.managed": "true",
				"paas.app.id":  fmt.Sprintf("%d", app.ID),
				// ETIQUETAS DE TRAEFIK (Ruteo dinámico)
				// Regla de Dominio
				fmt.Sprintf("traefik.http.routers.%s.rule", dnsSafeName):                      fmt.Sprintf("Host(`%s`)", app.Domain),
				fmt.Sprintf("traefik.http.services.%s.loadbalancer.server.port", dnsSafeName): fmt.Sprintf("%d", app.AppPort),
				fmt.Sprintf("traefik.http.routers.%s.entrypoints", dnsSafeName):               "web",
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

// func UpdateSwarmService(app models.Application) {
// 	sm, err := NewSwarmManager()
// 	if err != nil {
// 		log.Printf("[SWARM] Error al conectar: %v", err)
// 		return
// 	}

// 	ctx := context.Background()
// 	dnsName := utils.SanitizeForDNS(app.AppName)

// 	// 1. Inspeccionar el servicio actual para obtener Version e ID
// 	fmt.Println(app.AppName)
// 	inspect, _, err := sm.Cli.ServiceInspectWithRaw(ctx, app.AppName, swarm.ServiceInspectOptions{})
// 	if err != nil {
// 		log.Printf("[SWARM] El servicio %s no existe o no se puede inspeccionar", app.AppName)
// 		return
// 	}

// 	// 2. Clonar el Spec actual para modificarlo
// 	newSpec := inspect.Spec

// 	// --- ACTUALIZAR ETIQUETAS DE TRAEFIK ---
// 	if newSpec.Annotations.Labels == nil {
// 		newSpec.Annotations.Labels = make(map[string]string)
// 	}

// 	newSpec.Annotations.Labels["traefik.enable"] = "true"
// 	newSpec.Annotations.Labels[fmt.Sprintf("traefik.http.routers.%s.rule", dnsName)] = fmt.Sprintf("Host(`%s`)", app.Domain)
// 	newSpec.Annotations.Labels[fmt.Sprintf("traefik.http.services.%s.loadbalancer.server.port", dnsName)] = fmt.Sprintf("%d", app.AppPort)

// 	// --- ACTUALIZAR VARIABLE DE ENTORNO PORT ---
// 	// Esto asegura que la app interna se mueva al nuevo puerto
// 	envVar := fmt.Sprintf("PORT=%d", app.AppPort)
// 	found := false
// 	for i, v := range newSpec.TaskTemplate.ContainerSpec.Env {
// 		if strings.HasPrefix(v, "PORT=") {
// 			newSpec.TaskTemplate.ContainerSpec.Env[i] = envVar
// 			found = true
// 			break
// 		}
// 	}
// 	if !found {
// 		newSpec.TaskTemplate.ContainerSpec.Env = append(newSpec.TaskTemplate.ContainerSpec.Env, envVar)
// 	}

// 	// --- ACTUALIZAR MAPPING DE PUERTOS FÍSICOS (Port Forwarding) ---
// 	// Esto permite entrar por http://IP-DEL-SERVER:PUERTO
// 	newSpec.EndpointSpec = &swarm.EndpointSpec{
// 		Mode: swarm.ResolutionModeVIP,
// 		Ports: []swarm.PortConfig{
// 			{
// 				Protocol:      swarm.PortConfigProtocolTCP,
// 				TargetPort:    uint32(app.AppPort),
// 				PublishedPort: uint32(app.AppPort),
// 				PublishMode:   swarm.PortConfigPublishModeIngress,
// 			},
// 		},
// 	}

// 	// 3. Ejecutar el Update en el Daemon de Docker
// 	// La 'Version' es crítica para evitar colisiones de edición (Optimistic Locking)
// 	response, err := sm.Cli.ServiceUpdate(ctx, inspect.ID, inspect.Version, newSpec, types.ServiceUpdateOptions{})
// 	if err != nil {
// 		log.Printf("[SWARM] Error crítico en ServiceUpdate: %v", err)
// 		return
// 	}

// 	log.Printf("[SWARM] Servicio %s actualizado. Warnings: %v", dnsName, response.Warnings)
// }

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
