package pflag

import (
	"strconv"
	"strings"
	"testing"
)

func newDecimalIntFlagSet() *FlagSet {
	f := NewFlagSet("decimal", ContinueOnError)
	f.SetOutput(new(strings.Builder))
	return f
}

func TestDecimalIntParsesLeadingZerosAsDecimal(t *testing.T) {
	for _, tc := range []struct {
		input string
		want  int
	}{
		{"013", 13},
		{"0664", 664},
		{"007", 7},
		{"000", 0},
		{"0100", 100},
		{"+013", 13},
		{"-013", -13},
		{"1234", 1234},
	} {
		t.Run(tc.input, func(t *testing.T) {
			f := newDecimalIntFlagSet()
			got := f.DecimalInt("frobs", 99, "")
			if err := f.Parse([]string{"--frobs=" + tc.input}); err != nil {
				t.Fatalf("Parse(%q) failed: %v", tc.input, err)
			}
			if *got != tc.want {
				t.Errorf("value = %d, want %d", *got, tc.want)
			}
			v, err := f.GetInt("frobs")
			if err != nil || v != tc.want {
				t.Errorf("GetInt() = (%d, %v), want (%d, nil)", v, err, tc.want)
			}
		})
	}
}

func TestDecimalIntRejectsNonDecimalInput(t *testing.T) {
	for _, input := range []string{"0x10", "0X10", "0b101", "0o17", "1_000", "0777.5", "abc", " 13", "13 ", "", "+", "-"} {
		t.Run(input, func(t *testing.T) {
			f := newDecimalIntFlagSet()
			got := f.DecimalInt("frobs", 42, "")
			if err := f.Parse([]string{"--frobs=" + input}); err == nil {
				t.Errorf("Parse(%q) unexpectedly succeeded with value %d", input, *got)
			}
			if *got != 42 {
				t.Errorf("value after rejected parse = %d, want unchanged default 42", *got)
			}
		})
	}
}

func TestDecimalIntVarAndShorthand(t *testing.T) {
	var v int
	f := newDecimalIntFlagSet()
	f.DecimalIntVarP(&v, "frobs", "f", 1, "")
	if err := f.Parse([]string{"-f", "013"}); err != nil {
		t.Fatalf("Parse failed: %v", err)
	}
	if v != 13 {
		t.Errorf("value = %d, want 13", v)
	}

	var w int
	f = newDecimalIntFlagSet()
	f.DecimalIntVar(&w, "frobs", 2, "")
	if err := f.Parse([]string{"--frobs=-007"}); err != nil {
		t.Fatalf("Parse failed: %v", err)
	}
	if w != -7 {
		t.Errorf("value = %d, want -7", w)
	}
}

func TestDecimalIntDefaultAndUsage(t *testing.T) {
	f := newDecimalIntFlagSet()
	f.DecimalInt("zero", 0, "zero default")
	f.DecimalInt("frobs", 13, "frobs")
	usage := f.FlagUsages()
	if !strings.Contains(usage, "(default 13)") {
		t.Errorf("usage %q does not report the non-zero default", usage)
	}
	if strings.Contains(usage, "(default 0)") {
		t.Errorf("usage %q reports a zero default", usage)
	}
	if !strings.Contains(usage, "int") {
		t.Errorf("usage %q does not show the int type", usage)
	}
}

func TestIntKeepsOctalAndHexParsing(t *testing.T) {
	for _, tc := range []struct {
		input string
		want  int64
	}{
		{"013", 11},
		{"0664", 436},
		{"0x10", 16},
		{"-013", -11},
	} {
		f := newDecimalIntFlagSet()
		i64 := f.Int64("i64", 0, "")
		if err := f.Parse([]string{"--i64=" + tc.input}); err != nil {
			t.Fatalf("Parse(%q) failed: %v", tc.input, err)
		}
		if *i64 != tc.want {
			t.Errorf("Int64(%q) = %d, want %d", tc.input, *i64, tc.want)
		}
	}

	f := newDecimalIntFlagSet()
	i := f.Int("i", 0, "")
	i32 := f.Int32("i32", 0, "")
	if err := f.Parse([]string{"--i=013", "--i32=013"}); err != nil {
		t.Fatalf("Parse failed: %v", err)
	}
	if *i != 11 || *i32 != 11 {
		t.Errorf("Int/Int32 with 013 = (%d, %d), want (11, 11)", *i, *i32)
	}
}

func TestDecimalIntPlatformRange(t *testing.T) {
	tooBig := uint64(1) << (uint(strconv.IntSize) - 1)
	maxInt := int(tooBig - 1)
	minInt := -maxInt - 1

	f := newDecimalIntFlagSet()
	got := f.DecimalInt("frobs", 0, "")
	if err := f.Parse([]string{"--frobs=" + strconv.Itoa(maxInt)}); err != nil {
		t.Fatalf("Parse(max int) failed: %v", err)
	}
	if *got != maxInt {
		t.Errorf("max int: got %d, want %d", *got, maxInt)
	}

	f = newDecimalIntFlagSet()
	got = f.DecimalInt("frobs", 0, "")
	if err := f.Parse([]string{"--frobs=" + strconv.Itoa(minInt)}); err != nil {
		t.Fatalf("Parse(min int) failed: %v", err)
	}
	if *got != minInt {
		t.Errorf("min int: got %d, want %d", *got, minInt)
	}
}
