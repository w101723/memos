import { instanceStoragePrefix, ownsInstanceStorageKey as ownsStorageKey } from "@/lib/instance-storage";

// The server supplies a normalized prefix in the entry document. The Vite
// development server and root deployments leave it empty.
export const basePath =
  typeof document === "undefined" ? "" : (document.querySelector<HTMLMetaElement>('meta[name="memos-base-path"]')?.content ?? "");

export const appPath = (path: string): string => `${basePath}${path}`;

export const appUrl = (path: string): string => `${window.location.origin}${appPath(path)}`;

// React Router already removes its basename. Use this for paths read directly from the browser.
export function appPathname(pathname: string): string | undefined {
  if (!basePath) return pathname;
  if (pathname === basePath) return "/";
  return pathname.startsWith(`${basePath}/`) ? pathname.slice(basePath.length) : undefined;
}

// Everything that holds this instance's session or data goes through instanceKey.
// Preferences that describe the person rather than the instance — theme, locale, view
// layout, and device preferences — are not namespaced, so every instance on the origin
// shares them.
const storagePrefix = instanceStoragePrefix(basePath);

export const instanceKey = (key: string): string => storagePrefix + key;

export const ownsInstanceStorageKey = (key: string): boolean => ownsStorageKey(key, storagePrefix);
