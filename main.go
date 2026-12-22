package main

import (
	"errors"
	"fmt"
	"os"

	"github.com/shellhaki/pingtext/cmd"
)

var version = "0.1.0"

func main() {
	if err := cmd.Execute(version); err != nil {
		var ee *cmd.ExitError
		if errors.As(err, &ee) {
			os.Exit(ee.Code)
		}
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}
