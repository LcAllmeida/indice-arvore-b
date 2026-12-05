// Pacote arvoreb implementa manualmente uma Árvore B (B-Tree) de grau mínimo t,
// no modelo de páginas usado por índices de bancos de dados e sistemas de arquivos.
//
// Cada nó representa uma "página" com várias chaves ordenadas e vários filhos.
// Regras (invariantes) mantidas após toda operação:
//   - todo nó tem no máximo 2t-1 chaves;
//   - todo nó, exceto a raiz, tem no mínimo t-1 chaves;
//   - um nó interno com k chaves tem exatamente k+1 filhos;
//   - as chaves de cada nó estão em ordem estritamente crescente;
//   - todas as folhas estão no mesmo nível.
//
// Nenhuma biblioteca de árvore ou coleção pronta é utilizada: a manipulação
// das chaves, valores e filhos é feita à mão sobre fatias (arrays) simples.
package arvoreb

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// Erros retornados pelas operações da árvore.
var (
	ErrChaveDuplicada   = errors.New("chave duplicada: já existe um registro com essa chave")
	ErrChaveInexistente = errors.New("chave não encontrada no índice")
	ErrGrauInvalido     = errors.New("grau mínimo inválido: t deve ser maior ou igual a 2")
	ErrFaixaInvalida    = errors.New("faixa inválida: o início deve ser menor ou igual ao fim")
)

// TipoEvento identifica o que aconteceu em um passo de uma operação.
type TipoEvento string

// Tipos de evento registrados durante as operações (usados pela interface
// para destacar as páginas envolvidas e montar o log passo a passo).
const (
	EventoLeitura       TipoEvento = "leitura"        // página lida (acesso a disco simulado)
	EventoEncontrada    TipoEvento = "encontrada"     // chave encontrada
	EventoNaoEncontrada TipoEvento = "nao-encontrada" // chave inexistente
	EventoInsercao      TipoEvento = "insercao"       // chave inserida em uma folha
	EventoSplit         TipoEvento = "split"          // divisão de página cheia
	EventoNovaRaiz      TipoEvento = "nova-raiz"      // a árvore cresceu em altura
	EventoRemocao       TipoEvento = "remocao"        // chave removida de uma folha
	EventoPredecessor   TipoEvento = "predecessor"    // chave interna trocada pelo predecessor
	EventoSucessor      TipoEvento = "sucessor"       // chave interna trocada pelo sucessor
	EventoEmprestimo    TipoEvento = "emprestimo"     // empréstimo (redistribuição) com um irmão
	EventoFusao         TipoEvento = "fusao"          // fusão (merge) de duas páginas
	EventoReducao       TipoEvento = "reducao"        // a árvore diminuiu em altura
	EventoAtualizacao   TipoEvento = "atualizacao"    // valor de uma chave alterado
)

// Evento descreve um passo de uma operação sobre a árvore.
type Evento struct {
	Tipo     TipoEvento `json:"tipo"`
	Mensagem string     `json:"mensagem"`
	Paginas  []int      `json:"paginas"` // páginas (nós) envolvidas (nunca null)
	Chaves   []int      `json:"chaves"`  // chaves envolvidas (nunca null)
}

// Entrada é um par chave/valor armazenado no índice.
type Entrada[V any] struct {
	Chave int
	Valor V
}

// no é uma página da Árvore B.
type no[V any] struct {
	id      int      // número da página (apenas para visualização)
	chaves  []int    // chaves ordenadas
	valores []V      // valores, na mesma posição de suas chaves
	filhos  []*no[V] // filhos (vazio se for folha)
	folha   bool
}

// ArvoreB é uma Árvore B de grau mínimo t que associa chaves inteiras a valores do tipo V.
type ArvoreB[V any] struct {
	t          int
	raiz       *no[V]
	quantidade int
	proximoID  int

	eventos  []Evento     // passos da última operação
	leituras int          // páginas distintas lidas na última operação
	lidas    map[int]bool // páginas já lidas na operação em andamento
}

// Nova cria uma Árvore B vazia com grau mínimo t (t >= 2).
func Nova[V any](t int) (*ArvoreB[V], error) {
	if t < 2 {
		return nil, ErrGrauInvalido
	}
	a := &ArvoreB[V]{t: t}
	a.raiz = a.novoNo(true)
	return a, nil
}

// ---------------------------------------------------------------------------
// Informações gerais
// ---------------------------------------------------------------------------

// GrauMinimo retorna t.
func (a *ArvoreB[V]) GrauMinimo() int { return a.t }

// MaxChaves retorna o máximo de chaves por página (2t-1).
func (a *ArvoreB[V]) MaxChaves() int { return 2*a.t - 1 }

// MinChaves retorna o mínimo de chaves por página que não seja a raiz (t-1).
func (a *ArvoreB[V]) MinChaves() int { return a.t - 1 }

// Quantidade retorna o número de chaves armazenadas.
func (a *ArvoreB[V]) Quantidade() int { return a.quantidade }

// Vazia informa se a árvore não tem chaves.
func (a *ArvoreB[V]) Vazia() bool { return a.quantidade == 0 }

// Altura retorna o número de níveis da árvore (uma árvore só com a raiz tem altura 1;
// uma árvore vazia tem altura 0). Na notação do CLRS, em que h é o número de
// arestas da raiz até uma folha, este valor é h+1.
func (a *ArvoreB[V]) Altura() int {
	if a.Vazia() {
		return 0
	}
	altura := 1
	for n := a.raiz; !n.folha; n = n.filhos[0] {
		altura++
	}
	return altura
}

// Paginas retorna o número total de páginas (nós) da árvore.
func (a *ArvoreB[V]) Paginas() int {
	if a.Vazia() {
		return 0
	}
	return contarNos(a.raiz)
}

func contarNos[V any](n *no[V]) int {
	total := 1
	for _, f := range n.filhos {
		total += contarNos(f)
	}
	return total
}

// UltimosEventos retorna os passos registrados na última operação.
func (a *ArvoreB[V]) UltimosEventos() []Evento {
	copia := make([]Evento, len(a.eventos))
	copy(copia, a.eventos)
	return copia
}

// UltimasLeituras retorna quantas páginas distintas foram lidas na última
// operação (simula o número de acessos a disco de um índice real). Contam as
// páginas do caminho de descida e também as páginas irmãs lidas em empréstimos
// e fusões; cada página conta uma única vez por operação.
func (a *ArvoreB[V]) UltimasLeituras() int { return a.leituras }

// ---------------------------------------------------------------------------
// Busca
// ---------------------------------------------------------------------------

// Buscar procura a chave descendo da raiz até a folha (busca multi-caminho).
// Custo: O(t · log_t n) comparações e O(log_t n) páginas lidas.
func (a *ArvoreB[V]) Buscar(chave int) (V, bool) {
	a.iniciarOperacao()
	var zero V
	if a.Vazia() {
		a.registrarVazia(chave)
		return zero, false
	}
	n, i := a.descer(chave)
	if i >= 0 {
		a.registrar(EventoEncontrada, []int{n.id}, []int{chave},
			"Chave %d encontrada na página %d (posição %d).", chave, n.id, i)
		return n.valores[i], true
	}
	a.registrar(EventoNaoEncontrada, []int{n.id}, []int{chave},
		"Chave %d não existe no índice (busca terminou na folha %d).", chave, n.id)
	return zero, false
}

// descer percorre o caminho da raiz até a chave (ou até a folha onde ela
// estaria), contando as leituras e registrando um evento por página
// intermediária. Devolve a última página lida e a posição da chave nela,
// ou -1 se a chave não existe. Não registra o evento final.
func (a *ArvoreB[V]) descer(chave int) (*no[V], int) {
	n := a.raiz
	for {
		a.ler(n)
		i := posicao(n.chaves, chave)
		if i < len(n.chaves) && n.chaves[i] == chave {
			return n, i
		}
		if n.folha {
			return n, -1
		}
		a.registrar(EventoLeitura, []int{n.id}, nil,
			"Chave %d não está na página %d: descendo para o filho %d.", chave, n.id, i)
		n = n.filhos[i]
	}
}

// registrarVazia registra o único evento de uma operação em árvore vazia
// (nenhuma página existe, portanto nenhuma é lida).
func (a *ArvoreB[V]) registrarVazia(chaves ...int) {
	a.registrar(EventoNaoEncontrada, nil, chaves, "A árvore está vazia.")
}

// Contem informa se a chave existe, sem registrar eventos.
func (a *ArvoreB[V]) Contem(chave int) bool {
	n, _ := a.localizar(chave)
	return n != nil
}

// localizar encontra a página e a posição de uma chave, sem registrar eventos.
func (a *ArvoreB[V]) localizar(chave int) (*no[V], int) {
	n := a.raiz
	for {
		i := posicao(n.chaves, chave)
		if i < len(n.chaves) && n.chaves[i] == chave {
			return n, i
		}
		if n.folha {
			return nil, -1
		}
		n = n.filhos[i]
	}
}

// posicao retorna o primeiro índice i tal que chaves[i] >= chave.
func posicao(chaves []int, chave int) int {
	i := 0
	for i < len(chaves) && chaves[i] < chave {
		i++
	}
	return i
}

// BuscarFaixa retorna, em ordem, todas as entradas com chave em [inicio, fim].
// Só desce nos filhos que podem conter chaves da faixa.
func (a *ArvoreB[V]) BuscarFaixa(inicio, fim int) ([]Entrada[V], error) {
	a.iniciarOperacao()
	if inicio > fim {
		return nil, ErrFaixaInvalida
	}
	var resultado []Entrada[V]
	if a.Vazia() {
		a.registrarVazia(inicio, fim)
		return resultado, nil
	}
	a.faixa(a.raiz, inicio, fim, &resultado)
	a.registrar(EventoEncontrada, nil, nil,
		"Busca por faixa [%d, %d]: %d registro(s) em %d página(s) lida(s).",
		inicio, fim, len(resultado), a.leituras)
	return resultado, nil
}

func (a *ArvoreB[V]) faixa(n *no[V], inicio, fim int, resultado *[]Entrada[V]) {
	a.ler(n)
	a.registrar(EventoLeitura, []int{n.id}, nil, "Página %d lida na busca por faixa.", n.id)
	for i := 0; i <= len(n.chaves); i++ {
		// Filho i contém chaves entre chaves[i-1] e chaves[i].
		if !n.folha {
			podeTerMaiores := i == 0 || n.chaves[i-1] < fim
			podeTerMenores := i == len(n.chaves) || n.chaves[i] > inicio
			if podeTerMaiores && podeTerMenores {
				a.faixa(n.filhos[i], inicio, fim, resultado)
			}
		}
		if i < len(n.chaves) {
			c := n.chaves[i]
			if c > fim {
				return
			}
			if c >= inicio {
				*resultado = append(*resultado, Entrada[V]{Chave: c, Valor: n.valores[i]})
			}
		}
	}
}

// ListarEmOrdem retorna todas as entradas em ordem crescente de chave (percurso em-ordem).
func (a *ArvoreB[V]) ListarEmOrdem() []Entrada[V] {
	resultado := make([]Entrada[V], 0, a.quantidade)
	if !a.Vazia() {
		emOrdem(a.raiz, &resultado)
	}
	return resultado
}

func emOrdem[V any](n *no[V], resultado *[]Entrada[V]) {
	for i := 0; i < len(n.chaves); i++ {
		if !n.folha {
			emOrdem(n.filhos[i], resultado)
		}
		*resultado = append(*resultado, Entrada[V]{Chave: n.chaves[i], Valor: n.valores[i]})
	}
	if !n.folha {
		emOrdem(n.filhos[len(n.chaves)], resultado)
	}
}

// Atualizar troca o valor associado a uma chave existente (a estrutura não muda).
func (a *ArvoreB[V]) Atualizar(chave int, valor V) error {
	a.iniciarOperacao()
	if a.Vazia() {
		a.registrarVazia(chave)
		return ErrChaveInexistente
	}
	n, i := a.descer(chave)
	if i < 0 {
		a.registrar(EventoNaoEncontrada, []int{n.id}, []int{chave},
			"Chave %d não existe no índice (busca terminou na folha %d).", chave, n.id)
		return ErrChaveInexistente
	}
	n.valores[i] = valor
	a.registrar(EventoAtualizacao, []int{n.id}, []int{chave},
		"Valor da chave %d atualizado na página %d (estrutura inalterada).", chave, n.id)
	return nil
}

// ---------------------------------------------------------------------------
// Inserção
// ---------------------------------------------------------------------------

// Inserir adiciona uma chave e seu valor. Páginas cheias encontradas no caminho
// são divididas (split) antes da descida, então a inserção acontece em uma única passada.
func (a *ArvoreB[V]) Inserir(chave int, valor V) error {
	a.iniciarOperacao()
	if a.Contem(chave) {
		a.registrar(EventoNaoEncontrada, nil, []int{chave},
			"Inserção recusada: a chave %d já existe no índice.", chave)
		return ErrChaveDuplicada
	}

	r := a.raiz
	if len(r.chaves) == a.MaxChaves() {
		// Raiz cheia: cria uma nova raiz e divide a antiga. Única forma de a árvore crescer.
		s := a.novoNo(false)
		s.filhos = append(s.filhos, r)
		a.raiz = s
		a.registrar(EventoNovaRaiz, []int{s.id, r.id}, nil,
			"Raiz %d está cheia (%d chaves): nova raiz %d criada, altura aumenta.", r.id, len(r.chaves), s.id)
		a.dividirFilho(s, 0)
	}
	a.inserirNaoCheio(a.raiz, chave, valor)
	a.quantidade++
	return nil
}

// dividirFilho divide o filho cheio x.filhos[i] em duas páginas com t-1 chaves cada;
// a chave do meio sobe para x.
func (a *ArvoreB[V]) dividirFilho(x *no[V], i int) {
	t := a.t
	y := x.filhos[i]
	z := a.novoNo(y.folha)

	chaveMeio := y.chaves[t-1]
	valorMeio := y.valores[t-1]

	// z recebe a metade direita (cópia própria, sem compartilhar memória com y).
	z.chaves = append([]int(nil), y.chaves[t:]...)
	z.valores = append([]V(nil), y.valores[t:]...)
	if !y.folha {
		z.filhos = append([]*no[V](nil), y.filhos[t:]...)
		y.filhos = limpar(y.filhos, t)
	}
	// y fica com a metade esquerda.
	y.chaves = limpar(y.chaves, t-1)
	y.valores = limpar(y.valores, t-1)

	// A chave do meio sobe para x, e z vira o filho à direita dela.
	x.chaves = inserirEm(x.chaves, i, chaveMeio)
	x.valores = inserirEm(x.valores, i, valorMeio)
	x.filhos = inserirEm(x.filhos, i+1, z)

	a.registrar(EventoSplit, []int{y.id, z.id, x.id}, []int{chaveMeio},
		"Split da página %d: chave %d sobe para a página %d; página %d [%s] e nova página %d [%s].",
		y.id, chaveMeio, x.id, y.id, formatarChaves(y.chaves), z.id, formatarChaves(z.chaves))
}

// inserirNaoCheio insere a chave na subárvore de x, sabendo que x não está cheio.
func (a *ArvoreB[V]) inserirNaoCheio(x *no[V], chave int, valor V) {
	for {
		a.ler(x)
		i := posicao(x.chaves, chave)
		if x.folha {
			x.chaves = inserirEm(x.chaves, i, chave)
			x.valores = inserirEm(x.valores, i, valor)
			a.registrar(EventoInsercao, []int{x.id}, []int{chave},
				"Chave %d inserida na folha %d: [%s].", chave, x.id, formatarChaves(x.chaves))
			return
		}
		a.registrar(EventoLeitura, []int{x.id}, nil,
			"Página %d lida: descendo para o filho %d.", x.id, i)
		if len(x.filhos[i].chaves) == a.MaxChaves() {
			a.dividirFilho(x, i)
			if chave > x.chaves[i] {
				i++
			}
		}
		x = x.filhos[i]
	}
}

// ---------------------------------------------------------------------------
// Remoção
// ---------------------------------------------------------------------------

// Remover apaga a chave e devolve o valor que estava associado a ela.
// Antes de descer para um filho com apenas t-1 chaves, a remoção garante que
// ele tenha pelo menos t chaves, por empréstimo (borrow) de um irmão ou por
// fusão (merge) com ele. Assim a remoção também acontece em uma única passada.
func (a *ArvoreB[V]) Remover(chave int) (V, error) {
	a.iniciarOperacao()
	var zero V
	if a.Vazia() {
		a.registrarVazia(chave)
		return zero, ErrChaveInexistente
	}
	// O pré-teste de existência não conta leituras: se a chave existe, as
	// leituras são contadas pela própria remoção; se não existe, pela descida.
	if !a.Contem(chave) {
		n, _ := a.descer(chave)
		a.registrar(EventoNaoEncontrada, []int{n.id}, []int{chave},
			"Remoção recusada: a chave %d não existe no índice (busca terminou na folha %d).", chave, n.id)
		return zero, ErrChaveInexistente
	}

	valor := a.remover(a.raiz, chave)
	a.quantidade--

	if len(a.raiz.chaves) == 0 && !a.raiz.folha {
		antiga := a.raiz
		a.raiz = a.raiz.filhos[0]
		a.registrar(EventoReducao, []int{antiga.id, a.raiz.id}, nil,
			"A raiz %d ficou vazia: a página %d passa a ser a raiz e a altura diminui.", antiga.id, a.raiz.id)
	}
	return valor, nil
}

func (a *ArvoreB[V]) remover(x *no[V], chave int) V {
	a.ler(x)
	i := posicao(x.chaves, chave)

	if i < len(x.chaves) && x.chaves[i] == chave {
		if x.folha {
			// Caso 1: a chave está em uma folha, basta retirá-la.
			x.chaves, _ = removerEm(x.chaves, i)
			var valor V
			x.valores, valor = removerEm(x.valores, i)
			a.registrar(EventoRemocao, []int{x.id}, []int{chave},
				"Chave %d removida da folha %d: [%s].", chave, x.id, formatarChaves(x.chaves))
			return valor
		}

		// Caso 2: a chave está em um nó interno.
		valor := x.valores[i]
		esquerdo, direito := x.filhos[i], x.filhos[i+1]
		switch {
		case len(esquerdo.chaves) >= a.t:
			// 2a: o filho esquerdo pode ceder, troca a chave pelo predecessor.
			pc, pv := a.maiorEntrada(esquerdo)
			a.registrar(EventoPredecessor, []int{x.id, esquerdo.id}, []int{chave, pc},
				"Chave %d está na página interna %d: substituída pelo predecessor %d.", chave, x.id, pc)
			x.chaves[i], x.valores[i] = pc, pv
			a.remover(esquerdo, pc)
		case len(direito.chaves) >= a.t:
			// 2b: o filho direito pode ceder, troca a chave pelo sucessor.
			sc, sv := a.menorEntrada(direito)
			a.registrar(EventoSucessor, []int{x.id, direito.id}, []int{chave, sc},
				"Chave %d está na página interna %d: substituída pelo sucessor %d.", chave, x.id, sc)
			x.chaves[i], x.valores[i] = sc, sv
			a.remover(direito, sc)
		default:
			// 2c: os dois filhos têm t-1 chaves, funde tudo e continua no nó fundido.
			a.fundir(x, i)
			a.remover(esquerdo, chave)
		}
		return valor
	}

	// Caso 3: a chave não está em x, desce para o filho que pode contê-la.
	if x.folha { // não deve acontecer, pois a existência foi verificada antes
		var zero V
		return zero
	}
	a.registrar(EventoLeitura, []int{x.id}, nil, "Página %d lida: descendo para o filho %d.", x.id, i)
	if len(x.filhos[i].chaves) < a.t {
		switch {
		case i > 0 && len(x.filhos[i-1].chaves) >= a.t:
			a.emprestarDaEsquerda(x, i)
		case i < len(x.chaves) && len(x.filhos[i+1].chaves) >= a.t:
			a.emprestarDaDireita(x, i)
		case i < len(x.chaves):
			a.fundir(x, i)
		default:
			a.fundir(x, i-1)
			i--
		}
	}
	return a.remover(x.filhos[i], chave)
}

// emprestarDaEsquerda: a chave separadora de x desce para o filho i e
// a maior chave do irmão esquerdo sobe para x (empréstimo/redistribuição pela esquerda).
func (a *ArvoreB[V]) emprestarDaEsquerda(x *no[V], i int) {
	filho, irmao := x.filhos[i], x.filhos[i-1]
	a.ler(filho)
	a.ler(irmao)
	ultimo := len(irmao.chaves) - 1

	filho.chaves = inserirEm(filho.chaves, 0, x.chaves[i-1])
	filho.valores = inserirEm(filho.valores, 0, x.valores[i-1])
	if !filho.folha {
		var neto *no[V]
		irmao.filhos, neto = removerEm(irmao.filhos, len(irmao.filhos)-1)
		filho.filhos = inserirEm(filho.filhos, 0, neto)
	}

	desce := x.chaves[i-1]
	x.chaves[i-1] = irmao.chaves[ultimo]
	x.valores[i-1] = irmao.valores[ultimo]
	irmao.chaves, _ = removerEm(irmao.chaves, ultimo)
	irmao.valores, _ = removerEm(irmao.valores, ultimo)

	a.registrar(EventoEmprestimo, []int{irmao.id, x.id, filho.id}, []int{desce, x.chaves[i-1]},
		"Empréstimo da esquerda: página %d tinha só %d chave(s); %d desce da página %d e %d sobe do irmão %d.",
		filho.id, a.t-1, desce, x.id, x.chaves[i-1], irmao.id)
}

// emprestarDaDireita: a chave separadora de x desce para o filho i e
// a menor chave do irmão direito sobe para x (empréstimo/redistribuição pela direita).
func (a *ArvoreB[V]) emprestarDaDireita(x *no[V], i int) {
	filho, irmao := x.filhos[i], x.filhos[i+1]
	a.ler(filho)
	a.ler(irmao)

	filho.chaves = append(filho.chaves, x.chaves[i])
	filho.valores = append(filho.valores, x.valores[i])
	if !filho.folha {
		var neto *no[V]
		irmao.filhos, neto = removerEm(irmao.filhos, 0)
		filho.filhos = append(filho.filhos, neto)
	}

	desce := x.chaves[i]
	x.chaves[i] = irmao.chaves[0]
	x.valores[i] = irmao.valores[0]
	irmao.chaves, _ = removerEm(irmao.chaves, 0)
	irmao.valores, _ = removerEm(irmao.valores, 0)

	a.registrar(EventoEmprestimo, []int{irmao.id, x.id, filho.id}, []int{desce, x.chaves[i]},
		"Empréstimo da direita: página %d tinha só %d chave(s); %d desce da página %d e %d sobe do irmão %d.",
		filho.id, a.t-1, desce, x.id, x.chaves[i], irmao.id)
}

// fundir junta x.filhos[i], a chave x.chaves[i] e x.filhos[i+1] em uma única
// página com 2t-1 chaves. A página da direita deixa de existir.
func (a *ArvoreB[V]) fundir(x *no[V], i int) {
	esquerdo, direito := x.filhos[i], x.filhos[i+1]
	a.ler(esquerdo)
	a.ler(direito)
	separadora := x.chaves[i]

	esquerdo.chaves = append(esquerdo.chaves, separadora)
	esquerdo.valores = append(esquerdo.valores, x.valores[i])
	esquerdo.chaves = append(esquerdo.chaves, direito.chaves...)
	esquerdo.valores = append(esquerdo.valores, direito.valores...)
	if !esquerdo.folha {
		esquerdo.filhos = append(esquerdo.filhos, direito.filhos...)
	}

	x.chaves, _ = removerEm(x.chaves, i)
	x.valores, _ = removerEm(x.valores, i)
	x.filhos, _ = removerEm(x.filhos, i+1)

	a.registrar(EventoFusao, []int{esquerdo.id, direito.id, x.id}, []int{separadora},
		"Fusão: páginas %d e %d unidas com a chave %d (descida da página %d), resultando em [%s]; página %d liberada.",
		esquerdo.id, direito.id, separadora, x.id, formatarChaves(esquerdo.chaves), direito.id)
}

func (a *ArvoreB[V]) maiorEntrada(n *no[V]) (int, V) {
	for !n.folha {
		n = n.filhos[len(n.filhos)-1]
	}
	u := len(n.chaves) - 1
	return n.chaves[u], n.valores[u]
}

func (a *ArvoreB[V]) menorEntrada(n *no[V]) (int, V) {
	for !n.folha {
		n = n.filhos[0]
	}
	return n.chaves[0], n.valores[0]
}

// ---------------------------------------------------------------------------
// Verificação das invariantes
// ---------------------------------------------------------------------------

// Verificar confere todas as propriedades da Árvore B e retorna um erro
// descrevendo a primeira violação encontrada (ou nil se a árvore está correta).
func (a *ArvoreB[V]) Verificar() error {
	if a.raiz == nil {
		return errors.New("raiz nula")
	}
	nivelFolha := -1
	total := 0
	if err := a.verificarNo(a.raiz, nil, nil, 0, &nivelFolha, &total, true); err != nil {
		return err
	}
	if total != a.quantidade {
		return fmt.Errorf("contador de chaves (%d) diferente das chaves encontradas (%d)", a.quantidade, total)
	}
	return nil
}

func (a *ArvoreB[V]) verificarNo(n *no[V], min, max *int, nivel int, nivelFolha, total *int, raiz bool) error {
	k := len(n.chaves)
	if k > a.MaxChaves() {
		return fmt.Errorf("página %d tem %d chaves (máximo %d)", n.id, k, a.MaxChaves())
	}
	if !raiz && k < a.MinChaves() {
		return fmt.Errorf("página %d tem %d chaves (mínimo %d)", n.id, k, a.MinChaves())
	}
	if len(n.valores) != k {
		return fmt.Errorf("página %d tem %d chaves e %d valores", n.id, k, len(n.valores))
	}
	for i := 0; i < k; i++ {
		if i > 0 && n.chaves[i-1] >= n.chaves[i] {
			return fmt.Errorf("página %d com chaves fora de ordem: %d antes de %d", n.id, n.chaves[i-1], n.chaves[i])
		}
		if min != nil && n.chaves[i] <= *min {
			return fmt.Errorf("chave %d da página %d deveria ser maior que %d", n.chaves[i], n.id, *min)
		}
		if max != nil && n.chaves[i] >= *max {
			return fmt.Errorf("chave %d da página %d deveria ser menor que %d", n.chaves[i], n.id, *max)
		}
	}
	*total += k

	if n.folha {
		if len(n.filhos) != 0 {
			return fmt.Errorf("folha %d tem filhos", n.id)
		}
		if *nivelFolha == -1 {
			*nivelFolha = nivel
		} else if *nivelFolha != nivel {
			return fmt.Errorf("folha %d está no nível %d, mas outras folhas estão no nível %d", n.id, nivel, *nivelFolha)
		}
		return nil
	}

	if len(n.filhos) != k+1 {
		return fmt.Errorf("página interna %d tem %d chaves e %d filhos (deveria ter %d)", n.id, k, len(n.filhos), k+1)
	}
	if raiz && k == 0 {
		return fmt.Errorf("raiz interna %d sem chaves", n.id)
	}
	for i, f := range n.filhos {
		var fMin, fMax *int
		if i > 0 {
			fMin = &n.chaves[i-1]
		} else {
			fMin = min
		}
		if i < k {
			fMax = &n.chaves[i]
		} else {
			fMax = max
		}
		if err := a.verificarNo(f, fMin, fMax, nivel+1, nivelFolha, total, false); err != nil {
			return err
		}
	}
	return nil
}

// ---------------------------------------------------------------------------
// Fotografia da estrutura (para a interface)
// ---------------------------------------------------------------------------

// Pagina é uma cópia somente-leitura de um nó, usada para desenhar a árvore.
type Pagina struct {
	ID     int      `json:"id"`
	Chaves []int    `json:"chaves"`
	Folha  bool     `json:"folha"`
	Filhos []Pagina `json:"filhos,omitempty"`
}

// Fotografia retorna a estrutura atual da árvore, página por página.
func (a *ArvoreB[V]) Fotografia() Pagina {
	return fotografar(a.raiz)
}

func fotografar[V any](n *no[V]) Pagina {
	p := Pagina{ID: n.id, Chaves: append([]int{}, n.chaves...), Folha: n.folha}
	for _, f := range n.filhos {
		p.Filhos = append(p.Filhos, fotografar(f))
	}
	return p
}

// ---------------------------------------------------------------------------
// Auxiliares
// ---------------------------------------------------------------------------

func (a *ArvoreB[V]) novoNo(folha bool) *no[V] {
	a.proximoID++
	return &no[V]{id: a.proximoID, folha: folha}
}

func (a *ArvoreB[V]) iniciarOperacao() {
	a.eventos = nil
	a.leituras = 0
	a.lidas = make(map[int]bool)
}

// ler contabiliza a leitura de uma página (acesso a disco simulado).
// Cada página distinta conta uma única vez por operação.
func (a *ArvoreB[V]) ler(n *no[V]) {
	if !a.lidas[n.id] {
		a.lidas[n.id] = true
		a.leituras++
	}
}

func (a *ArvoreB[V]) registrar(tipo TipoEvento, paginas, chaves []int, formato string, args ...any) {
	if paginas == nil {
		paginas = []int{}
	}
	if chaves == nil {
		chaves = []int{}
	}
	a.eventos = append(a.eventos, Evento{
		Tipo:     tipo,
		Mensagem: fmt.Sprintf(formato, args...),
		Paginas:  paginas,
		Chaves:   chaves,
	})
}

// inserirEm insere v na posição i, deslocando os elementos seguintes para a direita.
func inserirEm[T any](s []T, i int, v T) []T {
	var zero T
	s = append(s, zero)
	copy(s[i+1:], s[i:])
	s[i] = v
	return s
}

// removerEm retira o elemento da posição i, deslocando os seguintes para a esquerda.
func removerEm[T any](s []T, i int) ([]T, T) {
	v := s[i]
	copy(s[i:], s[i+1:])
	var zero T
	s[len(s)-1] = zero
	return s[:len(s)-1], v
}

// limpar corta a fatia no tamanho n e zera o restante (evita referências antigas).
func limpar[T any](s []T, n int) []T {
	var zero T
	for i := n; i < len(s); i++ {
		s[i] = zero
	}
	return s[:n]
}

func formatarChaves(chaves []int) string {
	partes := make([]string, len(chaves))
	for i, c := range chaves {
		partes[i] = strconv.Itoa(c)
	}
	return strings.Join(partes, " | ")
}
