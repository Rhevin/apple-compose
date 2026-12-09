package cmd

import (
	"fmt"
	"os"
	"sort"
	"strings"

	"github.com/compose-spec/compose-go/v2/types"
	"github.com/rhevin/apple-compose/internal/backend"
	"github.com/rhevin/apple-compose/internal/compose"
)

// topologicalOrder wraps compose.TopologicalOrder for use in cmd package.
func topologicalOrder(project *types.Project) ([]string, error) {
	return compose.TopologicalOrder(project)
}

func stopOptionsForService(project *types.Project, serviceName string) backend.StopOptions {
	if project == nil {
		return backend.StopOptions{}
	}
	svc, err := project.GetService(serviceName)
	if err != nil {
		return backend.StopOptions{}
	}
	return backend.StopOptionsFromService(svc)
}

// serviceNotFound returns a helpful error listing available service names.
func serviceNotFound(name string, project *types.Project) error {
	names := make([]string, 0, len(project.Services))
	for n := range project.Services {
		names = append(names, n)
	}
	sort.Strings(names)
	return fmt.Errorf("service %q not found\n\nAvailable services: %s", name, strings.Join(names, ", "))
}

// syncHosts updates peer /etc/hosts entries after containers started; a failure only warns.
func syncHosts(project *types.Project) {
	if project == nil {
		fmt.Fprintln(os.Stderr, "WARNING: no compose file; run `apple-compose up` to refresh peer /etc/hosts entries")
		return
	}
	if err := backend.SyncHosts(project.Name, project.Services); err != nil {
		fmt.Fprintf(os.Stderr, "WARNING: refreshing peer /etc/hosts entries: %v\n", err)
	}
}
