/* =====================================================================
   TELA · Retrospectiva (estilo "Wrapped") — mensal, trimestral, semestral ou anual
   Os números do período fechado vêm do servidor (/clientes/:id/retrospectiva?periodo=) e entram na tela animada
   src/retrospectiva.html, que o build embute em RETRO_TPL. Período: 2026-11 (mês), 2026-T3 (trimestre), 2026-S2
   (semestre) ou 2026 (ano), sempre comparado com o período anterior do mesmo tamanho. A plataforma não tem meta por
   grupo de bonificação nem agrupamento por rota: as telas comparam com o período anterior e a de rotas fica de fora.
   A meta de motor ligado parado e o preço do diesel são os das Regras do painel.
   "Link para o cliente": o servidor gera um link (/retrospectiva/<token>) que abre sem login, só com a retrospectiva
   daquele cliente e período; vence em 7, 30 ou 90 dias e pode ser revogado. O token só aparece na hora de gerar.
   ===================================================================== */
const RETROD={},RLINKS={};
let RLINK_NOVO=null;
const MESES_RETRO=['janeiro','fevereiro','março','abril','maio','junho','julho','agosto','setembro','outubro','novembro','dezembro'];
const RETRO_TIPOS=[['mensal','Mensal'],['trimestral','Trimestral'],['semestral','Semestral'],['anual','Anual']];
const tamRetro=t=>({trimestral:3,semestral:6,anual:12}[t]||1);
/* [ano, primeiro mês (1-12), tipo] da referência do período */
function iniRetro(ref){const m=String(ref).match(/^(\d{4})(?:-(\d{2})|-T(\d)|-S(\d))?$/);if(!m)return null;const a=+m[1];return m[2]?[a,+m[2],'mensal']:m[3]?[a,(m[3]-1)*3+1,'trimestral']:m[4]?[a,(m[4]-1)*6+1,'semestral']:[a,1,'anual']}
function refRetro(tipo,a,mes){const d=new Date(Date.UTC(a,mes-1,1));a=d.getUTCFullYear();mes=d.getUTCMonth()+1;
  return tipo==='trimestral'?a+'-T'+(((mes-1)/3|0)+1):tipo==='semestral'?a+'-S'+(((mes-1)/6|0)+1):tipo==='anual'?String(a):a+'-'+String(mes).padStart(2,'0')}
const addRetro=(ref,n)=>{const [a,m,t]=iniRetro(ref);return refRetro(t,a,m+n*tamRetro(t))};
/* o último período já fechado do tipo (o anterior ao que contém hoje) */
function ultRetro(tipo){const [a,m]=TODAY.slice(0,7).split('-').map(Number),t=tamRetro(tipo);return refRetro(tipo,a,Math.floor((m-1)/t)*t+1-t)}
function rotRetro(ref){const x=iniRetro(ref);if(!x)return String(ref);const [a,m,t]=x;
  return t==='trimestral'?((m-1)/3+1)+'º trimestre de '+a:t==='semestral'?((m-1)/6+1)+'º semestre de '+a:t==='anual'?String(a):MESES_RETRO[m-1]+' de '+a}
const palavraRetro=t=>({trimestral:'trimestre',semestral:'semestre',anual:'ano'}[t]||'mês');
const recarregaRetro=()=>{if(CUR_ROUTE==='retro')softRender()};
function retroDe(C,ref){
  const k=(C.rcid||C.cid)+'|'+ref;
  if(!RETROD[k]){RETROD[k]={busy:true};srv('/api/v1/clientes/'+C.def.srvId+'/retrospectiva?periodo='+encodeURIComponent(ref)).then(r=>{RETROD[k]={r:r||{}}}).catch(e=>{RETROD[k]={err:e.message}}).finally(recarregaRetro)}
  return RETROD[k];
}
function retroLinks(C,forcar){
  const k=C.def.srvId;
  if(!RLINKS[k]||forcar){RLINKS[k]=Object.assign({},RLINKS[k],{busy:true});srv('/api/v1/clientes/'+k+'/retrospectiva/links').then(l=>{RLINKS[k]={l:l||[]}}).catch(e=>{RLINKS[k]={err:e.message,l:[]}}).finally(recarregaRetro)}
  return RLINKS[k];
}
/* telas que dá para escolher ao mandar ao cliente (as mesmas chaves do servidor, mensagem.TelasRetro); a abertura e o
   encerramento sempre vão */
const RETRO_TELAS=[['km','Quilômetros rodados'],['nota','Nota média da frota'],['projeto','Desde o início do projeto (diesel a menos e evolução)'],
  ['faixaVerde','Faixa Verde'],['diesel','Diesel economizado no período'],['mlp','Motor ligado parado'],['indicadores','Todos os indicadores Gobrax'],
  ['mensagens','Mensagens enviadas e Nota Gobrax'],['distribuicao','Condutores por faixa de nota'],['podio','Pódio dos condutores'],
  ['destaques','Destaques por categoria'],['evolucao','Maior evolução'],['serie','Evolução da nota mês a mês'],['atencao','Ponto de atenção']];
/* telas escolhidas (S.u.retroTelas; null = todas) */
const retroTelasSel=()=>Array.isArray(S.u.retroTelas)?S.u.retroTelas:RETRO_TELAS.map(([k])=>k);
/* dentro das telas: os itens de "Desde o início do projeto" e os indicadores (S.u.retroPj e S.u.retroInds; null = todos) */
const RETRO_PJ=[['litros','Litros de diesel a menos'],['reais','Economia em reais'],['kml','km/L no início e agora'],['nota','Evolução da Nota Gobrax'],['kmdia','Km por veículo por dia']];
const retroPjSel=()=>Array.isArray(S.u.retroPj)?S.u.retroPj:RETRO_PJ.map(([k])=>k);
const retroIndSel=r=>Array.isArray(S.u.retroInds)?S.u.retroInds:((r&&r.indicadores)||[]).map(i=>i.chave);
/* primeiro e último dia (índices) do período da retrospectiva */
function diasRetro(ref){const [a,m,t]=iniRetro(ref);const ini=dIdx(a+'-'+String(m).padStart(2,'0')+'-01');return[ini,Math.round(Date.UTC(a,m-1+tamRetro(t),1)/DAY)-1]}
/* desde o início do projeto Gobrax até o fim do período: a mesma linha de base da tela Estudo do projeto
   (cada veículo: km rodados ÷ o km/L dele no mês de base − litros usados), a nota da premiação no primeiro mês com nota
   e a produtividade */
function retroProjeto(C,ref,r){
  const B=baseOf(C.cid);if(!B||!B.base)return null;
  const [ini,fim]=diasRetro(ref);if(fim<B.ps)return null;
  const per=metrics(C.cid,ST,Math.max(ini,B.ps),fim),tudo=metrics(C.cid,ST,B.ps,fim);
  const lit=m=>{if(!m||!m.km)return null;const rs=validRecs(C.cid,ST).filter(x=>x.t>=m.from&&x.t<=m.to);return litBase(rs,B.veh).lit};
  const meses=((C.st&&C.st.months)||[]).filter(m=>m.ym<=dIso(fim).slice(0,7)&&m.score!=null&&isFinite(m.score));
  const n=v=>v!=null&&isFinite(v)?Math.round(v*100)/100:null;
  const litT=lit(tudo);
  return{inicio:dIso(B.ps),base:`${B.rotIni} do projeto, de ${fmt.dm(dIso(B.pIni[0]))} a ${fmt.dm(dIso(B.pIni[1]))}`,kmlBase:n(B.base),kmlAtual:n(per.kmpl),
    litrosPeriodo:n(lit(per)),litrosTotal:n(litT),reais:litT!=null&&C.price>0?n(litT*C.price):null,
    notaIni:meses.length?n(meses[0].score):null,mesNotaIni:meses.length?meses[0].label:'',notaAtual:r&&r.nota?n(r.nota.atual):null,
    kmDiaIni:n(B.first&&B.first.kmDay),kmDiaAtual:n(per.kmDay)};
}
/* mensagens do dia enviadas aos condutores no período (robô ou marcadas no painel) e a Nota Gobrax de quem recebeu,
   como estava no dia do envio. Retrospectiva mensal: por dia; as outras: por mês. */
function retroMensagens(C,ref){
  const cid=C.rcid||C.cid,sent=REAL.msgs[cid];if(!sent)return null;
  const [ini,fim]=diasRetro(ref),mensal=iniRetro(ref)[2]==='mensal',by={},quem=new Set();let total=0;
  for(const s of sent){if(isDesl(cid,s.motorista))continue;
    for(const e of s.envios||[]){const dia=String(e.dia).slice(0,10),t=dIdx(dia);if(t<ini||t>fim)continue;
      const d=by[t]=by[t]||{n:0,s:0,k:0};d.n++;total++;quem.add(nkey(s.motorista));const nt=nv(e.nota);if(nt!=null&&nt>=0&&nt<=100){d.s+=nt;d.k++}}}
  if(!total)return null;
  const dias=Object.keys(by).map(Number).sort((a,b)=>a-b),comNota=dias.filter(t=>by[t].k),md=t=>Math.round(by[t].s/by[t].k*10)/10;
  let serie;
  if(mensal){serie=[];for(let t=ini;t<=fim;t++){const d=by[t];serie.push({m:fmt.dm(dIso(t)),n:d?d.n:0,v:d&&d.k?Math.round(d.s/d.k*10)/10:null})}}
  else{const pm={};dias.forEach(t=>{const ym=dIso(t).slice(0,7),p=pm[ym]=pm[ym]||{n:0,s:0,k:0};p.n+=by[t].n;p.s+=by[t].s;p.k+=by[t].k});
    serie=[];for(let t=ini;t<=fim;){const ym=dIso(t).slice(0,7),p=pm[ym];serie.push({m:MESES[+ym.slice(5)-1],n:p?p.n:0,v:p&&p.k?Math.round(p.s/p.k*10)/10:null});t=Math.round(Date.UTC(+ym.slice(0,4),+ym.slice(5),1)/DAY)}}
  return{total,condutores:quem.size,notaIni:comNota.length?md(comNota[0]):null,notaFim:comNota.length>1?md(comNota[comNota.length-1]):null,serie};
}
/* os dados do servidor com as regras do painel (meta de motor ligado parado e diesel), o que só o painel calcula
   (projeto e mensagens) e as telas escolhidas */
function retroDados(C,r,ref){
  const d=JSON.parse(JSON.stringify(r));d.fict=false;
  if(d.mlp&&ST.rules.idleMeta!=null)d.mlp.meta=ST.rules.idleMeta;
  if(d.consumo&&C.price>0)d.consumo.diesel=C.price;
  if(ref){const pj=retroProjeto(C,ref,r),ms=retroMensagens(C,ref);if(ms)d.mensagens=ms;
    /* só os itens do projeto marcados */
    if(pj){const q=new Set(retroPjSel());if(!q.has('litros'))pj.litrosTotal=pj.litrosPeriodo=null;if(!q.has('reais'))pj.reais=null;if(!q.has('kml'))pj.kmlAtual=null;
      if(!q.has('nota'))pj.notaIni=pj.notaAtual=null;if(!q.has('kmdia'))pj.kmDiaIni=pj.kmDiaAtual=null;d.projeto=pj}}
  if(Array.isArray(S.u.retroInds)){const q=new Set(S.u.retroInds);d.indicadores=(d.indicadores||[]).filter(i=>q.has(i.chave))}
  const sel=retroTelasSel();if(sel.length<RETRO_TELAS.length)d.telas=sel;
  return d;
}
/* quais telas têm dado para entrar (as mesmas condições da tela animada) */
function retroDisponiveis(d){
  const c=d.consumo,pj=d.projeto,ev=d.evolucao;
  return{km:d.km>0,nota:!!(d.nota&&d.nota.atual!=null),projeto:!!(pj&&pj.kmlBase>0&&((pj.litrosTotal||0)>0||pj.kmlAtual||pj.notaIni!=null)),faixaVerde:!!d.faixaVerde,
    diesel:!!(c&&c.kmlAnterior&&c.kmlAtual>c.kmlAnterior),mlp:!!d.mlp,indicadores:(d.indicadores||[]).length>=1,mensagens:!!(d.mensagens&&d.mensagens.total>0),
    distribuicao:!!d.distribuicao,podio:(d.top||[]).length>=3,destaques:(d.destaques||[]).length>=2,evolucao:!!(ev&&ev.para>ev.de),
    serie:!!(d.nota&&(d.nota.serie||[]).length>=3),atencao:!!d.atencao};
}
/* a página pronta: o bloco de dados do template trocado pelos números do cliente (sem "<" cru dentro do script) */
const RETRO_DOC='<!doctype html><html lang="pt-BR"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1,viewport-fit=cover">';
const retroHtml=d=>RETRO_DOC+RETRO_TPL.replace(/\/\*RETRO_DATA_START\*\/[\s\S]*?\/\*RETRO_DATA_END\*\//,()=>'/*RETRO_DATA_START*/'+JSON.stringify(d).replace(/</g,'\\u003c')+'/*RETRO_DATA_END*/');
let RETRO_ATUAL=null;
/* a tela animada avisa quando montou: fica no iframe (data-telas) */
if(typeof window!=='undefined')window.addEventListener('message',e=>{const f=document.getElementById('retro-frame');if(f&&e.source===f.contentWindow&&e.data&&e.data.type==='retro-pronta')f.dataset.telas=e.data.telas});
/* período escolhido na tela (um por tipo, para não perder o mês ao olhar o trimestre) */
function retroRef(){
  const tipo=RETRO_TIPOS.some(([k])=>k===S.u.retroTipo)?S.u.retroTipo:'mensal';S.u.retroTipo=tipo;
  S.u.retroRefs=S.u.retroRefs||{};const ult=ultRetro(tipo);let ref=S.u.retroRefs[tipo];
  if(tipo==='mensal'&&!ref&&S.u.retroMes)ref=S.u.retroMes;
  if(!ref||!iniRetro(ref)||iniRetro(ref)[2]!==tipo||ref>ult)ref=ult;
  S.u.retroRefs[tipo]=ref;return {tipo,ref,ult};
}
function retroLinkCard(C,ref,rot){
  if(!podeEditarContrato())return`<div class="card rise stack">${cardH('Link para o cliente','Só colaborador e administrador geram o link.')}</div>`;
  const x=retroLinks(C),novo=RLINK_NOVO&&RLINK_NOVO.cid===C.def.srvId?RLINK_NOVO:null;
  const lista=(x.l||[]).slice(0,8).map(l=>`<div class="li" style="gap:8px;align-items:center"><span style="flex:1;min-width:0"><b>${esc(rotRetro(l.periodo))}</b><span class="xs muted"> · ${l.com_nomes?'com nomes':'sem nomes'} · ${l.ativo?'vale até '+fmt.dmy(String(l.expira_em).slice(0,10)):l.revogado_em?'revogado':'vencido'} · ${fmt.n(l.acessos)} ${l.acessos===1?'acesso':'acessos'}</span></span>${l.ativo?`<button class="btn sm ghost danger" data-act="retro-revogar" data-v="${l.id}">Revogar</button>`:''}</div>`).join('');
  return`<div class="card rise stack">${cardH('Link para o cliente',`O cliente abre no celular, sem login, e vê só a retrospectiva de ${esc(rot)}`)}
    <div class="row" style="gap:8px;flex-wrap:wrap;align-items:center">
      <select class="inp" id="retro-dias" style="width:auto" aria-label="Validade do link"><option value="7">Vale 7 dias</option><option value="30" selected>Vale 30 dias</option><option value="90">Vale 90 dias</option></select>
      <label class="xs" style="display:flex;gap:6px;align-items:center"><input type="checkbox" id="retro-nomes" checked> Mostrar nomes dos condutores</label>
      <button class="btn sm primary" data-act="retro-link" data-v="${esc(ref)}"${x.criando?' disabled':''}>${ico('link',14)} Gerar link</button>
    </div>
    ${novo?`<div class="stack" style="gap:6px"><div class="xs muted">Link de ${esc(rotRetro(novo.periodo))} (só aparece agora; depois dá para revogar, não para ver de novo):</div>
      <input class="inp" id="retro-url" readonly value="${esc(novo.url)}" aria-label="Link da retrospectiva">
      <div class="row" style="gap:8px;flex-wrap:wrap"><button class="btn sm primary" data-act="retro-copiar">Copiar link</button><a class="btn sm ghost" target="_blank" rel="noopener noreferrer" href="https://wa.me/?text=${encodeURIComponent('Retrospectiva '+novo.titulo+': '+novo.url)}">WhatsApp</a></div></div>`:''}
    <div class="xs muted">Desmarque os nomes quando o link for para fora da empresa: os condutores viram "Condutor 1", "Condutor 2"... O link só tem os números já calculados, sem senha nem token da API.</div>
    ${x.err?`<div class="xs muted">Links: ${esc(x.err)}</div>`:lista?`<div class="stack" style="gap:2px"><div class="tag">Links gerados</div>${lista}</div>`:''}
  </div>`;
}
/* a tela segue o Eixo, o design system da Gobrax (escopo .eixo no style.css) */
function vRetro(C){return`<div class="eixo">${vRetroCorpo(C)}</div>`}
function vRetroCorpo(C){
  const {tipo,ref,ult}=retroRef(),rot=rotRetro(ref),pal=palavraRetro(tipo);RETRO_ATUAL=null;
  const seg=segHtml(RETRO_TIPOS,tipo,'retro-tipo');
  const nav=`<div class="row" style="gap:8px;flex-wrap:wrap">${seg}<div class="row"><button class="btn sm ghost" data-act="retro-mes" data-v="-1" aria-label="Período anterior" style="transform:scaleX(-1)">${ico('chev',14)}</button><b style="min-width:170px;text-align:center">${esc(rot)}</b><button class="btn sm ghost" data-act="retro-mes" data-v="1" aria-label="Próximo período"${ref>=ult?' disabled':''}>${ico('chev',14)}</button></div></div>`;
  const head=pageH('Retrospectiva',`${esc(C.def.name)} · o ${pal} da frota em telas animadas, para apresentar ou mandar ao cliente`,nav);
  if(!REAL.on)return head+'<div class="card rise"><div class="empty"><b>Retrospectiva só na plataforma</b>Abra o painel pelo servidor (/painel) para ver com os dados do cliente.</div></div>';
  const x=retroDe(C,ref);
  if(x.busy)return head+'<div class="skel" style="min-height:420px"></div>';
  if(x.err)return head+`<div class="card rise"><div class="empty"><b>Não foi possível carregar</b>${esc(x.err)}</div></div>`;
  const r=x.r;
  if(!r.veiculos)return head+`<div class="card rise"><div class="empty"><b>Nenhum veículo rodou em ${esc(rot)}</b>Escolha outro período.</div></div>`;
  const d=retroDados(C,r,ref);RETRO_ATUAL={nome:C.def.name,mes:ref,html:retroHtml(d),dados:d,r};
  const kmMin=1500*tamRetro(tipo);
  const disp=retroDisponiveis(d),sel=retroTelasSel();
  const porque={nota:'sem nota da premiação',projeto:retroPjSel().length?'sem linha de base do projeto':'nenhum item do projeto marcado',
    indicadores:Array.isArray(S.u.retroInds)&&!S.u.retroInds.length?'nenhum indicador marcado':'sem indicadores no '+pal,diesel:`o consumo não melhorou ou falta o ${pal} anterior`,
    podio:`menos de 3 condutores com nota e ${fmt.n(kmMin)} km`,mensagens:REAL.msgs[C.rcid||C.cid]?`nenhuma mensagem enviada no ${pal}`:'carregando as mensagens…',
    atencao:'nenhum indicador piorou',serie:'menos de 3 meses com nota',evolucao:'ninguém subiu a nota'};
  const nSel=RETRO_TELAS.filter(([k])=>disp[k]&&sel.includes(k)).length;
  /* o que entra dentro das telas de projeto e de indicadores (só aparece com a tela marcada) */
  const sub=(itens,act,marcados)=>`<div class="stack retro-sub" style="gap:4px">${itens.map(([k,t])=>`<label class="xs" style="display:flex;gap:8px;align-items:center;cursor:pointer"><input type="checkbox" data-act="${act}" data-v="${esc(k)}"${marcados.includes(k)?' checked':''}> ${esc(t)}</label>`).join('')}</div>`;
  const subItens=k=>k==='projeto'&&d.projeto?sub(RETRO_PJ,'retro-pj',retroPjSel()):k==='indicadores'&&(r.indicadores||[]).length?sub(r.indicadores.map(i=>[i.chave,i.rotulo]),'retro-ind',retroIndSel(r)):'';
  const telas=`<div class="card rise stack">${cardH('O que mandar ao cliente',`${nSel} tela${nSel===1?'':'s'} com dado escolhida${nSel===1?'':'s'} · a abertura e o encerramento sempre vão`)}
    <div class="stack" style="gap:6px">${RETRO_TELAS.map(([k,t])=>`<label class="sm" style="display:flex;gap:8px;align-items:center;cursor:pointer${disp[k]?'':';opacity:.55'}"><input type="checkbox" data-act="retro-tela" data-v="${k}"${sel.includes(k)?' checked':''}> ${esc(t)}${disp[k]?'':` <span class="xs muted">(fica de fora: ${esc(porque[k]||'sem dado no '+pal)})</span>`}</label>${sel.includes(k)?subItens(k):''}`).join('')}</div>
    <div class="row" style="gap:8px;flex-wrap:wrap"><button class="btn sm ghost" data-act="retro-telas" data-v="1">Marcar tudo</button><button class="btn sm ghost" data-act="retro-telas" data-v="0">Desmarcar tudo</button></div>
    <div class="xs muted">Vale para a prévia, o arquivo baixado e o link gerado. Diesel e economia em reais usam o preço das Regras.</div></div>`;
  return head+`<div class="grid g-main" style="align-items:start">
  <div class="card rise retro-prev"><iframe id="retro-frame" title="Retrospectiva de ${esc(rot)}" sandbox="allow-scripts" allow="fullscreen; autoplay" srcdoc="${esc(RETRO_ATUAL.html)}" style="display:block;width:100%;height:min(78vh,760px);border:0"></iframe></div>
  <div class="stack">
  <div class="card rise stack">${cardH('Com os dados do cliente',`${fmt.n(r.veiculos)} veículos · ${fmt.n(r.condutores)} condutores · ${fmt.n(r.km)} km em ${esc(rot)}`)}
    <div class="row" style="gap:8px;flex-wrap:wrap"><button class="btn sm primary" data-act="retro-full">Tela cheia</button><button class="btn sm ghost" data-act="retro-baixar">${ico('download',14)} Baixar arquivo</button></div>
    <div class="xs muted">Tudo é comparado com o ${pal} anterior, porque a plataforma não tem a meta do grupo de bonificação. Meta de motor ligado parado (${fmt.n(ST.rules.idleMeta)}%) e diesel (${fmt.brl(C.price,2)}) são os das Regras.</div>
    ${tipo!=='mensal'?`<div class="xs muted">Nota de cada condutor no ${pal}: a média das notas mensais dele; a da frota é a média dos condutores. O gráfico mostra a nota de cada mês do ${pal}.</div>`:''}
    <div class="xs muted">Pódio, destaques e maior evolução só com condutores acima de ${fmt.n(kmMin)} km no ${pal}. Nomes abreviados; condutores desligados ficam de fora.</div>
  </div>
  ${telas}
  ${retroLinkCard(C,ref,rot)}
  </div></div>`;
}
const retroArquivo=x=>'retrospectiva-'+String(x.nome||'cliente').normalize('NFD').replace(/[\u0300-\u036f]/g,'').toLowerCase().replace(/[^a-z0-9]+/g,'-').replace(/^-|-$/g,'')+'-'+x.mes+'.html';
/* gerar, copiar e revogar o link (ações do app.js) */
async function retroGerarLink(el){
  const C=LASTC;if(!C||!podeEditarContrato())return;const k=C.def.srvId,ref=el.dataset.v;
  const dias=+(($('#retro-dias')||{}).value||30),nomes=!!(($('#retro-nomes')||{checked:true}).checked);
  RLINKS[k]=Object.assign({l:[]},RLINKS[k],{criando:true});el.disabled=true;
  try{
    const corpo={periodo:ref,dias,com_nomes:nomes};
    if(ST.rules.idleMeta!=null)corpo.meta_motor=+ST.rules.idleMeta;
    if(C.price>0)corpo.diesel=+C.price;
    /* as telas escolhidas e o que só o painel calcula (a página pública não lê o painel) */
    const d=RETRO_ATUAL&&RETRO_ATUAL.mes===ref?RETRO_ATUAL.dados:null;
    if(d){if(d.telas){const disp=retroDisponiveis(d),ok=d.telas.filter(k=>disp[k]);if(!ok.length){toast('Escolha ao menos uma tela com dado para mandar ao cliente.');RLINKS[k].criando=false;el.disabled=false;return}corpo.telas=d.telas}
      if(d.projeto)corpo.projeto=d.projeto;if(d.mensagens)corpo.mensagens=d.mensagens;
      if(Array.isArray(S.u.retroInds)&&(!d.telas||d.telas.includes('indicadores'))){if(!S.u.retroInds.length){toast('Marque ao menos um indicador ou desmarque a tela de indicadores.');RLINKS[k].criando=false;el.disabled=false;return}corpo.indicadores=S.u.retroInds}}
    const l=await srv('/api/v1/clientes/'+k+'/retrospectiva/links','POST',corpo);
    RLINK_NOVO={cid:k,periodo:l.periodo,url:location.origin+l.caminho,titulo:C.def.name+' · '+rotRetro(l.periodo)};
    toast('Link gerado: copie e mande ao cliente.');
  }catch(e){toast(e.message)}
  if(RLINKS[k])RLINKS[k].criando=false;retroLinks(C,true);
}
async function retroCopiarLink(){
  if(!RLINK_NOVO)return;toast(await copyText(RLINK_NOVO.url)?'Link copiado.':'Não foi possível copiar: selecione o link e copie.');
}
async function retroRevogarLink(el){
  const C=LASTC;if(!C)return;
  if(!confirm('Revogar este link?\n\nQuem abrir depois vê "retrospectiva indisponível".'))return;
  try{await srv('/api/v1/clientes/'+C.def.srvId+'/retrospectiva/links/'+(+el.dataset.v),'DELETE');toast('Link revogado.')}catch(e){toast(e.message)}
  retroLinks(C,true);
}
