/* =====================================================================
   TELAS · Visão geral · Saúde do cliente · Estudo
   ===================================================================== */
const pc=(c,p)=>(p&&c!=null&&p!=null)?(c-p)/p*100:null;
const hs=s=>{let h=2166136261;for(let i=0;i<s.length;i++){h^=s.charCodeAt(i);h=Math.imul(h,16777619)}return h>>>0};
const pageH=(t,sub,right='')=>`<div class="page-h rise"><div><h1>${t}</h1><p>${sub}</p></div><div class="row">${right}</div></div>`;
/* "!" no canto de um cartão: abre a explicação de como o número é calculado (sem JavaScript, com <details>) */
const infoDot=(titulo,html,o={})=>`<details class="info-dot${o.dark?' dk':''}${o.left?' lf':''}${o.wide?' wd':''}"><summary title="${esc(titulo)}" aria-label="${esc(titulo)}">!</summary><div class="info-pop"><b>${esc(titulo)}</b>${html}</div></details>`;
/* selo "estimado": ROI, economia em reais e cobertura usam o diesel ou o contrato padrão da plataforma */
function estTxt(C){const e=C.est||{},ct=contratoDe(C.def),q=[];if(e.diesel)q.push('diesel no valor padrão de '+fmt.brl(C.price,2)+'/L ('+C.dsl.fonte+')');if(e.contrato)q.push('contrato padrão de '+fmt.brl(ct.unit,2)+' × '+ct.units+' (não cadastrado)');return q.join(' e ')}
const estBadge=C=>C.est&&C.est.any?`<span class="badge warn" data-tt="${esc('Estimado: '+estTxt(C))}" title="${esc('Estimado: '+estTxt(C))}">ESTIMADO</span>`:'';
const cardH=(t,sub,right='')=>`<div class="card-h"><div><h2>${t}</h2>${sub?`<div class="sub">${sub}</div>`:''}</div>${right?`<div class="row">${right}</div>`:''}</div>`;

/* cartão de KPI com ícone (Visão geral e Saúde do cliente) */
const kpiCard=(label,val,delta,note,icon,cls='')=>`<div class="card kpi kp2 lift rise ${cls}"><span class="kico k-${icon}" aria-hidden="true">${ico(icon,26)}</span><div class="tag">${label}</div><div class="v">${val}</div><div>${delta} <span class="dl-n">${note||''}</span></div></div>`;

function suspCount(C){return suspRecs(C.cid,ST).filter(r=>r.t>=C.P.from&&r.t<=C.P.to).length}
function cmpShort(C){return C.prev.dataDays<C.P.clen*ST.rules.minCmpPct/100}

/* ---------- mapa simplificado (sem Leaflet) ---------- */
function mapSvg(C,h=300){
  const vs=C.fleet.vehicles;let pts='';
  vs.forEach(v=>{const a=hs(v.id),b=hs(v.id+'y');const x=50+(a%500),y=40+(b%(h-80));const st=vehStat(C,v);const col=ST_COL[st];
    pts+=`<g data-tt="<b>${esc(v.id)}</b><br>${esc(v.driver)}<br>${ST_LBL[st]}">${st==='mov'?`<circle class="pulse" cx="${x}" cy="${y}" r="6" fill="${col}"/>`:''}<circle cx="${x}" cy="${y}" r="6" fill="${col}" stroke="var(--card)" stroke-width="2"/></g>`});
  return`<svg viewBox="0 0 600 ${h}" style="width:100%;height:auto;display:block" role="img" aria-label="Mapa simplificado da frota"><rect width="600" height="${h}" fill="var(--soft)"/><path d="M0 ${h*.62} C120 ${h*.3} 220 ${h*.9} 330 ${h*.55} S520 ${h*.25} 600 ${h*.5}" fill="none" stroke="var(--n300)" stroke-width="12" stroke-linecap="round"/>${pts}</svg>`;
}
function statusCounts(C){const o={mov:0,idle:0,stop:0,off:0,unk:0};C.fleet.vehicles.forEach(v=>o[vehStat(C,v)]++);return o}
function statusBadges(sc){return[['ok',sc.mov,'em movimento'],['warn',sc.idle,'motor ligado parado'],['n',sc.stop,'desligados'],['n',sc.unk,'sem posição']].filter((x,i)=>x[1]||i<3).map(([c,n,l])=>`<span class="badge ${c}">${n} ${l}</span>`).join('')}

/* ---------- VISÃO GERAL ---------- */
function metricDef(k){return{
  kmpl:{label:'Consumo',get:a=>a.kmpl,fmt:v=>fmt.n(v,2),unit:' km/l',up:true},
  kmday:{label:'Km por dia',get:a=>a.kmDay,fmt:v=>fmt.n(v,0),unit:' km',up:true},
  br100:{label:'Freadas',get:a=>a.br100,fmt:v=>fmt.n(v,1),unit:' /100 km',up:false},
  score:{label:'Nota Gobrax',get:a=>a.score,fmt:v=>fmt.n(v,0),unit:' pts',up:true},
  idle:{label:'Motor ligado parado',get:a=>a.idle,fmt:v=>fmt.n(v,1),unit:'%',up:false}}[k]}
function vOverview(C){
  const {cur,curEq,prev,P,hl,price}=C;const u=S.u;
  /* km por dia já está nas barras logo abaixo: o gráfico de cima mostra consumo, freadas ou nota */
  if(!['kmpl','br100','score','idle'].includes(u.ovMetric))u.ovMetric='kmpl';const md=metricDef(u.ovMetric);
  const ds=dailySeries(C.cid,ST,P.from,P.to);const wk=weeklySeries(C.cid,ST,P.from,P.to);
  const sc=statusCounts(C);const gl=C.gl;const ec=C.ec;
  const k=kpiCard;
  const kpis=[
    k('Média de consumo',count(cur.kmpl,2)+'<small>km/l</small>',dl(pc(curEq.kmpl,prev.kmpl),true),'vs '+(S.compare==='mes'?'mesmos dias da semana do mês anterior':'período anterior'),'fuel'),
    evoCard(C),
    k('Km por dia trabalhado',count(cur.kmDay,0)+'<small>km</small>',dl(pc(curEq.kmDay,prev.kmDay),true),'vs mesmos dias da semana','route'),
    k('Frota ativa',count(cur.active,0)+`<small>de ${cur.total}</small>`,`<span class="dl ${C.eq.semTransmitir.length?'bad':'good'}">${C.eq.semTransmitir.length} sem transmitir</span>`,'nenhum dado nos últimos 3 dias','truck')
  ].join('');
  const dsv=ds.map(d=>d.a?md.get(d.a):null);const pv=md.get(prev);
  const ivd=intervencoes(C,null);const mko=ds.map((d,i)=>ivd[d.t]?{i,n:ivd[d.t]}:null).filter(Boolean);
  const chart=lineChart({labels:ds.map(d=>fmt.dm(d.date)),marks:mko.length?mko:null,series:[{vals:dsv,color:'var(--laranja)',area:true,dots:ds.length<=31}],base:pv!=null?{v:pv,label:'média do período de comparação '+md.fmt(pv)}:null,yfmt:v=>md.fmt(v),
    tip:i=>ds[i].a?`<b>${fmt.dm(ds[i].date)}</b><br>${md.label}: ${md.fmt(dsv[i])}${md.unit}<br>${fmt.n(ds[i].a.km,0)} km · ${ds[i].a.n} veículos`:`<b>${fmt.dm(ds[i].date)}</b><br>Sem rodagem`,aria:'Evolução diária de '+md.label})+`<div class="tag" style="margin:18px 0 2px">Km rodados por dia</div>`+dailyBars(ds.map(d=>d.a?d.a.km:null),ds.map(d=>fmt.dm(d.date)),{avg:cur.km/Math.max(1,cur.dataDays),u:' km',h:200,aria:'Km rodados por dia'});
  const maxAbs=Math.max(1,...gl.map(g=>Math.abs(g.money)));
  const top=[...gl.slice(0,4),...gl.slice(-4).filter(g=>g.money<0)].filter((g,i,a)=>a.findIndex(x=>x.id===g.id)===i);
  const sumG=gl.filter(g=>g.money>0).reduce((a,g)=>a+g.money,0),sumL=gl.filter(g=>g.money<0).reduce((a,g)=>a+g.money,0);
  const bars=top.length?top.map(g=>{const w=Math.min(50,Math.abs(g.money)/maxAbs*50);return`<div class="brow" data-act="drv-open" data-id="${esc(g.id)}"><div class="bl">${esc(g.id)}</div><div class="btrack"><div class="bfill ${g.money<0?'neg':''}" style="left:${g.money>0?50:50-w}%;width:${w}%;background:${g.money>0?'var(--ok)':'var(--bad)'}"></div><div class="bmid"></div></div><div class="bv" style="color:${g.money>0?'var(--ok-t)':'var(--bad-t)'}">${Math.round(g.money)>0?'+':''}${fmt.brl(g.money)}</div></div>`}).join(''):`<div class="empty"><b>Sem dado</b>Sem linha de base do projeto: a economia não é estimada.</div>`;
  const pts=wk.map(w=>`<div class="wkc"${w.partial?' style="opacity:.6"':''}><div class="xs muted">Sem ${w.n} · ${fmt.dm(dIso(w.from))}–${fmt.dm(dIso(w.to))}</div><b class="num" style="font-size:18px${w.partial?';color:var(--n400)':''}">${fmt.kmpl(w.a.kmpl)}</b>${w.partial?`<div class="xs" style="color:var(--n400)">parcial (${w.dias} dia${w.dias>1?'s':''})</div>`:''}</div>`).join('');
  return`${pageH('Visão geral',`${esc(C.def.name)} · ${P.label} · comparado com ${P.cmpArt}`,`<button class="btn ghost" data-act="print">${ico('download',16)} Exportar PDF</button>`)}
  <div class="grid g-kpi">
    <div class="card brand kpi lift rise" style="overflow:hidden;text-align:center"><div class="swoosh"></div><div class="tag" style="color:var(--n600)">Nota Gobrax · Premiação</div>${gaugeNota(cur.score,'PERFORMANCE MÉDIA')}<div class="xs" style="color:var(--n600)">${(()=>{const pf=cur.prem;if(!REAL.on)return'Média do período';if(!pf)return'Sem premiação da API no período';return(pf.stale?'Último mês: ':'')+pf.meses.map(m=>MESES[+m.slice(5)-1]+(m===TODAY.slice(0,7)?' (parcial)':'')).join(', ')+' · '+pf.motoristas+' motoristas'})()}</div><a class="b sm" href="#/retencao">Saúde do cliente: ${count(hl.idx,0)} · risco ${String(hl.band).toLowerCase()}</a></div>
    ${kpis}
  </div>
  <div class="sec">
    <div class="card dark hero rise"><span class="wm" aria-hidden="true">gobrax</span>${cardH('Evolução dia a dia',`${md.label} contra a média do período de comparação`,segHtml([['kmpl','Consumo'],['br100','Freadas'],['score','Nota'],['idle','Parado ligado']],u.ovMetric,'ov-metric'))}${chart}<div class="row" style="margin-top:14px;display:grid;grid-template-columns:repeat(auto-fit,minmax(150px,1fr))">${pts}</div></div>
  </div>
  <div class="grid g-main sec">
    <div class="card rise">${cardH('Quem puxa e quem derruba o resultado',`Contribuição de cada veículo para o diesel economizado, ${esc(ec.b.rotulo)}, a ${fmt.brl(price,2)}/L`,`<a class="b sm" href="#/motoristas">Abrir motoristas</a>`)}<div class="bars">${bars}</div><div class="row sm" style="margin-top:16px;padding-top:14px;border-top:1px solid var(--soft);gap:22px"><span><b style="color:var(--ok-t)">+${fmt.brl(sumG)}</b> ganhos</span><span><b style="color:var(--bad-t)">${fmt.brl(sumL)}</b> perdas</span><span><b>${fmt.brl(sumG+sumL)}</b> saldo (= diesel economizado)</span></div>${concBlock(C)}</div>
    <div class="card rise">${cardH('Frota agora',`${cur.active} de ${cur.total} com rodagem no período`,`<a class="b sm" href="#/frota?aba=mapa">Ver mapa</a>`)}${liveNote(C)}${miniMapBlock(C,240)}<div class="row sm" style="margin-top:12px;gap:10px">${statusBadges(sc)}</div><div class="row sm" style="margin-top:8px;gap:8px;align-items:center">${eqLine(C)}${eqInfo()}</div></div>
  </div>
  ${ovExtra(C)}`;
}

/* ---------- SAÚDE DO CLIENTE ---------- */
/* mesmo padrão das outras telas: título fixo, cliente e período no subtítulo, abas, linha de KPIs e cartões */
async function vRetention(C){
  const u=S.u;const tabs=tabsHtml([['cliente','Cliente'],['carteira','Carteira de clientes']],u.retTab,'ret-tab');
  const pdf=`<button class="btn ghost" data-act="print">${ico('download',16)} Exportar PDF</button>`;
  if(u.retTab==='carteira')return pageH('Saúde do cliente',`Todos os clientes · ${spanCmp(C)}`,pdf)+tabs+await vPortfolio(C);
  const cid=C.cid,start=dIdx(C.def.start);const from=Math.max(start,T0-59);
  const days=[];for(let t=from;t<=T0;t++)days.push(t);
  const vals=days.map(t=>metrics(cid,ST,Math.max(start,t-6),t).kmpl);
  const chart=lineChart({labels:days.map(t=>fmt.dm(dIso(t))),series:[{vals,color:'var(--laranja)',area:true}],h:460,yfmt:v=>fmt.n(v,2),tip:i=>vals[i]!=null?`<b>${fmt.dm(dIso(days[i]))}</b><br>Média de 7 dias: ${fmt.n(vals[i],2)} km/l`:'',aria:'Consumo, média móvel de 7 dias'});
  const first=metrics(cid,ST,start,Math.min(T0,start+13)),last=metrics(cid,ST,T0-13,T0);const chg=first&&first.kmpl?pc(last.kmpl,first.kmpl):null;
  const hl=C.hl;const sig=hl.signals.map(s=>`<div class="stack" style="gap:4px"><div class="row" style="justify-content:space-between;flex-wrap:nowrap"><b>${s.label}</b><span class="muted xs">${s.risk!=null?`peso ${fmt.n(s.share,0)}% · risco ${fmt.n(s.risk,0)}`:'sem dado'}</span></div><div class="btrack" style="height:8px"><div class="bfill" style="left:0;width:${s.risk!=null?s.risk:0}%;background:${s.risk>=60?'var(--bad)':s.risk>=35?'var(--warn)':'var(--ok)'}"></div></div><div class="xs muted">${esc(s.txt)}</div></div>`).join('');
  const st=C.st;const ratio=!st.noBase&&st.inv?clamp(st.econ/st.inv,0,3):0;
  const al=buildAlerts(C).filter(x=>!x.act);
  const alh=al.length?al.map(x=>`<a class="li" href="#/${x.r}" style="text-decoration:none;color:inherit"><div class="ava">${ico(x.ic,16)}</div><div style="flex:1"><b class="sm">${x.t}</b><div class="xs muted">${esc(x.s)}</div></div>${ico('chev',16)}</a>`).join(''):'<div class="empty"><b>Sem sinais de atenção</b></div>';
  const kpis=[
    kpiCard('Consumo · últimas 2 semanas',last.kmpl!=null?count(last.kmpl,2)+'<small>km/l</small>':'sem dado',dl(chg,true),'vs. primeiras 2 semanas do acompanhamento','fuel'),
    kpiCard(st.noBase||st.econ>=0?'Diesel economizado':'Diesel gasto a mais',st.noBase?'sem dado':count(Math.abs(st.econ),0,'R$ '),st.noBase?'':estBadge(C),st.noBase?esc(C.ec.b.rotulo):`desde ${fmt.dm(dIso(st.ps))} · cada veículo contra o próprio consumo em ${esc(C.ec.b.nomeMes)}`,'dollar'),
    kpiCard('Cobertura do investimento',st.noBase||st.roi==null?'sem dado':count(st.roi,1)+'<small>×</small>',st.noBase||st.roi==null?'':`<span class="dl ${st.pays?'good':'bad'}">${st.pays?'se paga':'faltam '+fmt.brl(st.miss)}</span> ${estBadge(C)}`,st.noBase?'':`investido ${fmt.brl(st.inv)}`,'coin'),
    kpiCard('Sinais de atenção',count(al.length,0),`<span class="dl ${al.length?'bad':'good'}">${al.length?'merecem olhar':'nada pendente'}</span>`,'neste cliente agora','alert')
  ].join('');
  return`${pageH('Saúde do cliente',`${esc(C.def.name)} · ${spanCmp(C)}`,pdf)}
  ${tabs}
  <div class="grid g-kpi">
    <div class="card brand kpi lift rise" style="overflow:hidden;text-align:center"><div class="swoosh"></div><div class="tag" style="color:var(--n600)">Índice de saúde</div>${gauge(hl.idx,hl.band)}<div>${bandBadge(hl.band)}</div>${hl.piso?`<div class="xs" style="color:var(--warn-t)"><b>Elevado para risco médio</b>: o projeto ainda não se paga (calculado: ${hl.calc}).</div>`:hl.top?`<div class="xs" style="color:var(--n600)">Pesa mais: ${esc(hl.top.label)}</div>`:''}</div>
    ${kpis}
  </div>
  <div class="grid g-main sec">
    <div class="card rise">${cardH('Consumo desde o início do acompanhamento','Média móvel de 7 dias, em km/l')}${chart}</div>
    <div class="card rise">${cardH('O que compõe o índice','Risco de cada sinal, de 0 (tudo bem) a 100',bandBadge(hl.band))}<div class="stack">${sig}</div><details style="margin-top:14px"><summary class="b sm" style="cursor:pointer">Como o índice é calculado</summary><ol class="sm muted" style="padding-left:18px"><li>Cada sinal vira um risco de 0 a 100 (0 é tudo bem).</li><li>O índice é a média ponderada dos riscos; sinal sem dado sai e os pesos se redistribuem.</li><li>Faixa: baixo abaixo de ${ST.rules.bandMedio}, médio de ${ST.rules.bandMedio} a ${ST.rules.bandAlto-1}, alto a partir de ${ST.rules.bandAlto}.</li><li>Cobertura do investimento (economia acumulada ÷ investimento, vs. linha de base do projeto): 1,2× ou mais = risco 0; de 1,0× a 1,2× = de 30 a 0; abaixo de 1,0× = 50 + 150 × (1 − cobertura).</li><li>Projeto que ainda não se paga fica no mínimo em risco médio.</li></ol><div class="xs muted">É um sinal para priorizar a conversa com o cliente, não uma previsão.</div></details></div>
  </div>
  <div class="grid g2 sec">
    <div class="card brand rise"><div class="swoosh"></div>${cardH('O projeto se paga?',`Desde ${fmt.dm(dIso(st.ps))} · ${esc(C.ec.b.rotulo)}`,`${estBadge(C)}<a class="b sm" href="#/estudo">Abrir estudo do projeto</a>`)}${st.noBase?`<div class="empty"><b>Sem dado</b>${esc(C.ec.b.rotulo.replace(/^sem/,'Sem'))}.</div>`:`<div class="stack"><div><div class="muted sm">Economia de diesel acumulada</div><b class="num" style="font-size:30px;color:${st.econ>=0?'var(--ok-t)':'var(--bad-t)'}">${fmt.brl(st.econ)}</b></div><div><div class="muted sm">Investido na Gobrax</div><b class="num" style="font-size:30px">${fmt.brl(st.inv)}</b></div><div class="btrack" style="height:12px;background:var(--a200)"><div class="bfill" style="left:0;width:${clamp(ratio/3*100,0,100)}%;background:${st.pays?'var(--ok)':'var(--bad)'}"></div><div style="position:absolute;top:-4px;bottom:-4px;left:33.3%;width:3px;background:var(--text)"></div></div><div class="sm" style="color:var(--n600)">${st.pays?`A economia cobre a mensalidade ${fmt.n(st.roi,1)} vez(es).`:`Faltam ${fmt.brl(st.miss)} para a economia cobrir o investimento.`}</div></div>`}</div>
    <div class="card rise">${cardH('Sinais de atenção','O que merece olhar agora neste cliente',`<a class="b sm" href="#/plano">Abrir plano de ação</a>`)}<div class="stack" style="gap:2px">${alh}</div></div>
  </div>${adocaoBlock(C)}`;
}
async function vPortfolio(C){
  await Promise.all(CLIENT_DEFS.map(c=>DB.load(c.id)));const P=C.P;const rows=CLIENT_DEFS.map(def=>{
    const cur=metrics(def.id,ST,P.from,P.to,null,P.cmpOk?P.eqCur:[]),prev=metrics(def.id,ST,P.cf,P.ct,null,P.cmpOk?P.eqPrev:[]);const sx=study(def.id,ST,dieselDe(def));const h=health(cur,prev,ST.rules,sx.noBase?null:{econ:sx.econ,inv:sx.inv},DB.fleets[def.id+DRV_SUF]?metrics(def.id+DRV_SUF,ST,P.from,P.to):null);const short=prev.dataDays<prev.len*ST.rules.minCmpPct/100;
    return`<tr class="click" data-act="client-open" data-id="${esc(def.id)}"><td><b>${esc(def.name)}</b><div class="xs muted">${def.vehicles} veículos</div></td><td>${bandBadge(h.band)} <b class="num">${h.idx}</b></td><td class="r">${dl(pc(cur.kmpl,prev.kmpl),true)}</td><td class="r">${short?'<span class="xs muted" data-tt="Base de comparação curta">base curta</span>':dl(pc(cur.km/cur.len,prev.km/prev.len),true)}</td><td class="r num">${fmt.n(cur.score,0)}</td><td class="r">${ico('chev',16)}</td></tr>`}).join('');
  return`<div class="card rise">${cardH('Carteira de clientes',`Risco de cancelamento de cada cliente · ${spanCmp(C)}`)}<div class="scroll-x"><table class="tbl"><thead><tr><th>Cliente</th><th>Risco</th><th class="r">Consumo</th><th class="r">Km por dia</th><th class="r">Nota</th><th></th></tr></thead><tbody>${rows}</tbody></table></div></div>`;
}

/* ---------- ESTUDO ---------- */
const podeEditarContrato=()=>!REAL.on||(REAL.eu&&REAL.eu.papel!=='leitor');
function contratoForm(C,ct,mens){
  const ed=podeEditarContrato(),dis=ed?'':' disabled';const pm=premissasDe(C.def);
  const campo=(id,rot,val,ph,suf)=>`<div class="field" style="flex:1 1 150px"><label for="${id}">${rot}</label><div class="row" style="flex-wrap:nowrap;gap:6px"><input class="inp num" id="${id}" inputmode="decimal" value="${val>0?esc(fmt.n(val,id==='ct-valor'?2:0)):''}" placeholder="${esc(ph)}"${dis}><span class="xs muted" style="white-space:nowrap">${suf}</span></div></div>`;
  const nota=[ct.unitAuto?'valor padrão de '+fmt.brl(ct.unit,2)+' por unidade':'',ct.unitsAuto?'unidades = '+ct.units+' veículos com dado na API':''].filter(Boolean).join(' · ');
  return`<div class="card rise stack">${cardH('Contrato do cliente',ed?'Edite e salve: vale aqui, no painel clássico e em todas as contas.':'Só CS e administrador mudam o contrato.')}
    <div class="row" style="align-items:flex-end;gap:12px">${campo('ct-valor','Valor por unidade',pm.valorEquip,fmt.n(ct.unit,2),'R$/mês')}${campo('ct-qtd','Unidades contratadas',pm.qtd,String(ct.units),'un.')}</div>
    <div style="background:var(--soft);border-radius:12px;padding:14px 16px" class="row"><span class="muted">Mensalidade</span><b class="num" style="font-size:24px;margin-left:auto">${fmt.brl(mens,2)}</b></div>
    ${nota?`<div class="xs muted">${esc(nota)}: informe o contrato para a conta ficar certa.</div>`:''}
    ${ed?`<button class="btn primary" data-act="contrato-salvar">${ico('check',16)} Salvar contrato</button>`:''}</div>`;
}
function vStudy(C){
  const cid=C.cid,st=C.st;const ct=st.ct;
  if(st.noBase)return pageH('Estudo do projeto',esc(C.def.name))+`<div class="card"><div class="empty"><b>Sem dado</b>${esc(C.ec.b.rotulo.replace(/^sem/,'Sem'))}. A economia não é calculada.</div></div>`+contratoForm(C,ct,st.mens);
  /* granularidade escolhida pela pessoa: mês, semana ou dia (gráfico e tabela juntos) */
  const gran=['mes','semana','dia'].includes(S.u.estGran)?S.u.estGran:'mes';const DS=['dom','seg','ter','qua','qui','sex','sáb'];
  const ser=gran==='mes'?st.months.map(m=>({label:m.label.replace(/ \d{4}$/,'')+'/'+m.ym.slice(2,4),full:m.label,sub:m.cal<28?m.cal+' dias':'',inv:m.inv,econ:m.econ,lit:m.lit,gast:m.gast,kmSem:m.kmSem,l:m.l,kmpl:m.kmpl,score:m.score,km:m.km,kmDay:m.kmDay}))
    :gran==='semana'?st.weeks.map(w=>({label:fmt.dm(dIso(w.from)),full:fmt.dm(dIso(w.from))+' a '+fmt.dm(dIso(w.to)),sub:w.cal<7?w.cal+' dias':'',inv:w.inv,econ:w.econ,lit:w.lit,gast:w.gast,kmSem:w.kmSem,l:w.l,kmpl:w.kmpl,score:w.score,km:w.km,kmDay:w.kmDay}))
    :st.days.map(d=>({label:fmt.dm(d.date),full:fmt.dmy(d.date)+' · '+DS[wdOf(d.t)],sub:d.n?'':'sem rodagem',inv:d.inv,econ:d.econ,lit:d.lit,gast:d.gast,kmSem:d.kmSem,l:d.l,kmpl:d.kmpl,score:d.score,km:d.km,kmDay:d.kmDay}));
  const nomeG={mes:'mês',semana:'semana',dia:'dia'}[gran];
  const bars=monthBars(ser,{sub:gran==='mes',h:gran==='dia'?300:350,base:st.base,extra:true,aria:'Investimento, economia e consumo por '+nomeG});
  const ajuda=infoDot('Como calculamos',`<p>A <b>linha de base</b> é o consumo de <b>cada veículo</b> no primeiro mês cheio do projeto: ${esc(st.rotIni)} (${fmt.dm(dIso(st.pIni[0]))} a ${fmt.dm(dIso(st.pIni[1]))}). O mês da implantação, pela metade, não entra. ${st.nVeh} veículo${st.nVeh===1?'':'s'} com linha de base (mínimo ${ST.rules.minKmBase} km no mês); a frota toda fez ${fmt.n(st.base,2)} km/l nesse mês.</p>
    <p><b>Litros economizados</b> em cada ${nomeG} = para cada veículo, km rodados ÷ o consumo dele no mês de base (o que ele gastaria) − litros que ele realmente gastou, somado na frota. Cada caminhão é comparado com ele mesmo: um veículo de outro perfil não vira "ganho".${st.kmSem>0?` Veículos sem linha de base própria (${fmt.n(st.kmSem,0)} km no total) ficam fora da conta.`:''}</p>
    <p><b>Economia</b> = litros economizados × diesel a ${fmt.brl(C.price,2)}/L.</p>
    <p><b>Investimento</b> = mensalidade (${fmt.brl(ct.unit,2)} × ${ct.units} unidades = ${fmt.brl(st.mens,2)}) dividida pelos dias do mês e somada nos dias de cada ${nomeG}.</p>
    <p>A linha laranja é o consumo (km/l) da frota em cada ${nomeG}, no eixo da direita; a tracejada é o consumo da frota no mês de base. A barra verde vem da conta por veículo.</p>${C.est.any?`<p><b>Estimado:</b> ${esc(estTxt(C))}.</p>`:''}`,{left:true});
  /* tabela: primeiro o medido (km e litros), depois a conta (litros no consumo do início, economia, mensalidade, saldo) */
  const cel=(v,txt,cor)=>`<td class="r num"${cor?` style="color:${v>=0?'var(--ok-t)':'var(--bad-t)'}"`:''}>${txt}</td>`;
  const linhaT=(m,tot)=>{const sal=m.econ-m.inv,tem=m.km>0,gast=tem?m.gast:null;
    return`<tr${tot?' style="font-weight:800;border-top:2px solid var(--text)"':''}><td>${tot?'<b>Total</b>':`<b>${m.full}</b>${m.sub?` <span class="xs muted">${m.sub}</span>`:''}`}</td>
      <td class="r num">${tem?fmt.n(m.km,0):'—'}</td><td class="r num">${tem?fmt.n(m.l,0)+' L':'—'}</td><td class="r num">${m.kmpl!=null?fmt.kmpl(m.kmpl):'—'}</td>
      <td class="r num muted">${tem?fmt.n(gast,0)+' L':'—'}</td>${cel(m.lit,tem?fmt.n(m.lit,0)+' L':'—',tem)}${(()=>{const kc=m.km-(m.kmSem||0),p1=tem&&kc>0?m.lit/kc*1000:null;return p1==null?'<td class="r num">—</td>':cel(p1,fmt.brl(p1*C.price,2),true)})()}${cel(m.econ,fmt.brl(m.econ),true)}
      <td class="r num">${fmt.brl(m.inv)}</td>${cel(sal,'<b>'+fmt.brl(sal)+'</b>',true)}<td class="r num">${m.score!=null&&isFinite(m.score)&&!tot?fmt.n(m.score,0):'—'}</td></tr>`};
  const sm=k=>ser.reduce((a,m)=>a+(m[k]||0),0);const T={km:sm('km'),l:sm('l'),lit:sm('lit'),gast:sm('gast'),kmSem:sm('kmSem'),econ:sm('econ'),inv:sm('inv')};T.kmpl=T.l?T.km/T.l:null;T.kmDay=null;
  const rows=ser.map(m=>linhaT(m)).join('')+linhaT(T,true);
  const segG=segHtml([['mes','Mês'],['semana','Semana'],['dia','Dia']],gran,'est-gran');
  const chg=pc(st.second.kmpl,st.base);const per=p=>fmt.dm(dIso(p[0]))+' a '+fmt.dm(dIso(p[1]));
  const verdict=st.pays?`Sobram <span class="num" style="color:var(--amarelo)">${fmt.brl(st.econ-st.inv)}</span> depois de pagar o investimento`:`Faltam <span class="num" style="color:var(--amarelo)">${fmt.brl(st.miss)}</span> para a economia cobrir o investimento`;
  return`${pageH('Estudo do projeto',`${esc(C.def.name)} · ${fmt.dm(dIso(st.ps))} a ${fmt.dm(TODAY)} · ${st.len} dias · diesel a ${fmt.brl(C.price,2)}/L`,`<button class="btn ghost" data-act="print">${ico('download',16)} Exportar PDF</button>`)}
  <div class="grid g-main">
    <div class="card dark rise stack" style="padding:28px;position:relative;overflow:hidden"><div class="swoosh" style="border-color:rgba(254,219,0,.12)"></div><div class="row"><span class="badge ${st.pays?'ok':'bad'}">${st.pays?'O PROJETO SE PAGA':'AINDA NÃO SE PAGA'}</span>${estBadge(C)}</div><div><div style="color:#e1e1dd;font-size:16px">O projeto se paga?</div><div style="font-size:34px;font-weight:900;letter-spacing:-.01em;line-height:1.15">${verdict}</div></div>
      <div class="row" style="gap:32px"><div><div class="muted">Investido desde o início</div><b class="num" style="font-size:26px">${count(st.inv,0,'R$ ')}</b></div><div><div class="muted">${st.econ>=0?'Diesel economizado':'Diesel gasto a mais'}</div><b class="num" style="font-size:26px;color:${st.econ>=0?'#7be0ac':'#ff9d92'}">${fmt.brl(st.econ)}</b></div><div><div class="muted">Ritmo atual por mês</div><b class="num" style="font-size:26px;color:${st.pace>=0?'#7be0ac':'#ff9d92'}">${fmt.brl(st.pace)}</b></div><div><div class="muted">Retorno sobre o investimento</div><b class="num" style="font-size:26px">${st.roi!=null?fmt.n(st.roi,1)+'×':'—'}</b></div></div>
      <div class="muted sm">Linha de base: cada veículo contra o próprio consumo no ${st.rotIni} (${per(st.pIni)}); a frota fez ${fmt.n(st.base,2)} km/l. Agora: ${st.rotAgora} (${per(st.pAgora)}), ${fmt.n(st.second.kmpl,2)} km/l ${dl(chg,true)}.${C.est.any?` <b style="color:var(--amarelo)">Estimado:</b> ${esc(estTxt(C))}.`:''}</div></div>
    ${contratoForm(C,ct,st.mens)}
  </div>
  <div class="sec">${contaBlock(C)}</div>
  <div class="sec">${evoClienteBlock(C)}</div>
  <div class="sec">
    <div class="card rise">${cardH('Investimento, economia e consumo por '+nomeG,'Mensalidade da Gobrax, diesel economizado (litros e reais), o consumo contra a linha de base e, embaixo de cada '+nomeG+', os km rodados no total e a nota da premiação. Passe o mouse para ver o detalhe.',segG+ajuda)}${bars}<div class="leg" style="margin-top:10px"><span><i style="background:var(--n600)"></i>Investimento</span><span><i style="background:var(--ok)"></i>Economia</span><span><i style="background:var(--bad)"></i>Economia negativa</span><span><i style="background:var(--laranja)"></i>Consumo (km/l)</span><span><i style="background:none;border-top:2px dashed var(--n500);height:0;margin-top:5px"></i>Linha de base ${fmt.n(st.base,2)} km/l</span><span><b>km</b>&nbsp;embaixo de cada coluna: total rodado pela frota</span></div></div>
  </div>
  <div class="card sec rise">${cardH({mes:'Mês a mês',semana:'Semana a semana',dia:'Dia a dia'}[gran],'Primeiro o que foi medido nos veículos (km e litros); depois a conta da economia',segG)}<div class="scroll-x"${gran==='mes'?'':' style="max-height:520px;overflow:auto"'}><table class="tbl"><thead>
    <tr><th></th><th class="r" colspan="3" style="background:var(--soft)">Medido nos veículos</th><th class="r" colspan="6">A conta da economia</th><th class="r">Frota</th></tr>
    <tr><th>${{mes:'Mês',semana:'Semana',dia:'Dia'}[gran]}</th><th class="r">Km rodados</th><th class="r">Litros gastos</th><th class="r">Consumo (km/l)</th><th class="r" data-tt="Litros que cada veículo gastaria nos mesmos km com o próprio consumo do mês de base, somados">Gastaria no consumo de base</th><th class="r">Litros economizados</th><th class="r" data-tt="Igual para igual: reais economizados a cada 1.000 km rodados (veículos com linha de base), não depende de quanto a frota rodou">A cada 1.000 km</th><th class="r">Economia (R$)${C.est.any?' *':''}</th><th class="r">Mensalidade</th><th class="r">Saldo</th><th class="r">Nota</th></tr></thead><tbody>${rows}</tbody></table></div>
    <div class="sm muted" style="margin-top:14px"><b>Como ler:</b> "Gastaria" = soma, veículo a veículo, dos km rodados ÷ o consumo do próprio veículo no ${esc(st.rotIni)}. Litros economizados = gastaria − litros gastos por esses veículos${T.kmSem>0?` (${fmt.n(T.kmSem,0)} km de veículos sem linha de base ficam fora)`:''}. Economia = litros economizados × ${fmt.brl(C.price,2)}/L. Saldo = economia − mensalidade (proporcional aos dias de cada mês).${C.est.any?` * Estimado: ${esc(estTxt(C))}.`:''}</div></div>`;
}

/* ---------- A conta, passo a passo, com os números medidos de um mês (o mais recente, ou o escolhido) ---------- */
function contaBlock(C){
  const st=C.st,ms=st.months.filter(m=>m.km>0&&m.l>0);if(!ms.length)return'';
  const m=ms.find(x=>x.ym===S.u.estConta)||ms[ms.length-1];
  const gast=m.gast,lCom=m.lCom,kmCom=m.km-(m.kmSem||0),eco=m.lit>=0,sal=m.econ-m.inv;
  const opts=ms.map(x=>`<option value="${x.ym}"${x.ym===m.ym?' selected':''}>${esc(x.label)}${x.cal<28?' (parcial)':''}</option>`).join('');
  const passo=(n,tit,valor,detalhe,bg)=>`<div class="card" style="padding:16px;box-shadow:none;background:${bg||'var(--soft)'}"><div class="tag">${n>1?'→ ':''}${n} · ${tit}</div><b class="num" style="font-size:24px;display:block;margin-top:6px">${valor}</b><div class="xs muted" style="margin-top:6px">${detalhe}</div></div>`;
  return`<div class="card rise">${cardH('A conta, passo a passo','Os números medidos nos veículos e como viram a economia em reais',`<span class="row" style="gap:10px;flex-wrap:wrap;align-items:center">${confSelo(C)}<select class="inp" data-chg="est-conta" style="height:34px;width:auto" aria-label="Mês da conta">${opts}</select></span>`)}
    <div style="display:grid;grid-template-columns:repeat(auto-fit,minmax(170px,1fr));gap:10px">
      ${passo(1,'O que a frota fez',fmt.n(m.km,0)+' km','com <b>'+fmt.n(m.l,0)+' L</b> de diesel = <b>'+fmt.kmpl(m.kmpl)+' km/l</b> (medido nos veículos)')}
      ${passo(2,'Os mesmos km no consumo de base',fmt.n(gast,0)+' L',`os km de cada veículo ÷ o consumo dele no ${esc(st.rotIni)} (${fmt.dm(dIso(st.pIni[0]))} a ${fmt.dm(dIso(st.pIni[1]))})${m.kmSem>0?`; ${fmt.n(m.kmSem,0)} km de veículos sem linha de base ficam fora`:''}`)}
      ${passo(3,eco?'Economizou':'Gastou a mais',fmt.n(Math.abs(m.lit),0)+' L',`${fmt.n(gast,0)} L − ${fmt.n(lCom,0)} L gastos por esses veículos`,eco?'var(--ok-s)':'var(--bad-s)')}
      ${passo(4,'Em reais'+(C.est.any?' (estimado)':''),fmt.brl(m.econ),`${fmt.n(m.lit,0)} L × ${fmt.brl(C.price,2)}/L de diesel`,eco?'var(--ok-s)':'var(--bad-s)')}
      ${passo(5,sal>=0?'Sobrou':'Faltou',fmt.brl(Math.abs(sal)),`${fmt.brl(m.econ)} − ${fmt.brl(m.inv)} da mensalidade Gobrax`,sal>=0?'var(--ok-s)':'var(--bad-s)')}
    </div>
    ${(()=>{if(!(kmCom>0)||!(lCom>0))return'';const ant=gast/kmCom*1000,hoje=lCom/kmCom*1000,p1=ant-hoje;
      return`<div style="margin-top:12px;padding:14px 16px;border-radius:12px;background:${p1>=0?'var(--ok-s)':'var(--bad-s)'}" class="sm"><b>Igual para igual, a cada 1.000 km:</b> no consumo de base esses veículos gastariam <b>${fmt.n(ant,0)} L</b>; em ${esc(m.label)} gastaram <b>${fmt.n(hoje,0)} L</b> = <b>${fmt.n(Math.abs(p1),1)} L ${p1>=0?'a menos':'a mais'}</b> (${fmt.brl(Math.abs(p1)*C.price,2)}). A economia vem só da melhora do consumo: rodar menos reduz os litros gastos e, na mesma proporção, os litros que gastaria.</div>`})()}
    <div class="xs muted" style="margin-top:12px">${esc(m.label)}${m.cal<28?` (${m.cal} dias até hoje)`:''}. Km e litros vêm da telemetria de cada veículo; o preço do diesel é ${fmt.brl(C.price,2)}/L. Escolha outro mês no seletor.</div></div>`;
}

/* ---------- Evolução do cliente no projeto: consumo, produtividade e nota juntos ----------
   Economia com a frota rodando menos por dia pode ser rota mais leve ou veículo parado, não condução melhor. */
function evoClienteBlock(C){
  const st=C.st,e=st.evo;if(!e)return'';const ok=x=>x!=null&&isFinite(x);
  const dKmpl=pc(st.second.kmpl,st.base),kmIni=st.first&&st.first.km,kmAgora=st.second&&st.second.km,dProd=ok(kmIni)&&ok(kmAgora)&&kmIni>0?pc(kmAgora,kmIni):null,dNota=ok(e.notaIni)&&ok(e.notaAgora)?e.notaAgora-e.notaIni:null;
  const per=p=>fmt.dm(dIso(p[0]))+' a '+fmt.dm(dIso(p[1]));
  const cor=v=>v==null?'var(--soft)':v>=0?'var(--ok-s)':'var(--bad-s)';
  const tile=(t,ini,agora,delta,bg,nota)=>`<div class="card" style="padding:16px;box-shadow:none;background:${bg}"><div class="tag">${t}</div><div class="row" style="gap:8px;align-items:baseline;margin-top:6px;flex-wrap:nowrap"><span class="num muted" style="font-size:18px">${ini}</span><span class="muted">→</span><b class="num" style="font-size:26px">${agora}</b></div><div class="sm" style="margin-top:4px">${delta}</div><div class="xs muted" style="margin-top:4px">${nota}</div></div>`;
  const tiles=[
    tile('Consumo da frota (km/l)',ok(st.base)?fmt.n(st.base,2):'—',ok(st.second.kmpl)?fmt.n(st.second.kmpl,2):'—',dl(dKmpl,true),cor(dKmpl),`${esc(st.rotIni)} → ${esc(st.rotAgora)}`),
    tile('Km rodados (total)',ok(kmIni)?fmt.n(kmIni,0):'—',ok(kmAgora)?fmt.n(kmAgora,0):'—',dProd==null?'<span class="muted">sem dado</span>':dl(dProd,true),cor(dProd),`${per(st.pIni)} → ${per(st.pAgora)}`),
    tile('Nota Gobrax (premiação)',ok(e.notaIni)?fmt.n(e.notaIni,0):'—',ok(e.notaAgora)?fmt.n(e.notaAgora,0):'—',dNota==null?'<span class="muted">precisa de 2 meses com nota</span>':`<span class="dl ${dNota>=0?'good':'bad'}">${dNota>=0?'▲':'▼'} ${fmt.n(Math.abs(dNota),0)} pts</span>`,cor(dNota),e.mesNotaIni?esc(e.mesNotaIni)+(e.mesNotaAgora?' → '+esc(e.mesNotaAgora):''):'sem premiação no período')];
  /* leitura: economia real = consumo melhor sem perder produtividade (tolerância de 5%); a nota confirma a mudança de condução */
  let cls,txt;
  if(dKmpl==null){cls='n';txt='Sem consumo suficiente para comparar.'}
  else if(dKmpl<0){cls='bad';txt='O consumo piorou contra a linha de base: não há economia a mostrar.'}
  else if(dProd==null){cls='warn';txt='O consumo melhorou, mas não há km suficiente para confirmar a produtividade.'}
  else if(dProd<-5){cls='warn';txt=`O consumo melhorou ${fmt.n(dKmpl,1)}%, comparando pelos mesmos km. A frota rodou ${fmt.n(Math.abs(dProd),1)}% menos km no total: isso não aumenta a economia (a conta é pelos mesmos km), mas rotas mais leves ou menos carga também melhoram o km/l. Vale confirmar com o cliente se a operação mudou.`}
  else{cls='ok';txt=`A frota ${dProd>=0?'rodou '+fmt.n(dProd,1)+'% mais km no total':'manteve os km rodados'} e ainda melhorou o consumo em ${fmt.n(dKmpl,1)}%: a economia é real.`}
  const p1=st.p1000;
  if(p1!=null&&cls!=='bad'&&cls!=='n')txt+=` Igual para igual: a cada 1.000 km a frota gasta hoje ${fmt.n(p1,1)} L a menos que no início (${fmt.brl(p1*C.price,2)}).`;
  /* sem ligar consumo e nota: na frota, a correlação entre os dois é fraca (Regras › Nota × consumo); só o fato */
  if(dNota!=null&&cls!=='bad')txt+=dNota>=0?` A nota da premiação subiu ${fmt.n(dNota,0)} pts no mesmo período.`:` A nota da premiação caiu ${fmt.n(Math.abs(dNota),0)} pts no mesmo período.`;
  const selo={ok:'ECONOMIA REAL',warn:'CONFERIR',bad:'SEM ECONOMIA',n:'SEM DADO'}[cls];
  return`<div class="card rise">${cardH('Evolução do cliente no projeto','Consumo, km rodados e nota da premiação: a economia só é de fato economia se a frota continuar rodando.',`<span class="badge ${cls}">${selo}</span>`)}
    <div class="grid g3" style="gap:12px">${tiles.join('')}</div><div class="sm" style="margin-top:14px">${txt}</div></div>`;
}

/* ---------- Confiança da linha de base (item 6): só sinaliza, não ajusta o número ---------- */
const CONF_CLS={alta:'ok','média':'warn',baixa:'bad','sem dado':'n'};
function confTable(C){
  const c=C.conf,f=c.f,cur=C.cur;if(!c.b.base)return'';
  const r=(l,a,b,d)=>`<tr><td>${l}</td><td class="r num">${a}</td><td class="r num">${b}</td><td class="r">${d||''}</td></tr>`;
  return`<table class="tbl"><thead><tr><th></th><th class="r">Linha de base</th><th class="r">Período atual</th><th class="r">Diferença</th></tr></thead><tbody>
  ${r('Período',fmt.dm(dIso(c.b.pIni[0]))+' a '+fmt.dm(dIso(c.b.pIni[1])),C.P.label)}
  ${r('Dias com dado',fmt.n(f.dataDays,0),fmt.n(cur.dataDays,0))}
  ${r('Km',fmt.n(f.km,0),fmt.n(cur.km,0))}
  ${r('Consumo',fmt.kmpl(f.kmpl)+' km/l',fmt.kmpl(cur.kmpl)+' km/l',c.dk!=null?`<span class="dl ${Math.abs(c.dk)<ST.rules.difPequena?'n':c.dk>0?'good':'bad'}">${fmt.sp(c.dk)}</span>`:'')}
  ${r('Km por dia por veículo',fmt.n(f.kmDay,0),fmt.n(cur.kmDay,0),c.kd!=null?`<span class="dl ${Math.abs(c.kd)>ST.rules.kmDiaMuda?'bad':'n'}">${fmt.sp(c.kd)}</span>`:'')}
  ${r('Veículos com dado',fmt.n(f.active,0),fmt.n(cur.active,0))}
  ${r('Km de veículos que também rodaram na base','',c.mix!=null?fmt.n(c.mix,0)+'%':'sem dado')}</tbody></table>`;
}
/* evolução dos motoristas: consumo (km/l) de cada um contra ele mesmo no período de comparação, a mesma regra das telas
   de Motoristas e Frota (EVOLUIU acima de +2%, REGREDIU abaixo de −2%); sem os motoristas, por veículo */
function evoCard(C){
  const D=drvCtx(C),porM=!!D.byDrv,L={up:[],down:[],flat:[]};let sb=0;
  for(const v of D.fleet.vehicles){if(!D.cur.byVeh[v.id])continue;const s=vehStatus(D.curEq,D.prev,v.id);if(s.k==='base'){sb++;continue}L[s.k].push({n:porM?v.id:vSub(v),ch:s.ch})}
  const comp=L.up.length+L.down.length+L.flat.length,quem=porM?'motoristas':'veículos',vs=S.compare==='mes'?'mesmos dias da semana do mês anterior':'período anterior';
  const lista=(a,cls)=>a.length?`<ul>${a.slice(0,8).map(x=>`<li>${esc(x.n)} <span class="dl ${cls}">${fmt.sp(x.ch)}</span></li>`).join('')}${a.length>8?`<li class="muted">e mais ${a.length-8}</li>`:''}</ul>`:'<p class="muted">nenhum</p>';
  L.up.sort((a,b)=>b.ch-a.ch);L.down.sort((a,b)=>a.ch-b.ch);
  const corpo=`<p>Consumo (km/l) de cada ${porM?'motorista':'veículo'} neste período contra ele mesmo nos ${esc(vs)}. O número é a média dessas variações, com cada ${porM?'motorista':'veículo'} pesando igual (${comp} na conta). Evoluiu: mais de 2% melhor. Regrediu: mais de 2% pior. Entre os dois: estável.</p>
  <p><b>Evoluíram (${L.up.length})</b></p>${lista(L.up,'good')}<p><b>Regrediram (${L.down.length})</b></p>${lista(L.down,'bad')}
  <p class="xs muted">${L.flat.length} estáve${L.flat.length===1?'l':'is'}${sb?` · ${sb} sem consumo no período de comparação (fora da conta)`:''}.</p>`;
  /* o número: a média da evolução do consumo de cada um (cada motorista pesa igual) */
  const todos=[...L.up,...L.down,...L.flat],med=comp?todos.reduce((a,x)=>a+x.ch,0)/comp:null;
  const val=med!=null?count(Math.abs(med),1,med>=0.05?'+':med<=-0.05?'−':'')+'<small>%</small>':'sem dado';
  const dlt=comp?`<span><span class="dl good" style="white-space:nowrap">${L.up.length} evoluíram</span> · <span class="dl ${L.down.length?'bad':'flat'}" style="white-space:nowrap">${L.down.length} regrediram</span></span>`:'';
  return kpiCard('Evolução dos '+quem,val,dlt,`consumo de cada um vs ${esc(vs)} ${infoDot('Evolução dos '+quem,corpo)}`,porM?'users':'trend');
}
/* selo da confiança com a regra e a tabela escondidas no "!" (no Estudo, ao lado da conta passo a passo) */
function confSelo(C){
  const c=C.conf;
  const corpo=`<div class="xs muted" style="margin:4px 0 8px">Diesel economizado ${esc(C.ec.b.rotulo)}</div><div class="scroll-x">${confTable(C)}</div>
  <div class="stack" style="gap:6px;margin-top:10px">${c.avisos.map(a=>`<div class="xs" style="background:var(--warn-s,#fff4d6);border-left:4px solid var(--warn);border-radius:8px;padding:6px 10px">⚠ ${esc(a)}</div>`).join('')||'<div class="xs muted">Nenhum aviso: base e período atual são comparáveis.</div>'}</div>
  <p class="xs muted" style="margin-top:8px"><b>Regra:</b> a confiança mede se a linha de base e o período atual são comparáveis (mesmos veículos, mesmo uso). Os avisos só sinalizam; nenhum ajuste é feito no número. Alta sem avisos, média com 1 ou 2, baixa com 3 ou mais.</p>`;
  return`<span class="row" style="gap:6px;flex-wrap:nowrap;align-items:center"><span class="badge ${CONF_CLS[c.nivel]}">CONFIANÇA ${c.nivel.toUpperCase()}</span>${infoDot('Confiança da linha de base',corpo,{wide:true})}</span>`;
}
function confBlock(C){
  const c=C.conf;
  return`<div class="card rise">${cardH('Confiança da linha de base',`Diesel economizado ${esc(C.ec.b.rotulo)}`,`<span class="badge ${CONF_CLS[c.nivel]}">CONFIANÇA ${c.nivel.toUpperCase()}</span>`)}${confTable(C)}
  <div class="stack" style="gap:6px;margin-top:12px">${c.avisos.map(a=>`<div class="sm" style="background:var(--warn-s,#fff4d6);border-left:4px solid var(--warn);border-radius:8px;padding:8px 12px">⚠ ${esc(a)}</div>`).join('')||'<div class="sm muted">Nenhum aviso: base e período atual são comparáveis.</div>'}</div>
  <div class="xs muted" style="margin-top:8px">Os avisos só sinalizam; nenhum ajuste é feito no número. Alta sem avisos, média com 1 ou 2, baixa com 3 ou mais.</div></div>`;
}

/* ---------- Caso individual × tendência da frota (item 3) ---------- */
function concBlock(C){
  const k=C.conc;if(!k.top)return'';
  const linha=`<div class="row sm" style="margin-top:10px;gap:22px;flex-wrap:wrap"><span>Sem o maior caso (<b>${esc(k.top.id)}</b>): <b>${fmt.brl(k.semTop)}</b></span><span><b>${fmt.n(k.share,0)}%</b> da perda vem de ${esc(k.top.id)}</span></div>`;
  if(!k.alerta)return linha;
  return linha+`<div class="sm" style="margin-top:10px;background:var(--warn-s,#fff4d6);border-left:4px solid var(--warn);border-radius:8px;padding:8px 12px">⚠ Um único veículo responde por ${fmt.n(k.share,0)}% da perda (limite: ${ST.rules.concPerda}%). Sinais em volta dele, sem apontar causa:</div>${sinaisVeiculo(C,k.top.id)}`;
}
/* consumo de outros condutores no mesmo veículo (registros por motorista do servidor); sem esse dado, "sem dado" */
function outrosCondutores(C,id,from,to,days){
  if(!REAL.on)return null;const raw=(REAL.raw||[]).find(c=>c.id===C.def.srvId);if(!raw)return null;const main=nkey((C.fleet.byId[id]||{}).driver||'');
  let km=0,l=0;for(const r of raw.motoristas||[]){if(r.placa!==id||!r.motorista||nkey(r.motorista)===main)continue;const t=dIdx(String(r.dia).slice(0,10));if(t<from||t>to||days&&!days.includes(t))continue;const k=+r.km||0,li=+r.litros||0;if(k>0&&li>0){km+=k;l+=li}}
  return l?km/l:null;
}
function sinaisVeiculo(C,id){
  /* antes x agora só nos dias equivalentes (mesmo dia da semana, sem domingo nem feriado) */
  const c=C.curEq.byVeh[id],p=C.prev.byVeh[id];const sd='<span class="muted">sem dado</span>';
  const o1=outrosCondutores(C,id,C.P.cf,C.P.ct,C.P.cmpOk?C.P.eqPrev:[]),o2=outrosCondutores(C,id,C.P.from,C.P.to,C.P.cmpOk?C.P.eqCur:[]);
  const row=(l,a,b,good,d,suf,pp)=>{const ok=v=>v!=null&&isFinite(v);const ch=ok(a)&&ok(b)?(pp?a-b:b?(a-b)/b*100:null):null;
    return`<tr><td>${l}</td><td class="r num">${ok(b)?fmt.n(b,d)+suf:sd}</td><td class="r num">${ok(a)?fmt.n(a,d)+suf:sd}</td><td class="r">${ch==null?'':pp?`<span class="dl ${(good?ch>=0:ch<=0)?'good':'bad'}">${ch>0?'+':''}${fmt.n(ch,1)} pp</span>`:dl(ch,good)}</td></tr>`};
  return`<div class="scroll-x"><table class="tbl" style="margin-top:8px"><thead><tr><th>Sinal (${esc(id)})</th><th class="r">Antes</th><th class="r">Agora</th><th class="r">Mudança</th></tr></thead><tbody>
  ${row('Consumo do veículo com o condutor principal (km/l)',c&&c.kmpl,p&&p.kmpl,true,2,'')}
  ${row('Mesmo veículo com outros condutores (km/l)',o2,o1,true,2,'')}
  ${row('Km por dia trabalhado',c&&c.kmDay,p&&p.kmDay,true,0,'')}
  ${row('Motor ocioso',c&&c.idle,p&&p.idle,false,1,'%',true)}
  ${row('Faixa verde',c&&c.green,p&&p.green,true,1,'%',true)}
  ${row('Freadas a cada 100 km',c&&c.br100,p&&p.br100,false,1,'')}
  ${row('Nota Gobrax',c&&c.score,p&&p.score,true,0,'')}</tbody></table></div><div class="xs muted" style="margin-top:6px">Antes = ${esc(C.P.cmpLabel)}. Só mostra os sinais; não aponta causa.</div>`;
}
