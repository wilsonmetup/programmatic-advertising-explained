# 9. Dalla campagna alla misurazione

Sapere chi vince un'asta non basta a sapere se la campagna funziona. Qui colleghiamo il
[flusso tecnico](03-real-time-bidding.md) alle decisioni di chi compra e vende. Gli esempi sono **ipotetici**,
non benchmark di mercato. Le fonti tecniche sono raccolte nel [capitolo 11](11-standard-e-fonti.md).

## Prima dell'asta: scrivere un brief misurabile

| Decisione | Esempio | Errore da evitare |
|---|---|---|
| Obiettivo | nuove vendite, non solo visite | ottimizzare il CTR quando serve margine |
| Conversione | ordine confermato, deduplicato tramite ID ordine | contare anche retry, test e ordini annullati |
| Pubblico | prospect, escludendo clienti dove possibile e lecito | chiamare acquisizione il retargeting di clienti |
| Inventory | paesi, app/siti, formati, criteri di suitability | presumere che un deal garantisca qualità |
| Vincoli | budget, calendario, frequenza, floor del deal | confondere un CPM massimo con un CPA garantito |
| Misurazione | finestra post-clic/post-view, fonte dati, test di incremento | cambiare regole a campagna iniziata |

**Pacing** significa distribuire il budget nel periodo: 3.000 € in 30 giorni suggeriscono 100 €/giorno, ma non
necessariamente una spesa uniforme ogni ora. Traffico e disponibilità cambiano. Un **frequency cap** limita le
esposizioni per identificativo e finestra temporale: “3 al giorno” non significa necessariamente 3 per persona su
tutti i dispositivi. Senza un'identità condivisa e utilizzabile, ogni piattaforma vede solo una parte.

Una DSP può stimare un'offerta dal valore atteso: probabilità di conversione 0,1% × valore obiettivo 10 € per
conversione × 1.000 = **10 € CPM**. È una semplificazione, prima di fee, incertezza della previsione, margine e
strategia d'asta: una probabilità stimata male produce un'offerta sbagliata, anche con software veloce.

## Dopo l'asta: cinque eventi diversi

1. **Bid**: la DSP presenta un'offerta valida entro la scadenza.
2. **Win**: l'offerta vince in quel sistema; in filiere con più livelli può non essere la selezione finale.
3. **Erogazione/rendering**: l'annuncio viene caricato e mostrato; rete, navigazione o creatività possono impedirlo.
4. **Impression misurabile e viewable**: il sistema di misura riesce a osservare l'esposizione e verifica le soglie.
5. **Conversione**: avviene l'azione definita; solo dopo si decide a quale contatto attribuirla.

In OpenRTB, `nurl` notifica la vittoria, **non certifica erogazione, viewability o fatturabilità**.
`burl` è la notifica di fatturazione secondo la policy dell'exchange; `lurl` segnala una perdita quando
supportata. Le integrazioni devono concordare eventi, macro, valuta e regole di conteggio. Il laboratorio addebita
alla win notice per semplicità: non riproduce un sistema di fatturazione reale.

Anche `tmax` ha un perimetro: è il tempo consentito dall'exchange per ricevere le offerte, **inclusa la latenza
di rete**; non è il tempo complessivo di caricamento della pagina, della CMP e della creatività.

## Leggere un report senza confondere i denominatori

Supponiamo 1.000 € di spesa, 500.000 impression erogate, 400.000 misurabili, 240.000 viewable, 1.000 clic e
40 ordini attribuiti per 4.000 € di ricavi:

| Indicatore | Calcolo | Risultato |
|---|---|---|
| CPM effettivo | 1.000 / 500.000 × 1.000 | 2 € |
| Tasso di misurabilità | 400.000 / 500.000 | 80% |
| Viewability | 240.000 / 400.000 | 60% delle misurabili |
| Costo effettivo per mille viewable | 1.000 / 240.000 × 1.000 | circa 4,17 € |
| CTR | 1.000 / 500.000 × 100 | 0,2% |
| CPA attribuito | 1.000 / 40 | 25 € |
| ROAS attribuito | 4.000 / 1.000 | 4× |

Un'impression **non misurabile non è automaticamente non viewable**. Calcolare il costo per mille viewable non
significa che il contratto fatturi a vCPM. Il ROAS usa ricavi, non utile: resi, margini, fee e costo del prodotto
possono cambiare il giudizio economico. Specificare se la spesa include DSP, dati, verifica e agenzia, e se le
impression sono già filtrate per traffico non valido.

## Attribuzione non significa causalità

L'attribuzione assegna credito secondo una regola (ultimo clic, post-view, modello data-driven); non dimostra che
la pubblicità abbia causato l'acquisto. Dichiarare finestre, priorità clic/view, fuso orario e regole cross-device.
Due DSP possono attribuirsi lo stesso ordine: **non sommare i loro report** senza deduplicazione lato advertiser.

Per misurare l'**incrementalità**, confrontare un gruppo trattato con un controllo comparabile, preferibilmente
randomizzato e non esposto alla campagna. Esempio: 10.000 persone per gruppo, 120 ordini nel trattato e 100 nel
controllo danno una stima di 20 ordini incrementali e un lift relativo del 20%. Con 1.000 € di costo incrementale,
il CPA incrementale stimato è 50 €, non 1.000 / 120. Prima di concludere servono intervalli di confidenza, potenza
statistica, controllo della contaminazione e verifica che gli altri investimenti siano comparabili.

Se l'identità individuale non è disponibile, test geografici o modelli aggregati possono essere alternative,
con proprie ipotesi e limiti. Una **data clean room** facilita analisi controllate fra dati di parti diverse: non
crea consenso, non rende automaticamente anonimi i dati e non dimostra da sola la causalità.

## Diagnosi operativa: dal sintomo al controllo

| Sintomo | Controlli prima di cambiare l'offerta |
|---|---|
| Poca spesa | richieste eleggibili, consenso, targeting, deal ID, creatività approvata, budget/pacing |
| Molti no-bid | incompatibilità formato, assenza di campagne idonee, vincoli dati o floor |
| Offerte ma poche vittorie | prezzo, timeout, priorità del deal, limiti dell'inventory |
| Vittorie ma poche impression | caricamento, errori creatività/VAST, abbandono pagina, eventi di conteggio |
| Clic ma poche visite | clic non validi, redirect, lentezza landing, definizione di sessione |
| CPA basso ma scarso business | qualità lead, duplicati, resi, retargeting, incremento reale |

Per riconciliare DSP, SSP, ad server e analytics, confrontare **stessa finestra, valuta e definizione di evento**;
usare ID tecnici dove disponibili e consentiti, senza inserire dati personali grezzi nei log. Concordare tolleranze
e processo di contestazione: non esiste una percentuale universale di discrepanza “accettabile”.

---

Indietro: [8. Perché Go](08-perche-go.md) · [Indice](../README.md) · Avanti: [10. Supply chain e qualità](10-supply-chain-e-qualita.md)
