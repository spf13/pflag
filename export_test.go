// Copyright 2010 The Go Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package pflag

import (
	"io/ioutil"
	"os"
)

// Additional routines compiled into the package only during testing.

// ResetForTesting clears all flag state and sets the usage function as directed.
// After calling ResetForTesting, parse errors in flag handling will not
// exit the program.
func ResetForTesting(usage func()) {
	CommandLine = &FlagSet{
		name:          os.Args[0],
		errorHandling: ContinueOnError,
		output:        ioutil.Discard,
	}
	Usage = usage
}

// resetForTesting calls ResetForTesting and returns a function that restores
// the previous CommandLine and Usage, so tests that reset global flag state
// don't leave it reset for tests that run later.
func resetForTesting(usage func()) func() {
	oldCommandLine, oldUsage := CommandLine, Usage
	ResetForTesting(usage)
	return func() {
		CommandLine, Usage = oldCommandLine, oldUsage
	}
}

// GetCommandLine returns the default FlagSet.
func GetCommandLine() *FlagSet {
	return CommandLine
}
