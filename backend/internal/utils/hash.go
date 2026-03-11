package utils

import (
	"crypto/md5"
	"encoding/base64"
	"fmt"
)

func GenerateBasicAuthHash(user, password string) string {
	hash := md5.New()
	hash.Write([]byte(password))
	passwordHash := base64.StdEncoding.EncodeToString(hash.Sum(nil))

	// Importante: Traefik necesita que los símbolos $ en el hash de Docker
	// se escapen como $$ si se pasan por etiquetas de Swarm
	return fmt.Sprintf("%s:{MD5}%s", user, passwordHash)
}
