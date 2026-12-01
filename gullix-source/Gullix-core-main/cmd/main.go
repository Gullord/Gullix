package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"core/desktopinit"
	"core/tui"
)

var version = "0.7.4"

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "Gullix TUI:", err)
		os.Exit(1)
	}
}

func run() error {
	directory := flag.String("data-dir", "", "Gullix identity and configuration directory")
	binary := flag.String("core", "", "path to gullix-core for managed launches")
	initName := flag.String("init", "", "create a new identity with this name and exit")
	check := flag.Bool("status", false, "print authenticated local core status as JSON")
	showVersion := flag.Bool("version", false, "print the terminal client version")
	flag.Parse()
	if *showVersion {
		fmt.Println(version)
		return nil
	}
	if flag.NArg() != 0 || (*initName != "" && *check) {
		return fmt.Errorf("invalid options; use --help")
	}
	dir, err := tui.DataDirectory(*directory)
	if err != nil {
		return err
	}
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	if *initName != "" {
		identity, err := desktopinit.Create(dir, *initName)
		if err != nil {
			return err
		}
		return json.NewEncoder(os.Stdout).Encode(identity)
	}
	if *check {
		return tui.WriteStatus(ctx, dir, os.Stdout)
	}
	return tui.Run(ctx, dir, *binary, version)
}
