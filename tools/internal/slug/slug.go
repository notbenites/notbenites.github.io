// Package slug gera slugs de URL a partir de títulos.
package slug

import "strings"

// Tabela de letras acentuadas comuns em PT/EN para a forma sem acento.
// Evita a dependência de golang.org/x/text só para normalização.
var replacer = strings.NewReplacer(
	"á", "a", "à", "a", "â", "a", "ã", "a", "ä", "a", "å", "a",
	"é", "e", "è", "e", "ê", "e", "ë", "e",
	"í", "i", "ì", "i", "î", "i", "ï", "i",
	"ó", "o", "ò", "o", "ô", "o", "õ", "o", "ö", "o",
	"ú", "u", "ù", "u", "û", "u", "ü", "u",
	"ç", "c", "ñ", "n", "ý", "y", "ÿ", "y",
	"æ", "ae", "œ", "oe", "ß", "ss",
)

// Make devolve o slug de um título: minúsculas, sem acentos, só [a-z0-9]
// separados por um hífen. Pode devolver "" se não sobrar nenhum caractere válido.
func Make(title string) string {
	s := replacer.Replace(strings.ToLower(title))
	var b strings.Builder
	pendingHyphen := false
	for _, r := range s {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			if pendingHyphen && b.Len() > 0 {
				b.WriteByte('-')
			}
			pendingHyphen = false
			b.WriteRune(r)
			continue
		}
		pendingHyphen = true
	}
	return b.String()
}

// Valid diz se s já é um slug válido (o que Make produziria para ele mesmo).
func Valid(s string) bool {
	return s != "" && Make(s) == s
}
