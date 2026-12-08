/**
 * The mount path of the service worker, derived from its own script URL:
 * "/sw.js" -> "", "/tools/notes/sw.js" -> "/tools/notes". The page learns the
 * same value from the entry document's meta tag. Kept apart from lib/base-path.ts
 * because a worker has no document to read.
 */
export const workerBasePath = (href: string): string => new URL(".", href).pathname.slice(0, -1);

/**
 * The worker's copy of lib/instance-storage.ts's prefix. The worker must stay one
 * self-contained script, so it cannot share that module with the page; the build
 * fails if this module is ever split out. `tests/base-path.test.ts` checks that both
 * copies produce the same prefix.
 */
export const workerStoragePrefix = (basePath: string): string => (basePath ? `memos-instance:${encodeURIComponent(basePath)}:` : "");
