package main

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
)

//go:embed web/index.html
var paginaInicial []byte

func responderJSON(w http.ResponseWriter, codigo int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(codigo)
	_ = json.NewEncoder(w).Encode(v)
}

func erroJSON(w http.ResponseWriter, codigo int, msg string) {
	responderJSON(w, codigo, map[string]string{"erro": msg})
}

// NovoServidor monta as rotas da sala de escuta (testável sem abrir porta).
func NovoServidor() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			erroJSON(w, http.StatusNotFound, "rota não encontrada")
			return
		}
		if r.Method != http.MethodGet {
			erroJSON(w, http.StatusMethodNotAllowed, "método não permitido")
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write(paginaInicial)
	})
	mux.HandleFunc("/api/saude", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			erroJSON(w, http.StatusMethodNotAllowed, "método não permitido")
			return
		}
		responderJSON(w, http.StatusOK, map[string]any{"ok": true, "agente": 496, "porta": porta})
	})
	mux.HandleFunc("/api/demo", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			erroJSON(w, http.StatusMethodNotAllowed, "método não permitido")
			return
		}
		responderJSON(w, http.StatusOK, RelatorioDemo())
	})
	mux.HandleFunc("/api/analise", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			erroJSON(w, http.StatusMethodNotAllowed, "use POST com {\"texto\": \"...\"}")
			return
		}
		corpo, err := io.ReadAll(io.LimitReader(r.Body, 20<<20))
		if err != nil {
			erroJSON(w, http.StatusBadRequest, "não consegui ler o corpo da requisição")
			return
		}
		var pedido struct {
			Texto         string  `json:"texto"`
			Sensibilidade float64 `json:"sensibilidade"`
		}
		if err := json.Unmarshal(corpo, &pedido); err != nil {
			erroJSON(w, http.StatusBadRequest, "JSON inválido: esperado {\"texto\": \"...\"}")
			return
		}
		if strings.TrimSpace(pedido.Texto) == "" {
			erroJSON(w, http.StatusBadRequest, "campo \"texto\" vazio: cole ou envie um log")
			return
		}
		sensibilidade := pedido.Sensibilidade
		if q := r.URL.Query().Get("sensibilidade"); q != "" {
			if v, err := strconv.ParseFloat(q, 64); err == nil && v > 0 {
				sensibilidade = v
			}
		}
		responderJSON(w, http.StatusOK, Analisar(pedido.Texto, sensibilidade))
	})
	return mux
}

// Servir sobe a interface apenas em 127.0.0.1 — nunca na rede.
func Servir() error {
	endereco := fmt.Sprintf("127.0.0.1:%d", porta)
	fmt.Printf("ARA 496 · sala de escuta em http://%s (Ctrl+C para sair)\n", endereco)
	return http.ListenAndServe(endereco, NovoServidor())
}
