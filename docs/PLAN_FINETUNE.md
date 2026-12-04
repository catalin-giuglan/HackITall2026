# Plan de reglaj pentru versiunea de bază

Punctul de plecare este `playbot/cmd/mybot` cu logica din `playbot/internal/brain`. Merge cap-coadă, dar numerele din ea sunt alese de mână și neverificate.

## 1. Ce știm și ce nu

**Verificat** (harta locală, 24 de avanposturi, 8 echipe, tick de 500 ms):
- câștigă clar contra botului de referință modificat de noi;
- pornit înainte de crearea jocului, prinde licitația;
- oprit forțat în PLAYING și repornit, continuă să cumpere și să vândă;
- fără `--playing-ticks`, află singur durata maximă a contractului.

**Neverificat:**
- 20 de echipe și 40 de avanposturi;
- rețea cu întârziere (locul unde se joacă duminică);
- hartă cu mai multe tipuri de marfă sau cu foraje care nu ajung;
- adversari care licitează în ultima secundă.

Adversarii de test sunt în `playbot/adversari` (șapte profiluri, descrise în README-ul de acolo). Botul de referință original nu cumpără niciun avanpost, deci nu e un adversar util.

### Reparat: contracte anulate în buclă

Când mai multe echipe cereau de la același foraj, contractul nostru rămânea în coadă, îl anulam (penalizare 20%) și îl trimiteam la fel. Acum, după un blocaj, oferim cu 1 mai mult la acel foraj sau trecem la altul (`QueuePremiums` în `supply.go`). Contra celor 7 adversari:

| | Contracte anulate | Scorul nostru |
|---|---|---|
| înainte (2 meciuri) | 70% și 73% | 444.009 și 513.077 |
| după (2 meciuri) | 7% și 10% (câte 4) | 1.167.237 și 1.113.963 |

De verificat la 20 de echipe, unde aglomerația e mai mare.

### Încercare: comparăm avanpostul cu cele rămase (`pool.go`)

12 meciuri locale, 20 de echipe, 40 de avanposturi, 100 de tick-uri a 500 ms, runde de 3 s. În fiecare: 5 boți cu comparația, 5 fără (`--fara-comparatie`), 10 adversari cu variație. Ambele grupe cu `--variatie 0.15`.

| | Fără | Cu |
|---|---|---|
| scor mediu | 437.478 | 478.386 (+9%) |
| scor median | 432.364 | 479.066 (+11%) |
| preț mediu pe avanpost | 26.409 | 32.640 |
| descalificări | 0 | 0 |

„Cu” a avut media mai mare în 8 din 12 meciuri. Decizie: păstrăm, de reverificat cu `poolSwing` și `secondMaxBetter` diferite. Meciurile sunt scurte și boții noștri licitează între ei, deci cifrele nu spun cât ne ajută contra altor echipe. Efectul variației aleatoare asupra scorului nu a fost măsurat.

## 2. Cum măsurăm (înainte să schimbăm ceva)

1. Păstrăm o copie compilată a versiunii de bază:
   ```powershell
   cd C:\Users\Catalin\Desktop\SpiceRush\playbot; go build -o ..\..\baseline.exe .\cmd\mybot
   ```
2. **În același meci** punem jumătate din echipe pe versiunea de bază și jumătate pe varianta nouă. Comparăm scorul mediu al celor două grupe. Așa harta și ordinea licitației afectează ambele la fel.
3. Cel puțin **5 meciuri** pe variantă. Ordinea licitației e aleatoare, un singur meci nu spune nimic.
4. **O singură schimbare** odată.
5. Păstrăm schimbarea doar dacă: scorul median crește cu peste 10%, nicio descalificare, niciun `WARN` nou în log.
6. Notăm fiecare încercare într-un tabel: ce, valoare veche, valoare nouă, rezultat, decizie. Tabelul e bun și la pitch.

Pentru meciuri repetate e nevoie de un script (pornește jocul, boții, adună rezultatele). E primul lucru de făcut.

## 3. Prioritatea 0: să nu pierdem din motive tehnice (toți)

| Ce | Cum verificăm | Gata când |
|---|---|---|
| Meci la scara concursului | hartă cu 40 de avanposturi, 20 de echipe | meci complet, fără `WARN`, avem cel puțin un avanpost |
| Întârziere de rețea | botul rulat de pe alt calculator, prin Wi-Fi sau hotspot | nicio ofertă respinsă cu `ROUND_EXPIRED` |
| Răspunsul `429` | acum nu ținem cont de `Retry-After`; manualul cere | botul așteaptă cât spune serverul |
| Repornire în licitație | oprim și pornim botul în timpul licitației | verificat local: vede că a pierdut runde și, fără avanpost, oferă minimul unde nu oferă nimeni |
| Mai multe mărfuri | hartă cu două categorii | prețuri puse pe toate, cumpără doar una |

## 4. Reglaj pe fiecare om

### Omul 3: licitația (`auction.go`) — primul, are efectul cel mai mare

În meciurile de probă am dat în jur de 63.000 din 100.000 pe cele două avanposturi, iar primul contract a consumat restul.

| Valoare | Acum | De încercat | Ce urmărim |
|---|---|---|---|
| `firstFraction` / `secondFraction` | 0,30 / 0,25 | 0,15 / 0,12 și 0,40 / 0,30 | scor, cash rămas după licitație |
| `firstMinQuality` / `secondMinQuality` | 0,7 / 0,9 | 0,9 / 1,1 și 0,5 / 0,7 | ce avanposturi prindem |
| `openingShare`, `raiseShare` | 0,5 / 0,17 | 0,3 / 0,25 | prețul plătit, runde pierdute |
| `bidWindow` | 2 s | 1 s și 3 s, **cu rețea reală** | oferte expirate, suprasolicitări |
| rezerva pentru marfă (`BidLimit`) | 1 contract pe avanpost | 2 contracte | rafturi goale la început |

Idee de testat separat: să așteptăm intenționat finalul licitației, când ceilalți au locurile pline și ofertăm minimul.

### Omul 1: prețul (`pricing.go`)

Pornim de la CSV (`--log-file`): coloanele `stoc`, `vine`, `pret`, `reputatie`, `M`, `reducere`, `factor`.

| Valoare | Acum | De încercat | Ce urmărim |
|---|---|---|---|
| `maxDiscount` | 0,15 | 0 și 0,30 | reputația și venitul total |
| `discountStep` | 0,01 | 0,03 | cât de repede reacționăm |
| `learnRate` | 0,2 | 0,05 și 0,5 | `factor` stabil, nu oscilant |
| prețul de profit | `(R+c)/2` | cu 5% și 10% mai jos | venit pe tick |

Întrebare de răspuns: reputația mai mare aduce destui clienți cât să merite prețul mai mic?

### Omul 2: contractele (`supply.go`)

| Valoare | Acum | De încercat | Ce urmărim |
|---|---|---|---|
| `--contract-dur` | 20 | 10 și 40 | scor, număr de cereri |
| `shortContract` | 5 | 3 și 10 | cât de repede se umplu rafturile |
| `topUpShare` | 0,1 | 0,05 și 0,25 | contracte mărunte |
| `maxPremium` | 6 | 2 și 10 | anulări, cost pe unitate |
| `premiumDecayTicks` | 40 | 10 și 100 | anulări repetate |
| adaos de la primul contract | 0 | 1 | blocajele de la începutul meciului |
| stoc tampon | fără (surplusul se scade treptat) | 0,5 tick de vânzări | tick-uri cu raft gol |
| final de meci | durată scurtată doar cu `--playing-ticks` | cu și fără | bani blocați la final |

De urmărit: stocul se adună în unele avanposturi (peste 100 de unități la final). De înțeles de ce.

### Comun: evaluarea (`valuation.go`)

Doar după restul: `priorZonesPerStore`, `capacityFactorMin/Max`. Comparăm `M` din licitație cu `M` din primele tick-uri (CSV).

## 5. Ordinea în timp

| Când | Ce |
|---|---|
| Vineri seara | fiecare își citește fișierul și testele; script de meciuri; întrebăm organizatorii ce lipsește (durata meciului, bugetul) |
| Sâmbătă dimineață | prioritatea 0 |
| Sâmbătă, ziua | reglaj în paralel, fiecare pe ramura lui; unim doar ce trece regula din secțiunea 2 |
| Sâmbătă seara | înghețăm codul; 3 meciuri de verificare la scară mare; grafice pentru pitch |
| Duminică dimineață | doar comenzi și verificări, fără cod nou |

## 6. Lista pentru duminică   

1. `go build` făcut dinainte, rulăm executabilul.
2. Adresa și cheia primite, verificate cu `--inspect`.
3. Botul pornit **înainte** de licitație; în log apare `SSE stream connected`.
4. Un singur proces pe cheie (o conexiune nouă o închide pe cea veche).
5. `--playing-ticks` doar dacă știm sigur durata.
6. Alt nume la `--log-file` la fiecare rundă (altfel se suprascrie).
7. Între runde: citim logul, schimbăm cel mult o valoare.
8. De confirmat cu organizatorii: licitația rămâne secvențială (botul nu știe de runde în paralel).
