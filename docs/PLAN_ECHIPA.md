# Plan de lucru pentru echipă (circa 2 ore)

Scop: la final avem **formule și reguli** pentru preț, aprovizionare și licitație, destul de clare ca să fie programate direct. Nu alegem sume fixe: botul le calculează din ce citește de la server, iar coeficienții se reglează prin teste. Acum nu scriem cod.

Detalii și surse: [RESEARCH_BOT.md](RESEARCH_BOT.md).

## 0. Ce știm acum din prezentare

| Subiect | Răspuns |
|---|---|
| Harta de concurs | **3 hărți diferite**, câte una pe rundă, necunoscute în avans. Nimic fixat în cod și nimic păstrat de la o hartă la alta. |
| Durata unui tick | „probabil” tot 2 secunde în PLAYING (răspuns organizator) |
| Licitație | **SEQUENTIAL**: un avanpost pe rând (răspuns organizator) |
| Buget de start | botul îl citește din `auctionSettings.startingBalance` |
| Echipe și avanposturi | circa 20 de echipe; în notițe 40 de avanposturi, maxim 2 per echipă |
| Rulare | botul stă pe laptopul nostru; URL-ul serverului vine duminică dimineață |
| Intervenție | în rundă nu; între runde modificăm, testăm, reconectăm |
| Clasament | suma averii din 3 runde. Fără avanpost într-o rundă = DNQ, foarte grav |
| Avere | cash + stoc la cel mai ieftin preț de foraj + rambursarea contractelor (minus penalizare) |
| Oferte | nu îți poți ridica oferta cât conduci; la sume egale rămâne prima |
| Pitch | primele 7; 10 minute + 5 de întrebări; 30% din scorul final |
| Ce se punctează la pitch | strategie și raționament, profunzime tehnică, interpretarea rezultatelor, răspunsuri |

## 1. Program

| Minute | Cine | Ce |
|---|---|---|
| 0–15 | toți | citim secțiunea 0 și mecanica de mai jos |
| 15–70 | fiecare separat | omul 1: fișele A și D; omul 2: fișa B; omul 3: fișa C |
| 70–95 | toți | punem regulile cap la cap (secțiunea 3) |
| 95–110 | toți | scenarii „ce facem dacă” (secțiunea 4) |
| 110–120 | toți | ordinea de implementare și cine face ce |

Suntem 3. Prețul (A) are deja o formulă propusă, așa că omul 1 o verifică în circa 25 de minute, apoi trece la robustețe și pitch (D). Aprovizionarea (B) și licitația (C) au câte un om.

### Mecanica pe scurt (toți)

1. Licitație: câștigi avanposturi.
2. Semnezi contracte, plătite integral în avans. Livrările încep după coadă.
3. Pui preț. Fără preț, marfa se dă gratis.
4. Clienții unei zone se împart între avanposturile deținute, după reputație.
5. Cerere = clienți × 1,5 × (1 − preț / R), cu R = 3 × media prețurilor forajelor.
6. Reputația scade când nu acoperi cel puțin 80% din cerere și când ești mai scump decât media zonei.

Cifrele 1,5, 3 și 80% sunt cele implicite din codul local.

## 2. Fișe pe roluri

La fiecare: răspundeți la întrebări și scrieți regula ca formulă sau ca „dacă … atunci …”. Cifrele din exemple sunt de pe harta locală și servesc doar la înțelegere.

### Fișa A: preț și reputație

Nu alegeți un preț. Botul îl recalculează la fiecare tick, pentru fiecare avanpost, cu:

```
preț = rotunjit în sus( max( Pprofit × (1 − a) ,  Pstoc ) )

Pprofit = (R + c) / 2          cel mai bun preț când avem marfă destulă
Pstoc   = R × (1 − S / M)      prețul la care cererea cât stocul
```

| Factor | Ce înseamnă | De unde îl luăm |
|---|---|---|
| `R` | prețul la care nu mai cumpără nimeni: 3 × media prețurilor forajelor | `/suppliers` (3 e valoarea implicită) |
| `c` | costul pe unitate livrată: prețul plătit × d / (d − 1), pentru durata `d` | contractele noastre |
| `S` | marfa de vândut în tick-ul următor: stoc + livrarea care vine | `market`, contracte active |
| `M` | cererea maximă: suma pe zone din populație × reputația noastră / suma reputațiilor × 1,5 | `/game/state`, `zone-stats` |
| `a` | reducerea pentru concurență, între 0 și un maxim (de pornire 0,15) | reputația noastră față de rivali |

Aceeași formulă acoperă toate cazurile (R ≈ 65,6, c ≈ 19, M = 150):

| Stoc `S` | Pprofit | Pstoc | Preț | Ce se întâmplă |
|---|---|---|---|---|
| 80 | 42,3 | 30,6 | 43 | marfă destulă, prețul cu profit maxim |
| 30 | 42,3 | 52,5 | 53 | marfă puțină, vindem tot mai scump |
| 0 | 42,3 | 65,6 | 66 | raft gol, cerere zero, fără penalizare |

**Cum se adaptează singură**

- **Rivali** (prețurile lor sunt ascunse): dacă reputația noastră e sub media din zonă deși am avut marfă, `a` crește cu un pas; dacă e peste, `a` scade. Singuri în zonă, `a = 0`.
- **Cererea reală** poate diferi de calcul: `M` se înmulțește cu un factor `α`, corectat după vânzări (`α` nou = 0,8 × `α` + 0,2 × vândut / prognozat). Corecția se face doar când nu am rămas fără stoc.
- **Final de meci:** `c` devine cel mai mic preț de foraj, adică valoarea stocului nevândut.

Întrebări pentru voi (fără cifre exacte):

1. Lipsește vreun factor? (capacitatea raftului, timpul rămas, banii rămași)
2. Vrem să sacrificăm profit la început ca să strângem reputație? Când?
3. Preferăm să fim mai ieftini și să vindem volum sau mai scumpi și să riscăm mai puțin?
4. Cât de repede să reacționeze `a` și `α`? Prea repede înseamnă preț care oscilează.

Rezultat de predat: lista factorilor și, pentru fiecare coeficient (`a` maxim, pasul, 0,8/0,2), dacă îl testăm sau îl lăsăm fix.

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

Rezultat de predat: formula cantității (din cererea prognozată, stoc și spațiu pe raft), regula de durată, ordinea forajelor, reînnoirea și oprirea.

### Fișa C: licitație

Întrebări:

1. Ce face un avanpost valoros? (populație accesibilă, număr de zone, câți rivali din aceeași zonă, capacitate de raft)
2. Ce formulă transformă asta într-o sumă maximă, ca fracțiune din bugetul citit de la server și în funcție de durata meciului?
3. Cât dăm maximum pe primul și pe al doilea? Câți bani trebuie să rămână pentru marfă?
4. Oferim devreme sau în ultima secundă? Termenul nu se prelungește, dar o ofertă târzie se poate pierde.
5. Ce facem dacă rundele trec și n-avem nimic?
6. Cum folosim faptul că soldurile rivalilor se văd în clasament?

De știut: ordinea rundelor nu se cunoaște în avans. La deschiderea rundei aflăm zonele și capacitatea raftului; botul trebuie să evalueze pe loc.

Exercițiu: un avanpost vinde 54 de unități/tick cu câștig de 23 pe unitate. Cât aduce în 50 de tick-uri și în 600? Cât ați plăti în fiecare caz, având 100.000?

<details><summary>Verificare</summary>

Câștig pe tick: 1.242. În 50 de tick-uri circa 62.000, în 600 circa 745.000 (fără pierderile de pornire). Suma de oferit e decizia voastră.
</details>

Rezultat de predat: factorii din formula ofertei maxime, momentul ofertei, regula de siguranță pentru primul avanpost.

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

| Decizie | Formula sau regula | De ce factori depinde | Ce reglăm prin teste |
|---|---|---|---|
| Preț | fișa A | R, c, S, M | `a` maxim, pasul, corecția `α` |
| Cantitate/tick | | | |
| Durată contract | | | |
| Alegere foraj și primă | | | |
| Reînnoire | | | |
| Oprire la final | | | |
| Ofertă maximă, avanpost 1 | | | |
| Ofertă maximă, avanpost 2 | | | |
| Momentul ofertei | | | |
| Rezervă de cash | | | |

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

1. Câte tick-uri are un meci? Nu se vede din API; în notițe apare „circa 20 de minute”, adică vreo 600 de tick-uri a câte 2 secunde.
2. Care e durata maximă a unui contract?
3. Parametrii de cerere și reputație sunt cei impliciți?
4. La ce oră începem, cât e pauza între runde și există un server de test înainte?

Restul se citesc din API la conectare: setările licitației, harta, forajele și ce informații sunt vizibile.

## 6. Ordinea de implementare propusă

1. Conectare, reconectare, loguri.
2. Licitație simplă care garantează un avanpost.
3. Preț (fișa A).
4. Aprovizionare (fișa B).
5. Licitație îmbunătățită (fișa C).
6. Fiecare regulă se testează separat contra botului de referință, comparând averea finală.
