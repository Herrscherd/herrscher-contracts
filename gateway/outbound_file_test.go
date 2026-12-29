package gateway

import (
	"context"
	"slices"
	"testing"

	contracts "github.com/Herrscherd/herrscher-contracts"
)

type fileGateway struct {
	recGateway

	sent []contracts.OutboundFile
}

func (g *fileGateway) SendFiles(_ context.Context, _ contracts.Conversation, _ contracts.MessageID, _ string, files []contracts.OutboundFile) (contracts.MessageID, error) {
	g.sent = append(g.sent, files...)
	return "files", nil
}

func degradeFiles() []contracts.OutboundFile {
	return []contracts.OutboundFile{{Path: "/w/out/a.png", Name: "a.png"}, {Path: "/w/out/b.png", Name: "b.png"}}
}

func TestDegradeSendFilesForwardsToAFileSender(t *testing.T) {
	gateway := &fileGateway{recGateway: recGateway{manifest: contracts.Manifest{Capabilities: full()}}}
	sender, ok := Degrade(gateway).(FileSender)
	if !ok {
		t.Fatal("Degrade(gateway) does not implement FileSender")
	}
	if _, err := sender.SendFiles(context.Background(), contracts.Conversation{Gateway: "g", ID: "c"}, "m", "voilà", degradeFiles()); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(gateway.sent, degradeFiles()) || len(gateway.replies) != 0 {
		t.Fatalf("sent %+v and replied %v, want the files and no reply", gateway.sent, gateway.replies)
	}
}

func TestDegradeSendFilesListsTheFilesForAPlainGateway(t *testing.T) {
	const listed = "voilà\na.png: /w/out/a.png\nb.png: /w/out/b.png"
	cases := map[string]struct {
		capabilities contracts.Capabilities
		text         string
		wantReplies  []string
		wantPosts    []string
	}{
		"a gateway with replies gets a reply":   {full(), "voilà", []string{listed}, nil},
		"a gateway without replies gets a post": {contracts.Capabilities{}, "voilà", nil, []string{listed}},
		"an empty text lists only the files":    {full(), "", []string{"a.png: /w/out/a.png\nb.png: /w/out/b.png"}, nil},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			gateway := &recGateway{manifest: contracts.Manifest{Capabilities: tc.capabilities}}
			sender, ok := Degrade(gateway).(FileSender)
			if !ok {
				t.Fatal("Degrade(gateway) does not implement FileSender")
			}
			if _, err := sender.SendFiles(context.Background(), contracts.Conversation{Gateway: "g", ID: "c"}, "m", tc.text, degradeFiles()); err != nil {
				t.Fatal(err)
			}
			if !slices.Equal(gateway.replies, tc.wantReplies) || !slices.Equal(gateway.posts, tc.wantPosts) {
				t.Fatalf("replies %q posts %q, want replies %q posts %q", gateway.replies, gateway.posts, tc.wantReplies, tc.wantPosts)
			}
		})
	}
}
