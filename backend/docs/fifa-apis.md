# APIs da FIFA — mapa das fontes de dados

Este documento reúne as APIs que a FIFA expõe publicamente, o que cada uma
devolve e o que foi verificado ao vivo. Verificado em **2026-12-13**, contra a
final da Copa 2026 (`IdMatch` `400021543`, `IdIFES` `151710`, edição `285023`) e
a final de 2022 (`400128145`, edição `255711`).

Duas fontes separadas convivem:

| Host | Papel | Documentação |
|---|---|---|
| `api.fifa.com/api/v3` | API principal. É a que o projeto consome (`internal/fifa`). | `swagger_v1.json` (nesta pasta) |
| `fdh-api.fifa.com/v1` | Estatísticas avançadas (posse, xG, distâncias...). Usada pelo site da FIFA. | **Nenhuma.** Descoberta lendo o bundle do site. |

Nada aqui exige autenticação.

---

## 1. `api.fifa.com/api/v3`

Documentada no swagger oficial (`https://api.fifa.com/ApiFdcpSwagger/docs/v1`,
copiado em `swagger_v1.json`). Regras do projeto para usá-la estão no
`AGENTS.md` ("Adding an Endpoint"): o swagger diverge da realidade, principalmente
em campos anuláveis, então toda rota nova se confere ao vivo.

Rotas que o site da FIFA chama e que o projeto ainda não usa (todas existem no
swagger): `/teamsqualified/season/{idSeason}`, `/groupstanding/third/{idSeason}`,
`/watch/season/{idSeason}` e `/watch/match/{idSeason}/{idMatch}`.
`/picture/flags-{formato}-{tamanho}/{ABBR}` (bandeiras) **não** está no swagger;
ela aparece no campo `teamFlag` das respostas do `powerranking` (com os
parâmetros `{format}` e `{size}` sem preencher), mas não foi testada.

### Rotas de estatística de partida do swagger: vazias para a final de 2026

| Rota | Resultado |
|---|---|
| `/teamstatistics/match/{idMatch}/team/{idTeam}` | `200` com corpo `null` |
| `/playerstatistics/match/{idMatch}/team/{idTeam}/players` | `200` com `Results: []` |

As estatísticas que a página da partida mostra **não** vêm daqui, e sim da
`fdh-api` (seção 2).

### Posse de bola também existe aqui

`BallPossession` aparece em `/calendar/matches` e em `/live/football/{idMatch}`
com `Intervals`, `LastX`, `OverallHome` e `OverallAway`, em **percentual** (0–100).
O projeto não grava esse campo.

| Jogo | `calendar/matches` | `live/football` | `fdh-api` (fração) |
|---|---|---|---|
| Final 2022 (`400128145`, `IdIFES` `128083`) | 51,88 / 48,12 | 51,88 / 48,12 | 0,465 (ARG), 0,406 (FRA), 0,129 (chave `-1`) |
| Final 2026 (`400021543`, `IdIFES` `151710`) | `null` | `null` | 0,602 (ESP), 0,325 (ARG) |

Os dois endpoints do `api.fifa.com` concordam. A `fdh-api` não bate com eles na
final de 2022, e traz uma terceira entrada de time com ID `-1` (provavelmente a
posse disputada, não confirmado). A posse não é comparável entre as duas fontes
sem antes entender essa diferença.

> Cuidado ao consultar: `calendar/matches?idSeason=...&idMatch=...` **ignora** o
> filtro `idMatch` e devolve o primeiro jogo da edição. Para achar uma partida,
> liste a edição (`count=500`) e filtre pelo `IdMatch` no cliente.

---

## 2. `fdh-api.fifa.com/v1`

### Como foi descoberta

A página `https://www.fifa.com/en/match-centre/match/17/285023/289292/400021543`
é um app React que carrega as estatísticas em tempo de execução. O bundle
(`/static/js/main.*.js` e os chunks em `/static/js/*.chunk.js`) define um cliente
`axios` com `baseURL = https://fdh-api.fifa.com/v1` e seis funções, que são todas
as rotas que o site usa:

### Rotas

| Rota | `{id}` | Conteúdo |
|---|---|---|
| `GET /stats/match/{id}/teams.json` | **`IdIFES` da partida** | 141 métricas por time em 2026 (110 em 2022) |
| `GET /stats/match/{id}/players.json` | `IdIFES` da partida | 112 métricas por jogador em 2026 (87 em 2022); 52 jogadores na final de 2026 |
| `GET /stats/season/{idSeason}/teams.json` | `IdSeason` | 141 métricas por time, todos os times da edição numa chamada (48 em 2026, 269 KB) |
| `GET /stats/season/{idSeason}/team/{idTeam}.json` | `IdSeason`, `IdTeam` | 141 métricas de um time |
| `GET /stats/season/{idSeason}/players.json` | `IdSeason` | 115 métricas por jogador, todos da edição (1.259 jogadores, 5,2 MB em 2026; 2,2 MB em 2022) |
| `GET /powerranking/match/{id}.json` | `IdIFES` da partida | Ranking de desempenho da partida |
| `GET /powerranking/season/{idSeason}.json` | `IdSeason` | Ranking de desempenho da edição; só existe para `285023` (404 para `255711` e `17`) |

`/stats/season/{idSeason}/teams.json` **não** está no bundle: foi achada no
`DATA_SOURCES.md` do repositório `Jwuthri/WorldCup2026` e confirmada ao vivo.

### A chave da partida é o `IdIFES`, não o `IdMatch`

Usar o `IdMatch` (`400021543`) devolve `404`. O `IdIFES` vem em
`Properties.IdIFES` de `GET /api/v3/live/football/{idMatch}` e de
`GET /api/v3/calendar/matches` (`{"IdIFES": "151710"}`).

### Formato das respostas

`stats/*.json` é um objeto indexado por ID de time ou de jogador, e cada valor é
uma lista de triplas `[nome, valor, isPostMatch]`:

```json
{
  "43969": [
    ["Assists", 1, true],
    ["AttemptAtGoal", 20, true],
    ["Possession", 0.6016786694526672, true]
  ]
}
```

- O `nome` é texto. O conjunto de nomes pode crescer sem aviso, então a ingestão
  deve tratar nome desconhecido como dado, não como erro.
- `Possession` vem como **fração** (0,60 = 60%), diferente do percentual do
  `api.fifa.com`.
- O terceiro elemento, `isPostMatch`, foi `true` em todas as amostras vistas. O
  significado exato não foi confirmado.
- Em `match/teams.json` e `season/teams.json` o conjunto de nomes é o mesmo (141).
  Em `match/players.json` são 112, um subconjunto dos de time.

`powerranking/match/{id}.json` devolve `competitionId`, `matchId`, `period`,
`fullTime`, `messageTimeUtc`, `outfieldPlayers` e `goalkeepers`. Cada jogador:

```
teamId, teamName[], teamFlag, playerId, playerName[], playerPicture{id, pictureUrl},
attackingScore, defensiveScore, creativityScore,
attackingRank, defensiveRank, creativityRank,
attackingRankChange, defensiveRankChange, creativityRankChange,
attackingRankWithinTeam, defensiveRankWithinTeam, creativityRankWithinTeam
```

`powerranking/season/{id}.json` tem `competitionId`, `nMatches`,
`competitionStage`, `messageTimeUtc`, `outfieldPlayers`, `goalkeepers` e
`tournamentHistory` (202 jogadores de linha e 28 goleiros em 2026). Nomes
(`teamName`, `playerName`) vêm em 12 idiomas, na forma `[{locale, description}]`.

### Métricas por time (141, edição 2026)

Nomes verificados em `/stats/match/151710/teams.json` e em
`/stats/season/285023/teams.json`. Nenhum deles está no swagger. Em 2022 o
conjunto é menor (110); veja a seção seguinte.

```
Assists, AttemptAtGoal, AttemptAtGoalAgainst, AttemptAtGoalAgainstOnTarget, AttemptAtGoalBlocked,
AttemptAtGoalFromBallProgression, AttemptAtGoalFromCorner, AttemptAtGoalFromCross,
AttemptAtGoalFromFreeKicks, AttemptAtGoalFromOther, AttemptAtGoalFromPass, AttemptAtGoalFromPenalty,
AttemptAtGoalFromRebound, AttemptAtGoalInsideThePenaltyArea,
AttemptAtGoalInsideThePenaltyAreaOnTarget, AttemptAtGoalOffTarget, AttemptAtGoalOnTarget,
AttemptAtGoalOutsideThePenaltyArea, AttemptAtGoalOutsideThePenaltyAreaOnTarget,
AttemptedBallProgressions, AttemptedSwitchesOfPlay, AvgSpeed, BallRecoveryTime, CleanSheets,
CompletedBallProgressions, CompletedSwitchesOfPlay, Corners, Crosses, CrossesCompleted,
DefensivePressuresApplied, DirectDefensivePressuresApplied, DirectFreeKicks, DirectRedCards,
DistanceHighSpeedRunning, DistanceHighSpeedSprinting, DistanceJogging, DistanceLowSpeedSprinting,
DistanceWalking, DistributionsCompletedUnderPressure, DistributionsUnderPressure,
FinalThirdEntriesReceptionCentralChannel, FinalThirdEntriesReceptionInsideLeftChannel,
FinalThirdEntriesReceptionInsideRightChannel, FinalThirdEntriesReceptionLeftChannel,
FinalThirdEntriesReceptionRightChannel, FinalThirdPitchControl, ForcedTurnovers, FoulsAgainst,
FoulsFor, FreeKicks, GoalKicks, GoalkeeperDefensiveActionsInsidePenaltyArea,
GoalkeeperDefensiveActionsOutsidePenaltyArea, GoalkeeperSavePercentage, GoalkeeperSaves,
GoalkeeperSavesOnTarget, Goals, GoalsConceded, GoalsFromDirectFreeKicks, GoalsInsideThePenaltyArea,
GoalsOutsideThePenaltyArea, HeadedAttemptAtGoal, IndirectFreeKicks, IndirectRedCards,
LinebreaksAttempted, LinebreaksAttemptedAllLines, LinebreaksAttemptedAttackingAndMidfieldLine,
LinebreaksAttemptedAttackingLine, LinebreaksAttemptedAttackingLineCompleted,
LinebreaksAttemptedAttackingLineCompletedOnly, LinebreaksAttemptedAttackingLineOnly,
LinebreaksAttemptedCompleted, LinebreaksAttemptedDefensiveLine,
LinebreaksAttemptedDefensiveLineCompleted, LinebreaksAttemptedDefensiveLineCompletedOnly,
LinebreaksAttemptedDefensiveLineOnly, LinebreaksAttemptedMidfieldAndDefensiveLine,
LinebreaksAttemptedMidfieldLine, LinebreaksAttemptedMidfieldLineCompleted,
LinebreaksAttemptedMidfieldLineCompletedOnly, LinebreaksAttemptedMidfieldLineOnly,
LinebreaksAttemptedUnderPressure, LinebreaksCompletedAllLines,
LinebreaksCompletedAttackingAndMidfieldLine, LinebreaksCompletedMidfieldAndDefensiveLine,
LinebreaksCompletedUnderPressure, MatchesPlayed, NumberOfInvolvements, NumberOfPossessionSequences,
NumberOfShotEndingSequences, OffersToReceiveInBehind, OffersToReceiveInBetween,
OffersToReceiveInFront, OffersToReceiveInside, OffersToReceiveOutside, OffersToReceiveTotal,
Offsides, OwnGoals, Passes, PassesCompleted, Penalties, PenaltiesScored,
PhaseAggregateAttackingTransition, PhaseAggregateBuildUpOpposed, PhaseAggregateBuildUpUnopposed,
PhaseAggregateCounterPress, PhaseAggregateCounterattack, PhaseAggregateDefensiveTransition,
PhaseAggregateFinalThird, PhaseAggregateHighBlock, PhaseAggregateHighPress, PhaseAggregateLongBall,
PhaseAggregateLowBlock, PhaseAggregateLowPress, PhaseAggregateMidBlock, PhaseAggregateMidPress,
PhaseAggregateProgression, PhaseAggregateRecovery, PhaseAggregateSetPieces, PitchControl,
Possession, ReceivedOffersToReceive, ReceptionsBetweenMidfieldAndDefensiveLine, ReceptionsInBehind,
ReceptionsUnderDirectPressure, ReceptionsUnderIndirectPressure, ReceptionsUnderNoPressure,
ReceptionsUnderPressure, RedCards, SpeedRuns, Sprints, SubstitutionsIn, SubstitutionsOut,
TakeOnsCompleted, Threat, ThrowIns, TimePlayed, TopSpeed, TotalDistance, XG, YellowCards
```

Famílias úteis: `AttemptAtGoal*` (chutes por origem e área), `Linebreaks*`
(quebras de linha de passe), `Phase*` (fases de jogo: bloco alto/médio/baixo,
pressão, contra-ataque, transição), `Distance*` e `Sprints` (físico), `XG`,
`Threat`, `PitchControl`, `ForcedTurnovers`, `BallRecoveryTime`.

### O conjunto de métricas muda por edição

Os números acima (141 por time, 112 por jogador) valem para **2026**. Comparando
a final de 2022 (`IdIFES` `128083`) com a de 2026 (`151710`):

| | Final 2022 | Final 2026 |
|---|---|---|
| Métricas distintas por time | 110 | 141 |
| Métricas distintas por jogador | 87 | 112 |
| `XG` | não existe | existe |
| `TotalDistance` | existe | existe |
| Chaves de `teams.json` | `-1`, `43922`, `43946` | `43969`, `43922` |

- 33 nomes existem só em 2026 (por exemplo `AttemptAtGoalFromCorner`,
  `AttemptAtGoalFromCross`, `AvgSpeed`, `BallRecoveryTime`, `CleanSheets`,
  `DirectRedCards`). Só 2 existem apenas em 2022 (`GoalkeeperGoalPreventions`,
  `GoalsConcededFromAttemptAtGoalAgainst`).
- Em 2022 o time `-1` tem uma única métrica, `Possession` (0,129). Parece ser a
  posse disputada, sem dono. Não foi confirmado.
- Consequência para a ingestão: não dá para assumir um conjunto fixo de colunas;
  o armazenamento deve ser por `(nome, valor)`, não uma coluna por métrica, e deve
  aceitar a chave `-1`, que não é um time.

### O que outros projetos observaram

Lido o código dos cinco repositórios mais populares que usam a `fdh-api`:

- **`estiens/world_cup_json`** (`app/models/json_stat.rb`): acha o `IdIFES` por
  chute (`128020 + número da partida`) e sonda de -20 a +20 até a resposta ter os
  times, porque o número não é exato. Hoje basta ler `Properties.IdIFES`. Esse
  código também indexava `teams.json` pelo **código FIFA de 3 letras**
  (`ARG`), e hoje a chave é o `IdTeam` numérico: o formato mudou desde 2022/2023,
  o que confirma que a API não é estável. Ele também mapeou
  `LinebreaksCompletedAllLines` como "tackles" (a métrica `Tackles` não existe),
  uma tradução questionável.
- **`tonyelhabr/sports_viz`**: usa `stats/match/{IdIFES}/players.json` na Copa
  Feminina 2023 (edição `285026`) e na Copa Sub-20 (edição `284700`), então a
  rota serve para outras competições. Comenta que o `IdMatch` "não faz join com
  as estatísticas" e que o `IdIFES` faz. Num jogo da Sub-20 (`137442`) viu
  registros **duplicados** da mesma métrica para o mesmo jogador (`TotalDistance`)
  e resolveu ficando com o maior valor. **Não reproduzi duplicatas** nas finais de
  2022 e 2026 (0 pares repetidos), mas a ingestão deve tolerá-las. Usa
  `TimePlayed` para normalizar por 90 minutos.
- **`Bustami/efi-fifa-data-wc-2026`**: percorre os jogos pelo `IdIFES` com
  `Sys.sleep(2)` entre chamadas (cautela com taxa de requisições, sem limite
  conhecido).
- **`stiles/notebooks`** (Copa 2022): lê `season/255711/team/{id}.json` com
  `pd.read_json`, que gera 3 colunas, as da tripla `[nome, valor, isPostMatch]`;
  descarta a terceira.
- **`liverday/world-cup-api`**: só cria um cliente `axios` com a `fdh-api` como
  base (`statsApi`), sem rotas, então não traz informação nova.

### Comportamento do servidor

- Host estático atrás da Akamai, com `Access-Control-Allow-Origin: *`.
- `Cache-Control: max-age=10`: os dados se atualizam quase em tempo real durante
  um jogo.
- Qualquer caminho inexistente devolve `404` com corpo de 10–11 bytes
  (`Not found`). A raiz e `/v1` também.
- Sem documentação: `/swagger`, `/swagger.json`, `/openapi.json`, `/docs`,
  `/api-docs`, `/health`, `/robots.txt`, `/sitemap.xml` e
  `/.well-known/security.txt` devolvem `404`.

### Riscos

- API **não documentada**: pode mudar sem aviso.
- Não foi verificado se os termos da FIFA permitem usá-la fora do site oficial.
- O formato foi confirmado só para as edições e jogos citados no topo.

---

## 3. Mapa de IDs entre as fontes

| ID | Origem | Uso |
|---|---|---|
| `IdMatch` | `api.fifa.com` | Chave de partida em todo o projeto |
| `IdIFES` | `Properties.IdIFES` de `live/football` e de `calendar/matches` (os dois dão o mesmo valor; conferido na final de 2026 e na de 2022) | Chave de partida na `fdh-api` |
| `IdSeason` | `api.fifa.com` | Igual nas duas APIs (`285023`, `255711`) |
| `IdTeam` / `IdPlayer` | `api.fifa.com` | Igual nas duas APIs (`43969` = Espanha, `229397` = Messi) |
| `PlayerPicture.PictureUrl` | `api.fifa.com` e `powerranking` | Foto em `digitalhub.fifa.com/transform/{uuid}/{Nome}_{id}` |

Hoje o projeto não guarda o `IdIFES`. Para consumir os stats por partida, é
preciso gravá-lo na ingestão (ou buscá-lo em `live/football` a cada leitura).

---

## 4. Outros hosts vistos no site

| Host | O que é | Verificado |
|---|---|---|
| `digitalhub.fifa.com` | Fotos de jogadores (`PlayerPicture.PictureUrl`) | Sim, na issue #52 |
| `cxm-api.fifa.com/fifaplusweb/api` | API de conteúdo do site (`themePalette`) | Só a menção na página; não testada |
| `api.fifa.com/api/v3/geo/esigeo.json` | Dado geográfico usado pelo site | Só a menção no bundle; não testada |

## 5. Fontes de terceiros (não verificadas)

Citadas no `DATA_SOURCES.md` de `Jwuthri/WorldCup2026`. **Não foram testadas.**
Incluídas só como ponto de partida.

- `365scores` (`webws.365scores.com`): nota de jogador, mapa de calor e xG por chute.
- `Sofascore` (`www.sofascore.com/api/v1`): bloqueia curl por fingerprint TLS.
- Relatórios PDF pós-jogo no FIFA Training Centre.

---

## 6. Reproduzir

```bash
# IdIFES de uma partida
curl -s "https://api.fifa.com/api/v3/live/football/400021543?language=en" \
  | python3 -c "import sys,json; print(json.load(sys.stdin)['Properties']['IdIFES'])"

# Estatísticas por time na partida
curl -s https://fdh-api.fifa.com/v1/stats/match/151710/teams.json

# Todos os times da edição
curl -s https://fdh-api.fifa.com/v1/stats/season/285023/teams.json

# Ranking de desempenho da partida
curl -s https://fdh-api.fifa.com/v1/powerranking/match/151710.json
```

## 7. Referências

- Issue #54: tipos de estatística de time e de jogador (fonte candidata: `fdh-api`).
- Issue #52: fotos e lista de técnicos.
- `stiles/world-cup`: usa as rotas de edição da `fdh-api` (`/stats/season/{season}/team/{idTeam}.json` e `/players.json`).
- `Jwuthri/WorldCup2026` (`DATA_SOURCES.md`), `estiens/world_cup_json`,
  `tonyelhabr/sports_viz`, `bimbocant/world_cup_analyzr`,
  `Bustami/efi-fifa-data-wc-2026`: usam as rotas de partida com `IdIFES`.
- `stiles/notebooks` (Copa 2022): usa as rotas de edição. `liverday/world-cup-api`
  só define o cliente HTTP, sem rotas.
