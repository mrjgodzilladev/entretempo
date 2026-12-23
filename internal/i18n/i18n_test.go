package i18n

import "testing"

func TestTranslator(t *testing.T) {
	tr, err := New("pt-BR")
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	if got := tr.T("pt-BR", "app.tagline"); got != "Agendamentos simples, no seu servidor." {
		t.Fatalf("pt-BR: %q", got)
	}
	if got := tr.T("en", "app.tagline"); got != "Simple scheduling, on your own server." {
		t.Fatalf("en: %q", got)
	}
	if got := tr.T("pt-BR", "missing.key"); got != "missing.key" {
		t.Fatalf("fallback to key: %q", got)
	}
	if got := tr.T("xx", "app.name"); got != "AppointmentHub" {
		t.Fatalf("unknown locale fallback: %q", got)
	}
}

func TestMatch(t *testing.T) {
	tr, err := New("pt-BR")
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	cases := map[string]string{
		"en-US,en;q=0.9": "en",
		"pt-BR,pt;q=0.9": "pt-BR",
		"pt-PT":          "pt-BR",
		"fr-FR,de;q=0.8": "pt-BR",
		"":               "pt-BR",
		"en":             "en",
	}
	for header, want := range cases {
		if got := tr.Match(header); got != want {
			t.Fatalf("Match(%q) = %q, want %q", header, got, want)
		}
	}
}
