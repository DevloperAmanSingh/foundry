package deployer

import (
	"fmt"
	"os"
	"path/filepath"

	"foundry/internal/config"
	"foundry/internal/models"

	"gopkg.in/yaml.v3"
)

type ProxyWriter struct {
	cfg *config.Config
}

func NewProxyWriter(cfg *config.Config) *ProxyWriter {
	return &ProxyWriter{cfg: cfg}
}

func (p *ProxyWriter) WriteConfig(project *models.Project, hostPort int) error {
	subdomain := project.Subdomain
	if subdomain == nil || *subdomain == "" {
		fallback := project.ID.String()
		subdomain = &fallback
	}

	host := fmt.Sprintf("%s.%s", *subdomain, p.cfg.BaseDomain)

	config := map[string]interface{}{
		"http": map[string]interface{}{
			"routers": map[string]interface{}{
				project.ID.String(): map[string]interface{}{
					"rule":    fmt.Sprintf("Host(`%s`)", host),
					"service": project.ID.String(),
				},
			},
			"services": map[string]interface{}{
				project.ID.String(): map[string]interface{}{
					"loadBalancer": map[string]interface{}{
						"servers": []map[string]string{{
							"url": fmt.Sprintf("http://host.docker.internal:%d", hostPort),
						}},
					},
				},
			},
		},
	}

	data, err := yaml.Marshal(config)
	if err != nil {
		return err
	}

	if err := os.MkdirAll(p.cfg.TraefikConfigPath, 0755); err != nil {
		return err
	}

	path := filepath.Join(p.cfg.TraefikConfigPath, fmt.Sprintf("%s.yml", project.ID.String()))
	return os.WriteFile(path, data, 0644)
}
