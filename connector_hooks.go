package contracts

import (
	"context"
	"encoding/json"
	"errors"
	"time"
)

// ConnectorHooks are what a connector does outside its operations, each optional: what it keeps of an instance in [ConnectorConfig.Dir] beside the secrets the host stores, and the external command it drives.
type ConnectorHooks struct {
	Holds        func(ctx context.Context, dir string, instance ConnectorName) (bool, error)
	Forget       func(ctx context.Context, config ConnectorConfig) error
	Tool         func(ctx context.Context, dir string) (ConnectorTool, error)
	Sync         func(ctx context.Context, config ConnectorConfig, secrets ConnectorSecrets) error
	SyncEvery    time.Duration
	Notify       func(ctx context.Context, config ConnectorConfig, secrets ConnectorSecrets) ([]OperatorNotice, error)
	NotifyEvery  time.Duration
	DeclarePeers func(settings PluginConfig) ([]ConnectorName, error)
	Peer         func(ctx context.Context, config ConnectorConfig, secrets ConnectorSecrets) (any, error)
	Acknowledge  func(ctx context.Context, config ConnectorConfig, secrets ConnectorSecrets, ids []string) error
}

// OperatorNotice is a message the host posts to the operator on behalf of a connector: Key is a catalog key of the connector, Params fill its placeholders, and the host renders it in the language of each operator. ID names the notice for [ConnectorHooks.Acknowledge] and is required: the host refuses a notice without one. The host acknowledges each notice it has posted, and until then the connector returns the notice again.
//
// With Withdraw set, the notice asks the host to withdraw the message it posted under the same ID instead of posting a new one; Key and Params are then ignored. The host acknowledges the withdrawal once the message is gone, a message already absent counting as gone, and until then the connector returns the notice again.
type OperatorNotice struct {
	ID       string         `json:"id,omitempty"`
	Key      string         `json:"key"`
	Params   map[string]any `json:"params,omitempty"`
	Withdraw bool           `json:"withdraw,omitempty"`
}

// ConnectorTool is what [ConnectorHooks.Tool] found: the command it runs, its version, empty when it did not run, and Remedy, the catalog key of what the operator does when it does not run.
type ConnectorTool struct {
	Command string
	Version string
	Remedy  string
}

// WithHooks sets the hooks of the connector and returns it.
func (c *Connector) WithHooks(hooks ConnectorHooks) *Connector {
	c.hooks = hooks
	return c
}

// Holds reports whether the connector's own files in dir name instance, false when it keeps none.
func (c *Connector) Holds(ctx context.Context, dir string, instance ConnectorName) (bool, error) {
	if c.hooks.Holds == nil {
		return false, nil
	}
	return c.hooks.Holds(ctx, dir, instance)
}

// Forget removes what the connector keeps of the instance of config, nothing when it keeps nothing.
func (c *Connector) Forget(ctx context.Context, config ConnectorConfig) error {
	if c.hooks.Forget == nil {
		return nil
	}
	return c.hooks.Forget(ctx, config)
}

// Tool checks the command the connector drives, and reports false when it drives none.
func (c *Connector) Tool(ctx context.Context, dir string) (ConnectorTool, bool, error) {
	if c.hooks.Tool == nil {
		return ConnectorTool{}, false, nil
	}
	tool, err := c.hooks.Tool(ctx, dir)
	return tool, true, err
}

// TextView is what a [TextRenderer] receives: the target and the paths of the call, the data and the meta the operation returned, and Text, which renders a key of the plugin's own catalog in the caller's language.
type TextView struct {
	Target ConnectorName
	Paths  map[string]ScopedPath
	Data   json.RawMessage
	Meta   json.RawMessage
	Text   func(key string, params map[string]any) string
}

// Path returns the scoped path named name, the root when it is absent.
func (v TextView) Path(name string) ScopedPath { return v.Paths[name] }

// TextRenderer renders the data of a call as the text a human reads.
type TextRenderer func(view TextView) (string, error)

// WithText binds a text renderer to the operation and returns it.
func (o Operation[C]) WithText(render TextRenderer) Operation[C] {
	o.text = render
	return o
}

// ErrNoText reports an operation that binds no [TextRenderer]: the host prints its data as JSON.
var ErrNoText = errors.New("the operation renders no text")

// Text renders view as the operation named operation declares, and returns [ErrNoText] when it declares no renderer.
func (c *Connector) Text(operation string, view TextView) (string, error) {
	render, declared := c.texts[operation]
	if !declared {
		return "", ErrNoText
	}
	return render(view)
}

// ConnectorScope is one scope of an instance as the host answers a read that declares a scoped path, called at the root of an instance that exposes scopes, in place of calling the plugin.
type ConnectorScope struct {
	Path  string `json:"Path"`
	Name  string `json:"Name"`
	IsDir bool   `json:"IsDir"`
}

// SyncEvery is the period at which the host calls [Connector.Sync], zero when the connector syncs nothing.
func (c *Connector) SyncEvery() time.Duration {
	if c.hooks.Sync == nil {
		return 0
	}
	return c.hooks.SyncEvery
}

// Sync does the connector's own work on the instance of config, and does nothing when it has none.
func (c *Connector) Sync(ctx context.Context, config ConnectorConfig, secrets ConnectorSecrets) error {
	if c.hooks.Sync == nil {
		return nil
	}
	return c.hooks.Sync(ctx, config, secrets)
}

// NotifyEvery is the period at which the host calls [Connector.Notify], zero when the connector notifies nothing.
func (c *Connector) NotifyEvery() time.Duration {
	if c.hooks.Notify == nil {
		return 0
	}
	return c.hooks.NotifyEvery
}

// Notify returns the notices the connector has due for the instance of config, and nothing when it has none.
func (c *Connector) Notify(ctx context.Context, config ConnectorConfig, secrets ConnectorSecrets) ([]OperatorNotice, error) {
	if c.hooks.Notify == nil {
		return nil, nil
	}
	return c.hooks.Notify(ctx, config, secrets)
}

// Acknowledge tells the connector that the host has posted the notices of ids, so it stops returning them from [Connector.Notify]; nothing happens when the connector declares no Acknowledge hook.
func (c *Connector) Acknowledge(ctx context.Context, config ConnectorConfig, secrets ConnectorSecrets, ids []string) error {
	if c.hooks.Acknowledge == nil || len(ids) == 0 {
		return nil
	}
	return c.hooks.Acknowledge(ctx, config, secrets, ids)
}

// DeclaredPeers returns the instances a connector with these settings may use, as its DeclarePeers hook reads them. It returns none when the connector declares none, and the error of the hook when the settings are refused.
func (c *Connector) DeclaredPeers(settings PluginConfig) ([]ConnectorName, error) {
	if c.hooks.DeclarePeers == nil {
		return nil, nil
	}
	return c.hooks.DeclarePeers(settings)
}

// Peer builds the value the connector offers its peers from config and secrets, through its Peer hook. It fails with [ErrPeerNotOffered] when the connector gives none.
func (c *Connector) Peer(ctx context.Context, config ConnectorConfig, secrets ConnectorSecrets) (any, error) {
	if c.hooks.Peer == nil {
		return nil, ErrPeerNotOffered
	}
	return c.hooks.Peer(ctx, config, secrets)
}
