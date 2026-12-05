package arvoreb

import (
	"errors"
	"math/rand"
	"sort"
	"testing"
)

// verificar falha o teste se alguma invariante da Árvore B for violada.
func verificar[V any](t *testing.T, a *ArvoreB[V], contexto string) {
	t.Helper()
	if err := a.Verificar(); err != nil {
		t.Fatalf("%s: invariante violada: %v", contexto, err)
	}
}

func TestGrauInvalido(t *testing.T) {
	for _, g := range []int{-1, 0, 1} {
		if _, err := Nova[string](g); !errors.Is(err, ErrGrauInvalido) {
			t.Errorf("t=%d: esperado ErrGrauInvalido, obtido %v", g, err)
		}
	}
}

func TestArvoreVazia(t *testing.T) {
	a, _ := Nova[string](2)
	if _, ok := a.Buscar(10); ok {
		t.Error("busca em árvore vazia não deveria encontrar nada")
	}
	if _, err := a.Remover(10); !errors.Is(err, ErrChaveInexistente) {
		t.Errorf("remoção em árvore vazia: esperado ErrChaveInexistente, obtido %v", err)
	}
	if err := a.Atualizar(10, "x"); !errors.Is(err, ErrChaveInexistente) {
		t.Errorf("atualização em árvore vazia: esperado ErrChaveInexistente, obtido %v", err)
	}
	if r, err := a.BuscarFaixa(0, 100); err != nil || len(r) != 0 {
		t.Errorf("faixa em árvore vazia: esperado vazio sem erro, obtido %v, %v", r, err)
	}
	if a.Altura() != 0 || a.Paginas() != 0 || len(a.ListarEmOrdem()) != 0 {
		t.Error("árvore vazia deveria ter altura 0, 0 páginas e listagem vazia")
	}
	verificar(t, a, "árvore vazia")
}

func TestChaveDuplicada(t *testing.T) {
	a, _ := Nova[string](2)
	if err := a.Inserir(5, "a"); err != nil {
		t.Fatal(err)
	}
	if err := a.Inserir(5, "b"); !errors.Is(err, ErrChaveDuplicada) {
		t.Fatalf("esperado ErrChaveDuplicada, obtido %v", err)
	}
	if v, _ := a.Buscar(5); v != "a" || a.Quantidade() != 1 {
		t.Error("inserção duplicada não deveria alterar a árvore")
	}
}

func TestFaixaInvalida(t *testing.T) {
	a, _ := Nova[string](2)
	if _, err := a.BuscarFaixa(10, 1); !errors.Is(err, ErrFaixaInvalida) {
		t.Errorf("esperado ErrFaixaInvalida, obtido %v", err)
	}
}

func contemEvento(eventos []Evento, tipo TipoEvento) bool {
	for _, e := range eventos {
		if e.Tipo == tipo {
			return true
		}
	}
	return false
}

// Com t=2 (máx. 3 chaves), inserir 1, 2, 3 enche a raiz; o 4 força o split.
func TestSplitDaRaiz(t *testing.T) {
	a, _ := Nova[int](2)
	for _, k := range []int{1, 2, 3} {
		a.Inserir(k, k)
	}
	if a.Altura() != 1 {
		t.Fatalf("altura esperada 1, obtida %d", a.Altura())
	}
	a.Inserir(4, 4)
	if !contemEvento(a.UltimosEventos(), EventoSplit) || !contemEvento(a.UltimosEventos(), EventoNovaRaiz) {
		t.Fatal("inserir em raiz cheia deveria gerar split e nova raiz")
	}
	f := a.Fotografia()
	if a.Altura() != 2 || len(f.Chaves) != 1 || f.Chaves[0] != 2 {
		t.Fatalf("esperado raiz [2] com altura 2, obtido %v altura %d", f.Chaves, a.Altura())
	}
	verificar(t, a, "após split da raiz")
}

// Monta uma árvore t=2 com raiz [20] e folhas [5 10] e [30]; remover 30
// obriga o filho direito a pegar emprestado do irmão esquerdo.
func TestEmprestimoDaEsquerda(t *testing.T) {
	a, _ := Nova[int](2)
	for _, k := range []int{10, 20, 30, 5} {
		a.Inserir(k, k)
	}
	// Estrutura: raiz [20], folhas [5 10] e [30].
	a.Remover(30)
	if !contemEvento(a.UltimosEventos(), EventoEmprestimo) {
		t.Fatalf("esperado empréstimo; eventos: %+v", a.UltimosEventos())
	}
	f := a.Fotografia()
	if len(f.Chaves) != 1 || f.Chaves[0] != 10 {
		t.Fatalf("esperado raiz [10] após empréstimo, obtido %v", f.Chaves)
	}
	verificar(t, a, "após empréstimo")
}

func TestEmprestimoDaDireita(t *testing.T) {
	a, _ := Nova[int](2)
	for _, k := range []int{10, 20, 30, 40} {
		a.Inserir(k, k)
	}
	// Estrutura: raiz [20], folhas [10] e [30 40].
	a.Remover(10)
	if !contemEvento(a.UltimosEventos(), EventoEmprestimo) {
		t.Fatalf("esperado empréstimo; eventos: %+v", a.UltimosEventos())
	}
	f := a.Fotografia()
	if len(f.Chaves) != 1 || f.Chaves[0] != 30 {
		t.Fatalf("esperado raiz [30] após empréstimo, obtido %v", f.Chaves)
	}
	verificar(t, a, "após empréstimo da direita")
}

// Raiz [20] com folhas [10] e [30]: remover 10 obriga a fusão e a altura diminui.
func TestFusaoEReducaoDeAltura(t *testing.T) {
	a, _ := Nova[int](2)
	for _, k := range []int{10, 20, 30, 40} {
		a.Inserir(k, k)
	}
	a.Remover(40) // folhas [10] e [30]
	a.Remover(10)
	ev := a.UltimosEventos()
	if !contemEvento(ev, EventoFusao) || !contemEvento(ev, EventoReducao) {
		t.Fatalf("esperado fusão e redução de altura; eventos: %+v", ev)
	}
	if a.Altura() != 1 {
		t.Fatalf("altura esperada 1, obtida %d", a.Altura())
	}
	verificar(t, a, "após fusão")
}

func TestRemocaoEmNoInterno(t *testing.T) {
	a, _ := Nova[int](2)
	for k := 1; k <= 20; k++ {
		a.Inserir(k, k)
	}
	raiz := a.Fotografia().Chaves[0]
	if _, err := a.Remover(raiz); err != nil {
		t.Fatal(err)
	}
	if a.Contem(raiz) {
		t.Fatal("chave da raiz deveria ter sido removida")
	}
	verificar(t, a, "após remover chave da raiz")
}

func TestBuscaPorFaixa(t *testing.T) {
	a, _ := Nova[int](3)
	for k := 0; k < 200; k += 2 {
		a.Inserir(k, k*10)
	}
	r, err := a.BuscarFaixa(15, 31)
	if err != nil {
		t.Fatal(err)
	}
	esperado := []int{16, 18, 20, 22, 24, 26, 28, 30}
	if len(r) != len(esperado) {
		t.Fatalf("esperado %d resultados, obtido %d", len(esperado), len(r))
	}
	for i, e := range r {
		if e.Chave != esperado[i] || e.Valor != esperado[i]*10 {
			t.Fatalf("posição %d: esperado %d, obtido %d", i, esperado[i], e.Chave)
		}
	}
}

func TestAtualizar(t *testing.T) {
	a, _ := Nova[string](2)
	for k := 1; k <= 10; k++ {
		a.Inserir(k, "antigo")
	}
	paginasAntes := a.Paginas()
	if err := a.Atualizar(7, "novo"); err != nil {
		t.Fatal(err)
	}
	if v, _ := a.Buscar(7); v != "novo" {
		t.Fatalf("esperado 'novo', obtido %q", v)
	}
	if a.Paginas() != paginasAntes {
		t.Error("atualização não deveria mudar a estrutura")
	}
}

// Teste de carga: milhares de inserções e remoções aleatórias comparadas com
// um mapa de referência, verificando as invariantes a cada passo.
func TestAleatorioContraReferencia(t *testing.T) {
	for _, grau := range []int{2, 3, 4, 7} {
		rnd := rand.New(rand.NewSource(int64(grau)))
		a, _ := Nova[int](grau)
		ref := map[int]int{}

		for passo := 0; passo < 4000; passo++ {
			k := rnd.Intn(600)
			if rnd.Intn(100) < 60 {
				err := a.Inserir(k, k*3)
				_, existia := ref[k]
				if existia != errors.Is(err, ErrChaveDuplicada) {
					t.Fatalf("t=%d passo %d: inserir %d, existia=%v, erro=%v", grau, passo, k, existia, err)
				}
				if !existia {
					ref[k] = k * 3
				}
			} else {
				v, err := a.Remover(k)
				esperado, existia := ref[k]
				if existia {
					if err != nil || v != esperado {
						t.Fatalf("t=%d passo %d: remover %d deveria retornar %d, obtido %d, %v", grau, passo, k, esperado, v, err)
					}
					delete(ref, k)
				} else if !errors.Is(err, ErrChaveInexistente) {
					t.Fatalf("t=%d passo %d: remover %d inexistente deveria falhar, obtido %v", grau, passo, k, err)
				}
			}
			verificar(t, a, "carga aleatória")
		}

		// Listagem em ordem deve bater com o mapa ordenado.
		chaves := make([]int, 0, len(ref))
		for k := range ref {
			chaves = append(chaves, k)
		}
		sort.Ints(chaves)
		lista := a.ListarEmOrdem()
		if len(lista) != len(chaves) {
			t.Fatalf("t=%d: listagem com %d itens, esperado %d", grau, len(lista), len(chaves))
		}
		for i, e := range lista {
			if e.Chave != chaves[i] || e.Valor != ref[chaves[i]] {
				t.Fatalf("t=%d: listagem posição %d errada", grau, i)
			}
		}

		// Esvaziar a árvore inteira.
		for _, k := range chaves {
			if _, err := a.Remover(k); err != nil {
				t.Fatalf("t=%d: remover %d: %v", grau, k, err)
			}
			verificar(t, a, "esvaziando")
		}
		if !a.Vazia() || a.Altura() != 0 {
			t.Fatalf("t=%d: árvore deveria estar vazia", grau)
		}
	}
}

// Inserções sequenciais (pior caso de uma BST comum) mantêm a altura logarítmica.
func TestAlturaLogaritmica(t *testing.T) {
	a, _ := Nova[int](3)
	for k := 1; k <= 10000; k++ {
		a.Inserir(k, k)
	}
	// Com t=3, altura <= log_3((n+1)/2) + 1 ≈ 9,1 para n=10000.
	if h := a.Altura(); h > 9 {
		t.Fatalf("altura %d alta demais para 10000 chaves com t=3", h)
	}
	if _, ok := a.Buscar(7777); !ok {
		t.Fatal("chave 7777 deveria existir")
	}
	if a.UltimasLeituras() != a.Altura() && a.UltimasLeituras() > a.Altura() {
		t.Fatalf("busca leu %d páginas, mais que a altura %d", a.UltimasLeituras(), a.Altura())
	}
	verificar(t, a, "inserções sequenciais")
}
