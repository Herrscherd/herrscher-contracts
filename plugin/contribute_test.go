package plugin_test

import (
	"context"
	"errors"
	"io/fs"
	"testing"
	"testing/fstest"

	contracts "github.com/Herrscherd/herrscher-contracts"
	"github.com/Herrscherd/herrscher-contracts/command"
	"github.com/Herrscherd/herrscher-contracts/plugin"
)

type contributor struct{}

func (contributor) Commands() ([]command.Command, error) {
	channel, err := command.ParseName("channel")
	if err != nil {
		return nil, err
	}
	read, err := command.ParseName("read")
	if err != nil {
		return nil, err
	}
	leaf := command.Leaf(read, contracts.EffectRead, func(context.Context, command.Input) (contracts.Result, error) { return contracts.Result{}, nil }).Help("read a channel")
	return []command.Command{command.Group(channel, leaf)}, nil
}

var _ plugin.CommandSource = contributor{}

func TestPluginSkillsDoNotRequireBuildingThePort(t *testing.T) {
	built := false
	p := plugin.Plugin{
		Manifest: contracts.Manifest{Kind: "fake", Category: contracts.CategoryGateway},
		Gateway: func(context.Context, contracts.PluginConfig) (plugin.GatewaySet, error) {
			built = true
			return plugin.GatewaySet{}, errors.New("no token")
		},
		Skills: func(context.Context, contracts.PluginConfig) (fs.FS, error) {
			return fstest.MapFS{"demo/SKILL.md": &fstest.MapFile{Data: []byte("# demo")}}, nil
		},
	}
	tree, err := p.Skills(context.Background(), contracts.PluginConfig{})
	if err != nil {
		t.Fatalf("the skills factory must stand on its own: %v", err)
	}
	if _, err := tree.Open("demo/SKILL.md"); err != nil {
		t.Fatalf("the carried skill must be readable: %v", err)
	}
	if built {
		t.Error("reading a plugin's skills must not build its port")
	}
	if bare := (plugin.Plugin{}); bare.Skills != nil {
		t.Fatal("contributing no skills must be the zero value")
	}
}

func TestASkillsPluginMayDecline(t *testing.T) {
	p := plugin.Plugin{
		Manifest: contracts.Manifest{Kind: "superset", Category: contracts.CategorySkills},
		Skills: func(context.Context, contracts.PluginConfig) (fs.FS, error) {
			return nil, errors.New("no Superset install at /nowhere")
		},
	}
	if _, err := p.Skills(context.Background(), contracts.PluginConfig{}); err == nil {
		t.Fatal("a skills factory must be able to refuse")
	}
}
