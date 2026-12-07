package contracts

import (
	"net/url"
	"slices"
)

const reservedParamName = "json"

// ReservedOperations are the operation names the host keeps for the verbs it gives every family itself: an operation never takes one, so it never shadows them.
func ReservedOperations() []string {
	return []string{"list", "log", "grant", "remove", "add", "usage", "prune"}
}

// ReservedSettings are the setting keys the host keeps for the flags of the add verb of every family: a setting never takes one, so it never shadows them.
func ReservedSettings() []string {
	return []string{"name", "kind", "folders", "agents", reservedParamName}
}

// Validate checks the declaration, and returns the first fault as a [*ConnectorDeclarationError]: a family, kind, operation, parameter or setting name that is not a connector word or is declared twice, a missing help key or function, an effect or a role outside its closed set, an operation without exactly one required target, a write without a required scoped path, a read with a local source, a sink without a stream, a size cap that does not match the streams and sources declared or that passes its ceiling, a kind whose sign in does not match its settings, a proposable operation that does not write, and an occupation window whose bounds are not values of the operation.
func (c *Connector) Validate() error {
	if !validConnectorWord(c.family) {
		return &ConnectorDeclarationError{Err: ErrInvalidConnectorWord}
	}
	if c.build == nil {
		return &ConnectorDeclarationError{Err: ErrMissingRun}
	}
	if len(c.unbound) > 0 {
		return &ConnectorDeclarationError{Operation: c.unbound[0], Err: ErrMissingRun}
	}
	if err := validateKinds(c.kinds); err != nil {
		return err
	}
	seen := make(map[string]bool, len(c.operations))
	for index := range c.operations {
		spec := &c.operations[index]
		if seen[spec.Name] {
			return &ConnectorDeclarationError{Operation: spec.Name, Err: ErrDuplicateDeclaration}
		}
		seen[spec.Name] = true
		if err := spec.validate(); err != nil {
			return &ConnectorDeclarationError{Operation: spec.Name, Err: err}
		}
		if param, err := spec.validateParams(); err != nil {
			return &ConnectorDeclarationError{Operation: spec.Name, Param: param, Err: err}
		}
		if err := spec.validateOccupations(); err != nil {
			return &ConnectorDeclarationError{Operation: spec.Name, Err: err}
		}
	}
	return nil
}

func (s *OperationSpec) validateOccupations() error {
	if s.Occupations == nil {
		return nil
	}
	for _, name := range []string{s.Occupations.From, s.Occupations.To} {
		if !s.declaresValue(name) {
			return ErrOccupationWindow
		}
	}
	return nil
}

func (s *OperationSpec) declaresValue(name string) bool {
	return slices.ContainsFunc(s.Params, func(param OperationParam) bool {
		return param.Name == name && param.Role == ParamValue
	})
}

// ValidateFamily checks the family of a connector the host is about to register: a connector word, none of the host's own verb families in reserved (session, agent, approve, schedule, memory and every other family the host registers), and none of the families in registered, those of the connectors registered before it.
func ValidateFamily(family string, reserved, registered []string) error {
	switch {
	case !validConnectorWord(family):
		return ErrInvalidConnectorWord
	case slices.Contains(reserved, family):
		return ErrReservedFamily
	case slices.Contains(registered, family):
		return ErrFamilyTaken
	}
	return nil
}

func (s *OperationSpec) validate() error {
	switch {
	case !validConnectorWord(s.Name):
		return ErrInvalidConnectorWord
	case slices.Contains(ReservedOperations(), s.Name):
		return ErrReservedOperation
	case s.Help == "":
		return ErrMissingHelp
	case s.Effect < EffectRead || s.Effect > EffectAdmin:
		return ErrUnknownEffect
	case s.Proposable && s.Effect != EffectWrite:
		return ErrProposableEffect
	case s.MaxDataBytes < 0:
		return ErrInvalidDataCap
	case s.MaxBytes > MaxOperationBytes || s.MaxDataBytes > MaxOperationDataBytes:
		return ErrSizeCapTooLarge
	}
	counts := s.roleCounts()
	switch {
	case counts[ParamTarget] != 1 || !s.required(ParamTarget):
		return ErrTargetCount
	case s.Effect == EffectWrite && !s.required(ParamScopedPath):
		return ErrWriteWithoutScopedPath
	case s.Effect == EffectRead && counts[ParamLocalSource] > 0:
		return ErrReadWithLocalSource
	case counts[ParamLocalSink] > 1 || (counts[ParamLocalSink] == 1 && !s.Stream):
		return ErrSinkWithoutStream
	case (s.MaxBytes > 0) != (s.Stream || counts[ParamLocalSource] > 0):
		return ErrMissingSizeCap
	}
	return nil
}

func (s *OperationSpec) validateParams() (string, error) {
	names := make(map[string]bool, len(s.Params))
	for index := range s.Params {
		param := &s.Params[index]
		switch {
		case !validConnectorWord(param.Name):
			return param.Name, ErrInvalidConnectorWord
		case param.Name == reservedParamName:
			return param.Name, ErrReservedParam
		case names[param.Name]:
			return param.Name, ErrDuplicateDeclaration
		case param.Help == "":
			return param.Name, ErrMissingHelp
		case param.Role < ParamTarget || param.Role > ParamValue:
			return param.Name, ErrUnknownParamRole
		}
		names[param.Name] = true
	}
	return "", nil
}

func (s *OperationSpec) roleCounts() map[ParamRole]int {
	counts := make(map[ParamRole]int, len(s.Params))
	for index := range s.Params {
		counts[s.Params[index].Role]++
	}
	return counts
}

func (s *OperationSpec) required(role ParamRole) bool {
	for index := range s.Params {
		if s.Params[index].Role == role && s.Params[index].Required {
			return true
		}
	}
	return false
}

func validateKinds(kinds []ConnectorKind) error {
	if len(kinds) == 0 {
		return &ConnectorDeclarationError{Err: ErrNoConnectorKind}
	}
	seen := make(map[string]bool, len(kinds))
	for index := range kinds {
		kind := &kinds[index]
		if seen[kind.Name] {
			return &ConnectorDeclarationError{Kind: kind.Name, Err: ErrDuplicateDeclaration}
		}
		seen[kind.Name] = true
		if err := kind.validate(); err != nil {
			return &ConnectorDeclarationError{Kind: kind.Name, Err: err}
		}
	}
	return nil
}

func (k *ConnectorKind) validate() error {
	switch {
	case !validConnectorWord(k.Name):
		return ErrInvalidConnectorWord
	case k.Help == "":
		return ErrMissingHelp
	}
	keys := make(map[string]bool, len(k.Settings))
	secrets := 0
	for index := range k.Settings {
		setting := &k.Settings[index]
		switch {
		case !validConnectorWord(setting.Key):
			return ErrInvalidConnectorWord
		case slices.Contains(ReservedSettings(), setting.Key):
			return ErrReservedSetting
		case keys[setting.Key]:
			return ErrDuplicateDeclaration
		case setting.Help == "":
			return ErrMissingHelp
		case setting.Key == ConnectorAccessToken:
			return ErrSignInMismatch
		case setting.SignInOnly && (!setting.Secret || k.SignIn != SignInInteractive):
			return ErrSignInMismatch
		}
		keys[setting.Key] = true
		if setting.Secret {
			secrets++
		}
	}
	if !k.signInMatches(secrets) || (k.Linked && (k.SignIn != SignInInteractive || secrets > 0)) {
		return ErrSignInMismatch
	}
	return nil
}

func (k *ConnectorKind) clientIDMatches() bool {
	if k.OAuth.ClientIDSetting == "" {
		return k.OAuth.ClientID != ""
	}
	if k.OAuth.ClientID != "" {
		return false
	}
	for index := range k.Settings {
		if k.Settings[index].Key == k.OAuth.ClientIDSetting {
			return k.Settings[index].Required && !k.Settings[index].Secret
		}
	}
	return false
}

func (k *ConnectorKind) signInMatches(secrets int) bool {
	endpointSet := k.OAuth.AuthURL != "" || k.OAuth.TokenURL != "" || k.OAuth.ClientID != "" || k.OAuth.ClientIDSetting != "" || k.OAuth.PublicClientSecret != "" || k.OAuth.RevocationURL != "" || len(k.OAuth.Scopes) > 0
	interactiveSet := k.Interactive != nil
	switch k.SignIn {
	case SignInNone:
		return secrets == 0 && !endpointSet && !interactiveSet
	case SignInKeys:
		return secrets > 0 && !endpointSet && !interactiveSet
	case SignInOAuth:
		return httpsURL(k.OAuth.AuthURL) && httpsURL(k.OAuth.TokenURL) && revocationMatches(k.OAuth.RevocationURL) && k.clientIDMatches() && !interactiveSet
	case SignInInteractive:
		return !endpointSet && interactiveSet
	}
	return false
}

func revocationMatches(raw string) bool {
	return raw == "" || httpsURL(raw)
}

func httpsURL(raw string) bool {
	parsed, err := url.Parse(raw)
	return err == nil && parsed.Scheme == "https" && parsed.Host != ""
}
