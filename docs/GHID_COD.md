# Ghidul botului, pentru echipă și pentru pitch

Citiți în ordine secțiunile 1–4 (circa 10 minute). Restul sunt pentru întrebări.

## 1. Pe scurt

Botul nostru este scris în Go și **ia decizii cu formule economice, nu cu un model antrenat**.
Face două lucruri:

1. **La licitație** estimează cât profit poate aduce fiecare avanpost de pe harta curentă, îl
   compară cu cele care urmează și hotărăște cât merită plătit.
2. **În joc**, la fiecare tick, pune prețul de vânzare, comandă marfă și învață din ce s-a vândut.

Pe o hartă nouă nu trebuie reconfigurat: citește totul de la server la pornire.

## 2. Jocul, pe scurt

- Fiecare avanpost se licitează o dată, pe rând. Fiecare echipă poate avea cel mult două.
- Fără niciun avanpost într-o rundă suntem descalificați (DNQ).
- În joc cumpărăm marfă de la foraje prin contracte plătite integral dinainte și o vindem
  triburilor din zonele avanpostului. Cererea scade când prețul crește.
- Scor = bani + stocul la cel mai mic preț de listă + ce am primi înapoi anulând contractele vii.
  Se adună cele trei runde.

## 3. Un meci în cod, de la cap la coadă

```
cmd/mybot/main.go        citește opțiunile și pornește
  └─ runner_startup.go   se conectează (reîncearcă până reușește) și citește harta
  └─ runner.go           bucla: primește evenimentele serverului
       │
       ├─ LICITAȚIE      runner_auction.go
       │    valuation.go   cât valorează avanpostul
       │    pool.go        cum se compară cu cele rămase
       │    safety.go      riscăm să rămânem fără niciunul?
       │    auction.go     limita și suma de oferit acum
       │
       └─ JOC            runner_trading.go, la fiecare tick
            pricing.go     învață din vânzări, pune prețul
            supply.go      comandă marfă
```

Toate fișierele de decizie sunt în `playbot/internal/brain`. Lista completă e în
[doc.go](../playbot/internal/brain/doc.go).

| Vreau să înțeleg... | Mă uit în... | Funcția |
|---|---|---|
| cât dăm pe un avanpost | `auction.go` | `BidLimit` |
| când și cât oferim acum | `auction.go` | `DecideBid` |
| de ce un avanpost e „bun” | `valuation.go` | `EstimateOutpost` |
| cum nu rămânem fără avanpost | `safety.go` | `SafetyMargin`, `MustBid` |
| cum punem prețul | `pricing.go` | `Price` |
| ce învățăm în timpul meciului | `pricing.go`, `supply.go` | `Adapt`, `QueuePremiums` |
| cât comandăm | `supply.go` | `PlanContracts` |
| ce se întâmplă într-un tick | `runner_trading.go` | `onPlayingTick`, `tradeStore` |
| ce reglaje există | `settings.go` | |

## 4. Cum decide

### 4.1. Cât valorează un avanpost (`valuation.go`)

1. Pentru fiecare zonă pe care o deservește: populația × 1,5, împărțită cu ceilalți vânzători
   probabili din zona respectivă. Suma pe zone este **cererea M**.
2. **R** = 3 × media prețurilor forajelor: la acest preț nu mai cumpără nimeni. La preț `p`,
   cumpără `M × (1 − p / R)`.
3. Cel mai profitabil preț este `(R + cost) / 2`; de aici profitul pe tick (raftul îl limitează).
4. **Calitatea** = profitul lui / profitul unui avanpost mediu de pe hartă. 1 = mediu, 2 = dublu.

Calitatea este ideea centrală: aceleași reguli merg pe orice hartă, fiindcă totul e relativ.

### 4.2. Cât dăm (`auction.go`, `BidLimit`)

```
limită = bani × fracție × calitate^exponent
```

apoi:

- **comparația cu ce urmează:** +25% dacă e cel mai bun rămas, −25% dacă toate cele rămase sunt
  mai bune;
- **rezerva:** nu atingem banii pentru primele contracte;
- **praguri:** sub calitatea minimă nu licităm (în ultima treime a licitației luăm orice).

Exemplu calculat de cod: primul avanpost, 100.000 la dispoziție, calitate 1,41, 20% dintre cele
rămase sunt mai bune, un contract ar costa 11.200.

| | A (prudentă) | D (concurs) |
|---|---|---|
| limita | 48.645 | 86.644 |
| prima ofertă | 24.322 | 69.315 |
| dacă suntem depășiți exact peste prima ofertă | 32.429 | 83.755 |

(Fără variația aleatoare, care în meci mută sumele cu cel mult 15%.)

### 4.3. Când oferim (`DecideBid`)

- Doar în ultimele secunde ale rundei (D: ultimele 1,2 s), ca să arătăm cât mai puțin din timp.
- Nu depășește limita (excepție: oferta minimă pentru calificare) și nu oferă dacă suntem deja
  pe primul loc.
- Dacă suntem depășiți, mai oferim în pași de o șesime din limită.
- Momentul și suma au o mică variație aleatoare (`luck.go`), ca să nu poată fi ghicite.

### 4.4. Cum ne asigurăm calificarea (`safety.go`)

Celelalte echipe pot câștiga doar atâtea avanposturi câte locuri libere au. Dacă runde rămase
sunt mai multe decât atât, **unul rămâne sigur pentru noi**. Botul calculează această marjă:

- marjă mică și niciun avanpost: nu lăsăm runda să treacă fără ofertă;
- marjă zero sau negativă: luptăm cu până la 60% din bani pentru orice avanpost.

### 4.5. Prețul (`pricing.go`)

```
preț = maxim dintre:
  (R + cost) / 2 × (1 − reducere)     prețul de profit
  R × (1 − stoc / M)                  mai scump, dacă am rămâne fără marfă
și niciodată sub cost
```

Exemplu: foraje la 10 și 13 → R = 34,5; cost pe unitate livrată ≈ 10,5 (primul tick al unui
contract nu livrează) → preț ≈ 23.

**Ce învață în timpul meciului** (`Adapt`):

- dacă vinde altfel decât a prognozat, corectează prognoza cererii (între 0,5 și 1,5 ori);
- dacă are concurență în zonă și reputația sub medie, reduce prețul cu câte 1%, până la 15%;
  când reputația revine peste medie, renunță la reducere.

### 4.6. Aprovizionarea (`supply.go`)

- Comandă diferența dintre cât se așteaptă să vândă și ce acoperă deja contractele, la cel mai
  ieftin foraj cu loc. Contracte de 20 de tick-uri.
- Bani puțini: contracte mai scurte, ca să nu rămână rafturi goale.
- Foraje pline: stă la coadă oferind +1 peste preț; dacă tot rămâne în urmă, urcă (cel mult +6).
- Un contract blocat 3 tick-uri în coadă este anulat: altfel ar expira și am pierde toți banii.

## 5. Variantele

| | A | B | **D (concurs)** |
|---|---|---|---|
| primul avanpost: fracție, exponent | 0,30; 1 | ca A | **0,45; 1,5** |
| calitate minimă pentru primul | 0,7 | ca A | **1,1** |
| al doilea: fracție din ce rămâne | 0,25 | ca A | **0,60** |
| al doilea: refuzat dacă peste 40% din cele rămase sunt mai bune | da | ca A | **nu** |
| bani păstrați pentru contracte, cel mult | 50% | ca A | **34%** |
| prima ofertă din limită | 50% | ca A | **80%** |
| oferă în ultimele | 2 s | ca A | **1,2 s** |
| adaptare la prețurile altora (`market.go`) | nu | **da** | nu |

Prețurile și aprovizionarea sunt identice în toate trei. Cum se pornesc:
[concurs/CITESTE.md](../concurs/CITESTE.md).

## 6. Cum am testat (cifre pentru pitch)

Am construit un **banc de probă** (`playbot/bench`): pornește servere locale, 20 de echipe cu
adversari scriși de noi, și compară variante în aceleași condiții.

- D față de A: mai bună în **14 din 20** de meciuri pereche; în primele 7 în **16** meciuri din
  20 (A: 9).
- Calificare **100%** în meciurile din raportul de adversari.
- La ritmul concursului (runde de 10 s, tick-uri de 2 s): nicio ofertă expirată, niciun tick
  pierdut. Latență locală.
- Comparația cu avanposturile rămase chiar contează: fără ea botul a fost mai slab în 6 din 6
  perechi (rulare din 4 decembrie, pe o versiune anterioară).

**Ce să nu spunem:** pe hărțile de confirmare D a câștigat 8 din 12, sub pragul de 9 pe care ni
l-am pus, și a fost cu 15% mai slabă contra unuia dintre grupurile de adversari. Adversarii sunt
ai noștri, nu echipele reale. Detalii: [RAPORT_ADVERSARI.md](RAPORT_ADVERSARI.md).

## 7. Întrebări probabile de la juriu

**Folosiți machine learning?** Nu. Decizii din formule economice, plus corecții învățate în timpul
meciului (cerere, reducere, coada la foraje). Fiecare decizie poate fi explicată; cele de licitație
apar în log.

**De ce nu reinforcement learning?** Hărțile de concurs sunt noi, meciurile puține, iar un model
antrenat pe simulările noastre ar învăța comportamentul adversarilor noștri.

**Cum vă adaptați la o hartă nouă?** Totul pornește din datele hărții: zone, populație, foraje.
Avanposturile sunt comparate între ele, nu cu valori fixe.

**Ce faceți dacă serverul răspunde greu sau pică legătura?** La pornire reîncercăm până merge.
Fluxul de evenimente se reconectează. Dacă am pierdut runde de licitație, botul știe asta și
cumpără mai prudent.

**Cum ați ales valorile?** Prin comparații pe bancul de probă. Multe idei au fost respinse pentru
că nu au dat un câștig măsurabil (de exemplu răbdarea, `patience.go`).

**Care e cel mai mare risc?** Să plătim prea mult la licitație, mai ales cu D, și adversari reali
diferiți de cei pe care i-am simulat.

## 8. Limite cunoscute

- Presupunem o singură marfă, cum e pe hărțile văzute.
- R și elasticitatea folosesc valorile implicite ale serverului, pe care API-ul nu le publică.
- Botul nu estimează strategia fiecărui rival în parte.
- Rulează câte un meci; trebuie repornit înaintea fiecărei runde.

## 9. Dacă vreți să schimbați ceva

Reglajele sunt în [settings.go](../playbot/internal/brain/settings.go) și se pot încerca fără
cod nou, cu `--param nume=valoare`. Din directorul `playbot`, testele:

```powershell
go test ./...
```

**Nu reconstruiți `mybot.exe` din `concurs/` în ziua concursului** fără să fie nevoie: cele de
acolo sunt cele testate.
