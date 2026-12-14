package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func TestApache(t *testing.T) {
	e, ok := InterpretarLinha(`192.168.0.14 - - [14/Dec/2026:09:37:12 -0300] "GET /api/pedidos HTTP/1.1" 502 431 "-" "Mozilla/5.0"`)
	if !ok || e.Formato != "apache/nginx" || e.IP != "192.168.0.14" || e.Status != 502 || e.Caminho != "/api/pedidos" || !e.EhErro() {
		t.Fatalf("apache mal interpretado: %+v ok=%v", e, ok)
	}
	if !e.TemTempo || e.Tempo.Hour() != 9 || e.Tempo.Minute() != 37 {
		t.Fatalf("tempo apache errado: %+v", e.Tempo)
	}
}

func TestSyslog(t *testing.T) {
	e, ok := InterpretarLinha("Dec 14 09:37:40 servidor app[1204]: ERROR: fila cheia em 10.0.0.7")
	if !ok || e.Formato != "syslog" || e.Nivel != "erro" || e.IP != "10.0.0.7" || !e.EhErro() {
		t.Fatalf("syslog mal interpretado: %+v ok=%v", e, ok)
	}
	if e.Tempo.Year() != 2026 || e.Tempo.Month() != 12 || e.Tempo.Day() != 14 {
		t.Fatalf("syslog deveria usar ano fixo 2026: %v", e.Tempo)
	}
}

func TestJSON(t *testing.T) {
	e, ok := InterpretarLinha(`{"time":"2026-12-14T09:41:00-03:00","level":"warn","msg":"lento","ip":"10.0.0.7","path":"/login","status":200,"bytes":99}`)
	if !ok || e.Formato != "json" || e.Nivel != "aviso" || !e.EhAviso() || e.Bytes != 99 {
		t.Fatalf("json mal interpretado: %+v ok=%v", e, ok)
	}
}

func TestGenericoEIgnorada(t *testing.T) {
	e, ok := InterpretarLinha("2026-12-14 09:42:01 INFO servico subiu")
	if !ok || e.Nivel != "info" || !e.TemTempo {
		t.Fatalf("genérico mal interpretado: %+v ok=%v", e, ok)
	}
	if _, ok := InterpretarLinha("linha solta sem formato reconhecível"); ok {
		t.Fatal("linha solta deveria ser ignorada")
	}
	if _, ok := InterpretarLinha("   "); ok {
		t.Fatal("linha vazia deveria ser ignorada")
	}
}

func TestDemoDeterministicaEAncora(t *testing.T) {
	a, b := RelatorioDemo(), RelatorioDemo()
	if a.Total != b.Total || a.Erros != b.Erros || a.Pico != b.Pico || LogDemo() != LogDemo() {
		t.Fatal("demo não é determinística")
	}
	// valores-âncora conferidos (ver README)
	if a.Pico.Rotulo != "09:37" {
		t.Fatalf("pico deveria ser 09:37, foi %s (%d)", a.Pico.Rotulo, a.Pico.Total)
	}
	if a.Ignoradas != 1 {
		t.Fatalf("demo tem 1 linha ignorada, foi %d", a.Ignoradas)
	}
	if len(a.LinhaDoTempo) != 60 || a.UnidadeTempo != "minuto" {
		t.Fatalf("linha do tempo deveria ter 60 minutos, tem %d (%s)", len(a.LinhaDoTempo), a.UnidadeTempo)
	}
	if a.FatorPico < 2 {
		t.Fatalf("fator do pico deveria passar de 2, foi %.2f", a.FatorPico)
	}
	formatos := map[string]int{}
	for _, f := range a.Formatos {
		formatos[f.Chave] = f.Total
	}
	if formatos["syslog"] != 8 || formatos["json"] != 10 || formatos["apache/nginx"] == 0 {
		t.Fatalf("formatos da demo inesperados: %v", formatos)
	}
	t.Logf("âncora demo: total=%d interpretadas=%d erros=%d taxa=%.2f pico=%s/%d media=%.2f fator=%.2f ip=%s caminho=%s bytes=%d",
		a.Total, a.Interpretadas, a.Erros, a.TaxaErro, a.Pico.Rotulo, a.Pico.Total, a.MediaPorBalde, a.FatorPico, a.IPMaisAtivo, a.CaminhoMaisVisto, a.BytesTotal)
}

func TestSensibilidadeDePico(t *testing.T) {
	branda := Analisar(LogDemo(), 1.2)
	dura := Analisar(LogDemo(), 4)
	if len(branda.Picos) <= len(dura.Picos) {
		t.Fatalf("sensibilidade menor deveria achar mais picos: %d vs %d", len(branda.Picos), len(dura.Picos))
	}
}

func TestLinhaDoTempoPorHora(t *testing.T) {
	log := "2026-12-14 08:10:00 INFO a\n2026-12-14 20:10:00 ERROR b\n2026-12-14 20:40:00 INFO c\n"
	r := Analisar(log, 2)
	if r.UnidadeTempo != "hora" || r.Pico.Total != 2 || r.Erros != 1 {
		t.Fatalf("balde por hora errado: %+v", r)
	}
}

func TestGraficoConfereComArquivo(t *testing.T) {
	gerado := GraficoSVG(RelatorioDemo())
	if gerado != GraficoSVG(RelatorioDemo()) {
		t.Fatal("gráfico não é determinístico")
	}
	if !strings.Contains(gerado, "pico 09:37") {
		t.Fatal("gráfico deveria marcar o pico das 09:37")
	}
	if dados, err := os.ReadFile("assets/grafico.svg"); err == nil {
		if string(dados) != gerado {
			t.Fatal("assets/grafico.svg difere do gráfico gerado pelo código (rode: go run . grafico)")
		}
	}
}

func TestServidorRotas(t *testing.T) {
	srv := NovoServidor()
	casos := []struct {
		metodo, rota, corpo string
		esperado            int
	}{
		{"GET", "/", "", 200},
		{"GET", "/api/saude", "", 200},
		{"GET", "/api/demo", "", 200},
		{"GET", "/nao-existe", "", 404},
		{"POST", "/api/demo", "{}", 405},
		{"GET", "/api/analise", "", 405},
		{"POST", "/api/analise", "{quebrado", 400},
		{"POST", "/api/analise", `{"texto":"  "}`, 400},
		{"POST", "/api/analise", `{"texto":"2026-12-14 09:00:00 ERROR caiu"}`, 200},
	}
	for _, c := range casos {
		req := httptest.NewRequest(c.metodo, c.rota, bytes.NewBufferString(c.corpo))
		rec := httptest.NewRecorder()
		srv.ServeHTTP(rec, req)
		if rec.Code != c.esperado {
			t.Errorf("%s %s: esperado %d, veio %d", c.metodo, c.rota, c.esperado, rec.Code)
		}
	}
	// página inicial é a sala de escuta, sem CDN
	req := httptest.NewRequest("GET", "/", nil)
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	pagina := rec.Body.String()
	if !strings.Contains(pagina, "sala de escuta") || strings.Contains(pagina, "http://cdn") || strings.Contains(pagina, "https://cdn") {
		t.Fatal("página inicial inesperada ou com CDN externo")
	}
	// /api/demo devolve JSON com o pico âncora
	req = httptest.NewRequest("GET", "/api/demo", nil)
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	var r Relatorio
	if err := json.Unmarshal(rec.Body.Bytes(), &r); err != nil || r.Pico.Rotulo != "09:37" {
		t.Fatalf("/api/demo inesperado: err=%v pico=%+v", err, r.Pico)
	}
	if rec.Header().Get("Content-Type") == "" {
		t.Fatal("resposta sem Content-Type")
	}
	_ = http.StatusOK
}
