// Copyright 2009 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package pflag

import (
	"bytes"
	goflag "flag"
	"strings"
	"testing"
	"time"
)

func TestGoflags(t *testing.T) {
	goflag.String("stringFlag", "stringFlag", "stringFlag")
	goflag.Bool("boolFlag", false, "boolFlag")
	var testxxxValue string
	goflag.StringVar(&testxxxValue, "test.xxx", "test.xxx", "it is a test flag")

	f := NewFlagSet("test", ContinueOnError)

	f.AddGoFlagSet(goflag.CommandLine)
	args := []string{"--stringFlag=bob", "--boolFlag", "-test.xxx=testvalue"}
	err := f.Parse(args)
	if err != nil {
		t.Fatal("expected no error; get", err)
	}

	getString, err := f.GetString("stringFlag")
	if err != nil {
		t.Fatal("expected no error; get", err)
	}
	if getString != "bob" {
		t.Fatalf("expected getString=bob but got getString=%s", getString)
	}

	getBool, err := f.GetBool("boolFlag")
	if err != nil {
		t.Fatal("expected no error; get", err)
	}
	if getBool != true {
		t.Fatalf("expected getBool=true but got getBool=%v", getBool)
	}
	if !f.Parsed() {
		t.Fatal("f.Parsed() return false after f.Parse() called")
	}

	if testxxxValue != "test.xxx" {
		t.Fatalf("expected testxxxValue to be test.xxx but got %v", testxxxValue)
	}
	err = ParseSkippedFlags(args, goflag.CommandLine)
	if err != nil {
		t.Fatal("expected no error; ParseSkippedFlags", err)
	}
	if testxxxValue != "testvalue" {
		t.Fatalf("expected testxxxValue to be testvalue but got %v", testxxxValue)
	}

	// in fact it is useless. because `go test` called flag.Parse()
	if !goflag.CommandLine.Parsed() {
		t.Fatal("goflag.CommandLine.Parsed() return false after f.Parse() called")
	}
}

func TestParseImportedGoFlagSet(t *testing.T) {
	for _, tc := range []struct {
		name   string
		goArgs []string
		args   []string
	}{
		{name: "already parsed", goArgs: []string{"a.txt", "b.txt"}},
		{name: "already parsed with new arguments", goArgs: []string{"a.txt", "b.txt"}, args: []string{"--verbose", "new.txt"}},
		{name: "unparsed"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			gfs := goflag.NewFlagSet("source", goflag.ContinueOnError)
			gfs.Bool("verbose", false, "verbose output")
			if tc.goArgs != nil {
				if err := gfs.Parse(tc.goArgs); err != nil {
					t.Fatal(err)
				}
			}

			pfs := NewFlagSet("destination", ContinueOnError)
			pfs.AddGoFlagSet(gfs)
			if err := pfs.Parse(tc.args); err != nil {
				t.Fatal(err)
			}
			if !gfs.Parsed() {
				t.Error("imported Go flag set was not marked as parsed")
			}
			if got := gfs.Args(); !cmpLists(got, tc.goArgs) {
				t.Errorf("gfs.Args() = %q, want %q", got, tc.goArgs)
			}
		})
	}
}

func TestImportedGoBoolShorthand(t *testing.T) {
	for _, tc := range []struct {
		name string
		arg  string
		want bool
	}{
		{name: "implicit value", arg: "-v", want: true},
		{name: "explicit value", arg: "-v=false", want: false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			gfs := goflag.NewFlagSet("source", goflag.ContinueOnError)
			verbose := gfs.Bool("v", !tc.want, "verbose output")
			pfs := NewFlagSet("destination", ContinueOnError)
			pfs.AddGoFlagSet(gfs)

			if err := pfs.Parse([]string{tc.arg, "input.txt"}); err != nil {
				t.Fatalf("Parse: %v", err)
			}
			if *verbose != tc.want {
				t.Errorf("verbose = %t, want %t", *verbose, tc.want)
			}
			if args := pfs.Args(); len(args) != 1 || args[0] != "input.txt" {
				t.Errorf("Args() = %q, want [input.txt]", args)
			}
		})
	}
}

func TestToGoflags(t *testing.T) {
	pfs := FlagSet{}
	gfs := goflag.FlagSet{}
	pfs.String("StringFlag", "String value", "String flag usage")
	pfs.Int("IntFlag", 1, "Int flag usage")
	pfs.Uint("UintFlag", 2, "Uint flag usage")
	pfs.Int64("Int64Flag", 3, "Int64 flag usage")
	pfs.Uint64("Uint64Flag", 4, "Uint64 flag usage")
	pfs.Int8("Int8Flag", 5, "Int8 flag usage")
	pfs.Float64("Float64Flag", 6.0, "Float64 flag usage")
	pfs.Duration("DurationFlag", time.Second, "Duration flag usage")
	pfs.Bool("BoolFlag", true, "Bool flag usage")
	pfs.String("deprecated", "Deprecated value", "Deprecated flag usage")
	_ = pfs.MarkDeprecated("deprecated", "obsolete")

	pfs.CopyToGoFlagSet(&gfs)

	// Modify via pfs. Should be visible via gfs because both share the
	// same values.
	for name, value := range map[string]string{
		"StringFlag":  "Modified String value",
		"IntFlag":     "11",
		"UintFlag":    "12",
		"Int64Flag":   "13",
		"Uint64Flag":  "14",
		"Int8Flag":    "15",
		"Float64Flag": "16.0",
		"BoolFlag":    "false",
	} {
		pf := pfs.Lookup(name)
		if pf == nil {
			t.Errorf("%s: not found in pflag flag set", name)
			continue
		}
		if err := pf.Value.Set(value); err != nil {
			t.Errorf("error setting %s = %s: %v", name, value, err)
		}
	}

	// Check that all flags were added and share the same value.
	pfs.VisitAll(func(pf *Flag) {
		gf := gfs.Lookup(pf.Name)
		if gf == nil {
			t.Errorf("%s: not found in Go flag set", pf.Name)
			return
		}
		if gf.Value.String() != pf.Value.String() {
			t.Errorf("%s: expected value %v from Go flag set, got %v",
				pf.Name, pf.Value, gf.Value)
			return
		}
	})

	// Check for unexpected additional flags.
	gfs.VisitAll(func(gf *goflag.Flag) {
		pf := pfs.Lookup(gf.Name)
		if pf == nil {
			t.Errorf("%s: not found in pflag flag set", gf.Name)
			return
		}
	})

	deprecated := gfs.Lookup("deprecated")
	if deprecated == nil {
		t.Error("deprecated: not found in Go flag set")
	} else {
		expectedUsage := "Deprecated flag usage (DEPRECATED: obsolete)"
		if deprecated.Usage != expectedUsage {
			t.Errorf("deprecation remark not added, expected usage %q, got %q", expectedUsage, deprecated.Usage)
		}
	}
}

func TestCopyToGoFlagSetPreservesCurrentStringValue(t *testing.T) {
	for _, tc := range []struct {
		name string
		args []string
		want string
	}{
		{name: "default", want: "default"},
		{name: "parsed", args: []string{"--name=parsed"}, want: "parsed"},
		{name: "empty", args: []string{"--name="}, want: ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			pfs := NewFlagSet("source", ContinueOnError)
			value := pfs.String("name", "default", "a string flag")
			if err := pfs.Parse(tc.args); err != nil {
				t.Fatal(err)
			}
			gfs := goflag.NewFlagSet("destination", goflag.ContinueOnError)
			pfs.CopyToGoFlagSet(gfs)
			if *value != tc.want {
				t.Fatalf("copy changed source value: got %q, want %q", *value, tc.want)
			}
			if got := gfs.Lookup("name").Value.String(); got != tc.want {
				t.Errorf("copied value = %q, want %q", got, tc.want)
			}
			if got := pfs.Lookup("name").DefValue; got != "default" {
				t.Errorf("source default = %q, want %q", got, "default")
			}
			if got := gfs.Lookup("name").DefValue; got != tc.want {
				t.Errorf("copied default = %q, want current value %q", got, tc.want)
			}
			if err := gfs.Set("name", "from-go"); err != nil {
				t.Fatal(err)
			}
			if *value != "from-go" {
				t.Errorf("Go flag update not shared with source: got %q", *value)
			}
			if err := pfs.Set("name", "from-pflag"); err != nil {
				t.Fatal(err)
			}
			if got := gfs.Lookup("name").Value.String(); got != "from-pflag" {
				t.Errorf("pflag update not shared with copy: got %q", got)
			}
		})
	}
}

// Imported Go bool shorthands must not consume the following argument
// (same behavior as v1.1.0).
func TestGoflagBoolShorthandDoesNotConsumeNextArg(t *testing.T) {
	gfs := goflag.NewFlagSet("test", goflag.ContinueOnError)
	gfs.Bool("b", false, "bool")

	f := NewFlagSet("test", ContinueOnError)
	f.AddGoFlagSet(gfs)

	if err := f.Parse([]string{"-b", "file"}); err != nil {
		t.Fatal(err)
	}
	if got, err := f.GetBool("b"); err != nil || !got {
		t.Fatalf("GetBool(b) = %v, %v; want true, nil", got, err)
	}
	if got := f.Args(); len(got) != 1 || got[0] != "file" {
		t.Fatalf("Args() = %q, want [file]", got)
	}
}

func TestCopyToGoFlagSetRestoresImportedValues(t *testing.T) {
	source := goflag.NewFlagSet("source", goflag.ContinueOnError)
	verbose := source.Bool("verbose", false, "show details")
	count := source.Int("count", 1, "number of copies")
	flags := NewFlagSet("bridge", ContinueOnError)
	flags.AddGoFlagSet(source)
	dest := goflag.NewFlagSet("destination", goflag.ContinueOnError)
	flags.CopyToGoFlagSet(dest)

	getter, ok := dest.Lookup("count").Value.(goflag.Getter)
	if !ok {
		t.Error("copied integer flag lost its flag.Getter")
	}
	if err := dest.Parse([]string{"-count=3", "-verbose", "file.txt"}); err != nil {
		t.Fatal(err)
	}
	if !*verbose || *count != 3 {
		t.Fatalf("source values = %v, %d, want true, 3", *verbose, *count)
	}
	if ok && getter.Get() != 3 {
		t.Errorf("copied count = %v, want 3", getter.Get())
	}
	if got := dest.Args(); len(got) != 1 || got[0] != "file.txt" {
		t.Errorf("Args() = %q, want [file.txt]", got)
	}
}

// Go's PrintDefaults calls String on a newly allocated zero value of each
// flag type to decide whether to display its default.
func TestCopyToGoFlagSetPrintDefaults(t *testing.T) {
	pfs := NewFlagSet("source", ContinueOnError)
	pfs.BoolSlice("bools", nil, "")
	pfs.DurationSlice("durations", nil, "")
	pfs.Float32Slice("float32s", nil, "")
	pfs.Float64Slice("float64s", nil, "")
	pfs.IntSlice("ints", nil, "")
	pfs.Int32Slice("int32s", nil, "")
	pfs.Int64Slice("int64s", nil, "")
	pfs.UintSlice("uints", nil, "")
	pfs.IPSlice("ips", nil, "")
	pfs.IPNetSlice("networks", nil, "")
	pfs.StringArray("args", nil, "")
	pfs.StringSlice("names", []string{"alice", "bob"}, "")
	pfs.StringToInt("counts", nil, "")
	pfs.StringToInt64("sizes", nil, "")
	pfs.StringToString("labels", map[string]string{"env": "dev"}, "")
	pfs.Time("start", time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC), []string{time.RFC3339}, "")

	var buf bytes.Buffer
	gfs := goflag.NewFlagSet("destination", goflag.ContinueOnError)
	gfs.SetOutput(&buf)
	pfs.CopyToGoFlagSet(gfs)
	gfs.PrintDefaults()

	usage := buf.String()
	if strings.Contains(usage, "panic") || strings.Contains(usage, "(default [])") {
		t.Errorf("unexpected output in Go flag usage:\n%s", usage)
	}
	for _, want := range []string{"(default [alice,bob])", "(default [env=dev])", "(default 2025-01-01T00:00:00Z)"} {
		if !strings.Contains(usage, want) {
			t.Errorf("missing %q in Go flag usage", want)
		}
	}
}
