package web

import (
	"encoding/json"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// chamarComCabecalhos é como chamar, mas aceita cabeçalhos extras e devolve a resposta HTTP.
func chamarComCabecalhos(t *testing.T, s *httptest.Server, metodo, caminho, corpo string, cab map[string]string) (*http.Response, Resposta) {
	t.Helper()
	req, err := http.NewRequest(metodo, s.URL+caminho, strings.NewReader(corpo))
	if err != nil {
		t.Fatal(err)
	}
	for k, v := range cab {
		req.Header.Set(k, v)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	dados, _ := io.ReadAll(resp.Body)
	var r Resposta
	if err := json.Unmarshal(dados, &r); err != nil {
		t.Fatalf("%s %s: resposta não é JSON (%q): %v", metodo, caminho, dados, err)
	}
	return resp, r
}

func TestOrigemDiferenteRecusada(t *testing.T) {
	s := novoServidorDeTeste(t)
	for _, metodo := range []string{"POST", "PUT", "DELETE"} {
		caminho := "/api/limpar"
		if metodo != "POST" {
			caminho = "/api/alunos/1"
		}
		resp, r := chamarComCabecalhos(t, s, metodo, caminho, "", map[string]string{"Origin": "http://site-malicioso.example"})
		if resp.StatusCode != 403 || r.Ok || r.Mensagem != "Requisição de outra origem recusada." {
			t.Errorf("%s: status %d, %+v", metodo, resp.StatusCode, r)
		}
	}
	// Nada foi alterado: a recusa vem antes da operação.
	chamar(t, s, "POST", "/api/alunos", alunoJSON)
	chamarComCabecalhos(t, s, "POST", "/api/limpar", "", map[string]string{"Origin": "null"})
	_, r := chamar(t, s, "GET", "/api/estado", "")
	if r.Estado.Quantidade != 1 {
		t.Errorf("quantidade = %d", r.Estado.Quantidade)
	}
}

func TestOrigemIgualOuAusenteAceita(t *testing.T) {
	s := novoServidorDeTeste(t)
	host := strings.TrimPrefix(s.URL, "http://")
	resp, _ := chamarComCabecalhos(t, s, "POST", "/api/limpar", "", map[string]string{"Origin": "http://" + host})
	if resp.StatusCode != 200 {
		t.Errorf("origem igual: status %d", resp.StatusCode)
	}
	resp, _ = chamarComCabecalhos(t, s, "POST", "/api/limpar", "", nil)
	if resp.StatusCode != 200 {
		t.Errorf("sem Origin: status %d", resp.StatusCode)
	}
	resp, _ = chamarComCabecalhos(t, s, "GET", "/api/estado", "", map[string]string{"Origin": "http://outra.example"})
	if resp.StatusCode != 200 {
		t.Errorf("GET com outra origem: status %d", resp.StatusCode)
	}
}

func TestRotasDesconhecidasEMetodosErradosEmJSON(t *testing.T) {
	s := novoServidorDeTeste(t)
	resp, r := chamarComCabecalhos(t, s, "GET", "/api/naoexiste", "", nil)
	if resp.StatusCode != 404 || r.Ok || r.Mensagem != "Rota não encontrada." {
		t.Errorf("404: %d %+v", resp.StatusCode, r)
	}
	if !strings.HasPrefix(resp.Header.Get("Content-Type"), "application/json") {
		t.Errorf("Content-Type = %q", resp.Header.Get("Content-Type"))
	}
	casos := []struct{ metodo, caminho, allow string }{
		{"GET", "/api/limpar", "POST"},
		{"PATCH", "/api/alunos/1", "DELETE, GET, PUT"},
		{"DELETE", "/api/alunos", "GET, POST"},
		{"POST", "/api/estado", "GET"},
	}
	for _, c := range casos {
		resp, r := chamarComCabecalhos(t, s, c.metodo, c.caminho, "", nil)
		if resp.StatusCode != 405 || r.Ok || r.Mensagem != "Método não permitido para esta rota." {
			t.Errorf("%s %s: %d %+v", c.metodo, c.caminho, resp.StatusCode, r)
		}
		if resp.Header.Get("Allow") != c.allow {
			t.Errorf("%s %s: Allow = %q, esperado %q", c.metodo, c.caminho, resp.Header.Get("Allow"), c.allow)
		}
	}
}

func TestMensagensSemRepeticao(t *testing.T) {
	s := novoServidorDeTeste(t)
	chamar(t, s, "POST", "/api/alunos", `{"matricula":7,"nome":"Bia","curso":"Direito"}`)
	st, r := chamar(t, s, "GET", "/api/alunos/12345", "")
	esperarStatus(t, st, 404, r)
	if r.Mensagem != "Matrícula 12345 não encontrada." {
		t.Errorf("mensagem = %q", r.Mensagem)
	}
	chamar(t, s, "POST", "/api/alunos", alunoJSON)
	st, r = chamar(t, s, "POST", "/api/alunos", alunoJSON)
	esperarStatus(t, st, 409, r)
	if r.Mensagem != "A matrícula 1001 já existe." {
		t.Errorf("mensagem = %q", r.Mensagem)
	}
}

func TestCaracteresDeControleNaAPI(t *testing.T) {
	s := novoServidorDeTeste(t)
	st, r := chamar(t, s, "POST", "/api/alunos", `{"matricula":5,"nome":"a\nb\u0000c","curso":"C"}`)
	esperarStatus(t, st, 400, r)
	if r.Mensagem != "O nome não pode ter caracteres de controle." {
		t.Errorf("mensagem = %q", r.Mensagem)
	}
	st, r = chamar(t, s, "POST", "/api/alunos", `{"matricula":5,"nome":"N","curso":"C\tD"}`)
	esperarStatus(t, st, 400, r)
	if r.Mensagem != "O curso não pode ter caracteres de controle." {
		t.Errorf("mensagem = %q", r.Mensagem)
	}
}

func TestEventosSemNuloNaAPI(t *testing.T) {
	s := novoServidorDeTeste(t)
	resp, err := http.Get(s.URL + "/api/alunos/5")
	if err != nil {
		t.Fatal(err)
	}
	corpo, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if strings.Contains(string(corpo), "null") {
		t.Errorf("resposta com null: %s", corpo)
	}
}

func TestImportarErroEmPortugues(t *testing.T) {
	s := novoServidorDeTeste(t)
	st, r := chamar(t, s, "POST", "/api/importar", "lixo")
	esperarStatus(t, st, 400, r)
	if r.Mensagem != "Arquivo JSON inválido: erro de sintaxe perto do caractere 1." {
		t.Errorf("mensagem = %q", r.Mensagem)
	}
}

func TestRecuperarPanicoEAbortHandler(t *testing.T) {
	var saida strings.Builder
	log.SetOutput(&saida)
	defer log.SetOutput(io.Discard)

	h := recuperar(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { panic("boom") }))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/", nil))
	if rec.Code != 500 || !strings.Contains(saida.String(), "boom") {
		t.Errorf("status %d, log %q", rec.Code, saida.String())
	}

	abortar := recuperar(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { panic(http.ErrAbortHandler) }))
	defer func() {
		if recover() != http.ErrAbortHandler {
			t.Error("http.ErrAbortHandler deveria ser relançado")
		}
	}()
	abortar.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", "/", nil))
}

func TestHostNaoLocalRecusado(t *testing.T) {
	s := novoServidorDeTeste(t)
	for _, host := range []string{"evil.com:8080", "evil.com"} {
		req, _ := http.NewRequest("GET", s.URL+"/api/estado", nil)
		req.Host = host
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		corpo, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		if resp.StatusCode != 403 || !strings.Contains(string(corpo), "Requisição de outra origem recusada.") {
			t.Errorf("host %q: %d %s", host, resp.StatusCode, corpo)
		}
	}
	for _, h := range []string{"localhost:8080", "127.0.0.1:1", "[::1]:9", "localhost"} {
		if !hostLocal(h) {
			t.Errorf("%q deveria ser local", h)
		}
	}
}

func TestArquivosEstaticosEPaginaNaoEncontrada(t *testing.T) {
	s := novoServidorDeTeste(t)
	for _, caminho := range []string{"/", "/estilo.css", "/app.js"} {
		resp, err := http.Get(s.URL + caminho)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		if resp.StatusCode != 200 {
			t.Errorf("%s: status %d", caminho, resp.StatusCode)
		}
	}
	for _, caminho := range []string{"/nada", "/foo/bar", "/estatico", "/app.js/x"} {
		resp, err := http.Get(s.URL + caminho)
		if err != nil {
			t.Fatal(err)
		}
		corpo, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		if resp.StatusCode != 404 || !strings.Contains(string(corpo), "Página não encontrada.") ||
			!strings.HasPrefix(resp.Header.Get("Content-Type"), "text/html") {
			t.Errorf("%s: %d %q (%s)", caminho, resp.StatusCode, corpo, resp.Header.Get("Content-Type"))
		}
		if strings.Contains(strings.ToLower(string(corpo)), "not found") {
			t.Errorf("%s: texto em inglês: %q", caminho, corpo)
		}
	}
}

func TestApiSemBarraEmJSON(t *testing.T) {
	s := novoServidorDeTeste(t)
	resp, r := chamarComCabecalhos(t, s, "GET", "/api", "", nil)
	if resp.StatusCode != 404 || r.Ok || r.Mensagem != "Rota não encontrada." {
		t.Errorf("/api: %d %+v", resp.StatusCode, r)
	}
}
