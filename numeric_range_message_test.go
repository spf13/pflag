package pflag

import (
	"errors"
	"io/ioutil"
	"strconv"
	"strings"
	"testing"
)

// TestOutOfRangeNumericMessage verifies that a well-formed number that does not
// fit a typed flag is reported as out of range (and keeps wrapping
// strconv.ErrRange) instead of being described as "not a number". A genuine
// syntax error must keep the human-readable hint and must not report ErrRange.
func TestOutOfRangeNumericMessage(t *testing.T) {
	cases := []struct {
		name     string
		register func(*FlagSet)
		value    string
		hint     string
	}{
		{"int8", func(f *FlagSet) { f.Int8("v", 0, "") }, "200", "must be an integer"},
		{"uint8", func(f *FlagSet) { f.Uint8("v", 0, "") }, "256", "must be a non-negative integer"},
		{"int", func(f *FlagSet) { f.Int("v", 0, "") }, "99999999999999999999", "must be an integer"},
		{"float32", func(f *FlagSet) { f.Float32("v", 0, "") }, "1e39", "must be a number"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			f := NewFlagSet("test", ContinueOnError)
			f.SetOutput(ioutil.Discard)
			tc.register(f)

			err := f.Set("v", tc.value)
			if err == nil {
				t.Fatalf("expected error for out-of-range %s=%q, got nil", tc.name, tc.value)
			}
			if !errors.Is(err, strconv.ErrRange) {
				t.Errorf("errors.Is(err, strconv.ErrRange) = false for %q; want true (err: %v)", tc.value, err)
			}
			if strings.Contains(err.Error(), tc.hint) {
				t.Errorf("out-of-range %q reported as %q; should not use the syntax hint %q", tc.value, err.Error(), tc.hint)
			}

			// A genuine syntax error keeps the hint and is not a range error.
			synErr := f.Set("v", "x")
			if synErr == nil {
				t.Fatalf("expected error for %s=%q, got nil", tc.name, "x")
			}
			if errors.Is(synErr, strconv.ErrRange) {
				t.Errorf("syntax error for %q should not report strconv.ErrRange (err: %v)", "x", synErr)
			}
			if !strings.Contains(synErr.Error(), tc.hint) {
				t.Errorf("syntax error %q = %q; want it to contain hint %q", "x", synErr.Error(), tc.hint)
			}
		})
	}
}
