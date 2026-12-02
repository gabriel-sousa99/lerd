package proxyops

import (
	"github.com/gabriel-sousa99/lerd/internal/certs"
	"github.com/gabriel-sousa99/lerd/internal/config"
	"github.com/gabriel-sousa99/lerd/internal/reqstats"
	"github.com/gabriel-sousa99/lerd/internal/webserver"
)

// Test hook.
var unsecureCertFn = certs.UnsecureProxy

// Remove deletes the proxy, removes its vhost + cert files.
func Remove(name string) error {
	p, err := config.FindProxy(name)
	if err != nil {
		return err
	}
	sites := boundSites(*p)
	if p.Managed {
		_ = RemoveManagedQuadlet(name)
	}
	_ = webserver.RemoveSite(p.PrimaryDomain())
	if p.Secured {
		_ = unsecureCertFn(*p)
	}
	if err := config.RemoveProxy(name); err != nil {
		return err
	}
	_ = reqstats.RemoveKey(config.RequestStatsFile(), reqstats.ProxyKey(name))
	_ = nginxReloadFn()
	unbindSitesEnv(sites)
	if p.Path != "" {
		_ = revertFrontendFn(p.Path)
	}
	return nil
}
