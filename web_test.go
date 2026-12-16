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
	novoMux().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/health", nil))
	if rec.Code != 200 {
		t.Fatalf("health %d", rec.Code)
	}
	var corpo map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &corpo); err != nil {
		t.Fatal(err)
	}
	if corpo["ok"] != true || corpo["agente"] != "ara170" || corpo["porta"] != float64(1700) {
		t.Fatalf("health inesperado: %v", corpo)
	}
}

func TestPaginaEDemo(t *testing.T) {
	rec := httptest.NewRecorder()
	novoMux().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "Cartão de feedback SBI") {
		t.Fatalf("página %d", rec.Code)
	}
	rec = httptest.NewRecorder()
	novoMux().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/demo", nil))
	var r Resultado
	if err := json.Unmarshal(rec.Body.Bytes(), &r); err != nil || r.NotaGeral == 0 {
		t.Fatalf("demo api: %v %+v", err, r)
	}
}

func TestPostAvaliarEErros(t *testing.T) {
	corpo := `{"feedback":{"pessoa":"Ana","situacao":"na reunião de ontem de manhã","comportamento":"interrompeu a colega três vezes seguidas","impacto":"ela perdeu o fio da apresentação","pedido":"esperar a vez de falar"},"delegacoes":[],"compromissos":[]}`
	rec := httptest.NewRecorder()
	novoMux().ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/avaliar", strings.NewReader(corpo)))
	if rec.Code != 200 {
		t.Fatalf("POST avaliar %d: %s", rec.Code, rec.Body.String())
	}
	rec = httptest.NewRecorder()
	novoMux().ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/avaliar", strings.NewReader("{quebrado")))
	if rec.Code != 400 {
		t.Fatalf("JSON quebrado devia ser 400, veio %d", rec.Code)
	}
	rec = httptest.NewRecorder()
	novoMux().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/avaliar", nil))
	if rec.Code != 405 {
		t.Fatalf("GET no POST devia ser 405, veio %d", rec.Code)
	}
	rec = httptest.NewRecorder()
	novoMux().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/nada", nil))
	if rec.Code != 404 {
		t.Fatalf("rota desconhecida devia ser 404, veio %d", rec.Code)
	}
}
