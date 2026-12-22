package main

import (
	"errors"
	"fmt"
	"os"
	"runtime/debug"
	"strings"

	"github.com/shellhaki/pingtext/cmd"
)

var version string

func main() {
	if err := cmd.Execute(resolveVersion()); err != nil {
		var ee *cmd.ExitError
		if errors.As(err, &ee) {
			os.Exit(ee.Code)
		}
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func resolveVersion() string {
	if version != "" {
		return version
	}
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return "0.0.0-dev"
	}
	v := info.Main.Version
	if v == "" || v == "(devel)" {
		return "0.0.0-dev"
	}
	return strings.TrimPrefix(v, "v")
}
