package contracts

import (
	"errors"
)

// NoticeError is an error that reaches a human.
type NoticeError interface {
	error
	Notice() Notice
}

// NoticeOf returns the notice an error stands for: the notice of the first NoticeError in its chain, or CodeUnexpected carrying the error text when there is none.
func NoticeOf(err error) Notice {
	if noticed, ok := errors.AsType[NoticeError](err); ok {
		return noticed.Notice()
	}
	return Notice{Code: CodeUnexpected, Args: []Arg{Text("Detail", err.Error())}}
}

// AccessRefused returns the error of an access the host refused, which NoticeOf gives CodeAccessRefused with reason as its Reason (between 1 and 1000 characters, or the notice fails to render) and errors.Is matches as ErrAccessRefused.
func AccessRefused(reason string) error {
	return accessRefusedError{reason: reason}
}

type accessRefusedError struct {
	reason string
}

func (e accessRefusedError) Error() string { return e.reason }

func (e accessRefusedError) Unwrap() error { return ErrAccessRefused }

func (e accessRefusedError) Notice() Notice {
	return Notice{Code: CodeAccessRefused, Args: []Arg{Text(wireReason, e.reason)}}
}

var (
	// ErrUnknownCode reports a notice whose code is outside the list of Codes.
	ErrUnknownCode = errors.New("unknown notice code")
	// ErrNoticeArgs reports a notice whose arguments do not match the parameters its code declares: a malformed Arg, a name given twice, a missing or unexpected name, or a kind other than the one the parameter declares.
	ErrNoticeArgs = errors.New("notice arguments do not match the code")
	// ErrMissingMessage reports a code whose key the shared catalog does not define in English, the language every message falls back to, so no text could be shown to a human in any language.
	ErrMissingMessage = errors.New("no English message for the code")
	// ErrAccessRefused is matched with errors.Is by an error that AccessRefused returns.
	ErrAccessRefused = errors.New("access refused")
)
