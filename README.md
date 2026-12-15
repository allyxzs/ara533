# ARA 533 — Professor de Música

![Demo do ARA 533](assets/demo.gif)

<img src="assets/logo.svg" width="96" alt="Logo do ARA 533: partitura com clave de sol">

**Prática, teoria e repertório na sua estante — local, privado e sem nuvem.**

O ARA 533 é um agente de domínio da família ARA: um professor de música
determinístico que roda só na sua máquina (Go, apenas biblioteca padrão).
Ele calcula escalas, acordes, intervalos e frequências de verdade, monta
plano de prática e tem um metrônomo funcional na interface em forma de
folha de partitura sobre a estante. Sem integração externa, sem IA
fingida, sem dados ao vivo: os dados de exemplo são locais e editáveis.

## O que faz

- **Teoria**: escalas (maior, menor natural/harmônica, pentatônica maior/
  menor, blues, dórico, cromática), acordes (maior, menor, 7, maj7, m7,
  dim, aug, sus4, sus2, 6), intervalos nomeados, transposição e círculo
  de quintas.
- **Frequências**: temperamento igual com Lá4 = 440 Hz (Dó4 = 261,63 Hz).
- **Metrônomo**: bpm → ms por batida, colcheia/semicorcheia, segundos por
  compasso e indicação de andamento (andante, allegro…); na web, pêndulo
  animado com clique via WebAudio local e acento no primeiro tempo.
- **Plano de prática**: reparte seus minutos em aquecimento, técnica,
  teoria, repertório e revisão livre, com total semanal/mensal.

## Exemplo real (demo determinística)

```console
$ ./bin/ara533 demo
ARA 533 — Professor de Música (demo determinística, offline)
Escala de Dó maior: C D E F G A B
Acorde Cmaj7: C E G B
Lá4 (A4) = 440.00 Hz · Dó4 (C4) = 261.63 Hz
Intervalo C4→G4: 7 semitons (quinta justa)
Transpor E4 +5 semitons: A4
Círculo de quintas: C → G → D → A → E → B → F# → C# → G# → D# → A# → F
Metrônomo 72 bpm (andante), compasso 4/4: 833.3 ms/batida, 3.33 s/compasso
Plano 30 min × 5 dias: 150 min/semana, 600 min/mês
  Aquecimento         5 min
  Técnica e escalas   8 min
  Teoria              6 min
  Repertório          8 min
  Revisão livre       3 min
Semana de exemplo: 200 min praticados (meta 150)
```

![Interface: partitura com metrônomo](assets/print.png)

![Gráfico da semana de prática](assets/grafico.svg)

O `assets/grafico.svg` é gerado pelo próprio código
(`./bin/ara533 grafico assets/grafico.svg`), determinístico byte a byte:
minutos de prática da semana de exemplo (seg 30, ter 25, qua 40, qui 0,
sex 35, sáb 50, dom 20 — total 200 min).

## Como rodar (CLI)

Requer Go 1.22+. Sem dependências externas.

```bash
./bin/ara533 demo
./bin/ara533 escala G maior
./bin/ara533 acorde D m7
./bin/ara533 freq A4
./bin/ara533 intervalo C4 G4
./bin/ara533 transpor E4 5
./bin/ara533 metronomo 72 4
./bin/ara533 plano 30 5
./bin/ara533 grafico assets/grafico.svg
./bin/ara533 --help
```

Um repertório de exemplo editável fica em `exemplo/repertorio.txt`.

## Interface web

```bash
./bin/ara533 serve
# http://127.0.0.1:5330
```

Folha de partitura com clave de sol: escolha tônica e escala e as notas
são desenhadas na pauta; ao lado, o metrônomo de madeira com pêndulo,
controle de bpm (40–180), luzes dos 4 tempos e clique sonoro local.

## API JSON (só localhost)

| Rota | Descrição |
| --- | --- |
| `GET /api/health` | `{"ok":true,"agente":"ara533","porta":5330}` |
| `GET /api/demo` | texto da demo determinística |
| `GET /api/escala?nota=G&tipo=maior` | notas com grau, MIDI e frequência |
| `GET /api/metronomo?bpm=72&compasso=4` | ms/batida, s/compasso, indicação |
| `GET /api/plano?minutos=30&dias=5` | blocos de prática e totais |

## Testes

```bash
make test    # go vet + go test ./... (12 testes)
make check   # testes + gráfico byte a byte + demo
```

Cobrem parsing de notas (inclusive Dó/Lá e bemóis), frequências,
escalas, acordes, intervalos, transposição, círculo de quintas,
metrônomo, plano, demo/gráfico determinísticos e o servidor
(health, UI, escala e metrônomo via API).

## Privacidade

Tudo roda em `127.0.0.1:5330`, sem rede externa, sem CDN, sem telemetria.
Nenhum dado sai da sua máquina.

## Licença

MIT — Copyright (c) 2026 allyxzs. Veja `LICENSE`.
