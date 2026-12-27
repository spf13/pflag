// Copyright 2009 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package pflag

import (
	"fmt"
	"strconv"
	"strings"
	"testing"
)

func setUpISFlagSet(isp *[]int) *FlagSet {
	f := NewFlagSet("test", ContinueOnError)
	f.IntSliceVar(isp, "is", []int{}, "Command separated list!")
	return f
}

func setUpISFlagSetWithDefault(isp *[]int) *FlagSet {
	f := NewFlagSet("test", ContinueOnError)
	f.IntSliceVar(isp, "is", []int{0, 1}, "Command separated list!")
	return f
}

func TestEmptyIS(t *testing.T) {
	var is []int
	f := setUpISFlagSet(&is)
	err := f.Parse([]string{})
	if err != nil {
		t.Fatal("expected no error; got", err)
	}

	getIS, err := f.GetIntSlice("is")
	if err != nil {
		t.Fatal("got an error from GetIntSlice():", err)
	}
	if len(getIS) != 0 {
		t.Fatalf("got is %v with len=%d but expected length=0", getIS, len(getIS))
	}
}

func TestIS(t *testing.T) {
	var is []int
	f := setUpISFlagSet(&is)

	vals := []string{"1", "2", "4", "3"}
	arg := fmt.Sprintf("--is=%s", strings.Join(vals, ","))
	err := f.Parse([]string{arg})
	if err != nil {
		t.Fatal("expected no error; got", err)
	}
	for i, v := range is {
		d, err := strconv.Atoi(vals[i])
		if err != nil {
			t.Fatalf("got error: %v", err)
		}
		if d != v {
			t.Fatalf("expected is[%d] to be %s but got: %d", i, vals[i], v)
		}
	}
	getIS, err := f.GetIntSlice("is")
	if err != nil {
		t.Fatalf("got error: %v", err)
	}
	for i, v := range getIS {
		d, err := strconv.Atoi(vals[i])
		if err != nil {
			t.Fatalf("got error: %v", err)
		}
		if d != v {
			t.Fatalf("expected is[%d] to be %s but got: %d from GetIntSlice", i, vals[i], v)
		}
	}
}

func TestISDefault(t *testing.T) {
	var is []int
	f := setUpISFlagSetWithDefault(&is)

	vals := []string{"0", "1"}

	err := f.Parse([]string{})
	if err != nil {
		t.Fatal("expected no error; got", err)
	}
	for i, v := range is {
		d, err := strconv.Atoi(vals[i])
		if err != nil {
			t.Fatalf("got error: %v", err)
		}
		if d != v {
			t.Fatalf("expected is[%d] to be %d but got: %d", i, d, v)
		}
	}

	getIS, err := f.GetIntSlice("is")
	if err != nil {
		t.Fatal("got an error from GetIntSlice():", err)
	}
	for i, v := range getIS {
		d, err := strconv.Atoi(vals[i])
		if err != nil {
			t.Fatal("got an error from GetIntSlice():", err)
		}
		if d != v {
			t.Fatalf("expected is[%d] to be %d from GetIntSlice but got: %d", i, d, v)
		}
	}
}

func TestISWithDefault(t *testing.T) {
	var is []int
	f := setUpISFlagSetWithDefault(&is)

	vals := []string{"1", "2"}
	arg := fmt.Sprintf("--is=%s", strings.Join(vals, ","))
	err := f.Parse([]string{arg})
	if err != nil {
		t.Fatal("expected no error; got", err)
	}
	for i, v := range is {
		d, err := strconv.Atoi(vals[i])
		if err != nil {
			t.Fatalf("got error: %v", err)
		}
		if d != v {
			t.Fatalf("expected is[%d] to be %d but got: %d", i, d, v)
		}
	}

	getIS, err := f.GetIntSlice("is")
	if err != nil {
		t.Fatal("got an error from GetIntSlice():", err)
	}
	for i, v := range getIS {
		d, err := strconv.Atoi(vals[i])
		if err != nil {
			t.Fatalf("got error: %v", err)
		}
		if d != v {
			t.Fatalf("expected is[%d] to be %d from GetIntSlice but got: %d", i, d, v)
		}
	}
}

func TestISCalledTwice(t *testing.T) {
	var is []int
	f := setUpISFlagSet(&is)

	in := []string{"1,2", "3"}
	expected := []int{1, 2, 3}
	argfmt := "--is=%s"
	arg1 := fmt.Sprintf(argfmt, in[0])
	arg2 := fmt.Sprintf(argfmt, in[1])
	err := f.Parse([]string{arg1, arg2})
	if err != nil {
		t.Fatal("expected no error; got", err)
	}
	for i, v := range is {
		if expected[i] != v {
			t.Fatalf("expected is[%d] to be %d but got: %d", i, expected[i], v)
		}
	}
}

func TestNumericAndDurationSlicesWithSpaces(t *testing.T) {
	f := NewFlagSet("test", ContinueOnError)
	ints := f.IntSlice("ints", nil, "")
	int32s := f.Int32Slice("int32s", nil, "")
	int64s := f.Int64Slice("int64s", nil, "")
	uints := f.UintSlice("uints", nil, "")
	float32s := f.Float32Slice("float32s", nil, "")
	float64s := f.Float64Slice("float64s", nil, "")
	durations := f.DurationSlice("durations", nil, "")

	err := f.Parse([]string{
		"--ints=1, 2 ,3",
		"--int32s=1, 2",
		"--int64s=1, 2",
		"--uints=1, 2",
		"--float32s=1.5, 2.5",
		"--float64s=1.5, 2.5",
		"--durations=1s, 2s",
	})
	if err != nil {
		t.Fatal("expected no error; got", err)
	}
	if fmt.Sprint(*ints) != "[1 2 3]" || fmt.Sprint(*int32s) != "[1 2]" ||
		fmt.Sprint(*int64s) != "[1 2]" || fmt.Sprint(*uints) != "[1 2]" ||
		fmt.Sprint(*float32s) != "[1.5 2.5]" || fmt.Sprint(*float64s) != "[1.5 2.5]" ||
		fmt.Sprint(*durations) != "[1s 2s]" {
		t.Fatalf("unexpected values: %v %v %v %v %v %v %v",
			*ints, *int32s, *int64s, *uints, *float32s, *float64s, *durations)
	}

	// Append and Replace (via SliceValue) accept spaces too.
	intsValue := f.Lookup("ints").Value.(SliceValue)
	if err := intsValue.Replace([]string{" 4", "5 "}); err != nil {
		t.Fatalf("Replace for ints: %v", err)
	}
	if fmt.Sprint(*ints) != "[4 5]" {
		t.Fatalf("expected ints [4 5] after Replace; got %v", *ints)
	}
	durationsValue := f.Lookup("durations").Value.(SliceValue)
	if err := durationsValue.Append(" 3s"); err != nil {
		t.Fatalf("Append for durations: %v", err)
	}
	if fmt.Sprint(*durations) != "[1s 2s 3s]" {
		t.Fatalf("expected durations [1s 2s 3s] after Append; got %v", *durations)
	}
}
