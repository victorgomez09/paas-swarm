package builder

import (
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"time"

	"github.com/victorgomez09/paas-swarm/internal/models"
	"github.com/victorgomez09/paas-swarm/internal/swarm"
	"github.com/victorgomez09/paas-swarm/internal/utils"
	"gorm.io/gorm"
)

// BuildAndDeploy es el proceso asíncrono principal
func BuildAndDeploy(db *gorm.DB, app models.Application, sourcePath string, registryUrl string) {
	tmpDir := fmt.Sprintf("/tmp/builds/%s-%d", app.AppName, time.Now().Unix())
	os.MkdirAll(tmpDir, 0755)
	defer os.RemoveAll(tmpDir)

	// 1. Actualizar estado inicial
	db.Model(&app).Update("status", "building")
	deployment := models.Deployment{
		AppID:  app.ID,
		Status: "building",
	}
	db.Create(&deployment)
	db.Model(&app).Update("status", "building")

	log.Printf("[BUILDER] Clonando rama %s de %s", app.GitBranch, app.GitRepo)
	cloneCmd := exec.Command("git", "clone", "--branch", app.GitBranch, "--depth", "1", app.GitRepo, tmpDir)
	if _, err := cloneCmd.CombinedOutput(); err != nil {
		db.Model(&app).Update("status", "clone_failed")
		return
	}
	fullSourcePath := filepath.Join(tmpDir, app.BuildPath)

	// 2. Definir el Tag de la imagen (Ej: registry.tu-paas.com/paas-1-mi-app:latest)
	cleanAppName := utils.SanitizeName(app.AppName)
	imageTag := fmt.Sprintf("%s/%s:latest", registryUrl, cleanAppName)

	// 3. EJECUTAR NIXPACKS BUILD
	log.Printf("[BUILDER] Ejecutando Nixpacks en path: %s", fullSourcePath)
	buildCmd := exec.Command("nixpacks", "build", fullSourcePath, "--name", imageTag)
	out, err := buildCmd.CombinedOutput()
	buildLogs := string(out)
	if err != nil {
		log.Printf("[BUILDER] Error Nixpacks: %v\n%s", err, string(out))
		db.Model(&app).Update("status", "build_failed")
		db.Model(&deployment).Updates(models.Deployment{
			Status:   "failed",
			BuildLog: buildLogs,
		})
		db.Model(&app).Update("status", "build_failed")
		return
	}

	// 4. DOCKER PUSH
	log.Printf("[BUILDER] Subiendo imagen a %s", imageTag)
	user := os.Getenv("REGISTRY_USER")
	pass := os.Getenv("REGISTRY_PASS")
	swarm.AuthenticateAndPush(imageTag, registryUrl, user, pass)
	// pushCmd := exec.Command("docker", "push", imageTag)
	// if out, err := pushCmd.CombinedOutput(); err != nil {
	// 	log.Printf("[BUILDER] Error Docker Push: %v\n%s", err, string(out))
	// 	db.Model(&app).Update("status", "push_failed")
	// 	return
	// }

	// 5. OBTENER DATOS PARA EL DESPLIEGUE
	var env models.Environment
	if err := db.Preload("Variables").First(&env, app.EnvironmentID).Error; err != nil {
		log.Printf("[BUILDER] Error cargando entorno: %v", err)
		db.Model(&app).Update("status", "deploy_failed")
		return
	}

	sm, err := swarm.NewSwarmManager()
	if err != nil {
		log.Printf("[BUILDER] Error Swarm Manager: %v", err)
		db.Model(&app).Update("status", "deploy_failed")
		return
	}

	// 6. LÓGICA DE DESPLIEGUE (CREATE O UPDATE)
	var finalServiceID string
	app.DockerImage = imageTag // Actualizamos el tag con el nuevo build

	encodedAuth, err := swarm.GetEncodedRegistryAuth(user, pass)
	if err != nil {
		log.Printf("[BUILDER] Error generando Auth Token: %v", err)
		return
	}
	if app.ServiceID != "" {
		// --- UPDATE MODE ---
		log.Printf("[BUILDER] Actualizando servicio existente: %s", app.ServiceID)
		err = sm.UpdateApp(app, env, encodedAuth)
		finalServiceID = app.ServiceID
	} else {
		// --- CREATE MODE ---
		log.Printf("[BUILDER] Creando nuevo servicio...")
		finalServiceID, err = sm.DeployApp(app, env, []string{env.NetworkID, "paas-public"}, encodedAuth)
	}

	// 7. RESULTADO FINAL
	if err != nil {
		log.Printf("[BUILDER] Error en despliegue Swarm: %v", err)
		db.Model(&app).Update("status", "deploy_failed")
		db.Model(&deployment).Update("status", "deploy_failed")
		return
	} else {
		db.Model(&deployment).Updates(models.Deployment{
			Status:   "success",
			BuildLog: buildLogs,
			ImageTag: imageTag,
		})
		db.Model(&app).Updates(map[string]interface{}{
			"status":       "running",
			"docker_image": imageTag,
		})
	}

	db.Model(&app).Updates(map[string]interface{}{
		"service_id":   finalServiceID,
		"status":       "running",
		"docker_image": imageTag,
	})

	log.Printf("[BUILDER] Proceso finalizado con éxito para %s", app.Name)
}
