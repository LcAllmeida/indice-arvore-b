package academico

import (
	"strings"
	"testing"
)

func TestGerarAleatorio(t *testing.T) {
	b := novoBanco(t, 3)
	r, err := b.Gerar(300, ModoAleatorio)
	if err != nil {
		t.Fatalf("Gerar: %v", err)
	}
	if q := b.Estado().Quantidade; q != 300 {
		t.Fatalf("Quantidade = %d, esperado 300", q)
	}
	for p := 1; p <= 6; p++ {
		lista, _, _ := b.Listar(p)
		for _, a := range lista {
			if a.Matricula < 100000 || a.Matricula > 999999 {
				t.Fatalf("matrícula fora da faixa: %d", a.Matricula)
			}
			if a.Nome == "" || a.Curso == "" {
				t.Fatalf("aluno incompleto: %+v", a)
			}
		}
	}
	if _, err := b.Verificar(); err != nil {
		t.Fatalf("Verificar: %v", err)
	}
	if !strings.Contains(r.Mensagem, "300") || !strings.Contains(r.Mensagem, "splits") {
		t.Fatalf("mensagem inesperada: %q", r.Mensagem)
	}
}

func TestGerarSequencial(t *testing.T) {
	b := novoBanco(t, 3)
	if _, err := b.Gerar(5, ModoSequencial); err != nil {
		t.Fatal(err)
	}
	lista, total, _ := b.Listar(1)
	if total != 5 {
		t.Fatalf("total = %d", total)
	}
	for i, a := range lista {
		if a.Matricula != 100001+i {
			t.Fatalf("matrícula %d, esperado %d", a.Matricula, 100001+i)
		}
	}
	if _, err := b.Inserir(Aluno{Matricula: 200500, Nome: "Fulano", Curso: "Direito"}); err != nil {
		t.Fatal(err)
	}
	if _, err := b.Gerar(2, ModoSequencial); err != nil {
		t.Fatal(err)
	}
	for _, m := range []int{200501, 200502} {
		if _, _, err := b.Buscar(m); err != nil {
			t.Fatalf("matrícula %d ausente: %v", m, err)
		}
	}
	if q := b.Estado().Quantidade; q != 8 {
		t.Fatalf("Quantidade = %d, esperado 8", q)
	}
}

func TestGerarLimites(t *testing.T) {
	b := novoBanco(t, 3)
	casos := []struct {
		q    int
		modo string
	}{{0, ModoAleatorio}, {5001, ModoAleatorio}, {10, "xyz"}}
	for _, c := range casos {
		_, err := b.Gerar(c.q, c.modo)
		if !ehValidacao(err) {
			t.Errorf("Gerar(%d, %q): esperado ErroValidacao, obtido %v", c.q, c.modo, err)
		}
		if q := b.Estado().Quantidade; q != 0 {
			t.Errorf("Quantidade = %d após erro", q)
		}
	}
}

func TestGerarSemInsercaoParcial(t *testing.T) {
	b := novoBanco(t, 3)
	if _, err := b.Inserir(Aluno{Matricula: 999_999_998, Nome: "Fulano", Curso: "Direito"}); err != nil {
		t.Fatal(err)
	}
	if _, err := b.Gerar(5, ModoSequencial); !ehValidacao(err) {
		t.Fatalf("esperado ErroValidacao, obtido %v", err)
	}
	if q := b.Estado().Quantidade; q != 1 {
		t.Fatalf("Quantidade = %d, esperado 1", q)
	}

	c := novoBanco(t, 3)
	for _, n := range []int{5000, 5000, 5000, 4999} {
		if _, err := c.Gerar(n, ModoAleatorio); err != nil {
			t.Fatal(err)
		}
	}
	if q := c.Estado().Quantidade; q != 19999 {
		t.Fatalf("Quantidade = %d, esperado 19999", q)
	}
	if _, err := c.Gerar(2, ModoAleatorio); !ehValidacao(err) {
		t.Fatalf("esperado ErroValidacao, obtido %v", err)
	}
	if q := c.Estado().Quantidade; q != 19999 {
		t.Fatalf("Quantidade = %d, esperado 19999", q)
	}
}

func TestGerarMensagemSingularEPlural(t *testing.T) {
	b, _ := Novo(3)
	r, err := b.Gerar(1, ModoSequencial)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(r.Mensagem, "1 aluno gerado (sequencial): 0 splits;") {
		t.Errorf("singular: %q", r.Mensagem)
	}
	b2, _ := Novo(3)
	r, err = b2.Gerar(2, ModoAleatorio)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(r.Mensagem, "2 alunos gerados (aleatório): ") {
		t.Errorf("plural: %q", r.Mensagem)
	}
}
