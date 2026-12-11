# Programmatic Advertising spiegato

Una guida completa al **Programmatic Advertising**: l'ecosistema, le tecnologie, il **real-time bidding** e i concetti
chiave. Con un **laboratorio** funzionante, in Go e Docker, in cui SSP, DSP, Ad Exchange, DMP e Trading Desk si parlano
davvero e chiudono le aste in pochi millisecondi.

## Indice

1. [Che cos'è il Programmatic Advertising](docs/01-introduzione.md): definizione, i tre pilastri, storia, mercato italiano
2. [L'ecosistema e gli attori](docs/02-ecosistema.md): Editore, Investitore, SSP, DSP, Ad Exchange, DMP, Trading Desk
3. [Real-Time Bidding](docs/03-real-time-bidding.md): un'asta passo per passo, OpenRTB, primo e secondo prezzo, floor
4. [Modalità di acquisto](docs/04-modalita-di-acquisto.md): open market, PMP, preferred deal, programmatic guaranteed, header bidding
5. [Dati e targeting](docs/05-dati-e-targeting.md): first, second e third-party data, cookie, contestuale, consenso
6. [KPI, viewability, brand safety e trasparenza](docs/06-kpi-viewability-trasparenza.md)
7. [Mobile, formati e futuro](docs/07-mobile-formati-futuro.md)
8. [Perché Go per le aste in tempo reale](docs/08-perche-go.md): il millisecondo, misurato
9. [Dalla campagna alla misurazione](docs/09-dalla-campagna-alla-misurazione.md): brief, pacing, attribuzione, incrementalità e troubleshooting
10. [Supply chain, frodi e qualità](docs/10-supply-chain-e-qualita.md): ads.txt, sellers.json, schain, SPO e suitability
11. [Standard, fonti e aggiornamenti](docs/11-standard-e-fonti.md): riferimenti primari e stato verificato al 9 dicembre 2026
12. [Best practice programmatiche](docs/12-best-practice-programmatiche.md): la bozza IAB Tech Lab 2026 sulle richieste duplicate, confrontata col laboratorio
13. [Glossario](docs/glossario.md)

## In una figura

```mermaid
flowchart LR
    U((Utente)) --> P[Editore] --> SSP --> ADX{{Ad Exchange}}
    ADX <--> DSP1[DSP] & DSP2[DSP]
    DMP[(DMP)] -.segmenti.-> DSP1 & DSP2
    A[Investitore] --> TD[Trading Desk] --> DSP1 & DSP2
```

## Il laboratorio

La cartella [`lab/`](lab/README.md) contiene una filiera programmatic in miniatura intorno a un sito vero:

- **`http://gazzetta.local`** (Next.js): un quotidiano sportivo che mette all'asta i suoi spazi a ogni apertura della
  pagina, con l'interruttore «Mostra le aste» per vedere offerte, vincitore, prezzo e millisecondi;
- **SSP, Ad Exchange, tre DSP, DMP e Trading Desk** in Go, uno per container, che si parlano in OpenRTB;
- **`http://programmaticadvertising.dashboard.local`** (Laravel): vendite, acquisti e transazioni da MySQL, con la
  radiografia di ogni singola asta;
- **Redpanda**, compatibile Kafka, come bus degli eventi: aste, decisioni dell'ad server, impression, viewable e
  clic pubblicati su tre topic, fuori dal percorso dell'asta; li leggono un servizio **antifrode** che riconosce una
  click-farm dal comportamento (SIVT) e **ClickHouse**, che alimenta la scheda Qualità della dashboard;
- **nginx** come unico ingresso, tutto avviato con Docker Compose.

```bash
cd lab
cp .env.example .env    # poi scegli password e utente della dashboard
docker compose up -d --build
```

Domini, esperimenti e dettagli in [`lab/README.md`](lab/README.md).

## Il corso web

La cartella [`web/`](web/README.md) contiene il **corso completo** in nove lezioni, dai fondamenti al Real-Time Bidding
fino all'architettura in Go e al laboratorio, con esame finale, soluzioni e glossario. Esiste in due versioni con lo
stesso contenuto:

- [`web/html/index.html`](web/html/index.html): versione **interattiva**, con ricerca, quiz, simulatori e progressi
  salvati nel browser;
- [`web/docs/programmatic-advertising-corso.md`](web/docs/programmatic-advertising-corso.md): versione **Markdown**, in
  cui i simulatori diventano esercizi statici.

Il corso è servito da nginx su **`http://programmatic.advertising.local`**:

```bash
# in /etc/hosts: 127.0.0.1 e ::1 programmatic.advertising.local
cd web/docker
docker compose up -d
```

Anche il laboratorio usa la porta 80: per avviare uno dei due, ferma prima l'altro con `docker compose down`. Dettagli in
[`web/README.md`](web/README.md).

## Siti reali da osservare

Tre editori italiani che vendono i loro spazi con le aste programmatic. Il loro `ads.txt` è pubblico e mostra chi è
autorizzato a vendere: la stessa filiera del laboratorio, in grande.

- [Corriere della Sera, ads.txt](https://www.corriere.it/ads.txt): all'11 dicembre 2026, 1189 righe di venditori autorizzati
  (147 DIRECT, 1042 RESELLER), fra cui Google, Magnite (`rubiconproject.com`), PubMatic e Index Exchange. Sulla home
  gira Prebid.js con offerte di Index Exchange e Magnite, più Google Ad Manager e Amazon TAM.
- [la Repubblica, ads.txt](https://www.repubblica.it/ads.txt): all'11 dicembre 2026, 406 righe di venditori autorizzati
  (117 DIRECT, 289 RESELLER), con Google, Magnite, PubMatic e Index Exchange fra i diretti.
- [Il Sole 24 Ore, ads.txt](https://www.ilsole24ore.com/ads.txt): all'11 dicembre 2026, 169 righe di venditori autorizzati
  (29 DIRECT, 140 RESELLER). Fra i diretti Google, Xandr (`appnexus.com`) e Criteo; Magnite, PubMatic e Index
  Exchange solo come rivenditori. Il file dichiara `OWNERDOMAIN=next14.com`, il campo di ads.txt 1.1 con il dominio
  dell'azienda proprietaria del sito.

Per vedere l'asta dal vivo: apri il sito in Chrome, console (Cmd+Opt+J o F12), attendi qualche secondo e scrivi
`pbjs.getBidResponses()`.

## Fonti

- Osservatori Digital Innovation, Politecnico di Milano: [Programmatic Advertising: definizione](https://www.osservatori.net/blog/internet-media-advertising/programmatic-advertising-definizione/)
- Inside Marketing: [Programmatic advertising, glossario](https://www.insidemarketing.it/glossario/definizione/programmatic-advertising/)
- [Fonti primarie e date di verifica](docs/11-standard-e-fonti.md): IAB Tech Lab, IAB Europe, MRC, Prebid, Garante, WebKit, Google e Apple.
