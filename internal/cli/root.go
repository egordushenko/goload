package cli

import (
	"fmt"
	"io"

	"github.com/spf13/cobra"
)

func NewRootCommand(version string, out, errOut io.Writer) *cobra.Command {
	cmd := &cobra.Command{
		Use:           "goload",
		Short:         "HTTP load testing with YAML scenarios",
		SilenceUsage:  true,
		SilenceErrors: true,
	}
	cmd.SetOut(out)
	cmd.SetErr(errOut)
	cmd.AddCommand(newRunCommand(out), newVersionCommand(version, out))
	return cmd
}

func newVersionCommand(version string, out io.Writer) *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: "Print version",
		RunE: func(_ *cobra.Command, _ []string) error {
			_, err := fmt.Fprintln(out, version)
			return err
		},
	}
}
