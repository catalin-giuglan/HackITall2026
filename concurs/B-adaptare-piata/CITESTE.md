# Varianta B: adaptare la piață

De rezervă, pentru cazul în care la licitație ceilalți ne iau avanposturile bune.

## Pornire

Din directorul principal al proiectului (`SpiceRush`), cu adresa și cheia de la organizatori:

```powershell
.\concurs\B-adaptare-piata\mybot.exe --server http://ADRESA:PORT --api-key CHEIA_PRIMITA --playing-ticks 500 --param marketCap=1.5 --param marketMinQuality=1.2
```

`500` este numărul de tick-uri de joc anunțat. Dacă organizatorii spun altul, schimbați-l.

**Cele două `--param` fac diferența.** `mybot.exe` din acest folder este același cu cel din A:
pornit fără ele, joacă exact ca A. Verificați că prima linie afișată conține
`parametri_schimbati="marketCap=1.5 marketMinQuality=1.2"`.

Oprire: `Ctrl+C`. Regulile pentru ziua concursului sunt în [../CITESTE.md](../CITESTE.md).

## Ce face în plus față de A

- Dacă avanposturile bune se vând scump, ridică limita de cel mult 1,5 ori pe avanposturile cu
  calitatea de la 1,2 în sus, fără să treacă prin asta de jumătate din bani.
- Intră în funcțiune abia după 3 vânzări de avanposturi cu calitatea de la 1,0 în sus. Din acel
  moment, liniile `runda deschisă` pot arăta `piata` peste 1.
- Nu ține minte nimic de la o rundă la alta.
- Prețurile și aprovizionarea sunt la fel ca în A.

## Ce știm din teste

Fără câștig dovedit. În 12 meciuri a fost mai bună decât A în 6 și mai slabă în 6. Riscul este
să plătească mai mult pe un avanpost.
