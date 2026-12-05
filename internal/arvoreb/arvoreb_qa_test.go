package arvoreb

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestArvoreVaziaNaoCitaFolhaELeiturasZero(t *testing.T) {
	a, _ := Nova[int](2)
	operacoes := map[string]func(){
		"buscar":    func() { a.Buscar(5) },
		"remover":   func() { a.Remover(5) },
		"atualizar": func() { a.Atualizar(5, 1) },
		"faixa":     func() { a.BuscarFaixa(1, 10) },
	}
	for nome, op := range operacoes {
		op()
		if a.UltimasLeituras() != 0 {
			t.Errorf("%s: leituras = %d, esperado 0", nome, a.UltimasLeituras())
		}
		ev := a.UltimosEventos()
		if len(ev) != 1 || ev[0].Mensagem != "A árvore está vazia." {
			t.Errorf("%s: eventos inesperados: %+v", nome, ev)
		}
		for _, e := range ev {
			if strings.Contains(e.Mensagem, "folha") {
				t.Errorf("%s: mensagem cita folha: %q", nome, e.Mensagem)
			}
		}
	}
}

func arvoreGrande(t *testing.T) *ArvoreB[int] {
	a, _ := Nova[int](2)
	for k := 1; k <= 60; k++ {
		a.Inserir(k*10, k)
	}
	return a
}

func TestAtualizarContaLeiturasDoCaminho(t *testing.T) {
	a := arvoreGrande(t)
	a.Buscar(250)
	esperado := a.UltimasLeituras()
	evBusca := len(a.UltimosEventos())
	if err := a.Atualizar(250, 99); err != nil {
		t.Fatal(err)
	}
	if a.UltimasLeituras() != esperado {
		t.Errorf("leituras da atualização = %d, esperado %d", a.UltimasLeituras(), esperado)
	}
	ev := a.UltimosEventos()
	if len(ev) != evBusca || ev[len(ev)-1].Tipo != EventoAtualizacao {
		t.Errorf("eventos inesperados: %+v", ev)
	}
	if !contemEvento(ev, EventoLeitura) && esperado > 1 {
		t.Error("faltam eventos de leitura do caminho")
	}
}

func TestRemoverInexistenteContaLeituras(t *testing.T) {
	a := arvoreGrande(t)
	a.Buscar(255)
	esperado := a.UltimasLeituras()
	if _, err := a.Remover(255); err == nil {
		t.Fatal("esperava erro")
	}
	if a.UltimasLeituras() != esperado || esperado < 2 {
		t.Errorf("leituras = %d, esperado %d", a.UltimasLeituras(), esperado)
	}
	ev := a.UltimosEventos()
	if ev[len(ev)-1].Tipo != EventoNaoEncontrada {
		t.Errorf("último evento = %+v", ev[len(ev)-1])
	}
	if !contemEvento(ev, EventoLeitura) {
		t.Error("faltam eventos de leitura do caminho")
	}
}

func TestEventosSemNulosNoJSON(t *testing.T) {
	a := arvoreGrande(t)
	a.Inserir(10, 1) // duplicada
	colher := []Evento{}
	colher = append(colher, a.UltimosEventos()...)
	a.Remover(7)
	colher = append(colher, a.UltimosEventos()...)
	a.Atualizar(7, 1)
	colher = append(colher, a.UltimosEventos()...)
	a.BuscarFaixa(1, 50)
	colher = append(colher, a.UltimosEventos()...)
	vazia, _ := Nova[int](2)
	vazia.Buscar(1)
	colher = append(colher, vazia.UltimosEventos()...)
	dados, _ := json.Marshal(colher)
	if strings.Contains(string(dados), "null") {
		t.Errorf("JSON com null: %s", dados)
	}
	if !strings.Contains(string(dados), `"chaves":[]`) {
		t.Errorf("esperava chaves vazias explícitas: %s", dados)
	}
}

func TestLeiturasContamIrmaosEmEmprestimoEFusao(t *testing.T) {
	a, _ := Nova[int](2)
	for _, k := range []int{10, 20, 30, 5} {
		a.Inserir(k, k)
	}
	a.Remover(30) // raiz + filho [30] + irmão [5 10]
	if a.UltimasLeituras() != 3 {
		t.Errorf("empréstimo: leituras = %d, esperado 3", a.UltimasLeituras())
	}

	b, _ := Nova[int](2)
	for _, k := range []int{10, 20, 30, 40} {
		b.Inserir(k, k)
	}
	b.Remover(40)
	b.Remover(10) // fusão: raiz + [10] + irmão [30]
	if b.UltimasLeituras() != 3 {
		t.Errorf("fusão: leituras = %d, esperado 3", b.UltimasLeituras())
	}
}

func TestLeiturasSemPaginaRepetida(t *testing.T) {
	a := arvoreGrande(t)
	for k := 600; k >= 10; k -= 10 {
		a.Remover(k)
		if a.UltimasLeituras() > a.Paginas()+3 {
			t.Fatalf("leituras absurdas: %d", a.UltimasLeituras())
		}
		verificar(t, a, "remoção")
	}
}
