// Package brain este botul echipei: hotărăște ce licităm, ce prețuri punem și ce
// contracte semnăm. Ghidul pentru echipă: docs/GHID_COD.md.
//
// Un meci are două etape. Serverul trimite evenimente, iar Runner răspunde:
//
//	licitație:       evaluare (valuation.go) -> limita și oferta (auction.go)
//	tranzacționare:  preț (pricing.go) -> contracte (supply.go), la fiecare tick
//
// Fișierele, pe grupe:
//
//	Legătura cu serverul
//	  runner.go          starea botului și bucla de evenimente
//	  runner_startup.go  conectarea și citirea hărții
//	  runner_auction.go  ce facem la o rundă de licitație
//	  runner_trading.go  ce facem la un tick de joc
//	  world.go           ce știm despre joc în momentul de față
//	  location.go        harta: avanposturi, zone, populație
//	  products.go        mărfurile vândute de foraje
//
//	Licitație
//	  valuation.go       cât profit poate aduce un avanpost
//	  pool.go            cum se compară cu cele încă nelicitate
//	  auction.go         limita de preț și suma oferită
//	  safety.go          să nu rămânem fără niciun avanpost
//	  luck.go            puțină variație, ca ofertele să nu poată fi ghicite
//	  market.go          adaptare la cât plătesc ceilalți (doar varianta B)
//	  patience.go        experiment oprit: așteptarea unui avanpost mai bun
//
//	Tranzacționare
//	  demand.go          câți cumpără la un preț
//	  pricing.go         prețul de vânzare și ce învățăm din vânzări
//	  supply.go          contractele cu forajele
//
//	Reglaje și măsurători
//	  settings.go        toate valorile care se pot regla
//	  params.go          schimbarea lor la pornire, cu --param
//	  inputs.go          datele primite de funcțiile de decizie
//	  metrics.go         măsurători pentru benchmark; nu schimbă deciziile
//	  tick_log.go        fișierul CSV opțional, o linie pe tick
//
// Funcțiile de decizie (Price, PlanContracts, DecideBid) doar calculează: nu fac
// cereri la server, nu citesc ceasul și primesc tot ce le trebuie ca parametru.
package brain
