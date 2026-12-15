// Package cargs parses command-line arguments to statically typed options
// with the help of the usage description.
package cargs

import (
	"encoding"
	"errors"
	"fmt"
	"os"
	"reflect"
	"strconv"
	"strings"
	"sync"
	"unicode/utf8"

	pcre "github.com/GRbit/go-pcre/v2"
	strutil "github.com/prantlf/go-strutil"
)

// Input customises parsing of the command-line arguments.
type Input struct {
	// Version to print if -V|--version is requested.
	Version string
	// Raw command-line arguments, nil means os.Args[1:].
	Args []string
	// Disables handling uppercase letters as negated options.
	DisableShortNegative bool
	// Ignores an overflow when converting numbers to option fields.
	IgnoreNumberOverflow bool
	// Do not look for options only after the line with "Options:".
	OptionsAnywhere bool
	// Do not recognise options starting with "no-" as negations.
	NoNegativeOptions bool
}

// Scanned contains the analysed usage description and split command-line
// arguments, which can be processed by ParseScanned or ParseScannedTo.
type Scanned struct {
	opts  []opt
	args  []string
	usage string
}

var errNoArg = errors.New("argument not found")

var errIncompatible = errors.New("incompatible type")

var reOpt = pcre.MustCompile(`^-(?:([^\-])|-([^ =]+))(?:\s*=(.+))?$`, 0)

var reCond = pcre.MustCompile(`^-\w+$`, 0)

// Parse parses the command line, separating options and other arguments.
// Options will be set to a new instance of the struct T and other arguments
// returned as a slice of strings.
func Parse[T any](usage string, input *Input) (*T, []string, error) {
	opts := new(T)
	cmds, err := ParseTo(usage, input, opts)
	if err != nil {
		return nil, nil, err
	}
	return opts, cmds, nil
}

// ParseScanned finishes parsing the command line using previously analysed
// usage instructions. Calling Scan and ParseScanned is the same as Parse.
func ParseScanned[T any](scanned *Scanned, input *Input) (*T, []string, error) {
	opts := new(T)
	cmds, err := ParseScannedTo(scanned, input, opts)
	if err != nil {
		return nil, nil, err
	}
	return opts, cmds, nil
}

// ParseTo parses the command line, separating options and other arguments,
// while setting the field values in an already created struct.
func ParseTo[T any](usage string, input *Input, opts *T) ([]string, error) {
	scanned, err := Scan(usage, input)
	if err != nil {
		return nil, err
	}
	return ParseScannedTo(scanned, input, opts)
}

// ParseScannedTo finishes parsing the command line using previously analysed
// usage instructions. Calling Scan and ParseScannedTo is the same as ParseTo.
func ParseScannedTo[T any](scanned *Scanned, input *Input, opts *T) ([]string, error) {
	d.LogStr("parse command-line arguments and fill configuration")
	if input == nil {
		input = &Input{}
	}
	if opts == nil {
		return nil, errors.New("options must not be nil")
	}
	cfg := reflect.ValueOf(opts).Elem()
	if cfg.Kind() != reflect.Struct {
		return nil, fmt.Errorf("options must be a struct, not %s", cfg.Type())
	}
	fields := typeFields(cfg.Type())

	defs := scanned.opts
	args := scanned.args
	cmds := []string{}
	var applied []int

	l := len(args)
	i := 0
	for i < l {
		arg := args[i]
		i++

		if arg == "--" {
			d.LogStr("argument separator detected")
			break
		}

		if len(arg) > 1 && arg[0] == '-' {
			switch arg {
			case "-V", "--version":
				out := input.Version
				if out == "" {
					out = "unknown"
				}
				fmt.Println(out)
				os.Exit(0)
			case "-h", "--help":
				fmt.Println(scanned.usage)
				os.Exit(0)
			}

			m, name, err := matchOpt(arg)
			if err != nil {
				return nil, err
			}
			if d.IsEnabled() {
				d.LogStr(`option "` + name + `" detected`)
			}

			idx, flag := findOptAndFlag(defs, name, input)
			if idx < 0 {
				return nil, fmt.Errorf(`unknown option "%s"`, arg)
			}
			o := &defs[idx]
			if o.val != "" {
				var val string
				if m.Present(3) {
					val = m.GroupString(3)
				} else {
					if i == l {
						return nil, fmt.Errorf(`missing value of "%s"`, arg)
					}
					val = args[i]
					i++
				}
				if d.IsEnabled() {
					d.LogStr(`value "` + val + `" used`)
				}
				if err := setVal(cfg, fields, o, val, input); err != nil {
					return nil, err
				}
			} else {
				if m.Present(3) {
					return nil, fmt.Errorf(`extra value of "%s"`, arg)
				}
				if d.IsEnabled() {
					d.LogStr(`flag "` + strconv.FormatBool(flag) + `" used`)
				}
				if err := setFlag(cfg, fields, o, flag); err != nil {
					return nil, err
				}
			}
			applied = append(applied, idx)
		} else {
			cmds = append(cmds, arg)
		}
	}

	if err := checkApplied(fields, defs, applied); err != nil {
		return nil, err
	}

	return append(cmds, args[i:]...), nil
}

// Scan analyses the usage description and splits command-line argument
// groups. The argument processing can be finished by ParseScanned or
// ParseScannedTo. Before that, a single option can be obtained by GetVal.
func Scan(usage string, input *Input) (*Scanned, error) {
	d.LogStr("scan command-line usage and fill options")
	if input == nil {
		input = &Input{}
	}
	opts := analyseUsage(usage, input.OptionsAnywhere, input.NoNegativeOptions)
	rawArgs := input.Args
	if rawArgs == nil {
		rawArgs = os.Args[1:]
	}
	args := splitShortOpts(rawArgs)
	return &Scanned{opts, args, usage}, nil
}

// NeedsVal checks if the specified argument is valid and returns if it needs
// a value on the command line.
func NeedsVal(scanned *Scanned, argName string) (bool, error) {
	if d.IsEnabled() {
		d.LogStr(`check if command-line argument "` + argName + `" has a value`)
	}
	o := findOpt(scanned.opts, argName)
	if o == nil {
		return false, fmt.Errorf(`unknown option "%s"`, argName)
	}
	return o.val != "", nil
}

// GetVal partially parses the command line to get only the value of one
// argument. If the argument isn't present, defVal will be returned.
func GetVal(scanned *Scanned, argName string, defVal string) (string, error) {
	if d.IsEnabled() {
		d.LogStr(`get value of command-line argument "` + argName + `"`)
	}
	o := findOpt(scanned.opts, argName)
	if o == nil {
		return "", fmt.Errorf(`unknown option "%s"`, argName)
	}
	if o.val == "" {
		return "", fmt.Errorf(`"%s" supports no value`, argName)
	}

	val, err := getArg(scanned, o)
	if err == errNoArg {
		return defVal, nil
	}
	return val, err
}

// GetFlag partially parses the command line to test only if the argument
// is present.
func GetFlag(scanned *Scanned, argName string) (bool, error) {
	if d.IsEnabled() {
		d.LogStr(`get command-line flag "` + argName + `"`)
	}
	o := findOpt(scanned.opts, argName)
	if o == nil {
		return false, fmt.Errorf(`unknown option "%s"`, argName)
	}
	if o.val != "" {
		return false, fmt.Errorf(`"%s" requires a value`, argName)
	}

	if _, err := getArg(scanned, o); err != nil {
		if err == errNoArg {
			return false, nil
		}
		return false, err
	}
	return true, nil
}

func getArg(scanned *Scanned, o *opt) (string, error) {
	args := scanned.args

	l := len(args)
	i := 0
	for i < l {
		arg := args[i]
		i++

		if arg == "--" {
			d.LogStr("argument separator detected")
			break
		}

		if len(arg) > 1 && arg[0] == '-' {
			m, name, err := matchOpt(arg)
			if err != nil {
				return "", err
			}
			if d.IsEnabled() {
				d.LogStr(`option "` + name + `" detected`)
			}

			if o.hasName(name) {
				if o.val != "" {
					var val string
					if m.Present(3) {
						val = m.GroupString(3)
					} else {
						if i == l {
							return "", fmt.Errorf(`missing value of "%s"`, arg)
						}
						val = args[i]
					}
					if d.IsEnabled() {
						d.LogStr(`value "` + val + `" found`)
					}
					return val, nil
				}
				if m.Present(3) {
					return "", fmt.Errorf(`unexpected value of "%s"`, arg)
				}
				d.LogStr("flag found")
				return "", nil
			}
		}
	}

	if d.IsEnabled() {
		if o.val != "" {
			d.LogStr("value not found")
		} else {
			d.LogStr("flag not found")
		}
	}
	return "", errNoArg
}

// matchOpt matches an argument starting with "-" and returns the matcher
// with the option name in the group 1 or 2 and the value in the group 3.
func matchOpt(arg string) (*pcre.Matcher, string, error) {
	m := reOpt.NewMatcherString(arg, 0)
	if m.Error != nil {
		return nil, "", m.Error
	}
	if !m.Matches {
		return nil, "", fmt.Errorf(`invalid argument "%s"`, arg)
	}
	switch {
	case m.Present(1):
		return m, m.GroupString(1), nil
	case m.Present(2):
		return m, m.GroupString(2), nil
	default:
		return nil, "", fmt.Errorf(`malformed argument "%s"`, arg)
	}
}

func splitShortOpts(rawArgs []string) []string {
	args := make([]string, 0, len(rawArgs))

	l := len(rawArgs)
	i := 0
	for i < l {
		arg := rawArgs[i]
		if arg == "--" {
			break
		}

		i++
		if len(arg) > 1 && arg[0] == '-' && arg[1] != '-' {
			if reCond.MatchStringWFlags(arg, 0) {
				if d.IsEnabled() {
					d.LogStr(`splitting "` + arg + `" to separate options`)
				}
				for j := 1; j < len(arg); j++ {
					args = append(args, "-"+arg[j:j+1])
				}
				continue
			}
			if d.IsEnabled() {
				d.LogStr(`keeping "` + arg + `" as single option`)
			}
		}
		args = append(args, arg)
	}

	return append(args, rawArgs[i:]...)
}

// findOptAndFlag returns the index of the option definition and the flag
// value, which is false for negated options. The index is -1 if not found.
func findOptAndFlag(opts []opt, arg string, input *Input) (int, bool) {
	flag := true
	name := arg
	if !input.NoNegativeOptions && strings.HasPrefix(arg, "no-") {
		flag = false
		name = arg[3:]
	}
	shortNegative := !input.DisableShortNegative && !input.NoNegativeOptions

	for i := range opts {
		o := &opts[i]
		if len(name) == 1 {
			if name == o.short {
				return i, !shortNegative || name[0] >= 'a'
			} else if shortNegative && len(o.short) == 1 && name[0]&^32 == o.short[0]&^32 {
				return i, name[0] >= 'a'
			}
		} else if name == o.long {
			return i, flag
		}
	}
	return -1, false
}

func findOpt(opts []opt, name string) *opt {
	for i := range opts {
		if name == opts[i].short || name == opts[i].long {
			return &opts[i]
		}
	}
	return nil
}

func (o *opt) hasName(name string) bool {
	if len(name) == 1 {
		return name == o.short
	}
	return name == o.long
}

// fieldName returns the name of the option used for matching struct fields.
func (o *opt) fieldName() string {
	if o.long != "" {
		return strutil.ReplaceByte(o.long, '-', '_')
	}
	return o.short
}

func (o *opt) name() string {
	if o.short != "" {
		if o.long != "" {
			return o.short + "|" + o.long
		}
		return o.short
	}
	return o.long
}

type fieldInfo struct {
	index      int
	goName     string
	argName    string
	required   bool
	nooverflow bool
	char       bool
	split      string
}

var fieldCache sync.Map

// typeFields returns metadata of exported struct fields read from the tags:
//
//	cargs:"name,required,nooverflow,char" or cargs:"-"
//	split:";"
func typeFields(t reflect.Type) []fieldInfo {
	if fields, ok := fieldCache.Load(t); ok {
		return fields.([]fieldInfo)
	}

	fields := make([]fieldInfo, 0, t.NumField())
	for idx := 0; idx < t.NumField(); idx++ {
		sf := t.Field(idx)
		if !sf.IsExported() {
			continue
		}
		f := fieldInfo{index: idx, goName: sf.Name}
		tag := sf.Tag.Get("cargs")
		if tag == "-" {
			continue
		}
		name, opts, _ := strings.Cut(tag, ",")
		f.argName = name
		for opts != "" {
			var opt string
			opt, opts, _ = strings.Cut(opts, ",")
			switch opt {
			case "required":
				f.required = true
			case "nooverflow":
				f.nooverflow = true
			case "char":
				f.char = true
			}
		}
		if split, ok := sf.Tag.Lookup("split"); ok {
			if split == "" {
				split = ","
			}
			f.split = split
		}
		fields = append(fields, f)
	}

	actual, _ := fieldCache.LoadOrStore(t, fields)
	return actual.([]fieldInfo)
}

// matches checks if the option should be stored in the field. The field
// name is compared with the option name case-insensitively and ignoring
// dashes and underscores, unless the name is set by the tag explicitly.
func (f *fieldInfo) matches(o *opt) bool {
	if f.argName != "" {
		return f.argName == o.long || f.argName == o.short || f.argName == o.fieldName()
	}
	return sameName(o.fieldName(), f.goName)
}

func (f *fieldInfo) name() string {
	if f.argName != "" {
		return f.argName
	}
	return f.goName
}

func sameName(name string, goName string) bool {
	i, j := 0, 0
	for {
		for i < len(name) && name[i] == '_' {
			i++
		}
		for j < len(goName) && goName[j] == '_' {
			j++
		}
		if i == len(name) || j == len(goName) {
			return i == len(name) && j == len(goName)
		}
		if lowerASCII(name[i]) != lowerASCII(goName[j]) {
			return false
		}
		i++
		j++
	}
}

func lowerASCII(c byte) byte {
	if c >= 'A' && c <= 'Z' {
		return c + 'a' - 'A'
	}
	return c
}

func checkApplied(fields []fieldInfo, opts []opt, applied []int) error {
	valid := make(map[int]bool, len(applied))

	for idx := range fields {
		f := &fields[idx]
		if d.IsEnabled() {
			notRequired := "not "
			if f.required {
				notRequired = ""
			}
			d.LogStr(`checking field "` + f.goName + `", a ` + notRequired + `required argument "` + f.name() + `"`)
		}

		found := false
		for _, i := range applied {
			if f.matches(&opts[i]) {
				valid[i] = true
				found = true
				break
			}
		}

		if f.required && !found {
			return fmt.Errorf("missing required %s", f.name())
		}
	}

	for _, i := range applied {
		if !valid[i] {
			return fmt.Errorf("inapplicable argument %s", opts[i].name())
		}
	}
	return nil
}

func setVal(cfg reflect.Value, fields []fieldInfo, o *opt, val string, input *Input) error {
	for idx := range fields {
		f := &fields[idx]
		if !f.matches(o) {
			continue
		}
		ino := f.nooverflow || input.IgnoreNumberOverflow

		if d.IsEnabled() {
			split := "no splitting"
			if f.split != "" {
				split = `split with "` + f.split + `"`
			}
			overflow := "checked"
			if ino {
				overflow = "ignored"
			}
			d.LogStr(`setting value field "` + f.goName + `" using argument "` + f.name() + `", ` +
				split + ", overflow " + overflow)
		}

		fv := cfg.Field(f.index)
		if err := setField(fv, val, f, ino); err != nil {
			if err == errIncompatible {
				return fmt.Errorf("%s incompatible with %s of %s.%s", o.name(), fv.Type(), cfg.Type(), f.goName)
			}
			return err
		}
	}
	return nil
}

func setField(v reflect.Value, val string, f *fieldInfo, ino bool) error {
	if v.Kind() == reflect.Pointer {
		if !v.IsNil() {
			return setField(v.Elem(), val, f, ino)
		}
		ptr := reflect.New(v.Type().Elem())
		if err := setField(ptr.Elem(), val, f, ino); err != nil {
			return err
		}
		v.Set(ptr)
		return nil
	}

	if v.Kind() == reflect.Slice && !implementsUnmarshaler(v) {
		vals := []string{val}
		if f.split != "" {
			vals = strings.Split(val, f.split)
		}
		arr := v
		for _, item := range vals {
			elem := reflect.New(v.Type().Elem()).Elem()
			if err := setScalar(elem, item, f, ino); err != nil {
				return err
			}
			arr = reflect.Append(arr, elem)
		}
		v.Set(arr)
		return nil
	}

	return setScalar(v, val, f, ino)
}

var textUnmarshalerType = reflect.TypeOf((*encoding.TextUnmarshaler)(nil)).Elem()

func implementsUnmarshaler(v reflect.Value) bool {
	return v.CanAddr() && v.Addr().Type().Implements(textUnmarshalerType)
}

func setScalar(v reflect.Value, val string, f *fieldInfo, ino bool) error {
	kind := v.Kind()
	if implementsUnmarshaler(v) {
		// Enums can be set by their numeric values too.
		if isIntKind(kind) && isNumeric(val) {
			return setInt(v, val, ino)
		}
		return v.Addr().Interface().(encoding.TextUnmarshaler).UnmarshalText([]byte(val))
	}

	switch {
	case f.char && (kind == reflect.Int32 || kind == reflect.Uint8):
		return setChar(v, val)
	case isIntKind(kind):
		return setInt(v, val, ino)
	case kind == reflect.Float32 || kind == reflect.Float64:
		return setFloat(v, val, ino)
	case kind == reflect.String:
		v.SetString(val)
		return nil
	default:
		return errIncompatible
	}
}

func isNumeric(val string) bool {
	if val != "" && val[0] == '-' {
		val = val[1:]
	}
	return val != "" && val[0] >= '0' && val[0] <= '9'
}

func isIntKind(kind reflect.Kind) bool {
	return kind >= reflect.Int && kind <= reflect.Uintptr
}

func isUintKind(kind reflect.Kind) bool {
	return kind >= reflect.Uint && kind <= reflect.Uintptr
}

func overflowError(val string, v reflect.Value) error {
	return fmt.Errorf(`unable to convert "%s" to %s`, val, v.Type())
}

func setInt(v reflect.Value, val string, ino bool) error {
	unsigned := isUintKind(v.Kind())
	if unsigned {
		if n, err := strconv.ParseUint(val, 10, 64); err == nil {
			if v.OverflowUint(n) {
				if !ino {
					return overflowError(val, v)
				}
				d.LogStr(`forcing conversion of "` + val + `"`)
			}
			v.SetUint(n)
			return nil
		}
	}

	n, err := strconv.ParseInt(val, 10, 64)
	if err != nil {
		if errors.Is(err, strconv.ErrRange) {
			return overflowError(val, v)
		}
		return fmt.Errorf(`"%s" is not an integer`, val)
	}
	if unsigned {
		// Only negative numbers fail to be parsed as unsigned.
		if !ino {
			return overflowError(val, v)
		}
		d.LogStr(`forcing conversion of "` + val + `"`)
		v.SetUint(uint64(n))
		return nil
	}
	if v.OverflowInt(n) {
		if !ino {
			return overflowError(val, v)
		}
		d.LogStr(`forcing conversion of "` + val + `"`)
	}
	v.SetInt(n)
	return nil
}

func setFloat(v reflect.Value, val string, ino bool) error {
	n, err := strconv.ParseFloat(val, 64)
	if err != nil {
		if !errors.Is(err, strconv.ErrRange) {
			return fmt.Errorf(`"%s" is not a number`, val)
		}
		if !ino {
			return overflowError(val, v)
		}
	}
	if v.OverflowFloat(n) {
		if !ino {
			return overflowError(val, v)
		}
		d.LogStr(`forcing conversion of "` + val + `"`)
	}
	v.SetFloat(n)
	return nil
}

func setChar(v reflect.Value, val string) error {
	if v.Kind() == reflect.Int32 {
		r, size := utf8.DecodeRuneInString(val)
		if size == 0 || size != len(val) || r == utf8.RuneError && size == 1 {
			return fmt.Errorf(`unable to convert "%s" to a single character`, val)
		}
		v.SetInt(int64(r))
		return nil
	}
	if len(val) != 1 {
		return fmt.Errorf(`unable to convert "%s" to a single character`, val)
	}
	v.SetUint(uint64(val[0]))
	return nil
}

func setFlag(cfg reflect.Value, fields []fieldInfo, o *opt, flag bool) error {
	for idx := range fields {
		f := &fields[idx]
		if !f.matches(o) {
			continue
		}
		if d.IsEnabled() {
			d.LogStr(`setting flag "` + f.goName + `" using argument "` + f.name() + `" to "` +
				strconv.FormatBool(flag) + `"`)
		}

		fv := cfg.Field(f.index)
		switch {
		case fv.Kind() == reflect.Bool:
			fv.SetBool(flag)
		case fv.Kind() == reflect.Pointer && fv.Type().Elem().Kind() == reflect.Bool:
			ptr := reflect.New(fv.Type().Elem())
			ptr.Elem().SetBool(flag)
			fv.Set(ptr)
		default:
			return fmt.Errorf("%s incompatible with flag %s.%s", o.name(), cfg.Type(), f.goName)
		}
	}
	return nil
}
