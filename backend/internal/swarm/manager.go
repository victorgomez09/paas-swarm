package swarm

import (
	"context"
	"fmt"
	"log"

	"github.com/docker/docker/api/types"
	"github.com/docker/docker/api/types/swarm"
	"github.com/docker/docker/client"
)

type SwarmManager struct {
	Cli *client.Client
}

type QuorumHealth struct {
	TotalManagers  int    `json:"total_managers"`
	ActiveManagers int    `json:"active_managers"`
	QuorumRequired int    `json:"quorum_required"`
	IsHealthy      bool   `json:"is_healthy"`
	RiskLevel      string `json:"risk_level"` // "Safe", "Warning", "Critical"
	Recommendation string `json:"recommendation"`
}

func NewSwarmManager() (*SwarmManager, error) {
	cli, err := client.NewClientWithOpts(client.FromEnv, client.WithAPIVersionNegotiation())
	if err != nil {
		return nil, err
	}
	return &SwarmManager{Cli: cli}, nil
}

// InitSwarm checks if node is in swarm, if not, initializes it
func (s *SwarmManager) InitSwarm() (map[string]string, error) {
	ctx := context.Background()

	// Intentar inspeccionar
	swarmInfo, err := s.Cli.SwarmInspect(ctx)
	if err != nil {
		// Si no hay swarm, inicializar
		log.Println("Iniciando nuevo cluster Swarm...")
		_, err := s.Cli.SwarmInit(ctx, swarm.InitRequest{
			ListenAddr: "0.0.0.0:2377",
		})
		if err != nil {
			return nil, err
		}
		// Volver a inspeccionar para obtener los tokens tras inicializar
		swarmInfo, _ = s.Cli.SwarmInspect(ctx)
	}

	// Retornamos los tokens para que el usuario pueda verlos en el panel del PaaS
	tokens := map[string]string{
		"manager_token": swarmInfo.JoinTokens.Manager,
		"worker_token":  swarmInfo.JoinTokens.Worker,
		"swarm_id":      swarmInfo.ID,
	}

	return tokens, nil
}

func (s *SwarmManager) GetJoinTokens() (map[string]string, error) {
	ctx := context.Background()

	swarmInfo, err := s.Cli.SwarmInspect(ctx)
	if err != nil {
		return nil, fmt.Errorf("no se pudo inspeccionar el Swarm: %v", err)
	}

	return map[string]string{
		"worker":  swarmInfo.JoinTokens.Worker,
		"manager": swarmInfo.JoinTokens.Manager,
		"address": "2377",
	}, err
}

func (s *SwarmManager) CheckQuorumHealth() (QuorumHealth, error) {
	ctx := context.Background()
	nodes, err := s.Cli.NodeList(ctx, types.NodeListOptions{})
	if err != nil {
		return QuorumHealth{}, err
	}

	var total, active int

	for _, n := range nodes {
		// Verificamos si es Manager
		if n.Spec.Role == swarm.NodeRoleManager {
			total++

			// Verificamos salud del Manager
			// El ManagerStatus solo existe si el nodo es un Manager y está accesible
			if n.ManagerStatus != nil {
				// El Líder siempre cuenta como activo
				if n.ManagerStatus.Leader {
					active++
					continue
				}

				// Usamos string() para convertir el tipo personalizado a string y comparar
				reachability := string(n.ManagerStatus.Reachability)
				if reachability == "reachable" {
					active++
				}
			}
		}
	}

	// Fórmula Raft: (N/2) + 1
	// Nota: Si total es 1, required será 1.
	required := (total / 2) + 1
	isHealthy := active >= required

	health := QuorumHealth{
		TotalManagers:  total,
		ActiveManagers: active,
		QuorumRequired: required,
		IsHealthy:      isHealthy,
	}

	// Evaluación de riesgo (Lógica de semáforo)
	if !isHealthy {
		health.RiskLevel = "CRITICAL"
		health.Recommendation = "Quórum perdido. El cluster está en modo solo lectura. Requiere intervención manual (--force-new-cluster)."
	} else if total > 1 && active == required {
		health.RiskLevel = "WARNING"
		health.Recommendation = "Estado frágil. La caída de un solo Manager bloqueará el cluster."
	} else if total == 2 {
		health.RiskLevel = "ADVISE"
		health.Recommendation = "Configuración no recomendada. 2 Managers no ofrecen tolerancia a fallos. Añada un tercero."
	} else {
		health.RiskLevel = "SAFE"
		health.Recommendation = "El quórum es sólido y tiene tolerancia a fallos."
	}

	return health, nil
}
