# Command-line Arguments

Parses command-line arguments to statically typed options with the help of usage description.

* Legible configuration inferred from the usage instructions text.
* Full control over the usage text.
* Checks for unknown and required options, invalid value types and arithmetic overflow.
* Compatibility with the [getopt and getopt_long] standards.

## Synopsis

Specify usage description and version of the command-line tool. Declare a structure with all command-line options. Import the command-line parser and parse the options and arguments:

```go
import "github.com/prantlf/go-cargs"

// Describe usage of the command-line tool.
const usage = `Converts YAML input to JSON output.

Usage: yaml2json [options] [<yaml-file>]

  <yaml-file>         read the YAML input from a file

Options:
  -o|--output <file>   write the JSON output to a file
  -i|--indent <count>  write the JSON output to a file
  -p|--pretty          print the JSON output with line breaks and indented
  -V|--version         print the version of the executable and exit
  -h|--help            print the usage information and exit

If no input file is specified, it will be read from standard input.

Examples:
  $ yaml2json config.yaml -o config.json -p
  $ cat config.yaml | yaml2json > config.json`

// Declare a structure with all command-line options.
type Opts struct {
  Output string
  Indent int
  Pretty bool
}

// Parse command-line options and arguments.
opts, args, err := cargs.Parse[Opts](usage, &cargs.Input{Version: "0.0.1"})
if err != nil {
  // Report the error.
}
if len(args) > 0 {
  // Process file names from the args slice.
} else {
  // Read from the standard input.
}
```

## Installation

This package uses [PCRE2] via [cgo]. Install the development package of the PCRE2 library first, for example:

```txt
sudo apt-get install libpcre2-dev   # Debian/Ubuntu
brew install pcre2                  # macOS
```

Then add the package to your project:

```txt
go get github.com/prantlf/go-cargs
```

## API

The following functions and types are exported:

### Parse[T any](usage string, input *Input) (*T, []string, error)

Parses the command line, separating options and other arguments. Options will be set to a new instance of the statically-typed structure and other arguments returned as a slice of strings. The list of options will be inferred from the usage description.

```go
import "github.com/prantlf/go-cargs"

const usage = `...

Options:
  -o|--output <file>  write the JSON output to a file
  -p|--pretty         print the JSON output with line breaks and indented

...`

type Opts struct {
  Output string
  Pretty bool
}

opts, args, err := cargs.Parse[Opts](usage, &cargs.Input{Version: "0.0.1"})
```

### ParseTo[T any](usage string, input *Input, opts *T) ([]string, error)

Parses the command line, separating options and other arguments, while setting the field values in an already created object. It can be used to override options initially read from configuration file from the command-line or defaults, for example.

```go
opts := Opts{Output: "out.json"}
args, err := cargs.ParseTo(usage, &cargs.Input{Version: "0.0.1"}, &opts)
```

### Scan(usage string, input *Input) (*Scanned, error)

Parses the command line, only analysing the usage description and splitting command-line argument groups. It can be used for splitting the two phases - analysis and command-line argument processing. The argument processing can be finished by `ParseScanned` or `ParseScannedTo`. Before that, a single option can be obtained by `GetVal`, for example.

```go
input := &cargs.Input{Version: "0.0.1"}
scanned, err := cargs.Scan(usage, input)
...
opts := Opts{Output: "out.json"}
args, err := cargs.ParseScannedTo(scanned, input, &opts)
```

### NeedsVal(scanned *Scanned, argName string) (bool, error)

Checks if the specified argument is valid and returns if it needs a value on the command line. This can be used in a generic code together with `GetVal` and `GetFlag`.

### GetVal(scanned *Scanned, argName string, defVal string) (string, error)

Partially parses the command line to get only the value of one argument. This argument usually decides about default values or other processing before the other command-line arguments will be parsed.

```go
const usage = `...

Options:
  -c|--config <name>  name or path to the configuration file
  -p|--pretty         print the JSON output with line breaks and indented

...`

type Opts struct {
  Pretty bool
}

input := &cargs.Input{Version: "0.0.1"}
scanned, err := cargs.Scan(usage, input)
config, err := cargs.GetVal(scanned, "config", "")
opts := Opts{}
if config != "" {
  // Read the configuration file to opts.
}
args, err := cargs.ParseScannedTo(scanned, input, &opts)
```

### GetFlag(scanned *Scanned, argName string) (bool, error)

Partially parses the command line to test only if the argument is present. This argument usually decides about default values or other processing before the other command-line arguments will be parsed.

```go
const usage = `...

Options:
  -c|--config <name>  name or path to the configuration file
  -i|--init           create the configuration file with default values
  -p|--pretty         print the JSON output with line breaks and indented

...`

input := &cargs.Input{Version: "0.0.1"}
scanned, err := cargs.Scan(usage, input)
if init, _ := cargs.GetFlag(scanned, "i"); init {
  // Write the configuration file with default values.
}
```

### ParseScanned[T any](scanned *Scanned, input *Input) (*T, []string, error)

Finishes parsing the command line using previously analysed usage instructions. Calling the combination of `Scan` and `ParseScanned` is the same as calling `Parse`.

```go
input := &cargs.Input{Version: "0.0.1"}
scanned, err := cargs.Scan(usage, input)
...
opts, args, err := cargs.ParseScanned[Opts](scanned, input)
```

### ParseScannedTo[T any](scanned *Scanned, input *Input, opts *T) ([]string, error)

Finishes parsing the command line using previously analysed usage instructions. Calling the combination of `Scan` and `ParseScannedTo` is the same as calling `ParseTo`.

```go
input := &cargs.Input{Version: "0.0.1"}
scanned, err := cargs.Scan(usage, input)
...
opts := Opts{Output: "out.json"}
args, err := cargs.ParseScannedTo(scanned, input, &opts)
```

### Usage Instructions

The `usage` parameter is the formatted text to be presented as usage instructions. It's supposed to contain a line Starting with `Options:`, which is followed by links listing the options:

    Options:
      -o|--output <file>  write the JSON output to a file
      -p|--pretty         print the JSON output with line breaks and indented

An option-line can contain a short (single-letter) option, a long option or both. The option can be either a boolean flag or an variable with a value.

    -p             a boolean flag, short variant only
    --line-breaks  a boolean flag, long variant only
    -v|--verbose   a boolean flag, both short and long variants
    -o <file>      a variable with a value

Short and long option variants can be delimited either by `|` or by `,`, which can be followed by a space. A value of a variable can be enclose either in `<` and `>`, or in `[` and `]`.

If a negative option is entered, the field in the options structure has to be still positive - without the `No` prefix. This is usually used to declare flags, which are enabled by default and can be disabled by the negative option:

    --no-line-breaks  a boolean flag, long variant only

### Options

Two command-line options will be recognised and processed by the `Parse` function itself:

* `-V|--version` - print the version of the executable and exit
* `-h|--help` - print the usage information and exit

Short (single-letter) options can be condensed together. For example, instead of `-l -p`, you can write `-lp` on the command line.

Only exported fields of the options structure are set. Names of the fields are matched with the command-line option names:

* The long variant of an option will be mapped to its field name. The short variant will be used only if the long variant is missing.
* The names are compared case-insensitively, ignoring dashes (`-`) in the option name and underscores (`_`) in the field name. For example, the option `--line-break` will be stored in the field `LineBreak`.
* No negative names (starting with `No`). If you want to specify a negative option (the short one using a capital letter and the long one starting with `--no-`), you can, but the field has to be positive and assigned the default value `true`. Then you can detect the presence of the negative option by a comparison to `false`.

If you write a short (single-letter) option for a boolean flag in upper-case, it will set the value `false` to the boolean field instead of `true`. If you write a long option for a boolean flag, you can negate its value by prefixing the option with `no-`:

    -P --no-line-breaks

The following field types are supported:

* `bool` for flags, strings, signed and unsigned integers and floats for values.
* Pointers to the types above for optional values. They are allocated only if the option is present on the command line.
* Slices of the types above for options, which can be entered multiple times.
* Types implementing `encoding.TextUnmarshaler` are converted by their method. This can be used for enums. Integer enums can be set from numbers too.
* `rune` and `byte` fields are integers in Go. They can be set from a single character, if they are tagged with `char` (see [below](#advanced)).

Assigning boolean flags or variable values to option fields may fail. For example:

* If there's no field with the long name of the option.
* If the field type is boolean but the option isn't a boolean flag or vice versa.
* If the field type isn't a string and the field value cannot be converted from the string value.
* If the numeric field type is too small to accommodate the number converted from the string value.

An option with a value can be entered multiple times. All values can be stored in a slice, for example:

```go
const usage = `...

Options:
  -n, --numbers <number>  a list of numbers to use

...`

type Opts struct {
  Numbers []int
}
```

### Other Arguments

An option starts with `-` or `--` and has to consist of at least one more letter. A single dash (`-`) isn't an option, but another argument. An argument not starting with a dash (`-`) is a plain argument and not an option.

If you want to handle some argument as other arguments and not as options, put two dashes (`--`) on the command line and appends such arguments behind it. The two dashes (`--`) will be ignored. If you need the two dashes (`--`) as another argument, append them once more after the first ones to the command line.

### Input Fields

The following input fields are available:

| Field                  | Type       | Default     | Description                                                  |
|:-----------------------|:-----------|:------------|:-------------------------------------------------------------|
| `Version`              | `string`   | `"unknown"` | version of the tool to print if `-V|--version` is requested  |
| `Args`                 | `[]string` | `nil`       | raw command-line arguments, `nil` means `os.Args[1:]`        |
| `DisableShortNegative` | `bool`     | `false`     | disables handling uppercase letters as negated options       |
| `IgnoreNumberOverflow` | `bool`     | `false`     | ignores an overflow when converting numbers to option fields |
| `OptionsAnywhere`      | `bool`     | `false`     | do not look for options only after the line with `Options:`  |
| `NoNegativeOptions`    | `bool`     | `false`     | do not recognise options starting with `no-` as negations    |

The `input` parameter can be `nil` to use the default values.

### Advanced

Fields can be customised by the struct tags `cargs` and `split`:

```go
type Opts struct {
  Typ     string `cargs:"type,required"` // custom name, required
  Ignored string `cargs:"-"`             // skipped
  Random  int16  `cargs:",nooverflow"`   // truncate numbers
  Char    rune   `cargs:",char"`         // a single character
  Numbers []int  `split:""`              // "1,2"
  Chars   []rune `cargs:",char" split:";"` // "a;b"
}
```

If the transformation of options name to field name [described above](#options) is not enough, the argument name can be assigned to a specific field by the name in the tag `cargs`. For example, set the command-line argument `type` to a field `Typ`:

```go
const usage = `...

Options:
  -t|--type <type>  file type (text or binary)

...`

type Opts struct {
  Typ string `cargs:"type"`
}
```

If you don't want to disable the checks for arithmetic overflow globally, but only for one field, it's possible by the tag option `nooverflow`. For example:

```go
const usage = `...

Options:
  -r|--random <number>  the value to initialize random number generator with

...`

type Opts struct {
  Random int16 `cargs:",nooverflow"`
}
```

If you require an option to be always entered, it's possible by the tag option `required`. For example:

```go
const usage = `...

Options:
  -f|--file <name>  the name of the output file

...`

type Opts struct {
  File string `cargs:",required"`
}
```

If you want to set a single character to a `rune` or `byte` field, use the tag option `char`. Otherwise the value will be converted from an integer. For example:

```go
const usage = `...

Options:
  -d|--delimiter <char>  the character to delimit columns with

...`

type Opts struct {
  Delimiter rune `cargs:",char"`
}
```

If you need to supply multiple values for an option and you want to use more condensed syntax then repeating the option on the command line, you can supply all values only once, if there's a separator, which otherwise cannot be present within a value. For example, you can supply two comma-delimited integers as `-n 1,2` by the tag `split`:

```go
const usage = `...

Options:
  -n, --numbers <number>  a list of numbers to use

...`

type Opts struct {
  Numbers []int `split:""`
}
```

The usual separator is `,` (comma), used if the tag value is empty. If you need a different one, you can choose the separator by the same tag. For example, you can supply two semicolon-delimited characters as `-c a;b` by the tag `split`:

```go
const usage = `...

Options:
  -c, --chars <char>  allowed characters

...`

type Opts struct {
  Chars []rune `cargs:",char" split:";"`
}
```

### Debugging

Set the environment variable `DEBUG` to `cargs` to print the progress of the parsing to the standard error. See [go-debug] for more information.

## Contributing

In lieu of a formal styleguide, take care to maintain the existing coding style. Lint and test your code.

## License

Copyright (c) 2026 Ferdinand Prantl

Licensed under the MIT license.

[getopt and getopt_long]: https://en.wikipedia.org/wiki/Getopt
[PCRE2]: https://www.pcre.org/
[cgo]: https://pkg.go.dev/cmd/cgo
[go-debug]: https://github.com/prantlf/go-debug
