package cliente

import "time"

// Cliente_t é o que sai do módulo: o token nunca aparece, só se ele existe
type Cliente_t struct {
	ID       int64     `json:"id"`
	Nome     string    `json:"nome"`
	TemToken bool      `json:"tem_token"`
	CriadoEm time.Time `json:"criado_em"`
}

// Conferencia_t é a resposta da API Gobrax ao token, numa chamada só (estatísticas de ontem).
// Conferido = false: a API não respondeu a tempo ou pediu pausa; o motivo está em Aviso.
type Conferencia_t struct {
	Conferido bool   `json:"conferido"`
	Valido    bool   `json:"valido"`
	Dia       string `json:"dia"`      // o dia consultado (ontem, AAAA-MM-DD)
	Veiculos  int    `json:"veiculos"` // veículos que a API trouxe nesse dia
	Rodaram   int    `json:"rodaram"`  // desses, os que tiveram km
	Aviso     string `json:"aviso"`
}
