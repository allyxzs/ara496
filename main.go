// ARA 496 · Analista de Logs — ouça o que seus logs estão tentando dizer.
// Análise geral de logs locais (Apache/Nginx, syslog, JSON): picos, erros,
// IPs e linha do tempo. O arquivo nunca sai da máquina: só stdlib do Go,
// servidor apenas em 127.0.0.1:4960, nenhuma chamada de rede externa.
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"
)

const porta = 4960

const ajuda = `ARA 496 · Analista de Logs — ouça o que seus logs estão tentando dizer.

Uso:
  ara496 demo [--json]              analisa o log de exemplo embutido (determinístico)
  ara496 analise <arquivo> [--json] [--sensibilidade N]
                                    analisa um arquivo de log local (Apache/Nginx,
                                    syslog, JSON por linha ou linhas genéricas)
  ara496 grafico [arquivo.svg]      grava o gráfico SVG da demo (padrão: assets/grafico.svg)
  ara496 serve                      sobe a sala de escuta em http://127.0.0.1:4960
  ara496 help                       esta ajuda

Tudo roda na sua máquina: nenhum dado sai dela.
`

func imprimirJSON(v any) {
	dados, _ := json.MarshalIndent(v, "", "  ")
	fmt.Println(string(dados))
}

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		fmt.Print(ajuda)
		return
	}
	switch args[0] {
	case "help", "-h", "--help":
		fmt.Print(ajuda)
	case "demo":
		r := RelatorioDemo()
		if contem(args, "--json") {
			imprimirJSON(r)
		} else {
			fmt.Println("ARA 496 · Analista de Logs — demo (log embutido, 14/12/2026 09:00–09:59)")
			fmt.Print(r.ResumoTexto())
		}
	case "analise", "scan":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "uso: ara496 analise <arquivo> [--json] [--sensibilidade N]")
			os.Exit(2)
		}
		conteudo, err := os.ReadFile(args[1])
		if err != nil {
			fmt.Fprintln(os.Stderr, "não consegui ler o arquivo:", err)
			os.Exit(1)
		}
		sensibilidade := 2.0
		for i, a := range args {
			if a == "--sensibilidade" && i+1 < len(args) {
				if v, err := strconv.ParseFloat(strings.Replace(args[i+1], ",", ".", 1), 64); err == nil && v > 0 {
					sensibilidade = v
				}
			}
		}
		r := Analisar(string(conteudo), sensibilidade)
		if contem(args, "--json") {
			imprimirJSON(r)
		} else {
			fmt.Printf("ARA 496 · Analista de Logs — %s\n", args[1])
			fmt.Print(r.ResumoTexto())
		}
	case "grafico":
		destino := "assets/grafico.svg"
		if len(args) > 1 {
			destino = args[1]
		}
		if err := os.WriteFile(destino, []byte(GraficoSVG(RelatorioDemo())), 0o644); err != nil {
			fmt.Fprintln(os.Stderr, "não consegui gravar o gráfico:", err)
			os.Exit(1)
		}
		fmt.Println("gráfico gravado em", destino)
	case "serve":
		if err := Servir(); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	default:
		fmt.Fprintf(os.Stderr, "comando desconhecido: %s\n\n%s", args[0], ajuda)
		os.Exit(2)
	}
}

func contem(lista []string, alvo string) bool {
	for _, s := range lista {
		if s == alvo {
			return true
		}
	}
	return false
}
