package pflag

import (
	"os"
	"testing"
)

func setUpCount(c *int) *FlagSet {
	f := NewFlagSet("test", ContinueOnError)
	f.CountVarP(c, "verbose", "v", "a counter")
	return f
}

func TestCount(t *testing.T) {
	testCases := []struct {
		input    []string
		success  bool
		expected int
	}{
		{[]string{}, true, 0},
		{[]string{"-v"}, true, 1},
		{[]string{"-vvv"}, true, 3},
		{[]string{"-v", "-v", "-v"}, true, 3},
		{[]string{"-v", "--verbose", "-v"}, true, 3},
		{[]string{"-v=3", "-v"}, true, 4},
		{[]string{"--verbose=0"}, true, 0},
		{[]string{"-v=0"}, true, 0},
		{[]string{"-v=a"}, false, 0},
	}

	devnull, _ := os.Open(os.DevNull)
	os.Stderr = devnull
	for i := range testCases {
		var count int
		f := setUpCount(&count)

		tc := &testCases[i]

		err := f.Parse(tc.input)
		if err != nil && tc.success == true {
			t.Errorf("expected success, got %q", err)
			continue
		} else if err == nil && tc.success == false {
			t.Errorf("expected failure, got success")
			continue
		} else if tc.success {
			c, err := f.GetCount("verbose")
			if err != nil {
				t.Errorf("Got error trying to fetch the counter flag")
			}
			if c != tc.expected {
				t.Errorf("expected %d, got %d", tc.expected, c)
			}
		}
	}
}

func TestCountPreservesValueOnError(t *testing.T) {
	for _, input := range []string{"invalid", "999999999999999999999999999999999999"} {
		t.Run(input, func(t *testing.T) {
			var count int
			f := setUpCount(&count)
			if err := f.Parse([]string{"-vv"}); err != nil {
				t.Fatal(err)
			}
			if err := f.Set("verbose", input); err == nil {
				t.Fatal("expected invalid count to be rejected")
			}
			if count != 2 {
				t.Errorf("invalid count changed the previous value: got %d, want 2", count)
			}
			if err := f.Set("verbose", "+1"); err != nil {
				t.Fatal(err)
			}
			if count != 3 {
				t.Errorf("increment after invalid count: got %d, want 3", count)
			}
		})
	}
}

// Regression test for https://github.com/spf13/pflag/issues/562: a count
// shorthand must not consume the following argument.
func TestCountShorthandDoesNotConsumeNextArg(t *testing.T) {
	for _, args := range [][]string{
		{"-v", "file"},
		{"-v", "3"},
	} {
		var count int
		f := setUpCount(&count)
		if err := f.Parse(args); err != nil {
			t.Fatalf("Parse(%q): %v", args, err)
		}
		if count != 1 {
			t.Errorf("Parse(%q): count = %d, want 1", args, count)
		}
		if got := f.Args(); len(got) != 1 || got[0] != args[1] {
			t.Errorf("Parse(%q): Args() = %q, want [%q]", args, got, args[1])
		}
	}
}
