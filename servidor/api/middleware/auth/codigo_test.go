package auth

import (
	"errors"
	"net/http"
	"testing"

	"analisefrota/modules/usuario"
)

// O pedido de código responde igual para e-mail cadastrado, desconhecido, desativado ou fora do domínio
func TestPedidoDeCodigoNaoRevelaQuemTemConta(t *testing.T) {
	for _, err := range []error{usuario.ErrNaoEncontrado, usuario.ErrInativo, usuario.ErrDominio} {
		r := respostaSemCodigo(err)
		if r == nil || r.Status != http.StatusOK || r.Erro != "" {
			t.Fatalf("%v: esperava a resposta de código enviado, veio %+v", err, r)
		}
	}
	if r := respostaSemCodigo(usuario.ErrAguarde); r == nil || r.Status != http.StatusTooManyRequests {
		t.Fatalf("ErrAguarde: esperava 429, veio %+v", r)
	}
	if r := respostaSemCodigo(errors.New("banco fora")); r == nil || r.Status != http.StatusInternalServerError {
		t.Fatalf("erro inesperado: esperava 500, veio %+v", r)
	}
	if respostaSemCodigo(nil) != nil {
		t.Fatal("código gerado deve seguir para o e-mail")
	}
}
