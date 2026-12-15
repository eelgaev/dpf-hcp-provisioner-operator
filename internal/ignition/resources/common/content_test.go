package common

import (
	"testing"

	"github.com/rh-ecosystem-edge/dpf-hcp-provisioner-operator/internal/ignition/content"
)

func paths(p *content.EmbeddedProvider) []string {
	files := p.GetFiles()
	out := make([]string, 0, len(files))
	for _, f := range files {
		out = append(out, f.Path)
	}
	return out
}

func TestHostTrustedDHCPProfiles(t *testing.T) {
	hostTrusted := paths(NewProvider(false))
	want := map[string]bool{
		"/etc/NetworkManager/system-connections/br-comm-ch.nmconnection": false,
		"/etc/NetworkManager/system-connections/pf0vf0.nmconnection":     false,
	}
	for _, p := range hostTrusted {
		if _, ok := want[p]; ok {
			want[p] = true
		}
	}
	for p, found := range want {
		if !found {
			t.Errorf("host-trusted provider missing %s", p)
		}
	}
	for _, p := range paths(NewProvider(true)) {
		if _, ok := want[p]; ok {
			t.Errorf("zero-trust provider must not include %s", p)
		}
	}
}
