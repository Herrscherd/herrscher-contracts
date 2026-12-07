package i18n

import (
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"maps"
	"math"
	"slices"
	"strings"
	"sync"
	"text/template/parse"

	goi18n "github.com/nicksnyder/go-i18n/v2/i18n"
	goi18ntemplate "github.com/nicksnyder/go-i18n/v2/i18n/template"
	"golang.org/x/text/language"

	"github.com/Herrscherd/herrscher-contracts/i18n/internal/catalogfile"
)

// ErrDuplicateKey is returned by NewCatalog when a key is defined twice across the sources.
var ErrDuplicateKey = catalogfile.ErrDuplicateKey

// ErrParamType is returned by Message when a param is not a scalar: a nil value, a pointer, a slice, a map, a struct or a func would be rendered as text such as "<nil>" or "[]".
var ErrParamType = errors.New("param type not supported")

const (
	countParam    = "Count"
	maxRemembered = 1024
)

// Catalog renders messages in the supported languages.
type Catalog struct {
	localizers map[Language]*goi18n.Localizer
	logger     *slog.Logger
	mu         sync.Mutex
	warned     map[warning]struct{}
}

type warning struct {
	lang   Language
	key    string
	absent bool
}

// NewCatalog builds a catalog from the sources of a catalog, each a file system whose root holds one go-i18n JSON file per language, named by its BCP 47 tag (en.json, fr.json).
func NewCatalog(logger *slog.Logger, sources ...fs.FS) (*Catalog, error) {
	byLanguage, err := catalogfile.Read(sources, languageOfFile)
	if err != nil {
		return nil, err
	}
	err = checkTemplates(byLanguage)
	if err != nil {
		return nil, err
	}
	bundle := goi18n.NewBundle(language.Und)
	localizers := make(map[Language]*goi18n.Localizer, len(Languages()))
	for _, lang := range Languages() {
		if err = bundle.AddMessages(language.Make(lang.bcp47()), slices.Collect(maps.Values(byLanguage[lang]))...); err != nil {
			return nil, fmt.Errorf("add messages in %s: %w", lang, err)
		}
		localizers[lang] = goi18n.NewLocalizer(bundle, lang.bcp47())
	}
	if logger == nil {
		logger = slog.Default()
	}
	return &Catalog{localizers: localizers, logger: logger, warned: make(map[warning]struct{})}, nil
}

func languageOfFile(name string) (Language, error) {
	return ParseLanguage(strings.TrimSuffix(name, ".json"))
}

func checkTemplates(byLanguage map[Language]map[string]*goi18n.Message) error {
	for _, lang := range Languages() {
		for _, key := range slices.Sorted(maps.Keys(byLanguage[lang])) {
			if err := parseMessage(byLanguage[lang][key]); err != nil {
				return fmt.Errorf("message %q in %s: %w", key, lang, err)
			}
		}
	}
	return nil
}

func parseMessage(message *goi18n.Message) error {
	for _, text := range []string{message.Zero, message.One, message.Two, message.Few, message.Many, message.Other} {
		if _, err := parse.Parse(message.ID, text, message.LeftDelim, message.RightDelim); err != nil {
			return err
		}
	}
	return nil
}

// Has reports whether key is defined in English, the language every message falls back to.
func (c *Catalog) Has(key string) bool {
	_, err := c.render(English, key, nil)
	return !isMissing(err)
}

// Message renders the text of key in lang.
func (c *Catalog) Message(lang Language, key string, params map[string]any) (string, error) {
	if err := refuseNonScalarParams(params); err != nil {
		return "", err
	}
	normalized, err := normalizeCount(params)
	if err != nil {
		return "", err
	}
	text, err := c.render(lang, key, normalized)
	if err == nil {
		return text, nil
	}
	if !isMissing(err) {
		return "", err
	}
	if lang != English {
		c.noteFallback(lang, key)
		text, err = c.render(English, key, normalized)
		if err == nil {
			return text, nil
		}
		if !isMissing(err) {
			return "", err
		}
	}
	c.noteAbsent(lang, key)
	return key, nil
}

func refuseNonScalarParams(params map[string]any) error {
	for _, name := range slices.Sorted(maps.Keys(params)) {
		if !isScalar(params[name]) {
			return fmt.Errorf("param %q of type %T: %w", name, params[name], ErrParamType)
		}
	}
	return nil
}

func normalizeCount(params map[string]any) (map[string]any, error) {
	count, found := params[countParam]
	if !found {
		return params, nil
	}
	converted, err := countValue(count)
	if err != nil {
		return nil, err
	}
	normalized := maps.Clone(params)
	normalized[countParam] = converted
	return normalized, nil
}

func countValue(count any) (any, error) {
	switch value := count.(type) {
	case int, int8, int16, int32, int64, string:
		return value, nil
	case uint:
		return unsignedCount(uint64(value))
	case uint8:
		return unsignedCount(uint64(value))
	case uint16:
		return unsignedCount(uint64(value))
	case uint32:
		return unsignedCount(uint64(value))
	case uint64:
		return unsignedCount(value)
	default:
		return nil, fmt.Errorf("param %q of type %T: %w", countParam, count, ErrParamType)
	}
}

func unsignedCount(count uint64) (any, error) {
	if count > math.MaxInt64 {
		return nil, fmt.Errorf("param %q value %d exceeds %d: %w", countParam, count, int64(math.MaxInt64), ErrParamType)
	}
	return int64(count), nil
}

func isScalar(value any) bool {
	switch value.(type) {
	case string, bool,
		int, int8, int16, int32, int64,
		uint, uint8, uint16, uint32, uint64,
		float32, float64:
		return true
	default:
		return false
	}
}

func (c *Catalog) render(lang Language, key string, params map[string]any) (string, error) {
	localizer, found := c.localizers[lang]
	if !found {
		return "", fmt.Errorf("language %d: %w", uint8(lang), ErrUnsupportedLanguage)
	}
	text, err := localizer.Localize(&goi18n.LocalizeConfig{
		MessageID:      key,
		TemplateData:   params,
		PluralCount:    params[countParam],
		TemplateParser: &goi18ntemplate.TextParser{Option: "missingkey=error"},
	})
	if err != nil {
		return "", fmt.Errorf("render %q: %w", key, err)
	}
	return text, nil
}

func isMissing(err error) bool {
	_, missing := errors.AsType[*goi18n.MessageNotFoundErr](err)
	return missing
}

func (c *Catalog) noteFallback(lang Language, key string) {
	if c.firstWarning(warning{lang: lang, key: key}) {
		c.logger.Warn("message missing in language, using English", "lang", lang.String(), "key", key)
	}
}

func (c *Catalog) noteAbsent(lang Language, key string) {
	if c.firstWarning(warning{lang: lang, key: key, absent: true}) {
		c.logger.Warn("message missing from the catalog, returning its key", "lang", lang.String(), "key", key)
	}
}

func (c *Catalog) firstWarning(entry warning) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	if _, seen := c.warned[entry]; seen {
		return false
	}
	if len(c.warned) < maxRemembered {
		c.warned[entry] = struct{}{}
	}
	return true
}
