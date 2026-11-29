package post

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/notbenites/notbenites.github.io/tools/internal/check"
	"github.com/notbenites/notbenites.github.io/tools/internal/frontmatter"
)

type fakeGit struct {
	branch  string
	clean   bool
	err     error
	created []string
}

func (g *fakeGit) Branch() (string, error) { return g.branch, g.err }
func (g *fakeGit) Clean() (bool, error)    { return g.clean, g.err }
func (g *fakeGit) CreateBranch(n string) error {
	g.created = append(g.created, n)
	g.branch = n
	return nil
}

// 29/11/2026 14:30:15 em São Paulo (-03:00).
var t0 = time.Date(2026, 11, 29, 17, 30, 15, 0, time.UTC)

func env(t *testing.T, g *fakeGit, now time.Time) (Env, *bytes.Buffer) {
	t.Helper()
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "content"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(root, "data"), 0o755); err != nil {
		t.Fatal(err)
	}
	registry := "clp:\n  en: plc\n  label_pt: CLP\n  label_en: PLC\n  aliases: [clps]\ngo:\n  en: go\n  label_pt: Go\n  label_en: Go\n"
	if err := os.WriteFile(filepath.Join(root, "data/tags.yml"), []byte(registry), 0o644); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	e := Env{Root: root, Now: func() time.Time { return now }, Out: &out}
	if g != nil {
		e.Git = g
	}
	return e, &out
}

func read(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestNew(t *testing.T) {
	g := &fakeGit{branch: "master", clean: true}
	e, out := env(t, g, t0)

	path, err := New(e, NewFields{Title: "Estudando CLPs: ação!"})
	if err != nil {
		t.Fatal(err)
	}
	wantPath := filepath.Join(e.Root, "content/2026/11/29/estudando-clps-acao/index.md")
	if path != wantPath {
		t.Errorf("path = %s", path)
	}
	want := `---
title: "Estudando CLPs: ação!"
date: 2026-11-29T14:30:15-03:00
description: ""
tags: []
draft: true
---
`
	if got := read(t, path); !strings.HasPrefix(got, want) {
		t.Errorf("arquivo:\n%s\nquero:\n%s", got, want)
	}
	if len(g.created) != 1 || g.created[0] != "post/estudando-clps-acao" {
		t.Errorf("branches criadas = %v", g.created)
	}
	if !strings.Contains(out.String(), "content/2026/11/29/estudando-clps-acao/index.md") {
		t.Errorf("saída sem o caminho: %s", out)
	}

	// O rascunho recém-criado passa no check (só avisos).
	ps, err := check.Run(e.Root)
	if err != nil || check.HasErrors(ps) {
		t.Errorf("check do post novo: %v %v", ps, err)
	}

	// Mesmo slug de novo: falha.
	if _, err := New(e, NewFields{Title: "Estudando CLPs ação"}); err == nil {
		t.Error("esperava erro para slug repetido")
	}
}

func TestNewBranchRules(t *testing.T) {
	cases := []struct {
		name string
		git  *fakeGit
		warn string
	}{
		{"fora da master", &fakeGit{branch: "feat/x", clean: true}, `branch "feat/x"`},
		{"master suja", &fakeGit{branch: "master", clean: false}, "mudanças não commitadas"},
		{"sem git", &fakeGit{err: errors.New("not a git repository")}, "não consegui ler a branch"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			e, out := env(t, c.git, t0)
			if _, err := New(e, NewFields{Title: "Post"}); err != nil {
				t.Fatal(err)
			}
			if len(c.git.created) != 0 {
				t.Errorf("não deveria criar branch: %v", c.git.created)
			}
			if !strings.Contains(out.String(), c.warn) {
				t.Errorf("saída %q sem %q", out, c.warn)
			}
		})
	}
}

func TestNewErrors(t *testing.T) {
	e, _ := env(t, nil, t0)
	for _, title := range []string{"", "   ", "!!!"} {
		if _, err := New(e, NewFields{Title: title}); err == nil {
			t.Errorf("New(%q): esperava erro", title)
		}
	}
}

func writePost(t *testing.T, root, rel, fields string) {
	t.Helper()
	p := filepath.Join(root, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte("---\n"+fields+"---\n\nTexto.\n"), 0o644); err != nil {
		t.Fatal(err)
	}
}

const draftPT = `title: "Estudando CLPs"
date: 2026-11-20T10:00:00-03:00
description: "O que aprendi."
tags: [clp]
draft: true
`

func TestPublishMovesFolder(t *testing.T) {
	e, out := env(t, nil, t0)
	old := "content/2026/11/20/estudando-clps/"
	writePost(t, e.Root, old+"index.md", draftPT)
	writePost(t, e.Root, old+"index.en.md", `title: "Studying PLCs"
slug: studying-plcs
date: 2026-11-20T10:00:00-03:00
description: "What I learned."
tags: [plc]
draft: true
`)
	if err := os.WriteFile(filepath.Join(e.Root, old, "foto.png"), []byte("png"), 0o644); err != nil {
		t.Fatal(err)
	}

	dir, err := Publish(e, "estudando-clps")
	if err != nil {
		t.Fatal(err)
	}
	if want := filepath.Join(e.Root, "content/2026/11/29/estudando-clps"); dir != want {
		t.Errorf("dir = %s", dir)
	}
	if _, err := os.Stat(filepath.Join(e.Root, "content/2026/11/20")); !os.IsNotExist(err) {
		t.Error("a pasta antiga do dia deveria ter sido removida")
	}
	for _, f := range []string{"index.md", "index.en.md", "foto.png"} {
		if _, err := os.Stat(filepath.Join(dir, f)); err != nil {
			t.Errorf("%s não foi movido: %v", f, err)
		}
	}
	pt, _ := frontmatter.ReadFile(filepath.Join(dir, "index.md"))
	if d, _ := pt.String("date"); d != "2026-11-29T14:30:15-03:00" {
		t.Errorf("date PT = %s", d)
	}
	if v, _ := pt.Bool("draft"); v {
		t.Error("draft PT deveria ser false")
	}
	if !strings.HasSuffix(pt.Body, "Texto.\n") {
		t.Errorf("corpo alterado: %q", pt.Body)
	}
	en, _ := frontmatter.ReadFile(filepath.Join(dir, "index.en.md"))
	if d, _ := en.String("date"); d != "2026-11-29T14:30:15-03:00" {
		t.Errorf("date EN = %s", d)
	}
	if v, _ := en.Bool("draft"); !v {
		t.Error("draft EN deveria continuar true (a tradução tem fluxo próprio)")
	}
	if !strings.Contains(out.String(), "URL: /2026/11/29/estudando-clps/") {
		t.Errorf("saída: %s", out)
	}
	ps, _ := check.Run(e.Root)
	if check.HasErrors(ps) {
		t.Errorf("check depois do publish: %v", ps)
	}
}

func TestPublishSameDayKeepsFolder(t *testing.T) {
	e, _ := env(t, nil, t0)
	writePost(t, e.Root, "content/2026/11/29/x/index.md", strings.Replace(draftPT, "2026-11-20", "2026-11-29", 1))
	dir, err := Publish(e, "x")
	if err != nil {
		t.Fatal(err)
	}
	if dir != filepath.Join(e.Root, "content/2026/11/29/x") {
		t.Errorf("dir = %s", dir)
	}
}

func TestPublishErrors(t *testing.T) {
	cases := []struct {
		name, fields, want string
	}{
		{"sem description", strings.Replace(draftPT, `"O que aprendi."`, `""`, 1), "description"},
		{"sem tags", strings.Replace(draftPT, "[clp]", "[]", 1), "tags"},
		{"já publicado", strings.Replace(draftPT, "draft: true", "draft: false", 1), "já está publicado"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			e, _ := env(t, nil, t0)
			writePost(t, e.Root, "content/2026/11/20/x/index.md", c.fields)
			_, err := Publish(e, "x")
			if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Errorf("erro = %v, quero conter %q", err, c.want)
			}
			if _, err := os.Stat(filepath.Join(e.Root, "content/2026/11/20/x/index.md")); err != nil {
				t.Error("o post não deveria ter sido movido")
			}
		})
	}

	t.Run("destino já existe", func(t *testing.T) {
		e, _ := env(t, nil, t0)
		writePost(t, e.Root, "content/2026/11/20/x/index.md", draftPT)
		// Um arquivo ocupando o caminho de destino (uma pasta com o mesmo
		// slug já seria barrada antes, como slug repetido).
		if err := os.MkdirAll(filepath.Join(e.Root, "content/2026/11/29"), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(e.Root, "content/2026/11/29/x"), nil, 0o644); err != nil {
			t.Fatal(err)
		}
		if _, err := Publish(e, "x"); err == nil || !strings.Contains(err.Error(), "já existe") {
			t.Errorf("erro = %v", err)
		}
		pt, _ := frontmatter.ReadFile(filepath.Join(e.Root, "content/2026/11/20/x/index.md"))
		if v, _ := pt.Bool("draft"); !v {
			t.Error("não deveria ter alterado o arquivo antes de falhar")
		}
	})

	t.Run("slug inexistente", func(t *testing.T) {
		e, _ := env(t, nil, t0)
		if _, err := Publish(e, "nada"); err == nil {
			t.Error("esperava erro")
		}
	})
}

func TestTranslate(t *testing.T) {
	e, _ := env(t, nil, t0)
	writePost(t, e.Root, "content/2026/11/20/x/index.md", strings.Replace(draftPT, "[clp]", "[clp, go]", 1))

	path, err := Translate(e, "x")
	if err != nil {
		t.Fatal(err)
	}
	want := `---
title: ""
slug: ""
date: 2026-11-20T10:00:00-03:00
description: ""
tags: [plc, go]
draft: true
---
`
	if got := read(t, path); got != want+"\n" {
		t.Errorf("index.en.md:\n%s\nquero:\n%s", got, want)
	}
	ps, _ := check.Run(e.Root)
	if check.HasErrors(ps) {
		t.Errorf("esqueleto da tradução deveria passar no check (só avisos): %v", ps)
	}
	if _, err := Translate(e, "x"); err == nil || !strings.Contains(err.Error(), "já existe") {
		t.Errorf("segunda tradução: erro = %v", err)
	}
}

func TestParseTags(t *testing.T) {
	cases := map[string]string{
		"":                         "",
		"llm":                      "llm",
		"LLM, Go":                  "llm go",
		" automação  industrial":   "automacao-industrial",
		"deficit de atencao, TDAH": "deficit-de-atencao tdah",
		"llm,llms, LLM ,,":         "llm llms",
	}
	for in, want := range cases {
		if got := strings.Join(ParseTags(in), " "); got != want {
			t.Errorf("ParseTags(%q) = %q, quero %q", in, got, want)
		}
	}
}

func TestNewWithDescriptionAndTags(t *testing.T) {
	e, _ := env(t, nil, t0)
	path, err := New(e, NewFields{Title: "Post", Description: "  Uma frase.  ", Tags: []string{"llm", "go"}})
	if err != nil {
		t.Fatal(err)
	}
	got := read(t, path)
	if !strings.Contains(got, "description: \"Uma frase.\"\ntags: [llm, go]\n") {
		t.Errorf("arquivo:\n%s", got)
	}
}

func TestSlugFromBranch(t *testing.T) {
	cases := map[string]string{
		"post/estudando-clps":      "estudando-clps",
		"translate/estudando-clps": "estudando-clps",
		"feat/scripts":             "",
		"master":                   "",
		"post/":                    "",
		"post/Nao-Valido":          "",
	}
	for in, want := range cases {
		if got := SlugFromBranch(in); got != want {
			t.Errorf("SlugFromBranch(%q) = %q, quero %q", in, got, want)
		}
	}
}

func TestCandidates(t *testing.T) {
	e, _ := env(t, nil, t0)
	writePost(t, e.Root, "content/2026/11/20/rascunho/index.md", draftPT)
	writePost(t, e.Root, "content/2026/11/21/publicado/index.md", strings.Replace(strings.Replace(draftPT, "draft: true", "draft: false", 1), "2026-11-20", "2026-11-21", 1))
	writePost(t, e.Root, "content/2026/11/22/traduzido/index.md", strings.Replace(draftPT, "2026-11-20", "2026-11-22", 1))
	writePost(t, e.Root, "content/2026/11/22/traduzido/index.en.md", "title: \"x\"\n")

	names := func(cs []Candidate) string {
		var s []string
		for _, c := range cs {
			s = append(s, c.Post.Slug)
		}
		return strings.Join(s, " ")
	}
	d, err := Drafts(e.Root)
	if err != nil {
		t.Fatal(err)
	}
	if got := names(d); got != "rascunho traduzido" {
		t.Errorf("Drafts = %q", got)
	}
	if d[0].Title != "Estudando CLPs" {
		t.Errorf("título = %q", d[0].Title)
	}
	u, err := Untranslated(e.Root)
	if err != nil {
		t.Fatal(err)
	}
	if got := names(u); got != "rascunho publicado" {
		t.Errorf("Untranslated = %q", got)
	}
}

func TestTranslateRejectsUnknownTags(t *testing.T) {
	e, _ := env(t, nil, t0)
	writePost(t, e.Root, "content/2026/11/20/x/index.md", strings.Replace(draftPT, "[clp]", "[clps, nada]", 1))
	_, err := Translate(e, "x")
	if err == nil || !strings.Contains(err.Error(), "clps, nada") {
		t.Errorf("erro = %v", err)
	}
}

func TestPublishRejectsBadTags(t *testing.T) {
	e, _ := env(t, nil, t0)
	writePost(t, e.Root, "content/2026/11/20/x/index.md", strings.Replace(draftPT, "[clp]", "[clps, clpp]", 1))
	_, err := Publish(e, "x")
	if err == nil || !strings.Contains(err.Error(), `tag "clps" é alias; use "clp"`) || !strings.Contains(err.Error(), `Você quis dizer "clp"?`) {
		t.Errorf("erro = %v", err)
	}
	pt, _ := frontmatter.ReadFile(filepath.Join(e.Root, "content/2026/11/20/x/index.md"))
	if v, _ := pt.Bool("draft"); !v {
		t.Error("não deveria publicar com tags erradas")
	}
}

func TestNewNormalizesTags(t *testing.T) {
	e, out := env(t, nil, t0)
	path, err := New(e, NewFields{Title: "Post", Tags: []string{"clps", "go", "clp", "golang-x"}})
	if err != nil {
		t.Fatal(err)
	}
	if got := read(t, path); !strings.Contains(got, "tags: [clp, go, golang-x]\n") {
		t.Errorf("arquivo:\n%s", got)
	}
	for _, w := range []string{`tag "clps" trocada pela forma canônica "clp"`, `tag "golang-x" não está cadastrada`} {
		if !strings.Contains(out.String(), w) {
			t.Errorf("saída sem %q:\n%s", w, out)
		}
	}
}
