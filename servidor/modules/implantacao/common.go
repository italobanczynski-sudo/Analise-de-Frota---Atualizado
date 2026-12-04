package implantacao

import (
	"strconv"
	"strings"
	"time"

	"analisefrota/common/utils"
)

func diaCurto(dia string) string { return utils.DiaBRCurto(dia) }

// quando escreve o instante em Brasília: "05/12 às 14:00"
func quando(t time.Time) string {
	d := utils.DiaBRCurto(utils.DiaBR(t))
	if len(d) >= 5 {
		d = d[:5]
	}
	return d + " às " + utils.HoraBR(t)
}

func porcento(parte, total int) int {
	if total <= 0 || parte <= 0 {
		return 0
	}
	return min(parte*100/total, 100)
}

func plural(n int) string {
	if n == 1 {
		return ""
	}
	return "s"
}

func pluralEs(n int) string {
	if n == 1 {
		return ""
	}
	return "es"
}

func pluralM(n int) string {
	if n == 1 {
		return ""
	}
	return "m"
}

func reais(v float64) string {
	return "R$ " + strings.Replace(strconv.FormatFloat(v, 'f', 2, 64), ".", ",", 1)
}

func inteiro(v float64) string { return strconv.FormatFloat(v, 'f', 0, 64) }
