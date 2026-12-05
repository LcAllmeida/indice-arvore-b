package academico

import (
	"fmt"
	"math/rand"
	"time"

	"indicearvoreb/internal/arvoreb"
)

// BancoDeDados guarda os alunos em uma árvore B indexada pela matrícula.
type BancoDeDados struct {
	arvore    *arvoreb.ArvoreB[Aluno]
	aleatorio *rand.Rand
}

// Resultado descreve o que a árvore fez em uma operação.
type Resultado struct {
	Mensagem string           `json:"mensagem"`
	Eventos  []arvoreb.Evento `json:"eventos"`
	Leituras int              `json:"leituras"`
}

// Estado é a situação atual do índice, usada pela interface.
type Estado struct {
	Grau       int            `json:"grau"`
	MaxChaves  int            `json:"maxChaves"`
	MinChaves  int            `json:"minChaves"`
	Altura     int            `json:"altura"`
	Paginas    int            `json:"paginas"`
	Quantidade int            `json:"quantidade"`
	Arvore     arvoreb.Pagina `json:"arvore"`
}

// Novo cria um banco vazio com o grau mínimo informado (2 a 10).
func Novo(grau int) (*BancoDeDados, error) {
	if grau < GrauMin || grau > GrauMax {
		return nil, erroValidacao("Grau inválido: deve estar entre %d e %d.", GrauMin, GrauMax)
	}
	a, err := arvoreb.Nova[Aluno](grau)
	if err != nil {
		return nil, err
	}
	return &BancoDeDados{
		arvore:    a,
		aleatorio: rand.New(rand.NewSource(time.Now().UnixNano())),
	}, nil
}

func (b *BancoDeDados) resultado(formato string, args ...any) Resultado {
	return Resultado{
		Mensagem: fmt.Sprintf(formato, args...),
		Eventos:  b.arvore.UltimosEventos(),
		Leituras: b.arvore.UltimasLeituras(),
	}
}

// resultadoNaoEncontrada descreve a falha de uma operação sobre uma matrícula
// inexistente; com a árvore vazia, a mensagem é a da própria árvore.
func (b *BancoDeDados) resultadoNaoEncontrada(m int) Resultado {
	if b.arvore.Vazia() {
		return b.resultado("A árvore está vazia.")
	}
	return b.resultado("Matrícula %d não encontrada.", m)
}

// Inserir cadastra um novo aluno.
func (b *BancoDeDados) Inserir(a Aluno) (Resultado, error) {
	a, err := validarAluno(a)
	if err != nil {
		return Resultado{}, err
	}
	if b.arvore.Quantidade() >= TotalMax {
		return Resultado{}, erroValidacao("Limite de %s alunos atingido: remova algum aluno antes de inserir outro.", milhar(TotalMax))
	}
	if err := b.arvore.Inserir(a.Matricula, a); err != nil {
		return b.resultado("A matrícula %d já existe.", a.Matricula),
			fmt.Errorf("matrícula %d: %w", a.Matricula, err)
	}
	return b.resultado("Aluno %d (%s) inserido.", a.Matricula, a.Nome), nil
}

// Buscar procura um aluno pela matrícula.
func (b *BancoDeDados) Buscar(m int) (Aluno, Resultado, error) {
	if err := validarMatricula(m); err != nil {
		return Aluno{}, Resultado{}, err
	}
	a, ok := b.arvore.Buscar(m)
	if !ok {
		return Aluno{}, b.resultadoNaoEncontrada(m),
			fmt.Errorf("matrícula %d: %w", m, arvoreb.ErrChaveInexistente)
	}
	return a, b.resultado("Aluno %d (%s) encontrado.", a.Matricula, a.Nome), nil
}

// Atualizar altera nome e curso de um aluno existente.
func (b *BancoDeDados) Atualizar(a Aluno) (Resultado, error) {
	a, err := validarAluno(a)
	if err != nil {
		return Resultado{}, err
	}
	if err := b.arvore.Atualizar(a.Matricula, a); err != nil {
		return b.resultadoNaoEncontrada(a.Matricula),
			fmt.Errorf("matrícula %d: %w", a.Matricula, err)
	}
	return b.resultado("Aluno %d (%s) atualizado.", a.Matricula, a.Nome), nil
}

// Remover exclui um aluno e o devolve.
func (b *BancoDeDados) Remover(m int) (Aluno, Resultado, error) {
	if err := validarMatricula(m); err != nil {
		return Aluno{}, Resultado{}, err
	}
	a, err := b.arvore.Remover(m)
	if err != nil {
		return Aluno{}, b.resultadoNaoEncontrada(m),
			fmt.Errorf("matrícula %d: %w", m, err)
	}
	return a, b.resultado("Aluno %d (%s) removido.", a.Matricula, a.Nome), nil
}

// Estado devolve uma fotografia do índice.
func (b *BancoDeDados) Estado() Estado {
	return Estado{
		Grau:       b.arvore.GrauMinimo(),
		MaxChaves:  b.arvore.MaxChaves(),
		MinChaves:  b.arvore.MinChaves(),
		Altura:     b.arvore.Altura(),
		Paginas:    b.arvore.Paginas(),
		Quantidade: b.arvore.Quantidade(),
		Arvore:     b.arvore.Fotografia(),
	}
}

// BuscarFaixa devolve, em ordem de matrícula, os alunos entre inicio e fim.
func (b *BancoDeDados) BuscarFaixa(inicio, fim int) ([]Aluno, Resultado, error) {
	if err := validarMatricula(inicio); err != nil {
		return nil, Resultado{}, err
	}
	if err := validarMatricula(fim); err != nil {
		return nil, Resultado{}, err
	}
	if inicio > fim {
		return nil, Resultado{}, erroValidacao("Faixa inválida: o início (%d) não pode ser maior que o fim (%d).", inicio, fim)
	}
	entradas, err := b.arvore.BuscarFaixa(inicio, fim)
	if err != nil {
		return nil, Resultado{}, err
	}
	alunos := make([]Aluno, len(entradas))
	for i, e := range entradas {
		alunos[i] = e.Valor
	}
	if b.arvore.Vazia() {
		return alunos, b.resultado("A árvore está vazia."), nil
	}
	return alunos, b.resultado("%s aluno(s) encontrado(s) entre as matrículas %d e %d.", milhar(len(alunos)), inicio, fim), nil
}

// Listar devolve uma página (TamanhoPagina alunos) em ordem de matrícula,
// o total de alunos e o total de páginas. A página é ajustada ao intervalo válido.
func (b *BancoDeDados) Listar(pagina int) (alunos []Aluno, total, totalPaginas int) {
	todos := b.arvore.ListarEmOrdem()
	total = len(todos)
	totalPaginas = (total + TamanhoPagina - 1) / TamanhoPagina
	if totalPaginas < 1 {
		totalPaginas = 1
	}
	if pagina < 1 {
		pagina = 1
	}
	if pagina > totalPaginas {
		pagina = totalPaginas
	}
	inicio := (pagina - 1) * TamanhoPagina
	fim := min(inicio+TamanhoPagina, total)
	alunos = make([]Aluno, 0, fim-inicio)
	for _, e := range todos[inicio:fim] {
		alunos = append(alunos, e.Valor)
	}
	return alunos, total, totalPaginas
}

// Verificar confere todas as propriedades da árvore B.
func (b *BancoDeDados) Verificar() (Resultado, error) {
	if err := b.arvore.Verificar(); err != nil {
		return Resultado{Mensagem: "A verificação encontrou uma violação: " + emContexto(err) + "."}, err
	}
	return Resultado{
		Mensagem: fmt.Sprintf("Todas as regras da Árvore B foram respeitadas (%s chaves, altura %d, %s páginas).",
			milhar(b.arvore.Quantidade()), b.arvore.Altura(), milhar(b.arvore.Paginas())),
	}, nil
}

// inserirTodos insere os alunos (já validados) na árvore atual do banco e
// devolve quantos splits ocorreram. Para no primeiro erro de inserção e o
// devolve com a matrícula como contexto.
func (b *BancoDeDados) inserirTodos(alunos []Aluno) (splits int, err error) {
	for _, a := range alunos {
		if err := b.arvore.Inserir(a.Matricula, a); err != nil {
			return splits, fmt.Errorf("matrícula %d: %w", a.Matricula, err)
		}
		for _, ev := range b.arvore.UltimosEventos() {
			if ev.Tipo == arvoreb.EventoSplit {
				splits++
			}
		}
	}
	return splits, nil
}

// AlterarGrau reconstrói o índice com outro grau mínimo, preservando os alunos.
// A árvore antiga só é substituída se a reconstrução der certo.
func (b *BancoDeDados) AlterarGrau(t int) (Resultado, error) {
	if t < GrauMin || t > GrauMax {
		return Resultado{}, erroValidacao("Grau inválido: deve estar entre %d e %d.", GrauMin, GrauMax)
	}
	nova, err := arvoreb.Nova[Aluno](t)
	if err != nil {
		return Resultado{}, err
	}
	antiga := b.arvore
	alturaAntes := antiga.Altura()
	entradas := antiga.ListarEmOrdem()
	alunos := make([]Aluno, len(entradas))
	for i, e := range entradas {
		alunos[i] = e.Valor
	}
	b.arvore = nova
	splits, err := b.inserirTodos(alunos)
	if err != nil {
		b.arvore = antiga
		return Resultado{}, fmt.Errorf("Falha ao reconstruir o índice com t=%d: %w.", t, err)
	}
	return Resultado{
		Mensagem: fmt.Sprintf("Índice reconstruído com t=%d: altura %d → %d, %s.",
			t, alturaAntes, nova.Altura(), contar(splits, "split", "splits")),
		Eventos: []arvoreb.Evento{},
	}, nil
}

// Limpar remove todos os alunos, mantendo o grau mínimo.
func (b *BancoDeDados) Limpar() Resultado {
	nova, err := arvoreb.Nova[Aluno](b.arvore.GrauMinimo())
	if err != nil {
		return Resultado{Mensagem: "Não foi possível limpar o índice."}
	}
	b.arvore = nova
	return Resultado{Mensagem: "Índice limpo: todos os alunos foram removidos.", Eventos: []arvoreb.Evento{}}
}
