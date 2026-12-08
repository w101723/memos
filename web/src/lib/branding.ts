import { appPath, basePath } from "@/lib/base-path";

export const DEFAULT_FAVICON = appPath("/favicon.svg?v=bird-blue");

// Earlier versions persisted /logo.webp when restoring the default profile.
// Treat built-in URLs as defaults so those instances also get the themeable SVG.
export const getCustomLogoUrl = (logoUrl?: string): string | undefined => {
  if (!logoUrl || logoUrl === "/logo.webp" || logoUrl === "/logo.svg") return undefined;
  // An administrator stores this URL, so it may be absolute, protocol-relative, or a
  // root-relative path. Only the last one moves with the mount; a value that already
  // names the mount is left alone.
  if (!logoUrl.startsWith("/") || logoUrl.startsWith("//")) return logoUrl;
  if (basePath && (logoUrl === basePath || logoUrl.startsWith(`${basePath}/`))) return logoUrl;
  return appPath(logoUrl);
};
