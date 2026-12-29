// Package i18n holds the messages the server sends to people.
// Adding a language means adding one file to locales/.
package i18n

import (
	"embed"
	"encoding/json"
	"fmt"
	"maps"
	"path"
	"slices"
	"strings"
)

const Fallback = "en"

//go:embed locales/*.json
var files embed.FS

type Catalog struct {
	messages map[string]map[string]string
}

func New() (*Catalog, error) {
	entries, err := files.ReadDir("locales")
	if err != nil {
		return nil, err
	}
	c := &Catalog{messages: map[string]map[string]string{}}
	for _, e := range entries {
		data, err := files.ReadFile(path.Join("locales", e.Name()))
		if err != nil {
			return nil, err
		}
		var m map[string]string
		if err := json.Unmarshal(data, &m); err != nil {
			return nil, fmt.Errorf("%s: %w", e.Name(), err)
		}
		c.messages[strings.TrimSuffix(e.Name(), ".json")] = m
	}
	return c, nil
}

func (c *Catalog) T(lang, key string) string {
	for _, l := range []string{lang, Fallback} {
		if s, ok := c.messages[l][key]; ok {
			return s
		}
	}
	return key
}

func (c *Catalog) Languages() []string { return slices.Sorted(maps.Keys(c.messages)) }

func (c *Catalog) Supports(lang string) bool {
	_, ok := c.messages[lang]
	return ok
}
