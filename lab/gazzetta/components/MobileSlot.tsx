"use client";
// Il banner 320x50 va all'asta solo su schermi stretti: un annuncio che nessuno può vedere non si mette in vendita.

import { useEffect, useState } from "react";
import AdSlot from "./AdSlot";

export default function MobileSlot() {
  const [narrow, setNarrow] = useState(false);
  useEffect(() => {
    const mq = window.matchMedia("(max-width: 767px)");
    const update = () => setNarrow(mq.matches);
    update();
    mq.addEventListener("change", update);
    return () => mq.removeEventListener("change", update);
  }, []);
  if (!narrow) return null;
  return (
    <div className="sticky">
      <AdSlot slot="mobile" w={320} h={50} label="banner mobile" />
    </div>
  );
}
