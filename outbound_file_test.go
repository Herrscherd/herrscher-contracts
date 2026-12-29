package contracts

import (
	"errors"
	"testing"
)

const testOutbox = "/w/out"

func TestValidateOutboundFileAcceptsAFileInsideTheOutbox(t *testing.T) {
	cases := map[string]OutboundFile{
		"top level":       {Path: "/w/out/pixel.png", Name: "pixel.png", ContentType: "image/png"},
		"nested":          {Path: "/w/out/sheet/frame-1.png", Name: "frame-1.png"},
		"type with param": {Path: "/w/out/notes.txt", Name: "notes.txt", ContentType: "text/plain; charset=utf-8"},
	}
	for name, file := range cases {
		if err := ValidateOutboundFile(file, testOutbox); err != nil {
			t.Fatalf("%s: ValidateOutboundFile(%+v) = %v, want nil", name, file, err)
		}
	}
}

func TestValidateOutboundFileRefusesEachMalformedFile(t *testing.T) {
	cases := map[string]struct {
		file   OutboundFile
		outbox string
	}{
		"relative path":           {OutboundFile{Path: "out/pixel.png", Name: "pixel.png"}, testOutbox},
		"empty path":              {OutboundFile{Name: "pixel.png"}, testOutbox},
		"outside the outbox":      {OutboundFile{Path: "/home/user/.ssh/id_rsa", Name: "id_rsa"}, testOutbox},
		"parent segment":          {OutboundFile{Path: "/w/out/../../etc/passwd", Name: "passwd"}, testOutbox},
		"sibling with a prefix":   {OutboundFile{Path: "/w/outside/pixel.png", Name: "pixel.png"}, testOutbox},
		"the outbox itself":       {OutboundFile{Path: "/w/out", Name: "out"}, testOutbox},
		"relative outbox":         {OutboundFile{Path: "/w/out/pixel.png", Name: "pixel.png"}, "w/out"},
		"empty outbox":            {OutboundFile{Path: "/w/out/pixel.png", Name: "pixel.png"}, ""},
		"no name":                 {OutboundFile{Path: "/w/out/pixel.png"}, testOutbox},
		"name is the current dir": {OutboundFile{Path: "/w/out/pixel.png", Name: "."}, testOutbox},
		"name is the parent dir":  {OutboundFile{Path: "/w/out/pixel.png", Name: ".."}, testOutbox},
		"slash in name":           {OutboundFile{Path: "/w/out/pixel.png", Name: "out/pixel.png"}, testOutbox},
		"backslash in name":       {OutboundFile{Path: "/w/out/pixel.png", Name: `out\pixel.png`}, testOutbox},
		"bad content type":        {OutboundFile{Path: "/w/out/pixel.png", Name: "pixel.png", ContentType: "image/"}, testOutbox},
	}
	for name, tc := range cases {
		if err := ValidateOutboundFile(tc.file, tc.outbox); !errors.Is(err, ErrInvalidOutboundFile) {
			t.Fatalf("%s: ValidateOutboundFile(%+v, %q) error = %v, want ErrInvalidOutboundFile", name, tc.file, tc.outbox, err)
		}
	}
}
