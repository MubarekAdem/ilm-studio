import type { ElectronAPI } from '../main/preload';

declare global {
  interface Window {
    api: ElectronAPI;
    __ILM_MEDIA_BASE_URL__?: string;
    go?: {
      main?: {
        App?: Record<string, (...args: any[]) => Promise<any>>;
      };
    };
  }
}

export {};
