# Plan: înțelegerea proiectului și botul Spice Rush

Surse: codul din repo, [GAME_MANUAL.md](GAME_MANUAL.md), [README.md](../README.md) și rezumatul prezentării (PDF).

## 1. Jocul pe scurt

`LOBBY → AUCTION → PLAYING → FINISHED`

- **Licitație:** 100.000 la start, maxim 2 avanposturi, fiecare avanpost se scoate o singură dată. Nu îți poți ridica propria ofertă cât timp conduci, dar poți licita din nou dacă ești depășit. La egalitate rămâne prima ofertă.
- **Tranzacționare:** semnezi contracte cu forajele (plată integrală în avans) și setezi prețul de vânzare.
- **Scor:** `cash + stoc × cel mai mic preț de foraj + rambursarea contractelor vii (minus 20%)`. Prețul avanpostului e pierdut.
- **Concurs:** duminică, 3 runde cu scor cumulat; primele 7 echipe fac pitch; 70% concurs, 30% pitch.

## 2. Unde te uiți în cod

| Ce vrei să înțelegi | Fișier (în `game-server/src/main/java/com/hackathon/retail/`) |
|---|---|
| Ordinea dintr-un tick, cererea, reputația | `service/SimulationEngine.java` |
| Contracte și validări | `service/ContractService.java`, `service/ContractRefundCalculator.java` |
| Licitație | `service/AuctionService.java` |
| Scor | `service/ScoringService.java` |
| Parametri impliciți | `config/GameProperties.java` |

Pentru bot: `playbot/internal/client/` (API + SSE), `playbot/internal/game/state.go` (stare), `playbot/internal/strategy/naive.go` (decizii).

## 3. Slăbiciuni ale botului de referință

1. În jocul local de 50 de tick-uri, serverul acceptă contracte de cel mult 5 tick-uri. Botul folosește implicit 5. Pentru alte setări de joc, ajustează `--contract-dur` în funcție de limita serverului.
2. Dacă e depășit la prima licitație, nu mai licitează deloc (`pendingBids` rămâne 1) și rămâne fără avanpost.
3. Aprovizionează doar primul avanpost, cu un singur contract.
4. Prețul implicit (1,2 × cost) e mult sub optim, iar 10 unități/tick sunt prea puține.
5. Nu reacționează la reputație, stoc sau rivali.

## 4. Euristici de pornire

Notații: `W` = media prețurilor de listă ale forajelor, `R = 3 × W` (preț la care cererea devine 0; pe harta locală ≈ 65), `c` = cost pe unitate livrată.

| Decizie | Regulă inițială |
|---|---|
| Preț de vânzare | `(R + c) / 2` când ai stoc (≈ 42 local); mai sus dacă rămâi fără stoc, mai jos dacă stocul se adună |
| Cantitate/tick | cât vinzi la prețul ales, corectat cu stocul curent și limitat de capacitatea raftului |
| Durată contract | cât mai lungă permisă, dar nu peste sfârșitul jocului |
| Reînnoire | semnezi înlocuitorul după tick-ul `endTick − 1` |
| Oferta la foraj | prețul de listă; +1, +2 dacă contractul rămâne QUEUED |
| Alegerea forajului | cel mai ieftin cu capacitate liberă |
| Evaluare avanpost | profit estimat pe tick × număr de tick-uri, din populația triburilor, suprapuneri și capacitate |
| Licitație | ofertă maximă = o fracțiune din valoarea estimată; păstrezi bani pentru marfă |
| Final de joc | nu mai semnezi contracte care nu apucă să se vândă |

De ce contează:

- Primul tick al unui contract se pierde în coadă. La durata 5 primești cel mult 4 livrări, deci costul real e cu 25% mai mare. La durata 60 e cu circa 1,7%.
- Penalizarea de reputație pentru lipsă de stoc (până la −0,04/tick) e de 10 ori mai mare decât recompensa maximă (+0,004).
- Prețul relativ afectează reputația doar în zonele unde vând cel puțin 2 avanposturi.

## 5. Arhitectura recomandată: euristici + RL peste ele

RL-ul nu alege direct prețuri și cantități. El reglează câțiva coeficienți ai euristicilor. Se antrenează mult mai repede, iar dacă eșuează rămâi cu un bot funcțional.

Serverul real are minimum 500 ms/tick, deci nu poți antrena pe el. Ai nevoie de un **simulator propriu** care copiază `SimulationEngine`, `ContractService` și `ScoringService`.

**Limbaj:** Python pentru simulator și bot, ca să folosească același cod de decizie. API-ul e REST + SSE, iar clientul Go îți servește ca model.

```
bot/
  client.py      # REST + SSE
  state.py       # starea jocului
  heuristics.py  # decizii cu coeficienți configurabili
  policy.py      # coeficienții: ficși sau învățați
  sim.py         # simulatorul
  train.py       # antrenare
```

**Pas 1, optimizare de parametri (CEM sau algoritm genetic):** cauți cei mai buni coeficienți rulând mii de meciuri simulate. Cere doar NumPy.

**Pas 2, PPO (opțional, `stable-baselines3` + `gymnasium`):**

- **Stare:** tick rămas, cash, stoc/capacitate, reputație, cerere estimată, preț mediu al rivalilor (dacă e vizibil), capacitate liberă la foraje, contracte vii.
- **Acțiuni:** multiplicator de preț, nivel de stoc țintă, primă la oferta pentru foraj.
- **Recompensă:** variația averii nete pe tick; eventual un bonus pentru locul final.
- **Adversari:** bot naiv și variante ale euristicii cu coeficienți aleatori.

Licitația rămâne euristică: se întâmplă o singură dată pe meci și oferă prea puține date pentru RL.

## 6. De cercetat

- [ ] Markov Decision Process: stare, acțiune, recompensă, politică.
- [ ] Cross-Entropy Method pentru căutare de politici.
- [ ] PPO și API-ul `gymnasium.Env`.
- [ ] Residual RL (RL care corectează o euristică).
- [ ] Prețuri dinamice cu cerere liniară; problema „newsvendor” pentru stoc.
- [ ] Licitații cu buget limitat și „winner's curse”.

De întrebat organizatorii: număr de tick-uri și durata unui tick, fracția maximă de contract, strategia de licitație (`SEQUENTIAL` sau `ZONE_PARALLEL`), harta, vizibilitatea prețurilor rivalilor.

## 7. Calendar

Presupune că „duminică” din notițe înseamnă 6 decembrie 2026.

| Când | Obiectiv | Gata când |
|---|---|---|
| Vineri | Rulezi scheletul, joci manual un meci, citești `SimulationEngine` | poți explica un tick |
| Sâmbătă dimineață | Botul cu euristici | bate constant botul de referință |
| Sâmbătă după-amiază | Simulatorul, verificat față de serverul real | aceleași vânzări și reputații pe același scenariu |
| Sâmbătă seară | Optimizare de parametri (CEM) | bate euristica fixă în simulator și pe server |
| Dacă rămâne timp | PPO | îl păstrezi doar dacă bate CEM |
| Duminică dimineață | Fără funcții noi; reconectare SSE, limite de rată, loguri | 3 meciuri la rând fără erori |

Pentru pitch păstrează graficele de antrenare și comparația bot naiv / euristică / bot optimizat.
