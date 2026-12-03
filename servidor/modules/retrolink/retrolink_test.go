package retrolink

import (
	"bytes"
	"context"
	"errors"
	"testing"
	"time"

	"analisefrota/common/cripto"
	"analisefrota/modules/retrolink/retrolink_repo"
)

// repoFalso guarda os links na memória, com as mesmas regras do SQL
type repoFalso struct{ links []retrolink_repo.LinkRow_t }

func (r *repoFalso) Criar(_ context.Context, row retrolink_repo.LinkRow_t) (retrolink_repo.LinkRow_t, error) {
	row.ID = int64(len(r.links) + 1)
	row.CriadoEm = time.Now()
	r.links = append(r.links, row)
	return row, nil
}

func (r *repoFalso) Listar(_ context.Context, clienteID int64) ([]retrolink_repo.LinkRow_t, error) {
	var out []retrolink_repo.LinkRow_t
	for _, l := range r.links {
		if l.ClienteID == clienteID {
			out = append(out, l)
		}
	}
	return out, nil
}

func (r *repoFalso) Revogar(_ context.Context, clienteID, id int64, agora time.Time) error {
	for i := range r.links {
		if r.links[i].ClienteID == clienteID && r.links[i].ID == id {
			if r.links[i].RevogadoEm == nil {
				r.links[i].RevogadoEm = &agora
			}
			return nil
		}
	}
	return retrolink_repo.ErrNaoEncontrado
}

func (r *repoFalso) Abrir(_ context.Context, hash []byte, agora time.Time) (retrolink_repo.LinkRow_t, error) {
	for i := range r.links {
		l := &r.links[i]
		if bytes.Equal(l.TokenHash, hash) && l.RevogadoEm == nil && l.ExpiraEm.After(agora) {
			l.Acessos++
			l.UltimoAcesso = &agora
			return *l, nil
		}
	}
	return retrolink_repo.LinkRow_t{}, retrolink_repo.ErrNaoEncontrado
}

func TestLinkDaRetrospectiva(t *testing.T) {
	ctx := context.Background()
	agora := time.Date(2026, 12, 2, 12, 0, 0, 0, time.UTC)
	repo := &repoFalso{}
	s := NewRetrolinkCom(repo, func() time.Time { return agora })

	meta := 15.0
	l, err := s.Criar(ctx, Novo_t{ClienteID: 7, Periodo: "2026-11", ComNomes: false, MetaMotor: &meta, UsuarioID: 3})
	if err != nil {
		t.Fatal(err)
	}
	if len(l.Token) != 43 || l.Caminho != "/retrospectiva/"+l.Token || !l.Ativo {
		t.Fatalf("link criado: %+v", l)
	}
	if !l.ExpiraEm.Equal(agora.Add(DiasPadrao * 24 * time.Hour)) {
		t.Errorf("validade padrão: %v", l.ExpiraEm)
	}
	if bytes.Contains(repo.links[0].TokenHash, []byte(l.Token)) || !bytes.Equal(repo.links[0].TokenHash, cripto.HashToken(l.Token)) {
		t.Error("o banco deve guardar só o hash do token")
	}

	// a lista não devolve o token
	lista, _ := s.Listar(ctx, 7)
	if len(lista) != 1 || lista[0].Token != "" || lista[0].Caminho != "" {
		t.Errorf("lista: %+v", lista)
	}

	// abrir conta o acesso e devolve as escolhas do link
	a, err := s.Abrir(ctx, l.Token)
	if err != nil || a.ClienteID != 7 || a.Periodo != "2026-11" || a.ComNomes || a.Acessos != 1 || *a.MetaMotor != 15 {
		t.Fatalf("abrir: %+v %v", a, err)
	}

	// token estranho ou de outro link não abre
	for _, tk := range []string{"", "curto", l.Token[:42] + "!", "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA"} {
		if _, err := s.Abrir(ctx, tk); !errors.Is(err, ErrLinkInvalido) {
			t.Errorf("token %q: %v", tk, err)
		}
	}

	// revogar só o do próprio cliente; depois de revogado não abre
	if err := s.Revogar(ctx, 8, l.ID); !errors.Is(err, ErrNaoEncontr) {
		t.Errorf("revogar de outro cliente: %v", err)
	}
	if err := s.Revogar(ctx, 7, l.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Abrir(ctx, l.Token); !errors.Is(err, ErrLinkInvalido) {
		t.Errorf("link revogado abriu: %v", err)
	}
	lista, _ = s.Listar(ctx, 7)
	if lista[0].Ativo {
		t.Error("link revogado aparece ativo")
	}

	// vencido não abre
	l2, _ := s.Criar(ctx, Novo_t{ClienteID: 7, Periodo: "2026-T3", Dias: 7, ComNomes: true})
	agora = agora.Add(8 * 24 * time.Hour)
	if _, err := s.Abrir(ctx, l2.Token); !errors.Is(err, ErrLinkInvalido) {
		t.Errorf("link vencido abriu: %v", err)
	}
}

func TestLinkComEscolhaInvalida(t *testing.T) {
	agora := time.Date(2026, 12, 2, 12, 0, 0, 0, time.UTC)
	s := NewRetrolinkCom(&repoFalso{}, func() time.Time { return agora })
	casos := []struct {
		n   Novo_t
		err error
	}{
		{Novo_t{ClienteID: 1, Periodo: ""}, ErrPeriodo},
		{Novo_t{ClienteID: 1, Periodo: "2026-13"}, ErrPeriodo},
		{Novo_t{ClienteID: 1, Periodo: "2026-T5"}, ErrPeriodo},
		{Novo_t{ClienteID: 1, Periodo: "2026-S3"}, ErrPeriodo},
		{Novo_t{ClienteID: 1, Periodo: "nov"}, ErrPeriodo},
		{Novo_t{ClienteID: 1, Periodo: "2026-11", Dias: 91}, ErrDias},
		{Novo_t{ClienteID: 1, Periodo: "2026-11", Dias: -1}, ErrDias},
	}
	for _, c := range casos {
		if _, err := s.Criar(context.Background(), c.n); !errors.Is(err, c.err) {
			t.Errorf("%+v: esperava %v, veio %v", c.n, c.err, err)
		}
	}
}

func TestLinkGuardaTelasEExtras(t *testing.T) {
	ctx := context.Background()
	agora := time.Date(2026, 12, 2, 12, 0, 0, 0, time.UTC)
	s := NewRetrolinkCom(&repoFalso{}, func() time.Time { return agora })
	l, err := s.Criar(ctx, Novo_t{ClienteID: 1, Periodo: "2026-11", Telas: []string{"nota", "projeto"}, Extras: `{"projeto":{"kmlBase":2.4}}`})
	if err != nil {
		t.Fatal(err)
	}
	a, err := s.Abrir(ctx, l.Token)
	if err != nil {
		t.Fatal(err)
	}
	if len(a.Telas) != 2 || a.Telas[0] != "nota" || a.Telas[1] != "projeto" || a.Extras != `{"projeto":{"kmlBase":2.4}}` {
		t.Errorf("telas e extras: %+v %q", a.Telas, a.Extras)
	}
	// sem escolher: todas as telas (lista vazia) e nada do painel
	l2, _ := s.Criar(ctx, Novo_t{ClienteID: 1, Periodo: "2026-11"})
	if a2, _ := s.Abrir(ctx, l2.Token); len(a2.Telas) != 0 || a2.Extras != "" {
		t.Errorf("link sem escolha: %+v %q", a2.Telas, a2.Extras)
	}
	if _, err := s.Criar(ctx, Novo_t{ClienteID: 1, Periodo: "2026-11", Telas: []string{}}); !errors.Is(err, ErrTelas) {
		t.Errorf("nenhuma tela: esperava ErrTelas, veio %v", err)
	}
	grande := make([]byte, ExtrasMax+1)
	if _, err := s.Criar(ctx, Novo_t{ClienteID: 1, Periodo: "2026-11", Extras: string(grande)}); !errors.Is(err, ErrExtras) {
		t.Errorf("extras grande demais: esperava ErrExtras, veio %v", err)
	}
}
