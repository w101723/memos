# Runtime base path

Status: Unreleased (record `Status: Implemented in <tag>` when it ships)

Date: 2026-12-08

Related: [README deploy section](../../README.md#deploy-under-a-subpath), [`internal/profile`](../../internal/profile/profile.go),
[`server/base_path.go`](../../server/base_path.go), [`server/frontend`](../../server/frontend/frontend.go),
[`web/src/lib/base-path.ts`](../../web/src/lib/base-path.ts).

## Summary

Memos can serve one build below a URL path such as `https://example.com/tools/notes/`. The path is a startup option
(`--base-path` / `MEMOS_BASE_PATH`), so the same image runs at the root or under any prefix.

The prefix is part of the public URL, not of the route table:

- One mount point strips the prefix from every request, and every internal route keeps its root-relative path.
- The entry document is rewritten while it is served; built modules and styles resolve relative to themselves.
- The canonical instance URL carries the prefix, so links the server writes need no extra logic.
- Browser state that belongs to the instance is namespaced by the mount; a root deployment keeps its old keys.

## Decisions

1. **Runtime, not build time.** A build-time `base` would bake one prefix into hashed assets and force one image per
   deployment. The prefix is fixed for the life of the process and never changes at runtime.
2. **One mount point.** `mountAtBasePath` wraps the whole process handler, after client-address resolution and before CORS,
   recovery, the mux, the SPA, the file server, and MCP. A request outside the mount is `404`. A request that spells the
   mount with different percent escapes is `308`-redirected to the canonical form. The health endpoint, the REST API, and
   Connect all live below the prefix.
3. **Escaped canonical path.** `normalizeBasePath` decodes each segment, rejects empty, `.`, `..`, `/`, `\`, control
   characters, and invalid UTF-8, then re-escapes it. `Profile.BasePath` is that escaped form; the mount compares escaped
   prefixes and strips the decoded prefix from `URL.Path`. User content may contain either spelling (a browser address bar
   shows the decoded path), so `TrimAttachmentBasePath` accepts both.
4. **Entry document rewrite, not a rewritten asset base.** `indexWithBasePath` prefixes `href="/` and `src="/` in
   `index.html`, fills the `memos-base-path` meta tag, and rewrites `site.webmanifest` so each mount has its own app
   identity. `experimental.renderBuiltUrl` returns relative URLs for JS and CSS, so hashed chunks and their dependencies do
   not encode the mount path. The rewrite assumes Vite keeps double-quoted `href`/`src` attributes; the frontend build and
   the offline browser suite fail if that changes.
5. **Instance-scoped browser state.** The access token, IndexedDB database, service-worker caches, locks, BroadcastChannels,
   and drafts go through `instanceKey`. Preferences that describe the person rather than the instance (theme, locale, view
   layout, device preferences) stay origin-wide. At the root the prefix is empty, so every key keeps its historical name and
   an upgrade loses nothing. The service worker derives the same prefix from its own script URL and keeps a literal copy,
   because it must stay one self-contained script; a test checks that both copies agree.
6. **Server-derived URLs use the canonical instance URL.** `normalizeInstanceURL` appends the base path when the configured
   URL is only an origin, and rejects a path that does not match. Emails, the sitemap, share links, and copy-link actions
   therefore keep working unchanged.
7. **Cookies and SSO follow the mount.** The refresh cookie uses `BasePath + "/"` when it is set, rotated, and cleared. The
   SSO callback is `BasePath + "/auth/callback"` for the browser redirect and for the server-side redirect URI check.

## Proxy requirement

The reverse proxy must preserve the prefix. Nginx keeps it when `proxy_pass` has no URI; Caddy keeps it with `handle`. A
path-stripping directive (`proxy_pass .../;` or `handle_path`) would mount the app at the origin root and break generated
links. Memos does not read `X-Forwarded-Prefix`; a proxy that strips the prefix would need a rewrite, and then the public
URL and the internal one disagree. The README has both configurations.

## Migration

- Root to a subpath: sync unsent memos first. Browser sessions and offline data are scoped to the new path. An existing
  root-scoped service worker can serve the old shell once; reload after the move, and clear site data if the old app stays.
- A subpath change does not migrate storage from the previous prefix.

## Verification

- `go test ./internal/profile/... ./server/ ./server/frontend/... ./markdown/...`
- `go test ./server/api/ ./server/api/test/`
- `cd web && pnpm lint && pnpm test && pnpm build`
- With the binary running under a prefix: check `/` (404 outside the mount), the redirect for the bare mount, the entry
  document's meta tag and asset URLs, the manifest, Connect/REST/SSE, the refresh cookie path, an attachment image, the
  service worker's offline shell, and an MCP `initialize` + `tools/call`.
