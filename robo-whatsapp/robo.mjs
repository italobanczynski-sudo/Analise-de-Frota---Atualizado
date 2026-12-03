// Robô do WhatsApp: todo dia de manhã manda as Mensagens do dia (análise de ontem) a cada motorista com telefone
// cadastrado e marca como enviada na plataforma; depois, o compilado da frota a cada gestor cadastrado. Roda NESTE computador, com o WhatsApp Web aberto por baixo.
//
//   node robo.mjs parear      → mostra o QR Code: no celular, WhatsApp › Dispositivos conectados › Conectar
//   node robo.mjs teste       → mostra o que seria enviado hoje, sem enviar nem marcar nada
//   node robo.mjs             → envia (é o que o agendador do Windows roda às 08:00)
//   node robo.mjs teste-comunicado "Cliente" imagem.png ["legenda"] → mostra quem receberia o comunicado, sem enviar
//   node robo.mjs comunicado       "Cliente" imagem.png ["legenda"] → manda a imagem a todos os condutores do cliente
//
// ATENÇÃO: automatizar o WhatsApp Web é contra os Termos do WhatsApp e o número pode ser bloqueado.
// Use um número só para isso. As pausas aleatórias entre mensagens diminuem o risco, não o eliminam.
import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';
import { pendentes, telefonesRepetidos, dadosProntos, ontemBR, mascarar, pausaAleatoria, destinatariosComunicado, gestoresPendentes, frequenciasDosGestores } from './regras.mjs';

const AQUI = path.dirname(fileURLToPath(import.meta.url));
const MODO = process.argv[2] || 'enviar';

// ---------- configuração (.env desta pasta; nunca vai para o Git) ----------
function lerEnv() {
  const arq = path.join(AQUI, '.env');
  if (!fs.existsSync(arq)) throw new Error('Falta o arquivo robo-whatsapp/.env (copie o .env.example e preencha).');
  const env = {};
  for (const linha of fs.readFileSync(arq, 'utf8').split(/\r?\n/)) {
    const m = linha.match(/^\s*([A-Z_]+)\s*=\s*(.*)\s*$/);
    if (m) env[m[1]] = m[2].replace(/^["']|["']$/g, '');
  }
  return env;
}
const ENV = lerEnv();
const CFG = {
  servidor: (ENV.SERVIDOR_URL || 'https://analise-de-frota.onrender.com').replace(/\/$/, ''),
  email: ENV.ROBO_EMAIL || '',
  senha: ENV.ROBO_SENHA || '',
  chrome: ENV.CHROME || 'C:/Program Files/Google/Chrome/Application/chrome.exe',
  pausaMin: Number(ENV.PAUSA_MIN_SEG || 25),
  pausaMax: Number(ENV.PAUSA_MAX_SEG || 60),
  limiteHora: Number(ENV.LIMITE_HORA || 12),       // até que hora espera os dados de ontem chegarem
  esperaMin: Number(ENV.ESPERA_DADOS_MIN || 20),   // de quanto em quanto tempo confere de novo
  maxPorDia: Number(ENV.MAX_POR_DIA || 200),
  clientes: (ENV.CLIENTES || '').split(',').map((s) => s.trim().toUpperCase()).filter(Boolean)  // vazio = todos
};

// ---------- log (um arquivo por dia em robo-whatsapp/logs; telefones mascarados) ----------
const pastaLog = path.join(AQUI, 'logs');
fs.mkdirSync(pastaLog, { recursive: true });
const arqLog = path.join(pastaLog, new Date().toISOString().slice(0, 10) + '.log');
function log(...partes) {
  const l = `[${new Date().toLocaleTimeString('pt-BR')}] ${partes.join(' ')}`;
  console.log(l);
  fs.appendFileSync(arqLog, l + '\n');
}
const dormir = (ms) => new Promise((r) => setTimeout(r, ms));

// ---------- plataforma ----------
let cookie = '';
async function chamar(metodo, caminho, corpo) {
  for (let tentativa = 1; ; tentativa++) {
    try {
      const r = await fetch(CFG.servidor + caminho, {
        method: metodo,
        headers: { 'X-Requisicao': 'plataforma', 'Content-Type': 'application/json', ...(cookie ? { Cookie: cookie } : {}) },
        body: corpo ? JSON.stringify(corpo) : undefined,
        signal: AbortSignal.timeout(90000)   // o servidor pode estar acordando
      });
      const sc = r.headers.get('set-cookie');
      if (sc) cookie = sc.split(';')[0];
      const j = await r.json().catch(() => ({}));
      if (!r.ok || j.ok === false) throw Object.assign(new Error(j.erro || 'HTTP ' + r.status), { status: r.status });
      return j.dados;
    } catch (e) {
      if (e.status && e.status < 500) throw e;   // erro de entrada ou login: tentar de novo não resolve
      if (tentativa >= 4) throw e;
      log(`servidor não respondeu (${e.message}); nova tentativa em 30 s`);
      await dormir(30000);
    }
  }
}
async function entrar() {
  if (!CFG.email || !CFG.senha) throw new Error('Preencha ROBO_EMAIL e ROBO_SENHA no .env.');
  await chamar('POST', '/api/v1/auth/entrar', { email: CFG.email, senha: CFG.senha });
  const eu = await chamar('GET', '/api/v1/auth/eu');
  if (eu && eu.papel === 'leitor') throw new Error('O usuário do robô é leitor: ele precisa ser colaborador para ver os telefones e marcar as mensagens.');
}

// ---------- WhatsApp Web ----------
// O Chrome é aberto por aqui (e não pelo whatsapp-web.js) para liberar o armazenamento persistente: sem ele o
// WhatsApp Web nega o "storage bucket", desconecta (post_logout) e recarrega sem parar. A sessão fica no perfil
// do Chrome numa pasta SEM espaços no caminho (com espaços, como a do projeto, o WhatsApp Web também falha).
// QR_ARQUIVO (pareamento numa máquina sem tela, como a da AWS): o Chrome abre sem janela e o código do QR vai para este arquivo
const QR_ARQUIVO = process.env.QR_ARQUIVO || '';
const PERFIL = ENV.PERFIL_CHROME || path.join(process.env.LOCALAPPDATA || AQUI, 'robo-whatsapp-gobrax', 'perfil');
async function abrirWhatsApp() {
  const { default: puppeteer } = await import('puppeteer');
  const { default: wweb } = await import('whatsapp-web.js');
  if (/\s/.test(PERFIL)) throw new Error('O caminho do perfil do Chrome não pode ter espaços: ' + PERFIL + ' (ajuste PERFIL_CHROME no .env).');
  const navegador = await puppeteer.launch({ executablePath: CFG.chrome, headless: MODO !== 'parear' || !!QR_ARQUIVO, defaultViewport: null, userDataDir: PERFIL });
  await navegador.defaultBrowserContext().overridePermissions('https://web.whatsapp.com', ['persistent-storage', 'notifications']);
  const cliente = new wweb.Client({ puppeteer: { browserWSEndpoint: navegador.wsEndpoint() } });
  cliente.fechar = async () => { await cliente.destroy().catch(() => {}); await navegador.close().catch(() => {}); };
  const pronto = new Promise((ok, falha) => {
    cliente.on('qr', async (qr) => {
      if (MODO !== 'parear') { falha(new Error('O WhatsApp pediu o QR Code de novo: rode "node robo.mjs parear".')); return; }
      if (QR_ARQUIVO) { fs.writeFileSync(QR_ARQUIVO, qr); log('QR Code novo gravado em ' + QR_ARQUIVO); return; }
      const { default: qrcode } = await import('qrcode-terminal');
      console.log('\nNo celular do número do robô: WhatsApp › Dispositivos conectados › Conectar um dispositivo, e leia o código:\n');
      qrcode.generate(qr, { small: true });
    });
    cliente.on('ready', ok);
    cliente.on('auth_failure', (m) => falha(new Error('Falha no login do WhatsApp: ' + m)));
    const limite = MODO === 'parear' ? 6 : 3;   // no pareamento, tempo para pegar o celular e ler o código
    setTimeout(() => falha(new Error(`O WhatsApp Web não conectou em ${limite} minutos.`)), limite * 60000);
  });
  pronto.catch(() => {});   // a falha é tratada no await abaixo
  try {
    await cliente.initialize();
    await pronto;
  } catch (e) {
    await cliente.fechar();   // fecha o Chrome: senão a próxima tentativa acha o perfil em uso
    throw e;
  }
  return cliente;
}
// O WhatsApp Web às vezes recarrega a página enquanto abre ("Execution context was destroyed"): tenta de novo
async function abrirWhatsAppComRetentativa() {
  for (let tentativa = 1; ; tentativa++) {
    try {
      return await abrirWhatsApp();
    } catch (e) {
      const passageiro = /context was destroyed|Target closed|Navigation|detached/i.test(e.message);
      if (!passageiro || tentativa >= 4) throw e;
      log(`o WhatsApp Web recarregou ao abrir (${e.message}); tentativa ${tentativa + 1} de 4`);
      await dormir(5000);
    }
  }
}

// ---------- envio ----------
async function enviarDoCliente(wa, c, dia, conta) {
  const lista = await chamar('GET', `/api/v1/clientes/${encodeURIComponent(c.id)}/mensagens?dia=${dia}`);
  const repetidos = telefonesRepetidos(lista);
  const fila = pendentes(lista).filter((m) => {
    if (!repetidos.has(m.telefone)) return true;
    const outros = lista.filter((x) => x.telefone === m.telefone && x.motorista !== m.motorista).map((x) => x.motorista).join(', ');
    log(`  ${m.motorista} (${mascarar(m.telefone)}): mesmo telefone de ${outros}; não enviada, corrija o cadastro`);
    conta.erros.push({ cliente: c.nome, motorista: m.motorista, motivo: `mesmo telefone de ${outros}; corrija o cadastro em Mensagens do dia` });
    return false;
  });
  const semTel = lista.filter((m) => !m.enviada && !m.telefone).length;
  conta.semTelefone += semTel;
  log(`${c.nome}: ${lista.length} mensagens, ${fila.length} para enviar${semTel ? `, ${semTel} sem telefone (não vão)` : ''}`);
  for (const m of fila) {
    if (conta.n >= CFG.maxPorDia) {
      log(`limite de ${CFG.maxPorDia} mensagens no dia atingido`);
      fila.slice(fila.indexOf(m)).forEach((x) => conta.pendentes.push({ cliente: c.nome, motorista: x.motorista, motivo: 'limite de mensagens do dia' }));
      return;
    }
    if (MODO === 'teste') { log(`  [teste] mandaria para ${m.motorista} (${mascarar(m.telefone)})`); continue; }
    try {
      const id = await wa.getNumberId(m.telefone);
      if (!id) {
        log(`  ${m.motorista} (${mascarar(m.telefone)}): este número não tem WhatsApp; confira o cadastro`);
        conta.erros.push({ cliente: c.nome, motorista: m.motorista, motivo: 'o número não tem WhatsApp; confira o cadastro' });
        continue;
      }
      await wa.sendMessage(id._serialized, m.texto);
      await chamar('PUT', `/api/v1/clientes/${encodeURIComponent(c.id)}/mensagens/enviada`, { dia, motorista: m.motorista });
      conta.n++;
      conta.enviadas.push({ cliente: c.nome, motorista: m.motorista });
      log(`  enviada para ${m.motorista} (${mascarar(m.telefone)})`);
    } catch (e) {
      log(`  ERRO com ${m.motorista}: ${e.message}`);
      conta.erros.push({ cliente: c.nome, motorista: m.motorista, motivo: String(e.message || e).slice(0, 200) });
    }
    await dormir(pausaAleatoria(CFG.pausaMin, CFG.pausaMax));
  }
}

// Compilado do gestor: o resumo da frota do cliente (nota de premiação, produtividade, condutores avaliados,
// média da frota, indicadores e os 5 condutores que mais precisam de atenção) para cada gestor cadastrado na tela
// Gestores, em cada frequência que ele escolheu: diário (ontem), semanal (última semana completa, sai na segunda) e
// mensal (último mês completo, sai no dia 1º). Diferente da análise dos motoristas; marcado por período, não repete.
async function enviarGestores(wa, c, dia, conta, soNome = '') {
  let tipos = ['diario'];
  try { tipos = frequenciasDosGestores(await chamar('GET', `/api/v1/clientes/${encodeURIComponent(c.id)}/gestores`)); }
  catch (e) { log(`${c.nome}: lista de gestores indisponível (${e.message}); vai só o diário`); }
  for (const tipo of tipos) await enviarGestoresPeriodo(wa, c, dia, conta, soNome, tipo);
}

const NOME_TIPO = { diario: 'resumo do dia', semanal: 'resumo semanal', mensal: 'resumo mensal' };
async function enviarGestoresPeriodo(wa, c, dia, conta, soNome, tipo) {
  let compilado;
  try {
    compilado = await chamar('GET', `/api/v1/clientes/${encodeURIComponent(c.id)}/mensagens/gestor?dia=${dia}&periodo=${tipo}`);
  } catch (e) {
    log(`${c.nome}: ${NOME_TIPO[tipo] || tipo} do gestor indisponível (${e.message})`);
    return;
  }
  const rotulo = (compilado.periodo && compilado.periodo.rotulo) || dia;
  const semAcento = (s) => String(s || '').normalize('NFD').replace(/[̀-ͯ]/g, '').toUpperCase().trim();
  const fila = gestoresPendentes(compilado).filter((g) => !soNome || semAcento(g.nome).includes(semAcento(soNome)));
  if (!(compilado.gestores || []).length) { if (soNome && tipo === 'diario') log(`${c.nome}: nenhum gestor no ${NOME_TIPO[tipo]} (tela Gestores)`); return; }
  if (soNome && !fila.length) {
    const ja = (compilado.gestores || []).filter((g) => semAcento(g.nome).includes(semAcento(soNome)) && g.enviada);
    if (ja.length) log(`${c.nome}: o ${NOME_TIPO[tipo]} de ${rotulo} já foi enviado a ${ja.map((g) => g.nome).join(', ')}`);
    return;
  }
  if (!fila.length) return;
  if (!(compilado.veiculos > 0)) { log(`${c.nome}: nenhum veículo rodou em ${rotulo}; sem ${NOME_TIPO[tipo]} para o gestor`); return; }
  log(`${c.nome}: ${NOME_TIPO[tipo]} (${rotulo}) para ${fila.length} gestor(es)`);
  for (const g of fila) {
    const quem = `gestor${g.nome ? ' ' + g.nome : ''} (${mascarar(g.telefone)})`;
    if (conta.n >= CFG.maxPorDia) {
      conta.pendentes.push({ cliente: c.nome, motorista: 'gestor ' + (g.nome || ''), motivo: 'limite de mensagens do dia' });
      continue;
    }
    if (MODO.startsWith('teste')) { log(`  [teste] mandaria o ${NOME_TIPO[tipo]} para ${quem}`); continue; }
    try {
      const id = await wa.getNumberId(g.telefone);
      if (!id) {
        log(`  ${quem}: este número não tem WhatsApp; confira o cadastro`);
        conta.erros.push({ cliente: c.nome, motorista: 'gestor ' + (g.nome || ''), motivo: 'o número do gestor não tem WhatsApp; confira o cadastro' });
        continue;
      }
      await wa.sendMessage(id._serialized, g.texto || compilado.texto);
      await chamar('PUT', `/api/v1/clientes/${encodeURIComponent(c.id)}/mensagens/gestor/enviada`, { dia, periodo: tipo, telefone: g.telefone });
      conta.n++;
      conta.enviadas.push({ cliente: c.nome, motorista: 'gestor ' + (g.nome || '') });
      log(`  ${NOME_TIPO[tipo]} enviado para ${quem}`);
    } catch (e) {
      log(`  ERRO com ${quem}: ${e.message}`);
      conta.erros.push({ cliente: c.nome, motorista: 'gestor ' + (g.nome || ''), motivo: String(e.message || e).slice(0, 200) });
    }
    await dormir(pausaAleatoria(CFG.pausaMin, CFG.pausaMax));
  }
}

// Resumo da frota de ontem só para os gestores de UM cliente (ou só o gestor com esse nome), fora da rodada diária.
//   node robo.mjs teste-gestor "Cliente" ["Nome do gestor"] → mostra a quem mandaria
//   node robo.mjs gestor       "Cliente" ["Nome do gestor"] → envia e marca na plataforma (quem já recebeu não repete)
async function resumoGestor(dia, nomeCliente, nomeGestor) {
  const sem = (s) => String(s || '').normalize('NFD').replace(/[̀-ͯ]/g, '').toUpperCase().replace(/\s+/g, ' ').trim();
  if (!sem(nomeCliente)) throw new Error('Uso: node robo.mjs gestor "Nome do cliente" ["Nome do gestor"]');
  const clientes = (await chamar('GET', '/api/v1/clientes')).filter((c) => sem(c.nome).includes(sem(nomeCliente)));
  if (clientes.length !== 1) throw new Error(clientes.length ? `"${nomeCliente}" casa com mais de um cliente: ${clientes.map((c) => c.nome).join(', ')}` : `Cliente "${nomeCliente}" não encontrado.`);
  const conta = { n: 0, enviadas: [], erros: [], pendentes: [], semTelefone: 0 };
  const wa = MODO === 'gestor' ? await abrirWhatsAppComRetentativa() : null;
  try { await enviarGestores(wa, clientes[0], dia, conta, nomeGestor || ''); }
  finally { if (wa) { await dormir(8000); await wa.fechar(); } }
  log(`== fim: resumo de ${dia} enviado a ${conta.n} gestor(es)${conta.erros.length ? `, ${conta.erros.length} com erro: ${conta.erros.map((e) => e.motivo).join('; ')}` : ''}`);
}

// Teste de envio de verdade, sem tocar nos motoristas: manda UMA mensagem de exemplo (a análise de ontem do primeiro
// motorista que houver) para o TELEFONE_TESTE do .env e não marca nada como enviado.
async function testeEnvio(dia) {
  const tel = String(ENV.TELEFONE_TESTE || '').replace(/\D/g, '');
  if (!tel) throw new Error('Para o teste de envio, preencha TELEFONE_TESTE no .env com o SEU número (DDD + número).');
  const numero = tel.length <= 11 ? '55' + tel : tel;
  let exemplo = null;
  for (const c of await chamar('GET', '/api/v1/clientes')) {
    const lista = await chamar('GET', `/api/v1/clientes/${encodeURIComponent(c.id)}/mensagens?dia=${dia}`).catch(() => []);
    if (lista.length) { exemplo = { cliente: c.nome, m: lista[0] }; break; }
  }
  const texto = '🧪 TESTE DO ROBÔ (só para você, nenhum motorista recebeu)\n\n' + (exemplo ? exemplo.m.texto : 'Sem análise de ontem para mostrar; o envio funcionou.');
  const wa = await abrirWhatsAppComRetentativa();
  try {
    const id = await wa.getNumberId(numero);
    if (!id) throw new Error(`o número de teste (${mascarar(numero)}) não tem WhatsApp`);
    await wa.sendMessage(id._serialized, texto);
    log(`teste enviado para ${mascarar(numero)}${exemplo ? ` com a análise de ${exemplo.m.motorista} (${exemplo.cliente})` : ''}. Nada foi marcado como enviado.`);
  } finally {
    await dormir(8000);
    await wa.fechar();
  }
}

// Manda a análise de ontem a UM condutor (pelo nome), mesmo que já marcada como enviada, e marca de novo.
//   node robo.mjs enviar-um "NOME DO CONDUTOR"
async function enviarUm(dia, nome) {
  const sem = (s) => String(s || '').normalize('NFD').replace(/[̀-ͯ]/g, '').toUpperCase().replace(/\s+/g, ' ').trim();
  if (!sem(nome)) throw new Error('Informe o nome: node robo.mjs enviar-um "NOME DO CONDUTOR"');
  const achados = [];
  for (const c of await chamar('GET', '/api/v1/clientes')) {
    const lista = await chamar('GET', `/api/v1/clientes/${encodeURIComponent(c.id)}/mensagens?dia=${dia}`).catch(() => []);
    lista.filter((m) => sem(m.motorista) === sem(nome)).forEach((m) => achados.push({ c, m }));
  }
  if (!achados.length) throw new Error(`${nome} não tem análise de ${dia} (não rodou nesse dia ou o nome está diferente).`);
  if (achados.length > 1) throw new Error(`${nome} aparece em mais de um cliente: ${achados.map((a) => a.c.nome).join(', ')}.`);
  const { c, m } = achados[0];
  if (!m.telefone) throw new Error(`${m.motorista} (${c.nome}) não tem telefone cadastrado.`);
  const wa = await abrirWhatsAppComRetentativa();
  try {
    const id = await wa.getNumberId(m.telefone);
    if (!id) throw new Error(`o número de ${m.motorista} (${mascarar(m.telefone)}) não tem WhatsApp`);
    await wa.sendMessage(id._serialized, m.texto);
    await chamar('PUT', `/api/v1/clientes/${encodeURIComponent(c.id)}/mensagens/enviada`, { dia, motorista: m.motorista });
    log(`enviada para ${m.motorista} (${c.nome}, ${mascarar(m.telefone)}): análise de ${dia}`);
  } finally {
    await dormir(8000);
    await wa.fechar();
  }
}

// Comunicado: uma imagem (com legenda opcional) para todos os condutores com telefone de UM cliente, menos os
// desligados. Não mexe nas Mensagens do dia. Quem já recebeu fica em logs/comunicado-<imagem>.json (só nomes):
// rodar de novo continua de onde parou e não manda duas vezes.
async function comunicado(nomeCliente, arqImagem, legenda, waAberto = null) {
  const sem = (s) => String(s || '').normalize('NFD').replace(/[̀-ͯ]/g, '').toUpperCase().replace(/\s+/g, ' ').trim();
  if (!sem(nomeCliente) || !arqImagem) throw new Error('Uso: node robo.mjs comunicado "Nome do cliente" caminho/da/imagem.png ["legenda"]');
  const imagem = path.resolve(arqImagem);
  if (!fs.existsSync(imagem)) throw new Error('Imagem não encontrada: ' + imagem);
  const clientes = (await chamar('GET', '/api/v1/clientes')).filter((c) => sem(c.nome).includes(sem(nomeCliente)));
  if (clientes.length !== 1) throw new Error(clientes.length ? `"${nomeCliente}" casa com mais de um cliente: ${clientes.map((c) => c.nome).join(', ')}` : `Cliente "${nomeCliente}" não encontrado.`);
  const c = clientes[0];
  const arqFeitos = path.join(pastaLog, 'comunicado-' + path.basename(imagem).replace(/[^\w.-]/g, '_') + '-' + c.id + '.json');
  const ja = new Set(fs.existsSync(arqFeitos) ? JSON.parse(fs.readFileSync(arqFeitos, 'utf8')) : []);
  const condutores = await chamar('GET', `/api/v1/clientes/${encodeURIComponent(c.id)}/condutores`);
  const fila = destinatariosComunicado(condutores, ja);
  const semTel = condutores.filter((x) => !x.telefone && !x.desligado).length, desl = condutores.filter((x) => x.desligado).length;
  log(`comunicado ${path.basename(imagem)} para ${c.nome}: ${fila.length} para enviar${ja.size ? `, ${ja.size} já receberam` : ''}${semTel ? `, ${semTel} sem telefone` : ''}${desl ? `, ${desl} desligado(s) fora` : ''}`);
  if (MODO === 'teste-comunicado' || MODO === 'teste') { fila.forEach((x) => log(`  [teste] mandaria para ${x.motorista} (${mascarar(x.telefone)})`)); return; }
  if (!fila.length) return;
  const { default: wweb } = await import('whatsapp-web.js');
  const midia = wweb.MessageMedia.fromFilePath(imagem);
  const wa = waAberto || await abrirWhatsAppComRetentativa();
  let n = 0, erros = 0, seguidos = 0;
  try {
    for (const x of fila.slice(0, CFG.maxPorDia)) {
      try {
        const id = await wa.getNumberId(x.telefone);
        if (!id) { log(`  ${x.motorista} (${mascarar(x.telefone)}): este número não tem WhatsApp`); erros++; continue; }
        await wa.sendMessage(id._serialized, midia, legenda ? { caption: legenda } : {});
        ja.add(x.motorista);
        fs.writeFileSync(arqFeitos, JSON.stringify([...ja], null, 1));
        n++;
        log(`  enviado para ${x.motorista} (${mascarar(x.telefone)})`);
        seguidos = 0;
      } catch (e) {
        log(`  ERRO com ${x.motorista}: ${String(e.message || e).split(/\r?\n/)[0]}`);
        erros++;
        // erro em todo mundo é problema do robô (WhatsApp Web mudou, sessão caiu), não do condutor: para
        if (++seguidos >= 3) { log('3 erros seguidos: comunicado interrompido. Rodar de novo continua de onde parou.'); break; }
      }
      await dormir(pausaAleatoria(CFG.pausaMin, CFG.pausaMax));
    }
  } finally {
    if (!waAberto) { await dormir(8000); await wa.fechar(); }
  }
  log(`== fim do comunicado: ${n} enviado(s)${erros ? `, ${erros} com erro` : ''}${fila.length > CFG.maxPorDia ? `; ${fila.length - CFG.maxPorDia} ficaram para a próxima rodada (MAX_POR_DIA)` : ''}`);
}

// Comunicados programados (comunicados/programados.json, vai no Git): a rodada diária manda cada um a partir do dia
// marcado, antes das Mensagens do dia. Quem já recebeu fica registrado: nas rodadas seguintes não repete.
//   [{ "cliente": "Caju", "imagem": "caju.png", "a_partir": "2026-12-01", "legenda": "" }]
async function comunicadosProgramados(wa) {
  const arq = path.join(AQUI, 'comunicados', 'programados.json');
  if (!fs.existsSync(arq)) return;
  const hoje = new Intl.DateTimeFormat('en-CA', { timeZone: 'America/Sao_Paulo' }).format(new Date());
  for (const p of JSON.parse(fs.readFileSync(arq, 'utf8'))) {
    if (p.a_partir && hoje < p.a_partir) continue;
    try { await comunicado(p.cliente, path.join(AQUI, 'comunicados', p.imagem), p.legenda || '', wa); }
    catch (e) { log(`comunicado ${p.imagem} (${p.cliente}) não enviado: ${e.message}`); }
  }
}

async function principal() {
  log(`== robô do WhatsApp · modo ${MODO}`);
  if (MODO === 'parear') {
    const wa = await abrirWhatsAppComRetentativa();
    log('WhatsApp conectado. A sessão ficou guardada em ' + PERFIL + '.');
    await dormir(10000);   // termina de sincronizar antes de fechar
    await wa.fechar();
    return;
  }
  const dia = ontemBR();
  await entrar();
  if (MODO === 'teste-envio') return testeEnvio(dia);
  if (MODO === 'enviar-um') return enviarUm(dia, process.argv[3]);
  if (MODO === 'comunicado' || MODO === 'teste-comunicado') return comunicado(process.argv[3], process.argv[4], process.argv[5]);
  if (MODO === 'gestor' || MODO === 'teste-gestor') return resumoGestor(dia, process.argv[3], process.argv[4]);
  const wa = MODO === 'teste' ? null : await abrirWhatsAppComRetentativa();
  await comunicadosProgramados(wa);
  const feitos = new Set(), conta = { n: 0, enviadas: [], erros: [], pendentes: [], semTelefone: 0 };
  try {
    for (;;) {
      const clientes = (await chamar('GET', '/api/v1/clientes'))
        .filter((c) => !CFG.clientes.length || CFG.clientes.includes(String(c.nome).toUpperCase()));
      const esperando = [];
      for (const c of clientes) {
        if (feitos.has(c.id)) continue;
        if (!dadosProntos(c.coleta, dia)) { esperando.push(c.nome); continue; }
        await enviarDoCliente(wa, c, dia, conta);
        await enviarGestores(wa, c, dia, conta);
        feitos.add(c.id);
      }
      if (!esperando.length) break;
      const hora = Number(new Date().toLocaleString('en-US', { timeZone: 'America/Sao_Paulo', hour: 'numeric', hour12: false }));
      if (hora >= CFG.limiteHora || MODO === 'teste') {
        log(`dados de ${dia} ainda não chegaram para: ${esperando.join(', ')}. Ficam sem envio hoje.`);
        esperando.forEach((nome) => conta.pendentes.push({ cliente: nome, motorista: '', motivo: `os dados de ${dia.slice(8, 10)}/${dia.slice(5, 7)} não chegaram até ${CFG.limiteHora}h` }));
        break;
      }
      log(`dados de ${dia} ainda não chegaram para: ${esperando.join(', ')}. Confiro de novo em ${CFG.esperaMin} min.`);
      await dormir(CFG.esperaMin * 60000);
    }
  } finally {
    if (wa) { await dormir(8000); await wa.fechar(); }   // dá tempo da última mensagem sair
  }
  log(`== fim: ${conta.n} mensagem(ns) enviada(s) referentes a ${dia}${conta.erros.length ? `, ${conta.erros.length} com erro` : ''}${conta.pendentes.length ? `, ${conta.pendentes.length} pendente(s)` : ''}`);
  if (MODO === 'enviar') await registrarResumo(dia, conta, '');
}

// Resumo da execução na plataforma (coleção robo_envios, um documento por dia analisado): o sino do painel mostra
// quantas foram enviadas e o que deu erro ou ficou pendente. Só nomes, sem telefone.
async function registrarResumo(dia, conta, erroGeral) {
  const doc = {
    dia, executado_em: new Date().toISOString(), enviadas: conta.n, erros: conta.erros, pendentes: conta.pendentes,
    sem_telefone: conta.semTelefone, erro_geral: erroGeral || ''
  };
  try { if (!cookie) await entrar(); await chamar('PUT', `/api/v1/base/robo_envios/${dia}`, doc); log('resumo registrado na plataforma'); }
  catch (e) { log('não consegui registrar o resumo na plataforma: ' + e.message); }
}

principal().then(() => process.exit(0)).catch(async (e) => {
  log('ERRO: ' + e.message);
  // falha geral (WhatsApp desconectado, servidor fora…): também vira alerta no sino, se der para falar com a plataforma
  if (MODO === 'enviar') await registrarResumo(ontemBR(), { n: 0, erros: [], pendentes: [], semTelefone: 0 }, String(e.message || e).slice(0, 300));
  process.exit(1);
});
