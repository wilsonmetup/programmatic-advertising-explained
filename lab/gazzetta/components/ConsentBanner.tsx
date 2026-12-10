"use client";
// CMP del laboratorio: finché il lettore non sceglie non parte nessuna asta; il rifiuto lascia solo la pubblicità contestuale.

import { useAds } from "./AdsContext";

export default function ConsentBanner() {
  const { ownId, consent, setConsent } = useAds();
  if (!ownId || consent !== null) return null;
  return (
    <div className="cmp" role="dialog" aria-modal="false" aria-labelledby="cmp-title">
      <div>
        <strong id="cmp-title">La tua privacy su Gazzetta Locale</strong>
        <p>
          Con il tuo consenso le SSP ricevono un identificativo e le DSP possono usare il tuo profilo della DMP
          (comportamentale, frequency cap). Se rifiuti vedi comunque pubblicità, scelta solo in base alla sezione che stai
          leggendo. È una CMP didattica: il segnale viaggia come <code>regs.gdpr=1</code> e <code>user.consent</code>.
        </p>
      </div>
      <div className="cmp-actions">
        <button type="button" className="ghost" onClick={() => setConsent("denied")}>
          Rifiuta
        </button>
        <button type="button" className="sw" onClick={() => setConsent("granted")}>
          Accetta
        </button>
      </div>
    </div>
  );
}
