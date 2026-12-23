// Package i18n loads embedded message catalogs and resolves locales.
package i18n

import (
	"embed"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
)

//go:embed locales/*.json
var localesFS embed.FS

// Translator resolves message keys with fallback to the default locale.
type Translator struct {
	catalogs map[string]map[string]string
	fallback string
}

// New loads all embedded catalogs. fallback must exist.
func New(fallback string) (*Translator, error) {
	entries, err := localesFS.ReadDir("locales")
	if err != nil {
		return nil, fmt.Errorf("read locales: %w", err)
	}
	catalogs := make(map[string]map[string]string, len(entries))
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".json") {
			continue
		}
		raw, err := localesFS.ReadFile("locales/" + e.Name())
		if err != nil {
			return nil, fmt.Errorf("read %s: %w", e.Name(), err)
		}
		var catalog map[string]string
		if err := json.Unmarshal(raw, &catalog); err != nil {
			return nil, fmt.Errorf("parse %s: %w", e.Name(), err)
		}
		catalogs[strings.TrimSuffix(e.Name(), ".json")] = catalog
	}
	if _, ok := catalogs[fallback]; !ok {
		return nil, fmt.Errorf("fallback locale %q has no catalog", fallback)
	}
	return &Translator{catalogs: catalogs, fallback: fallback}, nil
}

// T translates key in locale, falling back to the default locale and then to key.
func (t *Translator) T(locale, key string, args ...any) string {
	msg, ok := t.catalogs[locale][key]
	if !ok {
		msg, ok = t.catalogs[t.fallback][key]
	}
	if !ok {
		msg = key
	}
	if len(args) > 0 {
		return fmt.Sprintf(msg, args...)
	}
	return msg
}

// Locales lists the loaded locales in deterministic order.
func (t *Translator) Locales() []string {
	out := make([]string, 0, len(t.catalogs))
	for k := range t.catalogs {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// Match resolves a simple Accept-Language header against the loaded locales.
func (t *Translator) Match(header string) string {
	for _, part := range strings.Split(header, ",") {
		tag := strings.TrimSpace(strings.SplitN(part, ";", 2)[0])
		if tag == "" || tag == "*" {
			continue
		}
		for _, loc := range t.Locales() {
			if strings.EqualFold(tag, loc) {
				return loc
			}
		}
		lang := strings.SplitN(tag, "-", 2)[0]
		for _, loc := range t.Locales() {
			if strings.EqualFold(strings.SplitN(loc, "-", 2)[0], lang) {
				return loc
			}
		}
	}
	return t.fallback
}
