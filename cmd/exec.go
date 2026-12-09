package cmd

import (
	"os"
	"os/exec"

	"github.com/rhevin/apple-compose/internal/backend"
	"github.com/spf13/cobra"
)

var (
	execTTY         bool
	execInteractive bool
)

var execCmd = &cobra.Command{
	Use:   "exec [flags] <service> <command> [args...]",
	Short: "Execute a command in a running container",
	Args:  cobra.MinimumNArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		proj, err := resolveProjectName()
		if err != nil {
			return err
		}
		c := exec.Command("container", execArgs(proj, args)...)
		c.Stdin = os.Stdin
		c.Stdout = os.Stdout
		c.Stderr = os.Stderr
		return c.Run()
	},
}

func execArgs(proj string, args []string) []string {
	out := []string{"exec"}
	if execTTY {
		out = append(out, "--tty")
	}
	if execInteractive {
		out = append(out, "--interactive")
	}
	out = append(out, backend.ContainerName(proj, args[0]))
	return append(out, args[1:]...)
}

func init() {
	execCmd.Flags().BoolVarP(&execTTY, "tty", "t", false, "Allocate a TTY")
	execCmd.Flags().BoolVarP(&execInteractive, "interactive", "i", false, "Keep STDIN open")
	// Stop flag parsing at the service name so the command keeps its own flags (ls -la, sh -c).
	execCmd.Flags().SetInterspersed(false)
}
