package coleta

import (
	"context"
	"errors"
	"time"

	"github.com/sirupsen/logrus"

	"analisefrota/modules/cliente"
)

// prazoBuscaManual é quanto uma busca pedida na tela (ou no cadastro do cliente) pode rodar
const prazoBuscaManual = 30 * time.Minute

// Disparar começa a busca do cliente em segundo plano e volta na hora. Recusa cliente sem token (cliente.ErrSemToken)
// e cliente com busca em andamento (ErrEmAndamento): a automática ou uma nova tentativa depois de uma pausa da API.
func (c *coleta_t) Disparar(ctx context.Context, clienteID int64) error {
	cl, err := c.d.Clientes.Buscar(ctx, clienteID)
	if err != nil {
		return err
	}
	if !cl.TemToken {
		return cliente.ErrSemToken
	}
	// a busca automática pode estar rodando há mais de 30 min: sem esta conferência a tela recebia 202 e a busca
	// pedida morria na hora com "já em andamento", só no log
	if EmAndamento(clienteID) {
		return ErrEmAndamento
	}
	if s, err := c.Situacao(ctx, clienteID); err == nil && s.Situacao == SituacaoRodando && s.IniciadaEm != nil && c.d.Agora().Sub(*s.IniciadaEm) < prazoBuscaManual {
		return ErrEmAndamento
	}
	go func(id int64, nome string) {
		// a busca segue mesmo depois que a requisição termina
		bg, cancel := context.WithTimeout(context.Background(), prazoBuscaManual)
		defer cancel()
		if _, err := c.Executar(bg, id); err != nil && !errors.Is(err, ErrEmAndamento) {
			logrus.Warnf("coleta pedida: %s: %v", nome, err)
		}
	}(cl.ID, cl.Nome)
	return nil
}
