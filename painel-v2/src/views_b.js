/* =====================================================================
   TELAS · Frota · Motoristas
   ===================================================================== */
const initials=n=>String(n||'?').split(' ').filter(Boolean).map(x=>x[0]).slice(0,2).join('').toUpperCase();
const sigText=v=>{const m=v.days;return m+' dia'+(m>1?'s':'')+' sem sinal'};
const scoreBadge=s=>s==null||!isFinite(s)?'':`<span class="badge ${scoreBand(Math.round(s)).cls}">NOTA ${Math.round(s)}</span>`;

/* ---------- FROTA ---------- */
function filialChips(C){const fs=[...new Set(C.fleet.vehicles.map(v=>v.filial))].sort();if(fs.length<2)return'';return`<div class="chips" role="group" aria-label="Filial"><button class="chip ${!S.u.fleetFilial?'on':''}" data-act="fleet-filial" data-v="">Todas</button>${fs.map(f=>`<button class="chip ${S.u.fleetFilial===f?'on':''}" data-act="fleet-filial" data-v="${esc(f)}">${esc(f)}</button>`).join('')}</div>`}
function fleetVehicles(C){const f=S.u.fleetFilial;return C.fleet.vehicles.filter(v=>!f||v.filial===f)}
function vFleet(C){
  const u=S.u;const susp=suspCount(C);
  const tabs=tabsHtml([['visao','Visão da frota'],['indicadores','Todos os indicadores'],['qualidade','Qualidade do dado',susp||null],['mapa','Mapa']],u.fleetTab,'fleet-tab');
  const head=pageH('Frota',`${esc(C.def.name)} · ${C.P.label} · ${C.fleet.vehicles.length} veículos`,`<button class="btn ghost" data-act="csv" data-w="fleet">${ico('download',16)} Exportar CSV</button>`);
  const vs=fleetVehicles(C);
  let body='';
  if(u.fleetTab==='visao'){
    const rows=vs.map(v=>({v,c:C.cur.byVeh[v.id],ce:C.curEq.byVeh[v.id],p:C.prev.byVeh[v.id],st:vehStatus(C.curEq,C.prev,v.id)}));
    const rk={veh:(a,b)=>(b.c&&b.c.kmpl||-1)-(a.c&&a.c.kmpl||-1),down:(a,b)=>(a.st.ch??99)-(b.st.ch??99),km:(a,b)=>(b.c?b.c.km:-1)-(a.c?a.c.km:-1)}[u.fleetRank];
    rows.sort(rk);
    const cnt={up:0,down:0,flat:0,base:0};rows.forEach(r=>cnt[r.st.k]++);
    const ns=new Map(C.cur.noSignal.map(x=>[x.id,x.days]));
    body=`<div class="grid g4 sec">${[['Evoluíram',cnt.up,'ok'],['Estáveis',cnt.flat,'n'],['Regrediram',cnt.down,'bad'],['Sem base de comparação',cnt.base,'n']].map(([l,n,c])=>`<div class="card lift rise" style="padding:16px 20px"><div class="tag-sm">${l}</div><div class="num" style="font-size:34px;font-weight:800">${count(n,0)}</div><span class="badge ${c}">${l==='Sem base de comparação'?'inclui quem não rodou no período':'vs. '+C.P.cmpLabel.split(' (')[0]}</span></div>`).join('')}</div>
    ${pendBlock(C)}
    <div class="card rise sec">${cardH('Veículos',`${rows.length} no filtro atual`,filialChips(C)+segHtml([['veh','Melhor consumo'],['down','Maior queda'],['km','Mais km']],u.fleetRank,'fleet-rank'))}<div class="scroll-x"><table class="tbl"><thead><tr><th>Veículo</th><th>Condutor</th><th class="r">Km</th><th class="r">Km/l</th><th class="r">Variação</th><th class="r">Nota</th><th>Situação</th></tr></thead><tbody>${rows.map(({v,c,st})=>`<tr class="click" data-act="veh-open" data-id="${esc(v.id)}"><td><b>${esc(v.id)}</b></td><td>${esc(v.driver)}</td><td class="r num">${c?fmt.n(c.km,0):'—'}</td><td class="r num b">${c?fmt.kmpl(c.kmpl):'—'}</td><td class="r">${dl(st.ch,true)}</td><td class="r num">${c?fmt.n(c.score,0):'—'}</td><td>${ns.has(v.id)?`<span class="badge bad">${sigText({days:ns.get(v.id)})}</span>`:!c?'<span class="badge n">SEM RODAGEM NO PERÍODO</span>':`<span class="badge ${st.cls}">${st.label}</span>`}</td></tr>`).join('')}</tbody></table></div></div>`;
  }else if(u.fleetTab==='indicadores'){
    const rows=vs.map(v=>({v,c:C.cur.byVeh[v.id]})).filter(r=>r.c).sort((a,b)=>(b.c.kmpl||0)-(a.c.kmpl||0));
    const avg=C.cur;const pct=v=>v==null?'—':fmt.n(v,1)+'%';
    body=`<div class="card rise sec">${cardH('Todos os indicadores por veículo','Uma única tabela, calculada com os mesmos dados da Visão geral',filialChips(C))}<div class="scroll-x"><table class="tbl"><thead><tr><th>Veículo</th><th class="r">Km</th><th class="r">Litros</th><th class="r">Km/l</th><th class="r">Freadas /100 km</th><th class="r">Freadas em alta vel. /100 km</th><th class="r">Vel. média</th><th class="r">Faixa verde</th><th class="r">Motor ocioso</th><th class="r">Nota</th></tr></thead><tbody>
    <tr style="background:var(--brand-soft)"><td><b>Média da frota</b></td><td class="r num">${fmt.n(avg.km,0)}</td><td class="r num">${fmt.n(avg.l,0)}</td><td class="r num b">${fmt.kmpl(avg.kmpl)}</td><td class="r num">${fmt.n(avg.br100,1)}</td><td class="r num">${fmt.n(avg.brh100,2)}</td><td class="r num">${fmt.n(avg.speed,1)}</td><td class="r num">${pct(avg.green)}</td><td class="r num">${pct(avg.idle)}</td><td class="r num b">${fmt.n(avg.score,0)}</td></tr>
    ${rows.map(({v,c})=>`<tr class="click" data-act="veh-open" data-id="${esc(v.id)}"><td><b>${esc(v.id)}</b></td><td class="r num">${fmt.n(c.km,0)}</td><td class="r num">${fmt.n(c.l,0)}</td><td class="r num b">${fmt.kmpl(c.kmpl)}</td><td class="r num">${fmt.n(c.br100,1)}</td><td class="r num">${fmt.n(c.brh100,2)}</td><td class="r num">${fmt.n(c.speed,1)}</td><td class="r num">${pct(c.green)}</td><td class="r num">${pct(c.idle)}</td><td class="r num b">${fmt.n(c.score,0)}</td></tr>`).join('')}</tbody></table></div></div>`;
  }else if(u.fleetTab==='qualidade'){
    const rs=suspRecs(C.cid,ST).filter(r=>r.t>=C.P.from&&r.t<=C.P.to).sort((a,b)=>b.t-a.t);const R=ST.rules;
    const why=r=>{const k=r.km/r.l;return k<R.minKmpl?`consumo de ${fmt.n(k,2)} km/l, abaixo do mínimo de ${fmt.n(R.minKmpl,1)}`:k>R.maxKmpl?`consumo de ${fmt.n(k,2)} km/l, acima do máximo de ${fmt.n(R.maxKmpl,1)}`:`${fmt.n(r.km,0)} km num só dia, acima do máximo de ${fmt.n(R.maxKmDay,0)}`};
    body=`<div class="grid g-main sec"><div class="card rise">${cardH('Registros suspeitos',`${rs.length} registros ficam fora das médias até serem revisados no sistema de origem.`)}${rs.length?`<div class="stack">${rs.map(r=>`<div class="msgcard"><div class="row" style="justify-content:space-between;flex-wrap:nowrap"><div><b>${esc(r.veh)}</b> <span class="muted">${esc(C.fleet.byId[r.veh].driver)} · ${fmt.dmy(r.date)}</span></div><span class="badge warn">SUSPEITO</span></div><div class="sm">${fmt.n(r.km,0)} km · ${fmt.n(r.l,1)} L · ${why(r)}.</div></div>`).join('')}</div>`:`<div class="empty"><b>Nada para revisar</b>Todos os registros do período estão dentro dos limites.</div>`}</div>
    <div class="card brand rise stack"><div class="swoosh"></div>${cardH('Como sinalizamos','')}<p class="sm" style="margin:0">Registros fora destes limites são sinalizados e ficam de fora das médias, do estudo e do índice de saúde. Assim, todas as telas mostram o mesmo número.</p><p class="sm" style="margin:0">A correção é feita no sistema de origem; aqui a plataforma só avisa onde olhar.</p><div class="kv"><span>Consumo mínimo</span><span>${fmt.n(R.minKmpl,1)} km/l</span></div><div class="kv"><span>Consumo máximo</span><span>${fmt.n(R.maxKmpl,1)} km/l</span></div><div class="kv"><span>Máximo de km por dia</span><span>${fmt.n(R.maxKmDay,0)} km</span></div></div></div>`;
  }else{
    body=fleetMapBlock(C)+`<div class="card rise sec">${cardH('Sem transmitir',`${C.cur.noSignal.length} veículos sem nenhum dia de dado nos últimos 3 dias`,eqInfo())}${C.cur.noSignal.length?`<div class="grid g3" style="gap:8px">${C.cur.noSignal.map(x=>`<div class="li" data-act="veh-open" data-id="${esc(x.id)}"><div class="ava">${ico('alert',16)}</div><div style="flex:1"><b>${esc(x.id)}</b><div class="xs muted">${esc((C.fleet.byId[x.id]||{}).driver||'')}</div></div><span class="badge bad">${x.days} dias</span></div>`).join('')}</div>`:`<div class="empty"><b>Todos transmitindo</b></div>`}</div>`;
  }
  return head+tabs+body;
}
function openVehicle(C,id){
  const v=C.fleet.byId[id];if(!v)return;const c=C.cur.byVeh[id],p=C.prev.byVeh[id];const st=vehStatus(C.curEq,C.prev,id);
  const vf=x=>x===id;const ds=dailySeries(C.cid,ST,C.P.from,C.P.to,vf);const vals=ds.map(d=>d.a?d.a.kmpl:null);
  const chart=lineChart({labels:ds.map(d=>fmt.dm(d.date)),series:[{vals,color:'var(--laranja)',area:true,dots:ds.length<=31}],base:p&&p.kmpl?{v:p.kmpl,label:'comparação '+fmt.n(p.kmpl,2)}:null,h:210,tip:i=>ds[i].a?`<b>${fmt.dm(ds[i].date)}</b><br>${fmt.n(ds[i].a.km,0)} km · ${fmt.n(ds[i].a.kmpl,2)} km/l`:'',aria:'Consumo diário do veículo'});
  const row=(l,a,b,good,d=1,suf='')=>`<tr><td>${l}</td><td class="r num b">${a!=null&&isFinite(a)?fmt.n(a,d)+suf:'—'}</td><td class="r num muted">${b!=null&&isFinite(b)?fmt.n(b,d)+suf:'—'}</td><td class="r">${a!=null&&b?dl((a-b)/b*100,good):'—'}</td></tr>`;
  openDrawer(`<div class="row" style="justify-content:space-between;flex-wrap:nowrap"><div class="row" style="flex-wrap:nowrap"><div class="ava lg">${initials(v.driver)}</div><div><h2 style="font-size:24px;font-weight:900">${esc(id)}</h2><div class="muted">${esc(v.driver)}</div></div></div><button class="btn ghost sm" data-act="ov-close" aria-label="Fechar">${ico('x',14)}</button></div>
  <div class="row" style="margin:14px 0"><span class="badge ${st.cls}">${st.label}</span>${st.ch!=null?dl(st.ch,true):''}</div>
  <div class="card" style="margin-bottom:16px">${cardH('Consumo dia a dia',C.P.label)}${chart}</div>
  <div class="card" style="margin-bottom:16px">${cardH('Trajeto de hoje',REAL.on?'Rastro de ignição ligada desde a meia-noite, vindo da API Gobrax.':'Posição simulada sobre a rodovia. Na integração vem da API de rastreamento.')}${routeMapBlock(C,id,230)}</div>
  <div class="card">${cardH('Sinais do veículo','Período atual contra o de comparação')}${sinaisVeiculo(C,id)}</div>
  <div class="row" style="margin-top:16px"><button class="btn primary" data-act="drv-open" data-id="${esc(id)}">Abrir condutor</button><button class="btn ghost" data-act="ov-close">Fechar</button></div>`);
}

/* ---------- MOTORISTAS ---------- */
function drvRows(C){
  const gl=Object.fromEntries(gainsLosses(C.cur,C.prev,C.price).map(g=>[g.id,g]));
  /* c: o período inteiro (os números mostrados); ce: os dias equivalentes, que é o que se compara com p */
  return C.fleet.vehicles.map(v=>({v,c:C.cur.byVeh[v.id],ce:C.curEq.byVeh[v.id],p:C.prev.byVeh[v.id],st:vehStatus(C.curEq,C.prev,v.id),g:gl[v.id]})).filter(r=>r.c);
}
function vDrivers(C0){
  const u=S.u;const C=drvCtx(C0);if(u.drvSel)u.drvSel=drvIdOf(C0,C,u.drvSel);if(u.msgDrv&&u.msgDrv!=='__frota')u.msgDrv=drvIdOf(C0,C,u.msgDrv);
  const tabs=tabsHtml([['resumo','Resumo'],['comportamento','Comportamento'],['comparativo','Comparativo'],['semanal','Resultado semanal'],['lista','Condutores',null],['mensagens','Mensagens'],['premiacao','Nota e premiação']].concat(REAL.on&&podeEditarContrato()?[['telefones','Telefones']]:[]),u.drvTab,'drv-tab');
  const head=pageH('Motoristas',`${esc(C.def.name)} · ${C.P.label} · comparado com ${C.P.cmpArt}`,`<button class="btn ghost" data-act="csv" data-w="drivers">${ico('download',16)} Exportar CSV</button>`);
  const note=REAL.on?`<div class="xs muted" style="margin:-12px 0 16px">${C.byDrv?'Cada linha é um motorista, com o dado só do tempo em que ele estava vinculado a cada veículo (vínculo da API Gobrax).':'Sem motorista vinculado na API: cada linha é um veículo.'}</div>`:'';
  return head+tabs+note+({resumo:drvResumo,comportamento:drvBehavior,lista:drvList,comparativo:drvCompare2,semanal:drvWeekly2,mensagens:drvMessages,premiacao:drvPrize,telefones:drvPhones}[u.drvTab]||drvResumo)(C);
}
function drvList(C){
  const u=S.u;let rows=drvRows(C);
  const counts={all:rows.length,up:rows.filter(r=>r.st.k==='up').length,down:rows.filter(r=>r.st.k==='down').length,base:rows.filter(r=>r.st.k==='base').length};
  if(u.drvFilter!=='all')rows=rows.filter(r=>r.st.k===u.drvFilter);
  if(u.drvQ){const q=u.drvQ.toLowerCase();rows=rows.filter(r=>r.v.id.toLowerCase().includes(q)||r.v.driver.toLowerCase().includes(q))}
  const so={money:(a,b)=>(a.g?a.g.money:0)-(b.g?b.g.money:0),kmpl:(a,b)=>(b.c.kmpl||0)-(a.c.kmpl||0),score:(a,b)=>(b.c.score??-1)-(a.c.score??-1),name:(a,b)=>a.v.driver.localeCompare(b.v.driver)}[u.drvSort];rows.sort(so);
  if(!u.drvSel||!C.fleet.byId[u.drvSel])u.drvSel=rows[0]?rows[0].v.id:null;
  const chip=(k,l)=>`<button class="chip ${u.drvFilter===k?'on':''}" data-act="drv-filter" data-v="${k}">${l} · ${counts[k]}</button>`;
  const list=rows.length?rows.map(r=>`<div class="li ${r.v.id===u.drvSel?'on':''}" data-act="drv-sel" data-id="${esc(r.v.id)}"><div class="ava">${initials(r.v.driver)}</div><div style="flex:1;min-width:0"><b style="display:block;overflow:hidden;text-overflow:ellipsis;white-space:nowrap">${esc(r.v.driver)}</b><span class="xs muted">${esc(vSub(r.v))} · ${fmt.kmpl(r.c.kmpl)} km/l</span></div><div style="text-align:right"><span class="badge ${r.st.cls}">${r.st.label}</span>${r.g?`<div class="xs num b" style="color:${r.g.money>=0?'var(--ok-t)':'var(--bad-t)'}">${Math.round(r.g.money)>0?'+':''}${fmt.brl(r.g.money)}</div>`:''}</div></div>`).join(''):`<div class="empty"><b>Nenhum condutor</b>Ajuste o filtro ou a busca.</div>`;
  const left=`<div class="card listc rise" style="padding:18px"><div class="stack" style="gap:10px;margin-bottom:12px"><div class="chips">${chip('all','Todos')}${chip('up','Evoluíram')}${chip('down','Regrediram')}${chip('base','Sem base')}</div><div class="row" style="flex-wrap:nowrap"><input class="inp" data-chg="drv-q" placeholder="Buscar por nome ou placa" value="${esc(u.drvQ)}" style="flex:1" aria-label="Buscar condutor"><select class="inp" data-chg="drv-sort" style="width:auto" aria-label="Ordenar"><option value="money" ${u.drvSort==='money'?'selected':''}>Maior perda</option><option value="kmpl" ${u.drvSort==='kmpl'?'selected':''}>Melhor consumo</option><option value="score" ${u.drvSort==='score'?'selected':''}>Melhor nota</option><option value="name" ${u.drvSort==='name'?'selected':''}>Nome</option></select></div></div><div class="scrolly stack" style="gap:2px">${list}</div></div>`;
  return`<div class="md sec">${left}<div id="drv-detail">${u.drvSel?drvDetail(C,u.drvSel):'<div class="card empty"><b>Selecione um condutor</b></div>'}</div></div>`;
}
function drvDetail(C,id){
  const u=S.u;const v=C.fleet.byId[id];const c=C.cur.byVeh[id],p=C.prev.byVeh[id];const st=vehStatus(C.curEq,C.prev,id);
  const dt=tabsHtml([['resumo','Painel'],['indicadores','Todos os indicadores'],['dia','Dia a dia'],['msg','Mensagens']],u.drvDet,'drv-det');
  const head=`<div class="card rise"><div class="row" style="justify-content:space-between;flex-wrap:nowrap"><div class="row" style="flex-wrap:nowrap"><div class="ava lg">${initials(v.driver)}</div><div><h2 style="font-size:24px;font-weight:900">${esc(v.driver)}</h2><div class="muted">${esc(vSub(v))}</div></div></div><div class="row"><span class="badge ${st.cls}">${st.label}</span>${c?scoreBadge(c.score):''}</div></div></div>`;
  let inner='';
  if(!c)return head+'<div class="card empty rise sec"><b>Sem rodagem no período</b></div>';
  if(u.drvDet==='resumo'){
    inner=drvDash(C,id);
  }else if(u.drvDet==='indicadores'){
    inner=drvIndTable(C,id);
  }else if(u.drvDet==='dia'){
    const vf=x=>x===id;const ds=dailySeries(C.cid,ST,C.P.from,C.P.to,vf);const ref=p&&p.kmpl?p.kmpl:c.kmpl;const lead=(wdOf(C.P.from)+6)%7;
    const cells=['seg','ter','qua','qui','sex','sáb','dom'].map(d=>`<div class="hd">${d}</div>`).join('')+'<div></div>'.repeat(lead)+ds.map((d,i)=>{const a=d.a;const k=a?a.kmpl:null;const cl=k==null?'e':k>=ref*1.02?'g':k<=ref*0.98?'r':'y';return`<div class="${cl}" style="--i:${i}" ${a?`data-tt="<b>${fmt.dmy(d.date)}</b><br>${fmt.n(a.km,0)} km · ${fmt.n(k,2)} km/l"`:`data-tt="${fmt.dmy(d.date)} · sem rodagem"`}>${+d.date.slice(8)}</div>`}).join('');
    inner=`<div class="card sec">${cardH('Dia a dia','Cor pelo consumo contra a média de comparação')}<div class="hm">${cells}</div><div class="leg" style="margin-top:14px"><span><i style="background:var(--ok-s)"></i>Melhor que a comparação</span><span><i style="background:var(--warn-s)"></i>Igual</span><span><i style="background:var(--bad-s)"></i>Pior</span><span><i style="background:var(--soft)"></i>Sem rodagem</span></div></div>`;
  }else{
    const recs=validRecs(C.cid,ST).filter(r=>r.veh===id&&r.t>=T0-6).sort((a,b)=>b.t-a.t);
    inner=`<div class="card sec">${cardH('Mensagens dos últimos dias','Texto pronto para enviar ao condutor')}<div class="stack">${recs.length?recs.map(r=>{const m=dayMessage(C.cid,ST,id,r.t);return m?msgCardHtml(C,m,r.t):''}).join(''):'<div class="empty"><b>Sem rodagem nos últimos 7 dias</b></div>'}</div></div>`;
  }
  return head+dt+inner;
}
function msgCardHtml(C,m,t){
  return`<div class="msgcard rise"><div class="row" style="justify-content:space-between;flex-wrap:nowrap"><div><b>${esc(m.name)}</b> <span class="xs muted">${esc(m.pl||m.veh)} · ${fmt.dm(dIso(t))}</span></div>${scoreBadge(m.score)}</div><div class="bubble">${esc(m.text)}</div><div class="row"><button class="btn sm ghost" data-act="msg-copy" data-v="${esc(m.veh)}" data-t="${t}">${ico('copy',14)} Copiar mensagem</button>${m.phone?`<button class="btn sm primary" data-act="msg-wa" data-v="${esc(m.veh)}" data-t="${t}">${ico('msg',14)} WhatsApp</button>`:''}</div></div>`;
}
function drvMessages(C){
  const u=S.u;if(!u.msgDay)u.msgDay=dIso(T0-1);const t=dIdx(u.msgDay);
  const msgs=C.fleet.vehicles.map(v=>dayMessage(C.cid,ST,v.id,t)).filter(Boolean).sort((a,b)=>(a.score??999)-(b.score??999));
  const hist=msgHist(C);
  const evo=hist.length?msgEvolution(C,hist):REAL.on?`<div class="card rise"><div class="empty"><b>${REAL.busy['msg'+(C.rcid||C.cid)]?'Carregando as mensagens enviadas…':'Nenhuma mensagem marcada como enviada'}</b>Quando o CS ou o robô marcar uma mensagem como enviada, a evolução da nota aparece aqui.</div></div>`:'';
  const nav=`<div class="row"><button class="btn sm ghost" data-act="msg-day" data-v="-1" aria-label="Dia anterior" style="transform:scaleX(-1)">${ico('chev',14)}</button><input class="inp" type="date" style="width:160px;height:34px" max="${TODAY}" value="${u.msgDay}" data-chg="msg-day" aria-label="Dia"><button class="btn sm ghost" data-act="msg-day" data-v="1" aria-label="Próximo dia">${ico('chev',14)}</button></div>`;
  if(REAL.on)return evo+gestDiaBlock(C,u.msgDay)+msgDiaBlock(C,u.msgDay,nav);
  return evo+`<div class="card rise sec">${cardH('Mensagem do dia',`${msgs.length} condutores rodaram em ${fmt.dmy(u.msgDay)}`,`<div class="row"><button class="btn sm ghost" data-act="msg-day" data-v="-1" aria-label="Dia anterior" style="transform:scaleX(-1)">${ico('chev',14)}</button><input class="inp" type="date" style="width:160px;height:34px" max="${TODAY}" value="${u.msgDay}" data-chg="msg-day" aria-label="Dia"><button class="btn sm ghost" data-act="msg-day" data-v="1" aria-label="Próximo dia">${ico('chev',14)}</button></div>`)}<div class="grid g2">${msgs.length?msgs.map(m=>msgCardHtml(C,m,t)).join(''):'<div class="empty" style="grid-column:1/-1"><b>Ninguém rodou nesse dia</b>Escolha outra data.</div>'}</div></div>`;
}
/* ---------- Mensagens do dia (servidor): o mesmo texto que o robô envia; CS marca e desmarca o que foi enviado ---------- */
const MSGD={},CONDS={};
const recarregaMot=aba=>()=>{if(CUR_ROUTE==='motoristas'&&S.u.drvTab===aba)softRender()};
function msgDiaDe(C,dia){
  const k=(C.rcid||C.cid)+'|'+dia;
  if(!MSGD[k]){MSGD[k]={busy:true};srv('/api/v1/clientes/'+C.def.srvId+'/mensagens?dia='+dia).then(l=>{MSGD[k]={lista:l||[]}}).catch(e=>{MSGD[k]={err:e.message}}).finally(recarregaMot('mensagens'))}
  return[k,MSGD[k]];
}
function msgDiaBlock(C,dia,nav){
  const [k,x]=msgDiaDe(C,dia);const pode=podeEditarContrato();
  const card=(sub,corpo)=>`<div class="card rise sec">${cardH('Mensagens do dia',sub,nav)}${corpo}</div>`;
  if(x.busy)return card('Carregando…','<div class="skel" style="min-height:160px"></div>');
  if(x.err)return card('Não foi possível carregar',`<div class="empty"><b>${esc(x.err)}</b></div>`);
  /* desligado não aparece na fila, mesmo que o servidor ainda o mande (data-i continua o índice da lista do servidor) */
  const cid=C.rcid||C.cid,l=x.lista.map((m,i)=>({m,i})).filter(o=>!isDesl(cid,o.m.motorista)),env=l.filter(o=>o.m.enviada).length,semTel=l.filter(o=>!o.m.telefone).length;
  const quando=d=>new Date(d).toLocaleString('pt-BR',{day:'2-digit',month:'2-digit',hour:'2-digit',minute:'2-digit'});
  const cards=l.map(({m,i})=>{const wa=m.telefone?waUrl(m.telefone,m.texto):null;const da=`data-k="${esc(k)}" data-i="${i}"`;
    const tel=pode?(m.telefone?`<span class="xs muted">${esc(m.telefone)}</span>`:`<div class="row" style="flex-wrap:nowrap;gap:6px"><input class="inp" id="msgs-tel-${i}" type="tel" placeholder="Telefone (DDD + número)" style="height:32px;flex:1" aria-label="Telefone de ${esc(m.motorista)}"><button class="btn sm ghost" data-act="msgs-tel" ${da}>Salvar</button></div>`):'';
    return`<div class="msgcard rise"><div class="row" style="justify-content:space-between;flex-wrap:nowrap"><div><b>${esc(m.motorista)}</b> <span class="xs muted">${m.foco_rotulo?'Foco: '+esc(m.foco_rotulo):''}</span></div>${m.enviada?`<span class="badge ok">ENVIADA ${quando(m.enviada)}</span>`:'<span class="badge n">A ENVIAR</span>'}</div>
    <div class="bubble" style="white-space:pre-wrap">${esc(m.texto)}</div>${tel}
    <div class="row">${pode&&wa?`<a class="btn sm primary" href="${wa}" target="_blank" rel="noopener" data-act="msgs-wa" ${da}>${ico('msg',14)} WhatsApp</a>`:''}<button class="btn sm ghost" data-act="msgs-copy" ${da}>${ico('copy',14)} Copiar</button>${pode?(m.enviada?`<button class="btn sm ghost" data-act="msgs-unmark" ${da}>Desmarcar enviada</button>`:`<button class="btn sm ghost" data-act="msgs-mark" ${da}>${ico('check',14)} Marcar enviada</button>`):''}</div></div>`}).join('');
  const sub=l.length?`${l.length} condutores rodaram em ${fmt.dmy(dia)} · ${env} enviada${env===1?'':'s'}${pode&&semTel?` · ${semTel} sem telefone`:''}`:`Ninguém rodou em ${fmt.dmy(dia)}`;
  return card(sub,l.length?`<div class="xs muted" style="margin:-4px 0 12px">Texto igual ao que o robô do WhatsApp envia. O WhatsApp abre a conversa com a mensagem pronta; depois de enviar, marque como enviada.</div><div class="grid g2">${cards}</div>`:'<div class="empty"><b>Sem mensagens nesse dia</b>Escolha outra data.</div>');
}
const msgsItem=el=>{const x=MSGD[el.dataset.k];return x&&x.lista?x.lista[+el.dataset.i]:null};
/* telefone salvo: vale na fila, no botão WhatsApp do Resultado semanal e para o robô */
function aplicaTelefone(cid,motorista,tel){
  const k=nkey(motorista);
  for(const id of [cid,cid+DRV_SUF]){const f=DB.fleets[id];if(!f)continue;const v=f.byId[f.drvPlate[k]];if(v&&(id!==cid||nkey(v.driver)===k))v.phone=tel}
  for(const key in MSGD)if(key.startsWith(cid+'|')&&MSGD[key].lista)MSGD[key].lista.forEach(m=>{if(nkey(m.motorista)===k)m.telefone=tel});
  const c=CONDS[cid];if(c&&c.lista)c.lista.forEach(m=>{if(nkey(m.motorista)===k)m.telefone=tel});
}
async function salvaTelefone(cid,motorista,valor){
  const def=CLIENT_DEFS.find(c=>c.id===cid);
  try{const r=await srv('/api/v1/clientes/'+def.srvId+'/mensagens/telefone','PUT',{motorista,telefone:valor});const t=(r&&r.telefone)||'';aplicaTelefone(cid,motorista,t);toast(t?'Telefone de '+motorista+' salvo.':'Telefone de '+motorista+' apagado.');return true}
  catch(e){toast(e.message);return false}
}

/* ---------- Resumo do gestor (servidor): o compilado da frota inteira no dia, diferente da análise de cada condutor.
   Nota de premiação, produtividade, condutores avaliados, média da frota, indicadores e os 5 que mais precisam de atenção.
   O robô manda junto com as mensagens do dia a cada gestor cadastrado em Telefones › Gestores da frota. ---------- */
const GESTD={},GESTS={};
function gestDe(C,dia,tipo='diario'){
  const k=(C.rcid||C.cid)+'|'+dia+'|'+tipo;
  if(!GESTD[k]){GESTD[k]={busy:true};srv('/api/v1/clientes/'+C.def.srvId+'/mensagens/gestor?dia='+dia+'&periodo='+tipo).then(r=>{GESTD[k]={r:r||{}}}).catch(e=>{GESTD[k]={err:e.message}}).finally(()=>{recarregaMot('mensagens')();recarregaGest()})}
  return[k,GESTD[k]];
}
function gestDiaBlock(C,dia){
  const [k,x]=gestDe(C,dia);const pode=podeEditarContrato();
  const card=(sub,corpo)=>`<div class="card rise sec">${cardH('Resumo do gestor',sub)}${corpo}</div>`;
  if(x.busy)return card('Carregando…','<div class="skel" style="min-height:120px"></div>');
  if(x.err)return card('Não foi possível carregar',`<div class="empty"><b>${esc(x.err)}</b></div>`);
  const r=x.r,gs=r.gestores||[],env=gs.filter(g=>g.enviada).length;
  const quando=d=>new Date(d).toLocaleString('pt-BR',{day:'2-digit',month:'2-digit',hour:'2-digit',minute:'2-digit'});
  const linhas=gs.map((g,i)=>{const da=`data-k="${esc(k)}" data-i="${i}"`;const wa=g.telefone&&r.veiculos?waUrl(g.telefone,g.texto):null;
    return`<div class="row" style="justify-content:space-between;gap:8px;padding:10px 0 0;margin-top:10px;border-top:1px solid var(--line)"><div><b>${esc(g.nome||'Gestor')}</b> <span class="xs muted">${esc(g.telefone||'')}</span></div>
    <div class="row" style="gap:6px">${g.enviada?`<span class="badge ok">ENVIADA ${quando(g.enviada)}</span>`:'<span class="badge n">A ENVIAR</span>'}${pode&&wa?`<a class="btn sm primary" href="${wa}" target="_blank" rel="noopener" data-act="gest-wa" ${da}>${ico('msg',14)} WhatsApp</a>`:''}${pode&&!g.enviada&&r.veiculos?`<button class="btn sm ghost" data-act="gest-mark" ${da}>${ico('check',14)} Marcar enviada</button>`:''}</div></div>`}).join('');
  const sub=r.veiculos?`Frota em ${fmt.dmy(dia)} · ${r.condutores||0} condutores avaliados · ${gs.length?`${env} de ${gs.length} gestor${gs.length===1?'':'es'} com envio`:'nenhum gestor cadastrado'}`:`Nenhum veículo rodou em ${fmt.dmy(dia)}`;
  const semG=gs.length?'':`<div class="xs muted" style="margin-top:10px">${pode?'Cadastre o gestor na tela <a href="#/gestores">Gestores</a> para o robô do WhatsApp enviar todo dia.':'Nenhum gestor cadastrado.'}</div>`;
  return card(sub,`<div class="xs muted" style="margin:-4px 0 12px">Mensagem própria do gestor: o compilado da frota inteira, diferente da análise que cada condutor recebe.</div>
    <div class="bubble" style="white-space:pre-wrap">${esc(r.texto||'')}</div><div class="row" style="margin-top:8px"><button class="btn sm ghost" data-act="gest-copy" data-k="${esc(k)}">${ico('copy',14)} Copiar</button></div>${linhas}${semG}`);
}
const gestItem=el=>{const x=GESTD[el.dataset.k];return x&&x.r&&x.r.gestores?x.r.gestores[+el.dataset.i]:null};
async function marcaGestor(el){
  const g=gestItem(el),[,dia,periodo='diario']=el.dataset.k.split('|'),def=CLIENT_DEFS.find(c=>c.id===S.client);if(!g||!def)return;el.disabled=true;
  try{await srv('/api/v1/clientes/'+def.srvId+'/mensagens/gestor/enviada','PUT',{dia,periodo,telefone:g.telefone});g.enviada=new Date().toISOString();toast('Resumo marcado como enviado a '+(g.nome||'o gestor')+'.')}
  catch(e){toast(e.message)}
  go();
}
/* ---------- Gestores · evolução: mensagens enviadas aos condutores por dia analisado e a Nota Gobrax do dia (a nota do mês
   de cada condutor guardada no envio; média de quem recebeu). Dois gráficos com os mesmos dias, um embaixo do outro:
   escalas diferentes não dividem um eixo. ---------- */
function gestEvolucao(C){
  const cid=C.rcid||C.cid,sent=REAL.msgs[cid],per=S.u.gPer||30;
  const seg=segHtml([['30','30 dias'],['60','60 dias'],['90','90 dias']],String(per),'gest-per');
  const card=(sub,corpo)=>`<div class="card rise sec">${cardH('Envios das mensagens e Nota Gobrax',sub,seg)}${corpo}</div>`;
  if(!sent)return card('Carregando…','<div class="skel" style="min-height:260px"></div>');
  const fim=T0-1,ini=T0-per,by={};
  for(const s of sent){if(isDesl(cid,s.motorista))continue;
    for(const e of s.envios||[]){const t=dIdx(String(e.dia).slice(0,10));if(t<ini||t>fim)continue;
      const d=by[t]=by[t]||{n:0,s:0,k:0};d.n++;const nt=nv(e.nota);if(nt!=null&&nt>=0&&nt<=100){d.s+=nt;d.k++}}}
  const dias=[];for(let t=ini;t<=fim;t++)dias.push(t);
  const qtd=dias.map(t=>by[t]?by[t].n:0),nota=dias.map(t=>by[t]&&by[t].k?by[t].s/by[t].k:null),labels=dias.map(t=>fmt.dm(dIso(t)));
  const total=qtd.reduce((a,b)=>a+b,0),comEnvio=qtd.filter(Boolean).length;
  if(!total)return card(`Últimos ${per} dias`,'<div class="empty"><b>Nenhuma mensagem enviada no período</b>Quando o robô do WhatsApp enviar as mensagens do dia, os envios e a nota aparecem aqui.</div>');
  const iN=nota.map((v,i)=>v!=null?i:-1).filter(i=>i>=0),n0=iN.length?nota[iN[0]]:null,n1=iN.length?nota[iN[iN.length-1]]:null;
  const dlt=iN.length>1?n1-n0:null;
  const kpi=(t,v,s)=>`<div><div class="xs muted">${t}</div><div class="v" style="font-size:24px;font-weight:800">${v}</div><div class="xs muted">${s}</div></div>`;
  const topo=`<div class="grid g3" style="gap:16px;margin-bottom:14px">
    ${kpi('Mensagens enviadas',fmt.n(total,0),`em ${comEnvio} dia${comEnvio===1?'':'s'} dos últimos ${per}`)}
    ${kpi('Nota Gobrax no 1º envio do período',n0!=null?fmt.n(n0,1):'—',iN.length?fmt.dmy(dIso(dias[iN[0]])):'sem nota')}
    ${kpi('Nota Gobrax no último envio',n1!=null?fmt.n(n1,1):'—',dlt!=null?`${dl(dlt,true,1,' pts')} no período`:'sem duas notas para comparar')}</div>`;
  const vs=nota.filter(v=>v!=null);
  const passo=Math.max(1,Math.ceil(dias.length/8));   /* as mesmas datas embaixo dos dois gráficos */
  const rng=vs.length?{ymin:Math.max(0,Math.floor(Math.min(...vs)/5)*5-5),ymax:Math.min(100,Math.ceil(Math.max(...vs)/5)*5+5)}:{};
  const linha=lineChart({labels,series:[{vals:nota,color:'var(--laranja)',dots:true,join:true}],...rng,band:true,step:passo,w:720,h:220,pl:44,pr:10,yfmt:v=>fmt.n(v,0),
    tip:i=>by[dias[i]]?`<b>${fmt.dmy(dIso(dias[i]))}</b><br>Nota Gobrax: ${nota[i]!=null?fmt.n(nota[i],1):'sem nota'}<br>${qtd[i]} mensagem(ns) enviada(s)`:'',aria:'Nota Gobrax por dia'});
  const barras=dailyBars(qtd,labels,{w:720,h:170,u:' mensagem(ns)',int:true,step:passo,aria:'Mensagens enviadas por dia'});
  return card(`Últimos ${per} dias · dia analisado (a mensagem sai na manhã seguinte)`,`${topo}
    <div class="tag">Nota Gobrax do dia</div><div class="xs muted" style="margin:2px 0 4px">Média da nota do mês dos condutores que receberam a mensagem, como estava naquele dia. Dia sem envio fica sem ponto.</div>${linha}
    <div class="tag" style="margin-top:14px">Mensagens enviadas por dia</div><div class="xs muted" style="margin:2px 0 4px">Análises do dia enviadas aos condutores (pelo robô ou marcadas no painel).</div>${barras}`);
}
/* ---------- TELA · Gestores da frota: cadastro do telefone e escolha do que cada gestor recebe no resumo ---------- */
let SECG=null;
const recarregaGest=()=>{if(CUR_ROUTE==='gestores')softRender()};
const FREQ_G=[['diario','Diário','todo dia, resumo de ontem'],['semanal','Semanal','toda segunda, resumo da semana anterior'],['mensal','Mensal','dia 1º, resumo do mês anterior']];
const GRUPOS_G=[['visao','Números da frota'],['indicadores','Indicadores'],['analise','Análise']];
function gestoresDe(C){
  const cid=C.rcid||C.cid;
  if(!GESTS[cid]){GESTS[cid]={busy:true};srv('/api/v1/clientes/'+C.def.srvId+'/gestores').then(l=>{GESTS[cid]={lista:l||[]}}).catch(e=>{GESTS[cid]={err:e.message}}).finally(recarregaGest)}
  if(!SECG){SECG={busy:true};srv('/api/v1/mensagens/gestor/secoes').then(l=>{SECG={lista:l||[]}}).catch(e=>{SECG={err:e.message}}).finally(recarregaGest)}
  return[GESTS[cid],SECG];
}
function vGestores(C){
  const head=pageH('Gestores da frota',`${esc(C.def.name)} · quem recebe pelo WhatsApp o resumo da frota (diário, semanal ou mensal) e o que cada um recebe`);
  if(!REAL.on)return head+'<div class="card rise"><div class="empty"><b>Gestores só na plataforma</b>Abra o painel pelo servidor (/painel) para cadastrar.</div></div>';
  const pode=podeEditarContrato();
  if(!pode)return head+'<div class="card rise"><div class="empty"><b>Só CS e administrador</b>O cadastro dos gestores fica com quem pode editar o cliente.</div></div>';
  const [x,sx]=gestoresDe(C);
  if(x.busy||sx.busy)return head+'<div class="skel" style="min-height:300px"></div>';
  if(x.err||sx.err)return head+`<div class="card rise"><div class="empty"><b>Não foi possível carregar</b>${esc(x.err||sx.err)}</div></div>`;
  const secs=sx.lista,rot=Object.fromEntries(secs.map(s=>[s.chave,s.rotulo]));
  const gEd=S.u.gEdit?x.lista.find(g=>g.telefone===S.u.gEdit):null;
  const marcada=s=>gEd?(gEd.secoes||[]).includes(s.chave):true;
  const freqDe=g=>(g&&g.frequencias&&g.frequencias.length)?g.frequencias:['diario'];
  const freqs=FREQ_G.map(([v,t,d])=>`<label class="sm" style="display:flex;gap:8px;align-items:center;cursor:pointer"><input type="checkbox" name="gest-freq" value="${v}"${freqDe(gEd).includes(v)?' checked':''}> <b>${t}</b> <span class="xs muted">${d}</span></label>`).join('');
  /* formulário: telefone, nome e as partes da mensagem; editar não troca o telefone (é a chave: para outro número, remova e cadastre de novo) */
  const grupos=GRUPOS_G.map(([g,t])=>{const l=secs.filter(s=>s.grupo===g);if(!l.length)return'';
    return`<div><div class="tag">${t}</div>${l.map(s=>`<label class="sm" style="display:flex;gap:8px;align-items:center;margin-top:8px;cursor:pointer"><input type="checkbox" name="gest-sec" value="${esc(s.chave)}"${marcada(s)?' checked':''}> ${esc(s.rotulo)}</label>`).join('')}</div>`}).join('');
  const form=`<div class="card rise sec">${cardH(gEd?'Editar '+esc(gEd.nome||'gestor'):'Adicionar gestor','Telefone do gestor, quando e o que ele vai receber. A mensagem é diferente da dos condutores: é o resumo da frota inteira.')}
    <div class="row" style="gap:8px;flex-wrap:wrap"><input class="inp" id="gest-nome" placeholder="Nome do gestor" maxlength="80" value="${esc(gEd?gEd.nome:'')}" style="max-width:260px;height:36px" aria-label="Nome do gestor">
    <input class="inp" id="gest-tel" type="tel" placeholder="Telefone (DDD + número)" value="${esc(gEd?gEd.telefone:'')}"${gEd?' readonly title="Para trocar o número, remova o gestor e cadastre de novo"':''} style="max-width:240px;height:36px" aria-label="Telefone do gestor"></div>
    <div class="xs muted" style="margin:14px 0 6px">Quando ele recebe (pode marcar mais de um):</div>
    <div class="row" style="gap:18px;flex-wrap:wrap">${freqs}</div>
    <div class="xs muted" style="margin:14px 0 2px">O que ele recebe:</div>
    <div class="grid g3" style="gap:16px">${grupos}</div>
    <div class="row" style="gap:8px;margin-top:16px;flex-wrap:wrap"><button class="btn sm primary" data-act="gest-add">${ico('check',14)} ${gEd?'Salvar alterações':'Adicionar gestor'}</button>
    <button class="btn sm ghost" data-act="gest-sel" data-v="1">Marcar tudo</button><button class="btn sm ghost" data-act="gest-sel" data-v="0">Desmarcar tudo</button>${gEd?'<button class="btn sm ghost" data-act="gest-cancel">Cancelar</button>':''}</div></div>`;
  /* lista: cada gestor com o que recebe e a prévia de cada resumo dele (diário de ontem, última semana, último mês) */
  const dia=dIso(T0-1),NOMEF=Object.fromEntries(FREQ_G.map(([v,t])=>[v,t]));
  const previa=(g,tipo)=>{const [,xd]=gestDe(C,dia,tipo);if(xd.busy)return'<div class="xs muted">Carregando a prévia…</div>';if(xd.err)return`<div class="xs muted">${esc(xd.err)}</div>`;
    const e=((xd.r||{}).gestores||[]).find(y=>y.telefone===g.telefone);return e?`<div class="bubble" style="white-space:pre-wrap;margin-top:8px">${esc(e.texto)}</div>`:'<div class="xs muted">Sem prévia para este gestor.</div>'};
  const total=secs.length;
  const cards=x.lista.map((g,i)=>{const s=g.secoes||[];const tudo=s.length>=total;
    return`<div class="msgcard rise"><div class="row" style="justify-content:space-between;flex-wrap:nowrap;gap:8px"><div><b>${esc(g.nome||'Gestor')}</b> <span class="xs muted">${esc(g.telefone)}</span></div>
      <span class="badge ${tudo?'ok':'n'}">${tudo?'RECEBE TUDO':s.length+' DE '+total+' PARTES'}</span></div>
      ${tudo?'':`<div class="xs muted" style="margin-top:6px">${s.map(k=>esc(rot[k]||k)).join(' · ')}</div>`}
      <div class="row" style="gap:6px;margin-top:6px">${freqDe(g).map(f=>`<span class="badge ok">${NOMEF[f].toUpperCase()}</span>`).join('')}</div>
      ${freqDe(g).map(f=>`<details style="margin-top:8px"><summary class="sm" style="cursor:pointer">Ver o resumo ${f==='diario'?'de '+fmt.dm(dia):f==='semanal'?'semanal':'mensal'}</summary>${previa(g,f)}</details>`).join('')}
      <div class="row" style="margin-top:10px;gap:6px"><button class="btn sm ghost" data-act="gest-edit" data-i="${i}">${ico('edit',14)} Editar</button><a class="btn sm ghost" href="${waUrl(g.telefone,'')}" target="_blank" rel="noopener">${ico('msg',14)} Conferir</a><button class="btn sm ghost" data-act="gest-del" data-i="${i}">Remover</button></div></div>`}).join('');
  const lista=`<div class="card rise sec">${cardH('Gestores cadastrados',x.lista.length?`${x.lista.length} gestor${x.lista.length===1?'':'es'} · o robô manda às 08:00: diário todo dia, semanal na segunda, mensal no dia 1º`:'Nenhum gestor cadastrado ainda')}
    ${x.lista.length?`<div class="grid g2">${cards}</div>`:'<div class="empty"><b>Nenhum gestor</b>Cadastre acima quem deve receber o resumo da frota.</div>'}</div>`;
  return head+gestEvolucao(C)+form+lista;
}
async function salvaGestor(el){
  const cid=S.client,def=CLIENT_DEFS.find(c=>c.id===cid),n=$('#gest-nome'),t=$('#gest-tel');if(!def||!t||!t.value.trim()){toast('Informe o telefone do gestor.');return}
  const secoes=[...document.querySelectorAll('input[name="gest-sec"]:checked')].map(i=>i.value);
  if(!secoes.length){toast('Escolha ao menos uma parte para o gestor receber.');return}
  const frequencias=[...document.querySelectorAll('input[name="gest-freq"]:checked')].map(i=>i.value);
  if(!frequencias.length){toast('Escolha quando o gestor recebe: diário, semanal ou mensal.');return}
  el.disabled=true;
  try{const r=await srv('/api/v1/clientes/'+def.srvId+'/gestores','PUT',{nome:n?n.value.trim():'',telefone:t.value,secoes,frequencias});toast('Gestor '+((r&&r.nome)||'')+' salvo.');S.u.gEdit=null;delete GESTS[cid];for(const key in GESTD)if(key.startsWith(cid+'|'))delete GESTD[key]}
  catch(e){toast(e.message);el.disabled=false;return}
  go();
}
async function apagaGestor(el){
  const cid=S.client,def=CLIENT_DEFS.find(c=>c.id===cid),x=GESTS[cid],g=x&&x.lista&&x.lista[+el.dataset.i];if(!def||!g)return;
  if(!confirm('Remover '+(g.nome||g.telefone)+' dos gestores?\n\nEle deixa de receber o resumo da frota.'))return;
  el.disabled=true;
  try{await srv('/api/v1/clientes/'+def.srvId+'/gestores?telefone='+encodeURIComponent(g.telefone),'DELETE');toast('Gestor removido.');delete GESTS[cid];for(const key in GESTD)if(key.startsWith(cid+'|'))delete GESTD[key]}
  catch(e){toast(e.message)}
  go();
}

/* ---------- Telefones dos condutores (CS e administrador): quem rodou nos últimos 90 dias e quem já tem telefone ---------- */
function drvPhones(C){
  const cid=C.rcid||C.cid;
  if(!REAL.on)return'<div class="card rise"><div class="empty"><b>Telefones só na plataforma</b>Abra o painel pelo servidor (/painel) para cadastrar.</div></div>';
  if(!CONDS[cid]){CONDS[cid]={busy:true};buscaCondutores(cid).then(l=>{CONDS[cid]={lista:l}}).catch(e=>{CONDS[cid]={err:e.message}}).finally(recarregaMot('telefones'))}
  const x=CONDS[cid];const pode=podeEditarContrato();
  if(x.busy)return'<div class="skel" style="min-height:300px"></div>';
  if(x.err)return`<div class="card rise"><div class="empty"><b>Não foi possível carregar</b>${esc(x.err)}</div></div>`;
  const q=nkey(S.u.telQ||'');const filtro=S.u.telF==='desl'?'all':(S.u.telF||'all');
  /* desligado sai da lista principal; fica numa seção recolhida "Desligados" para conferir e reativar */
  const todos=x.lista.map((c,i)=>({c,i})).filter(r=>r.c&&r.c.motorista);const eDesl=r=>r.c.desligado||isDesl(cid,r.c.motorista);
  const ativos=todos.filter(r=>!eDesl(r)),desl=todos.filter(eDesl);const com=ativos.filter(r=>r.c.telefone).length;const nDesl=desl.length;
  const rows=ativos.filter(r=>filtro==='all'||(filtro==='sem')===!r.c.telefone).filter(r=>!q||nkey(r.c.motorista).includes(q));
  const linha=({c,i})=>`<tr><td><b>${esc(c.motorista)}</b></td><td class="r muted">${c.ultimo_dia?fmt.dmy(c.ultimo_dia):'não rodou em 90 dias'}</td><td class="r num">${c.dias||0}</td>
    <td>${pode?`<div class="row" style="flex-wrap:nowrap;gap:6px"><input class="inp" id="tel-${i}" type="tel" value="${esc(c.telefone||'')}" placeholder="DDD + número" style="height:32px;min-width:160px" aria-label="Telefone de ${esc(c.motorista)}"><button class="btn sm ghost" data-act="tel-save" data-i="${i}">Salvar</button></div>`:esc(c.telefone||'—')}</td>
    <td><div class="row" style="flex-wrap:nowrap;gap:6px">${c.telefone?`<a class="btn sm ghost" href="${waUrl(c.telefone,'')}" target="_blank" rel="noopener">${ico('msg',14)} Conferir</a>`:''}${pode?`<button class="btn sm ghost" data-act="tel-desl" data-i="${i}" data-v="1">Desligar</button>`:''}</div></td></tr>`;
  const linhaD=({c,i})=>`<tr><td><b>${esc(c.motorista)}</b> <span class="badge n">Desligado</span></td><td class="r muted">${c.desligado_em?fmt.dmy(String(c.desligado_em).slice(0,10)):'—'}</td><td>${pode?`<button class="btn sm ghost" data-act="tel-desl" data-i="${i}" data-v="0">Reativar</button>`:''}</td></tr>`;
  const secDesl=nDesl?`<details class="desl-sec" id="tel-desligados"${S.u.telDeslOpen?' open':''}><summary><b>Desligados (${nDesl})</b> <span class="xs muted">· não aparecem nas telas de motoristas, na fila de mensagens nem no robô; os totais da frota continuam com o que rodaram</span></summary>
    <div class="scroll-x" style="margin-top:10px"><table class="tbl"><thead><tr><th>Condutor</th><th class="r">Desligado em</th><th></th></tr></thead><tbody>${desl.map(linhaD).join('')}</tbody></table></div></details>`:'';
  return`<div class="card rise sec">${cardH('Telefones dos condutores',`${com} de ${ativos.length} com telefone${nDesl?` · ${nDesl} desligado${nDesl===1?'':'s'}`:''} · quem rodou nos últimos 90 dias e quem já tem telefone. Usados pela fila de mensagens e pelo robô do WhatsApp; desligado não recebe mensagem.`,segHtml([['all','Todos'],['sem','Sem telefone'],['com','Com telefone']],filtro,'tel-filter'))}
  <div class="row" style="margin-bottom:12px;gap:8px"><input class="inp" data-chg="tel-q" placeholder="Buscar condutor" value="${esc(S.u.telQ||'')}" style="max-width:320px" aria-label="Buscar condutor">${pode?`<button class="btn sm ghost" data-act="tel-imp">Importar planilha</button>`:''}</div>
  ${rows.length?`<div class="scroll-x"><table class="tbl"><thead><tr><th>Condutor</th><th class="r">Último dia</th><th class="r">Dias (90)</th><th>Telefone</th><th></th></tr></thead><tbody>${rows.map(linha).join('')}</tbody></table></div>`:'<div class="empty"><b>Nenhum condutor</b>Ajuste o filtro ou a busca.</div>'}
  ${secDesl}
  <div class="xs muted" style="margin-top:10px">Com ou sem o 55, com ou sem DDD 0: o número é conferido ao salvar. Apague o campo e salve para tirar o telefone.</div></div>`;
}
/* ---------- Importar telefones de uma planilha (colar do Excel ou .csv): casa cada nome com os condutores da plataforma ---------- */
/* telefone como o servidor grava (NormalizarTelefone): só dígitos, sem 0 de discagem, com 55; '' se não for celular/fixo do Brasil */
const telBR=s=>{let d=String(s||'').replace(/\D/g,'').replace(/^0+/,'');if(d.length===10||d.length===11)d='55'+d;return /^55\d{10,11}$/.test(d)?d:''};
function lePlanilhaTel(texto,lista){
  const porNome={};(lista||[]).forEach(c=>{porNome[nkey(c.motorista)]=c});
  const donoTel={};(lista||[]).forEach(c=>{const t=telBR(c.telefone);if(t)donoTel[t]=nkey(c.motorista)});
  const rows=[];let ignoradas=0,colNome=-1,colTel=-1;
  const celulas=l=>{let c=l.split(/\t|;/);if(c.length<2)c=l.split(',');return c.map(x=>x.trim().replace(/^"(.*)"$/,'$1').trim())};
  String(texto||'').split(/\r?\n/).forEach(l=>{
    if(!l.trim())return;
    const cels=celulas(l);
    /* cabeçalho: diz qual coluna é o nome e qual é o telefone (a planilha pode ter CPF, matrícula…) */
    if(colTel<0&&!cels.some(c=>/\d{6}/.test(c.replace(/\D/g,'')))){
      const t=cels.findIndex(c=>/tel|cel|fone|whats|contato|n[uú]mero/i.test(c)),n=cels.findIndex(c=>/nome|motorista|condutor/i.test(c));
      if(t>=0){colTel=t;colNome=n}ignoradas++;return}
    const nome=colNome>=0?cels[colNome]:cels.find(c=>/\p{L}/u.test(c));
    const bruto=colTel>=0?cels[colTel]:cels.find(c=>!/\p{L}/u.test(c)&&c.replace(/\D/g,'').length>=8);
    if(!nome||!/\p{L}/u.test(nome)||!bruto||!/\d/.test(bruto)){ignoradas++;return}  /* linha sem nome ou sem telefone */
    const k=nkey(nome);let c=porNome[k],aprox=false;
    if(!c){const cand=(lista||[]).filter(x=>{const n=nkey(x.motorista);return n.startsWith(k+' ')||k.startsWith(n+' ')});if(cand.length===1){c=cand[0];aprox=true}}
    const tel=telBR(bruto);
    const st=!tel?'invalido':!c?'nao':telBR(c.telefone)===tel?'igual':c.telefone?'troca':'novo';
    rows.push({nome,bruto,tel,c,aprox,st,chave:c?nkey(c.motorista):k});
  });
  /* mesmo número em dois motoristas: o servidor recusa (um receberia a análise do outro) */
  const usos={};rows.forEach(r=>{if(r.tel)(usos[r.tel]=usos[r.tel]||new Set()).add(r.chave)});
  rows.forEach(r=>{if(r.tel&&r.st!=='igual'&&(usos[r.tel].size>1||(donoTel[r.tel]&&donoTel[r.tel]!==r.chave)))r.st='repetido'});
  /* o mesmo condutor duas vezes na planilha: vale a última linha */
  const ult={};rows.forEach((r,i)=>{if(r.c)ult[r.chave]=i});rows.forEach((r,i)=>{if(r.c&&ult[r.chave]!==i&&r.st!=='invalido')r.st='duplicado'});
  return{rows,ignoradas};
}
const TEL_IMP={};
const TEL_ST={novo:['ok','Novo'],troca:['warn','Troca o atual'],igual:['n','Já cadastrado'],nao:['bad','Não encontrado'],invalido:['bad','Telefone inválido'],repetido:['bad','Número de outro condutor'],duplicado:['n','Repetido na planilha']};
function telImpHtml(){
  const I=TEL_IMP;
  if(!I.lido)return`<h3 style="margin:0 0 6px">Importar telefones</h3>
    <div class="xs muted" style="margin-bottom:12px">No Excel, selecione as colunas <b>Nome</b> e <b>Telefone</b> (com ou sem cabeçalho), copie e cole aqui. Também serve um arquivo .csv. Cada nome é conferido com os condutores deste cliente antes de salvar.</div>
    <textarea class="inp" id="tel-imp-txt" rows="9" placeholder="NOME DO CONDUTOR&#9;(11) 90000-0000" style="width:100%;font-family:var(--num);font-size:12px">${esc(I.texto||'')}</textarea>
    <div class="row" style="justify-content:space-between;margin-top:12px;gap:8px"><label class="btn sm ghost" style="cursor:pointer">Escolher .csv<input type="file" id="tel-imp-arq" accept=".csv,.txt,text/csv,text/plain" hidden></label>
    <div class="row" style="gap:8px"><button class="btn sm ghost" data-act="ov-close">Cancelar</button><button class="btn sm primary" data-act="tel-imp-ler">Conferir</button></div></div>`;
  const {rows,ignoradas}=I.lido;const salvar=rows.filter(r=>r.st==='novo'||r.st==='troca'||(I.forcar&&r.st==='nao'));
  const cont={};rows.forEach(r=>cont[r.st]=(cont[r.st]||0)+1);
  const resumo=Object.keys(TEL_ST).filter(k=>cont[k]).map(k=>`<span class="badge ${TEL_ST[k][0]}">${cont[k]} ${TEL_ST[k][1].toLowerCase()}</span>`).join(' ');
  const linha=r=>`<tr><td>${esc(r.nome)}${r.c&&nkey(r.c.motorista)!==nkey(r.nome)?`<div class="xs muted">${r.aprox?'parecido com ':''}${esc(r.c.motorista)}</div>`:''}</td><td class="num">${esc(r.tel||r.bruto)}${r.st==='troca'?`<div class="xs muted">hoje: ${esc(r.c.telefone)}</div>`:''}</td><td><span class="badge ${TEL_ST[r.st][0]}">${TEL_ST[r.st][1]}</span></td></tr>`;
  const res=I.res?`<div class="card" style="padding:12px;margin:10px 0;background:var(--soft)"><b>${I.res.ok} telefone${I.res.ok===1?'':'s'} salvo${I.res.ok===1?'':'s'}.</b>${I.res.erros.length?`<div class="xs" style="margin-top:6px">Não salvos:<br>${I.res.erros.map(e=>esc(e)).join('<br>')}</div>`:''}</div>`:'';
  return`<h3 style="margin:0 0 6px">Conferir antes de salvar</h3>
    <div class="row" style="gap:6px;margin-bottom:8px;flex-wrap:wrap">${resumo}</div>
    ${ignoradas?`<div class="xs muted" style="margin-bottom:8px">${ignoradas} linha${ignoradas===1?'':'s'} sem nome ou sem telefone ficaram de fora (ex.: cabeçalho).</div>`:''}
    ${res}
    <div class="scroll-x" style="max-height:320px;overflow-y:auto"><table class="tbl"><thead><tr><th>Planilha</th><th>Telefone</th><th></th></tr></thead><tbody>${rows.map(linha).join('')}</tbody></table></div>
    ${cont.nao&&!I.res?`<label class="xs" style="display:flex;gap:6px;align-items:flex-start;margin-top:10px"><input type="checkbox" id="tel-imp-forcar" ${I.forcar?'checked':''}> Salvar também os não encontrados, com o nome da planilha. Eles não rodaram nos últimos 90 dias; só recebem a mensagem se o nome for igual ao da Gobrax.</label>`:''}
    <div class="row" style="justify-content:flex-end;margin-top:12px;gap:8px">${I.res?`<button class="btn sm primary" data-act="tel-imp-fechar">Fechar</button>`:`<button class="btn sm ghost" data-act="tel-imp-voltar">Voltar</button><button class="btn sm primary" data-act="tel-imp-salvar" ${salvar.length&&!I.busy?'':'disabled'}>${I.busy?'Salvando… '+I.busy:'Salvar '+salvar.length+' telefone'+(salvar.length===1?'':'s')}</button>`}</div>`;
}
const telImpRedraw=()=>{const m=$('.modal');if(m)m.innerHTML=telImpHtml()};
async function telImpSalvar(cid){
  const I=TEL_IMP;const def=CLIENT_DEFS.find(c=>c.id===cid);
  const fila=I.lido.rows.filter(r=>r.st==='novo'||r.st==='troca'||(I.forcar&&r.st==='nao'));
  const res={ok:0,erros:[]};
  for(let i=0;i<fila.length;i++){const r=fila[i];I.busy=(i+1)+'/'+fila.length;telImpRedraw();
    const motorista=r.c?r.c.motorista:r.nome;
    try{const x=await srv('/api/v1/clientes/'+def.srvId+'/mensagens/telefone','PUT',{motorista,telefone:r.tel});aplicaTelefone(cid,motorista,(x&&x.telefone)||r.tel);res.ok++}
    catch(e){res.erros.push(motorista+': '+e.message)}}
  I.busy=null;I.res=res;telImpRedraw();
  try{CONDS[cid]={lista:await buscaCondutores(cid)}}catch(e){delete CONDS[cid]}
  toast(res.ok+' telefone'+(res.ok===1?'':'s')+' salvo'+(res.ok===1?'':'s')+(res.erros.length?' · '+res.erros.length+' com erro':''));
}
function drvPrize(C){
  const u=S.u;const R=ST.rules;const months=premMonths(C.cid,ST);if(!u.premMonth||!months.includes(u.premMonth))u.premMonth=months.includes(TODAY.slice(0,7))?TODAY.slice(0,7):months[months.length-1]||TODAY.slice(0,7);
  const rows=premiacao(C.cid,ST,u.premMonth);const tot=rows.reduce((a,r)=>a+r.bonus,0);const elig=rows.filter(r=>r.bonus>0).length;const official=rows.some(r=>r.official);
  const dist={g:0,y:0,r:0};rows.forEach(r=>{const k=scoreBand(r.score).k;if(k in dist)dist[k]++});
  return`<div class="grid g-main sec"><div class="card rise">${cardH('Nota e premiação',`Mês de ${MESES[+u.premMonth.slice(5)-1]} de ${u.premMonth.slice(0,4)}${official?' · resultado oficial da premiação Gobrax':''}`,segHtml(months.slice(-8).map(m=>[m,MESES[+m.slice(5)-1]+'/'+m.slice(2,4)]),u.premMonth,'prem-month'))}${rows.length?`<div class="scroll-x"><table class="tbl"><thead><tr><th>#</th><th>Condutor</th><th class="r">Nota</th><th>Faixa</th><th class="r">Mês anterior</th><th class="r">Km</th><th class="r">Bônus</th></tr></thead><tbody>${rows.map((r,i)=>{const b=scoreBand(r.score);return`<tr class="click" data-act="drv-open" data-id="${esc(r.id)}"><td class="muted">${i+1}</td><td><b>${esc(r.name)}</b> <span class="xs muted">${r.id!==r.name?esc(r.id):''}</span></td><td class="r num b">${r.score}</td><td><span class="badge ${b.cls}">${b.label}</span></td><td class="r">${r.prev!=null?dl(r.score-r.prev,true,0,' pts'):'<span class="xs muted">sem nota</span>'}</td><td class="r num">${fmt.n(r.km,0)}</td><td class="r num b" style="color:${r.bonus>0?'var(--ok-t)':'var(--muted)'}">${r.bonus>0?fmt.brl(r.bonus,2):'<span class="xs" style="font-weight:500">sem bônus</span>'}</td></tr>`}).join('')}</tbody></table></div>`:'<div class="empty"><b>Sem nota neste mês</b>A API não trouxe nota para os motoristas deste cliente.</div>'}</div>
  <div class="stack"><div class="card brand rise"><div class="swoosh"></div>${cardH('Total de bônus',`${elig} condutores receberam`)}<div class="num" style="font-size:36px;font-weight:800">${count(tot,0,'R$ ')}</div><div class="row" style="margin-top:12px"><span class="badge ok">${dist.g} bom</span><span class="badge warn">${dist.y} atenção</span><span class="badge bad">${dist.r} crítico</span></div></div>
  <div class="card rise stack">${cardH('Regra de premiação',official?'Valores calculados pela Gobrax (v2/driversOverview)':'Estimativa: valores da política do cliente')}${official?'<div class="sm muted">Nota, km e prêmio de cada motorista vêm prontos da API Gobrax. A tela só organiza e compara com o mês anterior.</div>':`<div class="kv"><span>Nota mínima para receber</span><b class="num">${R.bonusMin}</b></div><div class="kv"><span>Bônus por km rodado</span><b class="num">${fmt.brl(R.bonusRate,2)}</b></div>`}</div></div></div>`;
}

/* pendências de implantação (item 4): mesmos critérios e contagens de todas as telas */
function pendBlock(C){
  const e=C.eq;const li=(id,motivo,desde)=>`<tr class="click" data-act="veh-open" data-id="${esc(id)}"><td><b>${esc(id)}</b></td><td>${motivo}</td><td class="r">${desde}</td></tr>`;
  const ultimo=id=>{const l=C.fleet.lastComm&&C.fleet.lastComm[id];return l!=null?fmt.dmy(dIso(l))+' ('+(T0-l)+' dias)':'sem dado'};
  const rows=[...e.semTransmitir.map(x=>li(x.id,'Sem transmitir: nenhum dado nos últimos 3 dias',x.days+' dias')),
    ...e.semMotorista.map(id=>li(id,'Sem motorista identificado: rodou sem vínculo de motorista na API',e.desde[id]!=null?'desde '+fmt.dmy(dIso(e.desde[id]))+' ('+(T0-e.desde[id])+' dias)':'sem dado')),
    ...e.semBase.map(id=>li(id,'Sem base de comparação: rodou no período, mas não no de comparação','último dado '+ultimo(id)))].join('');
  const cob=e.longos.length?`<div class="sm" style="margin-top:10px;background:var(--bad-s,#fde8e6);border:1px solid var(--bad);border-radius:10px;padding:10px 12px">⚠ <b>${e.longos.length} equipamento${e.longos.length>1?'s':''} sem transmitir há mais de ${ST.rules.diasCobranca} dias: risco de cobrança indevida.</b> ${e.longos.map(x=>esc(x.id)+' ('+x.days+' dias)').join(', ')} · ${e.cobrado!=null?'cobrado por mês: <b>'+fmt.brl(e.cobrado,2)+'</b> ('+fmt.brl(e.valorUnit,2)+' por unidade)':'valor cobrado: <b>sem dado</b> (contrato não cadastrado no Estudo)'}</div>`:'';
  return`<div class="card rise sec">${cardH('Pendências de implantação',`${e.semTransmitir.length} sem transmitir · ${e.semSinalAgora.length} sem sinal agora · ${e.semBase.length} sem base de comparação · ${e.semMotorista.length} sem motorista identificado`,eqInfo())}${rows?`<div class="scroll-x"><table class="tbl"><thead><tr><th>Veículo</th><th>Motivo</th><th class="r">Há quanto tempo</th></tr></thead><tbody>${rows}</tbody></table></div>`:'<div class="empty"><b>Nenhuma pendência</b></div>'}${cob}</div>`;
}
