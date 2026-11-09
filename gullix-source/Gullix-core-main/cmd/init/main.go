package main

import (
	"context"
	"core/account"
	"core/desktopinit"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
)

func main() {
	dir := flag.String("dir", "", "application data directory")
	name := flag.String("name", "我的电脑", "device name")
	action := flag.String("account", "", "activate (key on stdin) or check")
	flag.Parse()
	if *dir == "" {
		fmt.Fprintln(os.Stderr, "--dir is required")
		os.Exit(2)
	}
	var result any
	var err error
	if *action != "" {
		var client *account.Client
		client, err = account.DefaultClient()
		if err == nil {
			switch *action {
			case "activate":
				var data []byte
				data, err = io.ReadAll(io.LimitReader(os.Stdin, 1024))
				if err == nil {
					result, err = client.Activate(context.Background(), *dir, strings.TrimSpace(string(data)))
				}
			case "check":
				result, err = client.Check(context.Background(), *dir)
			default:
				err = fmt.Errorf("unknown account action")
			}
		}
	} else {
		result, err = desktopinit.Create(*dir, *name)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if err = json.NewEncoder(os.Stdout).Encode(result); err != nil {
		os.Exit(1)
	}
}
