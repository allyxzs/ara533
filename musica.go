package main

import (
	"fmt"
	"math"
	"sort"
	"strings"
)

// Núcleo de teoria musical: notas, frequências, escalas, acordes,
// intervalos, metrônomo e plano de prática. Só biblioteca padrão.

var nomesNotas = []string{"C", "C#", "D", "D#", "E", "F", "F#", "G", "G#", "A", "A#", "B"}
var nomesPt = map[string]string{"C": "Dó", "C#": "Dó#", "D": "Ré", "D#": "Ré#", "E": "Mi", "F": "Fá", "F#": "Fá#", "G": "Sol", "G#": "Sol#", "A": "Lá", "A#": "Lá#", "B": "Si"}

// ParseNota aceita "C", "F#", "Bb", "A4", "Dó" etc. Retorna classe (0-11) e oitava (-1 se ausente).
func ParseNota(s string) (int, int, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0, -1, fmt.Errorf("nota vazia")
	}
	// nomes em português
	for en, pt := range nomesPt {
		if strings.EqualFold(s, pt) {
			s = en
			break
		}
	}
	oitava := -1
	ultimo := s[len(s)-1]
	if ultimo >= '0' && ultimo <= '9' {
		oitava = int(ultimo - '0')
		s = s[:len(s)-1]
	}
	if len(s) == 0 {
		return 0, -1, fmt.Errorf("nota inválida")
	}
	base := strings.ToUpper(s[:1])
	acidente := ""
	if len(s) > 1 {
		acidente = s[1:]
	}
	idx := -1
	for i, n := range nomesNotas {
		if n == base {
			idx = i
		}
	}
	if idx < 0 {
		return 0, -1, fmt.Errorf("nota desconhecida: %q", s)
	}
	switch acidente {
	case "":
	case "#":
		idx++
	case "b", "B":
		idx--
	default:
		return 0, -1, fmt.Errorf("acidente inválido em %q", s)
	}
	idx = ((idx % 12) + 12) % 12
	return idx, oitava, nil
}

func NomeNota(classe int) string { return nomesNotas[((classe%12)+12)%12] }
func NomePt(classe int) string   { return nomesPt[NomeNota(classe)] }

// MIDI: C4=60, A4=69.
func MIDI(classe, oitava int) int { return (oitava+1)*12 + classe }

// Frequencia em Hz, temperamento igual com A4=440.
func Frequencia(midi int) float64 { return 440 * math.Pow(2, float64(midi-69)/12) }

var escalas = map[string][]int{
	"maior":       {0, 2, 4, 5, 7, 9, 11},
	"menor":       {0, 2, 3, 5, 7, 8, 10},
	"menor-harm":  {0, 2, 3, 5, 7, 8, 11},
	"pentatonica": {0, 2, 4, 7, 9},
	"pent-menor":  {0, 3, 5, 7, 10},
	"blues":       {0, 3, 5, 6, 7, 10},
	"dorico":      {0, 2, 3, 5, 7, 9, 10},
	"cromatica":   {0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11},
}

func TiposEscala() []string {
	ks := make([]string, 0, len(escalas))
	for k := range escalas {
		ks = append(ks, k)
	}
	sort.Strings(ks)
	return ks
}

type NotaEscala struct {
	Grau       int     `json:"grau"`
	Nome       string  `json:"nome"`
	NomePt     string  `json:"nomePt"`
	Semitons   int     `json:"semitons"`
	MIDI       int     `json:"midi"`
	Frequencia float64 `json:"frequenciaHz"`
}

func Escala(tonica, tipo string) ([]NotaEscala, error) {
	classe, oitava, err := ParseNota(tonica)
	if err != nil {
		return nil, err
	}
	if oitava < 0 {
		oitava = 4
	}
	passos, ok := escalas[strings.ToLower(tipo)]
	if !ok {
		return nil, fmt.Errorf("escala desconhecida %q (opções: %s)", tipo, strings.Join(TiposEscala(), ", "))
	}
	out := make([]NotaEscala, len(passos))
	for i, p := range passos {
		m := MIDI(classe, oitava) + p
		out[i] = NotaEscala{Grau: i + 1, Nome: NomeNota(classe + p), NomePt: NomePt(classe + p),
			Semitons: p, MIDI: m, Frequencia: math.Round(Frequencia(m)*100) / 100}
	}
	return out, nil
}

var acordes = map[string][]int{
	"maior": {0, 4, 7}, "menor": {0, 3, 7}, "7": {0, 4, 7, 10},
	"maj7": {0, 4, 7, 11}, "m7": {0, 3, 7, 10}, "dim": {0, 3, 6},
	"aug": {0, 4, 8}, "sus4": {0, 5, 7}, "sus2": {0, 2, 7}, "6": {0, 4, 7, 9},
}

func Acorde(fundamental, tipo string) ([]NotaEscala, error) {
	classe, oitava, err := ParseNota(fundamental)
	if err != nil {
		return nil, err
	}
	if oitava < 0 {
		oitava = 4
	}
	passos, ok := acordes[strings.ToLower(tipo)]
	if !ok {
		return nil, fmt.Errorf("acorde desconhecido %q", tipo)
	}
	out := make([]NotaEscala, len(passos))
	for i, p := range passos {
		m := MIDI(classe, oitava) + p
		out[i] = NotaEscala{Grau: i + 1, Nome: NomeNota(classe + p), NomePt: NomePt(classe + p),
			Semitons: p, MIDI: m, Frequencia: math.Round(Frequencia(m)*100) / 100}
	}
	return out, nil
}

var intervalos = []string{"uníssono", "segunda menor", "segunda maior", "terça menor", "terça maior",
	"quarta justa", "trítono", "quinta justa", "sexta menor", "sexta maior", "sétima menor", "sétima maior", "oitava"}

func Intervalo(de, ate string) (int, string, error) {
	a, oa, err := ParseNota(de)
	if err != nil {
		return 0, "", err
	}
	b, ob, err := ParseNota(ate)
	if err != nil {
		return 0, "", err
	}
	if oa < 0 {
		oa = 4
	}
	if ob < 0 {
		ob = oa
	}
	d := MIDI(b, ob) - MIDI(a, oa)
	nome := ""
	if d >= 0 && d < len(intervalos) {
		nome = intervalos[d]
	} else {
		nome = fmt.Sprintf("%d semitons", d)
	}
	return d, nome, nil
}

func Transpor(nota string, semitons int) (string, error) {
	classe, oitava, err := ParseNota(nota)
	if err != nil {
		return "", err
	}
	if oitava < 0 {
		return NomeNota(classe + semitons), nil
	}
	m := MIDI(classe, oitava) + semitons
	return fmt.Sprintf("%s%d", NomeNota(m), m/12-1), nil
}

// CirculoQuintas a partir de Dó: sobe quintas justas (7 semitons).
func CirculoQuintas() []string {
	out := make([]string, 12)
	c := 0
	for i := range out {
		out[i] = NomeNota(c)
		c += 7
	}
	return out
}

type Metronomo struct {
	BPM            int     `json:"bpm"`
	Compasso       int     `json:"compasso"`
	MsPorBatida    float64 `json:"msPorBatida"`
	SegPorCompasso float64 `json:"segPorCompasso"`
	ColcheiaMs     float64 `json:"colcheiaMs"`
	SemicorcheiaMs float64 `json:"semicorcheiaMs"`
	Indicacao      string  `json:"indicacao"`
}

func NovoMetronomo(bpm, compasso int) (Metronomo, error) {
	if bpm < 20 || bpm > 300 {
		return Metronomo{}, fmt.Errorf("bpm fora da faixa 20–300: %d", bpm)
	}
	if compasso < 1 || compasso > 12 {
		return Metronomo{}, fmt.Errorf("compasso fora da faixa 1–12: %d", compasso)
	}
	ms := 60000.0 / float64(bpm)
	ind := "moderato"
	switch {
	case bpm < 60:
		ind = "largo/adagio"
	case bpm < 76:
		ind = "andante"
	case bpm < 108:
		ind = "moderato"
	case bpm < 132:
		ind = "allegro"
	default:
		ind = "presto"
	}
	return Metronomo{BPM: bpm, Compasso: compasso, MsPorBatida: math.Round(ms*10) / 10,
		SegPorCompasso: math.Round(ms*float64(compasso)/10) / 100,
		ColcheiaMs:     math.Round(ms/2*10) / 10, SemicorcheiaMs: math.Round(ms/4*10) / 10, Indicacao: ind}, nil
}

type BlocoPratica struct {
	Nome    string `json:"nome"`
	Minutos int    `json:"minutos"`
}

type Plano struct {
	MinutosDia   int            `json:"minutosDia"`
	DiasSemana   int            `json:"diasSemana"`
	Blocos       []BlocoPratica `json:"blocos"`
	TotalSemana  int            `json:"totalSemanaMin"`
	TotalMesMin  int            `json:"totalMesMin"`
}

// PlanoPratica reparte o tempo: aquecimento 15%, técnica 25%, teoria 20%,
// repertório 30%, revisão 10% (resto vai para repertório).
func PlanoPratica(minutosDia, diasSemana int) (Plano, error) {
	if minutosDia < 5 || minutosDia > 600 {
		return Plano{}, fmt.Errorf("minutos/dia fora da faixa 5–600: %d", minutosDia)
	}
	if diasSemana < 1 || diasSemana > 7 {
		return Plano{}, fmt.Errorf("dias/semana fora da faixa 1–7: %d", diasSemana)
	}
	partes := []struct {
		nome string
		frac float64
	}{{"Aquecimento", .15}, {"Técnica e escalas", .25}, {"Teoria", .20}, {"Repertório", .30}, {"Revisão livre", .10}}
	blocos := make([]BlocoPratica, len(partes))
	soma := 0
	for i, p := range partes {
		m := int(math.Round(float64(minutosDia) * p.frac))
		blocos[i] = BlocoPratica{p.nome, m}
		soma += m
	}
	blocos[3].Minutos += minutosDia - soma
	semana := minutosDia * diasSemana
	return Plano{MinutosDia: minutosDia, DiasSemana: diasSemana, Blocos: blocos,
		TotalSemana: semana, TotalMesMin: semana * 4}, nil
}

// SemanaDemo: minutos praticados seg..dom (dados de exemplo locais).
var SemanaDemo = []struct {
	Dia string
	Min int
}{{"seg", 30}, {"ter", 25}, {"qua", 40}, {"qui", 0}, {"sex", 35}, {"sáb", 50}, {"dom", 20}}
