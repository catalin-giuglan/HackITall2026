# Benchmark: care versiune a botului e mai bună

Comanda joacă meciuri locale cu serverul oficial, pune versiunile botului una lângă alta și scrie un raport cu verdict. Își pornește singură serverul, pe `127.0.0.1` și porturi libere: nu are nicio opțiune de adresă, deci nu poate ajunge la serverul de concurs și nu atinge serverul pornit din IDE.

Cere Go, Java 25 și, la prima rulare, Maven (serverul se construiește o singură dată într-o copie, în `bench/.cache`; se reconstruiește doar când i se schimbă sursele).

## Fluxul de lucru

Toate comenzile se dau din `playbot`.

1. Păstrați versiunea de referință (o dată păstrată nu se mai suprascrie):
   ```powershell
   go run ./bench snapshot v1 --nota "ce contine"
   ```
2. Schimbați **un singur lucru** în cod.
3. Verificare rapidă că merge cap-coadă (~2 minute, cu `go vet`, teste și microbenchmark-uri):
   ```powershell
   go run ./bench run --profil rapid --variante "v1,curent"
   ```
4. Comparația propriu-zisă (6 meciuri la scara concursului, ~20 de minute):
   ```powershell
   go run ./bench run --profil standard --variante "v1,curent" --nota "ce am schimbat"
   ```
5. Dacă raportul zice „MAI BUN”, păstrați-o (`snapshot v2`) și ea devine referința.
6. Înainte de concurs, confirmați varianta aleasă pe hărți nefolosite la reglaj:
   ```powershell
   go run ./bench run --profil validare --mod separat --variante "v1,v2"
   ```

`curent` este codul din directorul de lucru. O opțiune a botului se compară fără cod nou: `"curent,curent:--fara-comparatie"`. Se pot da oricâte variante; prima este referința. `go run ./bench list` arată versiunile păstrate.

## Reglaje de licitație fără cod nou

`cmd/mybot` primește `--param nume=valoare`, de câte ori e nevoie. Fără el, botul decide ca `bot-v1`. Numele și implicitele sunt în `internal/brain/settings.go`; `qualityExponent` peste 1 face limita să crească mai repede cu calitatea (avanpostul mediu rămâne la fel).

```powershell
go run ./bench run --profil standard --variante "v1,curent:--param firstMinQuality=1.0" --paralel 2
```

Două medii: implicit sunt 5 boți din fiecare variantă și 10 adversari de test; cu `--copii 10` toate cele 20 de echipe sunt boți de-ai noștri. Adversarii de test nu se uită la calitate, deci o idee de licitație trebuie să țină în ambele.

## Un singur candidat în mai multe medii (`--mediu`)

Întrebarea: jucând singuri, ca la concurs, suntem buni contra unor rivali foarte diferiți? Fiecare variantă joacă singură, pe același loc, cu aceeași hartă și aceiași rivali. Prima variantă este reperul.

| mediu | cei 19 rivali |
|---|---|
| `slab` | adversarii de test |
| `v1` | 19 boți `v1` |
| `amestec` | câte 2: vânător de top, agresiv, pretențios, zgârcit, grăbit după al doilea, `v1`; plus 7 adversari de test |
| `puternic` | 3 × `v1`, 2 vânători de top, 2 agresivi și 12 adversari independenți (`analist`, `razboinic`, `vanator`) care judecă avanposturile după locuitori, pun preț de profit și comandă cât vând |
| `necunoscut` | câte 3: lunetist cu judecată, totul dintr-odată, pași mici, al doilea scump; plus 7 adversari de test; hărțile 101–103 |

| `amenintare` | câte 2 din fiecare amenințare (`allin`, `sniper`, `vanatorplafon`, `subcotator`, `eficient`, `valoare`, `elita`) plus 5 boți `concurs`: 3 neschimbați, unul îndrăzneț, unul pretențios |
| `contra-<profil>` | 4 copii ale unei singure amenințări plus 15 boți `concurs` (11 neschimbați, 2 îndrăzneți, 2 pretențioși) |

`amenintare` și `contra-*` cer versiunea păstrată `concurs` și 20 de echipe (cu mai puține intră întâi rivalii). Descrierea profilurilor: `adversari/README.md`.

Triere (~3 min pe meci și variantă):

```powershell
go run ./bench run --profil standard --mediu amenintare --meciuri 4 --paralel 2 --micro=false --variante "concurs,curent"
go run ./bench run --profil standard --mediu "contra-sniper,contra-vanatorplafon,contra-elita" --meciuri 2 --micro=false --variante concurs
```

Ca la concurs (~24 min pe meci și variantă):

```powershell
go run ./bench run --profil standard --mediu amenintare --ticks 500 --tick-ms 2000 --runda 10 --bani 100000 --meciuri 2 --paralel 2 --micro=false --variante "concurs,curent"
```

Scenarii mai grele, combinabile: `--capacitate 1.0` (foraje puține), `--bani 60000` (bani puțini), `--harti 101,102` (hărți necunoscute), `--suprapunere 1` (toate avanposturile în două zone; implicit unul din 5).

`puternic` nu intră în `toate`; se cere pe nume. Adversarii lui sunt presupunerile noastre despre echipe bune, nu echipele reale.

Tick-ul de la concurs (2 s) se cere cu `--tick-ms 2000`; un meci de 150 de tick-uri durează atunci cam 7 minute:

```powershell
go run ./bench run --profil standard --mediu puternic --tick-ms 2000 --meciuri 8 --paralel 2 --micro=false --variante "v1,curent:--param maxDiscount=0"
```

`toate` înseamnă `slab,v1,amestec`. `necunoscut` e ținut deoparte: îl rulăm doar la final, pe varianta aleasă, și nu reglăm nimic după el. Stilurile sunt în `field.go`.

O singură dată, pe fiecare calculator:

```powershell
go run ./bench snapshot rivali --micro=false
```

`rivali` este botul cu `--param`, de la care pornesc stilurile (și `v1` trebuie să existe). Păstrat, nu se mai schimbă când schimbăm codul candidatului.

```powershell
go run ./bench run --profil standard --mediu toate --meciuri 8 --variante "v1,curent:--param firstMinQuality=1.0"
```

Durează cam 4 minute pe meci: 3 medii × 2 variante × 8 meciuri înseamnă peste 3 ore, de două ori mai puțin cu `--paralel 2` dacă ajunge memoria. Fiecare mediu are raportul lui; la final se scrie `results/<data>-medii.md`, cu un verdict peste medii: **DE PĂSTRAT** (mai bună în majoritatea), **DE RESPINS** (mai slabă în vreunul) sau **NECLAR**. Un singur rezultat pe meci e zgomotos: „NECLAR” cere mai multe meciuri, nu înseamnă că variantele sunt egale.

## Arhetipuri de hartă (`--arhetip`)

Fără `--arhetip` harta și amprenta scenariului sunt cele de până acum. Un arhetip schimbă populația, rafturile, forajele și apartenența la zone (`adversari/harti.go`); `--harti` dă variante ale aceluiași arhetip, `--populatie` și `--capacitate` îi înlocuiesc implicitele. Nu merge cu `--suprapunere`. Aceeași opțiune există și la `go run ./adversari --echipe 20 --arhetip ...`. Serverul nu are hazarduri în formatul de hartă, deci nu avem.

„realist” / „extrem” sunt aprecierile noastre, față de generatorul serverului (335 de locuitori de echipă, 7 foraje, 21% din avanposturi în două zone).

| arhetip | fel | ce îl deosebește (la 40 de avanposturi) |
|---|---|---|
| `echilibrat` | realist | 10 zone egale de câte 4, fără suprapunere |
| `metropola` | realist | 3 zone centrale cu 60% din populație, rafturi 600; periferie cu rafturi 280 |
| `saracie-de-premium` | realist | 4 avanposturi superioare (singure în zonă), 36 mediocre |
| `coridor` | realist | zone în lanț, avanpostul de capăt e comun cu vecina |
| `insule` | extrem | zone izolate cu 1–2 avanposturi, deci monopoluri locale |
| `gatuire` | extrem | 450 de locuitori de echipă, foraje 0,9 din populație |
| `inegal` | extrem | zone de la 1 la 10 ca populație, rafturi 200–600 |
| `rafturi-mici` | extrem | 500 de locuitori de echipă, rafturi 120–200 |
| `pustiu` | extrem | rafturi 800–1200, 150 de locuitori de echipă |
| `foraje-fragmentate` | extrem | 20 de foraje mici |
| `foraj-scump` | extrem | foraj de ~14 cu 6% din capacitate, restul 30–36 |
| `retea` | extrem | 30 de zone; fiecare avanpost în 2–3 |

## Căutarea de scenarii slabe (`cauta`)

Din `--seed` alege stratificat arhetip (inclusiv `implicit`, harta obișnuită) × sămânță de hartă × capacitate × bani × mediu și joacă **un meci** pe scenariu cu botul `concurs`. Aceeași sămânță dă aceleași scenarii; fiecare nivel apare aproximativ la fel de des.

```powershell
go run ./bench cauta --doar-plan                                   # doar comenzile, fără meciuri
go run ./bench cauta --seed 1 --scenarii 26 --paralel 3            # ~7 min pe meci (500 de tick-uri de 0,5 s, runde de 3 s)
go run ./bench cauta --reia bench/results/<data>-cauta --cele-mai-rele 5 --seminte 2 --paralel 3
```

Al treilea rejoacă cele mai rele 5 scenarii pe câte 2 hărți noi, restul la fel. Se pot restrânge cu `--arhetipuri`, `--campuri` (implicit `amenintare,pereche,amestec,v1`), `--capacitati` (implicit `0,0,1.2,2.5`; 0 = a arhetipului; `gatuire` rămâne mereu pe 0), `--sume` (implicit `100000,100000,60000,150000`), `--varianta curent`.

În `bench/results/<data>-cauta/`: `TABEL.md` (de la cel mai rău: întâi necalificat, apoi locul din 20, apoi scorul față de mediana meciului), `tabel.csv`, `cautare.json` și logurile. Fiecare rând are comanda `go run ./bench run ... --meciuri 1` care îl rejoacă (aceleași condiții, dar altă ordine la licitație).

**Semințe ținute deoparte:** căutarea nu folosește niciodată sămânța de hartă **900 sau mai mare** (nici 101–103), nici mediul `necunoscut`. Le păstrăm pentru verificarea finală a unei schimbări, de exemplu `--arhetip retea --harti 900,901`; nu reglăm nimic după ele.

Limite: „premium” este calitatea estimată de bot în momentul rundei (≥ 1,4), care depinde și de ce s-a vândut până atunci, nu o proprietate fixă a hărții. Sub ~30 de tick-uri contractele cerute de bot sunt refuzate, deci probele scurte verifică doar harta și fluxul. Un singur meci pe scenariu e zgomotos, iar ordinea la licitație o trage serverul. Un rând rău trebuie confirmat cu `--reia` sau cu mai multe meciuri înainte de a schimba botul. Adversarii sunt aceiași, nu se adaptează special arhetipului.

## Urmărim un meci în direct

Varianta reglată joacă drept `Team Alpha`, `v1` drept `Adversar 01`, restul sunt adversari de test. Serverul trebuie pornit (aici pe portul 8081). Comenzile se dau în ordine, în trei terminale, din `playbot`:

1. Adversarii (pregătesc meciul și scriu cheia pentru `v1`):
   ```powershell
   go run ./adversari --server http://localhost:8081 --echipe 20 --rezervate 1 --chei bench/.cache/chei.txt
   ```
2. După „aștept echipele”, deschideți `http://localhost:8081/player/index.html` și conectați-vă cu cheia de spectator (`spectator00000000000000000000000`). Nu folosiți cheia unui bot: i-ați închide fluxul de evenimente.
3. Varianta reglată:
   ```powershell
   go run ./cmd/mybot --server http://localhost:8081 --api-key alpha-key-0000000100000000000000 --playing-ticks 300 --param firstMinQuality=1.0
   ```
4. `v1` (licitația pornește după ce se conectează):
   ```powershell
   .\bench\baselines\v1\mybot.exe --server http://localhost:8081 --api-key ((Get-Content bench\.cache\chei.txt -First 1) -split ' ')[0] --playing-ticks 300
   ```

Durează cam 6 minute. În consolă se văd rundele de licitație, harta cu proprietarii și clasamentul; în terminalul fiecărui bot, calitatea estimată, limita și ofertele lui. Un singur meci nu spune care variantă e mai bună; pentru asta e benchmarkul.

## Profile

| profil | echipe / avanposturi | tick-uri, runda | meciuri | hărți | ce mai face |
|---|---|---|---|---|---|
| `rapid` | 6 / 12 | 60, 3 s | 1 | 0 | `go vet`, `go test`, microbenchmark-uri |
| `standard` | 20 / 40 | 150, 3 s | 6 | 0, 1 (reglaj) | microbenchmark-uri |
| `extins` | 20 / 40 | 300, 5 s | 12 | 0–3 | +80 ms dus-întors și flux tăiat la 45 s |
| `validare` | 20 / 40 | 300, 5 s | 9 | 101–103 (nu reglați pe ele) | — |

Orice valoare se poate schimba: `--meciuri --echipe --avanposturi --ticks --tick-ms --runda --bani --copii --harti --seed --variatie-adversari --populatie --capacitate --fractie-contract --latenta --taie-sse`. `--paralel 2` înjumătățește durata, cu timpii măsurați puțin mai mari. Lista completă: `go run ./bench run --help`.

## Moduri

- `--mod mixt` (implicit): toate variantele joacă în același meci, câte `--copii` boți, cu locurile rotite de la un meci la altul. Aceeași hartă, aceeași ordine la licitație, deci diferențele se văd repede. Dar variantele se concurează între ele.
- `--mod separat`: câte un singur bot de-al nostru pe meci, ca la concurs, cu aceeași hartă și aceiași adversari pentru fiecare variantă. Mai realist și mai zgomotos: cere mai multe meciuri (`--meciuri` este numărul pe variantă).

## Cum citim verdictul

- **RESPINS (regresie)**: calificare mai slabă, meciuri neterminate, evenimente pierdute, tick-uri sărite, mai multe erori API sau scor median mai mic cu peste 5%.
- **MAI BUN**: cel puțin 6 perechi, diferență mediană peste +5% și mai bun în 70% din ele, fără regresii.
- **MAI SLAB**: același lucru, în sens invers.
- **NECONCLUDENT**: diferența e în limita zgomotului. Măriți `--meciuri` sau renunțați la schimbare.
- **PREA PUȚINE MECIURI**: sub 6 perechi nu tragem concluzii.

Este o regulă de decizie, nu o dovadă statistică. Pentru zgomot, rulați o dată aceeași versiune contra ei însăși (`"v1,curent"` fără modificări): diferența care iese atunci este cât puteți obține din întâmplare.

Pragurile se schimbă cu `--praguri fisier.json`, de exemplu `{"minPairs": 8, "minGainPct": 10}` (numele sunt în `stats.go`). `go run ./bench report <director> --praguri fisier.json` reface raportul fără să rejoace.

## Ce rămâne după o rulare

`bench/results/<data>-<profil>/`:

- `RAPORT.md` — scor, calificare, verdict, apoi licitație, aprovizionare, stoc, fiabilitate, timpi și memorie;
- `rezultate.csv` — un rând pe bot și meci; `sumar.json`;
- `clasament.csv` — toate echipele din fiecare meci (fel, profil sau stil, scor, statut, avanposturi); în raport, secțiunea „Cine a terminat peste candidat” le ordonează după cât de des ne întrec;
- `run.json` — tot, inclusiv versiunile (commit, sha256), configurația și ordinea licitației;
- `matches/NN/` — logurile serverului, adversarilor și boților, plus măsurătorile fiecărui bot.

`bench/results/istoric.csv` adaugă câte un rând pe variantă la fiecare rulare. Între rulări comparați doar rândurile cu același `scenariu`.

Rezultatele, versiunile păstrate și cache-ul nu intră în git. Pentru a le muta pe alt calculator copiați `bench/baselines`.

## Profilare (oprită implicit)

Botul are `--metrics f.json`, `--cpuprofile f.pprof` și `--trace f.out`. Dintr-o variantă: `"curent:--cpuprofile cpu.pprof"` scrie profilul în directorul meciului (toți boții variantei scriu în același fișier, deci cu `--copii 1`). Pentru funcțiile de decizie:

```powershell
go test -run XXX -bench AuctionDecision -benchmem -cpuprofile cpu.pprof ./internal/brain
```

## Limite

- Adversarii sunt profilurile din `adversari/`. Scorurile nu prezic concursul; contează diferența dintre versiunile noastre.
- Ordinea la licitație o trage serverul și nu se poate fixa.
- „est” în raport = dedus din stoc de la un tick la altul. Cererea neîndeplinită nu se poate afla deloc.
- Penalizarea la anulare e presupusă 20% (implicitul serverului).
- Detectorul de curse nu merge fără compilator C.
- Dacă închideți forțat comanda (nu cu Ctrl+C), pot rămâne procese `java` sau `bot*.exe` pornite.
