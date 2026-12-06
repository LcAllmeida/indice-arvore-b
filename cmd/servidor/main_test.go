package main

import (
	"bytes"
	"net"
	"strconv"
	"strings"
	"testing"
)

func TestAbrirPortaAlternativaQuandoNaoExplicita(t *testing.T) {
	ocupada, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ocupada.Close()
	p := ocupada.Addr().(*net.TCPAddr).Port

	// Porta implícita e ocupada: usa a primeira alternativa livre (0 = qualquer).
	o, usada, err := abrirPorta(p, false, []int{p, 0})
	if err != nil {
		t.Fatalf("esperava alternativa livre: %v", err)
	}
	defer o.Close()
	if usada == p || usada == 0 {
		t.Errorf("porta usada = %d", usada)
	}

	// Porta explícita e ocupada: erro, sem alternativas.
	if o2, _, err := abrirPorta(p, true, []int{0}); err == nil {
		o2.Close()
		t.Error("porta explícita ocupada deveria falhar")
	}

	// Sem nenhuma alternativa livre: erro.
	if o3, _, err := abrirPorta(p, false, []int{p}); err == nil {
		o3.Close()
		t.Error("sem alternativas livres deveria falhar")
	}
}

func TestExecutarPortaExplicitaOcupadaNaoAbreNavegador(t *testing.T) {
	ocupada, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ocupada.Close()
	porta := ocupada.Addr().(*net.TCPAddr).Port

	var saida, erro bytes.Buffer
	abriu := false
	codigo := executar([]string{"-porta", strconv.Itoa(porta)}, &saida, &erro, func(string) error { abriu = true; return nil })
	if codigo != 1 || abriu || !strings.Contains(erro.String(), "Não foi possível usar a porta") {
		t.Errorf("codigo=%d abriu=%v erro=%q", codigo, abriu, erro.String())
	}
}

func TestExecutarOpcoesInvalidasEUso(t *testing.T) {
	casos := [][]string{{"-x"}, {"-porta", "abc"}, {"-navegador=talvez"}, {"sobra"}}
	for _, args := range casos {
		var saida, erro bytes.Buffer
		if c := executar(args, &saida, &erro, nil); c != 2 {
			t.Errorf("%v: código %d", args, c)
		}
		if !strings.Contains(erro.String(), "Uso: indice-arvore-b [-porta N] [-t N] [-navegador=false]") {
			t.Errorf("%v: sem linha de uso: %q", args, erro.String())
		}
	}
	var saida, erro bytes.Buffer
	if c := executar([]string{"-h"}, &saida, &erro, nil); c != 0 || !strings.Contains(erro.String(), "-navegador=false") {
		t.Errorf("-h: %d %q", c, erro.String())
	}
	erro.Reset()
	if c := executar([]string{"-porta", "70000"}, &saida, &erro, nil); c != 1 {
		t.Errorf("porta inválida: %d", c)
	}
}
