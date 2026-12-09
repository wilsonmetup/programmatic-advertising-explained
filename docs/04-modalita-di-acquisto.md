# 4. Modalità di acquisto

## Prima del programmatic

| Metodo | Come funziona | Pro | Contro |
|---|---|---|---|
| **Acquisto diretto dal publisher** | Contratto negoziato con l'editore o la sua concessionaria | trasparenza sui costi, pieno controllo su dove appare il brand, sponsorizzazioni | lento, lunghe trattative |
| **Ad Network** | Un intermediario rivende in blocco gli spazi (spesso invenduti) di molti siti | una campagna su tanti siti e target in poco tempo | nessun controllo sui siti su cui si compare |

## Le quattro modalità del programmatic

All'interno delle piattaforme si compra **con asta** o **senza asta**.

| Modalità | Asta? | Chi può comprare | Prezzo | Volume garantito |
|---|---|---|---|---|
| **Open Market** (*open auction*, RTB) | sì | tutti gli investitori | deciso dall'asta | no |
| **Private Marketplace (PMP)** | sì | solo investitori invitati dall'editore | asta, di solito con floor più alto | no |
| **Preferred Deal** | no | un solo investitore, con diritto di prelazione | fisso, concordato | no: l'investitore può decidere caso per caso |
| **Programmatic Guaranteed** (*Automated Guaranteed*, *Programmatic Direct*) | no | un solo investitore | fisso | **sì**, quantità concordata |

Il **Programmatic Guaranteed** ha tutte le caratteristiche dell'acquisto diretto (prezzo fisso, inventory riservata)
ma passa per le piattaforme automatizzate: più controllo e più autonomia nella gestione della campagna.

Nelle PMP e nei deal la bid request contiene un **deal ID**: l'identificativo dell'accordo privato che la DSP riconosce
e su cui offre secondo le condizioni pattuite.

## Header Bidding

Con il modello classico (*waterfall*) l'editore offriva l'impression a una fonte di domanda alla volta, in ordine di
priorità: se la prima non comprava si passava alla seconda, e così via. Fonti più ricche ma "più in basso" nella cascata
non avevano mai la possibilità di competere.

Con l'**Header Bidding** l'editore offre l'impression **contemporaneamente** a più SSP, DSP e Ad Network, ogni volta che
una nuova impression è disponibile. Il codice gira nell'*header* della pagina (lato browser, per esempio con la
libreria open source Prebid.js) o su un server (*server-side header bidding*). Risultato:

- più concorrenza per ogni impression, quindi **ricavi più alti** per l'editore;
- più trasparenza sul valore reale dell'inventory;
- in cambio, più richieste in parallelo e più attenzione alla **latenza** della pagina.

---

Indietro: [3. Real-Time Bidding](03-real-time-bidding.md) · [Indice](../README.md) · Avanti: [5. Dati e targeting](05-dati-e-targeting.md)
