# Plan de gândire înainte de implementare

Completează [PLAN_BOT.md](PLAN_BOT.md). Scris pe 4 decembrie 2026.

## 1. Ce spun calculele

Estimare pentru harta locală, cu formulele din `SimulationEngine`. Presupune toate cele 24 de avanposturi ocupate, reputații egale, preț 42, cost 18 și stoc mereu suficient. Nu scade livrarea pierdută în coadă și nu e verificată într-un meci.

| Avanpost | Triburi | Vânzări/tick | Profit/tick | La 50 tick-uri | La 600 tick-uri |
|---|---|---|---|---|---|
| Cel mai bun (Malachite) | 2 | 108 | 2.592 | 130.000 | 1.555.000 |
| Median | 1 | 53 | 1.272 | 64.000 | 763.000 |
| Cel mai slab (Duneshade) | 1 | 29 | 696 | 35.000 | 418.000 |

Concluzii (de confirmat în simulator):

1. **Valoarea unui avanpost crește cu durata meciului.** Oferta de licitație trebuie calculată din numărul de tick-uri, nu fixată.
2. **Într-un meci lung, să nu ai avanpost e mult mai rău decât să plătești scump**, cât timp îți rămân bani pentru primele contracte.
3. **Un avanpost în două triburi valorează de 1,5–2 ori mai mult** decât unul median.
4. **Limita e cererea, nu capitalul.** După primele vânzări, banii în plus nu aduc venit dacă avanposturile sunt deja aprovizionate.
5. **Reputația se acumulează.** La 5% sub media zonei câștigi 0,0025/tick, iar la cerere servită integral încă 0,004. În 300 de tick-uri înseamnă aproape +2 puncte.
6. **Un singur DNS sau DNQ în cele 3 runde** te pune în clasamentul combinat sub toate echipele fără clasificare. Botul trebuie să se conecteze sigur și să câștige cel puțin un avanpost în fiecare rundă.

## 2. Întrebări la care trebuie să răspundem

| # | Întrebare | Cum aflăm | Contează pentru |
|---|---|---|---|
| Q1 | Cât să oferim la licitație, în funcție de avanpost, tick-uri și bani rămași? | calcul + simulări | licitație |
| Q2 | Un avanpost foarte bun sau două medii? | simulări | licitație |
| Q3 | Ce preț maximizează averea când reputația se acumulează? | simulări cu preț sub, egal și peste media zonei | preț |
| Q4 | Cât stoc tampon ținem? | simulări cu 0, 0,5 și 1 tick de rezervă | aprovizionare |
| Q5 | Ce durată de contract? (lungă: pierdere mică; scurtă: flexibilitate) | simulări | aprovizionare |
| Q6 | Când merită să plătim peste prețul de listă? | meciuri cu foraje aglomerate | aprovizionare |
| Q7 | Cum încheiem meciul? | simulări pe ultimele tick-uri | scor |
| Q8 | Ce vedem despre rivali în timpul meciului? | citit `GameController` și setările de vizibilitate | starea botului |

## 3. Decizii înainte de cod

- **Limbaj:** recomand Python, pentru ca simulatorul și botul să folosească același cod de decizie. Alternativa e Go, pornind de la schelet, cu optimizarea scrisă tot în Go.
- **Ce măsurăm:** averea medie și cel mai slab rezultat din 3 meciuri, plus locul față de adversari.
- **Pe ce testăm:** 50, 300 și 600 de tick-uri; 2, 8 și 20 de echipe; mai multe hărți. Parametrii buni doar pe harta locală nu sunt de încredere.
- **Cine învață ce:** regulile calculează baza; învățarea ajustează 4–6 coeficienți (agresivitate la licitație, factor de preț, stoc tampon, durată, primă la foraj).

## 4. De aflat de la organizatori

Număr de tick-uri și durata lor, harta, strategia de licitație și durata rundei, fracția maximă de contract, vizibilitatea prețurilor rivalilor, dacă există restricții de limbaj sau de rulare a botului.

## 5. Etape

| Etapă | Livrabil | Treci mai departe când |
|---|---|---|
| A. Cercetare (circa 1–2 ore) | răspunsuri scurte la Q8 și lista de ipoteze | știm ce date are botul |
| B. Bot cu reguli | licitație, preț, aprovizionare | câștigă mereu un avanpost și bate botul de referință |
| C. Simulator | copie a regulilor serverului | același scenariu dă aceleași vânzări ca serverul |
| D. Optimizare (CEM) | coeficienți învățați | sunt mai buni și pe scenarii nefolosite la antrenare |
| E. PPO, opțional | politică învățată | bate rezultatul de la D |

Dacă timpul se termină după B, ai deja un bot de concurs.

## 6. Lecturi

Am văzut doar rezumatele din căutare, nu am citit lucrările.

1. [Tutorial despre Cross-Entropy Method](https://people.smp.uq.edu.au/DirkKroese/ps/aortut.pdf): metoda pentru etapa D.
2. [Cross-Entropy Method pentru căutare de politici](https://www.cl.uni-heidelberg.de/courses/ws17/reinforcement/MannorETAL03.pdf).
3. [Slide-uri de policy search](https://xbpeng.github.io/teaching/cmpt_729/slides/04_Policy_Search.pdf): introducere mai scurtă.
4. [PPO față de euristici la preț și aprovizionare](https://arxiv.org/pdf/2403.00318): pentru etapa E și pentru pitch.
5. [DeepStock](https://arxiv.org/html/2603.19621v1): RL constrâns de o regulă clasică de stoc, idee apropiată de a noastră.
6. [Benchmark cu Residual RL](https://arxiv.org/pdf/2605.11355).

Pentru început ajung 1 sau 3. Restul sunt utile mai ales la pitch.
