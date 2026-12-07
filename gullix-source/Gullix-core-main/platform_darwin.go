package main

import "core/tun"

func runPlatformHelper(args []string) (bool, error) {
	if len(args) == 0 || args[0] != "--macos-tun-helper" {
		return false, nil
	}
	return true, tun.ServeMacHelper(args[1:])
}
