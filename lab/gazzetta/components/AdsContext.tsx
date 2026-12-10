"use client";
// Stato condiviso dagli slot: lettore simulato, consenso della CMP, sezione della pagina, modalità dell'ad server, pannello aste.

import { createContext, useCallback, useContext, useEffect, useMemo, useState } from "react";

export const READERS: { id: string; label: string }[] = [
  { id: "u-001", label: "u-001 · runner di Milano, tifoso" },
  { id: "u-002", label: "u-002 · cerca un'auto, Roma" },
  { id: "u-003", label: "u-003 · viaggiatore frequente" },
  { id: "u-004", label: "u-004 · appassionato di tecnologia" },
  { id: "u-006", label: "u-006 · investitore, ama il tennis" },
  { id: "u-007", label: "u-007 · sportivo, ama il tennis" },
  { id: "", label: "anonimo (nessun id)" },
];

export type Mode = "header_bidding" | "waterfall";
export type Consent = "granted" | "denied" | null;

type Ctx = {
  reader: string;
  section: string;
  consent: Consent;
  setConsent: (c: Consent) => void;
  mode: Mode;
  setMode: (m: Mode) => void;
  ownId: string;
  setReader: (id: string) => void;
  showAuctions: boolean;
  setShowAuctions: (v: boolean) => void;
  round: number;
  rerun: () => void;
  trackInterest: (section: string) => void;
};

const AdsCtx = createContext<Ctx | null>(null);

export function useAds(): Ctx {
  const c = useContext(AdsCtx);
  if (!c) throw new Error("useAds fuori da AdsProvider");
  return c;
}

export function AdsProvider({ section, children }: { section: string; children: React.ReactNode }) {
  const [ownId, setOwnId] = useState("");
  const [reader, setReaderState] = useState<string | null>(null);
  const [consent, setConsentState] = useState<Consent>(null);
  const [showAuctions, setShowAuctionsState] = useState(false);
  const [mode, setModeState] = useState<Mode>("header_bidding");
  const [round, setRound] = useState(0);

  useEffect(() => {
    let id = localStorage.getItem("gz_uid");
    if (!id) {
      id = "gz-" + Array.from(crypto.getRandomValues(new Uint8Array(4)), (b) => b.toString(16).padStart(2, "0")).join("");
      localStorage.setItem("gz_uid", id);
    }
    setOwnId(id);
    setReaderState(localStorage.getItem("gz_reader") ?? id);
    const c = localStorage.getItem("gz_consent");
    setConsentState(c === "granted" || c === "denied" ? c : null);
    setShowAuctionsState(localStorage.getItem("gz_show") === "1");
    setModeState(localStorage.getItem("gz_mode") === "waterfall" ? "waterfall" : "header_bidding");
  }, []);

  const setReader = useCallback((id: string) => {
    localStorage.setItem("gz_reader", id);
    setReaderState(id);
  }, []);
  const setConsent = useCallback((c: Consent) => {
    if (c) localStorage.setItem("gz_consent", c);
    else localStorage.removeItem("gz_consent");
    setConsentState(c);
  }, []);
  const setShowAuctions = useCallback((v: boolean) => {
    localStorage.setItem("gz_show", v ? "1" : "0");
    setShowAuctionsState(v);
  }, []);
  const setMode = useCallback((m: Mode) => {
    localStorage.setItem("gz_mode", m);
    setModeState(m);
  }, []);
  const rerun = useCallback(() => setRound((r) => r + 1), []);
  const trackInterest = useCallback(
    (s: string) => {
      if (!reader || consent !== "granted") return;
      const body = JSON.stringify([{ user_id: reader, source: "first-party", kind: "page_view", value: s }]);
      navigator.sendBeacon?.("/dmp/events", new Blob([body], { type: "application/json" }));
    },
    [reader, consent],
  );

  const value = useMemo(
    () => ({
      reader: reader ?? "", section, consent, setConsent, mode, setMode, ownId, setReader,
      showAuctions, setShowAuctions, round, rerun, trackInterest,
    }),
    [reader, section, consent, setConsent, mode, setMode, ownId, setReader, showAuctions, setShowAuctions, round, rerun, trackInterest],
  );
  return <AdsCtx.Provider value={value}>{children}</AdsCtx.Provider>;
}

export function useReady(): boolean {
  const { ownId, consent } = useAds();
  return ownId !== "" && consent !== null;
}
