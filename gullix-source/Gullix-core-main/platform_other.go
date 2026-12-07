//go:build !darwin

package main

func runPlatformHelper([]string) (bool, error) { return false, nil }
