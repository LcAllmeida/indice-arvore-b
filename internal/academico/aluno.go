// Package academico é a camada de aplicação: cadastro de alunos indexado
// por uma árvore B (matrícula como chave).
package academico

import (
	"fmt"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Limites e parâmetros da aplicação.
const (
	MatriculaMin  = 1
	MatriculaMax  = 999_999_999
	NomeMax       = 80
	CursoMax      = 60
	GrauMin       = 2
	GrauMax       = 10
	GerarMax      = 5000
	TotalMax      = 20000
	TamanhoPagina = 50
)

// Aluno é o registro armazenado no índice.
type Aluno struct {
	Matricula int    `json:"matricula"`
	Nome      string `json:"nome"`
	Curso     string `json:"curso"`
}

// ErroValidacao indica dados de entrada inválidos.
type ErroValidacao struct {
	Mensagem string
}

// Error implementa a interface error.
func (e *ErroValidacao) Error() string { return e.Mensagem }

func erroValidacao(formato string, args ...any) error {
	return &ErroValidacao{Mensagem: fmt.Sprintf(formato, args...)}
}

// milhar formata um inteiro com ponto como separador de milhar (20.000).
func milhar(n int) string {
	negativo := n < 0
	digitos := strconv.Itoa(n)
	if negativo {
		digitos = digitos[1:]
	}
	var sb strings.Builder
	for i, d := range digitos {
		if i > 0 && (len(digitos)-i)%3 == 0 {
			sb.WriteByte('.')
		}
		sb.WriteRune(d)
	}
	if negativo {
		return "-" + sb.String()
	}
	return sb.String()
}

// contar devolve "1 aluno" ou "5.000 alunos", conforme o número.
func contar(n int, singular, plural string) string {
	if n == 1 {
		return "1 " + singular
	}
	return milhar(n) + " " + plural
}

// emContexto transforma a mensagem de um erro para ser embutida no meio de
// outra frase: sem o ponto final e com a inicial minúscula.
func emContexto(err error) string {
	m := strings.TrimSuffix(err.Error(), ".")
	r, tam := utf8.DecodeRuneInString(m)
	if r == utf8.RuneError {
		return m
	}
	return string(unicode.ToLower(r)) + m[tam:]
}

// validarMatricula verifica se a matrícula está no intervalo permitido.
func validarMatricula(m int) error {
	if m < MatriculaMin || m > MatriculaMax {
		return erroValidacao("Matrícula inválida: deve estar entre %s e %s.", milhar(MatriculaMin), milhar(MatriculaMax))
	}
	return nil
}

// temControle informa se o texto tem algum caractere de controle
// (quebra de linha, tabulação, NUL etc.).
func temControle(s string) bool {
	return strings.IndexFunc(s, unicode.IsControl) >= 0
}

// validarAluno valida os campos e devolve o aluno com nome e curso sem
// espaços nas pontas.
func validarAluno(a Aluno) (Aluno, error) {
	if err := validarMatricula(a.Matricula); err != nil {
		return Aluno{}, err
	}
	// Caracteres de controle são checados antes do TrimSpace, que removeria
	// quebras de linha e tabulações das pontas.
	if temControle(a.Nome) {
		return Aluno{}, erroValidacao("O nome não pode ter caracteres de controle.")
	}
	if temControle(a.Curso) {
		return Aluno{}, erroValidacao("O curso não pode ter caracteres de controle.")
	}
	a.Nome = strings.TrimSpace(a.Nome)
	a.Curso = strings.TrimSpace(a.Curso)
	if a.Nome == "" {
		return Aluno{}, erroValidacao("O nome é obrigatório.")
	}
	if utf8.RuneCountInString(a.Nome) > NomeMax {
		return Aluno{}, erroValidacao("Nome muito longo: o máximo é de %s caracteres.", milhar(NomeMax))
	}
	if a.Curso == "" {
		return Aluno{}, erroValidacao("O curso é obrigatório.")
	}
	if utf8.RuneCountInString(a.Curso) > CursoMax {
		return Aluno{}, erroValidacao("Curso muito longo: o máximo é de %s caracteres.", milhar(CursoMax))
	}
	return a, nil
}
