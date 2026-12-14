package main

import (
	"encoding/json"
	"fmt"
	"math"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

// Entrada é uma linha de log interpretada.
type Entrada struct {
	Tempo    time.Time
	TemTempo bool
	IP       string
	Metodo   string
	Caminho  string
	Status   int
	Bytes    int64
	Nivel    string
	Mensagem string
	Formato  string
}

func (e Entrada) EhErro() bool {
	if e.Status >= 500 {
		return true
	}
	switch e.Nivel {
	case "erro", "critico", "fatal":
		return true
	}
	return false
}

func (e Entrada) EhAviso() bool {
	if e.Status >= 400 && e.Status < 500 {
		return true
	}
	return e.Nivel == "aviso"
}

type Contagem struct {
	Chave string `json:"chave"`
	Total int    `json:"total"`
}

type Ponto struct {
	Rotulo string `json:"rotulo"`
	Total  int    `json:"total"`
	Erros  int    `json:"erros"`
}

type Relatorio struct {
	Total            int        `json:"total_linhas"`
	Interpretadas    int        `json:"interpretadas"`
	Ignoradas        int        `json:"ignoradas"`
	Erros            int        `json:"erros"`
	Avisos           int        `json:"avisos"`
	TaxaErro         float64    `json:"taxa_erro_percentual"`
	BytesTotal       int64      `json:"bytes_total"`
	Formatos         []Contagem `json:"formatos"`
	TopIPs           []Contagem `json:"top_ips"`
	TopCaminhos      []Contagem `json:"top_caminhos"`
	Status           []Contagem `json:"status"`
	Metodos          []Contagem `json:"metodos"`
	Niveis           []Contagem `json:"niveis"`
	PrimeiroEvento   string     `json:"primeiro_evento"`
	UltimoEvento     string     `json:"ultimo_evento"`
	UnidadeTempo     string     `json:"unidade_tempo"`
	LinhaDoTempo     []Ponto    `json:"linha_do_tempo"`
	Pico             Ponto      `json:"pico"`
	MediaPorBalde    float64    `json:"media_por_balde"`
	FatorPico        float64    `json:"fator_pico"`
	Picos            []Ponto    `json:"picos"`
	IPMaisAtivo      string     `json:"ip_mais_ativo"`
	CaminhoMaisVisto string     `json:"caminho_mais_visto"`
}

var (
	reApache = regexp.MustCompile(`^(\S+) \S+ \S+ \[([^\]]+)\] "([A-Z]+) ([^"\s]+)(?: [^"]*)?" (\d{3}) (\S+)`)
	reSyslog = regexp.MustCompile(`^([A-Z][a-z]{2})\s+(\d{1,2}) (\d{2}:\d{2}:\d{2}) (\S+) ([^:\[]+)(?:\[\d+\])?: (.*)$`)
	reISO    = regexp.MustCompile(`^(\d{4}-\d{2}-\d{2}[T ]\d{2}:\d{2}:\d{2}(?:\.\d+)?(?:Z|[+-]\d{2}:?\d{2})?)\s+(.*)$`)
	reIP     = regexp.MustCompile(`\b(?:\d{1,3}\.){3}\d{1,3}\b`)
	reNivel  = regexp.MustCompile(`(?i)\b(FATAL|CRITICAL|CRIT|ERROR|ERRO|ERR|WARN|WARNING|AVISO|INFO|DEBUG)\b`)
)

func normalizarNivel(s string) string {
	switch strings.ToUpper(strings.TrimSpace(s)) {
	case "FATAL":
		return "fatal"
	case "CRITICAL", "CRIT", "ALERT", "EMERG":
		return "critico"
	case "ERROR", "ERRO", "ERR":
		return "erro"
	case "WARN", "WARNING", "AVISO":
		return "aviso"
	case "INFO", "INFORMATION", "NOTICE":
		return "info"
	case "DEBUG", "TRACE":
		return "debug"
	}
	return strings.ToLower(strings.TrimSpace(s))
}

func nivelDaMensagem(msg string) string {
	m := reNivel.FindString(msg)
	if m == "" {
		baixo := strings.ToLower(msg)
		for _, p := range []string{"failed", "failure", "falhou", "panic"} {
			if strings.Contains(baixo, p) {
				return "erro"
			}
		}
		return "info"
	}
	return normalizarNivel(m)
}

func textoDoMapa(m map[string]any, chaves ...string) string {
	for _, c := range chaves {
		if v, ok := m[c]; ok {
			switch t := v.(type) {
			case string:
				if t != "" {
					return t
				}
			case float64:
				return strconv.FormatInt(int64(t), 10)
			}
		}
	}
	return ""
}

func numeroDoMapa(m map[string]any, chaves ...string) int64 {
	for _, c := range chaves {
		if v, ok := m[c]; ok {
			switch t := v.(type) {
			case float64:
				return int64(t)
			case string:
				if n, err := strconv.ParseInt(t, 10, 64); err == nil {
					return n
				}
			}
		}
	}
	return 0
}

var layoutsTempo = []string{
	time.RFC3339Nano, time.RFC3339, "2006-01-02 15:04:05", "2006-01-02T15:04:05",
	"02/Jan/2006:15:04:05 -0700", "2006/01/02 15:04:05",
}

// normalizarTempo guarda o horário como escrito no log (relógio de parede),
// sem converter fuso: assim Apache (-0300), syslog (sem fuso) e JSON se
// alinham na mesma linha do tempo, em qualquer máquina.
func normalizarTempo(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), t.Hour(), t.Minute(), t.Second(), 0, time.UTC)
}

func interpretarTempo(s string) (time.Time, bool) {
	for _, l := range layoutsTempo {
		if t, err := time.Parse(l, s); err == nil {
			return normalizarTempo(t), true
		}
	}
	// epoch em segundos ou milissegundos
	if n, err := strconv.ParseInt(s, 10, 64); err == nil && n > 1000000000 {
		if n > 100000000000 {
			return time.UnixMilli(n).UTC(), true
		}
		return time.Unix(n, 0).UTC(), true
	}
	return time.Time{}, false
}

// InterpretarLinha reconhece Apache/Nginx (combined/common), syslog BSD,
// JSON por linha e linhas genéricas com timestamp ISO / nível / IP.
func InterpretarLinha(linha string) (Entrada, bool) {
	linha = strings.TrimSpace(linha)
	if linha == "" {
		return Entrada{}, false
	}
	// JSON por linha
	if strings.HasPrefix(linha, "{") {
		var m map[string]any
		if err := json.Unmarshal([]byte(linha), &m); err == nil {
			e := Entrada{Formato: "json"}
			e.IP = textoDoMapa(m, "ip", "remote_addr", "client", "client_ip", "host")
			e.Metodo = textoDoMapa(m, "method", "metodo", "request_method")
			e.Caminho = textoDoMapa(m, "path", "url", "caminho", "uri", "request_uri")
			e.Status = int(numeroDoMapa(m, "status", "status_code", "codigo"))
			e.Bytes = numeroDoMapa(m, "bytes", "size", "body_bytes_sent", "tamanho")
			e.Nivel = normalizarNivel(textoDoMapa(m, "level", "nivel", "severity", "lvl"))
			e.Mensagem = textoDoMapa(m, "msg", "message", "mensagem", "event")
			if e.Nivel == "" && e.Mensagem != "" {
				e.Nivel = nivelDaMensagem(e.Mensagem)
			}
			if ts := textoDoMapa(m, "time", "timestamp", "ts", "@timestamp", "data"); ts != "" {
				e.Tempo, e.TemTempo = interpretarTempo(ts)
			}
			if e.Status >= 500 && (e.Nivel == "" || e.Nivel == "info") {
				e.Nivel = "erro"
			}
			return e, true
		}
	}
	// Apache / Nginx
	if m := reApache.FindStringSubmatch(linha); m != nil {
		e := Entrada{Formato: "apache/nginx", IP: m[1], Metodo: m[3], Caminho: m[4]}
		e.Tempo, e.TemTempo = interpretarTempo(m[2])
		e.Status, _ = strconv.Atoi(m[5])
		if m[6] != "-" {
			e.Bytes, _ = strconv.ParseInt(m[6], 10, 64)
		}
		switch {
		case e.Status >= 500:
			e.Nivel = "erro"
		case e.Status >= 400:
			e.Nivel = "aviso"
		default:
			e.Nivel = "info"
		}
		return e, true
	}
	// Syslog BSD — ano fixo 2026 para a análise ser determinística
	// (o formato clássico não traz o ano).
	if m := reSyslog.FindStringSubmatch(linha); m != nil {
		e := Entrada{Formato: "syslog", Mensagem: m[6]}
		if t, err := time.Parse("2006 Jan 2 15:04:05", "2026 "+m[1]+" "+m[2]+" "+m[3]); err == nil {
			e.Tempo, e.TemTempo = t, true
		}
		e.Nivel = nivelDaMensagem(m[6])
		e.IP = reIP.FindString(m[6])
		return e, true
	}
	// Linha genérica com timestamp ISO
	if m := reISO.FindStringSubmatch(linha); m != nil {
		e := Entrada{Formato: "generico", Mensagem: m[2]}
		e.Tempo, e.TemTempo = interpretarTempo(m[1])
		e.Nivel = nivelDaMensagem(m[2])
		e.IP = reIP.FindString(m[2])
		return e, true
	}
	// Último recurso: nível ou IP reconhecível
	if reNivel.MatchString(linha) || reIP.MatchString(linha) {
		return Entrada{Formato: "generico", Mensagem: linha, Nivel: nivelDaMensagem(linha), IP: reIP.FindString(linha)}, true
	}
	return Entrada{}, false
}

func ordenarContagens(m map[string]int, limite int) []Contagem {
	out := make([]Contagem, 0, len(m))
	for k, v := range m {
		out = append(out, Contagem{k, v})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Total != out[j].Total {
			return out[i].Total > out[j].Total
		}
		return out[i].Chave < out[j].Chave
	})
	if limite > 0 && len(out) > limite {
		out = out[:limite]
	}
	if out == nil {
		out = []Contagem{}
	}
	return out
}

func arredondar(v float64, casas int) float64 {
	p := math.Pow(10, float64(casas))
	return math.Round(v*p) / p
}

// Analisar resume um texto de log inteiro. Sensibilidade é o múltiplo da
// média a partir do qual um balde da linha do tempo conta como pico.
func Analisar(texto string, sensibilidade float64) Relatorio {
	if sensibilidade <= 0 {
		sensibilidade = 2
	}
	var entradas []Entrada
	total, ignoradas := 0, 0
	for _, linha := range strings.Split(texto, "\n") {
		if strings.TrimSpace(linha) == "" {
			continue
		}
		total++
		if e, ok := InterpretarLinha(linha); ok {
			entradas = append(entradas, e)
		} else {
			ignoradas++
		}
	}
	r := Relatorio{Total: total, Interpretadas: len(entradas), Ignoradas: ignoradas,
		Formatos: []Contagem{}, TopIPs: []Contagem{}, TopCaminhos: []Contagem{},
		Status: []Contagem{}, Metodos: []Contagem{}, Niveis: []Contagem{},
		LinhaDoTempo: []Ponto{}, Picos: []Ponto{}}
	formatos := map[string]int{}
	ips := map[string]int{}
	caminhos := map[string]int{}
	status := map[string]int{}
	metodos := map[string]int{}
	niveis := map[string]int{}
	var primeiro, ultimo time.Time
	for _, e := range entradas {
		formatos[e.Formato]++
		if e.IP != "" {
			ips[e.IP]++
		}
		if e.Caminho != "" {
			caminhos[e.Caminho]++
		}
		if e.Status > 0 {
			status[strconv.Itoa(e.Status)]++
		}
		if e.Metodo != "" {
			metodos[e.Metodo]++
		}
		if e.Nivel != "" {
			niveis[e.Nivel]++
		}
		if e.EhErro() {
			r.Erros++
		}
		if e.EhAviso() {
			r.Avisos++
		}
		r.BytesTotal += e.Bytes
		if e.TemTempo {
			if primeiro.IsZero() || e.Tempo.Before(primeiro) {
				primeiro = e.Tempo
			}
			if ultimo.IsZero() || e.Tempo.After(ultimo) {
				ultimo = e.Tempo
			}
		}
	}
	if r.Interpretadas > 0 {
		r.TaxaErro = arredondar(100*float64(r.Erros)/float64(r.Interpretadas), 2)
	}
	r.Formatos = ordenarContagens(formatos, 0)
	r.TopIPs = ordenarContagens(ips, 10)
	r.TopCaminhos = ordenarContagens(caminhos, 10)
	r.Status = ordenarContagens(status, 0)
	r.Metodos = ordenarContagens(metodos, 0)
	r.Niveis = ordenarContagens(niveis, 0)
	if len(r.TopIPs) > 0 {
		r.IPMaisAtivo = r.TopIPs[0].Chave
	}
	if len(r.TopCaminhos) > 0 {
		r.CaminhoMaisVisto = r.TopCaminhos[0].Chave
	}
	if !primeiro.IsZero() {
		r.PrimeiroEvento = primeiro.Format("2006-01-02 15:04:05")
		r.UltimoEvento = ultimo.Format("2006-01-02 15:04:05")
		r.LinhaDoTempo, r.UnidadeTempo = linhaDoTempo(entradas, primeiro, ultimo)
	}
	if len(r.LinhaDoTempo) > 0 {
		soma := 0
		for _, p := range r.LinhaDoTempo {
			soma += p.Total
			if p.Total > r.Pico.Total {
				r.Pico = p
			}
		}
		r.MediaPorBalde = arredondar(float64(soma)/float64(len(r.LinhaDoTempo)), 2)
		if r.MediaPorBalde > 0 {
			r.FatorPico = arredondar(float64(r.Pico.Total)/r.MediaPorBalde, 2)
		}
		limiar := sensibilidade * r.MediaPorBalde
		for _, p := range r.LinhaDoTempo {
			if float64(p.Total) >= limiar && p.Total > 0 {
				r.Picos = append(r.Picos, p)
			}
		}
	}
	return r
}

func linhaDoTempo(entradas []Entrada, primeiro, ultimo time.Time) ([]Ponto, string) {
	span := ultimo.Sub(primeiro)
	unidade := "minuto"
	passo := time.Minute
	formato := "15:04"
	truncar := func(t time.Time) time.Time {
		return time.Date(t.Year(), t.Month(), t.Day(), t.Hour(), t.Minute(), 0, 0, t.Location())
	}
	if span > 6*time.Hour {
		unidade, passo, formato = "hora", time.Hour, "02/01 15h"
		truncar = func(t time.Time) time.Time {
			return time.Date(t.Year(), t.Month(), t.Day(), t.Hour(), 0, 0, 0, t.Location())
		}
	}
	inicio, fim := truncar(primeiro), truncar(ultimo)
	n := int(fim.Sub(inicio)/passo) + 1
	if n > 720 { // teto de segurança para logs muito longos
		n = 720
	}
	pontos := make([]Ponto, n)
	for i := range pontos {
		pontos[i].Rotulo = inicio.Add(time.Duration(i) * passo).Format(formato)
	}
	for _, e := range entradas {
		if !e.TemTempo {
			continue
		}
		idx := int(truncar(e.Tempo).Sub(inicio) / passo)
		if idx < 0 || idx >= n {
			continue
		}
		pontos[idx].Total++
		if e.EhErro() {
			pontos[idx].Erros++
		}
	}
	return pontos, unidade
}

// ResumoTexto é a saída legível da CLI.
func (r Relatorio) ResumoTexto() string {
	var b strings.Builder
	fmt.Fprintf(&b, "Linhas: %d (interpretadas %d, ignoradas %d)\n", r.Total, r.Interpretadas, r.Ignoradas)
	fmt.Fprintf(&b, "Erros: %d (%.2f%%) · Avisos: %d · Bytes servidos: %d\n", r.Erros, r.TaxaErro, r.Avisos, r.BytesTotal)
	if r.PrimeiroEvento != "" {
		fmt.Fprintf(&b, "Janela: %s → %s (balde: %s)\n", r.PrimeiroEvento, r.UltimoEvento, r.UnidadeTempo)
		fmt.Fprintf(&b, "Pico: %s com %d eventos (média %.2f, fator %.2fx)\n", r.Pico.Rotulo, r.Pico.Total, r.MediaPorBalde, r.FatorPico)
	}
	if len(r.Picos) > 0 {
		partes := make([]string, len(r.Picos))
		for i, p := range r.Picos {
			partes[i] = fmt.Sprintf("%s=%d", p.Rotulo, p.Total)
		}
		fmt.Fprintf(&b, "Picos detectados: %s\n", strings.Join(partes, ", "))
	}
	escrever := func(titulo string, lista []Contagem) {
		if len(lista) == 0 {
			return
		}
		partes := make([]string, len(lista))
		for i, c := range lista {
			partes[i] = fmt.Sprintf("%s=%d", c.Chave, c.Total)
		}
		fmt.Fprintf(&b, "%s: %s\n", titulo, strings.Join(partes, ", "))
	}
	escrever("Formatos", r.Formatos)
	escrever("Top IPs", r.TopIPs)
	escrever("Top caminhos", r.TopCaminhos)
	escrever("Status", r.Status)
	escrever("Métodos", r.Metodos)
	escrever("Níveis", r.Niveis)
	return b.String()
}
