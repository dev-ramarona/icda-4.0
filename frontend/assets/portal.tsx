"use client";

// Render ke <body>: untuk dialog, drawer dan loader, supaya z-index-nya
// tidak terkurung lapisan induk (opacity / transform / relative z-*).

import { ReactNode, useSyncExternalStore } from "react";
import { createPortal } from "react-dom";

const noop = () => () => {};

export function useMounted() {
  return useSyncExternalStore(
    noop,
    () => true,
    () => false,
  );
}

export function AssetPortal({ children }: { children: ReactNode }) {
  const mounted = useMounted();
  return mounted ? createPortal(children, document.body) : null;
}
