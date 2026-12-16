package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHealth(t *testing.T) {
	rec := httptest.NewRecorder()
	novoMux().ServeHTTP(rec, httptest.NewRequest("GET", "/api/health", nil))
	if rec.Code != 200 {
		t.Fatalf("health veio %d", rec.Code)
	}
	var corpo map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &corpo); err != nil {
		t.Fatal(err)
	}
	if corpo["agente"] != "ara116" || corpo["porta"] != float64(1160) {
		t.Fatalf("health inesperado: %v", corpo)
	}
}

func TestDemoAPI(t *testing.T) {
	rec := httptest.NewRecorder()
	novoMux().ServeHTTP(rec, httptest.NewRequest("GET", "/api/demo", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "habitos") {
		t.Fatalf("demo veio %d: %s", rec.Code, rec.Body.String())
	}
}

func TestAvaliarSenha(t *testing.T) {
	rec := httptest.NewRecorder()
	pedido := httptest.NewRequest("POST", "/api/avaliar",
		strings.NewReader(`{"senha":"rio pedra nuvem bicicleta 42"}`))
	novoMux().ServeHTTP(rec, pedido)
	if rec.Code != 200 {
		t.Fatalf("avaliar veio %d", rec.Code)
	}
	var a AnaliseSenha
	if err := json.Unmarshal(rec.Body.Bytes(), &a); err != nil {
		t.Fatal(err)
	}
	if a.Pontos < 65 {
		t.Fatalf("frase-senha deveria pontuar bem: %d", a.Pontos)
	}
	if strings.Contains(rec.Body.String(), "bicicleta") {
		t.Fatal("a resposta não deve ecoar a senha")
	}
}

func TestHabitosEMensagem(t *testing.T) {
	rec := httptest.NewRecorder()
	novoMux().ServeHTTP(rec, httptest.NewRequest("POST", "/api/habitos",
		strings.NewReader(`{"feitos":["2fa","gerenciador"]}`)))
	if !strings.Contains(rec.Body.String(), `"pontos":40`) {
		t.Fatalf("hábitos inesperados: %s", rec.Body.String())
	}
	rec = httptest.NewRecorder()
	novoMux().ServeHTTP(rec, httptest.NewRequest("POST", "/api/mensagem",
		strings.NewReader(`{"texto":"você ganhou um prêmio, clique aqui"}`)))
	if !strings.Contains(rec.Body.String(), "sinais") {
		t.Fatalf("mensagem inesperada: %s", rec.Body.String())
	}
}

func TestPaginaEJsonInvalido(t *testing.T) {
	rec := httptest.NewRecorder()
	novoMux().ServeHTTP(rec, httptest.NewRequest("GET", "/", nil))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "Segurança Digital Básica") {
		t.Fatal("página não serviu")
	}
	if !strings.Contains(rec.Body.String(), "medidor") {
		t.Fatal("página sem medidor")
	}
	rec = httptest.NewRecorder()
	novoMux().ServeHTTP(rec, httptest.NewRequest("POST", "/api/avaliar", strings.NewReader("{quebrado")))
	if rec.Code != 400 {
		t.Fatalf("JSON inválido deveria ser 400, veio %d", rec.Code)
	}
}
