package academico

import (
	"errors"
	"fmt"
	"strings"
	"testing"
)

func TestExportarImportarIdaEVolta(t *testing.T) {
	origem, _ := Novo(4)
	for i := 50; i >= 1; i-- {
		if _, err := origem.Inserir(Aluno{Matricula: i * 10, Nome: fmt.Sprintf("Aluno %d", i), Curso: "Computação"}); err != nil {
			t.Fatal(err)
		}
	}
	dados, err := origem.Exportar()
	if err != nil {
		t.Fatal(err)
	}
	destino, _ := Novo(2)
	res, err := destino.Importar(dados)
	if err != nil {
		t.Fatal(err)
	}
	if res.Mensagem != "Índice carregado: 50 alunos, t=4." {
		t.Errorf("mensagem inesperada: %q", res.Mensagem)
	}
	if g := destino.Estado().Grau; g != 4 {
		t.Errorf("grau = %d, esperado 4", g)
	}
	a, _, _ := origem.Listar(1)
	b, total, _ := destino.Listar(1)
	if total != 50 || len(a) != len(b) {
		t.Fatalf("total = %d", total)
	}
	for i := range a {
		if a[i] != b[i] {
			t.Errorf("aluno %d difere: %v x %v", i, a[i], b[i])
		}
	}
	if _, err := destino.Verificar(); err != nil {
		t.Error(err)
	}
}

func TestImportarInvalido(t *testing.T) {
	muitos := &strings.Builder{}
	muitos.WriteString(`{"grau":3,"alunos":[`)
	for i := 1; i <= TotalMax+1; i++ {
		if i > 1 {
			muitos.WriteString(",")
		}
		fmt.Fprintf(muitos, `{"matricula":%d,"nome":"N","curso":"C"}`, i)
	}
	muitos.WriteString(`]}`)

	casos := []struct{ nome, json string }{
		{"json quebrado", "{"},
		{"grau baixo", `{"grau":1,"alunos":[]}`},
		{"grau alto", `{"grau":11,"alunos":[]}`},
		{"matrícula repetida", `{"grau":3,"alunos":[{"matricula":1,"nome":"A","curso":"C"},{"matricula":1,"nome":"B","curso":"C"}]}`},
		{"nome vazio", `{"grau":3,"alunos":[{"matricula":1,"nome":"A","curso":"C"},{"matricula":2,"nome":"","curso":"C"}]}`},
		{"excede o limite", muitos.String()},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			b, _ := Novo(5)
			for i := 1; i <= 3; i++ {
				b.Inserir(Aluno{Matricula: i * 100, Nome: "X", Curso: "Y"})
			}
			antes, _, _ := b.Listar(1)
			_, err := b.Importar([]byte(c.json))
			var ev *ErroValidacao
			if !errors.As(err, &ev) {
				t.Fatalf("esperava *ErroValidacao, veio %v", err)
			}
			depois, total, _ := b.Listar(1)
			if total != 3 || len(depois) != 3 || b.Estado().Grau != 5 {
				t.Fatalf("banco alterado: total=%d grau=%d", total, b.Estado().Grau)
			}
			for i := range antes {
				if antes[i] != depois[i] {
					t.Errorf("aluno %d mudou", i)
				}
			}
		})
	}

	b, _ := Novo(5)
	_, err := b.Importar([]byte(`{"grau":3,"alunos":[{"matricula":1,"nome":"A","curso":"C"},{"matricula":2,"nome":"","curso":"C"}]}`))
	if err == nil || !strings.Contains(err.Error(), "Aluno nº 2: o nome é obrigatório.") {
		t.Errorf("mensagem sem posição: %v", err)
	}
}
