// Package tags lê, valida e grava o cadastro de tags controladas
// (data/tags.yml): tag canônica em PT, tag em EN, rótulos e aliases.
package tags

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/notbenites/notbenites.github.io/tools/internal/slug"
)

// File é o caminho do cadastro relativo à raiz do repositório.
const File = "data/tags.yml"

// Tag é uma entrada do cadastro.
type Tag struct {
	Key         string   `yaml:"-"` // tag canônica em PT (a chave do YAML)
	EN          string   `yaml:"en"`
	LabelPT     string   `yaml:"label_pt"`
	LabelEN     string   `yaml:"label_en"`
	Aliases     []string `yaml:"aliases,omitempty,flow"`
	Description string   `yaml:"description,omitempty"`
}

// Registry é o cadastro carregado.
type Registry struct {
	list    []Tag
	byKey   map[string]int
	byEN    map[string]int
	aliasOf map[string]string // alias -> chave
	issues  []string          // problemas encontrados ao carregar
}

// Load lê root/data/tags.yml. Arquivo ausente equivale a cadastro vazio.
func Load(root string) (*Registry, error) {
	data, err := os.ReadFile(filepath.Join(root, File))
	if errors.Is(err, os.ErrNotExist) {
		return build(nil), nil
	}
	if err != nil {
		return nil, err
	}
	return Parse(data)
}

// Parse interpreta o conteúdo de data/tags.yml.
func Parse(data []byte) (*Registry, error) {
	var doc yaml.Node
	if err := yaml.Unmarshal(data, &doc); err != nil {
		return nil, fmt.Errorf("%s: YAML inválido: %w", File, err)
	}
	m := mapping(&doc)
	if m == nil {
		return build(nil), nil
	}
	var list []Tag
	var dups []string
	seen := map[string]bool{}
	for i := 0; i+1 < len(m.Content); i += 2 {
		key := m.Content[i].Value
		if seen[key] {
			dups = append(dups, fmt.Sprintf("tag %q cadastrada duas vezes", key))
			continue
		}
		seen[key] = true
		var t Tag
		if err := m.Content[i+1].Decode(&t); err != nil {
			return nil, fmt.Errorf("%s: tag %q: %w", File, key, err)
		}
		t.Key = key
		list = append(list, t)
	}
	r := build(list)
	r.issues = append(dups, r.issues...)
	return r, nil
}

// mapping devolve o mapa de topo do documento (nil se vazio).
func mapping(doc *yaml.Node) *yaml.Node {
	if doc.Kind != yaml.DocumentNode || len(doc.Content) == 0 {
		return nil
	}
	if n := doc.Content[0]; n.Kind == yaml.MappingNode {
		return n
	}
	return nil
}

func build(list []Tag) *Registry {
	r := &Registry{list: list, byKey: map[string]int{}, byEN: map[string]int{}, aliasOf: map[string]string{}}
	add := func(format string, a ...any) { r.issues = append(r.issues, fmt.Sprintf(format, a...)) }
	for i, t := range list {
		r.byKey[t.Key] = i
	}
	for i, t := range list {
		if !slug.Valid(t.Key) {
			add("chave %q inválida: use minúsculas, sem acento, com hífens (%q)", t.Key, slug.Make(t.Key))
		}
		switch {
		case t.EN == "":
			add("tag %q sem o campo en (tag em inglês)", t.Key)
		case !slug.Valid(t.EN):
			add("tag %q: en %q inválida (use %q)", t.Key, t.EN, slug.Make(t.EN))
		default:
			if j, dup := r.byEN[t.EN]; dup {
				add("tags %q e %q usam a mesma tag em inglês %q", list[j].Key, t.Key, t.EN)
			} else {
				r.byEN[t.EN] = i
			}
		}
		if strings.TrimSpace(t.LabelPT) == "" {
			add("tag %q sem label_pt", t.Key)
		}
		if strings.TrimSpace(t.LabelEN) == "" {
			add("tag %q sem label_en", t.Key)
		}
		for _, a := range t.Aliases {
			switch {
			case !slug.Valid(a):
				add("tag %q: alias %q inválido (use %q)", t.Key, a, slug.Make(a))
			case a == t.Key:
				add("tag %q: alias igual à própria chave", t.Key)
			default:
				if _, isKey := r.byKey[a]; isKey {
					add("tag %q: alias %q é a chave de outra tag", t.Key, a)
				} else if other, dup := r.aliasOf[a]; dup {
					if other == t.Key {
						add("tag %q: alias %q repetido", t.Key, a)
					} else {
						add("alias %q aparece nas tags %q e %q", a, other, t.Key)
					}
				} else {
					r.aliasOf[a] = t.Key
				}
			}
		}
	}
	return r
}

// Problems devolve os problemas do próprio cadastro (chaves, en, rótulos, aliases).
func (r *Registry) Problems() []string { return r.issues }

// Tags devolve as tags na ordem do arquivo.
func (r *Registry) Tags() []Tag { return r.list }

// Len devolve o número de tags cadastradas.
func (r *Registry) Len() int { return len(r.list) }

// Get devolve a tag pela chave canônica em PT.
func (r *Registry) Get(key string) (Tag, bool) {
	i, ok := r.byKey[key]
	if !ok {
		return Tag{}, false
	}
	return r.list[i], true
}

// Kind classifica uma tag usada num post.
type Kind int

const (
	Unknown Kind = iota
	Canonical
	Alias
)

// Resolve classifica uma tag PT e devolve a chave canônica correspondente
// (vazia se não existir).
func (r *Registry) Resolve(tag string) (string, Kind) {
	if _, ok := r.byKey[tag]; ok {
		return tag, Canonical
	}
	if k, ok := r.aliasOf[tag]; ok {
		return k, Alias
	}
	return "", Unknown
}

// FromEN devolve a chave PT de uma tag EN canônica.
func (r *Registry) FromEN(en string) (string, bool) {
	i, ok := r.byEN[en]
	if !ok {
		return "", false
	}
	return r.list[i].Key, true
}

// ToEN converte tags PT canônicas para EN. Devolve também as que não
// puderam ser convertidas (inexistentes ou aliases).
func (r *Registry) ToEN(keys []string) (en, bad []string) {
	for _, k := range keys {
		if i, ok := r.byKey[k]; ok && r.list[i].EN != "" {
			en = append(en, r.list[i].EN)
		} else {
			bad = append(bad, k)
		}
	}
	return en, bad
}

// Suggest devolve até 3 chaves canônicas parecidas com term: por alias,
// por prefixo/trecho comum ou por distância de edição.
func (r *Registry) Suggest(term string) []string {
	term = slug.Make(term)
	if term == "" {
		return nil
	}
	type scored struct {
		key   string
		score int
	}
	best := map[string]int{}
	consider := func(key, candidate string) {
		s := score(term, candidate)
		if s < 0 {
			return
		}
		if old, ok := best[key]; !ok || s < old {
			best[key] = s
		}
	}
	for _, t := range r.list {
		consider(t.Key, t.Key)
		consider(t.Key, t.EN)
		consider(t.Key, slug.Make(t.LabelPT))
		consider(t.Key, slug.Make(t.LabelEN))
		for _, a := range t.Aliases {
			consider(t.Key, a)
		}
	}
	var list []scored
	for k, s := range best {
		list = append(list, scored{k, s})
	}
	sort.Slice(list, func(i, j int) bool {
		if list[i].score != list[j].score {
			return list[i].score < list[j].score
		}
		return list[i].key < list[j].key
	})
	var out []string
	for i := 0; i < len(list) && i < 3; i++ {
		out = append(out, list[i].key)
	}
	return out
}

// score mede a semelhança (menor = mais parecido; -1 = não parecido).
func score(term, candidate string) int {
	if candidate == "" {
		return -1
	}
	if term == candidate {
		return 0
	}
	if len(term) >= 3 && (strings.Contains(candidate, term) || strings.Contains(term, candidate)) {
		return 1
	}
	if sameWords(term, candidate) {
		return 1
	}
	d := Levenshtein(term, candidate)
	limit := 2
	if len([]rune(term)) <= 3 {
		limit = 1
	}
	if d <= limit {
		return 1 + d
	}
	return -1
}

// sameWords diz se todas as palavras relevantes (3+ letras) de term aparecem
// em candidate, ignorando conectivos: "modelos-linguagem" ~ "modelos-de-linguagem".
func sameWords(term, candidate string) bool {
	words := map[string]bool{}
	for _, w := range strings.Split(candidate, "-") {
		words[w] = true
	}
	n := 0
	for _, w := range strings.Split(term, "-") {
		if len(w) < 3 {
			continue
		}
		if !words[w] {
			return false
		}
		n++
	}
	return n > 0
}

// Search devolve as tags que batem com q (chave, en, rótulos, aliases ou
// descrição), da mais parecida para a menos. q vazio devolve todas.
func (r *Registry) Search(q string) []Tag {
	if strings.TrimSpace(q) == "" {
		out := append([]Tag(nil), r.list...)
		sort.Slice(out, func(i, j int) bool { return out[i].Key < out[j].Key })
		return out
	}
	var out []Tag
	for _, k := range r.Suggest(q) {
		t, _ := r.Get(k)
		out = append(out, t)
	}
	needle := slug.Make(q)
	seen := map[string]bool{}
	for _, t := range out {
		seen[t.Key] = true
	}
	for _, t := range r.list {
		if !seen[t.Key] && needle != "" && strings.Contains(slug.Make(t.Description), needle) {
			out = append(out, t)
		}
	}
	return out
}

// Levenshtein devolve a distância de edição entre a e b.
func Levenshtein(a, b string) int {
	ra, rb := []rune(a), []rune(b)
	prev := make([]int, len(rb)+1)
	cur := make([]int, len(rb)+1)
	for j := range prev {
		prev[j] = j
	}
	for i := 1; i <= len(ra); i++ {
		cur[0] = i
		for j := 1; j <= len(rb); j++ {
			cost := 1
			if ra[i-1] == rb[j-1] {
				cost = 0
			}
			cur[j] = min(prev[j]+1, cur[j-1]+1, prev[j-1]+cost)
		}
		prev, cur = cur, prev
	}
	return prev[len(rb)]
}

// Validate verifica se t pode entrar no cadastro sem conflito.
func (r *Registry) Validate(t Tag) error {
	var errs []string
	bad := func(format string, a ...any) { errs = append(errs, fmt.Sprintf(format, a...)) }
	if !slug.Valid(t.Key) {
		bad("chave %q inválida (use %q)", t.Key, slug.Make(t.Key))
	} else if _, ok := r.byKey[t.Key]; ok {
		bad("a tag %q já existe", t.Key)
	} else if k, ok := r.aliasOf[t.Key]; ok {
		bad("%q já é alias da tag %q", t.Key, k)
	}
	if !slug.Valid(t.EN) {
		bad("tag em inglês %q inválida (use %q)", t.EN, slug.Make(t.EN))
	} else if k, ok := r.FromEN(t.EN); ok {
		bad("a tag em inglês %q já é usada por %q", t.EN, k)
	}
	if strings.TrimSpace(t.LabelPT) == "" || strings.TrimSpace(t.LabelEN) == "" {
		bad("os rótulos em PT e EN são obrigatórios")
	}
	seen := map[string]bool{}
	for _, a := range t.Aliases {
		switch {
		case !slug.Valid(a):
			bad("alias %q inválido (use %q)", a, slug.Make(a))
		case a == t.Key:
			bad("alias %q igual à própria chave", a)
		case seen[a]:
			bad("alias %q repetido", a)
		default:
			if _, ok := r.byKey[a]; ok {
				bad("alias %q é a chave de uma tag existente", a)
			} else if k, ok := r.aliasOf[a]; ok {
				bad("alias %q já pertence à tag %q", a, k)
			}
		}
		seen[a] = true
	}
	if len(errs) > 0 {
		return errors.New(strings.Join(errs, "; "))
	}
	return nil
}

// Add valida t e grava em root/data/tags.yml, mantendo comentários e
// as tags em ordem alfabética.
func Add(root string, t Tag) error {
	r, err := Load(root)
	if err != nil {
		return err
	}
	if err := r.Validate(t); err != nil {
		return err
	}
	path := filepath.Join(root, File)
	data, err := os.ReadFile(path)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	out, err := insert(data, t)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, out, 0o644)
}

func insert(data []byte, t Tag) ([]byte, error) {
	var doc yaml.Node
	if len(bytes.TrimSpace(data)) > 0 {
		if err := yaml.Unmarshal(data, &doc); err != nil {
			return nil, fmt.Errorf("%s: YAML inválido: %w", File, err)
		}
	}
	if doc.Kind == 0 {
		doc = yaml.Node{Kind: yaml.DocumentNode}
	}
	m := mapping(&doc)
	if m == nil {
		m = &yaml.Node{Kind: yaml.MappingNode, Tag: "!!map"}
		if len(doc.Content) > 0 {
			// Documento só com comentários ou escalar: preserva o comentário de topo.
			m.HeadComment = doc.Content[0].HeadComment
			doc.HeadComment = doc.HeadComment + doc.Content[0].HeadComment
		}
		doc.Content = []*yaml.Node{m}
	}
	m.Style = 0 // de "{}" para o estilo em blocos

	var val yaml.Node
	if err := val.Encode(t); err != nil {
		return nil, err
	}
	for _, n := range val.Content {
		if n.Kind == yaml.ScalarNode && n.Tag == "!!str" && strings.ContainsAny(n.Value, " :#") {
			n.Style = yaml.DoubleQuotedStyle
		}
	}
	key := &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: t.Key}

	// Insere em ordem alfabética; o comentário de cabeçalho fica no primeiro item.
	pos := len(m.Content)
	for i := 0; i+1 < len(m.Content); i += 2 {
		if m.Content[i].Value > t.Key {
			pos = i
			break
		}
	}
	if pos == 0 && len(m.Content) > 0 && m.Content[0].HeadComment != "" {
		key.HeadComment, m.Content[0].HeadComment = m.Content[0].HeadComment, ""
	}
	m.Content = append(m.Content[:pos], append([]*yaml.Node{key, &val}, m.Content[pos:]...)...)

	var buf bytes.Buffer
	enc := yaml.NewEncoder(&buf)
	enc.SetIndent(2)
	if err := enc.Encode(&doc); err != nil {
		return nil, err
	}
	if err := enc.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// Hint devolve uma frase de ajuda para uma tag inexistente: as sugestões
// mais parecidas ou como cadastrar uma nova.
func (r *Registry) Hint(term string) string {
	sug := r.Suggest(term)
	switch len(sug) {
	case 0:
		return " Veja as tags com make tags; se nenhuma servir, cadastre com make tag-add."
	case 1:
		return fmt.Sprintf(" Você quis dizer %q?", sug[0])
	default:
		q := make([]string, len(sug))
		for i, s := range sug {
			q[i] = fmt.Sprintf("%q", s)
		}
		return fmt.Sprintf(" Você quis dizer %s ou %s?", strings.Join(q[:len(q)-1], ", "), q[len(q)-1])
	}
}
