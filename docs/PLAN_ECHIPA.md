# Plan de lucru pentru echipă (circa 2 ore)

Scop: la final avem **reguli scrise** pentru preț, aprovizionare și licitație, destul de clare ca să fie programate direct. Acum nu scriem cod.

Detalii și surse: [RESEARCH_BOT.md](RESEARCH_BOT.md).

## 0. Ce știm acum din prezentare

| Subiect | Răspuns |
|---|---|
| Harta de concurs | necunoscută în avans: alte zone, populații, avanposturi, capacități, foraje. Nimic fixat în cod. |
| Echipe și avanposturi | circa 20 de echipe; în notițe 40 de avanposturi, maxim 2 per echipă |
| Rulare | botul stă pe laptopul nostru; URL-ul serverului vine duminică dimineață |
| Intervenție | în rundă nu; între runde modificăm, testăm, reconectăm |
| Clasament | suma averii din 3 runde. Fără avanpost într-o rundă = DNQ, foarte grav |
| Avere | cash + stoc la cel mai ieftin preț de foraj + rambursarea contractelor (minus penalizare) |
| Licitație | nu îți poți ridica oferta cât conduci; la sume egale rămâne prima |
| Pitch | primele 7; 10 minute + 5 de întrebări; 30% din scorul final |
| Ce se punctează la pitch | strategie și raționament, profunzime tehnică, interpretarea rezultatelor, răspunsuri |

## 1. Program

| Minute | Cine | Ce |
|---|---|---|
| 0–15 | toți | citim secțiunea 0 și mecanica de mai jos |
| 15–70 | pe roluri | fișele A, B, C (și D dacă sunteți 4) |
| 70–95 | toți | punem regulile cap la cap (secțiunea 3) |
| 95–110 | toți | scenarii „ce facem dacă” (secțiunea 4) |
| 110–120 | toți | ordinea de implementare și cine face ce |

Roluri: A preț, B aprovizionare, C licitație, D robustețe și pitch. Cu 3 oameni, D se face împreună la final. Cu 2, unul ia A + B, altul C.

### Mecanica pe scurt (toți)

1. Licitație: câștigi avanposturi.
2. Semnezi contracte, plătite integral în avans. Livrările încep după coadă.
3. Pui preț. Fără preț, marfa se dă gratis.
4. Clienții unei zone se împart între avanposturile deținute, după reputație.
5. Cerere = clienți × 1,5 × (1 − preț / R), cu R = 3 × media prețurilor forajelor.
6. Reputația scade când nu acoperi cel puțin 80% din cerere și când ești mai scump decât media zonei.

Cifrele 1,5, 3 și 80% sunt cele implicite din codul local.

## 2. Fișe pe roluri

La fiecare: răspundeți la întrebări, faceți exercițiul, scrieți regula ca „dacă … atunci …”. Exemplele folosesc harta locală (R ≈ 65,6).

### Fișa A: preț și reputație

Întrebări:

1. Ce preț punem când avem marfă destulă?
2. Ce preț punem când marfa nu ajunge?
3. Ce preț punem cu raftul gol (la început și în pauze)?
4. Când acceptăm să fim peste media zonei? Ce schimbă faptul că suntem singuri în zonă?
5. Cât de des recalculăm prețul și ce schimbare minimă merită trimisă?
6. Ce facem în ultimele tick-uri cu stocul rămas?

Exercițiu: un avanpost are 100 de clienți (cerere maximă 150) și 30 de unități pe raft. Comparați prețul 42 cu prețul 53: câte vindeți, ce venit aveți, ce se întâmplă cu reputația?

<details><summary>Verificare</summary>

La 42: cerere 54, vândute 30, venit 1.260, onorare 56% → reputația scade cu circa 0,012. La 53: cerere 29, vândute 29, venit 1.537, onorare 100% → reputația crește cu 0,004.
</details>

Rezultat de predat: formula prețului pentru cele trei situații (stoc destul, puțin, zero).

### Fișa B: aprovizionare și contracte

Întrebări:

1. Câte unități pe tick cerem pentru un avanpost și din ce calculăm?
2. Ce durată alegem? Ce pierdem și ce câștigăm cu una lungă?
3. În ce ordine alegem forajele și câte folosim?
4. Când plătim peste prețul de listă ca să nu stăm în coadă? Ce facem cu un contract blocat?
5. Când semnăm înlocuitorul, ca să nu apară pauză?
6. Câți bani ținem deoparte?
7. Când ne oprim din cumpărat la final? Când merită anularea (pierdem 20%)?

Reguli de reținut: un contract de durată `d` aduce `d − 1` livrări; ce nu încape pe raft se pierde; un contract rămas în coadă până la `endTick` nu se rambursează.

Exercițiu: 54 de unități/tick de la un foraj de 18. Cât costă un contract de 20 de tick-uri și unul de 5? Care e costul real pe unitate livrată? După câte tick-uri de vânzare la 42 vă recuperați banii pe cel de 20?

<details><summary>Verificare</summary>

20 de tick-uri: 19.440, cost real 18,95. 5 tick-uri: 4.860, cost real 22,5. Recuperare: 19.440 / (54 × 42) ≈ 9 tick-uri.
</details>

Rezultat de predat: formula cantității, durata, ordinea forajelor, regula de reînnoire și de oprire.

### Fișa C: licitație

Întrebări:

1. Ce face un avanpost valoros? (populație accesibilă, număr de zone, câți rivali din aceeași zonă, capacitate de raft)
2. Cum transformăm asta într-o sumă maximă, știind durata meciului?
3. Cât dăm maximum pe primul și pe al doilea? Câți bani trebuie să rămână pentru marfă?
4. Oferim devreme sau în ultima secundă? Termenul nu se prelungește, dar o ofertă târzie se poate pierde.
5. Ce facem dacă rundele trec și n-avem nimic?
6. Cum folosim faptul că soldurile rivalilor se văd în clasament?
7. Ce schimbăm dacă mai multe runde sunt deschise simultan?

De știut: ordinea rundelor nu se cunoaște în avans. La deschiderea rundei aflăm zonele și capacitatea raftului; botul trebuie să evalueze pe loc.

Exercițiu: un avanpost vinde 54 de unități/tick cu câștig de 23 pe unitate. Cât aduce în 50 de tick-uri și în 600? Cât ați plăti în fiecare caz, având 100.000?

<details><summary>Verificare</summary>

Câștig pe tick: 1.242. În 50 de tick-uri circa 62.000, în 600 circa 745.000 (fără pierderile de pornire). Suma de oferit e decizia voastră.
</details>

Rezultat de predat: formula ofertei maxime, momentul ofertei, regula de siguranță pentru primul avanpost.

### Fișa D: robustețe și pitch

1. Ce face botul dacă pierde conexiunea? Cum recitește starea fără să dubleze contracte?
2. Cum răspunde la 429 (prea multe cereri) și la o cerere cu rezultat necunoscut?
3. Cum schimbăm URL-ul și cheia în câteva secunde duminică?
4. Ce notăm la fiecare tick ca să explicăm rezultatul? (cash, stoc, vânzări, preț, reputație, avere)
5. Ce 3 grafice arătăm la pitch? Ce comparăm? (bot de referință față de botul nostru)
6. Cine verifică laptopul: alimentare, rețea, fără repaus automat.

Rezultat de predat: listă de verificare pentru duminică și lista datelor de salvat.

## 3. Punem regulile cap la cap (toți)

Cele trei fișe consumă aceiași bani. Decideți:

1. Din 100.000, cât merge pe avanposturi, cât pe primele contracte, cât rămâne rezervă?
2. Dacă prețul cerut de A vinde mai puțin decât cumpără B, cine cedează?
3. Dacă banii nu ajung pentru ambele avanposturi, pe care îl aprovizionăm întâi?
4. Cum aflăm durata meciului, dacă nu ne-o spun organizatorii? (serverul respinge un contract prea lung și spune limita; implicit limita e 10% din meci)

Completați:

| Decizie | Regula noastră | Cifre de reglat |
|---|---|---|
| Preț cu stoc destul | | |
| Preț cu stoc puțin | | |
| Preț cu raft gol | | |
| Cantitate/tick | | |
| Durată contract | | |
| Alegere foraj și primă | | |
| Reînnoire | | |
| Oprire la final | | |
| Ofertă maximă, avanpost 1 | | |
| Ofertă maximă, avanpost 2 | | |
| Momentul ofertei | | |
| Rezervă de cash | | |

## 4. Scenarii „ce facem dacă” (toți)

1. Meciul are 50 de tick-uri. Dar dacă are 1.000?
2. Harta are un singur foraj sau capacitate totală mai mică decât cererea.
3. Câștigăm un singur avanpost.
4. Suntem singuri într-o zonă. Dar cu încă 4 rivali?
5. Toți rivalii scad prețul sub costul nostru.
6. Rivalii cheltuie mult la licitație și rămân fără bani.
7. Botul repornește la jumătatea rundei.
8. În runda 1 ieșim prost: ce avem voie să schimbăm până la runda 2?

## 5. Întrebări încă fără răspuns pentru organizatori

1. Câte tick-uri are un meci și cât durează un tick? Numărul de tick-uri nu se vede din API; în notițe apare doar „circa 20 de minute”.
2. Care e durata maximă a unui contract?
3. Harta e aceeași în toate cele 3 runde?
4. Licitația e secvențială sau paralelă pe zone?
5. Parametrii de cerere și reputație sunt cei impliciți?
6. La ce oră începem, cât e pauza între runde și există un server de test înainte?

Restul se citesc din API la conectare: setările licitației, harta, forajele și ce informații sunt vizibile.

## 6. Ordinea de implementare propusă

1. Conectare, reconectare, loguri.
2. Licitație simplă care garantează un avanpost.
3. Preț (fișa A).
4. Aprovizionare (fișa B).
5. Licitație îmbunătățită (fișa C).
6. Fiecare regulă se testează separat contra botului de referință, comparând averea finală.
