package web

import (
	"strings"
	"testing"
)

func TestRetrospectivaHTML(t *testing.T) {
	tpl := []byte(`<title>Retrospectiva Gobrax</title><script>const DATA = /*RETRO_DATA_START*/{"fict":true}/*RETRO_DATA_END*/;</script>`)
	dados := map[string]any{"fict": false, "cliente": `Frota </script><b>"X"`}
	pg, err := RetrospectivaHTML(tpl, dados, `Frota </script><b>"X"`, "Novembro", 2026)
	if err != nil {
		t.Fatal(err)
	}
	s := string(pg)
	if !strings.HasPrefix(s, "<!doctype html>") || !strings.Contains(s, `<meta charset="utf-8">`) || !strings.Contains(s, `name="robots" content="noindex`) {
		t.Errorf("cabeçalho: %s", s[:200])
	}
	if strings.Contains(s, `"fict":true`) || !strings.Contains(s, `"fict":false`) {
		t.Error("o bloco de dados não foi trocado")
	}
	// nada do nome do cliente pode fechar o <script> nem virar HTML
	if strings.Count(s, "</script>") != 1 || strings.Contains(s, "<b>") {
		t.Errorf("escape: %s", s)
	}
	if !strings.Contains(s, "<title>Retrospectiva Frota &lt;/script&gt;&lt;b&gt;&#34;X&#34; · Novembro 2026</title>") {
		t.Errorf("título: %s", s)
	}
}
