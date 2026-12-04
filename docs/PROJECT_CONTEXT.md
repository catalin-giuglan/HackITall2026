# Context pentru echipă

## Confirmat

- Manualul jocului din docs/GAME_MANUAL.md documentează fazele, REST, SSE, eligibilitatea și scorul. Serverul Java este referința pentru ordinea exactă a operațiilor. Scorul unei runde însumează soldul, stocul la cel mai mic preț de listă și rambursarea contractelor vii. Un avanpost este necesar pentru calificare.
- La conectare se descoperă harta și setările disponibile. Confirmă proprietarul după licitație. Prețul pozitiv trebuie stabilit înainte de prima vânzare. Contractele se plătesc integral, iar așteptarea reduce livrările. Un contract de un tick expiră înaintea activării.
- Serverul și consola se pornesc conform README.md. Clientul REST/SSE, starea și strategia Go sunt în playbot/internal/{client,game,strategy}. Punctul de intrare este playbot/cmd/bot. Consolele web și harta sunt furnizate de mentori.
- Folosim un meci cap-coadă și o versiune de referință ca verificare locală.

## Finala de duminică, 6 decembrie 2026

Reguli comunicate de echipă pentru concurs:

- Se joacă trei runde pe trei hărți noi, cu un tick la 2 secunde. Botul își construiește evaluarea din datele hărții curente. Pentru calificare trebuie să câștigăm cel puțin un avanpost în fiecare rundă. Limita este de două avanposturi pe rundă.
- Avanposturile se licitează pe rând. Urmărim cea mai mare sumă vizibilă și trimitem o singură ofertă pentru fiecare avanpost, fără supralicitare după depășire. Aplicăm regula de concurs chiar dacă serverul local permite o nouă ofertă după pierderea poziției de lider.
- Rezervăm bani pentru primele contracte. Un avanpost contribuie la avere prin profit și prin stocul rămas. Plata de la licitație rămâne o cheltuială. Clasamentul însumează averea din cele trei runde, cu regulile de clasificare din manual. Averea pe rundă însumează soldul, valoarea stocului la cel mai ieftin preț de listă pentru produs și valoarea de rambursare a contractelor încă vii.
- Contractele se plătesc integral la semnare. Pentru fiecare foraj, serverul examinează ofertele în ordine descrescătoare a prețului și activează un contract doar când întreaga cantitate per tick încape în capacitatea liberă. Un contract nu se poate edita. Anularea aplică penalizarea de 20% la valoarea eligibilă pentru rambursare. Livrarea peste capacitatea raftului se pierde, iar lipsa stocului poate reduce reputația.
- Obiectivul este un bot adaptiv. Oferta depinde de hartă, buget și starea calificării. Aprovizionarea și prețurile se ajustează folosind stocul, contractele, cererea estimată și reputația observată.

## Implicații pentru strategie

- Reputația aparține avanpostului și influențează cota de clienți în fiecare trib deservit. La fiecare tick, serverul combină rata de servire cu diferența față de prețul mediu ponderat al vânzărilor efective. Efectul de preț apare într-un trib când cel puțin două avanposturi vând același produs acolo. Cu valorile implicite, 80% din cererea dispusă să cumpere este pragul neutru pentru rata de servire.
- Evaluăm avanposturile după cererea accesibilă, concurența estimată, capacitatea de stocare, costul aprovizionării și timpul rămas. Un avanpost ieftin cu puțini rivali poate fi o achiziție bună pentru calificare. Comparăm profitul suplimentar al celui de-al doilea cu prețul său și cu banii necesari să le aprovizionăm pe ambele.
- Pentru foraje, folosim costul pe unitate estimată a fi livrată, ținând cont de capacitatea liberă, așteptare și spațiul pe raft. Pentru preț, comparăm marja, stocul disponibil și evoluția reputației pe mai multe tick-uri.

## Proprietatea avanposturilor, verificată local

- Într-un meci local controlat în `ZONE_PARALLEL`, evenimentul `CLOSED` a raportat liderul cu oferta de 30.000 și rezultatul `FALLBACK`. `GET /game/state` și `GET /stores/{id}` au indicat echipa cu oferta de 20.000 drept proprietar. Reproducerea este în `rezultate-locale/repro-auction-results.json`.
- Înainte de a aplica limita de avanposturi, botul citește acum `stores[].owner` din `GET /game/state`. `CLOSED` scoate licitația din lista rundelor deschise. Soldul folosit la licitație vine din `GET /teams/me`, iar aprovizionarea folosește avanposturile proprii din evenimentele `market`.
- Testele Go acoperă supraestimarea și subestimarea proprietăților, evenimente `CLOSED` omise și reîncercarea după o eroare temporară la citirea proprietarilor. Cele două cazuri de atribuire eșuează pe botul vechi și trec după corecție.

Noul reper local este `rezultate-locale/referinta-proprietari-20261204-171725.json`. Pe Default, în `SEQUENTIAL`, cu 50 de tick-uri la 2 secunde, licitații de 2 secunde, buget de 100.000 și contracte de 5 tick-uri, Team Alpha (bot corectat) și Team Beta (copia locală de dinaintea corecției) au încheiat cu câte două avanposturi și 48.120 puncte fiecare. Ambele echipe s-au calificat. Este un singur meci cap-coadă la baza `899afa4`, cu modificări locale.

## Observat la configurare, 4 decembrie 2026

- Ramura hack-sap-day1 la 899afa4 conține deja modificări ale strategiei pentru mai multe contracte și avanposturi. Copia de lucru avea editări în docs/PLAN_BOT.md, playbot/README.md și playbot/cmd/bot/main.go. Verifică sursele curente înainte de a lucra după problemele enumerate în plan.
- Reperul istoric este rezultate-locale/vineri-referinta-20261204-115243.json. Pe Default, doi boți de referință, 50 ticks la 2 secunde, contracte de 5 ticks, fiecare a obținut 98.749, cu un avanpost. Acest rezultat precedă versiunea curentă și trebuie remăsurat înaintea unei comparații cu ea.
- Mediul local verificat anterior folosește JDK 25, Maven 3.9.11 și Go 1.27.4. Serverul local permite meciuri de integrare. La configurare nu am identificat teste sau benchmarkuri urmărite în Git după numele fișierelor.

## Ipoteze de testat

Euristicile și direcția Python/simulator/RL din docs/PLAN_BOT.md și docs/RESEARCH_BOT.md sunt propuneri. Validează beneficiul și costul cu măsurători înainte de schimbarea arhitecturii. Nu presupune că harta Default, bugetul sau durata locală sunt garantate la finală.

## Întrebări deschise

Mai trebuie stabilite numărul de tick-uri pe rundă, durata maximă a contractelor, bugetul inițial, durata unei licitații, parametrii economici și ce date despre rivali sunt vizibile. Repetă local pierderea primei licitații, achiziția la o rundă ulterioară și aprovizionarea celor două avanposturi. Dacă luăm în calcul Python pentru bot, comparăm latența de la eveniment la acceptarea ofertei în aceleași condiții.
