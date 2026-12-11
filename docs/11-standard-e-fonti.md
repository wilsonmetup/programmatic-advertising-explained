# 11. Standard, fonti e aggiornamenti

**Verifica documentale: 9 dicembre 2026.** Le fonti seguenti sono dei manutentori degli standard, dei fornitori
delle piattaforme o delle autorità competenti. La consultazione non equivale a una prova di interoperabilità.
Le pagine e i rami GitHub possono cambiare: per un'integrazione fissare release, campi supportati e policy del partner.

## Mappa degli standard: quale problema risolvono?

| Standard / progetto | Funzione | Non sostituisce |
|---|---|---|
| **OpenRTB** | richiesta/offerta, prezzo, impression, deal e notifiche | contratto commerciale, consenso o rendering |
| **AdCOM / tassonomie IAB** | vocabolari e classificazioni condivisi | qualità o correttezza dei segnali dichiarati |
| **VAST** | descrizione XML di annunci video/audio e relativi eventi | asta o prova che una persona abbia guardato |
| **Open Measurement (OM SDK / OMID)** | interfaccia condivisa per misurazione e verifica nei contesti supportati | misurabilità garantita su ogni device o certificazione di tutta la campagna |
| **ads.txt, app-ads.txt, sellers.json, schain** | autorizzazione e trasparenza della filiera | elenco completo delle fee o garanzia antifrode |
| **TCF / GPP** | comunicazione di scelte e segnali privacy | base giuridica o conformità automatica |
| **Prebid.js / Prebid Server** | implementazioni open source per header bidding | uno standard d'asta universale o ricavo garantito |

### Protocollo e implementazioni

- [OpenRTB 2.x, specifica mantenuta da IAB Tech Lab](https://github.com/InteractiveAdvertisingBureau/openrtb2.x/blob/main/2.6.md):
  oggetti BidRequest e Bid, CPM, tmax, nurl/burl/lurl. La linea 2.6 riceve aggiornamenti datati; “2.6” da sola non
  descrive tutti i campi implementati. Non supporre che ogni exchange supporti tutte le opzioni.
- [Catalogo OpenRTB](https://iabtechlab.com/standards/openrtb/): storia delle release e collegamenti alle specifiche.
- [Prebid: introduzione e integrazione](https://docs.prebid.org/overview/intro.html): nella configurazione classica
  Prebid raccoglie offerte prima della chiamata all'ad server, che prende la decisione finale.
- [VAST](https://iabtechlab.com/standards/vast/): VAST 4.3 (dicembre 2022), con addendum CTV 2024 (luglio 2024)
  nel catalogo consultato. Versione, wrapper, codec e supporto del player vanno verificati insieme.
- [Redpanda HTTP Proxy](https://docs.redpanda.com/current/develop/http-proxy/): `POST /topics/<topic>` con
  `Content-Type: application/vnd.kafka.json.v2+json`, risposta con gli offset per partizione; è la strada usata dal
  laboratorio per pubblicare gli eventi senza un client Kafka.
- [ClickHouse Kafka engine](https://clickhouse.com/docs/engines/table-engines/integrations/kafka) e
  [interfaccia HTTP](https://clickhouse.com/docs/interfaces/http): come il laboratorio legge i topic e come la
  dashboard interroga ClickHouse con parametri lato server.
- [franz-go](https://github.com/twmb/franz-go): client Kafka in Go usato dall'antifrode per il consumer group.
- [Programmatic Best Practices](https://iabtechlab.com/standards/supply-chain-foundations/programmatic-standard-practices/):
  bozza v1 del Programmatic Governance Council in consultazione pubblica (16 settembre – 16 ottobre 2026), pratiche
  volontarie su schain, bid caching, placement, ad refresh, duplicazione e integrità delle richieste; sintesi e confronto
  col laboratorio nel [capitolo 12](12-best-practice-programmatiche.md).
- [Programmatic Auction Definitions](https://github.com/InteractiveAdvertisingBureau/programmatic-auction-definitions):
  definizioni condivise di asta e di chi genera la richiesta, citate dalla bozza.
- [Open Measurement](https://iabtechlab.com/standards/open-measurement-sdk/): partire dal progetto e dalla
  documentazione della specifica integrazione; disponibilità e certificazione dipendono da ambiente e versione.

### Filiera e misurazione

- [ads.txt](https://iabtechlab.com/ads-txt/): la versione 1.1 (agosto 2022) introduce OWNERDOMAIN e MANAGERDOMAIN.
  Le specifiche di validazione sono mantenute nel repository collegato dalla pagina ufficiale.
- [sellers.json e SupplyChain](https://iabtechlab.com/sellers-json/): identità dei venditori, nodi e incrocio con
  ads.txt/app-ads.txt; pagina aggiornata il 7 ottobre 2026.
- [MRC: standard e linee guida](https://mediaratingcouncil.org/standards-and-guidelines): riferimento per definizioni
  di misurazione e filtraggio IVT. Usare il documento applicabile all'ambiente, non una soglia display per ogni formato.
- [MRC: Viewable Ad Impression Measurement Guidelines v2.0](https://mediaratingcouncil.org/sites/default/files/Standards/081815%20Viewable%20Ad%20Impression%20Guideline_v2.0_Final.pdf),
  18 agosto 2015: soglie display e large display (pp. 4–5), video in-stream (p. 8), denominatore del viewable rate
  ed esclusione delle impression non determinabili (pp. 12–13). Distinguere queste regole dalle linee guida mobile.

### Privacy: normativa, browser e segnali sono livelli diversi

- [Garante: linee guida cookie e altri strumenti di tracciamento](https://www.garanteprivacy.it/home/docweb/-/docweb-display/docweb/9677876),
  10 giugno 2021: riferimento italiano per consenso e tracciamento; non limita il tema ai soli cookie.
- [IAB Europe TCF](https://iabeurope.eu/transparency-consent-framework/): la pagina consultata documenta TCF 2.3
  e la scadenza di adozione del 28 febbraio 2026. Le specifiche di settore non sostituiscono leggi e decisioni delle autorità.
- [IAB Tech Lab GPP](https://iabtechlab.com/standards/gpp/): trasmissione di segnali privacy fra mercati.
  La denominazione nella pagina consultata è **Global Privacy Protocol** (in precedenza Global Privacy Platform).
  La stessa pagina riporta aggiornamenti e consultazioni: distinguere bozze, release definitive e implementazioni.
- [WebKit: blocco completo dei cookie di terza parte](https://webkit.org/blog/10218/full-third-party-cookie-blocking-and-more/),
  24 marzo 2020: non confondere l'introduzione di ITP nel 2017 con il blocco completo.
- [Google: Privacy Sandbox next steps](https://privacysandbox.com/news/privacy-sandbox-next-steps/), 22 aprile 2025:
  mantenimento dell'approccio basato sulla scelta dell'utente per i cookie di terza parte, senza nuovo prompt dedicato.
- [Google: aggiornamento delle tecnologie Privacy Sandbox](https://privacysandbox.com/news/update-on-plans-for-privacy-sandbox-technologies/),
  17 ottobre 2025: annuncio del ritiro, fra le altre, di Topics, Protected Audience e Attribution Reporting API.
  È un annuncio di percorso, non una data unica di rimozione in tutti i browser e sistemi operativi.
- [Apple: AppTrackingTransparency](https://developer.apple.com/documentation/apptrackingtransparency):
  autorizzazione per il tracking nelle condizioni definite da Apple; non è equivalente al consenso GDPR.

## Come mantenere aggiornata questa guida

I concetti di CPM, asta, pacing e causalità sono relativamente stabili. Disponibilità delle API, policy dei browser,
release dei framework e stime di mercato **non lo sono**. Prima di pianificare o implementare:

1. controllare documento ufficiale, data, stato (bozza/finale/deprecato) e ambiente di applicazione;
2. verificare con i partner ciò che è realmente implementato, non solo ciò che è ammesso dallo standard;
3. testare con dati sintetici e senza esportare identificativi reali;
4. registrare perimetro, versione e data del test, soprattutto per consenso, conteggio e fatturazione.

Le fonti divulgative citate nel [README](../README.md) sono utili per l'introduzione, non come specifica tecnica.
I valori del mercato italiano nel capitolo 1 sono attribuiti all'Osservatorio: una previsione non è un consuntivo e
la definizione del perimetro di mercato va mantenuta quando si confrontano anni o paesi.

---

Indietro: [10. Supply chain e qualità](10-supply-chain-e-qualita.md) · [Indice](../README.md) · Avanti: [12. Best practice programmatiche](12-best-practice-programmatiche.md)
