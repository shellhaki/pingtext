package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/shellhaki/pingtext/internal/check"
)

func newCheckCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "check [file]",
		Short: "Scan pingtext.md for secrets and things not to upload.",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			file := "pingtext.md"
			if len(args) == 1 {
				file = args[0]
			}
			content, err := os.ReadFile(file)
			if err != nil {
				fmt.Fprintf(cmd.ErrOrStderr(), "check: cannot read file: %s\n", file)
				return &ExitError{Code: 2, Err: err}
			}
			findings := check.ScanText(string(content))
			for _, f := range findings {
				fmt.Fprintln(cmd.OutOrStdout(), f.String())
			}
			if len(findings) == 0 {
				fmt.Fprintln(cmd.OutOrStdout(), "check: clean")
			}
			if check.HasErrors(findings) {
				return &ExitError{Code: 1, Err: fmt.Errorf("check: %d error(s) found", len(findings))}
			}
			return nil
		},
	}
}
