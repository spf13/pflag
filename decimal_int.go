package pflag

import "strconv"

// -- int Value that only accepts base-10 numbers

type decimalIntValue int

func newDecimalIntValue(val int, p *int) *decimalIntValue {
	*p = val
	return (*decimalIntValue)(p)
}

func (i *decimalIntValue) Set(s string) error {
	v, err := strconv.ParseInt(s, 10, 0)
	if err != nil {
		return numericParseError(err, "must be a decimal integer")
	}
	*i = decimalIntValue(v)
	return nil
}

func (i *decimalIntValue) Type() string {
	return "int"
}

func (i *decimalIntValue) String() string { return strconv.Itoa(int(*i)) }

// DecimalIntVar defines a decimal int flag with specified name, default value, and usage string.
// Unlike IntVar, the value is parsed strictly as base 10: leading zeros are not
// interpreted as octal, and base-prefixed forms such as 0x10 or 0b10 are rejected.
// The argument p points to an int variable in which to store the value of the flag.
func (f *FlagSet) DecimalIntVar(p *int, name string, value int, usage string) {
	f.VarP(newDecimalIntValue(value, p), name, "", usage)
}

// DecimalIntVarP is like DecimalIntVar, but accepts a shorthand letter that can be used after a single dash.
func (f *FlagSet) DecimalIntVarP(p *int, name, shorthand string, value int, usage string) {
	f.VarP(newDecimalIntValue(value, p), name, shorthand, usage)
}

// DecimalIntVar defines a decimal int flag with specified name, default value, and usage string.
// Unlike IntVar, the value is parsed strictly as base 10: leading zeros are not
// interpreted as octal, and base-prefixed forms such as 0x10 or 0b10 are rejected.
// The argument p points to an int variable in which to store the value of the flag.
func DecimalIntVar(p *int, name string, value int, usage string) {
	CommandLine.VarP(newDecimalIntValue(value, p), name, "", usage)
}

// DecimalIntVarP is like DecimalIntVar, but accepts a shorthand letter that can be used after a single dash.
func DecimalIntVarP(p *int, name, shorthand string, value int, usage string) {
	CommandLine.VarP(newDecimalIntValue(value, p), name, shorthand, usage)
}

// DecimalInt defines a decimal int flag with specified name, default value, and usage string.
// Unlike Int, the value is parsed strictly as base 10: leading zeros are not
// interpreted as octal, and base-prefixed forms such as 0x10 or 0b10 are rejected.
// The return value is the address of an int variable that stores the value of the flag.
func (f *FlagSet) DecimalInt(name string, value int, usage string) *int {
	p := new(int)
	f.DecimalIntVarP(p, name, "", value, usage)
	return p
}

// DecimalIntP is like DecimalInt, but accepts a shorthand letter that can be used after a single dash.
func (f *FlagSet) DecimalIntP(name, shorthand string, value int, usage string) *int {
	p := new(int)
	f.DecimalIntVarP(p, name, shorthand, value, usage)
	return p
}

// DecimalInt defines a decimal int flag with specified name, default value, and usage string.
// Unlike Int, the value is parsed strictly as base 10: leading zeros are not
// interpreted as octal, and base-prefixed forms such as 0x10 or 0b10 are rejected.
// The return value is the address of an int variable that stores the value of the flag.
func DecimalInt(name string, value int, usage string) *int {
	return CommandLine.DecimalIntP(name, "", value, usage)
}

// DecimalIntP is like DecimalInt, but accepts a shorthand letter that can be used after a single dash.
func DecimalIntP(name, shorthand string, value int, usage string) *int {
	return CommandLine.DecimalIntP(name, shorthand, value, usage)
}
