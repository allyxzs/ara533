package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
)

func escreveJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(v)
}

func novoServidor() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, paginaHTML)
	})
	mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		escreveJSON(w, map[string]any{"ok": true, "agente": "ara533", "nome": "Professor de Música", "porta": 5330})
	})
	mux.HandleFunc("/api/demo", func(w http.ResponseWriter, r *http.Request) {
		escreveJSON(w, map[string]any{"texto": Demo()})
	})
	mux.HandleFunc("/api/escala", func(w http.ResponseWriter, r *http.Request) {
		nota := r.URL.Query().Get("nota")
		if nota == "" {
			nota = "C"
		}
		tipo := r.URL.Query().Get("tipo")
		if tipo == "" {
			tipo = "maior"
		}
		notas, err := Escala(nota, tipo)
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			escreveJSON(w, map[string]any{"erro": err.Error()})
			return
		}
		escreveJSON(w, map[string]any{"tonica": nota, "tipo": tipo, "notas": notas})
	})
	mux.HandleFunc("/api/metronomo", func(w http.ResponseWriter, r *http.Request) {
		bpm, _ := strconv.Atoi(r.URL.Query().Get("bpm"))
		if bpm == 0 {
			bpm = 72
		}
		compasso, _ := strconv.Atoi(r.URL.Query().Get("compasso"))
		if compasso == 0 {
			compasso = 4
		}
		met, err := NovoMetronomo(bpm, compasso)
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			escreveJSON(w, map[string]any{"erro": err.Error()})
			return
		}
		escreveJSON(w, met)
	})
	mux.HandleFunc("/api/plano", func(w http.ResponseWriter, r *http.Request) {
		min, _ := strconv.Atoi(r.URL.Query().Get("minutos"))
		if min == 0 {
			min = 30
		}
		dias, _ := strconv.Atoi(r.URL.Query().Get("dias"))
		if dias == 0 {
			dias = 5
		}
		plano, err := PlanoPratica(min, dias)
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			escreveJSON(w, map[string]any{"erro": err.Error()})
			return
		}
		escreveJSON(w, plano)
	})
	return mux
}

func serve() error {
	fmt.Println("ARA 533 — Professor de Música em http://127.0.0.1:5330 (Ctrl+C para sair)")
	return http.ListenAndServe("127.0.0.1:5330", novoServidor())
}
