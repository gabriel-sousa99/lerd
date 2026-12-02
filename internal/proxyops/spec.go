package proxyops

import (
	"strings"

	"github.com/gabriel-sousa99/lerd/internal/config"
	"github.com/gabriel-sousa99/lerd/internal/webserver"
)

// findSiteFn is injectable so tests can resolve sites without a real
// sites.yaml. Production wires to config.FindSite.
var findSiteFn = config.FindSite

// resolveProxySpec turns a fullstack config.Proxy into the fully-resolved
// data the nginx package needs: every site target carries an absolute
// docroot and PHP short version; routes that hit the same site share one
// named location so the fastcgi block is emitted once.
func resolveProxySpec(p config.Proxy) (webserver.ProxyVhostSpec, error) {
	if err := config.ValidateProxyRoutes(p.Routes); err != nil {
		return webserver.ProxyVhostSpec{}, err
	}

	base, err := resolveTarget(p.Site, p.UpstreamPort, p.UpstreamHost)
	if err != nil {
		return webserver.ProxyVhostSpec{}, err
	}

	spec := webserver.ProxyVhostSpec{
		Domain:         p.PrimaryDomain(),
		Domains:        p.Domains,
		Secured:        p.Secured,
		UpstreamScheme: p.EffectiveUpstreamScheme(),
		RequestTimeout: p.EffectiveTimeoutSeconds(86400),
		Base:           base,
	}
	for _, r := range p.Routes {
		t, err := resolveTarget(r.Site, r.UpstreamPort, r.UpstreamHost)
		if err != nil {
			return webserver.ProxyVhostSpec{}, err
		}
		spec.Routes = append(spec.Routes, webserver.ProxyRouteSpec{Path: r.Path, Target: t})
	}
	return spec, nil
}

// resolveTarget builds a webserver.ProxyTarget from a (site | port) pair. site
// wins when set; otherwise it's a port target defaulting the host.
func resolveTarget(site string, port int, host string) (webserver.ProxyTarget, error) {
	if site != "" {
		s, err := findSiteFn(site)
		if err != nil {
			return webserver.ProxyTarget{}, err
		}
		public := s.PublicDir
		if public == "" {
			public = "public"
		}
		return webserver.ProxyTarget{
			IsSite:       true,
			SiteName:     s.Name,
			DocRoot:      strings.TrimRight(s.Path, "/") + "/" + public,
			PHPShort:     strings.ReplaceAll(s.PHPVersion, ".", ""),
			LocationName: sanitizeLocation(s.Name),
		}, nil
	}
	h := host
	if h == "" {
		h = defaultUpstreamHost
	}
	return webserver.ProxyTarget{UpstreamPort: port, UpstreamHost: h}, nil
}

// sanitizeLocation maps a site name to a safe nginx named-location label,
// e.g. "retencao-api" -> "site_retencao_api".
func sanitizeLocation(name string) string {
	var b strings.Builder
	b.WriteString("site_")
	for _, r := range name {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9':
			b.WriteRune(r)
		default:
			b.WriteByte('_')
		}
	}
	return b.String()
}
