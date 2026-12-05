# Botul de concurs

`mybot.exe` (Windows, 64 de biți) este construit din commit-ul `a1af21c`, cu valorile
implicite. Nu cere Go sau Java ca să ruleze.

## Pornire

Din directorul principal al proiectului, cu adresa și cheia primite de la organizatori:

```powershell
.\concurs\mybot.exe --server http://ADRESA:PORT --api-key CHEIA_PRIMITA --playing-ticks 500
```

- Cheia se scrie doar în terminal. Nu o puneți în fișiere din proiect și nu o trimiteți pe Git.
- `500` este numărul de tick-uri de joc anunțat. Dacă organizatorii spun altul, schimbați-l.
- Nu adăugați alte opțiuni: durata contractelor și restul reglajelor rămân implicite.

## La fiecare dintre cele 3 runde

- Botul se închide singur la finalul meciului. **Porniți-l din nou înainte de fiecare rundă.**
- Porniți-l înainte să înceapă licitația. Pornit la mijlocul ei, joacă în continuare, dar
  nu mai știe câte runde au trecut și cumpără mai prudent.
- Rulați **un singur bot** cu aceeași cheie, de pe un singur laptop.
- Dacă se închide în timpul meciului, dați din nou aceeași comandă.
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

Cere Go. Din directorul `playbot`, de pe branch-ul `Cata`:

```powershell
go build -trimpath -o ..\concurs\mybot.exe ./cmd/mybot
```

Nu construiți din `main`: acolo nu este această variantă a botului.
