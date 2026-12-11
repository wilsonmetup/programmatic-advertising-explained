# Programmatic Advertising — Corso completo

Dalle basi economiche delle impression all’architettura RTB in Go e al laboratorio Gazzetta Locale.

> Versione Markdown del corso HTML: nove lezioni, esempi, esercizi, quiz, soluzioni e glossario. I simulatori sono trasformati in esercizi statici; non sono eseguibili in Markdown. Il materiale è riorganizzato, non una trascrizione letterale della chat.

## Indice

1. [Lezione 1 — Fondamenti del Programmatic Advertising](#lezione-1)
2. [Lezione 2 — Ecosistema e attori](#lezione-2)
3. [Lezione 3 — Real-Time Bidding e OpenRTB](#lezione-3)
4. [Lezione 4 — Modalità di acquisto e Header Bidding](#lezione-4)
5. [Lezione 5 — Dati e targeting](#lezione-5)
6. [Lezione 6 — KPI, performance e misurazione](#lezione-6)
7. [Lezione 7 — Qualità, privacy e Supply Chain](#lezione-7)
8. [Lezione 8 — Architettura software e Go](#lezione-8)
9. [Lezione 9 — Laboratorio pratico](#lezione-9)

- [Esame finale](#esame-finale)
- [Soluzioni](#soluzioni)
- [Glossario](#glossario)
- [Fonti](#fonti)

---

<a id="lezione-1"></a>

## Lezione 1 — Fondamenti del Programmatic Advertising

Comprendere cosa viene venduto, chi compra e come si misura il prezzo.

### 1.1 Che cos’è il Programmatic Advertising

È la compravendita automatizzata di spazi pubblicitari digitali mediante piattaforme software. Non significa necessariamente asta: esistono anche accordi diretti automatizzati. I tre pilastri sono automazione, dati e decisione economica.

**Publisher (editore)**: il quotidiano sportivo che offre spazi. **Advertiser (inserzionista)**: Nike, che vuole raggiungere potenziali clienti. **Inventory**: insieme delle opportunità pubblicitarie. **Ad slot**: posizione destinata a un annuncio; **creative**: contenuto pubblicitario.

### 1.2 Utente, page view e impression

Una pagina del quotidiano può contenere tre banner. Mario apre una sola pagina e vede Nike, Adidas e BMW nello stesso sito: non visita tre siti degli inserzionisti. Una page view può produrre tre impression, se tutti gli annunci vengono erogati e conteggiati. Una impression non equivale a una persona, un clic o una visualizzazione effettiva.

Mario → 1 pagina → Nike · Adidas · BMW

Tre utenti × una pagina × tre annunci = 9 impression. Mario apre cinque pagine e Luca tre, con quattro slot ciascuna: 32 impression, assumendo erogazione completa.

**Esercizio pratico — Calcolatore delle impression**

Scenario: 3 utenti × 1 pagina × 3 slot = 9 impression.

**Prova:** Calcola le impression se 8 utenti aprono 5 pagine con 4 slot ciascuna.

<details>
<summary>Soluzione</summary>

160 impression, se tutti gli annunci sono erogati.

</details>

### 1.3 CPM — Cost Per Mille

Prezzo per mille impression. Costo = impression / 1.000 × CPM. A 5 € CPM, una singola impression costa 0,005 €, un milione costa 5.000 €. Il prezzo pagato dall’inserzionista non coincide necessariamente con il ricavo netto del publisher, a causa delle commissioni.

**Esercizio pratico — Costo di acquisto**

Scenario: 1.000.000 impression a 5 € CPM = 5.000 €.

**Prova:** Calcola il costo di 250.000 impression a 4 € CPM.

<details>
<summary>Soluzione</summary>

1.000 €.

</details>

### 1.4 Acquisto tradizionale e automatizzato

Un acquisto tradizionale può richiedere negoziazione manuale, ordini e inserimento delle campagne. Il programmatic automatizza parti del processo; RTB (Real-Time Bidding) permette di decidere per singola opportunità. La pubblicità non è automaticamente personalizzata: può essere contestuale.

### Verifica della lezione 1

**1. Tre utenti aprono una pagina ciascuno, con tre annunci erogati. Quante impression?**

- A. 3
- B. 9
- C. 27

**2. 1.000 impression a 4 € CPM costano?**

- A. 4 €
- B. 4.000 €
- C. 0,004 €

**3. Una impression garantisce che l’annuncio sia stato visto?**

- A. Sì
- B. No

---

<a id="lezione-2"></a>

## Lezione 2 — Ecosistema e attori

Seguire il flusso della richiesta e del denaro.

### 2.1 Gli attori della filiera

| Attore | Responsabilità |
| --- | --- |
| Publisher | Offre inventory |
| Advertiser | Definisce obiettivi e budget |
| SSP — Supply-Side Platform | Gestisce la vendita degli spazi, floor e ottimizzazione dei ricavi |
| DSP — Demand-Side Platform | Valuta e acquista opportunità per gli inserzionisti |
| Ad Exchange | Coordina il mercato e le aste |
| DMP — Data Management Platform | Organizza dati e segmenti di pubblico |
| Trading Desk | Gestisce campagne, strategie e budget |
| Ad Server | Seleziona, eroga e misura annunci secondo la configurazione |

Le funzioni possono essere integrate nella stessa piattaforma: non è obbligatorio avere aziende separate.

### 2.2 Flusso delle richieste

Browser → Publisher / SSP → Exchange ⇄ DSP

DMP → DSP ← Trading Desk ← Advertiser

Il browser richiede un annuncio. La SSP costruisce una richiesta, l’Exchange interroga le DSP, raccoglie offerte e restituisce la creatività selezionata. L’Ad Server può applicare ulteriori priorità. La vittoria non prova l’erogazione.

### 2.3 Flusso economico e commissioni

Il denaro fluisce in direzione opposta alla richiesta: advertiser, piattaforme di acquisto, intermediari, editore. Le commissioni possono essere calcolate in modi diversi. Qui ipotizziamo percentuali applicate in sequenza.

**Esercizio pratico — Commissioni e percorsi commerciali**

Scenario: Su 10.000 €, con commissione sequenziale del 15%, uno, due e tre intermediari lasciano rispettivamente 8.500 €, 7.225 € e 6.141,25 €.

**Prova:** Ricalcola per due intermediari al 10%.

<details>
<summary>Soluzione</summary>

8.100 €, assumendo commissioni applicate in sequenza.

</details>

### Verifica della lezione 2

**1. Chi rappresenta principalmente la domanda?**

- A. SSP
- B. DSP
- C. DMP

**2. Chi gestisce il floor del publisher?**

- A. SSP
- B. DMP
- C. Advertiser

**3. Chi organizza segmenti di pubblico?**

- A. Ad Exchange
- B. DMP
- C. Ad Server

---

<a id="lezione-3"></a>

## Lezione 3 — Real-Time Bidding e OpenRTB

Capire una singola asta, le offerte, il prezzo finale e i timeout.

### 3.1 RTB e OpenRTB

RTB (Real-Time Bidding) è il meccanismo di asta in tempo reale. OpenRTB è uno standard per scambiare informazioni tra piattaforme, tipicamente tramite HTTP e JSON. Una Bid Request descrive l’opportunità; una Bid Response contiene le offerte. HTTP 204 può indicare No Bid.

```json
{"id":"req-123","tmax":100,"at":1,"cur":["EUR"],"imp":[{"id":"1","banner":{"w":300,"h":250},"bidfloor":1.5,"bidfloorcur":"EUR"}],"site":{"domain":"gazzetta.local"},"user":{"id":"u-001"}}
```

```json
{"id":"req-123","seatbid":[{"seat":"alfa","bid":[{"id":"bid-1","impid":"1","price":4,"cid":"cmp-running","adm":"<div>Annuncio</div>"}]}],"cur":"EUR"}
```

`id` identifica la richiesta, `imp` le opportunità, `tmax` la scadenza, `at` il tipo di asta, `bidfloor` il minimo, `impid` collega offerta e slot, `price` è espresso in CPM. Esempi abbreviati.

### 3.2 First Price e Second Price: una sola asta

**First Price**: vince l’offerta valida più alta e paga il proprio prezzo. **Second Price**: vince sempre l’offerta valida più alta, ma paga il secondo prezzo più alto, secondo le regole del mercato. Non esiste un secondo turno di offerte. Un incremento è facoltativo e stabilito dal mercato, non dagli inserzionisti.

Nike 6 €, Puma 5 €, Adidas 4 €, BMW 2 €: Nike vince. First Price = 6 €, Second Price con incremento ipotetico di 0,05 € = 5,05 €, non 2,05 €. Il prezzo non deve superare l’offerta vincente. Nel laboratorio, se c’è una sola offerta valida, si applica floor + 0,01 €, limitato all’offerta.

**Esercizio pratico — Motore d’asta**

Scenario: Nike 6 €, Puma 5 €, Adidas 4 €, BMW 2 €, floor 1,50 €: Nike vince. First Price 6 €; Second Price con incremento 0,05 €: 5,05 €.

**Prova:** Porta il floor a 5,50 € e mantieni il secondo prezzo.

<details>
<summary>Soluzione</summary>

Rimane solo Nike; con la regola ipotetica floor + incremento paga 5,55 € CPM.

</details>

### 3.3 Perché il Second Price? Perché il First Price?

In un modello teorico a valori privati, asta al secondo prezzo senza complicazioni, offrire il proprio valore è una strategia dominante. Riduce la necessità di indovinare le offerte degli altri. A offerte fisse il ricavo del venditore è inferiore o uguale al primo prezzo, ma le offerte cambiano in risposta alle regole. Non è quindi garantito che un modello produca ricavi maggiori. Storicamente molte aste display usavano il secondo prezzo; la diffusione di aste concatenate e header bidding ha favorito il primo prezzo.

**Bid shading**: nel primo prezzo la DSP prova a offrire meno del proprio valore stimato, bilanciando risparmio e probabilità di vittoria.

### 3.4 Timeout e notifiche

Con tmax 100 ms, Nike risponde in 20 ms, Adidas in 45 ms, BMW in 150 ms. BMW è esclusa anche se offre 8 €. Il floor esclude offerte insufficienti; timeout, errori e No Bid sono esiti differenti. `nurl` è una win notice; `burl` una billing notice; `lurl` una loss notice quando supportata. Una vittoria non è necessariamente una impression fatturabile.

**Esercizio pratico — Asta concorrente e timeout**

Scenario: Alfa 4 € in 20 ms, Beta 3 € in 45 ms, Lenta 8 € in 150 ms. tmax 100 ms: Alfa vince; secondo prezzo 3,01 € con incremento 0,01 €.

**Prova:** Riduci il ritardo della DSP Lenta a 5 ms.

<details>
<summary>Soluzione</summary>

Lenta vince; paga 4,01 € in Second Price oppure 8 € in First Price, a offerte fisse. La raccolta dura idealmente 45 ms.

</details>

### Verifica della lezione 3

**1. Nike 6, Puma 5, Adidas 4, BMW 2. Second Price + 0,05?**

- A. 2,05 €
- B. 5,05 €
- C. 6 €

**2. Second Price significa una seconda asta?**

- A. Sì
- B. No

**3. Una DSP offre 8 € ma arriva oltre il timeout. Vince?**

- A. Sì
- B. No

---

<a id="lezione-4"></a>

## Lezione 4 — Modalità di acquisto e Header Bidding

Distinguere accordi commerciali e competizione tra piattaforme.

### 4.1 Le quattro modalità di acquisto

| Modalità | Asta | Prezzo | Volume garantito |
| --- | --- | --- | --- |
| Open Market | Aperta agli ammessi | Variabile | No |
| PMP — Private Marketplace (asta privata) | Su invito | Variabile | No |
| Preferred Deal | No | Concordato | No |
| Programmatic Guaranteed | No | Concordato | Sì |

Nel Preferred Deal Nike può acquistare al prezzo concordato ma non è obbligata a farlo. Nel Guaranteed si impegna secondo il contratto: 1 milione di impression a 6 € CPM = 6.000 €. PMP qui indica un’asta privata; in altri contesti il termine può indicare più tipi di deal privati.

**Esercizio pratico — Programmatic Guaranteed**

Scenario: 1 milione di impression a 6 € CPM in 30 giorni: 6.000 €, circa 33.333 impression/giorno.

**Prova:** Calcola 2 milioni di impression a 4 € CPM in 20 giorni.

<details>
<summary>Soluzione</summary>

8.000 € e 100.000 impression/giorno in media.

</details>

### 4.2 Deal ID

Identifica un accordo commerciale. La SSP può inviare le condizioni del deal nella Bid Request; la DSP risponde indicando il deal scelto.

```json
{"imp":[{"id":"1","pmp":{"private_auction":1,"deals":[{"id":"DEAL-003","bidfloor":4,"bidfloorcur":"EUR","at":1}]}}]}
```

```json
{"seatbid":[{"bid":[{"impid":"1","price":6,"dealid":"DEAL-003"}]}]}
```

### 4.3 Waterfall e Header Bidding

Waterfall: interroga le fonti secondo priorità, fermandosi quando una accetta. Header Bidding: coordina più fonti di domanda in parallelo, prima della decisione finale dell’Ad Server. Esempio: SSP A offre 2 €, B 4 €, C 6 €; la cascata può fermarsi a 2 €, mentre il confronto parallelo può far emergere 6 €.

**Esercizio pratico — Waterfall e Header Bidding**

Scenario: SSP A 2 € in 30 ms, B 4 € in 50 ms, C 6 € in 80 ms, floor 1,50 €, timeout 100 ms. Waterfall: A; Header Bidding: C.

**Prova:** Porta il tempo C a 150 ms.

<details>
<summary>Soluzione</summary>

Header Bidding: B a 4 €; Waterfall: A a 2 €.

</details>

Client-side: Prebid.js coordina le richieste nel browser. Server-side: Prebid Server sposta la coordinazione su un server. Esistono configurazioni ibride. Più partner non garantiscono maggiori ricavi; contano latenza, commissioni e priorità contrattuali.

### 4.4 Perché Header Bidding ha favorito il First Price

Una singola opportunità può essere proposta a più SSP/Exchange, ciascuno con una propria asta interna. Non è la Second Price a creare più aste. Esempio: A riceve 10 e 2 €, B riceve 7 e 6 €, C riceve 5 e 4 €. Al secondo prezzo, senza incremento, restituiscono 2, 6 e 4 €: vince B. Al primo prezzo, a offerte invariate, restituiscono 10, 7 e 5 €: vince A.

**Esercizio pratico — Aste interne a più SSP**

Scenario: A riceve 10/2 €, B 7/6 €, C 5/4 €. Second Price senza incremento: B restituisce 6 € e vince il confronto. First Price: A restituisce 10 €.

**Prova:** Quante aste interne e quante opportunità finali ci sono?

<details>
<summary>Soluzione</summary>

Tre aste interne, una sola opportunità finale. Il tipo di prezzo non determina il numero di aste.

</details>

Questo confronto è ipotetico: le DSP possono cambiare le offerte, e l’Ad Server può scegliere altri accordi o campagne garantite. RTB fa competere acquirenti; Header Bidding coordina fonti di domanda.

### Verifica della lezione 4

**1. Quale accordo ha prezzo fisso ma non volume garantito?**

- A. Preferred Deal
- B. Guaranteed
- C. Open Market

**2. Quattro SSP eseguono ciascuna un’asta Second Price. Quante aste interne?**

- A. 2
- B. 4
- C. 8

**3. Header Bidding garantisce la vittoria finale?**

- A. Sì
- B. No

---

<a id="lezione-5"></a>

## Lezione 5 — Dati e targeting

Comprendere come una DSP decide quanto vale una opportunità.

### 5.1 First, Second e Third-party Data

First-party: dati raccolti direttamente, come acquisti Nike. Second-party: dati di prima parte di un partner resi disponibili tramite accordo, come segmenti di lettori. Third-party: dati aggregati o forniti da soggetti esterni. La provenienza non garantisce liceità, precisione o qualità.

### 5.2 Cookie e Cookie Syncing

HTTP è stateless. Un cookie può contenere un identificativo del browser, ad esempio `Set-Cookie: visitor_id=u-001`. Il browser lo invia nelle richieste compatibili con le regole del dominio. First-party cookie: contesto del sito visitato. Third-party cookie: risorsa di un altro sito, storicamente utile per riconoscimento cross-site, oggi soggetta a limitazioni tecniche e privacy. Non confondere cookie e provenienza dei dati.

Cookie Syncing associa identificativi differenti: SSP `ssp-123` ↔ DSP `dsp-789`. Non esiste necessariamente un ID universale. Un identificativo del browser non è automaticamente una persona né un dato anonimo.

```json
{"user":{"id":"ssp-123","buyeruid":"dsp-789"}}
```

### 5.3 DMP e CDP

La DMP raccoglie, normalizza e segmenta eventi per finalità pubblicitarie. La CDP (Customer Data Platform) unifica soprattutto dati proprietari dei clienti per marketing, CRM (Customer Relationship Management) e advertising. I confini possono sovrapporsi.

**Esercizio pratico — Segmentazione DMP**

Scenario: Regola ipotetica: 12 punti per evento, massimo 100, attivazione da 60. Otto eventi running = 96; quattro fitness = 48; uno motori = 12.

**Prova:** Aumenta fitness a 5 eventi.

<details>
<summary>Soluzione</summary>

Fitness raggiunge 60 e viene attivato.

</details>

### 5.4 Tipologie di targeting

Contestuale: argomento della pagina. Comportamentale: interazioni precedenti utilizzabili. Geografico: posizione disponibile. Demografico: caratteristiche dichiarate o stimate. Retargeting: raggiunge persone che hanno già interagito con il brand. Lookalike: cerca nuovi profili simili a un pubblico iniziale (seed audience).

Un utente può rifiutare il tracking e ricevere comunque pubblicità contestuale. Il dato «running» può essere già presente nella tabella `articles` del publisher prima della visita. Non è necessario registrare gli interessi del lettore.

**Esercizio pratico — Targeting e consenso**

Scenario: Utente appassionato di running, articolo auto. Con targeting comportamentale autorizzato può ricevere Nike; con targeting puramente contestuale può ricevere BMW.

**Prova:** Se rifiuta il tracking e apre una ricetta, quale annuncio è pertinente?

<details>
<summary>Soluzione</summary>

Ad esempio Barilla, basandosi sul contenuto della pagina, senza profilare il lettore.

</details>

```json
{"site":{"domain":"gazzetta.local","content":{"title":"Come prepararsi alla maratona","keywords":"running,maratona"}}}
```

Il JSON è abbreviato: non contiene profilo utente. Anche eventuali IP, log e misurazione devono rispettare le regole applicabili.

### 5.5 Dai dati all’offerta

Un modello semplificato: CPM teorico = probabilità di conversione per impression × CPA target × 1.000. Con probabilità 0,1% e CPA target 30 €: 30 € CPM. La DSP può applicare un limite massimo, bid shading e floor. Un modello ML (Machine Learning) distingue training e inference; il laboratorio usa invece regole deterministiche.

**Esercizio pratico — Motore di offerta DSP**

Scenario: Probabilità conversione 0,1%, CPA target 30 €: CPM teorico 30 €. Limite 20 €, shading 25%: offerta 15 €.

**Prova:** Imposta floor 16 €.

<details>
<summary>Soluzione</summary>

No Bid: 15 € è sotto floor.

</details>

### 5.6 Frequency Cap e privacy

Frequency Capping limita il numero di esposizioni per identificativo in una finestra temporale. CMP (Consent Management Platform) raccoglie preferenze privacy; rifiutare tracking opzionale non significa rifiutare ogni pubblicità. In Italia gli strumenti di tracciamento pubblicitario non necessari richiedono normalmente consenso preventivo. Il GDPR e le regole ePrivacy si applicano secondo finalità e contesto. Le strategie senza cookie includono contesto, first-party data, misurazione aggregata e Data Clean Room; nessuna garantisce conformità da sola.

**Esercizio pratico — Frequency Capping**

Scenario: Limite 3 impression al giorno, 3 già registrate: No Bid.

**Prova:** Se ne sono registrate soltanto 2?

<details>
<summary>Soluzione</summary>

Rimane una esposizione disponibile, salvo altri vincoli.

</details>

### Verifica della lezione 5

**1. Nike usa dati raccolti direttamente dai clienti. Quali?**

- A. First-party
- B. Second-party
- C. Third-party

**2. Rifiuto tracking. Un articolo di maratona mostra Nike basandosi sul titolo. Possibile?**

- A. Sì
- B. No

**3. Pubblico simile ai migliori clienti?**

- A. Retargeting
- B. Lookalike
- C. Cookie Syncing

**4. CPA target 20 €, probabilità 0,1%. CPM teorico?**

- A. 2 €
- B. 20 €
- C. 200 €

---

<a id="lezione-6"></a>

## Lezione 6 — KPI, performance e misurazione

Calcolare costi, risultati e valore incrementale.

### 6.1 KPI — Key Performance Indicator

Indicatore Chiave di Prestazione. Tutti i KPI sono metriche, ma non tutte le metriche sono KPI: dipende dall’obiettivo. Una campagna di vendite privilegia CPA e ROAS; una di notorietà può privilegiare reach e viewability. Il funnel illustrativo Nike: spesa 10.000 €, 2 milioni di impression, 20.000 clic, 500 acquisti a 120 €, ricavi attribuiti 60.000 €.

| KPI | Formula | Esempio |
| --- | --- | --- |
| CPM — Cost Per Mille | Spesa / impression × 1.000 | 5 € |
| eCPM — Effective CPM (publisher) | Ricavo / impression × 1.000 | dipende dal ricavo |
| CTR — Click Through Rate | Clic / impression × 100 | 1% |
| CPC — Cost Per Click | Spesa / clic | 0,50 € |
| CVR — Conversion Rate | Conversioni post-click / clic × 100 | 2,5% |
| CPA — Cost Per Acquisition | Spesa / acquisizioni | 20 € |
| CPL — Cost Per Lead | Spesa / lead | 50 € per 200 lead a 10.000 € |
| ROAS — Return On Advertising Spend | Ricavi attribuiti / spesa | 6× (600%) |
| Fill Rate | Opportunità riempite / opportunità × 100 | 90% |

**Esercizio pratico — Dashboard della campagna**

Scenario: Budget 10.000 €, CPM 5 €, CTR 1%, CVR 2,5%, valore acquisto 120 €, margine 50%: 2 milioni di impression, 20.000 clic, 500 acquisti, ricavi 60.000 €, CPC 0,50 €, CPA 20 €, ROAS 6×.

**Prova:** Raddoppia il CPM a 10 €, a parità di altri parametri.

<details>
<summary>Soluzione</summary>

1 milione di impression, 10.000 clic, 250 acquisti, ricavi 30.000 €, CPC 1 €, CPA 40 €, ROAS 3×. Margine residuo 5.000 € assumendo ricavi incrementali.

</details>

### 6.2 ROAS non equivale a profitto

Ricavi 60.000 €, margine prima della pubblicità 50% = 30.000 €. Sottraendo 10.000 € di pubblicità restano 20.000 €, assumendo ricavi incrementali e costi già inclusi. ROAS di pareggio = 1 / margine espresso come frazione. Un CPM più alto può essere vantaggioso se migliora CTR o CVR.

### 6.3 Viewability e Measurability

Una impression erogata può essere fuori dallo schermo. Criteri ordinari IAB/MRC: display almeno 50% dei pixel per 1 secondo consecutivo; video almeno 50% per 2 secondi consecutivi di riproduzione. Esistono eccezioni specifiche. Viewable non significa osservato realmente.

2.000.000 impression totali, 1.800.000 misurabili, 1.350.000 viewable: measurability = 90%; viewability = 75% (denominatore: misurabili). vCPM (viewable CPM) = spesa / viewable × 1.000 = 7,41 €. Publisher A: 4 € CPM e 40% viewable → vCPM 10 €; B: 6 € e 80% → 7,50 €, con misurabilità 100%.

**Esercizio pratico — Viewability**

Scenario: 60% dei pixel per 1,5 s: display ordinario viewable; video ordinario non viewable.

**Prova:** Cosa succede con 40% dei pixel per 3 s?

<details>
<summary>Soluzione</summary>

Non viewable secondo entrambi i criteri ordinari.

</details>

### 6.4 Attribuzione e incrementalità

Mario vede display, clicca social e poi search, acquista a 120 €. First Touch attribuisce tutto al primo contatto; Last Touch all’ultimo; Linear divide 40 € ciascuno; Position Based 48/24/48 €. Post-click e post-view associano conversioni entro una finestra temporale. Associazione non significa causalità.

**Esercizio pratico — Attribuzione**

Scenario: Conversione da 120 € con touchpoint display, social e search. First touch: 120/0/0; last touch: 0/0/120; linear: 40/40/40; position based: 48/24/48.

**Prova:** Quale modello dimostra che la pubblicità ha causato la vendita?

<details>
<summary>Soluzione</summary>

Nessuno di questi da solo: occorre una valutazione causale, per esempio un esperimento di incrementalità.

</details>

Esperimento randomizzato: 10.000 utenti per gruppo; 500 acquisti con campagna e 400 senza. Conversioni incrementali stimate = 100; lift relativo = 25%, differenza assoluta = 1 punto percentuale. CPA attribuito 20 €, incrementale 100 €; ROAS 6× contro 1,2×. Con margine 50% il risultato incrementale è −4.000 €. Occorre valutare significatività e disegno sperimentale.

**Esercizio pratico — Incrementalità**

Scenario: Gruppi uguali: 500 acquisti con campagna e 400 senza. Incrementali stimati 100; lift 25%; spesa 10.000 €, CPA incrementale 100 €, ROAS incrementale 1,2× a 120 € per acquisto.

**Prova:** Se il controllo ottiene 450 acquisti?

<details>
<summary>Soluzione</summary>

50 acquisti incrementali, lift 11,11%, CPA incrementale 200 €, ROAS incrementale 0,6×.

</details>

### 6.5 Pacing e Yield Optimization

Pacing controlla la distribuzione temporale della spesa; Frequency Cap limita esposizioni. Overpacing: si spende troppo velocemente; underpacing: troppo lentamente. Yield Optimization cerca il miglior equilibrio tra CPM e Fill Rate: floor più elevati possono aumentare il prezzo medio ma ridurre le vendite.

**Esercizio pratico — Pacing lineare**

Scenario: Budget 10.000 € in 30 giorni, giorno 15: spesa attesa 5.000 €. Se spesi 7.000 €, restano 3.000 €, cioè 200 €/giorno.

**Prova:** Se al giorno 15 sono stati spesi 3.000 €?

<details>
<summary>Soluzione</summary>

Underpacing; residuo 7.000 €, circa 466,67 €/giorno.

</details>

**Esercizio pratico — Ricavi del publisher**

Scenario: 3 milioni di opportunità, fill 90%, CPM medio 2 €: 2,7 milioni vendute, ricavo 5.400 €.

**Prova:** Con fill 50% e CPM 4 €?

<details>
<summary>Soluzione</summary>

1,5 milioni vendute e ricavo 6.000 €. Il fill più alto non garantisce il ricavo maggiore.

</details>

### 6.6 Eventi e aggregazione

Win, impression, viewability, click e conversione sono eventi diversi. Un sistema li raccoglie e aggrega, evitando duplicati. I KPI globali si calcolano sulle somme, non sulla media semplice dei KPI giornalieri.

```sql
SELECT campaign_id, SUM(spend)*1000/NULLIF(SUM(impressions),0) AS cpm, SUM(clicks)*100.0/NULLIF(SUM(impressions),0) AS ctr, SUM(spend)/NULLIF(SUM(conversions),0) AS cpa FROM campaign_daily_stats GROUP BY campaign_id;
```

### Verifica della lezione 6

**1. 1.000 € / 200.000 impression: CPM?**

- A. 0,50 €
- B. 5 €
- C. 50 €

**2. 60.000 viewable, 80.000 misurabili, 100.000 totali: viewability?**

- A. 60%
- B. 75%
- C. 80%

**3. ROAS 600% garantisce profitto?**

- A. Sì
- B. No

**4. 500 acquisti con pubblicità, 400 senza, gruppi uguali: incremento?**

- A. 100
- B. 400
- C. 500

**5. Quale meccanismo distribuisce il budget nel tempo?**

- A. Pacing
- B. Frequency Cap
- C. Cookie Syncing

---

<a id="lezione-7"></a>

## Lezione 7 — Qualità, privacy e Supply Chain

Verificare traffico, autorizzazioni e contesto.

### 7.1 Ad Fraud e Invalid Traffic

Ad Fraud è manipolazione intenzionale; IVT (Invalid Traffic) non è sempre frode. GIVT (General Invalid Traffic) comprende traffico identificabile tramite controlli standard, come crawler conosciuti. SIVT (Sophisticated Invalid Traffic) richiede rilevamento avanzato. Bot traffic, ad stacking, pixel stuffing, domain spoofing e click fraud sono esempi di problemi di qualità. Con 1 milione di impression a 5 € CPM e 30% non valide fatturate, 1.500 € sono sprecati; costo effettivo per mille valide = 7,14 €.

**Esercizio pratico — Impatto traffico non valido**

Scenario: Budget 10.000 €, CPM 5 €, IVT 30%: 2 milioni acquistate, 1,4 milioni valide, 3.000 € sprecati, CPM valido 7,14 €.

**Prova:** Porta IVT al 50%.

<details>
<summary>Soluzione</summary>

1 milione valida, 5.000 € sprecati e CPM valido 10 €, senza rimborsi.

</details>

### 7.2 Brand Safety e Brand Suitability

Brand Safety evita contesti dannosi; Brand Suitability seleziona contesti coerenti con il marchio. Pre-bid verification valuta il rischio prima dell’offerta; post-bid verifica ciò che è stato erogato. Esempi di fornitori: Integral Ad Science (IAS), DoubleVerify (DV), HUMAN Security. Nessun controllo garantisce da solo l’assenza di frode.

### 7.3 ads.txt, app-ads.txt, sellers.json e schain

IAB Tech Lab (Interactive Advertising Bureau Technology Laboratory) sviluppa standard complementari. **ads.txt** (Authorized Digital Sellers) è pubblicato dal publisher: chi è autorizzato a vendere? **app-ads.txt** è l’estensione per app. **sellers.json** è pubblicato dal sistema pubblicitario: chi si trova dietro gli account? **schain** (SupplyChain Object) è trasmesso nella Bid Request: quali nodi commerciali hanno partecipato?

```
ssp-a.example, pub-123, DIRECT
exchange-c.example, seller-789, RESELLER
```

DIRECT significa controllo diretto dell’account; RESELLER indica rivendita autorizzata, non frode. sellers.json può dichiarare PUBLISHER, INTERMEDIARY o BOTH.

```json
{"sellers":[{"seller_id":"pub-123","seller_type":"PUBLISHER","name":"Quotidiano Sportivo","domain":"gazzetta.local"}]}
```

```json
{"source":{"schain":{"ver":"1.0","complete":1,"nodes":[{"asi":"ssp-a.example","sid":"pub-123","hp":1},{"asi":"exchange-b.example","sid":"ssp-456","hp":1}]}}}
```

In integrazioni OpenRTB 2.5 si trova anche `source.ext.schain`. `complete:1` è una dichiarazione, non certificazione. ASI = Advertising System Identifier; SID = Seller Identifier; hp riguarda il flusso dei pagamenti.

**Esercizio pratico — Validazione della filiera**

Scenario: Politica restrittiva: autorizzazione ads.txt, identità sellers.json, catena completa e nodi verificati. Tutti positivi: richiesta ammessa ai controlli successivi.

**Prova:** Un nodo non è verificabile: che cosa fa questa politica?

<details>
<summary>Soluzione</summary>

No Bid. La politica è ipotetica; superare i controlli non certifica traffico autentico.

</details>

### 7.4 SPO — Supply Path Optimization

Se la stessa opportunità è accessibile tramite più percorsi, la DSP può scegliere il più efficiente in termini di prezzo, qualità, trasparenza, latenza e affidabilità. Un percorso più corto non è sempre migliore: un intermediario può apportare servizi utili. I file pubblici vanno raccolti e validati periodicamente, non scaricati per ogni asta: durante RTB si consulta una cache.

**Esercizio pratico — Commissioni e percorsi commerciali**

Scenario: Su 10.000 €, con commissione sequenziale del 15%, uno, due e tre intermediari lasciano rispettivamente 8.500 €, 7.225 € e 6.141,25 €.

**Prova:** Ricalcola per due intermediari al 10%.

<details>
<summary>Soluzione</summary>

8.100 €, assumendo commissioni applicate in sequenza.

</details>

### 7.5 GDPR, CMP, TCF e GPP

GDPR = General Data Protection Regulation. CMP = Consent Management Platform. TCF = Transparency and Consent Framework; TC String = Transparency and Consent String. GPP = Global Privacy Protocol. Trasmettono preferenze e segnali privacy, ma non garantiscono conformità. Un ID pseudonimo può essere dato personale. Il rifiuto del tracking opzionale deve essere rispettato; la pubblicità contestuale pura può funzionare senza quel tracking, nel rispetto delle altre condizioni.

Controlli DSP ipotetici: compatibilità privacy → autorizzazione seller → supply chain → brand safety → rischio IVT → targeting e budget → prezzo e floor → Bid o No Bid.

### 7.6 Best practice programmatiche e richieste duplicate

Nel settembre 2026 il Programmatic Governance Council di IAB Tech Lab ha messo in consultazione pubblica una bozza di **Programmatic Best Practices** (pratiche volontarie, non ancora una versione finale all’11 dicembre 2026). L’idea: ogni richiesta dovrebbe corrispondere a una persona o a un pubblico reale, a un dispositivo attestato e a una filiera nota. Sette punti: standard aggiornati (OpenRTB, ads.txt, sellers.json); `schain` in ogni richiesta; niente bid caching oltre la scadenza (`imp.exp`, `bid.exp`) né su opportunità diverse; un id (GPID o `tagid`) per ogni spazio reale; ad refresh dichiarato con l’oggetto `Refresh`; niente richieste duplicate inutili; niente id alterati né ID bridging non dichiarato.

Il tema centrale è la **duplicazione**: la stessa opportunità che arriva più volte allo stesso compratore. **Variazione** se arriva per percorsi diversi o con contenuti diversi; **replica** se le copie sono identiche (da non fare). Si riconosce da `source.tid`, che nessun intermediario deve cambiare.

Nel laboratorio ogni DSP la misura (`/stats` → `duplicazione`). 300 richieste, seme 42: in header bidding 2054 richieste alle DSP per 302 opportunità, ricavo editore 0,6717 €; in waterfall 1030 richieste e 0,4418 €, con le stesse 256 vendite. È variazione, prezzo della concorrenza fra percorsi; le repliche sono 0. Le best practice chiedono che ogni percorso abbia un valore e che la duplicazione resti osservabile.

Fonte: [IAB Tech Lab, Programmatic Standard Practices](https://iabtechlab.com/standards/supply-chain-foundations/programmatic-standard-practices/). Dettagli e confronto col laboratorio: `docs/12-best-practice-programmatiche.md`.

### Verifica della lezione 7

**1. Tutto IVT è frode intenzionale?**

- A. Sì
- B. No

**2. Chi pubblica ads.txt?**

- A. Publisher
- B. DSP
- C. Browser

**3. Chi pubblica sellers.json?**

- A. Publisher necessariamente
- B. Sistema pubblicitario
- C. Utente

**4. Quale oggetto descrive il percorso della singola opportunità?**

- A. schain
- B. Cookie
- C. CMP

**5. RESELLER significa frode?**

- A. Sì
- B. No

---

<a id="lezione-8"></a>

## Lezione 8 — Architettura software e Go

Collegare la latenza alle regole economiche e al codice reale.

### 8.1 Concorrenza, parallelismo e goroutine

La concorrenza gestisce più operazioni nello stesso intervallo; il parallelismo le esegue materialmente nello stesso istante. Tre DSP con 20, 45 e 80 ms richiedono 145 ms sequenziali o idealmente 80 ms concorrenti. Go usa goroutine leggere, ma non gratuite, gestite dal runtime.

**Esercizio pratico — Asta concorrente e timeout**

Scenario: Alfa 4 € in 20 ms, Beta 3 € in 45 ms, Lenta 8 € in 150 ms. tmax 100 ms: Alfa vince; secondo prezzo 3,01 € con incremento 0,01 €.

**Prova:** Riduci il ritardo della DSP Lenta a 5 ms.

<details>
<summary>Soluzione</summary>

Lenta vince; paga 4,01 € in Second Price oppure 8 € in First Price, a offerte fisse. La raccolta dura idealmente 45 ms.

</details>

```go
ctx, cancel := context.WithTimeout(parent, tmax)
defer cancel()
ch := make(chan answer, len(bidders))
for _, b := range bidders {
    go func(b Bidder) {
        c, err := b.Bid(ctx)
        ch <- answer{b.Seat(), c, err, time.Since(start)}
    }(b)
}
```

Il channel bufferizzato accoglie un risultato per DSP anche se il ricevente termina prima. `select` attende una risposta o `ctx.Done()`. La cancellazione è cooperativa; non termina magicamente le goroutine. Nel lab il budget di raccolta è tmax − 10 ms (100 → 90 ms).

### 8.2 Collect e Resolve

`Collect()` raccoglie offerte concorrenti; `Resolve()` filtra prezzi non positivi o sotto floor, ordina per prezzo decrescente e a parità per seat alfabetico. Il vincitore è valid[0]. Il First Price paga la propria offerta; nel Second Price il prezzo è min(offerta vincente, base + 0,01), dove base è la seconda offerta valida oppure il floor se unico offerente. Il prezzo viene arrotondato a due decimali.

```go
if at == FirstPrice {
    res.ClearingPrice = round2(valid[0].Price)
    return res
}
base := floor
if len(valid) > 1 { base = valid[1].Price }
res.ClearingPrice = round2(math.Min(base+increment, valid[0].Price))
```

Fonte: [auction.go](https://github.com/wilsonmetup/programmatic-advertising-explained/blob/main/lab/internal/auction/auction.go).

### 8.3 DSP: algoritmo realmente implementato

Il lab calcola il prezzo come BaseCPM × (1 + 0,35 × segmenti corrispondenti + 0,20 × categorie corrispondenti), limitato a MaxCPM; nel primo prezzo moltiplica per 0,85. Verifica formato, targeting, floor e budget. Non usa ML. Se una campagna richiede segmenti e non c’è alcuna corrispondenza né di pubblico né di contesto, restituisce zero.

**Esercizio pratico — Formula reale della campagna Corri Veloce**

Scenario: Base 2,20 €, 2 segmenti e 1 categoria: 2,20 × (1 + 0,35×2 + 0,20) = 4,18 €. First Price con shading 15%: 3,55 €.

**Prova:** Nessun segmento, una categoria, floor 3 €.

<details>
<summary>Soluzione</summary>

Prezzo 2,64 € in Second Price: No Bid perché sotto floor.

</details>

### 8.4 HTTP, mutex e consistenza

Il client HTTP condiviso riutilizza connessioni TCP (Transmission Control Protocol): MaxIdleConns 512, MaxIdleConnsPerHost 128, IdleConnTimeout 90 s. I limiti riguardano connessioni inattive, non tutte quelle contemporanee. Una race condition può perdere aggiornamenti: due goroutine leggono spesa 10 €, aggiungono 2 e 3 €, e scrivono 12 e 13 € invece di 15 €. Mutex (Mutual Exclusion) protegge l’accesso; RWMutex consente più lettori o uno scrittore. Non garantisce consistenza distribuita: nel lab le DSP riallineano le campagne ogni secondo e possono sforare il budget.

### 8.5 QPS, percentili e Garbage Collector

QPS = Queries Per Second. 10.000 aste/s × 5 DSP = 50.000 chiamate/s; con durata media 50 ms circa 500 aste contemporanee in condizioni stabili. p50 è mediana, p95 e p99 misurano la coda della distribuzione: p99 80 ms significa circa 99% entro 80 ms. GC = Garbage Collector; libera memoria inutilizzata, ma ha costi. Misurare allocazioni, contesa, rete, errori e saturazione con benchmark, pprof e race detector.

**Esercizio pratico — Dimensionamento teorico**

Scenario: 10.000 aste/s × 5 DSP = 50.000 chiamate DSP/s. Durata media 50 ms: circa 500 aste contemporanee.

**Prova:** 20.000 aste/s, 3 DSP, durata media 80 ms?

<details>
<summary>Soluzione</summary>

60.000 chiamate DSP/s e circa 1.600 aste contemporanee, a regime stabile.

</details>

### 8.6 Ledger asincrono

Il registro MySQL è fuori dal percorso critico: coda in memoria da 20.000 aste, scrittura a lotti di 200 o ogni 250 ms, fino a 5 tentativi. Se la coda è piena il record viene scartato e contato. Protegge la latenza, ma può perdere transazioni: in produzione serve persistenza e riconciliazione affidabile. Lo stesso schema porta aste, decisioni ed eventi su Redpanda, il bus degli eventi del lab (sezione 9.9).

Exchange → Risposta SSP  
Exchange → Coda → Writer → MySQL

### 8.7 Mobile, video, native, CTV, audio e DOOH

Display: banner; mobile web e app: formati, SDK (Software Development Kit) e permessi specifici; native: pubblicità integrata ma riconoscibile. CTV (Connected Television) può avere più spettatori per dispositivo; gli ad pod richiedono gestione della durata e separazione degli inserzionisti. Audio: distinguere download, avvio e ascolto. DOOH (Digital Out Of Home): schermi fisici e contatti stimati, non equivalenti alle impression web.

VAST (Video Ad Serving Template) descrive media ed eventi al player, in XML; OpenRTB regola la compravendita in JSON. SSAI (Server-Side Ad Insertion) inserisce annunci nel flusso sul server, senza provare che siano stati visti. Codec, wrapper e timeout possono impedire il rendering.

### Verifica della lezione 8

**1. 20,45,80 ms in parallelo: tempo ideale?**

- A. 145 ms
- B. 80 ms
- C. 20 ms

**2. Quale funzione determina il vincitore?**

- A. Collect
- B. Resolve

**3. tmax 100 ms nel lab: raccolta?**

- A. 90 ms
- B. 100 ms

**4. Unica offerta 4 €, floor 1,20 €: Second Price nel lab?**

- A. 4 €
- B. 1,21 €

**5. VAST sostituisce OpenRTB?**

- A. Sì
- B. No

---

<a id="lezione-9"></a>

## Lezione 9 — Laboratorio pratico

Avviare il repository, osservare le aste e sperimentare con i servizi.

### 9.1 Architettura e avvio

Il repository [wilsonmetup/programmatic-advertising-explained](https://github.com/wilsonmetup/programmatic-advertising-explained) usa Next.js per Gazzetta Locale, Go per ad server, tre SSP, tre Exchange, DSP Alfa/Beta/Lenta, DMP e Trading Desk, Laravel per dashboard, MySQL per registro e nginx come ingresso HTTP. Docker Compose collega i servizi. Ritardi artificiali: Alfa 3 ms, Beta 8 ms, Lenta 150 ms.

```bash
git clone https://github.com/wilsonmetup/programmatic-advertising-explained.git
cd programmatic-advertising-explained/lab
cp .env.example .env
# configura password e APP_KEY (base64: + 32 byte casuali)
openssl rand -base64 32
docker compose up -d --build
docker compose ps
```

Prima dell’avvio configura .env: MYSQL\_PASSWORD, MYSQL\_ROOT\_PASSWORD, APP\_KEY, DASHBOARD\_USER, DASHBOARD\_PASSWORD. Non pubblicare credenziali. Aggiungi al file hosts (Linux/macOS /etc/hosts, Windows System32/drivers/etc/hosts) questi domini:

```
127.0.0.1 gazzetta.local
::1 gazzetta.local
127.0.0.1 programmaticadvertising.dashboard.local
::1 programmaticadvertising.dashboard.local
```

Apri i due domini HTTP. Porte locali: ad server 8082, exchange-a 8080, exchange-b 8083, exchange-c 8084, ssp-a 8081 (ssp-b, ssp-c e la contraffatta ssp-x solo nella rete Docker), DMP 8085, Trading Desk 8086, MySQL 3307, Redpanda 9092 (Kafka) e 8088 (HTTP proxy), antifrode 8089, ClickHouse 8123. Se cambi password MySQL dopo la creazione del volume, aggiorna anche l’account nel DB; non cancellare il volume se vuoi conservare dati.

### 9.2 Percorso di una richiesta

AdSlot.tsx → nginx → ad server → 3 SSP → 3 Exchange ⇄ DSP

Il browser chiama `/ads/ad?site=gazzetta.local&slot=box&user=u-001&section=calcio`, con `consent=0` se il lettore rifiuta il banner. nginx la gira all’**ad server** dell’editore, un wrapper di header bidding lato server (come Prebid Server): interroga ssp-a, ssp-b e ssp-c in parallelo entro 160 ms (`HB_TIMEOUT_MS`). Ogni SSP costruisce la sua bid request OpenRTB (floor, deal, `source.tid` comune, primo nodo di `schain`) e la porta al proprio exchange: exchange-a al secondo prezzo con Alfa, Beta e Lenta; exchange-b al primo prezzo con Alfa e Beta; exchange-c al secondo prezzo con Alfa e Lenta. Tre aste interne, una sola opportunità: l’ad server confronta i prezzi **netti** dopo la commissione di ogni SSP (10%, 15%, 20%) e sceglie. La fatturazione (`burl`) parte quando il browser segnala l’impression, non alla vittoria. Se nessuno vende, House Ad. Con `mode=waterfall` le SSP sono interrogate in fila (`WATERFALL_ORDER`) e ci si ferma alla prima che vende. La creatività vincente è HTML della DSP, mostrato in un iframe sandbox.

| Slot | Formato | Floor |
| --- | --- | --- |
| top | 728×90 | 1,00 € |
| box | 300×250 | 3,00 € |
| box2 | 300×250 | 1,20 € |
| mobile | 320×50 | 0,50 € |

**Esercizio pratico — Asta di Gazzetta Locale**

Scenario: Lettore u-001, box premium (floor 3 €), sezione calcio, header bidding. exchange-a (secondo prezzo, deal PMP-SPORT-A) chiude a 3,51 €; exchange-b (primo prezzo) a 3,88 €; exchange-c non vende. Netti dopo la commissione: ssp-a 3,51 × 0,90 = 3,16 €; ssp-b 3,88 × 0,85 = 3,30 €. Vince ssp-b.

**Prova:** In waterfall, con ordine ssp-a, ssp-b, ssp-c, chi vende e a quale netto?

<details>
<summary>Soluzione</summary>

ssp-a a 3,16 €: la cascata si ferma alla prima SSP che vende e lascia sul tavolo 0,14 € CPM. Misurato sul lab il 10 dicembre 2026.

</details>

### 9.3 DMP e Trading Desk

Profili iniziali sintetici: u-001 runner e tifoso, u-002 motori, u-004 tecnologia, u-006 finanza e tennis. DMP normalizza eventi via regole, non ML. Le otto campagne iniziali sono Store Ufficiale Calcio (Alfa, base 2,40 max 6,50), Corri Veloce (Alfa 2,20/6), Auto Italia (Alfa 3/8), Casco Pro (Beta 2,60/7), Telefonia Smart (Beta 2,80/7,50), Bibita Fresca (Beta 0,80/1,50), Racchette Ace (Lenta 3,20/9), Banca Futura (Lenta 4/12).

```bash
curl -s http://localhost:8085/users/u-001/segments
curl -s http://localhost:8086/campaigns
curl -s http://localhost:8086/report
curl -s -X POST http://localhost:8085/events -H 'Content-Type: application/json' -d '[{"user_id":"u-001","source":"first-party","kind":"page_view","value":"motori"}]'
```

Il nuovo evento aggiunge appassionato-motori. Per osservare il profilo anonimo usa user vuoto. Senza consenso (banner CMP di Gazzetta, o `consent=0`) le SSP non passano id utente: le DSP non chiedono segmenti alla DMP e offrono solo sul contesto della pagina (sezione). Ogni SSP assegna un suo id al lettore; il cookie sync con le DSP riesce al 100%, 70% e 40% (`SYNC_RATE` di ssp-a, ssp-b, ssp-c).

### 9.4 Esperimenti: latenza, floor, primo prezzo

```bash
curl -s 'http://localhost:8082/ad?site=gazzetta.local&slot=box&user=u-001&section=calcio'
curl -s 'http://localhost:8082/ad?site=gazzetta.local&slot=box&user=&consent=0'
docker compose --profile simulazione run --rm publisher
export LENTA_LATENCY_MS=5
docker compose up -d --force-recreate dsp-lenta
docker compose --profile simulazione run --rm publisher
unset LENTA_LATENCY_MS
docker compose up -d --force-recreate dsp-lenta
export AUCTION_TYPE=1
docker compose up -d --force-recreate ad-exchange
# ripristino
unset AUCTION_TYPE
docker compose up -d --force-recreate ad-exchange
```

Comandi per shell Bash compatibile. Le variabili devono restare disponibili durante i comandi Compose pertinenti. Benchmark del 9 dicembre 2026, sul lab a una sola SSP (prima dell’header bidding): 300 richieste, concorrenza 16, stesso seme. Lenta 150 ms: mediana ~92 ms, vendute 85%, ricavo 0,42 €, eCPM 1,65 €. Lenta 5 ms: ~9 ms, 100%, 0,86 €, 2,88 €. Non misurato da noi; risultati variabili.

**Esercizio pratico — Benchmark documentato**

Scenario: 300 richieste: con Lenta a 150 ms, 85% vendute, eCPM 1,65 €, ricavo circa 0,42 €; con Lenta a 5 ms, 100%, eCPM 2,88 €, ricavo circa 0,86 €.

**Prova:** Proietta matematicamente su 1.000 richieste, con gli stessi tassi e prezzi medi.

<details>
<summary>Soluzione</summary>

Circa 1,40 € contro 2,88 €. Non è un benchmark reale.

</details>

### 9.5 Creare campagne e generare traffico

**Esercizio pratico — Configurazione di una nuova campagna**

Scenario: Biglietteria Derby, DSP beta, segmento tifoso-calcio, base 3,50 €, massimo 9 €, budget 5 €, formati 300×250 e 728×90.

**Prova:** Calcola l’offerta con un segmento corrispondente e nessuna categoria in Second Price.

<details>
<summary>Soluzione</summary>

3,50 × 1,35 = 4,725 €, arrotondato a circa 4,73 € CPM. Il sorgente usa float64: l’arrotondamento effettivo può dipendere dalla rappresentazione binaria.

</details>

```bash
REQUESTS=1000 CONCURRENCY=32 docker compose --profile simulazione run --rm publisher
RATE=20 docker compose --profile traffico up -d traffico
docker compose --profile traffico stop traffico
curl -s http://localhost:8080/stats
docker compose logs -f ad-exchange
```

Il traffico continuo predefinito è 5 richieste/s. La dashboard ha quattro schede: Sala di controllo (aste interne, fill rate, ricavo, eCPM, p50/p99, timeout, transazioni, report campagne), Editore (fill, ricavo netto, commissioni SSP, RPM header bidding contro waterfall, vincitori per SSP), Investitore (impression fatturate, viewable, vCPM, CTR, conversioni, pacing per campagna), Qualità e filiera (bot scartati, SSP contraffatta, ads.txt e sellers.json nella cache delle DSP, rifiuti per motivo). Esiti: won, lost, below\_floor, no\_bid, late, error. HTTP 204 non è timeout. La dashboard mostra anche offerte perdenti per finalità didattiche.

### 9.6 MySQL, test e lettura dei KPI

Tabelle: `auctions` e `auction_bids` (aste interne di ogni exchange, con `tid`, `exchange` e `deal_id`), `ad_decisions` e `ad_decision_ssps` (decisione dell’ad server ed esito di ogni SSP, per `tid`), `ad_events` (imp, view, click: una riga per tipo e per `tid`). Con le decisioni presenti, la dashboard calcola i KPI dell’editore da `ad_decisions`: ricavo = somma dei netti / 1000; fill rate = vendute / opportunità; eCPM = ricavo / vendute × 1000. La spesa degli investitori parte dall’impression (billing notice), non dalla vittoria.

```bash
docker compose exec mysql mysql -u lab -p programmatic
SELECT request_id,slot,winner_dsp,clearing_price,latency_ms FROM auctions ORDER BY created_at DESC LIMIT 20;
SELECT dsp,COUNT(*) AS richieste,100.0*SUM(outcome='late')/COUNT(*) AS timeout_pct FROM auction_bids GROUP BY dsp;
SELECT ssp,status,COUNT(*) FROM ad_decision_ssps GROUP BY ssp,status;
SELECT type,COUNT(*),SUM(measurable) FROM ad_events GROUP BY type;
```

```bash
# dalla cartella lab, con Go installato
go test ./...
go test -race ./...
# alternativa Docker indicata nella guida
docker run --rm -v "$PWD":/src -w /src golang:1.27-alpine go test ./...
```

I test verificano First/Second Price, unico offerente, floor, parità, timeout, No Bid, deal PMP e preferred, header bidding e waterfall, consenso, frequency cap, pacing, eventi e verifiche di filiera; ogni regola ha una mutazione che li fa fallire. Test e container verificati il 10 dicembre 2026 (`go test -race` richiede CGO: nel container alpine gira senza).

### 9.7 Mappa dei file e limiti di produzione

Leggi `lab/cmd/ssp/main.go` (inventory), `cmd/adexchange/main.go` (orchestrazione), `internal/auction/auction.go` (regole), `cmd/dsp/main.go` (prezzo), `cmd/dmp/main.go` (segmenti), `cmd/tradingdesk/main.go` (campagne), `internal/ledger/ledger.go` (persistenza), `internal/bus/bus.go` (eventi su Redpanda), `internal/antifrode/rules.go` (regole SIVT), `clickhouse/schema.sql` (analisi dal bus), `internal/httpx/httpx.go` (HTTP), `internal/openrtb/openrtb.go` (tipi), `gazzetta/components/AdSlot.tsx` (rendering), `dashboard/app/Support/MarketStats.php` (KPI), `cmd/adserver/main.go` (header bidding ed eventi), `internal/mediation/mediation.go` (header bidding e waterfall), `internal/supply/supply.go` (ads.txt, sellers.json, schain, GIVT, SPO), `cmd/publisher/` (simulatore), `dashboard/app/Support/Lenses.php` (schede Editore, Investitore, Qualità).

Il lab implementa header bidding server-side con tre SSP, PMP e preferred deal, CMP con consenso, cookie sync parziale, frequency cap, pacing even, eventi win/impression/viewable/clic con billing notice, pixel di visita e acquisto, ads.txt/sellers.json/schain, filtro GIVT, SPO e brand suitability. Restano semplificazioni volute: consenso come stringa didattica (non TCF), viewability misurata solo nel browser del lab e simulata dal simulatore, GIVT con un elenco di parole (nessun SIVT), file di filiera senza firme, nessun ML, budget e profili in memoria, possibile perdita di record. Per produzione: budget atomico distribuito, eventi persistenti e idempotenti, privacy, autenticazione, precisione monetaria, timeout rigorosi (time.Sleep non coopera con cancellazione), misurazione e osservabilità. Estendere progressivamente questi componenti costituisce un ottimo esercizio.

### 9.8 Le lezioni 4–7 nel laboratorio

| Lezione | Nel lab | Dove si vede |
| --- | --- | --- |
| 4 — Header bidding e multi-SSP | ad server, tre SSP, tre exchange (exchange-b al primo prezzo), deal PMP-SPORT-A e PD-CASCO-B, waterfall | «Mostra le aste» su Gazzetta (aste interne per SSP), scheda Editore |
| 5 — Dati e targeting | banner CMP, consenso nella bid request, id per SSP e cookie sync, targeting per sezione, frequency cap | pannello delle aste (id utente, sincronizzato), `CONSENT_RATE` |
| 6 — KPI e misurazione | eventi win, impression, viewable, clic; fatturazione all’impression; pixel di visita e acquisto; pacing even | riga degli eventi sotto ogni annuncio, landing, scheda Investitore |
| 7 — Qualità e filiera | ads.txt, sellers.json, schain, GIVT, ssp-x contraffatta, SPO, brand suitability | scheda Qualità e filiera, `/stats` e `/supply` delle DSP |

```bash
docker compose --profile simulazione run --rm publisher                      # header bidding, 5% bot, 5% ssp-x
MODE=waterfall docker compose --profile simulazione run --rm publisher
CONSENT_RATE=60 docker compose --profile simulazione run --rm publisher
docker compose restart dsp-alfa dsp-beta dsp-lenta                           # azzera i frequency cap fra due giri
SUPPLY_CHECK=0 SPO=0 docker compose up -d dsp-alfa dsp-beta dsp-lenta        # controprova; poi rilancia senza variabili
curl -s http://gazzetta.local/ads.txt
curl -s http://localhost:8080/sellers.json
```

Misure del 10 dicembre 2026, 300 richieste, seme 42: header bidding 85% vendute e 0,654 € netti contro 0,384 € in waterfall; consenso al 60% −8% di ricavo; 62% di impression viewable; 13 bot scartati prima dell’asta; ssp-x vende 0 richieste su 15 con la verifica attiva, 14 su 15 senza.

**Esercizio pratico — SSP contraffatta**

Scenario: Il simulatore manda il 5% delle richieste a ssp-x, che nel suo sellers.json si dichiara PUBLISHER di gazzetta.local. Con la verifica attiva vende 0 su 15; con `SUPPLY_CHECK=0 SPO=0` 14 su 15.

**Prova:** Perché il sellers.json di ssp-x non basta a vendere?

<details>
<summary>Soluzione</summary>

L’autorizzazione la dà l’editore in ads.txt: sellers.json dice chi è il venditore secondo il sistema che lo pubblica, non se l’editore lo ha autorizzato. ssp-x non compare in gazzetta.local/ads.txt e la DSP rifiuta con «non_autorizzato».

</details>

### 9.9 Il bus degli eventi: Redpanda

Accanto al registro MySQL gli eventi passano su **Redpanda**, un broker compatibile con Kafka. Gli exchange pubblicano ogni asta sul topic `auction.events`; l’ad server ogni decisione su `ad.decisions` e impression, viewable e clic su `ad.events`. Un topic è un log diviso in partizioni: ogni messaggio ha un offset e ogni consumatore (fatturazione, antifrode, report) legge dal punto che sceglie, senza toccare il database dell’exchange.

Il codice è in `internal/bus/bus.go`: coda in memoria, lotti per topic di 200 messaggi o 250 ms, inviati all’HTTP proxy con `POST /topics/<topic>`. La chiave è l’id dell’opportunità, così i messaggi di una stessa opportunità finiscono nella stessa partizione e restano in ordine. Se il broker è giù, dopo tre tentativi il lotto si scarta e si conta in `/stats` → `bus_redpanda`: l’asta non aspetta mai.

```bash
docker compose exec redpanda rpk topic list
docker compose exec redpanda rpk topic consume ad.events -o start -n 3
docker compose exec redpanda rpk topic describe auction.events -p
docker compose stop redpanda     # controprova: le aste continuano
docker compose start redpanda
```

Misura dell’11 dicembre 2026, 200 richieste del simulatore: 583 aste = 583 messaggi su `auction.events` = 583 righe in `auctions`; con Redpanda spento la latenza mediana non cambia e MySQL registra tutte le aste.

Dal bus leggono due consumatori indipendenti, ognuno col suo **consumer group** e i suoi offset. L’**antifrode** (`cmd/antifrode`) legge `ad.events` col protocollo Kafka e cerca il traffico non valido sofisticato (SIVT): una click-farm usa un user agent da browser e passa il filtro dei bot dichiarati, ma clicca troppo. Regole per utente: almeno 10 clic in un minuto, o CTR ≥ 50% su almeno 5 impression in dieci minuti; gli allarmi vanno su `fraud.alerts`. **ClickHouse** legge tutti i topic con il Kafka engine e alimenta la sezione antifrode della scheda Qualità: euro fatturati su traffico non valido per campagna, e confronto fra aste nel registro MySQL e aste arrivate dal bus.

```bash
CLICKFARM_RATE=0 docker compose --profile simulazione run --rm publisher   # controprova
docker compose --profile simulazione run --rm publisher                    # click-farm al 5%
curl -s localhost:8089/stats
docker compose exec redpanda rpk group describe antifrode
```

Misura dell’11 dicembre 2026, 300 richieste: senza click-farm 0 allarmi su 394 eventi; con `CLICKFARM_RATE=5` segnalato `u-farm-1` (7 impression, 7 clic), nessun lettore vero; `u-farm-2` sfugge con 3 impression, sotto il minimo di 5: è il limite delle regole per utente. Riavviato, l’antifrode riparte dagli offset committati senza duplicare allarmi.

### Verifica della lezione 9

**1. Chi gestisce floor e inventory?**

- A. SSP
- B. DMP
- C. Trading Desk

**2. Quale variabile seleziona First Price?**

- A. AUCTION_TYPE=1
- B. TMAX_MS=1

**3. DMP del lab usa ML?**

- A. Sì
- B. No

**4. Quale tabella contiene esiti delle DSP?**

- A. auctions
- B. auction_bids

**5. Vittoria significa viewability verificata?**

- A. Sì
- B. No

**6. È pronto per campagne commerciali?**

- A. Sì
- B. No

**7. Chi sceglie fra le tre SSP in header bidding?**

- A. L’ad server dell’editore
- B. exchange-a

**8. Una SSP si dichiara PUBLISHER di gazzetta.local nel suo sellers.json ma non compare in ads.txt. Che cosa fa la DSP?**

- A. Offre
- B. Non offre

---

## Esame finale

Le domande delle nove verifiche costituiscono il ripasso complessivo. Rispondi senza consultare le soluzioni e assegna un punto per ogni risposta corretta.

| Lezione | Domande | Punti ottenuti |
|---|---:|---:|
| 1 | 3 | |
| 2 | 3 | |
| 3 | 3 | |
| 4 | 3 | |
| 5 | 4 | |
| 6 | 5 | |
| 7 | 5 | |
| 8 | 5 | |
| 9 | 8 | |
| Totale | 39 | |

## Soluzioni

### Lezione 1

1. **B — 9**. 3 × 1 × 3 = 9.
2. **A — 4 €**. CPM significa prezzo per mille.
3. **B — No**. Erogazione e viewability sono distinte.

### Lezione 2

1. **B — DSP**. DSP = Demand-Side Platform.
2. **A — SSP**. La SSP gestisce la vendita.
3. **B — DMP**. La DMP organizza dati e segmenti.

### Lezione 3

1. **B — 5,05 €**. Si usa la seconda offerta più alta.
2. **B — No**. È una regola di prezzo.
3. **B — No**. Solo le risposte valide in tempo competono.

### Lezione 4

1. **A — Preferred Deal**. Preferred Deal è un diritto preferenziale.
2. **B — 4**. Una per SSP; la regola di prezzo non raddoppia le aste.
3. **B — No**. L’Ad Server può applicare altre priorità.

### Lezione 5

1. **A — First-party**. Derivano dal rapporto diretto.
2. **A — Sì**. Classificare il contenuto non richiede profilare il lettore.
3. **B — Lookalike**. Lookalike cerca nuovi profili simili.
4. **B — 20 €**. 0,001 × 20 × 1.000 = 20.

### Lezione 6

1. **B — 5 €**. 1.000 / 200.000 × 1.000.
2. **B — 75%**. 60.000 / 80.000.
3. **B — No**. Servono margini, costi e incrementalità.
4. **A — 100**. 500 − 400.
5. **A — Pacing**. Pacing gestisce la velocità di spesa.

### Lezione 7

1. **B — No**. Esistono crawler legittimi.
2. **A — Publisher**. Dichiara i seller autorizzati.
3. **B — Sistema pubblicitario**. Dichiara le identità dei seller.
4. **A — schain**. SupplyChain Object.
5. **B — No**. Può essere un rivenditore autorizzato.

### Lezione 8

1. **B — 80 ms**. Conta la più lenta.
2. **B — Resolve**. Resolve applica le regole economiche.
3. **A — 90 ms**. Riserva 10 ms.
4. **B — 1,21 €**. Floor + 0,01 €.
5. **B — No**. Sono complementari.

### Lezione 9

1. **A — SSP**. SSP.
2. **A — AUCTION_TYPE=1**. AUCTION_TYPE.
3. **B — No**. Usa regole.
4. **B — auction_bids**. auction_bids.
5. **B — No**. il lab fattura all’impression e misura la viewability a parte (50% dei pixel per almeno 1 secondo).
6. **B — No**. Mancano controlli e garanzie di produzione.
7. **A — L’ad server dell’editore**. L’ad server confronta i netti delle tre aste interne e sceglie.
8. **B — Non offre**. Conta l’autorizzazione dell’editore in ads.txt: rifiuto «non_autorizzato».

## Glossario

| Termine | Nome completo / definizione |
|---|---|
| Ad Exchange | Mercato e motore di coordinamento delle aste |
| Ad Server | Sistema di selezione, erogazione e misurazione |
| Ad slot | Posizione pubblicitaria |
| ads.txt | Authorized Digital Sellers |
| API | Application Programming Interface |
| Bid shading | Riduzione strategica dell’offerta |
| CDP | Customer Data Platform |
| Clearing Price | Prezzo di aggiudicazione |
| CMP | Consent Management Platform |
| CPA | Cost Per Acquisition |
| CPC | Cost Per Click |
| CPL | Cost Per Lead |
| CPM | Cost Per Mille |
| CPU | Central Processing Unit |
| CTR | Click Through Rate |
| CTV | Connected Television |
| CVR | Conversion Rate |
| DMP | Data Management Platform |
| DNS | Domain Name System |
| DOOH | Digital Out Of Home |
| DSP | Demand-Side Platform |
| Fill Rate | Quota di opportunità riempite |
| Floor | Prezzo minimo accettabile |
| GC | Garbage Collector |
| GDPR | General Data Protection Regulation |
| GIVT | General Invalid Traffic |
| GPP | Global Privacy Protocol |
| HTTP | Hypertext Transfer Protocol |
| IAB | Interactive Advertising Bureau |
| Incrementalità | Effetto causale aggiuntivo stimato |
| IVT | Invalid Traffic |
| JSON | JavaScript Object Notation |
| KPI | Key Performance Indicator |
| Lookalike | Cercare profili simili |
| mDNS | Multicast Domain Name System |
| MRC | Media Rating Council |
| Mutex | Mutual Exclusion |
| Pacing | Distribuzione temporale della spesa |
| PMP | Private Marketplace |
| QPS | Queries Per Second |
| RAM | Random Access Memory |
| Retargeting | Raggiungere pubblico già interagito |
| ROAS | Return On Advertising Spend |
| RTB | Real-Time Bidding |
| schain | SupplyChain Object |
| SDK | Software Development Kit |
| SIVT | Sophisticated Invalid Traffic |
| SPO | Supply Path Optimization |
| SQL | Structured Query Language |
| SSAI | Server-Side Ad Insertion |
| SSP | Supply-Side Platform |
| TCF | Transparency and Consent Framework |
| TCP | Transmission Control Protocol |
| tmax | Tempo massimo disponibile per rispondere |
| VAST | Video Ad Serving Template |
| Viewability | Opportunità misurata di vedere l’annuncio |
| XML | Extensible Markup Language |

## Fonti

Repository: [wilsonmetup/programmatic-advertising-explained](https://github.com/wilsonmetup/programmatic-advertising-explained).

- [README.md](https://github.com/wilsonmetup/programmatic-advertising-explained/blob/main/README.md)
- [docs/01-introduzione.md](https://github.com/wilsonmetup/programmatic-advertising-explained/blob/main/docs/01-introduzione.md)
- [docs/02-ecosistema.md](https://github.com/wilsonmetup/programmatic-advertising-explained/blob/main/docs/02-ecosistema.md)
- [docs/03-real-time-bidding.md](https://github.com/wilsonmetup/programmatic-advertising-explained/blob/main/docs/03-real-time-bidding.md)
- [docs/04-modalita-di-acquisto.md](https://github.com/wilsonmetup/programmatic-advertising-explained/blob/main/docs/04-modalita-di-acquisto.md)
- [docs/05-dati-e-targeting.md](https://github.com/wilsonmetup/programmatic-advertising-explained/blob/main/docs/05-dati-e-targeting.md)
- [docs/06-kpi-viewability-trasparenza.md](https://github.com/wilsonmetup/programmatic-advertising-explained/blob/main/docs/06-kpi-viewability-trasparenza.md)
- [docs/07-mobile-formati-futuro.md](https://github.com/wilsonmetup/programmatic-advertising-explained/blob/main/docs/07-mobile-formati-futuro.md)
- [docs/08-perche-go.md](https://github.com/wilsonmetup/programmatic-advertising-explained/blob/main/docs/08-perche-go.md)
- [docs/09-dalla-campagna-alla-misurazione.md](https://github.com/wilsonmetup/programmatic-advertising-explained/blob/main/docs/09-dalla-campagna-alla-misurazione.md)
- [docs/10-supply-chain-e-qualita.md](https://github.com/wilsonmetup/programmatic-advertising-explained/blob/main/docs/10-supply-chain-e-qualita.md)
- [docs/11-standard-e-fonti.md](https://github.com/wilsonmetup/programmatic-advertising-explained/blob/main/docs/11-standard-e-fonti.md)
- [docs/glossario.md](https://github.com/wilsonmetup/programmatic-advertising-explained/blob/main/docs/glossario.md)
- [lab/README.md](https://github.com/wilsonmetup/programmatic-advertising-explained/blob/main/lab/README.md)
- [lab/docker-compose.yml](https://github.com/wilsonmetup/programmatic-advertising-explained/blob/main/lab/docker-compose.yml)
- [lab/internal/auction/auction.go](https://github.com/wilsonmetup/programmatic-advertising-explained/blob/main/lab/internal/auction/auction.go)
- [lab/cmd/dsp/main.go](https://github.com/wilsonmetup/programmatic-advertising-explained/blob/main/lab/cmd/dsp/main.go)
- [lab/internal/ledger/ledger.go](https://github.com/wilsonmetup/programmatic-advertising-explained/blob/main/lab/internal/ledger/ledger.go)
- [lab/dashboard/app/Support/MarketStats.php](https://github.com/wilsonmetup/programmatic-advertising-explained/blob/main/lab/dashboard/app/Support/MarketStats.php)

- [IAB Tech Lab — ads.txt](https://iabtechlab.com/ads.txt/)
- [IAB Tech Lab — sellers.json e schain](https://iabtechlab.com/sellers-json/)
- [OpenRTB](https://github.com/InteractiveAdvertisingBureau/openrtb2.x)
- [Prebid](https://docs.prebid.org/)
- [Garante Privacy — linee guida cookie](https://www.garanteprivacy.it/home/docweb/-/docweb-display/docweb/9677876)

**Limiti:** gli esempi economici sono didattici. Il codice del laboratorio è stato analizzato staticamente, ma i container, i test e i benchmark non sono stati eseguiti da noi. Le misure riportate sono quelle dichiarate dall’autore del repository.
