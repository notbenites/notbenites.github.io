// Package frontmatter lê e grava o front matter YAML (entre linhas "---")
// de arquivos Markdown, preservando a ordem dos campos e o corpo.
package frontmatter

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"strings"

	"gopkg.in/yaml.v3"
)

// Doc é um arquivo Markdown com front matter YAML.
type Doc struct {
	m    *yaml.Node // nó de mapeamento com os campos
	Body string     // tudo depois da linha "---" de fechamento
}

// ErrNoFrontMatter indica que o arquivo não começa com "---".
var ErrNoFrontMatter = errors.New("front matter YAML ausente (o arquivo precisa começar com uma linha \"---\")")

// Parse lê um documento.
func Parse(data []byte) (*Doc, error) {
	s := strings.ReplaceAll(string(data), "\r\n", "\n")
	if !strings.HasPrefix(s, "---\n") {
		return nil, ErrNoFrontMatter
	}
	rest := s[len("---\n"):]
	var head, body string
	switch {
	case strings.HasPrefix(rest, "---\n") || rest == "---":
		head, body = "", strings.TrimPrefix(strings.TrimPrefix(rest, "---"), "\n")
	default:
		i := strings.Index(rest, "\n---\n")
		if i < 0 {
			if strings.HasSuffix(rest, "\n---") {
				i = len(rest) - len("\n---")
				head, body = rest[:i], ""
				break
			}
			return nil, errors.New("front matter sem a linha \"---\" de fechamento")
		}
		head, body = rest[:i], rest[i+len("\n---\n"):]
	}

	m := &yaml.Node{Kind: yaml.MappingNode, Tag: "!!map"}
	if strings.TrimSpace(head) != "" {
		var root yaml.Node
		if err := yaml.Unmarshal([]byte(head), &root); err != nil {
			return nil, fmt.Errorf("YAML inválido no front matter: %w", err)
		}
		if len(root.Content) != 1 || root.Content[0].Kind != yaml.MappingNode {
			return nil, errors.New("o front matter precisa ser um mapa YAML (campo: valor)")
		}
		m = root.Content[0]
	}
	return &Doc{m: m, Body: body}, nil
}

// ReadFile lê e interpreta um arquivo.
func ReadFile(path string) (*Doc, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return Parse(data)
}

// Bytes serializa o documento.
func (d *Doc) Bytes() ([]byte, error) {
	var buf bytes.Buffer
	buf.WriteString("---\n")
	if len(d.m.Content) > 0 {
		enc := yaml.NewEncoder(&buf)
		enc.SetIndent(2)
		if err := enc.Encode(d.m); err != nil {
			return nil, err
		}
		if err := enc.Close(); err != nil {
			return nil, err
		}
	}
	buf.WriteString("---\n")
	buf.WriteString(d.Body)
	return buf.Bytes(), nil
}

// WriteFile grava o documento.
func (d *Doc) WriteFile(path string) error {
	data, err := d.Bytes()
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o644)
}

func (d *Doc) node(key string) *yaml.Node {
	for i := 0; i+1 < len(d.m.Content); i += 2 {
		if d.m.Content[i].Value == key {
			return d.m.Content[i+1]
		}
	}
	return nil
}

// Has diz se o campo existe.
func (d *Doc) Has(key string) bool { return d.node(key) != nil }

// Keys devolve os nomes dos campos, na ordem do arquivo.
func (d *Doc) Keys() []string {
	var keys []string
	for i := 0; i+1 < len(d.m.Content); i += 2 {
		keys = append(keys, d.m.Content[i].Value)
	}
	return keys
}

// String devolve o valor literal de um campo escalar e se ele é escalar.
// Para datas devolve o texto como está no arquivo (sem converter fuso).
func (d *Doc) String(key string) (string, bool) {
	n := d.node(key)
	if n == nil || n.Kind != yaml.ScalarNode || n.Tag == "!!null" {
		return "", false
	}
	return n.Value, true
}

// Bool devolve o valor de um campo booleano e se ele existe e é booleano.
func (d *Doc) Bool(key string) (bool, bool) {
	n := d.node(key)
	if n == nil || n.Kind != yaml.ScalarNode || n.ShortTag() != "!!bool" {
		return false, false
	}
	var v bool
	if err := n.Decode(&v); err != nil {
		return false, false
	}
	return v, true
}

// List devolve os itens de um campo lista de escalares e se ele é uma lista.
func (d *Doc) List(key string) ([]string, bool) {
	n := d.node(key)
	if n == nil || n.Kind != yaml.SequenceNode {
		return nil, false
	}
	out := make([]string, 0, len(n.Content))
	for _, c := range n.Content {
		out = append(out, c.Value)
	}
	return out, true
}

func (d *Doc) set(key string, v *yaml.Node) {
	if n := d.node(key); n != nil {
		*n = *v
		return
	}
	d.m.Content = append(d.m.Content, &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: key}, v)
}

// SetString grava um texto, sempre entre aspas duplas.
func (d *Doc) SetString(key, value string) {
	d.set(key, &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: value, Style: yaml.DoubleQuotedStyle})
}

// SetPlain grava um escalar sem aspas (ex.: slug).
func (d *Doc) SetPlain(key, value string) {
	if value == "" {
		d.SetString(key, value)
		return
	}
	d.set(key, &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: value})
}

// SetDate grava uma data/hora ISO 8601 sem aspas.
func (d *Doc) SetDate(key, value string) {
	d.set(key, &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!timestamp", Value: value})
}

// SetBool grava um booleano.
func (d *Doc) SetBool(key string, value bool) {
	v := "false"
	if value {
		v = "true"
	}
	d.set(key, &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!bool", Value: v})
}

// SetList grava uma lista de escalares em estilo de fluxo: [a, b].
func (d *Doc) SetList(key string, values []string) {
	n := &yaml.Node{Kind: yaml.SequenceNode, Tag: "!!seq", Style: yaml.FlowStyle}
	for _, v := range values {
		n.Content = append(n.Content, &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: v})
	}
	d.set(key, n)
}
