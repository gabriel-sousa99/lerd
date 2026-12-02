package siteinfo

import (
	"slices"
	"testing"

	"github.com/gabriel-sousa99/lerd/internal/config"
)

// A linked site is offered what its packages suggest, minus what it already
// uses and what the user turned down for it, with the reason kept. A package
// whose alternative the site already runs, valkey for drupal/redis, is quiet.
func TestSuggestedServices(t *testing.T) {
	none := func(string) bool { return false }
	pkg := []config.ServiceSuggestion{
		{Name: "redis", Package: "predis/predis"},
		{Name: "solr", Reason: "Search backend", Package: "drupal/search_api_solr"},
		{Name: "selenium", Package: "laravel/dusk"},
		{Name: "redis", Package: "drupal/redis"},
		{Name: "valkey", Package: "drupal/redis"},
	}
	got := suggestedServices(pkg, []string{"mysql", "valkey"}, []string{"selenium"}, none, none)
	want := []config.ServiceSuggestion{
		{Name: "redis", Package: "predis/predis"},
		{Name: "solr", Reason: "Search backend", Package: "drupal/search_api_solr"},
	}
	if !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
	if got := suggestedServices(nil, []string{"mysql"}, nil, none, none); got != nil {
		t.Errorf("no package suggestions should give nil, got %v", got)
	}
}

// A package's service whose role the site fills with a drop-in it picked,
// valkey for redis, is answered even though the package never named valkey.
func TestSuggestedServicesQuietOnceARoleIsFilled(t *testing.T) {
	none := func(string) bool { return false }
	pkg := []config.ServiceSuggestion{{Name: "redis", Package: "predis/predis"}}
	filled := func(role string) bool { return role == "redis" }
	if got := suggestedServices(pkg, []string{"valkey"}, nil, filled, none); got != nil {
		t.Errorf("a filled role is still offered: %v", got)
	}
}

// A service whose framework detect rules match the env file is offered back,
// so one removed from the site can be added again. A role the site already
// fills, postgres through postgres-pgvector, and a dismissed one stay quiet.
func TestEnvSuggestedServices(t *testing.T) {
	defs := map[string]config.FrameworkServiceDef{
		"mailpit":  {Detect: []config.FrameworkServiceDetect{{Key: "MAIL_HOST"}}},
		"postgres": {Detect: []config.FrameworkServiceDetect{{Key: "DB_CONNECTION", ValuePrefix: "pgsql"}}},
		"mysql":    {Detect: []config.FrameworkServiceDetect{{Key: "DB_CONNECTION", ValuePrefix: "mysql"}}},
		"redis":    {Detect: []config.FrameworkServiceDetect{{Key: "REDIS_HOST"}}},
		"rustfs":   {},
	}
	env := map[string]string{"MAIL_HOST": "mailhog", "DB_CONNECTION": "pgsql", "REDIS_HOST": "127.0.0.1"}
	covered := func(name string) bool { return name == "postgres" }

	got := envSuggestedServices(defs, env, []string{"redis"}, covered)
	want := []config.ServiceSuggestion{{Name: "mailpit", Reason: "The env file sets MAIL_HOST"}}
	if !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}
