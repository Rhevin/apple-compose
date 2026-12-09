package cmd

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/compose-spec/compose-go/v2/types"
	"github.com/spf13/cobra"
)

var portProtocol string

var portCmd = &cobra.Command{
	Use:   "port <service> <private-port>",
	Short: "Print the public port for a service port binding",
	Args:  cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		project, err := loadProject()
		if err != nil {
			return fmt.Errorf("loading compose file: %w", err)
		}

		svcName := args[0]
		svc, err := project.GetService(svcName)
		if err != nil {
			return serviceNotFound(svcName, project)
		}

		if addr, ok := publicPort(svc.Ports, args[1], portProtocol); ok {
			fmt.Println(addr)
			return nil
		}
		return fmt.Errorf("no published port found for %s:%s/%s", svcName, args[1], portProtocol)
	},
}

// publicPort returns host:port for the binding of privatePort/protocol.
func publicPort(ports []types.ServicePortConfig, privatePort, protocol string) (string, bool) {
	for _, p := range ports {
		proto := p.Protocol
		if proto == "" {
			proto = "tcp"
		}
		if strconv.Itoa(int(p.Target)) != privatePort || !strings.EqualFold(proto, protocol) {
			continue
		}
		host := p.HostIP
		if host == "" {
			host = "0.0.0.0"
		}
		return host + ":" + p.Published, true
	}
	return "", false
}

func init() {
	portCmd.Flags().StringVar(&portProtocol, "protocol", "tcp", "tcp or udp")
}
