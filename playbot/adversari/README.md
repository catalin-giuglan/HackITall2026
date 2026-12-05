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
