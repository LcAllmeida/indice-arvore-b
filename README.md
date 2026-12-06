# Índice Árvore B

Simulador de índice de banco de dados feito em Go. Cada aluno (matrícula, nome, curso) é indexado pela matrícula em uma Árvore B, e a página web embutida no programa mostra, a cada operação, quais páginas foram lidas e alteradas (divisões, empréstimos, fusões).

A Árvore B serve de índice porque cada nó é uma página com muitas chaves: a árvore fica baixa e achar uma chave custa poucas leituras de página, que em um banco de dados real seriam poucas leituras de disco (O(log_t n) páginas).

Trabalho Final N3 (Atividade 30) da disciplina ESW416 Estrutura de Dados II, UniRV, professor Vinícius Martinez.

## Integrantes

- Lucas Ribeiro de Almeida Marques
- Matheus Henrique Bessa Oliveira

## Como executar

### Opção 1: executável pronto

1. Abra a página de Releases do repositório (https://github.com/LcAllmeida/indice-arvore-b/releases) e baixe o arquivo do seu sistema:

| Sistema | Arquivo |
|---|---|
| Windows | `indice-arvore-b-windows-amd64.exe` |
| Linux | `indice-arvore-b-linux-amd64` |
| macOS Intel | `indice-arvore-b-macos-amd64` |
| macOS Apple Silicon | `indice-arvore-b-macos-arm64` |

2. **Windows**: dê dois cliques no `.exe`. Se aparecer "O Windows protegeu o computador", clique em "Mais informações" e depois em "Executar assim mesmo" (o programa não é assinado digitalmente). Uma janela preta se abre e o navegador abre sozinho em http://localhost:8080 (ou na porta mostrada na janela). Se o navegador não abrir, digite esse endereço nele. Deixe a janela aberta enquanto usa o simulador; para encerrar, feche a janela (ou pressione Ctrl+C nela).

3. **Linux e macOS**: dê permissão de execução e rode no terminal:

```
chmod +x indice-arvore-b-linux-amd64
./indice-arvore-b-linux-amd64
```

No macOS, use o nome do arquivo do seu Mac (`indice-arvore-b-macos-arm64` ou `indice-arvore-b-macos-amd64`). Se o Gatekeeper bloquear o arquivo, abra Ajustes do Sistema > Privacidade e Segurança e escolha "Abrir assim mesmo", ou rode `xattr -d com.apple.quarantine indice-arvore-b-macos-arm64`.

4. **Passando opções ao executável**: abra um terminal (PowerShell ou Prompt de Comando) na pasta do arquivo e informe as opções depois do nome:

```
indice-arvore-b-windows-amd64.exe -porta 8081 -t 2
```

### Opção 2: com Go instalado

É preciso Go 1.22 ou mais novo. Não há dependências externas (só a biblioteca padrão).

1. Obtenha o código: `git clone https://github.com/LcAllmeida/indice-arvore-b.git` (ou, na página do repositório, Code > Download ZIP e extraia o arquivo).
2. Entre na pasta e rode:

```
cd indice-arvore-b
go run ./cmd/servidor
```

O navegador abre sozinho em http://localhost:8080.

### Opções de linha de comando

| Opção | Significado | Padrão |
|---|---|---|
| `-porta` | porta HTTP do servidor (1 a 65535) | 8080 |
| `-t` | grau mínimo t inicial da árvore (2 a 10) | 3 |
| `-navegador` | abre o navegador ao iniciar; use `-navegador=false` para não abrir | true |

Uso: `indice-arvore-b [-porta N] [-t N] [-navegador=false]`. Exemplo: `go run ./cmd/servidor -porta 8081 -t 2`.

Sem a opção `-porta`, se a 8080 estiver ocupada o programa usa a primeira porta livre entre 8081 e 8090 e informa qual. Com `-porta` explícita e ocupada, ele mostra um erro.

O servidor só atende no próprio computador (localhost) e recusa requisições de outra origem. Para encerrar, feche a janela ou pressione Ctrl+C. Os dados ficam só em memória: use "Salvar índice (JSON)" na página antes de fechar se quiser guardá-los.

### Como gerar os executáveis

Com Go instalado, na raiz do repositório, os quatro arquivos vão para a pasta `dist/`.

PowerShell:

```
$env:CGO_ENABLED = "0"
$env:GOOS = "windows"; $env:GOARCH = "amd64"; go build -o dist/indice-arvore-b-windows-amd64.exe ./cmd/servidor
$env:GOOS = "linux";   $env:GOARCH = "amd64"; go build -o dist/indice-arvore-b-linux-amd64 ./cmd/servidor
$env:GOOS = "darwin";  $env:GOARCH = "amd64"; go build -o dist/indice-arvore-b-macos-amd64 ./cmd/servidor
$env:GOOS = "darwin";  $env:GOARCH = "arm64"; go build -o dist/indice-arvore-b-macos-arm64 ./cmd/servidor
Remove-Item Env:GOOS, Env:GOARCH
```

bash:

```
export CGO_ENABLED=0
GOOS=windows GOARCH=amd64 go build -o dist/indice-arvore-b-windows-amd64.exe ./cmd/servidor
GOOS=linux   GOARCH=amd64 go build -o dist/indice-arvore-b-linux-amd64 ./cmd/servidor
GOOS=darwin  GOARCH=amd64 go build -o dist/indice-arvore-b-macos-amd64 ./cmd/servidor
GOOS=darwin  GOARCH=arm64 go build -o dist/indice-arvore-b-macos-arm64 ./cmd/servidor
```

### Perguntas frequentes

**A porta 8080 está ocupada.** Sem `-porta`, o programa tenta sozinho as portas 8081 a 8090 e mostra qual usou. Para escolher outra, use `-porta N`.

**A janela fecha logo depois de abrir.** Em caso de erro ao iniciar, o programa mostra a mensagem e espera a tecla Enter ("Pressione Enter para fechar."). Se mesmo assim a janela sumir, rode o executável por um terminal (PowerShell ou Prompt de Comando) para ler a mensagem.

**O navegador não abriu.** Digite na barra de endereços o endereço mostrado na janela (por padrão, http://localhost:8080), ou rode com `-navegador=false` e abra você mesmo.

## Como rodar os testes

```
go test ./...
```

Opcionalmente, com o detector de corridas de dados: `go test -race ./...`.

## Estrutura de pastas

| Pasta | Conteúdo |
|---|---|
| `cmd/servidor` | programa principal: lê as opções, abre a porta e sobe o servidor |
| `internal/arvoreb` | a Árvore B genérica (busca, inserção, remoção, faixa, verificação de invariantes, eventos e contagem de leituras) |
| `internal/academico` | camada de aplicação: cadastro de alunos, validações, gerador de alunos fictícios, importação e exportação JSON |
| `internal/web` | servidor HTTP e API JSON; serve a interface |
| `internal/web/estatico` | página HTML, CSS e JavaScript embutida no executável |
| `docs` | requisitos, manual do usuário e referências |

A arquitetura tem três camadas: estrutura de dados (`arvoreb`), aplicação (`academico`) e interface (`web`). Toda a lógica da árvore existe só em `internal/arvoreb`; a página apenas desenha o que a API devolve.

## Documentação

- [Requisitos funcionais e não funcionais, com a complexidade assintótica](docs/REQUISITOS.md)
- [Manual do usuário, passo a passo com exemplos](docs/MANUAL_USUARIO.md)
- [Referências bibliográficas](docs/REFERENCIAS.md)

## Decisões

- **Grau mínimo t no estilo CLRS** (Cormen et al.): cada página guarda de t-1 a 2t-1 chaves (a raiz pode ter menos) e uma página interna com k chaves tem k+1 filhos.
- **Árvore B, e não B+**: os registros ficam também nos nós internos. Bancos reais costumam usar variantes B+; este projeto simula o modelo de páginas, não um disco real.
- **Capacidade da página em número de chaves**, não em bytes.
- **Dados em memória**, com salvar e carregar em arquivo JSON.
