//go:build go1.13
// +build go1.13

package pflag

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"testing"
)

func TestDecimalIntRangeErrors(t *testing.T) {
	tooBig := uint64(1) << (uint(strconv.IntSize) - 1)
	for _, input := range []string{
		fmt.Sprintf("%d", tooBig),
		fmt.Sprintf("-%d", tooBig+1),
	} {
		t.Run(input, func(t *testing.T) {
			f := newDecimalIntFlagSet()
			f.DecimalInt("frobs", 0, "")
			err := f.Parse([]string{"--frobs=" + input})
			var numErr *strconv.NumError
			if !errors.As(err, &numErr) || numErr.Num != input || !errors.Is(err, strconv.ErrRange) {
				t.Errorf("Parse(%q) = %v, want a NumError wrapping %v", input, err, strconv.ErrRange)
			}
			if err == nil || !strings.HasSuffix(err.Error(), ": value out of range") {
				t.Errorf("Parse(%q) = %v, want a range diagnostic", input, err)
			}
		})
	}
}

func TestDecimalIntSyntaxErrors(t *testing.T) {
	for _, input := range []string{"0x10", "0b10", "0o10", "abc"} {
		f := newDecimalIntFlagSet()
		f.DecimalInt("frobs", 0, "")
		err := f.Parse([]string{"--frobs=" + input})
		var numErr *strconv.NumError
		if !errors.As(err, &numErr) || numErr.Num != input || !errors.Is(err, strconv.ErrSyntax) {
			t.Errorf("Parse(%q) = %v, want a NumError wrapping %v", input, err, strconv.ErrSyntax)
		}
	}
}
