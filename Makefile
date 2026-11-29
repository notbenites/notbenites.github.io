# Shims do mise: o `mise activate` do ~/.bashrc não roda em shells não
# interativos (agentes, scripts). No CI esse diretório não existe e nada muda.
export PATH := $(HOME)/.local/share/mise/shims:$(PATH)

# CLI em Go dos scripts do blog (módulo separado em tools/). Compila antes de
# cada uso (o cache do Go deixa isso instantâneo) para os erros saírem limpos.
BLOG = go build -C tools -o bin/blog ./cmd/blog && tools/bin/blog -root "$(CURDIR)"

.PHONY: help serve build new publish translate tags tag-add check check-content test
.DEFAULT_GOAL := help

## help: lista os comandos (é o que `make` sozinho faz)
help:
	@echo "Comandos do blog:"
	@sed -n 's/^## \([a-z-]*\): \(.*\)/  make \1\t\2/p' $(MAKEFILE_LIST) | expand -t 22

## serve: servidor local com rascunhos e posts futuros
serve:
	hugo server -D -F

## build: build de produção em public/
build:
	hugo --gc --minify

## new: cria post rascunho e a branch post/<slug>; pergunta título, descrição e tags
# Opcional: make new title="..." description="..." tags="a, b" (o que vier não é perguntado).
# Os valores passam por variável de ambiente para aspas no título não quebrarem o shell.
new: export BLOG_TITLE = $(title)
new: export BLOG_DESC = $(description)
new: export BLOG_TAGS = $(tags)
new:
	@$(BLOG) new -title "$$BLOG_TITLE" -description "$$BLOG_DESC" -tags "$$BLOG_TAGS"

## publish: publica um rascunho (o da branch post/<slug>, ou escolha numa lista)
# Opcional: make publish slug=<slug>.
publish: export BLOG_SLUG = $(slug)
publish:
	@$(BLOG) publish -slug "$$BLOG_SLUG"
	@$(MAKE) --no-print-directory check

## translate: cria o index.en.md (o da branch atual, ou escolha numa lista)
# Opcional: make translate slug=<slug>.
translate: export BLOG_SLUG = $(slug)
translate:
	@$(BLOG) translate -slug "$$BLOG_SLUG"

## tags: lista as tags cadastradas ou busca parecidas (make tags q=<termo>)
tags: export BLOG_Q = $(q)
tags:
	@$(BLOG) tags -q "$$BLOG_Q"

## tag-add: cadastra uma tag em data/tags.yml (pergunta chave, EN, nomes, aliases)
# Opcional: make tag-add key=... en=... label_pt=... label_en=... aliases="a, b" description=...
tag-add: export BLOG_KEY = $(key)
tag-add: export BLOG_EN = $(en)
tag-add: export BLOG_LPT = $(label_pt)
tag-add: export BLOG_LEN = $(label_en)
tag-add: export BLOG_ALIASES = $(aliases)
tag-add: export BLOG_DESC = $(description)
tag-add:
	@$(BLOG) tag-add -key "$$BLOG_KEY" -en "$$BLOG_EN" -label-pt "$$BLOG_LPT" -label-en "$$BLOG_LEN" -aliases "$$BLOG_ALIASES" -description "$$BLOG_DESC"

## check: valida posts, tags, roda os testes dos scripts e o build
check: check-content test build

check-content:
	@$(BLOG) check

## test: testes dos scripts
test:
	cd tools && go test ./...
