package cmd

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
	"sync"

	"github.com/rhevin/apple-compose/internal/backend"
	"github.com/spf13/cobra"
)

var follow bool

var logsCmd = &cobra.Command{
	Use:   "logs [service...]",
	Short: "Fetch logs from service containers",
	RunE: func(cmd *cobra.Command, args []string) error {
		proj, err := resolveProjectName()
		if err != nil {
			return err
		}
		targets := resolveTargets(proj, args)

		if len(targets) == 0 {
			return fmt.Errorf("no services found — specify a service name or use -f to point to a compose file")
		}

		if len(targets) == 1 {
			cName := backend.ContainerName(proj, targets[0])
			return backend.Logs(cName, follow)
		}

		// Multiple services: fan out goroutines, prefix each line with service name
		var wg sync.WaitGroup
		for _, name := range targets {
			wg.Add(1)
			go func(svc string) {
				defer wg.Done()
				cName := backend.ContainerName(proj, svc)
				streamLogs(cName, svc, follow)
			}(name)
		}
		wg.Wait()
		return nil
	},
}

func streamLogs(containerName, prefix string, follow bool) {
	args := []string{"logs"}
	if follow {
		args = append(args, "--follow")
	}
	args = append(args, containerName)

	c := exec.Command("container", args...)
	stdout, err := c.StdoutPipe()
	if err != nil {
		fmt.Printf("[%s] error: %v\n", prefix, err)
		return
	}
	c.Stderr = c.Stdout
	if err := c.Start(); err != nil {
		fmt.Printf("[%s] error: %v\n", prefix, err)
		return
	}

	prefixLines(stdout, os.Stdout, prefix)
	_ = c.Wait()
}

// prefixLines copies r to w with "[prefix] " before each line. Unlike
// bufio.Scanner it has no line-length limit, so a huge log line cannot stall
// the reader (and with --follow, block the container's output forever).
func prefixLines(r io.Reader, w io.Writer, prefix string) {
	br := bufio.NewReader(r)
	for {
		line, err := br.ReadString('\n')
		if line != "" {
			if _, werr := fmt.Fprintf(w, "[%s] %s\n", prefix, strings.TrimSuffix(line, "\n")); werr != nil {
				return
			}
		}
		if err != nil {
			return
		}
	}
}

func init() {
	logsCmd.Flags().BoolVar(&follow, "follow", false, "Follow log output")
}
