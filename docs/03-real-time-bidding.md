# 3. Real-Time Bidding: un'asta in pochi millisecondi

Il **Real-Time Bidding (RTB)** è il meccanismo d'asta con cui ogni singola impression viene venduta **mentre la pagina
si carica**, o quando si rende disponibile uno spazio in un'app o in un flusso video/audio.
Il RTB è **una modalità** del programmatic: non comprende gli accordi automatizzati senza asta.

## Il flusso, passo per passo

```mermaid
sequenceDiagram
    autonumber
    participant U as Utente
    participant P as Editore
    participant S as SSP
    participant X as Ad Exchange
    participant D as DSP (n in parallelo)
    participant M as DMP
    U->>P: apre la pagina
    P->>S: c'è uno spazio 300x250 da vendere
    S->>X: bid request (OpenRTB) con floor e tmax
    X->>D: bid request a tutte le DSP, in parallelo
    D->>M: chi è questo utente? (segmenti)
    M-->>D: runner, geo-milano, 25-34
    D-->>X: offerta: 3,20 € CPM (o nessuna offerta)
    Note over X: allo scadere di tmax:<br/>scarta i ritardatari e le offerte sotto il floor,<br/>decide vincitore e prezzo
    X-->>D: win notice al vincitore (prezzo pagato)
    X-->>S: annuncio vincente
    S-->>P: annuncio
    P-->>U: la pagina mostra l'annuncio
```

L'exchange concede un tempo massimo per ricevere le offerte, inclusa la rete, il **`tmax`**, spesso nell'ordine di
**un centinaio di millisecondi**. Una DSP che risponde dopo `tmax` è semplicemente **esclusa**: la sua offerta, anche se
fosse la più alta, non conta. Per questo nel RTB la velocità è denaro: lo vedi misurato nel
[laboratorio](../lab/README.md#esperimenti).

## Il linguaggio comune: OpenRTB

Le piattaforme si parlano con **OpenRTB**, lo standard dell'IAB Tech Lab. Una *bid request* semplificata:

```json
{
  "id": "req-000123",
  "tmax": 100,
  "at": 2,
  "cur": ["EUR"],
  "imp": [{ "id": "1", "banner": { "w": 300, "h": 250 }, "bidfloor": 1.50, "bidfloorcur": "EUR" }],
  "site": { "domain": "gazzetta.local", "cat": ["sport"] },
  "user": { "id": "u-001" },
  "device": { "geo": { "country": "ITA" } }
}
```

e la *bid response* di una DSP:

```json
{
  "id": "req-000123",
  "cur": "EUR",
  "seatbid": [{
    "seat": "alfa",
    "bid": [{
      "impid": "1",
      "price": 3.20,
      "cid": "cmp-scarpe",
      "adm": "<div>Nuove scarpe da corsa…</div>",
      "nurl": "http://dsp-alfa/win?cmp=cmp-scarpe&price=${AUCTION_PRICE}"
    }]
  }]
}
```

- `price` è un **CPM**: quanto si è disposti a pagare **per mille** impression. Il costo della singola impression è
  `price / 1000`.
- `nurl` è la **win notice**: l'exchange la chiama se l'offerta vince, sostituendo la macro `${AUCTION_PRICE}` con il
  prezzo di aggiudicazione. **Vittoria non significa impression erogata o fatturabile**: il laboratorio
  addebita qui per semplicità; in produzione contano le policy concordate e, se supportata, `burl`.
- Se una DSP non vuole comprare risponde **HTTP 204** (*no bid*).

L'esempio JSON è abbreviato per il laboratorio: non è un messaggio di produzione completo (per esempio manca
l'ID della singola offerta e la categoria “sport” è didattica). In produzione concordare tassonomie, campi
obbligatori, valuta, vincoli creativi e segnali privacy. Fonti: [OpenRTB](11-standard-e-fonti.md).

## I tipi d'asta

| | **Secondo prezzo** (`at: 2`) | **Primo prezzo** (`at: 1`) |
|---|---|---|
| Chi vince | l'offerta più alta | l'offerta più alta |
| Quanto paga | la seconda offerta con floor e incremento secondo le regole dell'exchange | **la propria** offerta |
| Strategia della DSP | offrire il valore vero dell'impression | offrire **meno** del valore (*bid shading*) |

Esempio didattico con incremento 0,01 € CPM, floor 0,50 € e offerte 4,00 / 2,50 / 1,00:

- secondo prezzo: vince chi offre 4,00 e paga **2,51**;
- primo prezzo: vince chi offre 4,00 e paga **4,00**.

Per molti anni lo standard è stato il secondo prezzo; con la diffusione dell'header bidding il mercato si è spostato in
gran parte sul **primo prezzo** (Google lo ha adottato su Ad Manager nel 2019). Le DSP hanno risposto con il **bid
shading**: algoritmi che stimano l'offerta minima sufficiente a vincere.

L'incremento di 0,01 è una scelta didattica, non una costante imposta da OpenRTB. Il bid shading non garantisce
il prezzo minimo vincente; offrire il valore vero è una proprietà del modello ideale al secondo prezzo, non
una strategia universale con budget, fee e aste a più livelli.

## Il floor (prezzo di riserva)

Il **floor** è il prezzo minimo sotto il quale l'editore preferisce non vendere. Le offerte sotto il floor vengono
scartate; se nessuna lo supera l'impression resta **invenduta** e l'editore mostra un annuncio della casa (*house ad*)
o la passa a un altro canale (*passback*). Un floor troppo alto lascia spazi vuoti, uno troppo basso regala valore.

## Cosa decide l'offerta di una DSP

In pochi millisecondi, per ogni impression, una DSP:

1. controlla che formato e sito rientrino nelle campagne attive;
2. chiede alla DMP (o alla propria cache) i **segmenti** dell'utente;
3. stima il valore dell'impression: più l'utente e il contesto corrispondono al target, più alta l'offerta;
4. verifica il **budget** residuo e il ritmo di spesa (*pacing*);
5. risponde con prezzo, creatività e win notice, oppure con *no bid*.

---

Indietro: [2. Ecosistema](02-ecosistema.md) · [Indice](../README.md) · Avanti: [4. Modalità di acquisto](04-modalita-di-acquisto.md)
