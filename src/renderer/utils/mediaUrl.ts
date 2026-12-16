/**
 * Converts a local disk path (Windows/Linux) into a streamable media URL.
 * In Wails, routes through the local loopback HTTP 206 byte-range media server.
 * In Electron, routes through the custom ilm-media:// protocol.
 */
export function toMediaUrl(filePath: string | null | undefined): string {
  if (!filePath) return '';
  if (
    filePath.startsWith('ilm-media:') ||
    filePath.startsWith('http:') ||
    filePath.startsWith('https:')
  ) {
    return filePath;
  }

  const wailsBase =
    typeof window !== 'undefined' ? window.__ILM_MEDIA_BASE_URL__ : undefined;
  if (wailsBase) {
    return `${wailsBase}/stream?path=${encodeURIComponent(filePath)}`;
  }

  return `ilm-media://stream?path=${encodeURIComponent(filePath)}`;
}
