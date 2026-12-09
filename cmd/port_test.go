package cmd

import (
	"testing"

	"github.com/compose-spec/compose-go/v2/types"
)

func TestPublicPort(t *testing.T) {
	ports := []types.ServicePortConfig{
		{Target: 53, Published: "5353", Protocol: "udp"},
		{Target: 80, Published: "8080", HostIP: "127.0.0.1"},
	}
	cases := []struct{ port, proto, want string }{
		{"80", "tcp", "127.0.0.1:8080"},
		{"53", "udp", "0.0.0.0:5353"},
		{"53", "tcp", ""},
	}
	for _, c := range cases {
		got, _ := publicPort(ports, c.port, c.proto)
		if got != c.want {
			t.Errorf("%s/%s: got %q want %q", c.port, c.proto, got, c.want)
		}
	}
}
