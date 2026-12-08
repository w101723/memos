/**
 * Browser storage, caches, locks, and channels are scoped by origin, so instances that
 * share an origin are separated by this namespace. An instance at the root keeps the
 * unprefixed keys it has always used, so upgrading never loses a session or offline data.
 */
const INSTANCE_STORAGE_NAMESPACE = "memos-instance:";

/** The prefix for one instance's browser keys, from its normalized base path. */
export const instanceStoragePrefix = (basePath: string): string =>
  basePath ? `${INSTANCE_STORAGE_NAMESPACE}${encodeURIComponent(basePath)}:` : "";

/** Whether a key belongs to the instance whose prefix this is. */
export const ownsInstanceStorageKey = (key: string, prefix: string): boolean =>
  prefix ? key.startsWith(prefix) : !key.startsWith(INSTANCE_STORAGE_NAMESPACE);
