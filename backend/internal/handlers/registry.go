package handlers

import (
	"context"
	"fmt"
	"os"

	"github.com/docker/docker/api/types"
	"github.com/docker/docker/api/types/mount"
	swarm_types "github.com/docker/docker/api/types/swarm"
	"github.com/gofiber/fiber/v2"
	"github.com/victorgomez09/paas-swarm/internal/swarm"
	"github.com/victorgomez09/paas-swarm/internal/utils"
)

func DeployInternalRegistry(c *fiber.Ctx) error {
	sm, err := swarm.NewSwarmManager()
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Error conectando a Swarm"})
	}

	ctx := context.Background()
	serviceName := "paas-internal-registry"

	services, _ := sm.Cli.ServiceList(ctx, swarm_types.ServiceListOptions{})
	for _, s := range services {
		if s.Spec.Name == serviceName {
			return c.Status(400).JSON(fiber.Map{"message": "El Registry ya está desplegado"})
		}
	}

	path := "/tmp/paas/registry_data"
	if err := os.MkdirAll(path, 0777); err != nil {
		fmt.Println(err)
		return c.Status(500).JSON(fiber.Map{
			"error": "No se pudo crear el directorio: " + err.Error(),
		})
	}
	os.Chmod(path, 0777)

	registryDomain := os.Getenv("REGISTRY_DOMAIN")
	authUser := os.Getenv("REGISTRY_USER")
	authPass := os.Getenv("REGISTRY_PASS")

	if registryDomain == "" || authUser == "" || authPass == "" {
		return c.Status(500).JSON(fiber.Map{"error": "Registry env vars not set"})
	}

	// 2. Generar el Hash para Traefik
	authLabel := utils.GenerateBasicAuthHash(authUser, authPass)

	serviceSpec := swarm_types.ServiceSpec{
		Annotations: swarm_types.Annotations{
			Name: "paas-internal-registry",
			Labels: map[string]string{
				"paas.infrastructure": "true",
				"traefik.enable":      "true",

				// Ruteo HTTPS
				"traefik.http.routers.registry.rule":             fmt.Sprintf("Host(`%s`)", registryDomain),
				"traefik.http.routers.registry.entrypoints":      "websecure",
				"traefik.http.routers.registry.tls.certresolver": "myresolver",

				// Middleware de Autenticación
				"traefik.http.routers.registry.middlewares":              "registry-auth",
				"traefik.http.middlewares.registry-auth.basicauth.users": authLabel,

				// Puerto interno del contenedor registry:2
				"traefik.http.services.registry.loadbalancer.server.port": "5000",
			},
		},
		TaskTemplate: swarm_types.TaskSpec{
			ContainerSpec: &swarm_types.ContainerSpec{
				Image: "registry:2",
				// Persistencia de las imágenes
				Mounts: []mount.Mount{
					{
						Type:   mount.TypeBind,
						Source: path,
						Target: "/var/lib/registry",
					},
				},
				// Configuración interna del Registry para aceptar builds grandes
				Env: []string{
					"REGISTRY_HTTP_RELATIVEURLS=true",
				},
			},
			Placement: &swarm_types.Placement{
				Constraints: []string{"node.role == manager"}, // Siempre en el manager para persistencia local
			},
		},
		Networks: []swarm_types.NetworkAttachmentConfig{
			{Target: "paas-public"}, // Red donde vive Traefik
		},
	}

	response, err := sm.Cli.ServiceCreate(ctx, serviceSpec, types.ServiceCreateOptions{})
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(fiber.Map{
		"status":     "deployed",
		"service_id": response.ID,
		"url":        "https://" + registryDomain,
	})
}
