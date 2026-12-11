# Laboratorio: gazzetta.local, una filiera programmatic che gira davvero

Un quotidiano sportivo locale, **Gazzetta Locale** (`http://gazzetta.local`, Next.js), vende i suoi spazi pubblicitari
in tempo reale. Ogni volta che una pagina si apre, ogni slot va all'asta: l'**ad server** dell'editore fa header
bidding fra tre SSP, ognuna con il suo Ad Exchange; tre DSP, DMP e Trading Desk comprano. Sono servizi Go in container
separati e si parlano con un sottoinsieme di **OpenRTB**. Le transazioni finiscono in
**MySQL** e si guardano nella **dashboard** Laravel (`http://programmaticadvertising.dashboard.local`); le stesse
aste, decisioni ed eventi passano anche su **Redpanda**, il bus degli eventi compatibile Kafka, da cui li leggono un
servizio **antifrode** (traffico non valido sofisticato, SIVT) e **ClickHouse** per l'analisi. **nginx** è l'unico
ingresso HTTP.

```mermaid
flowchart LR
    B((Browser)) -->|gazzetta.local| NG[nginx :80]
    B -->|programmaticadvertising.dashboard.local| NG
    NG -->|/| GZ[gazzetta<br/>Next.js + CMP]
    NG -->|/ads/ad, /ads/event| AS[adserver<br/>header bidding]
    NG -->|/dmp/events| DMP[(dmp)]
    NG -->|/pixel| TD[trading-desk]
    NG -->|FastCGI| DB[dashboard<br/>Laravel + PHP-FPM]
    AS --> SA[ssp-a 10%] & SB[ssp-b 15%] & SC[ssp-c 20%]
    SA --> XA{{exchange-a<br/>2° prezzo}}
    SB --> XB{{exchange-b<br/>1° prezzo}}
    SC --> XC{{exchange-c<br/>2° prezzo}}
    SX[ssp-x<br/>contraffatta] -.-> XA
    XA --> A[dsp-alfa] & BE[dsp-beta] & L[dsp-lenta]
    XB --> A & BE
    XC --> A & L
    A & BE & L -->|segmenti, col consenso| DMP
    A & BE & L -->|campagne, spesa| TD
    A & BE & L -.->|ads.txt e sellers.json,<br/>ogni 30 s| GZ & SA & XA
    AS & XA & XB & XC -.->|registro a lotti| MY[(MySQL)]
    AS & XA & XB & XC -.->|eventi a lotti,<br/>HTTP proxy| RP[(Redpanda<br/>auction.events<br/>ad.decisions, ad.events)]
    RP -->|ad.events,<br/>consumer group| AF[antifrode<br/>SIVT]
    AF -->|fraud.alerts| RP
    RP -->|Kafka engine| CH[(ClickHouse)]
    DB --> MY
    DB --> CH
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
   Laravel (`base64:` + 32 byte casuali), utente della dashboard e password di ClickHouse (`CLICKHOUSE_PASSWORD`).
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
- Il browser chiede l'annuncio a `gazzetta.local/ads/ad`: nginx lo gira all'**ad server**, che interroga le tre SSP in
  parallelo (header bidding) e sceglie il prezzo netto più alto. La creatività vincente è HTML della DSP e viene
  mostrata in un **iframe `sandbox`**, isolata dalla pagina come nella realtà. Se nessuno supera il floor compare
  l'**annuncio della casa**.
- **Banner del consenso** (CMP): finché il lettore non sceglie, gli annunci aspettano. Rifiutando, le SSP non passano id
  utente e le DSP offrono solo sulla **sezione** della pagina (Calcio, Motori, Tennis…); «Privacy» lo riapre.
- **Modalità**: header bidding o waterfall, per confrontarle sulla stessa pagina.
- **Eventi**: sotto ogni annuncio, win → impression (qui parte la fatturazione) → viewable (metà dei pixel per un
  secondo) → clic. Il clic apre la landing dell'inserzionista, che registra visita e acquisto sul Trading Desk.
- **Lettore**: scegli un profilo noto alla DMP (u-001 runner e tifoso, u-002 cerca un'auto…), te stesso (un id di
  prima parte nuovo, salvato nel browser) o anonimo. I prezzi cambiano subito.
- **Clic su un titolo**: il sito manda alla DMP un evento di prima parte (`page_view` della sezione). Il tuo profilo
  impara: dopo un clic su un titolo di motori le campagne di caschi e auto iniziano a offrire per te.
- **Mostra le aste**: sotto ogni annuncio compaiono le tre SSP (lordo, commissione, netto, id utente e cookie sync) e,
  dentro ognuna, l'asta del suo exchange: offerte di ogni DSP, deal, millisecondi, chi vince, chi è in ritardo. **Nella realtà l'editore non vede le offerte perdenti**: qui è a scopo didattico.

### La dashboard

Accesso con l'utente di `lab/.env`. È la **vista dell'Ad Exchange**, l'unico attore che vede insieme vendite e
acquisti.

- **Sala di controllo**: aste, fill rate, ricavo dell'editore, eCPM, spesa degli investitori, latenza p50/p99 rispetto a
  `tmax`, quota di DSP in timeout; impression vinte al minuto per DSP; latenza al minuto; tabelle per DSP e per
  campagna; le ultime transazioni. Si aggiorna ogni 5 secondi.
- **Editore**: fill rate, ricavo netto, commissioni delle SSP, RPM (ricavo ogni 1000 opportunità) in header bidding e
  in waterfall, chi vince l'opportunità finale, esiti delle aste interne per SSP.
- **Investitore**: impression fatturate, viewable, vCPM, CTR, conversioni; per campagna spesa, CPA, ROAS e pacing.
- **Qualità e filiera**: bot scartati, vendite della SSP contraffatta, ads.txt e sellers.json come li vede la cache di
  una DSP, richieste rifiutate per motivo e per DSP; **antifrode sul bus** (da ClickHouse): utenti segnalati, impression e
  clic non validi, euro fatturati su traffico non valido per campagna, e il confronto fra aste nel registro MySQL e aste
  arrivate dal bus.
- **Radiografia di un'asta** (clic su una transazione): ogni offerta nel tempo rispetto al taglio dell'exchange e a
  `tmax`, come si forma il prezzo (secondo prezzo, floor + 0,01 se c'è un solo offerente, primo prezzo), esito di
  ogni DSP.

I KPI vengono dal registro MySQL e restano; i contatori del Trading Desk stanno in memoria e ripartono a ogni suo
riavvio.

## Gli attori nel codice

| Attore | Codice | Cosa fa |
|---|---|---|
| **Editore** | [`gazzetta/`](gazzetta/app/page.tsx) | Next.js 16. La pagina è renderizzata dal server; gli slot ([`AdSlot`](gazzetta/components/AdSlot.tsx)) chiedono l'asta dal browser. |
| **Ad server** | [`cmd/adserver`](cmd/adserver/main.go) + [`internal/mediation`](internal/mediation/mediation.go) | Wrapper di header bidding lato server: scarta i bot dichiarati, chiede alle SSP in parallelo (o in cascata), sceglie il netto più alto, raccoglie gli eventi e alla prima impression chiama la `burl`. |
| **SSP** | [`cmd/ssp`](cmd/ssp/main.go) | Tre istanze (`ssp-a`, `ssp-b`, `ssp-c`) più `ssp-x`, contraffatta. Floor, deal (PMP-SPORT-A, PD-CASCO-B), consenso, id utente e cookie sync, primo nodo della `schain`, `/sellers.json`; trattiene la commissione. |
| **Ad Exchange** | [`cmd/adexchange`](cmd/adexchange/main.go) + [`internal/auction`](internal/auction/auction.go) | Tre istanze. Gira la richiesta **in parallelo** alle sue DSP, taglia a `tmax − 10 ms`, risolve prima i deal poi l'open market, applica secondo o primo prezzo, aggiunge il suo nodo alla `schain`. |
| **Filiera** | [`internal/supply`](internal/supply/supply.go) | ads.txt, sellers.json e schain, bot dichiarati (GIVT), SPO; cache dei file pubblici ricaricata fuori dall'asta. |
| **Registro** | [`internal/ledger`](internal/ledger/ledger.go) | Coda in memoria e scritture **a lotti** su MySQL (200 aste o 250 ms), fuori dal percorso dell'asta. Se MySQL rallenta l'asta non aspetta: i record in eccesso si scartano e si contano (`/stats` → `registro_mysql`). |
| **Bus degli eventi** | [`internal/bus`](internal/bus/bus.go) + Redpanda | Gli exchange pubblicano ogni asta su `auction.events`, l'ad server ogni decisione su `ad.decisions` e impression, viewable e clic su `ad.events`. Stesso schema del registro: coda in memoria, lotti per topic (200 messaggi o 250 ms) inviati all'**HTTP proxy** di Redpanda, chiave = id dell'opportunità. Se Redpanda è giù l'asta non aspetta: dopo tre tentativi il lotto si scarta e si conta (`/stats` → `bus_redpanda`). |
| **Antifrode** | [`cmd/antifrode`](cmd/antifrode/main.go) + [`internal/antifrode`](internal/antifrode/rules.go) | Consumer group Kafka (`antifrode`, client [franz-go](https://github.com/twmb/franz-go)) su `ad.events`. Per utente: almeno 10 clic in un minuto (`raffica_clic`) o CTR ≥ 50% su almeno 5 impression in dieci minuti (`ctr_anomalo`); segnala ogni evento dell'utente nella finestra e pubblica gli allarmi su `fraud.alerts`, con id `tid:tipo` (una rilettura non li duplica). |
| **Analisi** | [`clickhouse/schema.sql`](clickhouse/schema.sql) | ClickHouse legge i quattro topic con tabelle Kafka engine, ognuna col suo consumer group, e li scrive in tabelle MergeTree; la vista `ivt_by_campaign` incrocia eventi e allarmi. La scheda Qualità lo interroga via HTTP. |
| **DSP** | [`cmd/dsp`](cmd/dsp/main.go) | Tre istanze (`alfa`, `beta`, `lenta`). Verifica la filiera, segmenti dalla DMP entro 15 ms solo col consenso, campagne dal Trading Desk, deal, frequency cap, pacing, sezioni escluse, bid shading −15% al primo prezzo; spende alla billing notice. |
| **Duplicazione** | [`cmd/dsp/dup.go`](cmd/dsp/dup.go) | Per ogni DSP: richieste, opportunità distinte (`source.tid`), variazioni (stesso `tid` da un altro exchange) e repliche (dallo stesso), in una finestra di un minuto. |
| **DMP** | [`cmd/dmp`](cmd/dmp/main.go) | Normalizza eventi first e third party in segmenti (`tifoso-calcio`, `appassionato-motori`, `runner`, `geo-milano`…). Riceve gli eventi dal sito via nginx. |
| **Trading Desk** | [`cmd/tradingdesk`](cmd/tradingdesk/main.go) | Otto campagne di investitori immaginari (maglie, scarpe, auto, caschi, smartphone, bibita, racchette, banca), con target, CPM, budget, deal, cap, pacing e sezioni escluse; riceve i pixel di visita e acquisto e calcola CPA e ROAS. |
| **Dashboard** | [`dashboard/`](dashboard/app/Support/Lenses.php) | Laravel 13 su PHP-FPM 8.5. Login per nome utente; Sala di controllo dal registro, schede Editore, Investitore e Qualità. |
| **nginx** | [`nginx/default.conf`](nginx/default.conf) | Un server per dominio; ri-risolve i nomi dei container ogni 10 s, quindi sopravvive alla loro ricreazione. |
| **Traffico** | [`cmd/publisher`](cmd/publisher/main.go) | Simula lettori noti, sconosciuti e anonimi, col consenso (`CONSENT_RATE`), bot (`BOT_RATE`) e richieste a ssp-x (`SPOOF_RATE`); poi impression, viewable, clic e acquisti. Una raffica con riepilogo, o un flusso continuo (`RATE`). |

## Esperimenti

### 1. Il millisecondo vale denaro

```bash
docker compose --profile simulazione run --rm publisher

export LENTA_LATENCY_MS=5
docker compose up -d --force-recreate && docker compose --profile simulazione run --rm publisher
unset LENTA_LATENCY_MS && docker compose up -d --force-recreate dsp-lenta
```

La variabile va passata a **entrambi** i comandi: `run` riallinea le dipendenze alla propria configurazione.
Misura del 9 dicembre 2026 sul lab a una sola SSP (prima dell'header bidding), 300 impression, stesso seme:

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

### 5. Header bidding contro waterfall

```bash
MODE=header_bidding docker compose --profile simulazione run --rm publisher
docker compose restart dsp-alfa dsp-beta dsp-lenta      # azzera i frequency cap
MODE=waterfall docker compose --profile simulazione run --rm publisher
```

Misura del 10 dicembre 2026, 300 richieste, seme 42: header bidding 85% vendute, 0,654 € netti, eCPM 2,56 €; waterfall
0,384 €, eCPM 1,50 €. La cascata si ferma alla prima SSP che vende anche se più in basso c'era di meglio; ssp-b vince
spesso perché il suo exchange è al primo prezzo.

### 6. Consenso

`CONSENT_RATE=60` contro 100: senza consenso niente segmenti, solo contesto. Misurato −8% di ricavo (riavvia le DSP
fra i due giri: lo stato dei frequency cap altera il confronto).

### 7. Misurazione

Nel riepilogo del simulatore la riga «dopo la vittoria» conta impression, misurabili, viewable, clic, visite e acquisti;
la tabella del Trading Desk mostra CPA, ROAS e ritmo del pacing. Le impression fatturate coincidono in DSP, ad server,
`ad_events` e Trading Desk (255 e 0,7981 € nella misura del 10 dicembre). Il ROAS a tre cifre è un artefatto: ordine
da 60 € contro una spesa di centesimi.

### 8. Filiera e contraffazione

```bash
curl -s http://gazzetta.local/ads.txt
curl -s localhost:8080/sellers.json
SUPPLY_CHECK=0 SPO=0 docker compose up -d dsp-alfa dsp-beta dsp-lenta   # controprova
docker compose --profile simulazione run --rm publisher
docker compose up -d dsp-alfa dsp-beta dsp-lenta                        # verifica di nuovo attiva
```

Con la verifica attiva ssp-x vende 0 richieste su 15; senza, 14. La SPO fa rinunciare alfa e lenta al percorso di ssp-c,
rivenditore: qui ssp-c perdeva comunque la finale, quindi il ricavo dell'editore non cambia. Brand suitability: Corri
Veloce esclude la sezione motori; con u-007 su motori, quando cmp-auto arriva al cap alfa non offre invece di passare a
cmp-scarpe.

### 9. Il bus degli eventi

Redpanda parla il protocollo di Kafka: un **topic** è un log diviso in partizioni, ogni messaggio ha una posizione
(offset) e chi legge decide da dove ripartire. Lo stesso flusso che finisce in MySQL qui resta disponibile a chiunque
voglia consumarlo (fatturazione, antifrode, report) senza toccare il database dell'exchange.

```bash
docker compose exec redpanda rpk topic list
docker compose exec redpanda rpk topic consume ad.events -o start -n 3     # i primi tre eventi
docker compose exec redpanda rpk topic consume auction.events              # in diretta, Ctrl+C per uscire
docker compose exec redpanda rpk topic describe auction.events -p          # offset per partizione
curl -s localhost:8080/stats | python3 -m json.tool | grep -A2 bus_redpanda
```

Riconciliazione del 11 dicembre 2026 (200 richieste del simulatore): 583 aste dei tre exchange = 583 messaggi su
`auction.events` = 583 righe nuove in `auctions`; 191 decisioni e 254 eventi (162 impression, 87 viewable, 5 clic)
uguali fra `/stats`, topic e MySQL, zero scartati.

Controprova, Redpanda spento:

```bash
docker compose stop redpanda
REQUESTS=60 docker compose --profile simulazione run --rm --no-deps publisher
curl -s localhost:8080/stats | python3 -m json.tool | grep -A2 -E 'bus_redpanda|registro_mysql'
docker compose start redpanda
```

Le aste continuano con la stessa latenza (p50 90,6 ms prima e durante) e MySQL le registra tutte; il bus conta come
scartati i lotti falliti dopo tre tentativi (35 su 59 nella misura), e i successivi ripartono da soli quando il broker
torna. Pubblicati + scartati = aste.

La chiave del messaggio (`tid` o `request_id`) manda tutti i messaggi di un'opportunità sulla stessa partizione, quindi
nello stesso ordine in cui sono stati scritti.

### 10. Click-farm e antifrode (SIVT)

I bot dichiarati li ferma l'ad server prima dell'asta (GIVT). Una click-farm invece usa un user agent da browser e passa:
la si riconosce solo dal comportamento, guardando il flusso degli eventi. Il simulatore la imita con
`CLICKFARM_RATE` (5% per default): richieste da due utenti, `u-farm-1` e `u-farm-2`, che a ogni impression vinta
cliccano.

```bash
CLICKFARM_RATE=0 docker compose --profile simulazione run --rm publisher   # controprova
docker compose --profile simulazione run --rm publisher                    # con la click-farm
curl -s localhost:8089/stats | python3 -m json.tool
docker compose exec redpanda rpk topic consume fraud.alerts -n 3
docker compose exec redpanda rpk group describe antifrode                  # offset e lag del consumer
```

Poi la scheda **Qualità e filiera** della dashboard, o direttamente ClickHouse:

```bash
docker compose exec clickhouse sh -c \
  'clickhouse-client --user lab --password "$CLICKHOUSE_PASSWORD" -q "SELECT * FROM lab.ivt_by_campaign ORDER BY invalid_eur DESC"'
```

Misura dell'11 dicembre 2026, 300 richieste. Soglie fissate prima della misura. Controprova senza farm: 394 eventi, 0
allarmi (il lettore vero con più clic era a 3 su 26 impression, 11,5%). Con la farm al 5%: `u-farm-1` (7 impression, 7
clic) segnalato da `ctr_anomalo`, 14 eventi e 0,016 € fatturati su traffico non valido; nessun lettore vero segnalato.
`u-farm-2` è **sfuggito**: 3 impression, sotto il minimo di 5. È il limite delle regole per utente: account a basso
volume, o id che cambiano a ogni richiesta, non accumulano abbastanza segnale. Nella realtà si incrociano anche IP,
dispositivo, tempi fra impression e clic.

Le impression segnalate sono già state fatturate: l'antifrode lavora dopo l'asta. Nella realtà il traffico non valido
trovato dopo diventa un rimborso fra le parti; qui si vede quanto vale per campagna.

Due prove sul consumer group: riavviato l'antifrode (`docker compose restart antifrode`), riparte dagli offset
committati (0 eventi riletti, 14 allarmi restano 14). Per leggere si usa il **protocollo Kafka** e non l'HTTP proxy:
con Redpanda v24.2 un consumer nuovo creato dal proxy riparte da `auto.offset.reset` anche se il gruppo ha offset
committati, quindi a ogni riavvio rileggerebbe tutto.

La dashboard confronta anche le aste nel registro MySQL e quelle arrivate dal bus nello stesso periodo. Su due ore
mancavano 158 aste in ClickHouse: 18 di prima che il bus esistesse e 140 perse nella controprova con Redpanda spento
(esperimento 9). Dopo, minuto per minuto, i conteggi coincidono.

### 11. Richieste duplicate per la stessa opportunità

La [bozza IAB Tech Lab di best practice](../docs/12-best-practice-programmatiche.md) chiede che la duplicazione resti
limitata e osservabile. Ogni DSP conta da quanti percorsi le arriva ogni `source.tid` (variazioni) e se lo stesso
percorso glielo manda due volte (repliche): `/stats` → `duplicazione`, colonna «richieste per opportunità» nella scheda
Qualità.

```bash
docker compose restart dsp-alfa dsp-beta dsp-lenta
docker compose --profile simulazione run --rm publisher
MODE=waterfall docker compose --profile simulazione run --rm publisher     # dopo un altro restart delle DSP
```

Misura dell'11 dicembre 2026, 300 richieste, seme 42: in header bidding 2054 richieste alle tre DSP per 302
opportunità (alfa ne riceve 287 da tre exchange, beta e lenta da due), 0 repliche, ricavo 0,6717 €; in waterfall 1030
richieste, stesse 256 vendite, ricavo 0,4418 €. La duplicazione è il prezzo della concorrenza fra percorsi.

## Porte

| Servizio | Indirizzo |
|---|---|
| nginx | `127.0.0.1:80` e `[::1]:80` (i due domini) |
| Ad server | `127.0.0.1:8082` (`/ad`, `/event`, `/stats`) |
| ssp-a / exchange-a, -b, -c | `127.0.0.1:8081` / `127.0.0.1:8080`, `:8083`, `:8084` (`/stats`, `/sellers.json`) |
| DMP / Trading Desk | `127.0.0.1:8085` / `127.0.0.1:8086` |
| MySQL | `127.0.0.1:3307`, database `programmatic`, utente `lab` |
| Antifrode | `127.0.0.1:8089` (`/stats`) |
| ClickHouse | HTTP `127.0.0.1:8123`, utente `lab`, password `CLICKHOUSE_PASSWORD`, database `lab` |
| Redpanda | Kafka `127.0.0.1:9092`, HTTP proxy `127.0.0.1:8088` (nella rete dei container `redpanda:8082`), admin `127.0.0.1:9644` |

Redpanda annuncia il broker come `redpanda:9092`, il nome nella rete dei container: un client Kafka sull'host
contatta la 9092, riceve quel nome e non lo risolve. Dall'host si passa da `docker compose exec redpanda rpk …` o
dall'HTTP proxy sulla 8088. Il proxy non è sulla 8082 dell'host perché quella è dell'ad server.

## Test

```bash
docker run --rm -v "$PWD":/src -w /src golang:1.27-alpine go test ./...           # regole d'asta
docker run --rm -v "$PWD/dashboard":/src:ro composer:2 sh -c \
  'mkdir /w && cp -r /src/. /w && cd /w && mkdir -p tests/Unit && cp .env.example .env &&
   composer install -q && php artisan key:generate -q && php artisan test'              # dashboard
```

La dashboard si prova in una copia dentro il container: `vendor/` esiste solo nell'immagine, non nella cartella.

I test Go girano anche a ogni `docker compose build`.

## Semplificazioni volute

È un laboratorio didattico, non un ad tech di produzione: una sola impression per richiesta; consenso come stringa
didattica (`lab-tcf-v1:1|0`), non una TC string TCF; viewability misurata nel browser del lab e simulata dal
simulatore; GIVT con un elenco di parole nel user agent; SIVT con due sole regole per utente (sfuggono id a basso volume o che
cambiano); ads.txt e sellers.json senza firme né
certificazioni; campagne, budget, frequency cap e spesa del Trading Desk tenuti in memoria e riallineati ogni secondo
(una DSP può sforare di poche impression); Redpanda con un solo broker, replica 1, `--mode=dev-container`, un core
e 1 GB (senza `--memory` Seastar si dimensiona sulla RAM dell'host, non del container), topic tenuti 24 ore; ClickHouse a un nodo, senza
scadenza dei dati; lo stato dell'antifrode (finestre per utente) è in memoria e si riparte vuoti a ogni riavvio. I risultati simulati non dimostrano conformità OpenRTB completa né
performance commerciali. Vedi [dal bid alla conversione](../docs/09-dalla-campagna-alla-misurazione.md) e
[controlli di filiera](../docs/10-supply-chain-e-qualita.md).

I titoli del sito vengono da [gazzetta.it](https://www.gazzetta.it/) con link agli originali; Gazzetta Locale non è
affiliata e non riproduce testi, foto o marchi.
