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

func TestManifestDeclaresAShortNameAndThreadsPerSession(t *testing.T) {
	m := Manifest{ShortName: "Claude", Capabilities: Capabilities{SessionThreads: true}}
	if m.ShortName != "Claude" {
		t.Fatalf("ShortName = %q, not carried by manifest", m.ShortName)
	}
	if !m.Capabilities.SessionThreads {
		t.Fatalf("SessionThreads not carried by capabilities")
	}
	var none Manifest
	if none.ShortName != "" || none.Capabilities.SessionThreads {
		t.Fatalf("ShortName and SessionThreads must default to empty and false, got %q and %v", none.ShortName, none.Capabilities.SessionThreads)
	}
}
