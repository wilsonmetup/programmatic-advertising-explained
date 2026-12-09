"use client";
// Barra del laboratorio: lettore simulato, interruttore «Mostra le aste», nuova asta.

import { READERS, useAds } from "./AdsContext";

export default function Controls({ today }: { today: string }) {
  const { reader, ownId, setReader, showAuctions, setShowAuctions, rerun } = useAds();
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
