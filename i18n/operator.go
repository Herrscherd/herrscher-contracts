package i18n

import "log/slog"

// EnvVar names the environment variable that carries the operator language to the gateways and the plugins.
const EnvVar = "HERRSCHER_LANG"

// OperatorLanguage reads the operator language from raw, the value of EnvVar: English when raw is empty, and English with a warning on log when raw names no supported language.
func OperatorLanguage(raw string, log *slog.Logger) Language {
	if raw == "" {
		return English
	}
	lang, err := ParseLanguage(raw)
	if err != nil {
		log.Warn("HERRSCHER_LANG is not a supported language, the gateway's texts stay in English", "value", raw, "err", err)
		return English
	}
	return lang
}
