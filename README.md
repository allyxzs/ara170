<p align="center"><img src="assets/demo.gif" alt="ARA 170 Liderança Essencial em ação" width="820"></p>

<p align="center"><img src="assets/logo.svg" alt="Logo ARA 170" width="96"></p>

# ARA 170 — Liderança Essencial

> Liderar começa por uma conversa bem montada: fato, impacto e pedido — sem rótulo, sem absoluto.

Ferramenta de prática para quem está começando a liderar: monte um **feedback no modelo SBI** (Situação, Comportamento, Impacto) com nota, alertas de tom e o texto pronto para falar; planeje **delegações** equilibrando autonomia, clareza e suporte, com risco e cadência de check-ins; e acompanhe a **confiança** pela taxa de combinados cumpridos.

Faz parte da família **1xx Fundamentos & Aprendizado** dos agentes ARA.
Roda **100% local e privado**: servidor só em `127.0.0.1:1700`, sem rede
externa, sem CDN, sem telemetria, só biblioteca padrão de Go e zero
dependências. Nenhum dado sai da sua máquina.

## O que ele faz

- **Feedback SBI avaliado** — completude de cada parte, detecção de absolutos ("sempre", "nunca") e rótulos que atacam a pessoa, dicas do que falta e o texto montado para a conversa.
- **Plano de delegação** — autonomia, clareza e suporte de 1 a 5; o risco clássico (autonomia alta + clareza baixa) é sinalizado, com check-ins sugeridos por nível de risco.
- **Termômetro de confiança** — percentual de compromissos cumpridos e leitura prática do que fazer a seguir.
- **CLI + API JSON + interface web** — mesmo núcleo nos três, tudo offline.

## Demo (saída real, determinística e offline)

```console
$ ./bin/ara170 demo
ARA 170 — Liderança Essencial · demo offline (referência 2026-12-16, dados fictícios)
Feedback SBI para Marina: 100/100 (exemplar)
  "Marina, na situação em que na reunião de segunda com o cliente, quando você apresentou os números sem citar a fonte, o impacto foi o cliente questionou a credibilidade do relatório inteiro. Meu pedido: citar a fonte em cada número na próxima apresentação."
Delegação · relatório semanal de vendas → Rafael: 75/100 (risco baixo; um check-in no meio do prazo e um na entrega)
Delegação · organizar a pauta da retro → Beatriz: 21/100 (risco alto; check-ins curtos a cada 2 dias até a clareza subir)
  ⚠ autonomia alta com clareza baixa: risco de retrabalho e frustração
  ⚠ defina o que é 'pronto' com um exemplo ou critério verificável
Delegação · revisar o onboarding → Caio: 93/100 (risco baixo; um check-in no meio do prazo e um na entrega)
Confiança: 4/5 compromissos (80%) — confiança em construção: renegocie antes de furar o prazo
Nota geral de liderança: 81/100
```

## Interface

![Print da interface](assets/print.png)

Dashboard escuro azul com cartões de vidro e neon azul-céu: o herói é o **cartão de feedback SBI** em três colunas (S, B, I) com a nota em número grande ao lado; abaixo, o plano de delegação com sliders e o termômetro de confiança. Tudo recalcula ao digitar, via API local.

## Gráfico gerado pelo próprio código

![Gráfico da demo](assets/grafico.svg)

O comando `grafico` regenera `assets/grafico.svg` byte a byte a partir dos
dados fixos da demo; o `make check` confere com `diff`.

## Como rodar

Pré-requisito: Go 1.22+ (o lançador compila o binário na primeira chamada).

```console
./bin/ara170 demo                                  # demonstração offline
./bin/ara170 avaliar exemplo/plano-exemplo.json   # comando principal no exemplo
./bin/ara170 grafico assets/grafico.svg            # regenera o gráfico
./bin/ara170 serve                                 # http://127.0.0.1:1700
./bin/ara170 --version
```

Ou pelos atalhos: `make demo`, `make serve`, `make test`, `make check`.

## API JSON (só localhost)

| Rota | Método | O que devolve |
|---|---|---|
| `/api/health` | GET | `{"ok":true,"agente":"ara170","porta":1700}` |
| `/api/demo` | GET | resultado completo da demo determinística |
| `/api/avaliar` | POST | avalia feedback, delegações e compromissos enviados em JSON |

Formato de entrada: veja `exemplo/plano-exemplo.json` (`feedback`, `delegacoes` com autonomia/clareza/suporte de 1 a 5, `compromissos` com `cumprido`).

## Testes

```console
make check   # testes + gráfico byte a byte + demo + exemplo
```

10 testes Go cobrindo núcleo (feedback completo, absolutos/rótulos, delegação de risco, entradas inválidas, confiança), demo/gráfico determinísticos e servidor (health, página, demo, POST e erros 400/405/404).

## Privacidade e limites honestos

- Nada é enviado para fora: sem contas, sem nuvem, sem analytics. Os textos
  que você digita ficam na memória do processo local.
- As notas são heurísticas de prática (completude e tom do texto), não julgamento de pessoas: quem conhece o contexto é você.
- É uma ferramenta de prática e reflexão para iniciantes, não substitui
  mentoria, terapia, aconselhamento jurídico ou experiência real.

## Licença

MIT © 2026 allyxzs — veja [LICENSE](LICENSE).
