# Referências bibliográficas

Fontes que fundamentam a Árvore B implementada em `internal/arvoreb` e o enquadramento do projeto como simulador de índice de banco de dados. A implementação segue a formulação de grau mínimo t de Cormen et al., que corresponde a uma árvore de ordem m = 2t na definição de Knuth.

BAYER, R.; McCREIGHT, E. Organization and maintenance of large ordered indexes. **Acta Informatica**, v. 1, n. 3, p. 173-189, 1972. DOI: 10.1007/BF00288683.
Artigo original da Árvore B: sustenta a ideia de índice paginado e balanceado, com inserção por divisão e remoção por redistribuição ou concatenação. O artigo define o parâmetro k como o mínimo de chaves por página, convenção diferente da usada no código (de t-1 a 2t-1 chaves).

COMER, D. The ubiquitous B-tree. **ACM Computing Surveys**, v. 11, n. 2, p. 123-137, jun. 1979. DOI: 10.1145/356770.356776.
Panorama das variantes (B*, B+) e do uso em índices de arquivos e bancos. Sustenta o enquadramento "índice em páginas" e a distinção entre Árvore B (este projeto) e B+ (usada na prática).

CORMEN, T. H.; LEISERSON, C. E.; RIVEST, R. L.; STEIN, C. **Introduction to algorithms**. 2. ed. Cambridge: MIT Press, 2001. Cap. 18 (B-Trees), p. 434-454. ISBN 0-262-03293-7.
Referência principal do código: definição com grau mínimo t, busca, divisão de página (split) preventiva na inserção, remoção em passada única (empréstimo e fusão) e o limite de altura h <= log_t((n+1)/2).

KNUTH, D. E. **The art of computer programming, vol. 3: sorting and searching**. 2. ed. Reading: Addison-Wesley, 1998. Seção 6.2.4 (Multiway trees), p. 481-491. ISBN 0-201-89685-0.
Define a ordem m como o número máximo de filhos de um nó. Explica a diferença entre "ordem m" e "grau mínimo t": a árvore de grau mínimo t equivale à ordem m = 2t.

ORACLE. **MySQL 8.0 reference manual**: the physical structure of an InnoDB index. Disponível em: https://dev.mysql.com/doc/refman/8.0/en/innodb-physical-structure.html. Acesso em: 4 dez. 2026.
Os índices InnoDB são B-trees com registros nas páginas folha, página padrão de 16 KB e contração de páginas abaixo de MERGE_THRESHOLD (50% por padrão). Sustenta o modelo de índice em páginas e a analogia com a fusão.

POSTGRESQL GLOBAL DEVELOPMENT GROUP. **PostgreSQL documentation**: B-Tree indexes (seção 65.1). Disponível em: https://www.postgresql.org/docs/current/btree.html. Acesso em: 4 dez. 2026.
O índice btree do PostgreSQL é multinível, de páginas folha e internas; só as folhas apontam para linhas da tabela, e as divisões de página podem chegar à raiz. Sustenta o termo "página" e a ressalva de que bancos reais usam variantes B+.

## Uso das referências no projeto

| Aspecto do projeto | Referências |
|---|---|
| Definição (grau mínimo t, 2t-1 chaves, t-1 mínimo, k+1 filhos, folhas no mesmo nível) | Cormen et al. |
| Diferença entre ordem m e grau mínimo t | Knuth; Bayer e McCreight; Cormen et al. |
| Busca, divisão preventiva, remoção em passada única | Cormen et al. |
| Complexidade: O(log_t n) páginas; O(t log_t n) de CPU | Cormen et al.; Comer |
| Índice de banco em páginas, ressalva Árvore B x B+ | Comer; PostgreSQL; MySQL (InnoDB) |
