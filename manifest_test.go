package contracts

import "testing"

func TestManifestCarriesCapabilities(t *testing.T) {
	m := Manifest{
		Kind:         "discord",
		Category:     CategoryGateway,
		Capabilities: Capabilities{Reactions: true, SelectMenus: true, Replies: true},
	}
	if m.Category != "gateway" {
		t.Fatalf("CategoryGateway should be %q, got %q", "gateway", m.Category)
	}
	if !m.Capabilities.SelectMenus {
		t.Fatalf("capabilities not carried by manifest")
	}
}

func TestManifestAttachmentHostsDefaultToNone(t *testing.T) {
	var m Manifest
	if len(m.AttachmentHosts) != 0 {
		t.Fatalf("AttachmentHosts = %v, want empty by default", m.AttachmentHosts)
	}
	m.AttachmentHosts = []string{"cdn.discordapp.com", "media.discordapp.net"}
	if len(m.AttachmentHosts) != 2 || m.AttachmentHosts[0] != "cdn.discordapp.com" {
		t.Fatalf("AttachmentHosts = %v, not carried by manifest", m.AttachmentHosts)
	}
}

func TestManifestDeclaresDisplayIdentity(t *testing.T) {
	var empty Manifest
	if empty.DisplayName != "" || empty.Logo != "" {
		t.Fatalf("display identity = %q/%q, want empty by default", empty.DisplayName, empty.Logo)
	}
	m := Manifest{Kind: "discord", DisplayName: "Discord", Logo: "discord"}
	if m.DisplayName != "Discord" || m.Logo != "discord" {
		t.Fatalf("display identity = %q/%q, not carried by manifest", m.DisplayName, m.Logo)
	}
}
