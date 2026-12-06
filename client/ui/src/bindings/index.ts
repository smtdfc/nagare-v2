type KVStorage = {
  set(name: string, value: string): void;
  get(name: string): Promise<string | null>;
};

export interface NagareUIBindings {
  kv: KVStorage;
}

export {};

declare global {
  interface Window {
    __nagareUIBindings?: NagareUIBindings;
  }
}
