package compose

import (
	"fmt"
	"maps"
	"slices"

	"github.com/compose-spec/compose-go/v2/types"
)

// TopologicalOrder returns service names in dependency order (dependencies first).
// Ties are broken by name so up/down/stop act in the same order on every run.
func TopologicalOrder(project *types.Project) ([]string, error) {
	visited := map[string]bool{}
	inStack := map[string]bool{}
	var order []string

	var visit func(name string) error
	visit = func(name string) error {
		if inStack[name] {
			return fmt.Errorf("circular dependency detected at service %q", name)
		}
		if visited[name] {
			return nil
		}
		inStack[name] = true
		svc, err := project.GetService(name)
		if err != nil {
			return err
		}
		for _, dep := range slices.Sorted(maps.Keys(svc.DependsOn)) {
			if err := visit(dep); err != nil {
				return err
			}
		}
		inStack[name] = false
		visited[name] = true
		order = append(order, name)
		return nil
	}

	for _, name := range slices.Sorted(maps.Keys(project.Services)) {
		if err := visit(name); err != nil {
			return nil, err
		}
	}
	return order, nil
}
