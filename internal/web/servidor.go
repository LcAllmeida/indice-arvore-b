// Package web expõe o índice acadêmico por uma API HTTP JSON e serve a
// interface estática.
package web

import (
	"embed"
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"log"
	"net"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"sync"
	"unicode"

	"indicearvoreb/internal/academico"
	"indicearvoreb/internal/arvoreb"
)

//go:embed estatico
var arquivosEstaticos embed.FS

// Limites de tamanho dos corpos das requisições.
const (
	limiteCorpo       = 64 << 10
	limiteImportacao  = 5 << 20
	mensagemMatricula = "Matrícula inválida: informe apenas números."
	mensagemPanico    = "Erro interno inesperado; a operação foi cancelada."
)

// Resposta é o formato de toda resposta JSON da API.
type Resposta struct {
	Ok           bool              `json:"ok"`
	Mensagem     string            `json:"mensagem"`
	Eventos      []arvoreb.Evento  `json:"eventos,omitempty"`
	Leituras     int               `json:"leituras"`
	Aluno        *academico.Aluno  `json:"aluno,omitempty"`
	Alunos       []academico.Aluno `json:"alunos,omitempty"`
	Total        int               `json:"total,omitempty"`
	Pagina       int               `json:"pagina,omitempty"`
	TotalPaginas int               `json:"totalPaginas,omitempty"`
	Estado       *academico.Estado `json:"estado,omitempty"`
}

// servidor guarda o banco e o mutex que serializa todo acesso a ele.
type servidor struct {
	mu sync.Mutex
	db *academico.BancoDeDados
}

// NovoServidor monta o roteador com a API e os arquivos estáticos.
func NovoServidor(db *academico.BancoDeDados) http.Handler {
	s := &servidor{db: db}
	mux := http.NewServeMux()

	mux.HandleFunc("GET /api/estado", s.estado)
	mux.HandleFunc("GET /api/alunos", s.listar)
	mux.HandleFunc("POST /api/alunos", s.inserir)
	mux.HandleFunc("GET /api/alunos/{matricula}", s.buscar)
	mux.HandleFunc("PUT /api/alunos/{matricula}", s.editar)
	mux.HandleFunc("DELETE /api/alunos/{matricula}", s.remover)
	mux.HandleFunc("GET /api/faixa", s.faixa)
	mux.HandleFunc("POST /api/grau", s.alterarGrau)
	mux.HandleFunc("POST /api/gerar", s.gerar)
	mux.HandleFunc("POST /api/verificar", s.verificar)
	mux.HandleFunc("POST /api/limpar", s.limpar)
	mux.HandleFunc("GET /api/exportar", s.exportar)
	mux.HandleFunc("POST /api/importar", s.importar)
	// Qualquer outra requisição sob /api/ cai aqui: 404 ou 405, sempre em JSON.
	mux.HandleFunc("/api/", rotaInvalida)
	mux.HandleFunc("/api", rotaInvalida)

	estatico, err := fs.Sub(arquivosEstaticos, "estatico")
	if err != nil {
		panic(err)
	}
	arquivos := http.FileServerFS(estatico)
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			w.Header().Set("Allow", "GET, HEAD")
			erroRequisicao(w, http.StatusMethodNotAllowed, "Método não permitido para esta rota.")
			return
		}
		if !arquivoExiste(estatico, r.URL.Path) {
			paginaNaoEncontrada(w)
			return
		}
		arquivos.ServeHTTP(w, r)
	})

	return recuperar(mesmaOrigem(mux))
}

// arquivoExiste informa se o caminho pedido é a raiz ou um arquivo embutido.
func arquivoExiste(sistema fs.FS, caminho string) bool {
	nome := strings.TrimPrefix(caminho, "/")
	if nome == "" {
		return true
	}
	if !fs.ValidPath(nome) {
		return false
	}
	info, err := fs.Stat(sistema, nome)
	return err == nil && !info.IsDir()
}

// paginaNaoEncontrada responde 404 com uma página curta em português.
func paginaNaoEncontrada(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusNotFound)
	_, _ = io.WriteString(w, `<!DOCTYPE html>
<html lang="pt-BR"><head><meta charset="utf-8"><title>Página não encontrada</title></head>
<body><p>Página não encontrada.</p><p><a href="/">Voltar ao início</a></p></body></html>
`)
}

// metodosDaRota lista os métodos aceitos pelas rotas da API (nomes em ordem
// alfabética). Deve espelhar os mux.HandleFunc de NovoServidor: ao criar,
// remover ou mudar o método de uma rota, atualize os dois lugares.
func metodosDaRota(caminho string) []string {
	var metodos []string
	switch caminho {
	case "/api/estado", "/api/faixa", "/api/exportar":
		metodos = []string{"GET"}
	case "/api/alunos":
		metodos = []string{"GET", "POST"}
	case "/api/grau", "/api/gerar", "/api/verificar", "/api/limpar", "/api/importar":
		metodos = []string{"POST"}
	default:
		resto, ok := strings.CutPrefix(caminho, "/api/alunos/")
		if ok && resto != "" && !strings.Contains(resto, "/") {
			metodos = []string{"DELETE", "GET", "PUT"}
		}
	}
	sort.Strings(metodos)
	return metodos
}

// rotaInvalida responde 405 (com Allow) para método errado em rota existente
// e 404 para rota desconhecida, ambos em JSON.
func rotaInvalida(w http.ResponseWriter, r *http.Request) {
	if metodos := metodosDaRota(r.URL.Path); len(metodos) > 0 {
		w.Header().Set("Allow", strings.Join(metodos, ", "))
		erroRequisicao(w, http.StatusMethodNotAllowed, "Método não permitido para esta rota.")
		return
	}
	erroRequisicao(w, http.StatusNotFound, "Rota não encontrada.")
}

// mesmaOrigem recusa POST/PUT/DELETE vindos de outra origem (proteção contra
// CSRF). Requisições sem cabeçalho Origin (curl, por exemplo) são aceitas.
func mesmaOrigem(proximo http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Contra DNS rebinding: a API só atende pedidos feitos a localhost.
		if strings.HasPrefix(r.URL.Path, "/api/") && !hostLocal(r.Host) {
			erroRequisicao(w, http.StatusForbidden, "Requisição de outra origem recusada.")
			return
		}
		if r.Method == http.MethodPost || r.Method == http.MethodPut || r.Method == http.MethodDelete {
			if origem := r.Header.Get("Origin"); origem != "" {
				u, err := url.Parse(origem)
				if err != nil || !strings.EqualFold(u.Host, r.Host) {
					erroRequisicao(w, http.StatusForbidden, "Requisição de outra origem recusada.")
					return
				}
			}
		}
		proximo.ServeHTTP(w, r)
	})
}

// hostLocal informa se o cabeçalho Host (com ou sem porta) é localhost,
// 127.0.0.1 ou [::1].
func hostLocal(host string) bool {
	if h, _, err := net.SplitHostPort(host); err == nil {
		host = h
	}
	host = strings.Trim(strings.ToLower(host), "[]")
	return host == "localhost" || host == "127.0.0.1" || host == "::1"
}

// recuperar converte pânicos em respostas 500 e registra o pânico no log.
// http.ErrAbortHandler é relançado, como manda o pacote net/http.
func recuperar(proximo http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if p := recover(); p != nil {
				if p == http.ErrAbortHandler {
					panic(p)
				}
				log.Printf("pânico ao atender %s %s: %v", r.Method, r.URL.Path, p)
				escrever(w, http.StatusInternalServerError, Resposta{Mensagem: mensagemPanico})
			}
		}()
		proximo.ServeHTTP(w, r)
	})
}

func escrever(w http.ResponseWriter, status int, r Resposta) {
	dados, _ := json.Marshal(r)
	escreverBytes(w, status, append(dados, byte(10)))
}

func escreverBytes(w http.ResponseWriter, status int, dados []byte) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_, _ = w.Write(dados)
}

func capitalizar(m string) string {
	for i, c := range m {
		return string(unicode.ToUpper(c)) + m[i+len(string(c)):]
	}
	return m
}

// comPonto garante que a mensagem termine em pontuação final.
func comPonto(m string) string {
	if m == "" || strings.ContainsAny(m[len(m)-1:], ".!?") {
		return m
	}
	return m + "."
}

// sob executa a operação com o mutex travado, serializa a resposta ainda
// dentro do lock e só a escreve depois de destravar (um cliente lento não
// segura o mutex). O desbloqueio é garantido por defer.
func (s *servidor) sob(w http.ResponseWriter, operacao func() (int, Resposta)) {
	status, dados := func() (int, []byte) {
		s.mu.Lock()
		defer s.mu.Unlock()
		status, r := operacao()
		dados, _ := json.Marshal(r)
		return status, append(dados, byte(10))
	}()
	escreverBytes(w, status, dados)
}

// falha monta a resposta de erro com o status mapeado a partir do erro. A
// mensagem do resultado (quando existe) já descreve o problema por inteiro;
// erros de validação usam o texto do próprio erro. Chamado com o mutex travado.
func (s *servidor) falha(res academico.Resultado, err error) (int, Resposta) {
	status := http.StatusInternalServerError
	var ev *academico.ErroValidacao
	switch {
	case errors.As(err, &ev):
		status = http.StatusBadRequest
	case errors.Is(err, arvoreb.ErrChaveInexistente):
		status = http.StatusNotFound
	case errors.Is(err, arvoreb.ErrChaveDuplicada):
		status = http.StatusConflict
	}
	mensagem := res.Mensagem
	if mensagem == "" || status == http.StatusBadRequest {
		mensagem = comPonto(capitalizar(err.Error()))
	}
	estado := s.db.Estado()
	return status, Resposta{
		Mensagem: mensagem,
		Eventos:  res.Eventos,
		Leituras: res.Leituras,
		Estado:   &estado,
	}
}

// sucesso monta a resposta com o resultado e o estado atual; mutex travado.
func (s *servidor) sucesso(status int, res academico.Resultado, r Resposta) (int, Resposta) {
	estado := s.db.Estado()
	r.Ok = true
	r.Mensagem = res.Mensagem
	r.Eventos = res.Eventos
	r.Leituras = res.Leituras
	r.Estado = &estado
	return status, r
}

func erroRequisicao(w http.ResponseWriter, status int, mensagem string) {
	escrever(w, status, Resposta{Mensagem: mensagem})
}

// decodificar lê o corpo JSON (limitado) rejeitando campos desconhecidos.
func decodificar(w http.ResponseWriter, r *http.Request, destino any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, limiteCorpo)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(destino); err != nil {
		var grande *http.MaxBytesError
		if errors.As(err, &grande) {
			erroRequisicao(w, http.StatusRequestEntityTooLarge, "Corpo da requisição grande demais.")
		} else {
			erroRequisicao(w, http.StatusBadRequest, "Corpo da requisição inválido: envie um JSON bem formado com os campos esperados.")
		}
		return false
	}
	if dec.More() {
		erroRequisicao(w, http.StatusBadRequest, "Corpo da requisição inválido: há conteúdo após o JSON.")
		return false
	}
	return true
}

func matriculaDaURL(w http.ResponseWriter, r *http.Request) (int, bool) {
	m, err := strconv.Atoi(r.PathValue("matricula"))
	if err != nil {
		erroRequisicao(w, http.StatusBadRequest, mensagemMatricula)
		return 0, false
	}
	return m, true
}

func (s *servidor) estado(w http.ResponseWriter, r *http.Request) {
	s.sob(w, func() (int, Resposta) {
		return s.sucesso(http.StatusOK, academico.Resultado{Mensagem: "Estado atual do índice."}, Resposta{})
	})
}

func (s *servidor) listar(w http.ResponseWriter, r *http.Request) {
	pagina := 1
	if p := r.URL.Query().Get("pagina"); p != "" {
		n, err := strconv.Atoi(p)
		if err != nil {
			erroRequisicao(w, http.StatusBadRequest, "Página inválida: informe apenas números.")
			return
		}
		pagina = n
	}
	s.sob(w, func() (int, Resposta) {
		alunos, total, totalPaginas := s.db.Listar(pagina)
		pagina = min(max(pagina, 1), totalPaginas)
		return s.sucesso(http.StatusOK,
			academico.Resultado{Mensagem: "Página " + strconv.Itoa(pagina) + " de " + strconv.Itoa(totalPaginas) + "."},
			Resposta{Alunos: alunos, Total: total, Pagina: pagina, TotalPaginas: totalPaginas})
	})
}

func (s *servidor) inserir(w http.ResponseWriter, r *http.Request) {
	var a academico.Aluno
	if !decodificar(w, r, &a) {
		return
	}
	s.sob(w, func() (int, Resposta) {
		res, err := s.db.Inserir(a)
		if err != nil {
			return s.falha(res, err)
		}
		return s.sucesso(http.StatusCreated, res, Resposta{})
	})
}

func (s *servidor) buscar(w http.ResponseWriter, r *http.Request) {
	m, ok := matriculaDaURL(w, r)
	if !ok {
		return
	}
	s.sob(w, func() (int, Resposta) {
		a, res, err := s.db.Buscar(m)
		if err != nil {
			return s.falha(res, err)
		}
		return s.sucesso(http.StatusOK, res, Resposta{Aluno: &a})
	})
}

func (s *servidor) editar(w http.ResponseWriter, r *http.Request) {
	m, ok := matriculaDaURL(w, r)
	if !ok {
		return
	}
	var corpo struct {
		Matricula *int   `json:"matricula"`
		Nome      string `json:"nome"`
		Curso     string `json:"curso"`
	}
	if !decodificar(w, r, &corpo) {
		return
	}
	if corpo.Matricula != nil && *corpo.Matricula != m {
		erroRequisicao(w, http.StatusBadRequest, "A matrícula do corpo difere da matrícula da URL.")
		return
	}
	s.sob(w, func() (int, Resposta) {
		res, err := s.db.Atualizar(academico.Aluno{Matricula: m, Nome: corpo.Nome, Curso: corpo.Curso})
		if err != nil {
			return s.falha(res, err)
		}
		return s.sucesso(http.StatusOK, res, Resposta{})
	})
}

func (s *servidor) remover(w http.ResponseWriter, r *http.Request) {
	m, ok := matriculaDaURL(w, r)
	if !ok {
		return
	}
	s.sob(w, func() (int, Resposta) {
		a, res, err := s.db.Remover(m)
		if err != nil {
			return s.falha(res, err)
		}
		return s.sucesso(http.StatusOK, res, Resposta{Aluno: &a})
	})
}

func (s *servidor) faixa(w http.ResponseWriter, r *http.Request) {
	inicio, err1 := strconv.Atoi(r.URL.Query().Get("inicio"))
	fim, err2 := strconv.Atoi(r.URL.Query().Get("fim"))
	if err1 != nil || err2 != nil {
		erroRequisicao(w, http.StatusBadRequest, "Faixa inválida: informe início e fim apenas com números.")
		return
	}
	s.sob(w, func() (int, Resposta) {
		alunos, res, err := s.db.BuscarFaixa(inicio, fim)
		if err != nil {
			return s.falha(res, err)
		}
		return s.sucesso(http.StatusOK, res, Resposta{Alunos: alunos})
	})
}

func (s *servidor) alterarGrau(w http.ResponseWriter, r *http.Request) {
	var corpo struct {
		Grau int `json:"grau"`
	}
	if !decodificar(w, r, &corpo) {
		return
	}
	s.sob(w, func() (int, Resposta) {
		res, err := s.db.AlterarGrau(corpo.Grau)
		if err != nil {
			return s.falha(res, err)
		}
		return s.sucesso(http.StatusOK, res, Resposta{})
	})
}

func (s *servidor) gerar(w http.ResponseWriter, r *http.Request) {
	var corpo struct {
		Quantidade int    `json:"quantidade"`
		Modo       string `json:"modo"`
	}
	if !decodificar(w, r, &corpo) {
		return
	}
	s.sob(w, func() (int, Resposta) {
		res, err := s.db.Gerar(corpo.Quantidade, corpo.Modo)
		if err != nil {
			return s.falha(res, err)
		}
		return s.sucesso(http.StatusOK, res, Resposta{})
	})
}

func (s *servidor) verificar(w http.ResponseWriter, r *http.Request) {
	s.sob(w, func() (int, Resposta) {
		res, err := s.db.Verificar()
		if err != nil {
			estado := s.db.Estado()
			return http.StatusInternalServerError, Resposta{Mensagem: res.Mensagem, Estado: &estado}
		}
		return s.sucesso(http.StatusOK, res, Resposta{})
	})
}

func (s *servidor) limpar(w http.ResponseWriter, r *http.Request) {
	s.sob(w, func() (int, Resposta) {
		return s.sucesso(http.StatusOK, s.db.Limpar(), Resposta{})
	})
}

func (s *servidor) exportar(w http.ResponseWriter, r *http.Request) {
	dados, err := func() ([]byte, error) {
		s.mu.Lock()
		defer s.mu.Unlock()
		return s.db.Exportar()
	}()
	if err != nil {
		erroRequisicao(w, http.StatusInternalServerError, "Não foi possível exportar o índice.")
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="indice-alunos.json"`)
	_, _ = w.Write(dados)
}

func (s *servidor) importar(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, limiteImportacao)
	dados, err := io.ReadAll(r.Body)
	if err != nil {
		var grande *http.MaxBytesError
		if errors.As(err, &grande) {
			erroRequisicao(w, http.StatusRequestEntityTooLarge, "Arquivo grande demais: o limite é de 5 MB.")
		} else {
			erroRequisicao(w, http.StatusBadRequest, "Não foi possível ler o corpo da requisição.")
		}
		return
	}
	s.sob(w, func() (int, Resposta) {
		res, err := s.db.Importar(dados)
		if err != nil {
			return s.falha(res, err)
		}
		return s.sucesso(http.StatusOK, res, Resposta{})
	})
}
