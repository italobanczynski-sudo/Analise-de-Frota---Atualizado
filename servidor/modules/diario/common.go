package diario

import (
	"encoding/json"
	"strings"
	"time"

	"analisefrota/adapters/gobraxapi"
	"analisefrota/common/utils"
)

// motoristaPrincipal: com mais de um motorista no dia, fica quem dirigiu por mais tempo DENTRO do dia
// (somar a linha para todos contaria os km e as horas em dobro). Empate: o primeiro da lista.
// O tempo de cada um é o dos trechos recortados na janela do dia, como em vinculos (registros_motoristas): sem o
// recorte, um vínculo que começou dias antes (ou sem fim informado) ganhava ou perdia conforme a hora da busca, e o
// motorista principal do mesmo dia trocava entre uma busca e outra.
func motoristaPrincipal(p *gobraxapi.PerformanceRec_t, dia string) string {
	if p == nil {
		return ""
	}
	if ji, jf, err := utils.JanelaDiaBR(dia); err == nil {
		melhor, maior := "", time.Duration(0)
		for _, v := range vinculos(p, ji, jf) {
			var t time.Duration
			for _, j := range v.Janelas {
				t += j.Fim.Sub(j.Ini)
			}
			if melhor == "" || t > maior {
				melhor, maior = v.Motorista, t
			}
		}
		if melhor != "" {
			return melhor
		}
	}
	return motoristaPrincipalSemJanela(p)
}

// motoristaPrincipalSemJanela: nenhum trecho caiu no dia (datas fora da janela); fica quem tem mais tempo de vínculo
func motoristaPrincipalSemJanela(p *gobraxapi.PerformanceRec_t) string {
	ordem := []string{}
	tempo := map[string]float64{}
	for _, d := range p.Drivers {
		nome := strings.TrimSpace(d.DriverName)
		if nome == "" {
			continue
		}
		dur := 1.0
		ini, ok1 := utils.InstanteAPI(d.StartDate)
		fim, ok2 := utils.InstanteAPI(d.EndDate)
		if ok1 && ok2 && fim.After(ini) {
			dur = float64(fim.Sub(ini).Milliseconds())
		}
		if _, ja := tempo[nome]; !ja {
			ordem = append(ordem, nome)
		}
		tempo[nome] += dur
	}
	melhor := ""
	for _, n := range ordem {
		if melhor == "" || tempo[n] > tempo[melhor] {
			melhor = n
		}
	}
	return melhor
}

// percentual de um indicador; a API escreve "pedalPressureOnHig" (sem o h final) em parte das respostas
func percentual(ind map[string]gobraxapi.Indicador_t, nome string) *float64 {
	x, ok := ind[nome]
	if !ok && nome == "pedalPressureOnHigh" {
		x, ok = ind["pedalPressureOnHig"]
	}
	if !ok {
		return nil
	}
	return arred(x.Percentage.Valor)
}

// nota geral: número ou {"score": n}; só vale entre 0 e 100 (hoje a performance não traz, fica nil)
func notaGeral(p *gobraxapi.PerformanceRec_t) *float64 {
	if p == nil {
		return nil
	}
	bruto := p.Score
	if len(bruto) == 0 {
		if x, ok := p.Indicators["score"]; ok {
			return faixaNota(x.Score.Valor)
		}
		return nil
	}
	var obj struct {
		Score gobraxapi.Numero_t `json:"score"`
	}
	if json.Unmarshal(bruto, &obj) == nil && obj.Score.Valor != nil {
		return faixaNota(obj.Score.Valor)
	}
	var n gobraxapi.Numero_t
	_ = json.Unmarshal(bruto, &n)
	return faixaNota(n.Valor)
}

// baseHoras: base de um percentual em horas, como a documentação da API manda: duração ÷ percentual (em minutos).
// Usa o primeiro indicador dado que tiver duração e percentual (ex.: os três ranges do pedal têm a mesma base).
// "movement" é a exceção certa para a ignição: movement.duration ÷ movement.percentage = tempo de ignição ligada.
func baseHoras(ind map[string]gobraxapi.Indicador_t, nomes ...string) *float64 {
	for _, n := range nomes {
		x, ok := ind[n]
		if !ok || x.Duration.Valor == nil || x.Percentage.Valor == nil || *x.Percentage.Valor <= 0 {
			continue
		}
		h := utils.Arred2(*x.Duration.Valor / *x.Percentage.Valor * 100 / 60)
		return &h
	}
	return nil
}

func faixaNota(v *float64) *float64 {
	if v == nil || *v < 0 || *v > 100 {
		return nil
	}
	return arred(v)
}

func arred(v *float64) *float64 {
	if v == nil {
		return nil
	}
	x := utils.Arred2(*v)
	return &x
}

func valorOu0(v *float64) float64 {
	if v == nil {
		return 0
	}
	return *v
}
