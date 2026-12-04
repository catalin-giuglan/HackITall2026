# Research pentru botul Spice Rush

Completează [PLAN_BOT.md](PLAN_BOT.md). Actualizat pe 4 decembrie 2026. Secțiunea 3 din plan (slăbiciunile botului de referință) e parțial depășită: licitația și aprovizionarea au fost reparate între timp.

Faptele din secțiunile 1–3 sunt citite din codul serverului și din [GAME_MANUAL.md](GAME_MANUAL.md). Strategiile deduse din ele **nu sunt încă verificate într-un meci**. Cifrele sunt pentru harta și setările locale.

## 1. Descoperiri care schimbă strategia

### 1.1. Raftul gol nu trebuie să coste reputație

`SimulationEngine` calculează cererea și pentru un raft fără marfă:

- cerere = clienți × 1,5 × (1 − preț / R), unde R = 3 × media prețurilor de listă = 65,57 local;
- dacă cererea e 0, variația de reputație din onorarea cererii e tot 0.

Deci cu **preț ≥ 66** un raft gol nu primește penalizare. Cu 65 rămân câteva unități de cerere și se aplică penalizarea întreagă (−0,04/tick).

Folosire: preț 66 de la câștigarea avanpostului până la prima livrare și în orice pauză de aprovizionare.

### 1.2. Prețul poate raționaliza un stoc mic

Nu pierzi reputație dacă vinzi cel puțin 80% din cerere. Când stocul e mic, urci prețul până cererea încape în stoc:

```
preț = max( (R + c) / 2 ,  R × (1 − stoc / cerere_maximă) )
```

`c` = cost pe unitate livrată; `cerere_maximă` = clienții avanpostului × 1,5. Vânzarea integrală a cererii aduce +0,004 reputație pe tick.

### 1.3. Fără preț, marfa se dă gratis

Prețul se poate pune încă din AUCTION, imediat ce deții avanpostul.

### 1.4. Reputația contează doar în zonele cu rivali

Clienții unei zone se împart după reputație între avanposturile **deținute** din ea. Singur în zonă primești toată populația, indiferent de reputație. Comparația de preț se aplică doar pe unitățile vândute, în zone cu cel puțin 2 vânzători.

### 1.5. Furnizorul ieftin întâi

Toți cei 7 furnizori vând același produs. La preț de vânzare 42 și contracte de 20 de tick-uri:

| Cumperi la | Cost real pe unitate livrată | Câștig pe unitate |
|---|---|---|
| 18 | 18,9 | 23,1 |
| 21,9 (media, ca botul de referință acum) | 23,0 | 19,0 |
| 24 | 25,3 | 16,7 |

La final stocul e evaluat la 18, deci marfa cumpărată la 24 și nevândută pierde 25%.

Pentru botul nostru: umplem furnizorii în ordinea prețului (18, 19, 22) și trecem la următorul doar când capacitatea e ocupată. `GET /suppliers` arată capacitatea folosită. Împărțirea egală e bună pentru adversarii de test, nu pentru scor.

Cererea totală pe harta locală, la preț 42, e de circa 1.450/tick; furnizorii de 18, 19 și 22 au împreună 1.938/tick.

### 1.6. Licitația: închidere fixă, plătești ce oferi

- termenul nu se prelungește niciodată;
- oferta trebuie să fie strict mai mare; la egalitate rămâne prima;
- cât conduci nu îți poți ridica sau retrage oferta;
- între două încercări trebuie 500 ms;
- `GET /leaderboard` arată soldul fiecărei echipe, deci știm cât poate oferi fiecare rival.

Idei de testat:

1. Oferim târziu (în ultima secundă), cu un pas mic peste oferta curentă, până la valoarea noastră. Botul de referință își dă direct limita, deci plătește mai mult decât trebuie.
2. Dacă toți rivalii cu loc liber au sub X bani, X + 1 câștigă sigur.
3. La primul avanpost oferim mai mult și mai devreme: fără avanpost luăm DNQ, iar clasamentul combinat folosește cea mai slabă clasificare din cele 3 runde.

Risc: o ofertă trimisă prea târziu se pierde. Trebuie măsurată latența.

În `ZONE_PARALLEL` putem conduce mai multe runde deodată; le câștigăm pe cele două cu ofertele cele mai mari, adică pe cele mai scumpe.

### 1.7. Contracte și final de meci

- Un contract de durată `d` semnat după tick-ul `t` livrează în tick-urile `t+2 … t+d`: `d−1` livrări.
- Fără pauză: înlocuitorul se semnează după tick-ul `endTick − 1`, dacă furnizorul are capacitate liberă.
- Un contract rămas QUEUED până la `endTick` se pierde fără rambursare.
- Contractele vii la final se rambursează minus 20%, deci nu cumpărăm peste ce putem vinde.
- Nu e nevoie de lichidare la preț mic: stocul rămas valorează 18/unitate, iar prețul bun pentru ultimele tick-uri e (R + 18) / 2 ≈ 42.
- Ce depășește capacitatea raftului la livrare se pierde.

## 2. Ce vede botul

| Informație | De unde | Când |
|---|---|---|
| Sold, scor și venit total ale tuturor | `/leaderboard`, `tick` | oricând / PLAYING |
| Proprietar și reputație pentru fiecare avanpost | `/game/state`, `zone-stats` | oricând / PLAYING |
| Populația zonelor | `/game/state` | oricând |
| Ce avanposturi sunt în fiecare zonă | `zone-stats`; în licitație doar zonele rundei deschise | PLAYING |
| Capacitate folosită la furnizori | `/suppliers` | oricând |
| Prețurile și stocul rivalilor | ascunse implicit | doar dacă organizatorii le activează |
| Setările licitației | `/game/state` → `auctionSettings` | oricând |

Dacă harta e aceeași în toate rundele, botul poate salva după prima rundă apartenența avanposturilor la zone.

## 3. Valoarea unui avanpost

Estimare pentru harta locală: toate cele 24 de avanposturi ocupate, reputații egale, preț 42, cost 18, stoc mereu suficient. Neverificată într-un meci.

| Avanpost | Zone | Vânzări/tick | Profit/tick | La 50 tick-uri | La 600 tick-uri |
|---|---|---|---|---|---|
| Cel mai bun (Malachite) | 2 | 108 | 2.592 | 130.000 | 1.555.000 |
| Median | 1 | 53 | 1.272 | 64.000 | 763.000 |
| Cel mai slab (Duneshade) | 1 | 29 | 696 | 35.000 | 418.000 |

Valoarea crește cu durata meciului, deci oferta maximă trebuie calculată din ea. Cu mai puține avanposturi ocupate, fiecare valorează mai mult.

## 4. Ce spun sursele externe

Am văzut doar rezumatele din căutare, nu lucrările întregi.

- **Reguli sau RL:** [o lucrare despre competițiile Lux AI](https://arxiv.org/html/2402.08112v1) notează că agenții cu reguli au câștigat Halite, Kore și Lux AI sezonul 2; excepția e Lux sezonul 1, câștigat de deep RL.
- **Sniping:** [Roth și Ockenfels](https://www.cs.princeton.edu/courses/archive/spr08/cos444/papers/roth_ockenfels02.pdf) arată că licitațiile cu termen fix atrag oferte de ultim moment. Studiul e pe eBay, unde regula de plată diferă de a noastră (acolo plătești aproape de a doua ofertă).
- **Preț cu stoc limitat:** modelul clasic [Gallego–van Ryzin](https://econpapers.repec.org/RePEc:inm:ormnsc:v:40:y:1994:i:8:p:999-1020) și [recalcularea periodică a prețului](https://arxiv.org/pdf/2009.02861) susțin formula din 1.2, recalculată la fiecare tick.
- **Competiție apropiată:** Trading Agent Competition, Supply Chain Management; vezi [capitolul despre agentul TacTex](https://www.cs.utexas.edu/~TacTex/dpardoe/papers/TacTexChapter.pdf).
- **Optimizare de parametri:** [tutorial Cross-Entropy Method](https://people.smp.uq.edu.au/DirkKroese/ps/aortut.pdf).

## 5. Recomandare

Dacă concursul e duminică, 6 decembrie, au rămas circa două zile.

1. **Bot cu reguli**, în ordinea câștigului așteptat: preț (1.1–1.3), aprovizionare (1.5, 1.7), licitație (1.6).
2. **Verificare** pe server contra botului de referință, câte o regulă pe rând.
3. **Simulator + CEM** doar dacă 1 și 2 sunt gata sâmbătă la prânz.
4. **Fără PPO.**

## 6. Rămas deschis

| Întrebare | Cum aflăm |
|---|---|
| Cât să oferim pentru fiecare avanpost? | calcul din valoare + meciuri |
| Un avanpost foarte bun sau două medii? | meciuri sau simulator |
| Cât stoc tampon ținem? | meciuri cu 0, 0,5 și 1 tick de rezervă |
| Când merită să plătim peste prețul de listă? | meciuri cu furnizori aglomerați |
| Cât de târziu putem oferi în siguranță? | măsurat latența până la server |

**Python sau Go?** Recomand Go dacă renunțăm la antrenare: scheletul are deja conexiunea și starea. Python doar dacă vrem simulator și optimizare cu cod comun.

**De întrebat organizatorii:** număr de tick-uri și durata lor, harta (aceeași în toate rundele?), strategia de licitație și durata rundei, fracția maximă de contract, vizibilitatea prețurilor rivalilor și a cererii din coadă, de unde rulează botul.
