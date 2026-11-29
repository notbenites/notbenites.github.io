package main

import (
	"bufio"
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func newRoot(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "content"), 0o755); err != nil {
		t.Fatal(err)
	}
	return root
}

func TestRunNewReadsTitleFromStdin(t *testing.T) {
	root := newRoot(t)
	var out, errb bytes.Buffer
	code := run([]string{"-root", root, "new"}, strings.NewReader("Meu Post\n"), &out, &errb)
	if code != 0 {
		t.Fatalf("código %d: %s", code, errb.String())
	}
	if !strings.Contains(out.String(), "Título do post:") || !strings.Contains(out.String(), "/meu-post/index.md") {
		t.Errorf("saída: %s", out.String())
	}
}

func TestRunCheck(t *testing.T) {
	root := newRoot(t)
	var out, errb bytes.Buffer
	if code := run([]string{"-root", root, "check"}, nil, &out, &errb); code != 0 {
		t.Fatalf("check vazio: código %d: %s", code, errb.String())
	}
	p := filepath.Join(root, "content/2026/11/29/x/index.md")
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte("---\ntitle: \"x\"\ndate: 2026-11-29\ndraft: false\ntags: [a]\ndescription: \"d\"\n---\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	errb.Reset()
	if code := run([]string{"-root", root, "check"}, nil, &out, &errb); code != 1 {
		t.Errorf("esperava código 1, veio %d", code)
	}
	if !strings.Contains(errb.String(), "ERRO content/2026/11/29/x/index.md: date") || !strings.Contains(errb.String(), "erro(s)") {
		t.Errorf("stderr: %s", errb.String())
	}
}

func TestRunUsageErrors(t *testing.T) {
	root := newRoot(t)
	var out, errb bytes.Buffer
	for _, args := range [][]string{{}, {"-root", root}, {"-root", root, "voar"}} {
		if code := run(args, nil, &out, &errb); code != 2 {
			t.Errorf("run(%v) = %d, quero 2", args, code)
		}
	}
	if code := run([]string{"-root", t.TempDir(), "check"}, nil, &out, &errb); code != 1 {
		t.Errorf("raiz sem content/: código %d", code)
	}
	if code := run([]string{"-root", root, "publish", "-slug", "nada"}, nil, &out, &errb); code != 1 {
		t.Errorf("publish de slug inexistente: código %d", code)
	}
}

func TestRunNewAsksDescriptionAndTags(t *testing.T) {
	root := newRoot(t)
	var out, errb bytes.Buffer
	in := strings.NewReader("Este é um título de um post\nUma frase.\nLLM, Go\n")
	if code := run([]string{"-root", root, "new"}, in, &out, &errb); code != 0 {
		t.Fatalf("código %d: %s", code, errb.String())
	}
	matches, _ := filepath.Glob(filepath.Join(root, "content/*/*/*/este-e-um-titulo-de-um-post/index.md"))
	if len(matches) != 1 {
		t.Fatalf("post não criado; saída: %s", out.String())
	}
	b, _ := os.ReadFile(matches[0])
	if !strings.Contains(string(b), "description: \"Uma frase.\"\ntags: [llm, go]\n") {
		t.Errorf("arquivo:\n%s", b)
	}
}

func TestRunNewBlankOptionalFields(t *testing.T) {
	root := newRoot(t)
	var out, errb bytes.Buffer
	if code := run([]string{"-root", root, "new", "-title", "Post"}, strings.NewReader("\n\n"), &out, &errb); code != 0 {
		t.Fatalf("código %d: %s", code, errb.String())
	}
	matches, _ := filepath.Glob(filepath.Join(root, "content/*/*/*/post/index.md"))
	b, _ := os.ReadFile(matches[0])
	if !strings.Contains(string(b), "description: \"\"\ntags: []\n") {
		t.Errorf("arquivo:\n%s", b)
	}
	if strings.Contains(out.String(), "Título do post") {
		t.Error("não deveria perguntar o título já informado")
	}
}

type fakeGit struct{ branch string }

func (g fakeGit) Branch() (string, error)   { return g.branch, nil }
func (g fakeGit) Clean() (bool, error)      { return true, nil }
func (g fakeGit) CreateBranch(string) error { return nil }

func writeDraft(t *testing.T, root, slug, title string) {
	t.Helper()
	p := filepath.Join(root, "content/2026/11/20", slug, "index.md")
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	data := "---\ntitle: \"" + title + "\"\ndate: 2026-11-20T10:00:00-03:00\ndescription: \"\"\ntags: []\ndraft: true\n---\n"
	if err := os.WriteFile(p, []byte(data), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestResolveSlug(t *testing.T) {
	root := newRoot(t)
	writeDraft(t, root, "primeiro", "Primeiro")
	writeDraft(t, root, "segundo", "Segundo")
	reader := func(s string) *bufio.Reader { return bufio.NewReader(strings.NewReader(s)) }
	var out bytes.Buffer

	if s, err := resolveSlug("publish", "dado", root, fakeGit{"master"}, reader(""), &out); err != nil || s != "dado" {
		t.Errorf("slug informado: %q, %v", s, err)
	}
	if s, err := resolveSlug("publish", "", root, fakeGit{"post/segundo"}, reader(""), &out); err != nil || s != "segundo" {
		t.Errorf("pela branch: %q, %v", s, err)
	}

	out.Reset()
	s, err := resolveSlug("publish", "", root, fakeGit{"feat/scripts"}, reader("2\n"), &out)
	if err != nil || s != "segundo" {
		t.Errorf("pela lista: %q, %v", s, err)
	}
	if !strings.Contains(out.String(), "1) content/2026/11/20/primeiro  Primeiro") {
		t.Errorf("lista: %s", out.String())
	}

	// Branch post/<slug> de um post que não existe cai na lista.
	if s, err := resolveSlug("translate", "", root, fakeGit{"post/sumiu"}, reader("1\n"), &out); err != nil || s != "primeiro" {
		t.Errorf("branch sem post: %q, %v", s, err)
	}
	for _, in := range []string{"", "0", "3", "abc"} {
		if _, err := resolveSlug("publish", "", root, fakeGit{"master"}, reader(in+"\n"), &out); err == nil {
			t.Errorf("escolha %q deveria falhar", in)
		}
	}
	if _, err := resolveSlug("publish", "", newRoot(t), fakeGit{"master"}, reader("1\n"), &out); err == nil || !strings.Contains(err.Error(), "nenhum dos rascunhos") {
		t.Errorf("sem candidatos: %v", err)
	}
}

func TestRunTagAddAndTags(t *testing.T) {
	root := newRoot(t)
	var out, errb bytes.Buffer
	// Nome com acento vira a chave; Enter aceita o padrão do rótulo PT.
	in := strings.NewReader("Automação industrial\nindustrial-automation\n\nIndustrial automation\nautomacao, SCADA\nCLPs e afins.\n\n")
	if code := run([]string{"-root", root, "tag-add"}, in, &out, &errb); code != 0 {
		t.Fatalf("código %d: %s\n%s", code, errb.String(), out.String())
	}
	b, err := os.ReadFile(filepath.Join(root, "data/tags.yml"))
	if err != nil {
		t.Fatal(err)
	}
	want := `automacao-industrial:
  en: industrial-automation
  label_pt: "Automação industrial"
  label_en: "Industrial automation"
  aliases: [automacao, scada]
  description: "CLPs e afins."
`
	if string(b) != want {
		t.Errorf("data/tags.yml:\n%s\nquero:\n%s", b, want)
	}

	// Tag parecida: pede confirmação; Enter (não) cancela.
	out.Reset()
	errb.Reset()
	if code := run([]string{"-root", root, "tag-add", "-key", "automacao-predial"}, strings.NewReader("\n"), &out, &errb); code != 0 {
		t.Errorf("cancelar não é erro: código %d", code)
	}
	if !strings.Contains(out.String(), "Já existem tags parecidas: automacao-industrial") || !strings.Contains(out.String(), "Cancelado; nada cadastrado.") {
		t.Errorf("saída: %s", out.String())
	}

	// Alias existente não vira tag nova.
	errb.Reset()
	if code := run([]string{"-root", root, "tag-add", "-key", "scada"}, nil, &out, &errb); code != 1 || !strings.Contains(errb.String(), "já é alias") {
		t.Errorf("alias como tag nova: código %d, %s", code, errb.String())
	}

	// Sem perguntas, tudo por argumento.
	errb.Reset()
	args := []string{"-root", root, "tag-add", "-key", "go", "-en", "go", "-label-pt", "Go", "-label-en", "Go", "-aliases", "golang", "-description", "A linguagem."}
	if code := run(args, nil, &out, &errb); code != 0 {
		t.Fatalf("tag-add por argumentos: %d %s", code, errb.String())
	}

	out.Reset()
	if code := run([]string{"-root", root, "tags"}, nil, &out, &errb); code != 0 {
		t.Fatal(errb.String())
	}
	for _, w := range []string{"2 tag(s) cadastrada(s)", "automacao-industrial  (en: industrial-automation)  Automação industrial / Industrial automation  · 0 posts", "aliases: golang"} {
		if !strings.Contains(out.String(), w) {
			t.Errorf("make tags sem %q:\n%s", w, out.String())
		}
	}
	out.Reset()
	run([]string{"-root", root, "tags", "-q", "golang"}, nil, &out, &errb)
	if !strings.Contains(out.String(), "Tags parecidas com \"golang\"") || !strings.Contains(out.String(), "  go  (en: go)") {
		t.Errorf("busca: %s", out.String())
	}
	out.Reset()
	run([]string{"-root", root, "tags", "-q", "culinaria"}, nil, &out, &errb)
	if !strings.Contains(out.String(), "Nenhuma tag parecida") {
		t.Errorf("busca sem resultado: %s", out.String())
	}
}

func TestRunNewShowsKnownTags(t *testing.T) {
	root := newRoot(t)
	var out, errb bytes.Buffer
	run([]string{"-root", root, "new", "-title", "A"}, strings.NewReader("\n\n"), &out, &errb)
	if !strings.Contains(out.String(), "Nenhuma tag cadastrada ainda") {
		t.Errorf("saída: %s", out.String())
	}
	args := []string{"-root", root, "tag-add", "-key", "go", "-en", "go", "-label-pt", "Go", "-label-en", "Go", "-description", "x"}
	run(append(args, "-aliases", "golang"), nil, &out, &errb)
	out.Reset()
	run([]string{"-root", root, "new", "-title", "B"}, strings.NewReader("\ngolang\n"), &out, &errb)
	if !strings.Contains(out.String(), "Tags cadastradas: go") || !strings.Contains(out.String(), `tag "golang" trocada pela forma canônica "go"`) {
		t.Errorf("saída: %s", out.String())
	}
}

func TestTagAddLabelDefaults(t *testing.T) {
	cases := []struct{ name, in, want string }{
		{"sigla", "tdah\nadhd\nTDAH\n\n\n\n\n", "label_pt: TDAH\n  label_en: ADHD\n"},
		{"nome", "Automação industrial\nindustrial-automation\n\n\n\n\n\n", "label_pt: \"Automação industrial\"\n  label_en: \"Industrial automation\"\n"},
		{"igual nos dois", "LLM\n\n\n\n\n\n\n", "label_pt: LLM\n  label_en: LLM\n"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			root := newRoot(t)
			var out, errb bytes.Buffer
			if code := run([]string{"-root", root, "tag-add"}, strings.NewReader(c.in), &out, &errb); code != 0 {
				t.Fatalf("código %d: %s", code, errb.String())
			}
			b, _ := os.ReadFile(filepath.Join(root, "data/tags.yml"))
			if !strings.Contains(string(b), c.want) {
				t.Errorf("data/tags.yml:\n%s\nquero conter:\n%s", b, c.want)
			}
		})
	}
}
