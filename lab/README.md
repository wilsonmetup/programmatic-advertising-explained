# Laboratorio: gazzetta.local, una filiera programmatic che gira davvero

Un quotidiano sportivo locale, **Gazzetta Locale** (`http://gazzetta.local`, Next.js), vende i suoi spazi pubblicitari
in tempo reale. Ogni volta che la home si apre, ogni slot va all'asta: SSP, Ad Exchange, tre DSP, DMP e Trading Desk
sono servizi Go in container separati e si parlano con un sottoinsieme di **OpenRTB**. Le transazioni finiscono in
**MySQL** e si guardano nella **dashboard** Laravel (`http://programmaticadvertising.dashboard.local`). **nginx** è
l'unico ingresso HTTP.

```mermaid
flowchart LR
    B((Browser)) -->|gazzetta.local| NG[nginx :80]
    B -->|programmaticadvertising.dashboard.local| NG
    NG -->|/| GZ[gazzetta<br/>Next.js]
    NG -->|/ads/ad| SSP[ssp<br/>inventory + floor]
    NG -->|/dmp/events| DMP[(dmp)]
    NG -->|FastCGI| DB[dashboard<br/>Laravel + PHP-FPM]
    SSP -->|bid request OpenRTB| ADX{{ad-exchange<br/>asta entro tmax}}
    ADX -->|POST /bid| A[dsp-alfa ~3 ms]
    ADX -->|POST /bid| BE[dsp-beta ~8 ms]
    ADX -->|POST /bid| L[dsp-lenta 150 ms<br/>fuori tempo]
    A & BE & L -->|segmenti| DMP
    A & BE & L -->|campagne| TD[trading-desk]
    ADX -.->|win notice| A & BE & L
    A & BE & L -.->|spesa| TD
    ADX -.->|registro a lotti,<br/>fuori dall'asta| MY[(MySQL)]
    DB --> MY
    DB -->|report campagne| TD
```

## Avvio

Serve solo Docker: Go, Node e PHP girano nei container.

1. I due domini devono puntare a questa macchina, in `/etc/hosts`, **sia IPv4 sia IPv6**:

   ```text
   127.0.0.1 gazzetta.local
   ::1       gazzetta.local
   127.0.0.1 programmaticadvertising.dashboard.local
   ::1       programmaticadvertising.dashboard.local
   ```

   Su macOS il dominio `.local` è riservato a Bonjour (mDNS): con la sola riga IPv4, ogni richiesta aspetta **5 secondi**
   la risoluzione IPv6 prima di ripiegare. Lo si misura con
   `curl -s -o /dev/null -w '%{time_namelookup}\n' http://gazzetta.local/`.

2. Le credenziali stanno in `lab/.env` (fuori da git): copia [`.env.example`](.env.example) e scegli password, chiave
   Laravel (`base64:` + 32 byte casuali) e utente della dashboard.
   MySQL legge `MYSQL_PASSWORD` e `MYSQL_ROOT_PASSWORD` **solo alla prima creazione del volume**: se le cambi dopo,
   dashboard ed exchange ricevono «Access denied» e nginx risponde 502. Ricomincia da zero con
   `docker compose down -v`, oppure cambia la password anche dentro MySQL con `ALTER USER`.
   Gli apici che racchiudono un valore (`'...'`) li toglie docker compose: non fanno parte della password.

3. Avvia:

   ```bash
   docker compose up -d --build
   ```

   Al primo avvio la dashboard aspetta MySQL, applica le migrazioni e crea l'utente di `DASHBOARD_USER`.

4. Apri `http://gazzetta.local` e `http://programmaticadvertising.dashboard.local`.

Per dare dati alla dashboard senza cliccare:

```bash
docker compose --profile traffico up -d traffico          # 5 impression al secondo (RATE=…)
docker compose --profile simulazione run --rm publisher   # 300 impression e un riepilogo a terminale
docker compose --profile traffico stop traffico
```

## Cosa si vede

### Il sito: gazzetta.local

- La home mostra i titoli del giorno (presi da gazzetta.it, con link agli articoli originali) e quattro slot:
  leaderboard `top` 728×90 (floor 1,00 €), `box` 300×250 premium (floor 3,00 €), `box2` 300×250 (1,20 €) e, solo su
  schermi stretti, `mobile` 320×50 (0,50 €). Un annuncio che nessuno può vedere non va all'asta.
- Il browser chiede l'annuncio a `gazzetta.local/ads/ad`: nginx lo gira alla SSP, che avvia l'asta. La creatività
  vincente è HTML della DSP e viene mostrata in un **iframe `sandbox`**, isolata dalla pagina come nella realtà.
  Se nessuno supera il floor compare l'**annuncio della casa**.
- **Lettore**: scegli un profilo noto alla DMP (u-001 runner e tifoso, u-002 cerca un'auto…), te stesso (un id di
  prima parte nuovo, salvato nel browser) o anonimo. I prezzi cambiano subito.
- **Clic su un titolo**: il sito manda alla DMP un evento di prima parte (`page_view` della sezione). Il tuo profilo
  impara: dopo un clic su un titolo di motori le campagne di caschi e auto iniziano a offrire per te.
- **Mostra le aste**: sotto ogni annuncio compaiono le offerte di ogni DSP, i millisecondi, chi vince, chi è in
  ritardo e quanto si paga. **Nella realtà l'editore non vede le offerte perdenti**: qui è a scopo didattico.

### La dashboard

Accesso con l'utente di `lab/.env`. È la **vista dell'Ad Exchange**, l'unico attore che vede insieme vendite e
acquisti.

- **Sala di controllo**: aste, fill rate, ricavo dell'editore, eCPM, spesa degli investitori, latenza p50/p99 rispetto a
  `tmax`, quota di DSP in timeout; impression vinte al minuto per DSP; latenza al minuto; tabelle per DSP e per
  campagna; le ultime transazioni. Si aggiorna ogni 5 secondi.
- **Radiografia di un'asta** (clic su una transazione): ogni offerta nel tempo rispetto al taglio dell'exchange e a
  `tmax`, come si forma il prezzo (secondo prezzo, floor + 0,01 se c'è un solo offerente, primo prezzo), esito di
  ogni DSP.

I KPI vengono dal registro MySQL e restano; i contatori del Trading Desk stanno in memoria e ripartono a ogni suo
riavvio.

## Gli attori nel codice

| Attore | Codice | Cosa fa |
|---|---|---|
| **Editore** | [`gazzetta/`](gazzetta/app/page.tsx) | Next.js 16. La pagina è renderizzata dal server; gli slot ([`AdSlot`](gazzetta/components/AdSlot.tsx)) chiedono l'asta dal browser. |
| **SSP** | [`cmd/ssp`](cmd/ssp/main.go) | Inventory di gazzetta.local con formati e floor. Costruisce la bid request OpenRTB, la manda all'exchange, restituisce al sito creatività e dettaglio dell'asta. |
| **Ad Exchange** | [`cmd/adexchange`](cmd/adexchange/main.go) + [`internal/auction`](internal/auction/auction.go) | Gira la richiesta **in parallelo** alle DSP, taglia a `tmax − 10 ms`, classifica ogni DSP (vince, perde, sotto floor, nessuna offerta, in ritardo, errore), applica secondo o primo prezzo, chiama la win notice. |
| **Registro** | [`internal/ledger`](internal/ledger/ledger.go) | Coda in memoria e scritture **a lotti** su MySQL (200 aste o 250 ms), fuori dal percorso dell'asta. Se MySQL rallenta l'asta non aspetta: i record in eccesso si scartano e si contano (`/stats` → `registro_mysql`). |
| **DSP** | [`cmd/dsp`](cmd/dsp/main.go) | Tre istanze (`alfa`, `beta`, `lenta`). Segmenti dalla DMP entro 15 ms, campagne dal Trading Desk, offerta più alta se utente e contesto corrispondono, controllo del budget, bid shading −15% al primo prezzo. |
| **DMP** | [`cmd/dmp`](cmd/dmp/main.go) | Normalizza eventi first e third party in segmenti (`tifoso-calcio`, `appassionato-motori`, `runner`, `geo-milano`…). Riceve gli eventi dal sito via nginx. |
| **Trading Desk** | [`cmd/tradingdesk`](cmd/tradingdesk/main.go) | Otto campagne di investitori immaginari (maglie, scarpe, auto, caschi, smartphone, bibita, racchette, banca), con target, CPM e budget. |
| **Dashboard** | [`dashboard/`](dashboard/app/Support/MarketStats.php) | Laravel 13 su PHP-FPM 8.5. Login per nome utente, KPI e serie dal registro, campagne dal Trading Desk. |
| **nginx** | [`nginx/default.conf`](nginx/default.conf) | Un server per dominio; ri-risolve i nomi dei container ogni 10 s, quindi sopravvive alla loro ricreazione. |
| **Traffico** | [`cmd/publisher`](cmd/publisher/main.go) | Simula lettori noti, sconosciuti e anonimi: una raffica con riepilogo, o un flusso continuo (`RATE`). |

## Esperimenti

### 1. Il millisecondo vale denaro

```bash
docker compose --profile simulazione run --rm publisher

export LENTA_LATENCY_MS=5
docker compose up -d --force-recreate && docker compose --profile simulazione run --rm publisher
unset LENTA_LATENCY_MS && docker compose up -d --force-recreate dsp-lenta
```

La variabile va passata a **entrambi** i comandi: `run` riallinea le dipendenze alla propria configurazione.
Misura del 9 dicembre 2026, 300 impression, stesso seme:

| `dsp-lenta` | latenza mediana | vendute | ricavo editore | eCPM |
|---|---|---|---|---|
| 150 ms, oltre il taglio | ~92 ms | 85% | 0,42 € | 1,65 € |
| 5 ms | ~9 ms | 100% | 0,86 € | 2,88 € |

La DSP lenta ha le campagne che offrirebbero di più (racchette, banca) ma non vince mai: l'exchange la aspetta fino al
taglio e poi la esclude. In tempo, vince più della metà delle aste e alza il prezzo di tutte.

### 2. Il floor del box premium

Il `box` ha floor 3,00 €: le offerte solo contestuali (sito di sport) non bastano, servono lettori con segmenti
corrispondenti. Con «Mostra le aste» attivo confronta il box per il lettore anonimo (invenduto, annuncio della casa) e
per u-001 (venduto sopra i 3 €).

### 3. Primo prezzo

```bash
export AUCTION_TYPE=1 && docker compose up -d --force-recreate ad-exchange
```

Nella radiografia dell'asta il prezzo pagato diventa l'offerta del vincitore, già ridotta dal bid shading.

### 4. Una nuova campagna

```bash
curl -s -X POST localhost:8086/campaigns -H 'Content-Type: application/json' -d '{
  "id":"cmp-derby","advertiser":"Biglietteria Derby","dsp":"beta","color":"#7c2d12",
  "segments":["tifoso-calcio"],"sizes":["300x250","728x90"],
  "base_cpm":3.5,"max_cpm":9,"budget":5,"creative":"Ultimi biglietti per il derby"}'
```

Entro un secondo la DSP la carica; scegli il lettore u-001 e premi «Nuova asta».

## Porte

| Servizio | Indirizzo |
|---|---|
| nginx | `127.0.0.1:80` e `[::1]:80` (i due domini) |
| SSP / Ad Exchange | `127.0.0.1:8081` / `127.0.0.1:8080` (`/stats`) |
| DMP / Trading Desk | `127.0.0.1:8085` / `127.0.0.1:8086` |
| MySQL | `127.0.0.1:3307`, database `programmatic`, utente `lab` |

## Test

```bash
docker run --rm -v "$PWD":/src -w /src golang:1.27-alpine go test ./...           # regole d'asta
docker run --rm -v "$PWD/dashboard":/app -w /app composer:2 php artisan test      # dashboard
```

I test Go girano anche a ogni `docker compose build`.

## Semplificazioni volute

È un laboratorio didattico, non un exchange di produzione: una sola impression per richiesta, nessuna PMP né deal ID,
nessun cookie syncing (la DMP usa direttamente l'id di prima parte del sito), nessuna gestione del consenso, campagne e
spesa del Trading Desk tenute in memoria e riallineate ogni secondo (una DSP può sforare di poche impression).

La vittoria è usata come evento di spesa: la creatività viene mostrata nel browser ma non c'è verifica di viewability,
notifiche di fatturazione `burl`, filtraggio IVT o validazione ads.txt/sellers.json/schain. I risultati simulati
non dimostrano conformità OpenRTB completa né performance commerciali. Vedi
[dal bid alla conversione](../docs/09-dalla-campagna-alla-misurazione.md) e
[controlli di filiera](../docs/10-supply-chain-e-qualita.md) per ciò che manca intenzionalmente.

I titoli del sito vengono da [gazzetta.it](https://www.gazzetta.it/) con link agli originali; Gazzetta Locale non è
affiliata e non riproduce testi, foto o marchi.
