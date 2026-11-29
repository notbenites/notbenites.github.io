package frontmatter

import (
	"reflect"
	"strings"
	"testing"
)

const sample = `---
title: "Estudando CLPs"
date: 2026-11-29T14:30:00-03:00
description: ""
tags: [automacao-industrial, clp]
draft: true
---

Corpo do post.

---

Depois de uma régua.
`

func TestParseAndRead(t *testing.T) {
	d, err := Parse([]byte(sample))
	if err != nil {
		t.Fatal(err)
	}
	if got := d.Keys(); !reflect.DeepEqual(got, []string{"title", "date", "description", "tags", "draft"}) {
		t.Errorf("Keys = %v", got)
	}
	if v, _ := d.String("title"); v != "Estudando CLPs" {
		t.Errorf("title = %q", v)
	}
	if v, _ := d.String("date"); v != "2026-11-29T14:30:00-03:00" {
		t.Errorf("date = %q (o texto original precisa ser preservado)", v)
	}
	if v, ok := d.String("description"); !ok || v != "" {
		t.Errorf("description = %q, %v", v, ok)
	}
	if v, ok := d.List("tags"); !ok || !reflect.DeepEqual(v, []string{"automacao-industrial", "clp"}) {
		t.Errorf("tags = %v, %v", v, ok)
	}
	if v, ok := d.Bool("draft"); !ok || !v {
		t.Errorf("draft = %v, %v", v, ok)
	}
	if !strings.Contains(d.Body, "---\n\nDepois de uma régua.") {
		t.Errorf("corpo cortado na régua: %q", d.Body)
	}
	if _, ok := d.String("slug"); ok {
		t.Error("slug não deveria existir")
	}
}

func TestRoundTripPreservesFormat(t *testing.T) {
	d, err := Parse([]byte(sample))
	if err != nil {
		t.Fatal(err)
	}
	out, err := d.Bytes()
	if err != nil {
		t.Fatal(err)
	}
	if string(out) != sample {
		t.Errorf("ida e volta mudou o arquivo:\n%s", out)
	}
}

func TestSetters(t *testing.T) {
	d, err := Parse([]byte(sample))
	if err != nil {
		t.Fatal(err)
	}
	d.SetBool("draft", false)
	d.SetDate("date", "2026-12-01T09:00:00-03:00")
	d.SetString("description", `Com "aspas" e: dois-pontos`)
	d.SetPlain("slug", "studying-plcs")
	d.SetList("tags", []string{"plc"})
	out, err := d.Bytes()
	if err != nil {
		t.Fatal(err)
	}
	want := `---
title: "Estudando CLPs"
date: 2026-12-01T09:00:00-03:00
description: "Com \"aspas\" e: dois-pontos"
tags: [plc]
draft: false
slug: studying-plcs
---
`
	if !strings.HasPrefix(string(out), want) {
		t.Errorf("saída:\n%s\nquero começar com:\n%s", out, want)
	}
	again, err := Parse(out)
	if err != nil {
		t.Fatal(err)
	}
	if v, _ := again.String("description"); v != `Com "aspas" e: dois-pontos` {
		t.Errorf("description relida = %q", v)
	}
}

func TestParseErrors(t *testing.T) {
	for name, in := range map[string]string{
		"sem abertura":   "title: x\n",
		"sem fechamento": "---\ntitle: x\n",
		"yaml inválido":  "---\ntitle: [x\n---\n",
		"não é mapa":     "---\n- a\n- b\n---\n",
	} {
		if _, err := Parse([]byte(in)); err == nil {
			t.Errorf("%s: esperava erro", name)
		}
	}
}

func TestParseEdgeCases(t *testing.T) {
	d, err := Parse([]byte("---\n---\ncorpo\n"))
	if err != nil {
		t.Fatal(err)
	}
	if len(d.Keys()) != 0 || d.Body != "corpo\n" {
		t.Errorf("front matter vazio: keys=%v body=%q", d.Keys(), d.Body)
	}
	d, err = Parse([]byte("---\r\ntitle: x\r\n---"))
	if err != nil {
		t.Fatal(err)
	}
	if v, _ := d.String("title"); v != "x" || d.Body != "" {
		t.Errorf("CRLF/sem corpo: title=%q body=%q", v, d.Body)
	}
}
