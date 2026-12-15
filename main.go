package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

const versao = "1.0.0"

const ajuda = `ARA 533 — Professor de Música (local e privado, só stdlib Go)

Uso: ara533 <comando> [args]
  demo                      demonstração determinística offline
  serve                     interface web em http://127.0.0.1:5330
  grafico [arquivo]         SVG da semana de prática (padrão: stdout)
  escala <nota> [tipo]      ex.: escala G maior | escala A menor
  acorde <nota> [tipo]      ex.: acorde C maj7 | acorde D m7
  freq <nota>               ex.: freq A4
  intervalo <de> <ate>      ex.: intervalo C4 G4
  transpor <nota> <semitons>
  metronomo <bpm> [compasso]
  plano <minutos> <dias>
  --version | --help
`

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		fmt.Print(ajuda)
		return
	}
	erro := func(err error) {
		fmt.Fprintln(os.Stderr, "erro:", err)
		os.Exit(1)
	}
	arg := func(i int, padrao string) string {
		if len(args) > i {
			return args[i]
		}
		return padrao
	}
	switch args[0] {
	case "--version", "version":
		fmt.Println("ara533", versao)
	case "--help", "-h", "help":
		fmt.Print(ajuda)
	case "demo":
		fmt.Print(Demo())
	case "serve":
		erro(serve())
	case "grafico":
		if len(args) > 1 {
			if err := os.WriteFile(args[1], []byte(GraficoSVG()), 0o644); err != nil {
				erro(err)
			}
		} else {
			fmt.Print(GraficoSVG())
		}
	case "escala":
		notas, err := Escala(arg(1, "C"), arg(2, "maior"))
		if err != nil {
			erro(err)
		}
		for _, n := range notas {
			fmt.Printf("%d. %s (%s) — MIDI %d — %.2f Hz\n", n.Grau, n.Nome, n.NomePt, n.MIDI, n.Frequencia)
		}
	case "acorde":
		notas, err := Acorde(arg(1, "C"), arg(2, "maior"))
		if err != nil {
			erro(err)
		}
		fmt.Printf("%s%s: %s\n", strings.ToUpper(arg(1, "C")), arg(2, "maior"), nomes(notas))
	case "freq":
		classe, oitava, err := ParseNota(arg(1, "A4"))
		if err != nil {
			erro(err)
		}
		if oitava < 0 {
			oitava = 4
		}
		fmt.Printf("%s%d = %.2f Hz (MIDI %d)\n", NomeNota(classe), oitava, Frequencia(MIDI(classe, oitava)), MIDI(classe, oitava))
	case "intervalo":
		semi, nome, err := Intervalo(arg(1, "C4"), arg(2, "G4"))
		if err != nil {
			erro(err)
		}
		fmt.Printf("%s → %s: %d semitons (%s)\n", arg(1, "C4"), arg(2, "G4"), semi, nome)
	case "transpor":
		n, _ := strconv.Atoi(arg(2, "0"))
		out, err := Transpor(arg(1, "C4"), n)
		if err != nil {
			erro(err)
		}
		fmt.Println(out)
	case "metronomo":
		bpm, _ := strconv.Atoi(arg(1, "72"))
		comp, _ := strconv.Atoi(arg(2, "4"))
		met, err := NovoMetronomo(bpm, comp)
		if err != nil {
			erro(err)
		}
		fmt.Printf("%d bpm (%s), %d/4: %.1f ms/batida, colcheia %.1f ms, %.2f s/compasso\n",
			met.BPM, met.Indicacao, met.Compasso, met.MsPorBatida, met.ColcheiaMs, met.SegPorCompasso)
	case "plano":
		min, _ := strconv.Atoi(arg(1, "30"))
		dias, _ := strconv.Atoi(arg(2, "5"))
		plano, err := PlanoPratica(min, dias)
		if err != nil {
			erro(err)
		}
		for _, b := range plano.Blocos {
			fmt.Printf("%-18s %2d min\n", b.Nome, b.Minutos)
		}
		fmt.Printf("Total: %d min/semana, %d min/mês\n", plano.TotalSemana, plano.TotalMesMin)
	default:
		fmt.Fprintf(os.Stderr, "comando desconhecido: %s\n\n%s", args[0], ajuda)
		os.Exit(2)
	}
}
