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

## Licitații cu adversari puternici, 5 decembrie 2026

Rularea 20261205-133404-standard-puternic a încheiat 48 din 48 de meciuri. A folosit 20 de echipe, 40 de avanposturi, hărțile 0 și 1, 150 de tick-uri la 500 ms, licitații de 3 secunde și buget de 100.000. Fiecare variantă s-a calificat în 12 din 12 meciuri.

| Variantă | Scor median | Meciuri cu 2 avanposturi | Runde cu tentative repetate |
|---|---:|---:|---:|
| v1 (84356ea) | 501.452 | 11/12 | 49 |
| 3db778c, mustMinQuality=0.7 | 312.150 | 2/12 | 0 |
| 3db778c, mustMinQuality=0.9 | 332.254 | 0/12 | 0 |
| 3db778c, mustMinQuality=0.9 și maxQuality=1.5 | 288.017 | 2/12 | 0 |

Meciurile sunt grupate după hartă și seed-ul adversarilor, cu ordine de licitație aleatorii. Comparația nu izolează efectul răbdării, deoarece lipsește 3db778c cu parametrii impliciți, iar v1 a putut trimite mai multe oferte în aceeași rundă. Rata de achiziție a celui de-al doilea avanpost și prețul primului sunt ipoteze de investigat cu un candidat conform, pe cel puțin trei hărți, la tick-uri de 2 secunde.

La verificare, Cata (90520f2) folosea o pauză între oferte, iar hack-sap-day2 (3db778c) avea protecția per roundId și rezerva pentru aprovizionare în calculul plafonului. Verifică aceste două protecții pe binarul de concurs înainte de a accepta un rezultat de performanță.

## Consolidarea candidatului pe bot-improvements-day2

Baza de lucru este Cata, commit 90520f2. Snapshotul local p0-pre-90520f2 are SHA-256 cu prefixul f69599ba1a9e, identic cu executabilul din rularea de la 15:31. Rularea din 20261205-153115-standard-puternic a calificat toate cele 48 de variante-meci, dar toate variantele au repetat tentative în aceeași rundă. Configurația implicită 90520f2 a avut oferte multiple acceptate în 35 de runde, inclusiv în 11 dintre cele 12 achiziții ale celui de-al doilea avanpost. Folosim rezultatul drept comparație istorică.

| Prioritate | Constatare și acțiune |
|---|---|
| P0, regulă și calificare | Am reprodus câte două POST-uri pentru același roundId după acceptare, HTTP 400 și răspuns pierdut. Runner marchează tentativa înainte de rețea și o păstrează la replay și la reconectare SSE. Confirmă proprietarul prin REST. Rezerva de aprovizionare și limitele serverului se aplică și ofertelor minime și de urgență. Deadline-ul POST este cel mai apropiat dintre limita locală și sfârșitul rundei. Evidența rămâne în memoria procesului. |
| P0, tranzacționare | Un prim PUT eșuat putea fi urmat de comandă fără preț pozitiv confirmat. Comanda așteaptă confirmarea pentru produsul respectiv. Un preț pozitiv confirmat anterior rămâne disponibil dacă o actualizare eșuează. |
| P0, contracte și final | Contractele în coadă expiră înaintea activării la EndTick. Botul solicită anularea până la EndTick−1, înaintea operațiilor de preț și aprovizionare. Limita serverului de 2 tick-uri permite o livrare cu activare imediată. Durata 1 nu produce livrări. Dacă orizontul configurat este atins, oprirea comenzilor rămâne activă. |
| P1, lichiditate și stoc | Al doilea avanpost consumă capital și capacitate suplimentare. Planificatorul poate concentra lichiditatea pe primul avanpost din instantaneu. Măsoară cash după primele comenzi și profitul marginal al celui de-al doilea înainte de schimbarea alocării. Capacitatea raftului este comună tuturor produselor. Când se schimbă produsul, spațiul ocupat de celelalte trebuie inclus în prognoză. |
| P1, furnizori și prețuri | O coadă poate indica lipsa capacității fizice. Separă acest caz de o ofertă cu premium insuficient înainte de a mări prețul sau a împărți comanda. Costul efectiv al contractelor active întârziate depinde de EndTick−StartTick. Cererea este rotunjită pe fiecare zonă în Java, iar reputația depinde și de cererea servită. Testează prețuri discrete și costul marginal doar pe un reper conform. |
| P1, runtime | Citirea proprietarilor și a soldului se face sincron în licitație. La pierderea răspunsului unei comenzi, instantaneul SSE este necesar pentru reconciliere. Reproducerea stării vechi și a comenzilor ambigue este următorul test înainte de modificarea buclei de procesare. |
| P2, optimizare | Calitatea relativă și cash-ul determină oferta curentă. Profitul absolut, costul marginal al celui de-al doilea avanpost, diversificarea și alegerea prețului în jurul valorii terminale sunt ipoteze de comparat separat. Păstrăm răbdarea dezactivată implicit. |

Controlul p0-auction-90520f2 a terminat 3/3 meciuri în 20261205-180214-standard-puternic. Au fost 20 de echipe, 40 de avanposturi, hărțile 101–103, licitații de 2 secunde, 45 de tick-uri la 2 secunde, buget de 100.000, plafon de contracte de 9 tick-uri și 7 rivali din snapshoturi plus 12 adversari de test. Scorurile au fost 183.855, 134.662 și 248.706 (mediană 183.855). Numărul de avanposturi a fost 2, 1 și 2, cu maximum o tentativă pe rundă. Rivalii istorici pot licita repetat. Serverul folosește o ordine aleatorie a licitațiilor.

### Comparații și decizie

- 20261205-180630-standard-puternic a rulat 8/8 meciuri separate. Același binar p0-hardened-90520f2 (869a6253edd0) a jucat pe hărțile 101 și 102, cu 20 de echipe, 40 de avanposturi, 500 de tick-uri la 500 ms, licitații de 2 secunde, buget de 100.000 și plafon server de 50. Toate variantele s-au calificat de două ori, cu zero tentative repetate și zero tick-uri ratate. Contractele la plafonul cerut au fost 358 din 364 pentru 10, 259 din 272 pentru 20, 63 din 69 pentru 35 și 101 din 125 pentru 50.
- 20261205-180915-standard a comparat patru copii din fiecare snapshot, pe hărțile 104–106, în trei meciuri comune la 2 secunde și 35 de tick-uri. Toate cele 24 de participări s-au calificat. Mediana a fost 147.520 pentru control și 148.250 pentru p0-hardened. Cel mai slab scor a crescut de la 108.633 la 117.479, iar media a scăzut de la 153.837 la 151.453. Au fost zero tentative repetate.
- 20261205-180713-standard-puternic a comparat o pereche pe harta 103, cu latență de 80 ms, tăieri SSE la 45 s și capacitate 0,8. Controlul a avut 56.265 și un avanpost, p0-hardened a avut 82.658 și două. Ambele s-au calificat, cu câte patru întreruperi și zero tentative repetate. Controlul nu a activat niciunul dintre cele 14 contracte. Candidatul a activat 16 din 35. Ordinea licitațiilor diferă. Trei anulări confirmate au fost retrimise după replay și au primit 409. Regresia cu două instantanee identice a reprodus cererea dublă, iar p0-release reține anularea confirmată pe ID.
- 20261205-181552-standard-puternic a testat p0-release-90520f2 (1fecceac20eb) în aceleași condiții adverse, pe hărțile 103, 107 și 108. Rezultat 3/3 calificate, câte două avanposturi, 25 de tentative pe avanposturi distincte, zero expirări în coadă și zero răspunsuri 409 de anulare. Scorurile au fost 50.393, 204.880 și 79.747 (total 335.020). Au existat patru tăieri SSE în fiecare meci. Toate cele 44 de decizii așteptate per meci au fost procesate. Un DELETE a expirat și p95 de la tick la ultima cerere a depășit 2 secunde în două meciuri, pe durata altui benchmark.

- 20261205-182018-standard-puternic a repetat stresul în izolare pe harta 103. Candidatul s-a calificat cu un avanpost, 9 tentative distincte și 4 deconectări. p95 de la tick la ultima cerere a fost 260 ms, cu un tick ratat. Scorul 16.235 și locul 20 au coincis cu doar 1 contract activat din 13, 12 anulări, 38.553 pierdere estimată și raft gol în 90,7% dintre observații. Ordinea licitațiilor a diferit față de celelalte rulări.
- 20261205-182353-rapid a confirmat limita efectivă de 2 tick-uri. Candidatul a plecat cu durată cerută 20, a primit limita explicită și a trimis apoi 50 de contracte de câte 2 tick-uri, dintre care 45 activate. Scorul a fost 100.595, locul 1, cu două avanposturi și fără tentative repetate.

| Durată cerută (tick-uri) | Scor median | Minim | Meciuri cu 2 avanposturi |
|---:|---:|---:|---:|
| 10 | 1.684.290 | 1.547.865 | 2/2 |
| 20 | 1.803.217 | 1.721.800 | 2/2 |
| 35 | 1.203.222 | 1.124.035 | 0/2 |
| 50 | 1.473.545 | 1.252.284 | 2/2 |

Păstrăm plafonul implicit de 20 și mustMinQuality=0. Fiecare alternativă a pierdut ambele perechi. Două perechi sunt suficiente pentru triere. Efectul duratei asupra economiei din PLAYING trebuie separat de efectul ei asupra evaluării și rezervei din licitație înainte de următorul reglaj. La 50, pierderea mediană estimată din contracte a fost 104.561, față de 44.776 la 20, deși ambele variante au avut câte două avanposturi în fiecare meci. La 35, diferența de portofoliu explică de ce comparația de scor nu izolează politica de contracte. Următoarea ipoteză economică este reducerea costului comenzilor în coadă în condiții de capacitate saturată, unde pierderile și activările pot fi măsurate direct.

Rularea 20261205-182417-rapid-puternic a comparat aceeași versiune p0-release cu stuckQueueTicks=3 și 6 sub capacitate 0,8. Patru meciuri separate, hărțile 103 și 108, 35 de tick-uri la 500 ms, contracte de cel mult 9 tick-uri, fără latență injectată. Toate s-au calificat fără tentative repetate. La 6, minimul a scăzut de la 116.296 la 86.346, iar pierderea mediană estimată din contracte a crescut de la 6.281 la 12.714. Păstrăm valoarea 3.

Verificări locale: go test ./..., go vet ./..., go build ./... și git diff --check au trecut. Race detection a cerut cgo, iar cu CGO_ENABLED=1 compilatorul gcc a lipsit din PATH. Benchmarkurile au folosit serverul local cu amprenta 4d2c87b1f54d și Go 1.27.4. Măsurătorile din meciuri suprapuse includ contendența mașinii.

Fallback local: playbot/bench/baselines/p0-release-90520f2/mybot.exe cu --contract-dur 20, openingShare=0.5 implicit și răbdare dezactivată implicit. Configurează --playing-ticks după valoarea anunțată și --server / --api-key pentru instanța dorită. API-ul de jucător nu publică plafonul contractelor. Botul îl reduce după respingerea explicită a duratei. Cu playing-ticks necunoscut, evaluarea nu presupune un număr de tick-uri, iar tranzacționarea nu poate planifica exact finalul.

## Aprovizionare sub saturație, 5 decembrie 2026

Fallback-ul p0-release-90520f2 a rămas la SHA-256 1fecceac20eb1320d6ed4e38f811aff2a921f934f23126981c1638b981d87851. Setările implicite pentru concurs rămân --contract-dur 20, mustMinQuality=0 și stuckQueueTicks=3. Benchmarkul scurt original a aplicat limita de 9 tick-uri din 45 × 0,2.

Reproducerea 20261205-183539-standard-puternic a folosit exact configurația și rivalii din 20261205-182018-standard-puternic. Cu altă ordine de licitații, botul s-a calificat cu două avanposturi și 68.892 de puncte, față de un avanpost și 16.235 în original. Activările au fost 7/29 și 1/13. Pierderile estimate din anulări au fost apropiate: 38.993 și 38.553, cu 22 și 12 anulări. În original primele opt blocuri de 124–130 unități/tick, fiecare pentru 9 tick-uri, au fost anulate după trei tick-uri. Piața a activat contracte în 44 din 45 de tick-uri. Logul agregat nu arată câtă capacitate disponibilă avea fiecare foraj la selecția fiecărui contract.

În Java, forajul activează integral doar o comandă care încape, în ordinea prețului. Contractele active eliberează capacitatea după procesarea cozii în tick-ul expirării. O ofertă mai mare nu eliberează capacitate. Comanda încă în coadă expiră fără rambursare la EndTick. În Go, planificatorul de referință considera cantitatea din coadă la fel ca livrarea activă și repeta blocuri mari când toate forajele erau pline.

- procurementMode=0 selectează politica P0. Modurile 1 și 2 cumpără în funcție de capacitatea liberă observată, de costul efectiv estimat și de marja la vânzare. Folosesc comenzile proprii observate pentru a limita primele de preț. Un refuz care coincide cu dispariția capacității nu majorează automat prima. Împart cantitatea când un lot nu încape sau există indicii de concurență în coadă. Scurtează contractele după cash și orizontul rămas.
- Doar modul 2 poate plasa o comandă mică în coadă, la prețul de listă, cu un singur lot incert la un moment dat. Cere o eliberare observată recent sau una estimată dintr-un contract propriu. Bugetul pentru acea comandă este cel mult 10% din sold. O comandă în coadă consumă buget și poate ocupa raft dacă se activează. Prognoza livrărilor certe folosește contractele active.
- Prima versiune, b9de1521a09f, a fost testată la 500 ms. În 20261205-184123-rapid-puternic, scorele mediane pe 103/108 au fost 132.833 / 159.960 / 164.917 pentru P0 / 1 / 2. Modul 2 a câștigat 2/2 perechi, cu overflow estimat median 337 față de 0 și vârf median de bani în coadă 41.586 față de 25.637. Modul 1 a câștigat o pereche din două.
- În 20261205-184145-rapid-premium-agresiv, 20 echipe, capacitate 0,8, buget 45.000, 45 tick-uri la 500 ms, hărțile 107/109, cei șapte rivali în Go au avut plafon 12 pentru premium. Scorurile pe hărți au fost 146.750/66.997 (P0), 51.440/133.024 (1), 173.122/113.794 (2). Modul 2 a redus costul estimat pe unitate utilizabilă la 27,43/27,57, de la 29,81/32,11, și rafturile goale la 12,5%/11,36%, de la 32,95%/42,05%. Pierderea mediană din anulări a crescut de la 12.294 la 15.730. Toate variantele s-au calificat fără oferte repetate în ambele screeninguri.
- Screeningul suprapus a expus scrieri după tick-uri deja depășite, inclusiv anulări ajunse după activare sau expirare. Versiunea deec12d56d09 verifică cel mai nou tick SSE înaintea scrierilor din modurile adaptive. Un request deja transmis poate totuși ajunge după actualizarea stării pe server. Regresia introduce un tick mai nou în flux și verifică zero scrieri bazate pe instantaneul precedent.

### Aprovizionare normală și durată lungă

În 20261205-184809-standard, P0 și ambele moduri v2 au jucat simultan pe hărțile 101 și 102, cu 20 echipe, capacitate implicită, 500 de tick-uri la 500 ms și contracte cerute de 20. Toți s-au calificat cu două avanposturi și fără tentative repetate. Portofoliile au inclus avanposturi diferite, iar cele trei variante s-au concurat direct.

| Variantă | Scor median | Minim | Activări / trimise | Pierdere mediană estimată | Cost estimat / unitate utilizabilă | Raft gol |
|---|---:|---:|---:|---:|---:|---:|
| P0 imuabil | 5.315.151 | 5.192.823 | 329 / 348 | 39.777 | 18,72 | 4,26% |
| V2, mod 1 | 4.635.221 | 4.270.253 | 407 / 604 | 289.342 | 20,74 | 1,80% |
| V2, mod 2 | 4.840.996 | 3.775.796 | 336 / 496 | 287.478 | 20,81 | 1,15% |

Așteptarea mediană a activărilor a rămas un tick. Numerarul operațional mediu pe meci, agregat prin mediană, a fost 2,330 milioane / 2,071 milioane / 2,073 milioane. Overflow-ul median estimat a fost 2.754 / 3.527 / 3.394, iar p95 median de la tick la ultima cerere 56 / 63 / 78 ms. Mai puține rafturi goale au venit cu mult mai multe anulări și cu avere mediană mai mică. Rezultatul oprește promovarea ambelor moduri ca opțiuni implicite.

### Confirmare la 2 secunde pe tick

20261205-185011-standard-puternic a comparat P0 și V2 modul 2 cu configurația originală pe harta 103. Ambele s-au calificat fără tentative repetate, expirări în coadă sau anulări respinse, cu patru deconectări SSE fiecare. P0 a terminat cu 152.233 puncte, două avanposturi și locul 3. V2 a terminat cu 140.605 puncte, un avanpost și locul 2. Activările au fost 20/38 și 15/23. Pierderile estimate din anulări au fost 41.630 și 12.789. Vârfurile capitalului în coadă au fost 45.630 și 32.535. Costul net, ajustat cu rambursarea terminală, pe unitate utilizabilă estimată a fost 31,20 și 22,24. Rafturile goale au fost 37,50% și 15,91%. Ambele au avut 0 overflow estimat și așteptare mediană de un tick. p95 de la tick la ultima cerere a fost 554 ms și 272 ms. Controlul a rulat parțial în paralel cu benchmarkul lung. Ordinea licitațiilor și portofoliile diferă, deci perechea nu izolează contribuția aprovizionării la scor sau la latență.

Păstrăm p0-release-90520f2 ca variantă de concurs. Modurile adaptive sunt disponibile pentru experimente. Reducerea pierderilor la saturație din perechea la 2 secunde justifică investigarea unei intervenții limitate la calea de comandă atunci când toate forajele sunt pline. Criteriul de promovare este o creștere repetată a averii în saturație, cu calificarea menținută și fără regresie pe piața normală.

## Oferta pentru al doilea avanpost, 5 decembrie 2026

Experimentul opțional secondOpeningShare=0.8 crește ținta ofertei numai cu un avanpost deja confirmat și calitate de cel puțin secondMinQuality. Păstrează plafonul de ofertare, rezerva de aprovizionare, fereastra și politica pentru primul avanpost. Valoarea implicită 0 păstrează politica P0. Testele acoperă oferta pentru primul avanpost, al doilea sub prag, rezerva și plafoanele serverului și rivalului.

În 20261205-191039-standard-puternic cele două configurații au folosit același binar p0-second-bid (SHA-256 prefix 371ea3cc291c), 20 echipe, 40 avanposturi, hărțile 104/107/112, 100 tick-uri la 500 ms, licitații de 2 secunde, buget de 100.000 și plafon de contracte de 20 tick-uri. Fiecare variantă s-a calificat în 3/3 meciuri cu două avanposturi și fără tentative repetate.

| Configurație | Scor median | Minim | Calitate mediană a celui de-al doilea | Cash median după licitații |
|---|---:|---:|---:|---:|
| P0, implicit | 528.232 | 424.648 | 1,71 | 57.846 |
| secondOpeningShare=0.8 | 435.031 | 372.207 | 1,06 | 74.444 |

Varianta experimentală a câștigat două perechi cu diferențe de +3,2% și +2,4%, iar pe harta 112 a pierdut cu 33,9%. În acel meci, înaintea celei de-a doua achiziții, toate cele 18 avanposturi cu calitate de cel puțin 0,9 câștigate de rivali s-au închis la sau peste limita botului raportată la deschidere. Șase au avut limită 0. Al doilea avanpost cumpărat a avut calitate 0,68 și a costat 12.845, după relaxarea pragului în ultima treime. Controlul a câștigat un avanpost de calitate 2,00, la 46.950, într-o altă ordine de licitații.

Ținta de 0,8 rămâne experimentală. Proba nu susține promovarea sau confirmarea la ritmul concursului. Următoarea ipoteză este să măsurăm separat relaxarea pragului pentru al doilea avanpost și valoarea marginală a achiziției după preț și rezerva de aprovizionare. Portofoliul și ordinea diferită a licitațiilor limitează atribuirea diferențelor de avere parametrului.

## Plafonul de profit marginal pentru al doilea avanpost, 5 decembrie 2026

Binarul p0-second-value (SHA-256 prefix 1b749e64854c) include parametrul secondProfitShare, implicit 0. Când există un singur avanpost confirmat și datele permit evaluarea, plafonul experimental este fracția configurată din profitul candidatului net de costul mărfii, minus efectul asupra profitului primului avanpost în zonele comune. Modelul menține concurenții așteptați constanți și presupune conservator că avanpostul candidat ar fi rămas nevândut fără achiziția noastră. Folosește orizontul de joc configurat. Cu date insuficiente se aplică politica P0. Oferta pentru primul avanpost, limitele serverului și rezerva de cash sunt păstrate.

- 20261205-192430-standard-puternic: hărțile 104/107/112, 60 tick-uri la 500 ms, 20 echipe, 40 avanposturi, licitații de 2 secunde, buget 100.000, durată de contract 20. Plafonul de 25% a fost calculat în 62 de runde, toate peste limita P0. Mediana scorului 297.108 vs 265.878 reflectă variația meciurilor, deoarece plafonul nu a redus nicio limită.
- 20261205-192934-standard-puternic: hărțile 113/114, tick-uri de 2 secunde și aceleași setări economice. Pragul de 15% a fost ales după ce telemetria primei serii a arătat că ar coborî sub limita P0 în 31 din 36 de runde cu limită pozitivă. Pe hărțile noi, a coborât sub limita obișnuită în 34 din 58 de runde cu estimare. Au existat 11 runde în care prețul de închidere s-a situat peste plafonul experimental și cel mult la limita P0 de la deschidere. Asta delimitează oportunități pentru investigație, fără a garanta câștigul la licitație.

| Configurație la 2 secunde | Scor median | Minim | Cash median după licitații | Meciuri cu 2 avanposturi |
|---|---:|---:|---:|---:|
| P0, implicit | 320.414 | 261.712 | 59.068 | 2/2 |
| secondProfitShare=0.15 | 217.274 | 191.005 | 87.356 | 1/2 |

Toate cele 10 participări din cele două serii s-au calificat, fără tentative repetate pe avanpost. Pe 113, al doilea avanpost a avut calitate 2,60 și preț 48.526 la P0, față de 0,91 și 14.520 cu plafonul experimental. Pe 114, P0 a cumpărat două avanposturi, iar candidatul unul. Ordinea aleatorie și portofoliile diferite limitează inferența cauzală. În ambele perechi la 2 secunde, cash-ul economisit a coincis cu avere finală mai mică. Păstrăm secondProfitShare=0 și binarul P0 pentru concurs. Plafonul scalat din profitul estimat în 60 de tick-uri cere măsurare distinctă înainte de extrapolare la meciuri de 500 de tick-uri.

## Candidatul local pentru concurs, 6 decembrie 2026

Branch-ul local `bot-competition-main` pleacă de la `85271fa`. Fallback-ul `release-main-85271fa` are SHA-256 cu prefixul `c505d5c7d586`. Candidatul `release-main-startup` are prefixul `4d945c7aacff` și adaugă reîncercarea citirii echipei și hărții. Am reprodus oprirea codului original după un HTTP 503. Testele candidatului acoperă recuperarea după 503 și 502, oprirea la 401 și 403 și anularea contextului. Politica de joc rămâne cea din main cu experimentele dezactivate.

Validarea locală a folosit 20 de echipe, 40 de avanposturi, 35 de tick-uri la 2 secunde, licitații de 2 secunde, buget de 100.000, contracte de cel mult 20 de tick-uri, latență injectată de 80 ms și întreruperi SSE la 45 de secunde.

| Versiune | Hartă | Scor | Avanposturi | Tentative distincte | Contracte activate |
|---|---:|---:|---:|---:|---:|
| Fallback main | 103 | 133.991 | 2 | 9 | 6 |
| Candidat | 101 | 98.232 | 2 | 13 | 10 |
| Candidat | 102 | 91.051 | 1 | 7 | 3 |
| Candidat | 103 | 89.075 | 1 | 8 | 5 |

Toate cele patru meciuri jucate s-au încheiat cu calificare, fără oferte repetate sau tick-uri ratate. Candidatul a avut câte trei întreruperi SSE pe hartă. Harta 102 a fost reluată cu același seed după ce serverul local a întâlnit un port ocupat. Pe harta 101, p95 de la tick la ultima cerere a fost 3,06 s în lotul paralel. Comparația scorurilor nu izolează startup-ul, deoarece licitațiile au avut ordine aleatorii și portofolii diferite.

Rapoarte locale în `playbot/bench/results`: `20261206-002355-standard-puternic` pentru fallback, `20261206-002550-standard-puternic` pentru candidat și `20261206-002758-standard-puternic` pentru reluarea hărții 102. Binarele se află în `playbot/bench/baselines`, sub numele versiunilor. Setări recomandate: `--contract-dur 20`, `--playing-ticks` din configurația organizatorilor și valorile implicite ale strategiei. Verificați adresa serverului dacă pornirea continuă să reîncerce.

## Ipoteze de testat

Euristicile și direcția Python/simulator/RL din docs/PLAN_BOT.md și docs/RESEARCH_BOT.md sunt propuneri. Validează beneficiul și costul cu măsurători înainte de schimbarea arhitecturii. Nu presupune că harta Default, bugetul sau durata locală sunt garantate la finală.

## Întrebări deschise

Mai trebuie stabilite numărul de tick-uri pe rundă, durata maximă a contractelor, bugetul inițial, durata unei licitații, parametrii economici și ce date despre rivali sunt vizibile. Repetă local pierderea primei licitații, achiziția la o rundă ulterioară și aprovizionarea celor două avanposturi. Dacă luăm în calcul Python pentru bot, comparăm latența de la eveniment la acceptarea ofertei în aceleași condiții.
