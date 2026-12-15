package cargs

import "testing"

func checkOpts(t *testing.T, opts []opt, short, long, val string) {
	t.Helper()
	if len(opts) != 1 {
		t.Fatalf("expected 1 option, got %d", len(opts))
	}
	if opts[0].short != short || opts[0].long != long || opts[0].val != val {
		t.Errorf(`expected {"%s", "%s", "%s"}, got {"%s", "%s", "%s"}`,
			short, long, val, opts[0].short, opts[0].long, opts[0].val)
	}
}

func TestAnalyseNoOpts(t *testing.T) {
	if opts := analyseUsage("", false, false); len(opts) != 0 {
		t.Errorf("expected no options, got %d", len(opts))
	}
}

func TestAnalyseNoOptionsLine(t *testing.T) {
	opts := analyseUsage(`
Options:
  -l|--line-break     append a line break to the JSON output
`, true, false)
	checkOpts(t, opts, "l", "line-break", "")
}

func TestAnalyseFlag(t *testing.T) {
	opts := analyseUsage(`
Options:
  -l|--line-break  append a line break to the JSON output
`, false, false)
	checkOpts(t, opts, "l", "line-break", "")
}

func TestAnalyseShortFlag(t *testing.T) {
	opts := analyseUsage(`
Options:
  -l  append a line break to the JSON output
`, false, false)
	checkOpts(t, opts, "l", "", "")
}

func TestAnalyseLongFlag(t *testing.T) {
	opts := analyseUsage(`
Options:
  --line-break  append a line break to the JSON output
`, false, false)
	checkOpts(t, opts, "", "line-break", "")
}

func TestAnalyseNegativeFlag(t *testing.T) {
	opts := analyseUsage(`
Options:
  --no-line-break  do not append a line break to the JSON output
`, false, false)
	checkOpts(t, opts, "", "line-break", "")
}

func TestAnalyseNoNegative(t *testing.T) {
	opts := analyseUsage(`
Options:
  --no-line-break  do not append a line break to the JSON output
`, false, true)
	checkOpts(t, opts, "", "no-line-break", "")
}

func TestAnalyseVal(t *testing.T) {
	opts := analyseUsage(`
Options:
  -o|--output <file>  write the JSON output to a file
`, false, false)
	checkOpts(t, opts, "o", "output", "file")
}

func TestAnalyseShortVal(t *testing.T) {
	opts := analyseUsage(`
Options:
  -o <file>  write the JSON output to a file
`, false, false)
	checkOpts(t, opts, "o", "", "file")
}

func TestAnalyseLongVal(t *testing.T) {
	opts := analyseUsage(`
Options:
  --output [file]  write the JSON output to a file
`, false, false)
	checkOpts(t, opts, "", "output", "file")
}

func TestAnalyseCommaAndCRLF(t *testing.T) {
	opts := analyseUsage("\r\nOptions:\r\n  -o, --output <file>  write the JSON output to a file\r\n", false, false)
	checkOpts(t, opts, "o", "output", "file")
}
