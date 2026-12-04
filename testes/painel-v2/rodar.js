// Teste do painel novo (painel-v2/dist/analise-de-frota.html) num Chrome sem janela.
// 1) modo demonstração (arquivo aberto direto, dados simulados)
// 2) modo plataforma: um servidor falso responde as rotas do servidor Go com dados sintéticos no mesmo formato
//    (inclusive campos nulos, dias sem litros, motorista sem nota, veículo sem posição).
// Percorre todas as telas e abas e falha se alguma der erro de JavaScript ou mostrar NaN/undefined/Infinity.
// uso: node testes/painel-v2/rodar.js      (CHROME=/caminho/do/chrome para escolher o navegador)
'use strict';
const fs = require('fs');
const os = require('os');
const path = require('path');
const http = require('http');
const { execFile, execFileSync } = require('child_process');

const RAIZ = path.resolve(__dirname, '..', '..');
const HTML = path.join(RAIZ, 'painel-v2', 'dist', 'analise-de-frota.html');
const chrome = process.env.CHROME || ['google-chrome', 'google-chrome-stable', 'chromium', 'chromium-browser',
  'C:\\Program Files\\Google\\Chrome\\Application\\chrome.exe', 'C:\\Program Files (x86)\\Microsoft\\Edge\\Application\\msedge.exe'].find((c) => {
  if (path.isAbsolute(c)) return fs.existsSync(c);
  try { execFileSync(c, ['--version'], { stdio: 'ignore' }); return true; } catch (e) { return false; }
});
if (!chrome) { console.error('Chrome não encontrado: defina CHROME com o caminho do navegador.'); process.exit(1); }

const ROTAS = ['geral', 'retencao', 'retencao?aba=carteira', 'plano', 'estudo', 'frota', 'frota?aba=indicadores', 'frota?aba=qualidade', 'frota?aba=mapa',
  'motoristas', 'motoristas?aba=comportamento', 'motoristas?aba=comparativo', 'motoristas?aba=semanal', 'motoristas?aba=lista', 'motoristas?aba=mensagens',
  'motoristas?aba=premiacao', 'gestores', 'retro', 'dados', 'dados?aba=integracao', 'dados?aba=diagnostico', 'dados?aba=notaconsumo'];

/* roda dentro da página: percorre rotas, abas, segmentos e o painel do condutor; grava o relatório no DOM */
function varredura(rotas, longo) {
  var rel = [], erros = [], suspeito = /\bNaN\b|\bundefined\b|Infinity|\[object/g;
  window.addEventListener('error', function (e) { erros.push(e.message + ' @' + e.lineno); });
  window.addEventListener('unhandledrejection', function (e) { erros.push('promise: ' + (e.reason && e.reason.message || e.reason)); });
  function olhar(rotulo) {
    var v = document.getElementById('view'), t = v ? v.innerText : '', ctx = [], re = new RegExp(suspeito.source, 'g'), x;
    while ((x = re.exec(t)) && ctx.length < 4) ctx.push(t.slice(Math.max(0, x.index - 60), x.index + 20).replace(/\s+/g, ' '));
    var attr = [];
    document.querySelectorAll('#view *').forEach(function (el) {
      for (var i = 0; i < el.attributes.length; i++) {
        var a = el.attributes[i];
        if (/^(d|points|x|y|width|height|cx|cy|r|x1|x2|y1|y2|style|transform|data-tt)$/.test(a.name) && /NaN|undefined|Infinity/.test(a.value) && attr.length < 3) attr.push(el.tagName + '.' + a.name + '=' + a.value.slice(0, 80));
      }
    });
    var falhou = /Algo deu errado/.test(t);
    // campos sem valor ("—") e a Nota Gobrax da Visão geral, que precisa aparecer quando a API traz a premiação
    var vazios = (t.match(/—/g) || []).length;
    var nota = document.querySelector('#view .card.yel .gnota .gv');
    rel.push({ r: rotulo, len: t.length, erros: erros.splice(0), sus: ctx.length, ctx: ctx, attr: attr, falhou: falhou, vazios: vazios, nota: nota ? nota.innerText.trim() : null });
  }
  var SEL = '#view [role=tab],#view .seg button', fila = [];
  // período longo (mais de 60 dias), escolhido como no seletor de período
  if (longo) {
    var mudar = function (sel, v) { var i = document.querySelector(sel); if (!i) { erros.push('HARNESS sem campo ' + sel); return; } i.value = v; i.dispatchEvent(new Event('input', { bubbles: true })); i.dispatchEvent(new Event('change', { bubbles: true })); };
    fila.push(function () { var b = document.querySelector('[data-act=pop][data-p=period]'); if (b) b.click(); else erros.push('HARNESS sem botão de período'); },
      function () { var b = document.querySelector('[data-act=period][data-v=custom]'); if (b) b.click(); },
      function () { if (!document.querySelector('[data-chg=pfrom]')) { var b = document.querySelector('[data-act=pop][data-p=period]'); if (b) b.click(); } },
      function () { var h = new Date(Date.now() - 3 * 36e5).toISOString().slice(0, 10), d = new Date(Date.now() - 3 * 36e5 - (longo - 1) * 864e5).toISOString().slice(0, 10); mudar('[data-chg=pfrom]', d); mudar('[data-chg=pto]', h); },
      function () { var p = document.querySelector('.pop.open'); if (p) p.classList.remove('open'); });
  }
  rotas.forEach(function (r) {
    fila.push(function () { location.hash = '#/' + r; });
    fila.push(function () {
      olhar(r);
      var n = document.querySelectorAll(SEL).length, novos = [];
      for (var i = 0; i < n && i < 24; i++) (function (i) {
        novos.push(function () { var b = document.querySelectorAll(SEL)[i]; if (b) b.click(); }, function () { olhar(r + ' :: botão ' + i); });
      })(i);
      fila.unshift.apply(fila, novos);
    });
  });
  // contrato editável no Estudo: grava 200 por unidade × 10 unidades e confere a mensalidade de R$ 2.000,00
  fila.push(function () { location.hash = '#/estudo'; }, function () {
    var v = document.getElementById('ct-valor'), q = document.getElementById('ct-qtd'), b = document.querySelector('[data-act=contrato-salvar]');
    if (v && q && b) { v.value = '200'; q.value = '10'; b.click(); }
  }, function () {}, function () {
    var t = (document.getElementById('view') || {}).innerText || '';
    rel.push({ r: 'estudo · salvar contrato', len: t.length, erros: erros.splice(0), sus: 0, ctx: [], attr: [], falhou: !/2\.000,00/.test(t) });
  });
  // Motoristas: uma linha por motorista, inclusive quem só revezou um veículo (no servidor)
  if (/^http/.test(location.protocol)) fila.push(function () { location.hash = '#/motoristas?aba=lista'; }, function () {}, function () {
    var t = (document.getElementById('view') || {}).innerText || '';
    rel.push({ r: 'motoristas · revezamento', len: t.length, erros: erros.splice(0), sus: 0, ctx: [], attr: [], falhou: !/Motorista Revezamento/.test(t) });
  });
  // Mensagens do dia (servidor): marcar como enviada muda o selo; aba Telefones lista os condutores
  if (/^http/.test(location.protocol)) fila.push(function () { location.hash = '#/motoristas?aba=mensagens'; }, function () {}, function () {}, function () {
    var b = document.querySelector('[data-act=msgs-mark]'); if (b) b.click(); else erros.push('HARNESS sem botão Marcar enviada');
  }, function () {}, function () {
    var t = (document.getElementById('view') || {}).innerText || '';
    // 2 condutores enviados (1 já vinha, 1 marcado agora) + 1 gestor que já vinha enviado
    rel.push({ r: 'mensagens · marcar enviada', len: t.length, erros: erros.splice(0), sus: 0, ctx: [], attr: [], falhou: (t.match(/ENVIADA \d/g) || []).length < 3 });
    rel.push({ r: 'mensagens · resumo do gestor', len: t.length, erros: [], sus: 0, ctx: [], attr: [], falhou: !/Resumo do gestor/.test(t) || !/Gestor Teste/.test(t) || !/resumo da frota Cliente Teste/.test(t) });
    var g = document.querySelector('[data-act=gest-mark]'); if (g) g.click(); else erros.push('HARNESS sem botão Marcar enviada do gestor');
  }, function () {}, function () {
    var t = (document.getElementById('view') || {}).innerText || '';
    rel.push({ r: 'mensagens · marcar resumo do gestor', len: t.length, erros: erros.splice(0), sus: 0, ctx: [], attr: [], falhou: (t.match(/ENVIADA \d/g) || []).length < 4 });
  }, function () { location.hash = '#/motoristas?aba=telefones'; }, function () {}, function () {}, function () {
    var t = (document.getElementById('view') || {}).innerText || '';
    rel.push({ r: 'motoristas · telefones', len: t.length, erros: erros.splice(0), sus: 0, ctx: [], attr: [], falhou: !/Telefones dos condutores/.test(t) || !/TST0A10/.test(t) });
  }, function () { location.hash = '#/retro'; }, function () {}, function () {}, function () {
    var t = (document.getElementById('view') || {}).innerText || '', f = document.getElementById('retro-frame'), sd = f ? f.getAttribute('srcdoc') || '' : '';
    rel.push({ r: 'retrospectiva · dados do cliente', len: t.length, erros: erros.splice(0), sus: 0, ctx: [], attr: [],
      falhou: !/Com os dados do cliente/.test(t) || !/182\.345 km/.test(t) || !/"fict":false/.test(sd) || !/"meta":10/.test(sd) || !/"diesel":/.test(sd) || !/^<!doctype html>/.test(sd)
        || !/O que mandar ao cliente/.test(t) || !/Todos os indicadores Gobrax/.test(t) || !/"indicadores":\[/.test(sd) || /"telas":/.test(sd) });
    // desmarcar uma tela: a prévia passa a levar a lista das escolhidas
    var cb = document.querySelector('[data-act=retro-tela][data-v=podio]'); if (cb) cb.click(); else erros.push('HARNESS sem a caixa do pódio');
  }, function () {}, function () {}, function () {
    var f = document.getElementById('retro-frame'), sd = f ? f.getAttribute('srcdoc') || '' : '';
    rel.push({ r: 'retrospectiva · escolher telas', len: sd.length, erros: erros.splice(0), sus: 0, ctx: [], attr: [],
      falhou: !/"telas":\["km","nota"/.test(sd) || /"telas":\[[^\]]*"podio"/.test(sd) });
    var cb = document.querySelector('[data-act=retro-telas][data-v="1"]'); if (cb) cb.click(); else erros.push('HARNESS sem Marcar tudo');
  }, function () {}, function () {}, function () {
    // desmarcar um indicador e um item do projeto: saem da prévia
    var ci = document.querySelector('[data-act=retro-ind][data-v=motor_ocioso]'); if (ci) ci.click(); else erros.push('HARNESS sem a caixa do indicador');
  }, function () {}, function () {}, function () {
    var f = document.getElementById('retro-frame'), sd = f ? f.getAttribute('srcdoc') || '' : '', t = (document.getElementById('view') || {}).innerText || '';
    var m = sd.match(/"indicadores":\[[^\]]*\]/), ind = m ? m[0] : '';
    rel.push({ r: 'retrospectiva · escolher indicadores', len: sd.length, erros: erros.splice(0), sus: 0, ctx: [], attr: [],
      falhou: !/"kml"/.test(ind) || /"motor_ocioso"/.test(ind) || !/Motor Ligado Parado/.test(t) || /"telas":/.test(sd) });
    var ca = document.querySelector('[data-act=retro-ind][data-v=motor_ocioso]'); if (ca) ca.click(); else erros.push('HARNESS sem a caixa do indicador');
    var b = document.querySelector('[data-act=retro-mes][data-v="-1"]'); if (b) b.click(); else erros.push('HARNESS sem botão Mês anterior');
  }, function () {}, function () {}, function () {
    // a tela animada dentro do iframe não monta no tempo virtual do Chrome sem janela (iframe criado depois do
    // carregamento); ela é conferida sozinha em retrospectiva() e, no navegador de verdade, avisa o painel (data-telas)
    var t = (document.getElementById('view') || {}).innerText || '';
    rel.push({ r: 'retrospectiva · mês anterior', len: t.length, erros: erros.splice(0), sus: 0, ctx: [], attr: [], falhou: !/Com os dados do cliente/.test(t) || !document.getElementById('retro-frame') || !/[a-zç]+ de 20\d\d/.test(t) });
    var b = document.querySelector('[data-act=retro-tipo][data-v=trimestral]'); if (b) b.click(); else erros.push('HARNESS sem botão Trimestral');
  }, function () {}, function () {}, function () {
    // trimestral: o último trimestre fechado (3º de 2026), pedido ao servidor com periodo=2026-T3
    var t = (document.getElementById('view') || {}).innerText || '', f = document.getElementById('retro-frame'), sd = f ? f.getAttribute('srcdoc') || '' : '';
    rel.push({ r: 'retrospectiva · trimestral', len: t.length, erros: erros.splice(0), sus: 0, ctx: [], attr: [],
      falhou: !/3º trimestre de 2026/.test(t) || !/"mes_ref":"2026-T3"/.test(sd) || !/"periodo":"trimestre"/.test(sd) || !/Link para o cliente/.test(t) });
    var n = document.getElementById('retro-nomes'); if (n) n.checked = false;
    var b = document.querySelector('[data-act=retro-link]'); if (b) b.click(); else erros.push('HARNESS sem botão Gerar link');
  }, function () {}, function () {}, function () {
    // gerar link: o servidor devolve o caminho com o token; o painel mostra o link completo e a lista dos links
    var t = (document.getElementById('view') || {}).innerText || '', u = document.getElementById('retro-url');
    rel.push({ r: 'retrospectiva · gerar link do cliente', len: t.length, erros: erros.splice(0), sus: 0, ctx: [], attr: [],
      falhou: !u || !/\/retrospectiva\/[A-Za-z0-9_-]{43}$/.test(u.value) || !/sem nomes/.test(t) || !/1 acesso|0 acessos/.test(t) });
  }, function () { location.hash = '#/gestores'; }, function () {}, function () {}, function () {
    // tela Gestores: lista com o que cada um recebe; editar carrega as partes marcadas; salvar manda as partes
    var t = (document.getElementById('view') || {}).innerText || '';
    var marcadas = document.querySelectorAll('input[name="gest-sec"]:checked').length;
    var freqNovo = [].map.call(document.querySelectorAll('input[name="gest-freq"]:checked'), function (i) { return i.value; }).join(',');
    rel.push({ r: 'gestores · lista e cadastro', len: t.length, erros: erros.splice(0), sus: 0, ctx: [], attr: [], falhou: !/Gestores da frota/.test(t) || !/Gestor Teste/.test(t) || !/2 DE 13 PARTES/.test(t) || !/RECEBE TUDO/.test(t) || marcadas !== 13 || !/MENSAL/.test(t) || !/Ver o resumo mensal/.test(t) || freqNovo !== 'diario' });
    var e = document.querySelector('[data-act=gest-edit]'); if (e) e.click(); else erros.push('HARNESS sem botão Editar gestor');
  }, function () {}, function () {
    var t = (document.getElementById('view') || {}).innerText || '';
    var marcadas = [].map.call(document.querySelectorAll('input[name="gest-sec"]:checked'), function (i) { return i.value; }).join(',');
    var freq = [].map.call(document.querySelectorAll('input[name="gest-freq"]:checked'), function (i) { return i.value; }).join(',');
    rel.push({ r: 'gestores · editar', len: t.length, erros: erros.splice(0), sus: 0, ctx: [], attr: [], falhou: !/Editar Gestor Teste/.test(t) || marcadas !== 'nota,atencao' || freq !== 'diario,mensal' });
    var se = document.querySelector('input[name="gest-freq"][value="semanal"]'); if (se) se.checked = true;
    var at = document.querySelector('input[name="gest-sec"][value="atencao"]'); if (at) at.checked = false;
    var b = document.querySelector('[data-act=gest-add]'); if (b) b.click(); else erros.push('HARNESS sem botão Salvar gestor');
  }, function () {}, function () {}, function () {
    // o servidor de teste guarda as partes salvas: tirar "atencao" deixa o gestor com 1 de 13
    var t = (document.getElementById('view') || {}).innerText || '';
    rel.push({ r: 'gestores · salvar', len: t.length, erros: erros.splice(0), sus: 0, ctx: [], attr: [], falhou: /Editar Gestor Teste/.test(t) || !/1 DE 13 PARTES/.test(t) || !/SEMANAL/.test(t) });
    location.hash = '#/motoristas?aba=telefones';
  }, function () {}, function () {}, function () {
    // importar planilha: cabeçalho, um condutor da plataforma (troca o número) e um que não existe
    var b = document.querySelector('[data-act=tel-imp]'); if (b) b.click(); else erros.push('HARNESS sem botão Importar planilha');
  }, function () {
    var ta = document.getElementById('tel-imp-txt'); if (ta) ta.value = 'Nome\tTelefone\nmotorista tst0a10\t(11) 98888-7777\nNinguem Daqui\t11 97777-6666';
    var b = document.querySelector('[data-act=tel-imp-ler]'); if (b) b.click();
  }, function () {
    var m = document.querySelector('.modal'), t = m ? m.innerText : '';
    if (!/Troca o atual/.test(t) || !/Não encontrado/.test(t)) erros.push('importar: conferência errada: ' + t.slice(0, 200));
    var b = document.querySelector('[data-act=tel-imp-salvar]'); if (b) b.click();
  }, function () {}, function () {
    var m = document.querySelector('.modal'), t = m ? m.innerText : '';
    rel.push({ r: 'motoristas · importar telefones', len: t.length, erros: erros.splice(0), sus: 0, ctx: [], attr: [], falhou: !/1 telefone salvo/.test(t) });
    var c = document.querySelector('.modal [data-act=tel-imp-fechar]'); if (c) c.click(); else erros.push('importar: sem botão Fechar');
  }, function () {}, function () {
    // desligar um condutor: sai da lista principal e vai para a seção recolhida Desligados; reativar devolve
    window.confirm = function () { return true; };
    var b = document.querySelector('[data-act=tel-desl][data-v="1"]'); if (b) b.click(); else erros.push('HARNESS sem botão Desligar');
  }, function () {}, function () {
    var sec = document.getElementById('tel-desligados');
    if (!sec) { erros.push('desligar: sem a seção Desligados'); return; }
    var ok1 = /TST0A10/.test(sec.textContent) && /Desligados \(2\)/.test(sec.textContent) && !!sec.querySelector('[data-act=tel-desl][data-v="0"]');
    if (!ok1) erros.push('desligar: condutor não foi para a seção Desligados: ' + sec.textContent.slice(0, 160));
    var principal = document.querySelector('#view .card > .scroll-x > table'); if (principal && /TST0A10/.test(principal.textContent)) erros.push('desligar: continua na lista principal');
    location.hash = '#/motoristas?aba=lista';
  }, function () {}, function () {
    var t = (document.getElementById('view') || {}).innerText || '';
    if (/Motorista TST0A10/.test(t)) erros.push('desligar: continua na lista de condutores');
    location.hash = '#/motoristas?aba=telefones';
  }, function () {}, function () {
    var sec = document.getElementById('tel-desligados'); if (sec) sec.open = true;
    var b = [].filter.call(document.querySelectorAll('#tel-desligados [data-act=tel-desl][data-v="0"]'), function (x) { return /TST0A10/.test(x.closest('tr').textContent); })[0];
    if (b) b.click(); else erros.push('reativar: sem botão Reativar');
  }, function () {}, function () {
    var sec = document.getElementById('tel-desligados'), t = sec ? sec.textContent : '';
    rel.push({ r: 'motoristas · desligar e reativar', len: 99, erros: erros.splice(0), sus: 0, ctx: [], attr: [], falhou: /TST0A10/.test(t) || !/Desligados \(1\)/.test(t) });
  });
  // desligado vindo do servidor (Motorista TST3A13) não aparece nas telas de motoristas
  if (/^http/.test(location.protocol)) ['motoristas?aba=lista', 'motoristas?aba=premiacao', 'motoristas?aba=mensagens', 'motoristas?aba=comparativo', 'motoristas?aba=semanal', 'motoristas?aba=resumo', 'motoristas?aba=comportamento'].forEach(function (r) {
    fila.push(function () { location.hash = '#/' + r; }, function () {}, function () {}, function () {
      var v = document.getElementById('view'), t = v ? v.innerText : '', h = v ? v.innerHTML : '';
      rel.push({ r: 'desligado fora · ' + r, len: t.length, erros: erros.splice(0), sus: 0, ctx: [], attr: [], falhou: /TST3A13/.test(h) });
    });
  });
  // topo: saudação com o nome (plataforma) ou só a saudação (demonstração); título com GO360 (a busca saiu do topo)
  fila.push(function () { location.hash = '#/geral'; }, function () {}, function () {
    var g = document.getElementById('greet'), t = g ? g.innerText.trim() : '';
    var esp = /^http/.test(location.protocol) ? /^(Bom dia|Boa tarde|Boa noite), Pessoa( Teste)?$/ : /^(Bom dia|Boa tarde|Boa noite)$/;
    if (document.activeElement) document.activeElement.blur();
    var foco = !document.getElementById('gs');
    var titulo = /GO360/.test(document.title);
    rel.push({ r: 'topo · saudação "' + t + '", sem busca no topo ' + (foco ? 'ok' : 'falhou') + ', título "' + document.title + '"', len: 99, erros: erros.splice(0), sus: 0, ctx: [], attr: [], falhou: !esp.test(t) || !foco || !titulo });
    if (document.activeElement) document.activeElement.blur();
  });
  // calendário de desempenho: clicar num dia com dado abre o desempenho do dia (data certa e itens); dia sem dado mostra
  // "Sem rodagem neste dia". Frota inteira (Visão geral) e um só veículo/motorista (painel do condutor); Esc fecha.
  ['geral', 'motoristas?aba=lista'].forEach(function (r) {
    var esp = null, ponto = null;
    var dma = function (t) { var s = new Date(t * 864e5).toISOString(); return s.slice(8, 10) + '/' + s.slice(5, 7) + '/' + s.slice(0, 4); };
    var gaveta = function () { var d = document.querySelector('.drawer'); return d ? { t: d.innerText, h: (d.querySelector('h2') || {}).innerText || '', n: d.querySelectorAll('.li[data-act]').length } : null; };
    fila.push(function () { location.hash = '#/' + r; }, function () {}, function () {}, function () {
      var ds = [].slice.call(document.querySelectorAll('#view .dotcal .d[data-act=cal-day]'));
      ponto = ds.filter(function (d) { return !d.classList.contains('e'); }).pop() || null;
      if (ponto) { esp = dma(+ponto.dataset.t); ponto.focus(); ponto.dispatchEvent(new KeyboardEvent('keydown', { key: 'Enter', bubbles: true, cancelable: true })); }
    }, function () {}, function () {
      var g = gaveta(), ok = ponto && ponto.getAttribute('tabindex') === '0' && /\d\d\/\d\d\/\d{4}/.test(ponto.getAttribute('aria-label') || '');
      rel.push({ r: 'calendário · dia com dado · ' + r + ' (' + esp + ', ' + (g ? g.n : 0) + ' itens)', len: g ? g.t.length : 0, erros: erros.splice(0), sus: g && /NaN|undefined/.test(g.t) ? 1 : 0, ctx: g && /NaN|undefined/.test(g.t) ? [g.t.slice(0, 200)] : [], attr: [],
        falhou: !ok || !g || g.h !== esp || !g.n || !/Desempenho do dia/i.test(g.t) || /Sem rodagem/.test(g.t) });
      document.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true }));
    }, function () {
      var fechou = !document.querySelector('.drawer');
      // dia sem rodagem: um ponto vazio do calendário ou, se todos os dias tiverem dado, um dia antes do primeiro dado
      var d0 = document.querySelector('#view .dotcal .d[data-act=cal-day]');
      ponto = [].filter.call(document.querySelectorAll('#view .dotcal .d[data-act=cal-day]'), function (d) { return /sem rodagem/.test(d.getAttribute('aria-label')); })[0] || null;
      if (!ponto && d0) { ponto = d0.cloneNode(); ponto.dataset.t = +d0.dataset.t - 400; d0.parentNode.appendChild(ponto); }
      esp = ponto ? dma(+ponto.dataset.t) : null;
      if (!fechou) esp = 'Esc não fechou';
      if (ponto) ponto.click();
    }, function () {}, function () {
      var g = gaveta();
      rel.push({ r: 'calendário · dia sem rodagem · ' + r + ' (' + esp + ')', len: g ? g.t.length : 0, erros: erros.splice(0), sus: g && /NaN|undefined|—/.test(g.t) ? 1 : 0, ctx: g && /NaN|undefined|—/.test(g.t) ? [g.t.slice(0, 200)] : [], attr: [],
        falhou: !g || g.h !== esp || !/Sem rodagem neste dia/.test(g.t) || g.n > 0 });
      document.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true }));
    }, function () {});
  });
  // gaveta de veículo e troca de cliente
  fila.push(function () { location.hash = '#/geral'; }, function () { location.hash = '#/frota?aba=visao'; }, function () { var t = document.querySelector('#view tr.click'); if (t) t.click(); }, function () {
    var d = document.querySelector('.drawer'); rel.push({ r: 'gaveta do veículo', len: d ? d.innerText.length : 0, erros: erros.splice(0), sus: d && /NaN|undefined/.test(d.innerText) ? 1 : 0, ctx: [], attr: [], falhou: !d });
  });
  fila.push(function () { var s = document.getElementById('clientSel'); if (s && s.options.length > 1) { s.selectedIndex = 1; s.dispatchEvent(new Event('change', { bubbles: true })); } }, function () {}, function () {}, function () {}, function () { olhar('outro cliente · geral'); });
  function passo() {
    if (!fila.length) { var p = document.createElement('pre'); p.id = 'relatorio'; p.textContent = JSON.stringify(rel); document.body.appendChild(p); return; }
    try { fila.shift()(); } catch (e) { erros.push('HARNESS ' + e.message); }
    setTimeout(passo, 350);
  }
  setTimeout(passo, 2500);
}
const injetar = (html, longo) => html.replace('</body>', '<script>(' + varredura.toString() + ')(' + JSON.stringify(ROTAS) + ',' + (longo || 0) + ');</script></body>');

/* ---------- dados sintéticos no formato do servidor Go ---------- */
function dadosServidor() {
  const hoje = new Date(new Intl.DateTimeFormat('en-CA', { timeZone: 'America/Sao_Paulo' }).format(new Date()) + 'T12:00:00Z');
  const dia = (n) => new Date(hoje.getTime() - n * 864e5).toISOString().slice(0, 10);
  let s = 7; const rnd = () => ((s = (s * 16807) % 2147483647) / 2147483647);
  // semPerf: como um cliente real em que a performance não veio: sem motorista, faixa verde e motor ocioso nos registros,
  // mas com a premiação do mês (a Nota Gobrax tem de aparecer mesmo assim)
  const cli = (id, nome, nVeic, semNota, semPerf) => {
    const registros = [], motoristas = [], placas = [];
    for (let v = 0; v < nVeic; v++) placas.push('TST' + v + 'A' + (10 + v));
    placas.forEach((p, v) => {
      for (let n = 200; n >= 0; n--) {
        if (v === nVeic - 1 && n < 6) continue;                 // um veículo sem sinal
        if (rnd() < 0.25) continue;
        const km = Math.round(200 + rnd() * 300), rodou = rnd() > 0.05;
        const r = { cliente_id: id, dia: dia(n) + 'T00:00:00Z', placa: p, motorista: v === 1 ? '' : 'Motorista ' + p, rodou, km: rodou ? km : 0,
          litros: rnd() < 0.05 ? null : +(km / (1.4 + rnd() * 0.5)).toFixed(1), frenagens: rnd() < 0.1 ? null : Math.round(km * 0.2),
          frenagens_alta: Math.round(rnd() * 3), velocidade_media: 40 + rnd() * 10, odometro: 100000 + n, horas: 8,
          nota: null /* como no servidor real: a performance diária não traz nota */, faixa_verde: v === 2 ? null : 50 + rnd() * 30, motor_ocioso: 5 + rnd() * 10, embalo: 20 + rnd() * 20, freio_motor: rnd() < 0.1 ? null : 5 + rnd() * 10, piloto_automatico: 10 + rnd() * 20, tempo_excesso_velocidade: rnd() * 4, horas_motor: rodou ? 6 + rnd() * 4 : null };
        r.inicio_faixa_verde = v === 2 ? null : 40 + rnd() * 55;
        if (semPerf) { r.motorista = ''; r.faixa_verde = null; r.motor_ocioso = null; r.inicio_faixa_verde = null; r.embalo = null; r.freio_motor = null; r.piloto_automatico = null; r.tempo_excesso_velocidade = null; r.horas_motor = null; }
        registros.push(r);
        if (r.motorista) motoristas.push(r);
        // revezamento: outro motorista dirige parte do dia no veículo 0 e nunca é o principal dele (tem de aparecer em Motoristas)
        if (v === 0 && r.motorista && rodou && n % 3 === 0) motoristas.push({ ...r, motorista: 'Motorista Revezamento', km: Math.round(km / 3), litros: r.litros == null ? null : +(r.litros / 3).toFixed(1) });
      }
    });
    return { id, nome, registros, motoristas,
      odometros: placas.map((p) => ({ placa: p, odometro: 123456, coletado: dia(0) + ' 08:00:00', buscado_em: hoje.toISOString() })),
      // a Nota Gobrax real chega só aqui: por motorista e mês (v2/driversOverview)
      premiacoes: semNota ? [] : [0, 31, 62, 93].flatMap((n) => placas.filter((p, i) => i !== 1).map((p) => ({ mes: dia(n).slice(0, 7), motorista: 'Motorista ' + p,
        nota: 35 + Math.round(rnd() * 60), km: 5000, premio: rnd() < 0.5 ? 150 : null }))) };
  };
  return [cli(1, 'Cliente Teste', 8, false), cli(4, 'Cliente Sem Performance', 5, false, true), cli(2, 'Cliente Sem Nota', 4, true), { id: 3, nome: 'Cliente Novo', registros: [], motoristas: [], odometros: [], premiacoes: [] }];
}
// a mesma política do servidor Go (api/web/web.go, cspPainel): a retrospectiva tem de rodar com ela
const CSP_PAINEL = "default-src 'self'; script-src 'self' 'unsafe-inline' https://cdnjs.cloudflare.com; " +
  "style-src 'self' 'unsafe-inline' https://fonts.googleapis.com https://cdnjs.cloudflare.com; " +
  "font-src 'self' data: https://fonts.gstatic.com; img-src 'self' data: blob: https:; " +
  "connect-src 'self' https://combustivelapi.com.br https://gateway-v3.gobrax.com.br:8889; frame-ancestors 'none'; base-uri 'none'; form-action 'self'";
function retroTeste(ref) {
  ref = ref || '2026-11';
  const tri = /-T\d$/.test(ref);
  return { fict: false, cliente: 'Cliente Teste', mes_ref: ref, mes: tri ? ref.slice(-1) + 'º trimestre' : 'Novembro', ano: 2026, veiculos: 7, condutores: 9, km: 182345,
    tipo: tri ? 'trimestral' : 'mensal', periodo: tri ? 'trimestre' : 'mês', rotulo: tri ? ref.slice(-1) + 'º trimestre de 2026' : 'novembro de 2026', prep: tri ? 'do' : 'de', curto: tri ? ref.slice(-1) + 'º tri' : 'novembro',
    nota: { atual: 71.4, anterior: 68.2, serie: [{ m: 'Set', v: 66 }, { m: 'Out', v: 68.2 }, { m: 'Nov', v: 71.4 }] },
    faixaVerde: { valor: 58.3, anterior: null }, consumo: { kmlAtual: 2.71, kmlAnterior: 2.6 }, mlp: { valor: 12.4, anterior: 14.1 },
    embalo: { valor: 31.5, anterior: 29 }, distribuicao: { cortes: [70, 40], rotulos: ['Bom', 'Atenção', 'Crítico'], v: [5, 3, 1] },
    top: [{ nome: 'Ana S.', nota: 92.1 }, { nome: 'Bruno L.', nota: 88 }, { nome: 'Carla D.', nota: 85.5 }, { nome: 'Davi M.', nota: 80 }],
    destaques: [{ k: 'Mais econômico', v: 3.01, d: 2, suf: ' km/l', nome: 'Ana S.' }, { k: 'Mais quilômetros', v: 21000, d: 0, suf: ' km', nome: 'Bruno L.' }],
    evolucao: { nome: 'Carla D.', de: 70, para: 85.5 },
    atencao: { indicador: 'Excesso de Velocidade', valor: 3.2, anterior: 1.1, menorMelhor: true, escala: 5, condutores: 2, pct: 80 },
    indicadores: [{ chave: 'kml', rotulo: 'Média de consumo', unidade: ' km/L', casas: 2, valor: 2.71, anterior: 2.6, menorMelhor: false },
      { chave: 'faixa_verde', rotulo: 'Faixa Verde', unidade: '%', casas: 1, valor: 58.3, anterior: null, menorMelhor: false },
      { chave: 'motor_ocioso', rotulo: 'Motor Ligado Parado', unidade: '%', casas: 1, valor: 12.4, anterior: 14.1, menorMelhor: true },
      { chave: 'tempo_excesso_velocidade', rotulo: 'Excesso de Velocidade', unidade: '%', casas: 1, valor: 3.2, anterior: 1.1, menorMelhor: true }] };
}
function servidor(html) {
  const base = dadosServidor();
  // desligados como o servidor Go faz hoje: saem de motoristas, premiações e de /condutores; nos registros do veículo o
  // motorista fica vazio (km e litros mantidos). A lista deles vem de /condutores/desligados. Desligar/reativar muda o estado.
  const desligados = new Map([['Motorista TST3A13', '2026-11-20T10:00:00Z']]);
  const fora = (n) => desligados.has(n);
  const dadosAtuais = () => base.map((c) => Object.assign({}, c, {
    registros: c.registros.map((r) => fora(r.motorista) ? Object.assign({}, r, { motorista: '' }) : r),
    motoristas: c.motoristas.filter((r) => !fora(r.motorista)), premiacoes: c.premiacoes.filter((p) => !fora(p.motorista)) }));
  const condutores = [{ motorista: 'Motorista TST0A10', telefone: '5511999990000', dias: 3, desligado: false }, { motorista: 'Motorista TST3A13', telefone: '', dias: 2, desligado: false }];
  let dados = dadosAtuais();
  // premissas gravadas pelo painel clássico (mesmo formato): o Cliente Teste já tem diesel próprio
  const premissas = new Map([['pr-cliente-teste', { cliente: 'Cliente Teste', preco: 6.5, valorEquip: null, qtd: null, historico: [] }]]);
  // partes do resumo do gestor (as mesmas chaves de mensagem.SecoesGestor no servidor Go)
  const SECOES_G = [['nota', 'visao'], ['produtividade', 'visao'], ['condutores', 'visao'], ['kml', 'visao'], ['inicio_faixa_verde', 'indicadores'], ['embalo', 'indicadores'],
    ['motor_ocioso', 'indicadores'], ['excesso_rotacao', 'indicadores'], ['tempo_excesso_velocidade', 'indicadores'], ['piloto_automatico', 'indicadores'], ['pressao_acelerador', 'indicadores'],
    ['resumo', 'analise'], ['atencao', 'analise']].map(([chave, grupo]) => ({ chave, grupo, rotulo: 'Parte ' + chave }));
  let secoesGestor = ['nota', 'atencao'], freqGestor = ['diario', 'mensal'];
  const retroLinks = [];
  const ok = (res, d) => { res.writeHead(200, { 'Content-Type': 'application/json' }); res.end(JSON.stringify({ ok: true, dados: d })); };
  return http.createServer((req, res) => {
    const u = new URL(req.url, 'http://x');
    if (u.pathname === '/painel') { res.writeHead(200, { 'Content-Type': 'text/html; charset=utf-8', 'Content-Security-Policy': CSP_PAINEL }); return res.end(html); }
    // retrospectiva do mês: o formato de mensagem.Retrospectiva_t (com os nulos que o servidor manda)
    if (/^\/api\/v1\/clientes\/\d+\/retrospectiva$/.test(u.pathname)) return ok(res, retroTeste(u.searchParams.get('periodo') || u.searchParams.get('mes')));
    // links da retrospectiva para o cliente (retrolink no servidor Go): o token só vem na criação
    if (/^\/api\/v1\/clientes\/\d+\/retrospectiva\/links$/.test(u.pathname)) {
      if (req.method === 'POST') {
        let corpo = ''; req.on('data', (c) => { corpo += c; });
        return req.on('end', () => {
          const b = JSON.parse(corpo || '{}');
          if (!b.periodo) { res.writeHead(400, { 'Content-Type': 'application/json' }); return res.end(JSON.stringify({ ok: false, erro: 'envie o periodo' })); }
          const token = 'T'.repeat(42) + String(retroLinks.length);
          const l = { id: retroLinks.length + 1, cliente_id: 1, periodo: b.periodo, com_nomes: b.com_nomes !== false, meta_motor: b.meta_motor ?? null, diesel: b.diesel ?? null,
            criado_em: '2026-12-02T12:00:00Z', expira_em: '2027-01-01T12:00:00Z', revogado_em: null, acessos: 0, ultimo_acesso: null, ativo: true };
          retroLinks.unshift(l);
          ok(res, Object.assign({}, l, { token, caminho: '/retrospectiva/' + token }));
        });
      }
      return ok(res, retroLinks);
    }
    const rl = u.pathname.match(/^\/api\/v1\/clientes\/\d+\/retrospectiva\/links\/(\d+)$/);
    if (rl && req.method === 'DELETE') { const l = retroLinks.find((x) => x.id === +rl[1]); if (l) { l.revogado_em = '2026-12-02T13:00:00Z'; l.ativo = false; } return ok(res, { revogado: true }); }
    if (u.pathname === '/api/v1/auth/eu') return ok(res, { id: 1, nome: 'Pessoa Teste', papel: 'admin' });
    if (u.pathname === '/api/v1/painel/dados') return ok(res, dados);
    if (u.pathname === '/api/v1/base/premissas') return ok(res, [...premissas.entries()].map(([id, d]) => ({ id, dados: d })));
    const mp = u.pathname.match(/^\/api\/v1\/base\/premissas\/(.+)$/);
    if (mp && req.method === 'PUT') { let b = ''; req.on('data', (c) => { b += c; }); req.on('end', () => { premissas.set(decodeURIComponent(mp[1]), JSON.parse(b)); ok(res, null); }); return; }
    // fila de mensagens do dia, marcar/desmarcar enviada e telefone (o que o painel clássico fazia)
    if (/^\/api\/v1\/clientes\/\d+\/mensagens$/.test(u.pathname)) {
      const d = u.searchParams.get('dia');
      return ok(res, [
        { motorista: 'Motorista TST0A10', dia: d, km: 400, kml: 2.1, nota: 72, foco: 'faixa_verde', foco_rotulo: 'Faixa verde', texto: 'Olá, Motorista! Seu dia: 400 km.', enviada: null, telefone: '5511999990000' },
        { motorista: 'Motorista TST2A12', dia: d, km: 300, kml: 1.9, nota: 55, foco: '', foco_rotulo: '', texto: 'Olá! Continue assim.', enviada: '2026-01-01T10:00:00Z', telefone: '5511999990001' },
        { motorista: 'Motorista TST3A13', dia: d, km: 250, kml: 1.8, nota: 40, foco: 'motor_ocioso', foco_rotulo: 'Motor ligado parado', texto: 'Olá! Evite o motor ligado parado.', enviada: null, telefone: '' }]);
    }
    if (/^\/api\/v1\/clientes\/\d+\/mensagens\/enviada$/.test(u.pathname)) return ok(res, req.method === 'PUT' ? { enviada: new Date().toISOString() } : null);
    if (/^\/api\/v1\/clientes\/\d+\/condutores\/desligado$/.test(u.pathname)) { let b = ''; req.on('data', (c) => { b += c; }); req.on('end', () => { const j = JSON.parse(b); if (j.desligado) desligados.set(j.motorista, new Date().toISOString()); else desligados.delete(j.motorista); dados = dadosAtuais(); ok(res, { motorista: j.motorista, desligado: !!j.desligado }); }); return; }
    if (/^\/api\/v1\/clientes\/\d+\/condutores\/desligados$/.test(u.pathname)) return ok(res, [...desligados.entries()].map(([motorista, em]) => ({ motorista, desligado_em: em })));
    if (/^\/api\/v1\/clientes\/\d+\/mensagens\/telefone$/.test(u.pathname)) { let b = ''; req.on('data', (c) => { b += c; }); req.on('end', () => ok(res, { telefone: JSON.parse(b).telefone ? '5511988887777' : '' })); return; }
    // resumo do gestor (compilado da frota) e gestores da frota
    if (/^\/api\/v1\/clientes\/\d+\/mensagens\/gestor$/.test(u.pathname)) {
      const texto = 'Bom dia! Aqui está o resumo da frota Cliente Teste.';
      return ok(res, { dia: u.searchParams.get('dia'), veiculos: 3, condutores: 3, km: 950, texto, atencao: [], indicadores: [],
        gestores: [{ nome: 'Gestor Teste', telefone: '5511977776666', texto, enviada: null }, { nome: '', telefone: '5511977775555', texto, enviada: '2026-01-01T10:00:00Z' }] });
    }
    if (/^\/api\/v1\/clientes\/\d+\/mensagens\/gestor\/enviada$/.test(u.pathname)) return ok(res, { enviada: true });
    if (u.pathname === '/api/v1/mensagens/gestor/secoes') return ok(res, SECOES_G);
    if (/^\/api\/v1\/clientes\/\d+\/gestores$/.test(u.pathname)) {
      if (req.method === 'GET') return ok(res, [{ nome: 'Gestor Teste', telefone: '5511977776666', secoes: secoesGestor, frequencias: freqGestor }, { nome: 'Outro Gestor', telefone: '5511977775555', secoes: SECOES_G.map((s) => s.chave) }]);
      if (req.method === 'DELETE') return ok(res, { apagado: true });
      let b = ''; req.on('data', (c) => { b += c; }); req.on('end', () => { const j = JSON.parse(b); if (j.telefone === '5511977776666') { secoesGestor = j.secoes; freqGestor = j.frequencias || ['diario']; } ok(res, { nome: j.nome, telefone: '5511977774444', secoes: j.secoes, frequencias: j.frequencias }); }); return;
    }
    let m = u.pathname.match(/^\/api\/v1\/clientes\/(\d+)\/(ao-vivo|mensagens\/enviadas|condutores)$/);
    if (m) {
      const c = dados.find((x) => String(x.id) === m[1]);
      if (m[2] === 'ao-vivo') {
        const placas = (u.searchParams.get('placas') || '').split(',');
        return ok(res, { veiculos: placas.map((p, i) => i === 0 ? { placa: p, status: 'sem_sinal' } : { placa: p, status: ['movimento', 'ligado', 'desligado'][i % 3], lat: -23.5 - i * 0.1, lon: -46.6 - i * 0.1, min_atras: 3, velocidade: 60 }),
          rastro: { [placas[2]]: [{ data: '2026-01-01 10:00:00', lat: -23.5, lon: -46.6, status: 'movimento' }, { data: '2026-01-01 10:05:00', lat: -23.6, lon: -46.7, status: 'ligado' }] }, completo: true });
      }
      if (m[2] === 'condutores') return ok(res, condutores.filter((c) => !fora(c.motorista)));
      const mot = c.motoristas.filter((r) => r.motorista);
      const nomes = [...new Set(mot.map((r) => r.motorista))].slice(0, 3);
      return ok(res, nomes.map((n) => ({ motorista: n, dias_enviada: 3, indicadores: [], envios: mot.filter((r) => r.motorista === n).slice(-12, -1).filter((_, i) => i % 3 === 0)
        .map((r, i) => ({ dia: r.dia.slice(0, 10), nota: i === 0 ? null : 60 + i, foco: 'faixa_verde', foco_rotulo: 'Faixa verde', indicadores: ['Faixa verde'] })) })));
    }
    res.writeHead(404); res.end();
  });
}

function chromeDom(url) {
  const perfil = fs.mkdtempSync(path.join(os.tmpdir(), 'chrome-'));
  return new Promise((ok, falha) => execFile(chrome, ['--headless=new', '--disable-gpu', '--no-sandbox', '--host-resolver-rules=MAP combustivelapi.com.br 127.0.0.1', '--user-data-dir=' + perfil, '--virtual-time-budget=180000', '--dump-dom', url],
    { encoding: 'utf8', maxBuffer: 64 * 1024 * 1024, timeout: 240000 }, (e, out) => { try { fs.rmSync(perfil, { recursive: true, force: true }); } catch (x) {} e && !out ? falha(e) : ok(out); }));
}
const decod = (t) => t.replace(/&quot;/g, '"').replace(/&lt;/g, '<').replace(/&gt;/g, '>').replace(/&#39;/g, "'").replace(/&amp;/g, '&');
function relatorio(cenario, dom) {
  const m = dom.match(/<pre id="relatorio">([\s\S]*?)<\/pre>/);
  if (!m) { console.log(`XX  ${cenario}: a varredura não terminou`); return 1; }
  const rel = JSON.parse(decod(m[1]));
  // Visão geral do primeiro cliente e do segundo (sem performance): a Nota Gobrax da frota tem de ter número
  const semNota = (x) => (x.r === 'geral' || x.r === 'outro cliente · geral') && x.nota !== null && !/\d/.test(x.nota);
  const ruins = rel.filter((x) => x.erros.length || x.sus || x.attr.length || x.falhou || x.len < 20 || semNota(x));
  console.log(`${ruins.length ? 'XX' : 'ok'}  ${cenario}: ${rel.length} telas, abas e botões`);
  ruins.forEach((x) => console.log('      ' + x.r + ' ' + JSON.stringify({ erros: x.erros, texto: x.ctx, atributos: x.attr, falhou: x.falhou, tamanho: x.len, nota: x.nota })));
  // onde há mais campos sem valor: para revisar se é falta de dado da API ou falha do painel
  const vaz = rel.filter((x) => !x.r.includes('::') && x.vazios > 0).sort((a, b) => b.vazios - a.vazios).slice(0, 6);
  if (vaz.length) console.log('      campos "—" por tela: ' + vaz.map((x) => x.r + '=' + x.vazios).join(', '));
  return ruins.length;
}

/* node testes/painel-v2/rodar.js --fotos <pasta>: capturas de tela do modo plataforma, sem a varredura
   (SO=<rota> tira só a dessa tela; ESPERA=<ms> muda o tempo virtual antes da captura) */
async function fotos(dir) {
  fs.mkdirSync(dir, { recursive: true });
  const srv = servidor(fs.readFileSync(HTML, 'utf8'));
  await new Promise((r) => srv.listen(0, '127.0.0.1', r));
  for (const r of ['geral', 'retencao', 'frota', 'estudo', 'dados?aba=notaconsumo', 'dados?aba=diagnostico', 'frota?aba=mapa', 'motoristas', 'motoristas?aba=lista', 'motoristas?aba=mensagens', 'motoristas?aba=premiacao', 'gestores', 'retro', 'plano'].filter((r) => !process.env.SO || r === process.env.SO)) {
    const perfil = fs.mkdtempSync(path.join(os.tmpdir(), 'chrome-'));
    const arq = path.join(dir, r.replace(/\W+/g, '-') + '.png');
    await new Promise((ok) => execFile(chrome, ['--headless=new', '--disable-gpu', '--no-sandbox', '--host-resolver-rules=MAP combustivelapi.com.br 127.0.0.1', '--hide-scrollbars', '--force-prefers-reduced-motion', '--user-data-dir=' + perfil, '--window-size=1440,' + (process.env.ALTURA || 2600),
      '--virtual-time-budget=' + (process.env.ESPERA || 15000), '--screenshot=' + arq, 'http://127.0.0.1:' + srv.address().port + '/painel#/' + r], { timeout: 120000 }, () => ok()));
    try { fs.rmSync(perfil, { recursive: true, force: true }); } catch (x) {}
    console.log(arq);
  }
  srv.close();
}

/* ---------- verificações de cálculo (sem navegador): as contas de data.js e charts.js num contexto isolado ----------
   Carrega as mesmas partes do dist (o JS do arquivo montado, sem a interface) e confere fórmulas e coerência entre telas. */
function jsDoDist() {
  const h = fs.readFileSync(HTML, 'utf8');
  const i = h.indexOf("(function(){'use strict';"), f = h.lastIndexOf('boot();');
  if (i < 0 || f < 0) throw new Error('JS do painel não encontrado no dist');
  // o corpo do IIFE, sem chamar boot(): as funções de cálculo ficam no escopo do script
  return h.slice(i + "(function(){'use strict';".length, f).replace(/<\\\/script>/g, '</script>');
}
async function calculos() {
  const vm = require('vm');
  const ctx = vm.createContext({ console, setTimeout, clearTimeout, Intl, Date, Math, JSON, Promise, Set, Map, Object, Array, Number, String, isFinite, location: { protocol: 'file:' } });
  const teste = function () {
    const erros = []; let n = 0;
    const ok = (c, msg) => { n++; if (!c) erros.push(msg); };
    const perto = (a, b, msg, tol) => ok(a != null && b != null && Math.abs(a - b) <= (tol || 1e-6) * Math.max(1, Math.abs(b)), msg + ' (' + a + ' x ' + b + ')');
    const semNaN = (o, campos, msg) => campos.forEach((c) => ok(o[c] === null || o[c] === undefined || isFinite(o[c]), msg + ': ' + c + '=' + o[c]));
    return (async () => {
      // 1) médias ponderadas por km; campo nulo fora da média; freadas só nos dias com freada
      const a = aggregate([{ veh: 'A', t: 1, km: 100, l: 50, gr: 50, br: 10, id: null, hm: 10 }, { veh: 'A', t: 2, km: 300, l: 100, gr: 70, br: null, id: 20, hm: 5 }]);
      perto(a.kmpl, 400 / 150, 'km/l = soma km ÷ soma litros');
      perto(a.green, (100 * 50 + 300 * 70) / 400, 'faixa verde ponderada pelos km');
      perto(a.idle, 20, 'motor ocioso nulo fica fora da média');
      perto(a.br100, 10, 'freadas /100 km só nos km dos dias com freada');
      perto(a.idleHp, 20, 'parado ligado em horas só nos dias com horas e %');
      // 2) motorista que trocou de veículo no mesmo dia: um dia trabalhado, não dois
      const d = aggregate([{ veh: 'Fulano', t: 5, km: 200, l: 80 }, { veh: 'Fulano', t: 5, km: 100, l: 40 }, { veh: 'Fulano', t: 6, km: 300, l: 120 }]);
      ok(d.n === 2, 'dias trabalhados contam dias distintos (n=' + d.n + ')');
      perto(d.kmDay, 300, 'km por dia trabalhado do motorista');
      // 3) períodos: comparação nunca encosta no período atual e cai no MESMO dia da semana (volta semanas inteiras)
      ['month', '7d', '30d', '90d'].forEach((p) => ['mes', 'ant'].forEach((c) => {
        const P = resolvePeriod({ period: { preset: p }, compare: c });
        ok(P.len > 0 && P.ct < P.from && P.cf <= P.ct && P.to === T0 && P.ct - P.cf === P.to - P.from, 'período ' + p + '/' + c + ' inválido: ' + JSON.stringify({ from: P.from, to: P.to, cf: P.cf, ct: P.ct }));
        ok((P.from - P.cf) % 7 === 0 && wdOf(P.cf) === wdOf(P.from), 'período ' + p + '/' + c + ': comparação no mesmo dia da semana');
        ok(P.clen === P.eqPrev.length && P.eqCur.length === P.eqPrev.length && P.clen <= P.len, 'período ' + p + '/' + c + ': dias equivalentes em pares');
        ok(P.eqCur.concat(P.eqPrev).every((t) => wdOf(t) !== 0 && !ehFeriado(t)), 'período ' + p + '/' + c + ': sem domingo nem feriado na comparação');
      }));
      // 3b) "Mês anterior" = os mesmos dias da semana 4 semanas antes (5 se o período passa de 28 dias); hoje continua dentro
      const caso = (hoje, preset, de, ate, msg, per) => {
        const P = resolvePeriod({ period: Object.assign({ preset: preset }, per || {}), compare: 'mes' }, dIdx(hoje));
        ok(dIso(P.cf) === de && dIso(P.ct) === ate, msg + ': esperado ' + de + ' a ' + ate + ', veio ' + dIso(P.cf) + ' a ' + dIso(P.ct));
        ok(P.ct < P.from, msg + ': comparação encosta no período');
        if (!per) ok(P.to === dIdx(hoje), msg + ': hoje fica dentro do período');
        ok(/^mesmos dias da semana do mês anterior/.test(P.cmpLabel), msg + ': rótulo "' + P.cmpLabel + '"');
      };
      caso('2026-12-05', 'month', '2026-11-03', '2026-11-07', 'Mês atual 01/12–05/12');
      caso('2026-12-03', 'month', '2026-11-03', '2026-11-05', 'Mês atual 01–03/12 (ter–qui) contra ter–qui, não 01–03/11 (dom, Finados, ter)');
      caso('2026-03-31', 'month', '2026-01-25', '2026-02-24', 'Mês atual 01/03–31/03 (5 semanas antes)');
      caso('2026-01-15', 'month', '2025-12-04', '2025-12-18', 'Mês atual em janeiro volta para dezembro do ano anterior');
      caso('2026-12-10', '7d', '2026-11-06', '2026-11-12', '7 dias');
      caso('2026-12-01', 'x', '2026-09-27', '2026-10-26', 'Personalizado 01/11–30/11', { preset: 'custom', from: '2026-11-01', to: '2026-11-30' });
      const ant = resolvePeriod({ period: { preset: 'month' }, compare: 'ant' }, dIdx('2026-03-31'));
      ok(dIso(ant.cf) === '2026-01-25' && dIso(ant.ct) === '2026-02-24', 'Período anterior de 31 dias volta 5 semanas (' + dIso(ant.cf) + ' a ' + dIso(ant.ct) + ')');
      // 3b') pares sem domingo nem feriado; poucos dias = sem variação
      {
        const P = resolvePeriod({ period: { preset: 'custom', from: '2026-11-30', to: '2026-12-02' }, compare: 'mes' }, dIdx('2026-12-03'));
        ok(dIso(P.cf) === '2026-11-02' && !P.eqCur.includes(dIdx('2026-11-30')), 'segunda 30/11 sai: o par é 02/11, Finados');
        ok(P.eqCur.length === 2 && !P.cmpOk, 'só 2 dias equivalentes (mínimo ' + P.minDiasCmp + '): variação sem dado');
        const dom = resolvePeriod({ period: { preset: 'custom', from: '2026-11-29', to: '2026-12-05' }, compare: 'ant' }, dIdx('2026-12-06'));
        ok(!dom.eqCur.includes(dIdx('2026-11-29')) && dom.eqCur.length === 6, 'domingo sai dos dois lados (' + dom.eqCur.length + ' dias)');
        ok(ehFeriado(dIdx('2026-02-17')) && ehFeriado(dIdx('2026-04-03')) && ehFeriado(dIdx('2026-06-04')) && ehFeriado(dIdx('2026-11-20')) && !ehFeriado(dIdx('2026-11-03')), 'feriados: Carnaval, Sexta-feira Santa, Corpus Christi e Consciência Negra');
      }
      // 3c) saudação do topo pelo horário de Brasília
      [['08:00', 'Bom dia'], ['14:59', 'Bom dia'], ['15:00', 'Boa tarde'], ['20:59', 'Boa tarde'], ['21:00', 'Boa noite'], ['07:59', 'Boa noite'], ['02:00', 'Boa noite']]
        .forEach(([hz, esp]) => { const g = saudacao(new Date('2026-12-01T' + hz + ':00Z')); ok(g === esp, 'saudação às ' + hz + ' UTC: ' + g + ' (esperado ' + esp + ')'); });
      // 3d) motorista desligado: sai das telas de motoristas e da premiação; totais da frota e do veículo não mudam
      {
        const regs = [], mots = [];
        for (let n = 0; n < 20; n++) {
          const dia = dIso(T0 - n) + 'T00:00:00Z';
          regs.push({ dia, placa: 'DSL1A11', motorista: 'Fulano Desligado', rodou: true, km: 300, litros: 150 });
          regs.push({ dia, placa: 'DSL2A22', motorista: 'Ciclano Ativo', rodou: true, km: 200, litros: 100 });
          mots.push({ dia, placa: 'DSL1A11', motorista: 'Fulano Desligado', rodou: true, km: 300, litros: 150 });
          mots.push({ dia, placa: 'DSL2A22', motorista: 'Ciclano Ativo', rodou: true, km: 200, litros: 100 });
          if (n % 4 === 0) { regs.push({ dia, placa: 'DSL1A11', motorista: 'Beltrano Reserva', rodou: false, km: 0, litros: 0 }); mots.push({ dia, placa: 'DSL1A11', motorista: 'Beltrano Reserva', rodou: true, km: 10, litros: 5 }); }
        }
        const raw = { id: 990, nome: 'Teste Desligado', registros: regs, motoristas: mots, odometros: [], desligados: ['fulano  desligado'],
          premiacoes: [{ mes: dIso(T0).slice(0, 7), motorista: 'Fulano Desligado', nota: 80, km: 100 }, { mes: dIso(T0).slice(0, 7), motorista: 'Ciclano Ativo', nota: 60, km: 100 }] };
        const f = fleetFromServer(raw); f.byId = Object.fromEntries(f.vehicles.map((v) => [v.id, v]));
        CLIENT_DEFS.push({ id: '990', name: 'Teste Desligado', start: dIso(T0 - 19), units: 2, unit: 100, vehicles: 2 });
        DB.fleets['990'] = f; aplicaDesl('990'); DB.bump();
        const D = DB.fleets['990' + DRV_SUF];
        ok(D && D.vehicles.length === 2 && !D.vehicles.some((v) => /Fulano/.test(v.id)), 'desligado fora da lista de motoristas: ' + (D ? D.vehicles.map((v) => v.id).join(', ') : 'sem frota'));
        ok(D && !D.recs.some((r) => /Fulano/.test(r.veh)), 'desligado fora dos registros por motorista');
        const fm = metrics('990', ST, T0 - 19, T0);
        perto(fm.km, 20 * 500, 'km da frota continua com o que o desligado rodou');
        perto(fm.byVeh.DSL1A11.km, 20 * 300, 'km do veículo do desligado continua');
        ok(f.byId.DSL1A11.driver === 'Beltrano Reserva', 'veículo do desligado mostra o próximo motorista (' + f.byId.DSL1A11.driver + ')');
        const dm = metrics('990' + DRV_SUF, ST, T0 - 19, T0);
        ok(!Object.keys(dm.byVeh).some((k) => /Fulano/.test(k)), 'métricas por motorista sem o desligado');
        REAL.on = true;
        const pr = premiacao('990', ST, dIso(T0).slice(0, 7));
        REAL.on = false;
        ok(pr.length === 1 && pr[0].name === 'Ciclano Ativo', 'premiação sem o desligado: ' + pr.map((x) => x.name).join(', '));
        setDesl('990', 'Fulano Desligado', false);
        ok(DB.fleets['990' + DRV_SUF].vehicles.some((v) => v.id === 'Fulano Desligado'), 'reativar devolve o motorista');
        ok(f.byId.DSL1A11.driver === 'Fulano Desligado', 'reativar devolve o motorista principal do veículo');
        perto(metrics('990', ST, T0 - 19, T0).km, 20 * 500, 'km da frota igual depois de reativar');
        // sem desligados (servidor já filtrou): nada some
        const raw2 = Object.assign({}, raw, { id: 991, desligados: undefined }); const f2 = fleetFromServer(raw2); f2.byId = Object.fromEntries(f2.vehicles.map((v) => [v.id, v]));
        DB.fleets['991'] = f2; aplicaDesl('991');
        ok(DB.fleets['991' + DRV_SUF].vehicles.length === 3, 'sem desligados a lista de motoristas fica inteira');
        CLIENT_DEFS.pop(); ['990', '991'].forEach((k) => { delete DB.fleets[k]; delete DB.fleets[k + DRV_SUF]; }); DB.bump();
      }
      const inv = resolvePeriod({ period: { preset: 'custom', from: dIso(T0 - 3), to: dIso(T0 - 10) }, compare: 'ant' });
      ok(inv.len === 8 && inv.from === T0 - 10, 'personalizado com datas invertidas');
      try { const vaz = resolvePeriod({ period: { preset: 'custom', from: '', to: '' }, compare: 'ant' }); ok(vaz.len === 30 && isFinite(vaz.from), 'personalizado sem datas vira 30 dias'); }
      catch (e) { ok(false, 'personalizado sem datas: ' + e.message); }
      // 4) índice de saúde: 1 dia do mês atual contra 30 do anterior, no mesmo ritmo diário, não é queda de engajamento
      const H = health({ km: 500, len: 1, n: 10, active: 10, dataDays: 1, score: null, kmpl: 2, byVeh: {} },
        { km: 15000, len: 30, n: 300, active: 30, dataDays: 30, score: null, kmpl: 2, byVeh: {} }, DEFAULT_RULES, null, null);
      const eng = H.signals.find((s) => s.k === 'eng');
      ok(eng && eng.risk === 0, 'engajamento com janelas de tamanhos diferentes (risco ' + (eng && eng.risk) + ')');
      ok(H.idx >= 0 && H.idx <= 100 && isFinite(H.idx), 'índice de saúde entre 0 e 100');
      // 5) cliente simulado inteiro: coerência entre telas
      for (const def of CLIENT_DEFS) {
        await DB.load(def.id);
        const P = resolvePeriod({ period: { preset: '30d' }, compare: 'ant' });
        const cur = metrics(def.id, ST, P.from, P.to), prev = metrics(def.id, ST, P.cf, P.ct);
        semNaN(cur, ['km', 'l', 'kmpl', 'kmDay', 'br100', 'green', 'idle', 'score', 'speed'], def.id + ' métricas');
        perto(Object.values(cur.byVeh).reduce((s, v) => s + v.km, 0), cur.km, def.id + ': km da frota = soma dos veículos');
        perto(Object.values(cur.byVeh).reduce((s, v) => s + v.l, 0), cur.l, def.id + ': litros da frota = soma dos veículos');
        const price = 6.5, ec = econOf(cur, price), gl = gainsLosses(cur, prev, price);
        if (ec.money != null) perto(gl.reduce((s, g) => s + g.money, 0), ec.money, def.id + ': ganhos − perdas = diesel economizado', 1e-9);
        const B = baseOf(def.id);
        ok(B.pIni[1] < B.pAgora[0], def.id + ': linha de base e "agora" não se sobrepõem ' + JSON.stringify([B.pIni, B.pAgora]));
        const st = study(def.id, ST, price);
        if (!st.noBase) {
          const em = st.months.reduce((s, m) => s + m.econ, 0), ew = st.weeks.length ? st.weeks[st.weeks.length - 1].cum : 0, ed = st.days.reduce((s, x) => s + x.econ, 0);
          perto(em, st.econ, def.id + ': economia = soma dos meses');
          perto(ew, st.econ, def.id + ': economia acumulada das semanas = dos meses', 1e-6);
          perto(ed, st.econ, def.id + ': economia dia a dia = dos meses', 1e-6);
          perto(st.weeks[st.weeks.length - 1].cumI, st.inv, def.id + ': investimento das semanas = dos meses', 1e-6);
          perto(st.days.reduce((s, x) => s + x.inv, 0), st.inv, def.id + ': investimento dia a dia = dos meses', 1e-6);
          const rs = validRecs(def.id, ST).filter((r) => r.t >= st.ps);
          perto(litBase(rs, B.veh).lit, st.months.reduce((s, m) => s + m.lit, 0), def.id + ': litros economizados desde o início (cada veículo contra a própria base)');
          // linha de base: o primeiro mês cheio, por veículo, com o mínimo de km
          const mi = new Date(B.pIni[0] * DAY), mf = new Date((B.pIni[1] + 1) * DAY);
          ok(mi.getUTCDate() === 1 && mf.getUTCDate() === 1 && B.pIni[0] >= st.ps, def.id + ': linha de base é um mês cheio depois do início (' + dIso(B.pIni[0]) + ' a ' + dIso(B.pIni[1]) + ')');
          const fm = metrics(def.id, ST, B.pIni[0], B.pIni[1]);
          ok(Object.keys(B.veh).every((id) => fm.byVeh[id] && fm.byVeh[id].km >= ST.rules.minKmBase && Math.abs(fm.byVeh[id].kmpl - B.veh[id]) < 1e-9), def.id + ': base de cada veículo = o consumo dele no mês de base');
          // a economia do período (C.ec) é a soma das contribuições dos veículos (gainsLosses)
          const ec = econOf(cur, price), gl = gainsLosses(cur, null, price);
          perto(gl.reduce((s, g) => s + g.liters, 0), ec.lit, def.id + ': economia do período = soma dos veículos', 1e-6);
        }
        // 6) filtro por veículo não reaproveita o cache de outro veículo
        const ids = Object.keys(cur.byVeh).slice(0, 2);
        if (ids.length === 2) {
          const m1 = metrics(def.id, ST, P.from, P.to, (x) => x === ids[0]), m2 = metrics(def.id, ST, P.from, P.to, (x) => x === ids[1]);
          perto(m1.km, cur.byVeh[ids[0]].km, def.id + ': metrics filtrado (1º veículo)'); perto(m2.km, cur.byVeh[ids[1]].km, def.id + ': metrics filtrado (2º veículo)');
        }
        // 7) granularidades em ordem do tempo, sem buracos nem sobreposição
        const C = { cid: def.id, def, P };
        for (const g of ['semana', 'quinzena', 'mes']) {
          const bs = buckets(C, g, null);
          bs.forEach((b, i) => { ok(b.from <= b.to, g + ' com início depois do fim'); if (i) ok(b.from === bs[i - 1].to + 1, def.id + ' ' + g + ' fora de ordem: ' + bs[i - 1].label + ' → ' + b.label); });
        }
        // 8) premiação: ordenada pela nota, sem NaN
        for (const ym of premMonths(def.id, ST)) {
          const rows = premiacao(def.id, ST, ym);
          rows.forEach((r, i) => { ok(isFinite(r.score) && isFinite(r.bonus) && r.bonus >= 0, def.id + ' premiação ' + ym + ' com número inválido'); if (i) ok(rows[i - 1].score >= r.score, def.id + ' premiação ' + ym + ' fora de ordem'); });
        }
      }
      // 9) gráficos: sem NaN/Infinity no SVG, inclusive com valores vazios e negativos
      const svgs = [dailyBars([null, 0.2, 0.5, null], ['a', 'b', 'c', 'd'], { avg: 0.3 }), dailyBars([null, null], ['a', 'b'], {}),
        monthBars([{ label: 'jan', inv: 1000, econ: -1500, kmpl: 2 }, { label: 'fev', inv: 1000, econ: 2500, kmpl: null }], { base: 2.1, sub: true, extra: true }),
        scatter([{ id: 'a', x: 2, y: 5, tip: '' }, { id: 'b', x: 2.2, y: -3, tip: '' }], { xMid: 9, yMid: 0, q: ['', '', '', ''], xl: '', yl: '' }),
        radar(radarAxes({ kmpl: 2, br100: 10, green: null, idle: 5, score: 60, kmDay: 300 }, null, { kmpl: 2.1, br100: 12, green: null, idle: 6, score: 65, kmDay: 320 })),
        diverging([{ l: 'x', v: 0 }, { l: 'y', v: -10 }]), compRows([{ id: 'a', name: 'A', val: 2, prev: null, ch: null }], { avg: null, up: true, d: 2, u: '' })];
      svgs.forEach((s, i) => ok(!/NaN|Infinity|undefined/.test(s), 'gráfico ' + i + ' com NaN/Infinity/undefined'));
      ok(/text-anchor="end">−R\$ /.test(monthBars([{ label: 'jan', inv: 100, econ: -1500 }], {})), 'eixo de R$ negativo como −R$');
      // 10) acompanhamento de 50 dias (8 semanas do calendário com as pontas): base e "agora" não se sobrepõem
      const t50 = { id: 't50', name: 'T50', start: dIso(T0 - 49), units: 1, unit: 100, vehicles: 1 };
      const recs = []; for (let t = T0 - 49; t <= T0; t++) recs.push({ t, date: dIso(t), veh: 'A', km: 300, l: 150 });
      CLIENT_DEFS.push(t50); DB.fleets.t50 = { vehicles: [{ id: 'A', driver: 'A' }], byId: { A: { id: 'A', driver: 'A' } }, recs, prem: [] };
      const B50 = baseOf('t50');
      ok(B50.pIni[1] < B50.pAgora[0], '50 dias: linha de base e "agora" se sobrepõem ' + JSON.stringify([B50.pIni, B50.pAgora]));
      CLIENT_DEFS.pop(); delete DB.fleets.t50; DB.bump();
      ok(!/<text[^>]*>Faixa verde</.test(svgs[4]), 'radar sem eixo quando a frota não tem o indicador');
      return { n, erros };
    })();
  };
  vm.runInContext(jsDoDist() + '\n;globalThis.__teste=' + teste.toString() + ';', ctx, { filename: 'analise-de-frota.js' });
  let r;
  try { r = await ctx.__teste(); } catch (e) { r = { n: 0, erros: ['exceção nas contas: ' + (e && e.stack || e)] }; }
  console.log(`${r.erros.length ? 'XX' : 'ok'}  cálculos: ${r.n} verificações`);
  r.erros.slice(0, 30).forEach((e) => console.log('      ' + e));
  return r.erros.length;
}

/* a retrospectiva (painel-v2/src/retrospectiva.html) com os dados no formato do servidor e com o mínimo (sem nota,
   sem consumo do mês anterior, sem atenção): todas as telas montadas, sem erro e sem NaN/undefined */
async function retrospectiva(tmp) {
  const tpl = fs.readFileSync(path.join(RAIZ, 'painel-v2', 'src', 'retrospectiva.html'), 'utf8');
  const minimo = { fict: false, cliente: 'Cliente Mínimo', mes: 'Outubro', ano: 2026, veiculos: 1, condutores: 1, km: 900, nota: null, faixaVerde: null,
    consumo: { kmlAtual: 2.2, kmlAnterior: null }, mlp: { valor: 9, anterior: null }, embalo: null, distribuicao: null, top: [], destaques: [], evolucao: null, atencao: null };
  let falhas = 0;
  // projeto e mensagens: o que o painel calcula e manda junto (retroProjeto e retroMensagens em views_e.js)
  const extras = { projeto: { inicio: '2026-06-02', base: 'primeiras 4 semanas do projeto, de 02/06 a 29/06', kmlBase: 2.41, kmlAtual: 2.71, litrosPeriodo: 7400, litrosTotal: 31250, reais: 193750, notaIni: 61.2, mesNotaIni: 'jun 2026', notaAtual: 71.4, kmDiaIni: 410, kmDiaAtual: 436 },
    mensagens: { total: 212, condutores: 9, notaIni: 66.1, notaFim: 71.2, serie: [{ m: '01/11', n: 7, v: 66.1 }, { m: '02/11', n: 0, v: null }, { m: '03/11', n: 8, v: 68 }, { m: '04/11', n: 9, v: 71.2 }] } };
  const completa = (ref) => Object.assign(retroTeste(ref), { mlp: { valor: 12.4, anterior: 14.1, meta: 10 }, consumo: { kmlAtual: 2.71, kmlAnterior: 2.6, diesel: 6.2 } }, extras);
  // escolhidas no painel: só a nota e o projeto (mais a abertura e o encerramento)
  const algumas = Object.assign(completa('2026-11'), { telas: ['nota', 'projeto'] });
  for (const [nome, d, minTelas, maxTelas] of [['completa', completa('2026-11'), 16], ['mínima', minimo, 4], ['trimestral', completa('2026-T3'), 16], ['só algumas telas', algumas, 4, 4]]) {
    const espia = '<script>window.__erros=[];addEventListener("error",function(e){__erros.push(e.message)});setTimeout(function(){var p=document.createElement("pre");p.id="relretro";' +
      'var tx=document.getElementById("scroll").innerText;p.textContent=JSON.stringify({telas:document.querySelectorAll("section.sl").length,erros:__erros,ruim:(tx.match(/NaN|undefined|Infinity|null/g)||[]).length,mes:/mês/i.test(tx)});document.body.appendChild(p)},3000)<\/script>';
    const html = '<!doctype html><meta charset="utf-8">' + espia + tpl.replace(/\/\*RETRO_DATA_START\*\/[\s\S]*?\/\*RETRO_DATA_END\*\//, () => '/*RETRO_DATA_START*/' + JSON.stringify(d) + '/*RETRO_DATA_END*/');
    const arq = path.join(tmp, 'retro-' + nome.normalize('NFD').replace(/[^a-z]/g, '') + '.html');
    fs.writeFileSync(arq, html);
    const dom = await chromeDom('file:///' + arq.replace(/\\/g, '/'));
    const m = dom.match(/<pre id="relretro">([\s\S]*?)<\/pre>/), r = m ? JSON.parse(decod(m[1])) : null;
    // no trimestral nenhum texto pode falar em "mês"
    const ruim = !r || r.erros.length || r.ruim || r.telas < minTelas || (maxTelas && r.telas > maxTelas) || (d.tipo === 'trimestral' && r.mes);
    console.log(`${ruim ? 'XX' : 'ok'}  retrospectiva ${nome}: ${r ? r.telas + ' telas' + (r.erros.length ? ', erros ' + r.erros.join('; ') : '') + (r.ruim ? ', ' + r.ruim + ' NaN/undefined/null' : '') : 'não montou'}`);
    falhas += ruim ? 1 : 0;
  }
  return falhas;
}

(async () => {
  if (!fs.existsSync(HTML)) { console.error('Rode antes: python painel-v2/build.py'); process.exit(1); }
  // --servir [porta]: só o servidor de teste no ar (para abrir /painel no navegador e conferir à mão)
  const iS = process.argv.indexOf('--servir');
  if (iS > 0) { const sv = servidor(fs.readFileSync(HTML, 'utf8')); sv.listen(+process.argv[iS + 1] || 8088, '127.0.0.1', () => console.log('http://127.0.0.1:' + sv.address().port + '/painel')); return; }
  const iF = process.argv.indexOf('--fotos');
  if (iF > 0) { await fotos(process.argv[iF + 1] || path.join(os.tmpdir(), 'painel-v2-fotos')); return; }
  const html = injetar(fs.readFileSync(HTML, 'utf8'));
  let falhas = 0;
  falhas += await calculos();
  if (process.argv.includes('--so-calculos')) process.exit(falhas ? 1 : 0);
  const tmp = fs.mkdtempSync(path.join(os.tmpdir(), 'painel-v2-'));
  const arq = path.join(tmp, 'painel.html');
  fs.writeFileSync(arq, html);
  falhas += relatorio('modo demonstração (dados simulados)', await chromeDom('file:///' + arq.replace(/\\/g, '/') + '#/geral'));
  const srv = servidor(html);
  await new Promise((r) => srv.listen(0, '127.0.0.1', r));
  falhas += relatorio('modo plataforma (dados no formato do servidor)', await chromeDom('http://127.0.0.1:' + srv.address().port + '/painel#/geral'));
  srv.close();
  const srv2 = servidor(injetar(fs.readFileSync(HTML, 'utf8'), 150));
  await new Promise((r) => srv2.listen(0, '127.0.0.1', r));
  falhas += relatorio('modo plataforma com período de 150 dias', await chromeDom('http://127.0.0.1:' + srv2.address().port + '/painel#/geral'));
  srv2.close();
  falhas += await retrospectiva(tmp);
  fs.rmSync(tmp, { recursive: true, force: true });
  process.exit(falhas ? 1 : 0);
})();
