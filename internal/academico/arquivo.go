package academico

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"

	"indicearvoreb/internal/arvoreb"
)

// arquivoIndice é o formato do arquivo JSON de exportação e importação.
type arquivoIndice struct {
	Grau   int     `json:"grau"`
	Alunos []Aluno `json:"alunos"`
}

// arquivoEntrada é o formato lido na importação; Alunos é ponteiro para
// distinguir a chave ausente (ou null) de uma lista vazia.
type arquivoEntrada struct {
	Grau   int      `json:"grau"`
	Alunos *[]Aluno `json:"alunos"`
}

// traduzirErroJSON converte o erro do encoding/json em mensagem em pt-BR,
// sem nomes de tipos Go nem texto em inglês.
func traduzirErroJSON(err error) error {
	const prefixo = "Arquivo JSON inválido"
	var sintaxe *json.SyntaxError
	var tipo *json.UnmarshalTypeError
	switch {
	case errors.Is(err, io.EOF), errors.Is(err, io.ErrUnexpectedEOF):
		return erroValidacao("%s: o arquivo está incompleto.", prefixo)
	case errors.As(err, &sintaxe):
		return erroValidacao("%s: erro de sintaxe perto do caractere %d.", prefixo, sintaxe.Offset)
	case errors.As(err, &tipo):
		if tipo.Field != "" {
			return erroValidacao("%s: o campo \"%s\" tem tipo errado.", prefixo, tipo.Field)
		}
	case strings.HasPrefix(err.Error(), "json: unknown field "):
		campo := strings.Trim(strings.TrimPrefix(err.Error(), "json: unknown field "), `"`)
		return erroValidacao("%s: campo desconhecido \"%s\".", prefixo, campo)
	}
	return erroValidacao("%s.", prefixo)
}

// Exportar devolve o índice em JSON indentado, com os alunos em ordem de matrícula.
func (b *BancoDeDados) Exportar() ([]byte, error) {
	entradas := b.arvore.ListarEmOrdem()
	alunos := make([]Aluno, len(entradas))
	for i, e := range entradas {
		alunos[i] = e.Valor
	}
	return json.MarshalIndent(arquivoIndice{Grau: b.arvore.GrauMinimo(), Alunos: alunos}, "", "  ")
}

// Importar substitui o índice pelo conteúdo do JSON. Qualquer problema
// devolve *ErroValidacao e deixa o banco exatamente como estava.
func (b *BancoDeDados) Importar(dados []byte) (Resultado, error) {
	dados = bytes.TrimPrefix(dados, []byte{0xEF, 0xBB, 0xBF}) // BOM UTF-8
	var entrada arquivoEntrada
	dec := json.NewDecoder(bytes.NewReader(dados))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&entrada); err != nil {
		return Resultado{}, traduzirErroJSON(err)
	}
	if dec.More() {
		return Resultado{}, erroValidacao("Arquivo JSON inválido.")
	}
	if entrada.Alunos == nil {
		return Resultado{}, erroValidacao("Arquivo JSON inválido: o campo \"alunos\" é obrigatório.")
	}
	arq := arquivoIndice{Grau: entrada.Grau, Alunos: *entrada.Alunos}
	if arq.Grau < GrauMin || arq.Grau > GrauMax {
		return Resultado{}, erroValidacao("Grau inválido no arquivo: deve estar entre %d e %d.", GrauMin, GrauMax)
	}
	if len(arq.Alunos) > TotalMax {
		return Resultado{}, erroValidacao("O arquivo tem %s alunos; o máximo é %s.", milhar(len(arq.Alunos)), milhar(TotalMax))
	}
	vistas := make(map[int]int, len(arq.Alunos))
	alunos := make([]Aluno, len(arq.Alunos))
	for i, a := range arq.Alunos {
		valido, err := validarAluno(a)
		if err != nil {
			return Resultado{}, erroValidacao("Aluno nº %s: %s.", milhar(i+1), emContexto(err))
		}
		if anterior, ok := vistas[valido.Matricula]; ok {
			return Resultado{}, erroValidacao("Aluno nº %s: matrícula %d repetida (já aparece no aluno nº %s).",
				milhar(i+1), valido.Matricula, milhar(anterior))
		}
		vistas[valido.Matricula] = i + 1
		alunos[i] = valido
	}

	nova, err := arvoreb.Nova[Aluno](arq.Grau)
	if err != nil {
		return Resultado{}, erroValidacao("Grau inválido no arquivo: %s.", emContexto(err))
	}
	antiga := b.arvore
	b.arvore = nova
	if _, err := b.inserirTodos(alunos); err != nil {
		b.arvore = antiga
		return Resultado{}, erroValidacao("Não foi possível carregar o índice: %s.", emContexto(err))
	}
	return Resultado{
		Mensagem: fmt.Sprintf("Índice carregado: %s alunos, t=%d.", milhar(len(alunos)), arq.Grau),
		Eventos:  []arvoreb.Evento{},
	}, nil
}
