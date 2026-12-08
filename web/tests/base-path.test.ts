import { afterEach, describe, expect, it, vi } from "vitest";

const META_NAME = "memos-base-path";

const setBasePath = (value: string) => {
  for (const meta of document.querySelectorAll(`meta[name="${META_NAME}"]`)) meta.remove();
  if (!value) return;
  const meta = document.createElement("meta");
  meta.name = META_NAME;
  meta.content = value;
  document.head.appendChild(meta);
};

/** Imports the modules after the entry document names the mount, as the server serves it. */
const loadMounted = async (value: string) => {
  setBasePath(value);
  vi.resetModules();
  return {
    basePath: await import("@/lib/base-path"),
    storage: await import("@/lib/instance-storage"),
    branding: await import("@/lib/branding"),
    worker: await import("@/sw/worker-base-path"),
  };
};

afterEach(() => {
  setBasePath("");
  vi.resetModules();
});

describe("base path at the root", () => {
  it("leaves paths, storage keys, and branding unchanged", async () => {
    const { basePath, storage, branding, worker } = await loadMounted("");

    expect(basePath.appPath("/api")).toBe("/api");
    expect(basePath.appPathname("/memos/x")).toBe("/memos/x");
    expect(basePath.instanceKey("token")).toBe("token");
    expect(basePath.ownsInstanceStorageKey("memos-theme")).toBe(true);
    expect(basePath.ownsInstanceStorageKey("memos-instance:%2Ftools%2Fnotes:token")).toBe(false);
    expect(storage.instanceStoragePrefix("")).toBe("");
    expect(worker.workerBasePath(`${window.location.origin}/sw.js`)).toBe("");
    expect(branding.DEFAULT_FAVICON).toBe("/favicon.svg?v=bird-blue");
    expect(branding.getCustomLogoUrl("/custom.png")).toBe("/custom.png");
  });
});

describe("base path below a prefix", () => {
  it("prefixes paths and strips the prefix from router paths", async () => {
    const { basePath } = await loadMounted("/tools/notes");

    expect(basePath.appPath("/api")).toBe("/tools/notes/api");
    expect(basePath.appUrl("/api")).toBe(`${window.location.origin}/tools/notes/api`);
    expect(basePath.appPathname("/tools/notes/memos/x")).toBe("/memos/x");
    expect(basePath.appPathname("/tools/notes")).toBe("/");
    expect(basePath.appPathname("/tools/notes2/memos/x")).toBeUndefined();
    expect(basePath.appPathname("/memos/x")).toBeUndefined();
  });

  it("namespaces storage keys per instance", async () => {
    const { basePath, storage } = await loadMounted("/tools/notes");
    const prefix = "memos-instance:%2Ftools%2Fnotes:";

    expect(storage.instanceStoragePrefix("/tools/notes")).toBe(prefix);
    expect(basePath.instanceKey("token")).toBe(`${prefix}token`);
    expect(basePath.ownsInstanceStorageKey(`${prefix}token`)).toBe(true);
    expect(basePath.ownsInstanceStorageKey("memos-instance:%2Fother:token")).toBe(false);
    expect(basePath.ownsInstanceStorageKey("memos-theme")).toBe(false);
  });

  it("derives the same prefix for the page and its service worker", async () => {
    const { basePath, storage, worker } = await loadMounted("/team/%E7%AC%94%E8%AE%B0");
    const workerBasePath = worker.workerBasePath(`${window.location.origin}/team/%E7%AC%94%E8%AE%B0/sw.js`);

    expect(workerBasePath).toBe("/team/%E7%AC%94%E8%AE%B0");
    // The worker and the page keep separate copies of the prefix; they must agree.
    expect(worker.workerStoragePrefix(workerBasePath)).toBe(storage.instanceStoragePrefix("/team/%E7%AC%94%E8%AE%B0"));
    expect(worker.workerStoragePrefix(workerBasePath)).toBe(basePath.instanceKey(""));
  });

  it("moves a root-relative custom logo with the mount, and leaves absolute ones alone", async () => {
    const { branding } = await loadMounted("/tools/notes");

    expect(branding.DEFAULT_FAVICON).toBe("/tools/notes/favicon.svg?v=bird-blue");
    expect(branding.getCustomLogoUrl("/custom.png")).toBe("/tools/notes/custom.png");
    expect(branding.getCustomLogoUrl("/tools/notes/custom.png")).toBe("/tools/notes/custom.png");
    expect(branding.getCustomLogoUrl("https://cdn.example.com/logo.png")).toBe("https://cdn.example.com/logo.png");
    expect(branding.getCustomLogoUrl("//cdn.example.com/logo.png")).toBe("//cdn.example.com/logo.png");
    expect(branding.getCustomLogoUrl("/logo.webp")).toBeUndefined();
    expect(branding.getCustomLogoUrl("")).toBeUndefined();
  });
});
