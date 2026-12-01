/* =====================================================================
   DADOS · ADAPTADOR · AGREGAÇÕES
   Tudo que a tela mostra sai de UMA lista de registros diários por veículo.
   - No servidor (rota /painel, com login): os registros vêm de /api/v1/painel/dados,
     a mesma base que o servidor busca de hora em hora na API Gobrax
     (v1/vehicle-statistics + v1/vehicle-performance).
   - Fora do servidor (arquivo aberto direto): dados simulados.
   Formato do registro:
     { t:<dia em número>, date:'AAAA-MM-DD', veh:'PLACA',
       km  = totalMileage,  l  = totalConsumption (litros),
       br  = totalBreaking, brh = totalBreakingOnHighSpeed,
       sp  = averageSpeed,  gr = indicators.greenRange.percentage,
       id  = indicators.idle.percentage, sc = score (0–100) }
   Campos sem dado ficam null e saem das médias (não viram zero).
   ===================================================================== */
const DAY=864e5;
const TODAY=(()=>{try{return new Intl.DateTimeFormat('en-CA',{timeZone:'America/Sao_Paulo',year:'numeric',month:'2-digit',day:'2-digit'}).format(new Date())}catch(e){return new Date().toISOString().slice(0,10)}})();
const dIdx=iso=>{const [y,m,d]=iso.split('-').map(Number);return Math.round(Date.UTC(y,m-1,d)/DAY)};
const dIso=t=>new Date(t*DAY).toISOString().slice(0,10);
const wdOf=t=>new Date(t*DAY).getUTCDay();
const T0=dIdx(TODAY);
const clamp=(v,a,b)=>Math.max(a,Math.min(b,v));
const mulberry=a=>()=>{a|=0;a=a+0x6D2B79F5|0;let t=Math.imul(a^a>>>15,1|a);t=t+Math.imul(t^t>>>7,61|t)^t;return((t^t>>>14)>>>0)/4294967296};
const delay=ms=>new Promise(r=>setTimeout(r,ms));
const isoMinus=n=>dIso(T0-n);

/* Clientes simulados: as datas são relativas a hoje para o protótipo sempre ter histórico */
const CLIENT_DEFS=[
  {id:'via',name:'Via Group',vehicles:33,start:isoMinus(29),seed:11,mood:'dip',unit:159.9,units:33,prefixes:['SFI','TXM','TYI','SDY'],anom:14,silent:4},
  {id:'caju',name:'Caju Transportes',vehicles:42,start:isoMinus(62),seed:23,mood:'decline',unit:159.9,units:42,prefixes:['QAB','QBC','QCD','QDE'],anom:5,silent:3},
  {id:'xtsul',name:'Xtsul Transportes LTDA',vehicles:15,start:isoMinus(124),seed:37,mood:'improve',unit:159.9,units:15,prefixes:['RLM','RMN','RNP'],anom:2,silent:1}
];
const FIRST=['Adalberto','Benedito','Caio','Davi','Edgar','Fabrício','Geraldo','Heitor','Ismael','Jair','Kleber','Leandro','Matheus','Nilton','Osvaldo','Plínio','Quirino','Renan','Silvio','Tadeu','Valdir','Wagner','Yuri','Altair','Bruno','Cléber','Denis','Elton','Flávio','Gilson'];
const LAST=['Almeida','Barros','Cardoso','Duarte','Esteves','Furtado','Guedes','Holanda','Jardim','Klein','Lacerda','Medeiros','Nogueira','Ornelas','Pacheco','Queiroz','Rezende','Siqueira','Teles','Uchoa','Vasques','Xavier','Zanetti','Amaral','Bastos','Caldas','Dantas','Fontes','Godoy','Lima'];
const FILIAIS=['Matriz','Filial Sul','Filial Norte'];

const DEFAULT_RULES={minKmpl:1.0,maxKmpl:7.0,maxKmDay:1200,minKmEval:30,wUso:24,wEng:19,wNota:19,wCons:14,wCrit:9,wRoi:15,bandAlto:60,bandMedio:35,concPerda:50,idleLph:5,idleMeta:10,diasCobranca:30,difPequena:3,kmDiaMuda:15,mixMin:85,veicMuda:10,minCmpPct:50,bonusMin:70,bonusRate:0.02,diesel:7.26,defUnit:159.9};

function moodFn(mood,start){
  const peak=T0-9;
  if(mood==='dip')return t=>-0.12*Math.exp(-Math.pow((t-peak)/5.5,2));
  if(mood==='decline')return t=>-0.0016*(t-dIdx(start));
  return t=>0.0009*(t-dIdx(start));
}

function genClient(def){
  const rnd=mulberry(def.seed);const pick=a=>a[Math.floor(rnd()*a.length)];
  const letters='ABCDEFGHJKLMNPRSTUVXZ';const used=new Set();const vehicles=[];const recs=[];
  const mood=moodFn(def.mood,def.start);const tStart=dIdx(def.start);
  const lowN=Math.max(2,Math.round(def.vehicles*0.09));const lateN=2;
  for(let i=0;i<def.vehicles;i++){
    let p;do{p=pick(def.prefixes)+Math.floor(rnd()*10)+letters[Math.floor(rnd()*letters.length)]+(10+Math.floor(rnd()*90))}while(used.has(p));used.add(p);
    const skill=(rnd()-0.5)*2;
    const roll=rnd();
    const slope=roll<0.3?0.004+rnd()*0.014:roll<0.65?-(0.003+rnd()*0.01):(rnd()-0.5)*0.004;
    const v={id:p,driver:pick(FIRST)+' '+pick(LAST),filial:pick(FILIAIS),base:clamp(1.55+skill*0.14+(rnd()-0.5)*0.1,1.3,1.9),slope,kmDay:250+rnd()*210,
      gr:clamp(58+skill*12+(rnd()-0.5)*6,40,82),idl:clamp(9-skill*3+(rnd()-0.5)*3,3,16),br:clamp(19-skill*4+(rnd()-0.5)*4,9,30),sp:34+rnd()*10,
      from:tStart,to:T0,low:false,phone:''};
    if(i<lowN){v.low=true;v.to=tStart+Math.floor((T0-tStart)*0.4)}
    else if(i<lowN+lateN){v.from=T0-8-Math.floor(rnd()*3)}
    else if(i>=def.vehicles-def.silent){v.to=T0-(4+Math.floor(rnd()*4))}
    vehicles.push(v);
  }
  for(const v of vehicles){
    for(let t=v.from;t<=v.to;t++){
      const w=wdOf(t);const p=(w===0?0.18:w===6?0.42:0.95)*(v.low?0.35:1);
      if(rnd()>p)continue;
      const km=Math.round(v.kmDay*(0.55+rnd()*0.85)*(w===0||w===6?0.6:1));
      if(km<5)continue;
      const kmpl=clamp(v.base+v.slope*((t-tStart)/7)+mood(t)+(rnd()-0.5)*0.12,1.0,2.7);
      const br=v.br*(0.8+rnd()*0.4);const gr=clamp(v.gr*(0.92+rnd()*0.16)+mood(t)*40,20,92);const idl=clamp(v.idl*(0.8+rnd()*0.4)-mood(t)*20,1,25);
      const sc=clamp(Math.round(28+gr*0.55-idl*1.4-br*0.55+(kmpl-1.5)*30+(rnd()-0.5)*8),4,95);
      recs.push({t,date:dIso(t),veh:v.id,km,l:+(km/kmpl).toFixed(1),br:Math.round(km*br/100),brh:Math.round(km*(rnd()<0.3?rnd()*1.2:0)/100),sp:+(v.sp*(0.9+rnd()*0.2)).toFixed(1),gr:+gr.toFixed(1),id:+idl.toFixed(1),sc,emb:+clamp(22+gr/5+(rnd()-0.5)*8,5,60).toFixed(1),fm:+clamp(8+(rnd()-0.5)*6,1,30).toFixed(1),pa:+clamp(18+(rnd()-0.5)*14,0,60).toFixed(1),exv:+clamp(2+(rnd()-0.5)*3,0,12).toFixed(1),hm:+(km/48+1+rnd()).toFixed(1)});
    }
  }
  const recent=recs.filter(r=>r.t>T0-30&&r.km>120);
  for(let i=0;i<def.anom&&recent.length;i++){const r=recent.splice(Math.floor(rnd()*recent.length),1)[0];r.l=+(r.l*(1.7+rnd()*0.3)).toFixed(1)}
  recs.sort((a,b)=>a.t-b.t);
  return{vehicles,recs};
}

/* ---------- Servidor (plataforma com login) ---------- */
const REAL={on:false,eu:null,raw:null,live:{},liveAt:{},msgs:{},phones:{},busy:{},prem:[]};
async function srv(caminho,metodo='GET',corpo){
  const op={method:metodo,credentials:'same-origin',headers:{'X-Requisicao':'plataforma'}};
  if(corpo!==undefined){op.headers['Content-Type']='application/json';op.body=JSON.stringify(corpo)}
  const r=await fetch(caminho,op);
  if(r.status===401){location.replace('/');throw new Error('sessão encerrada')}
  let j=null;try{j=await r.json()}catch(e){}
  if(!r.ok||!j||!j.ok)throw new Error((j&&j.erro)||('O servidor respondeu '+r.status));
  return j.dados;
}
/* liga o modo servidor quando a página está atrás do login da plataforma */
async function detectServer(){
  if(!/^https?:$/.test(location.protocol))return false;
  try{REAL.eu=await srv('/api/v1/auth/eu');REAL.on=true;return true}catch(e){return false}
}
const nv=v=>v==null||v===''||!isFinite(+v)?null:+v;
const nkey=s=>String(s||'').normalize('NFD').replace(/[̀-ͯ]/g,'').toLowerCase().replace(/\s+/g,' ').trim();

/* um cliente de /api/v1/painel/dados → {vehicles, recs, ...} no formato das telas */
function fleetFromServer(c){
  const vmap=new Map(),drv={},recs=[],lastComm={};
  /* a performance diária da API não traz nota (o servidor grava nota vazia): a Nota Gobrax real é a do mês de cada
     motorista, na premiação (v2/driversOverview). Dia sem nota usa a nota do mês do motorista que dirigia o veículo. */
  const premNota={};for(const p of c.premiacoes||[]){const n=nv(p.nota);if(n!=null&&n>=0&&n<=100&&p.mes&&p.motorista)premNota[nkey(p.motorista)+'|'+p.mes]=n}
  const seen=(p,t)=>{if(lastComm[p]==null||t>lastComm[p])lastComm[p]=t};
  for(const r of c.registros||[]){
    const p=String(r.placa||'').trim();if(!p)continue;const dia=String(r.dia).slice(0,10);const t=dIdx(dia);
    if(!vmap.has(p))vmap.set(p,{id:p,driver:'',filial:'Frota',phone:''});
    if(r.motorista){(drv[p]=drv[p]||{})[r.motorista]=(drv[p][r.motorista]||0)+1}
    const km=nv(r.km)||0,l=nv(r.litros)||0;
    if(km>0)seen(p,t);
    if(!r.rodou||km<=0||l<=0)continue;
    let scd=nv(r.nota);if(scd!=null&&(scd<0||scd>100))scd=null;
    const nota=scd!=null?scd:r.motorista?premNota[nkey(r.motorista)+'|'+dia.slice(0,7)]??null:null;
    recs.push({t,date:dia,veh:p,km,l,br:nv(r.frenagens),brh:nv(r.frenagens_alta),sp:nv(r.velocidade_media),gr:nv(r.faixa_verde),ifv:nv(r.inicio_faixa_verde),id:nv(r.motor_ocioso),sc:nota,scd,emb:nv(r.embalo),fm:nv(r.freio_motor),pa:nv(r.piloto_automatico),exv:nv(r.tempo_excesso_velocidade),hm:nv(r.horas_motor),drv:r.motorista||''});
  }
  /* odômetro: a última comunicação da unidade eletrônica conta como sinal */
  for(const o of c.odometros||[]){const p=String(o.placa||'').trim();const d=String(o.coletado||'').slice(0,10);if(p&&/^\d{4}-\d\d-\d\d$/.test(d)){if(!vmap.has(p))vmap.set(p,{id:p,driver:'',filial:'Frota',phone:''});seen(p,dIdx(d))}}
  /* motorista de cada veículo: quem mais o dirigiu; e o veículo principal de cada motorista */
  const drvPlate={},cnt={};
  for(const r of c.motoristas||[]){if(!r.motorista||!r.placa)continue;const k=r.motorista;(cnt[k]=cnt[k]||{})[r.placa]=(cnt[k][r.placa]||0)+1}
  for(const k in cnt)drvPlate[nkey(k)]=Object.entries(cnt[k]).sort((a,b)=>b[1]-a[1])[0][0];
  /* sem motorista vinculado na API: a placa ocupa o lugar do nome (como no painel clássico) */
  vmap.forEach(v=>{const d=drv[v.id];v.drvCnt=d||null;v.driver=d?Object.entries(d).sort((a,b)=>b[1]-a[1])[0][0]:v.id;v.noDriver=!d;if(d)for(const n in d)if(!drvPlate[nkey(n)])drvPlate[nkey(n)]=v.id});
  recs.sort((a,b)=>a.t-b.t);
  const vehicles=[...vmap.values()].sort((a,b)=>a.id.localeCompare(b.id));
  deslInicial(c);
  return{vehicles,recs,lastComm,drvPlate,prem:c.premiacoes||[],srvId:c.id,drv:driversFromServer(c,premNota)};
}
/* Frota de motoristas (tela Motoristas): uma linha por pessoa, com o dado só do tempo do vínculo dela com cada veículo
   (registros_motoristas). Cada motorista ocupa o lugar de um "veículo" para as mesmas contas (metrics, dailySeries...). */
const DRV_SUF='~m';
const realCid=cid=>String(cid).endsWith(DRV_SUF)?String(cid).slice(0,-DRV_SUF.length):cid;
function driversFromServer(c,premNota){
  const nomes={},placas={},recs=[];
  for(const r of c.motoristas||[]){
    const nome=String(r.motorista||'').replace(/\s+/g,' ').trim();const k=nkey(nome);if(!k)continue;
    const p=String(r.placa||'').trim();const dia=String(r.dia).slice(0,10);const t=dIdx(dia);
    (nomes[k]=nomes[k]||{})[nome]=(nomes[k][nome]||0)+1;
    const km=nv(r.km)||0,l=nv(r.litros)||0;
    if(!r.rodou||km<=0||l<=0)continue;
    if(p)(placas[k]=placas[k]||{})[p]=(placas[k][p]||0)+1;
    let scd=nv(r.nota);if(scd!=null&&(scd<0||scd>100))scd=null;
    const nota=scd!=null?scd:premNota[k+'|'+dia.slice(0,7)]??null;
    recs.push({t,date:dia,veh:k,km,l,br:nv(r.frenagens),brh:nv(r.frenagens_alta),sp:nv(r.velocidade_media),gr:nv(r.faixa_verde),ifv:nv(r.inicio_faixa_verde),id:nv(r.motor_ocioso),sc:nota,scd,emb:nv(r.embalo),fm:nv(r.freio_motor),pa:nv(r.piloto_automatico),exv:nv(r.tempo_excesso_velocidade),hm:nv(r.horas_motor),drv:nome,pl:p});
  }
  /* id = o nome escrito do jeito mais frequente; as placas em ordem de quantos dias o motorista rodou em cada uma */
  const idDe={};const vehicles=Object.keys(nomes).map(k=>{const id=Object.entries(nomes[k]).sort((a,b)=>b[1]-a[1])[0][0];idDe[k]=id;
    const plates=Object.entries(placas[k]||{}).sort((a,b)=>b[1]-a[1]).map(x=>x[0]);return{id,driver:id,filial:'Frota',phone:'',plates,noDriver:false}}).sort((a,b)=>a.id.localeCompare(b.id,'pt-BR'));
  recs.forEach(r=>r.veh=idDe[r.veh]);recs.sort((a,b)=>a.t-b.t);
  const drvPlate={};for(const k in idDe)drvPlate[k]=idDe[k];
  return{vehicles,recs,lastComm:{},drvPlate,prem:c.premiacoes||[],srvId:c.id,isDrv:true};
}
function clientsFromServer(raw){
  return raw.map(c=>{const f=fleetFromServer(c);const first=f.recs.length?f.recs[0].date:null;
    return{id:String(c.id),srvId:c.id,name:c.nome,vehicles:f.vehicles.length,units:f.vehicles.length,unit:DEFAULT_RULES.defUnit,start:first,_fleet:f}}).filter(c=>c.start);
}

/* ---------- Motoristas desligados ----------
   Desligado sai das telas de motoristas (listas, rankings, premiação, mensagens, gráficos por motorista, busca);
   os totais da frota e de cada veículo continuam com o que ele rodou. O painel sabe quem é desligado por:
   - /painel/dados, se o servidor mandar (campo "desligados" do cliente ou "desligado" em cada motorista);
   - /clientes/:id/condutores/desligados (CS e administrador), lido ao abrir o cliente; servidor antigo: "desligado"
     em cada item de /clientes/:id/condutores.
   O servidor já tira os desligados de motoristas e premiações de /painel/dados (e deixa o motorista vazio nos registros
   do veículo, com km e litros); o filtro daqui cobre o servidor antigo e a hora entre desligar e recarregar os dados. */
const DESL={};
const deslDe=cid=>DESL[realCid(cid)]||(DESL[realCid(cid)]=new Set());
const isDesl=(cid,nome)=>!!nome&&deslDe(cid).has(nkey(nome));
function deslInicial(c){
  const set=deslDe(String(c.id));
  for(const d of c.desligados||[]){const n=typeof d==='string'?d:d&&d.motorista;if(n)set.add(nkey(n))}
  for(const r of (c.motoristas||[]).concat(c.condutores||[]))if(r&&r.desligado&&r.motorista)set.add(nkey(r.motorista));
}
/* marca ou desmarca e refaz a frota de motoristas (tela Desligar/Reativar) */
function setDesl(cid,nome,on){const s=deslDe(cid),k=nkey(nome);if(on)s.add(k);else s.delete(k);aplicaDesl(cid);DB.bump()}
/* condutores (ativos) + desligados numa lista só, para a tela Telefones; também marca os desligados no filtro */
async function buscaCondutores(cid){
  const def=CLIENT_DEFS.find(c=>c.id===cid);
  const [ativos,desl]=await Promise.all([Gobrax.api.getPhones(cid),srv('/api/v1/clientes/'+def.srvId+'/condutores/desligados').catch(()=>null)]);
  const lista=(ativos||[]).filter(c=>c&&c.motorista);const ja=new Set(lista.map(c=>nkey(c.motorista)));
  for(const d of desl||[]){if(!d||!d.motorista)continue;const k=nkey(d.motorista);
    if(ja.has(k)){const c=lista.find(x=>nkey(x.motorista)===k);c.desligado=true;c.desligado_em=d.desligado_em;continue}
    ja.add(k);lista.push({motorista:d.motorista,telefone:'',dias:0,desligado:true,desligado_em:d.desligado_em||null})}
  const s=deslDe(cid);if(desl)s.clear();lista.forEach(c=>{if(c.desligado)s.add(nkey(c.motorista))});
  return lista;
}
/* lê os desligados ao abrir o cliente (só CS e administrador; o leitor depende do filtro do servidor) */
async function carregaDesligados(cid){
  if(!REAL.on||!(REAL.eu&&REAL.eu.papel!=='leitor')||typeof CONDS==='undefined'||CONDS[cid]&&CONDS[cid].lista)return;
  try{CONDS[cid]={lista:await buscaCondutores(cid)}}catch(e){}
}
/* depois de desligar ou reativar: busca /painel/dados de novo (o servidor tira ou devolve o motorista) e refaz o cliente */
async function recarregaDados(cid){
  if(!REAL.on)return;const novos=await Gobrax.api.getClients();const n=novos.find(c=>c.id===cid),def=CLIENT_DEFS.find(c=>c.id===cid);
  if(!n||!def)return;def._fleet=n._fleet;delete DB.fleets[cid];delete DB.fleets[cid+DRV_SUF];DB.bump();await DB.load(cid);
}
/* frota de motoristas sem os desligados; veículo cujo motorista principal foi desligado mostra o próximo que mais dirigiu */
function aplicaDesl(cid){
  const f=DB.fleets[cid];if(!f)return;const s=deslDe(cid),fora=n=>s.has(nkey(n));
  f.vehicles.forEach(v=>{if(!v.drvCnt)return;const e=Object.entries(v.drvCnt).filter(x=>!fora(x[0])).sort((a,b)=>b[1]-a[1]);v.driver=e.length?e[0][0]:v.id;v.drvDesl=!e.length});
  const all=f.drvAll||(f.drvAll=f.drv);if(!all){delete DB.fleets[cid+DRV_SUF];return}
  const vehicles=all.vehicles.filter(v=>!fora(v.id));
  if(!vehicles.length){delete DB.fleets[cid+DRV_SUF];f.drv=null;return}
  const drvPlate={};for(const k in all.drvPlate)if(!s.has(k))drvPlate[k]=all.drvPlate[k];
  const d={...all,vehicles,recs:s.size?all.recs.filter(r=>!fora(r.veh)):all.recs,drvPlate,prem:(all.prem||[]).filter(p=>!fora(p.motorista))};
  d.byId=Object.fromEntries(vehicles.map(v=>[v.id,v]));f.drv=d;DB.fleets[cid+DRV_SUF]=d;
}

/* ---------- Adaptador ---------- */
const Gobrax={api:{
  async getClients(){
    if(REAL.on){REAL.raw=await srv('/api/v1/painel/dados');return clientsFromServer(REAL.raw)}
    await delay(60);return CLIENT_DEFS.map(c=>({id:c.id,name:c.name,units:c.units,unit:c.unit,start:c.start}));
  },
  async getFleet(clientId){
    const def=CLIENT_DEFS.find(c=>c.id===clientId);
    if(REAL.on)return def._fleet||{vehicles:[],recs:[],lastComm:{},drvPlate:{},prem:[]};
    await delay(280);return genClient(def);
  },
  /* posição agora e rastro de hoje (servidor) */
  async getLive(clientId){
    const def=CLIENT_DEFS.find(c=>c.id===clientId);if(!REAL.on||!def)return null;
    const placas=DB.fleets[clientId].vehicles.map(v=>v.id);const out={veiculos:{},rastro:{}};
    for(let i=0;i<placas.length;i+=150){
      const d=await srv('/api/v1/clientes/'+def.srvId+'/ao-vivo?placas='+encodeURIComponent(placas.slice(i,i+150).join(',')));
      (d.veiculos||[]).forEach(v=>out.veiculos[v.placa]=v);Object.assign(out.rastro,d.rastro||{});
    }
    return out;
  },
  /* mensagens enviadas a cada motorista e a nota em cada envio (servidor) */
  async getSent(clientId){const def=CLIENT_DEFS.find(c=>c.id===clientId);if(!REAL.on||!def)return null;return srv('/api/v1/clientes/'+def.srvId+'/mensagens/enviadas')},
  /* telefones dos condutores (servidor; só CS e administrador) */
  async getPhones(clientId){const def=CLIENT_DEFS.find(c=>c.id===clientId);if(!REAL.on||!def)return null;return srv('/api/v1/clientes/'+def.srvId+'/condutores')},
  /* premissas de cada cliente (valor por unidade, unidades, diesel): a mesma coleção do painel clássico */
  async getPremissas(){if(!REAL.on)return[];const l=await srv('/api/v1/base/premissas');return(l||[]).map(d=>({id:d.id,...(d.dados||{})}))},
  async savePremissas(id,dados){return srv('/api/v1/base/premissas/'+encodeURIComponent(id),'PUT',dados)}
}};

/* ---------- Premissas do cliente (contrato e diesel) ---------- */
/* mesmas regras do painel clássico: documento "pr-<nome>" na coleção premissas; nome comparado sem acento/pontuação/LTDA */
const ckeyCli=v=>nkey(v).replace(/[.,/\-]/g,' ').replace(/\b(ltda|eireli|epp|me|s a|sa)\b/g,' ').replace(/\s+/g,' ').trim();
const idDocCli=t=>String(t).toLowerCase().normalize('NFD').replace(/[̀-ͯ]/g,'').replace(/[^a-z0-9]+/g,'-').slice(0,140);
function premissasDe(def){
  if(!def)return{};
  if(!REAL.on){const c=ST.contracts[def.id]||{};return{valorEquip:c.unit,qtd:c.units,uf:c.uf}}
  return REAL.prem.find(d=>ckeyCli(d.cliente)===ckeyCli(def.name))||{};
}
/* contrato que vale nas contas: o digitado; sem ele, R$ 159,90 por veículo com dado */
function contratoDe(def){const pm=premissasDe(def);const unit=pm.valorEquip>0?+pm.valorEquip:DEFAULT_RULES.defUnit,units=pm.qtd>0?+pm.qtd:(def.vehicles||def.units||1);return{unit,units,unitAuto:!(pm.valorEquip>0),unitsAuto:!(pm.qtd>0)}}
/* Preço do diesel: Petrobras via combustivelapi.com.br (o mesmo do painel clássico), média Brasil ou o estado
   escolhido para o cliente (premissas.uf). Um preço digitado nas premissas do clássico tem prioridade. */
const UFS=[['ac','Acre'],['al','Alagoas'],['ap','Amapá'],['am','Amazonas'],['ba','Bahia'],['ce','Ceará'],['df','Distrito Federal'],['es','Espírito Santo'],['go','Goiás'],['ma','Maranhão'],['mt','Mato Grosso'],['ms','Mato Grosso do Sul'],['mg','Minas Gerais'],['pa','Pará'],['pb','Paraíba'],['pr','Paraná'],['pe','Pernambuco'],['pi','Piauí'],['rj','Rio de Janeiro'],['rn','Rio Grande do Norte'],['rs','Rio Grande do Sul'],['ro','Rondônia'],['rr','Roraima'],['sc','Santa Catarina'],['sp','São Paulo'],['se','Sergipe'],['to','Tocantins']];
const DIESEL={uf:null,coleta:'',fonte:''};
async function buscarDiesel(){
  try{const ac=new AbortController();const tm=setTimeout(()=>ac.abort(),8000);const r=await fetch('https://combustivelapi.com.br/api/precos/',{signal:ac.signal});clearTimeout(tm);if(!r.ok)return false;const j=await r.json();const d=j&&j.precos&&j.precos.diesel;if(!d)return false;
    const o={};Object.entries(d).forEach(([k,v])=>{const n=Number(String(v==null?'':v).replace(',','.'));if(isFinite(n)&&n>0)o[k.toLowerCase()]=n});
    if(!o.br)return false;DIESEL.uf=o;DIESEL.coleta=String(j.data_coleta||'');DIESEL.fonte=String(j.fonte||'Petrobras');return true}catch(e){return false}
}
const nomeUF=uf=>uf==='br'?'média Brasil':((UFS.find(x=>x[0]===uf)||[])[1]||String(uf).toUpperCase());
function dieselInfo(def){
  const pm=premissasDe(def);
  if(pm.preco>0)return{preco:+pm.preco,fonte:'digitado nas premissas do cliente',uf:pm.uf||'br',api:false};
  const uf=pm.uf||'br';
  if(DIESEL.uf){const v=DIESEL.uf[uf]||DIESEL.uf.br;const u=DIESEL.uf[uf]?uf:'br';return{preco:v,fonte:(DIESEL.fonte||'Petrobras')+' · '+nomeUF(u)+(DIESEL.coleta?' · coleta '+DIESEL.coleta:''),uf,api:true}}
  return{preco:ST.rules.diesel,fonte:'padrão da plataforma (API de preço indisponível agora)',uf,api:false};
}
const dieselDe=def=>dieselInfo(def).preco;
async function salvarUfDiesel(def,uf){
  if(!REAL.on){ST.contracts[def.id]={...(ST.contracts[def.id]||{}),uf};persist();return}
  const at=premissasDe(def);const nova={...at,cliente:at.cliente||def.name,uf};delete nova.id;
  nova.historico=[{em:new Date().toISOString(),por:(REAL.eu&&REAL.eu.nome)||'',mudou:'diesel '+nomeUF(at.uf||'br')+' → '+nomeUF(uf)+' (pelo painel novo)'}].concat(at.historico||[]).slice(0,100);
  const id=at.id||'pr-'+idDocCli(def.name);await Gobrax.api.savePremissas(id,nova);
  const i=REAL.prem.findIndex(d=>d.id===id);const doc={id,...nova};if(i>=0)REAL.prem[i]=doc;else REAL.prem.push(doc);
}
async function salvarContrato(def,unit,units){
  if(!REAL.on){ST.contracts[def.id]={...(ST.contracts[def.id]||{}),unit:unit||undefined,units:units||undefined};persist();return}
  const at=premissasDe(def);const mud=[];const R=v=>v?fmt.brl(v,2):'—';
  if((at.valorEquip||null)!==(unit||null))mud.push('valor por equipamento '+R(at.valorEquip)+' → '+R(unit));
  if((at.qtd||null)!==(units||null))mud.push('equipamentos '+(at.qtd||'—')+' → '+(units||'—'));
  if(!mud.length)return false;
  const nova={...at,cliente:at.cliente||def.name,valorEquip:unit||null,qtd:units||null};delete nova.id;
  nova.historico=[{em:new Date().toISOString(),por:(REAL.eu&&REAL.eu.nome)||'',mudou:mud.join('; ')+' (pelo painel novo)'}].concat(at.historico||[]).slice(0,100);
  const id=at.id||'pr-'+idDocCli(def.name);await Gobrax.api.savePremissas(id,nova);
  const i=REAL.prem.findIndex(d=>d.id===id);const doc={id,...nova};if(i>=0)REAL.prem[i]=doc;else REAL.prem.push(doc);return true;
}

/* ---------- Banco em memória ---------- */
const DB={fleets:{},cache:new Map(),ver:0,
  async load(id){if(!this.fleets[id]){const f=await Gobrax.api.getFleet(id);f.byId=Object.fromEntries(f.vehicles.map(v=>[v.id,v]));
    /* motoristas (só no servidor): registrados como um cliente à parte, id + DRV_SUF, já sem os desligados */
    await carregaDesligados(id);this.fleets[id]=f;
    if(f.drv&&f.drv.vehicles.length)aplicaDesl(id);else f.drv=null}return this.fleets[id]},
  bump(){this.ver++;this.cache.clear()}
};
const flagId=(cid,r)=>cid+':'+r.veh+':'+r.t;
function isSusp(r,rules){const k=r.km/r.l;return k<rules.minKmpl||k>rules.maxKmpl||r.km>rules.maxKmDay}
function validRecs(cid,store){
  const k='v'+cid;if(DB.cache.has(k))return DB.cache.get(k);
  const f=DB.fleets[cid];const out=[];
  for(const r of f.recs){const fl=store.flags[flagId(cid,r)];
    if(fl&&fl.l){const r2={...r,l:fl.l};if(!isSusp(r2,store.rules))out.push(r2);continue}
    if(!isSusp(r,store.rules)||fl==='confirmed')out.push(r)}
  DB.cache.set(k,out);return out;
}
function suspRecs(cid,store){return DB.fleets[cid].recs.filter(r=>{if(!isSusp(r,store.rules))return false;const fl=store.flags[flagId(cid,r)];if(fl==='confirmed'||fl==='ignored')return false;if(fl&&fl.l&&!isSusp({...r,l:fl.l},store.rules))return false;return true})}
/* médias ponderadas pelos km; campo sem dado (null) fica fora da média daquele indicador */
function aggregate(rs){
  /* n = dias trabalhados (veículo×dia ou motorista×dia distintos): o motorista que trocou de veículo no mesmo dia
     tem duas linhas em registros_motoristas, mas é um dia só (senão "dias trabalhados" dobra e "km por dia" cai pela metade) */
  const dd=new Set();for(const r of rs)dd.add(r.veh+'|'+r.t);
  const o={km:0,l:0,br:0,brh:0,n:dd.size};const w={sp:[0,0],gr:[0,0],ifv:[0,0],id:[0,0],sc:[0,0],scd:[0,0],br:[0,0],brh:[0,0],emb:[0,0],fm:[0,0],pa:[0,0],exv:[0,0]};o.hm=0;o.idleH=0;
  /* motor ligado parado em horas: horas de ignição (API) × % parado ligado (API); dia sem um dos dois fica fora */
  for(const r of rs){o.km+=r.km;o.l+=r.l;if(r.hm!=null&&r.id!=null&&r.hm>0){o.hm+=r.hm;o.idleH+=r.hm*r.id/100}
    for(const f in w){const v=r[f];if(v!=null&&isFinite(v)){w[f][0]+=(f==='br'||f==='brh')?v:v*r.km;w[f][1]+=r.km}}}
  const k=o.km;const wv=f=>w[f][1]?w[f][0]/w[f][1]:null;
  o.br=w.br[0];o.brh=w.brh[0];
  o.kmpl=o.l?o.km/o.l:null;o.kmDay=o.n?o.km/o.n:null;o.br100=w.br[1]?w.br[0]/w.br[1]*100:null;o.brh100=w.brh[1]?w.brh[0]/w.brh[1]*100:null;
  o.speed=wv('sp');o.green=wv('gr');o.ifv=wv('ifv');o.idle=wv('id');o.emb=wv('emb');o.fm=wv('fm');o.pa=wv('pa');o.exv=wv('exv');o.idleHp=o.hm?o.idleH/o.hm*100:null;o.score=wv('sc');o.scd=wv('scd');
  o.lph100=k?o.l/k*100:null;
  return o;
}
function premFleet(prem,from,to){
  if(!REAL.on||!prem||!prem.length)return null;const ini=dIso(from).slice(0,7),fim=dIso(to).slice(0,7);
  /* média simples das notas dos motoristas, como a "Performance média" da tela de Premiação da plataforma Gobrax
     (cada motorista conta uma vez por mês, rodando muito ou pouco) */
  const calc=(a,b)=>{let s=0,n=0;const meses=new Set(),mots=new Set();
    for(const p of prem){if(!p.mes||p.mes<a||p.mes>b)continue;const nota=nv(p.nota);if(nota==null||nota<0||nota>100)continue;s+=nota;n++;meses.add(p.mes);mots.add(nkey(p.motorista))}
    return n?{nota:s/n,motoristas:mots.size,meses:[...meses].sort()}:null};
  const r=calc(ini,fim);if(r)return r;
  /* mês ainda sem premiação (o atual costuma sair depois): vale o último mês com premiação, até 2 meses antes */
  const ant=prem.map(p=>p.mes).filter(m=>m&&m<ini&&m>=prevMonth(prevMonth(ini))).sort().pop();
  const x=ant?calc(ant,ant):null;return x?{...x,stale:true}:null;
}
function metrics(cid,store,from,to,vehFilter){
  /* com filtro não guarda no cache: a chave seria o texto da função (x=>x===id é igual para todos os ids) */
  const key=vehFilter?null:['m',cid,from,to,DB.ver].join('|');if(key&&DB.cache.has(key))return DB.cache.get(key);
  let rs=validRecs(cid,store).filter(r=>r.t>=from&&r.t<=to);
  if(vehFilter)rs=rs.filter(r=>vehFilter(r.veh));
  const m=aggregate(rs);m.len=to-from+1;m.from=from;m.to=to;m.cid=cid;
  const by={};for(const r of rs)(by[r.veh]=by[r.veh]||[]).push(r);
  m.byVeh={};for(const id in by){const a=aggregate(by[id]);a.id=id;m.byVeh[id]=a}
  m.active=Object.keys(by).length;
  const days=new Set(rs.map(r=>r.t));m.dataDays=days.size;
  const f=DB.fleets[cid];m.total=f.vehicles.length;
  /* Nota Gobrax da frota = a mesma conta da tela Premiação ("Performance média"): média simples das notas dos motoristas
     no(s) mês(es) do período. Vale mesmo quando a API não diz quem dirigia cada veículo. Só para a frota inteira:
     com filtro de veículos, fica a nota dos próprios registros. */
  const pf=vehFilter?null:premFleet(f.prem,from,to);m.prem=pf;if(pf)m.score=pf.nota;
  let last=f.lastComm;if(!last){last={};for(const r of f.recs)last[r.veh]=r.t}
  m.noSignal=Object.keys(last).filter(v=>last[v]<T0-3).map(v=>({id:v,days:T0-last[v]})).sort((a,b)=>b.days-a.days);
  if(key)DB.cache.set(key,m);return m;
}
function dailySeries(cid,store,from,to,vehFilter){
  const rs=validRecs(cid,store).filter(r=>r.t>=from&&r.t<=to&&(!vehFilter||vehFilter(r.veh)));const by={};
  for(const r of rs)(by[r.t]=by[r.t]||[]).push(r);const out=[];
  for(let t=from;t<=to;t++){const a=by[t]?aggregate(by[t]):null;out.push({t,date:dIso(t),a})}
  return out;
}
function weeklySeries(cid,store,from,to){
  const out=[];let t=from;let n=1;
  while(t<=to){const dow=(wdOf(t)+6)%7;const end=Math.min(to,t+(6-dow));const a=metrics(cid,store,t,end);
    out.push({n,from:t,to:end,dias:end-t+1,partial:end-t<6,a});t=end+1;n++}
  return out;
}

/* ---------- Períodos ---------- */
function resolvePeriod(st,hoje){
  /* hoje: só para teste (dia em número); na tela é sempre T0 */
  const H=hoje==null?T0:hoje;const p=st.period;let from,to=H;
  if(p.preset==='7d')from=H-6;else if(p.preset==='30d')from=H-29;else if(p.preset==='90d')from=H-89;
  else if(p.preset==='custom'){
    /* datas vazias ou invertidas (digitação no meio): últimos 30 dias / ordem trocada, nunca período negativo */
    const ok=s=>/^\d{4}-\d\d-\d\d$/.test(String(s||''));from=ok(p.from)?dIdx(p.from):H-29;to=ok(p.to)?dIdx(p.to):H;
    if(from>to){const x=from;from=to;to=x}}
  else{const d=new Date(H*DAY);from=dIdx(d.toISOString().slice(0,8)+'01')}
  const len=to-from+1;let cf,ct,cl;
  if(st.compare==='mes'){
    /* mês anterior = os MESMOS DIAS um mês antes (dia limitado ao fim daquele mês), sem encostar no período atual.
       Mês atual de 01/12 a 05/12 compara com 01/11 a 05/11; de 01/03 a 31/03, com 01/02 a 28/02 (ou 29/02).
       Antes, "Mês atual" comparava com o mês anterior inteiro e "7 dias" com ~55 dias. */
    const back=t=>{const x=new Date(t*DAY),y=x.getUTCFullYear(),m=x.getUTCMonth(),fimAnt=new Date(Date.UTC(y,m,0)).getUTCDate();return Math.round(Date.UTC(y,m-1,Math.min(x.getUTCDate(),fimAnt))/DAY)};
    cf=back(from);ct=Math.min(back(to),from-1);
    cl='mesmos dias do mês anterior ('+fmt.dm(dIso(cf))+' a '+fmt.dm(dIso(ct))+')'}
  else{ct=from-1;cf=ct-len+1;cl='período anterior ('+fmt.dm(dIso(cf))+' a '+fmt.dm(dIso(ct))+')'}
  return{from,to,len,cf,ct,clen:ct-cf+1,label:fmt.dm(dIso(from))+' a '+fmt.dm(dIso(to)),cmpLabel:cl,cmpArt:(st.compare==='mes'?'os ':'o ')+cl};
}

/* ---------- Índice de risco (regras da plataforma) ---------- */
function health(cur,prev,rules,cov,dcur){
  const S=[];const pct=(c,p)=>p?(c-p)/p*100:null;
  const cd=cur.km/cur.len,pd=prev.km/prev.len;
  const short=prev.dataDays<prev.len*rules.minCmpPct/100;const shortTxt='Base de comparação curta ('+prev.dataDays+' de '+prev.len+' dias com dado). Sinal fora do índice';
  if(short){S.push({k:'uso',label:'Uso da frota',w:rules.wUso,risk:null,txt:shortTxt});S.push({k:'eng',label:'Engajamento dos motoristas',w:rules.wEng,risk:null,txt:shortTxt})}
  else{
  if(prev.km>0&&cur.km>=0){const ch=pct(cd,pd);S.push({k:'uso',label:'Uso da frota',w:rules.wUso,risk:ch>=0?0:clamp(-ch*3,0,100),txt:'Km por dia do calendário '+fmt.sp(ch)+' vs. período anterior'})}else S.push({k:'uso',label:'Uso da frota',w:rules.wUso,risk:null,txt:'Sem base de comparação'});
  /* veículos ativos (contagem distinta) só se comparam entre janelas de tamanho parecido: 1 dia do mês atual contra
     30 do mês anterior derrubava o "ativos" e subia o risco todo início de mês. Nesses casos vale só a taxa diária. */
  if(prev.n>0){const a=pct(cur.n/cur.len,prev.n/prev.len),cmpAt=cur.len>=prev.len*0.8&&cur.len<=prev.len*1.25,b=cmpAt?pct(cur.active,prev.active):null;const part=x=>x!=null&&x<0?clamp(-x*2.8,0,100):0;
    S.push({k:'eng',label:'Engajamento dos motoristas',w:rules.wEng,risk:clamp(cmpAt?(part(a)+part(b))/2:part(a),0,100),txt:cur.active+' veículos ativos (antes '+prev.active+(cmpAt?'':', em '+prev.len+' dias')+') · '+fmt.sp(a)+' em dias trabalhados por dia'})}else S.push({k:'eng',label:'Engajamento dos motoristas',w:rules.wEng,risk:null,txt:'Sem base de comparação'});
  }
  if(cur.score!=null){const lv=clamp((70-cur.score)*2.5,0,100);let r=lv,t='Nota '+fmt.n(cur.score,1);if(prev.score!=null){const dr=Math.max(0,prev.score-cur.score);r=0.6*lv+0.4*clamp(dr*8,0,100);t+=' (antes '+fmt.n(prev.score,1)+')'}S.push({k:'nota',label:'Nota Gobrax',w:rules.wNota,risk:r,txt:t})}else S.push({k:'nota',label:'Nota Gobrax',w:rules.wNota,risk:null,txt:'Sem nota no período'});
  if(prev.kmpl&&cur.kmpl){const worse=Math.max(0,(prev.kmpl-cur.kmpl)/prev.kmpl*100);S.push({k:'cons',label:'Resultado de consumo',w:rules.wCons,risk:clamp(worse*5,0,100),txt:'Média '+fmt.n(cur.kmpl,2)+' km/l ('+fmt.sp(pct(cur.kmpl,prev.kmpl))+')'})}else S.push({k:'cons',label:'Resultado de consumo',w:rules.wCons,risk:null,txt:'Sem base de comparação'});
  /* nota crítica: por motorista quando a API traz os vínculos; sem eles, por veículo */
  const vs=Object.values((dcur||cur).byVeh).filter(v=>v.score!=null);const qm=dcur?'dos motoristas':'dos veículos';
  if(vs.length){const sh=vs.filter(v=>v.score<40).length/vs.length*100;S.push({k:'crit',label:'Motoristas com nota crítica',w:rules.wCrit,risk:clamp(sh*2.5,0,100),txt:fmt.n(sh,0)+'% '+qm+' com nota abaixo de 40'})}else S.push({k:'crit',label:'Motoristas com nota crítica',w:rules.wCrit,risk:null,txt:'Sem dado'});
  /* cobertura do investimento: economia acumulada (vs. linha de base do projeto) ÷ investimento acumulado, desde o início */
  const cob=cov&&cov.inv>0&&cov.econ!=null?cov.econ/cov.inv:null;
  if(cob!=null){const r=cob>=1.2?0:cob>=1?(1.2-cob)/0.2*30:Math.min(100,50+150*(1-cob));
    S.push({k:'roi',label:'Cobertura do investimento',w:rules.wRoi,risk:clamp(r,0,100),txt:fmt.n(cob,2)+'× (economia '+fmt.brl(cov.econ)+' contra '+fmt.brl(cov.inv)+' investidos, vs. linha de base do projeto)'})}
  else S.push({k:'roi',label:'Cobertura do investimento',w:rules.wRoi,risk:null,txt:'sem dado (sem linha de base ou sem investimento)'});
  const av=S.filter(s=>s.risk!=null);const tw=av.reduce((a,s)=>a+s.w,0)||1;
  for(const s of S){s.share=s.risk!=null?s.w/tw*100:null;s.pts=s.risk!=null?s.risk*s.w/tw:null}
  const calc=av.reduce((a,s)=>a+s.pts,0);
  /* projeto que ainda não se paga fica no mínimo em risco médio */
  const piso=cob!=null&&cob<1&&calc<rules.bandMedio;const idx=piso?rules.bandMedio:calc;
  const band=idx>=rules.bandAlto?'ALTO':idx>=rules.bandMedio?'MÉDIO':'BAIXO';
  const top=[...av].sort((a,b)=>b.pts-a.pts)[0];
  return{idx:Math.round(idx),calc:Math.round(calc),piso,cob,band,signals:S,top};
}

/* ---------- Oportunidades / ganhos e perdas ---------- */
function quant(arr,q){const a=arr.filter(x=>x!=null&&isFinite(x)).sort((x,y)=>x-y);if(!a.length)return null;const p=(a.length-1)*q;const lo=Math.floor(p),hi=Math.ceil(p);return a[lo]+(a[hi]-a[lo])*(p-lo)}
function opportunities(cur,prev,price){
  const vs=Object.values(cur.byVeh).filter(v=>v.km>150&&v.kmpl);
  const ref=quant(vs.map(v=>v.kmpl),0.75);
  const worse=ref?vs.filter(v=>v.kmpl<ref).map(v=>({id:v.id,kmpl:v.kmpl,money:(v.l-v.km/ref)*price})).sort((a,b)=>b.money-a.money):[];
  const potential=worse.reduce((a,v)=>a+v.money,0);
  const fell=[];for(const v of vs){const p=prev.byVeh[v.id];if(p&&p.kmpl&&p.km>150){const ch=(v.kmpl-p.kmpl)/p.kmpl*100;if(ch<-2)fell.push({id:v.id,from:p.kmpl,to:v.kmpl,ch})}}
  fell.sort((a,b)=>a.ch-b.ch);
  const kdRef=quant(vs.map(v=>v.kmDay),0.75);const low=kdRef?vs.filter(v=>v.kmDay<kdRef*0.8).sort((a,b)=>a.kmDay-b.kmDay):[];
  const brRef=quant(vs.map(v=>v.br100),0.25);const brW=brRef!=null?vs.filter(v=>v.br100!=null&&v.br100>brRef).length:0;
  return{ref,worse,potential,fell,evaluated:vs.length,kdRef,low,brRef,brW};
}
/* ---------- Diesel economizado: a regra oficial (item 1) ----------
   litros que a frota gastaria no consumo da linha de base do projeto nos mesmos km − litros realmente gastos, × preço do diesel.
   A linha de base é a do Estudo: primeiras 4 semanas do acompanhamento (com menos de 8 semanas, a primeira metade). */
function baseOf(cid){
  cid=realCid(cid); /* motoristas usam a mesma linha de base da frota */
  const k='base|'+cid+'|'+DB.ver;if(DB.cache.has(k))return DB.cache.get(k);
  const def=CLIENT_DEFS.find(c=>c.id===cid);const ps=dIdx(def.start);const len=T0-ps+1;const half=ps+Math.floor(len/2)-1;
  /* "menos de 8 semanas": contar semanas do calendário (com as pontas parciais) chega a 8 com só 44 dias, e aí as
     primeiras e as últimas 4 semanas se sobrepunham (a base entrava no "agora"). Curto = menos de 56 dias. */
  const curto=len<56;
  const pIni=curto?[ps,half]:[ps,ps+27],pAgora=curto?[half+1,T0]:[T0-27,T0];
  const first=metrics(cid,ST,pIni[0],pIni[1]);
  const o={ps,len,half,curto,pIni,pAgora,rotIni:curto?'primeira metade do período':'primeiras 4 semanas',rotAgora:curto?'segunda metade':'últimas 4 semanas',first,base:first.kmpl||null};
  o.rotulo=o.base?`vs. linha de base do projeto (${fmt.dm(dIso(pIni[0]))} a ${fmt.dm(dIso(pIni[1]))}, ${fmt.n(o.base,2)} km/l)`:'sem linha de base';
  DB.cache.set(k,o);return o;
}
/* economia de um conjunto de registros (período, mês, veículo) contra a linha de base; sem base = sem dado */
function econOf(m,price){const b=baseOf(m.cid);if(!b.base||!m.km)return{base:b.base,lit:b.base?0:null,money:b.base?0:null,b};const lit=m.km/b.base-m.l;return{base:b.base,lit,money:lit*price,b}}
/* contribuição de cada veículo para o número oficial: a soma de todos é exatamente a economia da frota no período */
function gainsLosses(cur,prev,price){
  const b=baseOf(cur.cid);if(!b.base)return[];const out=[];
  for(const id in cur.byVeh){const v=cur.byVeh[id];if(!v.km)continue;const saved=v.km/b.base-v.l;out.push({id,money:saved*price,liters:saved,from:b.base,to:v.kmpl,km:v.km})}
  out.sort((a,b)=>b.money-a.money);return out;
}
/* a mesma conta contra o próprio veículo no período de comparação: sempre rotulada "vs. período anterior" */
function gainsVsPrev(cur,prev,price){
  const out=[];
  for(const id in cur.byVeh){const v=cur.byVeh[id],p=prev.byVeh[id];if(!p||!p.kmpl||!v.kmpl||v.km<100)continue;const saved=(v.km/p.kmpl-v.l);out.push({id,money:saved*price,liters:saved,from:p.kmpl,to:v.kmpl})}
  out.sort((a,b)=>b.money-a.money);return out;
}
/* concentração da perda: quanto da perda total vem do maior caso (item 3) */
function concOf(gl,rules){
  const perdas=gl.filter(g=>g.money<0);const tot=perdas.reduce((a,g)=>a+g.money,0);const saldo=gl.reduce((a,g)=>a+g.money,0);
  if(!perdas.length)return{top:null,share:0,saldo,semTop:saldo,perda:0,alerta:false};
  const top=perdas.reduce((a,g)=>g.money<a.money?g:a);const share=tot?top.money/tot*100:0;
  return{top,share,saldo,semTop:saldo-top.money,perda:tot,alerta:share>=rules.concPerda&&perdas.length>0};
}
/* confiança da linha de base (item 6): só sinaliza, não ajusta o número */
function confOf(cid,cur,rules){
  const b=baseOf(cid);const f=b.first;if(!b.base)return{nivel:'sem dado',avisos:['Sem linha de base: o início do acompanhamento não tem consumo válido.'],b,f,cur};
  const avisos=[];const dk=cur.kmpl&&b.base?(cur.kmpl-b.base)/b.base*100:null;
  if(dk!=null&&Math.abs(dk)<rules.difPequena)avisos.push(`Diferença de consumo pequena (${fmt.sp(dk)}, abaixo de ${rules.difPequena}%): o resultado pode estar dentro da variação normal da operação.`);
  const kd=f.kmDay&&cur.kmDay?(cur.kmDay-f.kmDay)/f.kmDay*100:null;
  if(kd!=null&&Math.abs(kd)>rules.kmDiaMuda)avisos.push(`Km por dia por veículo mudou ${fmt.sp(kd)} entre a base e agora (limite: ${rules.kmDiaMuda}%): rota ou uso diferentes mexem no consumo.`);
  const vd=f.active?(cur.active-f.active)/f.active*100:null;
  if(vd!=null&&Math.abs(vd)>=rules.veicMuda)avisos.push(`Número de veículos com dado mudou: ${f.active} na base, ${cur.active} agora.`);
  let mix=null;if(cur.km){let k=0;for(const id in cur.byVeh)if(f.byVeh[id])k+=cur.byVeh[id].km;mix=k/cur.km*100}
  if(mix!=null&&mix<rules.mixMin)avisos.push(`Mix de veículos mudou: só ${fmt.n(mix,0)}% dos km de agora são de veículos que também rodaram na base (limite: ${rules.mixMin}%).`);
  const nivel=avisos.length===0?'alta':avisos.length<=2?'média':'baixa';
  return{nivel,avisos,b,f,cur,dk,kd,vd,mix};
}
function vehStatus(cur,prev,id){
  const v=cur.byVeh[id],p=prev.byVeh[id];if(!v||!p||!p.kmpl||!v.kmpl)return{k:'base',label:'SEM BASE',cls:'n',ch:null};
  const ch=(v.kmpl-p.kmpl)/p.kmpl*100;if(ch>2)return{k:'up',label:'EVOLUIU',cls:'ok',ch};if(ch<-2)return{k:'down',label:'REGREDIU',cls:'bad',ch};return{k:'flat',label:'ESTÁVEL',cls:'n',ch};
}

/* ---------- Estudo do projeto ---------- */
function study(cid,store,price){
  const def=CLIENT_DEFS.find(c=>c.id===cid);const ct=contratoDe(def);
  /* linha de base igual à do painel clássico (baseOf): com 8 semanas ou mais, início = primeiras 4 semanas e agora = últimas 4;
     com menos, a primeira e a segunda metade do período. Sem consumo válido na base, o estudo fica "sem dado". */
  const B=baseOf(cid);const {ps,len,half,pIni,pAgora,rotIni,rotAgora,first}=B;
  if(!B.base)return{noBase:true,ct,mens:ct.unit*ct.units,ps,len,pIni,rotIni,econ:null,inv:null,pays:null,months:[],weeks:[],days:[]};
  const base=B.base;
  const mens=ct.unit*ct.units;const months=[];
  let cum=0,cumI=0;const weeks=[];
  const recs=validRecs(cid,store).filter(r=>r.t>=ps);
  const monthsMap={};
  for(const r of recs){const ym=r.date.slice(0,7);const m=monthsMap[ym]=monthsMap[ym]||{ym,km:0,l:0,sc:0,sk:0,vd:0,days:new Set()};m.km+=r.km;m.l+=r.l;m.vd++;if(r.sc!=null){m.sc+=r.sc*r.km;m.sk+=r.km}m.days.add(r.t)}
  /* investimento por dia = mensalidade ÷ dias daquele mês (como no clássico): a soma dos dias dá o mês */
  const dim=t=>{const d=new Date(t*DAY);return new Date(Date.UTC(d.getUTCFullYear(),d.getUTCMonth()+1,0)).getUTCDate()};const invDia=t=>mens/dim(t);
  for(let t=ps;t<=T0;t++){const ym=dIso(t).slice(0,7);const m=monthsMap[ym]=monthsMap[ym]||{ym,km:0,l:0,sc:0,sk:0,days:new Set()};m.cal=(m.cal||0)+1;m.invc=(m.invc||0)+invDia(t)}
  for(const ym of Object.keys(monthsMap).sort()){const m=monthsMap[ym];const lit=m.km/base-m.l,econ=lit*price;const inv=m.invc||0;
    const [y,mo]=ym.split('-');const mi=dIdx(ym+'-01'),pfm=REAL.on?premFleet(DB.fleets[cid].prem,mi,mi):null;
    months.push({ym,label:MESES[+mo-1]+' '+y,from:fmt.dm(dIso(Math.max(ps,mi))),econ,lit,inv,l:m.l,kmpl:m.l?m.km/m.l:null,score:pfm&&!pfm.stale?pfm.nota:m.sk?m.sc/m.sk:null,km:m.km,kmDay:m.vd?m.km/m.vd:null,cal:m.cal})}
  const wk=weeklySeries(cid,store,ps,T0);
  for(const w of wk){const a=w.a;const li=a.km?a.km/base-a.l:0,e=li*price;let iv=0;for(let t=w.from;t<=w.to;t++)iv+=invDia(t);cum+=e;cumI+=iv;
    weeks.push({n:w.n,label:fmt.dm(dIso(w.to)),from:w.from,to:w.to,econ:e,lit:li,inv:iv,cum,cumI,km:a.km,l:a.l,kmDay:a.kmDay,kmpl:a.kmpl,score:a.score,cal:w.to-w.from+1})}
  /* dia a dia: economia do dia contra a mesma linha de base, e o investimento rateado do dia */
  const days=dailySeries(cid,store,ps,T0).map(d=>{const a=d.a;return{t:d.t,date:d.date,econ:a?(a.km/base-a.l)*price:0,lit:a?a.km/base-a.l:0,inv:invDia(d.t),km:a?a.km:0,l:a?a.l:0,kmDay:a?a.kmDay:null,kmpl:a?a.kmpl:null,score:a?a.score:null,n:a?a.n:0}});
  const econ=months.reduce((a,m)=>a+m.econ,0),inv=months.reduce((a,m)=>a+m.inv,0);
  const second=metrics(cid,store,pAgora[0],pAgora[1]);const pace=second.km?((second.km/base-second.l)*price)/(second.len)*30:0;
  const all=metrics(cid,store,ps,T0);
  /* evolução do cliente no projeto: a economia só é de fato economia se a frota continuou produzindo (km por veículo por dia)
     e a nota da premiação acompanhou. Produtividade: linha de base × agora. Nota: primeiro × último mês com nota da premiação. */
  const comNota=months.filter(m=>m.score!=null&&isFinite(m.score));
  const evo={kmDayIni:first.kmDay,kmDayAgora:second.kmDay,notaIni:comNota.length?comNota[0].score:null,notaAgora:comNota.length>1?comNota[comNota.length-1].score:null,
    mesNotaIni:comNota.length?comNota[0].label:'',mesNotaAgora:comNota.length>1?comNota[comNota.length-1].label:''};
  return{ct,mens,base,first,second,months,weeks,days,econ,inv,miss:Math.max(0,inv-econ),roi:inv?econ/inv:null,pays:econ>=inv,pace,ps,half,len,all,pIni,pAgora,rotIni,rotAgora,evolved:null,evo};
}
const MESES=['jan','fev','mar','abr','mai','jun','jul','ago','set','out','nov','dez'];

/* ---------- Premiação ---------- */
const prevMonth=ym=>{const [y,m]=ym.split('-').map(Number);const d=new Date(Date.UTC(y,m-2,1));return d.toISOString().slice(0,7)};
function premiacao(cid,store,ym){
  const f=DB.fleets[cid];const pym=prevMonth(ym);
  /* no servidor: o resultado oficial da premiação Gobrax (v2/driversOverview) quando existe para o mês */
  if(REAL.on&&f.prem&&f.prem.some(p=>p.mes===ym)){
    /* nota fora de 0 a 100 ou não numérica fica de fora (a mesma regra de premFleet e da nota diária) */
    const okN=p=>{const n=nv(p.nota);return n!=null&&n>=0&&n<=100};
    const prevBy={};f.prem.filter(p=>p.mes===pym&&okN(p)).forEach(p=>prevBy[nkey(p.motorista)]=Math.round(nv(p.nota)));
    return f.prem.filter(p=>p.mes===ym&&okN(p)&&!isDesl(cid,p.motorista)).map(p=>({id:f.drvPlate[nkey(p.motorista)]||p.motorista,name:p.motorista,score:Math.round(nv(p.nota)),prev:prevBy[nkey(p.motorista)]??null,km:nv(p.km)||0,bonus:nv(p.premio)||0,official:true})).sort((x,y)=>y.score-x.score);
  }
  const rs=validRecs(cid,store).filter(r=>r.date.slice(0,7)===ym);const by={};
  for(const r of rs)(by[r.veh]=by[r.veh]||[]).push(r);
  const prs=validRecs(cid,store).filter(r=>r.date.slice(0,7)===pym);const pb={};for(const r of prs)(pb[r.veh]=pb[r.veh]||[]).push(r);
  return Object.keys(by).map(id=>{const a=aggregate(by[id]);if(a.score==null)return null;const p=pb[id]?aggregate(pb[id]):null;const sc=Math.round(a.score);const bonus=sc>=store.rules.bonusMin?a.km*store.rules.bonusRate:0;
    return{id,name:f.byId[id].driver,score:sc,prev:p&&p.score!=null?Math.round(p.score):null,km:a.km,bonus}}).filter(Boolean).sort((x,y)=>y.score-x.score);
}
function premMonths(cid,store){const s=new Set(validRecs(cid,store).map(r=>r.date.slice(0,7)));const f=DB.fleets[cid];if(REAL.on&&f.prem)f.prem.forEach(p=>p.mes&&s.add(p.mes));return[...s].sort()}
function scoreBand(s){return s==null||!isFinite(s)?{k:'e',label:'SEM NOTA',cls:'n'}:s>=70?{k:'g',label:'BOM',cls:'ok'}:s>=40?{k:'y',label:'ATENÇÃO',cls:'warn'}:{k:'r',label:'CRÍTICO',cls:'bad'}}

/* ---------- Mensagem do dia ---------- */
function dayMessage(cid,store,veh,t){
  const f=DB.fleets[cid];const v=f.byId[veh];const recs=validRecs(cid,store).filter(r=>r.veh===veh&&r.t<=t);
  const cur=recs.find(r=>r.t===t);if(!cur)return null;
  const prevR=[...recs].reverse().find(r=>r.t<t);const m=dIso(t).slice(0,7);const month=aggregate(recs.filter(r=>r.date.slice(0,7)===m));
  const kmpl=cur.km/cur.l;const pk=prevR?prevR.km/prevR.l:null;
  const pts=[];const ok=x=>x!=null&&isFinite(x);
  if(prevR){if(ok(cur.gr)&&ok(prevR.gr))pts.push({k:'Faixa verde',d:cur.gr-prevR.gr,txt:'aumente o tempo na faixa verde do conta-giros'});if(ok(cur.id)&&ok(prevR.id))pts.push({k:'Motor ocioso',d:-(cur.id-prevR.id),txt:'evite deixar o motor ligado parado nas esperas'});if(ok(cur.br)&&ok(prevR.br))pts.push({k:'Freadas',d:-(cur.br/cur.km*100-prevR.br/prevR.km*100),txt:'mantenha mais distância do veículo da frente para frear menos'})}
  const worst=pts.sort((a,b)=>a.d-b.d)[0];
  const first=v.noDriver?'':v.driver.split(' ')[0];const score=month.score!=null?Math.round(month.score):null;
  let txt='Olá'+(first?', '+first:'')+'! Aqui é a Gobrax. Seu dia '+fmt.dm(dIso(t))+': '+fmt.n(cur.km,0)+' km rodados e média de '+fmt.n(kmpl,2)+' km/l';
  if(pk)txt+=' ('+fmt.sp((kmpl-pk)/pk*100)+' contra o último dia em que você rodou)';
  txt+='.';if(score!=null)txt+=' Sua nota no mês é '+score+' ('+scoreBand(score).label.toLowerCase()+').';
  txt+=worst?' Para melhorar: '+worst.txt+'. Conta com a gente!':' Continue assim!';
  return{veh,pl:cur.pl||'',name:v.driver,first,km:cur.km,kmpl,pk,point:worst?worst.k:null,pointD:worst?worst.d:null,score,text:txt,phone:v.phone};
}
