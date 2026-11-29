package check

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func write(t *testing.T, root, rel, data string) {
	t.Helper()
	p := filepath.Join(root, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(data), 0o644); err != nil {
		t.Fatal(err)
	}
}

func fm(fields string) string { return "---\n" + fields + "---\nCorpo.\n" }

const (
	okPT = `title: "Estudando CLPs"
date: 2026-11-29T14:30:00-03:00
description: "O que aprendi."
tags: [clp]
draft: false
`
	okEN = `title: "Studying PLCs"
slug: studying-plcs
date: 2026-11-29T14:30:00-03:00
description: "What I learned."
tags: [plc]
draft: false
`
	dir = "content/2026/11/29/estudando-clps/"
)

// Cadastro usado pelos testes: clp/plc é usada pelos posts de exemplo.
const registry = `clp:
  en: plc
  label_pt: CLP
  label_en: PLC
  aliases: [clps, controlador-logico]
`

func run(t *testing.T, files map[string]string) []Problem {
	t.Helper()
	root := t.TempDir()
	write(t, root, "content/sobre/index.md", "qualquer coisa, fora das regras de post")
	if _, ok := files["data/tags.yml"]; !ok {
		write(t, root, "data/tags.yml", registry)
	}
	for rel, data := range files {
		write(t, root, rel, data)
	}
	ps, err := Run(root)
	if err != nil {
		t.Fatal(err)
	}
	return ps
}

func TestValidPostsPass(t *testing.T) {
	ps := run(t, map[string]string{
		dir + "index.md":    fm(okPT),
		dir + "index.en.md": fm(okEN),
		dir + "foto.png":    "png",
		"content/2026/11/30/rascunho/index.md": fm(`title: "Rascunho"
date: 2026-11-30T09:00:00-03:00
description: ""
tags: []
draft: true
`),
	})
	if HasErrors(ps) {
		t.Fatalf("esperava nenhum erro, veio:\n%v", ps)
	}
	// O rascunho gera só avisos: description vazia e nenhuma tag.
	if len(ps) != 2 || !strings.Contains(ps[0].Msg, "rascunho: description vazia") || !strings.Contains(ps[1].Msg, "rascunho: nenhuma tag") {
		t.Errorf("avisos = %v", ps)
	}
}

func TestErrors(t *testing.T) {
	cases := []struct {
		name  string
		files map[string]string
		file  string // arquivo esperado no apontamento
		want  string // trecho esperado da mensagem
	}{
		{
			name:  "data sem fuso",
			files: map[string]string{dir + "index.md": fm(strings.Replace(okPT, "14:30:00-03:00", "14:30:00", 1))},
			file:  dir + "index.md", want: "fora do formato ISO 8601 com fuso",
		},
		{
			name:  "data só com dia",
			files: map[string]string{dir + "index.md": fm(strings.Replace(okPT, "2026-11-29T14:30:00-03:00", "2026-11-29", 1))},
			file:  dir + "index.md", want: "fora do formato",
		},
		{
			name:  "pasta com data diferente",
			files: map[string]string{dir + "index.md": fm(strings.Replace(okPT, "2026-11-29", "2026-11-30", 1))},
			file:  dir + "index.md", want: "não bate com a pasta 2026/11/29",
		},
		{
			name:  "descrição vazia em post publicado",
			files: map[string]string{dir + "index.md": fm(strings.Replace(okPT, `"O que aprendi."`, `""`, 1))},
			file:  dir + "index.md", want: "description vazia",
		},
		{
			name:  "title ausente",
			files: map[string]string{dir + "index.md": fm(strings.Replace(okPT, "title: \"Estudando CLPs\"\n", "", 1))},
			file:  dir + "index.md", want: "campo title ausente",
		},
		{
			name:  "draft inválido",
			files: map[string]string{dir + "index.md": fm(strings.Replace(okPT, "draft: false", "draft: talvez", 1))},
			file:  dir + "index.md", want: "campo draft ausente ou inválido",
		},
		{
			name:  "tags ausente",
			files: map[string]string{dir + "index.md": fm(strings.Replace(okPT, "tags: [clp]\n", "", 1))},
			file:  dir + "index.md", want: "campo tags ausente",
		},
		{
			name:  "tags não é lista",
			files: map[string]string{dir + "index.md": fm(strings.Replace(okPT, "tags: [clp]", "tags: clp", 1))},
			file:  dir + "index.md", want: "tags precisa ser uma lista",
		},
		{
			name:  "slug no PT",
			files: map[string]string{dir + "index.md": fm(okPT + "slug: outro\n")},
			file:  dir + "index.md", want: "slug não é usado no PT",
		},
		{
			name:  "YAML quebrado",
			files: map[string]string{dir + "index.md": "---\ntitle: [x\n---\n"},
			file:  dir + "index.md", want: "YAML inválido",
		},
		{
			name:  "EN sem PT",
			files: map[string]string{dir + "index.en.md": fm(okEN)},
			file:  strings.TrimSuffix(dir, "/"), want: "sem index.md",
		},
		{
			name: "par PT/EN com date diferente",
			files: map[string]string{
				dir + "index.md":    fm(okPT),
				dir + "index.en.md": fm(strings.Replace(okEN, "14:30:00", "15:00:00", 1)),
			},
			file: dir + "index.en.md", want: "diferente da do PT",
		},
		{
			name: "EN publicado sem slug",
			files: map[string]string{
				dir + "index.md":    fm(okPT),
				dir + "index.en.md": fm(strings.Replace(okEN, "slug: studying-plcs\n", "", 1)),
			},
			file: dir + "index.en.md", want: "slug em inglês vazio",
		},
		{
			name: "EN com slug inválido",
			files: map[string]string{
				dir + "index.md":    fm(okPT),
				dir + "index.en.md": fm(strings.Replace(okEN, "slug: studying-plcs", "slug: Studying PLCs", 1)),
			},
			file: dir + "index.en.md", want: `use "studying-plcs"`,
		},
		{
			name: "EN publicado com PT em rascunho",
			files: map[string]string{
				dir + "index.md":    fm(strings.Replace(okPT, "draft: false", "draft: true", 1)),
				dir + "index.en.md": fm(okEN),
			},
			file: dir + "index.en.md", want: "ainda é rascunho em PT",
		},
		{
			name:  "pasta com nome que não é slug",
			files: map[string]string{"content/2026/11/29/Estudando_CLPs/index.md": fm(okPT)},
			file:  "content/2026/11/29/Estudando_CLPs", want: `use "estudando-clps"`,
		},
		{
			name:  "arquivo solto na pasta do dia",
			files: map[string]string{"content/2026/11/29/post.md": fm(okPT)},
			file:  "content/2026/11/29/post.md", want: "arquivo solto",
		},
		{
			name:  "pasta de mês inválida",
			files: map[string]string{"content/2026/nov/29/x/index.md": fm(okPT)},
			file:  "content/2026/nov", want: "pasta de mês",
		},
		{
			name:  "tag inexistente com sugestão",
			files: map[string]string{dir + "index.md": fm(strings.Replace(okPT, "[clp]", "[clpp]", 1))},
			file:  dir + "index.md", want: `tag "clpp" não existe em data/tags.yml. Você quis dizer "clp"?`,
		},
		{
			name:  "tag inexistente sem sugestão",
			files: map[string]string{dir + "index.md": fm(strings.Replace(okPT, "[clp]", "[culinaria]", 1))},
			file:  dir + "index.md", want: "cadastre com make tag-add",
		},
		{
			name:  "alias no lugar da canônica",
			files: map[string]string{dir + "index.md": fm(strings.Replace(okPT, "[clp]", "[clps]", 1))},
			file:  dir + "index.md", want: `tag "clps" é alias de "clp"`,
		},
		{
			name:  "nenhuma tag em post publicado",
			files: map[string]string{dir + "index.md": fm(strings.Replace(okPT, "[clp]", "[]", 1))},
			file:  dir + "index.md", want: "nenhuma tag",
		},
		{
			name:  "mais de 4 tags",
			files: map[string]string{dir + "index.md": fm(strings.Replace(okPT, "[clp]", "[clp, a, b, c, d]", 1))},
			file:  dir + "index.md", want: "5 tags; o máximo é 4",
		},
		{
			name:  "tag repetida",
			files: map[string]string{dir + "index.md": fm(strings.Replace(okPT, "[clp]", "[clp, clp]", 1))},
			file:  dir + "index.md", want: `tag "clp" repetida`,
		},
		{
			name: "EN com tag PT",
			files: map[string]string{
				dir + "index.md":    fm(okPT),
				dir + "index.en.md": fm(strings.Replace(okEN, "[plc]", "[clp]", 1)),
			},
			file: dir + "index.en.md", want: `tag "clp" é a forma em PT; no index.en.md use "plc"`,
		},
		{
			name: "EN com tags diferentes do mapeamento",
			files: map[string]string{
				"data/tags.yml":     registry + "go:\n  en: go\n  label_pt: Go\n  label_en: Go\n",
				dir + "index.md":    fm(strings.Replace(okPT, "[clp]", "[clp, go]", 1)),
				dir + "index.en.md": fm(okEN),
			},
			file: dir + "index.en.md", want: "deveriam ser [plc go]",
		},
		{
			name:  "cadastro com alias repetido",
			files: map[string]string{"data/tags.yml": registry + "go:\n  en: go\n  label_pt: Go\n  label_en: Go\n  aliases: [clps]\n", dir + "index.md": fm(okPT)},
			file:  "data/tags.yml", want: `alias "clps" aparece nas tags`,
		},
		{
			name:  "cadastro com YAML quebrado",
			files: map[string]string{"data/tags.yml": "clp: [\n", dir + "index.md": fm(okPT)},
			file:  "data/tags.yml", want: "YAML inválido",
		},
		{
			name: "slug repetido em datas diferentes",
			files: map[string]string{
				dir + "index.md": fm(okPT),
				"content/2026/11/30/estudando-clps/index.md": fm(strings.Replace(okPT, "2026-11-29", "2026-11-30", 1)),
			},
			file: strings.TrimSuffix(dir, "/"), want: "repetido",
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			ps := run(t, c.files)
			for _, p := range ps {
				if p.Sev == Error && p.File == c.file && strings.Contains(p.Msg, c.want) {
					return
				}
			}
			t.Errorf("esperava ERRO em %s contendo %q; veio:\n%v", c.file, c.want, ps)
		})
	}
}

func TestDraftDowngradesToWarning(t *testing.T) {
	ps := run(t, map[string]string{
		dir + "index.md": fm(okPT),
		dir + "index.en.md": fm(`title: ""
slug: ""
date: 2026-11-29T14:30:00-03:00
description: ""
tags: [plc]
draft: true
`),
	})
	if HasErrors(ps) {
		t.Fatalf("rascunho de tradução não deveria gerar erro: %v", ps)
	}
	if len(ps) != 3 {
		t.Errorf("esperava 3 avisos (title, description, slug), veio %v", ps)
	}
}

func TestValidDate(t *testing.T) {
	for _, s := range []string{"2026-11-29T14:30:00-03:00", "2026-11-29T14:30-03:00", "2026-11-29T14:30:00.5+00:00"} {
		if !ValidDate(s) {
			t.Errorf("ValidDate(%q) = false", s)
		}
	}
	for _, s := range []string{"2026-11-29", "2026-11-29T14:30:00", "2026-11-29T14:30:00Z", "2026-11-29 14:30:00-03:00"} {
		if ValidDate(s) {
			t.Errorf("ValidDate(%q) = true", s)
		}
	}
}

func TestUnusedTagWarning(t *testing.T) {
	ps := run(t, map[string]string{
		"data/tags.yml":  registry + "go:\n  en: go\n  label_pt: Go\n  label_en: Go\n",
		dir + "index.md": fm(okPT),
	})
	if HasErrors(ps) || len(ps) != 1 || ps[0].File != "data/tags.yml" || !strings.Contains(ps[0].Msg, `tag "go" cadastrada sem nenhum post`) {
		t.Errorf("esperava só o aviso de tag sem post: %v", ps)
	}
}

func TestDraftWithAliasIsWarning(t *testing.T) {
	ps := run(t, map[string]string{dir + "index.md": fm(strings.Replace(strings.Replace(okPT, "[clp]", "[clps]", 1), "draft: false", "draft: true", 1))})
	if HasErrors(ps) {
		t.Errorf("alias em rascunho deveria ser só aviso: %v", ps)
	}
}
