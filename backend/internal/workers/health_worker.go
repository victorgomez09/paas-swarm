package workers

import (
	"log"
	"time"

	"github.com/victorgomez09/paas-swarm/internal/models"
	"github.com/victorgomez09/paas-swarm/internal/swarm"
	"gorm.io/gorm"
)

func StartHealthCheckWorker(db *gorm.DB, interval time.Duration) {
	ticker := time.NewTicker(interval)

	go func() {
		for range ticker.C {
			manager, err := swarm.NewSwarmManager()
			if err != nil {
				log.Printf("Worker Error: No se pudo conectar a Swarm: %v", err)
				continue
			}

			health, err := manager.CheckQuorumHealth()
			if err != nil {
				log.Printf("Worker Error: Fallo al chequear Quorum: %v", err)
				continue
			}

			if health.RiskLevel != "SAFE" {
				event := models.Event{
					Type:    "QUORUM_HEALTH",
					Level:   health.RiskLevel,
					Message: health.Recommendation,
				}

				if err := db.Create(&event).Error; err != nil {
					log.Printf("Worker Error: No se pudo guardar evento: %v", err)
				} else {
					log.Printf("[%s] Evento de salud registrado: %s", health.RiskLevel, health.Recommendation)
				}
			}
		}
	}()
}
