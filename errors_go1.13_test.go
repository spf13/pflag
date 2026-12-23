//go:build go1.13
// +build go1.13

package pflag

import (
	"errors"
	"testing"
)

func TestParseUnknownFlagError(t *testing.T) {
	for _, tt := range []struct {
		arg     string
		message string
		name    string
	}{
		{"--missing=value", "unknown flag: --missing", "missing"},
		{"-xyz", "unknown shorthand flag: 'x' in -xyz", "x"},
	} {
		t.Run(tt.arg, func(t *testing.T) {
			f := NewFlagSet("test", ContinueOnError)
			err := f.Parse([]string{tt.arg})
			if !errors.Is(err, ErrUnknownFlag) {
				t.Fatalf("Parse(%q) = %v, want an error matching ErrUnknownFlag", tt.arg, err)
			}
			if err.Error() != tt.message {
				t.Errorf("error message = %q, want %q", err.Error(), tt.message)
			}
			var notExist *NotExistError
			if !errors.As(err, &notExist) || notExist.GetSpecifiedName() != tt.name {
				t.Errorf("Parse(%q) = %v, want NotExistError for %q", tt.arg, err, tt.name)
			}
		})
	}
}

func TestSetMissingFlagDoesNotMatchErrUnknownFlag(t *testing.T) {
	f := NewFlagSet("test", ContinueOnError)
	err := f.Set("missing", "value")
	if err == nil || errors.Is(err, ErrUnknownFlag) {
		t.Errorf("Set on a missing flag = %v, want an error distinct from ErrUnknownFlag", err)
	}
}
