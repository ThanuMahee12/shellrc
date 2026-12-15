package sshconfig

import (
	"bufio"
	"io"
	"strings"

	"github.com/ThanuMahee12/shellrc/internal/model"
)

// Parse reads OpenSSH client config and returns the concrete Host blocks it
// defines as model.Hosts, directives preserved verbatim and in order so any SSH
// attribute round-trips. It deliberately does NOT follow Include directives and
// skips blocks that are not a single concrete host: wildcard/pattern blocks
// (Host *, Host 10.*), multi-pattern blocks (Host a b), and Match blocks.
func Parse(r io.Reader) ([]model.Host, error) {
	var hosts []model.Host
	var cur *model.Host

	flush := func() {
		if cur != nil {
			hosts = append(hosts, *cur)
			cur = nil
		}
	}

	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		keyword, value := splitDirective(line)

		switch {
		case strings.EqualFold(keyword, "Host"):
			flush()
			alias := firstField(value)
			// Start a block only for a single, concrete (non-pattern) alias;
			// otherwise cur stays nil and the block's directives are ignored.
			if alias != "" && !isPattern(alias) && len(strings.Fields(value)) == 1 {
				cur = &model.Host{Alias: alias}
			}
		case strings.EqualFold(keyword, "Match"):
			flush() // Match blocks aren't modeled; ignore until the next Host.
		default:
			if cur != nil && keyword != "" {
				cur.Directives = append(cur.Directives, model.Directive{
					Keyword: model.Canonical(keyword),
					Value:   value,
				})
			}
		}
	}
	flush()
	return hosts, sc.Err()
}

// splitDirective splits an ssh_config line into keyword and value, accepting
// both "Keyword value" and "Keyword=value" forms.
func splitDirective(line string) (keyword, value string) {
	i := strings.IndexAny(line, " \t=")
	if i < 0 {
		return line, ""
	}
	return line[:i], strings.TrimSpace(strings.TrimLeft(line[i:], " \t="))
}

func firstField(s string) string {
	if f := strings.Fields(s); len(f) > 0 {
		return f[0]
	}
	return ""
}

// isPattern reports whether a host token is an OpenSSH pattern rather than a
// concrete name (contains * ? or a ! negation).
func isPattern(s string) bool { return strings.ContainsAny(s, "*?!") }
