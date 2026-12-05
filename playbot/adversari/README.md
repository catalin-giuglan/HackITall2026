# Adversari de test

Șapte comportamente contra cărora să jucăm. Sunt independenți de botul nostru (`internal/brain`): când îl reglăm, ei rămân la fel, deci rezultatele se pot compara.

## Cine sunt

| Profil | Licitație | Preț (față de cel mai scump foraj) | Marfă pe avanpost | Ce testează la noi |
|---|---|---|---|---|
| `constant` | oferă imediat 30% din cash | fix, de 1,8 ori | 60/tick, contracte de 20 | reperul simplu |
| `lunetist` | ultima 0,5 s, în pași, până la 40% | fix, de 1,7 ori | pornește de la 70, se adaptează | supralicitarea pe final |
| `agresiv` | imediat 55% din cash | fix, de 1,8 ori | pornește de la 60, contracte de 10 | primele runde scumpe |
| `rabdator` | ignoră 12 runde, apoi cel mult 10% | fix, de 1,7 ori | pornește de la 60, se adaptează | cine ia ce rămâne ieftin |
| `ieftin` | ultima 1,5 s, până la 25% | fix, de 1,2 ori | pornește de la 110, se adaptează | război de preț și forajul ieftin aglomerat |
| `scump` | un singur avanpost, până la 35% | fix, de 2,3 ori | 25/tick fix | un concurent care vinde puțin |
| `adaptiv` | ultima secundă, până la 30% | urcă la raft gol, coboară la stoc mare | pornește de la 60, contracte de 15 | un concurent care reacționează |

La preț adaptiv, `adaos` este prețul de pornire față de cel mai **ieftin** foraj.

Toți cumpără de la cel mai ieftin foraj cu loc liber, de aceeași marfă, și nu anulează contracte.

## Adversari puternici (`profiles/puternici/`)

Nu ocupă locuri implicit, ca meciurile obișnuite să rămână comparabile. Se cer pe nume: `--profiluri analist,razboinic,vanator` (cu `--echipe`) sau `--bot analist=<cheie>`.

| Profil | Licitație | Preț | Marfă |
|---|---|---|---|
| `analist` | 30% din cash × nota avanpostului, sub 0,9 doar la final, în ultima 1,5 s | de profit maxim | cât crede că vinde |
| `razboinic` | 35% × nota, minim 0,8, în ultimele 2 s | cu 10% sub cel de profit | cât crede că vinde |
| `vanator` | 45% × nota, minim 1,2, în ultima secundă | de profit maxim | cât crede că vinde |

Nota unui avanpost este populația zonelor lui împărțită la câte avanposturi are fiecare, față de medie (cel mult 2; limita nu trece de 70% din cash). Toți trei anulează contractele rămase în coadă și apoi oferă mai mult la forajul acela. Calculele sunt în `smart.go`, separate de botul nostru.

## Amenințări (tot în `profiles/puternici/`)

Făcute după regulile serverului: după ce e depășită, o echipă poate oferi din nou; nu există prelungire pe final. Folosesc doar ce vede un jucător. Se activează prin câmpurile opționale de mai jos; profilurile vechi joacă exact ca înainte. Codul e în `strategii.go`.

Nota `q` a unui avanpost: locuitorii zonelor lui împărțiți la câte avanposturi are zona, față de medie. Sumele sunt pentru 100.000 la start și se scalează cu `--bani`.

| Profil | Licitație | Preț și marfă |
|---|---|---|
| `allin` | primul la `q`≥1,4 (0,9 în ultima treime): cel mult min(62% din cash, cash−30.000); al doilea la `q`≥1,1: cash−8.000; nimic sub 0,8; în ultimele 2 s urcă cu limită/6 | operare comună |
| `sniper` | limitele lui `allin`, o singură ofertă cu ~300 ms înainte de final: min(limită, maxim+limită/5) | operare comună |
| `vanatorplafon` | `q`≥1,2: estimează cât dă un rival obișnuit din solduri și avanposturi (mediana) și dă cu 1 peste, în ultima secundă, cel mult cash−5.000 | operare comună |
| `subcotator` | ca `allin`, preferă zonele mari, mai ales pe cele în care e deja | 0,75 din prețul de profit (minim 1,4×cost în primele 150 de tick-uri) până are reputația 4,5, apoi 0,9 |
| `eficient` | ca `allin` | contracte cât permite serverul, înlocuite cu 3 tick-uri înainte; forajul plin: listă+7 la coadă |
| `valoare` | `q`≥1 (0,6 în ultimul sfert): cash×min(0,6, 0,28×`q`) | operare comună |
| `elita` | luneta, limitele lui `allin`, mai mult unde zona are puțini rivali | ca `eficient`, plus cerere corectată după vânzări și nimic nevandabil la final |

Toți: dacă în ultimele 8 runde n-au niciun avanpost, dau până la cash−3.000 pe orice (altfel ies descalificați și nu mai testează nimic). Operarea comună: preț max((R+cost)/2, R×(1−stoc/cerere)), cu R = 3×media prețurilor de listă; comandă vânzările așteptate de la cel mai ieftin foraj cu loc, în contracte de cel mult 40 de unități, de 20 de tick-uri (5 când banii nu ajung); anulează ce stă 3 tick-uri în coadă (sau cu un tick înainte să expire: expirat în coadă nu se mai rambursează) și oferă cu 1 mai mult.

| Câmp opțional | Înseamnă |
|---|---|
| `licitatie.strategie` | `allin`, `plafon` sau `valoare` |
| `licitatie.lunetaMs` | o singură ofertă cu atâtea ms înainte de final (200–500, variază între copii) |
| `licitatie.zoneMari`, `licitatie.monopol` | preferința pentru zone mari, respectiv fără rivali |
| `pret.subcotare` | înmulțitorul prețului cât își face reputația |
| `marfa.strategie` | `comuna` sau `continua` |
| `marfa.cererObservata`, `marfa.faraRisipa` | cererea corectată după vânzări; fără cumpărături nevandabile |

Lungimea meciului o știu din `--echipe` (cu `--ticks`); cu `--bot` numai dacă `--ticks` e dat explicit.

Limite: cu `lunetaMs` ≤ 500 și pauza serverului de 500 ms între oferte, a doua ofertă a lunetistului (cere ≥550 ms rămase) nu se întâmplă practic niciodată; cât ceasul serverului e estimat dintr-o singură rundă, trage cu 250 ms mai devreme. Nu au fost reglați prin meciuri: sunt ipoteze despre rivali buni.

## Adversari „pro” (tot în `profiles/puternici/`)

Codul e în `strategii_pro.go`; profilurile de mai sus joacă exact ca înainte. Folosesc doar ce vede un jucător.

De ce se opreau amenințările la un avanpost: al doilea cerea nota cel puțin 1,0–1,1 cu banii rămași după primul, iar plasa „ultimele 8 runde” era doar pentru cine n-avea nimic. De ce `elita`, `subcotator` și `eficient` cu două avanposturi ieșeau aproape de zero: după licitație rămâneau puțini bani, cumpărau pe 5 tick-uri cu adaos de până la +7, stăteau la coadă și anulau (penalizare 20%), iar prețul era calculat din costul unui contract lung, deci uneori sub costul real.

| Profil | Licitație | Marfă |
|---|---|---|
| `premium` | primul excepțional (nota ≥1,4 la început, pragul scade): cel mult min(66% din cash, cash−36.000); în ultimele 1,2 s o ofertă de 80% din limită, apoi toată; al doilea: cash−6.000, sigur în ultimele 8 runde | expertă |
| `profet` | prețul de câștig din raportul preț/notă al vânzărilor văzute, plus 10% (încă 20% când au rămas puține la fel de bune sau a trecut o treime fără niciunul); nu trece de cel mai bogat rival | expertă |
| `aprovizionare-expert` | ca `pereche` (52% pe primul), în pași, al doilea sigur | expertă |
| `campion` | ca `premium`, dar cel mult 60% pe primul, ofertă în ultima secundă, preferă zonele fără rivali, al doilea sigur | expertă |

Marfa „expert”: alege forajul după preț împărțit la șansa de activare (învățată din coadă), cumpără doar în locul liber, adaos cel mult +5 și numai cât rămâne profit, anulează după 2–5 tick-uri în coadă, bucăți de cel mult 40 de unități care expiră decalat, durată 5–30 după bani, 10% peste vânzările așteptate, cerere corectată după vânzări, nimic nevandabil la final, preț cel puțin 1,15 × costul real.

Opțional: `licitatie.alDoileaSigur` (și pentru `pereche`, `allin`, `valoare`).

## Cum îi pornim

Un singur proces pornește oricâți; fiecare are nevoie de cheia unei echipe (mai jos, cheile demo ale serverului local, din README-ul principal). Echipa Alpha rămâne pentru botul nostru. Ordinea:

1. creăm și publicăm jocul cu echipele respective;
2. pornim adversarii și botul nostru;
3. pornim licitația.

Toți șapte, într-un singur terminal:

```powershell
cd C:\Users\Catalin\Desktop\SpiceRush\playbot; $env:Path += ';C:\Program Files\Go\bin'; go run ./adversari --server http://localhost:8081 --bot constant=beta-key-00000000200000000000000 --bot lunetist=gamma-key-0000000300000000000000 --bot agresiv=delta-key-0000000400000000000000 --bot rabdator=epsilon-key-00000050000000000000 --bot ieftin=zeta-key-00000006000000000000000 --bot scump=eta-key-000000007000000000000000 --bot adaptiv=theta-key-0000000800000000000000
```

Doar unul:

```powershell
cd C:\Users\Catalin\Desktop\SpiceRush\playbot; $env:Path += ';C:\Program Files\Go\bin'; go run ./adversari --server http://localhost:8081 --bot lunetist=beta-key-00000000200000000000000
```

Botul nostru:

```powershell
cd C:\Users\Catalin\Desktop\SpiceRush\playbot; $env:Path += ';C:\Program Files\Go\bin'; go run ./cmd/mybot --server http://localhost:8081 --api-key alpha-key-0000000100000000000000 --log-file meci.csv
```

Procesul se închide singur la finalul meciului. Același profil poate fi pornit de mai multe ori, cu chei diferite.

## Meci la scara concursului (20 de echipe, 40 de avanposturi)

O singură comandă face harta, echipele și jocul, apoi pornește 19 adversari (profilurile de mai sus, pe rând):

```powershell
cd C:\Users\Catalin\Desktop\SpiceRush\playbot; $env:Path += ';C:\Program Files\Go\bin'; go run ./adversari --server http://localhost:8081 --echipe 20
```

După ce scrie că așteaptă `Team Alpha`, pornim botul nostru în alt terminal (comanda de mai sus). Licitația pornește singură.

- Pe server nu trebuie să ruleze alt meci. Un joc rămas în lobby de la o rulare oprită este anulat automat.
- Implicit: 300 de tick-uri a 500 ms și runde de 5 secunde, cam 6 minute. Se schimbă cu `--ticks`, `--tick-ms`, `--runda`, `--bani`, `--avanposturi`.
- `--suprapunere N` pune unul din N avanposturi în două zone (1 = toate); implicit ca până acum (unul din 5).
- `--roluri fisier` scrie ce profil joacă fiecare echipă adversă.
- La final, clasamentul se vede în admin, la rezultate.
- Harta este inventată după proporțiile celei locale. Adversarii se înghesuie la cel mai ieftin foraj și rămân fără marfă, deci scorul nostru contra lor iese mult mai bun decât ar ieși contra unor echipe reale.

## Variația aleatoare

Fiecare adversar își trage propriile valori în jurul profilului (limita, momentul ofertei, prețul, cantitatea), iar limita și momentul mai diferă puțin de la o rundă la alta. Așa, două copii ale aceluiași profil nu mai oferă aceeași sumă.

- `--variatie 0.25` (implicit) cât diferă; `0` = exact ca în profil.
- `--seed N` aceleași valori ca la rularea în care s-a afișat sămânța. Meciul întreg nu se repetă identic, pentru că ordinea rundelor o alege serverul.

Și botul nostru are variație la sumă și moment: `--variatie` (implicit 0.15) și `--seed` la `cmd/mybot`.

## Comparăm două variante ale botului

`--rezervate K --chei fisier.txt` lasă K echipe fără adversar și le scrie cheile în fișier, câte o linie `cheie nume`. Pornim cu ele alte copii ale botului nostru, în același meci. Licitația pornește după ce s-au conectat toate.

## Cum schimbăm sau adăugăm un adversar

Fiecare profil e un fișier în `profiles/`. Modificăm valorile și rulăm din nou cu `go run`. Pentru unul nou, copiem un fișier și îl dăm ca nume (`--bot numele=cheie`) sau ca drum (`--bot ./altul.json=cheie`).

| Câmp | Înseamnă |
|---|---|
| `licitatie.fractiune` | cel mult atât din cash pe un avanpost |
| `licitatie.maxAvanposturi` | câte cumpără |
| `licitatie.secundeInainte` | `0` = oferă imediat; altfel doar în ultimele atâtea secunde |
| `licitatie.totDintrOData` | oferă direct limita, nu în pași |
| `licitatie.rundeDeAsteptat` | câte runde de la început ignoră |
| `pret.adaos` | înmulțitorul prețului |
| `pret.adaptiv` | prețul se mișcă după stoc |
| `marfa.unitatiPeTick` | cât vrea pe tick, pentru fiecare avanpost |
| `marfa.durata` | tick-uri pe contract (scade singură dacă serverul refuză) |
| `marfa.adaptiv` | cantitatea se mișcă după stoc |

## Limite

- 7 profiluri și 8 chei demo; pentru 20 de echipe trebuie echipe în plus pe server.
- Se pot îmbunătăți: nu se uită la cerere, la rivali sau la reputație.
