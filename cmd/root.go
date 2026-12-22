package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"golang.org/x/term"

	"github.com/shellhaki/pingtext/internal/clipboard"
	"github.com/shellhaki/pingtext/internal/instructions"
	"github.com/shellhaki/pingtext/internal/tui"
)

type ExitError struct {
	Code int
	Err  error
}

func (e *ExitError) Error() string { return e.Err.Error() }
func (e *ExitError) Unwrap() error { return e.Err }

var (
	printOnly bool
	exclude   string
)

func newRootCmd(version string) *cobra.Command {
	rootCmd := &cobra.Command{
		Use:   "pingtext",
		Short: "Give an AI coding agent instructions to write pingtext.md for Pingback.",
		Long: `pingtext prints or copies instructions for an AI coding agent to
write pingtext.md in a project, and checks it for secrets.

On a terminal it opens an interactive view. When piped it prints
directly. Use --print to always print, and --exclude to leave topics out.`,
		SilenceUsage:  true,
		SilenceErrors: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			text := instructions.Build(exclude)
			if printOnly {
				_, err := fmt.Fprint(cmd.OutOrStdout(), text)
				return err
			}
			if term.IsTerminal(int(os.Stdout.Fd())) {
				if err := tui.Run(text); err != nil {
					return err
				}
				return nil
			}
			return deliver(cmd, text)
		},
	}
	rootCmd.Flags().BoolVar(&printOnly, "print", false, "print instructions to stdout only (pipe-safe)")
	rootCmd.Flags().StringVar(&exclude, "exclude", "", "comma-separated topics to leave out, e.g. billing,admin")
	rootCmd.Flags().BoolP("version", "v", false, "show version")
	rootCmd.AddCommand(newCheckCmd())
	rootCmd.SetVersionTemplate(version + "\n")
	rootCmd.Version = version
	return rootCmd
}

func deliver(cmd *cobra.Command, text string) error {
	if err := clipboard.Copy(text); err == nil {
		_, err := fmt.Fprintln(cmd.OutOrStdout(), "Copied to clipboard. Paste it into your coding agent.")
		return err
	}
	_, err := fmt.Fprint(cmd.OutOrStdout(), text)
	if err != nil {
		return err
	}
	fmt.Fprintln(cmd.ErrOrStderr(), "Clipboard unavailable — instructions printed to stdout. Copy them and paste into your coding agent.")
	return nil
}

func Execute(version string) error {
	return newRootCmd(version).Execute()
}
