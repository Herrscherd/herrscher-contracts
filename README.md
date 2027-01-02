# herrscher-contracts

**The port package.** Every Herrscher plugin implements interfaces declared here,
and the core consumes only these.

It is types and interfaces plus a few thin helpers. No runtime, no daemon, no
plugin logic. The root package depends on the Go standard library and on the
`i18n` sub-package, which brings go-i18n and x/text (see below). Go 1.27.

## Packages

The module is cut by family, so a plugin imports the packages it implements and
no other.

```go
import (
	contracts "github.com/Herrscherd/herrscher-contracts"
	"github.com/Herrscherd/herrscher-contracts/gateway"
	"github.com/Herrscherd/herrscher-contracts/plugin"
)
```

| Tier | Package | What it holds |
|---|---|---|
| 1 | `plugin` | `plugin.Plugin`, the registry, the configuration a plugin reads, and the factories of each family |
| 2 | `backend` | the model edge: backends, their events, accounts, compaction |
| 2 | `gateway` | the channel edge: gateways, hubs, the control of a session |
| 2 | `connector` | the connectors, their operations and their sign in |
| 2 | `memory` | the memory port, its scopes and the policy of a conversation |
| 2 | `forge` | the code forges, their references, reviews and checks |
| 2 | `command` | the command tree |
| 2 | `ui` | the interface a plugin declares |
| 3 | `contracts` (the root) | the vocabulary that several families share: identities, access, prompts, tool calls, codes and notices |
| 4 | `i18n`, `internal/*` | the languages and catalogs, and the helpers of this module |

A package imports only packages of a lower tier. Two families never import each
other: a type that two of them need goes down to the root, and a type that only
one family uses lives in that family. Only what depends on several families,
such as `plugin.Plugin` and its factories, lives in `plugin`. `layers_test.go` lists every package of the module with its
layer, and fails on an import that does not go down or on a package it does not
list.

`protocol` is the wire between the host and its clients. The test support
packages, such as `forgetest`, `connectortest` and `echotest`, are imported from
`_test.go` files only.

In this document a name with a package prefix, such as `gateway.Gateway`, is in
that package. A name without one is in the root package or in the package its
section or its file names.

## No capability types here

This rule is mandatory for every change. This package declares the ports and a
generic API to do things (register, resolve, call, notify, withdraw). It knows
no capability type: nothing about what any particular plugin does, and no word of such a domain in its code. A plugin that
publishes types for another plugin to use does it in a public package of its
own module, and one plugin reaches another only through the host's generic
resolver. A change that needs a capability type here is the sign that a
generic mechanism is missing: add that mechanism instead. The same rule on the
host side is in
[herrscher's architecture](https://github.com/Herrscherd/herrscher/blob/master/docs/architecture.md).

## What belongs here, and when it ships

This rule is mandatory for every change, like the one above.

A type or a function belongs here when the host exchanges it with at least one
plugin. What two plugins exchange with each other is in a public package of the
one that offers it (see above), and a helper that one module uses stays in that
module. The package that receives an addition is given by [Packages](#packages).

Each release makes every importer of a changed package move, so additions ship
together:

- Additions that serve the same piece of work are one pull request and one
  release. A release that adds a single field for a change still in progress
  waits for the rest of it.
- A change that breaks an importer is made once, in its final shape. The
  importers move in the same series, and no old name, alias or old format stays.
- A change goes in the narrowest package that can hold it: an addition to
  `forge` asks nothing of a gateway, an addition to the root asks everyone.

Dependabot opens the version pull request of each importer every day. The
`Importers` workflow also runs every day and fails when an importer requires an
older version although a package it imports has changed since. It names the
importer and the packages.

## Ports

A **required** port must be satisfied for a plugin of that category to work. An
**optional** one is a capability: the host type-asserts for it and degrades when
it is absent.

### Model edge

| Port | File | Kind | What it does |
|---|---|---|---|
| `backend.Backend` | `backend/backend.go` | required | `Respond(ctx, Prompt, onEvent)` returns a reply, plus `Close` |
| `backend.ResumeAware` | `backend/backend.go` | optional | exposes an opaque `ResumeToken()` the host persists and feeds back |
| `backend.ChoiceAware` | `backend/backend.go` | optional | `backend.PendingChoice()`: the turn is blocked on an interactive pick |
| `backend.ChoiceInjector` | `backend/backend.go` | optional | `InjectChoice` answers that pick out of band |
| `backend.SkillNative` | `backend/skill.go` | optional | `NativeSkills()`: the backend loads skills itself, so the host skips injection |
| `backend.Compactor` | `backend/compact_stack.go` | optional | `Compact(ctx, backend.CompactRequest, onEvent)` shortens a session's context. A backend's is its default, a plugin's is a custom stage |
| `backend.StageTrigger` | `backend/compaction.go` | optional, on a `backend.Compactor` | `TriggerPercent()` is the share of the window from which a custom stage wants to run, before the host's `AutoCompactPercent`. Zero means the host's threshold |
| `backend.HistoryEditor` | `backend/history.go` | optional | `ReadHistory(ctx)` returns the conversation the model sees, `PruneHistory(ctx, edits)` prunes tool calls from it in place, all or nothing |
| `backend.FileProducer` | `backend/backend.go` | optional | `TakeFiles()` hands over the files the last `Respond` rendered, once |

### Channel edge

| Port | File | Kind | What it does |
|---|---|---|---|
| `gateway.Gateway` | `gateway/gateway.go` | required | `Manifest`, `Post`, `Reply`, `React`, `Menu` |
| `gateway.Closer` | `gateway/gateway.go` | optional | `Close(ctx)` stops the plugin's goroutines and waits for them within `ctx` |
| `gateway.ChannelReader` | `gateway/host.go` | optional | `Enabled`, `DefaultChannel`, `EnsureChannel`, `Read`, `Unreact`, `UpsertStatusMessage` |
| `gateway.ChannelAdmin` | `gateway/host.go` | optional | `Kind`, `CreateUnder`, `ForumPost`, `Archive`, `Send`, `ChannelRef` |
| `gateway.MenuRouter` | `gateway/host.go` | optional | `RouteMenu`: menu picks return to a named route, not to the channel |
| `gateway.Prober` | `gateway/host.go` | optional | `Probe` round-trip latency, for liveness |
| `gateway.EventSink` | `gateway/event.go` | optional | `Emit(Event)`: the gateway renders the live turn stream itself |
| `gateway.RoutedEventSink` | `gateway/event.go` | optional | `EmitTo(Conversation, Event)`, the multi-session variant, preferred over `gateway.EventSink` |
| `gateway.Foreground` | `gateway/foreground.go` | optional | `RunForeground`: the gateway owns the main thread (a TUI). At most one |
| `gateway.NoticeSink` | `gateway/gateway.go` | optional | `Notify(ctx, conv, lang, Notice)`: the gateway renders a notice itself, in the given language, with English as the fallback. Without it, `gateway.Degrade` renders the text |
| `gateway.OperatorPoster` | `gateway/gateway.go` | optional | `PostNoticeForOperator(ctx, conv, lang, notice)` posts a notice for the operator alone, rendered by the gateway in `lang`, kept out of every session's turn, channel context, quoted reply and history, and out of the gateway's own verbs and tools; the id names every part of a split post, and `WithdrawForOperator(ctx, conv, msg)` removes them all. `gateway.Degrade` keeps the port and never falls back to another one (`gateway.ErrNoOperatorPost`); `gateway.OperatorPosterOf(g)` tells whether g, wrapped or not, has it |
| `gateway.FileSender` | `gateway/gateway.go` | optional | `SendFiles(ctx, conv, replyTo, text, files)` posts text with files attached. Without it, `gateway.Degrade` replies with a text that lists the names and paths |
| `gateway.SessionControlReceiver` | `gateway/session_control.go` | optional | `BindSessionControl` receives the host's session-control handle |
| `plugin.CatalogSource` | `plugin/catalog_source.go` | optional, deprecated | `Catalog() fs.FS` on a live instance; use the descriptor field `plugin.Plugin.Catalog` instead |

### Memory

| Port | File | Kind | What it does |
|---|---|---|---|
| `memory.Memory` | `memory/memory.go` | required | `Recall`, `Record`, `Search`, `Links`, `Unlink`, `Close`. Passive verbs only |
| `memory.Provisioner` | `memory/memory.go` | optional | `EnsureProject`, `EnsureAgent` create scope-root nodes |
| `memory.Locator` | `memory/memory.go` | optional | `Locate` returns openable URIs (`memory.Location{Link, File}`) for a node, where `Link` is a link a person opens in a viewer of their choice |
| `memory.Deleter` | `memory/memory.go` | optional | `Delete` forgets a node by key, idempotently |

### Conversation policy

| Port | File | Kind | What it does |
|---|---|---|---|
| `memory.Orchestrator` | `memory/orchestrator.go` | required | `Context`, `Observe`, `Consolidate`, `Close`. Session-scoped |
| `memory.CurationHook` | `memory/memory.go` | required | `Consolidate`, embedded in `memory.Orchestrator` |
| `plugin.MemoryLender`, `plugin.MemoryCommands` | `plugin/memory_commands.go` | optional, on a `plugin.Plugin` (`plugin.MemoryCommands`) | a factory that declares the families a plugin adds to the native families open to plugins (`memory`, `skill`), over the memory a `plugin.MemoryLender` borrows for the operator when the command runs; the factory receives the lender and returns `[]command.FamilyNode` |
| `memory.TurnReactor` | `memory/turn_reactor.go` | optional | `React` handles in-band memory markers and strips them |
| `memory.MessageContext` | `memory/message_context.go` | optional | `ContextFor` recalls the background for the message being answered, within a token cap |
| `memory.CountedContext` | `memory/counted_context.go` | optional | `ContextWithItems` and `ContextForWithItems` return the text of `Context` or `ContextFor` with the nodes it was written from; a node counts once as soon as one of its lines is in the text, so a host can count the memories it injects. An orchestrator without this capability gives an unknown count (`Items` absent), since a host is expected to fall back to `Context` or `ContextFor` |
| `memory.LimitedContext` | `memory/limited_context.go` | optional | `ContextForWithin` recalls the background for the message being answered within a `RecallLimit`: how many memories are looked up, and the token cap of the text. A zero `Items` leaves the number to the orchestrator, a zero `Tokens` leaves the text uncapped |

### Code forge

| Port | File | Kind | What it does |
|---|---|---|---|
| `forge.RequiredChecksSource` | `forge/forge.go` | optional, on a `forge.Forge` | `RequiredChecks(ctx, repo, branch)` returns the `forge.RequiredCheck`s (each built by `forge.NewRequiredCheck`, with a name and an optional app `AppID`) that the rulesets, then the branch protection, of the branch require. A read that fails wraps `forge.ErrRequiredChecksUnknown`, which a host reads as pending, never as an empty list. It lets a host wait for a required check that has not been created yet |
| `forge.Forge` | `forge/forge.go` | required | `Manifest`, `Connection` (login, token source, permissions, rate limit), `Repositories` (the repositories the account can read, paged), the pull request verbs `OpenPullRequest`, `forge.PullRequest`, `Checks`, `ReviewThreads`, `ReplyToThread`, the CI verb `JobLog` (the tail of a job's log, bounded by `maxBytes`) and `Issue`. One implementation per forge (GitHub, GitLab, Forgejo) |
| `forge.PullRequestLister` | `forge/pull_listing.go` | optional, on a `forge.Forge` | `PullRequests(ctx, repo, query, page)` lists the pull requests of a repository that a `forge.PullRequestQuery` selects, paged, the most recently updated first, as `forge.PullRequestSummary` values, each carrying its `PullRequestState` (open, merged or closed). The query's `States` are the states listed, the open ones alone when empty. It returns `forge.ErrWrongHost` for a repository on another host, `forge.ErrInvalidPullRequestQuery` for a state that is not declared and `forge.ErrInvalidPageLimit` for a page limit below 0 or above `forge.MaxPageLimit` |
| `forge.PullRequestReviewerLister` | `forge/reviewers.go` | optional, on a `forge.Forge` | `PullRequestReviewers(ctx, ref)` returns every reviewer of a pull request, unpaged, sorted by account name with each account once and the author left out, as `forge.PullRequestReviewer` values: an account name and a `forge.ReviewerState` (`approved`, `changes_requested`, `commented` or `pending`). A plugin derives the state with `forge.DeriveReviewerState` from the raw `forge.ReviewRecord` values and the requested reviewers, which returns false for an account that is not listed. It returns `forge.ErrWrongHost` for a pull request on another host |
| `forge.PullRequestCommitLister` | `forge/commit_list.go` | optional, on a `forge.Forge` | `PullRequestCommits(ctx, ref, page)` lists the commits of a pull request, paged, oldest first, as `forge.PullRequestCommit` values: a `forge.CommitSHA`, a title cut at its first line, the author's name and the authoring instant (zero when unknown). Following the cursor to its end lists each commit once. It returns `forge.ErrWrongHost` for a pull request on another host and `forge.ErrInvalidPageLimit` for a page limit outside 0 to `forge.MaxPageLimit` |

### Connectors

| Port | File | Kind | What it does |
|---|---|---|---|
| `connector.Connector` | `connector/connector.go` | required | the port of `CategoryConnector`: an external capability an agent reads from or acts on. Built by `connector.New(family, kinds, factory, operations...)` and set as `plugin.Plugin.Connector`. Each operation is an `connector.OperationSpec` (name, help key, the `Resource` it touches, typed `connector.OperationParam`s, `Effect`, `Stream`, `MaxBytes`) bound to one function by `connector.NewOperation`. Its `Access()` is that resource with the level its effect implies (`Effect.Level()`), so a plugin declares the access of each verb once, with its effect. `Validate` refuses an operation with no resource (`connector.ErrMissingResource`). The host reads the declarations without building anything and gives each operation a verb `<family> <operation>`, a self tool when it reads, the access check, the approval, the journal and the local file handling. `Validate` refuses a declaration with a `*connector.DeclarationError`. An operation with `Proposable` set lets an agent propose a call of it, which the operator then keeps or ignores, and needs `EffectWrite` (`connector.ErrProposableEffect`). A parameter with `OperatorOnly` set is kept for the operator and is an optional `connector.ParamValue` (`connector.ErrOperatorOnlyParam`). The refusal is the host's: herrscher makes it, in a call as in a proposal, from the release that includes herrscher#775, and an older host ignores the field and hands the value to the plugin. An operation with `Occupations` set to an `connector.OccupationWindow` names two of its `connector.ParamValue` parameters as the bounds of the window in which the host gives its occupations (`connector.ErrOccupationWindow` when a bound is not a declared value). `connector.ValidateFamily(family, reserved, registered)` refuses a family that is a verb family of the host (`connector.ErrReservedFamily`) or already declared by another connector (`connector.ErrFamilyTaken`). `Subject` is the canonical approval subject, in which a value of 120 runes or more, or one holding `…sha256:`, reads as its first 120 runes, `…sha256:` and 16 hex digits of its digest, so no literal mimics the digest form of another value. `Validate` also refuses an operation named like a verb the host gives every family (`connector.ErrReservedOperation`, `connector.ReservedOperations`), a setting keyed like a flag of the host's add verb (`connector.ErrReservedSetting`, `connector.ReservedSettings`), a read that declares a local source (`connector.ErrReadWithLocalSource`: sending a file is a write) and a `MaxBytes` above `connector.MaxOperationBytes` (1 GiB) or a `MaxDataBytes` above `connector.MaxOperationDataBytes` (16 MiB) (`connector.ErrSizeCapTooLarge`). `Build` makes a `connector.Instance` whose `Run` refuses another target, an undeclared stream, a cap outside the declared one and a call without a required parameter or with a required scoped path at the root (`connector.ErrMissingParam`), hands the plugin only the values, paths and sources the operation declares, bounds every stream and local source to the call's cap, returns an empty output whenever it returns an error, and returns the data, and the `Meta` a text renderer alone reads, encoded once as a `json.RawMessage`, refused past `MaxDataBytes` (`connector.DefaultMaxDataBytes`, 1 MiB, when zero). When a read that declares a scoped path is called at the root of an instance that exposes scopes, the host lists the scopes itself and never calls the plugin; a read that declares no scoped path always runs. A send needs send access to the instance and runs at once under it, with no approval put to the operator per call. A failed write or send counts as having reached the service unless its error wraps `connector.ErrUnsent` |

### Implemented by the host, consumed by plugins

| Port | File | What it does |
|---|---|---|
| `forge.Reviewer` | `forge/review.go` | the optional verbs of a forge that moves a pull request through review: `MarkReadyForReview` (a draft becomes ready), `SubmitReview` (a `forge.ReviewSubmission` built by `forge.NewReviewSubmission(ref, head, verdict, body)`, which takes the head the review was read at and refuses a zero head, a verdict outside its closed set and a body with no text for `request_changes` or `comment`; a head that moved before the plugin reads it just ahead of the write gives `forge.ErrHeadMoved`, and one that moves after that read leaves the review on the commit it names), `CommentOnLine` (a `forge.LineComment` built by `forge.NewLineComment(ref, head, path, line, side, body)`, anchored to the head it was read at, a relative path, a line from 1 and a `forge.DiffSide`; a head that moved before that same read gives `forge.ErrHeadMoved`), `ResolveThread` (a `forge.ThreadRef`), and `MergeAtHead` (a `forge.PullRequestMerge` built by `forge.NewPullRequestMerge`, which offers only the merge commit and guards it by the head the merge names, a moved head giving `forge.ErrHeadMoved`). A write the forge refuses as invalid, with no more precise sentinel naming the cause, gives `forge.ErrWriteRefused`, and a merge it refuses with a state gives `forge.MergeRefusedError`. The plugin calls `Validate` on a `forge.ReviewSubmission`, a `forge.LineComment` or a `forge.PullRequestMerge` before it acts on it, and `Validate` refuses the zero value. Found by a type assertion, as `forge.PullRequestFeed` is, so a plugin without them still satisfies `forge.Forge`. `MergeAtHead` is the only merge the contract offers: `forge.Forge` no longer declares `MergePullRequest`, and a plugin that still has the method keeps compiling |
| `forge.Forge` | `forge/forge.go` | the operations of one forge host: its `Manifest` and `Connection`, the repositories the account can read (`Repositories`, paged), the access a token has to a repository, pull requests (open, read), checks and their job logs, review threads, and issues. Paged reads take a `forge.PageRequest` and return a `forge.Page`; the event stream of pull requests is the optional `forge.PullRequestFeed` interface, found by a type assertion, so a plugin without it still satisfies `forge.Forge`. The revision of an issue listing is the optional `forge.ConditionalIssues` interface, whose `IssuesSince` returns an `forge.IssueListing` and `forge.ErrNotModified` for an unchanged listing, for the same reason. The feed works in process only: the host compiles the plugin that serves a forge into its own binary, and no wire transport carries it. A method on a repository of another host returns `forge.ErrWrongHost`, which the `forgetest` package checks for every method |
| `forge.Credentials` | `forge/forge.go` | `Token(ctx, host)` returns the `forge.Token` for a `ForgeHost`, `Invalidate(ctx, host)` drops it after a 401. The host owns the secrets; a forge plugin never stores a token |
| `forge.Declaration`, `forge.IssueWebhook`, `forge.IssueAnnouncement`, `forge.ErrInvalidIssueWebhook` | `forge/declaration.go` | what a forge plugin declares beside its `forge.Forge` port, set on `plugin.Plugin.ForgeDeclaration`: the name the forge shows under (`Name`), the git config key that names its account (`IdentityKey`), and the webhook it posts issue events to. `forge.IssueWebhook` names the route the host serves, the event, delivery and signature headers, the signature prefix (the digest is HMAC-SHA256 of the body under the host's secret), and a `Parse` that reads one delivery into an `forge.IssueAnnouncement`, or reports that the delivery announces nothing. `Validate` refuses a webhook missing any of its parts, and a route that is not a plain path (a leading `/`, safe segments, no `..`, no ServeMux pattern) with `forge.ErrInvalidIssueWebhook` |
| `plugin.SetupDeclaration`, `plugin.SetupScreen`, `plugin.SetupMode`, `plugin.SetupField`, `plugin.SetupCheck`, `plugin.SetupProbe`, `plugin.SetupResult`, `plugin.SetupMessage`, `plugin.ValidateSetup` | `plugin/setup_declaration.go` | how a plugin shows in the host's setup, set on `plugin.Plugin.Setup`: the module that installs it, its description, its place in its category, whether it is recommended, the screen that configures it and the trial of its CLI. The host draws the screen, saves the fields, runs the checks and bounds them in time. A check receives only the fields it names in `Reads`, through a `plugin.SetupProbe` that also lends it an HTTP GET and a command runner. Every text is a key of the plugin's own catalog, which `plugin.ValidateSetup` verifies at startup with the rest of the declaration |
| `UICatalog`, `UICatalogBundle`, `UIMessage` | `protocol/protocol.go` | the answer of `ui catalog --json`: the messages of the catalog of each plugin the client gets, in one language, with their plural forms. See [Interface contributed by a plugin](#interface-contributed-by-a-plugin) |
| `ui.Bundle`, `ui.Declaration`, `ui.Block`, `ui.Binding`, `ui.Action`, `ui.Icon`, `ui.CheckIcon`, `plugin.LoadUI`, `plugin.ValidateUI`, `ui.Bundle.CheckVerbs`, `UIVerb`, `UIReach` (`UIReachAll`, `UIReachPlugins`, `UIReachNone`, `UIReach.All`), `Reach` on a family, group or leaf | `ui/declaration.go`, `plugin/ui.go`, `ui_reach.go` | what a plugin adds to a client's interface, read from its own `ui` folder set on `plugin.Plugin.UI`. See [Interface contributed by a plugin](#interface-contributed-by-a-plugin) |
| `ui.GalleryOperation`, `ui.GalleryReads`, `ui.GalleryWrites`, `ui.GalleryVerdict`, `ui.GalleryOverview`, `ui.GalleryPage`, `ui.GalleryDetail`, `ui.MaxGalleryID`, `ui.GalleryContent`, `ui.GalleryTriageChange`, `ui.GalleryTriageStep` | `ui/gallery.go` | the operations the client calls on the family of a `gallery` block, and the JSON they answer and take. See [Interface contributed by a plugin](#interface-contributed-by-a-plugin) |
| `SettingKind`, `SettingChoice`, `plugin.ValidateSettings` | `setting.go`, `plugin/settings.go` | how a client edits each setting of `Manifest.Config`: its label, group, kind, choices, and whether it needs a restart or is advanced |
| `Plurals`, `Messages` | `i18n/messages.go` | the messages of a catalog read from its sources in one language, each with the plural forms go-i18n reads from it, without rendering |
| `plugin.SecretShape` | `plugin/secret_shape.go` | a token form a plugin issues, set on `plugin.Plugin.SecretShapes`: its fixed `Prefix`, then at least sixteen letters, digits, underscores or hyphens. `plugin.Registry.SecretShapes` collects the shapes of every registered plugin, so the host masks the tokens of each plugin it has built in and of no other |
| `connector.Hooks`, `connector.Tool`, `connector.TextView`, `connector.TextRenderer`, `connector.Scope` | `connector/hooks.go` | what a connector does outside its operations, each optional and set by `connector.Connector.WithHooks`: `Holds` (its own files in `connector.Config.Dir` already name an instance, so the host refuses an add before asking), `Forget` (removes what it keeps of an instance when the operator removes it) and `Tool` (the command it drives, for the health of the host) and `Notify` (the `connector.OperatorNotice`s it has due, polled every `NotifyEvery`, which the host posts to the operator in each operator's language, rendered from the plugin's own catalog keys). `connector.Operation.WithText` binds a `connector.TextRenderer` (`connector.Connector.Text` returns `connector.ErrNoText` for an operation without one) that turns the JSON data of a call into the text a human reads, with the plugin's own catalog keys; `--json` still prints the data. `connector.Scope` is one entry of the answer the host gives itself to a read that declares a scoped path, called at the root of an instance that exposes scopes |
| `connector.Secrets` | `connector/secret.go` | `Secret(ctx, key)` returns a `connector.Secret` the host stored at sign in, only for a key the instance's kind declares secret (`connector.ErrUndeclaredSecret` otherwise, enforced by `connector.Connector.Build`). `Replace(ctx, key, secret)` writes back a secret the service rotated, only under a key the kind declares as a secret setting. An OAuth kind reads its access token under `connector.AccessToken` and never replaces it; the host keeps and refreshes the refresh token |
| `gateway.SessionControl` | `gateway/session_control.go` | `Dispatch`, `Create` and `Close` (return a `Result`), `Sessions`, `Scrollback`, `Resume`, `Interrupt` |
| `gateway.Coordinator` | `gateway/coordinator.go` | `Handoff`, `Delegate`, `Report`, `Merge`, `Seal`, `FanOut`, `Route` |
| `RosterProvider` | `roster.go` | `Agents()`, the agents a session may delegate to |
| `gateway.AgentDirectory` | `gateway/agent_voice.go` | `AgentVoices(gateway)`, how each agent speaks on a gateway: its own bot token or the gateway's bot under its name, its `gateway.ReplyRule` and the channels where it answers everything. An optional capability of the `gateway.SessionControl` a gateway receives, found by a type assertion. The list is sorted by agent name, safe for concurrent calls, and a copy the caller owns |
| `gateway.Liveness` | `gateway/liveness.go` | `HeartbeatAck`, the sink for a gateway's keepalive |

### Types and helpers, not ports

| Name | File | What it is |
|---|---|---|
| `ModelSpec`, `Route`, `RoutePolicy` | `models.go` | a model a vendor serves, its route, and the policy that bounds it, plus `ValidateModels`, `FilterModels`, `GatewayCreds` and `NewGatewayCreds` |
| `backend.MergeEnv`, `backend.ParseEnvSetting`, `backend.EncodeEnvSetting` | `backend/spawnenv.go` | encode and decode the per-session environment the host injects at spawn, and the `Env*` key constants both sides must use |
| `WithPrincipal`, `PrincipalFrom` | `principal.go` | who is asking, carried on the context |
| `ApprovalRequest`, `ApprovalAnswer`, `ApprovalDecision`, `ParseApprovalDecision`, `ErrInvalidDecision`, `ApprovalRefusal`, `ParseApprovalRefusal`, `ErrInvalidRefusal`, `ApprovalAsker`, `WithApprovalAsker`, `ApprovalAskerFrom` | `approval.go`, `approval_context.go` | a tool approval asked during a turn and its verdict, and the asker a backend carries on the context |
| `Serve`, `WithErrorHandler`, `Ask`, `ConnectionError`, `ErrUnreadableAnswer`, `ErrMissingRequestID`, `MaxConcurrentConnections`, `EnvApprovalSocket` | `approvalsock/` | the local Unix socket that carries one approval from the hook to the backend and back, its reported failures, and the environment variable that names its path |
| `CompactTrigger`, `backend.CompactRequest`, `backend.CompactResult` | `compact_trigger.go`, `backend/compaction.go` | why a compaction runs (`manual` or `automatic`), and what a stage receives and reports. The host reads only `Note` as text, so producers set `Note` (English) and `Notice` (the code) until the host reads the code |
| `backend.StageTrigger`, `backend.ValidateStageTriggerPercent`, `backend.ErrStageTriggerPercentOutOfRange` | `backend/compaction.go` | the threshold from which a custom stage asks to run, never later than the host's, and the check the host runs on it |
| `backend.CompactStage`, `backend.RunCompactStack`, `backend.CompactStageBackend` | `backend/compact_stack.go` | a compaction stack run in order, and the reserved name of the session's backend stage |
| `History`, `HistoryMessage`, `HistoryCall`, `HistoryRole`, `HistoryEdit`, `PruneAction`, `PruneOutcome`, `ValidateHistoryEdits` | `history.go` | a session's conversation as a stage reads it, and the edits that prune its tool calls |
| `ToolCall`, `ToolCallState`, `ToolCallStates`, `ParseToolCallState`, `ErrUnknownToolCallState`, `ErrInvalidToolCall` | `tool_call.go` | one transition of a tool call (`started`, `succeeded` or `failed`) under the same `ID` for its start and finish, the closed set of states, and the check that refuses a malformed call on the wire |
| `TurnContext`, `TurnPlace`, `TurnSpeaker`, `TurnMessage` | `turn_context.go` | what is known about the conversation an inbound message belongs to, which the host renders into the context of the turn |
| `TurnMention`, `TurnCheck`, `MentionKind`, `MentionKinds`, `MentionState`, `MentionStates`, `MentionCheckState`, `MentionCheckStates` | `turn_context.go` | a pull request or an issue the message names by its number, with its state, its description and its checks, and the closed sets of their words |
| `backend.KindTool`, `backend.KindToolDone`, `backend.Event.ValidateToolCall` | `backend/backend.go` | the kinds that start and finish a tool call, and the check of the call's shape against its kind |
| `SessionIssue`, `ErrInvalidSessionIssue` | `session_info.go` | the issue a session was opened for, with the task boxes its body holds (`Number`, `Checked`, `Total`), and the refusal of an issue whose `Number` is not above zero or whose `Checked` is negative or above `Total`, on encoding and on decoding alike |
| `DecodeEvent`, `ErrInvalidEvent` | `event_codec.go`, `event.go` | the entry point that decodes an `Event` from its JSON, and the refusal of a field of the wrong type, named by its wire name, and of an outcome that names no turn outcome |
| `TurnOutcome`, `TurnFailed`, `TurnInterrupted`, `ParseTurnOutcome`, `ErrUnknownTurnOutcome` | `turn_outcome.go` | how a turn ended when it did not complete (`failed` or `interrupted`), carried by `Event.Outcome` on the terminal reply. The empty outcome is a completed turn. Any other text is refused, and the refusal never repeats it |
| `HandoffMode`, `HandoffNone`, `HandoffFull`, `HandoffSummary`, `HandoffModes`, `ParseHandoffMode`, `ErrHandoffMode` | `handoff_mode.go` | how much of the earlier conversation a session switch carries into the new backend (`none`, `full`, `summary`), the list of modes in the order they are offered, and the parse of a word into a mode. A word outside the list is refused with `ErrHandoffMode`, which never repeats the word. `gateway.HandoffRequest` in `coordinator.go` is a different concept |
| `ErrInvalidApproval` | `approval.go` | the refusal of an `ApprovalRequest` or `ApprovalAnswer` field of the wrong JSON type, named by its wire name, and of an `ApprovalAnswer` whose `Decision` names no decision |
| `HealthState`, `WorstHealth`, `ProbeAccess`, `ProbeReport`, `HealthProber` | `health.go` | the outcome of a health check (`ok`, `degraded`, `down`, `off`, `unknown`), the account it checks, and the plugin level function that runs it |
| `LimitWindow`, `Limit`, `LimitReport`, `LimitReader`, `ErrLimitsUnavailable`, `ModelUsage` | `limits.go`, `budget.go` | the vendor usage limits of an account (`five-hour`, `weekly`, `monthly`), the plan the vendor names, the plugin level function that reads them, and the usage of one model within a turn |
| `ContextPart`, `ContextMemory`, `ContextSkills`, `ContextDelegation`, `ContextCapabilities`, `ContextIdentity`, `InjectedPart`, `ErrInvalidInjectedPart`, `ErrNegativeInjectedItems`, `ErrNegativeInjectedTokens`, `ErrInvalidInjectedKeys` | `context_part.go` | the blocks the host writes into the context of every turn, the estimated size of each and, for a block that is a list, the number of entries it carries (`Items`, the number of entries the block carries, absent when the host gives no count and `0` when the block carries none, its frame kept) and the key of each entry (`Keys`, absent when the host gives none), carried by `Event.Injected` on the terminal reply. An `Items` below zero is refused both when a part is encoded and when it is decoded, with `ErrNegativeInjectedItems`, and so is a `Tokens` below zero, with `ErrNegativeInjectedTokens`; `Keys` must be exactly one non-empty, unique key per counted entry, and any other set of keys is refused with `ErrInvalidInjectedKeys`; a wrong JSON type in a part is refused with `ErrInvalidInjectedPart` |
| `ModelReadable` | `attachment_readable.go` | whether the host hands an inbound `Attachment` to a model (an image, a text file, a PDF, JSON, XML, TOML or YAML), read from its type or, without one, its extension. A gateway that stages files itself checks it before downloading |
| `OutboundFile`, `ValidateOutboundFile`, `ErrInvalidOutboundFile` | `prompt.go` | a file a backend rendered to disk (`Path` inside the turn's `Prompt.Outbox`, `Name`, `ContentType`), and the check the host runs before a gateway gets it |
| `CompactStats`, `CompactOutcome`, `CompactOutcomes`, `ParseCompactOutcome`, `ErrUnknownCompactOutcome`, `ErrNegativeCompactCount` | `compact_stats.go` | what a compaction stage measured for `herrscher usage`, its outcome (`done`, `short`, `failed`, `dry_run`, `skipped`), and the check `CompactStats.Validate` runs on its outcome and counts |
| `gateway.AgentVoice`, `gateway.ReplyRule` (`gateway.ReplyOnMention`, the zero value, `gateway.ReplyInChannels`, `gateway.ReplyNever`), `gateway.ReplyRules`, `gateway.ParseReplyRule`, `gateway.ErrUnknownReplyRule`, `gateway.BotToken` (`Secret`, `Valid`), `gateway.NewBotToken`, `gateway.ErrEmptyBotToken`, `gateway.ErrInvalidBotToken` | `gateway/agent_voice.go` | how one agent speaks on one gateway, when it answers (`mention`, `channels`, `never`), and the bot token it signs in with. The secret of a `gateway.BotToken` is unexported: `fmt` prints `[redacted]`, JSON writes `"[redacted]"` or `null` for the zero token, and an empty secret, or one holding anything but visible ASCII characters, is refused. A refused rule text is never repeated |
| `forge.Token`, `forge.NewToken`, `forge.ErrEmptyToken`, `forge.TokenSource` (`forge.TokenSourceSaved`, `forge.TokenSourceApp`, `forge.TokenSourceEnv`, `forge.TokenSourceCLI`), `forge.ErrUnknownTokenSource` | `forge/token.go`, `forge/states.go` | a credential for one forge host. Its secret is unexported; `fmt` and `String` print `[redacted]`, and JSON writes only the login and the source, or `null` for the zero token. `forge.TokenSource` says where it came from and renders as `unknown` when it names no source; an empty secret is refused |
| `forge.Repo`, `forge.NewRepo`, `forge.RepoFields`, `forge.ErrInvalidCloneURL` | `forge/declaration.go`, `forge/repo.go` | a repository a forge lists for the account: its reference, its https clone URL, its description (invalid UTF-8 replaced, then cut to 1024 bytes on a rune boundary), whether it is private and whether it is archived, and its default branch as a `forge.BranchName` (the zero value when the forge gives none). Built only by `forge.NewRepo` from a `forge.RepoFields`, which refuses a repository off the forge host, and a clone URL that is not an https URL naming that same repository or that `forge.ParseRepoRef` refuses (longer than 512 bytes). A plugin skips a repository it refuses, and a forge served under a base path is not supported |
| `forge.BranchName`, `forge.ParseBranchName`, `forge.ErrInvalidBranchName` | `forge/refs.go` | a git branch name, checked against the rules of `git check-ref-format --branch`, plus two rules of this package: not `@` alone, and at most 255 bytes. Built only by `forge.ParseBranchName`; the zero value names no branch, and `IsZero` reports it. The error does not repeat the text |
| `ForgeHost`, `ParseForgeHost`, `ErrInvalidForgeHost`, `forge.RepoRef`, `forge.ParseRepoRef`, `forge.ErrInvalidRepoRef`, `forge.RequireRepoHost`, `forge.ErrWrongHost` | `forge_host.go`, `forge/repo.go` | a checked forge host (an ASCII DNS name, lowercased, with an optional port that is the web and API port), and a checked repository (host, namespace, name), built only by `forge.ParseRepoRef` from `host/namespace/name`, an https URL, an ssh:// URL or a `git@` address. An ssh:// port is dropped, and port 443 is dropped from every host, so `github.com:443` and `github.com` are the same host. `forge.RequireRepoHost` refuses the zero host or repository, and one that belongs to another host. `==` on a `forge.RepoRef` is case-sensitive, so match repositories with `SameRepo` |
| `forge.ReviewSubmission`, `forge.NewReviewSubmission`, `forge.ReviewVerdict` (with `forge.ReviewVerdictApprove`, `forge.ReviewVerdictRequestChanges` and `forge.ReviewVerdictComment`), `forge.LineComment`, `forge.NewLineComment`, `forge.DiffSide` (with `forge.DiffSideLeft` and `forge.DiffSideRight`), `forge.PullRequestMerge`, `forge.NewPullRequestMerge`, `forge.ErrInvalidReviewVerdict`, `forge.ErrReviewBodyRequired`, `forge.ErrInvalidDiffPath`, `forge.ErrInvalidDiffLine`, `forge.ErrInvalidDiffSide`, `forge.ErrMergeMethodRefused`, `forge.ErrHeadMoved` | `forge/review.go`, `forge/states.go` | the review verbs of `forge.Reviewer`. A verdict and a diff side are closed sets whose zero value is outside them, and their `String` prints the raw number of a value they do not name. A review that asks for changes or comments needs a body with text, and a comment needs a relative path inside the repository, a line from 1 and a side. A review and a comment each carry the head commit they were read at, which a zero head refuses with `forge.ErrInvalidCommitSHA`, and the plugin returns `forge.ErrHeadMoved` instead of acting for one whose head moved before it reads the head just ahead of the write, a head that moves after that read leaving the review or comment on the commit it names. Each of the three has a `Validate` method that refuses the zero value and every invalid field with these sentinels, and the constructors call it. A `forge.PullRequestMerge` is only ever `forge.MergeMethodMerge`: squash and rebase are refused with `forge.ErrMergeMethodRefused`, and a validated merge never carries a zero head |
| `forge.PullRequestRef`, `forge.NewPullRequestRef`, `forge.IssueRef`, `forge.NewIssueRef`, `forge.JobRef`, `forge.NewJobRef`, `forge.ThreadRef`, `forge.NewThreadRef`, `forge.ErrInvalidRef`, `forge.Login`, `forge.ParseLogin`, `forge.ErrInvalidLogin`, `forge.ErrInvalidIssueQuery`, `forge.ErrUnsupportedIssueFilter`, `forge.IssueListing`, `forge.IssueListingRevision`, `forge.IssueListingETag`, `forge.ConditionalIssues`, `forge.PullRequestDraft`, `forge.PullRequest` (with `Checks` and `LatestReview`), `forge.ReviewID`, `forge.PullRequestFeed`, `forge.PullRequestSignal`, `forge.RequiredChecksSource`, `forge.RequiredCheck`, `forge.NewRequiredCheck`, `forge.Check` (with `AppID`, `Attempt`, `StartedAt` and `CompletedAt`), `forge.ReviewThread`, `forge.ReviewComment`, `Issue`, `forge.IssueQuery`, `forge.Actor`, `forge.Connection`, `forge.RateLimit`, `forge.Revision`, `forge.CommitSHA`, `forge.ParseCommitSHA`, `forge.ErrInvalidCommitSHA`, `forge.PullRequestCommit`, `forge.NewPullRequestCommit`, `forge.PullRequestReviewer`, `forge.NewPullRequestReviewer`, `forge.ReviewerState`, `forge.ParseReviewerState`, `forge.ReviewerStates`, `forge.ErrUnknownReviewerState`, `forge.ErrEmptyReviewerAccount`, `forge.ReviewRecord`, `forge.DeriveReviewerState` | `forge/refs.go`, `forge/forge.go`, `forge/login.go`, `forge/issue_query.go`, `forge/commit.go`, `forge/commit_list.go`, `forge/reviewers.go` | the values a `forge.Forge` takes and returns. A reference is built only by its `New…` constructor, which refuses a zero repository or a non-positive number. A `forge.Check`'s conclusion is read through `forge.Check.Concluded`, and its duration through `forge.Check.Duration`, which is known only when both `StartedAt` and `CompletedAt` are set and the completion does not precede the start. A zero instant is unknown, not the year one, so a check whose forge reports no start or no completion has no duration; an `forge.IssueQuery` reads its state through `forge.IssueQuery.Listed`, where the zero state lists open issues, and `forge.IssueQuery.Validate` refuses a state, sort or direction outside its closed set. The zero query filters nothing; a `forge.Login` is built only by `forge.ParseLogin`, and its zero value names no account. A `forge.CommitSHA` is 40 or 64 lowercase hex digits. A `LatestReview` is a `forge.ReviewID`, compared for equality only; an empty one proves nothing, since the forge reports it both when there is no review and when it reports no reviews, and a host cannot tell the two apart |
| `PullRequestState`, `forge.PullRequestEventKind`, `ChecksState` (with `ChecksUnknown`, the zero value), `forge.SummarizeChecks`, `forge.SummarizeRequiredChecks` and `forge.RequiredChecksSummary` (with `forge.ErrRequiredChecksUnknown` in `forge/errors.go`), `forge.MergeMethod`, `forge.MergeState`, `forge.CheckStatus`, `forge.CheckConclusion` (with `forge.ConclusionOther`), `forge.AuthorAssociation`, `forge.IssueState` (with `forge.IssueStateUnknown`, the zero value), `forge.IssueSort` and `forge.SortDirection` (both with a `default` zero value), `forge.RepoPermission` | `pull_request_state.go`, `forge/states.go`, `checks_state.go`, `forge/checks.go`, `forge/issue_query.go` | the closed sets of a forge: a pull request's state, a merge method and the merge state the forge reports, a check's status and conclusion, an author's association, an issue's state (unknown, open or closed), and an account's permission on a repository. Each `String` prints the raw number of a value it does not name, except `forge.TokenSource` and the zero `forge.IssueState`, which print `unknown`. `forge.SummarizeChecks` reads a list of `forge.Check`s as one `ChecksState`: an empty list is `none`, a failed check outranks an action-required one, an action-required one outranks a pending one, and a pending one outranks a pass. `forge.SummarizeRequiredChecks` reads the checks against the requirements a branch has: only the checks a requirement matches count, a required name no check matches is `pending`, a requirement with an `AppID` accepts only that app's check, and when the requirements cannot be read, the `forge.RequiredChecksSummary` returns `pending` (or failed or action required when a check says so) with a `Cause` wrapping `forge.ErrRequiredChecksUnknown`, so a host shows the cause and bounds its wait. A requirement with an empty name is an error matching `forge.ErrEmptyRequiredCheckName`. `forge.SummarizeChecks` counts every check it is given, re-runs included, as published. `forge.SummarizeRequiredChecks` reads only the latest attempt of each name and app, with or without requirements, so the two differ on a re-run; of two runs with the same attempt, the more severe one is read. `forge.NewRequiredCheck` refuses an empty name with `forge.ErrEmptyRequiredCheckName`. Its godoc maps each check conclusion to its state. A check whose conclusion is `action_required` reads as `action_required`, which a host shows as a check waiting for a human action, never as a failure; `other` reads as `failed` |
| `ToolAccess`, `ToolAccesses`, `ParseToolAccess`, `ErrUnknownToolAccess` | `tool_access.go` | the closed set of levels a session's tools run at, from `read_only` to `unrestricted`. Its text form is the wire word, and a word or value that names no level is refused with `ErrUnknownToolAccess` |
| `Foot` | `foot.go` | what the foot of the session sidebar shows: `SpendToday`, the cost since the start of the local calendar day, and `LinkedPerson`, the name of the person linked to the connection, omitted when no person is linked |
| `forge.ErrNotConnected`, `forge.ErrUnauthorized`, `forge.ErrForbidden`, `forge.ErrNotFound`, `forge.ErrNotModified`, `forge.ErrWriteRefused`, `forge.ErrFeedRefused`, `forge.ErrRequiredChecksUnknown`, `forge.ErrEmptyRequiredCheckName`, `forge.RateLimitedError`, `forge.MergeRefusedError` | `forge/errors.go` | the failures a caller tells apart on a forge: no credential, refused credential, missing permission, nothing under the reference, an unchanged resource, a write the forge refused as invalid, a refused event feed, the requirements of a branch that cannot be read, a required check with no name, a rate limit that carries its reset time (or says it is unknown), and a merge the forge refused with the state it reports |
| `ConnectorName`, `ParseConnectorName`, `connector.ScopedPath`, `connector.ParseScopedPath`, `ErrInvalidConnectorWord`, `connector.ErrInvalidScopedPath` | `connector_name.go`, `connector/path.go` | an instance name (1 to 32 lowercase letters, digits, `-` or `_`) and a checked path inside an instance: relative, UTF-8 kept byte for byte (so canonically equivalent spellings, such as NFC and NFD, and look-alikes such as a Latin and a Cyrillic a, stay distinct paths, as a byte-exact service like S3 needs), at most 1024 bytes, no empty, `.` or `..` segment, no backslash, control, invisible or format character. `Within` stops at a segment boundary. Neither refusal repeats the text |
| `Effect` (`EffectRead`, `EffectWrite`, `EffectSend`, `EffectAdmin`), `connector.ParamRole` (`connector.ParamTarget`, `connector.ParamScopedPath`, `connector.ParamLocalSource`, `connector.ParamLocalSink`, `connector.ParamValue`), `connector.OperationCall`, `connector.OperationOutput`, `connector.BoundStream`, `connector.Config`, `connector.Factory` | `effect.go`, `connector/connector.go`, `connector/stream.go` | what an operation does and what each of its parameters names, the checked call a plugin receives (target, paths, values, sources as readers, cap), what it returns (JSON data and an optional stream), and the bound a stream gets |
| `connector.SignIn` (`connector.SignInNone`, `connector.SignInKeys`, `connector.SignInOAuth`, `connector.SignInInteractive`), `connector.Kind`, `connector.Setting`, `connector.OAuthEndpoint`, `connector.InteractiveSignIn`, `connector.SignInRun`, `connector.SignInTerminal`, `connector.Secret`, `connector.NewSecret` | `connector/signin.go`, `connector/connector.go`, `connector/secret.go` | how the operator connects an instance of each kind, the settings it takes and which are secret, and a secret that never prints through fmt or JSON. An interactive kind may keep its credential in `connector.Config.Dir` and declare no secret; a `SignInOnly` secret is asked by the host and handed to the sign in through `connector.SignInRun.Secrets`, never stored; a `Linked` kind's sign in also runs in the daemon, handing each link to `connector.SignInRun.Link`, which the host posts to the operator alone; `connector.SignInRun.Claim` refuses a name taken while the sign in waited. The OAuth client registration belongs to the plugin: `connector.OAuthEndpoint` carries its `ClientID`, or names in `ClientIDSetting` the required, non-secret setting where the operator gives the client ID of the instance, and, when the provider needs one, a `PublicClientSecret`, public by design for an installed application. An interactive kind that renews its tokens sets `Renewal` (a token URL over https and a client, no authorisation URL) and returns a `connector.Grant` with `Tokens`: the host keeps the refresh token and expiry, lends the plugin only the access token, and renews it at `RenewalEndpoint`, where `HostSetting` names the non-secret setting whose forge host replaces the host of the token URL; a kind that does not renew returns no `Tokens` |
| `connector.ErrNotFound`, `connector.ErrUnauthorized`, `connector.ErrForbidden`, `connector.ErrUnsent`, `connector.ErrTooLarge`, `connector.ErrUnknownOperation`, `connector.ErrUnknownKind`, `connector.ErrWrongInstance`, `connector.ErrUndeclaredStream`, `connector.ErrMissingParam`, `connector.ErrReservedFamily`, `connector.ErrFamilyTaken`, `connector.DeclarationError` and its reasons, `connector.ErrProposableEffect`, `connector.ErrOperatorOnlyParam`, `connector.ErrOccupationWindow`, `connector.OccupationWindow`, `connector.Occupation`, `connector.OccupationOriginSchedule`, `connector.OperationCall.Occupations`, `connector.OperationCall.OccupationsCapped` | `connector/errors.go`, `connector/connector.go` | the failures a host tells apart on a connector call, a write that never left the machine among them, the refusals of a declaration, each located by kind, operation and parameter, and the occupations the host hands an operation that declares a window: a scheduled run with its title and origin, and whether the host stopped listing before the end of the window |
| `forge.PageRequest`, `forge.PageCursor`, `forge.Page`, `forge.MaxPageLimit`, `forge.ErrInvalidPageLimit` | `forge/page.go`, `forge/forge.go` | a paged read: a cursor, a limit from 0 to `forge.MaxPageLimit`, and the page that returns the items and the next cursor |
| `forge.MaxJobLogBytes`, `forge.ValidateLogLimit`, `forge.ErrInvalidLogLimit` | `forge/refs.go` | the largest log tail `forge.Forge.JobLog` returns, and the check of a requested size against it |
| `command.Family`, `command.Group`, `command.Leaf`, `command.FamilyNode`, `command.GroupNode`, `command.LeafNode`, `command.Tree`, `command.Native`, `command.PluginRoot`, `Role` (`RoleViewer`, `RoleMember`, `RoleOperator`, `RoleOwner`), `Access`, `Level`, `command.Spec` and the `Err*` sentinels of mounting | `command/tree_node.go`, `command/tree.go`, `command/tree_root.go`, `role.go`, `access.go`, `command/tree_types.go` | the command tree a plugin declares: families, groups and leaves inheriting role, session access, reach and resource. `command.Tree.Insert` checks every node at mount and refuses with the path of the command that breaks a rule. `command.Spec` is the catalog of the mounted commands |
| `CheckRefusesForeignHost`, `CheckListsRepositories`, `CheckPullRequestFeed`, `CheckConditionalIssuesRefusesInvalidInput`, `CheckConditionalIssuesBindsRevisions`, `CheckReviewerRefusesInvalidInput`, `CheckReviewerAnchorsOnHead`, `CheckPullRequestCommitListerRefusesInvalidInput`, `CheckPullRequestReviewersSortedOnce` | `forgetest/` | test support, imported from `_test.go` files only: `CheckRefusesForeignHost` calls every method of a `forge.Forge` that takes a repository, pull request, job, thread or issue with a reference on a foreign host, and fails the test unless each returns `forge.ErrWrongHost`. When the forge also implements `forge.IssueWriter`, `forge.RequiredChecksSource` or `forge.ConditionalIssues`, their methods are called the same way, with the branch `main` and an empty since for `IssuesSince`. `CheckListsRepositories` pages through `Repositories` one item at a time and fails unless a limit outside `forge.MaxPageLimit` is refused with `forge.ErrInvalidPageLimit`, a valid page returns no error, the listing ends with an empty `Next` within 100 pages, and every repository is on the host given. Each page gets ten seconds, a call that ignores its context fails at that deadline, and the whole walk gets two minutes, after which it fails naming the budget. `CheckPullRequestFeed` opens the `forge.PullRequestFeed` of a pull request, cancels it, and fails unless the channel closes within ten seconds of the cancellation and every signal is well formed, with an error signal, if any, the last before the close. A refusal at open passes. A valid signal sent after the cancellation is accepted, and the check does not prove that no new signal follows once the cancellation has been observed nor that no send blocks, so a plugin proves those in its own tests, along with the path of a stream that fails mid-stream, which the check cannot make fail. Its tests run the exported check under `testing/synctest`, so the timeouts are checked against simulated time. `CheckConditionalIssuesRefusesInvalidInput` fails unless an `forge.IssueQuery` outside its closed sets returns `forge.ErrInvalidIssueQuery` and a limit outside its range returns `forge.ErrInvalidPageLimit`. `CheckConditionalIssuesBindsRevisions` fails when the revision of one query, or of one page, is accepted by another, and when a revision of another read gives `forge.ErrNotModified` instead of the listing. `CheckReviewerRefusesInvalidInput` calls `SubmitReview`, `CommentOnLine` and `MergeAtHead` of a `forge.Reviewer` with their zero values and fails unless each returns `forge.ErrInvalidRef`. `CheckReviewerAnchorsOnHead` takes a `ReviewTarget`, an open pull request whose diff holds a line of a file on the right side, and reads its head through the `forge.Forge`. It fails unless a review, a line comment and a merge anchored on that head succeed and the pull request ends merged, and unless the same three anchored on another head each return `forge.ErrHeadMoved` and leave the head, state, latest review and thread count of the pull request as they were. Each page of the thread listing gets ten seconds, the listing ends within 100 pages, and the whole listing of one read gets two minutes, after which the check fails naming the budget. The merge runs last, so the target must be a pull request the plugin's tests own. A merge with a method other than merge never reaches a forge, since `forge.NewPullRequestMerge` refuses it, and a zero commit is refused by the constructors before a forge sees it, so these checks cannot test those refusals; the contracts package tests cover the constructors. A plugin runs these checks against its forge in its own tests, and skips the reviewer checks when its forge does not implement `forge.Reviewer` |
| `CheckConnectorDeclarations`, `CheckConnectorKeepsSecrets`, `CheckConnectorStreamUnblocks`, `CheckConnectorHonoursCancel`, `CheckConnectorError`, `CheckGallery`, `CheckGalleryAnswer`, `Invocation` | `connectortest/` | test support, imported from `_test.go` files only: a connector's declarations pass `Validate`; no canary secret lent to an instance, nor a secret the plugin writes back with `Replace`, comes back as is, in hex or in any base64 alphabet at any byte alignment (so inside an HTTP Basic header too) in the data, the stream or the error of a call, and the check fails when given no invocation, a kind with no secret, or calls that read no secret; a written back secret shorter than 16 bytes is not searched for, since it matches ordinary text; the plugin's own stream, called directly and not through the host's bound, lets a Read under way return, and its Close return, within ten seconds once the context is cancelled and the stream closed; a call with a context already cancelled returns within ten seconds; a failing call returns the typed failure the test names; a family answers every call of a `gallery` block with the effect and the params the client gives, and what it answers is what the client can draw. The example connector `notes`, in `example_connector_test.go`, runs every check but the secret one, since its kind has no secret, and the two of a gallery, since it keeps no image |
| `RequireRefusalWithoutEcho`, `RequireBareSentinel`, `RequireNoSecretFragment`, `Probe` | `echotest/` | test support, imported from `_test.go` files only: the checks that a refusal does not echo the input it refuses, by a run of four bytes, and that a bare sentinel carries no text added to it |

## Registration and config

A plugin declares a `plugin.Plugin{Manifest, <one factory>}` in `init()` and calls
`plugin.Register`.

Exactly one of `plugin.GatewayFactory`, `plugin.BackendFactory`, `plugin.MemoryFactory`,
`plugin.OrchestratorFactory`, `plugin.CompactorFactory`, `plugin.ForgeFactory` or `connector.Connector` is set, matching
`Manifest.Category`. A `connector.Connector` is a declaration and not a bare factory,
because the host reads its operations before building any instance. A `plugin.ForgeFactory` receives the config, the `ForgeHost` it
serves and the host's `forge.Credentials`, in that order after the context. The
host builds one forge per `ForgeHost`. The exception is `CategorySkills`, which has no port to
build and so declares no port factory. A gateway factory returns a
`plugin.GatewaySet{gateway.Gateway, Reader, Admin, gateway.Prober}`: one channel, with the optional
ports left nil.

`Manifest.Config []Setting` declares each env-bound setting. `plugin.Resolve` builds a
validated `PluginConfig` and fails startup naming every missing required key.

A setting may also describe how a client edits it: `Label` and `command.Group` are keys
of the plugin's catalog, `Kind` is one of `SettingKinds()` (text, url, path,
number, duration, bool, choice, multi, secret), `Choices` lists the values of a
choice or multi setting with the key that names each, `Restart` says the plugin
reads it only when it starts and `Advanced` hides it until asked. A secret has no
default and is kept by the host's vault, never shown back. `plugin.ValidateSettings`
checks all of it at startup. A setting that describes nothing is a text field.

`Manifest.Status` is the plugin's own maturity claim: `StatusLive` (the zero
value), `StatusWIP`, `StatusExperimental` or `StatusDeprecated`. It is
descriptive only and never affects discovery.

`Manifest.AttachmentHosts []string` names the hosts a gateway's attachment URLs
may point at. The host pins its downloads to that allowlist, so a gateway that
declares none has none downloaded.

`ModelReadable(Attachment)` is the one rule for which inbound files reach a
model. The host drops any other file, so a gateway that downloads files itself
asks it first and tells the author when a file is refused.

### Skills are orthogonal to the category

`plugin.Plugin.Skills` is a `plugin.SkillsFactory`. Any plugin may carry the playbooks that
teach an agent to use what it contributes, and a plugin of `CategorySkills`
carries nothing else.

The host calls it apart from the port factory, so a gateway that never
instantiates for want of a token still ships its playbook. A factory that returns
an error installs nothing, which is how a plugin declines on a machine that lacks
the tool its playbook describes.

## Interface contributed by a plugin

A plugin adds to a client's interface only what it declares in its own `ui`
folder, embedded in the plugin and set on `plugin.Plugin.UI`. A plugin without one adds
nothing. The host and the clients never name a plugin: they draw what the folder
declares, the same way for every plugin, and the client's own screens go through
the same registry.

```
ui/
  ui.json        the UIDeclaration
  icons/*.svg    the plugin's own icons
```

`ui.json` fills any of the places of the interface: `rail` entries, `views`,
`settings` pages, `panels` on a session, instance, account or approval, `menus`
items on those objects, `palette` actions, `status` items, `notices` categories,
home `widgets`, and `editors`, the editors a person may open a session's
worktree in. A screen is a tree of `ui.Block` of a closed set of types
(stack, columns, tabs, split, list, table, fields, card, stat, timeline,
markdown, diff, form, empty, notice, button, link, code, gallery). A client runs
no code of a plugin: a block reads its data through a `ui.Binding`, the argv of a
read only verb whose JSON output it selects with a JSON pointer, and an action
either runs a verb of the plugin or opens one of its views. Every write is therefore a
verb, with its access, roles and approvals.

A `gallery` block is an image bank drawn as a whole screen, for any connector
family that keeps images. Its binding is the `list` verb the host gives every
family, and the first word of that verb names the family:

```json
{"type": "gallery", "bind": {"verb": ["images", "list"]}, "writes": ["annotate", "store", "triage"]}
```

The client calls these operations of the family, each with `--bank <instance>`,
the instance being the target. A family answers the four reads, in the JSON of the type
named here, and declares in `writes` those of the three writes it answers: the
client draws no control for the others, so a read only gallery declares none.
The lists `projects`, `generators`, `entries`, `journal` and `near` are always
in the answer, empty when there is nothing to list.

| Operation | Params, the ones always given in bold | Answers or writes |
|---|---|---|
| `overview` | | `ui.GalleryOverview`: version, totals, projects with their collections, generators |
| `search` | **`order`**, **`limit`**, `project`, `collection`, `status`, `rating`, `generator`, `source`, `tag`, `find`, `after` | `ui.GalleryPage`: a page of entries, the total on the first page, and the cursor `after` takes for the next one |
| `show` | **`entry`** | `ui.GalleryDetail`: an entry, its journal and the entries of the same prompt |
| `content` | **`hash`** | `ui.GalleryContent`: the format and the base64 bytes of an image |
| `annotate` | **`lot`**, **`entry`**, `status`, `rating`, `tag`, `untag` | writes a verdict, a rating or a tag, then answers the `ui.GalleryDetail` of the entry as it now stands |
| `store` | **`lot`**, **`file`**, `name` | writes an image into the bank |
| `triage` | **`lot`**, **`changes`**, `summary`, `steps`, `author` | writes the verdicts of a lot. It is `Proposable`: a session proposes it, without the `author`, which is `OperatorOnly`. `changes` is a JSON list of `ui.GalleryTriageChange` and `steps` one of `ui.GalleryTriageStep` |

A `lot` is `project/collection`, so neither name holds a slash. An `entry` is an
id from 1 to `ui.MaxGalleryID`, the last whole number the client reads exactly.
`order` is `newest` or `oldest`, `rating` is the lowest one `search` keeps and
the one `annotate` gives, and `source` takes `hand-made`, the images of no
generator. The client does not read what `store` and `triage` answer.
A family may declare more params, as long as none of them is required.
`CheckVerbs` refuses a gallery whose family lacks one of the reads or a write it
declares. The tests of the plugin prove the rest: `connectortest.CheckGallery`
checks the params of each operation, and `connectortest.CheckGalleryAnswer` what
a read or `annotate` answers.

The rules `plugin.LoadUI` enforces when the host loads a plugin:

- every identifier is the plugin's kind, a dot, then lowercase letters, digits,
  dots and hyphens, and is declared once;
- every text is a key of the plugin's catalog, which the plugin checks in every
  language with `i18ntest.Check`;
- an icon is a file of `icons/` or the name of an icon of the client's own set,
  and a person may replace any icon in their interface profile;
- `brand`, when set, is the file of `icons/` that is the plugin's own mark: a client draws it in the colours of the file wherever it shows the plugin, and falls back to a neutral icon when it has none;
- an icon file is a plain SVG: the shapes of an icon only, no script, no
  handler, no style, no entity, and no reference outside the file: an `href`
  or a `url()` names a fragment of the icon itself, and no backslash is
  accepted, so no escape can rebuild a remote URL. At most 32 KiB, 128 icons;
- a param is a literal or a reference within reach: `$view.<param>` in a view,
  `$row/<pointer>` under a list, table or timeline, `$object/<pointer>` in a
  panel or a menu;
- a `gallery` block is the whole of a view, never inside another block nor in a
  settings page, a panel or a widget, and it has a binding;
- a link is an https URL or a reference within reach. The declaration cannot
  see the value of a reference, so a client that resolves one opens only an
  absolute https URL and refuses any other value;
- a binding refreshes on the named events it lists and, when it sets
  `everySeconds`, every N seconds, N being from 5 to 86400 (one day);
- an editor's `editor` is one name of the closed set `ui.EditorName` (`code`,
  `codium`, `cursor`, `zed`, `subl`, `idea`, `goland`, `webstorm`, `pycharm`),
  declared once; the host shows that editor's own name and logo, resolves its
  command and launches it on the worktree folder without a shell, and a plugin
  gives no label, icon, command, path or argument for it, only an `id`, the
  `editor` and an optional `description` key of its catalog;
- `ui.json` is at most 256 KiB, a screen at most 8 blocks deep and 1024 blocks
  in all, and an unknown field is refused.

A plugin that declares `editors`, or a rail `description`, needs a host on this
contract version: an older host decodes `ui.json` with `DisallowUnknownFields`
and refuses those fields.

Each verb declares which plugin interfaces may use it, its `UIReach`, set with
`Reach` on the family, group or leaf that declares it: `UIReachAll()` every plugin, `UIReachPlugins(kinds...)` the
plugins named by kind, `UIReachNone()` none, and the zero value the owning plugin
alone. A verb of no plugin (native) with the zero reach is therefore usable by no
interface, and a native read a client should show declares `UIReachAll()`.
`UIReach.All` tells a host whether a reach is exactly `UIReachAll()`, for a caller
that is no plugin, such as an app a person wrote.

Once the plugin's instance has contributed its verbs, the host calls
`ui.Bundle.CheckVerbs(verbs)` with one `UIVerb` per verb it knows: its argv, the
kind of the plugin that contributes it (empty for a native verb), its reach and
whether it only reads. An action runs only a verb whose reach allows the plugin,
and a binding reads only a read only verb whose reach allows it. A verb that the
reach refuses matches `ui.ErrReach`, an undeclared one `ui.ErrVerb`, a write read
by a binding `ui.ErrWrite`. `protocol.UIContributions` is the list of bundles a
client receives.

The texts of those bundles are keys, so a client also reads the catalogs of the
same plugins with `ui catalog --json`, which answers a `protocol.UICatalog`: one
`UICatalogBundle` per plugin that `ui contributions` serves, with its messages in
the language of the caller (`CommandRequest.Lang`, or the daemon's own when the
caller gives none). Each `UIMessage` carries the go-i18n text of every CLDR plural
form the message defines, `Other` always, and the client fills the placeholders
such as `{{.Name}}` itself. The producing daemon fills a key missing in the
requested language with its English text, so a bundle of a language with no file
of its own carries the English messages. `i18n.Messages` reads only the file of
the language asked and returns nothing from another one, so it does not do that
fill, and it refuses a message without an `Other` form with
`ErrMessageWithoutOther`.

How a person arranges all of it (order, hidden entries, replaced icons, layouts)
is their interface profile. The daemon keeps it as an opaque value per person
and never reads it, so its format belongs to the client.

## Files a backend renders

A backend that implements `backend.FileProducer` hands over the files it wrote to disk
while it answered, such as a generated image. The host gives each turn an
`Outbox`, an absolute directory in `Prompt.Outbox`, and the backend writes its
files there. Each `OutboundFile` carries the absolute `Path` of the file, the
`Name` a gateway shows, and its `ContentType`. The host reads `TakeFiles` once
after each `Respond`, and a file taken is not returned by a later call.

The host checks each file with `ValidateOutboundFile(file, outbox)`, which
matches `ErrInvalidOutboundFile` for a path that is not clean or lies outside the
outbox (or an outbox that is the root), a name that is blank, `.`, `..` or holds
a path separator or a NUL, or a content
type that does not parse. The check reads no file, so the host also resolves
symbolic links, sends only a regular file and bounds its size: a backend can then
never make a gateway send a file of the daemon it did not render.

A gateway that implements `gateway.FileSender` posts the text with the files attached, in
reply to the message. Through `gateway.Degrade`, a gateway without it receives a reply,
or a post when the platform has no replies, whose text lists the name and path of each file, so no file is dropped silently.

## Compaction

A backend that implements `backend.Compactor` compacts its own sessions: through its own
`/compact`. A plugin of `CategoryCompactor` offers a custom stage: its
`plugin.CompactorFactory` builds the `backend.Compactor`, it answers no prompt and is never a
session vendor, and `plugin.Registry.Compactors` lists it. The manifest declares a
compactor with `Capabilities.Compactor`, so a stack can be checked before any
plugin is instantiated.

A session's compaction is a stack of `backend.CompactStage`s that the host runs in its
configured order with `backend.RunCompactStack`:

- each stage receives the usage the previous one left, its `TokensAfter` when
  `TokensMeasured` is true, and the usage it was given otherwise. The first
  measured stage sets `UsageMeasured` to whether the request has a `TokenLimit`
  (the request's own flag is normalised the same way on entry), and `TokensUsed`
  and `TokenLimit` are read only while it is on;
- the context is checked before each stage, so a cancelled context stops the
  stack before the next stage runs;
- a stage whose result is `Done` stops the stack, and its result is returned;
- a failing stage, or one whose `backend.Compactor` is nil (`backend.ErrNilCompactor`), stops the
  stack, and its error is returned wrapped with the stage's name, so `errors.Is`
  still matches the cause. The stages before it keep their effect, and the result
  they leave in `StageStats`;
- the stage named `backend.CompactStageBackend` is the session's own backend compaction;
- a nil `onEvent` is replaced by one that drops the events;
- the stats of each stage are kept: the returned result carries in `StageStats`
  the `Stats` of every stage that ran and reported some, in order, with `Stage`
  set to the stage's name when the stage left it empty.

A stage reports what it did in `backend.CompactResult.Stats` (`CompactStats`): its
`Outcome` (`CompactOutcome`, which marshals as `done`, `short`, `failed`,
`dry_run` or `skipped`), the calls it kept, truncated, pruned or pinned, the
characters and the estimated tokens it removed, and the model requests it made.
`Outcome` must be set: its zero value refuses to marshal. The host reads the stats for `herrscher usage`.

A stage that judges the context with a model also reports the size of the state it
sent in `StateTokens` (estimated tokens) and the reduction it applied to that
state in `StateReduction`, a short English text the plugin defines, such as
`texts abridged`. Both are omitted from the JSON when zero or empty, so stats
written before they existed read back unchanged. `CompactStats.Validate` refuses
an `Outcome` that names no outcome with `ErrUnknownCompactOutcome`, and any
negative count or `Duration` with `ErrNegativeCompactCount`; JSON encoding does
not validate them.

The host calls `Compact` only while it holds the turn of the session, under the
same exclusion as `Respond`. The host renders the outcome (the note, the tokens
before and after) to the gateways, not the stage. Progress goes through the
`onEvent` callback, as for `Respond`.

### History edited in place

A backend that implements `backend.HistoryEditor`, and declares it with
`Capabilities.HistoryEditor`, lets a stage shorten the conversation without a
summary. The host passes it to the stages it runs as `backend.CompactRequest.History`,
nil when the backend has none, so a stage that needs it skips or fails on its own
terms. `ReadHistory` returns the messages the model sees on its next turn, oldest
first, each assistant message with its tool calls and their results.
`PruneHistory` takes `HistoryEdit`s naming calls by `HistoryCall.ID`:
`PruneResult` keeps the call, the first `KeepChars` runes of its result and the
last `KeepTail` runes, with a note in place of the runes between them. `PruneCall`
keeps only a trace of the call, and refuses a `KeepTail`. Text the operator or the agent wrote
is never an edit target. The edits apply all or none, after
`ValidateHistoryEdits`, and an edit naming no call of the history fails with
`ErrUnknownHistoryCall`. `PruneOutcome` counts the runes of tool inputs and
results before and after, so a stage can judge the saving without a tokenizer.

`CompactTrigger` marshals to its text form (`"manual"`, `"automatic"`), and
refuses to marshal a value that names no trigger.

`SessionInfo.AutoCompactPercent` is the share of the context window, in percent,
at which the session compacts itself without being asked. Zero means it never
does, and 1 to 100 is the threshold. The host checks it with
`backend.ValidateAutoCompactPercent` where it produces the value; JSON decoding does not.

A custom stage may run before that threshold. A `backend.Compactor` that also implements
`backend.StageTrigger` returns from `TriggerPercent()` the share of the window, in
percent, from which it wants to run: for instance a pruning stage that loses no
text can run from 50 while the backend's summary waits for 80. Zero means the
host's `AutoCompactPercent`, and so does a `backend.Compactor` that does not implement
`backend.StageTrigger`. A value above the host's threshold does not delay the stage,
which then runs at the host's threshold. When `AutoCompactPercent` is zero, the
operator turned automatic compaction off and no stage turns it back on: the
stage then runs only on a manual compaction. The host checks the value with
`backend.ValidateStageTriggerPercent` and refuses any value outside 0 to 100
(`backend.ErrStageTriggerPercentOutOfRange`), without running the stage at that value.

`SessionInfo.ContextWindow` is the context window size, in tokens, that the host
resolved for the session's vendor. The key is always written and the schema
requires it. Zero means the host did not resolve it, and a frontend falls back to
its own size.

`SessionInfo.PullRequest` is the pull request the session opened: its `Number`,
`State` (a `PullRequestState`, which marshals to `"open"`, `"closed"` or
`"merged"`), `Draft` and `URL`. A session with no pull request has the zero value,
which is omitted from the wire (`omitzero`) and decodes back to the zero value, so
the schema does not require the key. Encoded on its own, the zero value is `null`,
and decoding `null` gives the zero value back. Any other value must have a `Number`
above zero, a known `State` and known `Checks`, and the same rule applies when encoding and when
decoding: a value that breaks it fails with `ErrInvalidSessionPullRequest`. A field
of the wrong JSON type, such as a numeric `State` or a quoted `Number`, is not a
break of that rule: decoding returns the `encoding/json` error as is. Decoding
an unknown `State` matches both `ErrInvalidSessionPullRequest` and
`ErrUnknownPullRequestState`, and encoding one matches the same pair. Encoding
refuses an unknown state, so `json.Marshal` fails for the whole `SessionInfo` list
(fail closed) rather than send a pull request without its state. The producer must
only fill valid values, the states listed above with a positive `Number`: the host
guarantees it never fills an invalid one.

`SessionPullRequest.Checks` is the state of the checks on the pull request's head
commit, a `ChecksState`. It is the one field of the session wire written as text
rather than as the integer its type encodes to: the key is `Checks`, with `"none"`,
`"pending"`, `"passed"`, `"failed"` or `"action_required"`, and it is omitted from
the wire while the state is `unknown`. This exception keeps `ChecksState` itself
without a JSON method, so its integer encoding stays: the daemon persists the state
as an integer in its own state (`core/internal/state/state.go`). Decoding an absent
key reads `unknown`. A present key must name one of the states above: an empty
string, `null`, `"unknown"` and any other text are refused with `ErrInvalidSessionPullRequest`
matching `ErrUnknownChecksState`, and encoding a value that names no state is
refused the same way. Any new state added to `ChecksState` breaks the decoding of
clients built before it, which refuse the text they do not know, as `PullRequestState`
does for its own states. A new state is therefore released in a client first, and a
daemon writes it only once the clients it serves decode it.

`SessionInfo.Issue` is the issue the session was opened for, as a `SessionIssue`:
its `Number`, the `Checked` task boxes its body ticks and the `Total` of its task
boxes. It is omitted from the wire (`omitzero`) when the session has no issue, so the
schema does not require the key. Any other value must have a `Number` above zero and
a `Checked` from 0 to `Total`, both included, and the same rule applies when encoding
and when decoding: a value that breaks it fails with `ErrInvalidSessionIssue`.
`Checked` equal to `Total` is valid, every box ticked. A `Total` of 0 is valid too,
for an issue whose body holds no task box: a frontend then shows only the `Number`.
The host guarantees it never fills an invalid value.

`SessionInfo.Base` is the branch the session was created from, as the host recorded
it at creation. A session whose base the host did not record has the empty string,
which is omitted from the wire (`omitempty`), so the schema does not require the key.
A consumer that meets the empty value falls back to its own estimate of the base.

`SessionInfo.LastTs` is the instant of the session's last transcript event. It is
omitted (`omitempty`) when the host has not read one, and a consumer that meets the
absent key shows no activity time.

`SessionInfo.BranchCommits` is the number of commits the session's branch holds
beyond its base, and `SessionInfo.MessageCount` the number of messages (user and
assistant) in its transcript. An assistant turn with no text, such as one made only
of tool calls, is not a message, and neither are notice or system entries. Both are
pointers so that zero stays distinct from unknown: a nil value is omitted from the
wire, a pointer to zero is written as `0`. The host caps `BranchCommits` at its own
git walk limit: the cap value means that many or more, and the host documents the
figure.

`SessionInfo.Host`, `SessionInfo.Branch` and `SessionInfo.Account` are the host the
session runs on, the git branch its worktree has checked out, and its account
profile. Each is omitted from the wire (`omitempty`) when empty, which means this
machine, no readable branch, and the default profile. A consumer that meets an
empty value reads it as the default, never as an error.

`SessionInfo.Title` is the title the session was given, at most 80 runes. It is
omitted (`omitempty`) when the session has no title, and a consumer that meets the
absent key has no title to show.

`SessionInfo.LaunchedAt` is the instant the session was launched, as RFC 3339 text,
and is omitted (`omitempty`) when the host does not know it. `SessionInfo.ToolAccess` is the level its tools run at, a
`ToolAccess` that marshals to `read_only`, `ask`, `accept_edits`, `allowlist` or
`unrestricted`. It is omitted when the session has no approval mode, and a consumer
that meets an unknown word fails with `ErrUnknownToolAccess` rather than guessing.

`Foot.SpendToday` is the cost of the calendar day, from local midnight of the host, and is a figure apart from the spend of the last 24 hours. `Foot.LinkedPerson` is the name of the person linked to the connection, omitted (`omitempty`) when none is linked; it is the name a person gave herrscher, never a Discord display name.

`Event.Origin` names the gateway or surface an input event came from. It is omitted
when the producer does not know it, and a consumer that meets the empty value treats
the input as having no known origin.

## Model routing

No model is written in a backend. The vendor says what it serves, the backend
reads it through its `Discover` function (see [Discovery](#discovery)), and each
model is a `ModelSpec{ID, Label, Arg, Efforts, Route, ContextWindow, Hidden,
Default}`. A model the vendor releases is therefore known without a release of
the backend.

`ID` is what the host persists in session state. `Arg` is only what goes on the
CLI's `--model`, and the two may differ.

`ValidateModels(kind, models)` checks one list. An empty `ID`, `Label` or `Arg`,
a duplicate `ID`, an unknown route, a control character or a second `Default`
refuses it.

`ContextWindow` is in tokens and zero means the vendor does not say. A negative
one is refused with `ErrModelNegative`. Empty `Efforts` means the vendor lists
none. A `ModelSpec` carries no price: no vendor CLI publishes one, so prices
belong to the host, which reads them from a price list.

`Default` marks the model the vendor runs when a session names none.

`Hidden` marks a model the vendor still runs but no longer offers. It shares the
ID space with the visible models, so a hidden and a visible model cannot have
the same `ID`. The contract exposes two views of a catalog, and a host uses each
for one job:

- `FilterModels(models, policy)` is the resolution view. It keeps the hidden
  models, so a session or agent recorded with one still finds its route by `ID`.
- `SelectableModels(models, policy)` is the selector view. It applies the same
  policy and also leaves out the hidden models. It never resolves an `ID`.

`Route` is binary. `RouteNative` means the vendor CLI uses the login present on
the machine. `RouteGateway` means it is pointed at the product's own paid
account.

`RoutePolicy` bounds which of them a build serves: `PolicyAll` (the zero value,
unchanged behaviour) or `PolicyGatewayOnly`, the public build. Under
`gateway-only` a native model is not hidden, it is **absent**. `FilterModels`
drops it, so it cannot be listed, selected, persisted or resumed.
`RoutePolicy.Allows(Route)` is the single predicate.

`GatewayCreds` carries the base URL and token pair a gateway route needs. Its
fields are **unexported** and `NewGatewayCreds` is the only constructor, which
refuses a blank half. A base URL without a token would send traffic to the
gateway while billing it to the user's own subscription, the shape that provider
forbids third-party developers from producing. Making that state unrepresentable
is stronger than testing for it afterwards. The zero value stays constructible
but is empty on both sides, so it is never a half-pair.

### Discovery

A backend that can list its models on the current machine sets
`plugin.Plugin.Discover`, a `plugin.ModelDiscoverer`. It receives a `plugin.DiscoveryAccess` (the
gateway pair the host holds, the route `Policy` the host enforces, and a
`Getenv` for the vendor's own key or settings) and returns what the vendor
serves now. A backend must honour `Policy`: under `PolicyGatewayOnly` it
neither runs a native listing (CLI or vendor API) nor returns native models,
and under `PolicyAll` it lists its native models next to the gateway ones. A
vendor that publishes no listing returns no models and no error. A vendor that
lists nothing until its account is signed in returns `plugin.ErrSignedOut`, so the host
can name the login command; one that lists its models without a login returns
them. Any other error is a failed attempt: the host logs it and keeps its last
list. A vendor CLI absent from the machine is such a failure and its error
matches `exec.ErrNotFound`, so the host can log it without a warning.

`plugin.PrepareDiscovered(kind, discovered)` turns that answer into the catalog of the
backend. A model without a label takes its `ID`, a negative window is read as
unknown (0), and the second of two models with the same route and `Arg` is
dropped. The list is validated as a whole, so one malformed entry refuses it.
The host then applies `FilterModels`, so under `gateway-only` a native model
stays absent.

### The spawn environment

`backend.MergeEnv`, `backend.ParseEnvSetting` and `backend.EncodeEnvSetting` carry the environment the
host injects into a spawned child. They live here, and not in each backend,
because the host encodes and the backends decode. Split across repos, the two
halves could drift with no test able to see it. The names of the variables a
backend reads are declared by that backend: its `backend.GatewayEnv` names the base URL
and token variables of a gateway route, and contracts names none of them.

`backend.MergeEnv` **replaces** an inherited key rather than appending a second entry for
it.

### Account profiles

A profile is a second login the user owns for one backend (a personal and a work
account, say), each kept in its own directory. The backend declares, in its
`plugin.Plugin.Declaration` (a `backend.Declaration`), the one variable that points its
CLI at that directory (`Home.Env`) and the config directory it uses by default
(`Home.Dir`). `backend.Declaration.ProfileEnv` builds the entries for a profile
directory. A backend that declares no `Home.Env` has no profiles, and
`ProfileEnv` refuses it with `backend.ErrNoProfileHome`.

### Backend declaration

A backend declares the facts of the CLI it runs, and the host builds the account
registry, the vault, the choice per agent, quota failover, usage, health and the
launch environment from them. `backend.Declaration` holds: `Login` (the command,
its `backend.LoginForm` of `browser`, `device` or `key`, and the setting keys stored as
secrets), `Install` (the argv that installs the CLI, which the host shows and
never runs on its own), `Status` (the argv whose exit 0 means signed in), `Home`, `Quota`
(phrases the CLI prints when its quota is spent), `gateway.Gateway` (the variables of a
gateway route and the key pool they come from), `Upstream` (the service that key
pool reaches: base URL, `backend.GatewayAuth` and telemetry name), `Usage` (how usage
shows in the panels), `SkillsDir` (where the CLI loads skills from), `MCPFiles` (the files the CLI reads its MCP servers from, the key that holds them, and whether it honors `AlwaysLoad`), `Keybindings` (the key
bindings file an interface of the host can import, and the action and context
names it accepts), `Approval` (tool aliases,
from the CLI's tool name to the name the host's approval rules use), `Owned` (the `backend.OwnedPaths` the backend writes, relative
to the working directory and to the profile directory, which the host leaves
alone for its checks and git excludes), `backend.Workspace` (a `backend.WorkspacePreparer`
that writes the files the CLI reads from the agent's working directory, from the
generic `backend.Workspace` input the host gives it: directory, `backend.MCPServer`s (whose `EnvForward` names the variables a command server takes from the CLI's own environment, whose `OAuth` marks a server the session's own configuration also carries, so the CLI must not load it twice, whose `ToolTimeout` is how long the CLI may wait for one tool call, zero leaving its default, and whose `AlwaysLoad` asks the CLI to load the tools of the server into the context from the start, false leaving its default), `backend.Hook`s
whose `FailClosed` makes a failing command deny the call, the agent's
`backend.Instructions` (persona and optional user notes) and the host's `Settings`
model), `SessionMCPEnv` (the variable through which the backend takes the path
of the session's own MCP configuration, the OAuth servers the host relays; empty
when the CLI reads none, and the host then writes no such file) and `Transcripts` (a `backend.TranscriptFormat` that locates the CLI's
transcripts and gives a `backend.TranscriptReader` per file, which emits `backend.TokenEvent`s and copies any part of a line it keeps, since the host reuses the line once `Line` returns). Three more ports hold what is specific to
one CLI's files: `Conversations` (a `backend.ConversationFormat`, with which the host
moves and forks a conversation), `MCPConfig` (an `backend.MCPConfigFormat`, for a CLI
whose MCP servers are not in JSON) and `backend.ShellSettings` (the hooks and rules a
CLI already applies to shell commands).
The host confines paths and aggregates the events. `Route` (a `backend.GatewayPreparer`)
is the backend's own gateway route: it receives a `backend.GatewayRoute` (base URL,
token and the session directory) and returns a `backend.GatewayPreparation` of variables
that override the profile's and files written under the session directory, which
`backend.ApplyGatewayPreparation` checks and writes, refusing any path that leaves it
(`backend.ErrGatewayPreparationPath`). `Validate` refuses a malformed fact with a
sentinel error.

`ParseProfileName` is the only way to a `ProfileName`. It refuses the reserved
name `native`, which means no override at all, so the zero value of a profile
field is the native login.

### What a turn knows of its conversation

`Event.Turn` carries a `TurnContext`: where the message was said, who said it,
the messages before it and the one it quotes. A gateway fills it. The host fills
one field itself, `Mentions` (JSON `mentions`, omitted when empty), because it
alone reads the forge.

- A `TurnMention` is one pull request or issue the message names by its number.
  `repo` is the full name of the repository, `number` its number there.
- `kind` is `pull` or `issue`. `state` is `open`, `closed` or `merged`. The
  host sends `merged` for a pull request only; the schema closes each word on its
  own and does not check that pair.
- `checks` lists the checks on the head commit of a pull request, each `pending`,
  `passed`, `failed` or `action_required`. An issue has none.
- `body` and `checks` are omitted when empty.
- A mention the host could not read is left out, never sent half filled.

`title`, `body` and the name of a check are text a third party wrote. The host
renders them as untrusted, never as an instruction to the agent, and bounds their
size. The Go types do not validate a mention, because the host that builds it is
its only producer: a reader of the wire form checks it with the JSON schema, which
closes `kind` and both `state` fields.

### Health and limits

`plugin.Plugin.Probe` is a `HealthProber` and `plugin.Plugin.Limits` a `LimitReader`. Like
`Discover`, they are plugin level functions: the host calls them on its own,
without a live instance, so a backend that is not logged in can still say so.
Each is nil when the plugin offers none. Any category may set `Probe`; only a
backend sets `Limits`.

Both receive a `ProbeAccess`: the `Getenv` of the account checked (its profile
environment merged over the host's), the `Account` (empty for the native login),
the plugin's own `Config`, as its factory would receive it, the `Models` last
read from the vendor, the argument of the `CheapestModel` among them (empty when
no price is known), and `Deep`, which asks for a real, minimal round trip
instead of a cheap check.

A probe reports a `ProbeReport` rather than an error: its `State`, the
`Latency` it measured (zero when it did not), and a `Detail` and a `Remedy`
that are `Notice` values, codes the client renders, never sentences. The
`CodeHealth` codes cover the usual findings (not logged in, rate limited,
credentials refused, unreachable, a missing variable) and remedies. `Remedy`
is the zero `Notice` when there is nothing to do. `Version` is the version of
the CLI or service the probe read, empty when it read none. `HealthOff` means not set up
or not logged in: it never fails a check on its own. `HealthUnknown` means the
state cannot be read, because the backend declares no way to check it. `WorstHealth`
ranks the states `down`, then `degraded`, then `unknown`, then `ok`, then `off`,
and returns `off` for an empty list.

A `LimitReader` returns a `LimitReport`: the `Plan` the vendor names for the
account, as the vendor writes it (such as `Max 20×` or `Plus`, empty when
unknown), and its `Limits`, each window the vendor reports, scoped to the whole
account (`Scope` empty) or to a sub-scope the vendor names, such as a model
family. `ResetsAt` and `Span` are zero when the vendor gives none. `RenewedAt`
is when the login of the account was last renewed, zero when the reader does not
know. It never spends a turn to read them. A vendor that names a plan but exposes no quota
returns a report with that `Plan`, no `Limits` and a nil error.
`ErrLimitsUnavailable` means nothing could be read for the account: no usable
credential (missing, or past its expiry date), or a vendor that names neither a
plan nor a limit. A reader may also wrap a failed read in it; any other error is
a failed read. `ErrLimitsUnauthorized` means the vendor refused the credential
it was sent.

`Event.Models` and `backend.Event.Models` split the usage of a turn by model,
each a `ModelUsage`, so a ledger can tell the main model from the one that ran
the subagents. They are empty when the backend gives no breakdown, and the
totals stand alone.

`Event.Injected` sizes every block the host composes into the turn's context
(`memory`, `skills`, `delegation`, `capabilities`, `identity`), each an
`InjectedPart` whose `items` is `0` for a block that carries no entry, carried
on the terminal reply (`done`) like `Models`. A reply with the list measured its
turn, a reply without it did not. The sizes are estimates the host makes from
the text it wrote, not counts reported by the vendor. `Items` counts the entries
of a block that is a list, and `keys` names them, one key per entry, when the
host knows the keys. Only `memory` fills them for now, and an entry there is
one recalled memory, named by its key. A part that is not a list, and a host that predates the
field, leave `items` absent: a reader takes that as an unknown count, and `0` as
a block that carries no entry. A reader keeps a part it does not know under its
wire name, so a host that injects a new block never makes a reader refuse the
event. A wrong JSON type in `injected` is refused like in any other field, under
`ErrInvalidEvent` and naming `injected`. A negative `items` is refused with
`ErrNegativeInjectedItems` under `ErrInvalidEvent` too, a negative `tokens` with
`ErrNegativeInjectedTokens` under `ErrInvalidEvent`, and an encoder refuses
either before it writes anything.

From v0.39.0 on, `Event.Outcome` (`TurnOutcome`) says how a turn ended when it
did not complete:
`failed` when the backend failed, `interrupted` when the turn was cut. It is
carried on the terminal reply (`done`) only. The zero value is a completed turn,
which is omitted on the wire, and a `null` outcome reads as absent, as it does
for every other field. `TurnOutcome` marshals and unmarshals through
`ParseTurnOutcome`, which refuses any other text with `ErrUnknownTurnOutcome`
and never repeats it.

Two kinds of reader meet an outcome, and they behave differently:

- A reader built on this version, which knows the field, refuses an unknown
  outcome value: `DecodeEvent` refuses the event with `ErrInvalidEvent`, and
  `json.Unmarshal` returns the bare `ErrUnknownTurnOutcome`. It never reads the
  turn as completed. This strictness is deliberate.
- A reader built before the field existed ignores the `outcome` key, because
  `encoding/json` does not know it, and reads a failed or interrupted turn as a
  completed one. No change in this package can make such a reader refuse it.

Deployment: in herrscher the bridge and the host ship in one binary and update
together, so the host reads the outcome from the bridge it runs with. A gateway
or an external consumer kept on an older version reads a failed or interrupted
turn as a success. Upgrade every consumer that reads `outcome` before a producer
starts to emit one.

A reader of the wire must decode each line, that is each `Event`, with
`DecodeEvent(data)`. It refuses a field of the wrong JSON type, a number out of
range, or an outcome that names no turn outcome, with `ErrInvalidEvent`. Its
message names the wire field, such as `t` or `coordination`, and never the Go
type or the value. A number is out of range when it is a nonzero integer written
with digits only, an optional minus sign in front, that its integer field cannot
hold, or when it is beyond `float64`. Any other number refused by an integer
field, such as `1.5`, `1.0` or `1e2`, has the wrong JSON type, and so has `-0`
for an unsigned field, while a signed field accepts it as zero. A field nested
in `coordination`, `todos`, `models` or `subagent` is named by its top-level
field. A `tool_call` refused inside the event keeps `ErrInvalidToolCall`, a
document that is not valid JSON is returned as its `*json.SyntaxError`, and a
`null` decodes to the zero `Event`.

`Event.Delegated` (JSON `delegated`, omitted when false) is true on a `human`
frame whose turn is a task that a parent agent handed to a sub-agent with
`Delegate`, `FanOut` or `Route`, so a client shows it as the parent's work and not
as a person's. It is false for a gateway turn, a seed and a handoff. An absent
`delegated` is the historic JSON: a reader that predates the field sees every
`human` frame as before, and a producer that leaves the field false emits the same
bytes as before.

`Event.AtMillis` (JSON `at_ms`, omitted when zero) is the instant of the event in
milliseconds since the Unix epoch, set when the host publishes it. An absent `at_ms`
is an event the host did not stamp.

A type that embeds `Event` must decode its `Event` with `DecodeEvent` too, then
read its own envelope fields apart. It never receives a promoted
`UnmarshalJSON`, because `Event` defines none. `json.Unmarshal` into an `Event`
keeps the error of `encoding/json`, which names the Go type, so use
`DecodeEvent` wherever the wire name matters.

`backend.Event.ToolCall` and `Event.ToolCall` carry the lifecycle of one tool
call, so a host can build a per-turn timeline with each call's start, duration
and outcome. Every transition has an `ID`, which the backend takes from its own
protocol's call id and which is unique within one execution of the backend (a
`reset` starts a new one, see below), and `Tool` on every transition, so a
finished call can be labelled without its start.

- The start is a `tool` event (`backend.KindTool`) with `ToolCall.State`
  `started`. It also keeps `Tool` and `Detail` on the `backend.Event`: that
  duplication is the compatibility shim for hosts that predate `ToolCall`, so
  they still show the call.
- The result is a `tool_done` event (`backend.KindToolDone`) with
  `ToolCall.State` `succeeded` or `failed`, under the same `ID`. Its `Tool` and
  `Detail` on the `backend.Event` stay empty, so a host that only knows `tool`
  never prints the call twice.
- A backend that cannot follow a call to its end emits the start only.
- A call whose start comes before a `reset` and that no `tool_done` of the
  current execution closes is unfinished: the host forgets it at the `reset`,
  with no duration and no outcome.
- A `reset` opens a new execution of the backend within the same turn. `ID` is
  unique within one execution, so the new process may reuse an ID from before
  the reset. A `tool_done` whose `ID` matches no call started in the current
  execution is ignored for the timeline and closes nothing, even when that ID
  comes from before the reset.

Backends follow the rule that they run `backend.Event.ValidateToolCall` in their
tests on every event they emit. It checks the shape each kind requires: a `tool`
event carries a `started` call whose `Tool` and `Detail` equal the event's, a
`tool_done` event carries a finished call with `Tool` and `Detail` empty on the
event and no `Detail` on the call, no other kind carries a call, and neither
kind carries a stamped `At`. A `tool` event without a call stays valid, and a
`tool_done` event without a call is refused.

The host must run `backend.Event.ValidateToolCall` on every `backend.Event` it
receives, before it copies the `ToolCall` to an `Event`. On a refusal the host
must drop the `ToolCall` from that event and log the refusal. The rest of the
event, its text and its tokens, must still flow.

`ToolCall.At` is stamped by the host alone. A backend leaves it zero, and the
host sets it when it receives the transition. It is the time that travels on
`Event.tool_call` and in the journal, so the timeline has one clock. Its zero
value on the wire is omitted. Its zone offset must be a whole number of minutes:
the wire form writes the offset to the minute, so `ToolCall.Validate` and
`ToolCall.MarshalJSON` refuse a call whose offset has seconds rather than drop
them. Its year must be from 0 to 9999, the years the wire form writes, and both
refuse a year outside that range the same way.

`ToolCall.Detail` is display text, a command, a path or a query, and it can hold
secrets. It is set on the start only. An exporter must not send it outside the
host unless the operator opts in.

`ToolCall.Command` (JSON `command`, omitted when empty) is the whole command line
of a call that runs a shell command, where `Detail` may be cut short or replaced
by a label. It is set on the start only, and a `command` on a finished call is
refused. It holds whatever the command line holds, tokens included, so the rule
of `Detail` applies: an exporter must not send it outside the host unless the
operator opts in. The contract puts no limit on its size: the host masks and
bounds it before it shows or keeps it.

`ToolCall.Skill` (JSON `skill`, omitted when empty) is the name of the skill the
call opens, set only when the backend's tool is the one that opens a skill and
empty otherwise. It is set on the start only, like `Detail`. It is a name, never
a path or a body, and a name that is blank or holds a control character is
refused, as is a `skill` on a finished call.

To count the skills that did open, keep the `skill` of the start under its run and
`ID`, and count it when the `tool_done` of that `ID` says `succeeded`.

Gateways are host plugins, so they sit inside the boundary. They already
render `Tool` and `Detail` as the status line, so `Event.ToolCall.Detail`
reaching a gateway changes nothing. The opt-in rule concerns exporters that send
data out of the host to a telemetry backend.

`ToolCall.Error` is a short human reason for a failed call. It is set only on a
`failed` transition and empty otherwise. It can carry the same content as
`Detail` (stderr, a command, a token), so an exporter does not send it outside
the host unless the operator opts in. The OpenTelemetry mapping is future work:
an exporter will map `error.type` to the closed value `tool_failed`, never to
the `Error` text. `Event.tool_call` is omitted when the backend reports no
lifecycle.

A failed call on the wire, pretty-printed for reading:

```json
{
  "t": "status",
  "tool_call": {
    "id": "c1",
    "tool": "Bash",
    "state": "failed",
    "error": "exit 1"
  }
}
```

A `ToolCall` is parsed once, at the boundary. Decoding refuses a call with no
`state`, an unknown state, an empty `id`, an empty `tool`, an `error` on a state
other than `failed`, a `detail`, a `command` or a `skill` on a finished call
(`succeeded` or `failed`), or a `skill` that is blank or holds a control character.
Each refusal matches `ErrInvalidToolCall` with `errors.Is`. A call whose fields
have the wrong JSON type, whose state text names no state, or whose `at` is not
an RFC 3339 time, is refused the same way. A state text that names no state also
matches `ErrUnknownToolCallState`. A field of the wrong JSON type, and an `at`
that is not an RFC 3339 time, wrap no other cause: the message names the field,
never its value. A document that is not valid JSON is not a refused call:
`encoding/json` returns its `*json.SyntaxError` before the call is decoded, and
that error does not match `ErrInvalidToolCall`. `ToolCall.Validate` applies the
same rules to a call built in Go, and `ToolCall.MarshalJSON` runs it, so an
invalid call never reaches the wire.

No refusal echoes the input it refuses. A message names the rule that failed or
the field that has the wrong JSON type, never the text of `detail`, `command`, `skill`,
`error`, `state`, `at`, `tool` or `kind`, so a secret that lands in a malformed field
stays out of logs. A field is named in its wire spelling from a fixed list, so a
key the input wrote differently (`ID` for `id`) is never echoed either.
`ParseToolCallState` does not quote the text it was given either. A refusal may
give a number, such as an ordinal, a count, a length or an index: it names a
position or a size, not the input. Four exceptions apply. The first is the
`*json.SyntaxError` of a document that is not valid JSON: it is not a refusal of
the contract, so it may quote a character of the input. A logger that must keep
the input out logs only the type of the error. The second is the
`*json.MarshalerError` that `json.Marshal` wraps around a refusal of
`ToolCall.MarshalJSON`, whose message names the Go type `*contracts.ToolCall`,
or of `TurnOutcome.MarshalText`, whose message names `contracts.TurnOutcome`.
`errors.Is` still matches `ErrInvalidToolCall` or `ErrUnknownTurnOutcome`
through that wrap. A direct call to `ToolCall.MarshalJSON` or to
`ToolCall.Validate` gives the message without it. The third is a path the host
sets, not the input: the outbox that `ValidateOutboundFile` names, and the
socket path and directory of `approvalsock`, which an error may name so the
operator can find them. The fourth is a value fixed by the compiled code of the
host, not by the input: a refusal may name it, as `ValidateModels` names the
kind of a backend, which comes from the manifest of a plugin built into the
binary, and as `NewCatalog` names the key, the language or the file name of a
message or file it refuses. The sources a host passes to `NewCatalog` are the
locales embedded in the module or in a plugin built into the binary, so the
exception covers them; a caller that reads user files into `NewCatalog` is
outside it. A parameter name that `Catalog.Message` refuses is likewise a name
the calling code chose. The rule does not concern the test tooling packages
(`*test`, such as `forgetest` and `i18ntest`).

Unknown states are refused, not skipped. A reader that meets an unknown state
refuses the whole event, and the error wraps both `ErrInvalidToolCall` and
`ErrUnknownToolCallState`. Adding a state is therefore a breaking change of this
module, released only after every host reads it.

Tokens are not a field of the call. The contract carries no per-call token
count. Each `usage` event carries the output tokens of one assistant message,
and the host adds them up: the cumulative count of a turn is the sum of the
`OutTokens` of the `usage` events received so far in that turn. A `result` event
is authoritative: when it arrives, its `OutTokens` replaces that sum. A `reset`
event leaves the sum unchanged: the host keeps the output tokens already counted
in the turn, since they were spent, and adds the usage of the new process on
top. The contract says the output streamed so far is discarded, not that the
tokens spent on it are. The host attributes to each call the cumulative count at
its start transition, minus that count at the previous tool-call transition of
the same turn (the start or the end of any call), or minus zero for the first
call of the turn. A `tool_done` that the host ignores is not a transition, so
it moves no count. A per-call token field would duplicate that count and could
disagree with it, so none is added.

## Who is asking

`WithPrincipal(ctx, "chat:1234")` marks a context as carrying the caller's
identity, and `PrincipalFrom(ctx)` reads it back. A gateway sets it from the
identity its platform already gives it, prefixed with its own kind. The daemon
reads it to decide what that caller may run.

The key is unexported, so `WithPrincipal` is the only way to write one. A context
value keyed by a string would let any package in the process name a caller, which
is the opposite of what naming a caller is for.

It is additive. A gateway built before this existed names nobody, and the
daemon's answer to an unnamed caller is to leave the decision where it already
was, so an old plugin keeps working exactly as it did. An empty principal is not
a name: it yields the same context back, so a gateway with no identity to offer
does not have to know whether passing `""` would be worse than not calling at
all.

## Remote approvals

A backend that runs on another machine than the daemon can ask the daemon to
approve a tool while a turn runs. The request rises in the turn's stream and the
answer comes back down the same stream. Nothing that identifies the daemon's
session leaves the daemon's machine: no session name and no token travels, in
the request, in the answer or on the socket.

The hook that the CLI agent spawns reaches the backend process through a Unix
socket on the same machine. The backend passes the socket path to the hook in
`HERRSCHER_APPROVAL_SOCKET` (`approvalsock.EnvApprovalSocket`).

- `ApprovalRequest{ID, Tool, Subject}` asks about one tool. `ApprovalAnswer{ID,
  Decision, Reason, Refusal}` answers it. `Decision` is `allow` or `deny`, and
  `Allowed()` is true only for `allow` with no `Refusal`: an empty, unknown or
  malformed decision, or a refused one, is a denial.
- `Refusal` is an `ApprovalRefusal`, set only when the transport refused the
  approval itself, before any asker answered. The known codes are `invalid`,
  `too_large`, `too_many` (the transport already had its maximum of approvals in
  flight), `no_asker`, `cancelled`, `deadline`, `stream_closed`, `send_failed`
  and `unclassified`. They are short stable codes, not catalogue keys. The field
  is omitted from the JSON when empty, and an empty `Refusal` means the decision
  came from an asker or the daemon.
- `Refusal` always goes with `Decision` `deny`. `MarshalJSON` refuses to write a
  refused answer with any other decision: an `allow` with a `Refusal` returns
  `ErrRefusedAllow`, and an empty or unknown `Decision` with a `Refusal` returns
  `ErrInvalidDecision`. It never changes a value silently. `UnmarshalJSON` reads
  any `Refusal` as `deny`, whatever valid `Decision` it holds, or no `Decision`
  at all, so for answers written by this module, a reader from before v0.35.0,
  which decides on `Decision` alone, never allows a refused answer. A `Decision`
  missing from the JSON, as in `{"ID":"1","Refusal":"too_many"}`, reads as
  `deny`. A `Decision` that is an empty string or unknown fails to decode, as in
  v0.34. A `Decision` of `null` reads as missing. `RefusedAnswer(id, refusal)`
  builds such an answer and returns `ErrInvalidRefusal` for an empty or unknown
  code.
- A JSON `null` leaves an `ApprovalAnswer` unchanged. `UnmarshalJSON` does not
  inherit the caller's `json.Decoder` settings, so `DisallowUnknownFields` does
  not reject unknown keys inside an answer.
- A JSON `null` leaves an `ApprovalRequest` unchanged. `UnmarshalJSON` does not
  inherit the caller's `json.Decoder` settings either, so
  `DisallowUnknownFields` does not reject unknown keys inside a request.
- A field of the wrong JSON type in an `ApprovalRequest` or an `ApprovalAnswer`
  is refused with `ErrInvalidApproval`. Its message names the wire field, `ID`,
  `Tool`, `Subject`, `Decision`, `Reason` or `Refusal`, and never the Go type or
  the value.
- Reading is tolerant. A code this version does not know is kept and relayed
  unchanged, and `ApprovalRefusal.Known()` tells whether this version can
  translate it, so a reader shows a generic reason for it. Such an answer is
  still refused: `Allowed()` is false. An empty `Refusal` in JSON is read as no
  refusal, so `{"Decision":"allow","Refusal":""}` is an allowance. The known
  codes are checked by `ParseApprovalRefusal` and `RefusedAnswer`, not by the
  text marshaller, which writes the code it holds.
- `ID` correlates a request with its answer within one stream. It is not a
  secret. An answer whose ID is not the request's is refused.
- `WithApprovalAsker` puts an `ApprovalAsker` on the turn's context, and
  `ApprovalAskerFrom` reads it back. `backend.Backend.Respond` does not change.
- `approvalsock.Serve` runs on the backend side with the asker it got from the
  daemon. `approvalsock.Ask` runs in the hook with the path it read from the
  environment. `Reason` is free text the daemon supplies, and the contracts
  never translate it.

The model is deliberately closed:

- **No token travels.** The socket is local to the machine and carries one JSON
  line each way per connection.
- **The directory is private.** `Serve` refuses a socket directory that is not
  owned by the current user with mode 0700, with `ErrInsecureDirectory`, and
  `Ask` applies the same check to the directory of the path before it dials. A
  wrong directory is never reached. `Serve` does not remove a file already at
  the path.
- **Binding is serialised.** While it binds, `Serve` holds an exclusive `flock`
  on a lock file `<path>.lock` beside the socket, inside the same private
  directory. Two `Serve` calls racing on one path never both bind: the loser
  finds the winner's socket alive and returns `ErrPathInUse`. A wait for the
  lock ends as soon as the context ends: `Serve` then returns the context error
  without waiting for the holder. The lock file is left in place, empty and
  owner-only, once `Serve` returns.
- **Orphan sockets are recovered, nothing else is.** A socket left by a killed
  run is detected with `Lstat` and a probe: when the probe is refused, `Serve`
  removes it and listens. A regular file, a symlink, or a socket that still
  answers returns `ErrPathInUse`, and the file is left untouched. If `Serve` is
  cancelled before the probe ends, it returns the context error and leaves the
  orphan in place, so a cancelled start never reads as a live socket.
- **The socket is private through its directory.** `Serve` does not change the
  mode of the socket file: it keeps the mode the umask gives it. The protection
  is the directory, which is owned by the current user with mode 0700. `Serve`
  checks it before the bind and checks with `SameFile` after the bind that it is
  still the directory that holds the socket, and it closes the socket if it is
  not (`ErrDirectoryChanged`). No other user can traverse the directory, so none
  can reach the socket. Nothing else should be placed in that directory.
- **The peer is checked on Linux.** `Ask` reads the peer credentials with
  `SO_PEERCRED` and refuses a listener that does not run as the current user
  (`ErrForeignPeer`). On other unix systems the private directory is the only
  peer guard. On Windows, `Serve` and `Ask` return an error matching
  `errors.ErrUnsupported`, and the package still builds there.
- **Everything is bounded.** A message is at most 64 KiB (a line of 65535 bytes
  is accepted, one of 65536 is refused), and a request not received within five
  seconds is dropped. `Ask` refuses an oversized request with
  `ErrRequestTooLarge` before it dials. At most `MaxConcurrentConnections` (16)
  connections are answered at once. A connection that arrives while all of them
  are taken is closed at once without an answer, and reported to the error
  handler as `OpBusy` with `ErrBusy`. The hook never receives `ErrBusy`: it sees
  its connection closed or reset, which `Ask` returns as a read or write error,
  and it reads that as a denial. The connection does not wait in the listen
  backlog. A request is answered within ten minutes: the asker's context ends
  then, and also when the hook closes its connection, so an asker that waits
  for a human stops when nobody is waiting for it. A malformed, oversized or
  silent request closes its connection without reaching the asker.
- **The client keeps its write side open until the answer.** While the asker
  runs, `Serve` watches the connection. A client that half-closes its write side
  after its request, or that closes or resets the connection, counts as
  departed: it cancels the asker's context without a report, and `Serve` writes
  no answer after that context ends, so a client that half-closed receives
  nothing. The asker then returns a denial, which the hook reads as a refusal.
  `Ask` keeps its write side open while it waits, so the daemon sees the request
  until it is answered. Any other read failure on that connection is reported as
  `OpRead`.
- **No failure goes unseen, and none stalls the server.** `Serve` requires
  `WithErrorHandler`, and it reports every connection failure, every refused
  connection and every failed accept to it as a `*ConnectionError` carrying an
  `Op` (`OpAccept`, `OpRead`, `OpAnswer`, `OpClose` or `OpBusy`). `Serve` calls
  the handler from one goroutine of its own, fed by a queue of 32 failures, so a
  slow handler never delays the accept loop or a connection. A failure that
  finds the queue full is counted, and the handler then receives a
  `*ReportsDroppedError` with that count once the queue has room, matching
  `ErrReportsDropped`: a drop is never silent. `Serve` returns only after the
  handler has returned for every queued failure. The handler must return
  quickly. It must not panic either: `Serve` does not recover from a panic in
  the handler, by choice, because a panic is a bug that has to be seen.
- **An unsendable answer is never sent.** An answer whose decision is unknown
  does not marshal: `json.Marshal` returns `ErrInvalidDecision`, `Serve` reports
  it as `OpAnswer` and closes the connection without writing. The hook reads
  that as a refusal, never as a malformed answer. `ApprovalDecision` marshals
  and unmarshals through the same check.
- **Decisions are parsed at the boundary.** `ParseApprovalDecision` accepts only
  `allow` and `deny`, and `ApprovalDecision` marshals and unmarshals through the
  same check. `Ask` refuses a decoded answer whose decision is unknown or
  missing with `ErrInvalidDecision`. An answer line that is not one JSON object
  decoding as an approval answer, or that exceeds 64 KiB, matches
  `ErrUnreadableAnswer`, and neither error repeats the text received. A
  connection closed or reset before the answer is a read or write error that
  matches neither sentinel. `Allowed()` still denies anything else.
- **Failure is a denial.** `Ask` returns an error for every way the daemon may
  not be reached: an open directory, an absent socket, a foreign peer, an
  oversized request, a deadline, an unreadable answer, an unknown decision, a
  mismatched ID, a request with no ID. The caller turns every error into a
  denial. Before it closes a connection it cannot serve, the daemon writes an
  answer whose `Refusal` names the cause (`invalid`, `too_large`, `deadline`,
  `stream_closed`, `unclassified`, or `too_many` beyond its bound), and `Ask`
  returns that answer with no error: its `Allowed()` is false. An asker that cannot reach the daemon returns a denial too, never an
  allowance. `Ask` waits as long as its context allows, so the caller sets the
  deadline. Its close error is reported once, and a deadline is never mistaken
  for a failure to close.

## Helpers

`gateway.Degrade(gateway.Gateway)` wraps a gateway so callers always invoke the rich method:
`Reply` falls back to `Post`, `Menu` to a numbered-list `Post`, `React` to a
no-op, `Notify` to a `Post` of the notice rendered as text, `SendFiles` to a `Reply`
whose text lists each file's name and path, and `BindSessionControl` still
forwards.

`memory.Scope{Project, Agent}` plus `memory.RecordShared`, `memory.RecordPrivate`,
`memory.RecallScoped` and `memory.RecallRelevant` implement shared-versus-private memory as a
policy over the plain `memory.Memory` verbs.

`EnforceBudget`, `memory.NextState` and `memory.Score` back per-node size limits, node
lifecycle states, and relevance ranking.

## Translated messages (`i18n`)

The `i18n` sub-package is the runtime of herrscher's translated texts. It is the
only part of the module with dependencies beyond the standard library:
`github.com/nicksnyder/go-i18n/v2` and `golang.org/x/text`. The root package
imports it for `Renderer`, so those dependencies reach every module that imports
contracts.

- `Language` is the closed set of supported languages, `English` and `French`.
  `ParseLanguage` accepts a BCP 47 tag or a POSIX locale in any letter case
  (`fr`, `fr_FR.UTF-8`, `en_US`, `C`, `POSIX`). `String` renders a supported
  language as its tag, and any other value as `Language(n)`. The zero value is
  not a language: it means unknown. A language crosses the wire as its number
  (`English` is 1, `French` is 2), so a value is frozen like a `Code`.
- The session language reaches the plugins in two places. `SessionInfo.Language`
  is what a gateway reads from `gateway.SessionControl.Sessions()`, to render the notices
  of the session's conversation in it. `Prompt.Language` is what the host sets on
  each turn, so a backend answers in it, and sees a change made by `/set lang`
  from the next turn on. A zero `Language` means the host does not know it, and
  the reader falls back to the operator's default. A backend that reads it
  decides how to apply it; a backend that ignores it is unchanged.
- `FromEnv` reads `LC_ALL`, `LC_MESSAGES` and `LANG` through an injected
  `getenv`, as POSIX does: the first one that is set and not empty decides. If
  its value is not a supported language, `FromEnv` reports false without looking
  at the variables after it. `plugin.Resolve` returns the first supported candidate, or
  English when none is.
- French messages use the straight apostrophe (') and the « » guillemets, as the
  French texts of the herrscher repositories do.
- A catalog is a set of JSON files, one per language, named after it
  (`en.json`, `fr.json`), in the go-i18n v2 format:
  `{"id": "session.archived", "other": "Session archived"}`. A placeholder is
  `{{.Name}}`.
- A message that is plural in English has `one` and `other` forms, and so does
  each other language. The form is chosen by the language's CLDR rules from the
  `Count` parameter, which is a numeric string, a signed integer, or an unsigned integer up to
  `math.MaxInt64`. Any other type, a float included, is refused with `ErrParamType`.
- `NewCatalog(logger, sources...)` builds a catalog from several `fs.FS`, usually
  one embedded directory per package. A key defined twice across the sources is
  refused with `i18n.ErrDuplicateKey`. A template that does not parse, including a
  call to a template function, is refused at construction.
- `Catalog.Message(lang, key, params)` renders a message. A `{{.Name}}` field with
  no entry in `params` is an error. Every entry of `params` must be a scalar: a
  string, a bool, an integer (`int`, `int8` to `int64`, `uint`, `uint8` to `uint64`) or
  a float (`float32`, `float64`), of exactly these types: a named type such as `Language`
  is refused, so the caller passes its underlying value. Any other value,
  nil untyped or typed, pointer, slice, map, struct or func, is refused with
  `ErrParamType` even when the message does not use that field, because the template
  would render it as text such as `<nil>` or `[]`. A key missing in a language renders in English, and a
  key missing everywhere returns the key itself. Each of these cases logs one
  warning per key and language, for at most 1024 keys; past that, each further
  missing key is logged every time it is asked for. An unsupported language, or a
  `Count` that cannot be read, returns an error.
- The restriction to plain fields is applied by `i18ntest.Check` only: a message
  may not hold control structures, named templates or template functions. The
  rendering does not enforce it, so the guard must run in the test suite of each
  package that owns messages.
- `i18ntest.Check(t, sources...)` is that guard. Every English key must exist in
  each supported language with its plural forms, each language must use the same
  fields as English, and a key defined in a non-English language but absent from
  English is refused.
- `plugin.Plugin.Catalog` is the `fs.FS` of a plugin's translated texts, in the format
  above, set in its descriptor so the host reads it before any instance exists.
  The host builds its catalog from its own sources and those of the plugins, so
  a key defined in both is refused with `i18n.ErrDuplicateKey`. A plugin without
  texts leaves it nil. `plugin.CatalogSource` is its deprecated instance-side form.
- `i18ntest.CheckDeclared(t, declared, sources...)` ties a catalog to the codes
  that use it. `declared` maps each key to the names of its fields. Each declared
  key must exist in every language with exactly those fields, and a key the
  sources define without a declaration is refused.

### Codes, notices and results

Messages a human reads are named by a code, not by a sentence. The host emits
`Notice{Code, Args}` and the front end renders it.

- `Code` is a closed `uint16` enum, each constant listed with its value in the table
  below. Each code has one row in `codeRow`, a switch that returns its catalog key
  (`session.not_found`, ...) and its declared parameters. `TestEveryCodeConstantIsListed`
  reads the `codeRow` cases and fails when a named constant has no row. `Code.Key()`
  reads its row and returns `code.N` for a value outside the list. `Codes()` lists every
  code below the unexported sentinel `codeEnd` that has a row.
- `Code.Params()` returns the names of the parameters a code takes, sorted by name, or
  nil when it takes none. The protocol schema (`schema/protocol.schema.json`) keeps
  `Notice.code` as an integer from 0 to 65535, and its `x-notice-codes` extension lists
  each code of `Codes()` as `{code, key, params}`, with `key` from `Key()` and `params`
  from `Params()`. A client compares its own list with `x-notice-codes` to check that
  its contracts are aligned with these ones. The schema is generated by
  `internal/schemagen`, and `TestGeneratedNoticeCodesMatchCodes` fails when the
  generated schema differs from `Codes()`, `Key()` or `Params()`. The tests that guard
  the table itself are `TestCommittedSchemaMatchesTypes`, `TestEveryCodeConstantIsListed`,
  `TestRenderNoticeInEachLanguage` and `CheckDeclared`, which
  `TestSharedCatalogIsCompleteAndMatchesCodes` runs.
- `Code` declares its parameters, which are `Name` for the session and agent
  codes, `Detail` for `CodeUnexpected`, `Setting` and `Value` for
  `CodeSettingInvalid`, `Settings` for `CodeSettingMissing`, `Reason` for
  `CodeCompactUnavailable`, `Address` for `CodeAddressPlaintextRefused`, and none
  for `CodeNodeMerged`, `CodeCompacted`, `CodeNoHome`, `CodeNoHostRegistered`,
  `CodeServiceControlUnavailable`, `CodeModelRequired`, `CodeExplicitCmdRefused` and
  the compaction reasons, which carry no argument. `CodeSessionLimit`,
  `CodeHeldNoticesLost` and `CodeNoticesUndelivered` take `Count`, an argument
  that selects the plural form. `CodeIssueTaskUndelivered` takes `Issue`, a text
  naming the issue, and `Count`. `CodeInvalidValue` takes `Field` and `Value`, `CodeSharedAgent` takes `Agent`, `CodeUnknownApprovalMode` takes
  `Mode` and `Modes`, a `List` of the modes the host knows, `CodeAgentExists`, `CodeAgentInvalidName` and `CodeAgentNotFound` take
  `Name`, and `CodeUnsupportedHomeType` takes `Type`. `CodeEntityNotFound` and
  `CodeEntityUnknown` take `Kind` and `Name`, where `Kind` is shown as it is: the
  French texts read `{Kind} « Name » introuvable` and
  `valeur inconnue pour {Kind} : « Name »`. `CodeScheduleNotFound` takes `Name`,
  `CodeChannelKindUnder` takes `Channel`, a `Ref`, `Kind`, and `Kinds`, a `List` of
  the kinds that can hold an under placement, shown as alternatives ("a, b or c" in
  English, "a, b ou c" in French). `CodeChannelKindHome` takes `Channel`, a `Ref`,
  `Kind`, and `Kinds`, a `List` of the kinds that can be the home, shown the same
  way. `CodeInvalidValueHint` takes `Field`, `Value` and `Hint`; `Hint` is a
  text the caller composes and is shown as it is, so it is not translated.
  Among the health codes, `CodeHealthSignedInAs` takes `Name`,
  `CodeHealthUnreachable` takes `Reason`, `CodeHealthEnvMissing` and
  `CodeHealthRemedyEnvRestart` take `Name`, `CodeHealthRemedyRun` takes `Command`,
  shown as it is, `CodeHealthRepoAccessUnreadable` takes `Repo` and `Reason`, and
  the others carry no argument.
  `CodeSessionCloseDirty` takes `Name`, the session whose worktree holds
  uncommitted changes: a close refused for that reason is a normal outcome, not
  `CodeUnexpected`, and its text tells the operator to commit or to close with
  `force:true`. Each parameter declares its kind, and every one is a `Text` except
  `Count`. `Settings` is a text the caller composes, for instance the names of the missing settings
  joined with `, `: it is not a list, and the text is shown as it is.
  `Detail` holds the technical text of a failure with no code of its own. It is
  never translated: a gateway renders it in a code block, and `gateway.Degrade` renders it
  as plain text. `Reason` is an ordinary `Text` argument, the technical reason of a
  compaction that cannot run. It sits inside a sentence, so a gateway must
  neutralise it like every other `Text` argument. The Discord gateway does so from
  v0.24.0 on, for each `Text` of a notice.
- `Notice` and `Arg` have a JSON form owned by contracts, the form compactwire
  uses for a compaction notice. A notice without arguments is `{"code":47}`,
  such as `CodeTurnInterrupted`. Otherwise it is
  `{"code":1,"args":[{"name":"Name","kind":1,"value":"lead"}]}`, where `kind` is
  1 for `Text`, 2 for `Count`, 3 for `Ref` and 4 for `List`, and `Arg` encodes alone in the
  same shape. The decoder reads that form and the v0.30.0 form
  (`{"Code":1,"Args":[{}]}`), ignores unknown fields and keeps a code outside
  `Codes` for `Renderer` to refuse. Such a code is not invalid on the wire: a host
  newer than the client may send it, so the schema does not list the codes as an
  enum. `x-notice-codes` only tells a client whether its contracts know a code. A
  value of kind 1 to 4 that is absent, `null` or of the wrong JSON type is refused
  with `ErrNoticeArgs`, and so is an empty list of kind 4; `null` is reserved for
  the zero argument (kind 0). A wrong JSON type or a number out of
  range in a notice, `args` itself included, is refused with `ErrNoticeArgs` by
  the rule of `DecodeEvent`, named `code` or `args`, the wire field, with
  `has the wrong JSON type` or `is out of range`, and never the Go type or the
  value. A value whose kind is unknown is kept as its JSON, and it encodes back
  in an equivalent compact form: spaces are removed, and the HTML characters
  `<`, `>` and `&` are written in their escaped form (`\u003c`, `\u003e` and
  `\u0026`), as `encoding/json` does. `Renderer` refuses such an argument. A
  `null` argument, an argument that is not an object, a name or a kind of the
  wrong type, a kind outside `uint8`, a code outside `uint16` and an argument
  list that is not a list are all refused with `ErrNoticeArgs`. A malformed JSON
  text is not a shape error: `json.Unmarshal` returns it as the
  `*json.SyntaxError` of `encoding/json`, and `errors.Is(err, ErrNoticeArgs)` is
  false for it. A `json.Decoder` reports a stream cut short as
  `io.ErrUnexpectedEOF` before the notice is decoded, so that error is not a
  shape error either. A `null` notice changes nothing, as in v0.30.0: decoding
  it into a `Notice` leaves the `Notice` as it was. A `null` argument is refused
  with `ErrNoticeArgs`, since an argument has no absent value. A notice takes at
  most 16 arguments and a name at most 256 bytes of the decoded name, not of its
  escaped form. A value takes at most 64 KiB of JSON as it is encoded, and the
  raw JSON of a value is refused above 256 KiB before it is compacted.
  `encoding/json` reads the whole JSON notice once, argument list included,
  before these limits apply. The size of a value is measured on that encoded
  form, escapes included, on both encoding and decoding: a value that would
  exceed it is refused with `ErrNoticeLimit` when it is encoded and when it is
  decoded, so a relay never receives a notice it cannot send back.
- Compatibility with v0.30.0. The keys move from `Code` and `Args` to `code` and `args`.
  The compatibility holds only for a case-insensitive reader, such as Go's `encoding/json`,
  which reads `code` and `args` into a v0.30.0 `Code` and `Args`. A case-sensitive reader
  no longer reads the code. A notice without arguments comes back exact. A notice with
  arguments keeps its code and its number of arguments, but each argument is an empty `Arg`,
  as v0.30.0 already produces: `Renderer` refuses it with `ErrNoticeArgs` when its code has
  parameters, and renders a code without parameters as before. compactwire keeps its own
  frame in herrscher and is unchanged by this version. The shape model in
  `notice_json_test.go` mirrors that frame; it is a model of the shape, not the compactwire
  codec.
- `gateway.ScrollbackLine`, one entry of a session's scrollback as
  `gateway.SessionControl.Scrollback` returns it, carries a `Notice` when the entry is a
  notice rather than a reply, such as `CodeTurnInterrupted` for a turn that ended
  without a reply. The gateway renders `Notice` with `Renderer` in the session
  language. `Role` does not tell a notice from a reply. `Text` is the fallback for
  clients that predate the field, and for a notice that `Renderer` refuses. `Notice`
  is omitted from the JSON when it is nil, so those clients read the same format as
  before. A notice with arguments reaches the gateway, and the `session scrollback`
  command, with them, in the form described above. The rule for the gateway: when `Notice` is set and
  `Renderer` renders it, the gateway shows that text; when `Notice` is nil, or
  `Renderer` refuses it with `ErrUnknownCode` (an unknown code), `ErrNoticeArgs`
  (malformed arguments) or `ErrMissingMessage` (no English message), or with any
  other error of `Render`, for instance a catalogue that does not load, the gateway
  shows `Text`. No helper in contracts makes this choice for a `gateway.ScrollbackLine`:
  each gateway applies the rule.
- `gateway.ScrollbackLine.TurnID` carries the id of the turn that produced the entry, the
  same value as `Event.TurnID`. One turn produces several lines (a `user` line, one or
  more `assistant` replies, or the `notice` of `CodeTurnInterrupted`), and neither
  `Event` nor `gateway.ScrollbackLine` records a position within the turn. So a `TurnID` does
  not identify a line, and a `(TurnID, Role)` pair does not either. A gateway that
  replays a scrollback and then receives live events for the same session matches them
  with this rule, comparing whole lines on (`TurnID`, `Role`, `Text`):
  1. Find the longest suffix of the scrollback that equals a prefix of the live
     lines, line by line.
  2. Discard that prefix of the live lines: the scrollback already shows it.
  3. When either side of a comparison has an empty `TurnID`, compare `Role` and
     `Text` only.
  The rule needs no rank within the turn: `assistant a3` arriving live after the
  scrollback held `user q`, `assistant a1` and `assistant a2` matches nothing in the
  suffix, so it is shown.
- Live events become lines as follows. A `reply` event with non-empty text, and not
  reporting a host error, becomes one `assistant` line that carries the event's
  `TurnID`. No other event becomes a line: a `chunk` event is a piece of a stream and
  never a line. Only lines produced this way are matched against the scrollback.
- An empty `TurnID` on either side is a residual. When a scrollback line or a live
  `reply` has no `TurnID`, the comparison falls back to (`Role`, `Text`), so a live
  `assistant` line with the same text as a scrollback line is discarded as a repeat,
  even when it is a new reply. There are two cases:
  - A scrollback line without a `TurnID`, for example `assistant "ok"`, followed by a
    live `assistant "ok"` with `TurnID` T1: the live line is discarded. This is kept on
    purpose: the scrollback can hold lines from before the field existed, and the
    gateway cannot tell those apart from a repeat. It applies only while such a line is
    among the last lines of the scrollback that the live batch aligns with. For example,
    with a scrollback of `user "q"` with `TurnID` T0 followed by `assistant "ok"`
    without a `TurnID`, the live `assistant "ok"` with `TurnID` T1 is discarded; with a
    scrollback of `assistant "ok"` without a `TurnID` followed by `user "q"` with
    `TurnID` T0, the same live line is shown.
  - A live `reply` without a `TurnID`, for example `assistant "ok"`, after a scrollback
    of `assistant "ok"` with `TurnID` T0: the live line is discarded. `Event.TurnID` is
    omitted when empty, so the contract guarantees nothing here. This case does not end
    with the scrollback: it lasts until the emitter sets a `TurnID` on every `reply`.
- The key is `TurnID` in JSON, not `turn_id` as on `Event`, on purpose.
  `gateway.ScrollbackLine` keys every field by its Go name (`Role`, `Text`, `Notice`), a
  convention pinned by `TestScrollbackLineJSONKeepsGoFieldNames`, while `Event` keys its
  fields in snake_case. A client maps the event's `turn_id` onto the line's `TurnID`.
- `TurnID` is omitted from the JSON when empty. An entry that no turn produced, and a
  line written before the field existed, both read with an empty `TurnID`.
- `CodeTurnInterrupted` is a transcript notice, not a health code. It reports a
  session turn that ended without a reply, whatever the cause, and names no cause.
  It takes no argument.
- `CodeResumeLost` reports that the earlier conversation of a session could not be
  resumed, so the turn runs on a new session without its context. It takes no
  argument. This version defines the contract only: the code, its texts in the shared
  catalog, and `backend.KindNotice`, the `Kind` of a `backend.Event` whose `Notice` field
  carries the notice.
- One route per notice: a notice reaches a gateway only through `gateway.NoticeSink.Notify`.
  `Event` has no notice field and no notice type.
- `gateway.ErrNoticeFallbackPosted` is returned by a `gateway.NoticeSink` that posted a plain-text
  fallback instead of the notice. The caller neither retries nor posts the notice
  again through `gateway.Degrade`.
- A code of success, such as `CodeSessionCreated`, is a notice like any other: it
  is never `CodeUnexpected`.
- `Arg` is built by `Text(name, value)`, `Count(n)` (named `Count`, it selects
  the plural form) and `Ref(name, id)` (the identifier of a platform object, which
  a gateway renders as a mention). Its zero value is malformed, and a decoded `Arg`
  can be malformed too: `Renderer` is the safety net that refuses what its code
  cannot show. `Arg` has no
  float constructor, so a decimal number is never rendered in Go format. `Render`
  checks that the name matches the kind: `Count` must be an `ArgCount`, and an
  `ArgCount` must be named `Count`. It also checks each argument against the kind
  its code declares for that name: a `Ref` or a `Count` given for a `Text`
  parameter is refused with `ErrNoticeArgs`.
- `Renderer` turns a `Notice` into text in a language, through the shared catalog
  `locales/en.json` and `locales/fr.json`, embedded in the module. `NewRenderer()`
  builds the catalog on first use. `Render` refuses a notice whose code is
  unknown, whose arguments are not exactly the names its code declares, or whose
  code has no English message, the fallback language. The last one returns `ErrMissingMessage`:
  a raw key is never returned to a human. The other two return `ErrUnknownCode`
  and `ErrNoticeArgs`.
- `NoticeError` is an error that reaches a human: it implements `Notice() Notice`.
  `NoticeOf(err)` returns the notice of the first `NoticeError` in the chain, or
  `CodeUnexpected` with the error text as `Detail`. `errors.Is` and
  `errors.AsType` keep matching the sentinels and types, not the text.
- `AccessRefused(reason)` returns the error of an access the host refused. Its
  notice is `CodeAccessRefused` with `Reason` set to the reason, already localised
  by the host, which also names the remedy, in 1 to 1000 characters. `errors.Is` matches `ErrAccessRefused`.
  `gateway.SessionControl.Create` and `Send` return it when the host refuses an access, so a
  gateway renders it as a normal refusal, never as an unexpected failure.
- `Result` is what a `command.Leaf` handler and `gateway.SessionControl.Dispatch` return. It carries a
  notice (`NoticeResult`) for the human, or typed data (`DataResult`) for a caller
  that renders it itself, such as `--json`. `DataResult(nil)` equals `Result{}`:
  it carries neither. When `Dispatch` returns an error, its `Result` is ignored.
  `command.LeafNode.Help` and `command.Param.Help` are catalog keys: the module that declares
  the command renders them, in its own catalog.
- `gateway.NoticeSink` is the optional port of a gateway that renders a notice itself,
  in the language it receives, with its own markup. A message missing from that
  language renders in English. Without it, `gateway.Degrade` renders the notice as plain
  text in the language and posts it through `Post` as it is, with the same
  English fallback, so no emoji or markup is added on that path. The `Text`
  arguments are not escaped there: the gateway's `Post` must neutralise them. A
  gateway that renders `CodeUnexpected` puts its `Detail` in a code block,
  untranslated; `gateway.Degrade` keeps the plain text.

Each code has one catalog key and a fixed set of arguments. A gateway that renders a
notice reads its key and its arguments from `Notice.Code` and `Notice.Args`
(`Arg.Name()`, `Arg.Kind()`, `Arg.Value()`), so a code it does not know still shows its
key and its arguments, never an empty message. The table lists every code.

| Value | Key | Code | Arguments | Meaning |
|---|---|---|---|---|
| 1 | `session.not_found` | `CodeSessionNotFound` | `Name` | CodeSessionNotFound reports that no session carries the name Name. |
| 2 | `session.exists` | `CodeSessionExists` | `Name` | CodeSessionExists reports that a session named Name already exists. |
| 3 | `agent.unknown` | `CodeUnknownAgent` | `Name` | CodeUnknownAgent reports that no agent is named Name. |
| 4 | `session.created` | `CodeSessionCreated` | `Name` | CodeSessionCreated reports that the session Name was created and is live. |
| 5 | `session.closed` | `CodeSessionClosed` | `Name` | CodeSessionClosed reports that the session Name was closed. |
| 6 | `internal.unexpected` | `CodeUnexpected` | `Detail` | CodeUnexpected reports a failure that has no code of its own. |
| 7 | `setting.invalid` | `CodeSettingInvalid` | `Setting`, `Value` | CodeSettingInvalid reports that the setting Setting holds the value Value, which it does not accept. |
| 8 | `setting.missing` | `CodeSettingMissing` | `Settings` | CodeSettingMissing reports that the settings named in Settings must be set. |
| 9 | `node.merged` | `CodeNodeMerged` | - | CodeNodeMerged reports that a node is folded into an umbrella and must be detached before it can be restored. |
| 10 | `compact.unavailable` | `CodeCompactUnavailable` | `Reason` | CodeCompactUnavailable reports that a context compaction cannot run. |
| 11 | `compaction.done` | `CodeCompacted` | - | CodeCompacted reports that the context of the session was compacted. |
| 12 | `address.plaintext_refused` | `CodeAddressPlaintextRefused` | `Address` | CodeAddressPlaintextRefused reports that a plaintext connection to Address was refused, because Address is not a loopback address and TLS is not set. |
| 13 | `compact.timeout_invalid` | `CodeCompactTimeoutInvalid` | - | CodeCompactTimeoutInvalid reports that the compaction timeout is not a positive duration. |
| 14 | `compact.instruction_refused` | `CodeCompactInstructionRefused` | - | CodeCompactInstructionRefused reports that the backend cannot take an instruction for a compaction. |
| 15 | `compact.no_thread` | `CodeCompactNoThread` | - | CodeCompactNoThread reports that no turn has run yet, so there is no context to compact. |
| 16 | `session.limit` | `CodeSessionLimit` | `Count (count)` | CodeSessionLimit reports that no session can be created because Count sessions already run. |
| 17 | `home.missing` | `CodeNoHome` | - | CodeNoHome reports that a session cannot be created before a home channel is set. |
| 18 | `host.none_registered` | `CodeNoHostRegistered` | - | CodeNoHostRegistered reports that a remote host is requested but none is registered. |
| 19 | `service.control_unavailable` | `CodeServiceControlUnavailable` | - | CodeServiceControlUnavailable reports that the host cannot control its own service. |
| 20 | `model.required` | `CodeModelRequired` | - | CodeModelRequired reports that a session under the gateway-only route policy names no model. |
| 21 | `cmd.explicit_refused` | `CodeExplicitCmdRefused` | - | CodeExplicitCmdRefused reports that a session names a cmd under the gateway-only route policy. |
| 22 | `value.invalid` | `CodeInvalidValue` | `Field`, `Value` | CodeInvalidValue reports that the value Value is malformed or out of range for the field Field. |
| 23 | `agent.shared_refused` | `CodeSharedAgent` | `Agent` | CodeSharedAgent reports that the agent Agent cannot run in a session that shares the main checkout. |
| 24 | `approval.mode_unknown` | `CodeUnknownApprovalMode` | `Mode`, `Modes (list)` | CodeUnknownApprovalMode reports that the approval mode Mode is not one the host knows. |
| 25 | `agent.exists` | `CodeAgentExists` | `Name` | CodeAgentExists reports that an agent named Name already exists. |
| 26 | `agent.invalid_name` | `CodeAgentInvalidName` | `Name` | CodeAgentInvalidName reports that Name is not a usable agent name. |
| 27 | `agent.not_found` | `CodeAgentNotFound` | `Name` | CodeAgentNotFound reports that no agent is named Name. |
| 28 | `home.type_unsupported` | `CodeUnsupportedHomeType` | `Type` | CodeUnsupportedHomeType reports that the home channel kind Type cannot host sessions. |
| 29 | `entity.not_found` | `CodeEntityNotFound` | `Kind`, `Name` | CodeEntityNotFound reports that no Kind named Name exists. |
| 30 | `entity.unknown` | `CodeEntityUnknown` | `Kind`, `Name` | CodeEntityUnknown reports that Name is not a known Kind. |
| 31 | `schedule.not_found` | `CodeScheduleNotFound` | `Name` | CodeScheduleNotFound reports that no schedule is named Name. |
| 32 | `channel.kind_under` | `CodeChannelKindUnder` | `Channel (ref)`, `Kind`, `Kinds (list)` | CodeChannelKindUnder reports that the channel Channel has the kind Kind, which cannot hold an under placement, and that Kinds lists the kinds that can. |
| 33 | `channel.kind_home` | `CodeChannelKindHome` | `Channel (ref)`, `Kind`, `Kinds (list)` | CodeChannelKindHome reports that the channel Channel has the kind Kind, which cannot be the home, and that Kinds lists the kinds that can. |
| 34 | `value.invalid_hint` | `CodeInvalidValueHint` | `Field`, `Value`, `Hint` | CodeInvalidValueHint reports that the value Value is malformed or out of range for the field Field, and that Hint says why. |
| 35 | `session.close_dirty` | `CodeSessionCloseDirty` | `Name` | CodeSessionCloseDirty reports that the session Name was not closed, because its worktree holds uncommitted changes. |
| 36 | `health.connected` | `CodeHealthConnected` | - | CodeHealthConnected reports that the account is logged in and answered the check. |
| 37 | `health.signed_in_as` | `CodeHealthSignedInAs` | `Name` | CodeHealthSignedInAs reports that the service answered as the identity Name, such as a bot name. |
| 38 | `health.not_logged_in` | `CodeHealthNotLoggedIn` | - | CodeHealthNotLoggedIn reports that the account is not logged in. |
| 39 | `health.rate_limited` | `CodeHealthRateLimited` | - | CodeHealthRateLimited reports that the vendor answered with a rate limit. |
| 40 | `health.credentials_refused` | `CodeHealthCredentialsRefused` | - | CodeHealthCredentialsRefused reports that the service refused the credentials it was given. |
| 41 | `health.unreachable` | `CodeHealthUnreachable` | `Reason` | CodeHealthUnreachable reports that the service could not be reached. |
| 42 | `health.env_missing` | `CodeHealthEnvMissing` | `Name` | CodeHealthEnvMissing reports that the environment variable Name is not set. |
| 43 | `health.remedy_run` | `CodeHealthRemedyRun` | `Command` | CodeHealthRemedyRun tells the operator to run the command Command, shown as it is. |
| 44 | `health.remedy_env_restart` | `CodeHealthRemedyEnvRestart` | `Name` | CodeHealthRemedyEnvRestart tells the operator to add the variable Name to the service environment and restart the service. |
| 45 | `account.fallback` | `CodeAccountFallback` | `From`, `To` | CodeAccountFallback reports that a new session starts on To instead of From, whose quota is spent. |
| 46 | `account.no_quota` | `CodeAccountNoQuota` | `Backend`, `Account` | CodeAccountNoQuota reports that no account of Backend has quota left, so the session keeps Account. |
| 47 | `turn.interrupted` | `CodeTurnInterrupted` | - | CodeTurnInterrupted reports a session turn that ended without a reply. |
| 48 | `session.resume_lost` | `CodeResumeLost` | - | CodeResumeLost reports that the earlier conversation of the session could not be resumed, so the turn runs on a new session without its context. |
| 49 | `health.repo_access_unreadable` | `CodeHealthRepoAccessUnreadable` | `Repo`, `Reason` | CodeHealthRepoAccessUnreadable reports that the permission on the repository Repo could not be read. |
| 50 | `project.not_found` | `CodeProjectNotFound` | `Name` | CodeProjectNotFound reports that no project is named Name. |
| 51 | `project.exists` | `CodeProjectExists` | `Name` | CodeProjectExists reports that a project named Name already exists. |
| 52 | `repo.not_in_project` | `CodeRepoNotInProject` | `Repo`, `Project` | CodeRepoNotInProject reports that the repository Repo does not belong to the project Project. |
| 53 | `repo.ambiguous` | `CodeRepoAmbiguous` | `Project`, `Repos` | CodeRepoAmbiguous reports that the project Project has several repositories, so Repos must be chosen one of them. |
| 54 | `repo.not_found` | `CodeRepoNotFound` | `Name` | CodeRepoNotFound reports that no repository is named Name in the workspace. |
| 55 | `turn.mcp_signin_required` | `CodeMCPSignInRequired` | `Name`, `Command` | CodeMCPSignInRequired reports that the turn waits until the OAuth MCP server Name is signed in again, and that Command signs it in. |
| 56 | `turn.mcp_signin_expired` | `CodeMCPSignInExpired` | `Names` | CodeMCPSignInExpired reports that the OAuth MCP servers Names were not signed in again in time, so the turn was cancelled. |
| 57 | `turn.token_ceiling` | `CodeTurnTokenCeiling` | `Spent`, `Margin` | CodeTurnTokenCeiling reports that the turn was interrupted at the token ceiling after Spent tokens, Margin being the headroom it had left. |
| 58 | `connector.sign_in` | `CodeConnectorSignIn` | `Family`, `Instance`, `Kind`, `Link` | CodeConnectorSignIn reports that a session asked to connect the instance Instance of the connector family Family, of kind Kind, and that the operator must sign in at Link. |
| 59 | `connector.sign_in_oauth` | `CodeConnectorSignInOAuth` | `Family`, `Instance`, `Kind`, `Link` | CodeConnectorSignInOAuth reports that a session asked to connect the instance Instance of the connector family Family, of kind Kind, and that the operator must sign in at Link through the provider's OAuth page. |
| 60 | `connector.sign_in_link_stays` | `CodeConnectorSignInLinkStays` | `Family`, `Instance` | CodeConnectorSignInLinkStays reports that the sign in of the instance Instance of the family Family ended, but the message that carried its link could not be removed. |
| 61 | `connector.reconnect` | `CodeConnectorReconnect` | `Family`, `Instance`, `Kind` | CodeConnectorReconnect reports that the provider refused to renew the access of the instance Instance of the family Family, of kind Kind, which must be signed in again. |
| 62 | `session.pr_merged` | `CodeSessionPRMerged` | `Name`, `Number` | CodeSessionPRMerged reports that the pull request of the session Name was merged, Number being its number. |
| 63 | `session.pr_closed` | `CodeSessionPRClosed` | `Name`, `Number` | CodeSessionPRClosed reports that the pull request of the session Name was closed without merging, Number being its number. |
| 64 | `session.prepare_failed` | `CodeSessionPrepareFailed` | `Name`, `Detail` | CodeSessionPrepareFailed reports that the session Name did not start because its remote host could not be prepared, Detail being the cause. |
| 65 | `session.launch_failed` | `CodeSessionLaunchFailed` | `Name`, `Detail` | CodeSessionLaunchFailed reports that the session Name did not start because its bridge could not be launched, Detail being the cause. |
| 66 | `selftools.refused` | `CodeSelfToolsRefused` | `Subject`, `Detail` | CodeSelfToolsRefused reports that the session asked for the self tool call Subject and that the operator refused it, Detail being the reason. |
| 67 | `selftools.ran_asked` | `CodeSelfToolsRanAsked` | `Subject` | CodeSelfToolsRanAsked reports that the session ran the self tool call Subject, allowed by the operator. |
| 68 | `selftools.ran_steward` | `CodeSelfToolsRanSteward` | `Subject` | CodeSelfToolsRanSteward reports that the session ran the self tool call Subject as its steward. |
| 69 | `selftools.ran_direct` | `CodeSelfToolsRanDirect` | `Subject` | CodeSelfToolsRanDirect reports that the session ran the self tool call Subject directly. |
| 70 | `selftools.failed_asked` | `CodeSelfToolsFailedAsked` | `Subject`, `Detail` | CodeSelfToolsFailedAsked reports that the session ran the self tool call Subject, allowed by the operator, and that it failed with Detail. |
| 71 | `selftools.failed_steward` | `CodeSelfToolsFailedSteward` | `Subject`, `Detail` | CodeSelfToolsFailedSteward reports that the session ran the self tool call Subject as its steward, and that it failed with Detail. |
| 72 | `selftools.failed_direct` | `CodeSelfToolsFailedDirect` | `Subject`, `Detail` | CodeSelfToolsFailedDirect reports that the session ran the self tool call Subject directly, and that it failed with Detail. |
| 73 | `daemon.env_requested` | `CodeDaemonEnvRequested` | `Key`, `Reason` | CodeDaemonEnvRequested reports that the session asks the operator to set Key in the settings file of the daemon, Reason being the session's own explanation. |
| 74 | `connector.link_unrecorded` | `CodeConnectorLinkUnrecorded` | - | CodeConnectorLinkUnrecorded reports that a sign in link was sent to the operator but its entry in the ledger of posts could not be written. |
| 75 | `operator.ledger_unreadable` | `CodeOperatorLedgerUnreadable` | `Family` | CodeOperatorLedgerUnreadable reports that the ledger of posts for the operator of the connector family Family is unreadable, so its sign in is refused. |
| 76 | `connector.add_requested` | `CodeConnectorAddRequested` | `Family`, `Instance`, `Kind`, `Command` | CodeConnectorAddRequested reports that the session asks the operator to connect the instance Instance of the connector family Family, of kind Kind, and that Command connects it from a terminal. |
| 77 | `daemon.restart_resumed` | `CodeDaemonRestartResumed` | - | CodeDaemonRestartResumed reports that the daemon is back after a restart the operator asked for, so the session carries on with its task. |
| 78 | `session.banner.worktree` | `CodeSessionBannerWorktree` | `Name`, `Project`, `Repo`, `Path`, `Branch`, `Command` | CodeSessionBannerWorktree reports the new session's greeting with its isolated worktree. |
| 79 | `session.banner.worktree_model` | `CodeSessionBannerWorktreeModel` | `Name`, `Project`, `Repo`, `Path`, `Branch`, `Command`, `Model` | CodeSessionBannerWorktreeModel greets a new session with its isolated worktree and the model it runs. |
| 80 | `session.banner.shared` | `CodeSessionBannerShared` | `Name`, `Project`, `Repo`, `Command` | CodeSessionBannerShared greets a new session that runs on the main checkout. |
| 81 | `session.banner.shared_model` | `CodeSessionBannerSharedModel` | `Name`, `Project`, `Repo`, `Command`, `Model` | CodeSessionBannerSharedModel greets a new session that runs on the main checkout and the model it runs. |
| 82 | `session.banner.not_git` | `CodeSessionBannerNotGit` | `Name`, `Project`, `Repo`, `Command` | CodeSessionBannerNotGit greets a new session whose directory is not a git repository. |
| 83 | `session.banner.not_git_model` | `CodeSessionBannerNotGitModel` | `Name`, `Project`, `Repo`, `Command`, `Model` | CodeSessionBannerNotGitModel greets a new session whose directory is not a git repository and the model it runs. |
| 84 | `session.mcp_profile` | `CodeSessionMCPProfile` | `Role`, `Kept`, `Dropped` | CodeSessionMCPProfile tells which MCP servers the profile of the session's role loads and which it leaves out. |
| 85 | `session.mcp_profile.kept_none` | `CodeSessionMCPProfileKeptNone` | `Role`, `Dropped` | CodeSessionMCPProfileKeptNone tells that the profile of the session's role loads no MCP server and which it leaves out. |
| 86 | `session.mcp_profile.dropped_none` | `CodeSessionMCPProfileDroppedNone` | `Role`, `Kept` | CodeSessionMCPProfileDroppedNone tells which MCP servers the profile of the session's role loads and that it leaves none out. |
| 87 | `session.mcp_profile.none` | `CodeSessionMCPProfileNone` | `Role` | CodeSessionMCPProfileNone tells that the profile of the session's role loads and leaves out no MCP server. |
| 88 | `session.base_ignored` | `CodeSessionBaseIgnored` | `Ref` | CodeSessionBaseIgnored reports that the requested base was not applied to a session that has its own worktree. |
| 89 | `session.base_ignored_shared` | `CodeSessionBaseIgnoredShared` | `Ref` | CodeSessionBaseIgnoredShared reports that the requested base is ignored because the session is shared. |
| 90 | `session.workdir_gone` | `CodeSessionWorkdirGone` | `Name`, `Detail` | CodeSessionWorkdirGone reports that the session Name is paused and its bridge did not start because its folder is gone, Detail giving the missing path. |
| 91 | `session.banner.no_repo_worktree` | `CodeSessionBannerNoRepoWorktree` | `Name`, `Command`, `Path`, `Branch` | CodeSessionBannerNoRepoWorktree reports the greeting of a new session with no project and its isolated worktree. |
| 92 | `session.banner.no_repo_worktree_model` | `CodeSessionBannerNoRepoWorktreeModel` | `Name`, `Command`, `Path`, `Branch`, `Model` | CodeSessionBannerNoRepoWorktreeModel greets a new session with no project, its isolated worktree and the model it runs. |
| 93 | `session.banner.no_repo_shared` | `CodeSessionBannerNoRepoShared` | `Name`, `Command` | CodeSessionBannerNoRepoShared greets a new session with no project that runs on the main checkout. |
| 94 | `session.banner.no_repo_shared_model` | `CodeSessionBannerNoRepoSharedModel` | `Name`, `Command`, `Model` | CodeSessionBannerNoRepoSharedModel greets a new session with no project that runs on the main checkout and the model it runs. |
| 95 | `session.banner.no_repo_not_git` | `CodeSessionBannerNoRepoNotGit` | `Name`, `Command` | CodeSessionBannerNoRepoNotGit greets a new session with no project whose directory is not a git repository. |
| 96 | `session.banner.no_repo_not_git_model` | `CodeSessionBannerNoRepoNotGitModel` | `Name`, `Command`, `Model` | CodeSessionBannerNoRepoNotGitModel greets a new session with no project whose directory is not a git repository and the model it runs. |
| 97 | `connector.notice` | `CodeConnectorNotice` | `Text` | CodeConnectorNotice relays the text a connector wrote for the operator, Text being that text in the operator language, at most 1000 characters. |
| 98 | `connector.withdraw_stuck` | `CodeConnectorWithdrawStuck` | `Family`, `Instance` | CodeConnectorWithdrawStuck reports that the reminder of the instance Instance of the connector family Family could not be withdrawn after several refusals in a row, so it stays visible and is not posted again. |
| 99 | `operator.post_undrawn` | `CodeOperatorPostUndrawn` | `Family` | CodeOperatorPostUndrawn reports that a post for the operator of the connector family Family could not be withdrawn after repeated refusals, and that the ledger no longer tracks it. |
| 100 | `memory.restored` | `CodeMemoryRestored` | `Key` | CodeMemoryRestored reports that the memory node Key was reactivated. |
| 101 | `skill.approved` | `CodeSkillApproved` | `Key` | CodeSkillApproved reports that the skill Key is approved for sharing with the project's other agents. |
| 102 | `skill.revoked` | `CodeSkillRevoked` | `Key` | CodeSkillRevoked reports that the approval of the skill Key was cleared. |
| 103 | `project.no_repo` | `CodeProjectNoRepo` | `Name` | CodeProjectNoRepo reports that the project Name holds no repository yet, so no session can be placed in it. |
| 104 | `session.project_set` | `CodeSessionProjectSet` | `Name`, `Project` | CodeSessionProjectSet reports that the session Name is now in the project Project. |
| 105 | `session.access_refused` | `CodeAccessRefused` | `Reason` | CodeAccessRefused reports that the host refused the access asked for, Reason being the refusal and the remedy that lifts it. |
| 106 | `agent.vendor_down` | `CodeAgentVendorDown` | `Vendor`, `Model` | CodeAgentVendorDown reports that the provider Vendor is down, so a new session of an agent starts on Model, the fallback model of the agent. |
| 107 | `agent.fallback_down` | `CodeAgentFallbackDown` | `Vendor`, `FallbackVendor` | CodeAgentFallbackDown reports that the provider Vendor is down and so is FallbackVendor, the provider of the fallback model, so a new session keeps the model of its agent. |
| 108 | `health.interface_declaration` | `CodeHealthInterfaceDeclaration` | - | CodeHealthInterfaceDeclaration reports that the plugin interface named by the check is left out: its ui.json is not a valid declaration. |
| 109 | `health.interface_icon` | `CodeHealthInterfaceIcon` | - | CodeHealthInterfaceIcon reports that the plugin interface named by the check is left out: one of its icons is not a checked icon of the plugin. |
| 110 | `health.interface_text` | `CodeHealthInterfaceText` | - | CodeHealthInterfaceText reports that the plugin interface named by the check is left out: one of its texts is not a key of the plugin catalog. |
| 111 | `health.interface_catalog` | `CodeHealthInterfaceCatalog` | - | CodeHealthInterfaceCatalog reports that the plugin interface named by the check is left out: the catalog of its plugin is unreadable or too large. |
| 112 | `health.interface_verb` | `CodeHealthInterfaceVerb` | - | CodeHealthInterfaceVerb reports that the plugin interface named by the check is left out: it runs or reads a verb that is not declared or that its plugin may not use. |
| 113 | `approval.request_not_waiting` | `CodeRequestNotWaiting` | `Request` | CodeRequestNotWaiting reports that the tool request Request is no longer waiting for an answer: it was already answered or its deadline passed. |
| 114 | `session.choice_refused` | `CodeChoiceRefused` | `Name` | CodeChoiceRefused reports that the session Name did not take the choice made on it. |
| 115 | `session.not_checkpointable` | `CodeSessionNotCheckpointable` | `Name` | CodeSessionNotCheckpointable reports that the session Name has no checkpoints: it runs in no worktree of its own, is a scratch session, or runs on another host. |
| 116 | `approval.pick_malformed` | `CodeApprovalPickMalformed` | `Name` | CodeApprovalPickMalformed reports that the session Name sent an answer to a tool request that does not read as one. |
| 117 | `approval.pick_not_owned` | `CodeApprovalPickNotOwned` | `Name` | CodeApprovalPickNotOwned reports that the session Name tried to answer a tool request that belongs to another session. |
| 118 | `approve.ask_unauthenticated` | `CodeApproveAskUnauthenticated` | `Name` | CodeApproveAskUnauthenticated reports that the caller does not hold the approval token of the session Name, so it cannot ask for an approval on its behalf. |
| 119 | `mcp.header_unauthenticated` | `CodeMCPHeaderUnauthenticated` | `Name` | CodeMCPHeaderUnauthenticated reports that the caller does not hold the token of the session Name, so it cannot read the MCP headers on its behalf. |
| 120 | `mcp.header_not_yours` | `CodeMCPHeaderNotYours` | `Name` | CodeMCPHeaderNotYours reports that the MCP server Name is not an OAuth server of the session's person, or is not signed in, so it has no headers to give. |
| 121 | `mcp.header_unavailable` | `CodeMCPHeaderUnavailable` | `Name` | CodeMCPHeaderUnavailable reports that the provider of the OAuth MCP server Name did not answer in time, so no header is given. |
| 122 | `mcp.header_insecure` | `CodeMCPHeaderInsecure` | `Name` | CodeMCPHeaderInsecure reports that the MCP server Name is reached over plain HTTP, which would receive the token, so no token is given to it. |
| 123 | `account.token_refused` | `CodeAccountTokenRefused` | `Name`, `Command` | CodeAccountTokenRefused reports that the backend refused the token of the connection Name, which has expired or was revoked, Command being the setup command of the backend. |
| 124 | `account.token_exhausted` | `CodeAccountTokenExhausted` | `Name` | CodeAccountTokenExhausted reports that the account of the connection Name has no quota left in its current window, so the session did not start. |
| 125 | `host.offline` | `CodeHostOffline` | `Host` | CodeHostOffline reports that the host Host, which answered its reachability check, no longer answers it. |
| 126 | `quota.low` | `CodeQuotaLow` | `Backend`, `Account`, `Percent` | CodeQuotaLow reports that the account Account of the backend Backend has used Percent percent of its quota in the current window. |
| 127 | `skill.pending` | `CodeSkillPending` | `Key` | CodeSkillPending reports that the skill Key was learned and waits for its validation before it is shared. |
| 128 | `session.checks_red` | `CodeSessionChecksRed` | `Name`, `Number` | CodeSessionChecksRed reports that the checks of the pull request Number of the session Name are red. |
| 129 | `mcp.import_tracked` | `CodeMCPImportTracked` | `From` | CodeMCPImportTracked reports that the MCP import from the file From was refused: git tracks it and the import did not trust it. |
| 130 | `approval.reminder` | `CodeApprovalReminder` | `Name`, `Approval` | CodeApprovalReminder reports that the approval Approval of the session Name still waits for an answer. |
| 131 | `memory.ceiling` | `CodeMemoryCeiling` | `Name` | CodeMemoryCeiling reports that the process of the session Name was killed with SIGKILL after the kernel counted an out-of-memory kill in its cgroup, which sets no finite memory limit. |
| 132 | `memory.ceiling_limit` | `CodeMemoryCeilingLimit` | `Name`, `Limit` | CodeMemoryCeilingLimit reports that the process of the session Name reached its memory limit Limit, in bytes, and was killed with SIGKILL after the kernel counted an out-of-memory kill in its cgroup. |
| 133 | `notices.held_lost` | `CodeHeldNoticesLost` | `Count (count)` | CodeHeldNoticesLost reports that Count notices held by the quiet window could not be delivered. |
| 134 | `issue.task_undelivered` | `CodeIssueTaskUndelivered` | `Issue`, `Count (count)` | CodeIssueTaskUndelivered reports that the task of the issue Issue could not be delivered to its session after Count refusals in a row, so no session is opened for the issue again. |
| 135 | `notices.undelivered` | `CodeNoticesUndelivered` | `Count (count)` | CodeNoticesUndelivered reports that Count notices could not be delivered because the gateway's queue was full. |
| 136 | `host.exists` | `CodeHostExists` | `Name` | CodeHostExists reports that a host named Name is already registered. |
| 137 | `host.key_mismatch` | `CodeHostKeyMismatch` | `Host` | CodeHostKeyMismatch reports that the key given for the host Host does not match the key the host presents. |
| 138 | `host.provision_failed` | `CodeHostProvisionFailed` | `Host`, `Reason` | CodeHostProvisionFailed reports that the host Host could not be provisioned; Reason is the cause. |
| 139 | `host.key_store_failed` | `CodeHostKeyStoreFailed` | `Path`, `Reason` | CodeHostKeyStoreFailed reports that the host key could not be written to the known_hosts file Path; Reason is the cause. |
| 140 | `host.register_failed` | `CodeHostRegisterFailed` | `Host`, `Reason` | CodeHostRegisterFailed reports that the host Host could not be recorded in the host registry; Reason is the cause. |
| 141 | `host.key_weak` | `CodeHostKeyWeak` | `Host` | CodeHostKeyWeak reports that the RSA host key of the host Host is shorter than the minimum, so the key is refused. |
| 142 | `skill.rejected` | `CodeSkillRejected` | `Key` | CodeSkillRejected reports that the learned skill Key was refused, so it stays archived until it is restored, approved or written again. |

Log lines, CLI syntax and flags, protocol markers and the prompts sent to agents
are not translated. They stay in English.

### Rendering a notice in a gateway

A gateway that implements `gateway.NoticeSink` receives each notice as a `Notice` and a
language, and renders it in its own catalogue. In order:

- Validate first: `NewRenderer().Render(lang, notice)` returns an error for a code it
  does not know and for arguments that do not match the code. Refuse the notice when it
  fails, so the gateway accepts exactly the notices the shared renderer accepts.
- Look the text up under `<gateway>.notice.<Code.Key()>`, with one entry per code in
  every language the gateway ships. A missing entry is an error, never the key text.
  The gateway's tests scan `Codes()` against its catalogue, so a new code without
  texts fails the suite.
- The catalogue reads the arguments by their names. `Count` selects the plural form of
  `CodeSessionLimit`, `CodeHeldNoticesLost`, `CodeIssueTaskUndelivered` and `CodeNoticesUndelivered`.
- Pass the language the operator chose. Language zero is refused by the renderer, so a
  caller without a language passes `i18n.English` explicitly.
- A `Text` or `Ref` argument sits inside a sentence: neutralise it for the syntax the
  gateway renders (Discord escapes markdown). `Detail` is never translated.
- `gateway.Degrade(gateway)` gives a gateway that is not a `gateway.NoticeSink` the same notices, as the
  shared rendering posted with `Post`.

## Migration

The next release is one breaking release: every change below lands together.

- A command handler, the `run` of a `command.Leaf`, returns `(Result, error)` instead of
  `(string, error)`. Return `NoticeResult(notice)` for a message to a human, or
  `DataResult(v)` for data that a caller renders itself.
- `contracts.New`, `Cmd` and `Builder` are removed. A command is a `command.Leaf` under a
  `command.Family`, mounted by `command.Tree.Insert`. The `command.Leaf` declares its effect, which gives
  the level of its access, so `Access` names only the resource and takes no level.
- `gateway.SessionControl.Dispatch`, `Create` and `Close` return `(Result, error)` instead
  of `(string, error)`. Read the notice with `Result.Notice()`, or the data with
  `Result.Data()`. When the error is not nil, the `Result` is ignored.
- `command.LeafNode.Help`, `command.LeafNode.Param` and `command.LeafNode.ValueParam` take a catalog key,
  not a sentence. The module that declares the command renders the
  key in its own catalog. The Go compiler does not tell a key from a sentence:
  both are strings, so a sentence left in place compiles. The CLI guard catches
  it.
- `gateway.NoticeSink` is additive and optional. A gateway that implements
  `Notify(ctx, conv, lang, notice)` receives the notice and its language. Without
  it, `gateway.Degrade` renders the notice as text.
- Three codes take a `List` argument that replaces a set of values their text
  copied: `CodeChannelKindUnder` and `CodeChannelKindHome` take `Kinds`, and
  `CodeUnknownApprovalMode` takes `Modes`. Their texts no longer name the values.
  Each argument is now required and non-empty, so a notice built without it is
  refused by `Render` and by the decoder. The consumers to update are the host
  emitter, which must send each list from the single source that holds its values, and the Discord and Telegram
  gateways, which copy these texts and must render them through this module.

Messages that have no code yet, successes included, get codes from the shared
catalog as their module migrates to codes. Until a message has its code, its text
is not in the shared catalog. A success is never `CodeUnexpected`: it has its own
code, such as `CodeSessionCreated` or `CodeSessionClosed`. Texts specific to one
module (Discord, the terminal UI, the CLI) stay out of the shared catalog: the
module builds its own catalog with `i18n.NewCatalog`, and checks it with
`i18ntest`.

## Further reading

- [Herrscher docs](https://github.com/Herrscherd/herrscher-docs), page
  `reference/ports`
