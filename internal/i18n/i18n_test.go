package i18n

import "testing"

func TestEveryLanguageHasEveryKey(t *testing.T) {
	c, err := New()
	if err != nil {
		t.Fatal(err)
	}
	for _, lang := range c.Languages() {
		for key := range c.messages["en"] {
			if c.messages[lang][key] == "" {
				t.Errorf("%s: missing %q", lang, key)
			}
		}
		if len(c.messages[lang]) != len(c.messages["en"]) {
			t.Errorf("%s: has keys that en lacks", lang)
		}
	}
}

func TestFallback(t *testing.T) {
	c, err := New()
	if err != nil {
		t.Fatal(err)
	}
	if got := c.T("fr", "app.name"); got != "Seriema" {
		t.Errorf("got %q", got)
	}
	if got := c.T("en", "no.such.key"); got != "no.such.key" {
		t.Errorf("got %q", got)
	}
	if !c.Supports("pt-BR") || c.Supports("fr") {
		t.Error("unexpected language support")
	}
}
