package cargs

import (
	"fmt"
	"reflect"
	"testing"
)

type Two struct {
	LineBreak bool
	Output    string
}

type TwoNegative struct {
	NoLineBreak bool
}

type TwoPositive struct {
	LineBreak bool
}

func expectArgs(t *testing.T, args []string, expected ...string) {
	t.Helper()
	if expected == nil {
		expected = []string{}
	}
	if !reflect.DeepEqual(args, expected) {
		t.Errorf("expected args %q, got %q", expected, args)
	}
}

func expectError(t *testing.T, err error, msg string) {
	t.Helper()
	if err == nil {
		t.Fatalf(`expected error "%s"`, msg)
	}
	if err.Error() != msg {
		t.Errorf(`expected error "%s", got "%s"`, msg, err.Error())
	}
}

func mustSucceed(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

const twoUsage = `
Options:
  -l|--line-break     append a line break to the JSON output
  -o|--output <file>  write the JSON output to a file
`

func TestNoOptsNoArgs(t *testing.T) {
	opts, args, err := Parse[Two]("", &Input{Args: []string{}})
	mustSucceed(t, err)
	if opts.LineBreak || opts.Output != "" {
		t.Errorf("unexpected options %+v", opts)
	}
	expectArgs(t, args)
}

func TestOptsNoArgs(t *testing.T) {
	opts, args, err := Parse[Two](twoUsage, &Input{Args: []string{}})
	mustSucceed(t, err)
	if opts.LineBreak || opts.Output != "" {
		t.Errorf("unexpected options %+v", opts)
	}
	expectArgs(t, args)
}

func TestOptsArgs(t *testing.T) {
	opts, args, err := Parse[Two](twoUsage, &Input{Args: []string{"-l", "-o", "ci.yaml"}})
	mustSucceed(t, err)
	if !opts.LineBreak || opts.Output != "ci.yaml" {
		t.Errorf("unexpected options %+v", opts)
	}
	expectArgs(t, args)
}

func TestOptsArgsTo(t *testing.T) {
	opts := Two{}
	args, err := ParseTo(twoUsage, &Input{Args: []string{"-l", "-o", "ci.yaml"}}, &opts)
	mustSucceed(t, err)
	if !opts.LineBreak || opts.Output != "ci.yaml" {
		t.Errorf("unexpected options %+v", opts)
	}
	expectArgs(t, args)
}

func TestOptsInlineVal(t *testing.T) {
	opts, args, err := Parse[Two](twoUsage, &Input{Args: []string{"--output=ci.yaml", "file"}})
	mustSucceed(t, err)
	if opts.Output != "ci.yaml" {
		t.Errorf("unexpected options %+v", opts)
	}
	expectArgs(t, args, "file")
}

func TestScannedTo(t *testing.T) {
	input := &Input{Args: []string{"-o", "ci.yaml"}}
	scanned, err := Scan(twoUsage, input)
	mustSucceed(t, err)
	opts := Two{LineBreak: true}
	args, err := ParseScannedTo(scanned, input, &opts)
	mustSucceed(t, err)
	if !opts.LineBreak || opts.Output != "ci.yaml" {
		t.Errorf("unexpected options %+v", opts)
	}
	expectArgs(t, args)
}

func TestNoOptionsLine(t *testing.T) {
	opts, _, err := Parse[Two](`
  -l|--line-break     append a line break to the JSON output
`, &Input{Args: []string{"-l"}, OptionsAnywhere: true})
	mustSucceed(t, err)
	if !opts.LineBreak {
		t.Error("expected LineBreak")
	}
}

func TestNoNegativeOptions(t *testing.T) {
	opts, _, err := Parse[TwoNegative](`
Options:
  -n|--no-line-break  do not append a line break to the JSON output
`, &Input{Args: []string{"-n"}, NoNegativeOptions: true})
	mustSucceed(t, err)
	if !opts.NoLineBreak {
		t.Error("expected NoLineBreak")
	}
}

func TestNegativeOption(t *testing.T) {
	opts := TwoPositive{LineBreak: true}
	_, err := ParseTo(`
Options:
  -N|--no-line-break  do not append a line break to the JSON output
`, &Input{Args: []string{"-N"}}, &opts)
	mustSucceed(t, err)
	if opts.LineBreak {
		t.Error("expected no LineBreak")
	}
}

func TestPositiveOption(t *testing.T) {
	opts, _, err := Parse[TwoPositive](`
Options:
  -N|--no-line-break  do not append a line break to the JSON output
`, &Input{Args: []string{"-n"}})
	mustSucceed(t, err)
	if !opts.LineBreak {
		t.Error("expected LineBreak")
	}
}

func TestNegShortFlag(t *testing.T) {
	opts := Two{LineBreak: true}
	args, err := ParseTo(`
Options:
  -l, --line-break  append a line break to the JSON output
`, &Input{Args: []string{"-L"}}, &opts)
	mustSucceed(t, err)
	if opts.LineBreak {
		t.Error("expected no LineBreak")
	}
	expectArgs(t, args)
}

func TestNegLongFlag(t *testing.T) {
	opts := Two{LineBreak: true}
	args, err := ParseTo(`
Options:
  -l|--line-break  append a line break to the JSON output
`, &Input{Args: []string{"--no-line-break"}}, &opts)
	mustSucceed(t, err)
	if opts.LineBreak {
		t.Error("expected no LineBreak")
	}
	expectArgs(t, args)
}

func TestNegLongFlagDeclaration(t *testing.T) {
	opts := Two{LineBreak: true}
	args, err := ParseTo(`
Options:
  --no-line-break  append a line break to the JSON output
`, &Input{Args: []string{"--no-line-break"}}, &opts)
	mustSucceed(t, err)
	if opts.LineBreak {
		t.Error("expected no LineBreak")
	}
	expectArgs(t, args)
}

func TestArg(t *testing.T) {
	_, args, err := Parse[Two]("", &Input{Args: []string{"test"}})
	mustSucceed(t, err)
	expectArgs(t, args, "test")
}

func TestDash(t *testing.T) {
	_, args, err := Parse[Two]("", &Input{Args: []string{"-"}})
	mustSucceed(t, err)
	expectArgs(t, args, "-")
}

func TestDashArg(t *testing.T) {
	_, args, err := Parse[Two]("", &Input{Args: []string{"--", "-test"}})
	mustSucceed(t, err)
	expectArgs(t, args, "-test")
}

type Condensed struct {
	O bool
	T bool
}

func TestCondensed(t *testing.T) {
	opts, args, err := Parse[Condensed]("\nOptions:\n  -o\n\t-t\n", &Input{Args: []string{"-ot"}})
	mustSucceed(t, err)
	if !opts.O || !opts.T {
		t.Errorf("unexpected options %+v", opts)
	}
	expectArgs(t, args)
}

type Human int

const (
	Man Human = iota
	Woman
)

var humanNames = []string{"man", "woman"}

func (h *Human) UnmarshalText(text []byte) error {
	for i, name := range humanNames {
		if name == string(text) {
			*h = Human(i)
			return nil
		}
	}
	return fmt.Errorf(`"%s" not in Human enum`, text)
}

type Integrals struct {
	Human Human
	U8    uint8
	U16   uint16
	U32   uint32
	U64   uint64
	I8    int8
	I16   int16
	Int   int
	I64   int64
	F32   float32
	F64   float64
	Rune  rune `cargs:",char"`
	Char  byte `cargs:",char"`
}

func TestIntegralTypes(t *testing.T) {
	opts, args, err := Parse[Integrals](`
Options:
  --human <enum>
  --u8 <num>
  --u16 <num>
  --u32 <num>
  --u64 <num>
  --i8 <num>
  --i16 <num>
  --int <num>
  --i64 <num>
  --f32 <num>
  --f64 <num>
  --rune <rune>
  --char <char>
`, &Input{Args: []string{"--human=woman", "--u8=1", "--u16=2", "--u32=3", "--u64=4", "--i8=5",
		"--i16=6", "--int=7", "--i64=8", "--f32=9.1", "--f64=9.2", "--rune=ž", "--char=b"}})
	mustSucceed(t, err)
	expected := Integrals{Woman, 1, 2, 3, 4, 5, 6, 7, 8, 9.1, 9.2, 'ž', 'b'}
	if *opts != expected {
		t.Errorf("expected %+v, got %+v", expected, *opts)
	}
	expectArgs(t, args)
}

func TestEnumNumber(t *testing.T) {
	opts, _, err := Parse[Integrals]("\nOptions:\n  --human <enum>\n", &Input{Args: []string{"--human=1"}})
	mustSucceed(t, err)
	if opts.Human != Woman {
		t.Errorf("expected Woman, got %d", opts.Human)
	}
}

type Optionals struct {
	Human *Human
	Int   *int
	S     *string
	B     *bool
	N     *int
}

func TestOptionalTypes(t *testing.T) {
	opts, args, err := Parse[Optionals](`
Options:
  --human <enum>
  --int <num>
  -s <str>
  -b
  -n <num>
`, &Input{Args: []string{"--human=woman", "--int=7", "-s=s", "-b"}})
	mustSucceed(t, err)
	if opts.Human == nil || *opts.Human != Woman || opts.Int == nil || *opts.Int != 7 ||
		opts.S == nil || *opts.S != "s" || opts.B == nil || !*opts.B || opts.N != nil {
		t.Errorf("unexpected options %+v", opts)
	}
	expectArgs(t, args)
}

type Positives struct {
	B bool
}

func TestPositives(t *testing.T) {
	opts, args, err := Parse[Positives]("\nOptions:\n  -B\n", &Input{Args: []string{"-B"}, DisableShortNegative: true})
	mustSucceed(t, err)
	if !opts.B {
		t.Error("expected B")
	}
	expectArgs(t, args)
}

func TestWrongEnum(t *testing.T) {
	_, _, err := Parse[Integrals]("\nOptions:\n  --human [enum]\n", &Input{Args: []string{"--human", "dummy"}})
	expectError(t, err, `"dummy" not in Human enum`)
}

func TestNoInteger(t *testing.T) {
	_, _, err := Parse[Integrals]("\nOptions:\n  --u8 <num>\n", &Input{Args: []string{"--u8=s"}})
	expectError(t, err, `"s" is not an integer`)
}

func TestNoNumber(t *testing.T) {
	_, _, err := Parse[Integrals]("\nOptions:\n  --f64 <num>\n", &Input{Args: []string{"--f64=s"}})
	expectError(t, err, `"s" is not a number`)
}

func TestNoChar(t *testing.T) {
	_, _, err := Parse[Integrals]("\nOptions:\n  --char <char>\n", &Input{Args: []string{"--char=ab"}})
	expectError(t, err, `unable to convert "ab" to a single character`)
}

func TestOverflow(t *testing.T) {
	_, _, err := Parse[Integrals]("\nOptions:\n  --u8 <num>\n", &Input{Args: []string{"--u8=1234"}})
	expectError(t, err, `unable to convert "1234" to uint8`)
}

func TestNegativeOverflow(t *testing.T) {
	_, _, err := Parse[Integrals]("\nOptions:\n  --u8 <num>\n", &Input{Args: []string{"--u8=-1"}})
	expectError(t, err, `unable to convert "-1" to uint8`)
}

func TestNoOverflow(t *testing.T) {
	opts, args, err := Parse[Integrals]("\nOptions:\n  --u8 <num>\n",
		&Input{Args: []string{"--u8=1234"}, IgnoreNumberOverflow: true})
	mustSucceed(t, err)
	if opts.U8 != 210 {
		t.Errorf("expected 210, got %d", opts.U8)
	}
	expectArgs(t, args)
}

type NoOverflowField struct {
	Random int8 `cargs:",nooverflow"`
}

func TestNoOverflowField(t *testing.T) {
	opts, _, err := Parse[NoOverflowField]("\nOptions:\n  -r|--random <number>\n", &Input{Args: []string{"-r", "300"}})
	mustSucceed(t, err)
	if opts.Random != 44 {
		t.Errorf("expected 44, got %d", opts.Random)
	}
}

func TestUnknownArg(t *testing.T) {
	_, _, err := Parse[Integrals]("\nOptions:\n  --u8 <num>\n", &Input{Args: []string{"--u16=1"}})
	expectError(t, err, `unknown option "--u16=1"`)
}

func TestInvalidArg(t *testing.T) {
	_, _, err := Parse[Integrals]("\nOptions:\n  --u8 <num>\n", &Input{Args: []string{"-u8=1"}})
	expectError(t, err, `invalid argument "-u8=1"`)
}

func TestMissingArg(t *testing.T) {
	_, _, err := Parse[Integrals]("\nOptions:\n  --u8 <num>\n", &Input{Args: []string{"--u8"}})
	expectError(t, err, `missing value of "--u8"`)
}

func TestExtraArg(t *testing.T) {
	_, _, err := Parse[Positives]("\nOptions:\n  -b\n", &Input{Args: []string{"-b=test"}})
	expectError(t, err, `extra value of "-b=test"`)
}

func TestIncompatibleFlag(t *testing.T) {
	_, _, err := Parse[Two]("\nOptions:\n  --output\n", &Input{Args: []string{"--output"}})
	expectError(t, err, "output incompatible with flag cargs.Two.Output")
}

func TestIncompatibleVal(t *testing.T) {
	_, _, err := Parse[Two]("\nOptions:\n  --line-break <val>\n", &Input{Args: []string{"--line-break=1"}})
	expectError(t, err, "line-break incompatible with bool of cargs.Two.LineBreak")
}

type Renamed struct {
	Typ string `cargs:"type"`
}

func TestRenameArg(t *testing.T) {
	opts, _, err := Parse[Renamed](`
Options:
  -t|--type <type>  file type (textual or binary)
`, &Input{Args: []string{"-t", "text"}})
	mustSucceed(t, err)
	if opts.Typ != "text" {
		t.Errorf(`expected "text", got "%s"`, opts.Typ)
	}
}

type RequiredFields struct {
	Typ string `cargs:"type,required"`
}

func TestRequiredArg(t *testing.T) {
	_, _, err := Parse[RequiredFields](`
Options:
  -t|--type <type>  file type (textual or binary)
`, &Input{Args: []string{}})
	expectError(t, err, "missing required type")
}

func TestInapplicableArg(t *testing.T) {
	_, _, err := Parse[Positives](`
Options:
  -p|--pretty  prints the JSON output with line breaks and indented
`, &Input{Args: []string{"-p"}})
	expectError(t, err, "inapplicable argument p|pretty")
}

type Ignored struct {
	Pretty bool `cargs:"-"`
}

func TestIgnoredField(t *testing.T) {
	_, _, err := Parse[Ignored]("\nOptions:\n  -p|--pretty\n", &Input{Args: []string{"-p"}})
	expectError(t, err, "inapplicable argument p|pretty")
}

type Array struct {
	Numbers []int
}

func TestArray1(t *testing.T) {
	opts, _, err := Parse[Array]("\nOptions:\n  -n, --numbers <number>\n", &Input{Args: []string{"-n", "1"}})
	mustSucceed(t, err)
	if !reflect.DeepEqual(opts.Numbers, []int{1}) {
		t.Errorf("unexpected numbers %v", opts.Numbers)
	}
}

func TestArray2(t *testing.T) {
	opts, _, err := Parse[Array]("\nOptions:\n  -n, --numbers <number>\n",
		&Input{Args: []string{"-n", "1", "-n", "2"}})
	mustSucceed(t, err)
	if !reflect.DeepEqual(opts.Numbers, []int{1, 2}) {
		t.Errorf("unexpected numbers %v", opts.Numbers)
	}
}

func TestArrayBadType(t *testing.T) {
	_, _, err := Parse[Array]("\nOptions:\n  -n, --numbers <number>\n", &Input{Args: []string{"-n", "one"}})
	expectError(t, err, `"one" is not an integer`)
}

type DefaultSplit struct {
	Numbers []int `split:""`
}

func TestArraySplitDefault(t *testing.T) {
	opts, _, err := Parse[DefaultSplit]("\nOptions:\n  -n, --numbers <number>  a list of numbers to use\n",
		&Input{Args: []string{"-n", "1,2"}})
	mustSucceed(t, err)
	if !reflect.DeepEqual(opts.Numbers, []int{1, 2}) {
		t.Errorf("unexpected numbers %v", opts.Numbers)
	}
}

type CustomSplitRune struct {
	Chars []rune `cargs:",char" split:";"`
}

func TestArraySplitCustomRune(t *testing.T) {
	opts, _, err := Parse[CustomSplitRune]("\nOptions:\n  -c, --chars <char>  allowed characters\n",
		&Input{Args: []string{"-c", "a;b"}})
	mustSucceed(t, err)
	if !reflect.DeepEqual(opts.Chars, []rune{'a', 'b'}) {
		t.Errorf("unexpected chars %v", opts.Chars)
	}
}

type CustomSplitChar struct {
	Chars []byte `cargs:",char" split:";"`
}

func TestArraySplitCustomChar(t *testing.T) {
	opts, _, err := Parse[CustomSplitChar]("\nOptions:\n  -c, --chars <char>  allowed characters\n",
		&Input{Args: []string{"-c", "a;b"}})
	mustSucceed(t, err)
	if !reflect.DeepEqual(opts.Chars, []byte{'a', 'b'}) {
		t.Errorf("unexpected chars %v", opts.Chars)
	}
}

type CustomSplit struct {
	Chars []string `split:";"`
}

func TestArraySplitCustom(t *testing.T) {
	opts, _, err := Parse[CustomSplit]("\nOptions:\n  -c, --chars <char>  allowed characters\n",
		&Input{Args: []string{"-c", "a;b"}})
	mustSucceed(t, err)
	if !reflect.DeepEqual(opts.Chars, []string{"a", "b"}) {
		t.Errorf("unexpected chars %v", opts.Chars)
	}
}

func TestNeedsVal(t *testing.T) {
	scanned, err := Scan(twoUsage, &Input{Args: []string{}})
	mustSucceed(t, err)
	for name, expected := range map[string]bool{"line-break": false, "l": false, "output": true, "o": true} {
		needs, err := NeedsVal(scanned, name)
		mustSucceed(t, err)
		if needs != expected {
			t.Errorf(`expected %v for "%s"`, expected, name)
		}
	}
	_, err = NeedsVal(scanned, "dummy")
	expectError(t, err, `unknown option "dummy"`)
}

func TestGetVal(t *testing.T) {
	scanned, err := Scan(`
Options:
  -l|--line-break     append a line break to the JSON output
  -c|--config <file>  set the name of the configuration file
  -o|--output <file>  write the JSON output to a file
`, &Input{Args: []string{"-c", "cfg"}})
	mustSucceed(t, err)
	for _, test := range []struct{ name, def, expected string }{
		{"config", "", "cfg"}, {"c", "", "cfg"}, {"output", "out", "out"}, {"o", "out", "out"},
	} {
		val, err := GetVal(scanned, test.name, test.def)
		mustSucceed(t, err)
		if val != test.expected {
			t.Errorf(`expected "%s" for "%s", got "%s"`, test.expected, test.name, val)
		}
	}
	_, err = GetVal(scanned, "l", "")
	expectError(t, err, `"l" supports no value`)
	_, err = GetVal(scanned, "dummy", "")
	expectError(t, err, `unknown option "dummy"`)
}

func TestGetFlag(t *testing.T) {
	scanned, err := Scan(`
Options:
  -l|--line-break     append a line break to the JSON output
  -i|--init           create the configuration file with default values
  -o|--output <file>  write the JSON output to a file
`, &Input{Args: []string{"-i"}})
	mustSucceed(t, err)
	for name, expected := range map[string]bool{"init": true, "i": true, "line-break": false, "l": false} {
		flag, err := GetFlag(scanned, name)
		mustSucceed(t, err)
		if flag != expected {
			t.Errorf(`expected %v for "%s"`, expected, name)
		}
	}
	_, err = GetFlag(scanned, "o")
	expectError(t, err, `"o" requires a value`)
	_, err = GetFlag(scanned, "dummy")
	expectError(t, err, `unknown option "dummy"`)
}
