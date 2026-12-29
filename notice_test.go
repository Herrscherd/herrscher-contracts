package contracts

import (
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"math"
	"os"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/Herrscherd/herrscher-contracts/i18n"
)

func TestCodesAreExactlyTheNamedOnes(t *testing.T) {
	listed := Codes()
	for raw := 1; raw <= math.MaxUint16; raw++ {
		code := Code(raw)
		named := !strings.HasPrefix(code.Key(), "code.")
		_, declared := code.row()
		if inList := slices.Contains(listed, code); named != inList || named != declared {
			t.Fatalf("code %d: named %v, declared %v, listed %v; Key, params and Codes must name the same constants", raw, named, declared, inList)
		}
	}
}

func TestArgKindMatchesName(t *testing.T) {
	cases := []struct {
		name  string
		arg   Arg
		valid bool
	}{
		{"count with the count kind", Count(1), true},
		{"text named Count", Text(countName, "x"), false},
		{"ref named Count", Ref(countName, "1"), false},
		{"count kind under another name", Arg{name: "Name", kind: ArgCount, value: 1}, false},
		{"text under another name", Text("Name", "x"), true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.arg.checkKind()
			if (err == nil) != tc.valid {
				t.Fatalf("checkKind() = %v, want valid %v", err, tc.valid)
			}
			if err != nil && !errors.Is(err, ErrNoticeArgs) {
				t.Fatalf("checkKind() = %v, want ErrNoticeArgs", err)
			}
		})
	}
}

func TestRenderRefusesCodeWithoutEnglishMessage(t *testing.T) {
	cases := []struct {
		name    string
		sources fstest.MapFS
		refused bool
	}{
		{"defined in no language", fstest.MapFS{
			"en.json": {Data: []byte(`[{"id":"session.exists","other":"a session already exists"}]`)},
			"fr.json": {Data: []byte(`[{"id":"session.exists","other":"une session existe déjà"}]`)},
		}, true},
		{"defined only in French", fstest.MapFS{
			"en.json": {Data: []byte(`[{"id":"session.exists","other":"a session already exists"}]`)},
			"fr.json": {Data: []byte(`[{"id":"session.not_found","other":"session « {{.Name}} » introuvable"}]`)},
		}, true},
		{"defined only in English", fstest.MapFS{
			"en.json": {Data: []byte(`[{"id":"session.not_found","other":"session {{.Name}} not found"}]`)},
		}, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			renderer := &Renderer{catalog: func() (*i18n.Catalog, error) { return i18n.NewCatalog(nil, tc.sources) }}
			text, err := renderer.Render(i18n.French, Notice{Code: CodeSessionNotFound, Args: []Arg{Text("Name", "x")}})
			if tc.refused {
				if !errors.Is(err, ErrMissingMessage) || text != "" {
					t.Fatalf("Render = %q, %v; want ErrMissingMessage and no text", text, err)
				}
				return
			}
			if err != nil || text != "session x not found" {
				t.Fatalf("Render = %q, %v; want the English text through the fallback", text, err)
			}
		})
	}
}

func TestRenderRefusesArgKindMismatchAtRender(t *testing.T) {
	notice := Notice{Code: CodeSessionNotFound, Args: []Arg{{name: "Name", kind: ArgCount, value: 3}}}
	text, err := NewRenderer().Render(i18n.English, notice)
	if !errors.Is(err, ErrNoticeArgs) || text != "" {
		t.Fatalf("Render of a count-kind argument under Name = %q, %v; want ErrNoticeArgs and no text", text, err)
	}
}

func argsWithRefUnder(declared map[string]ArgKind, ref string) []Arg {
	args := make([]Arg, 0, len(declared))
	for name := range declared {
		if name == ref {
			args = append(args, Ref(name, "123"))
		} else {
			args = append(args, argOfKind(name, declared[name]))
		}
	}
	return args
}

func argOfKind(name string, kind ArgKind) Arg {
	switch kind {
	case ArgCount:
		return Count(2)
	case ArgRef:
		return Ref(name, "123")
	case ArgText:
		return Text(name, "x")
	case ArgList:
		return List(name, []string{"x"})
	}
	return Arg{}
}

func TestRenderRefusesRefForEveryDeclaredTextParam(t *testing.T) {
	renderer := NewRenderer()
	for _, code := range Codes() {
		declared, known := declaredKinds(code)
		if !known {
			t.Fatalf("code %q has no declared params", code.Key())
		}
		for name, kind := range declared {
			if kind != ArgText {
				continue
			}
			text, err := renderer.Render(i18n.English, Notice{Code: code, Args: argsWithRefUnder(declared, name)})
			if !errors.Is(err, ErrNoticeArgs) || text != "" {
				t.Fatalf("Render of code %q with a ref under %s = %q, %v; want ErrNoticeArgs and no text", code.Key(), name, text, err)
			}
		}
	}
}

func TestRenderAcceptsTextForEveryDeclaredParam(t *testing.T) {
	renderer := NewRenderer()
	for _, code := range Codes() {
		declared, known := declaredKinds(code)
		if !known {
			t.Fatalf("code %q has no declared params", code.Key())
		}
		var args []Arg
		for name, kind := range declared {
			args = append(args, argOfKind(name, kind))
		}
		for _, lang := range i18n.Languages() {
			if _, err := renderer.Render(lang, Notice{Code: code, Args: args}); err != nil {
				t.Fatalf("Render of code %q in %v with text arguments: %v", code.Key(), lang, err)
			}
		}
	}
}

func TestRenderSettingsTextIsShownAsItIs(t *testing.T) {
	renderer := NewRenderer()
	notice := Notice{Code: CodeSettingMissing, Args: []Arg{Text("Settings", "a, b")}}
	cases := []struct {
		lang i18n.Language
		want string
	}{
		{i18n.English, "these settings must be set: a, b"},
		{i18n.French, "ces réglages doivent être définis : a, b"},
	}
	for _, tc := range cases {
		if got, err := renderer.Render(tc.lang, notice); err != nil || got != tc.want {
			t.Fatalf("Render in %v = %q, %v; want %q", tc.lang, got, err, tc.want)
		}
	}
}

func TestEveryCodeConstantIsListed(t *testing.T) {
	var declared, listed []string
	for _, file := range parsePackageFiles(t) {
		declared = append(declared, codeConstantNames(file)...)
		listed = append(listed, codesListNames(file)...)
	}
	if len(declared) == 0 {
		t.Fatal("no constant of type Code declared in the package")
	}
	for _, name := range declared {
		if !slices.Contains(listed, name) {
			t.Errorf("constant %s has type Code but is missing from codeTable", name)
		}
	}
}

func parsePackageFiles(t *testing.T) []*ast.File {
	t.Helper()
	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	fset := token.NewFileSet()
	var files []*ast.File
	for _, entry := range entries {
		name := entry.Name()
		if !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		file, err := parser.ParseFile(fset, name, nil, parser.SkipObjectResolution)
		if err != nil {
			t.Fatal(err)
		}
		files = append(files, file)
	}
	return files
}

func codeConstantNames(file *ast.File) []string {
	var names []string
	for _, decl := range file.Decls {
		gen, ok := decl.(*ast.GenDecl)
		if ok && gen.Tok == token.CONST {
			names = append(names, codeNamesInBlock(gen)...)
		}
	}
	return names
}

func codeNamesInBlock(gen *ast.GenDecl) []string {
	var names []string
	typeName := ""
	for _, spec := range gen.Specs {
		value, ok := spec.(*ast.ValueSpec)
		if !ok {
			continue
		}
		if value.Type != nil {
			typeName = typeNameOf(value.Type)
		}
		if typeName == "Code" {
			for _, name := range value.Names {
				if token.IsExported(name.Name) {
					names = append(names, name.Name)
				}
			}
		}
	}
	return names
}

func typeNameOf(expr ast.Expr) string {
	if ident, ok := expr.(*ast.Ident); ok {
		return ident.Name
	}
	return ""
}

func codesListNames(file *ast.File) []string {
	var names []string
	for _, decl := range file.Decls {
		gen, ok := decl.(*ast.GenDecl)
		if !ok || gen.Tok != token.VAR {
			continue
		}
		for _, spec := range gen.Specs {
			value, ok := spec.(*ast.ValueSpec)
			if !ok || len(value.Names) != 1 || value.Names[0].Name != "codeTable" || len(value.Values) != 1 {
				continue
			}
			lit, ok := value.Values[0].(*ast.CompositeLit)
			if !ok {
				continue
			}
			for _, elt := range lit.Elts {
				kv, ok := elt.(*ast.KeyValueExpr)
				if !ok {
					continue
				}
				if ident, ok := kv.Key.(*ast.Ident); ok {
					names = append(names, ident.Name)
				}
			}
		}
	}
	return names
}

func TestCodeKeysAreDistinctAndNamed(t *testing.T) {
	seen := make(map[string]Code)
	for _, code := range Codes() {
		key := code.Key()
		if strings.HasPrefix(key, "code.") {
			t.Fatalf("code %d has no named key: %q", uint16(code), key)
		}
		if other, dup := seen[key]; dup {
			t.Fatalf("codes %d and %d share the key %q", uint16(other), uint16(code), key)
		}
		seen[key] = code
	}
}

func TestOutOfSetCodeKeyPrintsItsNumber(t *testing.T) {
	if got := Code(999).Key(); got != "code.999" {
		t.Fatalf("Key of an out-of-set code = %q, want code.999", got)
	}
	if got := Code(0).Key(); got != "code.0" {
		t.Fatalf("Key of the zero code = %q, want code.0", got)
	}
}

func TestArgConstructorsKeepNameKindAndValue(t *testing.T) {
	cases := []struct {
		name  string
		arg   Arg
		want  string
		kind  ArgKind
		value any
	}{
		{"text", Text("Name", "x"), "Name", ArgText, "x"},
		{"count", Count(3), "Count", ArgCount, 3},
		{"ref", Ref("Channel", "123"), "Channel", ArgRef, "123"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if tc.arg.Name() != tc.want || tc.arg.Kind() != tc.kind || !sameValue(tc.arg.Value(), tc.value) {
				t.Fatalf("arg = %q %d %v, want %q %d %v", tc.arg.Name(), tc.arg.Kind(), tc.arg.Value(), tc.want, tc.kind, tc.value)
			}
		})
	}
}

func TestRenderNoticeInEachLanguage(t *testing.T) {
	cases := []struct {
		notice Notice
		en     string
		fr     string
	}{
		{
			Notice{Code: CodeSessionNotFound, Args: []Arg{Text("Name", "x")}},
			"no session named x",
			"session « x » introuvable",
		},
		{
			Notice{Code: CodeSessionExists, Args: []Arg{Text("Name", "x")}},
			"a session named x already exists",
			"une session nommée « x » existe déjà",
		},
		{
			Notice{Code: CodeUnknownAgent, Args: []Arg{Text("Name", "x")}},
			"unknown agent: x",
			"agent inconnu : x",
		},
		{
			Notice{Code: CodeSessionCreated, Args: []Arg{Text("Name", "x")}},
			"session x created",
			"session « x » créée",
		},
		{
			Notice{Code: CodeSessionClosed, Args: []Arg{Text("Name", "x")}},
			"session x closed",
			"session « x » fermée",
		},
		{
			Notice{Code: CodeUnexpected, Args: []Arg{Text("Detail", "boom")}},
			"unexpected error: boom",
			"erreur inattendue : boom",
		},
		{
			Notice{Code: CodeNodeMerged},
			"this node is folded into an umbrella; restore it with force to detach it",
			"ce nœud est replié dans un regroupement ; pour le détacher, restaurez-le en forçant l'opération",
		},
		{
			Notice{Code: CodeCompactNoThread},
			"context compaction unavailable: no turn has run yet, so there is nothing to compact",
			"compaction du contexte indisponible : aucun tour n'a encore été joué, il n'y a rien à compacter",
		},
		{
			Notice{Code: CodeCompactTimeoutInvalid},
			"context compaction unavailable: the compaction timeout must be a positive duration",
			"compaction du contexte indisponible : le délai de compaction doit être une durée positive",
		},
		{
			Notice{Code: CodeHealthSignedInAs, Args: []Arg{Text("Name", "bot")}},
			"signed in as bot",
			"connecté en tant que bot",
		},
		{
			Notice{Code: CodeHealthUnreachable, Args: []Arg{Text("Reason", "timeout")}},
			"unreachable: timeout",
			"injoignable : timeout",
		},
		{
			Notice{Code: CodeHealthEnvMissing, Args: []Arg{Text("Name", "TYPESAFE_API_KEY")}},
			"TYPESAFE_API_KEY is not set",
			"TYPESAFE_API_KEY absente de l'environnement",
		},
		{
			Notice{Code: CodeHealthRemedyRun, Args: []Arg{Text("Command", "alpha login")}},
			"run alpha login",
			"lancez alpha login",
		},
		{
			Notice{Code: CodeHealthRemedyEnvRestart, Args: []Arg{Text("Name", "TYPESAFE_API_KEY")}},
			"add TYPESAFE_API_KEY to the service environment, then run `herrscher service restart`",
			"ajoutez TYPESAFE_API_KEY à l'environnement du service, puis lancez `herrscher service restart`",
		},
		{
			Notice{Code: CodeSessionLimit, Args: []Arg{Count(1)}},
			"session limit reached: 1 session allowed; close one before creating another",
			"limite de sessions atteinte : 1 session autorisée ; fermez-en une avant d'en créer une autre",
		},
		{
			Notice{Code: CodeSessionLimit, Args: []Arg{Count(0)}},
			"session limit reached: 0 sessions allowed; close one before creating another",
			"limite de sessions atteinte : 0 session autorisée ; fermez-en une avant d'en créer une autre",
		},
		{
			Notice{Code: CodeSessionLimit, Args: []Arg{Count(4)}},
			"session limit reached: 4 sessions allowed; close one before creating another",
			"limite de sessions atteinte : 4 sessions autorisées ; fermez-en une avant d'en créer une autre",
		},
		{
			Notice{Code: CodeHeldNoticesLost, Args: []Arg{Count(1)}},
			"1 notice held by the quiet window could not be delivered",
			"1 notification retenue par la fenêtre silencieuse n'a pas pu être livrée",
		},
		{
			Notice{Code: CodeHeldNoticesLost, Args: []Arg{Count(3)}},
			"3 notices held by the quiet window could not be delivered",
			"3 notifications retenues par la fenêtre silencieuse n'ont pas pu être livrées",
		},
		{
			Notice{Code: CodeIssueTaskUndelivered, Args: []Arg{Text("Issue", "12"), Count(1)}},
			"task of issue 12 not delivered after 1 attempt, no session will be opened for it again",
			"Tâche de l'issue 12 non livrée après 1 essai, plus aucune session ne sera ouverte pour elle.",
		},
		{
			Notice{Code: CodeIssueTaskUndelivered, Args: []Arg{Text("Issue", "12"), Count(3)}},
			"task of issue 12 not delivered after 3 attempts, no session will be opened for it again",
			"Tâche de l'issue 12 non livrée après 3 essais, plus aucune session ne sera ouverte pour elle.",
		},
		{
			Notice{Code: CodeNoticesUndelivered, Args: []Arg{Count(1)}},
			"1 notice could not be delivered, the gateway's queue was full",
			"1 notification n'a pas pu être livrée, la file de la passerelle était pleine.",
		},
		{
			Notice{Code: CodeNoHome},
			"no home set; run `set home` first",
			"aucun accueil défini ; lancez d'abord `set home`",
		},
		{
			Notice{Code: CodeInvalidValue, Args: []Arg{Text("Field", "terminal_only"), Text("Value", "maybe")}},
			"invalid value maybe for terminal_only",
			"valeur invalide maybe pour terminal_only",
		},
		{
			Notice{Code: CodeSharedAgent, Args: []Arg{Text("Agent", "x")}},
			"session create with agent x cannot be shared: an agent needs a place of its own, and shared:true runs in the main checkout",
			"la session ne peut pas être créée avec l'agent « x » en partage : un agent a besoin d'un espace à lui, et shared:true la lance dans le dépôt principal",
		},
		{
			Notice{Code: CodeEntityNotFound, Args: []Arg{Text("Kind", "lead"), Text("Name", "x")}},
			"no lead named x",
			"lead « x » introuvable",
		},
		{
			Notice{Code: CodeEntityUnknown, Args: []Arg{Text("Kind", "backend"), Text("Name", "x")}},
			"unknown backend x",
			"valeur inconnue pour backend : « x »",
		},
		{
			Notice{Code: CodeScheduleNotFound, Args: []Arg{Text("Name", "x")}},
			"no schedule named x",
			"planification « x » introuvable",
		},
		{
			Notice{Code: CodeChannelKindUnder, Args: []Arg{Ref("Channel", "123"), Text("Kind", "voice"), List("Kinds", []string{"category", "forum"})}},
			"channel 123 is voice: under must be of kind category or forum (to run in an existing conversation, pass channel_id)",
			"le salon 123 est de type voice : « under » doit être de type category ou forum (pour lancer une session dans une conversation existante, passez channel_id)",
		},
		{
			Notice{Code: CodeChannelKindHome, Args: []Arg{Ref("Channel", "123"), Text("Kind", "voice"), List("Kinds", []string{"category", "forum"})}},
			"channel 123 is voice: home must be of kind category or forum",
			"le salon 123 est de type voice : l'accueil doit être de type category ou forum",
		},
		{
			Notice{Code: CodeInvalidValueHint, Args: []Arg{Text("Field", "terminal_only"), Text("Value", "maybe"), Text("Hint", "use true or false")}},
			"invalid value maybe for terminal_only: use true or false",
			"valeur invalide maybe pour terminal_only : use true or false",
		},
		{
			Notice{Code: CodeAgentNotFound, Args: []Arg{Text("Name", "x")}},
			"no agent x",
			"agent « x » introuvable",
		},
		{
			Notice{Code: CodeSessionCloseDirty, Args: []Arg{Text("Name", "x")}},
			"session x has uncommitted changes: commit them, or close it with force:true to discard them",
			"la session « x » a des changements non validés : validez-les, ou fermez-la avec force:true pour les abandonner",
		},
		{
			Notice{Code: CodeCompactInstructionRefused},
			"context compaction unavailable: this backend cannot take an instruction for a compaction",
			"compaction du contexte indisponible : ce fournisseur ne peut pas recevoir d'instruction de compaction",
		},
		{
			Notice{Code: CodeAccountFallback, Args: []Arg{Text("From", "a"), Text("To", "b")}},
			"the new session starts on b: a has no quota left",
			"la nouvelle session démarre sur b : a n'a plus de quota",
		},
		{
			Notice{Code: CodeAccountNoQuota, Args: []Arg{Text("Backend", "alpha"), Text("Account", "work")}},
			"no alpha account has quota left, the session keeps work",
			"aucun compte alpha n'a de quota disponible, la session garde work",
		},
		{
			Notice{Code: CodeAgentVendorDown, Args: []Arg{Text("Vendor", "alpha"), Text("Model", "gw-1")}},
			"the alpha provider is down, the new session starts on gw-1, the fallback model of its agent",
			"le fournisseur alpha est en panne, la nouvelle session démarre sur gw-1, le modèle de repli de son agent",
		},
		{
			Notice{Code: CodeAgentFallbackDown, Args: []Arg{Text("Vendor", "alpha"), Text("FallbackVendor", "beta")}},
			"the alpha provider is down and so is beta, the provider of the fallback model: the new session keeps the model of its agent",
			"le fournisseur alpha est en panne, et beta, celui du modèle de repli, aussi : la nouvelle session garde le modèle de son agent",
		},
		{
			Notice{Code: CodeAddressPlaintextRefused, Args: []Arg{Text("Address", "10.0.0.1:80")}},
			"plaintext connection to 10.0.0.1:80 refused: TLS is required outside loopback",
			"connexion en clair vers 10.0.0.1:80 refusée : le TLS est requis hors boucle locale",
		},
		{
			Notice{Code: CodeAgentExists, Args: []Arg{Text("Name", "x")}},
			"agent x already exists",
			"l'agent « x » existe déjà",
		},
		{
			Notice{Code: CodeAgentInvalidName, Args: []Arg{Text("Name", "x y")}},
			"invalid agent name x y",
			"nom d'agent invalide : x y",
		},
		{
			Notice{Code: CodeCompacted},
			"context compacted",
			"contexte compacté",
		},
		{
			Notice{Code: CodeCompactUnavailable, Args: []Arg{Text("Reason", "timeout")}},
			"context compaction unavailable: timeout",
			"compaction du contexte indisponible : timeout",
		},
		{
			Notice{Code: CodeExplicitCmdRefused},
			"an explicit cmd is refused under the gateway-only route policy: it bypasses the model catalog; select a model instead",
			"une commande explicite est refusée sous la politique de route « passerelle seule » : elle contourne le catalogue de modèles ; choisissez plutôt un modèle",
		},
		{
			Notice{Code: CodeHealthConnected},
			"connected",
			"connecté",
		},
		{
			Notice{Code: CodeHealthCredentialsRefused},
			"credentials refused",
			"identifiants refusés",
		},
		{
			Notice{Code: CodeHealthNotLoggedIn},
			"not logged in",
			"non connecté",
		},
		{
			Notice{Code: CodeHealthRateLimited},
			"rate limited",
			"limite de débit atteinte",
		},
		{
			Notice{Code: CodeModelRequired},
			"a model is required under the gateway-only route policy: without one the session would spawn on this machine's own backend login",
			"un modèle est requis sous la politique de route « passerelle seule » : sans modèle, la session se lancerait sur la connexion du backend propre à cette machine",
		},
		{
			Notice{Code: CodeNoHostRegistered},
			"no host is registered",
			"aucun hôte n'est enregistré",
		},
		{
			Notice{Code: CodeServiceControlUnavailable},
			"service control unavailable",
			"le contrôle du service n'est pas disponible",
		},
		{
			Notice{Code: CodeSettingInvalid, Args: []Arg{Text("Setting", "log_level"), Text("Value", "loud")}},
			"invalid value loud for setting log_level",
			"valeur invalide loud pour le réglage log_level",
		},
		{
			Notice{Code: CodeSettingMissing, Args: []Arg{Text("Settings", "a, b")}},
			"these settings must be set: a, b",
			"ces réglages doivent être définis : a, b",
		},
		{
			Notice{Code: CodeTurnInterrupted},
			"The last message got no reply, send it again if needed.",
			"Le dernier message est resté sans réponse, renvoyez-le si besoin.",
		},
		{
			Notice{Code: CodeResumeLost},
			"the earlier conversation could not be resumed, so this reply comes from a new session without its context",
			"l'historique précédent n'a pas pu être repris, cette réponse vient d'une session neuve sans son contexte",
		},
		{
			Notice{Code: CodeHealthRepoAccessUnreadable, Args: []Arg{Text("Repo", "acme/widgets"), Text("Reason", "timeout")}},
			"could not read the permission on acme/widgets: timeout",
			"impossible de lire la permission sur acme/widgets : timeout",
		},
		{
			Notice{Code: CodeProjectNotFound, Args: []Arg{Text("Name", "acme")}},
			"no project named acme",
			"aucun projet nommé acme",
		},
		{
			Notice{Code: CodeProjectExists, Args: []Arg{Text("Name", "acme")}},
			"a project named acme already exists",
			"un projet nommé acme existe déjà",
		},
		{
			Notice{Code: CodeProjectNoRepo, Args: []Arg{Text("Name", "acme")}},
			"the project acme has no repository, add one with `project repo-add acme <repo>`",
			"le projet acme n'a aucun dépôt, ajoutez-en un avec `project repo-add acme <dépôt>`",
		},
		{
			Notice{Code: CodeSessionProjectSet, Args: []Arg{Text("Name", "api"), Text("Project", "acme")}},
			"session api is now in project acme",
			"la session « api » est maintenant dans le projet « acme »",
		},
		{
			Notice{Code: CodeRepoNotInProject, Args: []Arg{Text("Repo", "api"), Text("Project", "acme")}},
			"the repository api does not belong to the project acme, add it with `project repo-add acme api`",
			"le dépôt api n'appartient pas au projet acme, ajoutez-le avec `project repo-add acme api`",
		},
		{
			Notice{Code: CodeRepoAmbiguous, Args: []Arg{Text("Project", "acme"), Text("Repos", "api, web")}},
			"the project acme has several repositories (api, web), choose one with --repo",
			"le projet acme a plusieurs dépôts (api, web), choisissez-en un avec --repo",
		},
		{
			Notice{Code: CodeRepoNotFound, Args: []Arg{Text("Name", "api")}},
			"no repository named api in the workspace",
			"aucun dépôt nommé api dans l'espace de travail",
		},
		{
			Notice{Code: CodeMCPSignInRequired, Args: []Arg{Text("Name", "notion"), Text("Command", "mcp connect notion")}},
			`turn suspended: MCP server "notion" must be signed in again; run "mcp connect notion" and the turn resumes on its own`,
			`tour suspendu : le serveur MCP « notion » doit être reconnecté ; lancez « mcp connect notion » et le tour reprend tout seul`,
		},
		{
			Notice{Code: CodeMCPSignInExpired, Args: []Arg{Text("Names", "notion, linear")}},
			`turn cancelled: MCP server "notion, linear" was not signed in again in time`,
			`tour annulé : le serveur MCP « notion, linear » n'a pas été reconnecté à temps`,
		},
		{
			Notice{Code: CodeTurnTokenCeiling, Args: []Arg{Text("Spent", "120000"), Text("Margin", "8000")}},
			"turn interrupted, token ceiling reached (120000 tokens this turn, margin 8000)",
			"tour interrompu, plafond de tokens atteint (120000 tokens sur ce tour, marge 8000)",
		},
		{
			Notice{Code: CodeConnectorSignIn, Args: []Arg{Text("Family", "family-c"), Text("Instance", "instance-1"), Text("Kind", "kind-x"), Text("Link", "https://a.test/x")}},
			"herrscher: the session asks to connect kind-x as the family-c instance-1, and you allowed it. Then sign in at https://a.test/x. The session never sees this link nor the token.",
			"herrscher : la session vous demande de brancher kind-x comme family-c instance-1, et vous l'avez permis. Puis connectez-vous sur https://a.test/x. La session ne voit ni ce lien ni le jeton.",
		},
		{
			Notice{Code: CodeConnectorSignInOAuth, Args: []Arg{Text("Family", "family-c"), Text("Instance", "instance-1"), Text("Kind", "kind-y"), Text("Link", "https://a.test/o")}},
			"herrscher: the session asks to connect kind-y as the family-c instance-1, and you allowed it. Then sign in at https://a.test/o: open it in a browser on the daemon's machine, or forward the loopback port of the redirect to the machine you open it on. The session never sees this link nor the token.",
			"herrscher : la session vous demande de brancher kind-y comme family-c instance-1, et vous l'avez permis. Puis connectez-vous sur https://a.test/o : ouvrez-le dans un navigateur sur la machine du démon, ou transférez le port de boucle de la redirection vers la machine où vous l'ouvrez. La session ne voit ni ce lien ni le jeton.",
		},
		{
			Notice{Code: CodeConnectorSignInLinkStays, Args: []Arg{Text("Family", "family-c"), Text("Instance", "instance-1")}},
			"herrscher: the sign in for the family-c instance-1 has ended, but the message that carried its link for you could not be removed, even on a second try. Delete it by hand.",
			"herrscher : la connexion du family-c instance-1 est finie, mais le message qui vous en donnait le lien n'a pas pu être retiré, même au second essai. Supprimez-le à la main.",
		},
		{
			Notice{Code: CodeConnectorReconnect, Args: []Arg{Text("Family", "family-c"), Text("Instance", "instance-1"), Text("Kind", "kind-x")}},
			"herrscher: the provider refused to renew the access of the family-c instance-1, so it must be signed in again. Run `herrscher family-c remove instance-1`, then `herrscher family-c add instance-1 --kind kind-x` in a terminal on the daemon's machine. The other instances are not affected.",
			"herrscher : le fournisseur a refusé de renouveler l'accès du family-c instance-1, il faut donc le reconnecter. Lancez `herrscher family-c remove instance-1`, puis `herrscher family-c add instance-1 --kind kind-x` dans un terminal sur la machine du démon. Les autres instances ne sont pas touchées.",
		},
		{
			Notice{Code: CodeMemoryRestored, Args: []Arg{Text("Key", "facts/x")}},
			"facts/x restored",
			"facts/x restauré",
		},
		{
			Notice{Code: CodeSkillApproved, Args: []Arg{Text("Key", "skills/x")}},
			"approved skills/x",
			"skills/x approuvé",
		},
		{
			Notice{Code: CodeSkillRevoked, Args: []Arg{Text("Key", "skills/x")}},
			"revoked skills/x (a promotion already made stands; unmake it with `memory unlink` and `memory restore`)",
			"skills/x révoqué (une promotion déjà faite reste ; défaites-la avec `memory unlink` puis `memory restore`)",
		},
		{
			Notice{Code: CodeUnknownApprovalMode, Args: []Arg{Text("Mode", "yolo"), List("Modes", []string{"ask", "accept-edits", "plan", "auto", "bypass", "strict"})}},
			"unknown approval mode yolo: ask, accept-edits, plan, auto, bypass or strict",
			"mode d'approbation inconnu yolo : ask, accept-edits, plan, auto, bypass ou strict",
		},
		{
			Notice{Code: CodeUnsupportedHomeType, Args: []Arg{Text("Type", "forum")}},
			"home type forum unsupported",
			"le type de salon d'accueil forum n'est pas pris en charge",
		},
		{
			Notice{Code: CodeSessionPRMerged, Args: []Arg{Text("Name", "alpha"), Text("Number", "12")}},
			"session alpha: pull request #12 was merged. To close the session and remove its worktree and branch, run: herrscher session end --name alpha",
			"session alpha : la pull request #12 a été fusionnée. Pour fermer la session et retirer son worktree et sa branche, lancez : herrscher session end --name alpha",
		},
		{
			Notice{Code: CodeSessionPRClosed, Args: []Arg{Text("Name", "alpha"), Text("Number", "12")}},
			"session alpha: pull request #12 was closed without merge. To close the session and remove its worktree and branch, run: herrscher session end --name alpha",
			"session alpha : la pull request #12 a été fermée sans fusion. Pour fermer la session et retirer son worktree et sa branche, lancez : herrscher session end --name alpha",
		},
		{
			Notice{Code: CodeSessionPrepareFailed, Args: []Arg{Text("Name", "alpha"), Text("Detail", "ssh timed out")}},
			"session alpha did not start: its remote host could not be prepared. ssh timed out",
			"la session alpha n'a pas démarré : son hôte distant n'a pas pu être préparé. ssh timed out",
		},
		{
			Notice{Code: CodeSessionLaunchFailed, Args: []Arg{Text("Name", "alpha"), Text("Detail", "no bridge binary")}},
			"session alpha did not start: its bridge could not be launched. no bridge binary",
			"la session alpha n'a pas démarré : son pont n'a pas pu être lancé. no bridge binary",
		},
		{
			Notice{Code: CodeSelfToolsRefused, Args: []Arg{Text("Subject", "run tests"), Text("Detail", "not allowed")}},
			"herrscher: the session asked for run tests, refused: not allowed",
			"herrscher : la session a demandé run tests, refusé : not allowed",
		},
		{
			Notice{Code: CodeSelfToolsRanAsked, Args: []Arg{Text("Subject", "run tests")}},
			"herrscher: the session ran run tests, allowed by the operator",
			"herrscher : la session a lancé run tests, accepté par l'opérateur",
		},
		{
			Notice{Code: CodeSelfToolsRanSteward, Args: []Arg{Text("Subject", "run tests")}},
			"herrscher: the session ran run tests as steward",
			"herrscher : la session a lancé run tests en tant que steward",
		},
		{
			Notice{Code: CodeSelfToolsRanDirect, Args: []Arg{Text("Subject", "run tests")}},
			"herrscher: the session ran run tests",
			"herrscher : la session a lancé run tests",
		},
		{
			Notice{Code: CodeSelfToolsFailedAsked, Args: []Arg{Text("Subject", "run tests"), Text("Detail", "exit 1")}},
			"herrscher: the session ran run tests, allowed by the operator, and it failed: exit 1",
			"herrscher : la session a lancé run tests, accepté par l'opérateur, et l'appel a échoué : exit 1",
		},
		{
			Notice{Code: CodeSelfToolsFailedSteward, Args: []Arg{Text("Subject", "run tests"), Text("Detail", "exit 1")}},
			"herrscher: the session ran run tests as steward, and it failed: exit 1",
			"herrscher : la session a lancé run tests en tant que steward, et l'appel a échoué : exit 1",
		},
		{
			Notice{Code: CodeSelfToolsFailedDirect, Args: []Arg{Text("Subject", "run tests"), Text("Detail", "exit 1")}},
			"herrscher: the session ran run tests, and it failed: exit 1",
			"herrscher : la session a lancé run tests, et l'appel a échoué : exit 1",
		},
		{
			Notice{Code: CodeDaemonEnvRequested, Args: []Arg{Text("Key", "HERRSCHER_TOKEN"), Text("Reason", "the sync needs it")}},
			"herrscher: the session asks you to set HERRSCHER_TOKEN in the daemon's settings file. Run `herrscher env set --key HERRSCHER_TOKEN --value …` in a terminal, then `herrscher service restart`. the sync needs it",
			"herrscher : la session vous demande de régler HERRSCHER_TOKEN dans le fichier de réglages du démon. Lancez `herrscher env set --key HERRSCHER_TOKEN --value …` dans un terminal, puis `herrscher service restart`. the sync needs it",
		},
		{
			Notice{Code: CodeConnectorLinkUnrecorded},
			"herrscher: the sign in link was sent to the operator, but its entry in the ledger of posts could not be written. It is withdrawn when this sign in ends, but not after a restart: check its conversation by hand if the sign in fails.",
			"herrscher : le lien de connexion a été envoyé à l'opérateur, mais son entrée dans le registre des messages n'a pas pu être écrite. Il sera retiré à la fin de cette connexion, mais pas après une relance : vérifiez sa conversation à la main si la connexion échoue.",
		},
		{
			Notice{Code: CodeOperatorLedgerUnreadable, Args: []Arg{Text("Family", "family-c")}},
			"herrscher: the ledger of posts for the operator of the family-c connector is unreadable, so its sign in is refused until it is checked. Nothing was repaired: check its conversations, then remove only the entry without a token.",
			"herrscher : le registre des messages pour l'opérateur du connecteur family-c est illisible, sa connexion est donc refusée tant qu'il n'est pas vérifié. Rien n'a été réparé : vérifiez ses conversations, puis supprimez seulement l'entrée sans jeton.",
		},
		{
			Notice{Code: CodeConnectorAddRequested, Args: []Arg{Text("Family", "family-c"), Text("Instance", "instance-1"), Text("Kind", "kind-x"), Text("Command", "herrscher family-c add instance-1 --kind kind-x")}},
			"herrscher: the session asks you to connect kind-x as the family-c instance-1. It needs a secret only you type, so run this in a terminal on the daemon's machine:\n```\nherrscher family-c add instance-1 --kind kind-x\n```",
			"herrscher : la session vous demande de brancher kind-x comme family-c instance-1. Il faut un secret que vous seul tapez, alors lancez ceci dans un terminal de la machine du démon :\n```\nherrscher family-c add instance-1 --kind kind-x\n```",
		},
		{
			Notice{Code: CodeDaemonRestartResumed},
			"herrscher: the daemon is back after the restart you asked for. Carry on with the task you were on.",
			"herrscher : le démon est revenu après la relance que vous avez demandée. Reprenez la tâche en cours.",
		},
		{
			Notice{Code: CodeSessionBannerWorktree, Args: []Arg{Text("Name", "alpha"), Text("Project", "proj"), Text("Repo", " (\"/w/proj\")"), Text("Path", "/w/wt"), Text("Branch", "session/alpha"), Text("Command", "alpha")}},
			"🚀 Session **alpha** ready.\n• Project: **proj** (\"/w/proj\")\n• Mode: isolated worktree\n• Worktree: /w/wt\n• Branch: session/alpha\n• Command: alpha",
			"🚀 Session **alpha** prête.\n• Projet : **proj** (\"/w/proj\")\n• Mode : arbre de travail isolé\n• Arbre de travail : /w/wt\n• Branche : session/alpha\n• Commande : alpha",
		},
		{
			Notice{Code: CodeSessionBannerWorktreeModel, Args: []Arg{Text("Name", "alpha"), Text("Project", "proj"), Text("Repo", " (\"/w/proj\")"), Text("Path", "/w/wt"), Text("Branch", "session/alpha"), Text("Command", "alpha"), Text("Model", "model-opus-5")}},
			"🚀 Session **alpha** ready.\n• Project: **proj** (\"/w/proj\")\n• Mode: isolated worktree\n• Worktree: /w/wt\n• Branch: session/alpha\n• Command: alpha\n• Model: model-opus-5",
			"🚀 Session **alpha** prête.\n• Projet : **proj** (\"/w/proj\")\n• Mode : arbre de travail isolé\n• Arbre de travail : /w/wt\n• Branche : session/alpha\n• Commande : alpha\n• Modèle : model-opus-5",
		},
		{
			Notice{Code: CodeSessionBannerShared, Args: []Arg{Text("Name", "alpha"), Text("Project", "(cwd)"), Text("Repo", ""), Text("Command", "alpha")}},
			"🚀 Session **alpha** ready.\n• Project: **(cwd)**\n• Mode: shared (main checkout)\n• Branch: none (runs on current branch)\n• Command: alpha",
			"🚀 Session **alpha** prête.\n• Projet : **(cwd)**\n• Mode : partagé (copie principale)\n• Branche : aucune (tourne sur la branche courante)\n• Commande : alpha",
		},
		{
			Notice{Code: CodeSessionBannerSharedModel, Args: []Arg{Text("Name", "alpha"), Text("Project", "(cwd)"), Text("Repo", ""), Text("Command", "alpha"), Text("Model", "model-opus-5")}},
			"🚀 Session **alpha** ready.\n• Project: **(cwd)**\n• Mode: shared (main checkout)\n• Branch: none (runs on current branch)\n• Command: alpha\n• Model: model-opus-5",
			"🚀 Session **alpha** prête.\n• Projet : **(cwd)**\n• Mode : partagé (copie principale)\n• Branche : aucune (tourne sur la branche courante)\n• Commande : alpha\n• Modèle : model-opus-5",
		},
		{
			Notice{Code: CodeSessionBannerNotGit, Args: []Arg{Text("Name", "alpha"), Text("Project", "(cwd)"), Text("Repo", ""), Text("Command", "alpha")}},
			"🚀 Session **alpha** ready.\n• Project: **(cwd)**\n• Mode: shared (not a git repo)\n• Command: alpha",
			"🚀 Session **alpha** prête.\n• Projet : **(cwd)**\n• Mode : partagé (pas un dépôt git)\n• Commande : alpha",
		},
		{
			Notice{Code: CodeSessionBannerNotGitModel, Args: []Arg{Text("Name", "alpha"), Text("Project", "(cwd)"), Text("Repo", ""), Text("Command", "alpha"), Text("Model", "model-opus-5")}},
			"🚀 Session **alpha** ready.\n• Project: **(cwd)**\n• Mode: shared (not a git repo)\n• Command: alpha\n• Model: model-opus-5",
			"🚀 Session **alpha** prête.\n• Projet : **(cwd)**\n• Mode : partagé (pas un dépôt git)\n• Commande : alpha\n• Modèle : model-opus-5",
		},
		{
			Notice{Code: CodeSessionBannerNoRepoWorktree, Args: []Arg{Text("Name", "alpha"), Text("Path", "/work/alpha"), Text("Branch", "session/alpha"), Text("Command", "alpha")}},
			"🚀 Session **alpha** ready.\n• Mode: isolated worktree\n• Worktree: /work/alpha\n• Branch: session/alpha\n• Command: alpha",
			"🚀 Session **alpha** prête.\n• Mode : arbre de travail isolé\n• Arbre de travail : /work/alpha\n• Branche : session/alpha\n• Commande : alpha",
		},
		{
			Notice{Code: CodeSessionBannerNoRepoWorktreeModel, Args: []Arg{Text("Name", "alpha"), Text("Path", "/work/alpha"), Text("Branch", "session/alpha"), Text("Command", "alpha"), Text("Model", "model-opus-5")}},
			"🚀 Session **alpha** ready.\n• Mode: isolated worktree\n• Worktree: /work/alpha\n• Branch: session/alpha\n• Command: alpha\n• Model: model-opus-5",
			"🚀 Session **alpha** prête.\n• Mode : arbre de travail isolé\n• Arbre de travail : /work/alpha\n• Branche : session/alpha\n• Commande : alpha\n• Modèle : model-opus-5",
		},
		{
			Notice{Code: CodeSessionBannerNoRepoShared, Args: []Arg{Text("Name", "alpha"), Text("Command", "alpha")}},
			"🚀 Session **alpha** ready.\n• Mode: shared (main checkout)\n• Branch: none (runs on current branch)\n• Command: alpha",
			"🚀 Session **alpha** prête.\n• Mode : partagé (copie principale)\n• Branche : aucune (tourne sur la branche courante)\n• Commande : alpha",
		},
		{
			Notice{Code: CodeSessionBannerNoRepoSharedModel, Args: []Arg{Text("Name", "alpha"), Text("Command", "alpha"), Text("Model", "model-opus-5")}},
			"🚀 Session **alpha** ready.\n• Mode: shared (main checkout)\n• Branch: none (runs on current branch)\n• Command: alpha\n• Model: model-opus-5",
			"🚀 Session **alpha** prête.\n• Mode : partagé (copie principale)\n• Branche : aucune (tourne sur la branche courante)\n• Commande : alpha\n• Modèle : model-opus-5",
		},
		{
			Notice{Code: CodeSessionBannerNoRepoNotGit, Args: []Arg{Text("Name", "alpha"), Text("Command", "alpha")}},
			"🚀 Session **alpha** ready.\n• Mode: shared (not a git repo)\n• Command: alpha",
			"🚀 Session **alpha** prête.\n• Mode : partagé (pas un dépôt git)\n• Commande : alpha",
		},
		{
			Notice{Code: CodeSessionBannerNoRepoNotGitModel, Args: []Arg{Text("Name", "alpha"), Text("Command", "alpha"), Text("Model", "model-opus-5")}},
			"🚀 Session **alpha** ready.\n• Mode: shared (not a git repo)\n• Command: alpha\n• Model: model-opus-5",
			"🚀 Session **alpha** prête.\n• Mode : partagé (pas un dépôt git)\n• Commande : alpha\n• Modèle : model-opus-5",
		},
		{
			Notice{Code: CodeSessionMCPProfile, Args: []Arg{Text("Role", "worker"), Text("Kept", "notion"), Text("Dropped", "linear")}},
			"Profile of role worker: loaded notion, left out linear.",
			"Profil du rôle worker : chargés notion, écartés linear.",
		},
		{
			Notice{Code: CodeSessionMCPProfileKeptNone, Args: []Arg{Text("Role", "worker"), Text("Dropped", "linear")}},
			"Profile of role worker: loaded none, left out linear.",
			"Profil du rôle worker : aucun chargé, écartés linear.",
		},
		{
			Notice{Code: CodeSessionMCPProfileDroppedNone, Args: []Arg{Text("Role", "worker"), Text("Kept", "notion")}},
			"Profile of role worker: loaded notion, left out none.",
			"Profil du rôle worker : chargés notion, aucun écarté.",
		},
		{
			Notice{Code: CodeSessionMCPProfileNone, Args: []Arg{Text("Role", "worker")}},
			"Profile of role worker: loaded none, left out none.",
			"Profil du rôle worker : aucun chargé, aucun écarté.",
		},
		{
			Notice{Code: CodeSessionBaseIgnored, Args: []Arg{Text("Ref", "\"main\"")}},
			"the requested base \"main\" was not applied: the session's branch or worktree already exists, or the directory is not a git repository, so no base is recorded for the session",
			"la base demandée \"main\" n'a pas été appliquée : la branche ou le worktree de la session existe déjà, ou le dossier n'est pas un dépôt git, donc aucune base n'est enregistrée pour la session",
		},
		{
			Notice{Code: CodeSessionBaseIgnoredShared, Args: []Arg{Text("Ref", "\"main\"")}},
			"the requested base \"main\" is ignored: the session is shared and has no worktree of its own, so no base is recorded for it",
			"la base demandée \"main\" est ignorée : la session est partagée et n'a pas de worktree propre, donc aucune base n'est enregistrée pour elle",
		},
		{
			Notice{Code: CodeSessionWorkdirGone, Args: []Arg{Text("Name", "alpha"), Text("Detail", "/work/alpha")}},
			"session alpha is paused and its bridge did not start (/work/alpha). Close it with force:true to remove it, or restore the folder and resume it.",
			"la session alpha est en pause et son pont n'a pas démarré (/work/alpha). Fermez-la avec force:true pour la supprimer, ou rétablissez le dossier puis reprenez-la.",
		},
		{
			Notice{Code: CodeConnectorNotice, Args: []Arg{Text("Text", "le jeton a expiré")}},
			"le jeton a expiré",
			"le jeton a expiré",
		},
		{
			Notice{Code: CodeConnectorWithdrawStuck, Args: []Arg{Text("Family", "family-c"), Text("Instance", "instance-1")}},
			"herrscher: the message of a reminder of the family-c connector (instance instance-1) could not be withdrawn after several attempts. It stays visible in your conversation: the reminder will not be posted again until its withdrawal succeeds, and the withdrawal is retried at each period.",
			"herrscher : le message d'un rappel du connecteur family-c (instance instance-1) n'a pas pu être retiré après plusieurs tentatives. Il reste visible dans votre conversation : le rappel ne sera pas reposté tant que son retrait n'aura pas réussi, et le retrait est réessayé à chaque période.",
		},
		{
			Notice{Code: CodeOperatorPostUndrawn, Args: []Arg{Text("Family", "family-c")}},
			"herrscher: a message for the operator of the family-c connector could not be withdrawn after repeated refusals. The old message stays visible in your conversation and the ledger no longer tracks it. Check that conversation by hand.",
			"herrscher : un message destiné à l'opérateur du connecteur family-c n'a pas pu être retiré après des refus répétés. L'ancien message reste visible dans votre conversation et le registre ne le suit plus. Vérifiez cette conversation à la main.",
		},
		{
			Notice{Code: CodeAccessRefused, Args: []Arg{Text("Reason", "la session est en lecture seule : demandez à l'opérateur de l'ouvrir")}},
			"la session est en lecture seule : demandez à l'opérateur de l'ouvrir",
			"la session est en lecture seule : demandez à l'opérateur de l'ouvrir",
		},
		{
			Notice{Code: CodeHealthInterfaceDeclaration},
			"the interface of this plugin is left out: its ui.json is not valid",
			"l'interface de ce plugin est écartée : son ui.json n'est pas valide",
		},
		{
			Notice{Code: CodeHealthInterfaceIcon},
			"the interface of this plugin is left out: one of its icons is not a checked icon of the plugin",
			"l'interface de ce plugin est écartée : une de ses icônes n'est pas une icône vérifiée du plugin",
		},
		{
			Notice{Code: CodeHealthInterfaceText},
			"the interface of this plugin is left out: one of its texts is missing from the plugin catalog",
			"l'interface de ce plugin est écartée : un de ses textes manque au catalogue du plugin",
		},
		{
			Notice{Code: CodeHealthInterfaceCatalog},
			"the interface of this plugin is left out: the plugin catalog is unreadable or too large",
			"l'interface de ce plugin est écartée : le catalogue du plugin est illisible ou trop lourd",
		},
		{
			Notice{Code: CodeHealthInterfaceVerb},
			"the interface of this plugin is left out: it uses a verb that is not declared or that it may not use",
			"l'interface de ce plugin est écartée : elle utilise un verbe qui n'est pas déclaré ou qu'elle ne peut pas utiliser",
		},
		{
			Notice{Code: CodeRequestNotWaiting, Args: []Arg{Text("Request", "abc123")}},
			"no request \"abc123\" is waiting: it may have been answered, or timed out",
			"aucune demande « abc123 » n'attend de réponse : elle a peut-être déjà reçu une réponse, ou le délai est passé",
		},
		{
			Notice{Code: CodeSessionNotCheckpointable, Args: []Arg{Text("Name", "api")}},
			`session "api" has no checkpoints: it runs in no worktree of its own, is a scratch session, or runs on another host`,
			"la session « api » n'a pas de points de contrôle : elle ne tourne dans aucun worktree propre, est un scratch ou tourne sur un autre hôte",
		},
		{
			Notice{Code: CodeChoiceRefused, Args: []Arg{Text("Name", "api")}},
			"the session \"api\" did not take this choice",
			"la session « api » n'a pas pris ce choix",
		},
		{
			Notice{Code: CodeApprovalPickMalformed, Args: []Arg{Text("Name", "api")}},
			"session \"api\" sent a malformed answer to a tool request",
			"la session « api » a envoyé une réponse mal formée à une demande d'outil",
		},
		{
			Notice{Code: CodeApprovalPickNotOwned, Args: []Arg{Text("Name", "api")}},
			"session \"api\" cannot answer this tool request: it belongs to another session",
			"la session « api » ne peut pas répondre à cette demande d'outil : elle appartient à une autre session",
		},
		{
			Notice{Code: CodeApproveAskUnauthenticated, Args: []Arg{Text("Name", "api")}},
			"the caller does not hold the approval token of session \"api\", so it cannot ask for an approval on its behalf",
			"l'appelant ne détient pas le jeton d'approbation de la session « api », il ne peut donc pas demander une approbation pour elle",
		},
		{
			Notice{Code: CodeMCPHeaderUnauthenticated, Args: []Arg{Text("Name", "api")}},
			"the caller does not hold the token of session \"api\", so it cannot read the MCP headers on its behalf",
			"l'appelant ne détient pas le jeton de la session « api », il ne peut donc pas lire les en-têtes MCP pour elle",
		},
		{
			Notice{Code: CodeMCPHeaderNotYours, Args: []Arg{Text("Name", "api")}},
			"the MCP server \"api\" is not signed in for this session, so it has no headers to give",
			"le serveur MCP « api » n'est pas connecté pour cette session, il n'a donc aucun en-tête à donner",
		},
		{
			Notice{Code: CodeMCPHeaderUnavailable, Args: []Arg{Text("Name", "api")}},
			"no header for the MCP server \"api\", its provider did not answer in time, try again later",
			"aucun en-tête pour le serveur MCP « api » : son fournisseur n'a pas répondu à temps, réessayez plus tard",
		},
		{
			Notice{Code: CodeMCPHeaderInsecure, Args: []Arg{Text("Name", "api")}},
			"the MCP server \"api\" is reached over plain HTTP, so no token is given to it, use an https address",
			"le serveur MCP « api » est joint en HTTP simple, il recevrait le jeton : aucun jeton ne lui est donné, utilisez une adresse https",
		},
		{
			Notice{Code: CodeAccountTokenRefused, Args: []Arg{Text("Name", "api"), Text("Command", "herrscher-setup")}},
			"the backend refused the token of connection \"api\", which has expired or was revoked, so the session did not start: recreate it with `herrscher-setup`, then run `herrscher connection add api --token`",
			"la session n'a pas démarré : le backend a refusé le jeton de la connexion « api » (expiré ou révoqué). Recréez-le avec `herrscher-setup`, puis lancez `herrscher connection add api --token`.",
		},
		{
			Notice{Code: CodeAccountTokenExhausted, Args: []Arg{Text("Name", "api")}},
			"the account of connection \"api\" has no quota left in its current window, so the session did not start: wait for the window to reset, or make another connection the default with `herrscher connection default <connection>`",
			"la session n'a pas démarré : le compte de la connexion « api » n'a plus de quota dans sa fenêtre en cours. Attendez la réinitialisation, ou faites d'une autre connexion la connexion par défaut avec `herrscher connection default <connexion>`.",
		},
		{
			Notice{Code: CodeHostOffline, Args: []Arg{Text("Host", "build-1")}},
			"the host \"build-1\" no longer answers, so its sessions cannot reach it until it is back: check its address and that it is powered on",
			"l'hôte « build-1 » ne répond plus : ses sessions ne peuvent pas l'atteindre tant qu'il n'est pas revenu. Vérifiez son adresse et qu'il est allumé.",
		},
		{
			Notice{Code: CodeQuotaLow, Args: []Arg{Text("Backend", "claude"), Text("Account", "work"), Text("Percent", "90")}},
			"the account \"work\" of claude has used 90% of its quota in the current window",
			"le compte « work » de claude a utilisé 90 % de son quota dans la fenêtre en cours",
		},
		{
			Notice{Code: CodeSkillPending, Args: []Arg{Text("Key", "release-notes")}},
			"the skill \"release-notes\" was learned and waits for your validation before it is shared",
			"la compétence « release-notes » a été apprise et attend votre validation avant d'être partagée",
		},
		{
			Notice{Code: CodeApprovalReminder, Args: []Arg{Text("Name", "api"), Text("Approval", "ap-7")}},
			"the approval ap-7 of session \"api\" still waits for an answer: answer it with approve allow or approve deny",
			"l'accord ap-7 de la session « api » attend toujours une réponse : répondez-y avec approve allow ou approve deny",
		},
		{
			Notice{Code: CodeMemoryCeiling, Args: []Arg{Text("Name", "api")}},
			"the process of session \"api\" was killed with SIGKILL after the kernel counted an out-of-memory kill in its cgroup, which sets no finite memory limit",
			"le process de la session « api » a été tué par SIGKILL après qu'un arrêt pour manque de mémoire a été compté dans sa cgroup, qui ne fixe pas de limite mémoire finie",
		},
		{
			Notice{Code: CodeMemoryCeilingLimit, Args: []Arg{Text("Name", "api"), Text("Limit", "1073741824")}},
			"the process of session \"api\" reached its memory limit of 1073741824 bytes and was killed with SIGKILL after the kernel counted an out-of-memory kill",
			"le process de la session « api » a atteint sa limite mémoire de 1073741824 octets et a été tué par SIGKILL après un arrêt pour manque de mémoire compté par le noyau",
		},
		{
			Notice{Code: CodeSessionChecksRed, Args: []Arg{Text("Name", "api"), Text("Number", "7")}},
			"the checks of pull request #7 of session \"api\" are failing",
			"les contrôles de la pull request n° 7 de la session « api » sont en échec",
		},
		{
			Notice{Code: CodeMCPImportTracked, Args: []Arg{Text("From", "mcp.json")}},
			"mcp.json is tracked by git: it may carry a command that runs at the next start. Read it, then run the import again with --trust-tracked",
			"mcp.json est suivi par git : il peut porter une commande exécutée au prochain lancement. Relisez-le, puis relancez l'import avec --trust-tracked",
		},
		{
			Notice{Code: CodeHostExists, Args: []Arg{Text("Name", "build1")}},
			"a host named \"build1\" already exists: choose another name, or remove it first",
			"un hôte nommé « build1 » existe déjà : choisissez un autre nom, ou supprimez-le d'abord",
		},
		{
			Notice{Code: CodeHostKeyMismatch, Args: []Arg{Text("Host", "build1")}},
			"the host key given for \"build1\" does not match the key it presents",
			"la clé d'hôte donnée pour « build1 » ne correspond pas à celle qu'il présente",
		},
		{
			Notice{Code: CodeHostKeyWeak, Args: []Arg{Text("Host", "build1")}},
			"the host key of \"build1\" is an RSA key too short to be trusted",
			"la clé d'hôte de « build1 » est une clé RSA trop courte pour être approuvée",
		},
		{
			Notice{Code: CodeHostProvisionFailed, Args: []Arg{Text("Host", "build1"), Text("Reason", "no source checkout")}},
			"the host \"build1\" could not be provisioned: no source checkout",
			"l'hôte « build1 » n'a pas pu être provisionné : no source checkout",
		},
		{
			Notice{Code: CodeHostKeyStoreFailed, Args: []Arg{Text("Path", "/home/me/known_hosts/build1.known_hosts"), Text("Reason", "no space left on device")}},
			"the host key could not be saved to \"/home/me/known_hosts/build1.known_hosts\": no space left on device, so the key was not trusted",
			"la clé d'hôte n'a pas pu être enregistrée dans « /home/me/known_hosts/build1.known_hosts » : no space left on device, la clé n'a donc pas été approuvée",
		},
		{
			Notice{Code: CodeHostRegisterFailed, Args: []Arg{Text("Host", "build1"), Text("Reason", "no space left on device")}},
			"the host \"build1\" could not be recorded: no space left on device",
			"l'hôte « build1 » n'a pas pu être inscrit : no space left on device",
		},
	}
	listed := make([]Code, 0, len(cases))
	for _, tc := range cases {
		listed = append(listed, tc.notice.Code)
	}
	assertSameCodes(t, Codes(), listed)
	renderer := NewRenderer()
	for _, tc := range cases {
		if got, err := renderer.Render(i18n.English, tc.notice); err != nil || got != tc.en {
			t.Fatalf("en %q = %q, %v; want %q", tc.notice.Code.Key(), got, err, tc.en)
		}
		if got, err := renderer.Render(i18n.French, tc.notice); err != nil || got != tc.fr {
			t.Fatalf("fr %q = %q, %v; want %q", tc.notice.Code.Key(), got, err, tc.fr)
		}
	}
}

func assertSameCodes(t *testing.T, want, got []Code) {
	t.Helper()
	wantSet := codeSet(want)
	gotSet := codeSet(got)
	for code := range wantSet {
		if !gotSet[code] {
			t.Errorf("code %s has no rendering case", code.Key())
		}
	}
	for code := range gotSet {
		if !wantSet[code] {
			t.Errorf("code %s has a rendering case but is not in Codes()", code.Key())
		}
	}
}

func codeSet(codes []Code) map[Code]bool {
	set := make(map[Code]bool, len(codes))
	for _, code := range codes {
		set[code] = true
	}
	return set
}

func TestRenderRefusesMalformedNotices(t *testing.T) {
	cases := []struct {
		name   string
		notice Notice
		want   error
	}{
		{"zero code", Notice{Args: []Arg{Text("Name", "x")}}, ErrUnknownCode},
		{"out-of-set code", Notice{Code: Code(999), Args: []Arg{Text("Name", "x")}}, ErrUnknownCode},
		{"zero arg", Notice{Code: CodeSessionNotFound, Args: []Arg{{}}}, ErrNoticeArgs},
		{"empty name", Notice{Code: CodeSessionNotFound, Args: []Arg{Text("", "x")}}, ErrNoticeArgs},
		{"named arg of no kind", Notice{Code: CodeSessionNotFound, Args: []Arg{{name: "Name"}}}, ErrNoticeArgs},
		{"name given twice", Notice{Code: CodeSessionNotFound, Args: []Arg{Text("Name", "a"), Text("Name", "b")}}, ErrNoticeArgs},
		{"missing arg", Notice{Code: CodeSessionNotFound}, ErrNoticeArgs},
		{"connector notice without text", Notice{Code: CodeConnectorNotice}, ErrNoticeArgs},
		{"connector notice with empty text", Notice{Code: CodeConnectorNotice, Args: []Arg{Text("Text", "")}}, ErrNoticeArgs},
		{"connector notice with text of a count", Notice{Code: CodeConnectorNotice, Args: []Arg{Count(2)}}, ErrNoticeArgs},
		{"withdraw stuck without instance", Notice{Code: CodeConnectorWithdrawStuck, Args: []Arg{Text("Family", "family-c")}}, ErrNoticeArgs},
		{"ledger undrawn with a count", Notice{Code: CodeOperatorPostUndrawn, Args: []Arg{Count(1)}}, ErrNoticeArgs},
		{"wrong name", Notice{Code: CodeSessionNotFound, Args: []Arg{Text("Nom", "x")}}, ErrNoticeArgs},
		{"extra arg", Notice{Code: CodeSessionNotFound, Args: []Arg{Text("Name", "x"), Text("Other", "y")}}, ErrNoticeArgs},
		{"count on a code without one", Notice{Code: CodeSessionNotFound, Args: []Arg{Count(2)}}, ErrNoticeArgs},
		{"access refused without reason", Notice{Code: CodeAccessRefused}, ErrNoticeArgs},
		{"access refused with empty reason", Notice{Code: CodeAccessRefused, Args: []Arg{Text("Reason", "")}}, ErrNoticeArgs},
		{"access refused with a reason too long", Notice{Code: CodeAccessRefused, Args: []Arg{Text("Reason", strings.Repeat("a", 1001))}}, ErrNoticeArgs},
		{"access refused with a count", Notice{Code: CodeAccessRefused, Args: []Arg{Count(2)}}, ErrNoticeArgs},
	}
	renderer := NewRenderer()
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			text, err := renderer.Render(i18n.English, tc.notice)
			if !errors.Is(err, tc.want) || text != "" {
				t.Fatalf("Render = %q, %v; want an error matching %v", text, err, tc.want)
			}
		})
	}
}

type noticedError struct {
	notice Notice
}

func (w noticedError) Error() string  { return "session gone" }
func (w noticedError) Notice() Notice { return w.notice }

func TestNoticeOfUsesTheNoticeErrorInTheChain(t *testing.T) {
	want := Notice{Code: CodeSessionNotFound, Args: []Arg{Text("Name", "x")}}
	err := fmt.Errorf("close: %w", noticedError{notice: want})
	got := NoticeOf(err)
	if got.Code != want.Code || !equalArgs(got.Args, want.Args) {
		t.Fatalf("NoticeOf = %+v, want %+v", got, want)
	}
}

func TestAccessRefusedKeepsItsNoticeThroughNoticeOf(t *testing.T) {
	reason := "the session is read-only: ask the operator to lift it"
	err := fmt.Errorf("send: %w", AccessRefused(reason))
	if err.Error() != "send: "+reason {
		t.Fatalf("Error = %q, want the reason after the wrapping", err.Error())
	}
	got := NoticeOf(err)
	if got.Code != CodeAccessRefused || !equalArgs(got.Args, []Arg{Text("Reason", reason)}) {
		t.Fatalf("NoticeOf = %+v, want CodeAccessRefused with the reason", got)
	}
	if !errors.Is(err, ErrAccessRefused) {
		t.Fatal("errors.Is does not match ErrAccessRefused through the wrapping")
	}
}

func TestAccessRefusedReasonReachesTheRendererAsItIs(t *testing.T) {
	reason := "the session is read-only: ask the operator to lift it"
	got, err := NewRenderer().Render(i18n.French, NoticeOf(AccessRefused(reason)))
	if err != nil || got != reason {
		t.Fatalf("Render = %q, %v; want the reason as the host wrote it", got, err)
	}
}

func TestNoticeOfFallsBackToUnexpected(t *testing.T) {
	got := NoticeOf(errors.New("disk full"))
	if got.Code != CodeUnexpected || !equalArgs(got.Args, []Arg{Text("Detail", "disk full")}) {
		t.Fatalf("NoticeOf plain error = %+v", got)
	}
}

func equalArgs(a, b []Arg) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func TestResultCarriesNoticeOrData(t *testing.T) {
	notice := Notice{Code: CodeSessionExists, Args: []Arg{Text("Name", "x")}}
	if got, ok := NoticeResult(notice).Notice(); !ok || got.Code != CodeSessionExists {
		t.Fatalf("notice result = %+v, %v", got, ok)
	}
	if NoticeResult(notice).Data() != nil {
		t.Fatal("a notice result carries no data")
	}
	if _, ok := DataResult(3).Notice(); ok {
		t.Fatal("a data result carries no notice")
	}
	if DataResult(3).Data() != 3 {
		t.Fatal("data result must return its data")
	}
	if _, ok := (Result{}).Notice(); ok || (Result{}).Data() != nil {
		t.Fatal("the zero result carries neither")
	}
	if DataResult(nil) != (Result{}) {
		t.Fatal("DataResult(nil) must equal the zero result")
	}
}

func TestCodeValuesAreFrozen(t *testing.T) {
	frozen := map[Code]uint16{
		CodeSessionNotFound:                  1,
		CodeSessionExists:                    2,
		CodeUnknownAgent:                     3,
		CodeSessionCreated:                   4,
		CodeSessionClosed:                    5,
		CodeUnexpected:                       6,
		CodeSettingInvalid:                   7,
		CodeSettingMissing:                   8,
		CodeNodeMerged:                       9,
		CodeCompactUnavailable:               10,
		CodeCompacted:                        11,
		CodeAddressPlaintextRefused:          12,
		CodeCompactTimeoutInvalid:            13,
		CodeCompactInstructionRefused:        14,
		CodeCompactNoThread:                  15,
		CodeSessionLimit:                     16,
		CodeNoHome:                           17,
		CodeNoHostRegistered:                 18,
		CodeServiceControlUnavailable:        19,
		CodeModelRequired:                    20,
		CodeExplicitCmdRefused:               21,
		CodeInvalidValue:                     22,
		CodeSharedAgent:                      23,
		CodeUnknownApprovalMode:              24,
		CodeAgentExists:                      25,
		CodeAgentInvalidName:                 26,
		CodeAgentNotFound:                    27,
		CodeUnsupportedHomeType:              28,
		CodeEntityNotFound:                   29,
		CodeEntityUnknown:                    30,
		CodeScheduleNotFound:                 31,
		CodeChannelKindUnder:                 32,
		CodeChannelKindHome:                  33,
		CodeInvalidValueHint:                 34,
		CodeSessionCloseDirty:                35,
		CodeHealthConnected:                  36,
		CodeHealthSignedInAs:                 37,
		CodeHealthNotLoggedIn:                38,
		CodeHealthRateLimited:                39,
		CodeHealthCredentialsRefused:         40,
		CodeHealthUnreachable:                41,
		CodeHealthEnvMissing:                 42,
		CodeHealthRemedyRun:                  43,
		CodeHealthRemedyEnvRestart:           44,
		CodeAccountFallback:                  45,
		CodeAccountNoQuota:                   46,
		CodeTurnInterrupted:                  47,
		CodeResumeLost:                       48,
		CodeHealthRepoAccessUnreadable:       49,
		CodeProjectNotFound:                  50,
		CodeProjectExists:                    51,
		CodeRepoNotInProject:                 52,
		CodeRepoAmbiguous:                    53,
		CodeRepoNotFound:                     54,
		CodeMCPSignInRequired:                55,
		CodeMCPSignInExpired:                 56,
		CodeTurnTokenCeiling:                 57,
		CodeConnectorSignIn:                  58,
		CodeConnectorSignInOAuth:             59,
		CodeConnectorSignInLinkStays:         60,
		CodeConnectorReconnect:               61,
		CodeSessionPRMerged:                  62,
		CodeSessionPRClosed:                  63,
		CodeSessionPrepareFailed:             64,
		CodeSessionLaunchFailed:              65,
		CodeSelfToolsRefused:                 66,
		CodeSelfToolsRanAsked:                67,
		CodeSelfToolsRanSteward:              68,
		CodeSelfToolsRanDirect:               69,
		CodeSelfToolsFailedAsked:             70,
		CodeSelfToolsFailedSteward:           71,
		CodeSelfToolsFailedDirect:            72,
		CodeDaemonEnvRequested:               73,
		CodeConnectorLinkUnrecorded:          74,
		CodeOperatorLedgerUnreadable:         75,
		CodeConnectorAddRequested:            76,
		CodeDaemonRestartResumed:             77,
		CodeSessionBannerWorktree:            78,
		CodeSessionBannerWorktreeModel:       79,
		CodeSessionBannerShared:              80,
		CodeSessionBannerSharedModel:         81,
		CodeSessionBannerNotGit:              82,
		CodeSessionBannerNotGitModel:         83,
		CodeSessionMCPProfile:                84,
		CodeSessionMCPProfileKeptNone:        85,
		CodeSessionMCPProfileDroppedNone:     86,
		CodeSessionMCPProfileNone:            87,
		CodeSessionBaseIgnored:               88,
		CodeSessionBaseIgnoredShared:         89,
		CodeSessionWorkdirGone:               90,
		CodeSessionBannerNoRepoWorktree:      91,
		CodeSessionBannerNoRepoWorktreeModel: 92,
		CodeSessionBannerNoRepoShared:        93,
		CodeSessionBannerNoRepoSharedModel:   94,
		CodeSessionBannerNoRepoNotGit:        95,
		CodeSessionBannerNoRepoNotGitModel:   96,
		CodeConnectorNotice:                  97,
		CodeConnectorWithdrawStuck:           98,
		CodeOperatorPostUndrawn:              99,
		CodeMemoryRestored:                   100,
		CodeSkillApproved:                    101,
		CodeSkillRevoked:                     102,
		CodeProjectNoRepo:                    103,
		CodeSessionProjectSet:                104,
		CodeAccessRefused:                    105,
		CodeAgentVendorDown:                  106,
		CodeAgentFallbackDown:                107,
		CodeHealthInterfaceDeclaration:       108,
		CodeHealthInterfaceIcon:              109,
		CodeHealthInterfaceText:              110,
		CodeHealthInterfaceCatalog:           111,
		CodeHealthInterfaceVerb:              112,
		CodeRequestNotWaiting:                113,
		CodeChoiceRefused:                    114,
		CodeSessionNotCheckpointable:         115,
		CodeApprovalPickMalformed:            116,
		CodeApprovalPickNotOwned:             117,
		CodeApproveAskUnauthenticated:        118,
		CodeMCPHeaderUnauthenticated:         119,
		CodeMCPHeaderNotYours:                120,
		CodeMCPHeaderUnavailable:             121,
		CodeMCPHeaderInsecure:                122,
		CodeAccountTokenRefused:              123,
		CodeAccountTokenExhausted:            124,
		CodeHostOffline:                      125,
		CodeQuotaLow:                         126,
		CodeSkillPending:                     127,
		CodeSessionChecksRed:                 128,
		CodeMCPImportTracked:                 129,
		CodeApprovalReminder:                 130,
		CodeMemoryCeiling:                    131,
		CodeMemoryCeilingLimit:               132,
		CodeHeldNoticesLost:                  133,
		CodeIssueTaskUndelivered:             134,
		CodeNoticesUndelivered:               135,
		CodeHostExists:                       136,
		CodeHostKeyMismatch:                  137,
		CodeHostProvisionFailed:              138,
		CodeHostKeyStoreFailed:               139,
		CodeHostRegisterFailed:               140,
		CodeHostKeyWeak:                      141,
	}
	if len(frozen) != len(Codes()) {
		t.Fatalf("%d codes frozen, %d listed: every code needs its frozen value", len(frozen), len(Codes()))
	}
	for code, value := range frozen {
		if uint16(code) != value {
			t.Errorf("%s = %d, frozen at %d: a code value is part of the wire and must not move", code.Key(), uint16(code), value)
		}
	}
	owner := make(map[uint16]Code, len(frozen))
	for code, value := range frozen {
		if other, shared := owner[value]; shared {
			t.Errorf("%s and %s share the frozen value %d: each code needs its own", code.Key(), other.Key(), value)
		}
		owner[value] = code
	}
}

func TestConnectorNoticeTextIsBoundedInCharacters(t *testing.T) {
	renderer := NewRenderer()
	fits := strings.Repeat("é", maxConnectorNoticeText)
	if got, err := renderer.Render(i18n.English, Notice{Code: CodeConnectorNotice, Args: []Arg{Text("Text", fits)}}); err != nil || got != fits {
		t.Fatalf("text of %d characters: %v, want it rendered as it is", maxConnectorNoticeText, err)
	}
	tooLong := fits + "é"
	if _, err := renderer.Render(i18n.English, Notice{Code: CodeConnectorNotice, Args: []Arg{Text("Text", tooLong)}}); !errors.Is(err, ErrNoticeArgs) {
		t.Fatalf("text of %d characters: err = %v, want ErrNoticeArgs", maxConnectorNoticeText+1, err)
	}
}
