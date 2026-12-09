package backend

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"

	"github.com/compose-spec/compose-go/v2/types"
)

// LabelOneOff marks `run` containers so they are not listed as service peers.
const LabelOneOff = "com.apple-compose.oneoff"

type containerNetworkStatus struct {
	Network     string `json:"network"`
	Hostname    string `json:"hostname"`
	IPv4Address string `json:"ipv4Address"`
}

// projectNetworkIP returns the container IPv4 on the project network, without CIDR suffix.
func projectNetworkIP(c appleContainer, project string) string {
	netName := NetworkName(project)
	for _, n := range c.Status.Networks {
		if n.Network != netName || n.IPv4Address == "" {
			continue
		}
		return strings.SplitN(n.IPv4Address, "/", 2)[0]
	}
	return ""
}

// formatContainerAddresses returns the project-network IPv4 for ps output.
func formatContainerAddresses(c appleContainer, project string) string {
	ip := projectNetworkIP(c, project)
	if ip == "" {
		return "-"
	}
	return ip
}

type hostsEntry struct {
	ip    string
	names []string
}

// Service discovery: every service container gets a writable bind mount of
// ~/.apple-compose/hosts/<project>/<service>/hosts on /etc/hosts. The file holds
// the right peers when the container boots; later IP changes (every create or
// start assigns a new IP) are written in place with `container exec`, which goes
// through the mount, so the host copy always mirrors what the container sees.
// Peers are never recreated just to update /etc/hosts.

func hostsFileContent(entries []hostsEntry) string {
	var b strings.Builder
	fmt.Fprintln(&b, "127.0.0.1\tlocalhost")
	fmt.Fprintln(&b, "::1\tlocalhost ip6-localhost ip6-loopback")
	for _, e := range entries {
		fmt.Fprintf(&b, "%s\t%s\n", e.ip, strings.Join(e.names, " "))
	}
	return b.String()
}

func hostsFilePath(project, service string) string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".apple-compose", "hosts", project, service, "hosts")
}

// writeHostsFile writes the host copy; only valid while the container is not running.
func writeHostsFile(path, content string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, []byte(content), 0o644)
}

// projectHostsEntries lists the running service containers of the project
// (the service itself included) plus its extra_hosts, sorted by IP.
func projectHostsEntries(containers []appleContainer, project string, extra types.HostsList) []hostsEntry {
	byIP := map[string][]string{}
	add := func(ip, name string) {
		if ip != "" && name != "" {
			byIP[ip] = append(byIP[ip], name)
		}
	}

	for _, c := range containers {
		labels := c.Configuration.Labels
		if labels[LabelProject] != project || labels[LabelOneOff] != "" || c.Status.State != "running" {
			continue
		}
		svc := labels[LabelService]
		if svc == "" {
			continue
		}
		ip := projectNetworkIP(c, project)
		add(ip, svc)
		add(ip, ContainerName(project, svc))
	}

	for host, ips := range extra {
		for _, ip := range ips {
			add(ip, host)
		}
	}

	ips := make([]string, 0, len(byIP))
	for ip := range byIP {
		ips = append(ips, ip)
	}
	sort.Strings(ips)

	entries := make([]hostsEntry, 0, len(ips))
	for _, ip := range ips {
		entries = append(entries, hostsEntry{ip: ip, names: uniqueSorted(byIP[ip])})
	}
	return entries
}

func uniqueSorted(in []string) []string {
	seen := make(map[string]struct{}, len(in))
	out := make([]string, 0, len(in))
	for _, s := range in {
		if s == "" {
			continue
		}
		if _, ok := seen[s]; ok {
			continue
		}
		seen[s] = struct{}{}
		out = append(out, s)
	}
	sort.Strings(out)
	return out
}

// prepareHostsFile writes the hosts file a container of svc should boot with.
func prepareHostsFile(path, project string, svc types.ServiceConfig) error {
	containers, err := listContainers()
	if err != nil {
		return err
	}
	if err := writeHostsFile(path, hostsFileContent(projectHostsEntries(containers, project, svc.ExtraHosts))); err != nil {
		return fmt.Errorf("preparing hosts file: %w", err)
	}
	return nil
}

// SyncHosts rewrites /etc/hosts in every running service container of the
// project whose host copy differs from the current peers. Failures (an image
// without sh) are warnings: the container keeps the entries it booted with.
// services (from the compose file) supplies each service's extra_hosts.
func SyncHosts(project string, services map[string]types.ServiceConfig) error {
	containers, err := listContainers()
	if err != nil {
		return err
	}
	for _, c := range containers {
		labels := c.Configuration.Labels
		svcName := labels[LabelService]
		if labels[LabelProject] != project || labels[LabelOneOff] != "" || svcName == "" || c.Status.State != "running" {
			continue
		}
		want := hostsFileContent(projectHostsEntries(containers, project, services[svcName].ExtraHosts))
		path := hostsFilePath(project, svcName)
		if have, err := os.ReadFile(path); err == nil && string(have) == want {
			continue
		}
		cmd := exec.Command(bin, "exec", "--interactive", c.Configuration.ID, "sh", "-c", "cat > /etc/hosts")
		cmd.Stdin = strings.NewReader(want)
		if out, err := cmd.CombinedOutput(); err != nil {
			fmt.Fprintf(os.Stderr, "  WARNING: could not update /etc/hosts in %s: %v %s\n", c.Configuration.ID, err, strings.TrimSpace(string(out)))
		}
	}
	return nil
}
