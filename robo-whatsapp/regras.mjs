// Regras do robô sem WhatsApp nem rede (testadas em regras.test.mjs)

// Mensagens a enviar: não enviadas e com telefone cadastrado
export const pendentes = (lista) => (lista || []).filter((m) => !m.enviada && m.telefone);

// Telefones cadastrados em mais de um motorista: quem tem o número receberia a análise do outro, então nenhum vai
export function telefonesRepetidos(lista) {
  const por = new Map();
  (lista || []).forEach((m) => { if (m.telefone) por.set(m.telefone, (por.get(m.telefone) || 0) + 1); });
  return new Set([...por].filter(([, n]) => n > 1).map(([t]) => t));
}

// Os dados do dia já chegaram por completo? O servidor avança o "último dia completo" assim que ontem fica completo
// (estatísticas, performance e motoristas), sem esperar o resto da busca, que com o limite da API leva horas.
// Por isso a busca ainda rodando (ou esperando a API) não segura o envio.
export function dadosProntos(coleta, dia) {
  if (!coleta) return false;
  return !!coleta.ultimo_dia && coleta.ultimo_dia >= dia;
}

// Ontem no horário de Brasília (AAAA-MM-DD)
export function ontemBR(agora = new Date()) {
  const hoje = new Intl.DateTimeFormat('en-CA', { timeZone: 'America/Sao_Paulo' }).format(agora);   // AAAA-MM-DD
  const d = new Date(hoje + 'T12:00:00Z');
  d.setUTCDate(d.getUTCDate() - 1);
  return d.toISOString().slice(0, 10);
}

// Telefone no log: só os 4 últimos dígitos
export const mascarar = (t) => (t ? '••••' + String(t).slice(-4) : 'sem telefone');

// Pausa entre mensagens, em ms, sorteada entre min e max segundos
export const pausaAleatoria = (min, max, sorteio = Math.random) => Math.round((min + sorteio() * Math.max(0, max - min)) * 1000);

// Compilado do gestor (resumo da frota): a quais gestores mandar. Só se a frota rodou no dia, só gestor com telefone
// e ainda não marcado; o mesmo número cadastrado duas vezes vai uma vez só.
export function gestoresPendentes(compilado) {
  if (!compilado || !(compilado.veiculos > 0)) return [];
  const vistos = new Set();
  return (compilado.gestores || []).filter((g) => {
    if (!g.telefone || g.enviada || vistos.has(g.telefone)) return false;
    vistos.add(g.telefone);
    return true;
  });
}

// Frequências do resumo que algum gestor do cliente recebe, na ordem diario, semanal, mensal (sem gestor: nenhuma;
// gestor sem o campo, de servidor antigo: diário)
export function frequenciasDosGestores(gestores) {
  const tem = new Set();
  (gestores || []).forEach((g) => (g.frequencias && g.frequencias.length ? g.frequencias : ['diario']).forEach((f) => tem.add(f)));
  return ['diario', 'semanal', 'mensal'].filter((f) => tem.has(f));
}

// Comunicado (imagem para todos os condutores de um cliente): quem recebe. Só quem tem telefone, não foi desligado
// e ainda não recebeu este comunicado (ja = nomes já enviados); o mesmo número em dois condutores vai uma vez só.
export function destinatariosComunicado(condutores, ja = new Set()) {
  const vistos = new Set(), out = [];
  for (const c of condutores || []) {
    if (!c.telefone || c.desligado || ja.has(c.motorista) || vistos.has(c.telefone)) continue;
    vistos.add(c.telefone);
    out.push(c);
  }
  return out;
}
