package i18n

import "log/slog"

// OperatorLanguageEnv names the environment variable that carries the operator language to the gateways and the plugins.
const OperatorLanguageEnv = "HERRSCHER_LANG"

// OperatorLanguage reads the operator language from raw, the value of OperatorLanguageEnv: English when raw is empty, and English with a warning on log when raw names no supported language.
func OperatorLanguage(raw string, log *slog.Logger) Language {
	if raw == "" {
		return English
	}
	lang, err := ParseLanguage(raw)
	if err != nil {
		log.Warn(OperatorLanguageEnv+" is not a supported language, the texts stay in English", "value", raw, "err", err)
		return English
	}
	return lang
}
