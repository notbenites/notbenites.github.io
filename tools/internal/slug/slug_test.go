package slug

import "testing"

func TestMake(t *testing.T) {
	cases := []struct{ in, want string }{
		{"Estudando CLPs", "estudando-clps"},
		{"Por que eu não gosto do Jensen Huang", "por-que-eu-nao-gosto-do-jensen-huang"},
		{"  Ação, reação & coração!  ", "acao-reacao-coracao"},
		{"Go 1.27: o que mudou?", "go-1-27-o-que-mudou"},
		{"C++ e C#", "c-e-c"},
		{"ÉPICO", "epico"},
		{"já--está___ok", "ja-esta-ok"},
		{"!!!", ""},
		{"", ""},
	}
	for _, c := range cases {
		if got := Make(c.in); got != c.want {
			t.Errorf("Make(%q) = %q, quero %q", c.in, got, c.want)
		}
	}
}

func TestValid(t *testing.T) {
	for _, s := range []string{"estudando-clps", "a", "go-1-27"} {
		if !Valid(s) {
			t.Errorf("Valid(%q) = false, quero true", s)
		}
	}
	for _, s := range []string{"", "Estudando", "a--b", "-a", "a-", "ação"} {
		if Valid(s) {
			t.Errorf("Valid(%q) = true, quero false", s)
		}
	}
}
