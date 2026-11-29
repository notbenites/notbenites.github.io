# Shims do mise: o `mise activate` do ~/.bashrc não roda em shells não
# interativos (agentes, scripts). No CI esse diretório não existe e nada muda.
export PATH := $(HOME)/.local/share/mise/shims:$(PATH)

.PHONY: serve build

serve:
	hugo server -D -F

build:
	hugo --gc --minify
