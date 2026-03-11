package swarm

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os/exec"
	"strings"

	"github.com/docker/docker/api/types/registry"
)

func AuthenticateAndPush(imageTag, registryDomain, user, pass string) error {
	registryDomain = strings.TrimPrefix(registryDomain, "https://")
	registryDomain = strings.TrimPrefix(registryDomain, "http://")

	loginCmd := exec.Command("docker", "login", registryDomain, "-u", user, "-p", pass)
	if out, err := loginCmd.CombinedOutput(); err != nil {
		return fmt.Errorf("login failed: %s", string(out))
	}

	pushCmd := exec.Command("docker", "push", imageTag)
	if out, err := pushCmd.CombinedOutput(); err != nil {
		return fmt.Errorf("push failed: %s", string(out))
	}

	return nil
}

func GetEncodedRegistryAuth(user, pass string) (string, error) {
	authConfig := registry.AuthConfig{
		Username: user,
		Password: pass,
	}
	encodedJSON, err := json.Marshal(authConfig)
	if err != nil {
		return "", err
	}
	return base64.URLEncoding.EncodeToString(encodedJSON), nil
}
