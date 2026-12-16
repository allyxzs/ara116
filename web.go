package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

const porta = 1160

func escreverJSON(w http.ResponseWriter, status int, corpo any) {
	w.Header().Set("content-type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(corpo)
}

// novoMux monta as rotas. Nenhum handler registra a senha recebida.
func novoMux() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("content-type", "text/html; charset=utf-8")
		fmt.Fprint(w, paginaHTML)
	})
	mux.HandleFunc("GET /api/health", func(w http.ResponseWriter, r *http.Request) {
		escreverJSON(w, 200, map[string]any{"ok": true, "agente": "ara116", "porta": porta})
	})
	mux.HandleFunc("GET /api/demo", func(w http.ResponseWriter, r *http.Request) {
		analises := make([]AnaliseSenha, 0, len(senhasDemo))
		for _, s := range senhasDemo {
			analises = append(analises, AnalisarSenha(s))
		}
		escreverJSON(w, 200, map[string]any{
			"senhas_ficticias": analises,
			"habitos":          Habitos,
			"habitos_exemplo":  AvaliarHabitos([]string{"2fa", "atualizacoes", "tela"}),
		})
	})
	mux.HandleFunc("POST /api/avaliar", func(w http.ResponseWriter, r *http.Request) {
		var pedido struct {
			Senha string `json:"senha"`
		}
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 10_000)).Decode(&pedido); err != nil {
			escreverJSON(w, 400, map[string]any{"ok": false, "erro": "JSON inválido: envie {\"senha\": \"...\"}"})
			return
		}
		escreverJSON(w, 200, AnalisarSenha(pedido.Senha))
	})
	mux.HandleFunc("POST /api/habitos", func(w http.ResponseWriter, r *http.Request) {
		var pedido struct {
			Feitos []string `json:"feitos"`
		}
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 10_000)).Decode(&pedido); err != nil {
			escreverJSON(w, 400, map[string]any{"ok": false, "erro": "JSON inválido: envie {\"feitos\": [\"2fa\"]}"})
			return
		}
		escreverJSON(w, 200, AvaliarHabitos(pedido.Feitos))
	})
	mux.HandleFunc("POST /api/mensagem", func(w http.ResponseWriter, r *http.Request) {
		var pedido struct {
			Texto string `json:"texto"`
		}
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 50_000)).Decode(&pedido); err != nil {
			escreverJSON(w, 400, map[string]any{"ok": false, "erro": "JSON inválido: envie {\"texto\": \"...\"}"})
			return
		}
		escreverJSON(w, 200, AnalisarMensagem(pedido.Texto))
	})
	return mux
}

func servir() error {
	endereco := fmt.Sprintf("127.0.0.1:%d", porta)
	fmt.Printf("ARA 116 · Segurança Digital Básica em http://%s (só local, Ctrl+C para parar)\n", endereco)
	return http.ListenAndServe(endereco, novoMux())
}
