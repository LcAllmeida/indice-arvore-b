package academico

import (
	"fmt"

	"indicearvoreb/internal/arvoreb"
)

// Modos de geração de alunos fictícios.
const (
	ModoAleatorio  = "aleatorio"
	ModoSequencial = "sequencial"
)

// Faixa de matrículas usada pelo gerador.
const (
	geradorMatriculaMin = 100_000
	geradorMatriculaMax = 999_999
)

var nomesFicticios = []string{
	"Ana", "Bruno", "Carla", "Daniel", "Eduarda", "Felipe", "Gabriela", "Henrique",
	"Isabela", "João", "Karina", "Lucas", "Mariana", "Nicolas", "Olívia", "Pedro",
	"Quitéria", "Rafael", "Sofia", "Thiago", "Valentina", "Wesley",
}

var sobrenomesFicticios = []string{
	"Silva", "Souza", "Oliveira", "Santos", "Pereira", "Costa", "Rodrigues", "Almeida",
	"Nascimento", "Lima", "Araújo", "Fernandes", "Carvalho", "Gomes", "Martins", "Rocha",
	"Ribeiro", "Alves", "Monteiro", "Barbosa",
}

var cursosFicticios = []string{
	"Engenharia de Software", "Direito", "Medicina", "Agronomia", "Administração",
	"Ciências Contábeis", "Psicologia", "Engenharia Civil", "Medicina Veterinária",
	"Enfermagem",
}

func (b *BancoDeDados) alunoFicticio(matricula int) Aluno {
	nome := nomesFicticios[b.aleatorio.Intn(len(nomesFicticios))]
	s1 := b.aleatorio.Intn(len(sobrenomesFicticios))
	s2 := b.aleatorio.Intn(len(sobrenomesFicticios))
	for s2 == s1 {
		s2 = b.aleatorio.Intn(len(sobrenomesFicticios))
	}
	return Aluno{
		Matricula: matricula,
		Nome:      nome + " " + sobrenomesFicticios[s1] + " " + sobrenomesFicticios[s2],
		Curso:     cursosFicticios[b.aleatorio.Intn(len(cursosFicticios))],
	}
}

// Gerar insere alunos fictícios. No modo aleatório sorteia matrículas livres
// entre 100000 e 999999; no sequencial continua após a maior matrícula
// existente (ou de 100001 em diante, se o banco estiver vazio). Tudo é
// validado antes de qualquer inserção, então nunca há inserção parcial.
func (b *BancoDeDados) Gerar(quantidade int, modo string) (Resultado, error) {
	if quantidade < 1 || quantidade > GerarMax {
		return Resultado{}, erroValidacao("Quantidade inválida: deve estar entre 1 e %s.", milhar(GerarMax))
	}
	if modo != ModoAleatorio && modo != ModoSequencial {
		return Resultado{}, erroValidacao("Modo inválido: use %q ou %q.", ModoAleatorio, ModoSequencial)
	}
	atual := b.arvore.Quantidade()
	if atual+quantidade > TotalMax {
		return Resultado{}, erroValidacao("Limite de %s alunos excedido: o índice tem %s e a geração pediu %s.",
			milhar(TotalMax), milhar(atual), milhar(quantidade))
	}

	existentes := b.arvore.ListarEmOrdem()
	alunos := make([]Aluno, 0, quantidade)
	rotulo := "sequencial"

	if modo == ModoSequencial {
		inicio := geradorMatriculaMin + 1
		if n := len(existentes); n > 0 && existentes[n-1].Chave >= geradorMatriculaMin {
			inicio = existentes[n-1].Chave + 1
		}
		if inicio+quantidade-1 > MatriculaMax {
			return Resultado{}, erroValidacao("Não há matrículas sequenciais suficientes: o limite é %s.", milhar(MatriculaMax))
		}
		for i := 0; i < quantidade; i++ {
			alunos = append(alunos, b.alunoFicticio(inicio+i))
		}
	} else {
		rotulo = "aleatório"
		usadas := make(map[int]bool, len(existentes)+quantidade)
		ocupadas := 0
		for _, e := range existentes {
			usadas[e.Chave] = true
			if e.Chave >= geradorMatriculaMin && e.Chave <= geradorMatriculaMax {
				ocupadas++
			}
		}
		livres := geradorMatriculaMax - geradorMatriculaMin + 1 - ocupadas
		if quantidade > livres {
			return Resultado{}, erroValidacao("Não há matrículas livres suficientes: restam %s.", milhar(livres))
		}
		for len(alunos) < quantidade {
			m := geradorMatriculaMin + b.aleatorio.Intn(geradorMatriculaMax-geradorMatriculaMin+1)
			if usadas[m] {
				continue
			}
			usadas[m] = true
			alunos = append(alunos, b.alunoFicticio(m))
		}
	}

	splits, err := b.inserirTodos(alunos)
	if err != nil {
		return Resultado{}, err
	}
	gerados := "alunos gerados"
	if quantidade == 1 {
		gerados = "aluno gerado"
	}
	return Resultado{
		Mensagem: fmt.Sprintf("%s %s (%s): %s; altura atual %d.",
			milhar(quantidade), gerados, rotulo, contar(splits, "split", "splits"), b.arvore.Altura()),
		Eventos: []arvoreb.Evento{},
	}, nil
}
