// Package origin centralises every URL lerd fetches its own assets from: release
// binaries, the framework and service stores, the changelog, and the GHCR base
// images. Each endpoint is overridable via its environment variable for tests
// and mirrors.
//
// Oracle fork: the artefacts this repository publishes itself — releases, the
// changelog and the PHP-FPM base images, which carry the Oracle Instant Client
// and oci8 — are served from the fork. The framework and service stores are not
// forked, so they keep pointing at upstream's lerd-env org and stay current.
package origin

import (
	"fmt"
	"net/url"
	"os"
	"strings"
)

const (
	owner          = "gabriel-sousa99"      // GHCR namespace for the Oracle base images
	mainRepo       = "gabriel-sousa99/lerd" // releases, installer, changelog
	frameworksRepo = "lerd-env/frameworks"
	servicesRepo   = "lerd-env/services"

	// defaultBranch is the fork's default branch, where the Oracle work lives.
	// The fork's `main` still tracks upstream, so anything fetched by raw URL
	// has to name this branch explicitly or it silently serves upstream's file.
	defaultBranch = "oracle-oci8-support"
	nativePHPRepo = "lerd-env/php" // static PHP builds for the native runtime
)

// StoreBaseURLs returns the framework-store base. The definitions live under a
// frameworks/ subdir (index.json + <name>.yaml), not at the repo root.
func StoreBaseURLs() []string {
	if list := splitList(os.Getenv("LERD_STORE_BASE_URL")); len(list) > 0 {
		return list
	}
	return []string{"https://raw.githubusercontent.com/" + frameworksRepo + "/main/frameworks"}
}

// StoreHost returns the hostname of the framework store, or "" when the base
// carries none. Probes that need a name the install actually fetches take it
// from here so a self-hosted store is tested rather than one lerd never calls.
func StoreHost() string {
	u, err := url.Parse(StoreBaseURLs()[0])
	if err != nil {
		return ""
	}
	return u.Hostname()
}

// StoreSchema is the definition schema this binary reads. The store publishes a
// rendered tree per schema, and the unprefixed path is schema 1: every binary up
// to 1.35.0 computes that URL for itself and cannot be taught another, so it has
// to keep meaning what those binaries expect. A newer schema lives under its own
// prefix, which only a binary that knows the schema asks for.
const StoreSchema = 3

// schemaBases lists a store's trees from the given schema down to the
// unprefixed path, which is schema 1 and has no prefix of its own.
//
// Every tree in between is named, not just the ends. A definition a schema
// introduced lives in that schema's tree alone and is deliberately absent from
// the ones below, so a binary that jumped straight from its own schema to the
// unprefixed path would 404 twice over a preset it is perfectly able to run.
func schemaBases(base string, schema int, leaf string) []string {
	out := make([]string, 0, schema)
	for v := schema; v > 1; v-- {
		out = append(out, fmt.Sprintf("%s/schema/%d/%s", base, v, leaf))
	}
	return append(out, base+"/"+leaf)
}

// ServiceStoreBaseURLs returns the service-preset-store bases, newest schema
// first, down to the legacy unprefixed path. A binary running against a store
// that has not published its schema yet resolves through the ones below.
func ServiceStoreBaseURLs() []string {
	if list := splitList(os.Getenv("LERD_SERVICES_BASE_URL")); len(list) > 0 {
		return list
	}
	return schemaBases("https://raw.githubusercontent.com/"+servicesRepo+"/main", StoreSchema, "services")
}

// RepoURL is the project's home on GitHub, as lerd about shows it.
func RepoURL() string { return "https://github.com/" + mainRepo }

// ReleaseBaseURLs lists GitHub releases bases.
func ReleaseBaseURLs() []string {
	if list := splitList(os.Getenv("LERD_RELEASES_URL")); len(list) > 0 {
		return list
	}
	return []string{"https://github.com/" + mainRepo + "/releases"}
}

// ReleaseDownloadBases lists release-asset download bases.
func ReleaseDownloadBases() []string {
	if list := splitList(os.Getenv("LERD_RELEASE_DOWNLOAD_URL")); len(list) > 0 {
		return list
	}
	out := ReleaseBaseURLs()
	for i := range out {
		out[i] += "/download"
	}
	return out
}

// ReleaseAPIBaseURLs lists GitHub API bases.
func ReleaseAPIBaseURLs() []string {
	if list := splitList(os.Getenv("LERD_RELEASES_API_URL")); len(list) > 0 {
		return list
	}
	return []string{"https://api.github.com/repos/" + mainRepo}
}

// ToolsManifestURLs lists raw URLs of the pinned host-tool manifest
// (internal/tools/tools.yaml); the embedded copy is the fallback when none
// answer.
//
// Oracle fork: read from the fork's default branch, for the same reason
// ChangelogURLs does. main tracks upstream, so a manifest fetched from there
// serves upstream's pins rather than this fork's.
func ToolsManifestURLs() []string {
	if list := splitList(os.Getenv("LERD_TOOLS_URL")); len(list) > 0 {
		return list
	}
	return []string{"https://raw.githubusercontent.com/" + mainRepo + "/" + defaultBranch + "/internal/tools/tools.yaml"}
}

// NativePHPManifestURLs lists raw URLs of the native PHP pins. They live in
// their own repository because the builds are published there, on the cadence
// PHP releases patches rather than lerd's.
func NativePHPManifestURLs() []string {
	if list := splitList(os.Getenv("LERD_NATIVE_PHP_URL")); len(list) > 0 {
		return list
	}
	return []string{"https://raw.githubusercontent.com/" + nativePHPRepo + "/main/native-php.yaml"}
}

// ExtraToolHosts lists additional hosts a published tool manifest may point at,
// for a test rig or a mirror. Empty by default: the built-in allowlist is what a
// normal install trusts.
func ExtraToolHosts() []string { return splitList(os.Getenv("LERD_TOOLS_HOSTS")) }

// ChangelogURLs lists raw changelog URLs for the given tag. An empty tag falls
// back to the fork's default branch.
//
// Oracle fork: two corrections over upstream's path. The fork's default branch
// is oracle-oci8-support, not main (main tracks upstream and carries none of the
// fork's entries), and the repo-root CHANGELOG.md is a symlink — raw.github
// serves a symlink's target *path* as the body, so that URL returned the literal
// string "docs/changelog.md" with a 200 and `lerd whatsnew` rendered nothing.
// Fetch the real file on the real branch instead.
func ChangelogURLs(tag string) []string {
	if list := splitList(os.Getenv("LERD_CHANGELOG_URL")); len(list) > 0 {
		return list
	}
	ref := defaultBranch
	if tag != "" {
		ref = "v" + strings.TrimPrefix(tag, "v")
	}
	return []string{"https://raw.githubusercontent.com/" + mainRepo + "/" + ref + "/docs/changelog.md"}
}

// BaseImageRefs lists GHCR refs for a prebuilt PHP-FPM base image, where phpShort
// is the dotless version (e.g. "85") and hash pins the image to the embedded
// Containerfile template.
func BaseImageRefs(phpShort, hash string) []string {
	suffix := "/lerd-php" + phpShort + "-fpm-base:" + hash
	if v := os.Getenv("LERD_BASE_IMAGE_REGISTRY"); v != "" {
		return []string{v + suffix}
	}
	return []string{"ghcr.io/" + owner + suffix}
}

// splitList parses a comma-separated override into trimmed, non-empty entries.
func splitList(v string) []string {
	var out []string
	for _, p := range strings.Split(v, ",") {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}
