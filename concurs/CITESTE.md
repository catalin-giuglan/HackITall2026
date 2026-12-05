# Botul de concurs

Fiecare variantă are folderul ei, cu `mybot.exe` și instrucțiunile de pornire. `mybot.exe`
(Windows, 64 de biți) este construit din commit-ul `a1af21c` și nu cere Go sau Java.

| folder | variantă | când |
|---|---|---|
| [A-de-baza](A-de-baza/CITESTE.md) | valorile implicite | runda 1 și în mod normal |
| [B-adaptare-piata](B-adaptare-piata/CITESTE.md) | cu adaptare la piață | rezervă, vezi mai jos |

## Când trecem la B

După runda 1, ne uităm în terminal la licitație:

- `runda deschisă` arată `calitate` și `limita` noastră;
- `runda închisă` arată `castigator` și `suma`.

Trecem la B doar dacă avanposturi cu `calitate` de la 1,2 în sus au plecat de mai multe ori la
alții pe sume peste `limita` noastră, iar noi am rămas cu avanposturi slabe sau cu unul singur.
Dacă am luat două avanposturi bune, rămânem pe A. Un loc slab din alt motiv nu se repară cu B.

Schimbăm numai între runde, nu în timpul unui meci.

## La fiecare dintre cele 3 runde

- Botul se închide singur la finalul meciului. **Porniți-l din nou înainte de fiecare rundă.**
- Porniți-l înainte să înceapă licitația. Pornit la mijlocul ei, joacă în continuare, dar
  nu mai știe câte runde au trecut și cumpără mai prudent.
- Rulați **un singur bot** cu aceeași cheie, de pe un singur laptop. Niciodată A și B deodată.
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

Nu construiți din `main`: acolo nu este această variantă a botului.
