//go:build linux

package cli

import (
	"errors"

	"github.com/gabriel-sousa99/lerd/internal/platform"
	"github.com/gabriel-sousa99/lerd/internal/wsl"
)

func openBrowser(url string) error {
	if wsl.IsWSL() {
		return wsl.Open(url)
	}
	cmd := platform.OpenCommand(url)
	if cmd == nil {
		return errors.New("no browser opener found; install xdg-utils")
	}
	return cmd.Start()
}
