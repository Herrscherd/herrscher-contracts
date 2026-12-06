package contracts

import (
	"context"
	"encoding/json"
	"errors"
	"time"
)

// ConnectorHooks are what a connector does outside its operations, each
// optional: what it keeps of an instance in [ConnectorConfig.Dir] beside the
// secrets the host stores, and the external command it drives.
type ConnectorHooks struct {
	// Holds reports whether the connector's own files in dir already name the
	// instance, so the host refuses to add it before it asks the operator
	// anything.
	Holds func(ctx context.Context, dir string, instance ConnectorName) (bool, error)
	// Forget removes what the connector keeps of the instance, such as a
	// vendor configuration its sign in wrote. The host calls it when the
	// operator removes the instance, before it forgets the instance itself. The
	// implementation must honour ctx, which the host bounds: one that ignores it
	// holds the removal until it returns.
	Forget func(ctx context.Context, config ConnectorConfig) error
	// Tool checks the external command the connector drives, for the health of
	// the host.
	Tool func(ctx context.Context, dir string) (ConnectorTool, error)
	// Sync is the connector's own work on an instance while the daemon runs, with no agent, called every SyncEvery with the config and secrets of each instance, and it must honour ctx because the host only bounds the wait for it when the daemon stops.
	Sync func(ctx context.Context, config ConnectorConfig, secrets ConnectorSecrets) error
	// SyncEvery is the period of Sync, zero when the host never calls it.
	SyncEvery time.Duration
}

// ConnectorTool is what [ConnectorHooks.Tool] found: the command it runs, its
// version, empty when it did not run, and Remedy, the catalog key of what the
// operator does when it does not run.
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

// Holds reports whether the connector's own files in dir name instance, false
// when it keeps none.
func (c *Connector) Holds(ctx context.Context, dir string, instance ConnectorName) (bool, error) {
	if c.hooks.Holds == nil {
		return false, nil
	}
	return c.hooks.Holds(ctx, dir, instance)
}

// Forget removes what the connector keeps of the instance of config, nothing
// when it keeps nothing.
func (c *Connector) Forget(ctx context.Context, config ConnectorConfig) error {
	if c.hooks.Forget == nil {
		return nil
	}
	return c.hooks.Forget(ctx, config)
}

// Tool checks the command the connector drives, and reports false when it
// drives none.
func (c *Connector) Tool(ctx context.Context, dir string) (ConnectorTool, bool, error) {
	if c.hooks.Tool == nil {
		return ConnectorTool{}, false, nil
	}
	tool, err := c.hooks.Tool(ctx, dir)
	return tool, true, err
}

// TextView is what a [TextRenderer] receives: the target and the paths of the
// call, the data and the meta the operation returned, and Text, which renders a key of the
// plugin's own catalog in the caller's language.
type TextView struct {
	Target ConnectorName
	Paths  map[string]ScopedPath
	Data   json.RawMessage
	Meta   json.RawMessage
	Text   func(key string, params map[string]any) string
}

// Path returns the scoped path named name, the root when it is absent.
func (v TextView) Path(name string) ScopedPath { return v.Paths[name] }

// TextRenderer renders the data of a call as the text a human reads. Without
// one, the host prints the data as JSON. With --json, the host prints the data
// whatever the renderer.
type TextRenderer func(view TextView) (string, error)

// WithText binds a text renderer to the operation and returns it.
func (o Operation[C]) WithText(render TextRenderer) Operation[C] {
	o.text = render
	return o
}

// ErrNoText reports an operation that binds no [TextRenderer]: the host
// prints its data as JSON.
var ErrNoText = errors.New("the operation renders no text")

// Text renders view as the operation named operation declares, and returns
// [ErrNoText] when it declares no renderer.
func (c *Connector) Text(operation string, view TextView) (string, error) {
	render, declared := c.texts[operation]
	if !declared {
		return "", ErrNoText
	}
	return render(view)
}

// ConnectorScope is one scope of an instance as the host answers a read that
// declares a scoped path, called at the root of an instance that exposes
// scopes, in place of calling the plugin.
// The data of that answer is a JSON array of them, so a [TextRenderer] reads
// it as it reads a listing.
type ConnectorScope struct {
	Path  string `json:"Path"`
	Name  string `json:"Name"`
	IsDir bool   `json:"IsDir"`
}

// SyncEvery is the period at which the host calls [Connector.Sync], zero when
// the connector syncs nothing.
func (c *Connector) SyncEvery() time.Duration {
	if c.hooks.Sync == nil {
		return 0
	}
	return c.hooks.SyncEvery
}

// Sync does the connector's own work on the instance of config, and does
// nothing when it has none.
func (c *Connector) Sync(ctx context.Context, config ConnectorConfig, secrets ConnectorSecrets) error {
	if c.hooks.Sync == nil {
		return nil
	}
	return c.hooks.Sync(ctx, config, secrets)
}
