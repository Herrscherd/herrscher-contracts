package contracts

import (
	"slices"
	"testing"
)

type directoryControl struct {
	SessionControl

	voices map[string][]AgentVoice
}

func (c directoryControl) AgentVoices(gateway string) []AgentVoice {
	return c.voices[gateway]
}

func TestDirectoryVoicesReturnsTheVoicesOfTheNamedGateway(t *testing.T) {
	ctrl := directoryControl{voices: map[string][]AgentVoice{
		"discord":  {{Agent: "alpha"}},
		"telegram": {{Agent: "beta"}, {Agent: "gamma"}},
	}}
	got := DirectoryVoices(ctrl, "telegram")
	names := make([]string, 0, len(got))
	for _, voice := range got {
		names = append(names, voice.Agent)
	}
	if want := []string{"beta", "gamma"}; !slices.Equal(names, want) {
		t.Fatalf("DirectoryVoices(telegram) names = %v, want %v", names, want)
	}
}

func TestDirectoryVoicesIsNilWithoutAnAgentDirectory(t *testing.T) {
	if got := DirectoryVoices(struct{ SessionControl }{}, "discord"); got != nil {
		t.Fatalf("DirectoryVoices without a directory = %v, want nil", got)
	}
}
