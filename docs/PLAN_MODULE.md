# Plan pe module: partea comună și cele trei funcții

Botul rămâne în Go. Acest document descrie ce construim; încă nu e cod. Mecanicile sunt citite din server, regulile de strategie nu sunt testate.

## 1. Imaginea de ansamblu

```
server ──SSE/REST──> PARTEA COMUNĂ ──date──> Price / PlanContracts / DecideBid
server <───REST───── PARTEA COMUNĂ <─decizii──┘
```

Funcțiile **doar calculează**: nu fac cereri, nu citesc ceasul, nu țin stare ascunsă. Tot ce au nevoie primesc ca parametru. Așa se testează cu cifre inventate.

### Unde punem codul

Botul de referință a fost deja modificat de noi (commit `947997e`): licitează o fracțiune din sold, ia până la 2 avanposturi și cumpără de la toți furnizorii. Îl păstrăm în această formă ca adversar de test și nu mai schimbăm strategia în el, ca rezultatele să fie comparabile. Versiunea originală rămâne în istoricul git (commit `9037f5a`). Al nostru stă separat:

```
playbot/
  cmd/mybot/main.go        pornire, parametri
  internal/client/         comun cu botul de referință (completat)
  internal/brain/
    world.go               ce știm despre joc          (comun)
    runner.go              când apelăm și ce trimitem  (comun)
    inputs.go              structurile de intrare      (hotărâte toți 3)
    demand.go              R, M, cererea               (comun)
    pricing.go             omul 1
    supply.go              omul 2
    auction.go             omul 3
```

## 2. Partea comună

### 2.1. Ce lipsește din schelet

| Problemă | De ce contează |
|---|---|
| `AuctionEvent` nu citește `zoneNames` | licitația nu poate evalua avanpostul |
| `GameStateInfo` are doar faza și tick-ul | lipsesc `auctionSettings`, populațiile, proprietarii |
| `zone-stats` e primit și ignorat | fără el nu calculăm cererea |
| Nu există citire de clasament și anulare de contract | soldurile rivalilor; corectarea greșelilor |
| La eroare se păstrează doar codul HTTP | pierdem mesajul (de ex. limita de durată) și `Retry-After` |
| Botul de referință decide la evenimentul `tick` | `zone-stats`, `market` și `contracts` vin **după** el, deci decide pe date vechi |
| Canalul de evenimente are 16 locuri și aruncă surplusul | se poate pierde închiderea unei runde |
| Reconectare fără pauză dacă fluxul se închide curat | limita e de 12 reconectări pe minut |

### 2.2. Ce ține minte (`world.go`)

- fix pe rundă: setările licitației, zonele cu populația, forajele cu preț și capacitate;
- la fiecare tick: tick, faza, clasament, reputații și proprietari, raftul nostru, contractele noastre;
- în licitație: runda deschisă, avanposturile câștigate de fiecare echipă, câte runde au trecut.

### 2.3. Calcule comune (`demand.go`)

```
R = 3 × media prețurilor forajelor
M = Σ pe zonele avanpostului: rotunjit(rotunjit(populație × rep_noastră / Σ rep_deținute) × 1,5)
cerere(preț) = M × max(0, 1 − preț / R)
```

Prețul și contractele folosesc aceleași funcții, ca să nu se contrazică.

### 2.4. Când apelăm funcțiile (`runner.go`)

**În PLAYING**, după evenimentul `contracts` (ultimul din tick):
1. calculăm `M` pentru fiecare avanpost;
2. `Adapt`, apoi `Price`; trimitem prețul doar dacă s-a schimbat;
3. `PlanContracts`; trimitem cererile și ținem minte ce am trimis;
4. scriem o linie de log.

**În AUCTION**, la fiecare eveniment **și** la un cronometru de circa 200 ms. Evenimentele vin doar când se schimbă ceva, deci fără cronometru nu putem oferi în ultima secundă.

Alte sarcini:
- când câștigăm un avanpost, punem imediat prețul de raft gol (`rotunjit în sus(R)`);
- confirmăm câștigătorul din `/game/state`, nu din cine conducea;
- corectăm diferența dintre ceasul nostru și al serverului: `termen − durata rundei` e momentul deschiderii pe server;
- după reconectare nu retrimitem contracte fără să verificăm ce avem.

### 2.5. Log

Un fișier CSV, o linie pe tick și avanpost: tick, cash, avere, stoc, cumpărat, vândut, preț, reputație, `M`, `a`, `α`. Din el facem graficele pentru pitch.

**Gata când:** botul se conectează, afișează corect lumea la fiecare tick și rezistă la o repornire a serverului, cu funcții care întorc valori fixe.

## 3. `Price` (omul 1)

```go
type PriceInput struct {
    R         float64 // prețul la care cererea e zero
    UnitCost  float64 // cost pe unitate livrată
    Stock     int     // pe raft acum
    Incoming  int     // livrare sigură în tick-ul următor
    Capacity  int     // raft
    MaxDemand float64 // M
    State     PriceState
}
type PriceState struct {
    Discount     float64 // a, pentru concurență
    DemandFactor float64 // α, corecția cererii
}

func Price(in PriceInput) int64
func Adapt(s PriceState, seen Observation) PriceState
```

**Pași în `Price`:**
1. `S = min(Stock + Incoming, Capacity)`
2. `M = MaxDemand × α`; dacă `M ≤ 0`, întoarce `R` rotunjit în sus
3. `Pprofit = (R + c) / 2 × (1 − a)`
4. `Pstoc = R × (1 − S / M)`
5. întoarce `max(Pprofit, Pstoc, c)` rotunjit în sus

**Pași în `Adapt`** (din ce s-a întâmplat în tick-ul trecut):
- vândut = stoc anterior + livrat − stoc actual;
- dacă nu am rămas fără stoc: `α = 0,8 × α + 0,2 × vândut / prognozat`, ținut între 0,5 și 1,5;
- singuri în zonă: `a = 0`; altfel `a` crește cu 0,01 dacă reputația e sub media zonei deși am avut marfă și scade dacă e peste, între 0 și 0,15.

**Cazuri speciale:** fără contracte încă, `c` = cel mai ieftin foraj; spre final, `c` = cel mai ieftin foraj.

**Teste** (R = 65,57, c = 18,95, M = 150, a = 0): stoc 80 → 43; stoc 30 → 53; stoc 0 → 66.

## 4. `PlanContracts` (omul 2)

```go
type SupplyInput struct {
    Tick        int64
    TicksLeft   int64 // din parametru, până aflăm altfel
    MaxDuration int
    Cash        int64
    Stores      []StoreSupply
    Suppliers   []client.Supplier
}
type StoreSupply struct {
    ID                 int64
    Capacity, Stock    int
    ExpectedSales      float64 // cererea la Pprofit, NU la prețul de moment
    Contracts          []client.ContractState // inclusiv cele abia trimise
}

func PlanContracts(in SupplyInput) []client.ContractRequest
```

`ExpectedSales` se calculează la prețul de profit. Cu prețul de moment am intra într-un cerc: stoc mic → preț mare → cerere mică → comandăm puțin → stocul rămâne mic.

**Pași, pentru fiecare avanpost:**
1. **Durata:** `d = min(MaxDuration, TicksLeft)`; dacă e sub 3, nu mai cumpărăm.
2. **Ce avem deja:** adunăm cantitatea contractelor cu `endTick ≥ tick + 2`. Cele care mai livrează o singură dată nu contează, deci înlocuitorul se semnează la timp.
3. **Ce lipsește:** `lipsă = vânzări așteptate + corecție de stoc tampon − ce avem`, cel mult capacitatea raftului.
4. **Forajul:** de la cel mai ieftin, cât are liber (`capacitate − folosit`), apoi următorul. Oferta = prețul de listă; +1 doar dacă toate sunt pline.
5. **Banii:** `cost = ofertă × cantitate × d`; dacă depășește cash minus rezervă, micșorăm cantitatea.

**Gata când trec testele:**

| Situație | Rezultat așteptat |
|---|---|
| fără stoc, vânzări 54, foraj de 18 liber, d = 20 | un contract de 54, cost 19.440 |
| există deja 54/tick care mai ține 10 tick-uri | nimic |
| același contract se termină la tick-ul următor | înlocuitor |
| cash 5.000 | cantitate 13 |
| mai sunt 2 tick-uri | nimic |

(Exemplele presupun rezervă și stoc tampon zero.)

## 5. `DecideBid` (omul 3)

```go
type AuctionInput struct {
    Round       client.AuctionEvent // zone, capacitate, ofertă, lider, termen
    TimeLeft    time.Duration       // deja corectat cu ceasul serverului
    MyName      string
    Cash        int64
    MyStores    int
    RoundsLeft  int
    Zones       map[string]int      // populația
    Rivals      []Rival             // cash, avanposturi deținute
    Settings    AuctionSettings     // min, max, pas de timp, maxim de avanposturi
}

func DecideBid(in AuctionInput) (amount int64, ok bool)
```

**Pași:**
1. Nu oferim dacă conducem sau avem deja numărul maxim.
2. **Calitatea avanpostului:** `M estimat = Σ populația zonelor / K × 1,5`, limitat de raft. `K` = câți vor împărți zona; de pornire 3.
3. **Limita:** `cash × fracțiune × calitate / calitatea medie`. În meciurile lungi valoarea unui avanpost depășește mult banii, deci banii sunt limita reală.
4. **Siguranța:** dacă n-avem niciun avanpost și rămân puține runde, fracțiunea crește mult.
5. **Rivalii:** contează doar cei sub numărul maxim. Dacă nu mai e niciunul, oferim minimul. Nu oferim mai mult de `cel mai mare sold rival + 1`.
6. **Momentul:** dacă `TimeLeft` e peste circa 1,5 s, așteptăm.
7. **Suma:** oferta curentă + un pas mic, doar dacă e sub limită.

**Gata când trec testele:** conducem → nu; avem 2 → nu; mai sunt 8 s → nu; oferta curentă peste limită → nu; fără rivali eligibili → oferta minimă.

**De reglat:** fracțiunile pentru primul și al doilea avanpost, `K`, pasul, momentul.

## 6. Ordinea de lucru

| Pas | Cine | Ce |
|---|---|---|
| 1 | toți, 20–30 min | aprobăm `inputs.go`; de aici fiecare lucrează separat |
| 2 | omul 1 | `Price` + teste (e mică), apoi partea comună |
| 2 | omul 2 | `PlanContracts` + teste |
| 2 | omul 3 | `DecideBid` + teste |
| 3 | toți | legăm funcțiile; primul meci complet |
| 4 | toți | meciuri contra botului de referință, o schimbare pe rând |

## 7. De hotărât înainte de cod

1. Numărul de tick-uri și durata maximă a contractului vin ca parametri la pornire. Dacă nu le aflăm: o cerere cu durată prea mare e respinsă cu un mesaj care spune limita.
2. Valorile de pornire: `a` maxim 0,15, `α` între 0,5 și 1,5, stoc tampon 0, rezervă de cash, fracțiunile de licitație.
3. Harta de test: o a doua hartă, diferită de cea implicită, ca să nu reglăm totul pe una singură.
