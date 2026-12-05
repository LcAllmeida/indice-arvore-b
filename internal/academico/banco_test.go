package academico

import (
	"errors"
	"math/rand"
	"strings"
	"testing"

	"indicearvoreb/internal/arvoreb"
)

func novoBanco(t *testing.T, grau int) *BancoDeDados {
	t.Helper()
	b, err := Novo(grau)
	if err != nil {
		t.Fatalf("Novo(%d): %v", grau, err)
	}
	return b
}

func alunoPadrao() Aluno {
	return Aluno{Matricula: 1001, Nome: "Ana Souza", Curso: "Engenharia de Software"}
}

func ehValidacao(err error) bool {
	var ev *ErroValidacao
	return errors.As(err, &ev)
}

func TestNovoGrauInvalido(t *testing.T) {
	for _, g := range []int{1, 11} {
		if _, err := Novo(g); !ehValidacao(err) {
			t.Errorf("Novo(%d): esperava *ErroValidacao, obteve %v", g, err)
		}
	}
}

func TestInserirEBuscar(t *testing.T) {
	b := novoBanco(t, 3)
	res, err := b.Inserir(alunoPadrao())
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(res.Mensagem, "1001") {
		t.Errorf("mensagem sem matrícula: %q", res.Mensagem)
	}
	a, res, err := b.Buscar(1001)
	if err != nil {
		t.Fatal(err)
	}
	if a != alunoPadrao() {
		t.Errorf("aluno diferente: %+v", a)
	}
	if res.Leituras < 1 {
		t.Errorf("leituras = %d", res.Leituras)
	}
	if !strings.Contains(res.Mensagem, "1001") {
		t.Errorf("mensagem sem matrícula: %q", res.Mensagem)
	}
}

func TestInserirAparaEspacos(t *testing.T) {
	b := novoBanco(t, 3)
	if _, err := b.Inserir(Aluno{Matricula: 1, Nome: "  Ana  ", Curso: " Direito "}); err != nil {
		t.Fatal(err)
	}
	a, _, _ := b.Buscar(1)
	if a.Nome != "Ana" || a.Curso != "Direito" {
		t.Errorf("não aparou: %+v", a)
	}
}

func TestValidacoesAluno(t *testing.T) {
	casos := []struct {
		nome string
		a    Aluno
		ok   bool
	}{
		{"matrícula 0", Aluno{0, "A", "C"}, false},
		{"matrícula -1", Aluno{-1, "A", "C"}, false},
		{"matrícula grande", Aluno{1_000_000_000, "A", "C"}, false},
		{"nome vazio", Aluno{1, "", "C"}, false},
		{"nome em branco", Aluno{1, "   ", "C"}, false},
		{"nome 81", Aluno{1, strings.Repeat("a", 81), "C"}, false},
		{"curso vazio", Aluno{1, "A", ""}, false},
		{"curso 61", Aluno{1, "A", strings.Repeat("c", 61)}, false},
		{"limites", Aluno{1, strings.Repeat("a", 80), strings.Repeat("c", 60)}, true},
		{"limites acentuados", Aluno{MatriculaMax, strings.Repeat("é", 80), strings.Repeat("ç", 60)}, true},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			b := novoBanco(t, 3)
			_, err := b.Inserir(c.a)
			if c.ok && err != nil {
				t.Errorf("esperava ok, obteve %v", err)
			}
			if !c.ok && !ehValidacao(err) {
				t.Errorf("esperava *ErroValidacao, obteve %v", err)
			}
		})
	}
}

func TestInserirDuplicado(t *testing.T) {
	b := novoBanco(t, 3)
	b.Inserir(alunoPadrao())
	if _, err := b.Inserir(alunoPadrao()); !errors.Is(err, arvoreb.ErrChaveDuplicada) {
		t.Errorf("obteve %v", err)
	}
}

func TestBuscarInexistente(t *testing.T) {
	b := novoBanco(t, 3)
	b.Inserir(alunoPadrao())
	_, res, err := b.Buscar(42)
	if !errors.Is(err, arvoreb.ErrChaveInexistente) {
		t.Errorf("obteve %v", err)
	}
	if res.Leituras < 1 {
		t.Errorf("leituras = %d", res.Leituras)
	}
}

func TestAtualizar(t *testing.T) {
	b := novoBanco(t, 3)
	for i := 1; i <= 8; i++ {
		b.Inserir(Aluno{i, "Nome", "Curso"})
	}
	antes := b.Estado().Paginas
	if _, err := b.Atualizar(Aluno{3, "Novo", "Outro"}); err != nil {
		t.Fatal(err)
	}
	if b.Estado().Paginas != antes {
		t.Error("número de páginas mudou")
	}
	a, _, _ := b.Buscar(3)
	if a.Nome != "Novo" || a.Curso != "Outro" {
		t.Errorf("não atualizou: %+v", a)
	}
	if _, err := b.Atualizar(Aluno{99, "X", "Y"}); !errors.Is(err, arvoreb.ErrChaveInexistente) {
		t.Errorf("obteve %v", err)
	}
}

func TestRemover(t *testing.T) {
	b := novoBanco(t, 3)
	b.Inserir(alunoPadrao())
	a, _, err := b.Remover(1001)
	if err != nil || a != alunoPadrao() {
		t.Fatalf("a=%+v err=%v", a, err)
	}
	if _, _, err := b.Buscar(1001); !errors.Is(err, arvoreb.ErrChaveInexistente) {
		t.Errorf("obteve %v", err)
	}
	if _, _, err := b.Remover(0); !ehValidacao(err) {
		t.Errorf("obteve %v", err)
	}
	if _, _, err := b.Remover(5); !errors.Is(err, arvoreb.ErrChaveInexistente) {
		t.Errorf("obteve %v", err)
	}
}

func TestEstado(t *testing.T) {
	b := novoBanco(t, 3)
	e := b.Estado()
	if e.Grau != 3 || e.MaxChaves != 5 || e.MinChaves != 2 {
		t.Errorf("estado: %+v", e)
	}
	for i := 1; i <= 10; i++ {
		b.Inserir(Aluno{i, "N", "C"})
	}
	e = b.Estado()
	if e.Quantidade != 10 || e.Altura < 2 {
		t.Errorf("estado: %+v", e)
	}
}

func preencher(t *testing.T, b *BancoDeDados, matriculas []int) {
	t.Helper()
	for _, m := range matriculas {
		if _, err := b.Inserir(Aluno{Matricula: m, Nome: "Aluno", Curso: "Curso"}); err != nil {
			t.Fatalf("Inserir(%d): %v", m, err)
		}
	}
}

func sequencia(n int) []int {
	s := make([]int, n)
	for i := range s {
		s[i] = i + 1
	}
	return s
}

func TestBuscarFaixa(t *testing.T) {
	b := novoBanco(t, 3)
	preencher(t, b, sequencia(100))
	alunos, res, err := b.BuscarFaixa(10, 20)
	if err != nil {
		t.Fatal(err)
	}
	if len(alunos) != 11 {
		t.Fatalf("esperava 11 alunos, obteve %d", len(alunos))
	}
	for i, a := range alunos {
		if a.Matricula != 10+i {
			t.Errorf("posição %d: matrícula %d", i, a.Matricula)
		}
	}
	if res.Mensagem == "" {
		t.Error("mensagem vazia")
	}
	if _, _, err := b.BuscarFaixa(20, 10); !ehValidacao(err) {
		t.Errorf("esperava *ErroValidacao, obteve %v", err)
	}
	if _, _, err := b.BuscarFaixa(0, 10); !ehValidacao(err) {
		t.Errorf("esperava *ErroValidacao, obteve %v", err)
	}
}

func TestListarPaginado(t *testing.T) {
	b := novoBanco(t, 3)
	alunos, total, paginas := b.Listar(1)
	if len(alunos) != 0 || total != 0 || paginas != 1 {
		t.Errorf("vazio: %d, %d, %d", len(alunos), total, paginas)
	}
	preencher(t, b, sequencia(120))
	alunos, total, paginas = b.Listar(1)
	if len(alunos) != 50 || total != 120 || paginas != 3 {
		t.Errorf("página 1: %d, %d, %d", len(alunos), total, paginas)
	}
	ultima, _, _ := b.Listar(3)
	if len(ultima) != 20 {
		t.Errorf("página 3: %d", len(ultima))
	}
	zero, _, _ := b.Listar(0)
	if len(zero) != 50 || zero[0] != alunos[0] {
		t.Error("Listar(0) deveria ser igual a Listar(1)")
	}
	alta, _, _ := b.Listar(99)
	if len(alta) != 20 || alta[0] != ultima[0] {
		t.Error("Listar(99) deveria ser igual a Listar(3)")
	}
}

func TestVerificar(t *testing.T) {
	b := novoBanco(t, 2)
	rng := rand.New(rand.NewSource(1))
	for _, m := range rng.Perm(500) {
		preencher(t, b, []int{m + 1})
	}
	res, err := b.Verificar()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(res.Mensagem, "Todas as regras da Árvore B foram respeitadas") {
		t.Errorf("mensagem: %q", res.Mensagem)
	}
}

func TestAlterarGrau(t *testing.T) {
	b := novoBanco(t, 2)
	preencher(t, b, sequencia(200))
	antes, _, _ := b.Listar(1)
	alturaAntes := b.Estado().Altura
	res, err := b.AlterarGrau(5)
	if err != nil {
		t.Fatal(err)
	}
	e := b.Estado()
	if e.Grau != 5 || e.Quantidade != 200 || e.Altura > alturaAntes {
		t.Errorf("estado: %+v", e)
	}
	depois, _, _ := b.Listar(1)
	if len(depois) != len(antes) || depois[0] != antes[0] || depois[49] != antes[49] {
		t.Error("alunos diferentes após alterar o grau")
	}
	if !strings.Contains(res.Mensagem, "altura") || len(res.Eventos) != 0 {
		t.Errorf("resultado: %+v", res)
	}
	for _, g := range []int{1, 11} {
		if _, err := b.AlterarGrau(g); !ehValidacao(err) {
			t.Errorf("AlterarGrau(%d): %v", g, err)
		}
	}
	if b.Estado().Grau != 5 {
		t.Error("grau mudou após erro")
	}
}

func TestLimpar(t *testing.T) {
	b := novoBanco(t, 4)
	preencher(t, b, sequencia(30))
	res := b.Limpar()
	e := b.Estado()
	if e.Quantidade != 0 || e.Grau != 4 || res.Mensagem == "" {
		t.Errorf("estado: %+v, res: %+v", e, res)
	}
}

func TestInserirTodosPropagaErro(t *testing.T) {
	b := novoBanco(t, 3)
	alunos := []Aluno{
		{Matricula: 1, Nome: "A", Curso: "C"},
		{Matricula: 2, Nome: "B", Curso: "C"},
		{Matricula: 1, Nome: "A2", Curso: "C"},
	}
	_, err := b.inserirTodos(alunos)
	if !errors.Is(err, arvoreb.ErrChaveDuplicada) {
		t.Fatalf("esperava ErrChaveDuplicada, obteve %v", err)
	}
	if !strings.Contains(err.Error(), "1") {
		t.Errorf("erro sem matrícula: %v", err)
	}
}

// O limite total vale também para a inserção individual: sem isso o índice
// passaria de 20.000 alunos e o arquivo salvo não poderia ser carregado de volta.
func TestInserirRespeitaLimiteTotal(t *testing.T) {
	b := novoBanco(t, 3)
	for i := 0; i < TotalMax/GerarMax; i++ {
		if _, err := b.Gerar(GerarMax, ModoSequencial); err != nil {
			t.Fatalf("gerar: %v", err)
		}
	}
	_, err := b.Inserir(Aluno{Matricula: 1, Nome: "Ana", Curso: "Direito"})
	var ev *ErroValidacao
	if !errors.As(err, &ev) {
		t.Fatalf("esperava ErroValidacao ao passar do limite, veio %v", err)
	}
	if !strings.Contains(ev.Mensagem, "20.000") {
		t.Fatalf("mensagem sem o limite: %q", ev.Mensagem)
	}
	if b.arvore.Quantidade() != TotalMax {
		t.Fatalf("quantidade mudou: %d", b.arvore.Quantidade())
	}
	arquivo, err := b.Exportar()
	if err != nil {
		t.Fatalf("exportar: %v", err)
	}
	if _, err := b.Importar(arquivo); err != nil {
		t.Fatalf("o índice cheio deve poder ser salvo e carregado de volta: %v", err)
	}
}
