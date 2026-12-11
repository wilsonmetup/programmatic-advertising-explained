# 10. Supply chain, frodi e qualità dell'inventory

Il percorso più economico non è necessariamente quello più efficace. Per capire **cosa si compra, da chi e con
quali controlli**, servono strumenti complementari. Fonti e versioni: [capitolo 11](11-standard-e-fonti.md).

## Tre controlli diversi, da usare insieme

| Strumento | Chi lo pubblica o trasmette | Domanda a cui risponde |
|---|---|---|
| **ads.txt / app-ads.txt** | editore, sul proprio dominio o sul dominio sviluppatore collegato allo store | questo account è autorizzato a vendere questa inventory? |
| **sellers.json** | SSP / exchange | quale soggetto corrisponde a questo seller ID? |
| **SupplyChain object (schain)** | sistemi di vendita, nella bid request | quali nodi partecipano a questo percorso di vendita? |

Esempio didattico di riga ads.txt (dominio riservato agli esempi):

~~~text
ssp.example, 1234, DIRECT
~~~

Significa che l'editore controlla direttamente l'account 1234 su quel sistema pubblicitario. **DIRECT non significa
“senza fee”** né “rapporto diretto advertiser-editore”. RESELLER indica invece che l'account è controllato da un
altro soggetto autorizzato a rivendere. Il quarto campo facoltativo identifica l'autorità di certificazione.

Il buyer controlla la coppia dominio del sistema/account in ads.txt, cerca il seller corrispondente in sellers.json
e confronta i nodi di schain. I campi **asi** e **sid** identificano sistema pubblicitario e seller; **hp** indica
se il nodo partecipa al flusso di pagamento. **complete=1** dichiara che la catena è completa: è una dichiarazione
da verificare, non una certificazione indipendente. Non è l'elenco di ogni server che ha visto la richiesta.

Questi standard riducono la contraffazione dell'inventory, ma **non certificano** persone reali, viewability,
consenso valido, contenuto editoriale, né rendono pubbliche tutte le commissioni. Un dominio autorizzato può
comunque vendere traffico di bassa qualità.

## Supply Path Optimization (SPO)

La stessa opportunità può raggiungere la DSP tramite più SSP e rivenditori. La **SPO** seleziona i percorsi di
acquisto in base a trasparenza, costi, qualità, accesso all'inventory e performance; non equivale a eliminare tutti
gli intermediari. Confrontare, a parità di contesto:

- copertura realmente aggiuntiva rispetto a richieste duplicate;
- tassi di risposta, timeout, vittoria e rendering;
- costi lordi/netti e servizi inclusi, senza sommare percentuali con basi diverse;
- traffico non valido, misurabilità e risultati incrementali;
- presenza di rapporti o deal che danno accesso a inventory altrimenti non raggiungibile.

Esempio contabile ipotetico: 100 € fatturati al buyer, 10 € per DSP/dati/verifica e 15 € trattenuti dal lato vendita
lasciano 75 € al publisher, **solo se** tutte le voci sono separate, nella stessa valuta e sullo stesso perimetro.
ads.txt e schain da soli non permettono di ricostruire questi importi: servono contratti e report riconciliati.

## Frode, traffico non valido e scarso valore non sono sinonimi

- **IVT (Invalid Traffic)**: traffico non valido per la misura pubblicitaria. Include anche bot leciti, come crawler,
  oltre a traffico fraudolento. GIVT e SIVT distinguono in generale filtraggio ordinario e rilevazione sofisticata.
  Nel [laboratorio](../lab/README.md#10-click-farm-e-antifrode-sivt) i bot dichiarati si scartano prima dell'asta
  (GIVT); una click-farm con user agent da browser passa e la riconosce dopo, dal comportamento, un servizio che
  legge gli eventi dal bus (SIVT). Le impression trovate dopo sono già fatturate: diventano un rimborso.
- **Domain/app spoofing**: l'inventory si presenta come un altro sito o un'altra app; verificare identità e filiera.
- **Ad stacking / pixel stuffing**: annunci sovrapposti o compressi in spazi non realmente visibili.
- **Malvertising**: creatività malevole, redirect abusivi o download indesiderati; servono controlli sulla creatività,
  non soltanto sul publisher.
- **MFA (Made for Advertising)**: etichetta per siti costruiti soprattutto per monetizzare pubblicità; non è una
  prova automatica di frode. Valutare originalità, carico pubblicitario, provenienza del traffico e utilità reale.

Combinare filtri **pre-bid** con misure **post-bid**, analisi delle anomalie e revisione dei posizionamenti. Chiedere
ai verificatori quali ambienti e metriche coprono, quali esclusioni applicano e con quale accreditamento specifico;
nessun filtro offre “zero frodi”. Un CTR anomalo è un segnale da indagare, non una sentenza.

## Brand safety e brand suitability

La **safety** riguarda rischi di contenuti dannosi; la **suitability** l'adeguatezza al singolo brand, al paese e alla
campagna. Un articolo legittimo su una crisi può essere adatto a un'organizzazione umanitaria e inadatto a un
messaggio celebrativo. Le blocklist di parole isolate producono falsi positivi e possono penalizzare informazione
legittima: combinarle con analisi del contesto, eccezioni documentate e revisione umana.

## Checklist di governance

1. Definire inventory consentita e metriche prima dell'acquisto, anche per PMP e guaranteed.
2. Verificare autorizzazione, identità dei venditori e coerenza della catena; indagare i dati mancanti.
3. Concordare fee, eventi fatturabili, report e procedura per traffico non valido o creatività problematiche.
4. Monitorare domini/app, reseller, latenza e qualità: un cambiamento può invalidare la valutazione iniziale.
5. Minimizzare dati nei bidstream e nei log: più trasparenza commerciale non giustifica più tracciamento personale.

---

Indietro: [9. Campagna e misurazione](09-dalla-campagna-alla-misurazione.md) · [Indice](../README.md) · Avanti: [11. Standard e fonti](11-standard-e-fonti.md)
