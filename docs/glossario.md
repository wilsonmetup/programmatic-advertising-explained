# Glossario

| Termine | Significato |
|---|---|
| **Ad Exchange** | Mercato automatizzato collegato a SSP e DSP dove si svolge l'asta di ogni impression. |
| **Ad Network** | Intermediario che aggrega l'inventory di molti siti e la rivende in blocco. |
| **Ad Server** | Sistema che eroga l'annuncio e ne conta impression e clic. |
| **ads.txt** | File pubblicato dall'editore con l'elenco dei venditori autorizzati della sua inventory. |
| **Advertiser** | Investitore pubblicitario: chi compra gli spazi. |
| **Asta al primo prezzo** | Il vincitore paga la propria offerta. |
| **Asta al secondo prezzo** | Il prezzo dipende dalla seconda offerta, con floor e incremento secondo le regole dell'exchange. |
| **Bid request / bid response** | Richiesta d'offerta inviata alle DSP e loro risposta (standard OpenRTB). |
| **Bid shading** | Tecnica con cui la DSP abbassa l'offerta nelle aste al primo prezzo per non pagare più del necessario. |
| **Brand safety** | Controlli per ridurre il rischio di apparire accanto a contenuti dannosi; non una garanzia assoluta. |
| **CMP** | Consent Management Platform: raccoglie e trasmette il consenso dell'utente. |
| **Cookie di terza parte** | Cookie impostato da un dominio diverso dal sito visitato; consente il tracciamento fra siti. |
| **CPM** | Costo per mille impression. |
| **CTR** | Click-through rate: clic / impression (× 100 se espresso in percentuale). |
| **Deal ID** | Identificativo di un accordo privato (PMP, preferred deal, programmatic guaranteed). |
| **DMP** | Data Management Platform: raccoglie, normalizza e gestisce i dati sugli utenti. |
| **DSP** | Demand Side Platform: la piattaforma con cui gli investitori comprano. |
| **eCPM** | CPM effettivo: spesa o ricavo / impression × 1000. |
| **First-party data** | Dati raccolti direttamente da chi li usa (CRM, sito, app). |
| **Floor (bid floor)** | Prezzo minimo sotto cui l'editore non vende. |
| **Header bidding** | L'editore offre l'impression a più fonti di domanda contemporaneamente. |
| **House ad** | Annuncio della casa, mostrato quando l'impression resta invenduta. |
| **Impression** | Evento di erogazione contato secondo le regole di misura; non prova attenzione. |
| **Inventory** | L'insieme degli spazi pubblicitari di un editore. |
| **OpenRTB** | Protocollo standard di IAB Tech Lab per il real time bidding. |
| **Pacing** | Distribuzione del budget nel tempo, per non esaurirlo in poche ore. |
| **PMP** | Private Marketplace: asta riservata a investitori invitati. |
| **Preferred deal** | Prezzo fisso concordato, con prelazione per un investitore, senza obbligo di acquisto. |
| **Programmatic guaranteed** | Prezzo fisso e quantità garantita, acquistati tramite piattaforme automatizzate. |
| **Publisher** | Editore: chi possiede e vende gli spazi. |
| **RTB** | Real-Time Bidding: asta in tempo reale per ogni impression. |
| **Seat** | L'identità di un acquirente dentro l'exchange (una DSP o un suo cliente). |
| **SSP** | Supply Side Platform: la piattaforma con cui gli editori vendono. |
| **Third-party data** | Dati acquistati da fornitori esterni. |
| **tmax** | Tempo massimo, in millisecondi, entro cui le DSP devono rispondere. |
| **Trading Desk** | Strumento con cui l'investitore o l'agenzia imposta e governa gli acquisti sulle DSP. |
| **Viewability** | Quota viewable fra impression misurabili; opportunità di vedere, non prova di attenzione. |
| **Win notice (nurl)** | Notifica di vittoria; non prova erogazione o fatturabilità. |

## Altri termini operativi

| Termine | Significato |
|---|---|
| **Attribution window** | Intervallo entro cui una conversione può essere attribuita a un contatto. |
| **burl** | Notifica quando l'offerta vincente diventa fatturabile secondo le policy concordate. |
| **Bid caching / bid pooling** | Riusare un'offerta per un'opportunità diversa da quella per cui era stata fatta / raggruppare più offerte valide nella stessa sessione o nello stesso pod. Ammessi solo entro la scadenza dell'offerta e su opportunità equivalenti. |
| **Brand suitability** | Adeguatezza del contesto al brand e alla specifica campagna. |
| **CDP** | Customer Data Platform: unifica dati proprietari per diversi casi d'uso. |
| **Clean room** | Ambiente controllato per analisi fra dati di parti diverse; non rende automaticamente anonimi i dati. |
| **Frequency cap** | Limite di esposizioni per identificativo e finestra; non necessariamente per persona cross-device. |
| **GPP / TCF** | Protocolli/framework per segnali privacy, non garanzie di conformità. |
| **Incrementalità** | Risultato aggiuntivo causato dalla campagna rispetto a un controfattuale. |
| **Kafka / Redpanda** | Broker di eventi: i messaggi si accodano in **topic** divisi in partizioni e restano leggibili da più consumatori, ognuno dalla sua posizione (offset). Redpanda parla il protocollo di Kafka. |
| **Duplicazione: variazione e replica** | La stessa opportunità inviata più volte allo stesso compratore: per percorsi o con contenuti diversi (variazione) o in copie identiche (replica). Si riconosce da `source.tid`. |
| **Consumer group** | Gruppo di lettori di un topic Kafka che si dividono le partizioni e ricordano fin dove hanno letto (offset committati): un riavvio riparte da lì. |
| **GPID / tagid** | Identificativo dello spazio pubblicitario nella richiesta: uno per ogni spazio reale. |
| **GIVT / SIVT** | General e Sophisticated Invalid Traffic: il primo si filtra con elenchi e regole semplici (bot dichiarati), il secondo richiede analisi del comportamento. |
| **IVT** | Invalid Traffic: traffico non valido per la misura, anche non fraudolento. |
| **ROAS** | Ricavi attribuiti / spesa pubblicitaria; non misura il profitto o la causalità. |
| **schain** | SupplyChain object: nodi del percorso di vendita dichiarato nella richiesta. |
| **SPO** | Supply Path Optimization: selezione dei percorsi di acquisto per costo, qualità e trasparenza. |
| **SSAI** | Inserimento degli annunci nel flusso multimediale sul server. |
| **VAST** | Standard per descrivere annunci video/audio e relativi eventi al player. |

---

Indietro: [12. Best practice programmatiche](12-best-practice-programmatiche.md) · [Indice](../README.md)
