// Package schemagen builds the JSON Schema of the herrscher protocol from the Go types of package protocol and of contracts.
package schemagen

import (
	"encoding/json"
	"errors"
	"fmt"
	"path"
	"strings"

	"github.com/invopop/jsonschema"

	contracts "github.com/Herrscherd/herrscher-contracts"
	"github.com/Herrscherd/herrscher-contracts/protocol"
)

// SchemaID is the identifier of the protocol schema.
const SchemaID = "https://github.com/Herrscherd/herrscher-contracts/schema/protocol.schema.json"

const (
	schemaTitle        = "herrscher protocol"
	versionExtra       = "x-protocol-version"
	messagesExtra      = "x-messages"
	noticeCodesExtra   = "x-notice-codes"
	approvalRequestDef = "ApprovalRequest"
	approvalAnswerDef  = "ApprovalAnswer"
	uiClause           = "ui"
	uiPrefix           = "UI"
	galleryPrefix      = "Gallery"
)

type message struct {
	name      string
	direction string
	value     any
}

func messages() []message {
	return []message{
		{name: "CommandRequest", direction: "client to daemon, command socket, one line", value: protocol.CommandRequest{}},
		{name: "CommandResponse", direction: "daemon to client, command socket, one line", value: protocol.CommandResponse{}},
		{name: "SessionList", direction: "daemon to client, the ok field of a command given session list --json", value: protocol.SessionList{}},
		{name: "UIContributions", direction: "daemon to client, the ok field of a command given ui contributions --json", value: protocol.UIContributions{}},
		{name: "UICatalog", direction: "daemon to client, the ok field of a command given ui catalog --json", value: protocol.UICatalog{}},
		{name: "EventCursor", direction: "client to daemon, events socket, optional first line", value: protocol.EventCursor{}},
		{name: "EventFrame", direction: "daemon to client, events socket, one line per event", value: contracts.EventFrameWire{}},
		{name: approvalRequestDef, direction: "client to daemon, approval socket", value: contracts.ApprovalRequest{}},
		{name: approvalAnswerDef, direction: "daemon to client, approval socket", value: contracts.ApprovalAnswer{}},
	}
}

type hubMessage struct {
	name      string
	direction string
	ref       string
}

func hubMessages() []hubMessage {
	return []hubMessage{
		{name: "HubApprovalAsk", direction: "bridge to daemon, hub message approval_ask, the value of the message", ref: approvalRequestDef},
		{name: "HubApprovalAnswer", direction: "daemon to bridge, hub message approval_answer, the value of the message", ref: approvalAnswerDef},
	}
}

func auxiliary() []message {
	return []message{
		{name: "CompactionDone", value: contracts.CompactionDone{}},
		{name: "CompactionFailure", value: contracts.CompactionFailure{}},
		{name: "OutboundFrame", value: contracts.OutboundFrame{}},
		{name: "MenuPayload", value: contracts.MenuPayload{}},
	}
}

// Build returns the protocol schema, generated from the types of package protocol and of contracts.
func Build() (*jsonschema.Schema, error) {
	reflector := &jsonschema.Reflector{Namer: reflectedName}
	defs := jsonschema.Definitions{}
	for _, msg := range append(messages(), auxiliary()...) {
		addDefinition(defs, reflector, msg)
	}
	for _, hub := range hubMessages() {
		defs[hub.name] = &jsonschema.Schema{Ref: "#/$defs/" + hub.ref}
	}
	if err := linkOutboundFile(defs); err != nil {
		return nil, err
	}
	if err := refineFrame(defs); err != nil {
		return nil, err
	}
	refineRequest(defs)
	refineResponse(defs)
	refineCompactionFailure(defs)
	refineCursor(defs)
	refineApproval(defs)
	refineNotice(defs)
	refineSessionRow(defs)
	refineTurnSummary(defs)
	refineMention(defs)
	return &jsonschema.Schema{
		Version:     jsonschema.Version,
		ID:          SchemaID,
		Title:       schemaTitle,
		Definitions: defs,
		Extras: map[string]any{
			versionExtra:  protocol.Version,
			messagesExtra: messageList(),
		},
	}, nil
}

type declaredType interface {
	Name() string
	PkgPath() string
}

func reflectedName[T declaredType](declared T) string {
	return definitionName(path.Base(declared.PkgPath()), declared.Name())
}

func definitionName(clause, goName string) string {
	if clause == uiClause && !strings.HasPrefix(goName, galleryPrefix) {
		return uiPrefix + goName
	}
	return goName
}

func schemaName(goName string) string {
	switch goName {
	case "EventFrameWire":
		return "EventFrame"
	case "EventOutboundFile":
		return "OutboundFile"
	}
	return goName
}

func linkOutboundFile(defs jsonschema.Definitions) error {
	frame, ok := defs["OutboundFrame"]
	if !ok {
		return errNoOutboundFrame
	}
	files, ok := frame.Properties.Get("files")
	if !ok || files.Items == nil {
		return errNoOutboundFrame
	}
	files.Items.Ref = "#/$defs/OutboundFile"
	return nil
}

var errNoOutboundFrame = errors.New("protocol schema has no OutboundFrame files list")

func addDefinition(defs jsonschema.Definitions, reflector *jsonschema.Reflector, msg message) {
	root := reflector.Reflect(msg.value)
	for name, def := range root.Definitions {
		defs[schemaName(name)] = def
	}
	if root.Ref == "" {
		root.Definitions = nil
		defs[msg.name] = root
		return
	}
}

func messageList() []map[string]string {
	list := make([]map[string]string, 0, len(messages())+len(hubMessages()))
	for _, msg := range messages() {
		list = append(list, map[string]string{"name": msg.name, "direction": msg.direction})
	}
	for _, hub := range hubMessages() {
		list = append(list, map[string]string{"name": hub.name, "direction": hub.direction})
	}
	return list
}

// Marshal returns the protocol schema as the indented JSON file that is committed.
func Marshal() ([]byte, error) {
	schema, err := Build()
	if err != nil {
		return nil, err
	}
	out, err := json.MarshalIndent(schema, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("encode protocol schema: %w", err)
	}
	return append(out, '\n'), nil
}

func refineRequest(defs jsonschema.Definitions) {
	request := defs["CommandRequest"]
	request.Properties.Set("argv", &jsonschema.Schema{Type: typeArray, MinItems: uint64Pointer(1), Items: &jsonschema.Schema{Type: typeString}})
}

func refineResponse(defs jsonschema.Definitions) {
	response := defs["CommandResponse"]
	response.Properties.Set("protocol", &jsonschema.Schema{Type: typeInteger, Const: protocol.Version})
	response.Properties.Set("code", enumSchema(protocol.CommandErrorCodes()))
}

func refineCursor(defs jsonschema.Definitions) {
	cursor := defs["EventCursor"]
	cursor.Properties.Set("session", nonEmptyText())
}

func refineCompactionFailure(defs jsonschema.Definitions) {
	failure := defs["CompactionFailure"]
	failure.Properties.Set("reason", enumSchema(contracts.CompactReasons()))
}

func refineApproval(defs jsonschema.Definitions) {
	for _, name := range []string{approvalRequestDef, approvalAnswerDef} {
		defs[name].Properties.Set(protocolField, &jsonschema.Schema{Type: typeInteger, Const: protocol.Version})
	}
}

func refineSessionRow(defs jsonschema.Definitions) {
	setEnum(defs["SessionRow"], "status", protocol.SessionStatuses())
	setEnum(defs["SessionUsage"], "paused_reason", protocol.SessionPauseReasons())
	setEnum(defs["SessionCoordination"], "role", protocol.SessionRoles())
	setEnum(defs["SessionRow"], "role", protocol.SessionPurposes())
	setEnum(defs["SessionPreviousAgent"], "status", protocol.SessionAgentStatuses())
	setEnum(defs["SessionPullRequest"], "state", protocol.SessionPullRequestStates())
	setEnum(defs["SessionPullRequest"], "checks", protocol.SessionChecksStates())
}

func setEnum[T ~string](def *jsonschema.Schema, property string, values []T) {
	def.Properties.Set(property, enumSchema(values))
}

func refineMention(defs jsonschema.Definitions) {
	setEnum(defs["TurnMention"], "kind", contracts.MentionKinds())
	setEnum(defs["TurnMention"], "state", contracts.MentionStates())
	setEnum(defs["TurnCheck"], "state", contracts.MentionCheckStates())
}

func refineTurnSummary(defs jsonschema.Definitions) {
	setEnum(defs["TurnSummary"], "tests", []contracts.TestsVerdict{contracts.TestsPassed, contracts.TestsFailed})
}

func refineNotice(defs jsonschema.Definitions) {
	code, _ := defs["Notice"].Properties.Get("code")
	code.Extras = map[string]any{noticeCodesExtra: noticeCodeList()}
}

type noticeCode struct {
	Code     uint16   `json:"code"`
	Key      string   `json:"key"`
	Params   []string `json:"params"`
	Optional []string `json:"optional,omitempty"`
}

func noticeCodeList() []noticeCode {
	codes := contracts.Codes()
	listed := make([]noticeCode, 0, len(codes))
	for _, code := range codes {
		params := code.Params()
		if params == nil {
			params = []string{}
		}
		listed = append(listed, noticeCode{Code: uint16(code), Key: code.Key(), Params: params, Optional: code.OptionalParams()})
	}
	return listed
}

func uint64Pointer(value uint64) *uint64 {
	return &value
}
