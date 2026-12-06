"use strict";

/* ===== Estado da página ===== */
const estadoPagina = {
  estado: null,        // último estado da árvore recebido
  eventos: [],         // eventos da última operação (no máximo LIMITE_PASSOS_LOG)
  passosOcultos: 0,    // passos além do limite, não exibidos no log
  eventoAtivo: -1,     // índice do evento selecionado no log (-1 = destaque geral)
  zoom: 1,
  pagina: 1,
  totalPaginas: 1,
  faixa: null,         // { inicio, fim } quando a tabela mostra uma faixa
  editando: false,
  acaoConfirmada: null,
  larguraBase: 300,
  alturaBase: 60,
};

const SVG_NS = "http://www.w3.org/2000/svg";
const LARGURA_MINIMA_CHAVE = 40;
const LARGURA_DIGITO = 9.5;
const MARGEM_PAGINA = 8;
const ESPACO_FOLHAS = 16;
const ESPACO_NIVEIS = 80;
const ALTURA_CAIXA = 36;
const TOPO_DESENHO = 28;
const MARGEM_DESENHO = 20;
const LIMITE_PAGINAS_DESENHADAS = 1500;
const LIMITE_LARGURA_NIVEL = 128;
const PASSOS_ZOOM = [10, 20, 30, 40, 50, 60, 70, 80, 90, 100, 125, 150, 175, 200, 225, 250, 275, 300];
const PISO_ZOOM_AUTOMATICO = 0.75;
const PISO_ZOOM_MANUAL = 0.1;
const MATRICULA_MAXIMA = 999999999;
const MAXIMO_NOME = 80;
const MAXIMO_CURSO = 60;
const LIMITE_PASSOS_LOG = 200;
const LIMITE_LINHAS_FAIXA = 500;

let larguraChave = LARGURA_MINIMA_CHAVE;
let zoomManual = false;
let pisoZoomAtual = PISO_ZOOM_AUTOMATICO;
let ocupado = false;
let desabilitadosPorOcupacao = [];
let raizId = null;
let grauAnterior = null;
let mapaPaginas = new Map();      // id da página -> { caixa, chaves: [{ valor, texto }] }
let paginasDestacadas = [];       // ids com destaque aplicado no desenho atual

function el(id) {
  return document.getElementById(id);
}

/* ===== API ===== */
async function chamarApi(metodo, url, corpo, corpoBruto) {
  const opcoes = { method: metodo, headers: {} };
  if (corpoBruto !== undefined) {
    opcoes.body = corpoBruto;
  } else if (corpo !== undefined) {
    opcoes.headers["Content-Type"] = "application/json";
    opcoes.body = JSON.stringify(corpo);
  }
  let resposta;
  try {
    resposta = await fetch(url, opcoes);
  } catch (e) {
    throw { mensagem: "Não foi possível falar com o servidor. Confira se o programa está rodando e tente de novo.", resposta: null, status: null };
  }
  let dados = null;
  try {
    dados = await resposta.json();
  } catch (e) {
    dados = null;
  }
  if (!resposta.ok || !dados || dados.ok === false) {
    const mensagem = dados && dados.mensagem ? dados.mensagem : "Erro inesperado (código " + resposta.status + "). Tente novamente.";
    throw { mensagem: mensagem, resposta: dados, status: resposta.status };
  }
  return dados;
}

/* Enquanto uma requisição está em curso, desabilita todos os controles que alteram dados
   (o zoom continua disponível). Só uma requisição roda por vez. */
function definirOcupado(valor, origem) {
  const rotuloImportar = document.querySelector('label[for="arquivo-importar"]');
  if (valor) {
    ocupado = true;
    desabilitadosPorOcupacao = Array.from(document.querySelectorAll(".painel button, #corpo-tabela button"))
      .filter(function (b) { return !b.disabled; });
    desabilitadosPorOcupacao.forEach(function (b) { b.disabled = true; });
    rotuloImportar.setAttribute("aria-disabled", "true");
    document.body.setAttribute("aria-busy", "true");
    if (origem) {
      origem.setAttribute("aria-busy", "true");
    }
  } else {
    ocupado = false;
    desabilitadosPorOcupacao.forEach(function (b) { b.disabled = false; });
    desabilitadosPorOcupacao = [];
    rotuloImportar.removeAttribute("aria-disabled");
    document.body.removeAttribute("aria-busy");
    document.querySelectorAll('[aria-busy="true"]').forEach(function (e) { e.removeAttribute("aria-busy"); });
  }
}

/* Executa uma operação que altera ou consulta a árvore: mostra aviso, log e desenho.
   opcoes: corpoBruto, origem (formulário/botão marcado como ocupado), notaLog, reiniciarZoom.
   Resolve para { dados, erro }: dados em caso de sucesso, erro (com status) em caso de falha. */
async function executarOperacaoDetalhada(metodo, url, corpo, opcoes) {
  const config = opcoes || {};
  if (ocupado) {
    const erroOcupado = { mensagem: "Aguarde a operação em andamento terminar e tente de novo.", resposta: null, status: null };
    mostrarAviso(erroOcupado.mensagem, false);
    return { dados: null, erro: erroOcupado };
  }
  definirOcupado(true, config.origem);
  try {
    const dados = await chamarApi(metodo, url, corpo, config.corpoBruto);
    if (config.reiniciarZoom) {
      zoomManual = false;
      pisoZoomAtual = PISO_ZOOM_AUTOMATICO;
    }
    aplicarResposta(dados, config.notaLog);
    mostrarAviso(dados.mensagem || "Operação concluída.", true);
    return { dados: dados, erro: null };
  } catch (erro) {
    const temEventos = erro.resposta && Array.isArray(erro.resposta.eventos) && erro.resposta.eventos.length > 0;
    if (temEventos) {
      aplicarResposta(erro.resposta);
    }
    mostrarAviso(erro.mensagem, false);
    return { dados: null, erro: erro };
  } finally {
    definirOcupado(false);
  }
}

async function executarOperacao(metodo, url, corpo, opcoes) {
  const resultado = await executarOperacaoDetalhada(metodo, url, corpo, opcoes);
  return resultado.dados;
}

function aplicarResposta(dados, notaLog) {
  const mudouEstado = Boolean(dados.estado);
  if (mudouEstado) {
    estadoPagina.estado = dados.estado;
  }
  let eventos = Array.isArray(dados.eventos) ? dados.eventos : [];
  if (eventos.length === 0 && dados.mensagem) {
    // Operações sem passos (gerar, importar, limpar, alterar t, verificar): o log mostra a própria mensagem.
    eventos = [{ tipo: "info", mensagem: (dados.mensagem || "") + (notaLog ? " " + notaLog : ""), paginas: [], chaves: [], sintetico: true }];
  }
  // Uma faixa enorme gera milhares de passos: o log mostra só os primeiros.
  estadoPagina.passosOcultos = Math.max(0, eventos.length - LIMITE_PASSOS_LOG);
  estadoPagina.eventos = eventos.slice(0, LIMITE_PASSOS_LOG);
  estadoPagina.eventoAtivo = -1;
  el("est-leituras").textContent = String(dados.leituras || 0);
  atualizarEstatisticas();
  if (mudouEstado) {
    desenharArvore();
    autoAjustarZoom();
  } else {
    aplicarDestaques();
  }
  rolarParaDestaque();
  desenharLog();
}

/* ===== Avisos ===== */
const temporizadoresAviso = { ok: null, erro: null };

function mostrarAviso(texto, sucesso) {
  const tipo = sucesso ? "ok" : "erro";
  const caixa = el(sucesso ? "aviso" : "aviso-erro");
  el(sucesso ? "aviso-texto" : "aviso-erro-texto").textContent = texto;
  caixa.hidden = false;
  clearTimeout(temporizadoresAviso[tipo]);
  temporizadoresAviso[tipo] = setTimeout(function () {
    caixa.hidden = true;
  }, sucesso ? 5000 : 8000);
}

/* ===== Confirmação (janela modal própria) ===== */
function confirmar(texto, aoConfirmar, destrutivo) {
  el("dialogo-texto").textContent = texto;
  const botaoConfirmar = el("dialogo-confirmar");
  botaoConfirmar.classList.toggle("perigo-solido", Boolean(destrutivo));
  botaoConfirmar.classList.toggle("primario", !destrutivo);
  estadoPagina.acaoConfirmada = aoConfirmar;
  el("dialogo-confirmacao").showModal();
}

function configurarDialogo() {
  const dialogo = el("dialogo-confirmacao");
  el("dialogo-cancelar").addEventListener("click", function () {
    estadoPagina.acaoConfirmada = null;
    liberarCampoGrau();
    dialogo.close();
  });
  el("dialogo-confirmar").addEventListener("click", function () {
    const acao = estadoPagina.acaoConfirmada;
    estadoPagina.acaoConfirmada = null;
    dialogo.close();
    if (acao) {
      acao();
    }
  });
  dialogo.addEventListener("cancel", function () {
    estadoPagina.acaoConfirmada = null;
    liberarCampoGrau();
  });
  dialogo.addEventListener("close", function () {
    estadoPagina.acaoConfirmada = null;
  });
}

/* ===== Estatísticas ===== */
function atualizarEstatisticas() {
  const e = estadoPagina.estado;
  if (!e) {
    return;
  }
  el("est-grau").textContent = String(e.grau);
  el("est-max").textContent = String(e.maxChaves);
  el("est-min").textContent = String(e.minChaves);
  el("est-altura").textContent = String(e.altura);
  el("est-paginas").textContent = String(e.paginas);
  el("est-quantidade").textContent = String(e.quantidade);
  if (e.grau !== grauAnterior) {
    // t mudou por uma resposta (importação, por exemplo): o campo passa a refletir o índice.
    el("campo-grau").dataset.alterado = "";
    el("campo-grau").value = String(e.grau);
  }
  grauAnterior = e.grau;
  sincronizarCampoGrau();
}

/* Devolve ao campo t o valor do índice (cancelamento ou valor igual ao do índice). */
function liberarCampoGrau() {
  el("campo-grau").dataset.alterado = "";
  sincronizarCampoGrau();
}

/* O campo t só é atualizado se o usuário não estiver mexendo nele. */
function sincronizarCampoGrau() {
  const campo = el("campo-grau");
  if (!estadoPagina.estado) {
    return;
  }
  if (campo.dataset.alterado === "sim" && campo.value === String(estadoPagina.estado.grau)) {
    campo.dataset.alterado = "";
  }
  if (document.activeElement === campo || campo.dataset.alterado === "sim") {
    return;
  }
  campo.value = String(estadoPagina.estado.grau);
}

/* ===== Leitura estrita de números ===== */
/* Aceita só dígitos (após trim) dentro do intervalo; senão avisa e devolve null. */
function lerInteiro(id, minimo, maximo, mensagem) {
  const texto = el(id).value.trim();
  if (/^\d+$/.test(texto)) {
    const numero = Number(texto);
    if (numero >= minimo && numero <= maximo) {
      return numero;
    }
  }
  mostrarAviso(mensagem, false);
  return null;
}

const MSG_MATRICULA = "Digite a matrícula só com números, de 1 a 999.999.999.";

function lerMatricula(id) {
  return lerInteiro(id, 1, MATRICULA_MAXIMA, MSG_MATRICULA);
}

function contarCaracteres(texto) {
  return Array.from(texto).length;
}

/* ===== Destaques do desenho ===== */
const PRIORIDADE_COR = { cinza: 0, verde: 1, roxo: 2, azul: 3, laranja: 4, vermelho: 5 };
const COR_DO_TIPO = {
  "leitura": "verde",
  "encontrada": "verde",
  "split": "laranja",
  "nova-raiz": "laranja",
  "emprestimo": "azul",
  "fusao": "vermelho",
  "reducao": "vermelho",
  "insercao": "roxo",
  "remocao": "roxo",
  "atualizacao": "roxo",
  "predecessor": "roxo",
  "sucessor": "roxo",
  "nao-encontrada": "cinza",
};

/* Calcula, para cada página, a cor de destaque e as chaves sublinhadas. */
function calcularDestaques() {
  const destaques = new Map();
  const eventos = estadoPagina.eventoAtivo >= 0
    ? [estadoPagina.eventos[estadoPagina.eventoAtivo]]
    : estadoPagina.eventos;
  for (const evento of eventos) {
    if (!evento) {
      continue;
    }
    const cor = COR_DO_TIPO[evento.tipo] || "cinza";
    for (const id of evento.paginas || []) {
      let item = destaques.get(id);
      if (!item) {
        item = { cor: cor, chaves: new Set() };
        destaques.set(id, item);
      } else if (PRIORIDADE_COR[cor] > PRIORIDADE_COR[item.cor]) {
        item.cor = cor;
      }
      for (const chave of evento.chaves || []) {
        item.chaves.add(chave);
      }
    }
  }
  return destaques;
}

/* Só troca classes nos elementos já desenhados; não recria o SVG. */
function rolarParaDestaque() {
  const conteiner = el("conteiner-arvore");
  let alvo = null;
  for (const id of paginasDestacadas) {
    const item = mapaPaginas.get(id);
    if (item && (alvo === null || item.y > alvo.y)) {
      alvo = item;
    }
  }
  if (alvo === null) {
    alvo = mapaPaginas.get(raizId) || null;
  }
  if (alvo === null) {
    return;
  }
  const z = estadoPagina.zoom;
  /* 16px = padding do contêiner. */
  const centroX = 16 + (alvo.x + alvo.largura / 2) * z;
  const centroY = 16 + (alvo.y + ALTURA_CAIXA / 2) * z;
  conteiner.scrollLeft = Math.max(0, centroX - conteiner.clientWidth / 2);
  conteiner.scrollTop = Math.max(0, centroY - conteiner.clientHeight / 2);
}

function aplicarDestaques() {
  for (const id of paginasDestacadas) {
    const item = mapaPaginas.get(id);
    if (!item) {
      continue;
    }
    item.caixa.setAttribute("class", "pag-caixa");
    for (const chave of item.chaves) {
      chave.texto.setAttribute("class", "pag-chave");
    }
  }
  paginasDestacadas = [];
  const destaques = calcularDestaques();
  destaques.forEach(function (destaque, id) {
    const item = mapaPaginas.get(id);
    if (!item) {
      return; // página não desenhada (árvore grande cortada)
    }
    item.caixa.setAttribute("class", "pag-caixa c-" + destaque.cor);
    for (const chave of item.chaves) {
      if (destaque.chaves.has(chave.valor)) {
        chave.texto.setAttribute("class", "pag-chave negrito");
      }
    }
    paginasDestacadas.push(id);
  });
}

/* ===== Layout da árvore ===== */
function larguraPagina(pagina) {
  return pagina.chaves.length * larguraChave + MARGEM_PAGINA;
}

function contarDescendentes(pagina) {
  let total = 0;
  for (const filho of pagina.filhos || []) {
    total += 1 + contarDescendentes(filho);
  }
  return total;
}

/* Decide até que nível desenhar: no máximo LIMITE_PAGINAS_DESENHADAS páginas no total
   e no máximo LIMITE_LARGURA_NIVEL páginas no nível mais largo (para o ajuste à tela ser legível). */
function planejarNiveis(raiz) {
  let atual = [raiz];
  let nivel = 0;
  let acumulado = 0;
  let nivelMax = 0;
  let estourou = false;
  while (atual.length > 0) {
    if (!estourou && (nivel === 0 || (acumulado + atual.length <= LIMITE_PAGINAS_DESENHADAS && atual.length <= LIMITE_LARGURA_NIVEL))) {
      acumulado += atual.length;
      nivelMax = nivel;
    } else {
      estourou = true;
    }
    const proximo = [];
    for (const pagina of atual) {
      for (const filho of pagina.filhos || []) {
        proximo.push(filho);
      }
    }
    atual = proximo;
    nivel++;
  }
  return { nivelMax: nivelMax, totalNiveis: nivel };
}

/* Posiciona os nós: folhas lado a lado; pais centralizados entre primeiro e último filho. */
function posicionar(pagina, nivel, ctx) {
  const no = { pagina: pagina, nivel: nivel, largura: larguraPagina(pagina), filhos: [], x: 0, d: 0, ocultas: 0 };
  const temFilhos = !pagina.folha && pagina.filhos && pagina.filhos.length > 0;
  const cortada = temFilhos && nivel >= ctx.nivelMax;
  if (!temFilhos || cortada) {
    if (cortada) {
      no.ocultas = contarDescendentes(pagina);
    }
    no.x = ctx.proximoX;
    ctx.proximoX += no.largura + ESPACO_FOLHAS;
  } else {
    for (const filho of pagina.filhos) {
      no.filhos.push(posicionar(filho, nivel + 1, ctx));
    }
    const primeiro = no.filhos[0];
    const ultimo = no.filhos[no.filhos.length - 1];
    const centro = (primeiro.x + primeiro.largura / 2 + ultimo.x + ultimo.largura / 2) / 2;
    no.x = centro - no.largura / 2;
  }
  ctx.maxNivel = Math.max(ctx.maxNivel, nivel);
  return no;
}

/* Evita sobreposição entre páginas vizinhas do mesmo nível em tempo linear.
   Cada nível, de baixo para cima, guarda a borda direita do nó anterior e um deslocamento
   acumulado; o deslocamento de um nó vale para toda a sua subárvore (campo d) e só é somado
   aos descendentes no fim. */
function evitarSobreposicao(raiz) {
  const niveis = [];
  (function coletar(no) {
    (niveis[no.nivel] = niveis[no.nivel] || []).push(no);
    no.filhos.forEach(coletar);
  })(raiz);
  for (let n = niveis.length - 1; n >= 0; n--) {
    let acumulado = 0;
    let borda = -Infinity;
    for (const no of niveis[n]) {
      if (no.filhos.length > 0) {
        const p = no.filhos[0];
        const u = no.filhos[no.filhos.length - 1];
        no.x = (p.x + p.largura / 2 + u.x + u.largura / 2) / 2 - no.largura / 2;
      }
      no.x += acumulado;
      const falta = borda + ESPACO_FOLHAS - no.x;
      if (falta > 0) {
        no.x += falta;
        acumulado += falta;
      }
      no.d = acumulado;
      borda = no.x + no.largura;
    }
  }
  (function finalizar(no, soma) {
    no.x += soma;
    for (const filho of no.filhos) {
      finalizar(filho, soma + no.d);
    }
  })(raiz, 0);
}

function criarSvg(nome, atributos) {
  const elemento = document.createElementNS(SVG_NS, nome);
  for (const chave in atributos) {
    elemento.setAttribute(chave, String(atributos[chave]));
  }
  return elemento;
}

function mostrarMensagemArvore(texto, comBotao) {
  el("svg-arvore").setAttribute("hidden", "");
  el("svg-arvore").replaceChildren();
  mapaPaginas = new Map();
  paginasDestacadas = [];
  el("arvore-mensagem-texto").textContent = texto;
  el("botao-recarregar").hidden = !comBotao;
  el("arvore-mensagem").hidden = false;
  el("aviso-arvore-grande").hidden = true;
  el("aviso-zoom").hidden = true;
}

function desenharArvore() {
  const svg = el("svg-arvore");
  svg.replaceChildren();
  mapaPaginas = new Map();
  paginasDestacadas = [];
  const estado = estadoPagina.estado;
  if (!estado || estado.quantidade === 0 || !estado.arvore) {
    mostrarMensagemArvore("A árvore está vazia. Insira um aluno ou gere alunos fictícios no painel ao lado.", false);
    return;
  }
  svg.removeAttribute("hidden");
  el("arvore-mensagem").hidden = true;

  let maiorChave = 0;
  (function varrer(pagina) {
    for (const chave of pagina.chaves) {
      maiorChave = Math.max(maiorChave, String(chave).length);
    }
    (pagina.filhos || []).forEach(varrer);
  })(estado.arvore);
  larguraChave = Math.max(LARGURA_MINIMA_CHAVE, Math.ceil(maiorChave * LARGURA_DIGITO + 16));

  const plano = planejarNiveis(estado.arvore);
  const cortou = plano.nivelMax < plano.totalNiveis - 1;
  const aviso = el("aviso-arvore-grande");
  aviso.hidden = !cortou;
  el("aviso-zoom").hidden = cortou || !(estado.quantidade > 300);
  raizId = estado.arvore.id;
  if (cortou) {
    aviso.textContent = "Árvore grande: mostrando os " + (plano.nivelMax + 1) + " primeiros níveis de " + plano.totalNiveis +
      ". Use a busca para ver o caminho até uma matrícula.";
  }

  const ctx = { proximoX: MARGEM_DESENHO, maxNivel: 0, nivelMax: cortou ? plano.nivelMax : Infinity };
  const raiz = posicionar(estado.arvore, 0, ctx);
  evitarSobreposicao(raiz);

  let larguraTotal = 0;
  (function medir(no) {
    larguraTotal = Math.max(larguraTotal, no.x + no.largura);
    no.filhos.forEach(medir);
  })(raiz);
  larguraTotal += MARGEM_DESENHO;
  const alturaTotal = TOPO_DESENHO + ctx.maxNivel * ESPACO_NIVEIS + ALTURA_CAIXA + MARGEM_DESENHO + (cortou ? 18 : 0);

  estadoPagina.larguraBase = larguraTotal;
  estadoPagina.alturaBase = alturaTotal;
  svg.setAttribute("viewBox", "0 0 " + larguraTotal + " " + alturaTotal);

  const camadaArestas = criarSvg("g", {});
  const camadaPaginas = criarSvg("g", {});
  svg.appendChild(camadaArestas);
  svg.appendChild(camadaPaginas);

  (function desenhar(no) {
    const y = TOPO_DESENHO + no.nivel * ESPACO_NIVEIS;
    no.filhos.forEach(function (filho, i) {
      const xOrigem = no.x + MARGEM_PAGINA / 2 + i * larguraChave;
      const xDestino = filho.x + filho.largura / 2;
      const yFilho = TOPO_DESENHO + filho.nivel * ESPACO_NIVEIS;
      camadaArestas.appendChild(criarSvg("line", {
        x1: xOrigem, y1: y + ALTURA_CAIXA, x2: xDestino, y2: yFilho, class: "aresta",
      }));
      desenhar(filho);
    });
    camadaPaginas.appendChild(desenharPagina(no, y));
  })(raiz);

  aplicarDestaques();
  aplicarZoom();
}

function desenharPagina(no, y) {
  const grupo = criarSvg("g", {});
  const caixa = criarSvg("rect", {
    x: no.x, y: y, width: no.largura, height: ALTURA_CAIXA, rx: 8, class: "pag-caixa",
  });
  grupo.appendChild(caixa);
  const rotulo = criarSvg("text", { x: no.x + no.largura / 2, y: y - 6, class: "pag-rotulo" });
  rotulo.textContent = "P" + no.pagina.id;
  grupo.appendChild(rotulo);
  const chaves = [];
  no.pagina.chaves.forEach(function (chave, i) {
    const xCelula = no.x + MARGEM_PAGINA / 2 + i * larguraChave;
    if (i > 0) {
      grupo.appendChild(criarSvg("line", {
        x1: xCelula, y1: y, x2: xCelula, y2: y + ALTURA_CAIXA, class: "pag-divisor",
      }));
    }
    const texto = criarSvg("text", {
      x: xCelula + larguraChave / 2, y: y + ALTURA_CAIXA / 2, class: "pag-chave",
    });
    texto.textContent = String(chave);
    grupo.appendChild(texto);
    chaves.push({ valor: chave, texto: texto });
  });
  if (no.ocultas > 0) {
    const marcador = criarSvg("text", { x: no.x + no.largura / 2, y: y + ALTURA_CAIXA + 14, class: "pag-rotulo" });
    marcador.textContent = "+" + no.ocultas + (no.ocultas === 1 ? " página" : " páginas");
    grupo.appendChild(marcador);
  }
  mapaPaginas.set(no.pagina.id, { caixa: caixa, chaves: chaves, x: no.x, y: y, largura: no.largura });
  return grupo;
}

/* ===== Zoom ===== */
function aplicarZoom() {
  const svg = el("svg-arvore");
  const largura = estadoPagina.larguraBase || 300;
  const altura = estadoPagina.alturaBase || 60;
  svg.setAttribute("width", String(Math.round(largura * estadoPagina.zoom)));
  svg.setAttribute("height", String(Math.round(altura * estadoPagina.zoom)));
  el("zoom-valor").textContent = Math.round(estadoPagina.zoom * 100) + "%";
}

function mudarZoom(passo) {
  zoomManual = true;
  const atual = Math.round(estadoPagina.zoom * 100);
  let novo = atual;
  if (passo > 0) {
    novo = PASSOS_ZOOM.find(function (p) { return p > atual; }) || PASSOS_ZOOM[PASSOS_ZOOM.length - 1];
  } else {
    const menores = PASSOS_ZOOM.filter(function (p) { return p < atual; });
    novo = menores.length > 0 ? menores[menores.length - 1] : PASSOS_ZOOM[0];
  }
  estadoPagina.zoom = novo / 100;
  aplicarZoom();
}

function larguraDisponivel() {
  /* O contêiner reserva a barra de rolagem (scrollbar-gutter); desconta o padding de 16px de cada lado. */
  return el("conteiner-arvore").clientWidth - 34;
}

function arvoreVazia() {
  return !estadoPagina.estado || estadoPagina.estado.quantidade === 0;
}

function ajustarZoom() {
  zoomManual = false;
  pisoZoomAtual = PISO_ZOOM_MANUAL;
  if (arvoreVazia()) {
    estadoPagina.zoom = 1;
  } else {
    const razao = larguraDisponivel() / (estadoPagina.larguraBase || 300);
    estadoPagina.zoom = Math.min(3, Math.max(PISO_ZOOM_MANUAL, razao));
  }
  aplicarZoom();
}

/* Após uma operação: se o desenho não cabe, ajusta (mínimo 75%), salvo zoom manual. */
function autoAjustarZoom() {
  if (zoomManual) {
    return;
  }
  pisoZoomAtual = PISO_ZOOM_AUTOMATICO;
  if (arvoreVazia()) {
    estadoPagina.zoom = 1;
  } else {
    const razao = larguraDisponivel() / (estadoPagina.larguraBase || 300);
    estadoPagina.zoom = Math.min(1, Math.max(PISO_ZOOM_AUTOMATICO, razao));
  }
  aplicarZoom();
}

/* Ao redimensionar a janela: refaz o ajuste, se o usuário não mexeu no zoom. */
function reajustarAoRedimensionar() {
  if (zoomManual || arvoreVazia()) {
    return;
  }
  const razao = larguraDisponivel() / (estadoPagina.larguraBase || 300);
  estadoPagina.zoom = Math.min(pisoZoomAtual === PISO_ZOOM_MANUAL ? 3 : 1, Math.max(pisoZoomAtual, razao));
  aplicarZoom();
}

/* ===== Log ===== */
function desenharLog() {
  const lista = el("log");
  lista.replaceChildren();
  el("log-vazio").hidden = estadoPagina.eventos.length > 0;
  estadoPagina.eventos.forEach(function (evento, i) {
    const item = document.createElement("li");
    item.className = "t-" + evento.tipo;
    item.textContent = evento.mensagem;
    if (!evento.sintetico) {
      item.tabIndex = 0;
      item.setAttribute("role", "button");
      item.setAttribute("aria-pressed", "false");
      item.addEventListener("click", function () {
        alternarEvento(i);
      });
      item.addEventListener("keydown", function (e) {
        if (e.key === "Enter" || e.key === " ") {
          e.preventDefault();
          alternarEvento(i);
        }
      });
    }
    lista.appendChild(item);
  });
  if (estadoPagina.passosOcultos > 0) {
    const resto = document.createElement("li");
    resto.className = "t-info";
    resto.textContent = "… e mais " + formatarMilhar(estadoPagina.passosOcultos) + " passos não exibidos.";
    lista.appendChild(resto);
  }
}

function alternarEvento(indice) {
  estadoPagina.eventoAtivo = estadoPagina.eventoAtivo === indice ? -1 : indice;
  Array.from(el("log").children).forEach(function (item, i) {
    const ativo = i === estadoPagina.eventoAtivo;
    item.classList.toggle("ativo", ativo);
    if (item.hasAttribute("aria-pressed")) {
      item.setAttribute("aria-pressed", ativo ? "true" : "false");
    }
  });
  aplicarDestaques();
  rolarParaDestaque();
}

/* ===== Tabela ===== */
function formatarMilhar(n) {
  return String(n).replace(/\B(?=(\d{3})+(?!\d))/g, ".");
}

/* Mostra no máximo `limite` alunos; se houver mais, avisa quantos são no total. */
function desenharTabela(alunos, limite) {
  const corpo = el("corpo-tabela");
  corpo.replaceChildren();
  el("tabela-vazia").hidden = alunos.length > 0;
  const nota = el("nota-faixa");
  const total = alunos.length;
  if (limite !== undefined && total > limite) {
    nota.textContent = "Mostrando " + formatarMilhar(limite) + " de " + formatarMilhar(total) +
      " alunos da faixa. Refine a faixa para ver os demais.";
    nota.hidden = false;
    alunos = alunos.slice(0, limite);
  } else {
    nota.hidden = true;
  }
  for (const aluno of alunos) {
    const linha = document.createElement("tr");
    for (const valor of [aluno.matricula, aluno.nome, aluno.curso]) {
      const celula = document.createElement("td");
      celula.textContent = String(valor);
      linha.appendChild(celula);
    }
    const acoes = document.createElement("td");
    acoes.className = "acoes";
    const editar = document.createElement("button");
    editar.type = "button";
    editar.textContent = "Editar";
    editar.setAttribute("aria-label", "Editar aluno " + aluno.matricula);
    editar.addEventListener("click", function () {
      iniciarEdicao(aluno);
    });
    const remover = document.createElement("button");
    remover.type = "button";
    remover.className = "perigo";
    remover.textContent = "Remover";
    remover.setAttribute("aria-label", "Remover aluno " + aluno.matricula);
    remover.addEventListener("click", function () {
      removerAluno(aluno.matricula, remover);
    });
    acoes.append(editar, remover);
    linha.appendChild(acoes);
    corpo.appendChild(linha);
  }
}

function atualizarPaginacao() {
  const emFaixa = estadoPagina.faixa !== null;
  el("paginacao").hidden = emFaixa;
  el("selo-faixa").hidden = !emFaixa;
  el("botao-voltar-listagem").hidden = !emFaixa;
  if (emFaixa) {
    el("selo-faixa").textContent = "Resultado da faixa de " + estadoPagina.faixa.inicio + " a " + estadoPagina.faixa.fim;
    return;
  }
  el("pagina-texto").textContent = "Página " + estadoPagina.pagina + " de " + estadoPagina.totalPaginas;
  const primeira = estadoPagina.pagina <= 1;
  const ultima = estadoPagina.pagina >= estadoPagina.totalPaginas;
  el("pagina-anterior").disabled = primeira;
  el("pagina-anterior").title = primeira ? "Você já está na primeira página." : "";
  el("pagina-proxima").disabled = ultima;
  el("pagina-proxima").title = ultima ? "Você já está na última página." : "";
}

async function carregarListagem(pagina) {
  estadoPagina.faixa = null;
  try {
    const dados = await chamarApi("GET", "/api/alunos?pagina=" + pagina);
    estadoPagina.pagina = dados.pagina || 1;
    estadoPagina.totalPaginas = dados.totalPaginas || 1;
    desenharTabela(dados.alunos || []);
  } catch (erro) {
    mostrarAviso(erro.mensagem, false);
  }
  atualizarPaginacao();
}

/* Refaz a faixa mostrada (sem mexer no log); se falhar, volta à listagem. */
async function recarregarFaixa() {
  const faixa = estadoPagina.faixa;
  try {
    const dados = await chamarApi("GET", "/api/faixa?inicio=" + faixa.inicio + "&fim=" + faixa.fim);
    desenharTabela(dados.alunos || [], LIMITE_LINHAS_FAIXA);
    atualizarPaginacao();
  } catch (erro) {
    mostrarAviso("Não foi possível refazer a busca por faixa. Mostrando a listagem completa.", false);
    await carregarListagem(estadoPagina.pagina);
  }
}

async function aposAlteracao() {
  if (estadoPagina.faixa !== null) {
    await recarregarFaixa();
  } else {
    await carregarListagem(estadoPagina.pagina);
  }
}

/* ===== Formulários ===== */
function iniciarEdicao(aluno) {
  estadoPagina.editando = true;
  el("titulo-form").textContent = "Editar aluno";
  el("campo-matricula").value = String(aluno.matricula);
  el("campo-matricula").readOnly = true;
  el("campo-nome").value = aluno.nome;
  el("campo-curso").value = aluno.curso;
  el("botao-salvar").textContent = "Salvar alterações";
  el("botao-cancelar-edicao").hidden = false;
  el("form-aluno").closest("details").open = true;
  el("campo-nome").focus();
}

function encerrarEdicao() {
  estadoPagina.editando = false;
  el("titulo-form").textContent = "Inserir aluno";
  el("form-aluno").reset();
  el("campo-matricula").readOnly = false;
  el("botao-salvar").textContent = "Inserir aluno";
  el("botao-cancelar-edicao").hidden = true;
}

/* Cancela o modo edição se o aluno removido é o que está sendo editado. */
function cancelarEdicaoSeRemovido(matricula) {
  if (estadoPagina.editando && el("campo-matricula").value === String(matricula)) {
    encerrarEdicao();
  }
}

async function enviarFormularioAluno(evento) {
  evento.preventDefault();
  const matricula = lerMatricula("campo-matricula");
  if (matricula === null) {
    return;
  }
  const nome = el("campo-nome").value;
  const curso = el("campo-curso").value;
  const tamanhoNome = contarCaracteres(nome.trim());
  const tamanhoCurso = contarCaracteres(curso.trim());
  if (tamanhoNome > MAXIMO_NOME) {
    mostrarAviso("O nome pode ter no máximo " + MAXIMO_NOME + " caracteres (agora tem " + tamanhoNome + "). Encurte o nome e tente de novo.", false);
    return;
  }
  if (tamanhoCurso > MAXIMO_CURSO) {
    mostrarAviso("O curso pode ter no máximo " + MAXIMO_CURSO + " caracteres (agora tem " + tamanhoCurso + "). Encurte o curso e tente de novo.", false);
    return;
  }
  const aluno = { nome: nome, curso: curso };
  const origem = el("form-aluno");
  let dados;
  if (estadoPagina.editando) {
    dados = await executarOperacao("PUT", "/api/alunos/" + matricula, aluno, { origem: origem });
  } else {
    aluno.matricula = matricula;
    dados = await executarOperacao("POST", "/api/alunos", aluno, { origem: origem });
  }
  if (dados) {
    encerrarEdicao();
    await aposAlteracao();
  }
}

async function removerAluno(matricula, botao) {
  const dados = await executarOperacao("DELETE", "/api/alunos/" + matricula, undefined, { origem: botao });
  if (dados) {
    cancelarEdicaoSeRemovido(matricula);
    await aposAlteracao();
  }
}

async function enviarBusca(evento) {
  evento.preventDefault();
  const caixa = el("resultado-busca");
  el("form-busca").closest("details").open = true;
  const matricula = lerMatricula("campo-busca");
  if (matricula === null) {
    return;
  }
  const resultado = await executarOperacaoDetalhada("GET", "/api/alunos/" + matricula, undefined, { origem: el("form-busca") });
  const dados = resultado.dados;
  const erro = resultado.erro;
  caixa.hidden = false;
  caixa.replaceChildren();
  if (dados && dados.aluno) {
    caixa.textContent = "Matrícula " + dados.aluno.matricula + ": " + dados.aluno.nome + ", curso " + dados.aluno.curso + ".";
  } else if (erro && erro.status === 404) {
    caixa.textContent = "Matrícula " + matricula + " não encontrada.";
  } else {
    caixa.textContent = erro ? erro.mensagem : "Não foi possível buscar a matrícula " + matricula + ".";
  }
}

async function enviarRemocao(evento) {
  evento.preventDefault();
  const matricula = lerMatricula("campo-remocao");
  if (matricula === null) {
    return;
  }
  const dados = await executarOperacao("DELETE", "/api/alunos/" + matricula, undefined, { origem: el("form-remocao") });
  if (dados) {
    el("form-remocao").reset();
    cancelarEdicaoSeRemovido(matricula);
    await aposAlteracao();
  }
}

async function enviarFaixa(evento) {
  evento.preventDefault();
  const inicio = lerMatricula("campo-faixa-inicio");
  const fim = inicio === null ? null : lerMatricula("campo-faixa-fim");
  if (inicio === null || fim === null) {
    return;
  }
  const dados = await executarOperacao("GET", "/api/faixa?inicio=" + inicio + "&fim=" + fim, undefined, { origem: el("form-faixa") });
  if (dados) {
    estadoPagina.faixa = { inicio: inicio, fim: fim };
    desenharTabela(dados.alunos || [], LIMITE_LINHAS_FAIXA);
    atualizarPaginacao();
  }
}

function enviarGrau(evento) {
  evento.preventDefault();
  const grau = lerInteiro("campo-grau", 2, 10, "Digite t só com números, de 2 a 10.");
  if (grau === null) {
    return;
  }
  confirmar("Reconstruir o índice com t=" + grau + "? Os números das páginas vão mudar.", async function () {
    el("campo-grau").dataset.alterado = "";
    const dados = await executarOperacao("POST", "/api/grau", { grau: grau }, { origem: el("form-grau"), reiniciarZoom: true });
    if (dados) {
      await aposAlteracao();
    } else if (estadoPagina.estado) {
      el("campo-grau").value = String(estadoPagina.estado.grau);
    }
  });
}

async function enviarGerar(evento) {
  evento.preventDefault();
  const quantidade = lerInteiro("campo-gerar-quantidade", 1, 5000, "Digite a quantidade só com números, de 1 a 5.000.");
  if (quantidade === null) {
    return;
  }
  const modo = el("campo-gerar-modo").value;
  const dados = await executarOperacao("POST", "/api/gerar", { quantidade: quantidade, modo: modo }, {
    origem: el("form-gerar"),
    notaLog: "Os passos de cada inserção não são listados.",
  });
  if (dados) {
    await aposAlteracao();
  }
}

async function verificar() {
  await executarOperacao("POST", "/api/verificar", undefined, { origem: el("botao-verificar") });
}

function limpar() {
  confirmar("Apagar todos os alunos do índice?", async function () {
    const dados = await executarOperacao("POST", "/api/limpar", undefined, { origem: el("botao-limpar"), reiniciarZoom: true });
    if (dados) {
      encerrarEdicao();
      estadoPagina.pagina = 1;
      estadoPagina.faixa = null;
      await aposAlteracao();
    }
  }, true);
}

function importar(evento) {
  const entrada = evento.target;
  const arquivo = entrada.files && entrada.files[0];
  if (!arquivo) {
    return;
  }
  const leitor = new FileReader();
  leitor.onload = function () {
    const conteudo = String(leitor.result);
    confirmar("Substituir o índice atual pelo arquivo?", async function () {
      const dados = await executarOperacao("POST", "/api/importar", undefined, { corpoBruto: conteudo, reiniciarZoom: true });
      if (dados) {
        encerrarEdicao();
        estadoPagina.pagina = 1;
        estadoPagina.faixa = null;
        await aposAlteracao();
      }
    }, true);
  };
  leitor.onerror = function () {
    mostrarAviso("Não foi possível ler o arquivo selecionado. Escolha um arquivo JSON salvo por este simulador.", false);
  };
  leitor.readAsText(arquivo);
  entrada.value = "";
}

/* ===== Tema claro/escuro ===== */
function sincronizarCorDoNavegador() {
  const cor = getComputedStyle(document.documentElement).getPropertyValue("--fundo").trim();
  document.querySelectorAll('meta[name="theme-color"]').forEach(function (meta) {
    meta.setAttribute("content", cor);
  });
}

function alternarTema() {
  const atual = document.documentElement.getAttribute("data-tema");
  const novo = atual === "escuro" ? "claro" : "escuro";
  document.documentElement.setAttribute("data-tema", novo);
  try {
    localStorage.setItem("tema", novo);
  } catch (e) {
    /* armazenamento indisponível: o tema vale só nesta visita */
  }
  sincronizarCorDoNavegador();
}

/* ===== Inicialização ===== */
async function carregarInicial() {
  try {
    const dados = await chamarApi("GET", "/api/estado");
    estadoPagina.estado = dados.estado;
    atualizarEstatisticas();
    desenharArvore();
    autoAjustarZoom();
    rolarParaDestaque();
    desenharLog();
  } catch (erro) {
    mostrarAviso(erro.mensagem, false);
    mostrarMensagemArvore("Não foi possível falar com o servidor. Confira se o programa está rodando e tente de novo.", true);
  }
  await carregarListagem(1);
}

async function iniciar() {
  configurarDialogo();
  sincronizarCorDoNavegador();
  el("botao-tema").addEventListener("click", alternarTema);
  const escuroDoSistema = window.matchMedia("(prefers-color-scheme: dark)");
  escuroDoSistema.addEventListener("change", function (e) {
    let escolhido = null;
    try {
      escolhido = localStorage.getItem("tema");
    } catch (erro) {
      escolhido = null;
    }
    // Valores antigos ("light"/"dark") guardados por versões anteriores também valem como escolha.
    if (escolhido !== "claro" && escolhido !== "escuro" && escolhido !== "light" && escolhido !== "dark") {
      document.documentElement.setAttribute("data-tema", e.matches ? "escuro" : "claro");
      sincronizarCorDoNavegador();
    }
  });
  el("form-aluno").addEventListener("submit", enviarFormularioAluno);
  el("botao-cancelar-edicao").addEventListener("click", encerrarEdicao);
  el("form-busca").addEventListener("submit", enviarBusca);
  el("form-remocao").addEventListener("submit", enviarRemocao);
  el("form-faixa").addEventListener("submit", enviarFaixa);
  el("form-grau").addEventListener("submit", enviarGrau);
  el("campo-grau").addEventListener("blur", sincronizarCampoGrau);
  el("campo-grau").addEventListener("input", function () {
    el("campo-grau").dataset.alterado = "sim";
  });
  el("form-gerar").addEventListener("submit", enviarGerar);
  el("botao-verificar").addEventListener("click", verificar);
  el("botao-limpar").addEventListener("click", limpar);
  el("arquivo-importar").addEventListener("change", importar);
  const rotuloImportar = document.querySelector('label[for="arquivo-importar"]');
  rotuloImportar.addEventListener("click", function (e) {
    if (ocupado) {
      e.preventDefault();
    }
  });
  rotuloImportar.addEventListener("keydown", function (e) {
    if (e.key === "Enter" || e.key === " ") {
      e.preventDefault();
      if (!ocupado) {
        el("arquivo-importar").click();
      }
    }
  });
  el("aviso-fechar").addEventListener("click", function () {
    el("aviso-erro").hidden = true;
  });
  el("zoom-menos").addEventListener("click", function () { mudarZoom(-1); });
  el("zoom-mais").addEventListener("click", function () { mudarZoom(1); });
  el("zoom-ajustar").addEventListener("click", function () {
    ajustarZoom();
    rolarParaDestaque();
  });
  el("botao-recarregar").addEventListener("click", carregarInicial);
  el("pagina-anterior").addEventListener("click", function () { carregarListagem(estadoPagina.pagina - 1); });
  el("pagina-proxima").addEventListener("click", function () { carregarListagem(estadoPagina.pagina + 1); });
  el("botao-voltar-listagem").addEventListener("click", function () { carregarListagem(estadoPagina.pagina); });

  let temporizadorRedimensionar = null;
  window.addEventListener("resize", function () {
    clearTimeout(temporizadorRedimensionar);
    temporizadorRedimensionar = setTimeout(reajustarAoRedimensionar, 200);
  });

  await carregarInicial();
}

iniciar();
