# 4. Modalità di acquisto

## Prima del programmatic

| Metodo | Come funziona | Pro | Contro |
|---|---|---|---|
| **Acquisto diretto dal publisher** | Contratto negoziato con l'editore o la sua concessionaria | trasparenza sui costi, pieno controllo su dove appare il brand, sponsorizzazioni | lento, lunghe trattative |
| **Ad Network** | Un intermediario rivende in blocco gli spazi (spesso invenduti) di molti siti | una campagna su tanti siti e target in poco tempo | controllo dipendente da contratto e report disponibili |

## Le quattro modalità del programmatic

All'interno delle piattaforme si compra **con asta** o **senza asta**.

| Modalità | Asta? | Chi può comprare | Prezzo | Volume garantito |
|---|---|---|---|---|
| **Open Market** (*open auction*, RTB) | sì | buyer ammessi dalla piattaforma | deciso dall'asta | no |
| **Private Marketplace (PMP)** | sì | solo investitori invitati dall'editore | asta, di solito con floor più alto | no |
| **Preferred Deal** | no | un solo investitore, con diritto di prelazione | fisso, concordato | no: l'investitore può decidere caso per caso |
| **Programmatic Guaranteed** (*Automated Guaranteed*) | no | un solo investitore | fisso | **sì**, quantità concordata |

Il **Programmatic Guaranteed** ha tutte le caratteristiche dell'acquisto diretto (prezzo fisso, inventory riservata)
ma passa per le piattaforme automatizzate: più controllo e più autonomia nella gestione della campagna.

**Programmatic Direct** è un termine più ampio per accordi negoziati e automatizzati: può includere guaranteed
e preferred deal. **PMP** è qui usato nel senso di asta privata; la terminologia commerciale può variare. Un deal ID
non garantisce da solo volumi, esclusività, viewability o assenza di frodi: contano i termini del contratto.

Nelle PMP e nei deal la bid request contiene un **deal ID**: l'identificativo dell'accordo privato che la DSP riconosce
e su cui offre secondo le condizioni pattuite.

## Header Bidding

Con il modello classico (*waterfall*) l'editore offriva l'impression a una fonte di domanda alla volta, in ordine di
priorità: se la prima non comprava si passava alla seconda, e così via. Fonti più ricche ma "più in basso" nella cascata
non avevano mai la possibilità di competere.

Con l'**Header Bidding** l'editore offre l'impression **contemporaneamente** a più SSP, DSP e Ad Network, ogni volta che
una nuova impression è disponibile. Il codice gira nell'*header* della pagina (lato browser, per esempio con la
libreria open source Prebid.js) o su un server (*server-side header bidding*). Risultato:

- più concorrenza per ogni impression, quindi **possibili ricavi più alti**, non garantiti per l'editore;
- più trasparenza sul valore reale dell'inventory;
- in cambio, più richieste in parallelo e più attenzione alla **latenza** della pagina.

Nel flusso classico con [Prebid](https://docs.prebid.org/overview/intro.html), le offerte raccolte competono
nell'ad server con altre campagne e priorità: vincere nell'header bidding non assicura l'erogazione finale.
Il client-side aumenta il lavoro nel browser; il server-side sposta parte del lavoro sul server, ma non elimina
latenza di rete, costi, vincoli di identità o obblighi di consenso. Confrontare timeout e ricavo netto insieme
all'esperienza utente. Fonte verificata il 9 dicembre 2026.

---

Indietro: [3. Real-Time Bidding](03-real-time-bidding.md) · [Indice](../README.md) · Avanti: [5. Dati e targeting](05-dati-e-targeting.md)
