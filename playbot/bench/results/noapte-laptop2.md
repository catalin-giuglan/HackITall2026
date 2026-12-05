# Noapte, laptop 2 (contracte și prețuri)

Stare: **terminat** (actualizat 07:12, după 328 min). `--paralel 2`, 6.9 GB RAM liberi la pornire.
Cod: commit ba991ef plus modificările de la final. `contract-dur` implicit în benchmark este durata maximă a serverului.

**Atenție:** s-au încercat multe configurații, cu puține perechi (6) la triere. Unele par bune doar din întâmplare: aceeași versiune contra ei însăși a variat între −22% și +43% pe pereche. Credeți doar ce se confirmă în finală. Mediul `necunoscut` nu a fost rulat.

## A. Triere (profil standard)

| configurație | dif. mediană | mai bună în | verdict | scor median (var / v1) | cel mai slab (var / v1) | calificare (var / v1) | meciuri eșuate |
|---|---|---|---|---|---|---|---|
| `--param priceFactor=0.9` | -23.1% | 0/6 | RESPINS (regresie) | 589750 / 765819 | 459100 / 498248 | 100% / 100% | 0 |
| `--param priceFactor=1.1` | -19.5% | 0/6 | RESPINS (regresie) | 636303 / 791310 | 438492 / 543306 | 100% / 100% | 0 |
| `--contract-dur 5` | -20.6% | 0/6 | RESPINS (regresie) | 559712 / 689192 | 364121 / 513643 | 100% / 100% | 0 |
| `--contract-dur 10` | +0.4% | 3/6 | NECONCLUDENT | 658207 / 692404 | 471084 / 488022 | 100% / 100% | 0 |
| `--param maxPremium=0` | -48.5% | 0/6 | RESPINS (regresie) | 406300 / 758628 | 122681 / 405448 | 100% / 100% | 0 |
| `--param maxPremium=12` | -7.2% | 2/6 | RESPINS (regresie) | 657012 / 775924 | 479361 / 529997 | 100% / 100% | 0 |
| `--param maxDiscount=0` | +6.9% | 4/6 | NECONCLUDENT | 770158 / 702794 | 493207 / 537922 | 100% / 100% | 0 |
| `--param maxDiscount=0.3` | +18.7% | 4/6 | NECONCLUDENT | 706054 / 694160 | 545185 / 500474 | 100% / 100% | 0 |
| `--param priceFactor=0.8` | -39.6% | 0/6 | RESPINS (regresie) | 488338 / 757714 | 314671 / 486802 | 100% / 100% | 0 |
| `--param priceFactor=1.2` | -35.3% | 0/6 | RESPINS (regresie) | 486574 / 743921 | 376441 / 479874 | 100% / 100% | 0 |
| `--param learnRate=0.05` | -2.2% | 3/6 | RESPINS (regresie) | 668988 / 730113 | 558343 / 546508 | 100% / 100% | 0 |
| `--param learnRate=0.5` | -10.8% | 2/6 | RESPINS (regresie) | 731700 / 777017 | 517962 / 517336 | 100% / 100% | 0 |
| `--param topUpShare=0.02` | -2.8% | 3/6 | NECONCLUDENT | 695283 / 721212 | 487559 / 460839 | 100% / 100% | 0 |
| `--param topUpShare=0.3` | +0.3% | 3/6 | NECONCLUDENT | 732422 / 730618 | 576585 / 562810 | 100% / 100% | 0 |
| `--param stuckQueueTicks=1` | +1.9% | 4/6 | NECONCLUDENT | 719775 / 749909 | 456494 / 519229 | 100% / 100% | 0 |
| `--param stuckQueueTicks=8` | -17.0% | 1/6 | RESPINS (regresie) | 664280 / 775929 | 462694 / 516846 | 100% / 100% | 0 |
| `--param premiumDecayTicks=15` | -6.7% | 2/6 | NECONCLUDENT | 765628 / 754452 | 508416 / 467298 | 100% / 100% | 0 |
| `--param shortContract=3` | -3.5% | 2/6 | NECONCLUDENT | 775384 / 739951 | 506459 / 485269 | 100% / 100% | 0 |

## B. Finala (toate mediile, 8 meciuri)

Finaliști: `--param maxDiscount=0.3`, `--param maxDiscount=0`

### Mediul slab

| configurație | dif. mediană | mai bună în | verdict | scor median (var / v1) | cel mai slab (var / v1) | calificare (var / v1) | meciuri eșuate |
|---|---|---|---|---|---|---|---|
| `--param maxDiscount=0.3` | -2.1% | 4/8 | NECONCLUDENT | 1303837 / 1335510 | 1082975 / 1144549 | 100% / 100% | 0 |
| `--param maxDiscount=0` | +3.1% | 4/8 | NECONCLUDENT | 1398344 / 1335510 | 1213558 / 1144549 | 100% / 100% | 0 |

Raport: `C:\Users\Denisa-Cristina\Desktop\HackITall2026\playbot\bench\results\20261205-050148-standard-slab`

### Mediul v1

| configurație | dif. mediană | mai bună în | verdict | scor median (var / v1) | cel mai slab (var / v1) | calificare (var / v1) | meciuri eșuate |
|---|---|---|---|---|---|---|---|
| `--param maxDiscount=0.3` | +17.4% | 5/8 | NECONCLUDENT | 650614 / 517111 | 429414 / 304332 | 100% / 100% | 0 |
| `--param maxDiscount=0` | +5.6% | 6/8 | MAI BUN | 505810 / 517111 | 425380 / 304332 | 100% / 100% | 0 |

Raport: `C:\Users\Denisa-Cristina\Desktop\HackITall2026\playbot\bench\results\20261205-054513-standard-v1`

### Mediul amestec

| configurație | dif. mediană | mai bună în | verdict | scor median (var / v1) | cel mai slab (var / v1) | calificare (var / v1) | meciuri eșuate |
|---|---|---|---|---|---|---|---|
| `--param maxDiscount=0.3` | +8.6% | 5/8 | NECONCLUDENT | 570578 / 544897 | 369225 / 469643 | 100% / 100% | 0 |
| `--param maxDiscount=0` | +9.6% | 7/8 | MAI BUN | 625180 / 544897 | 502339 / 469643 | 100% / 100% | 0 |

Raport: `C:\Users\Denisa-Cristina\Desktop\HackITall2026\playbot\bench\results\20261205-062850-standard-amestec`

## Diff-ul codului (și în noapte-laptop2.patch)

```diff
diff --git a/playbot/cmd/mybot/main.go b/playbot/cmd/mybot/main.go
index 2392023..5e78755 100644
--- a/playbot/cmd/mybot/main.go
+++ b/playbot/cmd/mybot/main.go
@@ -43,7 +43,7 @@ func main() {
 	cpuProfile := flag.String("cpuprofile", "", "profil de procesor pentru go tool pprof")
 	traceFile := flag.String("trace", "", "urmă de execuție pentru go tool trace")
 	var overrides []string
-	flag.Func("param", "reglaj de licitație nume=valoare, se poate repeta: "+
+	flag.Func("param", "reglaj nume=valoare, se poate repeta: "+
 		strings.Join(brain.AuctionParamNames(), ", "), func(spec string) error {
 		overrides = append(overrides, spec)
 		return brain.SetAuctionParam(spec)
diff --git a/playbot/internal/brain/params.go b/playbot/internal/brain/params.go
index ab30e38..d1bc6eb 100644
--- a/playbot/internal/brain/params.go
+++ b/playbot/internal/brain/params.go
@@ -30,17 +30,70 @@ var auctionNumbers = map[string]struct {
 	"secondMaxBetter":   {&secondMaxBetter, 1},
 }
 
-// AuctionParamNames întoarce numele acceptate de SetAuctionParam.
+// tradeNumbers sunt reglajele de prețuri (pricing.go).
+var tradeNumbers = map[string]struct {
+	value    *float64
+	min, max float64
+}{
+	"maxDiscount":  {&maxDiscount, 0, 1},
+	"discountStep": {&discountStep, 0, 1},
+	"learnRate":    {&learnRate, 0, 1},
+	"topUpShare":   {&topUpShare, 0, 1},
+	"priceFactor":  {&priceFactor, 0.1, 10},
+}
+
+// tradeCounts sunt reglajele întregi de contracte (supply.go, runner.go).
+var tradeCounts = map[string]struct {
+	value *int64
+	min   int64
+}{
+	"maxPremium":        {&maxPremium, 0},
+	"premiumDecayTicks": {&premiumDecayTicks, 1},
+	"shortContract":     {&shortContract, 1},
+	"minContractTicks":  {&minContractTicks, 2}, // costul pe unitate împarte la d-1
+	"stuckQueueTicks":   {&stuckQueueTicks, 1},
+}
+
+// setTradeParam schimbă un reglaj de contracte sau prețuri; found = numele există.
+func setTradeParam(name, text string) (found bool, err error) {
+	bad := fmt.Errorf("valoare greșită pentru %s: %q", name, text)
+	if p, ok := tradeNumbers[name]; ok {
+		v, err := strconv.ParseFloat(text, 64)
+		if err != nil || !(v >= p.min && v <= p.max) {
+			return true, bad
+		}
+		*p.value = v
+		return true, nil
+	}
+	if p, ok := tradeCounts[name]; ok {
+		v, err := strconv.ParseInt(text, 10, 64)
+		if err != nil || v < p.min || v > 1e9 {
+			return true, bad
+		}
+		*p.value = v
+		return true, nil
+	}
+	return false, nil
+}
+
+// AuctionParamNames întoarce numele acceptate de SetAuctionParam: licitație,
+// contracte și prețuri.
 func AuctionParamNames() []string {
 	names := []string{"bidWindow"}
 	for name := range auctionNumbers {
 		names = append(names, name)
 	}
+	for name := range tradeNumbers {
+		names = append(names, name)
+	}
+	for name := range tradeCounts {
+		names = append(names, name)
+	}
 	slices.Sort(names)
 	return names
 }
 
-// SetAuctionParam schimbă o valoare a licitației dintr-un text "nume=valoare".
+// SetAuctionParam schimbă un reglaj dintr-un text "nume=valoare".
 func SetAuctionParam(spec string) error {
 	name, text, ok := strings.Cut(spec, "=")
 	if !ok {
@@ -54,6 +107,9 @@ func SetAuctionParam(spec string) error {
 		bidWindow = d
 		return nil
 	}
+	if found, err := setTradeParam(name, text); found {
+		return err
+	}
 	p, ok := auctionNumbers[name]
 	if !ok {
 		return fmt.Errorf("parametru necunoscut %q; există: %s", name, strings.Join(AuctionParamNames(), ", "))
diff --git a/playbot/internal/brain/pricing.go b/playbot/internal/brain/pricing.go
index 9538cf1..979126a 100644
--- a/playbot/internal/brain/pricing.go
+++ b/playbot/internal/brain/pricing.go
@@ -5,11 +5,16 @@ import "math"
 // Omul 1. Vezi PLAN_MODULE.md, secțiunea 3.
 
 const (
+	minFactor = 0.5 // limitele corecției de cerere
+	maxFactor = 1.5
+)
+
+// Se pot schimba la pornire cu --param (params.go).
+var (
 	maxDiscount  = 0.15 // cât putem lăsa din preț pentru concurență
 	discountStep = 0.01
-	minFactor    = 0.5 // limitele corecției de cerere
-	maxFactor    = 1.5
 	learnRate    = 0.2
+	priceFactor  = 1.0 // înmulțește prețul final de vânzare
 )
 
 // profitPrice este prețul cu profit maxim, redus pentru concurență.
@@ -37,7 +42,7 @@ func Price(in PriceInput) int64 {
 		stock = math.Min(stock, float64(in.Capacity))
 	}
 	price := math.Max(profitPrice(in.R, in.UnitCost, in.State.Discount), in.R*(1-stock/maxDemand))
-	return max(1, int64(math.Ceil(math.Max(price, in.UnitCost))))
+	return max(1, int64(math.Ceil(math.Max(price, in.UnitCost)*priceFactor)))
 }
 
 // Adapt întoarce corecțiile noi după ce am văzut un tick.
diff --git a/playbot/internal/brain/runner.go b/playbot/internal/brain/runner.go
index 94c69b0..1b885f1 100644
--- a/playbot/internal/brain/runner.go
+++ b/playbot/internal/brain/runner.go
@@ -21,9 +21,11 @@ const (
 	decisionPeriod  = 200 * time.Millisecond // cât de des revedem licitația
 	defaultCooldown = 500 * time.Millisecond // dacă serverul nu o spune
 	cooldownMargin  = 100 * time.Millisecond // peste pauza serverului dintre oferte
-	stuckQueueTicks = 3                      // după atât anulăm un contract rămas în coadă
 )
 
+// Se poate schimba la pornire cu --param (params.go).
+var stuckQueueTicks int64 = 3 // după atât anulăm un contract rămas în coadă
+
 // Config sunt valorile pe care nu le putem citi de la server.
 type Config struct {
 	PlayingTicks     int       // 0 = necunoscută
@@ -99,7 +101,7 @@ func (r *Runner) Run(ctx context.Context) error {
 	r.loaded = false // o recitim la primul eveniment al jocului
 	r.blind = r.World.Map.Phase == "AUCTION"
 	r.decidedTick, r.marketTick = -1, -1
-	r.maxDuration = max(r.Config.ContractDuration, minContractTicks)
+	r.maxDuration = max(r.Config.ContractDuration, int(minContractTicks))
 	r.stores = make(map[int64]*storeMemory)
 	r.track = newTracker()
 	defer r.finishMetrics()
diff --git a/playbot/internal/brain/supply.go b/playbot/internal/brain/supply.go
index 3cdf1c2..8cfc240 100644
--- a/playbot/internal/brain/supply.go
+++ b/playbot/internal/brain/supply.go
@@ -10,13 +10,14 @@ import (
 
 // Omul 2. Vezi PLAN_MODULE.md, secțiunea 4.
 
-const (
-	minContractTicks = 3   // sub atât contractul abia dacă livrează
-	topUpShare       = 0.1 // nu semnăm completări mai mici de 10% din vânzări
-	shortContract    = 5   // cât scurtăm contractele când banii nu ajung
+// Se pot schimba la pornire cu --param (params.go).
+var (
+	minContractTicks int64 = 3   // sub atât contractul abia dacă livrează
+	topUpShare             = 0.1 // nu semnăm completări mai mici de 10% din vânzări
+	shortContract    int64 = 5   // cât scurtăm contractele când banii nu ajung
 
-	maxPremium        = 6  // cât oferim cel mult peste prețul de listă
-	premiumDecayTicks = 40 // după atâtea tick-uri fără blocaj, coborâm cu 1
+	maxPremium        int64 = 6  // cât oferim cel mult peste prețul de listă
+	premiumDecayTicks int64 = 40 // după atâtea tick-uri fără blocaj, coborâm cu 1
 )
 
 // QueuePremiums ține minte la ce foraje au rămas contracte în coadă. Serverul
diff --git a/internal/brain/trade_params_test.go b/internal/brain/trade_params_test.go
new file mode 100644
index 0000000..2cb3b14
--- /dev/null
+++ b/internal/brain/trade_params_test.go
@@ -0,0 +1,177 @@
+package brain
+
+import (
+	"context"
+	"testing"
+
+	"github.com/hackathon/playbot/internal/client"
+)
+
+func restoreTradeParams(t *testing.T) {
+	t.Helper()
+	numbers := make(map[string]float64)
+	for name, p := range tradeNumbers {
+		numbers[name] = *p.value
+	}
+	counts := make(map[string]int64)
+	for name, p := range tradeCounts {
+		counts[name] = *p.value
+	}
+	t.Cleanup(func() {
+		for name, p := range tradeNumbers {
+			*p.value = numbers[name]
+		}
+		for name, p := range tradeCounts {
+			*p.value = counts[name]
+		}
+	})
+}
+
+func set(t *testing.T, spec string) {
+	t.Helper()
+	if err := SetAuctionParam(spec); err != nil {
+		t.Fatal(err)
+	}
+}
+
+func TestTradeParamDefaults(t *testing.T) {
+	numbers := map[string]float64{"maxDiscount": 0.15, "discountStep": 0.01, "learnRate": 0.2,
+		"topUpShare": 0.1, "priceFactor": 1}
+	counts := map[string]int64{"maxPremium": 6, "premiumDecayTicks": 40, "shortContract": 5,
+		"minContractTicks": 3, "stuckQueueTicks": 3}
+	if len(numbers) != len(tradeNumbers) || len(counts) != len(tradeCounts) {
+		t.Fatal("lista de parametri s-a schimbat")
+	}
+	for name, want := range numbers {
+		if got := *tradeNumbers[name].value; got != want {
+			t.Errorf("%s = %v, așteptat %v", name, got, want)
+		}
+	}
+	for name, want := range counts {
+		if got := *tradeCounts[name].value; got != want {
+			t.Errorf("%s = %v, așteptat %v", name, got, want)
+		}
+	}
+}
+
+func TestTradeParamRejects(t *testing.T) {
+	restoreTradeParams(t)
+	for _, spec := range []string{"priceFactor=0", "priceFactor=NaN", "learnRate=2", "maxPremium=-1",
+		"maxPremium=1.5", "minContractTicks=1", "shortContract=0", "stuckQueueTicks=0"} {
+		if err := SetAuctionParam(spec); err == nil {
+			t.Errorf("%q ar fi trebuit respins", spec)
+		}
+	}
+}
+
+func TestPriceFactor(t *testing.T) {
+	restoreTradeParams(t)
+	in := PriceInput{R: 40, UnitCost: 20, Stock: 100, MaxDemand: 100}
+	base := Price(in)
+	if base != 30 {
+		t.Fatalf("implicit %d", base)
+	}
+	set(t, "priceFactor=0.9")
+	if got := Price(in); got != 27 {
+		t.Errorf("0.9: %d", got)
+	}
+	set(t, "priceFactor=1.1")
+	if got := Price(in); got <= base {
+		t.Errorf("1.1: %d", got)
+	}
+	set(t, "priceFactor=0.1")
+	if got := Price(PriceInput{R: 2, UnitCost: 1, Stock: 100, MaxDemand: 100}); got != 1 {
+		t.Errorf("sub 1: %d", got)
+	}
+}
+
+func TestAdaptParams(t *testing.T) {
+	restoreTradeParams(t)
+	seen := Observation{PrevStock: 100, Stock: 50, ForecastSales: 100, Rating: 1, ZoneAvgRating: 2, HasRivals: true}
+	state := PriceState{DemandFactor: 1, Discount: 0.1}
+	base := Adapt(state, seen)
+	set(t, "learnRate=0.5")
+	if got := Adapt(state, seen); got.DemandFactor >= base.DemandFactor {
+		t.Errorf("learnRate: %v", got)
+	}
+	set(t, "discountStep=0.03")
+	if got := Adapt(state, seen); got.Discount <= base.Discount {
+		t.Errorf("discountStep: %v", got)
+	}
+	set(t, "maxDiscount=0")
+	if got := Adapt(state, seen); got.Discount != 0 {
+		t.Errorf("maxDiscount: %v", got)
+	}
+}
+
+func TestPremiumParams(t *testing.T) {
+	restoreTradeParams(t)
+	queued := []client.ContractState{{ContractId: 1, SupplierId: 1, Status: "QUEUED", DurationTicks: 10, EndTick: 10}}
+	var base QueuePremiums
+	if got := base.Observe(1, queued)[1]; got != 1 {
+		t.Fatalf("implicit %d", got)
+	}
+	if got := base.Observe(11, nil)[1]; got != 1 {
+		t.Fatalf("implicit nu coboară așa devreme: %d", got)
+	}
+	set(t, "premiumDecayTicks=10")
+	if got := base.Observe(12, nil)[1]; got != 0 {
+		t.Errorf("premiumDecayTicks: %d", got)
+	}
+	set(t, "maxPremium=0")
+	var none QueuePremiums
+	if got := none.Observe(1, queued)[1]; got != 0 {
+		t.Errorf("maxPremium: %d", got)
+	}
+}
+
+func TestPlanContractParams(t *testing.T) {
+	restoreTradeParams(t)
+	input := func(cash, ticks int64, stock int) SupplyInput {
+		in := SupplyInput{Tick: 1, TicksLeft: ticks, MaxDuration: 20, Cash: cash,
+			Suppliers: []client.Supplier{{Id: 1, PricePerUnit: 10, CapacityPerTick: 1000}},
+			Stores:    []StoreSupply{{ID: 1, Capacity: 1000, ExpectedSales: 100}}}
+		if stock > 0 { // acoperit în proporție de 95% de un contract
+			in.Stores[0].Contracts = []client.ContractState{{Status: "ACTIVE", EndTick: 100, QuantityPerTick: stock}}
+		}
+		return in
+	}
+	if got := PlanContracts(input(2000, 100, 0)); len(got) != 1 || got[0].DurationTicks != 5 {
+		t.Fatalf("implicit, bani puțini: %+v", got)
+	}
+	set(t, "shortContract=3")
+	if got := PlanContracts(input(2000, 100, 0)); len(got) != 1 || got[0].DurationTicks != 3 {
+		t.Errorf("shortContract: %+v", got)
+	}
+	if got := PlanContracts(input(1e6, 100, 95)); len(got) != 0 {
+		t.Fatalf("implicit nu completează 5%%: %+v", got)
+	}
+	set(t, "topUpShare=0.02")
+	if got := PlanContracts(input(1e6, 100, 95)); len(got) != 1 {
+		t.Errorf("topUpShare: %+v", got)
+	}
+	if got := PlanContracts(input(1e6, 3, 0)); len(got) != 1 {
+		t.Fatalf("implicit semnează la 3 tick-uri: %+v", got)
+	}
+	set(t, "minContractTicks=4")
+	if got := PlanContracts(input(1e6, 3, 0)); len(got) != 0 {
+		t.Errorf("minContractTicks: %+v", got)
+	}
+}
+
+func TestStuckQueueParam(t *testing.T) {
+	restoreTradeParams(t)
+	r, fake := testRunner(t)
+	r.World.Tick = 2
+	// Trimis la tick-ul 0, încă în coadă după 2 tick-uri.
+	r.World.Contracts = []client.ContractState{{ContractId: 7, Status: "QUEUED", DurationTicks: 10, EndTick: 10}}
+	r.cancelStuck(context.Background())
+	if got := fake.count("DELETE"); got != 0 {
+		t.Fatalf("implicit anulează prea devreme: %d", got)
+	}
+	set(t, "stuckQueueTicks=1")
+	r.cancelStuck(context.Background())
+	if got := fake.count("DELETE"); got != 1 {
+		t.Errorf("stuckQueueTicks: %d anulări", got)
+	}
+}
```
