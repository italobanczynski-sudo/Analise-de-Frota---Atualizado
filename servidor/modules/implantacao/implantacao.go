// Package implantacao monta o checklist de implantação de um cliente: o que já está pronto para ele ser
// acompanhado (token, busca, histórico, motoristas, contrato, diesel, telefones e gestores) e o que falta.
// Não guarda nada: recebe os fatos que cada módulo dono do dado informou e só aplica as regras.
package implantacao

import (
	"fmt"
	"time"
)

type Service_I interface {
	// Avaliar monta o checklist a partir dos fatos do cliente
	Avaliar(f Fatos_t) Implantacao_t
}

type implantacao_t struct{}

func NewImplantacao() Service_I { return implantacao_t{} }

func (implantacao_t) Avaliar(f Fatos_t) Implantacao_t {
	buscou := f.Busca.UltimoDia != ""
	itens := []Item_t{
		itemToken(f),
		itemPrimeiraBusca(f),
		itemHistorico(f, buscou),
		itemMotoristas(f, buscou),
		itemContrato(f),
		itemDiesel(f),
		itemTelefones(f, buscou),
		itemGestores(f),
	}
	out := Implantacao_t{Itens: itens, Total: len(itens)}
	for _, it := range itens {
		if it.Estado == EstadoOk {
			out.Feitos++
		}
	}
	out.Pronta = out.Feitos == out.Total
	return out
}

func itemToken(f Fatos_t) Item_t {
	it := Item_t{Chave: ItemToken, Titulo: "Token da API Gobrax"}
	switch {
	case !f.TemToken:
		it.Estado, it.Detalhe = EstadoPendente, "Sem token: cadastre o token do cliente para a busca de dados começar."
	case f.TokenRecusado:
		it.Estado, it.Detalhe = EstadoErro, "A API Gobrax recusou o token salvo (vencido ou trocado). Cadastre o token novo."
	default:
		it.Estado, it.Detalhe = EstadoOk, "Token salvo e aceito pela API."
	}
	return it
}

func itemPrimeiraBusca(f Fatos_t) Item_t {
	it := Item_t{Chave: ItemPrimeiraBusca, Titulo: fmt.Sprintf("Primeira busca (últimos %d dias)", f.Config.DiasPrimeira)}
	switch {
	case f.Busca.UltimoDia != "":
		it.Estado, it.Detalhe = EstadoOk, "Dados até "+diaCurto(f.Busca.UltimoDia)+"."
	case !f.TemToken || f.TokenRecusado:
		it.Estado, it.Detalhe = EstadoBloqueado, "Começa depois que o token for aceito."
	case f.Busca.Situacao == "erro":
		it.Estado, it.Detalhe = EstadoErro, "A busca parou: "+f.Busca.Mensagem
	case f.Busca.Situacao == "rodando":
		it.Estado, it.Detalhe = EstadoAndamento, "Buscando os dados na API Gobrax…"
	case f.Busca.Situacao == "aguardando":
		it.Estado, it.Detalhe = EstadoAndamento, "A API Gobrax pediu uma pausa; a busca continua sozinha. "+f.Busca.Mensagem
	case f.Config.Automatica:
		it.Estado, it.Detalhe = EstadoAndamento, fmt.Sprintf("Na fila: a busca automática roda a cada %d min (ou clique em Buscar agora).", f.Config.IntervaloMin)
	default:
		it.Estado, it.Detalhe = EstadoPendente, "A busca automática está desligada neste servidor: clique em Buscar agora."
	}
	return it
}

// itemHistorico: o ano para trás entra aos poucos (PorBusca dias a cada busca completa). Dias em que a frota não
// rodou, ou de antes de o cliente ter a Gobrax, nunca ficam "completos"; por isso o fim é estimado pelo tempo:
// depois do prazo, a fila já passou por todos os dias.
func itemHistorico(f Fatos_t, buscou bool) Item_t {
	c := f.Config
	it := Item_t{Chave: ItemHistorico, Titulo: fmt.Sprintf("Histórico (%d dias)", c.DiasHistorico)}
	if c.DiasHistorico <= c.DiasPrimeira || c.PorBusca <= 0 || c.IntervaloMin <= 0 {
		it.Estado, it.Detalhe = EstadoOk, "Este servidor guarda só a primeira busca; não há histórico a completar."
		return it
	}
	if !buscou {
		it.Estado, it.Detalhe = EstadoBloqueado, "Começa depois da primeira busca."
		return it
	}
	total := prazoHistorico(c)
	fim := f.CriadoEm.Add(total)
	if !f.Agora.Before(fim) || f.DiasCompletos >= c.DiasHistorico {
		it.Estado, it.Detalhe = EstadoOk, resumoHistorico(f)
		return it
	}
	pct := max(porcento(f.DiasCompletos, c.DiasHistorico), porcento(int(f.Agora.Sub(f.CriadoEm)), int(total)))
	pct = min(pct, 99)
	it.Estado, it.Progresso, it.Previsao = EstadoAndamento, &pct, &fim
	it.Detalhe = fmt.Sprintf("Chegando aos poucos: %d dia%s com a frota rodando já guardado%s. Termina por volta de %s.", f.DiasRodou, plural(f.DiasRodou), plural(f.DiasRodou), quando(fim))
	return it
}

func itemMotoristas(f Fatos_t, buscou bool) Item_t {
	it := Item_t{Chave: ItemMotoristas, Titulo: "Motoristas vinculados"}
	switch {
	case f.Motoristas > 0:
		it.Estado, it.Detalhe = EstadoOk, fmt.Sprintf("%d motorista%s vinculado%s aos veículos.", f.Motoristas, plural(f.Motoristas), plural(f.Motoristas))
	case !buscou:
		it.Estado, it.Detalhe = EstadoBloqueado, "Aparece depois da primeira busca."
	default:
		it.Estado, it.Detalhe = EstadoPendente, "A API não trouxe nenhum motorista vinculado aos veículos. Confira na plataforma Gobrax se os "+
			"motoristas estão cadastrados e vinculados: sem isso não há mensagens nem premiação por motorista."
	}
	return it
}

func itemContrato(f Fatos_t) Item_t {
	it := Item_t{Chave: ItemContrato, Titulo: "Contrato (valor e unidades)"}
	switch {
	case f.ValorEquip != nil && f.Qtd != nil:
		it.Estado, it.Detalhe = EstadoOk, fmt.Sprintf("%s por unidade · %s unidades.", reais(*f.ValorEquip), inteiro(*f.Qtd))
	case f.ValorEquip == nil && f.Qtd == nil:
		it.Estado, it.Detalhe = EstadoPendente, "Sem contrato: o painel usa o valor padrão por veículo, e a economia e o retorno ficam como estimativa."
	case f.ValorEquip == nil:
		it.Estado, it.Detalhe = EstadoPendente, "Falta o valor por unidade."
	default:
		it.Estado, it.Detalhe = EstadoPendente, "Faltam as unidades contratadas."
	}
	return it
}

func itemDiesel(f Fatos_t) Item_t {
	it := Item_t{Chave: ItemDiesel, Titulo: "Preço do diesel"}
	switch {
	case f.PrecoDigitado:
		it.Estado, it.Detalhe = EstadoOk, "Preço digitado nas premissas do cliente."
	case f.UF != "":
		it.Estado, it.Detalhe = EstadoOk, "Preço da Petrobras: "+f.UFNome+"."
	default:
		it.Estado, it.Detalhe = EstadoPendente, "Nenhum estado escolhido: o painel usa a média Brasil."
	}
	return it
}

func itemTelefones(f Fatos_t, buscou bool) Item_t {
	it := Item_t{Chave: ItemTelefones, Titulo: "Telefones dos condutores"}
	switch {
	case f.Condutores == 0 && !buscou:
		it.Estado, it.Detalhe = EstadoBloqueado, "Depois que os motoristas chegarem na primeira busca."
	case f.Condutores == 0:
		it.Estado, it.Detalhe = EstadoBloqueado, "Nenhum condutor rodou nos últimos 90 dias."
	case f.ComTelefone >= f.Condutores:
		it.Estado, it.Detalhe = EstadoOk, fmt.Sprintf("Todos os %d condutores têm telefone.", f.Condutores)
	default:
		pct := porcento(f.ComTelefone, f.Condutores)
		it.Progresso = &pct
		it.Estado = EstadoAndamento
		if f.ComTelefone == 0 {
			it.Estado = EstadoPendente
		}
		it.Detalhe = fmt.Sprintf("%d de %d condutores com telefone: sem telefone, o condutor não recebe a mensagem do dia.", f.ComTelefone, f.Condutores)
	}
	return it
}

func itemGestores(f Fatos_t) Item_t {
	it := Item_t{Chave: ItemGestores, Titulo: "Gestores da frota"}
	if f.Gestores > 0 {
		it.Estado, it.Detalhe = EstadoOk, fmt.Sprintf("%d gestor%s recebe%s o resumo da frota.", f.Gestores, pluralEs(f.Gestores), pluralM(f.Gestores))
		return it
	}
	it.Estado, it.Detalhe = EstadoPendente, "Ninguém recebe o resumo da frota. Cadastre ao menos um gestor."
	return it
}

// prazoHistorico: quanto tempo a fila leva para passar uma vez por todos os dias antigos
func prazoHistorico(c Config_t) time.Duration {
	extra := c.DiasHistorico - c.DiasPrimeira
	buscas := (extra + c.PorBusca - 1) / c.PorBusca
	return time.Duration(buscas*c.IntervaloMin) * time.Minute
}

func resumoHistorico(f Fatos_t) string {
	if f.PrimeiroDia == "" {
		return "Histórico buscado: nenhum dia com a frota rodando no período."
	}
	return fmt.Sprintf("Dados desde %s: %d dia%s com a frota rodando, %d veículo%s.", diaCurto(f.PrimeiroDia), f.DiasRodou, plural(f.DiasRodou), f.Veiculos, plural(f.Veiculos))
}
