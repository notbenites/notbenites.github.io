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
	"github.com/notbenites/notbenites.github.io/tools/internal/tags"
)

// MaxTags é o máximo de tags por post.
const MaxTags = 4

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
	tags  []string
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

	reg, err := tags.Load(root)
	if err != nil {
		c.err(tags.File, "%v", err)
		reg, _ = tags.Parse(nil)
	}
	for _, msg := range reg.Problems() {
		c.err(tags.File, "%s", msg)
	}

	bySlug := map[string][]string{}
	used := map[string]bool{}
	for _, p := range posts {
		bySlug[p.Slug] = append(bySlug[p.Slug], p.Rel())
		for _, t := range checkPost(c, reg, p) {
			used[t] = true
		}
	}
	for _, t := range reg.Tags() {
		if !used[t.Key] {
			c.warn(tags.File, "tag %q cadastrada sem nenhum post", t.Key)
		}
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

// checkPost valida a pasta de um post e devolve as tags PT canônicas usadas.
func checkPost(c *collector, reg *tags.Registry, p content.Post) []string {
	dir := p.Rel()
	if !slug.Valid(p.Slug) {
		c.err(dir, "nome da pasta %q não é um slug válido (use %q)", p.Slug, slug.Make(p.Slug))
	}
	if !p.HasPT {
		c.err(dir, "pasta de post sem index.md (o PT é obrigatório; o EN é só tradução)")
	}

	var pt, en *file
	if p.HasPT {
		pt = checkFile(c, reg, p, filepath.ToSlash(filepath.Join(dir, content.PTFile)), p.PTPath(), false)
	}
	if p.HasEN {
		en = checkFile(c, reg, p, filepath.ToSlash(filepath.Join(dir, content.ENFile)), p.ENPath(), true)
	}
	var used []string
	if pt != nil {
		for _, t := range pt.tags {
			if k, kind := reg.Resolve(t); kind != tags.Unknown {
				used = append(used, k)
			}
		}
	}
	if pt == nil || en == nil {
		return used
	}

	// Par PT/EN (seção 6.3 da especificação).
	if pt.date != "" && en.date != "" && pt.date != en.date {
		c.err(en.rel, "date %q diferente da do PT (%q); os dois arquivos precisam ter a mesma date", en.date, pt.date)
	}
	if !en.draft && pt.draft {
		c.err(en.rel, "tradução publicada (draft: false) de um post que ainda é rascunho em PT")
	}
	// Tags do EN = mapeamento das tags do PT (só dá para comparar se o PT está correto).
	if want, bad := reg.ToEN(pt.tags); len(bad) == 0 && len(pt.tags) > 0 && !sameSet(want, en.tags) {
		msg := "tags %v não correspondem às do PT; pelo cadastro deveriam ser %v"
		if en.draft {
			c.warn(en.rel, msg, en.tags, want)
		} else {
			c.err(en.rel, msg, en.tags, want)
		}
	}
	return used
}

func sameSet(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	set := map[string]int{}
	for _, x := range a {
		set[x]++
	}
	for _, x := range b {
		set[x]--
	}
	for _, n := range set {
		if n != 0 {
			return false
		}
	}
	return true
}

func checkFile(c *collector, reg *tags.Registry, p content.Post, rel, path string, isEN bool) *file {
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
			c.warn(rel, "rascunho: "+format, a...)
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
	} else if list, ok := doc.List("tags"); !ok {
		c.err(rel, "tags precisa ser uma lista (ex.: tags: [llm, go])")
	} else {
		f.tags = list
		checkTags(c, reg, rel, list, isEN, need)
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

// checkTags aplica as regras de tags controladas (data/tags.yml). Em rascunho,
// tag errada é aviso; em post publicado, é erro.
func checkTags(c *collector, reg *tags.Registry, rel string, list []string, isEN bool, need func(string, ...any)) {
	switch {
	case len(list) == 0:
		need("nenhuma tag (use de 1 a %d, de data/tags.yml)", MaxTags)
	case len(list) > MaxTags:
		c.err(rel, "%d tags; o máximo é %d", len(list), MaxTags)
	}
	seen := map[string]bool{}
	for _, t := range list {
		if seen[t] {
			c.err(rel, "tag %q repetida", t)
			continue
		}
		seen[t] = true
		if isEN {
			if _, ok := reg.FromEN(t); ok {
				continue
			}
			if k, kind := reg.Resolve(t); kind != tags.Unknown {
				tag, _ := reg.Get(k)
				need("tag %q é a forma em PT; no index.en.md use %q", t, tag.EN)
				continue
			}
			need("tag em inglês %q não existe em %s.%s", t, tags.File, reg.Hint(t))
			continue
		}
		switch k, kind := reg.Resolve(t); kind {
		case tags.Alias:
			need("tag %q é alias de %q; use a forma canônica %q", t, k, k)
		case tags.Unknown:
			need("tag %q não existe em %s.%s", t, tags.File, reg.Hint(t))
		}
	}
}
