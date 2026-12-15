package cargs

import (
	"strings"

	pcre "github.com/GRbit/go-pcre/v2"
	debug "github.com/prantlf/go-debug"
)

var d = debug.NewDebug("cargs")

var reDef = pcre.MustCompile(`^\s*-([^\-])?(?:[|,]\s*-)?(?:-([^ ]+))?(?:\s+[<\[]([^>\]]+)[>\]])?`, 0)

type opt struct {
	short string
	long  string
	val   string
}

func analyseUsage(text string, anywhere bool, noNegative bool) []opt {
	var opts []opt
	inOpts := false
	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimSuffix(line, "\r")
		if inOpts || anywhere {
			if line == "" && !anywhere {
				break
			}
			m := reDef.NewMatcherString(line, 0)
			if m.Matches {
				d.Log(`option matched: "%s"`, line)
				o := opt{
					short: m.GroupString(1),
					long:  m.GroupString(2),
					val:   m.GroupString(3),
				}
				if !noNegative && strings.HasPrefix(o.long, "no-") {
					origName := o.long
					o.long = o.long[3:]
					d.Log(`option short: "%s", long: "%s" (originally "%s"), value: "%s"`,
						o.short, o.long, origName, o.val)
				} else {
					d.Log(`option short: "%s", long: "%s", value: "%s"`, o.short, o.long, o.val)
				}
				opts = append(opts, o)
			} else {
				d.Log(`option not matched: "%s"`, line)
			}
		} else if strings.Contains(line, "Options:") {
			inOpts = true
		}
	}
	if d.IsEnabled() {
		if len(opts) == 0 {
			d.LogStr("no options detected")
		} else {
			d.Log("%d options detected", len(opts))
		}
	}
	return opts
}
