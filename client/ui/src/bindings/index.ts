type KVStorage = {
  set(name: string, value: string): void;
  get(name: string): Promise<string | null>;
};

export type UIEnvironment = "desktop" | "web";

export interface NagareUIBindings {
  environment: UIEnvironment;
  kv: KVStorage;
}

export {};

declare global {
  interface Window {
    __nagareUIBindings?: NagareUIBindings;
  }
}
