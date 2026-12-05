# Context pentru echipă

## Confirmat

- Manualul jocului din docs/GAME_MANUAL.md documentează fazele, REST, SSE, eligibilitatea și scorul. Serverul Java este referința pentru ordinea exactă a operațiilor. Scorul unei runde însumează soldul, stocul la cel mai mic preț de listă și rambursarea contractelor vii. Un avanpost este necesar pentru calificare.
- La conectare se descoperă harta și setările disponibile. Confirmă proprietarul după licitație. Prețul pozitiv trebuie stabilit înainte de prima vânzare. Contractele se plătesc integral, iar așteptarea reduce livrările. Un contract de un tick expiră înaintea activării.
- Serverul și consola se pornesc conform README.md. Botul competitiv pornește din `playbot/cmd/mybot` și decide în `playbot/internal/brain`. Botul de referință pornește din `playbot/cmd/bot`, iar profilurile de test din `playbot/adversari`. Toate folosesc clientul REST/SSE din `playbot/internal/client`.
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

## Faza 0 — Integrare SAP și reper de compilare

- Faza 0 a pornit de la `6ab5a20`. După integrarea ramurii `main` a echipei la `07e2a53`, modelul hărții păstrează și faza jocului citită de la server, folosită de runner la pornirea în timpul licitației. Tipurile REST au fost verificate conform controllerelor și DTO-urilor Java.
- `GET /game/state` furnizează `zones[].storeIds`, care se corelează cu `stores[].id` înaintea licitației. O listă goală confirmă lipsa avanposturilor în zonă. Câmpul absent lasă apartenența necunoscută pentru acea zonă. `GET /game/map` și evenimentele pot completa relațiile lipsă, iar `GET /stores/{id}` și evenimentele furnizează capacitățile rafturilor.
- Botul de referință confirmă proprietarii prin REST. Păstrează plafonul de ofertare raportat la sold, limita implicită de 2 avanposturi și maximum 7 furnizori per avanpost din `main`.
- Pe Go 1.27.4, `go test ./...`, `go vet ./...` și compilarea pentru `cmd/mybot`, `cmd/bot` și `adversari` au trecut. Detectorul de curse a fost încercat și cu cgo activ, dar mediul Windows nu are compilatorul GCC necesar.
- Înainte de integrarea lui `07e2a53`, testul local a ajuns la `FINISHED` la tick-ul 16 pe Default, fără geometrie REST. `mybot --inspect` a identificat toate cele 24 de avanposturi din 8 zone, dintre care 5 deservesc mai multe zone. Cu licitații secvențiale de 2 secunde, tick-uri de 800 ms și buget de 100.000, scorurile au fost 135.538 pentru `mybot` (2 avanposturi), 84.100 pentru adversarul `constant` (2) și 69.450 pentru botul de referință (1). Toate procesele au ieșit cu codul 0.
- Reperul local pentru comparații ulterioare este `rezultate-locale/phase0-smoke-20261204.json`, cu setările efective, rezultatele și hashurile executabilelor păstrate în `rezultate-locale/.phase0-work/`. Aceasta este o singură rulare de integrare.

## Audit înainte de concurs, 5 decembrie 2026

- Baza auditată este `809c8f9`, pe o copie curată la pornire. `go test ./...`, `go vet ./...` și compilarea pentru `cmd/mybot`, `cmd/bot` și `adversari` au trecut pe Go 1.27.4 pentru Windows.
- Regula de concurs a unei singure oferte pe avanpost este încălcată de `mybot` când un rival preia conducerea și trece intervalul minim dintre cereri. Un test local cu răspunsuri HTTP simulate a înregistrat două oferte acceptate pentru aceeași rundă, de 30.000 și 40.001. Evidența este în `rezultate-locale/.audit-20261205/one-offer-result.json`. Calificarea și măsurarea scorului trebuie reluate cu regula de ofertă unică.
- Revizuirea a identificat două riscuri condiționate de erori sau latență. Citirile REST sincrone la închiderea și deschiderea rundelor pot ocupa timpul disponibil pentru licitație. Un eșec la setarea prețului inițial poate lăsa botul să comande marfă înainte de confirmarea unui preț pozitiv. Meciurile locale fără erori injectate nu verifică aceste cazuri.
- Pe baza modelului actual există un risc condiționat de durata maximă a contractului. Serverul permite un contract de 2 tick-uri, cu cel mult o livrare, iar planificatorul Go omite toate comenzile cu durata sub 3 tick-uri. Verifică limita anunțată și reproduce cazul cu limită de 2 înainte de calificarea versiunii. Orizontul final este folosit la aprovizionare numai dacă botul primește durata meciului.
- Rezultatele istorice din `docs/PLAN_FINETUNE.md` rămân indicii de testat. Comparația avanposturilor a ridicat mediana de la 432.364 la 479.066, cu avantaj la media grupului în 8 din 12 meciuri. Reglarea ofertelor pentru furnizorii blocați a coincis cu scăderea anulărilor de la 70–73% la 7–10% în câte două meciuri pe variantă. Aceste măsurători provin din versiuni anterioare și din reguli locale de licitație.
- Cele două CSV-uri istorice arată solduri la tick-ul 2 de 73 și 3.987 după primele comenzi. Ele justifică măsurarea lichidității după licitație și după prima aprovizionare. Modulul de benchmark există în `hackitall2026/Cata` la `46ddf23` și poate fi folosit pentru comparații după verificarea compatibilității cu baza curentă.
- Meciul auditului pe Default a rulat 30 de tick-uri la 2 secunde, cu licitații secvențiale de 3 secunde, buget de 100.000, limită de 9 tick-uri pe contract și șapte profiluri de adversari. `mybot` a terminat pe locul 2 din 8, cu 152.743 puncte și 2 avanposturi, fără DNQ. A cheltuit 60.398 la licitație, iar soldul minim observat a fost 6.068 la tick-ul 2. Serverul a acceptat 14 contracte și o anulare. Cele două oferte au fost pentru avanposturi diferite în acest meci. Codul rulat corespunde lui `809c8f9`, iar documentația era în actualizare. Configurația, seed-urile și scorurile sunt în `rezultate-locale/20261205-verificare-curenta.json`.
- Ordinea propusă este oferta unică pe avanpost și regresia la reconectare, apoi calificarea sub latență și primul preț confirmat înainte de aprovizionare. Stabilim un reper conform pe hărți distincte înainte de reglarea valorii ofertei și a rezervei de numerar. Odată respectate regulile, comparăm rezultatele cu aceiași adversari și aceeași configurație, urmărind DNQ, scorul median, cash-ul și ticurile fără stoc.

## Benchmark, 4 decembrie 2026

`playbot/bench` compară versiuni ale botului `cmd/mybot` pe servere locale pornite de el. Comenzi, profile și limite: `playbot/bench/README.md`. Din `playbot`: `go run ./bench snapshot <nume>`, apoi `go run ./bench run --profil standard --variante "<nume>,curent"`. Cum decide botul acum și ce idei de reglaj avem: `docs/PLAN_RESEARCH.md`.

Verificat în rularea `20261204-231132-standard` (baza `24c87a5` cu măsurătorile necomise, 20 de echipe, 40 de avanposturi, 150 de tick-uri a 500 ms, runde de 3 s, hărți 0 și 1, 6 meciuri mixte, 2 simultane, 8 adversari de test cu variație 0,25):

- `v1`: scor median 685.010, cel mai slab 503.745; aceeași sursă a doua oară: 714.972 (NECONCLUDENT, +0,9% median pe perechi, dar între −22,5% și +43,4%);
- `v1` cu `--fara-comparatie`: 569.522, mai slab în 6 din 6 perechi;
- 100% calificare, 2 avanposturi, 149 de tick-uri decise, fără evenimente pierdute;
- memorie de vârf ~17 MB, calcul pe tick p95 sub 1 ms, de la tick la ultima cerere p95 ~24 ms.

Un meci de probă cu 80 ms întârziere și fluxul tăiat la 20 s (6 echipe): de la tick la ultima cerere p95 ~347 ms; 3 tăieri, 4 tick-uri fără decizie, reconectare ~2,1 s.

Limite: adversarii sunt profiluri de test, ordinea licitației nu se poate fixa, rețeaua reală și `-race` (cere compilator C) nu sunt testate.

## Concluzii din benchmarkul `rapid-puternic`, 5 decembrie 2026

- În rularea `20261205-113304-rapid-puternic`, snapshotul candidatului `v1` provine din `84356ea`, iar adversarii puternici au folosit implementarea locală de atunci. Meciul a avut 20 de echipe, 40 de avanposturi, harta cu seed 0, 60 de tick-uri la 500 ms și licitații de 3 secunde. Candidatul a terminat pe locul 2, cu 219.723 puncte și 2 avanposturi.
- Logul botului arată 15 oferte acceptate pentru 12 avanposturi. Avanposturile 19 și 14 au fost câștigate cu a doua ofertă acceptată, la 19.950 și 24.825. Avanpostul 27 a avut și el două oferte acceptate. Calificarea sub regula ofertei unice trebuie verificată separat. După blocarea unei a doua trimiteri, comparăm valoarea primei oferte și rezerva de capital cu regula aplicată.
- Aprovizionarea a înregistrat 27 de contracte, 4 anulări, pierderi din anulări estimate la 8.747 și 13 instantanee cu raftul gol din 118. Instantaneele indică lipsa stocului la acel moment. Cererea neservită nu este publicată. Comparația pentru aprovizionare urmărește activarea, costul efectiv, stocul și scorul.
- Calculul pe tick a avut p95 de 1,44 ms, iar de la tick la ultima cerere p95 a fost 50,15 ms. Rularea locală a avut 6 răspunsuri `BID_TOO_LOW`, zero oferte expirate și zero tick-uri fără decizie. Prioritatea tehnică este verificarea licitației cu latență și întreruperi SSE. Pentru concluzii de concurs repetăm pe mai multe hărți, la 2 secunde pe tick, cu versiuni și configurații înregistrate.
- Pe baza `68a38df`, corecția locală notează tentativa înainte de `POST /auction/bid`. În același proces, un răspuns pierdut, o ofertă respinsă sau reemiterea evenimentelor SSE nu permit o a doua trimitere pentru același `roundId`. Testul din audit care producea a doua ofertă trece după corecție. Suma și momentul primei oferte sunt neschimbate. Calificarea și scorul cu această regulă trebuie remăsurate, iar repornirea procesului nu recuperează evidența tentativelor.

## Prima ofertă pe `hack-sap-day2`, 5 decembrie 2026

- `openingShare` stabilește ținta minimă a primei oferte inclusiv când există o ofertă rivală mică. Suma respectă plafonul de evaluare și rezerva estimată pentru aprovizionare. Rezerva se aplică și în urgență și pe calea ofertei minime. Valoarea implicită rămâne `0.5`.
- În benchmarkul `20261205-124824-rapid-puternic` am rulat același binar cu `0.5` și `0.75`. Scenariul a avut 20 de echipe, 40 de avanposturi, harta cu seed 0, 30 de tick-uri la 2 secunde, licitații de 2 secunde și buget de 100.000. Ambele variante s-au calificat cu 2 avanposturi. Logurile arată 17, respectiv 9 trimiteri, fiecare pentru un avanpost distinct.
- Cu `0.5` scorul a fost 166.240, iar soldul după licitații 81.820. Cu `0.75` scorul a fost 148.701, iar soldul după licitații 56.469. Este o singură pereche de meciuri separate, cu ordine de licitație aleatorii. Rezultatul susține păstrarea lui `0.5` ca reper până la comparații suplimentare, fără a stabili o diferență generală de performanță.

## Ipoteze de testat

Euristicile și direcția Python/simulator/RL din docs/PLAN_BOT.md și docs/RESEARCH_BOT.md sunt propuneri. Validează beneficiul și costul cu măsurători înainte de schimbarea arhitecturii. Nu presupune că harta Default, bugetul sau durata locală sunt garantate la finală.

## Întrebări deschise

Mai trebuie stabilite numărul de tick-uri pe rundă, durata maximă a contractelor, bugetul inițial, durata unei licitații, parametrii economici și ce date despre rivali sunt vizibile. Repetă local pierderea primei licitații, achiziția la o rundă ulterioară și aprovizionarea celor două avanposturi. Dacă luăm în calcul Python pentru bot, comparăm latența de la eveniment la acceptarea ofertei în aceleași condiții.
