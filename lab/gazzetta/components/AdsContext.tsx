"use client";
// Stato condiviso dagli slot: chi è il lettore simulato, se mostrare le aste, quando rifarle.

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

type Ctx = {
  reader: string;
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

export function AdsProvider({ children }: { children: React.ReactNode }) {
  const [ownId, setOwnId] = useState("");
  const [reader, setReaderState] = useState<string | null>(null);
  const [showAuctions, setShowAuctionsState] = useState(false);
  const [round, setRound] = useState(0);

  useEffect(() => {
    let id = localStorage.getItem("gz_uid");
    if (!id) {
      id = "gz-" + Array.from(crypto.getRandomValues(new Uint8Array(4)), (b) => b.toString(16).padStart(2, "0")).join("");
      localStorage.setItem("gz_uid", id);
    }
    setOwnId(id);
    setReaderState(localStorage.getItem("gz_reader") ?? id);
    setShowAuctionsState(localStorage.getItem("gz_show") === "1");
  }, []);

  const setReader = useCallback((id: string) => {
    localStorage.setItem("gz_reader", id);
    setReaderState(id);
  }, []);
  const setShowAuctions = useCallback((v: boolean) => {
    localStorage.setItem("gz_show", v ? "1" : "0");
    setShowAuctionsState(v);
  }, []);
  const rerun = useCallback(() => setRound((r) => r + 1), []);
  const trackInterest = useCallback(
    (section: string) => {
      if (!reader) return;
      const body = JSON.stringify([{ user_id: reader, source: "first-party", kind: "page_view", value: section }]);
      navigator.sendBeacon?.("/dmp/events", new Blob([body], { type: "application/json" }));
    },
    [reader],
  );

  const value = useMemo(
    () => ({ reader: reader ?? "", ownId, setReader, showAuctions, setShowAuctions, round, rerun, trackInterest }),
    [reader, ownId, setReader, showAuctions, setShowAuctions, round, rerun, trackInterest],
  );
  return <AdsCtx.Provider value={value}>{children}</AdsCtx.Provider>;
}

export function useReady(): boolean {
  const { ownId } = useAds();
  return ownId !== "";
}
