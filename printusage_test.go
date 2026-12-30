package pflag

import (
	"bytes"
	"io"
	"testing"
)

const expectedOutput = `      --long-form    Some description
      --long-form2   Some description
                       with multiline
  -s, --long-name    Some description
  -t, --long-name2   Some description with
                       multiline
`

func setUpPFlagSet(buf io.Writer) *FlagSet {
	f := NewFlagSet("test", ExitOnError)
	f.Bool("long-form", false, "Some description")
	f.Bool("long-form2", false, "Some description\n  with multiline")
	f.BoolP("long-name", "s", false, "Some description")
	f.BoolP("long-name2", "t", false, "Some description with\n  multiline")
	f.SetOutput(buf)
	return f
}

func TestPrintUsage(t *testing.T) {
	buf := bytes.Buffer{}
	f := setUpPFlagSet(&buf)
	f.PrintDefaults()
	res := buf.String()
	if res != expectedOutput {
		t.Errorf("Expected \n%s \nActual \n%s", expectedOutput, res)
	}
}

func setUpPFlagSet2(buf io.Writer) *FlagSet {
	f := NewFlagSet("test", ExitOnError)
	f.Bool("long-form", false, "Some description")
	f.Bool("long-form2", false, "Some description\n  with multiline")
	f.BoolP("long-name", "s", false, "Some description")
	f.BoolP("long-name2", "t", false, "Some description with\n  multiline")
	f.StringP("some-very-long-arg", "l", "test", "Some very long description having break the limit")
	f.StringP("other-very-long-arg", "o", "long-default-value", "Some very long description having break the limit")
	f.String("some-very-long-arg2", "very long default value", "Some very long description\nwith line break\nmultiple")
	f.SetOutput(buf)
	return f
}

const expectedOutput2 = `      --long-form                    Some description
      --long-form2                   Some description
                                       with multiline
  -s, --long-name                    Some description
  -t, --long-name2                   Some description with
                                       multiline
  -o, --other-very-long-arg string   Some very long description having
                                     break the limit (default
                                     "long-default-value")
  -l, --some-very-long-arg string    Some very long description having
                                     break the limit (default "test")
      --some-very-long-arg2 string   Some very long description
                                     with line break
                                     multiple (default "very long default
                                     value")
`

func TestPrintUsage_2(t *testing.T) {
	buf := bytes.Buffer{}
	f := setUpPFlagSet2(&buf)
	res := f.FlagUsagesWrapped(80)
	if res != expectedOutput2 {
		t.Errorf("Expected \n%s \nActual \n%s", expectedOutput2, res)
	}
}

// A word wider than the description column must sit on its own line.
// Wrapping has to resume for the words after it (#501).
func TestFlagUsagesWrappedContinuesAfterUnbreakableWord(t *testing.T) {
	f := NewFlagSet("example", ContinueOnError)
	f.String("mount", "", "a mount specification e.g. 'type=bind,source=/opt,destination=/hostopt'. The rest of this description is never wrapped.")
	got := f.FlagUsagesWrapped(60)
	want := `      --mount string   a mount specification e.g.
                       'type=bind,source=/opt,destination=/hostopt'.
                       The rest of this description is
                       never wrapped.
`
	if got != want {
		t.Errorf("FlagUsagesWrapped(60)\nwant:\n%q\ngot:\n%q", want, got)
	}
}

// When the width is too narrow to wrap at all, the usage is printed as is.
// Continuation lines of a multi-line usage must still line up with the
// first line, as they do with FlagUsagesWrapped(0).
func TestFlagUsagesWrappedTooNarrowKeepsMultilineIndent(t *testing.T) {
	f := NewFlagSet("example", ContinueOnError)
	f.String("name", "", "first line\nsecond line")
	want := f.FlagUsagesWrapped(0)
	if got := f.FlagUsagesWrapped(20); got != want {
		t.Errorf("FlagUsagesWrapped(20)\nwant:\n%q\ngot:\n%q", want, got)
	}
}

const expectedOutputNonASCII = `      --size größe     the größe of the box
      --title string   Überschrift des Fensters
      --über string    a flag named with an umlaut
`

func TestPrintUsageNonASCIIAlignment(t *testing.T) {
	buf := bytes.Buffer{}
	f := NewFlagSet("test", ContinueOnError)
	f.String("size", "", "the `größe` of the box")
	f.String("title", "", "Überschrift des Fensters")
	f.String("über", "", "a flag named with an umlaut")
	f.SetOutput(&buf)
	f.PrintDefaults()
	if res := buf.String(); res != expectedOutputNonASCII {
		t.Errorf("Expected \n%s \nActual \n%s", expectedOutputNonASCII, res)
	}
}

// Of the 25 columns after the indent, 20 are used to find a break. The
// remaining 22 runes fit on the last line with the extra 5 columns.
func TestFlagUsagesWrappedNonASCII(t *testing.T) {
	f := NewFlagSet("example", ContinueOnError)
	f.Bool("files", false, "Вывести список файлов в текущей папке")
	want := `      --files   Вывести список
                файлов в текущей папке
`
	if got := f.FlagUsagesWrapped(41); got != want {
		t.Errorf("FlagUsagesWrapped(41)\nwant:\n%q\ngot:\n%q", want, got)
	}
}
