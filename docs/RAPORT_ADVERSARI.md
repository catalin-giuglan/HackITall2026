# Raport de amenințări (5 decembrie, seara)

Botul A = cel din `concurs/` (commit `a1af21c`). Meciuri locale: 20 de echipe, 40 de avanposturi,
500 de tick-uri de 0,5 s, runde de 3 s, 100.000 la start (unde nu scrie altceva), contracte de cel
mult 10% din meci. Reguli verificate în server: o echipă depășită poate licita din nou, doar
liderul rundei e blocat (`AuctionService.java:183-188`); există o singură marfă; încărcarea de
hartă nu permite hazarduri sau perturbări.

## Pe scurt

1. **Confirmat:** A pierde în fața adversarilor care dau mult și târziu pe un avanpost foarte bun
   și păstrează destul pentru al doilea.
2. **Cea mai bună contramăsură găsită:** varianta D (jos). Mai bună în 14 din 20 de perechi,
   diferență mediană circa +26%, dar **pe hărțile de confirmare a ratat regula** (8 din 12, cerute 9)
   și a ieșit mai slabă într-unul din cele trei grupuri de adversari.
3. Calificare 100% în toate meciurile din raport.

## Cei mai puternici adversari

Mediul `pro`, 8 hărți, rulare `20261205-220348`, comparați cu A în același meci:

| adversar | peste A | diferență medie | ce face |
|---|---|---|---|
| `aprovizionare-expert` | 12 din 16 (75%) | +36% | licitează în pași până la 52%, al doilea sigur, aprovizionare atentă |
| `campion` | 17 din 24 (71%) | +37% | 60% pe primul, în ultima secundă, preferă zone libere |
| `premium` | 16 din 24 (67%) | +56% | până la 66% pe un avanpost foarte bun, aproape tot restul pe al doilea |
| A cu licitație pretențioasă (1,2; 0,45) | 5 din 8 | +36% | |
| `perecheluneta` | 9 din 16 | +31% | |

`profet` (estimează prețurile din istoric) n-a reușit și nu e în mediu. `elita` și `subcotator`
au aprovizionarea defectă și nu sunt un test valabil.

## Scenarii pe hărți diferite

`go run ./bench cauta --seed 1 --scenarii 26 --paralel 3`, rulare `20261205-210319-cauta`,
adversarii mai vechi, **un meci pe scenariu** (pistă, nu dovadă). 12 arhetipuri de hartă plus
cea obișnuită.

- A: locul mediu 6,2 din 20; primul în 4, în primele 3 în 9, în primele 7 în 17 din 26; un singur
  avanpost în 3.
- Primul nostru avanpost a avut calitate sub 1 în 17 meciuri din 26.
- Avanposturi foarte bune (calitate ≥ 1,4) existau în 25 de meciuri; n-am luat niciunul în 17.
  Cu unul luat: loc mediu 3,9; fără: 7,2.
- Cele mai slabe: `metropola` (locurile 16 și 12), `pustiu` (14), `foraje-fragmentate` (13).
- `gatuire` (aprovizionare insuficientă): raft gol 50% din timp într-un meci. De urmărit.

Comanda exactă pentru fiecare scenariu e în `TABEL.md` din directorul rulării. Semințele de hartă
de la 900 în sus nu sunt folosite de căutare.

## Varianta D

```
--param firstFraction=0.45 --param qualityExponent=1.5 --param secondFraction=0.6
--param secondMaxBetter=1 --param maxReserveShare=0.34 --param openingShare=0.8
--param bidWindow=1200ms --param firstMinQuality=1.1
```

`maxReserveShare` e reglaj nou (implicit 0,5, adică neschimbat). Programele din A și B **nu îl
au**. D are programul ei în `concurs/D-avanpost-bun/` (sha256 `bc79061b8966`, construit din
`7e9f604` cu modificări necomise).

| probă | D mai bună | diferență mediană | calificare |
|---|---|---|---|
| `pro`, hărți 0, 1, 101–106 (proiectată contra lor) | 6 din 8 | +28% | 100% |
| `amestec`, hărți 901–904 | 3 din 4 | +27% | 100% |
| `pereche`, hărți 901–904 | 4 din 4 | +104% | 100% |
| `puternic`, hărți 901–904 | 1 din 4 | −15% | 100% |

| 20 de perechi la un loc | A | D |
|---|---|---|
| loc mediu din 20 | 8,7 | 5,2 |
| meciuri în primele 7 | 9 | 16 |

Costul lui D: plătește cam dublu la licitație și pierde mai mult pe contracte anulate (circa
40.000 față de 29.000 pe meci în `pro`).

### Validare în timp real

Rulare `20261205-231253-standard-pro`: runde de 10 s, 500 de tick-uri de 2 s, hărțile 0 și 901,
4 meciuri simultane, cu programul identic cu cel din folderul D.

| măsură (2 meciuri de variantă) | A | D |
|---|---|---|
| calificare | 100% | 100% |
| oferte cu runda expirată sau „prea des" | 0 | 0 |
| tick-uri fără decizie, expirări de timp | 0 | 0 |
| cel mai puțin timp rămas la o ofertă | 85 ms | 237 ms |
| loc mediu din 20 | 17,5 | 9,5 |
| scor mediu | 933 mii | 1,76 mil. |

D a fost mai bună pe ambele hărți (+177% și +12%). Două perechi sunt prea puține pentru a compara
puterea; rularea arată că D merge corect la ritmul de concurs. Toate ofertele respinse au fost
`BID_TOO_LOW` (depășite între timp). Latența e locală.

## Puncte slabe

| slăbiciune | când | cine profită | impact măsurat | cauza și locul | contramăsură |
|---|---|---|---|---|---|
| primul avanpost slab, cele foarte bune pierdute | orice hartă cu avanposturi mult peste medie | `premium`, `campion`, boți agresivi | în cele 20 de perechi de mai sus, A e în primele 7 în 9 meciuri, D în 16 | limită 30% × calitate, rezervă până la jumătate din cash, pași în ultimele 2 s: `internal/brain/auction.go` (`BidLimit`, `DecideBid`) | D |
| al doilea avanpost prins greu | rivali care păstrează bani | aceiași | inclus în D, neizolat | `secondFraction` 0,25 și `secondMaxBetter` 0,4: `settings.go` | D |
| oferta minimă ia un avanpost slab | nimeni nu licitează și marja e mică | cine așteaptă | `mustMinQuality=0.7` n-a ajutat | `safety.go`, `auction.go` | nedovedită |
| aprovizionare insuficientă | foraje mici față de cerere | necunoscut | un singur meci, raft gol 50% | `supply.go` | de verificat |

## Ce nu s-a testat

- Latență de rețea reală și echipe reale.
- Arhetipurile au cel mult câte două meciuri fiecare.
- Ordinea la licitație o trage serverul; nu s-a putut impune devreme sau târziu.
- Contribuția aprovizionării adversarilor n-a fost separată de a licitației lor.
- Nicio revizuire independentă a codului adversarilor.

## Reproducere

Din `playbot` (adversarii noi și codul pentru D nu sunt încă pe Git; rivalii cer
`bench/baselines/concurs`):

```powershell
go run ./bench cauta --seed 1 --scenarii 26 --paralel 3
```

```powershell
go run ./bench run --profil standard --mediu pro --harti 0,1,101,102,103,104,105,106 --ticks 500 --tick-ms 500 --runda 3 --meciuri 8 --paralel 4 --micro=false --variante "concurs,curent:--param firstFraction=0.45 --param qualityExponent=1.5 --param secondFraction=0.6 --param secondMaxBetter=1 --param maxReserveShare=0.34 --param openingShare=0.8 --param bidWindow=1200ms --param firstMinQuality=1.1"
```
