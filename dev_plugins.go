//go:build linux && !production && !android

package main

import "os"

func developmentPluginPackages() string {
	return os.Getenv("MILO_DEV_PLUGIN_PACKAGES")
}
