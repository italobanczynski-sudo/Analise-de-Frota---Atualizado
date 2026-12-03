package retrospectiva

import (
	"testing"

	modmensagem "analisefrota/modules/mensagem"
	"analisefrota/modules/retrolink"
)

func base() modmensagem.Retrospectiva_t {
	return modmensagem.Retrospectiva_t{
		Cliente: "Frota X", Mes: "Novembro", Ano: 2026,
		Mlp:       &modmensagem.RetroInd_t{Valor: 12},
		Consumo:   &modmensagem.RetroConsumo_t{KmlAtual: 2.5},
		Top:       []modmensagem.RetroNome_t{{Nome: "Marcos T.", Nota: 9}, {Nome: "Ana P.", Nota: 8.5}},
		Destaques: []modmensagem.RetroDestaque_t{{K: "Faixa Verde", Nome: "Ana P."}, {K: "Embalo", Nome: "Rui S."}},
		Evolucao:  &modmensagem.RetroEvolucao_t{Nome: "Marcos T.", De: 6, Para: 9},
	}
}

func TestParaOClienteSemNomes(t *testing.T) {
	meta, diesel := 15.0, 6.2
	orig := base()
	r := ParaOCliente(orig, retrolink.Link_t{ComNomes: false, MetaMotor: &meta, Diesel: &diesel})
	if r.Top[0].Nome != "Condutor 1" || r.Top[1].Nome != "Condutor 2" || r.Destaques[0].Nome != "Condutor 2" || r.Destaques[1].Nome != "Condutor 3" || r.Evolucao.Nome != "Condutor 1" {
		t.Errorf("nomes trocados: %+v %+v %+v", r.Top, r.Destaques, r.Evolucao)
	}
	if *r.Mlp.Meta != 15 || *r.Consumo.Diesel != 6.2 || r.Fict {
		t.Errorf("regras do link: %+v %+v", r.Mlp, r.Consumo)
	}
	// o original (cache do cálculo) fica intacto
	if orig.Top[0].Nome != "Marcos T." || orig.Evolucao.Nome != "Marcos T." || orig.Mlp.Meta != nil || orig.Consumo.Diesel != nil {
		t.Error("ParaOCliente mexeu no original")
	}
}

func TestParaOClienteComNomes(t *testing.T) {
	zero := 0.0
	r := ParaOCliente(base(), retrolink.Link_t{ComNomes: true, Diesel: &zero})
	if r.Top[0].Nome != "Marcos T." || r.Evolucao.Nome != "Marcos T." {
		t.Error("com nomes deveria manter os nomes abreviados")
	}
	if r.Mlp.Meta != nil || r.Consumo.Diesel != nil {
		t.Error("sem meta e com diesel zero não deveria preencher")
	}
}

func TestParaOClienteTelasEExtras(t *testing.T) {
	r := ParaOCliente(base(), retrolink.Link_t{ComNomes: true, Telas: []string{"nota", "projeto"},
		Extras: `{"projeto":{"kmlBase":2.4,"litrosTotal":1200},"mensagens":{"total":30,"condutores":10,"serie":[]}}`})
	if len(r.Telas) != 2 || r.Projeto == nil || r.Projeto.KmlBase != 2.4 || *r.Projeto.LitrosTotal != 1200 || r.Mensagens == nil || r.Mensagens.Total != 30 {
		t.Errorf("telas e extras do link: %+v %+v %+v", r.Telas, r.Projeto, r.Mensagens)
	}
	// indicadores escolhidos: só eles ficam, na ordem do servidor
	b := base()
	b.Indicadores = []modmensagem.RetroIndicador_t{{Chave: "kml"}, {Chave: "faixa_verde"}, {Chave: "motor_ocioso"}}
	r = ParaOCliente(b, retrolink.Link_t{ComNomes: true, Extras: `{"indicadores":["motor_ocioso","kml"]}`})
	if len(r.Indicadores) != 2 || r.Indicadores[0].Chave != "kml" || r.Indicadores[1].Chave != "motor_ocioso" {
		t.Errorf("indicadores escolhidos: %+v", r.Indicadores)
	}
	// extras ilegíveis não derrubam a página: ficam de fora
	r = ParaOCliente(base(), retrolink.Link_t{ComNomes: true, Extras: `{quebrado`})
	if r.Projeto != nil || r.Mensagens != nil || len(r.Telas) != 0 {
		t.Errorf("extras ilegíveis: %+v %+v", r.Projeto, r.Mensagens)
	}
}
