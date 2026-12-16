// Polyfill: Fix framesync CJS/ESM default export interop for Chakra UI PanEvent (used in Sliders)
import * as framesyncNs from 'framesync';

try {
  const fsAny = framesyncNs as any;
  if (fsAny && fsAny.default && typeof fsAny.update !== 'function') {
    Object.assign(fsAny, fsAny.default);
  }
} catch (e) {
  console.warn('[framesync-shim] Failed to patch framesync:', e);
}

export {};
