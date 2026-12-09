package cmd

import (
	"fmt"
	"maps"
	"os"
	"slices"

	"github.com/rhevin/apple-compose/internal/backend"
	"github.com/spf13/cobra"
)

var (
	configServices bool
	configQuiet    bool
	configFormat   string
)

var configCmd = &cobra.Command{
	Use:   "config",
	Short: "Parse and print the resolved compose file",
	RunE: func(cmd *cobra.Command, args []string) error {
		project, err := loadProject()
		if err != nil {
			return fmt.Errorf("loading compose file: %w", err)
		}

		backend.WarnUnsupportedKeys(os.Stderr, project)

		if configQuiet {
			return nil
		}

		if configServices {
			for _, name := range slices.Sorted(maps.Keys(project.Services)) {
				fmt.Println(name)
			}
			return nil
		}

		switch configFormat {
		case "", "yaml":
			out, err := project.MarshalYAML()
			if err != nil {
				return err
			}
			_, err = os.Stdout.Write(out)
			return err
		case "json":
			out, err := project.MarshalJSON()
			if err != nil {
				return err
			}
			_, err = fmt.Println(string(out))
			return err
		default:
			return fmt.Errorf("unknown format %q (supported: yaml, json)", configFormat)
		}
	},
}

func init() {
	configCmd.Flags().BoolVar(&configServices, "services", false, "Print service names, one per line")
	configCmd.Flags().BoolVarP(&configQuiet, "quiet", "q", false, "Only validate the configuration, don't print anything")
	configCmd.Flags().StringVar(&configFormat, "format", "", "Output format (yaml or json)")
}
