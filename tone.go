package contracts

// Tone is the emphasis of an element.
type Tone string

// The tones a client draws, ToneDefault being the zero value.
const (
	ToneDefault Tone = ""
	ToneInfo    Tone = "info"
	ToneSuccess Tone = "success"
	ToneWarning Tone = "warning"
	ToneDanger  Tone = "danger"
)

// Tones lists every tone, in declaration order.
func Tones() []Tone {
	return []Tone{ToneDefault, ToneInfo, ToneSuccess, ToneWarning, ToneDanger}
}
