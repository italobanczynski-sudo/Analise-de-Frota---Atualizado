// node --test robo-whatsapp/
import { test } from 'node:test';
import assert from 'node:assert/strict';
import { pendentes, telefonesRepetidos, dadosProntos, ontemBR, mascarar, pausaAleatoria } from './regras.mjs';

test('telefone em mais de um motorista é barrado', () => {
  const l = [{ motorista: 'MARCOS', telefone: '5551900000687' }, { motorista: 'SILMAR', telefone: '5551900000687', enviada: '2026-11-17T08:00:00Z' }, { motorista: 'ANA', telefone: '5551900001111' }, { motorista: 'BIA', telefone: '' }];
  assert.deepEqual([...telefonesRepetidos(l)], ['5551900000687']);
  assert.equal(telefonesRepetidos(null).size, 0);
});

test('só manda o que não foi enviado e tem telefone', () => {
  const l = [{ motorista: 'A', telefone: '5511900000000' }, { motorista: 'B', telefone: '' }, { motorista: 'C', telefone: '5511900000001', enviada: '2026-11-06T08:00:00Z' }];
  assert.deepEqual(pendentes(l).map((m) => m.motorista), ['A']);
  assert.deepEqual(pendentes(null), []);
});

test('espera os dados do dia chegarem', () => {
  assert.equal(dadosProntos({ situacao: 'ok', ultimo_dia: '2026-11-05' }, '2026-11-05'), true);
  assert.equal(dadosProntos({ situacao: 'ok', ultimo_dia: '2026-11-04' }, '2026-11-05'), false);
  // o servidor só avança o último dia quando ele está completo: a busca seguir rodando não segura o envio
  assert.equal(dadosProntos({ situacao: 'rodando', ultimo_dia: '2026-11-05' }, '2026-11-05'), true);
  assert.equal(dadosProntos({ situacao: 'aguardando', ultimo_dia: '2026-11-06' }, '2026-11-05'), true);
  assert.equal(dadosProntos({ situacao: 'rodando', ultimo_dia: '2026-11-04' }, '2026-11-05'), false);
  assert.equal(dadosProntos(null, '2026-11-05'), false);
});

test('ontem pelo horário de Brasília', () => {
  assert.equal(ontemBR(new Date('2026-11-06T11:00:00Z')), '2026-11-05');   // 08:00 em Brasília
  assert.equal(ontemBR(new Date('2026-11-06T02:00:00Z')), '2026-11-04');   // 23:00 do dia 5 em Brasília
  assert.equal(ontemBR(new Date('2026-03-01T12:00:00Z')), '2026-02-28');
});

test('telefone mascarado no log', () => {
  assert.equal(mascarar('5511900001234'), '••••1234');
  assert.equal(mascarar(''), 'sem telefone');
});

test('pausa entre as mensagens', () => {
  assert.equal(pausaAleatoria(25, 60, () => 0), 25000);
  assert.equal(pausaAleatoria(25, 60, () => 1), 60000);
});

test('comunicado: só quem tem telefone, não desligado, uma vez por número e sem repetir quem já recebeu', async () => {
  const { destinatariosComunicado } = await import('./regras.mjs');
  const l = [{ motorista: 'A', telefone: '5511900000000' }, { motorista: 'B', telefone: '' }, { motorista: 'C', telefone: '5511900000001', desligado: true },
    { motorista: 'D', telefone: '5511900000000' }, { motorista: 'E', telefone: '5511900000002' }, { motorista: 'F', telefone: '5511900000003' }];
  assert.deepEqual(destinatariosComunicado(l, new Set(['F'])).map((c) => c.motorista), ['A', 'E']);
  assert.deepEqual(destinatariosComunicado(null), []);
});

test('compilado do gestor: só se a frota rodou, gestor com telefone, não enviado, uma vez por número', async () => {
  const { gestoresPendentes } = await import('./regras.mjs');
  const gestores = [{ nome: 'A', telefone: '5511900000000' }, { nome: 'B', telefone: '' }, { nome: 'C', telefone: '5511900000001', enviada: '2026-12-02T08:00:00Z' },
    { nome: 'D', telefone: '5511900000000' }, { nome: 'E', telefone: '5511900000002' }];
  assert.deepEqual(gestoresPendentes({ veiculos: 3, gestores }).map((g) => g.nome), ['A', 'E']);
  assert.deepEqual(gestoresPendentes({ veiculos: 0, gestores }), []);
  assert.deepEqual(gestoresPendentes(null), []);
});

test('frequências do resumo do gestor que o cliente precisa', async () => {
  const { frequenciasDosGestores } = await import('./regras.mjs');
  assert.deepEqual(frequenciasDosGestores([{ frequencias: ['mensal'] }, { frequencias: ['diario', 'mensal'] }]), ['diario', 'mensal']);
  assert.deepEqual(frequenciasDosGestores([{ nome: 'sem campo' }]), ['diario']);
  assert.deepEqual(frequenciasDosGestores([]), []);
  assert.deepEqual(frequenciasDosGestores(null), []);
});
