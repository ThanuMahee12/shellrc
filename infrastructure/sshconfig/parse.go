// Package sshconfig converts between OpenSSH config text and shellrc's domain
// model. It lives in the infrastructure ring because it deals with an external
// file FORMAT; it depends inward on domain/model, never the other way around.
package sshconfig

import (
	"bufio"
	"io"
	"strings"

	"github.com/ThanuMahee12/shellrc/domain/model"
)

// Parse reads an OpenSSH client config and returns the concrete Host blocks it
// defines as []model.Host, directives preserved in order.
//
// It handles the common shape — a "Host <alias>" line starting a block, then
// "Keyword value" (or "Keyword=value") lines until the next Host — and skips
// comments, blank lines, wildcard patterns (Host *), and multi-pattern headers
// (Host a b). For full ssh_config coverage (Match, Include, quoting) we can later
// swap in the kevinburke/ssh_config library.
func Parse(r io.Reader) ([]model.Host, error) {
	var hosts []model.Host
	var cur model.Host // the block we're currently filling
	inBlock := false   // are we inside a concrete Host block right now?

	// flush saves the current block (if any) into the result.
	flush := func() {
		if inBlock {
			hosts = append(hosts, cur)
		}
	}

	sc := bufio.NewScanner(r)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue // skip blank lines and comments
		}

		key, value := splitKV(line)

		if strings.EqualFold(key, "Host") {
			flush()         // finish the previous block first
			inBlock = false // assume we'll skip, unless it's a concrete alias
			alias := value
			// skip wildcards (Host *), negations, and multi-pattern headers.
			if alias == "" || isPattern(alias) || strings.ContainsAny(alias, " \t") {
				continue
			}
			cur = model.Host{Host: alias}
			inBlock = true
			continue
		}

		if !inBlock {
			continue // a directive before any Host (the global block) — skip
		}
		cur.Directives = append(cur.Directives, model.Directive{
			Keyword: model.Canonical(key), // normalise casing via the catalog
			Value:   value,
		})
	}
	flush() // don't forget the final block at EOF

	if err := sc.Err(); err != nil {
		return nil, err
	}
	return hosts, nil
}

// splitKV splits one config line into keyword and value. OpenSSH accepts both
// "Keyword value" and "Keyword=value", with arbitrary surrounding spaces.
func splitKV(line string) (key, value string) {
	if i := strings.IndexAny(line, " \t="); i >= 0 {
		key = line[:i]
		value = strings.TrimSpace(strings.TrimLeft(line[i:], " \t="))
		return key, value
	}
	return line, "" // a bare keyword with no value
}

// isPattern reports whether a host token is a wildcard/pattern rather than a
// concrete name (contains * ? or a ! negation).
func isPattern(s string) bool { return strings.ContainsAny(s, "*?!") }
