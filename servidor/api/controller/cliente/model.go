package cliente

type CriarRequest struct {
	Nome  string `json:"nome" validate:"required,max=120"`
	Token string `json:"token" validate:"omitempty,max=4096"`
	// contrato e diesel (opcionais): gravados nas premissas do painel
	ValorEquip *float64 `json:"valor_equip"`
	Qtd        *float64 `json:"qtd"`
	UF         *string  `json:"uf" validate:"omitempty,max=2"`
}

type TokenRequest struct {
	Token string `json:"token" validate:"required,max=4096"`
}

// PremissasRequest: campo ausente fica como está
type PremissasRequest struct {
	ValorEquip *float64 `json:"valor_equip"`
	Qtd        *float64 `json:"qtd"`
	UF         *string  `json:"uf" validate:"omitempty,max=2"`
}
