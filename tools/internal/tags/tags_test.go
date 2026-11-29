package tags

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

const sample = `llm:
  en: llm
  label_pt: LLM
  label_en: LLM
  aliases: [llms, large-language-models, modelos-de-linguagem]
  description: "Modelos de linguagem grandes."
tdah:
  en: adhd
  label_pt: TDAH
  label_en: ADHD
  aliases: [deficit-de-atencao]
automacao-industrial:
  en: industrial-automation
  label_pt: Automação industrial
  label_en: Industrial automation
`

func mustParse(t *testing.T, s string) *Registry {
	t.Helper()
	r, err := Parse([]byte(s))
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func TestParseAndResolve(t *testing.T) {
	r := mustParse(t, sample)
	if len(r.Problems()) != 0 {
		t.Fatalf("problemas inesperados: %v", r.Problems())
	}
	if r.Len() != 3 || r.Tags()[0].Key != "llm" {
		t.Errorf("ordem/quantidade: %+v", r.Tags())
	}
	cases := []struct {
		in   string
		key  string
		kind Kind
	}{
		{"llm", "llm", Canonical},
		{"llms", "llm", Alias},
		{"deficit-de-atencao", "tdah", Alias},
		{"adhd", "", Unknown}, // tag EN não vale como tag PT
		{"nada", "", Unknown},
	}
	for _, c := range cases {
		if k, kind := r.Resolve(c.in); k != c.key || kind != c.kind {
			t.Errorf("Resolve(%q) = %q, %v; quero %q, %v", c.in, k, kind, c.key, c.kind)
		}
	}
	if k, ok := r.FromEN("adhd"); !ok || k != "tdah" {
		t.Errorf("FromEN(adhd) = %q, %v", k, ok)
	}
	en, bad := r.ToEN([]string{"tdah", "llm", "llms", "x"})
	if !reflect.DeepEqual(en, []string{"adhd", "llm"}) || !reflect.DeepEqual(bad, []string{"llms", "x"}) {
		t.Errorf("ToEN = %v, %v", en, bad)
	}
}

func TestEmptyAndMissing(t *testing.T) {
	for _, s := range []string{"", "{}\n", "# só comentário\n{}\n"} {
		r := mustParse(t, s)
		if r.Len() != 0 || len(r.Problems()) != 0 {
			t.Errorf("Parse(%q): %d tags, %v", s, r.Len(), r.Problems())
		}
	}
	r, err := Load(t.TempDir())
	if err != nil || r.Len() != 0 {
		t.Errorf("Load sem arquivo: %v, %v", r, err)
	}
}

func TestRegistryProblems(t *testing.T) {
	cases := map[string]struct{ yaml, want string }{
		"chave inválida": {"LLM:\n  en: llm\n  label_pt: a\n  label_en: a\n", "chave \"LLM\" inválida"},
		"sem en":         {"llm:\n  label_pt: a\n  label_en: a\n", "sem o campo en"},
		"en inválida":    {"llm:\n  en: Big LLM\n  label_pt: a\n  label_en: a\n", "en \"Big LLM\" inválida"},
		"en repetida":    {"a:\n  en: x\n  label_pt: a\n  label_en: a\nb:\n  en: x\n  label_pt: b\n  label_en: b\n", "mesma tag em inglês"},
		"sem rótulo":     {"llm:\n  en: llm\n  label_en: a\n", "sem label_pt"},
		"alias = chave":  {"a:\n  en: a\n  label_pt: a\n  label_en: a\nb:\n  en: b\n  label_pt: b\n  label_en: b\n  aliases: [a]\n", "é a chave de outra tag"},
		"alias repetido": {"a:\n  en: a\n  label_pt: a\n  label_en: a\n  aliases: [x]\nb:\n  en: b\n  label_pt: b\n  label_en: b\n  aliases: [x]\n", "aparece nas tags"},
		"alias própria":  {"a:\n  en: a\n  label_pt: a\n  label_en: a\n  aliases: [a]\n", "igual à própria chave"},
		"alias inválido": {"a:\n  en: a\n  label_pt: a\n  label_en: a\n  aliases: [Ação]\n", "alias \"Ação\" inválido"},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			r := mustParse(t, c.yaml)
			if !strings.Contains(strings.Join(r.Problems(), "\n"), c.want) {
				t.Errorf("problemas = %v, quero conter %q", r.Problems(), c.want)
			}
		})
	}
	r := mustParse(t, "a:\n  en: a\n  label_pt: a\n  label_en: a\na:\n  en: b\n  label_pt: b\n  label_en: b\n")
	if !strings.Contains(strings.Join(r.Problems(), "\n"), "cadastrada duas vezes") {
		t.Errorf("chave duplicada: problemas = %v", r.Problems())
	}
}

func TestSuggest(t *testing.T) {
	r := mustParse(t, sample)
	cases := map[string]string{
		"llm":               "llm",
		"LLMs":              "llm",
		"lm":                "llm",
		"modelos-linguagem": "llm",
		"tdha":              "tdah",
		"automacao":         "automacao-industrial",
		"industrial":        "automacao-industrial",
		"adhd":              "tdah",
		"culinaria":         "",
	}
	for in, want := range cases {
		got := r.Suggest(in)
		first := ""
		if len(got) > 0 {
			first = got[0]
		}
		if first != want {
			t.Errorf("Suggest(%q) = %v, quero primeiro %q", in, got, want)
		}
	}
}

func TestSearch(t *testing.T) {
	r := mustParse(t, sample)
	keys := func(ts []Tag) string {
		var s []string
		for _, t := range ts {
			s = append(s, t.Key)
		}
		return strings.Join(s, " ")
	}
	if got := keys(r.Search("")); got != "automacao-industrial llm tdah" {
		t.Errorf("Search vazio = %q", got)
	}
	if got := keys(r.Search("grandes")); got != "llm" {
		t.Errorf("Search pela descrição = %q", got)
	}
	if got := keys(r.Search("xyz")); got != "" {
		t.Errorf("Search sem resultado = %q", got)
	}
}

func TestLevenshtein(t *testing.T) {
	cases := []struct {
		a, b string
		d    int
	}{{"", "", 0}, {"a", "", 1}, {"llm", "llms", 1}, {"tdah", "tdha", 2}, {"ação", "acao", 2}}
	for _, c := range cases {
		if d := Levenshtein(c.a, c.b); d != c.d {
			t.Errorf("Levenshtein(%q, %q) = %d, quero %d", c.a, c.b, d, c.d)
		}
	}
}

func TestValidate(t *testing.T) {
	r := mustParse(t, sample)
	ok := Tag{Key: "go", EN: "go", LabelPT: "Go", LabelEN: "Go", Aliases: []string{"golang"}}
	if err := r.Validate(ok); err != nil {
		t.Errorf("tag válida recusada: %v", err)
	}
	cases := map[string]Tag{
		"já existe":      {Key: "llm", EN: "x", LabelPT: "x", LabelEN: "x"},
		"já é alias":     {Key: "llms", EN: "x", LabelPT: "x", LabelEN: "x"},
		"en em uso":      {Key: "x", EN: "adhd", LabelPT: "x", LabelEN: "x"},
		"alias de outra": {Key: "x", EN: "x", LabelPT: "x", LabelEN: "x", Aliases: []string{"llms"}},
		"alias é chave":  {Key: "x", EN: "x", LabelPT: "x", LabelEN: "x", Aliases: []string{"tdah"}},
		"sem rótulo":     {Key: "x", EN: "x"},
		"chave inválida": {Key: "Go Lang", EN: "x", LabelPT: "x", LabelEN: "x"},
		"alias repetido": {Key: "x", EN: "x", LabelPT: "x", LabelEN: "x", Aliases: []string{"y", "y"}},
	}
	for name, tag := range cases {
		if err := r.Validate(tag); err == nil {
			t.Errorf("%s: esperava erro", name)
		}
	}
}

func TestAddKeepsCommentsAndOrder(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, File)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	header := "# Tags controladas do blog.\n# Veja make tags e make tag-add.\n"
	if err := os.WriteFile(path, []byte(header+"{}\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	add := func(tag Tag) {
		t.Helper()
		if err := Add(root, tag); err != nil {
			t.Fatal(err)
		}
	}
	add(Tag{Key: "tdah", EN: "adhd", LabelPT: "TDAH", LabelEN: "ADHD", Aliases: []string{"deficit-de-atencao"}})
	add(Tag{Key: "automacao-industrial", EN: "industrial-automation", LabelPT: "Automação industrial", LabelEN: "Industrial automation", Description: "CLPs, SCADA: e afins."})
	add(Tag{Key: "llm", EN: "llm", LabelPT: "LLM", LabelEN: "LLM"})

	b, _ := os.ReadFile(path)
	got := string(b)
	want := header + `automacao-industrial:
  en: industrial-automation
  label_pt: "Automação industrial"
  label_en: "Industrial automation"
  description: "CLPs, SCADA: e afins."
llm:
  en: llm
  label_pt: LLM
  label_en: LLM
tdah:
  en: adhd
  label_pt: TDAH
  label_en: ADHD
  aliases: [deficit-de-atencao]
`
	if got != want {
		t.Errorf("arquivo:\n%s\nquero:\n%s", got, want)
	}
	r, err := Load(root)
	if err != nil || r.Len() != 3 || len(r.Problems()) != 0 {
		t.Errorf("releitura: %v %v %v", r.Len(), r.Problems(), err)
	}
	if err := Add(root, Tag{Key: "llm", EN: "x", LabelPT: "x", LabelEN: "x"}); err == nil {
		t.Error("Add de tag existente deveria falhar")
	}
}

func TestAddWithoutFile(t *testing.T) {
	root := t.TempDir()
	if err := Add(root, Tag{Key: "go", EN: "go", LabelPT: "Go", LabelEN: "Go"}); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(filepath.Join(root, File))
	if string(b) != "go:\n  en: go\n  label_pt: Go\n  label_en: Go\n" {
		t.Errorf("arquivo novo:\n%s", b)
	}
}
