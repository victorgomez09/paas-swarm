package swarm

import (
	"context"
	"fmt"

	"github.com/docker/docker/api/types/network"
)

func (s *SwarmManager) CreatePublicNetwork() (string, error) {
	ctx := context.Background()

	// 1. Listar redes para evitar duplicados manualmente
	networks, err := s.Cli.NetworkList(ctx, network.ListOptions{})
	if err != nil {
		return "", err
	}

	for _, n := range networks {
		if n.Name == "paas-public" {
			return n.ID, nil
		}
	}

	// 2. Crear la red con el mínimo de campos necesarios
	// En las versiones v26/v27 de Moby, network.CreateOptions es la estructura.
	resp, err := s.Cli.NetworkCreate(ctx, "paas-public", network.CreateOptions{
		Driver:     "overlay",
		Attachable: true,
		// CheckDuplicate fue removido o movido en versiones recientes del SDK
	})

	if err != nil {
		return "", err
	}
	return resp.ID, nil
}

func (s *SwarmManager) CreateProjectNetwork(projectID uint) (string, error) {
	ctx := context.Background()
	netName := fmt.Sprintf("project-%d-net", projectID)

	opts := network.CreateOptions{
		Driver:     "overlay",
		Attachable: true, // Importante para que Traefik pueda unirse después
		Labels: map[string]string{
			"paas.project.id": fmt.Sprintf("%d", projectID),
			"paas.managed":    "true",
		},
	}

	res, err := s.Cli.NetworkCreate(ctx, netName, opts)
	if err != nil {
		return "", err
	}

	return res.ID, nil
}

func (s *SwarmManager) CreateEnvironmentNetwork(projectID uint, envName string) (string, error) {
	ctx := context.Background()
	// Ejemplo: paas-net-15-dev
	netName := fmt.Sprintf("paas-net-%d-%s", projectID, envName)

	opts := network.CreateOptions{
		Driver:     "overlay",
		Attachable: true,
		Labels: map[string]string{
			"paas.project.id": fmt.Sprintf("%d", projectID),
			"paas.env.name":    envName,
			"paas.managed":     "true",
		},
	}

	res, err := s.Cli.NetworkCreate(ctx, netName, opts)
	if err != nil {
		return "", err
	}

	return res.ID, nil
}