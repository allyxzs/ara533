package main

import (
	"math"
	"strings"
	"testing"
)

func TestParseNota(t *testing.T) {
	casos := []struct {
		in     string
		classe int
		oitava int
	}{{"C", 0, -1}, {"F#", 6, -1}, {"Bb", 10, -1}, {"A4", 9, 4}, {"Dó", 0, -1}, {"Lá", 9, -1}}
	for _, c := range casos {
		cl, oi, err := ParseNota(c.in)
		if err != nil || cl != c.classe || oi != c.oitava {
			t.Errorf("ParseNota(%q)=%d,%d,%v", c.in, cl, oi, err)
		}
	}
	if _, _, err := ParseNota("H"); err == nil {
		t.Error("H deveria falhar")
	}
}

func TestFrequencia(t *testing.T) {
	if math.Abs(Frequencia(69)-440) > 0.001 {
		t.Error("A4 != 440")
	}
	if math.Abs(Frequencia(60)-261.63) > 0.01 {
		t.Errorf("C4=%v", Frequencia(60))
	}
	if math.Abs(Frequencia(81)-880) > 0.001 {
		t.Error("A5 != 880")
	}
}

func TestEscalaMaior(t *testing.T) {
	esc, err := Escala("C", "maior")
	if err != nil || nomes(esc) != "C D E F G A B" {
		t.Errorf("Dó maior: %v %v", nomes(esc), err)
	}
	g, _ := Escala("G", "maior")
	if nomes(g) != "G A B C D E F#" {
		t.Errorf("Sol maior: %s", nomes(g))
	}
	if _, err := Escala("C", "inexistente"); err == nil {
		t.Error("escala inválida deveria falhar")
	}
}

func TestAcorde(t *testing.T) {
	ac, _ := Acorde("C", "maj7")
	if nomes(ac) != "C E G B" {
		t.Errorf("Cmaj7=%s", nomes(ac))
	}
	dm7, _ := Acorde("D", "m7")
	if nomes(dm7) != "D F A C" {
		t.Errorf("Dm7=%s", nomes(dm7))
	}
}

func TestIntervaloTranspor(t *testing.T) {
	semi, nome, _ := Intervalo("C4", "G4")
	if semi != 7 || nome != "quinta justa" {
		t.Errorf("%d %s", semi, nome)
	}
	out, _ := Transpor("E4", 5)
	if out != "A4" {
		t.Errorf("transpor=%s", out)
	}
}

func TestCirculoQuintas(t *testing.T) {
	c := CirculoQuintas()
	if len(c) != 12 || c[0] != "C" || c[1] != "G" || c[2] != "D" {
		t.Errorf("%v", c)
	}
}

func TestMetronomo(t *testing.T) {
	m, err := NovoMetronomo(72, 4)
	if err != nil || m.MsPorBatida != 833.3 || m.SegPorCompasso != 3.33 || m.Indicacao != "andante" {
		t.Errorf("%+v %v", m, err)
	}
	if _, err := NovoMetronomo(500, 4); err == nil {
		t.Error("bpm 500 deveria falhar")
	}
}

func TestPlano(t *testing.T) {
	p, err := PlanoPratica(30, 5)
	if err != nil || p.TotalSemana != 150 || p.TotalMesMin != 600 {
		t.Errorf("%+v %v", p, err)
	}
	soma := 0
	for _, b := range p.Blocos {
		soma += b.Minutos
	}
	if soma != 30 {
		t.Errorf("blocos somam %d, esperado 30", soma)
	}
	if _, err := PlanoPratica(30, 8); err == nil {
		t.Error("8 dias deveria falhar")
	}
}

func TestDemoDeterministica(t *testing.T) {
	d1, d2 := Demo(), Demo()
	if d1 != d2 {
		t.Error("demo não determinística")
	}
	for _, trecho := range []string{"C D E F G A B", "440.00 Hz", "833.3 ms/batida", "150 min/semana", "200 min praticados"} {
		if !strings.Contains(d1, trecho) {
			t.Errorf("demo sem %q", trecho)
		}
	}
}

func TestGraficoDeterministico(t *testing.T) {
	g := GraficoSVG()
	if g != GraficoSVG() || !strings.Contains(g, "minutos de prática") || !strings.HasPrefix(g, "<svg") {
		t.Error("grafico inválido")
	}
}
