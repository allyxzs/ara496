package main

import (
	"fmt"
	"strings"
)

func escaparSVG(s string) string {
	r := strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;")
	return r.Replace(s)
}

// GraficoSVG desenha a forma de onda do tráfego (tela de fósforo verde do
// osciloscópio) com as barras de erro em âmbar. Determinístico: a mesma
// análise gera os mesmos bytes, conferidos em teste contra assets/grafico.svg.
func GraficoSVG(r Relatorio) string {
	const largura, altura = 820, 460
	const x0, y0, x1, y1 = 70, 90, 780, 360
	maximo := 1
	for _, p := range r.LinhaDoTempo {
		if p.Total > maximo {
			maximo = p.Total
		}
	}
	px := func(i int) float64 {
		if len(r.LinhaDoTempo) <= 1 {
			return x0
		}
		return x0 + float64(i)*(x1-x0)/float64(len(r.LinhaDoTempo)-1)
	}
	py := func(v int) float64 {
		return y1 - float64(v)/float64(maximo)*(y1-y0)
	}
	var b strings.Builder
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d">`+"\n", largura, altura, largura, altura)
	b.WriteString(`<rect width="820" height="460" fill="#101410"/>` + "\n")
	b.WriteString(`<rect x="46" y="66" width="758" height="318" rx="26" fill="#0a1a0e" stroke="#3d4a3a" stroke-width="3"/>` + "\n")
	// grade do osciloscópio
	for i := 0; i <= 8; i++ {
		x := x0 + float64(i)*(x1-x0)/8
		fmt.Fprintf(&b, `<line x1="%.1f" y1="%d" x2="%.1f" y2="%d" stroke="#1d3a24" stroke-width="1"/>`+"\n", x, y0, x, y1)
	}
	for i := 0; i <= 4; i++ {
		y := y0 + float64(i)*(y1-y0)/4
		fmt.Fprintf(&b, `<line x1="%d" y1="%.1f" x2="%d" y2="%.1f" stroke="#1d3a24" stroke-width="1"/>`+"\n", x0, y, x1, y)
	}
	// barras de erro
	largBarra := 6.0
	if len(r.LinhaDoTempo) > 0 {
		largBarra = (x1 - x0) / float64(len(r.LinhaDoTempo)) * 0.7
	}
	for i, p := range r.LinhaDoTempo {
		if p.Erros == 0 {
			continue
		}
		fmt.Fprintf(&b, `<rect x="%.1f" y="%.1f" width="%.1f" height="%.1f" fill="#e8a33d" opacity="0.85"/>`+"\n",
			px(i)-largBarra/2, py(p.Erros), largBarra, float64(y1)-py(p.Erros))
	}
	// forma de onda
	var pontos []string
	for i, p := range r.LinhaDoTempo {
		pontos = append(pontos, fmt.Sprintf("%.1f,%.1f", px(i), py(p.Total)))
	}
	fmt.Fprintf(&b, `<polyline fill="none" stroke="#57ff8a" stroke-width="2.5" points="%s"/>`+"\n", strings.Join(pontos, " "))
	// marcador do pico
	for i, p := range r.LinhaDoTempo {
		if p.Rotulo == r.Pico.Rotulo && p.Total == r.Pico.Total {
			fmt.Fprintf(&b, `<circle cx="%.1f" cy="%.1f" r="5" fill="none" stroke="#ffd75e" stroke-width="2"/>`+"\n", px(i), py(p.Total))
			fmt.Fprintf(&b, `<text x="%.1f" y="%.1f" fill="#ffd75e" font-family="monospace" font-size="13" text-anchor="middle">pico %s · %d</text>`+"\n",
				px(i), py(p.Total)-14, escaparSVG(p.Rotulo), p.Total)
			break
		}
	}
	// eixo de tempo: primeiro, meio, último
	if len(r.LinhaDoTempo) > 0 {
		for _, i := range []int{0, len(r.LinhaDoTempo) / 2, len(r.LinhaDoTempo) - 1} {
			fmt.Fprintf(&b, `<text x="%.1f" y="382" fill="#8fae94" font-family="monospace" font-size="12" text-anchor="middle">%s</text>`+"\n",
				px(i), escaparSVG(r.LinhaDoTempo[i].Rotulo))
		}
	}
	b.WriteString(`<text x="46" y="40" fill="#e8f2e4" font-family="monospace" font-size="22" font-weight="bold">ARA 496 · Analista de Logs</text>` + "\n")
	fmt.Fprintf(&b, `<text x="46" y="62" fill="#8fae94" font-family="monospace" font-size="13">forma de onda do tráfego por %s · barras âmbar = erros</text>`+"\n", escaparSVG(r.UnidadeTempo))
	fmt.Fprintf(&b, `<text x="46" y="422" fill="#cfe3cf" font-family="monospace" font-size="14">%d linhas · %d erros (%.2f%%) · pico %s com %d (%.2fx a média)</text>`+"\n",
		r.Interpretadas, r.Erros, r.TaxaErro, escaparSVG(r.Pico.Rotulo), r.Pico.Total, r.FatorPico)
	fmt.Fprintf(&b, `<text x="46" y="444" fill="#8fae94" font-family="monospace" font-size="12">IP mais ativo %s · caminho mais visto %s · análise 100%% local</text>`+"\n",
		escaparSVG(r.IPMaisAtivo), escaparSVG(r.CaminhoMaisVisto))
	b.WriteString("</svg>\n")
	return b.String()
}
