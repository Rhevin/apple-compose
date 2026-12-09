package cmd

import (
	"bytes"
	"fmt"
	"strings"

	"github.com/spf13/cobra"
)

var imagesCmd = &cobra.Command{
	Use:   "images [service...]",
	Short: "List images used by service containers",
	RunE: func(cmd *cobra.Command, args []string) error {
		project, err := loadProject()
		if err != nil {
			return fmt.Errorf("loading compose file: %w", err)
		}
		order, err := topologicalOrder(project)
		if err != nil {
			return err
		}
		targets := serviceTargets(order, args)

		var buf bytes.Buffer
		fmt.Fprintf(&buf, "%-20s %-45s\n", "SERVICE", "IMAGE")
		fmt.Fprintf(&buf, "%s\n", strings.Repeat("-", 66))

		for _, name := range targets {
			fmt.Fprintf(&buf, "%-20s %-45s\n", name, project.Services[name].Image)
		}

		fmt.Print(buf.String())
		return nil
	},
}
