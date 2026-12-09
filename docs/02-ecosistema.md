# 2. L'ecosistema e gli attori

Come in ogni filiera pubblicitaria ci sono due estremi:

- l'**Editore** (*Publisher*): possiede gli spazi (un sito, un'app, una piattaforma video) e vuole venderli al prezzo
  più alto;
- l'**Investitore** (*Advertiser*): vuole che il proprio messaggio raggiunga le persone giuste spendendo il meno possibile
  per ogni contatto utile.

In mezzo stanno le piattaforme tecnologiche che fanno incontrare domanda e offerta in tempo reale.

```mermaid
flowchart LR
    U((Utente)) -->|apre la pagina| P[Editore / Publisher]
    P -->|impression in vendita| SSP[SSP<br/>Supply Side Platform]
    SSP -->|bid request| ADX{{Ad Exchange<br/>asta}}
    ADX -->|bid request| DSP1[DSP A]
    ADX -->|bid request| DSP2[DSP B]
    DSP1 -->|offerta| ADX
    DSP2 -->|offerta| ADX
    DMP[(DMP<br/>dati sugli utenti)] -.->|segmenti| DSP1
    DMP -.->|segmenti| DSP2
    TD[Trading Desk] -->|campagne, budget, regole| DSP1
    TD -->|campagne, budget, regole| DSP2
    A[Investitore / Advertiser] --> TD
    ADX -->|annuncio vincente| SSP --> P --> U
```

## Gli attori, uno per uno

### SSP — Supply Side Platform (lato offerta)

Permette agli **editori** di mettere sul mercato la propria *inventory*, **una impression alla volta**, in modo
automatizzato. È il marketplace del venditore: qui l'editore stabilisce i criteri di vendita, il **prezzo minimo**
(*floor*), il tipo di asta e quali acquirenti ammettere o escludere.

### DSP — Demand Side Platform (lato domanda)

È la piattaforma con cui investitori e centri media **comprano**. Raccoglie i requisiti dell'investitore (chi
raggiungere, dove, a che prezzo massimo, con che budget) e, per ogni impression proposta, decide in pochi millisecondi
**se e quanto offrire**. Contiene i dettagli delle aste, il calendario della campagna e gli insight sul target.

### Ad Exchange

La **borsa** dove avviene la compravendita. È collegata alle SSP e alle DSP: riceve un'impression dalla SSP, la gira
in parallelo alle DSP, raccoglie le offerte arrivate in tempo, **decide il vincitore e il prezzo** e notifica l'esito.

### DMP — Data Management Platform

Raccoglie, **normalizza**, analizza e gestisce i dati sugli utenti, propri o di terze parti, che servono a ottimizzare
gli investimenti. È un enorme archivio in cui confluiscono:

- **dati di prima parte** (*first-party*): CRM, iscritti alla newsletter, acquisti, comportamento sul proprio sito;
- **dati di terza parte** (*third-party*): segmenti acquistati sul mercato, dati di concessionarie ed editori.

In sintesi: la DMP centralizza tutti i dati sugli utenti per migliorare la compravendita, trasformando eventi grezzi
("ha letto tre articoli sulla corsa") in **segmenti** utilizzabili ("runner").

### TD — Trading Desk

Consente all'investitore (o alla sua agenzia) di fornire alle DSP le informazioni necessarie per comprare: campagne,
target, prezzi massimi, budget, calendario. Spesso un trading desk lavora su più DSP contemporaneamente e ne
confronta i risultati in un unico report.

## Altri attori che incontrerai

| Attore | Ruolo |
|---|---|
| **Ad Server** | Eroga materialmente l'annuncio e conta impression e clic, sia lato editore sia lato investitore. |
| **Centro media / agenzia** | Pianifica e compra per conto degli investitori, spesso attraverso il proprio trading desk. |
| **Ad Network** | Aggrega e rivende inventory; può operare anche dentro filiere programmatiche. |
| **Verificatori** | Terze parti che misurano viewability, brand safety e traffico fraudolento. |
| **CMP** (*Consent Management Platform*) | Raccoglie e comunica le scelte privacy; non garantisce da sola la liceità dei trattamenti. |

SSP ed exchange possono essere funzioni dello stesso fornitore: il diagramma separa **ruoli**, non necessariamente
aziende. DMP e trading desk non sono passaggi obbligatori di ogni asta; la DSP può usare segnali contestuali o cache.

Il [laboratorio](../lab/README.md) riproduce publisher, SSP, exchange, DSP, DMP e trading desk, ma **non** CMP,
verificatori né un ad server completo. Per CDP, identità e clean room: [dati](05-dati-e-targeting.md) e
[misurazione](09-dalla-campagna-alla-misurazione.md).

---

Indietro: [1. Introduzione](01-introduzione.md) · [Indice](../README.md) · Avanti: [3. Real-Time Bidding](03-real-time-bidding.md)
