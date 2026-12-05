# Botul de concurs

Fiecare variantă are folderul ei, cu `mybot.exe` și instrucțiunile de pornire. Programele sunt
pentru Windows pe 64 de biți și nu cer Go sau Java. A și B sunt construite din commit-ul
`a1af21c`; D are alt `mybot.exe`, construit mai târziu, cu un reglaj în plus.

| folder | variantă | ce face |
|---|---|---|
| [A-de-baza](A-de-baza/CITESTE.md) | valorile implicite | licitație prudentă |
| [B-adaptare-piata](B-adaptare-piata/CITESTE.md) | cu adaptare la piață | ca A, urcă limita dacă avanposturile bune se vând scump |
| [D-avanpost-bun](D-avanpost-bun/CITESTE.md) | avanpost bun | dă mult mai mult pe avanposturile foarte bune |

## Ce variantă pornim

**Runda 1: D, cu 0,34.** După rundă, ne uităm la ce sumă s-au vândut avanposturile bune
(`calitate` de la 1,3 în sus), în linia `runda închisă ... suma=`:

| avanposturile bune s-au vândut | runda următoare | oferta noastră maximă |
|---|---|---|
| sub 45.000 sau fără oferte | [A-de-baza](A-de-baza/CITESTE.md) | limita lui A |
| 45.000 – 60.000 | [D-prudent](D-prudent/CITESTE.md) (0,40) | 60% din bani |
| 60.000 – 66.000 | [D-avanpost-bun](D-avanpost-bun/CITESTE.md) (0,34) | 66% |
| 66.000 – 72.000 | [D-indraznet](D-indraznet/CITESTE.md) (0,28) | 72% |
| 72.000 – 80.000 | [D-foarte-indraznet](D-foarte-indraznet/CITESTE.md) (0,20) | 80% |
| peste 80.000 | rămânem pe D (0,34) | nicio valoare de mai sus nu ajunge |

- Sumele presupun că pornim cu 100.000. Procentul e doar un plafon: pentru un avanpost mai slab,
  `limita` din terminal poate fi mai mică.
- Dacă am luat deja două avanposturi bune, nu schimbăm nimic.
- Regula e o judecată după o singură rundă, nu a fost testată.
- Toate variantele D folosesc același `mybot.exe`; diferă doar `maxReserveShare`.

Schimbăm numai între runde, nu în timpul unui meci.

## Dacă jucăm cu A: când trecem la B

După fiecare rundă, ne uităm în terminal la licitație:

- `runda deschisă` arată `calitate` și `limita` noastră;
- `runda închisă` arată `castigator` și `suma`.

Trecem la B doar dacă avanposturi cu `calitate` de la 1,2 în sus au plecat de mai multe ori la
alții pe sume peste `limita` noastră, iar noi am rămas cu avanposturi slabe sau cu unul singur.
Dacă am luat două avanposturi bune, rămânem pe A. Un loc slab din alt motiv nu se repară cu B.

## La fiecare dintre cele 3 runde

- Botul se închide singur la finalul meciului. **Porniți-l din nou înainte de fiecare rundă.**
- Porniți-l înainte să înceapă licitația. Pornit la mijlocul ei, joacă în continuare, dar
  nu mai știe câte runde au trecut și cumpără mai prudent.
- Rulați **un singur bot** cu aceeași cheie, de pe un singur laptop. Niciodată două variante deodată.
- Dacă se închide în timpul meciului, dați din nou aceeași comandă.
- Cheia se scrie doar în terminal. Nu o puneți în fișiere din proiect și nu o trimiteți pe Git.
- Nu adăugați alte opțiuni față de cele din comanda variantei.
- Laptopul: la priză, fără repaus automat, cu rețea stabilă. Nu închideți terminalul.

## Ce trebuie să vedeți

| mesaj | înseamnă |
|---|---|
| `bot pornit echipa=...` | s-a conectat; verificați că e numele echipei noastre |
| `runda deschisă ... limita=...` | participă la licitație |
| `meci încheiat cash=...` | meciul s-a terminat |
| `pornire eșuată, reîncercăm` | serverul nu răspunde încă sau adresa e greșită; botul tot încearcă |
| `botul s-a oprit ... HTTP 401` sau `403` | cheia este greșită |

## Dacă trebuie reconstruit

Cere Go. Din directorul `playbot`, de pe branch-ul `Cata`, fiecare comandă pe rând:

```powershell
go build -trimpath -o ..\concurs\A-de-baza\mybot.exe ./cmd/mybot
```

```powershell
Copy-Item ..\concurs\A-de-baza\mybot.exe ..\concurs\B-adaptare-piata\mybot.exe
```

D cere codul cu reglajul `maxReserveShare`:

```powershell
go build -trimpath -o ..\concurs\D-avanpost-bun\mybot.exe ./cmd/mybot
```

Nu construiți din `main`: acolo nu este această variantă a botului.
