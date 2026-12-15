package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHealthEUI(t *testing.T) {
	srv := httptest.NewServer(novoServidor())
	defer srv.Close()
	r, err := http.Get(srv.URL + "/api/health")
	if err != nil || r.StatusCode != 200 {
		t.Fatalf("health: %v %v", r, err)
	}
	var h map[string]any
	_ = json.NewDecoder(r.Body).Decode(&h)
	if h["agente"] != "ara533" || h["porta"] != float64(5330) {
		t.Errorf("health=%v", h)
	}
	r2, _ := http.Get(srv.URL + "/")
	buf := make([]byte, 65536)
	n, _ := r2.Body.Read(buf)
	if !strings.Contains(string(buf[:n]), "Professor de Música") {
		t.Error("UI sem título")
	}
}

func TestAPIEscalaEMetronomo(t *testing.T) {
	srv := httptest.NewServer(novoServidor())
	defer srv.Close()
	r, _ := http.Get(srv.URL + "/api/escala?nota=G&tipo=maior")
	var esc struct {
		Notas []NotaEscala `json:"notas"`
	}
	_ = json.NewDecoder(r.Body).Decode(&esc)
	if len(esc.Notas) != 7 || esc.Notas[6].Nome != "F#" {
		t.Errorf("escala=%+v", esc)
	}
	r2, _ := http.Get(srv.URL + "/api/metronomo?bpm=120&compasso=3")
	var met Metronomo
	_ = json.NewDecoder(r2.Body).Decode(&met)
	if met.MsPorBatida != 500 || met.SegPorCompasso != 1.5 {
		t.Errorf("met=%+v", met)
	}
	r3, _ := http.Get(srv.URL + "/api/escala?nota=H")
	if r3.StatusCode != 400 {
		t.Errorf("nota inválida: status %d", r3.StatusCode)
	}
}
