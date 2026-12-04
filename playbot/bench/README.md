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
