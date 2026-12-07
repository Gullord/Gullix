//go:build linux && !android

package tun

func AddHost(ip, hostname string) error { return addHost(ip, hostname) }

func RemoveHost(hostname string) error { return removeHost(hostname) }
