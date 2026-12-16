package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

const maxCorpo = 1 << 20

func novoMux() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", paginaInicial)
	mux.HandleFunc("/api/health", apiHealth)
	mux.HandleFunc("/api/demo", apiDemo)
	mux.HandleFunc("/api/avaliar", apiAvaliar)
	return cabecalhos(mux)
}

func cabecalhos(p http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("Cache-Control", "no-store")
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("X-Frame-Options", "DENY")
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("Content-Security-Policy", "default-src 'self'; style-src 'unsafe-inline'; script-src 'unsafe-inline'; img-src 'self' data:; connect-src 'self'; base-uri 'none'")
		p.ServeHTTP(w, r)
	})
}

func servir(porta int) error {
	srv := &http.Server{Addr: fmt.Sprintf("127.0.0.1:%d", porta), Handler: novoMux(),
		ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second,
		WriteTimeout: 10 * time.Second, IdleTimeout: 60 * time.Second}
	fmt.Printf("ARA 170 — Liderança Essencial em http://127.0.0.1:%d (só nesta máquina)\n", porta)
	return srv.ListenAndServe()
}

func escreverJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func metodo(w http.ResponseWriter, r *http.Request, m string) bool {
	if r.Method == m {
		return true
	}
	w.Header().Set("Allow", m)
	escreverJSON(w, http.StatusMethodNotAllowed, map[string]string{"erro": "use " + m + " nesta rota"})
	return false
}

func paginaInicial(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		escreverJSON(w, http.StatusNotFound, map[string]string{"erro": "rota não encontrada"})
		return
	}
	if !metodo(w, r, http.MethodGet) {
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write([]byte(paginaHTML()))
}

func apiHealth(w http.ResponseWriter, r *http.Request) {
	if !metodo(w, r, http.MethodGet) {
		return
	}
	escreverJSON(w, http.StatusOK, map[string]any{"ok": true, "agente": "ara170", "porta": 1700})
}

func apiDemo(w http.ResponseWriter, r *http.Request) {
	if !metodo(w, r, http.MethodGet) {
		return
	}
	res, _ := Avaliar(entradaDemo())
	escreverJSON(w, http.StatusOK, res)
}

func apiAvaliar(w http.ResponseWriter, r *http.Request) {
	if !metodo(w, r, http.MethodPost) {
		return
	}
	dados, err := io.ReadAll(io.LimitReader(r.Body, maxCorpo+1))
	if err != nil || len(dados) > maxCorpo {
		escreverJSON(w, http.StatusBadRequest, map[string]string{"erro": "corpo inválido ou maior que 1 MiB"})
		return
	}
	var e Entrada
	if err := json.Unmarshal(dados, &e); err != nil {
		escreverJSON(w, http.StatusBadRequest, map[string]string{"erro": "JSON inválido: " + err.Error()})
		return
	}
	res, err := Avaliar(e)
	if err != nil {
		escreverJSON(w, http.StatusBadRequest, map[string]string{"erro": err.Error()})
		return
	}
	escreverJSON(w, http.StatusOK, res)
}
