package common

import (
	"embed"
	"net/url"

	"github.com/rh-ecosystem-edge/dpf-hcp-provisioner-operator/internal/ignition/content"
)

//go:embed files/*
var filesFS embed.FS

//go:embed systemd/*
var systemdFS embed.FS

func NewProvider(isZeroTrust bool) *content.EmbeddedProvider {
	f := func(name string) []byte { return content.EmbedFile(filesFS, "files/"+name) }

	oobNetFile := "oob_net0.nmconnection"
	if isZeroTrust {
		oobNetFile = "oob_net0_zt.nmconnection"
	}

	files := []content.FileDefinition{
		{
			Path:          "/etc/systemd/network/10-tmfifo_net.link",
			Mode:          0644,
			ContentSource: f("10-tmfifo_net.link"),
		},
		{
			Path:          "/etc/systemd/network/10-oob_net.link",
			Mode:          0644,
			ContentSource: f("10-oob_net.link"),
		},
		{
			Path:          "/etc/NetworkManager/system-connections/tmfifo_net0.nmconnection",
			Mode:          0600,
			ContentSource: f("tmfifo_net0.nmconnection"),
		},
		{
			Path:          "/etc/NetworkManager/system-connections/oob_net0.nmconnection",
			Mode:          0600,
			ContentSource: f(oobNetFile),
		},
		{
			Path:          "/etc/NetworkManager/conf.d/10-oob-net0.conf",
			Mode:          0644,
			ContentSource: f("10-oob-net0.conf"),
		},
		{
			Path:          "/usr/local/bin/dpuagent-client.py",
			Mode:          0755,
			ContentSource: f("dpuagent-client.py"),
		},
		{
			Path:          "/usr/local/bin/bflog.sh",
			Mode:          0755,
			ContentSource: f("bflog.sh"),
		},
		{
			Path:          "/usr/local/bin/bfupsignal.sh",
			Mode:          0755,
			ContentSource: f("bfupsignal.sh"),
		},
		{
			Path:          "/usr/local/bin/setup-vfs-devlink.sh",
			Mode:          0755,
			ContentSource: f("setup-vfs-devlink.sh"),
		},
	}

	return &content.EmbeddedProvider{
		Files:     files,
		SystemdFS: &systemdFS,
	}
}

// NetworkProfiles returns the host-trusted DHCP comm-channel NM profiles.
// The target uses them in both modes; the live ignition adds them for
// host-trusted installs.
func NetworkProfiles() []content.FileDefinition {
	f := func(name string) []byte { return content.EmbedFile(filesFS, "files/"+name) }
	return []content.FileDefinition{
		{
			Path:          "/etc/NetworkManager/system-connections/br-comm-ch.nmconnection",
			Mode:          0600,
			ContentSource: f("br-comm-ch.nmconnection"),
		},
		{
			Path:          "/etc/NetworkManager/system-connections/pf0vf0.nmconnection",
			Mode:          0600,
			ContentSource: "data:text/plain," + url.QueryEscape(string(f("pf0vf0.nmconnection"))),
		},
	}
}
