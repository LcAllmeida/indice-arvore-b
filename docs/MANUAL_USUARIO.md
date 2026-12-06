# Manual do usuário

Este manual explica, passo a passo, como usar o simulador de índice Árvore B. Não é preciso conhecer o sistema: basta seguir os exemplos.

## 1. Abrir o programa

1. Execute o programa (ver o [README](../README.md)): o executável baixado da página de Releases, ou `go run ./cmd/servidor` com Go instalado.
2. A janela do programa mostra uma linha como: `Índice Árvore B rodando em http://localhost:8080 (t=3), apenas neste computador. Ctrl+C para encerrar.`
3. O navegador abre sozinho nesse endereço. Se não abrir, digite o endereço mostrado na janela (http://localhost:8080) no navegador.
4. Se a porta 8080 estiver ocupada, o programa usa a primeira livre entre 8081 e 8090 e informa qual na janela. Para escolher a porta ou o grau inicial: `-porta 8081 -t 2`. Para não abrir o navegador: `-navegador=false`.
5. Deixe a janela aberta enquanto usa o simulador. Para encerrar, feche a janela ou pressione Ctrl+C nela.

## 2. Visão geral da tela

- **Painel lateral esquerdo**, com seções que se abrem e se fecham ao clicar no título: Inserir aluno, Buscar por matrícula, Remover por matrícula, Buscar por faixa, Grau mínimo (t), Gerar alunos fictícios e Ferramentas.
- **Botão de tema** (ícone de lua ou sol, no topo do painel): alterna entre tema claro e escuro. A escolha fica guardada no navegador.
- **À direita**, de cima para baixo: a barra de números (Grau, Máx. de chaves, Mín. de chaves, Altura, Páginas, Alunos e Leituras na última operação), o desenho da Árvore B com zoom e legenda de cores, o Log da última operação e a tabela de Alunos com paginação.
- Avisos de sucesso e de erro aparecem no alto da tela. O aviso de erro tem um botão para fechar.

## 3. Roteiro guiado com t = 2

Com t = 2 cada página guarda de 1 a 3 chaves, então a árvore cresce e se reorganiza depois de poucos alunos. Inicie o programa com `-t 2` (ou, na página, abra "Grau mínimo (t)", digite 2 e clique em "Alterar t"). Comece com o índice vazio (use "Limpar tudo", em Ferramentas, se for preciso).

### 3.1 Inserir sem divisão

Na seção "Inserir aluno", preencha Matrícula, Nome e Curso e clique em "Inserir aluno". Insira, um por vez:

| Matrícula | Nome | Curso |
|---|---|---|
| 1001 | Ana Souza | Direito |
| 1002 | Bruno Lima | Medicina |
| 1003 | Carla Dias | Agronomia |

As três chaves cabem na página única (a raiz), então não há divisão. O log mostra a inserção (roxo).

### 3.2 Primeira divisão (split da raiz)

Insira 1004 (Daniel Rocha, Psicologia). A raiz estava cheia (3 chaves, o máximo para t = 2), então:

- a página é dividida (laranja) e a chave do meio, 1002, sobe para uma **nova raiz** (laranja);
- a Altura passa de 1 para 2 e as Páginas passam de 1 para 3;
- 1004 é inserido numa folha (roxo).

Insira 1005, 1006 e 1007. O 1006 provoca outra divisão (de uma folha cheia). Neste ponto a árvore é:

```
raiz [1002, 1004]
  folha [1001]
  folha [1003]
  folha [1005, 1006, 1007]
```

(Os números das páginas podem diferir da sua tela; as chaves não.)

### 3.3 Buscar

Na seção "Buscar por matrícula", digite 1003 e clique em "Buscar matrícula". O caminho aparece em verde (página lida e chave encontrada), o aluno é mostrado abaixo do campo e a barra mostra "Leituras na última operação" igual a 2 (a raiz e a folha). Para ver só um passo, clique nele no log (seção 4).

Agora busque 9999. A resposta é "Matrícula 9999 não encontrada.", o caminho em verde termina numa página em cinza (chave não encontrada) e nada é alterado.

### 3.4 Remover: empréstimo, fusão e redução da altura

Abra a seção "Remover por matrícula", digite a matrícula e clique em "Remover aluno". Partindo exatamente da árvore da seção 3.2 (chaves 1001 a 1007), faça as remoções abaixo, nesta ordem. Com t = 2, a tabela abaixo descreve o que deve aparecer em cada remoção.

| Ordem | Remover | O que acontece | Passos no log | Leituras | Árvore depois |
|---|---|---|---|---|---|
| 1 | 1003 | **Empréstimo** (azul): a folha [1003] tem só 1 chave (o mínimo) e a irmã da direita, [1005, 1006, 1007], tem sobra. A chave 1005 sobe e 1004 desce. | leitura, empréstimo, remoção | 3 | raiz [1002, 1005]; folhas [1001], [1004], [1006, 1007] |
| 2 | 1001 | **Fusão** (vermelho): a folha [1001] e a irmã [1004] têm o mínimo, então se fundem com a chave 1002 que desce da raiz. | leitura, fusão, remoção | 3 | raiz [1005]; folhas [1002, 1004], [1006, 1007] |
| 3 | 1002 | Remoção simples (roxo), sem reorganizar. | leitura, remoção | 2 | raiz [1005]; folhas [1004], [1006, 1007] |
| 4 | 1004 | Novo **empréstimo** (azul), da folha da direita. | leitura, empréstimo, remoção | 3 | raiz [1006]; folhas [1005], [1007] |
| 5 | 1005 | **Fusão** (vermelho) das duas folhas, que esvazia a raiz: **redução da altura** (vermelho). | leitura, fusão, remoção, redução | 3 | página única [1006, 1007]; Altura volta para 1 |

Se remover uma chave que está numa página interna, o log mostra o passo "predecessor" ou "sucessor" (roxo): a chave removida é trocada pela vizinha mais próxima de uma folha, que então é removida.

## 4. Log e cores

O log lista os passos da última operação. **Clique num passo** para destacar só ele no desenho; clique de novo para voltar ao destaque de todos os passos.

| Cor | Significado |
|---|---|
| Verde | Página lida / chave encontrada |
| Laranja | Divisão (split) / nova raiz |
| Azul | Empréstimo de irmão |
| Vermelho | Fusão / redução da altura |
| Roxo | Inserção, remoção, atualização, predecessor ou sucessor |
| Cinza | Chave não encontrada |
| Chave sublinhada | Chave envolvida no passo |

"Leituras na última operação" conta as páginas distintas lidas: o caminho da raiz até o destino e as irmãs lidas em empréstimos e fusões.

## 5. Editar um aluno

1. Na tabela "Alunos", clique em "Editar" na linha do aluno.
2. O formulário do painel é preenchido; o título muda e o botão vira "Salvar alterações". A matrícula não pode ser mudada.
3. Altere nome e/ou curso e clique em "Salvar alterações". O log mostra uma atualização (roxo).
4. Para desistir, clique em "Cancelar edição".

## 6. Busca por faixa e paginação

1. Abra "Buscar por faixa", preencha "De" (ex.: 1002) e "Até" (ex.: 1006) e clique em "Buscar faixa".
2. A tabela passa a mostrar só os alunos da faixa, em ordem, com um selo indicando a faixa. O log mostra as páginas lidas.
   Se a faixa for muito grande, o log mostra os primeiros 200 passos seguidos de "… e mais N passos não exibidos.", e a tabela mostra 500 linhas com a nota "Mostrando 500 de N alunos da faixa. Refine a faixa para ver os demais."
3. Clique em "Voltar à listagem" para ver todos os alunos novamente.

A tabela mostra 50 alunos por página. Use "Anterior" e "Próxima"; o texto entre os botões mostra, por exemplo, "Página 1 de 3".

## 7. Alterar o grau t

1. Abra "Grau mínimo (t)", digite um valor de 2 a 10 e clique em "Alterar t".
2. Confirme a pergunta "Reconstruir o índice com t=... ? Os números das páginas vão mudar."
3. A árvore é reconstruída com os mesmos alunos. A mensagem informa a altura antes e depois e o número de divisões. Com t maior, as páginas guardam mais chaves e a altura costuma diminuir.

## 8. Gerar alunos fictícios

1. Abra "Gerar alunos fictícios", informe a Quantidade (1 a 5.000) e escolha o Modo.
2. **Aleatório**: sorteia matrículas livres entre 100000 e 999999. **Sequencial**: continua depois da maior matrícula existente; se a maior for menor que 100000 (ou o índice estiver vazio), começa em 100001. Assim, depois do roteiro guiado (matrículas de 1001 a 1007), a geração sequencial começa em 100001.
3. Clique em "Gerar alunos". O total do índice não pode passar de 20.000 alunos; se passar, nada é gerado.

Com mais de 300 alunos, a interface sugere usar o zoom ("Use o zoom para ver as páginas."). Quando o desenho passaria de 1.500 páginas, ou de 128 páginas em um único nível, só os níveis superiores são desenhados: as páginas cortadas aparecem como marcadores "+N páginas" e um aviso ("Árvore grande: mostrando os ... primeiros níveis de ...") explica o corte. Use "Ajustar à tela" para enquadrar o desenho e os botões de zoom (+ e −) para ver as páginas. A tabela continua completa e paginada.

## 9. Ferramentas

- **Verificar invariantes**: confere todas as regras da Árvore B e mostra, por exemplo, "Todas as regras da Árvore B foram respeitadas (7 chaves, altura 2, 4 páginas)."
- **Salvar índice (JSON)**: baixa o arquivo `indice-alunos.json` com o grau t e todos os alunos.
- **Carregar índice (JSON)**: escolha um arquivo salvo pelo simulador e confirme a substituição do índice atual. Se o arquivo for inválido (JSON quebrado, grau fora de 2 a 10, aluno inválido, matrícula repetida, mais de 20.000 alunos ou mais de 5 MB), aparece um aviso e o índice atual não é alterado.
- **Limpar tudo**: após confirmação, remove todos os alunos e mantém o grau t.

Durante uma operação a interface fica bloqueada até a resposta chegar, para evitar dois pedidos ao mesmo tempo.

## 10. Mensagens de erro comuns

| Mensagem | Causa | Solução |
|---|---|---|
| Digite a matrícula só com números, de 1 a 999.999.999. | Matrícula vazia, com letras ou fora do intervalo. | Digite só dígitos, de 1 a 999999999. |
| A matrícula 1001 já existe. | Inserção de matrícula já cadastrada. | Use outra matrícula, ou edite o aluno existente. |
| Matrícula 9999 não encontrada. | Busca, edição ou remoção de matrícula que não está no índice. | Confira o número; a tabela lista os alunos. |
| Matrícula inválida: deve estar entre 1 e 999.999.999. | Matrícula fora do intervalo, vinda de arquivo ou de outra chamada à API. | Use um valor de 1 a 999999999. |
| A árvore está vazia. | Operação com índice sem alunos. | Insira ou gere alunos primeiro. |
| O nome é obrigatório. / O curso é obrigatório. | Campo em branco (ou só espaços). | Preencha o campo. |
| O nome pode ter no máximo 80 caracteres ... | Nome longo demais. | Encurte o nome (curso: 60 caracteres, mensagem "O curso pode ter no máximo 60 caracteres ..."). |
| O nome não pode ter caracteres de controle. | Texto com quebra de linha, tabulação etc. | Use só texto simples (vale também para o curso). |
| Digite t só com números, de 2 a 10. | Valor de t inválido. | Informe um inteiro de 2 a 10. |
| Digite a quantidade só com números, de 1 a 5.000. | Quantidade inválida na geração. | Informe de 1 a 5000. |
| Limite de 20.000 alunos excedido: o índice tem ... e a geração pediu .... | Geração passaria do total máximo. | Gere menos alunos ou use "Limpar tudo". |
| Limite de 20.000 alunos atingido: remova algum aluno antes de inserir outro. | O índice já tem o total máximo de alunos. | Remova algum aluno ou use "Limpar tudo". |
| Faixa inválida: o início (...) não pode ser maior que o fim (...). | Em "Buscar por faixa", De maior que Até. | Troque os valores. |
| Arquivo JSON inválido ... | Arquivo de importação quebrado, incompleto, com campo desconhecido ou tipo errado. | Carregue um arquivo salvo por este simulador. |
| Aluno nº 2: ... | Um aluno do arquivo tem dado inválido (o número é a posição no arquivo). | Corrija o item indicado ou use outro arquivo. |
| Aluno nº 3: matrícula ... repetida (já aparece no aluno nº ...). | Matrícula repetida no arquivo. | Remova a duplicata do arquivo. |
| O arquivo tem ... alunos; o máximo é 20.000. | Arquivo com alunos demais. | Use um arquivo menor. |
| Grau inválido no arquivo: deve estar entre 2 e 10. | Campo "grau" do arquivo fora do intervalo. | Corrija o grau ou use outro arquivo. |
| Arquivo grande demais: o limite é de 5 MB. | Arquivo de importação maior que 5 MB. | Use um arquivo menor. |
| Não foi possível falar com o servidor. Confira se o programa está rodando e tente de novo. | O programa foi encerrado ou a página perdeu a conexão. | Veja a janela do programa; reinicie o programa e recarregue a página. |
| Requisição de outra origem recusada. | Acesso por outro endereço que não localhost. | Use http://localhost:porta no mesmo computador. |

## 11. Perguntas frequentes

**A porta está ocupada. O que faço?** Sem a opção `-porta`, o programa tenta sozinho as portas 8081 a 8090 e mostra qual usou; abra o endereço mostrado na janela. Se você pediu uma porta com `-porta` e ela estiver ocupada, a janela mostra "Não foi possível usar a porta N: ela já está em uso ou é inválida." Escolha outra porta, por exemplo `-porta 8091`.

**A janela fechou sozinha.** Em caso de erro ao iniciar, o programa mostra a mensagem e espera a tecla Enter ("Pressione Enter para fechar."). Se ela fechar mesmo assim, abra um terminal (PowerShell ou Prompt de Comando), entre na pasta do arquivo e rode o executável por lá para ler a mensagem.

**A página não abre.** Confira se a janela do programa mostra a linha "rodando em http://localhost:...". Se não mostrar, o programa não subiu; leia a mensagem de erro. Confira também se a porta no endereço é a mesma da linha.

**Os dados sumiram ao fechar o programa.** Os dados ficam só em memória. Antes de fechar, use "Salvar índice (JSON)" e, na próxima vez, "Carregar índice (JSON)".

**Posso acessar de outro computador?** Não. Por segurança o servidor só atende em localhost.

**Por que a altura não muda depois de remover alguns alunos?** A altura só diminui quando a raiz esvazia depois de uma fusão (passo vermelho "redução").
