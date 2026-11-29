// Package check valida os posts: estrutura de pastas, front matter e pares PT/EN.
package check

import (
	"fmt"
	"path/filepath"
	"regexp"
	"sort"

	"github.com/notbenites/notbenites.github.io/tools/internal/content"
	"github.com/notbenites/notbenites.github.io/tools/internal/frontmatter"
	"github.com/notbenites/notbenites.github.io/tools/internal/slug"
)

// Severity diferencia erro (falha o check) de aviso (só informa).
type Severity int

const (
	Error Severity = iota
	Warning
)

func (s Severity) String() string {
	if s == Warning {
		return "AVISO"
	}
	return "ERRO"
}

// Problem é um apontamento do check.
type Problem struct {
	File string // relativo à raiz do repositório
	Msg  string
	Sev  Severity
}

func (p Problem) String() string { return fmt.Sprintf("%s %s: %s", p.Sev, p.File, p.Msg) }

// DateLayout é o formato gravado pelos scripts: ISO 8601 com fuso explícito.
const DateLayout = "2006-01-02T15:04:05-07:00"

// Aceita segundos opcionais e frações; exige fuso no formato ±HH:MM.
var reDate = regexp.MustCompile(`^[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}(:[0-9]{2}(\.[0-9]+)?)?[+-][0-9]{2}:[0-9]{2}$`)

// ValidDate diz se a data está em ISO 8601 com fuso ±HH:MM.
func ValidDate(s string) bool { return reDate.MatchString(s) }

// HasErrors diz se a lista tem algum erro.
func HasErrors(ps []Problem) bool {
	for _, p := range ps {
		if p.Sev == Error {
			return true
		}
	}
	return false
}

type collector struct{ list []Problem }

func (c *collector) err(file, format string, a ...any) {
	c.list = append(c.list, Problem{file, fmt.Sprintf(format, a...), Error})
}
func (c *collector) warn(file, format string, a ...any) {
	c.list = append(c.list, Problem{file, fmt.Sprintf(format, a...), Warning})
}

// file guarda o que foi lido de um index.md/index.en.md.
type file struct {
	rel   string
	doc   *frontmatter.Doc
	draft bool
	date  string
}

// Run valida todos os posts sob root/content.
func Run(root string) ([]Problem, error) {
	posts, strays, err := content.Scan(root)
	if err != nil {
		return nil, err
	}
	c := &collector{}
	for _, s := range strays {
		c.err(s.Rel, "%s", s.Msg)
	}

	bySlug := map[string][]string{}
	for _, p := range posts {
		bySlug[p.Slug] = append(bySlug[p.Slug], p.Rel())
		checkPost(c, p)
	}
	for s, dirs := range bySlug {
		if len(dirs) > 1 {
			sort.Strings(dirs)
			for _, d := range dirs {
				c.err(d, "slug %q repetido em mais de uma data (%d posts); os scripts localizam posts pelo slug", s, len(dirs))
			}
		}
	}

	sort.SliceStable(c.list, func(i, j int) bool {
		if c.list[i].File != c.list[j].File {
			return c.list[i].File < c.list[j].File
		}
		return c.list[i].Sev < c.list[j].Sev
	})
	return c.list, nil
}

func checkPost(c *collector, p content.Post) {
	dir := p.Rel()
	if !slug.Valid(p.Slug) {
		c.err(dir, "nome da pasta %q não é um slug válido (use %q)", p.Slug, slug.Make(p.Slug))
	}
	if !p.HasPT {
		c.err(dir, "pasta de post sem index.md (o PT é obrigatório; o EN é só tradução)")
	}

	var pt, en *file
	if p.HasPT {
		pt = checkFile(c, p, filepath.ToSlash(filepath.Join(dir, content.PTFile)), p.PTPath(), false)
	}
	if p.HasEN {
		en = checkFile(c, p, filepath.ToSlash(filepath.Join(dir, content.ENFile)), p.ENPath(), true)
	}
	if pt == nil || en == nil {
		return
	}

	// Par PT/EN (seção 6.3 da especificação).
	if pt.date != "" && en.date != "" && pt.date != en.date {
		c.err(en.rel, "date %q diferente da do PT (%q); os dois arquivos precisam ter a mesma date", en.date, pt.date)
	}
	if !en.draft && pt.draft {
		c.err(en.rel, "tradução publicada (draft: false) de um post que ainda é rascunho em PT")
	}
}

func checkFile(c *collector, p content.Post, rel, path string, isEN bool) *file {
	doc, err := frontmatter.ReadFile(path)
	if err != nil {
		c.err(rel, "%v", err)
		return nil
	}
	f := &file{rel: rel, doc: doc}

	// draft
	draft, ok := doc.Bool("draft")
	if !ok {
		c.err(rel, "campo draft ausente ou inválido (use true ou false)")
		draft = true // trata como rascunho para não duplicar erros de publicação
	}
	f.draft = draft
	need := func(format string, a ...any) {
		if draft {
			c.warn(rel, format+" (obrigatório para publicar)", a...)
		} else {
			c.err(rel, format, a...)
		}
	}

	// title
	if !doc.Has("title") {
		c.err(rel, "campo title ausente")
	} else if t, _ := doc.String("title"); t == "" {
		need("title vazio")
	}

	// date
	if d, ok := doc.String("date"); !ok {
		c.err(rel, "campo date ausente")
	} else if !ValidDate(d) {
		c.err(rel, "date %q fora do formato ISO 8601 com fuso (ex.: 2026-11-29T14:30:00-03:00)", d)
	} else {
		f.date = d
		if d[:10] != p.Date() {
			c.err(rel, "date %s não bate com a pasta %s/%s/%s (a pasta define a URL; mova a pasta ou corrija a date)", d[:10], p.Year, p.Month, p.Day)
		}
	}

	// description
	if desc, _ := doc.String("description"); desc == "" {
		need("description vazia")
	}

	// tags (as regras de tags controladas ficam em data/tags.yml)
	if !doc.Has("tags") {
		c.err(rel, "campo tags ausente (use tags: [] enquanto for rascunho)")
	} else if _, ok := doc.List("tags"); !ok {
		c.err(rel, "tags precisa ser uma lista (ex.: tags: [llm, go])")
	}

	// slug: só no EN
	s, hasSlug := doc.String("slug")
	switch {
	case !isEN && doc.Has("slug"):
		c.err(rel, "campo slug não é usado no PT (a URL vem do nome da pasta)")
	case isEN && (!hasSlug || s == ""):
		need("slug em inglês vazio")
	case isEN && !slug.Valid(s):
		c.err(rel, "slug %q inválido (use %q)", s, slug.Make(s))
	}
	return f
}
