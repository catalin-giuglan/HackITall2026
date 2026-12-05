# Varianta D: avanpost bun

Dă mult și târziu pe avanposturile foarte bune și păstrează bani pentru al doilea.

## Pornire

Din directorul principal al proiectului (`SpiceRush`), cu adresa și cheia de la organizatori.
**Copiați toată linia**, nu o scrieți de mână:

```powershell
.\concurs\D-avanpost-bun\mybot.exe --server http://ADRESA:PORT --api-key CHEIA_PRIMITA --playing-ticks 500 --param firstFraction=0.45 --param qualityExponent=1.5 --param secondFraction=0.6 --param secondMaxBetter=1 --param maxReserveShare=0.34 --param openingShare=0.8 --param bidWindow=1200ms --param firstMinQuality=1.1
```

`500` este numărul de tick-uri de joc anunțat. Dacă organizatorii spun altul, schimbați-l.

Prima linie afișată trebuie să conțină:

```
parametri_schimbati="firstFraction=0.45 qualityExponent=1.5 secondFraction=0.6 secondMaxBetter=1 maxReserveShare=0.34 openingShare=0.8 bidWindow=1200ms firstMinQuality=1.1"
```

Dacă lipsește ceva de acolo, opriți cu `Ctrl+C` și porniți din nou cu linia întreagă. Pornit
fără opțiuni, acest `mybot.exe` joacă la fel ca A.

Folosiți numai `mybot.exe` din acest folder: cele din A și B nu cunosc `maxReserveShare`.

Regulile pentru ziua concursului sunt în [../CITESTE.md](../CITESTE.md).

## Ce face altfel decât A

- Primul avanpost: doar de la calitatea 1,1 (spre finalul licitației orice), cu limită care crește
  mai repede cu calitatea și poate ajunge la circa două treimi din bani.
- Al doilea: dă mult mai mult din ce rămâne și nu îl mai refuză dacă urmează altele mai bune.
- Prima ofertă e 80% din limită, în ultimele 1,2 secunde.
- Prețurile și aprovizionarea sunt la fel ca în A.

## Ce știm din teste

Mai bună decât A în 14 din 20 de perechi, în primele 7 în 16 meciuri din 20 (A: 9). Pe hărțile
de confirmare a ratat la limită regula (8 din 12) și a ieșit mai slabă contra grupului
`puternic`. Plătește cam dublu la licitație. Detalii: `docs/RAPORT_ADVERSARI.md`.
