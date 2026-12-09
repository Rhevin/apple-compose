package backend

import (
	"testing"

	"github.com/compose-spec/compose-go/v2/types"
)

func TestProjectNetworkIP(t *testing.T) {
	c := appleContainer{}
	c.Status.Networks = []containerNetworkStatus{{
		Network: "myapp_default", IPv4Address: "192.168.64.5/24",
	}}
	if got := projectNetworkIP(c, "myapp"); got != "192.168.64.5" {
		t.Errorf("got %q", got)
	}
	if got := projectNetworkIP(c, "other"); got != "" {
		t.Errorf("expected empty for wrong project, got %q", got)
	}
}

func peer(project, service, state, ip string) appleContainer {
	c := appleContainer{}
	c.Configuration.ID = ContainerName(project, service)
	c.Configuration.Labels = map[string]string{LabelProject: project, LabelService: service}
	c.Status.State = state
	c.Status.Networks = []containerNetworkStatus{{Network: NetworkName(project), IPv4Address: ip + "/24"}}
	return c
}

func TestProjectHostsEntries(t *testing.T) {
	containers := []appleContainer{
		peer("proj", "db", "running", "10.0.0.2"),
		peer("proj", "web", "running", "10.0.0.3"),   // self: skipped
		peer("proj", "cache", "stopped", "10.0.0.4"), // not running: skipped
		peer("other", "db", "running", "10.0.0.5"),   // other project: skipped
	}
	svc := types.ServiceConfig{
		Name:       "web",
		ExtraHosts: types.HostsList{"api.example.com": {"10.0.0.1"}},
	}
	got := hostsFileContent(projectHostsEntries(containers, "proj", svc))
	want := "127.0.0.1\tlocalhost\n::1\tip6-localhost ip6-loopback\n" +
		"10.0.0.1\tapi.example.com\n10.0.0.2\tdb proj-db\n"
	if got != want {
		t.Fatalf("got %q\nwant %q", got, want)
	}
}

func TestFormatContainerAddresses(t *testing.T) {
	c := appleContainer{}
	c.Status.Networks = []containerNetworkStatus{{
		Network: "proj_default", IPv4Address: "10.1.2.3/24",
	}}
	if got := formatContainerAddresses(c, "proj"); got != "10.1.2.3" {
		t.Errorf("got %q", got)
	}
	c.Status.Networks = nil
	if got := formatContainerAddresses(c, "proj"); got != "-" {
		t.Errorf("got %q want -", got)
	}
}

func TestHostsStale(t *testing.T) {
	svc := types.ServiceConfig{Name: "web"}
	c := peer("proj", "web", "running", "10.0.0.3")
	c.Configuration.Labels[LabelHostsHash] = "stale"
	if hostsStale(nil, "proj", c, svc) {
		t.Fatal("expected not stale when no running peers need hosts entries")
	}
	containers := []appleContainer{peer("proj", "db", "running", "10.0.0.2"), c}
	if !hostsStale(containers, "proj", c, svc) {
		t.Fatal("expected stale when label does not match peers")
	}
	c.Configuration.Labels[LabelHostsHash] = hostsHash(projectHostsEntries(containers, "proj", svc))
	if hostsStale(containers, "proj", c, svc) {
		t.Fatal("expected fresh when label matches peers")
	}
}
