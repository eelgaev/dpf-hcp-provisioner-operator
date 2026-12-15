package common

import "testing"

func TestNetworkProfiles(t *testing.T) {
	want := map[string]bool{
		"/etc/NetworkManager/system-connections/br-comm-ch.nmconnection": false,
		"/etc/NetworkManager/system-connections/pf0vf0.nmconnection":     false,
	}
	for _, f := range NetworkProfiles() {
		if _, ok := want[f.Path]; ok {
			want[f.Path] = true
		}
	}
	for p, found := range want {
		if !found {
			t.Errorf("NetworkProfiles missing %s", p)
		}
	}
}
