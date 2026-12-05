# Benchmark 20261205-104635-standard-v1

**Notă:** confirmare, v1

- Scenariu `de4e06ed`: 20 echipe, 40 avanposturi, 150 tick-uri × 500 ms, runde de 3 s, start 100000, hărți [0 1], mod separat, variația adversarilor 0.25, sămânță 1.
- Mediul `v1`: un singur candidat, 19 rivali din boți de-ai noștri și 0 adversari de test.
  - 19 × `v1` (sha256 `326df1de905f`)
- Server construit din surse `4d2c87b1f54d`, Java 25, windows/amd64, 20 nuclee, meciuri simultane: 2.
- Meciuri reușite: 96 din 96.

## Versiuni

| variantă | commit | modificări necomise | sha256 binar | go | opțiuni | notă |
|---|---|---|---|---|---|---|
| `v1` (referință) | ba991ef | false | `326df1de905f` | go1.27.4 |  |  |
| `curent:--param maxDiscount=0` | 1b120c3 | false | `702220b3c01e` | go1.27.4 | --param maxDiscount=0 |  |
| `curent:--param firstMinQuality=1.0` | 1b120c3 | false | `702220b3c01e` | go1.27.4 | --param firstMinQuality=1.0 |  |
| `curent:--param maxDiscount=0 --param firstMinQuality=1.0` | 1b120c3 | false | `702220b3c01e` | go1.27.4 | --param maxDiscount=0 --param firstMinQuality=1.0 |  |

## Scor și calificare

| variantă | boți×meciuri | scor median | scor mediu | cel mai slab | cel mai bun | calificare | duse la capăt | DNQ/DNS/DSQ |
|---|---|---|---|---|---|---|---|---|
| `v1` | 24 | 501150 | 526090 | 369310 | 871599 | 100% | 100% | 0/0/0 |
| `curent:--param maxDiscount=0` | 24 | 534311 | 559376 | 362146 | 766277 | 100% | 100% | 0/0/0 |
| `curent:--param firstMinQuality=1.0` | 24 | 518323 | 531683 | 320695 | 875008 | 100% | 100% | 0/0/0 |
| `curent:--param maxDiscount=0 --param firstMinQuality=1.0` | 24 | 518795 | 543260 | 323509 | 794826 | 100% | 100% | 0/0/0 |

Ordinea variantelor (calificare, apoi mediană, apoi cel mai slab): `curent:--param maxDiscount=0` > `curent:--param maxDiscount=0 --param firstMinQuality=1.0` > `curent:--param firstMinQuality=1.0` > `v1`.

## Verdict față de `v1`

- **curent:--param maxDiscount=0: NECONCLUDENT — diferență mediană +9.1% pe 24 perechi, mai bun în 14, mai slab în 10 (testul semnelor p=0.54)**
  - pe perechi: +41.8%, -15.6%, -0.6%, +7.9%, +27.3%, -3.3%, -18.1%, -6.3%, +45.9%, +0.9%, -1.2%, +15.2%, +38.6%, +14.7%, +55.1%, -50.6%, +10.4%, +32.1%, +42.6%, -1.6%, +72.7%, +15.8%, -16.4%, -41.8%
- **curent:--param firstMinQuality=1.0: NECONCLUDENT — diferență mediană +7.5% pe 24 perechi, mai bun în 13, mai slab în 11 (testul semnelor p=0.84)**
  - pe perechi: +62.0%, -32.8%, +22.4%, -30.1%, -18.8%, -10.3%, -36.6%, +5.2%, -32.9%, +18.6%, -17.9%, -8.6%, +15.3%, +17.5%, +9.9%, -54.8%, +71.5%, +79.4%, +16.8%, +18.4%, -17.1%, +41.9%, +23.7%, -8.3%
- **curent:--param maxDiscount=0 --param firstMinQuality=1.0: NECONCLUDENT — diferență mediană +6.1% pe 24 perechi, mai bun în 13, mai slab în 11 (testul semnelor p=0.84)**
  - atenție: marfă care n-a încăput (estimat): 32 → 84
  - pe perechi: -22.6%, -57.4%, +54.1%, -18.4%, +11.2%, -7.6%, -10.3%, +14.4%, -5.9%, +109.2%, +17.1%, -16.6%, +42.7%, +27.1%, -24.4%, -15.8%, +48.8%, +49.9%, -26.2%, +1.0%, +38.9%, +25.5%, +29.7%, -39.4%

„MAI BUN” cere cel puțin 6 perechi, mediană peste +5% și mai bun în 70% din ele, fără regresii. Este o regulă de decizie, nu o dovadă statistică: p arată cât de ușor ar ieși la fel din întâmplare.

## Trei runde cumulate

Meciurile sunt grupate câte trei, în ordine; statutul este cel mai rău din cele trei.

| variantă | grupe | total mediu pe 3 runde | calificat în toate |
|---|---|---|---|
| `v1` | 8 | 1578270 | 100% |
| `curent:--param maxDiscount=0` | 8 | 1678128 | 100% |
| `curent:--param firstMinQuality=1.0` | 8 | 1595049 | 100% |
| `curent:--param maxDiscount=0 --param firstMinQuality=1.0` | 8 | 1629781 | 100% |

## Rezultat și profit

Medii pe bot și meci. Sursa: obs = observat, der = derivat, est = estimat.

| măsură | sursa | `v1` | `curent:--param maxDiscount=0` | `curent:--param firstMinQuality=1.0` | `curent:--param maxDiscount=0 --param firstMinQuality=1.0` | dif. ultima față de ref. |
|---|---|---|---|---|---|---|
| scor final (avere netă) | obs | 526090 | 559376 | 531683 | 543260 | +3.3% |
| randament față de start, % | der | 426 | 459 | 432 | 443 | +4.0% |
| loc mediu | obs | 10.58 | 9.33 | 9.96 | 9.46 | -10.6% |
| câștigate (parte din meciuri) | obs | 0.125 | 0 | 0.083 | 0 | -100.0% |
| în primii 3 | obs | 0.125 | 0.208 | 0.208 | 0.125 | +0.0% |
| cash final | obs | 524204 | 557027 | 529653 | 541205 | +3.2% |
| venit total | obs | 978519 | 1022343 | 1019286 | 983158 | +0.5% |
| profit din exploatare (scor − start + licitație) | der | 465613 | 505832 | 478760 | 485496 | +4.3% |
| valoarea stocului la final | obs | 1886 | 2349 | 2030 | 2056 | +9.0% |
| rambursabil din contracte la final | obs | 0 | 0 | 0 | 0 | — |

## Licitație

Medii pe bot și meci. Sursa: obs = observat, der = derivat, est = estimat.

| măsură | sursa | `v1` | `curent:--param maxDiscount=0` | `curent:--param firstMinQuality=1.0` | `curent:--param maxDiscount=0 --param firstMinQuality=1.0` | dif. ultima față de ref. |
|---|---|---|---|---|---|---|
| oferte trimise | obs | 28.04 | 26.29 | 23.42 | 23.75 | -15.3% |
| acceptate | obs | 13.88 | 14.04 | 12.83 | 12.54 | -9.6% |
| respinse: depășite | obs | 14.04 | 12.12 | 10.50 | 11.17 | -20.5% |
| respinse: runda expirată | obs | 0.042 | 0.083 | 0.083 | 0.042 | +0.0% |
| respinse: prea des | obs | 0 | 0 | 0 | 0 | — |
| runde câștigate | obs | 1.83 | 1.75 | 1.62 | 1.79 | -2.3% |
| avanposturi la final | obs | 1.83 | 1.75 | 1.62 | 1.79 | -2.3% |
| plătit la licitație | obs | 39523 | 46456 | 47077 | 42235 | +6.9% |
| capital rămas după licitație | der | 60477 | 53544 | 52923 | 57765 | -4.5% |
| runde pierdute sub limita noastră | obs | 7.75 | 6.67 | 4.92 | 5.71 | -26.3% |
| timp rămas la ofertă, mediană (ms) | obs | 1100 | 1125 | 1131 | 1109 | +0.8% |

## Aprovizionare și capital

Medii pe bot și meci. Sursa: obs = observat, der = derivat, est = estimat.

| măsură | sursa | `v1` | `curent:--param maxDiscount=0` | `curent:--param firstMinQuality=1.0` | `curent:--param maxDiscount=0 --param firstMinQuality=1.0` | dif. ultima față de ref. |
|---|---|---|---|---|---|---|
| contracte trimise | obs | 32.71 | 28.79 | 30.33 | 28.42 | -13.1% |
| respinse la trimitere | obs | 0 | 0 | 0 | 0 | — |
| activate, % | obs | 91.74 | 91.89 | 90.66 | 89.63 | -2.3% |
| așteptare în coadă p50 (tick) | obs | 1 | 1 | 1 | 1 | +0.0% |
| așteptare în coadă p95 (tick) | obs | 2 | 2 | 2.12 | 1.92 | -4.2% |
| anulate | obs | 2.67 | 2.54 | 2.79 | 3.08 | +15.6% |
| expirate în coadă | obs | 0 | 0 | 0 | 0 | — |
| valoare contractată | obs | 557696 | 565508 | 593909 | 550005 | -1.4% |
| valoare anulată | obs | 53629 | 58310 | 64190 | 62860 | +17.2% |
| pierdut pe anulări și expirări | est | 10726 | 11662 | 12838 | 12572 | +17.2% |
| plătit peste lista de preț | obs | 24368 | 22903 | 26887 | 24556 | +0.8% |
| cost net al mărfii | der | 514792 | 518860 | 542557 | 499718 | -2.9% |
| unități comandate | obs | 28223 | 28762 | 29959 | 27952 | -1.0% |
| unități livrate | est | 23152 | 23341 | 24158 | 22450 | -3.0% |
| cost pe unitate livrată | est | 22.29 | 22.19 | 22.45 | 22.26 | -0.1% |
| cash mediu în joc | obs | 257928 | 267784 | 256118 | 264047 | +2.4% |
| bani în contracte vii, medie | est | 24066 | 24163 | 25343 | 23464 | -2.5% |
| bani în coadă, medie | obs | 1617 | 1753 | 1866 | 1690 | +4.5% |
| bani în coadă, maxim | obs | 34708 | 34968 | 35602 | 34680 | -0.1% |

## Vânzare, stoc și reputație

Medii pe bot și meci. Sursa: obs = observat, der = derivat, est = estimat.

| măsură | sursa | `v1` | `curent:--param maxDiscount=0` | `curent:--param firstMinQuality=1.0` | `curent:--param maxDiscount=0 --param firstMinQuality=1.0` | dif. ultima față de ref. |
|---|---|---|---|---|---|---|
| unități vândute | est | 23034 | 23198 | 24033 | 22319 | -3.1% |
| preț mediu de vânzare | est | 42.18 | 43.73 | 42.09 | 43.72 | +3.7% |
| ocupare raft, % | obs | 15.29 | 19.59 | 16.31 | 18.41 | +20.4% |
| tick-uri cu raft gol, % | obs | 6.28 | 3.08 | 4.78 | 3.68 | -41.4% |
| unități care n-au încăput | est | 32.04 | 80.88 | 67.50 | 84.38 | +163.3% |
| reputație inițială | obs | 3 | 3 | 3 | 3 | +0.0% |
| reputație medie | obs | 3.25 | 3.22 | 3.25 | 3.22 | -0.8% |
| reputație finală | obs | 3.51 | 3.47 | 3.50 | 3.47 | -1.3% |
| parte din reputația zonelor, % | der | 25.44 | 21.56 | 26.00 | 22.05 | -13.4% |

## Fiabilitate

Medii pe bot și meci. Sursa: obs = observat, der = derivat, est = estimat.

| măsură | sursa | `v1` | `curent:--param maxDiscount=0` | `curent:--param firstMinQuality=1.0` | `curent:--param maxDiscount=0 --param firstMinQuality=1.0` | dif. ultima față de ref. |
|---|---|---|---|---|---|---|
| tick-uri cu decizie | obs | 149 | 149 | 149 | 149 | +0.0% |
| tick-uri fără decizie | der | 0 | 0 | 0 | 0 | — |
| tick-uri duplicate | obs | 0 | 0 | 0 | 0 | — |
| tick-uri vechi | obs | 0 | 0 | 0 | 0 | — |
| decizii amânate: stare incompletă | obs | 0 | 0 | 0 | 0 | — |
| evenimente pierdute | obs | 0 | 0 | 0 | 0 | — |
| flux pierdut | obs | 0 | 0 | 0 | 0 | — |
| coada de evenimente, maxim | obs | 2.92 | 2.96 | 2.88 | 2.92 | +0.0% |
| erori API (toate) | obs | 14.17 | 12.25 | 10.58 | 11.21 | -20.9% |
| erori API fără oferte, % | der | 0 | 0 | 0 | 0 | — |
| expirări de timp | obs | 0 | 0 | 0 | 0 | — |
| răspunsuri 429 | obs | 0 | 0 | 0 | 0 | — |
| avertismente în log | obs | 14.17 | 12.25 | 10.58 | 11.21 | -20.9% |
| erori în log | obs | 0 | 0 | 0 | 0 | — |

## Performanță tehnică (procesul botului)

Medii pe bot și meci. Sursa: obs = observat, der = derivat, est = estimat.

| măsură | sursa | `v1` | `curent:--param maxDiscount=0` | `curent:--param firstMinQuality=1.0` | `curent:--param maxDiscount=0 --param firstMinQuality=1.0` | dif. ultima față de ref. |
|---|---|---|---|---|---|---|
| cereri pe meci | obs | 590 | 555 | 580 | 552 | -6.4% |
| cereri pe secundă | obs | 2.85 | 2.68 | 2.80 | 2.66 | -6.4% |
| latență API p50 (ms) | obs | 3.12 | 3.48 | 2.96 | 3.05 | -2.3% |
| latență API p95 (ms) | obs | 23.79 | 25.12 | 21.13 | 17.42 | -26.8% |
| latență API p99 (ms) | obs | 53.14 | 52.88 | 40.69 | 35.37 | -33.4% |
| latență API maximă (ms) | obs | 163 | 166 | 144 | 134 | -17.8% |
| decizie de licitație p95 (ms) | obs | 0.048 | 0.132 | 0.100 | 0.063 | +32.9% |
| calcul pe tick p50 (ms) | obs | 0 | 0 | 0 | 0 | — |
| calcul pe tick p95 (ms) | obs | 0.768 | 0.796 | 0.813 | 0.773 | +0.5% |
| calcul pe tick maxim (ms) | obs | 1.68 | 1.49 | 1.94 | 1.66 | -0.9% |
| decizie și cereri pe tick p95 (ms) | obs | 7.73 | 6.84 | 7.12 | 6.87 | -11.2% |
| de la tick la ultima cerere p95 (ms) | obs | 10.38 | 9.51 | 9.39 | 9.28 | -10.6% |
| din durata tick-ului, % | der | 2.08 | 1.90 | 1.88 | 1.86 | -10.6% |
| așteptarea unui eveniment p95 (ms) | obs | 4.42 | 4.46 | 2.70 | 1.92 | -56.5% |
| vechimea stării la decizie p95 (ms) | obs | 3.63 | 3.66 | 3.58 | 3.44 | -5.2% |
| procesor (s) | obs | 0.440 | 0.535 | 0.585 | 0.521 | +18.3% |
| procesor mediu, % dintr-un nucleu | obs | 0.213 | 0.259 | 0.283 | 0.252 | +18.4% |
| procesor de vârf, % | obs | 4.49 | 4.04 | 4.23 | 4.32 | -3.8% |
| memorie rezidentă de vârf (MB) | obs | 17.85 | 17.85 | 17.86 | 17.87 | +0.1% |
| heap de vârf (MB) | obs | 2.61 | 2.65 | 2.65 | 2.64 | +1.2% |
| creșterea heap-ului (MB) | der | 0.379 | 0.384 | 0.394 | 0.398 | +4.8% |
| alocări (MB/s) | obs | 0.085 | 0.083 | 0.084 | 0.083 | -1.7% |
| cicluri GC | obs | 8.38 | 8.12 | 8.25 | 8.21 | -2.0% |
| pauze GC total (ms) | obs | 8.12 | 11.20 | 5.96 | 8.36 | +3.1% |
| pauză GC maximă (ms) | obs | 5.48 | 7.27 | 4.00 | 5.72 | +4.3% |
| goroutine, maxim | obs | 11.25 | 11.21 | 11.12 | 11.08 | -1.5% |
| goroutine rămase peste cele de la start | der | 0 | 0 | 0 | 0 | — |

## Latență pe rută

Cereri pe bot și meci, p95 mediu și maximul (ms).

| rută | `v1` cereri / p95 / max | `curent:--param maxDiscount=0` cereri / p95 / max | `curent:--param firstMinQuality=1.0` cereri / p95 / max | `curent:--param maxDiscount=0 --param firstMinQuality=1.0` cereri / p95 / max |
|---|---|---|---|---|
| `DELETE /contracts/{id}` | 2.67 / 17.90 / 29.06 | 2.90 / 22.28 / 98.77 | 3.05 / 22.12 / 112 | 3.22 / 19.43 / 32.73 |
| `GET /game/map` | 2 / 14.03 / 45.59 | 2 / 16.81 / 100 | 2 / 14.75 / 96.05 | 2 / 12.46 / 21.62 |
| `GET /game/state` | 82 / 22.75 / 208 | 82 / 19.40 / 248 | 82 / 14.76 / 299 | 82 / 13.53 / 63.15 |
| `GET /leaderboard` | 80 / 36.75 / 524 | 80 / 40.52 / 351 | 80 / 29.93 / 142 | 80 / 23.67 / 271 |
| `GET /stores/{id}` | 80 / 30.47 / 181 | 80 / 25.88 / 314 | 80 / 25.11 / 187 | 80 / 21.43 / 253 |
| `GET /suppliers` | 151 / 2.70 / 337 | 151 / 2.71 / 124 | 151 / 2.59 / 94.14 | 151 / 2.47 / 28.53 |
| `GET /teams/me` | 81 / 11.68 / 151 | 81 / 12.66 / 175 | 81 / 10.57 / 80.72 | 81 / 8.84 / 121 |
| `POST /auction/bid` | 28.04 / 19.82 / 589 | 26.29 / 11.65 / 86.26 | 23.42 / 11.36 / 80.28 | 23.75 / 8.91 / 39.48 |
| `POST /contracts` | 32.71 / 41.03 / 161 | 28.79 / 72.48 / 722 | 30.33 / 54.53 / 748 | 28.42 / 53.51 / 155 |
| `PUT /stores/{id}/pricing` | 49.42 / 5.91 / 196 | 20.50 / 13.57 / 108 | 46.54 / 5.36 / 26.43 | 19.58 / 9.06 / 48.87 |

## Server și rulări

| meci | hartă | locuri | durată (s) | procesor server (s) | rezultat |
|---|---|---|---|---|---|
| 01 | 0 | 1 | 218 | 144.1 | ok |
| 02 | 0 | 1 | 217 | 141.2 | ok |
| 03 | 0 | 1 | 217 | 139.5 | ok |
| 04 | 0 | 1 | 216 | 129.1 | ok |
| 05 | 1 | 1 | 216 | 119.7 | ok |
| 06 | 1 | 1 | 217 | 118.6 | ok |
| 07 | 1 | 1 | 217 | 165.2 | ok |
| 08 | 1 | 1 | 218 | 160.8 | ok |
| 09 | 0 | 1 | 232 | 171.0 | ok |
| 10 | 0 | 1 | 233 | 171.4 | ok |
| 11 | 0 | 1 | 216 | 145.0 | ok |
| 12 | 0 | 1 | 218 | 145.9 | ok |
| 13 | 1 | 1 | 216 | 128.7 | ok |
| 14 | 1 | 1 | 216 | 136.3 | ok |
| 15 | 1 | 1 | 216 | 156.2 | ok |
| 16 | 1 | 1 | 216 | 151.0 | ok |
| 17 | 0 | 1 | 217 | 151.6 | ok |
| 18 | 0 | 1 | 218 | 144.7 | ok |
| 19 | 0 | 1 | 217 | 139.9 | ok |
| 20 | 0 | 1 | 217 | 150.0 | ok |
| 21 | 1 | 1 | 217 | 125.7 | ok |
| 22 | 1 | 1 | 217 | 137.8 | ok |
| 23 | 1 | 1 | 217 | 150.1 | ok |
| 24 | 1 | 1 | 217 | 144.6 | ok |
| 25 | 0 | 1 | 218 | 140.6 | ok |
| 26 | 0 | 1 | 217 | 131.8 | ok |
| 27 | 0 | 1 | 218 | 135.6 | ok |
| 28 | 0 | 1 | 218 | 137.5 | ok |
| 29 | 1 | 1 | 217 | 143.8 | ok |
| 30 | 1 | 1 | 217 | 144.2 | ok |
| 31 | 1 | 1 | 217 | 145.2 | ok |
| 32 | 1 | 1 | 217 | 127.5 | ok |
| 33 | 0 | 1 | 217 | 129.0 | ok |
| 34 | 0 | 1 | 217 | 142.4 | ok |
| 35 | 0 | 1 | 217 | 144.6 | ok |
| 36 | 0 | 1 | 217 | 142.8 | ok |
| 37 | 1 | 1 | 217 | 138.4 | ok |
| 38 | 1 | 1 | 218 | 150.2 | ok |
| 39 | 1 | 1 | 217 | 142.3 | ok |
| 40 | 1 | 1 | 217 | 140.6 | ok |
| 41 | 0 | 1 | 217 | 143.4 | ok |
| 42 | 0 | 1 | 217 | 148.9 | ok |
| 43 | 0 | 1 | 217 | 146.5 | ok |
| 44 | 0 | 1 | 217 | 143.4 | ok |
| 45 | 1 | 1 | 217 | 133.2 | ok |
| 46 | 1 | 1 | 218 | 139.8 | ok |
| 47 | 1 | 1 | 216 | 223.1 | ok |
| 48 | 1 | 1 | 217 | 227.8 | ok |
| 49 | 0 | 1 | 228 | 249.4 | ok |
| 50 | 0 | 1 | 238 | 266.4 | ok |
| 51 | 0 | 1 | 216 | 123.9 | ok |
| 52 | 0 | 1 | 215 | 137.1 | ok |
| 53 | 1 | 1 | 215 | 141.0 | ok |
| 54 | 1 | 1 | 217 | 124.1 | ok |
| 55 | 1 | 1 | 216 | 120.7 | ok |
| 56 | 1 | 1 | 216 | 124.9 | ok |
| 57 | 0 | 1 | 216 | 139.5 | ok |
| 58 | 0 | 1 | 216 | 134.0 | ok |
| 59 | 0 | 1 | 216 | 134.7 | ok |
| 60 | 0 | 1 | 216 | 130.6 | ok |
| 61 | 1 | 1 | 216 | 130.2 | ok |
| 62 | 1 | 1 | 216 | 135.5 | ok |
| 63 | 1 | 1 | 215 | 121.9 | ok |
| 64 | 1 | 1 | 215 | 133.3 | ok |
| 65 | 0 | 1 | 216 | 141.2 | ok |
| 66 | 0 | 1 | 216 | 128.7 | ok |
| 67 | 0 | 1 | 216 | 125.4 | ok |
| 68 | 0 | 1 | 216 | 135.5 | ok |
| 69 | 1 | 1 | 216 | 134.5 | ok |
| 70 | 1 | 1 | 216 | 135.4 | ok |
| 71 | 1 | 1 | 216 | 133.3 | ok |
| 72 | 1 | 1 | 216 | 134.4 | ok |
| 73 | 0 | 1 | 216 | 125.3 | ok |
| 74 | 0 | 1 | 217 | 148.8 | ok |
| 75 | 0 | 1 | 231 | 206.6 | ok |
| 76 | 0 | 1 | 226 | 149.3 | ok |
| 77 | 1 | 1 | 216 | 137.6 | ok |
| 78 | 1 | 1 | 216 | 137.2 | ok |
| 79 | 1 | 1 | 216 | 125.5 | ok |
| 80 | 1 | 1 | 216 | 126.4 | ok |
| 81 | 0 | 1 | 215 | 127.2 | ok |
| 82 | 0 | 1 | 216 | 139.1 | ok |
| 83 | 0 | 1 | 216 | 146.3 | ok |
| 84 | 0 | 1 | 216 | 145.0 | ok |
| 85 | 1 | 1 | 216 | 137.4 | ok |
| 86 | 1 | 1 | 216 | 132.6 | ok |
| 87 | 1 | 1 | 216 | 140.8 | ok |
| 88 | 1 | 1 | 217 | 135.7 | ok |
| 89 | 0 | 1 | 216 | 137.7 | ok |
| 90 | 0 | 1 | 216 | 135.0 | ok |
| 91 | 0 | 1 | 216 | 140.5 | ok |
| 92 | 0 | 1 | 216 | 134.2 | ok |
| 93 | 1 | 1 | 216 | 129.2 | ok |
| 94 | 1 | 1 | 216 | 136.8 | ok |
| 95 | 1 | 1 | 216 | 140.6 | ok |
| 96 | 1 | 1 | 216 | 130.7 | ok |

## Ce lipsește

- Fără nicio valoare în rularea aceasta: cea mai lungă reconectare (ms).
- Cererea neîndeplinită nu se poate afla: serverul nu o publică.
- Detectorul de curse (`-race`) cere cgo și un compilator C; benchmark-ul nu îl rulează.
- Latențele sunt locale; includ serverul, dar nu o rețea reală.
- Pe Windows ceasul botului avansează în pași de circa 0,5 ms: un calcul mai scurt apare ca 0. Timpii preciși sunt în microbenchmark-uri.
- Adversarii sunt profilurile noastre, mai slabe probabil decât echipele reale: comparați versiunile între ele, nu scorurile cu concursul.

## Reproducere

Din directorul `playbot`:

```
go run ./bench run --profil standard --mediu v1 --meciuri 24 --paralel 2 --micro=false --variante "v1,curent:--param maxDiscount=0,curent:--param firstMinQuality=1.0,curent:--param maxDiscount=0 --param firstMinQuality=1.0" --nota "confirmare, v1"
```

Ordinea la licitație o trage serverul la întâmplare și nu se poate fixa; cea jucată este în `run.json` (`auctionOrder`). Logurile brute sunt în `matches/`.
