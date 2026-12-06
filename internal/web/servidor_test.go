package web

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"indicearvoreb/internal/academico"
)

func novoServidorDeTeste(t *testing.T) *httptest.Server {
	t.Helper()
	db, err := academico.Novo(3)
	if err != nil {
		t.Fatal(err)
	}
	s := httptest.NewServer(NovoServidor(db))
	t.Cleanup(s.Close)
	return s
}

// chamar envia a requisição e decodifica a resposta JSON.
func chamar(t *testing.T, s *httptest.Server, metodo, caminho, corpo string) (int, Resposta) {
	t.Helper()
	req, err := http.NewRequest(metodo, s.URL+caminho, strings.NewReader(corpo))
	if err != nil {
		t.Fatal(err)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var r Resposta
	if err := json.NewDecoder(resp.Body).Decode(&r); err != nil {
		t.Fatalf("%s %s: resposta não é JSON: %v", metodo, caminho, err)
	}
	return resp.StatusCode, r
}

func esperarStatus(t *testing.T, obtido, esperado int, r Resposta) {
	t.Helper()
	if obtido != esperado {
		t.Fatalf("status = %d, esperado %d (mensagem: %q)", obtido, esperado, r.Mensagem)
	}
}

const alunoJSON = `{"matricula":1001,"nome":"Ana Silva","curso":"Direito"}`

func TestAPIInserirBuscarRemover(t *testing.T) {
	s := novoServidorDeTeste(t)

	st, r := chamar(t, s, "POST", "/api/alunos", alunoJSON)
	esperarStatus(t, st, 201, r)
	if !r.Ok || r.Estado == nil || r.Estado.Quantidade != 1 {
		t.Fatalf("inserção inesperada: %+v", r)
	}

	st, r = chamar(t, s, "GET", "/api/alunos/1001", "")
	esperarStatus(t, st, 200, r)
	if r.Aluno == nil || r.Aluno.Nome != "Ana Silva" {
		t.Fatalf("aluno inesperado: %+v", r.Aluno)
	}

	st, r = chamar(t, s, "PUT", "/api/alunos/1001", `{"nome":"Ana Souza","curso":"Medicina"}`)
	esperarStatus(t, st, 200, r)
	st, r = chamar(t, s, "PUT", "/api/alunos/1001", `{"matricula":5,"nome":"Ana","curso":"Medicina"}`)
	esperarStatus(t, st, 400, r)
	st, r = chamar(t, s, "GET", "/api/alunos/1001", "")
	if r.Aluno == nil || r.Aluno.Curso != "Medicina" {
		t.Fatalf("edição não aplicada: %+v", r.Aluno)
	}

	st, r = chamar(t, s, "DELETE", "/api/alunos/1001", "")
	esperarStatus(t, st, 200, r)
	if !r.Ok || r.Estado.Quantidade != 0 {
		t.Fatalf("remoção inesperada: %+v", r)
	}

	st, r = chamar(t, s, "GET", "/api/alunos/1001", "")
	esperarStatus(t, st, 404, r)
	if r.Ok {
		t.Fatal("ok deveria ser false")
	}
}

func TestAPIDuplicado(t *testing.T) {
	s := novoServidorDeTeste(t)
	chamar(t, s, "POST", "/api/alunos", alunoJSON)
	st, r := chamar(t, s, "POST", "/api/alunos", alunoJSON)
	esperarStatus(t, st, 409, r)
	if r.Ok {
		t.Fatal("ok deveria ser false")
	}
}

func TestAPIMatriculaInvalidaNaURL(t *testing.T) {
	s := novoServidorDeTeste(t)
	for _, c := range []string{"abc", "-5"} {
		st, r := chamar(t, s, "GET", "/api/alunos/"+c, "")
		esperarStatus(t, st, 400, r)
		if r.Ok || r.Mensagem == "" {
			t.Fatalf("%s: resposta inesperada: %+v", c, r)
		}
	}
	st, r := chamar(t, s, "GET", "/api/alunos/abc", "")
	esperarStatus(t, st, 400, r)
	if r.Mensagem != "Matrícula inválida: informe apenas números." {
		t.Fatalf("mensagem = %q", r.Mensagem)
	}
}

func TestAPICorpoInvalido(t *testing.T) {
	s := novoServidorDeTeste(t)
	for _, corpo := range []string{"", "{", `{"matricula":"x"}`, `{"matricula":1,"nome":"A","curso":"B","extra":1}`} {
		st, r := chamar(t, s, "POST", "/api/alunos", corpo)
		esperarStatus(t, st, 400, r)
		if r.Ok || r.Mensagem == "" {
			t.Fatalf("corpo %q: resposta inesperada: %+v", corpo, r)
		}
	}
}

func TestAPIFaixaEListar(t *testing.T) {
	s := novoServidorDeTeste(t)
	st, r := chamar(t, s, "POST", "/api/gerar", `{"quantidade":120,"modo":"sequencial"}`)
	esperarStatus(t, st, 200, r)

	st, r = chamar(t, s, "GET", "/api/alunos?pagina=2", "")
	esperarStatus(t, st, 200, r)
	if len(r.Alunos) != 50 || r.TotalPaginas != 3 || r.Total != 120 || r.Pagina != 2 {
		t.Fatalf("listagem inesperada: %d alunos, %+v", len(r.Alunos), r)
	}

	st, r = chamar(t, s, "GET", "/api/faixa?inicio=100001&fim=100010", "")
	esperarStatus(t, st, 200, r)
	if len(r.Alunos) != 10 {
		t.Fatalf("faixa: %d alunos", len(r.Alunos))
	}

	st, r = chamar(t, s, "GET", "/api/faixa?inicio=abc&fim=100010", "")
	esperarStatus(t, st, 400, r)
}

func TestAPIGrauVerificarLimpar(t *testing.T) {
	s := novoServidorDeTeste(t)
	chamar(t, s, "POST", "/api/gerar", `{"quantidade":30,"modo":"aleatorio"}`)

	st, r := chamar(t, s, "POST", "/api/grau", `{"grau":4}`)
	esperarStatus(t, st, 200, r)
	if r.Estado.Grau != 4 || r.Estado.Quantidade != 30 {
		t.Fatalf("estado: %+v", r.Estado)
	}
	st, r = chamar(t, s, "POST", "/api/grau", `{"grau":1}`)
	esperarStatus(t, st, 400, r)

	st, r = chamar(t, s, "POST", "/api/verificar", "")
	esperarStatus(t, st, 200, r)
	if !r.Ok {
		t.Fatalf("verificação: %+v", r)
	}

	st, r = chamar(t, s, "POST", "/api/limpar", "")
	esperarStatus(t, st, 200, r)
	if r.Estado.Quantidade != 0 {
		t.Fatalf("quantidade = %d", r.Estado.Quantidade)
	}
	st, r = chamar(t, s, "GET", "/api/estado", "")
	esperarStatus(t, st, 200, r)
	if r.Estado == nil {
		t.Fatal("sem estado")
	}
}

func TestAPIExportarImportar(t *testing.T) {
	s := novoServidorDeTeste(t)
	chamar(t, s, "POST", "/api/gerar", `{"quantidade":25,"modo":"sequencial"}`)

	resp, err := http.Get(s.URL + "/api/exportar")
	if err != nil {
		t.Fatal(err)
	}
	corpo, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if cd := resp.Header.Get("Content-Disposition"); cd != `attachment; filename="indice-alunos.json"` {
		t.Fatalf("Content-Disposition = %q", cd)
	}
	if !json.Valid(corpo) {
		t.Fatal("exportação não é JSON válido")
	}

	novo := novoServidorDeTeste(t)
	st, r := chamar(t, novo, "POST", "/api/importar", string(corpo))
	esperarStatus(t, st, 200, r)
	if r.Estado.Quantidade != 25 {
		t.Fatalf("quantidade = %d", r.Estado.Quantidade)
	}
	st, r = chamar(t, novo, "POST", "/api/importar", "isto não é json")
	esperarStatus(t, st, 400, r)
}

func TestAPIPaginaInicial(t *testing.T) {
	s := novoServidorDeTeste(t)
	resp, err := http.Get(s.URL + "/")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 || !strings.HasPrefix(resp.Header.Get("Content-Type"), "text/html") {
		t.Fatalf("status %d, tipo %q", resp.StatusCode, resp.Header.Get("Content-Type"))
	}
}
