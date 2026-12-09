# Laboratorio: una filiera programmatic che gira davvero

Ogni attore del programmatic è un piccolo servizio Go, solo libreria standard, in un proprio container. Si parlano via
HTTP con un sottoinsieme di **OpenRTB**, e ogni impression viene messa all'asta in tempo reale.

```mermaid
flowchart LR
    PUB[publisher<br/>simula utenti e pagine] -->|GET /ad| SSP[ssp :8081<br/>inventory + floor]
    SSP -->|POST /openrtb2/auction| ADX{{ad-exchange :8080<br/>asta entro tmax}}
    ADX -->|POST /bid| A[dsp-alfa<br/>~3 ms]
    ADX -->|POST /bid| B[dsp-beta<br/>~8 ms]
    ADX -->|POST /bid| L[dsp-lenta<br/>150 ms: fuori tempo]
    A & B & L -->|GET segmenti| DMP[(dmp :8085)]
    A & B & L -->|GET campagne| TD[trading-desk :8086]
    ADX -.->|win notice nurl| A & B & L
    A & B & L -.->|POST /spend| TD
```

## Gli attori nel codice

| Attore | Codice | Cosa fa nel laboratorio |
|---|---|---|
| **SSP** | [`cmd/ssp`](cmd/ssp/main.go) | Ha l'inventory di 6 siti (sport, motori, viaggi, tech, finanza, notizie), con formati e **floor** per slot. Per ogni pagina vista costruisce una bid request OpenRTB e la manda all'exchange; se l'asta va deserta mostra un annuncio della casa. |
| **Ad Exchange** | [`cmd/adexchange`](cmd/adexchange/main.go) + [`internal/auction`](internal/auction/auction.go) | Gira la richiesta **in parallelo** a tutte le DSP, aspetta al massimo `tmax`, scarta ritardatari e offerte sotto il floor, applica l'asta al **secondo** (default) o al **primo** prezzo, chiama la **win notice** del vincitore. Espone `/stats` con latenze p50/p95/p99. |
| **DSP** | [`cmd/dsp`](cmd/dsp/main.go) | Tre istanze dello stesso binario (`alfa`, `beta`, `lenta`) con latenze diverse. Per ogni richiesta chiede i segmenti alla DMP (con un budget di 15 ms), valuta le campagne ricevute dal trading desk, calcola l'offerta (più alta se utente e contesto corrispondono al target), controlla il budget residuo. Nelle aste al primo prezzo applica il **bid shading** (-15%). |
| **DMP** | [`cmd/dmp`](cmd/dmp/main.go) | Riceve eventi grezzi first e third party (`page_view`, `purchase`, `crm`, `geo`, `age`) e li **normalizza** in segmenti (`runner`, `in-mercato-auto`, `geo-milano`…). Precaricata con 7 utenti. |
| **Trading Desk** | [`cmd/tradingdesk`](cmd/tradingdesk/main.go) | Dove gli investitori definiscono le campagne: DSP su cui comprare, segmenti, categorie, formati, CPM base e massimo, budget. Riceve la spesa dalle DSP e produce il report. |
| **Editore e utenti** | [`cmd/publisher`](cmd/publisher/main.go) | Genera traffico: utenti noti, sconosciuti e anonimi che aprono pagine casuali. Alla fine stampa aste, riepilogo, statistiche e report. |

## Avvio

Serve solo Docker. Go non è necessario sulla macchina: compilazione e test avvengono nel container.

```bash
docker compose up -d --build                              # avvia la filiera (compila ed esegue i test)
docker compose --profile simulazione run --rm publisher   # 300 impression, 16 in parallelo
docker compose down                                       # spegne tutto
```

Variabili utili (vanno passate a **entrambi** i comandi, perché `run` riallinea le dipendenze alla propria
configurazione):

| Variabile | Default | Effetto |
|---|---|---|
| `REQUESTS` / `CONCURRENCY` | 300 / 16 | quante impression simulare e quante in parallelo |
| `TMAX_MS` | 100 | tempo massimo d'asta chiesto dalla SSP |
| `AUCTION_TYPE` | 2 | 2 = secondo prezzo, 1 = primo prezzo |
| `LENTA_LATENCY_MS` | 150 | ritardo artificiale della DSP `lenta` |

## Cosa osservare

### 1. Il millisecondo vale denaro

```bash
docker compose up -d --build && docker compose --profile simulazione run --rm publisher

export LENTA_LATENCY_MS=5
docker compose up -d --force-recreate && docker compose --profile simulazione run --rm publisher
```

Con `dsp-lenta` a 150 ms (oltre il `tmax` di 100 ms) la sua campagna "Banca Futura", che offrirebbe fino a 12 € CPM,
**non vince mai**: l'exchange la esclude a ogni asta (`dsp_in_timeout`), e ogni asta dura quanto `tmax`. Portandola a
5 ms partecipa, vince le impression di finanza e alza i prezzi per tutti. Sul nostro portatile: latenza mediana da ~94
a ~9 ms, impression vendute dall'85% al 97%, eCPM dell'editore da 1,25 a 1,80 €.

### 2. Primo prezzo contro secondo prezzo

```bash
export LENTA_LATENCY_MS=5 AUCTION_TYPE=1
docker compose up -d --force-recreate && docker compose --profile simulazione run --rm publisher
```

Al secondo prezzo spesso il vincitore paga **floor + 0,01** (quando è l'unico a superare il floor) o la seconda offerta +
0,01. Al primo prezzo paga la propria offerta, già ridotta dal bid shading della DSP: l'eCPM cambia radicalmente.

### 3. Dalla DMP all'annuncio: un percorso completo

```bash
# la DMP riceve eventi su un utente nuovo (il terzo evento non e' riconosciuto e viene scartato)
curl -s -X POST localhost:8085/events -H 'Content-Type: application/json' -d '[
  {"user_id":"u-100","source":"first-party","kind":"page_view","value":"running"},
  {"user_id":"u-100","source":"third-party","kind":"geo","value":"milano"},
  {"user_id":"u-100","source":"x","kind":"boh","value":"x"}]'
curl -s localhost:8085/users/u-100/segments

# un investitore crea una campagna sul trading desk per quei segmenti, comprando su dsp-alfa
curl -s -X POST localhost:8086/campaigns -H 'Content-Type: application/json' -d '{
  "id":"cmp-maratona","advertiser":"Maratona di Milano","dsp":"alfa",
  "segments":["runner","geo-milano"],"sizes":["300x250","728x90"],
  "base_cpm":3,"max_cpm":9,"budget":2,"creative":"Iscriviti alla maratona"}'

# dopo un secondo la DSP ha ricaricato le campagne: l'utente apre una pagina di sport
curl -s 'localhost:8081/ad?site=corriamo.it&slot=box&user=u-100'

# la spesa arriva al trading desk
curl -s localhost:8086/report
```

L'annuncio vincente riporta il motivo dell'offerta (`audience=2 contesto=0`): due segmenti dell'utente corrispondono al
target della campagna.

### 4. I log dell'asta

```bash
docker compose logs -f ad-exchange
```

Una riga per asta: quante offerte, quante sotto il floor, chi vince, quanto paga, quali DSP erano in ritardo.

## API

| Servizio | Endpoint |
|---|---|
| SSP `:8081` | `GET /ad?site=&slot=&user=` |
| Ad Exchange `:8080` | `POST /openrtb2/auction`, `GET /stats` |
| DSP (rete interna) | `POST /bid`, `GET /win?cmp=&price=`, `GET /campaigns` |
| DMP `:8085` | `POST /events`, `GET /users`, `GET /users/{id}/segments` |
| Trading Desk `:8086` | `GET /campaigns?dsp=`, `POST /campaigns`, `POST /spend`, `GET /report` |

Tutti espongono `GET /healthz`. Le porte sono pubblicate solo su `127.0.0.1`.

## Test

Le regole d'asta (secondo e primo prezzo, floor, parità, esclusione dei ritardatari, differenza fra "nessuna offerta" e
"in ritardo") sono coperte da test in [`internal/auction/auction_test.go`](internal/auction/auction_test.go), eseguiti a
ogni `docker compose build`. Per lanciarli a parte:

```bash
docker run --rm -v "$PWD":/src -w /src golang:1.23-alpine go test ./...
```

## Semplificazioni volute

È un laboratorio didattico, non un exchange di produzione: una sola impression per richiesta, nessuna PMP né deal ID,
nessun cookie syncing (la DMP usa direttamente l'id utente), nessuna gestione del consenso, budget tenuto in memoria e
riallineato col trading desk ogni secondo (una DSP può sforare di poche impression), stato perso a ogni riavvio.

La vittoria è usata come evento di spesa: non ci sono rendering nel browser, verifica di viewability,
notifiche di fatturazione `burl`, filtraggio IVT o validazione ads.txt/sellers.json/schain. I risultati simulati
non dimostrano conformità OpenRTB completa né performance commerciali. Vedi
[dal bid alla conversione](../docs/09-dalla-campagna-alla-misurazione.md) e
[controlli di filiera](../docs/10-supply-chain-e-qualita.md) per ciò che manca intenzionalmente.
