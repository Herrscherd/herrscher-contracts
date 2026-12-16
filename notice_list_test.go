package contracts

import (
	"errors"
	"testing"

	"github.com/Herrscherd/herrscher-contracts/i18n"
)

func TestChannelKindUnderShowsTheKindsInEachLanguage(t *testing.T) {
	cases := []struct {
		lang  i18n.Language
		kinds []string
		want  string
	}{
		{i18n.English, []string{"category"}, "channel 123 is voice: under must be of kind category (to run in an existing conversation, pass channel_id)"},
		{i18n.English, []string{"category", "forum"}, "channel 123 is voice: under must be of kind category or forum (to run in an existing conversation, pass channel_id)"},
		{i18n.English, []string{"category", "forum", "thread"}, "channel 123 is voice: under must be of kind category, forum or thread (to run in an existing conversation, pass channel_id)"},
		{i18n.French, []string{"category"}, "le salon 123 est de type voice : « under » doit être de type category (pour lancer une session dans une conversation existante, passez channel_id)"},
		{i18n.French, []string{"category", "forum"}, "le salon 123 est de type voice : « under » doit être de type category ou forum (pour lancer une session dans une conversation existante, passez channel_id)"},
		{i18n.French, []string{"category", "forum", "thread"}, "le salon 123 est de type voice : « under » doit être de type category, forum ou thread (pour lancer une session dans une conversation existante, passez channel_id)"},
	}
	for _, tt := range cases {
		got, err := NewRenderer().Render(tt.lang, channelKindUnder(tt.kinds))
		if err != nil {
			t.Fatalf("Render in %v of %v: %v", tt.lang, tt.kinds, err)
		}
		if got != tt.want {
			t.Errorf("Render in %v of %v = %q, want %q", tt.lang, tt.kinds, got, tt.want)
		}
	}
}

func TestChannelKindUnderRefusesAnEmptyList(t *testing.T) {
	_, err := NewRenderer().Render(i18n.English, channelKindUnder(nil))
	if !errors.Is(err, ErrNoticeArgs) {
		t.Fatalf("error = %v, want ErrNoticeArgs", err)
	}
}

func channelKindUnder(kinds []string) Notice {
	return Notice{Code: CodeChannelKindUnder, Args: []Arg{Ref("Channel", "123"), Text("Kind", "voice"), List("Kinds", kinds)}}
}
