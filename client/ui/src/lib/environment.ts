import type { FilePickerOptions, UIEnvironment } from "@/bindings/index";

export function getUIEnvironment(): UIEnvironment {
  return window.__nagareUIBindings?.environment ?? "web";
}

export function isDesktopEnvironment(): boolean {
  return getUIEnvironment() === "desktop";
}

export function canPickFile(): boolean {
  return typeof window.__nagareUIBindings?.pickFile === "function";
}

export async function pickFilePath(
  options?: FilePickerOptions,
): Promise<string | null> {
  return (await window.__nagareUIBindings?.pickFile?.(options)) ?? null;
}
