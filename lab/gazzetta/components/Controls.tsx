"use client";
// Barra del laboratorio: lettore simulato, consenso, header bidding o waterfall, interruttore «Mostra le aste», nuova asta.

import { type Mode, READERS, useAds } from "./AdsContext";

export default function Controls({ today }: { today: string }) {
  const { reader, consent, setConsent, mode, setMode, ownId, setReader, showAuctions, setShowAuctions, rerun } = useAds();
  return (
    <div className="bar">
      <span>{today}</span>
      <div className="bar-tools">
        <label>
          Lettore{" "}
          <select value={reader} onChange={(e) => setReader(e.target.value)}>
            {ownId && <option value={ownId}>tu ({ownId}, nuovo per la DMP)</option>}
            {READERS.map((r) => (
              <option key={r.id || "anon"} value={r.id}>
                {r.label}
              </option>
            ))}
          </select>
        </label>
        <label>
          Ad server{" "}
          <select value={mode} onChange={(e) => setMode(e.target.value as Mode)}>
            <option value="header_bidding">header bidding (3 SSP in parallelo)</option>
            <option value="waterfall">waterfall (una SSP alla volta)</option>
          </select>
        </label>
        <button type="button" className="ghost" onClick={() => setConsent(null)} title="Riapri la CMP">
          Privacy: {consent === "granted" ? "consenso dato" : consent === "denied" ? "consenso negato" : "da scegliere"}
        </button>
        <button type="button" className="ghost" onClick={rerun}>
          Nuova asta
        </button>
        <button type="button" className="sw" aria-pressed={showAuctions} onClick={() => setShowAuctions(!showAuctions)}>
          <i aria-hidden="true" /> Mostra le aste
        </button>
      </div>
    </div>
  );
}

export function Headline({ title, url, section, lead = false }: { title: string; url: string; section: string; lead?: boolean }) {
  const { trackInterest } = useAds();
  return (
    <article className={lead ? "lead" : undefined}>
      <span className="tag">{section}</span>
      <h3>
        <a href={url} target="_blank" rel="noopener noreferrer" onClick={() => trackInterest(section)}>
          {title}
        </a>
      </h3>
    </article>
  );
}
