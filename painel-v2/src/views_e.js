/* =====================================================================
   TELA · Retrospectiva do mês (estilo "Wrapped")
   Os números do mês fechado vêm do servidor (/clientes/:id/retrospectiva) e entram na tela animada
   src/retrospectiva.html, que o build embute em RETRO_TPL. A plataforma não tem meta por grupo de bonificação
   nem agrupamento por rota: as telas comparam com o mês anterior e a de rotas fica de fora. A meta de motor ligado
   parado e o preço do diesel são os das Regras do painel. "Baixar para o cliente" gera o HTML com só os números e os
   nomes abreviados ("Marcos T."), para mandar ao gestor da própria empresa.
   ===================================================================== */
const RETROD={};
const MESES_RETRO=['janeiro','fevereiro','março','abril','maio','junho','julho','agosto','setembro','outubro','novembro','dezembro'];
const mesAddRetro=(m,n)=>{const [a,b]=m.split('-').map(Number);return new Date(Date.UTC(a,b-1+n,1)).toISOString().slice(0,7)};
const mesRotRetro=m=>MESES_RETRO[+m.slice(5)-1]+' de '+m.slice(0,4);
const recarregaRetro=()=>{if(CUR_ROUTE==='retro')softRender()};
function retroDe(C,mes){
  const k=(C.rcid||C.cid)+'|'+mes;
  if(!RETROD[k]){RETROD[k]={busy:true};srv('/api/v1/clientes/'+C.def.srvId+'/retrospectiva?mes='+mes).then(r=>{RETROD[k]={r:r||{}}}).catch(e=>{RETROD[k]={err:e.message}}).finally(recarregaRetro)}
  return RETROD[k];
}
/* os dados do servidor com as regras do painel (meta de motor ligado parado e diesel) */
function retroDados(C,r){
  const d=JSON.parse(JSON.stringify(r));d.fict=false;
  if(d.mlp&&ST.rules.idleMeta!=null)d.mlp.meta=ST.rules.idleMeta;
  if(d.consumo&&C.price>0)d.consumo.diesel=C.price;
  return d;
}
/* a página pronta: o bloco de dados do template trocado pelos números do cliente (sem "<" cru dentro do script) */
const RETRO_DOC='<!doctype html><html lang="pt-BR"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1,viewport-fit=cover">';
const retroHtml=d=>RETRO_DOC+RETRO_TPL.replace(/\/\*RETRO_DATA_START\*\/[\s\S]*?\/\*RETRO_DATA_END\*\//,()=>'/*RETRO_DATA_START*/'+JSON.stringify(d).replace(/</g,'\\u003c')+'/*RETRO_DATA_END*/');
let RETRO_ATUAL=null;
/* a tela animada avisa quando montou: fica no iframe (data-telas) */
if(typeof window!=='undefined')window.addEventListener('message',e=>{const f=document.getElementById('retro-frame');if(f&&e.source===f.contentWindow&&e.data&&e.data.type==='retro-pronta')f.dataset.telas=e.data.telas});
function vRetro(C){
  const ult=mesAddRetro(TODAY.slice(0,7),-1);
  if(!S.u.retroMes||S.u.retroMes>ult)S.u.retroMes=ult;
  const mes=S.u.retroMes,rot=mesRotRetro(mes);RETRO_ATUAL=null;
  const nav=`<div class="row"><button class="btn sm ghost" data-act="retro-mes" data-v="-1" aria-label="Mês anterior" style="transform:scaleX(-1)">${ico('chev',14)}</button><b style="min-width:150px;text-align:center">${esc(rot)}</b><button class="btn sm ghost" data-act="retro-mes" data-v="1" aria-label="Próximo mês"${mes>=ult?' disabled':''}>${ico('chev',14)}</button></div>`;
  const head=pageH('Retrospectiva do mês',`${esc(C.def.name)} · o mês da frota em telas animadas, para apresentar ou mandar ao gestor do cliente`,nav);
  if(!REAL.on)return head+'<div class="card rise"><div class="empty"><b>Retrospectiva só na plataforma</b>Abra o painel pelo servidor (/painel) para ver com os dados do cliente.</div></div>';
  const x=retroDe(C,mes);
  if(x.busy)return head+'<div class="skel" style="min-height:420px"></div>';
  if(x.err)return head+`<div class="card rise"><div class="empty"><b>Não foi possível carregar</b>${esc(x.err)}</div></div>`;
  const r=x.r;
  if(!r.veiculos)return head+`<div class="card rise"><div class="empty"><b>Nenhum veículo rodou em ${esc(rot)}</b>Escolha outro mês.</div></div>`;
  const d=retroDados(C,r);RETRO_ATUAL={nome:C.def.name,mes,html:retroHtml(d)};
  const falta=[!d.nota&&'nota da premiação',!(d.consumo&&d.consumo.kmlAnterior&&d.consumo.kmlAtual>d.consumo.kmlAnterior)&&'economia de diesel (o consumo não melhorou ou falta o mês anterior)',
    !d.faixaVerde&&'faixa verde',!(d.top&&d.top.length>=3)&&`pódio (menos de 3 condutores com nota e ${fmt.n(1500)} km)`,!d.evolucao&&'maior evolução',!d.atencao&&'ponto de atenção (nenhum indicador piorou)'].filter(Boolean);
  return head+`<div class="grid g-main" style="align-items:start">
  <div class="card rise" style="padding:0;overflow:hidden;background:#0b0b0c"><iframe id="retro-frame" title="Retrospectiva de ${esc(rot)}" sandbox="allow-scripts" allow="fullscreen; autoplay" srcdoc="${esc(RETRO_ATUAL.html)}" style="display:block;width:100%;height:min(78vh,760px);border:0"></iframe></div>
  <div class="card rise stack">${cardH('Com os dados do cliente',`${fmt.n(r.veiculos)} veículos · ${fmt.n(r.condutores)} condutores · ${fmt.n(r.km)} km em ${esc(rot)}`)}
    <div class="row" style="gap:8px;flex-wrap:wrap"><button class="btn sm primary" data-act="retro-full">Tela cheia</button><button class="btn sm ghost" data-act="retro-baixar">${ico('download',14)} Baixar para o cliente</button></div>
    <div class="xs muted">Tudo é comparado com o mês anterior, porque a plataforma não tem a meta do grupo de bonificação. Meta de motor ligado parado (${fmt.n(ST.rules.idleMeta)}%) e diesel (${fmt.brl(C.price,2)}) são os das Regras.</div>
    <div class="xs muted">Pódio, destaques e maior evolução só com condutores acima de ${fmt.n(1500)} km no mês. Nomes abreviados; condutores desligados ficam de fora.</div>
    <div class="xs muted">O arquivo baixado tem só os números e os nomes abreviados: abre em qualquer navegador e pode ir para o gestor da própria empresa.</div>
    ${falta.length?`<div class="xs muted"><b>Telas que ficaram de fora:</b> ${esc(falta.join('; '))}.</div>`:''}
  </div></div>`;
}
const retroArquivo=x=>'retrospectiva-'+String(x.nome||'cliente').normalize('NFD').replace(/[\u0300-\u036f]/g,'').toLowerCase().replace(/[^a-z0-9]+/g,'-').replace(/^-|-$/g,'')+'-'+x.mes+'.html';
