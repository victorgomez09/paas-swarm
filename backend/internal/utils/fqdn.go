package utils

import (
	"fmt"

	"github.com/victorgomez09/paas-swarm/internal/models"
)

func ResolveAppDomain(env models.Environment, baseDomain string) string {
	if !env.AutoSubdomain {
		return baseDomain
	}

	prefix := env.SubdomainPrefix
	if prefix == "" {
		prefix = env.Name
	}

	return fmt.Sprintf("%s.%s", prefix, baseDomain)
}
