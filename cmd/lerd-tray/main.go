package main

import (
	"flag"
	"os"

	"github.com/gabriel-sousa99/lerd/internal/tray"

	"github.com/gabriel-sousa99/lerd/internal/daemon"
)

func main() {
	daemon.TuneRuntime()
	var mono bool
	flag.BoolVar(&mono, "mono", false, "Draw a plain white single-colour icon in place of the default (kept for existing launch agents)")
	flag.Parse()
	if err := tray.Run(mono); err != nil {
		os.Exit(1)
	}
}
