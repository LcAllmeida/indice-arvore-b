# Requisitos do sistema

Simulador de índice de banco de dados com Árvore B (registros de alunos). Trabalho Final N3 da disciplina ESW416 Estrutura de Dados II, UniRV.

Notação: n é o número de chaves (alunos), t é o grau mínimo da árvore (cada página tem de t-1 a 2t-1 chaves, exceto a raiz) e k é o número de resultados de uma busca por faixa.

## Requisitos funcionais

| Código | Requisito |
|---|---|
| RF01 | Inserir um aluno (matrícula, nome, curso) no índice. O log mostra a descida, as divisões de páginas cheias (split) e a criação de nova raiz. |
| RF02 | Buscar um aluno pela matrícula, mostrando o caminho percorrido (páginas lidas) e o número de leituras. Matrícula inexistente é informada sem alterar nada. |
| RF03 | Editar nome e curso de um aluno existente; a matrícula (a chave) não muda. |
| RF04 | Remover um aluno pela matrícula, com empréstimo de irmão, fusão de páginas, troca por predecessor ou sucessor e redução da altura visíveis no desenho e no log. |
| RF05 | Listar os alunos em ordem crescente de matrícula, paginados de 50 em 50. |
| RF06 | Buscar alunos por faixa de matrículas (início e fim inclusive), em ordem, com opção de voltar à listagem completa. |
| RF07 | Alterar o grau mínimo t (2 a 10), reconstruindo a árvore com os mesmos alunos. |
| RF08 | Gerar de 1 a 5.000 alunos fictícios por vez, em modo aleatório ou sequencial, respeitando o total máximo de 20.000 alunos. |
| RF09 | Verificar os invariantes da Árvore B (limites de chaves, ordenação, mesma profundidade das folhas, número de filhos) e informar o resultado. |
| RF10 | Salvar o índice em arquivo JSON (`indice-alunos.json`) e carregá-lo de volta. |
| RF11 | Limpar tudo, removendo todos os alunos e mantendo o grau t atual. |
| RF12 | Desenhar a árvore, com destaque por cor para cada tipo de passo (leitura, divisão, empréstimo, fusão, inserção, não encontrada) e legenda. |
| RF13 | Mostrar o log da última operação, passo a passo; clicar num passo destaca só ele no desenho. |
| RF14 | Dar zoom no desenho (aumentar, diminuir, "Ajustar à tela"). |
| RF15 | Mostrar estatísticas: grau, máximo e mínimo de chaves por página, altura, número de páginas, número de alunos e leituras na última operação. |
| RF16 | Alternar entre tema claro e escuro. |

## Regras de validação

| Item | Regra |
|---|---|
| Matrícula | Número inteiro de 1 a 999.999.999, só dígitos. |
| Nome | De 1 a 80 caracteres, sem caracteres de controle (quebra de linha, tabulação etc.). Espaços nas pontas são removidos. |
| Curso | De 1 a 60 caracteres, sem caracteres de controle. Espaços nas pontas são removidos. |
| Matrícula duplicada | Recusada na inserção; nada é alterado. |
| Grau t | De 2 a 10. |
| Faixa | Início menor ou igual ao fim, ambos matrículas válidas. |
| Quantidade a gerar | De 1 a 5.000 por vez; o total do índice não pode passar de 20.000. |
| Total do índice | No máximo 20.000 alunos, tanto na inserção individual quanto na geração e na importação; assim todo índice salvo pode ser carregado de volta. |
| Importação | O arquivo inteiro é validado (JSON bem formado, grau de 2 a 10, campos conhecidos, cada aluno válido, sem matrículas repetidas, no máximo 20.000 alunos). Se houver qualquer erro, o índice atual não é alterado. |
| Tamanho do arquivo importado | No máximo 5 MB. |

## Requisitos não funcionais

| Código | Requisito |
|---|---|
| RNF01 | Implementação manual da Árvore B, usando apenas a biblioteca padrão de Go (sem bibliotecas externas de estruturas de dados nem de interface). |
| RNF02 | Robustez: nenhuma entrada derruba o servidor. Há recuperação de pânico, respostas sempre em JSON com mensagens em português, rejeição de campos desconhecidos e limites de tamanho de corpo (64 KB nas operações comuns, 5 MB na importação). |
| RNF03 | Concorrência: um mutex serializa todo acesso ao índice. |
| RNF04 | Segurança local: o servidor escuta só em 127.0.0.1, atende somente pedidos feitos a localhost e recusa requisições de escrita vindas de outra origem. |
| RNF05 | Portabilidade: roda com um único comando (ou um executável pronto) em Windows, Linux e macOS. |
| RNF06 | Desempenho da interface: responde com até 20.000 alunos. Quando a árvore é grande, o desenho se limita aos níveis superiores e a interface avisa. |
| RNF07 | Acessibilidade básica: uso por teclado, foco visível, avisos anunciados por leitores de tela e tema claro e escuro. |
| RNF08 | Manutenibilidade: código modular em três camadas (estrutura, aplicação, interface), com a lógica da árvore só em `internal/arvoreb`, e testes automatizados (`go test ./...`). |
| RNF09 | Desempenho assintótico conforme a tabela da próxima seção. |

## Complexidade assintótica

Altura. Pelo teorema de Cormen et al. (CLRS, capítulo "B-Trees"), a profundidade das folhas é h <= log_t((n+1)/2), contada em arestas, com a raiz sozinha em h = 0. O campo "Altura" do sistema conta níveis (raiz sozinha = 1, árvore vazia = 0), portanto Altura = h + 1 <= 1 + log_t((n+1)/2) = O(log_t n).

| Operação | Páginas lidas | CPU (comparações e deslocamentos) | Observação |
|---|---|---|---|
| Busca por matrícula | O(log_t n) | O(t · log_t n) | A busca dentro de cada página é linear (até 2t-1 chaves por página), por isso o fator t. Com busca binária seria O(log t · log_t n). |
| Inserção | O(log_t n) | O(t · log_t n) | Passada única, com divisão preventiva das páginas cheias na descida. |
| Remoção | O(log_t n) | O(t · log_t n) | Passada única, com empréstimo ou fusão preventivos. |
| Edição (nome e curso) | O(log_t n) | O(t · log_t n) | A chave não muda. |
| Busca por faixa | O(log_t n + k) | O(t · (log_t n + k)) | Desce só nos filhos que podem ter chaves da faixa. |
| Listagem ordenada | O(n) | O(n) | Percurso em ordem. Cada página da listagem (50 alunos) também custa O(n), porque percorre a árvore em ordem desde o início para chegar à página pedida. |
| Gerar q alunos | O(q · log_t n) | O(n + q · t · log_t n) | O(q · t · log_t n) das q inserções, mais O(n) para listar os alunos existentes e escolher matrículas livres (ou a maior matrícula, no modo sequencial). No modo aleatório o sorteio é por tentativas, em média O(q) enquanto houver muitas matrículas livres. |
| Alterar t e importar JSON | O(n · log_t n) | O(n · t · log_t n) | Reinsere os n alunos um a um. |
| Espaço | O(n) | | Cada chave está em exatamente uma página. |

Como t é constante para uma árvore fixa, busca, inserção e remoção custam O(log n).

Sobre "Leituras na última operação". O contador simula os acessos a disco: conta as páginas distintas lidas na última operação, isto é, o caminho da raiz até a página final e também as páginas irmãs lidas em empréstimos e fusões. Cada página conta uma vez por operação. Inserção e remoção fazem antes uma verificação em memória de existência da chave, que não é contada. O custo assintótico O(log_t n) não muda, pois cada nível acrescenta no máximo uma constante de páginas.

Limites do modelo. O projeto implementa Árvore B (registros também nos nós internos), como em CLRS, e não B+. Índices de bancos reais, como PostgreSQL e MySQL/InnoDB, usam variantes B+. A capacidade de uma página é dada em número de chaves (2t-1), e não em bytes, e não há leitura real de disco: o modelo de páginas é simulado.

Fontes: ver [REFERENCIAS.md](REFERENCIAS.md) (principalmente Cormen et al.).
