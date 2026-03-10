package swarm

import (
	"context"
	"fmt"

	"github.com/docker/docker/api/types"
	"github.com/docker/docker/api/types/swarm"
)

type NodeInfo struct {
	ID           string `json:"id"`
	Hostname     string `json:"hostname"`
	Status       string `json:"status"`       // Ready, Down, etc.
	Availability string `json:"availability"` // Active, Pause, Drain
	Role         string `json:"role"`         // Manager, Worker
	IsLeader     bool   `json:"is_leader"`
}

func (s *SwarmManager) UpdateNodeRole(nodeID string, action string) error {
	ctx := context.Background()

	node, _, err := s.Cli.NodeInspectWithRaw(ctx, nodeID)
	if err != nil {
		return err
	}

	nodeSpec := node.Spec

	switch action {
	case "promote":
		nodeSpec.Role = swarm.NodeRoleManager
	case "demote":
		nodeSpec.Role = swarm.NodeRoleWorker
	default:
		return fmt.Errorf("acción inválida: %s", action)
	}

	return s.Cli.NodeUpdate(ctx, nodeID, node.Version, nodeSpec)
}

func (s *SwarmManager) ListNodes() ([]NodeInfo, error) {
	ctx := context.Background()
	nodes, err := s.Cli.NodeList(ctx, swarm.NodeListOptions{})
	if err != nil {
		return nil, err
	}

	var nodeResults []NodeInfo
	for _, n := range nodes {
		nodeResults = append(nodeResults, NodeInfo{
			ID:           n.ID,
			Hostname:     n.Description.Hostname,
			Status:       string(n.Status.State),
			Availability: string(n.Spec.Availability),
			Role:         string(n.Spec.Role),
			// El ManagerStatus solo existe si el nodo es un Manager
			IsLeader: n.ManagerStatus != nil && n.ManagerStatus.Leader,
		})
	}

	return nodeResults, nil
}

func (s *SwarmManager) UpdateNodeAvailability(nodeID string, action string) error {
	ctx := context.Background()

	node, _, err := s.Cli.NodeInspectWithRaw(ctx, nodeID)
	if err != nil {
		return err
	}

	nodeSpec := node.Spec

	// Active: Normal
	// Drain: Mantenimiento (mueve las tareas a otros nodos)
	// Pause: No acepta nuevas tareas, pero mantiene las actuales
	switch action {
	case "active":
		nodeSpec.Availability = swarm.NodeAvailabilityActive
	case "drain":
		nodeSpec.Availability = swarm.NodeAvailabilityDrain
	case "pause":
		nodeSpec.Availability = swarm.NodeAvailabilityPause
	default:
		return fmt.Errorf("disponibilidad no válida: %s", action)
	}

	return s.Cli.NodeUpdate(ctx, nodeID, node.Version, nodeSpec)
}

// UpdateNodeLabels reemplaza o añade etiquetas a un nodo
func (s *SwarmManager) UpdateNodeLabels(nodeID string, labels map[string]string) error {
	ctx := context.Background()

	node, _, err := s.Cli.NodeInspectWithRaw(ctx, nodeID)
	if err != nil {
		return err
	}

	nodeSpec := node.Spec

	if nodeSpec.Labels == nil {
		nodeSpec.Labels = make(map[string]string)
	}
	for k, v := range labels {
		nodeSpec.Labels[k] = v
	}

	return s.Cli.NodeUpdate(ctx, nodeID, node.Version, nodeSpec)
}

// RemoveNode expulsa un nodo del cluster
func (s *SwarmManager) RemoveNode(nodeID string, force bool) error {
	ctx := context.Background()

	// El flag 'force' es vital si el nodo no está en estado 'Down'
	// pero sabemos que no volverá.
	opts := types.NodeRemoveOptions{
		Force: force,
	}

	return s.Cli.NodeRemove(ctx, nodeID, opts)
}

// GetUnlockKey obtiene la llave necesaria si el cluster se bloquea
func (s *SwarmManager) GetUnlockKey() (string, error) {
	ctx := context.Background()
	res, err := s.Cli.SwarmGetUnlockKey(ctx)
	if err != nil {
		return "", err
	}
	return res.UnlockKey, nil
}
