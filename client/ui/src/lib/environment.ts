import type { UIEnvironment } from "@/bindings/index";

export function getUIEnvironment(): UIEnvironment {
  return window.__nagareUIBindings?.environment ?? "web";
}

export function isDesktopEnvironment(): boolean {
  return getUIEnvironment() === "desktop";
}
