package main

import (
	"fmt"
	"strings"
)

func nomes(notas []NotaEscala) string {
	partes := make([]string, len(notas))
	for i, n := range notas {
		partes[i] = n.Nome
	}
	return strings.Join(partes, " ")
}

func Demo() string {
	var b strings.Builder
	esc, _ := Escala("C", "maior")
	ac, _ := Acorde("C", "maj7")
	met, _ := NovoMetronomo(72, 4)
	plano, _ := PlanoPratica(30, 5)
	semi, nomeInt, _ := Intervalo("C4", "G4")
	transp, _ := Transpor("E4", 5)
	total := 0
	for _, d := range SemanaDemo {
		total += d.Min
	}
	fmt.Fprintln(&b, "ARA 533 — Professor de Música (demo determinística, offline)")
	fmt.Fprintf(&b, "Escala de Dó maior: %s\n", nomes(esc))
	fmt.Fprintf(&b, "Acorde Cmaj7: %s\n", nomes(ac))
	fmt.Fprintf(&b, "Lá4 (A4) = %.2f Hz · Dó4 (C4) = %.2f Hz\n", Frequencia(69), Frequencia(60))
	fmt.Fprintf(&b, "Intervalo C4→G4: %d semitons (%s)\n", semi, nomeInt)
	fmt.Fprintf(&b, "Transpor E4 +5 semitons: %s\n", transp)
	fmt.Fprintf(&b, "Círculo de quintas: %s\n", strings.Join(CirculoQuintas(), " → "))
	fmt.Fprintf(&b, "Metrônomo %d bpm (%s), compasso %d/4: %.1f ms/batida, %.2f s/compasso\n",
		met.BPM, met.Indicacao, met.Compasso, met.MsPorBatida, met.SegPorCompasso)
	fmt.Fprintf(&b, "Plano %d min × %d dias: %d min/semana, %d min/mês\n",
		plano.MinutosDia, plano.DiasSemana, plano.TotalSemana, plano.TotalMesMin)
	for _, bl := range plano.Blocos {
		fmt.Fprintf(&b, "  %-18s %2d min\n", bl.Nome, bl.Minutos)
	}
	fmt.Fprintf(&b, "Semana de exemplo: %d min praticados (meta %d)\n", total, plano.TotalSemana)
	return b.String()
}
