# Plan de research: cum decide botul acum și ce putem încerca

Starea codului din 4 decembrie 2026. Aici nu se schimbă nimic în cod: documentul e pentru gândit și ales ideile. Cum măsurăm o idee: `playbot/bench/README.md`.

## 0. Unde sunt banii

Scorul unui meci = cash + stoc (la cel mai ieftin preț de foraj) + rambursarea contractelor încă vii.

Din benchmark-ul standard (`v1`, 24 de rezultate, 150 de tick-uri):

| | valoare |
|---|---|
| scor median | 685.000 (de la 504.000 la 1.063.000) |
| plătit la licitație | 59.000 din 100.000 |
| cash mediu în timpul jocului | 316.000 |
| preț de vânzare / cost pe unitate livrată | 43,4 / 22,6 |
| ocupare raft / tick-uri cu raft gol | 19% / 3,8% |
| contracte activate / bani pierduți pe anulări | 93% / 12.500 (1,6% din valoarea contractată) |
| plătit peste lista de preț | 33.500 |
| oferte trimise / respinse ca depășite | 18 / 8,6 |
| runde pierdute deși prețul final era sub limita noastră | 3,8 pe meci, aproape toate în fața altor copii ale botului (vezi mai jos) |

**Corectură (5 decembrie):** rândul despre rundele pierdute sub limită nu arată că oferim prea puțin sau la momentul greșit. Din 218 astfel de runde în rularea standard, 215 au fost câștigate de alte copii ale botului nostru din același meci (în 189, prețul era egal cu limita); adversarii au luat 3.

Ce sugerează (ipoteze, nu concluzii):

- **Banii sunt o problemă doar la început.** După primele tick-uri avem de câteva ori mai mult cash decât ne trebuie.
- **Alegerea avanpostului contează cel mai mult.** Plata la licitație e cam 8% din scorul final; un avanpost mai bun aduce profit la fiecare tick.
- **Pierderile din contracte sunt mici.** Un reglaj acolo poate aduce puțin.
- **Zgomotul e mare.** Aceeași versiune contra ei însăși a dat pe meci între −22% și +43% (mediană +0,9%).

## 1. Reguli ale serverului de care depinde totul

**Un tick**, în ordine: livrări din contractele active → se activează contracte din coadă → expiră contracte → vânzare → reputație.

- Un contract de `d` tick-uri se plătește integral la semnare și livrează cel mult de `d−1` ori (dacă stă în coadă, mai puțin).
- Coada unui foraj se servește după prețul oferit, descrescător. Contractul intră doar dacă toată cantitatea pe tick încape în capacitatea liberă.
- Ce nu încape pe raft se pierde.
- Anularea întoarce valoarea rămasă minus 20%. Un contract expirat în coadă nu întoarce nimic.

**Cererea:** locuitorii unei zone se împart între avanposturile cu proprietar, proporțional cu reputația. Fiecare client vrea 1,5 unități. Cumpără partea `1 − preț/R`, unde `R = 3 × media prețurilor forajelor`.

**Reputația** (de la 3, între 0,5 și 5), pe tick:

- servim cel puțin 80% din cererea dispusă: cel mult **+0,004**;
- servim mai puțin: până la **−0,04** (de zece ori mai mult);
- preț față de media zonei (doar unde vând cel puțin două avanposturi): 10% mai ieftin ≈ **+0,005**.

## 2. Licitația

Cod: `valuation.go` (cât valorează), `auction.go` (cât și când oferim), `pool.go`, `safety.go`, `luck.go`.

### 2.1 Cum evaluează un avanpost

1. **M** (cererea la preț zero): pentru fiecare zonă a lui, `populație / (1 + alte avanposturi așteptate acolo) × 1,5`. Unul vândut contează 1; unul nelicitat contează cu șansa să fie cumpărat.
2. **Prețul de profit** `(R + cost)/2`, ridicat dacă raftul nu ajunge; **vânzări/tick** = cererea la acel preț, cel mult cât raftul.
3. **Profit/tick** = vânzări × (preț − cost).
4. **Calitate** = profitul lui / profitul unui avanpost mediu de pe hartă. 1 = mediu.

Exemplu cu forajele hărții de test: R ≈ 65, cost ≈ 19, preț de profit ≈ 42, deci vindem cam 35% din M.

### 2.2 Cât suntem dispuși să dăm (limita)

| pas | primul avanpost | al doilea |
|---|---|---|
| parte din cash pentru unul mediu | 30% | 25% din ce a rămas |
| calitate minimă | 0,7 | 0,9 |
| calitate maximă luată în calcul | 2 | 2 |
| comparația cu ce urmează | partea înmulțită cu 0,75 … 1,25 | la fel, dar **nu cumpărăm** dacă peste 40% din rest e mai bun |
| bani opriți pentru contracte | un contract (cel mult jumătate din cash) | două contracte (idem) |

`limita = min(cash × parte × calitate, cash − bani opriți)`

Excepții:

- în ultima treime de runde dispare calitatea minimă;
- fără niciun avanpost și fără rezervă de runde, limita e **60% din cash**.

Exemplu: 100.000 cash, primul avanpost, calitate 1,2, cel mai bun dintre cele rămase → `100.000 × 0,30 × 1,25 × 1,2 = 45.000`.

### 2.3 Când și cât oferim

- Doar în ultimele **2 secunde** ale rundei (sau jumătate din rundă, dacă e mai scurtă).
- Prima ofertă: **50% din limită**. Apoi: oferta curentă **+ 1/6 din limită**; dacă sare peste limită, oferim exact limita.
- Cât conducem nu oferim; dacă suntem depășiți, oferim din nou. Între două oferte trec 600 ms, deci încap cam 3.
- Nu oferim peste cash-ul celui mai bogat rival care mai poate cumpăra; dacă nu mai poate nimeni, oferim minimul.
- Întâmplare (`--variatie 0.15`): sumele ±15%, fereastra tăiată cu până la 30%, trasă o dată pe rundă. Limita nu se schimbă.

### 2.4 Siguranța „cel puțin un avanpost”

`rezerva = runde rămase − locuri libere ale celorlalți`. Dacă n-avem nimic și rezerva e cel mult 1, nu lăsăm runda fără ofertă (oferim minimul). La rezervă 0 ne luptăm cu 60% din cash. Același lucru dacă am intrat în mijlocul licitației.

### 2.5 Ce NU ia în calcul

- Prețurile la care s-au închis rundele anterioare.
- Cum licitează fiecare rival (știm doar cash-ul și câte avanposturi are).
- **Lungimea meciului**: limita depinde de calitate, nu de câte tick-uri vom încasa.
- Că al doilea avanpost poate fi în aceeași zonă cu primul decât prin M (am verificat: nu a schimbat nimic când se vând toate).

### 2.6 Idei de cercetat

| # | idee | întrebarea | ce urmărim în raport |
|---|---|---|---|
| L1 | `firstFraction` 0,40 / 0,50 | plătim prea puțin pe avanposturile bune? | scor, plătit la licitație, runde pierdute sub limită |
| L2 | `firstMinQuality` 0,9–1,1 | merită să așteptăm unul mai bun? | scor, calificare, cel mai slab scor |
| L3 | `openingShare`, `raiseShare` | pași mari de la început sau mulți mici? | oferte respinse, prețul plătit |
| L4 | `bidWindow` 1 s / 3 s (3 s cere runde de cel puțin 6 s) | pierdem runde pentru că oferim prea târziu sau prea devreme? | scor, runde câștigate, `ROUND_EXPIRED` (cu `--latenta`) |
| L5 | limita în funcție de prețurile închise până acum | putem învăța cât de agresivă e masa? | scor, runde câștigate |
| L6 | limita în funcție de `profit/tick × tick-uri` | cât merită un avanpost într-un meci lung? | scor la `--ticks 300` și 600 |
| L7 | `secondFraction`, `secondMaxBetter`, `poolSwing` | al doilea: mai devreme sau mai bun? | scor, avanposturi la final |

Atenție: în modul mixt o variantă agresivă ia avanposturile bune **de la referință** și pare mai bună decât este. Schimbările de licitație se confirmă cu `--mod separat`.

## 3. Contractele

Cod: `supply.go`, apelat din `runner.go` o dată pe tick.

### 3.1 Cum merge acum

1. Cumpărăm o singură marfă, cea a celui mai ieftin foraj.
2. Pentru fiecare avanpost: `de comandat = vânzări estimate la prețul de profit − ce vine deja − surplusul din stoc/d`. Sub 10% din vânzări nu comandăm.
3. Durata `d`: 20 de tick-uri (`--contract-dur`), micșorată dacă serverul refuză (maximul e 10% din meci) sau dacă meciul se termină mai repede.
4. Dacă banii nu ajung pentru toate: contracte mai scurte (minim 5).
5. Forajele în ordinea prețului pe care îl oferim; comanda se împarte după capacitatea liberă. Dacă toate sunt pline, stăm la coadă la cel mai ieftin cu +1.
6. Contract rămas în coadă: la forajul respectiv oferim +1 peste listă (maxim +6; scade cu 1 la 40 de tick-uri fără blocaj).
7. După 3 tick-uri în coadă îl anulăm.

Exemplu: vânzări 70/tick, stoc 20, nimic pe drum, d = 15, preț 18 → comandăm 70/tick, plătim `70 × 18 × 15 = 18.900`, primim 14 livrări, adică 19,3 pe unitate.

### 3.2 Ce NU ia în calcul

- Nu ține stoc de siguranță.
- Nu știe când se termină meciul dacă nu dăm `--playing-ticks`: ultimele contracte rămân vii și se întorc minus 20%.
- Primul avanpost din listă ia banii primul, nu cel mai profitabil.
- Un singur sortiment, chiar dacă harta ar avea mai multe.
- Nu vede coada altora (serverul o ascunde implicit).

### 3.3 Idei de cercetat

| # | idee | întrebarea | ce urmărim |
|---|---|---|---|
| C1 | `--contract-dur` 10 / 40 | contracte scurte (flexibile) sau lungi (mai ieftine pe unitate)? | scor, cost pe unitate livrată (se testează fără cod) |
| C2 | stoc de siguranță de 0,5 tick | scădem rafturile goale? | tick-uri cu raft gol, reputație, scor |
| C3 | `maxPremium`, `premiumDecayTicks` | plătim prea mult ca să prindem forajul? | plătit peste listă, activare % |
| C4 | adaos +1 din primul contract | evităm blocajele de la început? | așteptare în coadă, anulări |
| C5 | `stuckQueueTicks` 2 / 5 | anulăm prea repede sau prea târziu? | pierdut pe anulări |
| C6 | întâi avanpostul cu marja mai mare | contează la începutul meciului? | scor, cash mediu în primele tick-uri |
| C7 | oprire sau scurtare la final | cât pierdem fără durata meciului? | rambursabil din contracte la final |

## 4. Prețurile

Cod: `pricing.go`. Se pune înaintea contractelor, la fiecare tick.

### 4.1 Cum merge acum

`preț = max( preț de profit, preț de raft, cost )`, rotunjit în sus.

- **Preț de profit** = `(R + cost)/2 × (1 − reducerea)`.
- **Preț de raft** = `R × (1 − (stoc + ce vine)/M)`: dacă avem puțină marfă, scumpim ca să nu rămânem goi.
- **cost** = media a ce am plătit pe contractele vii.
- **M** vine din locuitorii și reputațiile de acum, înmulțit cu un **factor învățat**: după fiecare tick comparăm cât am vândut cu cât am prognozat (învățare 0,2, între 0,5 și 1,5).
- **Reducerea** (0 … 15%, pas 1%): crește când reputația noastră e sub media zonei, scade când e peste; 0 fără rivali.
- Avanpost abia câștigat: preț R (nu dăm marfa gratis).

Exemplu: M = 200, R = 65, cost 19. Preț de profit 42. Cu 40 de unități: preț de raft 52 → punem 53. Cu 100 de unități: preț de raft 33 → rămâne 43.

### 4.2 Ce NU ia în calcul

- Prețurile rivalilor (serverul nu le arată implicit).
- Efectul pe termen lung al reputației: prețul maximizează profitul de **acum**.
- Cât a mai rămas din meci (la final reputația nu mai valorează nimic).

### 4.3 Idei de cercetat

| # | idee | întrebarea | ce urmărim |
|---|---|---|---|
| P1 | preț de profit cu 5–10% mai jos la început | reputația câștigată aduce destui clienți cât să merite? | reputație finală, venit, scor |
| P2 | `maxDiscount` 0 / 0,30 | merită războiul de preț? | parte din reputația zonelor, scor |
| P3 | `discountStep`, `learnRate` | reacționăm prea încet sau oscilăm? | CSV-ul din `--log-file`: coloanele `reducere`, `factor` |
| P4 | preț mai mare spre final | încasăm mai mult când reputația nu mai contează? | venit, stoc la final |
| P5 | preț de raft mai prudent (ex. păstrează 10% din stoc) | scade penalizarea de reputație? | tick-uri cu raft gol, reputație |

## 5. Cum abordezi o idee

Completează înainte să atingi codul:

```
Idee:
Ce cred că se întâmplă acum (și ce număr din raport o arată):
Ce schimb (o singură valoare):
Ce aștept să se miște și cu cât:
Cum o resping:
Comanda de benchmark:
Rezultat și decizie:
```

Reguli:

- O singură schimbare odată.
- Dacă efectul așteptat e sub 10%, folosiți `--meciuri 12` sau mai mult.
- Reglați pe `standard` (hărțile 0 și 1); confirmați pe `validare`, pe care nu reglați.
- Încercați valorile la capete (de exemplu 0,15 și 0,50) înaintea pașilor mici: dacă nici capetele nu schimbă nimic, valoarea nu contează.
- Testați și condițiile de la concurs: `--tick-ms 2000`, `--latenta 80ms`, `--ticks` mai multe, `--harti` noi.

## 6. Ordinea propusă

1. **L1, L2** — probabil efectul cel mai mare.
2. **L4** cu `--latenta` — pierdem runde din cauza momentului ofertei?
3. **P1, C1** — C1 se testează fără să scriem cod.
4. **L6, C7** — depind de lungimea meciului; de aflat de la organizatori.
5. Restul, dacă rămâne timp.

Întrebări deschise pentru organizatori: câte tick-uri are un meci, cât ține o rundă de licitație, cash-ul de start, ce date despre rivali sunt vizibile.
