// Package gitutil roda os poucos comandos git que os scripts precisam.
package gitutil

import (
	"bytes"
	"fmt"
	"os/exec"
	"strings"
)

// Git é o que os comandos do blog usam do git (substituível nos testes).
type Git interface {
	Branch() (string, error)
	Clean() (bool, error)
	CreateBranch(name string) error
}

// Exec roda o git de verdade no diretório Dir.
type Exec struct{ Dir string }

func (g Exec) run(args ...string) (string, error) {
	cmd := exec.Command("git", append([]string{"-C", g.Dir}, args...)...)
	var out, errb bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errb
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("git %s: %v: %s", strings.Join(args, " "), err, strings.TrimSpace(errb.String()))
	}
	return strings.TrimSpace(out.String()), nil
}

// Branch devolve o nome da branch atual.
func (g Exec) Branch() (string, error) { return g.run("rev-parse", "--abbrev-ref", "HEAD") }

// Clean diz se a árvore de trabalho não tem mudanças (nem arquivos novos).
func (g Exec) Clean() (bool, error) {
	out, err := g.run("status", "--porcelain")
	return out == "", err
}

// CreateBranch cria a branch e troca para ela.
func (g Exec) CreateBranch(name string) error {
	_, err := g.run("checkout", "-b", name)
	return err
}
