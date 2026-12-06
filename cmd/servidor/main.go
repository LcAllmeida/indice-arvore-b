// Comando servidor sobe a interface web do índice de Árvore B.
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"time"

	"indicearvoreb/internal/academico"
	"indicearvoreb/internal/web"
)

const (
	portaPadrao = 8080
	// Portas tentadas, em ordem, quando a porta padrão está ocupada e o
	// usuário não pediu uma porta específica.
	portaAlternativaMin = 8081
	portaAlternativaMax = 8090
)

func main() {
	codigo := executar(os.Args[1:], os.Stdout, os.Stderr, abrirNavegador)
	if codigo != 0 {
		esperarEnter(os.Stdin, os.Stderr)
	}
	os.Exit(codigo)
}

// esperarEnter mantém a janela aberta depois de um erro (por exemplo, quando
// o programa foi iniciado com dois cliques no Windows). Só espera se a entrada
// for um terminal; sem terminal, encerra direto.
func esperarEnter(entrada *os.File, erro io.Writer) {
	info, err := entrada.Stat()
	if err != nil || info.Mode()&os.ModeCharDevice == 0 {
		return
	}
	fmt.Fprintln(erro, "Pressione Enter para fechar.")
	var b [1]byte
	for {
		if n, err := entrada.Read(b[:]); n == 0 || err != nil || b[0] == '\n' {
			return
		}
	}
}

// abrirNavegador abre a URL no navegador padrão do sistema.
func abrirNavegador(url string) error {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	case "darwin":
		cmd = exec.Command("open", url)
	default:
		cmd = exec.Command("xdg-open", url)
	}
	if err := cmd.Start(); err != nil {
		return err
	}
	go func() { _ = cmd.Wait() }()
	return nil
}

// abrirPorta escuta em 127.0.0.1. Se a porta não foi pedida explicitamente e
// está ocupada, tenta as alternativas em ordem. Devolve o ouvinte e a porta usada.
func abrirPorta(porta int, explicita bool, alternativas []int) (net.Listener, int, error) {
	ouvinte, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", porta))
	if err == nil || explicita {
		return ouvinte, porta, err
	}
	for _, alt := range alternativas {
		if o, e := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", alt)); e == nil {
			return o, o.Addr().(*net.TCPAddr).Port, nil
		}
	}
	return nil, porta, err
}

// executar interpreta os argumentos, abre a porta e serve a aplicação.
// Devolve o código de saída do processo.
// O parâmetro abrir abre o navegador (nil não abre nada, como nos testes).
func executar(args []string, saida, erro io.Writer, abrir func(url string) error) int {
	fs := flag.NewFlagSet("servidor", flag.ContinueOnError)
	fs.SetOutput(io.Discard) // as mensagens do pacote flag são em inglês; usamos as nossas
	porta := fs.Int("porta", portaPadrao, "porta HTTP em que o servidor escuta (1 a 65535)")
	grau := fs.Int("t", 3, "grau mínimo t da árvore B (2 a 10)")
	navegador := fs.Bool("navegador", true, "abre o navegador ao iniciar")
	uso := func() {
		fmt.Fprintln(erro, "Uso: indice-arvore-b [-porta N] [-t N] [-navegador=false]")
		fmt.Fprintln(erro, "  -porta N          porta HTTP em que o servidor escuta, só em localhost (1 a 65535; padrão 8080).")
		fmt.Fprintln(erro, "                    Sem essa opção, se a 8080 estiver ocupada, usa a primeira livre entre 8081 e 8090.")
		fmt.Fprintln(erro, "  -t N              grau mínimo t da árvore B (2 a 10; padrão 3).")
		fmt.Fprintln(erro, "  -navegador=false  não abre o navegador automaticamente (padrão: abre).")
	}
	fs.Usage = func() {} // o uso é impresso uma única vez, por nós

	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			uso()
			return 0
		}
		if resto, ok := strings.CutPrefix(err.Error(), "flag provided but not defined: "); ok {
			fmt.Fprintf(erro, "Opção desconhecida: %s.\n", resto)
		} else if strings.HasPrefix(err.Error(), "invalid value") || strings.HasPrefix(err.Error(), "invalid boolean value") {
			fmt.Fprintln(erro, "Valor inválido: -porta e -t aceitam apenas números inteiros; -navegador aceita true ou false.")
		} else {
			fmt.Fprintln(erro, "Argumentos inválidos.")
		}
		uso()
		return 2
	}
	if fs.NArg() > 0 {
		fmt.Fprintf(erro, "Argumento inesperado: %s.\n", fs.Arg(0))
		uso()
		return 2
	}

	if *porta < 1 || *porta > 65535 {
		fmt.Fprintf(erro, "Porta inválida: %d (deve estar entre 1 e 65535).\n", *porta)
		return 1
	}

	db, err := academico.Novo(*grau)
	if err != nil {
		fmt.Fprintln(erro, capitalizar(err.Error()))
		return 1
	}

	// Escuta só em localhost: o índice não tem autenticação.
	explicita := false
	fs.Visit(func(f *flag.Flag) {
		if f.Name == "porta" {
			explicita = true
		}
	})
	var alternativas []int
	for p := portaAlternativaMin; p <= portaAlternativaMax; p++ {
		alternativas = append(alternativas, p)
	}
	ouvinte, usada, err := abrirPorta(*porta, explicita, alternativas)
	if err != nil {
		if explicita {
			fmt.Fprintf(erro, "Não foi possível usar a porta %d: ela já está em uso ou é inválida.\n", *porta)
		} else {
			fmt.Fprintf(erro, "Não foi possível usar a porta %d nem as portas %d a %d: todas estão em uso.\n",
				*porta, portaAlternativaMin, portaAlternativaMax)
		}
		return 1
	}
	if usada != *porta {
		fmt.Fprintf(saida, "A porta %d está em uso; usando a porta %d.\n", *porta, usada)
	}

	srv := &http.Server{
		Handler:           web.NovoServidor(db),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	url := fmt.Sprintf("http://localhost:%d", usada)
	fmt.Fprintf(saida, "Índice Árvore B rodando em %s (t=%d), apenas neste computador. Ctrl+C para encerrar.\n", url, *grau)
	if *navegador && abrir != nil {
		if err := abrir(url); err != nil {
			fmt.Fprintf(saida, "Não foi possível abrir o navegador; abra %s manualmente.\n", url)
		}
	}
	if err := srv.Serve(ouvinte); err != nil && !errors.Is(err, http.ErrServerClosed) {
		fmt.Fprintf(erro, "O servidor parou: %v\n", err)
		return 1
	}
	return 0
}

func capitalizar(m string) string {
	if m == "" {
		return m
	}
	return strings.ToUpper(m[:1]) + m[1:]
}
