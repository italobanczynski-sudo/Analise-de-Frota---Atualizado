'use strict';

let eu = null;
const $ = (id) => document.getElementById(id);

// ---------- início: quem está logado ----------
(async function iniciar() {
  try {
    eu = await api('GET', '/api/v1/auth/eu');
  } catch (e) {
    location.replace('/');
    return;
  }
  $('avatar').textContent = iniciais(eu.nome);
  $('quem-nome').textContent = eu.nome;
  $('quem-papel').textContent = PAPEIS[eu.papel] || eu.papel;
  $('aba-usuarios').hidden = eu.papel !== 'admin';
  iniciarCadastro();
  abrirAba(location.hash === '#usuarios' && eu.papel === 'admin' ? 'usuarios' : 'clientes');
})();

$('sair').addEventListener('click', async () => {
  try { await api('POST', '/api/v1/auth/sair'); } catch (e) { /* sai mesmo assim */ }
  location.replace('/');
});

// ---------- abas ----------
function abrirAba(nome) {
  ['clientes', 'usuarios'].forEach((n) => {
    $('aba-' + n).setAttribute('aria-selected', String(n === nome));
    $('sec-' + n).hidden = n !== nome;
  });
  history.replaceState(null, '', nome === 'usuarios' ? '#usuarios' : location.pathname);
  if (nome === 'clientes') carregarClientes();
  else carregarUsuarios();
}
window.addEventListener('hashchange', () => { if (eu) abrirAba(location.hash === '#usuarios' && eu.papel === 'admin' ? 'usuarios' : 'clientes'); });
$('aba-clientes').addEventListener('click', () => abrirAba('clientes'));
$('aba-usuarios').addEventListener('click', () => abrirAba('usuarios'));

// ---------- clientes ----------
const SITUACAO = {
  ok: ['Em dia', 'selo-ok'],
  rodando: ['Buscando…', 'selo-atencao'],
  erro: ['Com erro', 'selo-erro'],
  // a API Gobrax pediu uma pausa: o que veio está salvo e o servidor tenta de novo sozinho
  aguardando: ['Aguardando a API', 'selo-atencao'],
  nunca: ['Nunca buscado', 'selo-neutro'],
};
// estados de cada item do checklist de implantação (o servidor decide; aqui só o desenho)
const MARCA = { ok: '✓', andamento: '…', pendente: '!', erro: '×', bloqueado: '–' };
const ROTULO_ESTADO = { ok: 'feito', andamento: 'em andamento', pendente: 'pendente', erro: 'com erro', bloqueado: 'aguardando item anterior' };
// estados do preço do diesel (os mesmos do painel); "br" é a média Brasil, o padrão
const UFS = [['br', 'Média Brasil'], ['ac', 'Acre'], ['al', 'Alagoas'], ['ap', 'Amapá'], ['am', 'Amazonas'], ['ba', 'Bahia'],
  ['ce', 'Ceará'], ['df', 'Distrito Federal'], ['es', 'Espírito Santo'], ['go', 'Goiás'], ['ma', 'Maranhão'], ['mt', 'Mato Grosso'],
  ['ms', 'Mato Grosso do Sul'], ['mg', 'Minas Gerais'], ['pa', 'Pará'], ['pb', 'Paraíba'], ['pr', 'Paraná'], ['pe', 'Pernambuco'],
  ['pi', 'Piauí'], ['rj', 'Rio de Janeiro'], ['rn', 'Rio Grande do Norte'], ['rs', 'Rio Grande do Sul'], ['ro', 'Rondônia'],
  ['rr', 'Roraima'], ['sc', 'Santa Catarina'], ['sp', 'São Paulo'], ['se', 'Sergipe'], ['to', 'Tocantins']];

let espera = null;
// depois de "Buscar agora", a lista se atualiza por alguns segundos mesmo que a busca ainda não apareça como rodando
let releituras = 0;
let clientes = [];
const implantacao = {};      // id do cliente → checklist
let aberto = null;           // id do cliente com o checklist aberto
let formAberto = null;       // formulário aberto dentro do checklist: 'token' ou 'premissas'
let esperaChecklist = null;
let rodandoAntes = new Set(); // clientes que estavam buscando na leitura anterior (ao terminar, o checklist é relido)

const podeEditar = () => eu.papel === 'admin' || eu.papel === 'colaborador';

async function carregarClientes() {
  try {
    clientes = await api('GET', '/api/v1/clientes');
  } catch (e) {
    $('lista-clientes').replaceChildren(el('tr', {}, el('td', { colspan: 6, class: 'vazio', text: e.message })));
    return;
  }
  const rodando = new Set(clientes.filter((c) => c.coleta && c.coleta.situacao === 'rodando').map((c) => c.id));
  // checklist: na primeira leitura e quando alguma busca termina (a busca muda primeira busca, histórico e motoristas)
  const terminou = [...rodandoAntes].some((id) => !rodando.has(id));
  if (!Object.keys(implantacao).length || terminou) carregarImplantacao();
  rodandoAntes = rodando;
  desenharClientes();
  // enquanto alguma busca roda, atualiza a lista a cada 5 s
  clearTimeout(espera);
  if (releituras > 0) releituras--;
  if ((rodando.size || releituras > 0) && !$('sec-clientes').hidden) espera = setTimeout(carregarClientes, rodando.size ? 5000 : 1500);
}

async function carregarImplantacao() {
  try {
    (await api('GET', '/api/v1/clientes/implantacao')).forEach((r) => { implantacao[r.cliente_id] = r; });
  } catch (e) {
    return; // a lista funciona sem o checklist; o erro aparece ao abrir o checklist do cliente
  }
  desenharClientes();
}

// o checklist aberto se relê sozinho enquanto algo está andando (busca, histórico chegando)
async function lerChecklist(id) {
  clearTimeout(esperaChecklist);
  try {
    implantacao[id] = await api('GET', '/api/v1/clientes/' + id + '/implantacao');
  } catch (e) {
    implantacao[id] = { erro: e.message };
  }
  desenharClientes();
  const r = implantacao[id];
  if (aberto === id && r && r.itens && r.itens.some((it) => it.estado === 'andamento') && !$('sec-clientes').hidden) {
    esperaChecklist = setTimeout(() => { if (aberto === id) lerChecklist(id); }, 15000);
  }
}

function desenharClientes(forcar) {
  // com um formulário aberto no checklist, redesenhar apagaria o que a pessoa está digitando: espera ele fechar
  if (formAberto && !forcar) return;
  const corpo = $('lista-clientes');
  if (!clientes.length) {
    corpo.replaceChildren(el('tr', {}, el('td', { colspan: 6, class: 'vazio', text: eu.papel === 'admin' ? 'Nenhum cliente cadastrado ainda. Clique em Novo cliente.' : 'Nenhum cliente cadastrado ainda.' })));
    return;
  }
  corpo.replaceChildren(...clientes.flatMap((c) => {
    const col = c.coleta || {};
    const [rot, cls] = SITUACAO[col.situacao] || SITUACAO.nunca;
    const selo = el('span', { class: 'selo ' + cls, title: col.mensagem || '' }, rot);
    const acoes = el('div', { class: 'acoes' });
    if (podeEditar() && c.tem_token) {
      acoes.append(el('button', { class: 'btn btn-peq', type: 'button', disabled: col.situacao === 'rodando', onclick: () => buscarAgora(c) },
        col.situacao === 'rodando' ? 'Buscando…' : 'Buscar agora'));
    } else if (!c.tem_token) {
      acoes.append(el('span', { class: 'ajuda', text: 'Sem token da API' }));
    }
    if (eu.papel === 'admin') acoes.append(el('button', { class: 'btn btn-peq btn-perigo', type: 'button', onclick: () => excluirCliente(c) }, 'Excluir'));
    const linha = el('tr', {},
      el('td', {}, el('div', { class: 'pessoa' }, el('span', { class: 'avatar', 'aria-hidden': 'true' }, iniciais(c.nome)), el('div', {}, el('b', { text: c.nome }), (col.situacao === 'erro' || col.situacao === 'aguardando') && col.mensagem ? el('span', { text: col.mensagem }) : null))),
      el('td', {}, selo),
      el('td', { class: 'num', text: diaBR(col.ultimo_dia) }),
      el('td', {}, resumoImplantacao(c)),
      el('td', { class: 'num', text: dataHora(col.terminada_em) }),
      el('td', {}, acoes));
    return aberto === c.id ? [linha, linhaChecklist(c)] : [linha];
  }));
}

function resumoImplantacao(c) {
  const r = implantacao[c.id];
  const aberta = aberto === c.id;
  // o resumo é o botão que abre e fecha o checklist do cliente
  const rotulo = !r || !r.itens ? 'Checklist' : r.pronta ? 'Pronta' : r.feitos + ' de ' + r.total + ' feitos';
  const pct = r && r.total ? Math.round(r.feitos * 100 / r.total) : 0;
  return el('button', { class: 'impl-resumo', type: 'button', 'aria-expanded': String(aberta), title: aberta ? 'Fechar o checklist' : 'Abrir o checklist de implantação', onclick: () => alternarChecklist(c.id) },
    el('span', { class: 'num', text: rotulo + (aberta ? ' ▴' : ' ▾') }),
    r && r.itens ? barra(pct, r.pronta) : null);
}

function barra(pct, cheia) {
  // a largura vai pelo style do elemento (a CSP da plataforma não aceita o atributo style escrito no HTML)
  const cheio = el('span');
  cheio.style.width = Math.max(0, Math.min(100, pct)) + '%';
  return el('div', { class: 'barra' + (cheia ? ' cheia' : ''), role: 'progressbar', 'aria-valuemin': 0, 'aria-valuemax': 100, 'aria-valuenow': pct }, cheio);
}

function alternarChecklist(id) {
  formAberto = null;
  aberto = aberto === id ? null : id;
  clearTimeout(esperaChecklist);
  desenharClientes();
  if (aberto !== null) lerChecklist(aberto);
}

function linhaChecklist(c) {
  const r = implantacao[c.id];
  let conteudo;
  if (!r) conteudo = el('p', { class: 'ajuda', text: 'Carregando o checklist…' });
  else if (r.erro) conteudo = el('p', { class: 'alerta alerta-erro', text: r.erro });
  else {
    conteudo = el('div', {},
      el('div', { class: 'check-cab' },
        el('b', { text: r.pronta ? c.nome + ': implantação completa' : 'Implantação de ' + c.nome + ': ' + r.feitos + ' de ' + r.total + ' feitos' }),
        el('button', { class: 'btn btn-peq', type: 'button', onclick: () => lerChecklist(c.id) }, 'Atualizar')),
      el('ul', { class: 'checklist' }, r.itens.map((it) => itemChecklist(c, r, it))));
  }
  return el('tr', { class: 'linha-checklist' }, el('td', { colspan: 6 }, el('div', { class: 'checklist-caixa' }, conteudo)));
}

function itemChecklist(c, r, it) {
  const texto = el('div', { class: 'check-texto' },
    el('span', { class: 'check-titulo', text: it.titulo }),
    el('span', { class: 'check-detalhe', text: it.detalhe }),
    it.progresso !== undefined && it.progresso !== null ? barra(it.progresso, false) : null);
  return el('li', { class: 'check-item ' + it.estado },
    el('span', { class: 'marca', title: ROTULO_ESTADO[it.estado] || it.estado, 'aria-label': ROTULO_ESTADO[it.estado] || it.estado }, MARCA[it.estado] || '?'),
    texto,
    el('div', { class: 'check-acao' }, acoesItem(c, r, it)),
    formularioItem(c, it));
}

// o que dá para fazer em cada item, conforme o perfil de quem está logado
function acoesItem(c, r, it) {
  const temDados = r.itens.some((x) => x.chave === 'primeira_busca' && x.estado === 'ok');
  switch (it.chave) {
    case 'token':
      if (eu.papel !== 'admin') return [];
      return [el('button', { class: 'btn btn-peq' + (it.estado === 'ok' ? '' : ' btn-primario'), type: 'button', onclick: () => abrirForm('token') }, c.tem_token ? 'Trocar token' : 'Cadastrar token')];
    case 'primeira_busca':
      if (!podeEditar() || !c.tem_token || !['erro', 'pendente'].includes(it.estado)) return [];
      return [el('button', { class: 'btn btn-peq btn-primario', type: 'button', onclick: () => buscarAgora(c) }, 'Buscar agora')];
    case 'contrato':
    case 'diesel':
      if (!podeEditar()) return [];
      return [el('button', { class: 'btn btn-peq' + (it.estado === 'ok' ? '' : ' btn-primario'), type: 'button', onclick: () => abrirForm('premissas') }, it.estado === 'ok' ? 'Alterar' : 'Preencher')];
    case 'telefones':
      if (!podeEditar()) return [];
      return [botaoPainel(c, 'motoristas?aba=telefones', 'Abrir telefones', temDados, ['pendente', 'andamento'].includes(it.estado))];
    case 'gestores':
      if (!podeEditar()) return [];
      return [botaoPainel(c, 'gestores', 'Abrir gestores', temDados, ['pendente', 'andamento'].includes(it.estado))];
  }
  return [];
}

// o painel só mostra o cliente depois que o primeiro dado chega
function botaoPainel(c, rota, rotulo, temDados, destaque) {
  return el('button', {
    class: 'btn btn-peq' + (destaque && temDados ? ' btn-primario' : ''), type: 'button', disabled: !temDados,
    title: temDados ? 'Abre o painel já neste cliente' : 'O cliente aparece no painel depois da primeira busca',
    onclick: () => abrirPainel(c.id, rota),
  }, rotulo);
}

// abre o painel já no cliente: o painel lê o cliente escolhido das preferências guardadas no navegador
function abrirPainel(id, rota) {
  try {
    const p = JSON.parse(localStorage.getItem('gbx-prefs') || '{}') || {};
    p.client = String(id);
    localStorage.setItem('gbx-prefs', JSON.stringify(p));
  } catch (e) { /* sem armazenamento: o painel abre no último cliente escolhido */ }
  location.href = '/painel#/' + rota;
}

function abrirForm(qual) {
  formAberto = qual;
  desenharClientes(true);
  const campo = document.querySelector('.check-form input');
  if (campo) campo.focus();
}

function fecharForm() {
  formAberto = null;
  desenharClientes();
}

// formulário que abre dentro do item (só o do item clicado)
function formularioItem(c, it) {
  if (it.chave === 'token' && formAberto === 'token' && eu.papel === 'admin') return formToken(c);
  if (it.chave === 'contrato' && formAberto === 'premissas' && podeEditar()) return formPremissas(c);
  return null;
}

function formToken(c) {
  const entrada = el('input', { type: 'password', maxlength: 4096, spellcheck: 'false', autocomplete: 'off', placeholder: 'Cole o token novo', 'aria-label': 'Token novo da API Gobrax' });
  const erro = el('p', { class: 'alerta alerta-erro', role: 'alert', hidden: true });
  const salvar = el('button', { class: 'btn btn-peq btn-primario', type: 'submit' }, 'Conferir e salvar');
  const form = el('form', { class: 'check-form', novalidate: true, onsubmit: async (ev) => {
    ev.preventDefault();
    if (!entrada.value.trim()) { mostrarErro(erro, 'Cole o token novo.'); return; }
    salvar.disabled = true;
    mostrarErro(erro, '');
    try {
      const d = await api('PUT', '/api/v1/clientes/' + c.id + '/token', { token: entrada.value });
      entrada.value = '';
      toast('Token de ' + c.nome + ' salvo. ' + textoConferencia(d.conferencia) + (d.busca_iniciada ? ' A busca começou.' : ''));
      formAberto = null;
      releituras = 3;
      await carregarClientes();
      lerChecklist(c.id);
    } catch (e) {
      mostrarErro(erro, e.message);
      salvar.disabled = false;
    }
  } },
  el('div', { class: 'campo' }, entrada),
  salvar,
  el('button', { class: 'btn btn-peq', type: 'button', onclick: fecharForm }, 'Cancelar'),
  erro);
  return form;
}

function formPremissas(c) {
  const valor = el('input', { inputmode: 'decimal', placeholder: 'Ex.: 159,90', id: 'pr-valor' });
  const qtd = el('input', { inputmode: 'numeric', placeholder: 'Ex.: 40', id: 'pr-qtd' });
  const uf = el('select', { id: 'pr-uf' }, el('option', { value: '' }, 'Não mudar'), UFS.map(([v, n]) => el('option', { value: v }, n)));
  const erro = el('p', { class: 'alerta alerta-erro', role: 'alert', hidden: true });
  const salvar = el('button', { class: 'btn btn-peq btn-primario', type: 'submit' }, 'Salvar');
  return el('form', { class: 'check-form', novalidate: true, onsubmit: async (ev) => {
    ev.preventDefault();
    let corpo;
    try {
      corpo = lerPremissas(valor.value, qtd.value, uf.value);
    } catch (e) {
      mostrarErro(erro, e.message);
      return;
    }
    if (!Object.keys(corpo).length) { mostrarErro(erro, 'Preencha ao menos um campo. Campo vazio fica como está.'); return; }
    salvar.disabled = true;
    mostrarErro(erro, '');
    try {
      await api('PUT', '/api/v1/clientes/' + c.id + '/premissas', corpo);
      toast('Contrato e diesel de ' + c.nome + ' salvos. Valem no painel também.');
      formAberto = null;
      lerChecklist(c.id);
    } catch (e) {
      mostrarErro(erro, e.message);
      salvar.disabled = false;
    }
  } },
  el('div', { class: 'campo' }, el('label', { for: 'pr-valor' }, 'Valor por unidade (R$/mês)'), valor),
  el('div', { class: 'campo' }, el('label', { for: 'pr-qtd' }, 'Unidades contratadas'), qtd),
  el('div', { class: 'campo' }, el('label', { for: 'pr-uf' }, 'Estado do diesel'), uf),
  salvar,
  el('button', { class: 'btn btn-peq', type: 'button', onclick: fecharForm }, 'Cancelar'),
  erro);
}

// lerPremissas converte o que foi digitado (vírgula decimal, "R$") no corpo da API; campo vazio não vai
function lerPremissas(valorTxt, qtdTxt, uf) {
  const corpo = {};
  const valor = numeroBR(valorTxt);
  if (valor !== null) {
    if (!(valor > 0)) throw new Error('O valor por unidade precisa ser um número maior que zero (ex.: 159,90).');
    corpo.valor_equip = valor;
  }
  const qtd = numeroBR(qtdTxt);
  if (qtd !== null) {
    if (!(qtd >= 1) || !Number.isInteger(qtd)) throw new Error('As unidades contratadas precisam ser um número inteiro (ex.: 40).');
    corpo.qtd = qtd;
  }
  if (uf) corpo.uf = uf;
  return corpo;
}

// numeroBR lê "1.159,90", "159,9", "R$ 159.90" ou "40"; vazio = null; texto que não é número = NaN
function numeroBR(txt) {
  let t = String(txt || '').replace(/R\$/gi, '').replace(/\s/g, '');
  if (!t) return null;
  if (t.includes(',')) t = t.replace(/\./g, '').replace(',', '.');
  return /^\d+(\.\d+)?$/.test(t) ? Number(t) : NaN;
}

// textoConferencia resume o que a API Gobrax disse do token
function textoConferencia(conf) {
  if (!conf) return '';
  if (!conf.conferido) return conf.aviso ? 'Atenção: ' + conf.aviso + '.' : '';
  let t = 'A API aceitou o token';
  if (conf.veiculos) t += ': ' + conf.veiculos + ' veículo' + (conf.veiculos === 1 ? '' : 's') + ' em ' + diaBR(conf.dia) + ', ' + conf.rodaram + (conf.rodaram === 1 ? ' rodou' : ' rodaram');
  t += '.';
  return conf.aviso ? t + ' ' + conf.aviso.charAt(0).toUpperCase() + conf.aviso.slice(1) + '.' : t;
}

async function excluirCliente(c) {
  const digitado = prompt('Excluir ' + c.nome + ' apaga o cliente e TODOS os dados dele (registros, premiações, mensagens, telefones e fichas do painel). Não tem volta.\n\nPara confirmar, digite o nome do cliente:');
  if (digitado === null) return;
  if (digitado.trim().toLowerCase() !== c.nome.trim().toLowerCase()) { toast('O nome não confere. Nada foi apagado.', true); return; }
  try {
    await api('DELETE', '/api/v1/clientes/' + c.id);
    toast(c.nome + ' foi excluído.');
    delete implantacao[c.id];
    if (aberto === c.id) aberto = null;
  } catch (e) {
    toast(e.message, true);
  }
  carregarClientes();
}

async function buscarAgora(c) {
  try {
    await api('POST', '/api/v1/clientes/' + c.id + '/coleta');
    toast('Busca de ' + c.nome + ' iniciada.');
    // a busca começa em segundo plano: a primeira leitura pode vir antes de ela marcar "rodando"
    releituras = 3;
  } catch (e) {
    toast(e.message, true);
  }
  await carregarClientes();
  if (aberto === c.id) lerChecklist(c.id);
}

// ---------- cadastro de cliente (só administrador) ----------
function iniciarCadastro() {
  if (eu.papel !== 'admin') return;
  $('abrir-novo-cliente').hidden = false;
  $('cli-uf').replaceChildren(el('option', { value: '' }, 'Escolher depois (média Brasil)'), ...UFS.map(([v, n]) => el('option', { value: v }, n)));
}

function abrirCadastro(abrir) {
  $('cartao-novo-cliente').hidden = !abrir;
  $('abrir-novo-cliente').hidden = abrir;
  if (abrir) {
    $('cli-nome').focus();
  } else {
    $('form-cliente').reset();
    $('cli-token').type = 'password';
    $('cli-mostrar').textContent = 'Mostrar';
    $('cli-mostrar').setAttribute('aria-pressed', 'false');
    mostrarConferencia(null);
    mostrarErro($('erro-cliente'), '');
  }
}

function mostrarConferencia(conf, erro) {
  const p = $('cli-conferencia');
  if (!conf && !erro) { p.hidden = true; return; }
  p.hidden = false;
  if (erro) { p.className = 'conferencia erro'; p.textContent = erro; return; }
  p.className = 'conferencia ' + (conf.conferido && !conf.aviso ? 'ok' : 'atencao');
  p.textContent = textoConferencia(conf) || 'Não deu para conferir o token agora.';
}

$('abrir-novo-cliente').addEventListener('click', () => abrirCadastro(true));
$('cancelar-cliente').addEventListener('click', () => abrirCadastro(false));
$('cli-token').addEventListener('input', () => mostrarConferencia(null));
$('cli-mostrar').addEventListener('click', () => {
  const mostrar = $('cli-token').type === 'password';
  $('cli-token').type = mostrar ? 'text' : 'password';
  $('cli-mostrar').textContent = mostrar ? 'Ocultar' : 'Mostrar';
  $('cli-mostrar').setAttribute('aria-pressed', String(mostrar));
});
$('cli-conferir').addEventListener('click', async () => {
  const token = $('cli-token').value;
  if (!token.trim()) { mostrarConferencia(null, 'Cole o token do cliente primeiro.'); return; }
  $('cli-conferir').disabled = true;
  $('cli-conferir').textContent = 'Conferindo…';
  try {
    mostrarConferencia(await api('POST', '/api/v1/clientes/verificar-token', { token }));
  } catch (e) {
    mostrarConferencia(null, e.message);
  }
  $('cli-conferir').disabled = false;
  $('cli-conferir').textContent = 'Conferir token';
});

$('form-cliente').addEventListener('submit', async (ev) => {
  ev.preventDefault();
  const erro = $('erro-cliente');
  const nome = $('cli-nome').value.trim();
  const token = $('cli-token').value.trim();
  if (!nome) { mostrarErro(erro, 'Informe o nome do cliente.'); $('cli-nome').focus(); return; }
  let premissas;
  try {
    premissas = lerPremissas($('cli-valor').value, $('cli-qtd').value, $('cli-uf').value);
  } catch (e) {
    mostrarErro(erro, e.message);
    return;
  }
  if (!token && !confirm('Cadastrar ' + nome + ' sem o token da API? O cliente fica na lista, mas a busca de dados só começa quando o token for cadastrado.')) return;
  mostrarErro(erro, '');
  $('salvar-cliente').disabled = true;
  $('salvar-cliente').textContent = token ? 'Conferindo o token e cadastrando…' : 'Cadastrando…';
  try {
    const d = await api('POST', '/api/v1/clientes', { nome, token, ...premissas });
    abrirCadastro(false);
    toast(d.nome + ' cadastrado.' + (d.busca_iniciada ? ' A busca dos dados começou.' : '') + (d.avisos && d.avisos.length ? ' ' + d.avisos.join(' ') : ''), !!(d.avisos && d.avisos.length));
    aberto = d.id;
    formAberto = null;
    releituras = 3;
    await carregarClientes();
    lerChecklist(d.id);
  } catch (e) {
    mostrarErro(erro, e.message);
    if (e.message && /token/i.test(e.message)) mostrarConferencia(null, e.message);
  }
  $('salvar-cliente').disabled = false;
  $('salvar-cliente').textContent = 'Cadastrar e começar a busca';
});

// ---------- usuários (só administrador) ----------
async function carregarUsuarios() {
  const corpo = $('lista-usuarios');
  let usuarios;
  try {
    usuarios = await api('GET', '/api/v1/usuarios');
  } catch (e) {
    corpo.replaceChildren(el('tr', {}, el('td', { colspan: 5, class: 'vazio', text: e.message })));
    return;
  }
  corpo.replaceChildren(...usuarios.map((u) => {
    const souEu = u.id === eu.id;
    const situacao = !u.ativo ? el('span', { class: 'selo selo-neutro' }, 'Desativado')
      : !u.tem_senha ? el('span', { class: 'selo selo-atencao' }, 'Convite pendente')
        : el('span', { class: 'selo selo-ok' }, 'Ativo');
    const papel = el('select', { class: 'inline', 'aria-label': 'Perfil de ' + u.nome, disabled: !u.ativo, onchange: (ev) => alterar(u, ev.target.value, u.ativo) },
      Object.entries(PAPEIS).map(([v, r]) => el('option', { value: v, selected: v === u.papel }, r)));
    const acoes = el('div', { class: 'acoes' });
    if (u.ativo) acoes.append(el('button', { class: 'btn-link btn', type: 'button', onclick: () => novoLink(u) }, u.tem_senha ? 'Novo link de senha' : 'Novo link de convite'));
    if (!souEu) {
      acoes.append(u.ativo
        ? el('button', { class: 'btn-link btn btn-perigo', type: 'button', onclick: () => alterar(u, u.papel, false) }, 'Desativar')
        : el('button', { class: 'btn-link btn', type: 'button', onclick: () => alterar(u, u.papel, true) }, 'Reativar'));
      acoes.append(el('button', { class: 'btn-link btn btn-perigo', type: 'button', onclick: () => excluirUsuario(u) }, 'Excluir'));
    }
    return el('tr', {},
      el('td', {}, el('div', { class: 'pessoa' }, el('span', { class: 'avatar', 'aria-hidden': 'true' }, iniciais(u.nome)),
        el('div', {}, el('b', { text: u.nome + (souEu ? ' (você)' : '') }), el('span', { text: u.email })))),
      el('td', {}, papel),
      el('td', {}, situacao),
      el('td', { class: 'num', text: dataHora(u.ultimo_acesso) }),
      el('td', {}, acoes));
  }));
}

function mostrarLink(dados, texto) {
  $('link-texto').textContent = texto;
  $('link-valor').textContent = dados.link_convite;
  $('link-convite').hidden = false;
  $('link-convite').scrollIntoView({ behavior: 'smooth', block: 'center' });
}

$('form-convidar').addEventListener('submit', async (ev) => {
  ev.preventDefault();
  const nome = $('novo-nome').value.trim();
  const email = $('novo-email').value.trim();
  const papel = $('novo-papel').value;
  const erro = $('erro-convite');
  if (!nome || !email) {
    mostrarErro(erro, 'Informe o nome e o e-mail da pessoa.');
    return;
  }
  mostrarErro(erro, '');
  $('botao-convidar').disabled = true;
  try {
    const d = await api('POST', '/api/v1/usuarios', { nome, email, papel });
    mostrarLink(d, 'Convite criado para ' + d.usuario.nome + ' (' + PAPEIS[d.usuario.papel] + '). Vale até ' + dataHora(d.expira_em) + '.');
    $('form-convidar').reset();
    carregarUsuarios();
  } catch (e) {
    mostrarErro(erro, e.message);
  }
  $('botao-convidar').disabled = false;
});

async function novoLink(u) {
  try {
    const d = await api('POST', '/api/v1/usuarios/' + u.id + '/convite');
    mostrarLink(d, (u.tem_senha ? 'Link para ' + u.nome + ' criar uma senha nova' : 'Novo convite para ' + u.nome) + '. Vale até ' + dataHora(d.expira_em) + '; o link anterior deixou de valer.');
  } catch (e) {
    toast(e.message, true);
  }
}

async function excluirUsuario(u) {
  if (!confirm('Excluir ' + u.nome + ' (' + u.email + ')? O usuário é apagado de vez e sai da plataforma na hora. Não tem volta: para voltar, é preciso convidar de novo.\n\nSe for só tirar o acesso por um tempo, use Desativar.')) return;
  try {
    await api('DELETE', '/api/v1/usuarios/' + u.id);
    toast(u.nome + ' foi excluído.');
  } catch (e) {
    toast(e.message, true);
  }
  carregarUsuarios();
}

async function alterar(u, papel, ativo) {
  if (!ativo && !confirm('Desativar ' + u.nome + '? A pessoa sai da plataforma na hora e não consegue mais entrar.')) {
    return;
  }
  try {
    await api('PUT', '/api/v1/usuarios/' + u.id, { papel, ativo });
    toast(!ativo ? u.nome + ' desativado.' : ativo !== u.ativo ? u.nome + ' reativado.' : 'Perfil de ' + u.nome + ' agora é ' + PAPEIS[papel] + '.');
    if (u.id === eu.id && papel !== 'admin') {
      location.replace('/');
      return;
    }
  } catch (e) {
    toast(e.message, true);
  }
  carregarUsuarios();
}

$('copiar').addEventListener('click', async () => {
  const texto = $('link-valor').textContent;
  try {
    await navigator.clipboard.writeText(texto);
    toast('Link copiado.');
  } catch (e) {
    const r = document.createRange();
    r.selectNodeContents($('link-valor'));
    getSelection().removeAllRanges();
    getSelection().addRange(r);
    toast('Selecionei o link: use Ctrl+C para copiar.');
  }
});
