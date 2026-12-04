/* =====================================================================
   APP · shell, rotas, ações
   ===================================================================== */
const ROUTES={
  geral:{t:'Visão geral',i:'home',f:vOverview,g:'Análise'},
  retencao:{t:'Saúde do cliente',i:'shield',f:vRetention},
  plano:{t:'Plano de ação',i:'flag',f:vPlan},
  estudo:{t:'Estudo do projeto',i:'coin',f:vStudy},
  retro:{t:'Retrospectiva',i:'star',f:vRetro},
  frota:{t:'Frota',i:'truck',f:vFleet,g:'Operação'},
  motoristas:{t:'Motoristas',i:'users',f:vDrivers},
  gestores:{t:'Gestores',i:'msg',f:vGestores},
  dados:{t:'Regras e integração',i:'sliders',f:vSettings,g:'Sistema'}
};
const LEGACY={churn:'retencao',visao:'frota','individual/veiculo':'frota','individual/motorista':'motoristas',premiacao:'motoristas?aba=premiacao',mensagens:'motoristas?aba=mensagens',api:'dados?aba=integracao',config:'dados',individual:'motoristas'};
const TABKEY={retencao:['retTab',{cliente:1,carteira:1}],frota:['fleetTab',{visao:1,indicadores:1,qualidade:1,mapa:1,veiculos:'visao'}],motoristas:['drvTab',{resumo:1,comportamento:1,lista:1,comparativo:1,semanal:1,mensagens:1,premiacao:1,telefones:1}],dados:['dataTab',{regras:1,integracao:1,diagnostico:1,notaconsumo:1}]};
let LASTC=null,RTOK=0,CUR_ROUTE='geral';

function parseHash(){
  let h=location.hash.replace(/^#\/?/,'');let [path,qs]=h.split('?');path=path||'geral';
  if(LEGACY[path]){const m=LEGACY[path].split('?');path=m[0];if(m[1])qs=m[1]}
  if(!ROUTES[path])path='geral';
  const q=Object.fromEntries(new URLSearchParams(qs||''));return{path,q};
}
function nav(route){const t='#/'+route;if(location.hash===t)render();else location.hash=t}
/* troca de aba: entra no histórico (o voltar do navegador volta para a aba anterior) e fica no endereço */
function tabGo(key,v,anim=true){const {path}=parseHash();S.u[key]=v;const t=TABKEY[path];if(t&&t[0]===key){const h='#/'+path+'?aba='+v;if(location.hash!==h)history.pushState(null,'',h)}go(anim)}
/* endereço sempre com a tela e a aba que estão abertas (rota antiga, aba lembrada, aba inválida) */
function syncHash(path){const t=TABKEY[path];const h='#/'+path+(t&&S.u[t[0]]?'?aba='+S.u[t[0]]:'');if(location.hash!==h)try{history.replaceState(null,'',h)}catch(e){}}

async function buildCtx(){
  const cid=S.client;const fleet=await DB.load(cid);const P=resolvePeriod(S);
  /* cur: o período inteiro (os números mostrados). Variação: curEq contra prev, só nos dias equivalentes
     (mesmo dia da semana, sem domingo nem feriado); com poucos dias, os dois ficam vazios e a variação vira "sem dado" */
  const eqC=P.cmpOk?P.eqCur:[],eqP=P.cmpOk?P.eqPrev:[];
  const cur=metrics(cid,ST,P.from,P.to),curEq=metrics(cid,ST,P.from,P.to,null,eqC),prev=metrics(cid,ST,P.cf,P.ct,null,eqP);
  const def=CLIENT_DEFS.find(c=>c.id===cid);
  const dsl=dieselInfo(def),ctr=contratoDe(def);
  /* ROI, economia em reais e cobertura são "estimado" enquanto o diesel ou o contrato forem o valor padrão da plataforma */
  const est={diesel:!dsl.api&&!/digitado/.test(dsl.fonte),contrato:!!(ctr.unitAuto||ctr.unitsAuto)};est.any=est.diesel||est.contrato;
  const C={cid,def,fleet,P,cur,curEq,prev,price:dsl.preco,dsl,est};
  /* um só número de economia (vs. linha de base do projeto) e uma só contagem de situação dos equipamentos, para todas as telas */
  C.st=study(cid,ST,C.price);C.ec=econOf(cur,C.price);C.gl=gainsLosses(cur,prev,C.price);C.conc=concOf(C.gl,ST.rules);C.conf=confOf(cid,cur,ST.rules);
  const dcur=DB.fleets[cid+DRV_SUF]?metrics(cid+DRV_SUF,ST,P.from,P.to):null;
  C.hl=health(curEq,prev,ST.rules,C.st.noBase?null:{econ:C.st.econ,inv:C.st.inv},dcur,P);C.eq=eqSit(C);LASTC=C;loadExtras(cid);return C;
}
/* contexto da tela Motoristas: uma linha por motorista (vínculos da API), não por veículo. Sem vínculos
   (simulação ou cliente sem motorista identificado), fica o contexto por veículo. */
function drvCtx(C){
  if(!C)return C;if(C._drv!==undefined)return C._drv||C;
  const id=C.cid+DRV_SUF,f=DB.fleets[id];if(!f){C._drv=null;return C}
  const P=C.P,cur=metrics(id,ST,P.from,P.to),curEq=metrics(id,ST,P.from,P.to,null,P.cmpOk?P.eqCur:[]),prev=metrics(id,ST,P.cf,P.ct,null,P.cmpOk?P.eqPrev:[]);
  const D={...C,cid:id,rcid:C.cid,fleet:f,cur,curEq,prev,byDrv:true};D.gl=gainsLosses(cur,prev,C.price);D._drv=D;
  C._drv=D;return D;
}
/* placa(s) do motorista para mostrar ao lado do nome; no contexto por veículo, a própria placa */
const vSub=v=>v.plates?(v.plates.length?v.plates.slice(0,3).join(', ')+(v.plates.length>3?' +'+(v.plates.length-3):''):'sem veículo'):v.id;
/* id vindo de outra tela (placa) → o motorista que mais dirigiu aquele veículo */
function drvIdOf(C,D,id){
  if(!id||D.fleet.byId[id]||D===C)return id;const v=C.fleet.byId[id];
  const k=v&&!v.noDriver?nkey(v.driver):nkey(id);return D.fleet.drvPlate[k]||id;
}
/* ---------- Situação dos equipamentos (item 4): critérios com nome, os mesmos em todas as telas ----------
   sem transmitir = nenhum dia de dado nos últimos 3 dias (dia a dia da API)
   sem sinal agora = a posição ao vivo não veio nesta consulta (pode ser momentâneo)
   sem base de comparação = rodou no período, mas não no período de comparação
   sem motorista identificado = rodou no período sem vínculo de motorista na API */
function eqSit(C){
  const R=ST.rules,ct=contratoDe(C.def);
  const semTransmitir=C.cur.noSignal;const longos=semTransmitir.filter(x=>x.days>=R.diasCobranca);
  const semSinalAgora=C.fleet.vehicles.filter(v=>vehStat(C,v)==='off').map(v=>v.id);
  const semBase=Object.keys(C.cur.byVeh).filter(id=>!(C.prev.byVeh[id]&&C.prev.byVeh[id].kmpl)&&C.fleet.byId[id]);
  const semMotorista=Object.keys(C.cur.byVeh).filter(id=>C.fleet.byId[id]&&C.fleet.byId[id].noDriver);
  /* desde quando: início da sequência mais recente de dias rodados sem motorista (só com os registros do servidor) */
  const desde={};if(REAL.on)for(const id of semMotorista){const rs=C.fleet.recs.filter(r=>r.veh===id&&r.km>0).sort((a,b)=>b.t-a.t);let t=null;for(const r of rs){if(r.drv)break;t=r.t}desde[id]=t}
  return{semTransmitir,longos,semSinalAgora,semBase,semMotorista,desde,valorUnit:ct.unitAuto?null:ct.unit,cobrado:ct.unitAuto?null:longos.length*ct.unit};
}
function eqInfo(){return infoDot('Critérios da situação dos equipamentos',`<ul><li><b>Sem transmitir</b>: nenhum dia de dado nos últimos 3 dias (dia a dia da API).</li><li><b>Sem sinal agora</b>: a posição ao vivo não veio nesta consulta; pode ser só momentâneo.</li><li><b>Sem base de comparação</b>: rodou no período, mas não no período de comparação.</li><li><b>Sem motorista identificado</b>: rodou sem vínculo de motorista na API.</li></ul><p>As mesmas contagens aparecem na Visão geral, na Frota, no mapa e nos avisos.</p>`,{left:true})}
function eqLine(C){const e=C.eq;return[['bad',e.semTransmitir.length,'sem transmitir'],['warn',e.semSinalAgora==null?null:e.semSinalAgora.length,'sem sinal agora'],['n',e.semBase.length,'sem base de comparação'],['n',e.semMotorista.length,'sem motorista identificado']].map(([c,n,l])=>`<span class="badge ${n?c:'n'}">${n==null?'sem dado':n} ${l}</span>`).join('')}
/* cabeçalho do PDF: cliente, período, diesel usado e a base da economia (aparece só na impressão) */
function printHead(C){return`<div class="print-head"><b>${esc(C.def.name)} · ${esc(ROUTES[CUR_ROUTE]?ROUTES[CUR_ROUTE].t:'')} · ${C.P.label}</b><br>Diesel: <b>${fmt.brl(C.price,2)}/L</b> (${esc(C.dsl.fonte)}) · Economia ${esc(C.ec.b.rotulo)} · gerado em ${new Date().toLocaleString('pt-BR')}</div>`;}
const skeleton=()=>`<div class="page-h"><div><h1 style="opacity:.25">Carregando</h1></div></div><div class="grid g4">${'<div class="skel"></div>'.repeat(4)}</div><div class="grid g-main sec"><div class="skel" style="min-height:300px"></div><div class="skel" style="min-height:300px"></div></div>`;

async function render(opt={}){
  const tok=++RTOK;const anim=opt.anim!==false;const {path}=parseHash();CUR_ROUTE=path;
  const view=$('#view');const y=opt.keepScroll?window.scrollY:0;
  const ae=document.activeElement;const fsel=ae&&ae.dataset&&ae.dataset.chg&&ae.tagName!=='SELECT'?`[data-chg="${ae.dataset.chg}"]`:null;const caret=fsel?ae.selectionStart:null;
  if(opt.skeleton){view.innerHTML=skeleton();view.classList.remove('noanim')}
  let html;
  if(!CLIENT_DEFS.length){html=`<div class="card" style="margin-top:24px"><div class="empty"><b>Nenhum cliente com dados ainda</b>${REAL.on?'Cadastre o cliente e o token em <a href="/plataforma">Clientes e coleta</a>. A busca na API Gobrax roda de hora em hora.':''}</div></div>`}
  else try{const C=await buildCtx();if(tok!==RTOK)return;html=printHead(C)+await ROUTES[path].f(C)}
  catch(e){console.error(e);html=`<div class="card" style="margin-top:24px"><h2>Algo deu errado ao montar esta tela</h2><p class="muted">${esc(e.message)}</p></div>`}
  if(tok!==RTOK)return;
  view.classList.toggle('noanim',!anim);view.innerHTML=html;enhance(view,anim);if(CLIENT_DEFS.length)syncHash(path);
  $$('.nav a').forEach(a=>{const on=a.dataset.r===path;a.classList.toggle('on',on);if(on)a.setAttribute('aria-current','page');else a.removeAttribute('aria-current')});placeNav();renderTop();
  document.title=ROUTES[path].t+' · '+(LASTC?LASTC.def.name+' · ':'')+'GO360 · Gobrax';
  window.scrollTo(0,y);
  if(fsel){const el=$(fsel,view);if(el){el.focus();try{if(caret!=null)el.setSelectionRange(caret,caret)}catch(e){}}}
}
const go=(anim=false)=>render({anim,keepScroll:true});
/* redesenha sem atrapalhar: não mexe se houver painel lateral aberto ou alguém digitando */
function softRender(){if($('#ov').innerHTML||/INPUT|TEXTAREA|SELECT/.test((document.activeElement||{}).tagName||''))return;go()}

/* ---------- dados extras do servidor (posição, mensagens enviadas, telefones) ---------- */
function loadExtras(cid,force){
  if(!REAL.on)return;const f=DB.fleets[cid];if(!f)return;REAL.liveErr=REAL.liveErr||{};
  const stale=!REAL.liveAt[cid]||Date.now()-REAL.liveAt[cid]>120000;
  if((force||stale)&&!REAL.busy['live'+cid]&&f.vehicles.length){
    const first=!REAL.live[cid];REAL.busy['live'+cid]=1;
    Gobrax.api.getLive(cid).then(d=>{REAL.live[cid]=d;REAL.liveAt[cid]=Date.now();REAL.liveErr[cid]=null})
      .catch(e=>{REAL.liveErr[cid]=e.message;REAL.liveAt[cid]=Date.now()})
      .finally(()=>{REAL.busy['live'+cid]=0;if(S.client!==cid||!LASTC)return;
        if(first&&['geral','frota'].includes(CUR_ROUTE))softRender();else updateLiveMarkers()});
  }
  if(!REAL.msgs[cid]&&!REAL.busy['msg'+cid]){REAL.busy['msg'+cid]=1;
    Gobrax.api.getSent(cid).then(d=>{REAL.msgs[cid]=d||[]}).catch(()=>{REAL.msgs[cid]=[]})
      .finally(()=>{REAL.busy['msg'+cid]=0;if(S.client===cid&&(CUR_ROUTE==='gestores'||CUR_ROUTE==='retro'||CUR_ROUTE==='motoristas'&&S.u.drvTab==='mensagens'))softRender()})}
  if(!REAL.phones[cid]&&!REAL.busy['ph'+cid]){REAL.busy['ph'+cid]=1;
    Gobrax.api.getPhones(cid).then(list=>{(list||[]).forEach(c=>{if(!c.telefone)return;const p=f.drvPlate[nkey(c.motorista)];if(p&&f.byId[p]&&!f.byId[p].phone)f.byId[p].phone=c.telefone;const df=DB.fleets[cid+DRV_SUF],dv=df&&df.byId[df.drvPlate[nkey(c.motorista)]];if(dv&&!dv.phone)dv.phone=c.telefone})})
      .catch(()=>{}).finally(()=>{REAL.phones[cid]=true;REAL.busy['ph'+cid]=0})}
}
/* posição nova sem redesenhar a tela (mantém o zoom do mapa) */
function updateLiveMarkers(){
  const C=LASTC;if(!C)return;
  MAPS.forEach(inst=>{if(!inst.markers)return;let changed=false;
    Object.values(inst.markers).forEach(o=>{const g=vehGeo(C,o.v);if(!g)return;o.geo=g;o.m.setLatLng([g.lat,g.lng]);o.m.setIcon(pin(g.st,o.v.id.slice(-2),inst.mode==='mini'));changed=true});
    if(changed)applyMapFilter(inst)});
}
const waUrl=(ph,txt)=>{let d=String(ph||'').replace(/\D/g,'');if(d.length===10||d.length===11)d='55'+d;return d.length>=12?'https://wa.me/'+d+'?text='+encodeURIComponent(txt):null};

/* ---------- shell ---------- */
function shell(){
  const nav=Object.entries(ROUTES).map(([k,r])=>`${r.g?`<div class="nav-g">${r.g}</div>`:''}<a href="#/${k}" data-r="${k}">${ico(r.i,20)}<span class="lb">${r.t}</span>${k==='frota'?'<span class="cnt" id="cnt-frota" hidden></span>':''}</a>`).join('');
  const eu=REAL.eu||{nome:'Visitante'};
  const badge=REAL.on?`<span class="demo live" title="Dados buscados pelo servidor na API Gobrax">API GOBRAX</span>`:`<span class="demo" title="Fora da plataforma: dados gerados pelo adaptador de simulação">DADOS SIMULADOS</span>`;
  return`<div class="app" id="appRoot"><aside class="sidebar" id="sidebar"><div class="logo" aria-label="gobrax"><span class="g">go</span><span class="l">b</span><span class="l">r</span><span class="l">a</span><span class="l">x</span></div><nav class="nav" aria-label="Principal"><i class="nav-ind"></i>${nav}</nav><div class="side-foot"><button class="ctl icon" data-act="collapse" aria-label="Recolher menu" style="background:transparent;border-color:rgba(255,255,253,.2);color:#fff">${ico('menu',18)}</button></div></aside>
  <div class="main"><header class="topbar" id="topbar"><button class="ctl icon menu-btn" data-act="menu" aria-label="Abrir menu" aria-expanded="false" aria-controls="sidebar">${ico('menu',18)}</button>
    <div class="greet" id="greet" aria-live="off">${saudacaoHtml()}</div>
    <div style="flex:1"></div>${badge}
    <div class="relative"><select class="ctl" id="clientSel" aria-label="Cliente"></select></div>
    <div class="relative"><button class="ctl" data-act="pop" data-p="period" id="periodBtn"></button><div class="pop" id="pop-period"></div></div>
    <div class="relative"><button class="ctl diesel" data-act="pop" data-p="diesel" id="dieselBtn" title="Preço do diesel usado nos cálculos"></button><div class="pop" id="pop-diesel" style="min-width:300px;max-height:70vh;overflow:auto"></div></div>
    <button class="ctl icon" data-act="theme" aria-label="Alternar tema" id="themeBtn"></button>
    <div class="relative"><button class="ctl icon" data-act="pop" data-p="bell" aria-label="Alertas" style="position:relative">${ico('bell',18)}<span class="dot" id="bellDot" hidden></span></button><div class="pop" id="pop-bell" style="min-width:400px;max-width:92vw;max-height:78vh;overflow:auto"></div></div>
    <div class="relative"><button class="avatar" data-act="pop" data-p="acct" title="${esc(eu.nome)}" aria-label="Sua conta: ${esc(eu.nome)}">${esc(initials(eu.nome))}</button><div class="pop acct" id="pop-acct"></div></div></header>
    <main class="view" id="view" tabindex="-1"></main></div></div><div id="ov"></div><div class="toasts" id="toasts" aria-live="polite"></div><div class="tt" id="tt" role="tooltip"></div>`;
}
/* saudação no canto esquerdo do topo, pelo horário de Brasília: 05:00–11:59 bom dia, 12:00–17:59 boa tarde, resto boa noite */
function saudacao(d){
  let h;try{h=+new Intl.DateTimeFormat('en-GB',{timeZone:'America/Sao_Paulo',hour:'2-digit',hourCycle:'h23'}).format(d||new Date())}catch(e){h=(d||new Date()).getHours()}
  if(!isFinite(h))h=(d||new Date()).getHours();
  return h>=5&&h<12?'Bom dia':h>=12&&h<18?'Boa tarde':'Boa noite';
}
function saudacaoHtml(){
  const nome=String((REAL.eu&&REAL.eu.nome)||'').replace(/\s+/g,' ').trim();const s=saudacao();
  if(!nome)return`<span class="gs-t">${s}</span>`;
  const pri=nome.split(' ')[0];
  return`<span class="gs-t" title="${esc(s+', '+nome)}">${s}<span class="gs-full">, ${esc(nome)}</span><span class="gs-pri">, ${esc(pri)}</span></span>`;
}
function acctPop(){
  const eu=REAL.eu;const papel={admin:'Administrador',colaborador:'CS',leitor:'Leitura'};
  if(!eu)return`<div class="who"><b>Modo demonstração</b><span class="xs muted">Abra pelo servidor (/painel) para ver os dados reais.</span></div>`;
  return`<div class="who"><b>${esc(eu.nome)}</b><span class="xs muted">${esc(papel[eu.papel]||eu.papel||'')}</span></div><a href="/plataforma">${ico('users',16)} Clientes e coleta${eu.papel==='admin'?' · usuários':''}</a><a href="#/dados?aba=diagnostico" data-act="pop-close">${ico('alert',16)} Diagnóstico do dado</a><button data-act="logout">${ico('out',16)} Sair</button>`;
}
function renderTop(){
  const C=LASTC;
  $('#clientSel').innerHTML=CLIENT_DEFS.map(c=>`<option value="${esc(c.id)}" ${c.id===S.client?'selected':''}>${esc(c.name)}</option>`).join('');
  $('#dieselBtn').innerHTML=`${ico('coin',16)} Diesel ${fmt.brl(C?C.price:ST.rules.diesel,2)}/L`;if(C)$('#dieselBtn').title='Diesel usado nos cálculos: '+C.dsl.fonte;
  $('#themeBtn').innerHTML=ico(S.theme==='dark'?'sun':'moon',18);
  if(!C)return;
  $('#periodBtn').innerHTML=`${ico('refresh',16)} ${C.P.label}`;
  const alerts=buildAlerts(C);const d=$('#bellDot');d.hidden=!alerts.length||ST.notifRead;d.textContent=alerts.length;
  const fc=$('#cnt-frota');const n=suspCount(C)+C.eq.semTransmitir.length;fc.hidden=!n;fc.textContent=n;
  if($('#pop-period').classList.contains('open'))$('#pop-period').innerHTML=periodPop();
}
function buildAlerts(C){
  const a=[];const hl=C.hl;
  /* Onde agir primeiro: ordenado pelo dinheiro em jogo no período */
  try{const op=opportunities(C.cur,C.prev,C.price,C.curEq);const D=drvCtx(C);if(D!==C)op.fell=opportunities(D.cur,D.prev,C.price,D.curEq).fell;
    if(op.ref)a.push({act:1,ic:'fuel',t:'Consumo acima da referência',v:fmt.brl(op.potential),s:op.worse.length?`${op.worse.length} de ${op.evaluated} veículos abaixo de ${fmt.n(op.ref,2)} km/l. Comece por ${op.worse.slice(0,3).map(w=>w.id).join(', ')} com o instrutor.`:'Nenhum veículo abaixo da referência.',f:'down'});
    a.push({act:1,ic:'trend',t:'Condutores que pioraram',v:String(op.fell.length),s:op.fell.length?`${op.fell[0].id} caiu de ${fmt.n(op.fell[0].from,2)} para ${fmt.n(op.fell[0].to,2)} km/l. Converse para entender rota, veículo ou carga.`:'Ninguém piorou mais que 2%.',f:'down'});
    if(op.kdRef)a.push({act:1,ic:'truck',t:'Pouco rendimento por dia',v:fmt.n(C.cur.kmDay,0)+' km',s:op.low.length?`${op.low.length} veículos rodam menos de 80% da referência (${fmt.n(op.kdRef,0)} km). Revise escala e tempo de espera.`:'Rendimento dentro da referência.',f:'all'})}catch(e){}
  if(hl.band!=='BAIXO')a.push({ic:'shield',t:`Risco ${hl.band.toLowerCase()} de cancelamento (${hl.idx}/100)`,s:hl.top?'Principal sinal: '+hl.top.label.toLowerCase():'',r:'retencao'});
  if(!C.P.cmpOk)a.push({ic:'alert',t:'Variações sem dado neste período',s:`Só ${C.P.eqCur.length} dia${C.P.eqCur.length===1?'':'s'} comparáve${C.P.eqCur.length===1?'l':'is'} (mesmo dia da semana, sem domingo nem feriado); o mínimo é ${C.P.minDiasCmp}`,r:'regras'});
  else if(cmpShort(C))a.push({ic:'alert',t:'Período de comparação com poucos dados',s:`Só ${C.prev.dataDays} dias com dado (de ${C.P.clen} comparáveis): as variações de km, dias e diesel ficam infladas`,r:'frota?aba=qualidade'});
  const sc=suspCount(C);if(sc)a.push({ic:'alert',t:`${sc} registros suspeitos fora das médias`,s:'Veja quais registros ficaram fora das médias',r:'frota?aba=qualidade'});
  const e=C.eq;
  if(e.longos.length)a.push({ic:'alert',t:`${e.longos.length} equipamento${e.longos.length>1?'s':''} sem transmitir há mais de ${ST.rules.diasCobranca} dias: risco de cobrança indevida`,s:e.longos.slice(0,4).map(x=>x.id+' ('+x.days+' dias)').join(', ')+' · '+(e.cobrado!=null?fmt.brl(e.cobrado,2)+'/mês cobrados':'valor cobrado: sem dado (contrato não cadastrado)'),r:'frota?aba=mapa'});
  if(e.semTransmitir.length)a.push({ic:'truck',t:`${e.semTransmitir.length} veículo${e.semTransmitir.length>1?'s':''} sem transmitir (nenhum dado nos últimos 3 dias)`,s:e.semTransmitir.slice(0,3).map(x=>x.id).join(', '),r:'frota?aba=mapa'});
  const st=C.st;if(!st.noBase&&!st.pays)a.push({ic:'coin',t:'O projeto ainda não se paga'+(C.est.any?' (estimado)':''),s:`Economia acumulada ${fmt.brl(st.econ)} contra ${fmt.brl(st.inv)} investidos (cobertura ${fmt.n(st.econ/st.inv,2)}×, cada veículo contra o próprio consumo de base). Faltam ${fmt.brl(st.miss)}.${C.est.any?' Estimado: '+estTxt(C)+'.':''}`,r:'estudo'});
  if(C.conc.alerta)a.push({ic:'user',t:`${C.conc.top.id} responde por ${fmt.n(C.conc.share,0)}% da perda de diesel`,s:`Saldo da frota ${fmt.brl(C.conc.saldo)}; sem esse veículo, ${fmt.brl(C.conc.semTop)} (vs. linha de base do projeto)`,r:'geral'});
  return a;
}
function bellPop(C){
  if(!C)return'<div class="empty"><b>Sem dados</b></div>';
  const a=buildAlerts(C);if(!a.length)return'<div class="empty"><b>Tudo em dia</b></div>';
  const acts=a.filter(x=>x.act),oth=a.filter(x=>!x.act);
  const li=x=>`<a class="li" href="#/${x.r}" data-act="pop-close" style="text-decoration:none;color:inherit"><div class="ava">${ico(x.ic,16)}</div><div><b class="sm">${x.t}</b><div class="xs muted">${esc(x.s)}</div></div></a>`;
  const ac=x=>`<div class="nact"><div class="row" style="justify-content:space-between;flex-wrap:nowrap;gap:10px"><b class="sm">${x.t}</b><span class="num b nv">${esc(x.v)}</span></div><div class="xs">${esc(x.s)}</div><div class="row" style="gap:6px"><button class="btn primary sm" data-act="go-drv" data-f="${x.f}">Ver condutores</button></div></div>`;
  return`<div class="stack" style="gap:6px"><div class="tag">Onde agir primeiro</div><div class="xs muted" style="margin-top:-4px">Ordenado pelo dinheiro em jogo no período</div>${acts.map(ac).join('')}${oth.length?`<div class="tag" style="margin-top:8px">Avisos</div>${oth.map(li).join('')}`:''}</div>`;
}
function dieselPop(){
  const C=LASTC;if(!C)return'';const d=C.dsl,pode=podeEditarContrato();
  const op=(uf,nome)=>{const v=DIESEL.uf?DIESEL.uf[uf]:null;return`<button class="li" ${pode?`data-act="diesel-uf" data-v="${uf}"`:'disabled'} style="width:100%;border:0;background:${d.uf===uf&&d.api?'var(--a200)':'transparent'};text-align:left;cursor:${pode?'pointer':'default'}"><span style="flex:1">${esc(nome)}</span><b class="num">${v?fmt.brl(v,2):'sem dado'}</b></button>`};
  return`<div class="stack" style="gap:4px"><div class="tag">Preço do diesel</div><div class="xs muted">Em uso: <b>${fmt.brl(d.preco,2)}/L</b> · ${esc(d.fonte)}</div>
  ${DIESEL.uf?'':'<div class="xs" style="color:var(--bad-t)">A API de preço (Petrobras, combustivelapi.com.br) não respondeu agora.</div>'}
  ${pode?'<div class="xs muted">Escolha a média Brasil ou o estado do cliente. Vale para todas as telas, o PDF e o CSV deste cliente.</div>':'<div class="xs muted">Só CS e administrador mudam o estado do diesel.</div>'}
  ${op('br','Média Brasil (geral)')}<div class="tag" style="margin-top:6px">Por estado</div>${UFS.map(([uf,n])=>op(uf,uf.toUpperCase()+' · '+n)).join('')}</div>`;
}
function periodPop(){
  const p=S.period;const pre=[['month','Mês atual'],['7d','7 dias'],['30d','30 dias'],['90d','90 dias']];
  const from=p.from||dIso(T0-29),to=p.to||TODAY;
  return`<div class="stack"><div class="tag">Período</div><div class="chips">${pre.map(([k,l])=>`<button class="chip ${p.preset===k?'on':''}" data-act="period" data-v="${k}">${l}</button>`).join('')}<button class="chip ${p.preset==='custom'?'on':''}" data-act="period" data-v="custom">Personalizado</button></div>
  ${p.preset==='custom'?`<div class="grid g2" style="gap:8px"><div class="field"><label>De</label><input class="inp" type="date" data-chg="pfrom" value="${from}" max="${TODAY}"></div><div class="field"><label>Até</label><input class="inp" type="date" data-chg="pto" value="${to}" max="${TODAY}"></div></div>`:''}
  <div class="tag" style="margin-top:6px">Comparar com</div>${segHtml([['mes','Mês anterior'],['ant','Período anterior']],S.compare,'compare')}<div class="xs muted" style="margin-top:6px">${S.compare==='mes'?'Os mesmos dias do mês anterior':'A mesma quantidade de dias logo antes'}${LASTC?' ('+fmt.dm(dIso(LASTC.P.cf))+' a '+fmt.dm(dIso(LASTC.P.ct))+')':''}.</div></div>`;
}

/* ---------- utilidades de ação ---------- */
function download(name,text,type){const b=new Blob([text],{type});const a=document.createElement('a');a.href=URL.createObjectURL(b);a.download=name;document.body.appendChild(a);a.click();setTimeout(()=>{URL.revokeObjectURL(a.href);a.remove()},500)}
async function copyText(t){try{await navigator.clipboard.writeText(t);return true}catch(e){const ta=document.createElement('textarea');ta.value=t;ta.style.position='fixed';ta.style.opacity='0';document.body.appendChild(ta);ta.select();let ok=false;try{ok=document.execCommand('copy')}catch(_){}ta.remove();return ok}}
const csvQ=v=>'"'+String(v??'').replace(/"/g,'""')+'"';
function csvFor(C,what){
  const gl=Object.fromEntries(gainsLosses(C.cur,C.prev,C.price).map(g=>[g.id,g]));const n=(v,d)=>v==null||!isFinite(v)?'':fmt.n(v,d).replace('−','-');
  const head=[C.byDrv?'Placas':'Placa','Condutor','Km','Litros','Km/l','Freadas /100 km','Faixa verde %','Motor ocioso %','Nota'];if(what==='drivers')head.push('Situação','Diesel economizado vs. linha de base (R$)');
  const rows=C.fleet.vehicles.map(v=>{const c=C.cur.byVeh[v.id];if(!c)return null;const r=[vSub(v),v.driver,n(c.km,0),n(c.l,0),n(c.kmpl,2),n(c.br100,1),n(c.green,1),n(c.idle,1),n(c.score,0)];if(what==='drivers'){const g=gl[v.id];r.push(vehStatus(C.curEq,C.prev,v.id).label,g?n(g.money,0):'')}return r}).filter(Boolean);
  const pre=[['Cliente',C.def.name],['Período',fmt.dmy(dIso(C.P.from))+' a '+fmt.dmy(dIso(C.P.to))],['Diesel (R$/L)',fmt.n(C.price,2)+' ('+C.dsl.fonte+')'],['Economia',C.ec.b.rotulo],[]];
  return'﻿'+[...pre,head,...rows].map(r=>r.map(csvQ).join(';')).join('\n');
}
function refreshDetail(){const C=drvCtx(LASTC);const el=$('#drv-detail');if(!el||!S.u.drvSel)return;el.innerHTML=drvDetail(C,S.u.drvSel);enhance(el,true);$$('.md .li').forEach(l=>l.classList.toggle('on',l.dataset.id===S.u.drvSel))}
function closePops(){$$('.pop.open').forEach(p=>p.classList.remove('open'))}
function weekWa(el,open){const C=drvCtx(LASTC),wk=weeklySeries(C.cid,ST,C.P.from,C.P.to);const w=wk.find(x=>x.n===+el.dataset.w);if(!w)return;const pw=wk.find(x=>x.n===w.n-1);const id=el.dataset.id;const a=w.a.byVeh[id];if(!a)return;const pa=pw?pw.a.byVeh[id]:null;
  const good=[...Array(w.to-w.from+1).keys()].filter(k=>{const r=aggFor(C,w.from+k,w.from+k,id);return r.n&&r.kmpl>=w.a.kmpl}).length;
  const v=C.fleet.byId[id];const txt=weekMsg(v.driver,{a,ch:pa&&pa.kmpl?(a.kmpl-pa.kmpl)/pa.kmpl*100:null,good},w,v);const url=waUrl(v.phone,txt);
  if(open&&url){window.open(url,'_blank','noopener');toast('Abrindo o WhatsApp')}else copyText(txt).then(ok=>toast(ok?(open?'Sem telefone cadastrado. Mensagem copiada':'Mensagem copiada'):'Não foi possível copiar'))}

/* ---------- ações (data-act) ---------- */
const ACT={
  'ov-close':()=>closeOv(),
  'pop-close':()=>closePops(),
  pop:el=>{const id='pop-'+el.dataset.p;const p=$('#'+id);const was=p.classList.contains('open');closePops();if(!was){if(el.dataset.p==='period')p.innerHTML=periodPop();else if(el.dataset.p==='diesel')p.innerHTML=dieselPop();else if(el.dataset.p==='acct')p.innerHTML=acctPop();else if(el.dataset.p==='bell'){p.innerHTML=bellPop(LASTC);ST.notifRead=true;$('#bellDot').hidden=true}p.classList.add('open')}},
  logout:async()=>{try{await srv('/api/v1/auth/sair','POST')}catch(e){}location.replace('/')},
  theme:()=>{S.theme=S.theme==='dark'?'light':'dark';document.documentElement.dataset.theme=S.theme;savePrefs();renderTop();mapsTheme()},
  menu:()=>setMenu(!$('#sidebar').classList.contains('open')),
  collapse:()=>{if(innerWidth<=900){setMenu(false);return}S.collapsed=!S.collapsed;$('#sidebar').classList.remove('peek');$('#appRoot').classList.toggle('collapsed',S.collapsed);savePrefs();setTimeout(placeNav,420)},
  period:el=>{S.period.preset=el.dataset.v;if(el.dataset.v==='custom'&&!S.period.from){S.period.from=dIso(T0-29);S.period.to=TODAY}render({anim:false,keepScroll:true})},
  compare:el=>{S.compare=el.dataset.v;render({anim:false,keepScroll:true})},
  'go-prem':()=>{S.u.dataTab='regras';nav('dados')},
  'diesel-uf':async el=>{const C=LASTC;if(!C)return;try{await salvarUfDiesel(C.def,el.dataset.v);closePops();toast('Diesel: '+nomeUF(el.dataset.v));DB.bump();go()}catch(e){toast('Não foi possível salvar: '+e.message)}},
  print:()=>window.print(),
  csv:el=>{download((el.dataset.w==='fleet'?'frota':'motoristas')+'-'+S.client+'-'+TODAY+'.csv',csvFor(el.dataset.w==='drivers'?drvCtx(LASTC):LASTC,el.dataset.w),'text/csv;charset=utf-8');toast('Arquivo CSV gerado')},
  'ov-metric':el=>{S.u.ovMetric=el.dataset.v;go()},
  'trend-win':el=>{S.u.trendWin=el.dataset.v;go()},
  'ret-tab':el=>tabGo('retTab',el.dataset.v),
  'client-open':el=>{setClient(el.dataset.id);S.u.retTab='cliente';render({skeleton:true})},
  'fleet-tab':el=>{if(el.dataset.v==='mapa'&&LASTC)loadExtras(LASTC.cid);tabGo('fleetTab',el.dataset.v)},
  'fleet-filial':el=>{S.u.fleetFilial=el.dataset.v;go()},
  'fleet-rank':el=>{S.u.fleetRank=el.dataset.v;go()},
  'veh-open':el=>openVehicle(LASTC,el.dataset.id),
  'cal-day':el=>openCalDay(el),
  'drv-tab':el=>tabGo('drvTab',el.dataset.v),
  'drv-det':el=>{S.u.drvDet=el.dataset.v;refreshDetail()},
  'drv-sel':el=>{S.u.drvSel=el.dataset.id;refreshDetail()},
  'drv-filter':el=>{S.u.drvFilter=el.dataset.v;go()},
  'drv-open':el=>{closeOv();S.u.drvSel=el.dataset.id;S.u.drvTab='lista';S.u.drvDet='resumo';S.u.drvFilter='all';S.u.drvQ='';nav('motoristas')},
  'go-drv':el=>{closePops();S.u.drvTab='lista';S.u.drvFilter=el.dataset.f==='down'?'down':'all';S.u.drvSort=el.dataset.f==='down'?'money':'kmpl';nav('motoristas')},
  'msg-drv':el=>{S.u.msgDrv=el.dataset.id;go()},
  'msg-gran':el=>{S.u.msgGran=el.dataset.v;go()},
  'evo-gran':el=>{S.u.evoGran=el.dataset.v;go()},
  'day-view':el=>{S.u.dayView=el.dataset.v;refreshDetail()},
  'wk-wa':el=>weekWa(el,true),
  'wk-copy':el=>weekWa(el,false),
  'ind-csv':el=>{const C=drvCtx(LASTC),id=el.dataset.id,c=C.cur.byVeh[id],ce=C.curEq.byVeh[id],p=C.prev.byVeh[id];const rows=IND.map(i=>[i.l,fInd(i,i.get(c)),fInd(i,p?i.get(p):null),fInd(i,i.get(C.cur)),indRes(i,ce,p).label]);download('indicadores-'+id+'-'+TODAY+'.csv','﻿'+[['Indicador','Período','Comparação','Média da frota','Resultado'],...rows].map(r=>r.map(csvQ).join(';')).join('\n'),'text/csv;charset=utf-8');toast('Arquivo CSV gerado')},
  'map-filter':el=>{S.u.mapFilter=el.dataset.v;applyAllFilters()},
  'map-focus':el=>mapFocus(el.dataset.id),
  'map-route':el=>mapRoute(el.dataset.id),
  'map-route-clear':()=>mapRouteClear(),
  'cmp-metric':el=>{S.u.cmpMetric=el.dataset.v;go()},
  'week-sel':el=>{S.u.weekSel=+el.dataset.v;go()},
  'prem-month':el=>{S.u.premMonth=el.dataset.v;go()},
  'msg-day':el=>{const t=Math.min(T0,dIdx(S.u.msgDay||dIso(T0-1))+ +el.dataset.v);S.u.msgDay=dIso(t);go()},
  'msg-copy':async el=>{const m=dayMessage(drvCtx(LASTC).cid,ST,el.dataset.v,+el.dataset.t);if(m)toast(await copyText(m.text)?'Mensagem copiada':'Não foi possível copiar')},
  'msg-wa':el=>{const m=dayMessage(drvCtx(LASTC).cid,ST,el.dataset.v,+el.dataset.t);const url=m&&waUrl(m.phone,m.text);if(url){window.open(url,'_blank','noopener');toast('Abrindo o WhatsApp')}},
  /* Mensagens do dia (servidor) e telefones */
  'msgs-copy':async el=>{const m=msgsItem(el);if(m)toast(await copyText(m.texto)?'Mensagem copiada':'Não foi possível copiar')},
  'msgs-wa':el=>{const m=msgsItem(el);if(m)copyText(m.texto)},
  'msgs-mark':el=>marcaEnviada(el,true),
  'msgs-unmark':el=>marcaEnviada(el,false),
  'msgs-tel':async el=>{const m=msgsItem(el);const i=$('#msgs-tel-'+el.dataset.i);if(!m||!i||!i.value.trim())return;el.disabled=true;await salvaTelefone(S.client,m.motorista,i.value);go()},
  'tel-save':async el=>{const x=CONDS[S.client];const c=x&&x.lista&&x.lista[+el.dataset.i];const i=$('#tel-'+el.dataset.i);if(!c||!i)return;el.disabled=true;await salvaTelefone(S.client,c.motorista,i.value);go()},
  'tel-filter':el=>{S.u.telF=el.dataset.v;go()},
  /* Resumo do gestor e gestores da frota */
  'gest-copy':async el=>{const x=GESTD[el.dataset.k];if(x&&x.r)toast(await copyText(x.r.texto||'')?'Resumo copiado':'Não foi possível copiar')},
  'gest-wa':el=>{const g=gestItem(el);if(g)copyText(g.texto)},
  'gest-mark':el=>marcaGestor(el),
  'gest-add':el=>salvaGestor(el),
  'gest-edit':el=>{const x=GESTS[S.client];const g=x&&x.lista&&x.lista[+el.dataset.i];if(!g)return;S.u.gEdit=g.telefone;go();window.scrollTo({top:0,behavior:'smooth'})},
  'gest-cancel':()=>{S.u.gEdit=null;go()},
  'gest-per':el=>{S.u.gPer=+el.dataset.v;go()},
  'gest-sel':el=>{document.querySelectorAll('input[name="gest-sec"]').forEach(i=>{i.checked=el.dataset.v==='1'})},
  'gest-del':el=>apagaGestor(el),
  /* Retrospectiva do mês */
  'retro-tipo':el=>{S.u.retroTipo=el.dataset.v;RLINK_NOVO=null;go()},
  'retro-mes':el=>{const {tipo,ref,ult}=retroRef(),m=addRetro(ref,+el.dataset.v);S.u.retroRefs[tipo]=m>ult?ult:m;RLINK_NOVO=null;go()},
  'retro-link':el=>retroGerarLink(el),
  'retro-tela':el=>{const s=new Set(retroTelasSel());if(el.checked)s.add(el.dataset.v);else s.delete(el.dataset.v);S.u.retroTelas=RETRO_TELAS.map(([k])=>k).filter(k=>s.has(k));RLINK_NOVO=null;go()},
  'retro-telas':el=>{const tudo=el.dataset.v==='1';S.u.retroTelas=tudo?null:[];if(tudo){S.u.retroPj=null;S.u.retroInds=null}RLINK_NOVO=null;go()},
  'retro-pj':el=>{const s=new Set(retroPjSel());if(el.checked)s.add(el.dataset.v);else s.delete(el.dataset.v);S.u.retroPj=RETRO_PJ.map(([k])=>k).filter(k=>s.has(k));RLINK_NOVO=null;go()},
  'retro-ind':el=>{const r=(RETRO_ATUAL&&RETRO_ATUAL.r)||{},todos=(r.indicadores||[]).map(i=>i.chave),s=new Set(retroIndSel(r));if(el.checked)s.add(el.dataset.v);else s.delete(el.dataset.v);
    S.u.retroInds=todos.every(k=>s.has(k))?null:todos.filter(k=>s.has(k));RLINK_NOVO=null;go()},
  'retro-copiar':()=>retroCopiarLink(),
  'retro-revogar':el=>retroRevogarLink(el),
  'retro-full':()=>{const f=$('#retro-frame');if(f&&f.requestFullscreen)f.requestFullscreen().catch(()=>toast('O navegador não deixou abrir em tela cheia.'))},
  'retro-baixar':()=>{if(!RETRO_ATUAL)return;download(retroArquivo(RETRO_ATUAL),RETRO_ATUAL.html,'text/html;charset=utf-8');toast('Retrospectiva baixada: o arquivo abre em qualquer navegador.')},
  'tel-desl':async el=>{const cid=S.client,x=CONDS[cid];const c=x&&x.lista&&x.lista[+el.dataset.i];if(!c)return;const desl=el.dataset.v==='1';
    if(desl&&!confirm('Desligar '+c.motorista+'?\n\nEle sai da fila de mensagens e o robô do WhatsApp deixa de mandar para ele. Dá para reativar depois.'))return;
    el.disabled=true;const def=CLIENT_DEFS.find(d=>d.id===cid);
    try{await srv('/api/v1/clientes/'+def.srvId+'/condutores/desligado','PUT',{motorista:c.motorista,desligado:desl});c.desligado=desl;
      for(const key in MSGD)if(key.startsWith(cid+'|'))delete MSGD[key];/* a fila do dia volta do servidor já sem ele */
      /* sai (ou volta) das telas de motoristas na hora; os totais da frota não mudam */
      if(desl&&!c.desligado_em)c.desligado_em=new Date().toISOString();
      setDesl(cid,c.motorista,desl);if(desl&&S.u.drvSel&&nkey(S.u.drvSel)===nkey(c.motorista))S.u.drvSel=null;
      const sec=$('#tel-desligados');S.u.telDeslOpen=!desl||!!(sec&&sec.open);
      toast(c.motorista+(desl?' desligado: sai das telas de motoristas e não recebe mais mensagens.':' reativado.'));go();
      /* o servidor tira (ou devolve) o motorista de /painel/dados e das listas: busca de novo */
      try{await recarregaDados(cid);const l=await buscaCondutores(cid);CONDS[cid]={lista:l};aplicaDesl(cid);DB.bump()}catch(e){}
      if(S.client===cid)go()}
    catch(e){el.disabled=false;toast(e.message)}},
  'tel-imp':()=>{for(const k in TEL_IMP)delete TEL_IMP[k];TEL_IMP.cid=S.client;openModal(telImpHtml())},
  'tel-imp-ler':()=>{const t=$('#tel-imp-txt');TEL_IMP.texto=t?t.value:'';const x=CONDS[TEL_IMP.cid];
    if(!TEL_IMP.texto.trim()){toast('Cole as colunas Nome e Telefone da planilha.');return}
    TEL_IMP.lido=lePlanilhaTel(TEL_IMP.texto,x&&x.lista);if(!TEL_IMP.lido.rows.length){TEL_IMP.lido=null;toast('Nenhuma linha com nome e telefone.');return}telImpRedraw()},
  'tel-imp-fechar':()=>{closeOv();setTimeout(go,220)},
  'tel-imp-voltar':()=>{TEL_IMP.lido=null;TEL_IMP.forcar=false;telImpRedraw()},
  'tel-imp-salvar':async el=>{if(TEL_IMP.busy)return;el.disabled=true;await telImpSalvar(TEL_IMP.cid)},
  'data-tab':el=>tabGo('dataTab',el.dataset.v),
  'est-gran':el=>{S.u.estGran=el.dataset.v;go()},
  'contrato-salvar':async el=>{
    const ler=id=>{const s=String(($('#'+id)||{}).value||'').trim().replace(/\s|R\$/g,'');if(!s)return null;return Number(s.includes(',')?s.replace(/\./g,'').replace(',','.'):/^\d{1,3}(\.\d{3})+$/.test(s)?s.replace(/\./g,''):s)};
    const unit=ler('ct-valor'),units=ler('ct-qtd');
    if((unit!==null&&!(unit>0))||(units!==null&&!(units>0&&Number.isInteger(units)))){toast('Confira os números: valor maior que zero e unidades inteiras.');return}
    el.disabled=true;
    try{const r=await salvarContrato(LASTC.def,unit,units);DB.bump();toast(r===false?'Nada mudou.':'Contrato salvo: vale em todas as telas.');go()}
    catch(e){el.disabled=false;toast(/403|permiss/i.test(e.message)?'Só CS e administrador mudam o contrato.':'Não foi possível salvar: '+e.message)}
  },
};
/* marca/desmarca a mensagem do dia como enviada; a evolução da nota (mensagens enviadas) é buscada de novo */
async function marcaEnviada(el,on){
  const m=msgsItem(el);const def=CLIENT_DEFS.find(c=>c.id===S.client);if(!m||!def)return;const dia=el.dataset.k.split('|').pop();el.disabled=true;
  try{
    if(on){const r=await srv('/api/v1/clientes/'+def.srvId+'/mensagens/enviada','PUT',{dia,motorista:m.motorista});m.enviada=(r&&r.enviada)||new Date().toISOString();toast('Mensagem de '+m.motorista+' marcada como enviada.')}
    else{await srv('/api/v1/clientes/'+def.srvId+'/mensagens/enviada?dia='+encodeURIComponent(dia)+'&motorista='+encodeURIComponent(m.motorista),'DELETE');m.enviada=null;toast('Mensagem de '+m.motorista+' desmarcada.')}
    delete REAL.msgs[S.client];loadExtras(S.client);
  }catch(e){toast(e.message)}
  go();
}
/* menu lateral no celular: abre por cima com fundo escuro; fecha ao tocar fora, no Esc ou ao navegar */
function setMenu(on){const sb=$('#sidebar');if(!sb)return;sb.classList.toggle('open',on);const b=$('[data-act=menu]');if(b)b.setAttribute('aria-expanded',String(on))}
function setClient(id){S.client=id;S.u.drvSel=null;S.u.fleetFilial='';S.u.msgDay='';S.u.msgDrv=null;S.u.weekSel=null;S.u.premMonth='';savePrefs()}

/* ---------- eventos ---------- */
function bind(){
  document.addEventListener('click',async e=>{
    const el=e.target.closest('[data-act]');
    if(!e.target.closest('.relative'))closePops();
    if($('#sidebar').classList.contains('open')&&!e.target.closest('#sidebar,[data-act=menu]'))setMenu(false);
    if(!el)return;const a=ACT[el.dataset.act];if(!a)return;
    if(!(el.tagName==='A'&&el.getAttribute('href')))e.preventDefault();
    if(el.dataset.act==='pop-close'){closePops();return}
    await a(el,e);
  });
  document.addEventListener('change',e=>{
    /* importar telefones: arquivo .csv e "salvar também os não encontrados" */
    if(e.target.id==='tel-imp-arq'){const f=e.target.files&&e.target.files[0];if(f)f.arrayBuffer().then(b=>{let t;try{t=new TextDecoder('utf-8',{fatal:true}).decode(b)}catch(_){t=new TextDecoder('windows-1252').decode(b)}/* csv do Excel em português */const ta=$('#tel-imp-txt');if(ta)ta.value=t.replace(/^﻿/,'')});return}
    if(e.target.id==='tel-imp-forcar'){TEL_IMP.forcar=e.target.checked;telImpRedraw();return}
    const el=e.target.closest('[data-chg]');if(!el)return;const k=el.dataset.chg;
    if(k==='drv-sort'){S.u.drvSort=el.value;go()}
    else if(k==='msg-drv'){S.u.msgDrv=el.value;go()}
    else if(k==='est-conta'){S.u.estConta=el.value;go()}
    else if(k==='evo-metric'){S.u.evoMetric=el.value;go()}
    else if(k==='day-metric'){S.u.dayMetric=el.value;refreshDetail()}
    else if(k==='msg-day'){if(el.value){S.u.msgDay=el.value>TODAY?TODAY:el.value;go()}}
    else if(k==='pfrom'||k==='pto'){S.period[k==='pfrom'?'from':'to']=el.value;if(S.period.from&&S.period.to&&S.period.from<=S.period.to)go()}
  });
  document.addEventListener('input',e=>{const el=e.target.closest('[data-chg="drv-q"]');if(el){S.u.drvQ=el.value;clearTimeout(bind.t);bind.t=setTimeout(go,180)}
    const tq=e.target.closest('[data-chg="tel-q"]');if(tq){S.u.telQ=tq.value;clearTimeout(bind.t);bind.t=setTimeout(go,180)}});
  $('#clientSel').addEventListener('change',e=>{setClient(e.target.value);render({skeleton:true})});
  window.addEventListener('resize',()=>{clearTimeout(bind.rz);bind.rz=setTimeout(()=>fitCharts(document,true),180)});
  window.addEventListener('hashchange',()=>{const {path,q}=parseHash();const t=TABKEY[path];if(t&&q.aba&&t[1][q.aba]){S.u[t[0]]=t[1][q.aba]===1?q.aba:t[1][q.aba]}closeOv();closePops();setMenu(false);render({skeleton:false})});
  /* busca global */
  document.addEventListener('keydown',e=>{if(e.key==='Escape'){closeOv();closePops();setMenu(false)}
    /* linhas, cartões e barras clicáveis (div/tr com data-act) também abrem pelo teclado */
    if((e.key==='Enter'||e.key===' ')&&e.target.matches&&e.target.matches('[data-act]:not(button):not(a):not(input):not(select):not(textarea):not(label)')){e.preventDefault();e.target.click()}});
  /* tooltip */
  const tt=$('#tt');
  document.addEventListener('mouseover',e=>{const el=e.target.closest('[data-tt]');if(!el){tt.classList.remove('on');return}tt.innerHTML=el.getAttribute('data-tt');tt.classList.add('on')});
  document.addEventListener('mousemove',e=>{if(!tt.classList.contains('on'))return;const w=tt.offsetWidth,h=tt.offsetHeight;let x=e.clientX+14,y=e.clientY+16;if(x+w>innerWidth-8)x=e.clientX-w-14;if(y+h>innerHeight-8)y=e.clientY-h-14;tt.style.left=x+'px';tt.style.top=y+'px'});
  document.addEventListener('mouseleave',()=>tt.classList.remove('on'));
  window.addEventListener('resize',()=>{placeNav();placeTabs()});
  window.addEventListener('scroll',()=>$('#topbar').classList.toggle('scrolled',scrollY>8),{passive:true});
  /* saudação muda na virada do horário (página aberta muito tempo) */
  setInterval(()=>{const g=$('#greet');if(g){const h=saudacaoHtml();if(g.innerHTML!==h)g.innerHTML=h}},60000);
  /* seção recolhida "Desligados" (Telefones): lembra se está aberta entre redesenhos */
  document.addEventListener('toggle',e=>{if(e.target&&e.target.id==='tel-desligados')S.u.telDeslOpen=e.target.open},true);
  /* posição ao vivo: atualiza a cada 2 minutos com a aba visível */
  setInterval(()=>{if(REAL.on&&!document.hidden&&LASTC)loadExtras(LASTC.cid)},120000);
}

/* ---------- boot ---------- */
async function boot(){
  document.documentElement.dataset.theme=S.theme;
  $('#root').innerHTML=`<div class="view">${skeleton()}</div>`;
  await detectServer();
  let list=[];
  try{list=await Gobrax.api.getClients()}catch(e){$('#root').innerHTML=`<div class="view"><div class="card" style="margin-top:40px"><h2>Não foi possível carregar os dados</h2><p class="muted">${esc(e.message)}</p><button class="btn primary" onclick="location.reload()">Tentar de novo</button></div></div>`;return}
  if(REAL.on){CLIENT_DEFS.length=0;list.forEach(c=>CLIENT_DEFS.push(c));try{REAL.prem=await Gobrax.api.getPremissas()}catch(e){REAL.prem=[]}}
  else for(const c of list){const d=CLIENT_DEFS.find(x=>x.id===c.id);if(d)Object.assign(d,c)}
  if(!CLIENT_DEFS.some(c=>c.id===S.client))S.client=CLIENT_DEFS[0]?CLIENT_DEFS[0].id:'';
  $('#root').innerHTML=shell();
  if(S.collapsed)$('#appRoot').classList.add('collapsed');
  /* menu recolhido: clicar abre por cima; tirar o mouse recolhe de volta */
  {const sb=$('#sidebar');const peek=on=>{if(sb.classList.contains('peek')===on)return;sb.classList.toggle('peek',on);setTimeout(placeNav,320)};
    sb.addEventListener('click',e=>{if(!S.collapsed||innerWidth<=900||e.target.closest('[data-act="collapse"]'))return;peek(true)});
    sb.addEventListener('mouseleave',()=>peek(false));
    sb.addEventListener('focusout',e=>{if(!sb.contains(e.relatedTarget))peek(false)});}
  bind();
  const {path,q}=parseHash();const t=TABKEY[path];if(t&&q.aba&&t[1][q.aba])S.u[t[0]]=t[1][q.aba]===1?q.aba:t[1][q.aba];
  await render({skeleton:true});
  setTimeout(()=>document.documentElement.classList.add('kico-visto'),2500);
  /* versão nova do painel no ar: aba aberta com a versão antiga se atualiza sozinha (ou mostra o botão, se a pessoa estiver usando) */
  if(REAL.on){const ver=()=>fetch('/saude',{cache:'no-store'}).then(r=>r.json()).then(j=>j.versao).catch(()=>null);let v0=await ver(),aviso=false;
    const checar=async()=>{const v=await ver();if(!v||!v0||v===v0)return;if(document.hidden){location.reload();return}
      if(aviso)return;aviso=true;const b=document.createElement('button');b.className='btn primary';b.style.cssText='position:fixed;right:20px;bottom:20px;z-index:90;box-shadow:var(--sh3)';
      b.textContent='Nova versão do painel: atualizar';b.onclick=()=>location.reload();document.body.appendChild(b);
      document.addEventListener('visibilitychange',()=>{if(document.hidden)location.reload()},{once:true})};
    setInterval(checar,5*60000);document.addEventListener('visibilitychange',()=>{if(!document.hidden)checar()})}
  buscarDiesel().then(ok=>{if(ok){DB.bump();go()}});setInterval(()=>buscarDiesel().then(ok=>{if(ok){DB.bump();go()}}),6*3600000);
  document.fonts&&document.fonts.ready.then(()=>{placeNav();placeTabs()});
}
