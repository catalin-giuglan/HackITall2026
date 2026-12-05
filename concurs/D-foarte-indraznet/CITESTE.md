# Varianta D foarte îndrăzneață (0,20)

Este botul D cu `maxReserveShare=0.20`: poate oferi cel mult 80% din banii avuți (D obișnuit, cu
0,34: 66%). Același `mybot.exe` ca în [D-avanpost-bun](../D-avanpost-bun/CITESTE.md); diferă doar
această valoare.

## Pornire

Din directorul principal al proiectului (`SpiceRush`), cu adresa și cheia de la organizatori.
**Copiați toată linia**:

```powershell
.\concurs\D-foarte-indraznet\mybot.exe --server http://ADRESA:PORT --api-key CHEIA_PRIMITA --playing-ticks 500 --param firstFraction=0.45 --param qualityExponent=1.5 --param secondFraction=0.6 --param secondMaxBetter=1 --param maxReserveShare=0.20 --param openingShare=0.8 --param bidWindow=1200ms --param firstMinQuality=1.1
```

Prima linie afișată trebuie să conțină `maxReserveShare=0.20`, lângă celelalte opțiuni din comandă.

## Când o alegem

Dacă în runda 1 avanposturile bune s-au vândut între circa 72.000 și 80.000. Rămân doar 20.000 pentru al doilea avanpost și pentru marfă, deci riscul e mai mare.

Regula completă și restul instrucțiunilor: [../CITESTE.md](../CITESTE.md).
