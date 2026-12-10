"use client";
// Eventi dopo la vittoria: impression al rendering, viewable con la regola IAB display (50% dei pixel per 1 s consecutivo), clic.

import { type RefObject, useCallback, useEffect, useRef, useState } from "react";

export type Measured = { imp: boolean; view: boolean; click: boolean };
const NONE: Measured = { imp: false, view: false, click: false };

export function useMeasurement(tid: string | null, box: RefObject<HTMLElement | null>) {
  const [m, setM] = useState<Measured>(NONE);
  const sent = useRef<Measured>({ ...NONE });

  useEffect(() => {
    sent.current = { ...NONE };
    setM(NONE);
  }, [tid]);

  const fire = useCallback(
    (type: keyof Measured) => {
      if (!tid || sent.current[type] || (type !== "imp" && !sent.current.imp)) return;
      sent.current[type] = true;
      fetch(`/ads/event?tid=${encodeURIComponent(tid)}&type=${type}&m=1`, { cache: "no-store", keepalive: true }).catch(() => {});
      setM({ ...sent.current });
    },
    [tid],
  );

  useEffect(() => {
    const el = box.current;
    if (!tid || !m.imp || m.view || !el || typeof IntersectionObserver === "undefined") return;
    let timer: ReturnType<typeof setTimeout> | undefined;
    const io = new IntersectionObserver(
      ([e]) => {
        if (e.intersectionRatio >= 0.5) {
          timer ??= setTimeout(() => fire("view"), 1000);
        } else if (timer) {
          clearTimeout(timer);
          timer = undefined;
        }
      },
      { threshold: [0, 0.5, 1] },
    );
    io.observe(el);
    return () => {
      io.disconnect();
      if (timer) clearTimeout(timer);
    };
  }, [tid, m.imp, m.view, box, fire]);

  return { measured: m, rendered: () => fire("imp"), clicked: () => fire("click") };
}
