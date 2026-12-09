package cmd

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/compose-spec/compose-go/v2/loader"
	"github.com/rhevin/apple-compose/internal/backend"
	"github.com/spf13/cobra"
)

var psCmd = &cobra.Command{
	Use:   "ps",
	Short: "List containers",
	RunE: func(cmd *cobra.Command, args []string) error {
		proj, err := resolveProjectName()
		if err != nil {
			return err
		}
		return backend.PS(proj)
	},
}

// resolveProjectName returns the project name without requiring a compose file.
// Priority: --project-name > compose file (COMPOSE_PROJECT_NAME, name:, folder) >
// COMPOSE_PROJECT_NAME > folder of the default compose file path.
func resolveProjectName() (string, error) {
	if projectName != "" {
		return projectName, nil
	}
	if project, err := loadProject(); err == nil {
		return project.Name, nil
	}
	name := os.Getenv("COMPOSE_PROJECT_NAME")
	if name == "" {
		abs, _ := filepath.Abs(composeFilesOrDefault()[0])
		name = loader.NormalizeProjectName(filepath.Base(filepath.Dir(abs)))
	}
	// An empty name would match every container without our labels.
	if name == "" || name != loader.NormalizeProjectName(name) {
		return "", fmt.Errorf("cannot determine a valid project name (got %q); pass -p or a compose file", name)
	}
	return name, nil
}

// resolveTargets returns service names to act on without requiring a compose file.
// If args provided, uses them directly.
// If no args, tries to load compose file for ordered list; falls back to nil (caller handles).
func resolveTargets(_ string, args []string) []string {
	if len(args) > 0 {
		return args
	}
	if project, err := loadProject(); err == nil {
		if order, err := topologicalOrder(project); err == nil {
			return order
		}
	}
	return nil
}
