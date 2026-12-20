package sshconfig

import (
	"io"
	"strings"

	"github.com/ThanuMahee12/shellrc/internal/domain/model"

	"github.com/kevinburke/ssh_config"
)

// Parse reads OpenSSH client config via kevinburke/ssh_config and returns the
// concrete Host blocks it defines as model.Hosts, directives preserved in order.
// It skips the implicit global block, wildcard/pattern blocks (Host *, 10.*),
// multi-pattern blocks (Host a b), and non-directive nodes (comments, includes).
func (Codec) Parse(r io.Reader) ([]model.Host, error) {
	cfg, err := ssh_config.Decode(r)
	if err != nil {
		return nil, err
	}

	var hosts []model.Host
	for _, h := range cfg.Hosts {
		if len(h.Patterns) != 1 {
			continue // implicit global or multi-pattern block
		}
		alias := h.Patterns[0].String()
		if alias == "" || isPattern(alias) {
			continue // wildcard/pattern block, not a concrete host
		}

		mh := model.Host{Alias: alias}
		for _, node := range h.Nodes {
			kv, ok := node.(*ssh_config.KV)
			if !ok {
				continue // comment, empty line, include, etc.
			}
			key := strings.TrimSpace(kv.Key)
			if key == "" {
				continue
			}
			mh.Directives = append(mh.Directives, model.Directive{
				Keyword: model.Canonical(key),
				Value:   strings.TrimSpace(kv.Value),
			})
		}
		hosts = append(hosts, mh)
	}
	return hosts, nil
}

// isPattern reports whether a host token is an OpenSSH pattern rather than a
// concrete name (contains * ? or a ! negation).
func isPattern(s string) bool { return strings.ContainsAny(s, "*?!") }
