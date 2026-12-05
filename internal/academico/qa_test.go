package academico

import (
	"errors"
	"strings"
	"testing"
	"unicode"
	"unicode/utf8"

	"indicearvoreb/internal/arvoreb"
)

func bancoComTres(t *testing.T) *BancoDeDados {
	t.Helper()
	b, _ := Novo(5)
	for i := 1; i <= 3; i++ {
		if _, err := b.Inserir(Aluno{Matricula: i * 100, Nome: "X", Curso: "Y"}); err != nil {
			t.Fatal(err)
		}
	}
	return b
}

func TestImportarMensagensEmPortugues(t *testing.T) {
	casos := []struct{ nome, json, esperado string }{
		{"sintaxe", "lixo", "Arquivo JSON inválido: erro de sintaxe perto do caractere 1."},
		{"tipo errado", `{"grau":3,"alunos":"x"}`, `Arquivo JSON inválido: o campo "alunos" tem tipo errado.`},
		{"tipo errado aninhado", `{"grau":3,"alunos":[{"matricula":"a","nome":"N","curso":"C"}]}`, `Arquivo JSON inválido: o campo "alunos.matricula" tem tipo errado.`},
		{"incompleto", "{", "Arquivo JSON inválido: o arquivo está incompleto."},
		{"vazio", "", "Arquivo JSON inválido: o arquivo está incompleto."},
		{"campo desconhecido", `{"grau":3,"alunos":[],"extra":1}`, `Arquivo JSON inválido: campo desconhecido "extra".`},
		{"sem alunos", `{"grau":3}`, `Arquivo JSON inválido: o campo "alunos" é obrigatório.`},
		{"alunos null", `{"grau":3,"alunos":null}`, `Arquivo JSON inválido: o campo "alunos" é obrigatório.`},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			b := bancoComTres(t)
			_, err := b.Importar([]byte(c.json))
			var ev *ErroValidacao
			if !errors.As(err, &ev) {
				t.Fatalf("esperava *ErroValidacao, veio %v", err)
			}
			if err.Error() != c.esperado {
				t.Errorf("mensagem = %q, esperado %q", err.Error(), c.esperado)
			}
			if _, total, _ := b.Listar(1); total != 3 || b.Estado().Grau != 5 {
				t.Errorf("banco alterado: total=%d", total)
			}
		})
	}
}

func TestImportarOutrosErrosGenericos(t *testing.T) {
	b := bancoComTres(t)
	_, err := b.Importar([]byte(`[1,2]`))
	if err == nil || strings.Contains(err.Error(), "Go") || strings.Contains(err.Error(), "json:") {
		t.Errorf("mensagem vaza detalhes: %v", err)
	}
}

func TestImportarComBOM(t *testing.T) {
	b, _ := Novo(3)
	dados := append([]byte{0xEF, 0xBB, 0xBF}, []byte(`{"grau":4,"alunos":[{"matricula":1,"nome":"A","curso":"C"}]}`)...)
	if _, err := b.Importar(dados); err != nil {
		t.Fatal(err)
	}
	if b.Estado().Quantidade != 1 || b.Estado().Grau != 4 {
		t.Errorf("estado: %+v", b.Estado())
	}
}

func TestImportarAlunosVazioEhValido(t *testing.T) {
	b := bancoComTres(t)
	if _, err := b.Importar([]byte(`{"grau":3,"alunos":[]}`)); err != nil {
		t.Fatal(err)
	}
	if b.Estado().Quantidade != 0 || b.Estado().Grau != 3 {
		t.Errorf("estado: %+v", b.Estado())
	}
}

func TestMensagensDeErroSemRepeticao(t *testing.T) {
	b := bancoComTres(t)
	_, res, err := b.Buscar(12345)
	if !errors.Is(err, arvoreb.ErrChaveInexistente) {
		t.Fatalf("err = %v", err)
	}
	if res.Mensagem != "Matrícula 12345 não encontrada." {
		t.Errorf("buscar: %q", res.Mensagem)
	}
	res, err = b.Inserir(Aluno{Matricula: 100, Nome: "X", Curso: "Y"})
	if !errors.Is(err, arvoreb.ErrChaveDuplicada) || res.Mensagem != "A matrícula 100 já existe." {
		t.Errorf("inserir: %q, %v", res.Mensagem, err)
	}
	res, err = b.Atualizar(Aluno{Matricula: 7, Nome: "X", Curso: "Y"})
	if !errors.Is(err, arvoreb.ErrChaveInexistente) || res.Mensagem != "Matrícula 7 não encontrada." {
		t.Errorf("atualizar: %q, %v", res.Mensagem, err)
	}
	_, res, err = b.Remover(7)
	if !errors.Is(err, arvoreb.ErrChaveInexistente) || res.Mensagem != "Matrícula 7 não encontrada." {
		t.Errorf("remover: %q, %v", res.Mensagem, err)
	}
}

func TestCaracteresDeControle(t *testing.T) {
	b, _ := Novo(3)
	for _, c := range []string{"a\nb", "a\tb", "a\x00b", "a\x7fb"} {
		_, err := b.Inserir(Aluno{Matricula: 1, Nome: c, Curso: "C"})
		if err == nil || err.Error() != "O nome não pode ter caracteres de controle." {
			t.Errorf("nome %q: %v", c, err)
		}
		_, err = b.Inserir(Aluno{Matricula: 1, Nome: "N", Curso: c})
		if err == nil || err.Error() != "O curso não pode ter caracteres de controle." {
			t.Errorf("curso %q: %v", c, err)
		}
	}
	if _, err := b.Inserir(Aluno{Matricula: 1, Nome: "José Á", Curso: "C"}); err != nil {
		t.Errorf("nome válido recusado: %v", err)
	}
}

func TestOperacoesEmIndiceVazio(t *testing.T) {
	b, _ := Novo(3)
	_, res, err := b.Buscar(5)
	checar := func(nome string, res Resultado, err error) {
		t.Helper()
		if err == nil && nome != "faixa" {
			t.Errorf("%s: esperava erro", nome)
		}
		if res.Leituras != 0 {
			t.Errorf("%s: leituras = %d", nome, res.Leituras)
		}
		if !strings.Contains(res.Mensagem, "A árvore está vazia.") {
			t.Errorf("%s: mensagem = %q", nome, res.Mensagem)
		}
		for _, e := range res.Eventos {
			if strings.Contains(e.Mensagem, "folha") {
				t.Errorf("%s: evento cita folha: %q", nome, e.Mensagem)
			}
		}
	}
	checar("buscar", res, err)
	_, res, err = b.Remover(5)
	checar("remover", res, err)
	res, err = b.Atualizar(Aluno{Matricula: 5, Nome: "N", Curso: "C"})
	checar("atualizar", res, err)
	_, res, err = b.BuscarFaixa(1, 10)
	checar("faixa", res, err)
}

func TestAtualizarContaLeituras(t *testing.T) {
	b, _ := Novo(2)
	for i := 1; i <= 40; i++ {
		b.Inserir(Aluno{Matricula: i, Nome: "N", Curso: "C"})
	}
	_, busca, _ := b.Buscar(20)
	res, err := b.Atualizar(Aluno{Matricula: 20, Nome: "Novo", Curso: "C"})
	if err != nil {
		t.Fatal(err)
	}
	if res.Leituras != busca.Leituras || res.Leituras < 2 {
		t.Errorf("leituras = %d, esperado %d", res.Leituras, busca.Leituras)
	}
}

func TestControleNasPontasRecusado(t *testing.T) {
	b, _ := Novo(3)
	for _, c := range []string{"Ana\n", "\tAna", "\x00Ana", "Ana\r"} {
		if _, err := b.Inserir(Aluno{Matricula: 1, Nome: c, Curso: "C"}); err == nil {
			t.Errorf("nome %q aceito", c)
		}
		if _, err := b.Inserir(Aluno{Matricula: 1, Nome: "Ana", Curso: c}); err == nil {
			t.Errorf("curso %q aceito", c)
		}
	}
	if _, err := b.Inserir(Aluno{Matricula: 1, Nome: " Ana ", Curso: "C"}); err != nil {
		t.Errorf("espaços simples deveriam ser aparados: %v", err)
	}
}

func TestMilhar(t *testing.T) {
	casos := map[int]string{0: "0", 7: "7", 999: "999", 1000: "1.000", 20000: "20.000", 999999999: "999.999.999", -1234: "-1.234"}
	for n, esperado := range casos {
		if got := milhar(n); got != esperado {
			t.Errorf("milhar(%d) = %q, esperado %q", n, got, esperado)
		}
	}
}

// Toda mensagem de validação começa com maiúscula, termina com ponto e usa
// separador de milhar nos números grandes.
func TestMensagensDeValidacaoPadronizadas(t *testing.T) {
	b, _ := Novo(3)
	_, e1 := b.Inserir(Aluno{Matricula: 0, Nome: "A", Curso: "C"})
	_, e2 := b.Inserir(Aluno{Matricula: 1, Nome: "", Curso: "C"})
	_, e3 := b.Inserir(Aluno{Matricula: 1, Nome: strings.Repeat("a", 81), Curso: "C"})
	_, e4 := b.Inserir(Aluno{Matricula: 1, Nome: "A", Curso: ""})
	_, _, e5 := b.BuscarFaixa(5, 1)
	_, e6 := b.Gerar(0, ModoAleatorio)
	_, e7 := b.Gerar(1, "x")
	_, e8 := b.AlterarGrau(99)
	_, e9 := b.Importar([]byte(`{"grau":3,"alunos":[{"matricula":0,"nome":"A","curso":"C"}]}`))
	_, e10 := b.Importar([]byte(`{"grau":1,"alunos":[]}`))
	for i, err := range []error{e1, e2, e3, e4, e5, e6, e7, e8, e9, e10} {
		if err == nil {
			t.Fatalf("caso %d: esperava erro", i+1)
		}
		m := err.Error()
		if r, _ := utf8.DecodeRuneInString(m); !unicode.IsUpper(r) || !strings.HasSuffix(m, ".") {
			t.Errorf("caso %d: fora do padrão: %q", i+1, m)
		}
	}
	if e1.Error() != "Matrícula inválida: deve estar entre 1 e 999.999.999." {
		t.Errorf("milhar na matrícula: %q", e1)
	}
	if e6.Error() != "Quantidade inválida: deve estar entre 1 e 5.000." {
		t.Errorf("milhar na quantidade: %q", e6)
	}
	if e9.Error() != "Aluno nº 1: matrícula inválida: deve estar entre 1 e 999.999.999." {
		t.Errorf("contexto: %q", e9)
	}
}
