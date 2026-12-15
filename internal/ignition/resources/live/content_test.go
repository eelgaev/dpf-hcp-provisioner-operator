package live

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// Runs apply-live-nmstate.py with the repo's yaml-stub pattern so the test
// works without PyYAML; the flavor is JSON, which is valid YAML.
const applyNMStateHarness = `
import json, runpy, sys, types
try:
    import yaml
except ImportError:
    sys.modules['yaml'] = types.SimpleNamespace(safe_load=lambda f: json.loads(f.read()))
sys.argv = [sys.argv[1]]
runpy.run_path(sys.argv[0], run_name='__main__')
`

func TestApplyLiveNMState(t *testing.T) {
	python, err := exec.LookPath("python3")
	if err != nil {
		t.Fatal("python3 is required to test the live nmstate applier")
	}

	dir := t.TempDir()
	nmstateDir := filepath.Join(dir, "nmstate")
	flavor := filepath.Join(dir, "dpuflavor.json")
	flavorBody := `{"spec":{"configFiles":[{"path":"` + nmstateDir + `/br-comm-ch.yml","raw":"interfaces: []\n"}]}}`
	if err := os.WriteFile(flavor, []byte(flavorBody), 0644); err != nil {
		t.Fatal(err)
	}
	keyfileDir := filepath.Join(dir, "keyfiles")
	if err := os.MkdirAll(keyfileDir, 0755); err != nil {
		t.Fatal(err)
	}
	stub := filepath.Join(dir, "nmstatectl")
	log := filepath.Join(dir, "nmstatectl.log")
	stubBody := "#!/bin/sh\necho \"$@\" > " + log + "\ntouch " + filepath.Join(keyfileDir, "br-comm-ch.nmconnection") + "\n"
	if err := os.WriteFile(stub, []byte(stubBody), 0755); err != nil {
		t.Fatal(err)
	}
	marker := filepath.Join(dir, "static-marker")

	cmd := exec.Command(python, "-c", applyNMStateHarness, "files/apply-live-nmstate.py")
	cmd.Env = append(os.Environ(),
		"DPU_FLAVOR_PATH="+flavor,
		"NMSTATE_DIR="+nmstateDir,
		"NMSTATECTL="+stub,
		"NM_KEYFILE_DIR="+keyfileDir,
		"DPF_STATIC_MARKER="+marker,
	)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("script failed: %v\n%s", err, out)
	}
	got, err := os.ReadFile(filepath.Join(nmstateDir, "br-comm-ch.yml"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(got), "interfaces: []") {
		t.Fatalf("unexpected nmstate file: %s", got)
	}
	if b, err := os.ReadFile(log); err != nil || !strings.Contains(string(b), "service") {
		t.Fatalf("nmstatectl not invoked with service: %v %s", err, b)
	}
	if _, err := os.Stat(marker); err != nil {
		t.Fatalf("static marker not written: %v", err)
	}
}

func TestApplyLiveNMStateFailureClearsMarker(t *testing.T) {
	python, err := exec.LookPath("python3")
	if err != nil {
		t.Fatal("python3 is required to test the live nmstate applier")
	}

	dir := t.TempDir()
	nmstateDir := filepath.Join(dir, "nmstate")
	flavor := filepath.Join(dir, "dpuflavor.json")
	flavorBody := `{"spec":{"configFiles":[{"path":"` + nmstateDir + `/br-comm-ch.yml","raw":"interfaces: []\n"}]}}`
	if err := os.WriteFile(flavor, []byte(flavorBody), 0644); err != nil {
		t.Fatal(err)
	}
	stub := filepath.Join(dir, "nmstatectl")
	if err := os.WriteFile(stub, []byte("#!/bin/sh\nexit 1\n"), 0755); err != nil {
		t.Fatal(err)
	}
	marker := filepath.Join(dir, "static-marker")
	if err := os.WriteFile(marker, []byte("stale\n"), 0644); err != nil {
		t.Fatal(err)
	}

	cmd := exec.Command(python, "-c", applyNMStateHarness, "files/apply-live-nmstate.py")
	cmd.Env = append(os.Environ(),
		"DPU_FLAVOR_PATH="+flavor,
		"NMSTATE_DIR="+nmstateDir,
		"NMSTATECTL="+stub,
		"NM_KEYFILE_DIR="+dir,
		"DPF_STATIC_MARKER="+marker,
	)
	if out, err := cmd.CombinedOutput(); err == nil {
		t.Fatalf("expected the script to fail, got success:\n%s", out)
	}
	if _, err := os.Stat(marker); !os.IsNotExist(err) {
		t.Fatalf("marker must be removed on failure, stat err: %v", err)
	}
}

func TestLiveProviderHasNMStateService(t *testing.T) {
	p := NewProvider(false, false, false, false)
	var found bool
	for _, f := range p.GetFiles() {
		if f.Path == "/usr/local/bin/apply-live-nmstate.py" {
			found = true
		}
	}
	if !found {
		t.Fatal("live provider missing apply-live-nmstate.py")
	}
	units, err := p.GetSystemdUnits()
	if err != nil {
		t.Fatal(err)
	}
	for _, u := range units {
		if u.Name == "pre-network-manager-config.service" {
			return
		}
	}
	t.Fatal("live provider missing pre-network-manager-config.service")
}

func TestLiveProviderNetworkProfilesByMode(t *testing.T) {
	paths := []string{
		"/etc/NetworkManager/system-connections/br-comm-ch.nmconnection",
		"/etc/NetworkManager/system-connections/pf0vf0.nmconnection",
	}
	hostTrusted := map[string]bool{}
	for _, f := range NewProvider(false, false, false, false).GetFiles() {
		hostTrusted[f.Path] = true
	}
	for _, p := range paths {
		if !hostTrusted[p] {
			t.Errorf("host-trusted live provider missing %s", p)
		}
	}
	zeroTrust := map[string]bool{}
	for _, f := range NewProvider(true, false, false, false).GetFiles() {
		zeroTrust[f.Path] = true
	}
	for _, p := range paths {
		if zeroTrust[p] {
			t.Errorf("zero-trust live provider must not include %s", p)
		}
	}
}

func TestInstallCopiesNetworkOnlyWithStaticNMState(t *testing.T) {
	b, err := os.ReadFile("files/install-rhcos-dpf.sh")
	if err != nil {
		t.Fatal(err)
	}
	script := string(b)
	if !strings.Contains(script, "/run/dpf-static-nmstate") {
		t.Fatal("install script must use the static nmstate success marker")
	}
	if !strings.Contains(script, "--copy-network") {
		t.Fatal("install script must pass --copy-network")
	}
}
