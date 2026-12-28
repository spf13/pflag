// Copyright 2009 The Go Authors. All rights reserved.
// Use of ths2s source code s2s governed by a BSD-style
// license that can be found in the LICENSE file.

package pflag

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"reflect"
	"strings"
	"testing"
)

func TestStringToString(t *testing.T) {
	tt := []struct {
		args     []string
		def      map[string]string
		expected map[string]string
	}{
		{
			// should permit no args and defaults
			args:     []string{},
			def:      map[string]string{},
			expected: map[string]string{},
		},
		{
			// should use defaults when no args given
			args:     []string{},
			def:      map[string]string{"a": "1", "b": "2"},
			expected: map[string]string{"a": "1", "b": "2"},
		},
		{
			// should parse single key-value pair
			args:     []string{"--arg", "a=1"},
			def:      map[string]string{},
			expected: map[string]string{"a": "1"},
		},
		{
			// should allow comma-separated key-value pairs
			args:     []string{"--arg", "a=1,b=2"},
			def:      map[string]string{},
			expected: map[string]string{"a": "1", "b": "2"},
		},
		{
			// should correctly parse values with commas
			args:     []string{"--arg", "a=1,2"},
			def:      map[string]string{},
			expected: map[string]string{"a": "1,2"},
		},
		{
			// should correctly parse values with equal symbols
			args:     []string{"--arg", "a=1="},
			def:      map[string]string{},
			expected: map[string]string{"a": "1="},
		},
		{
			// should allow multiple map args, merging into a single result
			args:     []string{"--arg", "a=1,b=2", "--arg", "c=3", "--arg", "a=2"},
			def:      map[string]string{},
			expected: map[string]string{"a": "2", "b": "2", "c": "3"},
		},
		{
			// should ensure command-line args take precedence over defaults
			args:     []string{"--arg", "a=4"},
			def:      map[string]string{"a": "1", "b": "2"},
			expected: map[string]string{"a": "4"},
		},
		{
			// should allow quoting of values to handle values with '=' and ','
			args:     []string{"--arg", `"foo=bar,bar=qix",qix=foo`},
			def:      map[string]string{},
			expected: map[string]string{"foo": "bar,bar=qix", "qix": "foo"},
		},
		{
			// should allow quoting of values to handle values with '=' and ','
			args:     []string{"--arg", `"foo=bar,bar=qix"`, "--arg", "qix=foo"},
			def:      map[string]string{},
			expected: map[string]string{"foo": "bar,bar=qix", "qix": "foo"},
		},
		{
			// should allow stuck values
			args:     []string{`--arg="e=5,6",a=1,b=2,d=4,c=3`},
			def:      map[string]string{},
			expected: map[string]string{"a": "1", "b": "2", "d": "4", "c": "3", "e": "5,6"},
		},
		{
			// should allow stuck values with defaults
			args:     []string{`--arg=a=1,b=2,"e=5,6"`},
			def:      map[string]string{"da": "1", "db": "2", "de": "5,6"},
			expected: map[string]string{"a": "1", "b": "2", "e": "5,6"},
		},
		{
			// should allow multiple stuck value args
			args:     []string{"--arg=a=1,b=2", "--arg=b=3", `--arg="e=5,6"`, `--arg=f=7,8`},
			def:      map[string]string{},
			expected: map[string]string{"a": "1", "b": "3", "e": "5,6", "f": "7,8"},
		},
		{
			// should parse arg with empty key and value
			args:     []string{"--arg", "="},
			def:      map[string]string{},
			expected: map[string]string{"": ""},
		},
		{
			// should parse comma delimited empty mappings
			args:     []string{"--arg", "=,=,="},
			def:      map[string]string{},
			expected: map[string]string{"": ""},
		},
		{
			// should peremit overlapping mappings
			args:     []string{"--arg", "a=1,a=2"},
			def:      map[string]string{},
			expected: map[string]string{"a": "2"},
		},
		{
			// should correctly parse short args
			args:     []string{"-a", "a=1,b=2", "-a=c=3"},
			def:      map[string]string{},
			expected: map[string]string{"a": "1", "b": "2", "c": "3"},
		},
	}

	for num, test := range tt {
		t.Logf("=== TEST %d ===", num)
		t.Logf("    Args:          %v", test.args)
		t.Logf("    Default Value: %v", test.def)
		t.Logf("    Expected:      %v", test.expected)

		f := NewFlagSet("test", ContinueOnError)
		f.StringToStringP("arg", "a", test.def, "test string-to-string arg")

		if err := f.Parse(test.args); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		result, err := f.GetStringToString("arg")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		t.Logf("    Actual:        %v", result)

		for k, v := range test.expected {
			actual, ok := result[k]
			if !ok {
				t.Fatalf("missing key in result: %s", k)
			}
			if actual != v {
				t.Fatalf("unexpected value in result for key '%s': %s", k, actual)
			}
		}

		if len(test.expected) != len(result) {
			t.Fatalf("unexpected extra key-value pairs in result: %v", result)
		}
	}
}

func TestStringToStringRejectsExtraCSVRecords(t *testing.T) {
	f := NewFlagSet("test", ContinueOnError)
	values := f.StringToString("arg", map[string]string{"default": "retained"}, "")
	if err := f.Parse([]string{"--arg", "a=first\nb=second"}); err == nil {
		t.Fatal("expected an error instead of silently dropping the second record")
	}
	if !reflect.DeepEqual(*values, map[string]string{"default": "retained"}) {
		t.Fatalf("failed parsing changed the default map: %v", *values)
	}
	if f.Lookup("arg").Changed {
		t.Fatal("failed parsing marked the flag as changed")
	}
}

func TestStringToStringQuotedNewline(t *testing.T) {
	f := NewFlagSet("test", ContinueOnError)
	values := f.StringToString("arg", nil, "")
	if err := f.Parse([]string{"--arg", "\"a=first\nsecond=value\""}); err != nil {
		t.Fatalf("quoted newline should be preserved: %v", err)
	}
	if !reflect.DeepEqual(*values, map[string]string{"a": "first\nsecond=value"}) {
		t.Fatalf("quoted value was not preserved: %v", *values)
	}
}

// This test ensures that [FlagSet.GetStringToString] always return the pointers which were given during flag
// initialization.
//
// This behaviour is important as it ensures consumers of the library can access the underlying map in a stable,
// consistent manner.
func TestS2SStablePointers(t *testing.T) {
	f := NewFlagSet("test", ContinueOnError)

	defval := map[string]string{"a": "1", "b": "2"}

	ptr := f.StringToString("map-flag", defval, "test for s2s arg")

	if reflect.ValueOf(*ptr).Pointer() != reflect.ValueOf(defval).Pointer() {
		t.Fatal("pointer mismatch")
	}

	// initially, arg should have defaults
	result0, err := f.GetStringToString("map-flag")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if v, ok := result0["a"]; !ok || v != "1" {
		t.Fatalf("value not present in map or unexpected value: %v", result0)
	}
	if v, ok := result0["b"]; !ok || v != "2" {
		t.Fatalf("value not present in map or unexpected value: %v", result0)
	}

	if reflect.ValueOf(result0).Pointer() != reflect.ValueOf(defval).Pointer() {
		t.Fatal("pointer mismatch")
	}
	if reflect.ValueOf(*ptr).Pointer() != reflect.ValueOf(result0).Pointer() {
		t.Fatal("pointer mismatch")
	}

	// manipulate the map; the map should now have a single mapping and the pointers should be stable
	if err := f.Set("map-flag", "c=3"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	result1, err := f.GetStringToString("map-flag")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if reflect.ValueOf(*ptr).Pointer() != reflect.ValueOf(result1).Pointer() {
		t.Fatal("pointer mismatch")
	}
	if reflect.ValueOf(result0).Pointer() != reflect.ValueOf(result1).Pointer() {
		t.Fatal("pointer mismatch")
	}

	// manipulate the map once more
	if err := f.Set("map-flag", "d=4"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	result2, err := f.GetStringToString("map-flag")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if reflect.ValueOf(*ptr).Pointer() != reflect.ValueOf(result2).Pointer() {
		t.Fatal("pointer mismatch")
	}
	if reflect.ValueOf(result1).Pointer() != reflect.ValueOf(result2).Pointer() {
		t.Fatal("pointer mismatch")
	}

	// check that the newly added flag value was updated
	if v, ok := result1["c"]; !ok || v != "3" {
		t.Fatalf("value not present in map or unexpected value: %v", result1)
	}
	if v, ok := result1["d"]; !ok || v != "4" {
		t.Fatalf("value not present in map or unexpected value: %v", result1)
	}

	// finally, if we clear the map, it should reset flag
	for k := range result1 {
		delete(result1, k)
	}

	result3, err := f.GetStringToString("map-flag")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(result3) != 0 {
		t.Fatalf("unexpected map values: %v", result3)
	}
}

func setUpS2SFlagSet(s2sp *map[string]string) *FlagSet {
	f := NewFlagSet("test", ContinueOnError)
	f.StringToStringVar(s2sp, "s2s", map[string]string{}, "Command separated ls2st!")
	return f
}

func setUpS2SFlagSetWithDefault(s2sp *map[string]string) *FlagSet {
	f := NewFlagSet("test", ContinueOnError)
	f.StringToStringVar(s2sp, "s2s", map[string]string{"da": "1", "db": "2", "de": "5,6"}, "Command separated ls2st!")
	return f
}

func createS2SFlag(vals map[string]string) string {
	records := make([]string, 0, len(vals)>>1)
	for k, v := range vals {
		records = append(records, k+"="+v)
	}

	var buf bytes.Buffer
	w := csv.NewWriter(&buf)
	if err := w.Write(records); err != nil {
		panic(err)
	}
	w.Flush()
	return strings.TrimSpace(buf.String())
}

func TestEmptyS2S(t *testing.T) {
	var s2s map[string]string
	f := setUpS2SFlagSet(&s2s)
	err := f.Parse([]string{})
	if err != nil {
		t.Fatal("expected no error; got", err)
	}

	getS2S, err := f.GetStringToString("s2s")
	if err != nil {
		t.Fatal("got an error from GetStringToString():", err)
	}
	if len(getS2S) != 0 {
		t.Fatalf("got s2s %v with len=%d but expected length=0", getS2S, len(getS2S))
	}
}

func TestS2S(t *testing.T) {
	var s2s map[string]string
	f := setUpS2SFlagSet(&s2s)

	vals := map[string]string{"a": "1", "b": "2", "d": "4", "c": "3", "e": "5,6"}
	arg := fmt.Sprintf("--s2s=%s", createS2SFlag(vals))
	err := f.Parse([]string{arg})
	if err != nil {
		t.Fatal("expected no error; got", err)
	}
	for k, v := range s2s {
		if vals[k] != v {
			t.Fatalf("expected s2s[%s] to be %s but got: %s", k, vals[k], v)
		}
	}
	getS2S, err := f.GetStringToString("s2s")
	if err != nil {
		t.Fatalf("got error: %v", err)
	}
	for k, v := range getS2S {
		if vals[k] != v {
			t.Fatalf("expected s2s[%s] to be %s but got: %s from GetStringToString", k, vals[k], v)
		}
	}
}

func TestS2SDefault(t *testing.T) {
	var s2s map[string]string
	f := setUpS2SFlagSetWithDefault(&s2s)

	vals := map[string]string{"da": "1", "db": "2", "de": "5,6"}

	err := f.Parse([]string{})
	if err != nil {
		t.Fatal("expected no error; got", err)
	}
	for k, v := range s2s {
		if vals[k] != v {
			t.Fatalf("expected s2s[%s] to be %s but got: %s", k, vals[k], v)
		}
	}

	getS2S, err := f.GetStringToString("s2s")
	if err != nil {
		t.Fatal("got an error from GetStringToString():", err)
	}
	for k, v := range getS2S {
		if vals[k] != v {
			t.Fatalf("expected s2s[%s] to be %s from GetStringToString but got: %s", k, vals[k], v)
		}
	}
}

func TestS2SWithDefault(t *testing.T) {
	var s2s map[string]string
	f := setUpS2SFlagSetWithDefault(&s2s)

	vals := map[string]string{"a": "1", "b": "2", "e": "5,6"}
	arg := fmt.Sprintf("--s2s=%s", createS2SFlag(vals))
	err := f.Parse([]string{arg})
	if err != nil {
		t.Fatal("expected no error; got", err)
	}
	for k, v := range s2s {
		if vals[k] != v {
			t.Fatalf("expected s2s[%s] to be %s but got: %s", k, vals[k], v)
		}
	}

	getS2S, err := f.GetStringToString("s2s")
	if err != nil {
		t.Fatal("got an error from GetStringToString():", err)
	}
	for k, v := range getS2S {
		if vals[k] != v {
			t.Fatalf("expected s2s[%s] to be %s from GetStringToString but got: %s", k, vals[k], v)
		}
	}
}

func TestS2SNilDefault(t *testing.T) {
	var s2s map[string]string
	f := NewFlagSet("test", ContinueOnError)
	f.StringToStringVar(&s2s, "s2s", nil, "Command separated ls!")

	arg := fmt.Sprintf("--s2s=%s", createS2SFlag(map[string]string{"a": "1", "b": "2"}))
	if err := f.Parse([]string{arg}); err != nil {
		t.Fatal("expected no error; got", err)
	}
	if s2s["a"] != "1" || s2s["b"] != "2" {
		t.Fatalf("expected a=1,b=2 but got: %v", s2s)
	}
}

func TestS2SStringPreservesTrailingWhitespace(t *testing.T) {
	for _, tc := range []struct {
		name, value, expected string
	}{
		{"space", "value ", "[key=value ]"},
		{"tab", "value\t", "[key=value\t]"},
		{"unicode_space", "value\u00a0", "[key=value\u00a0]"},
		{"whitespace_only", " \t\u00a0", "[key= \t\u00a0]"},
		{"plain", "value", "[key=value]"},
		{"empty", "", "[key=]"},
		{"quoted_comma", "a,b ", "[\"key=a,b \"]"},
		{"quoted_newline", "line\nend ", "[\"key=line\nend \"]"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for _, useDefault := range []bool{true, false} {
				f := NewFlagSet("test", ContinueOnError)
				defaults := map[string]string{}
				if useDefault {
					defaults["key"] = tc.value
				}
				f.StringToString("map", defaults, "")
				if !useDefault {
					if err := f.Set("map", "key="+tc.value); err != nil {
						t.Fatal(err)
					}
				}
				if got := f.Lookup("map").Value.String(); got != tc.expected {
					t.Errorf("default=%t: expected %q, got %q", useDefault, tc.expected, got)
				}
			}
		})
	}
}

func TestS2SCalledTwice(t *testing.T) {
	var s2s map[string]string
	f := setUpS2SFlagSet(&s2s)

	in := []string{"a=1,b=2", "b=3", `"e=5,6"`, `f=7,8`}
	expected := map[string]string{"a": "1", "b": "3", "e": "5,6", "f": "7,8"}
	argfmt := "--s2s=%s"
	arg0 := fmt.Sprintf(argfmt, in[0])
	arg1 := fmt.Sprintf(argfmt, in[1])
	arg2 := fmt.Sprintf(argfmt, in[2])
	arg3 := fmt.Sprintf(argfmt, in[3])
	err := f.Parse([]string{arg0, arg1, arg2, arg3})
	if err != nil {
		t.Fatal("expected no error; got", err)
	}
	if len(s2s) != len(expected) {
		t.Fatalf("expected %d flags; got %d flags", len(expected), len(s2s))
	}
	for i, v := range s2s {
		if expected[i] != v {
			t.Fatalf("expected s2s[%s] to be %s but got: %s", i, expected[i], v)
		}
	}
}

func TestStringPair(t *testing.T) {
	for _, input := range []string{
		"bar,bar=qix",
		"aGVsbG8g,d29yZA==",
		"first,second,third",
		"key=value=again",
		"\"quoted\"",
		"line 1\r\nline 2=value",
		"  text with spaces  ",
		"",
	} {
		t.Run(input, func(t *testing.T) {
			f := NewFlagSet("test", ContinueOnError)
			got := f.StringPairP("arg", "a", nil, "")
			if err := f.Parse([]string{"--arg=foo=" + input, "-a", "qix=foo"}); err != nil {
				t.Fatal(err)
			}
			want := map[string]string{"foo": input, "qix": "foo"}
			if !reflect.DeepEqual(*got, want) {
				t.Errorf("got %q, want %q", *got, want)
			}
		})
	}
}

func TestStringPairAndCSV(t *testing.T) {
	f := NewFlagSet("test", ContinueOnError)
	pairs := f.StringPair("pair", nil, "")
	csv := f.StringToString("csv", nil, "")
	if err := f.Parse([]string{"--pair", "a=1,b=2", "--csv", "a=1,b=2"}); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(*pairs, map[string]string{"a": "1,b=2"}) {
		t.Errorf("literal map: %q", *pairs)
	}
	if !reflect.DeepEqual(*csv, map[string]string{"a": "1", "b": "2"}) {
		t.Errorf("CSV map: %q", *csv)
	}
}

func TestStringPairSet(t *testing.T) {
	f := NewFlagSet("test", ContinueOnError)
	var dst map[string]string
	f.StringPairVar(&dst, "env", map[string]string{"default": "original"}, "")
	if err := f.Set("env", "missing-separator"); err == nil {
		t.Fatal("accepted a pair without '='")
	}
	if f.Changed("env") || !reflect.DeepEqual(dst, map[string]string{"default": "original"}) {
		t.Fatalf("invalid pair changed the default: %q", dst)
	}
	for _, arg := range []string{"A=first", "B=second", "A=three,four=5"} {
		if err := f.Set("env", arg); err != nil {
			t.Fatal(err)
		}
	}
	if err := f.Set("env", "invalid"); err == nil {
		t.Fatal("expected an error after valid pairs")
	}
	got, err := f.GetStringToString("env")
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{"A": "three,four=5", "B": "second"}
	if !reflect.DeepEqual(got, want) || !reflect.DeepEqual(dst, want) {
		t.Fatalf("getter returned %q, destination contains %q, want %q", got, dst, want)
	}
}

func TestStringPairCommandLine(t *testing.T) {
	previous := CommandLine
	defer func() { CommandLine = previous }()
	CommandLine = NewFlagSet("test", ContinueOnError)

	var third, fourth map[string]string
	first := StringPair("first", nil, "")
	second := StringPairP("second", "s", nil, "")
	StringPairVar(&third, "third", nil, "")
	StringPairVarP(&fourth, "fourth", "f", nil, "")
	const pair = "filter=a,b=c"
	if err := CommandLine.Parse([]string{"--first", pair, "-s", pair, "--third", pair, "-f", pair}); err != nil {
		t.Fatal(err)
	}
	for i, got := range []map[string]string{*first, *second, third, fourth} {
		if !reflect.DeepEqual(got, map[string]string{"filter": "a,b=c"}) {
			t.Errorf("flag %d: got %q", i+1, got)
		}
	}
}
