package brain

import "time"

// Toate reglajele botului, într-un singur loc. Valorile de aici sunt varianta A.
// Se pot schimba doar la pornire, cu --param nume=valoare (params.go); în timpul
// meciului rămân fixe. Sunt variabile, nu constante, tocmai pentru asta.
//
// Varianta D (cea de concurs) pornește cu:
//
//	firstFraction=0.45 qualityExponent=1.5 secondFraction=0.6 secondMaxBetter=1
//	maxReserveShare=0.34 openingShare=0.8 bidWindow=1200ms firstMinQuality=1.1
//
// „Calitate” = profitul estimat al avanpostului / al unuia mediu; 1 = mediu.

// Licitație: cât suntem dispuși să dăm (auction.go).
var (
	firstFraction     = 0.30 // din cash, pentru primul avanpost mediu
	secondFraction    = 0.25 // din cash rămas, pentru al doilea
	desperateFraction = 0.60 // fără avanpost și fără marjă de siguranță
	maxQuality        = 2.0  // peste atât nu mai creștem limita
	qualityExponent   = 1.0  // peste 1: limita crește mai repede cu calitatea
	firstMinQuality   = 0.7  // sub atât nu merită primul loc
	secondMinQuality  = 0.9  // sub atât nu merită al doilea
	poolSwing         = 0.25 // cât mută limita locul avanpostului între cele rămase
	secondMaxBetter   = 0.4  // al doilea: nu dacă o parte mai mare din rest e mai bună
	maxReserveShare   = 0.5  // cât din cash păstrăm cel mult pentru contracte
)

// Licitație: când și în ce pași oferim (auction.go).
var (
	bidWindow    = 2 * time.Second // oferim doar aproape de finalul rundei
	openingShare = 0.5             // prima noastră ofertă, din limită
	raiseShare   = 1.0 / 6         // pasul de supralicitare, din limită
)

// Licitație: adaptarea la piață (market.go). Oprită în A și D, pornită în B.
var (
	marketCap        = 0.0 // cu cât putem ridica cel mult limita; 0 = oprit
	marketMinQuality = 1.5 // ridicăm doar pe avanposturile de la calitatea asta în sus
)

// Licitație: răbdarea (patience.go). Experiment oprit în toate variantele.
var (
	mustMinQuality     = 0.0 // sub atât nu luăm doar de siguranță; 0 = fără răbdare
	mustLastShare      = 0.5 // răbdarea se termină când rămâne această parte din runde
	desperateLastShare = 0.2 // cu răbdare, oferta disperată abia când rămâne atât
)

// Prețuri de vânzare (pricing.go).
var (
	maxDiscount  = 0.15 // cât putem lăsa din preț pentru concurență
	discountStep = 0.01 // pasul cu care urcă sau coboară reducerea
	learnRate    = 0.2  // cât de repede corectăm prognoza cererii
	priceFactor  = 1.0  // înmulțește prețul final de vânzare
)

// Contracte cu forajele (supply.go, runner_trading.go).
var (
	minContractTicks  int64 = 3   // sub atât contractul abia dacă livrează
	topUpShare              = 0.1 // nu semnăm completări sub 10% din vânzări
	shortContract     int64 = 5   // cât scurtăm contractele când banii nu ajung
	maxPremium        int64 = 6   // cât oferim cel mult peste prețul de listă
	premiumDecayTicks int64 = 40  // după atâtea tick-uri fără blocaj, coborâm cu 1
	stuckQueueTicks   int64 = 3   // după atât anulăm un contract rămas în coadă
)
