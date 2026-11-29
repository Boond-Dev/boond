# Client compatibility

This chapter plans how the official Raindrop.io clients can be pointed at Boond.
The web client connection patch is implemented in [`../web/`](../web/README.md):
the UI is unchanged, with only API/app/public URL constants, runtime `/config.js`,
redirect hosts, CSP hosts, and upstream telemetry disabled. Extension, desktop, and
Android patches remain future work; the server exposes the knobs and aliases they need.

## 1. Hard-coded hosts and URLs

### 1.1 Web app / extensions (`raindropio/app`)

| Constant / URL | Value | File |
| --- | --- | --- |
| `APP_DOMAIN` | `raindrop.io` | `src/data/constants/app.js#L2` |
| `APP_BASE_URL` | `https://raindrop.io` | `src/data/constants/app.js#L5` |
| `WORKERS_BASE_URL` | `https://rdl.ink` | `src/data/constants/app.js#L6` |
| `LEGACY_WORKERS_BASE_URL` | `https://stella.raindrop.io` | `src/data/constants/app.js#L7` |
| `API_ENDPOINT_URL` | `https://api.raindrop.io/v1/` | `src/data/constants/app.js#L13` |
| `FAVICON_URL` | `https://rdl.ink/favicon` | `src/data/constants/app.js#L16` |
| `RENDER_URL` | `https://rdl.ink/render` | `src/data/constants/app.js#L17` |
| `PREVIEW_URL` | `https://preview.systems` | `src/data/constants/app.js#L18` |
| `BETA_AI_URL` | `https://beta-ai.raindrop.io/ai` | `src/data/constants/app.js#L19` |
| `RECAPTCHA_SITE_KEY` | Google key | `src/data/constants/app.js#L10` |
| app index/search/import | `https://app.raindrop.io/...` | `src/config/links.js#L12-L15` |
| home/blog/download | `https://raindrop.io/...` | `src/config/links.js#L17-L21` |
| help | `https://help.raindrop.io/...` | `src/config/links.js#L22-L53` |
| pro buy/frame/compare | `https://raindrop.io/pro...` | `src/config/links.js#L55-L62` |
| developer docs | `https://developer.raindrop.io` | `src/config/links.js#L64-L68` |
| public collection link | `https://{username}.raindrop.page/...` | `src/co/collections/sharing/public/link.js#L12` |
| public embed/RSS | `https://{username}.raindrop.page/...` | `src/co/collections/sharing/public/footer.js#L12-L14` |
| public page whitelist | `*.raindrop.io` | `src/routes/account/redirect.js#L26-L31` |
| extension welcome fetch | `https://api.raindrop.io/v1/user` | `src/assets/target/extension/welcome/logic.js#L67` |
| Safari cookie apex | derived from API host | `src/target/extension/background/fix-safari-profile-cookies.js#L23-L26` |
| manifest homepage | `https://app.raindrop.io` | `src/target/extension/manifest/index.js#L28` |
| manifest host permission | `*://api.raindrop.io/*` (Firefox) | `.../manifest/index.js#L102-L107` |

### 1.2 Desktop

| Item | Value | File |
| --- | --- | --- |
| embedded web app | local `webapp/dist/electron/prod/index.html` | `src/window.mjs#L62-L66` |
| login link | `https://api.raindrop.io/v1/auth/jwt?done_uri=rnio://account/jwt` | `app:src/routes/account/electron/index.js#L30` |
| deep link scheme | `rnio` | `src/deeplink.mjs#L4` |
| external navigation | any non-same-host URL opens in browser | `src/navigation.mjs#L40-L45` |
| auto-update | `electron-updater` default feed | `src/update.mjs#L19-L27` |

### 1.3 Android

| Item | Value | File |
| --- | --- | --- |
| API base | `https://api.raindrop.io/v1/` | `src/data/constants/app.js#L13` |
| app/site links | `https://app.raindrop.io/...`, `https://raindrop.io` | `src/config.js#L1-L32` |
| Google client | `GOOGLE_CLIENT_ID_ANDROID` env | `.env.example`; `screens/auth/native/google.js#L7` |
| Apple client | `APPLE_SIGN_IN_CLIENT_ID` env | `.env.example` |
| deep link | `rnio://` | `android/app/src/main/AndroidManifest.xml#L30-L35` |
| cleartext | `usesCleartextTraffic=true` | `AndroidManifest.xml#L15` |
| FCM registration | `POST user/connect/fcm_device` | `src/push-notifications.js#L13-L16` |
| user agent | `Raindrop/<version> (Android <ver>)` | `NetworkGuard.kt#L55-L57` |
| reader URL | `API_ENDPOINT_URL raindrop/preview/...` | `screens/browser/internal/webview.js#L16-L19` |

## 2. The path-prefix problem

- All official clients call `/v1/...` (`API_ENDPOINT_URL` ends in `/v1/`).
- The developer site documents `/rest/v1/...`.
- OAuth docs show `https://raindrop.io/oauth/...` and
  `https://api.raindrop.io/v1/oauth/...`.

Boond MUST serve:

```
data:   /v1/*            /rest/v1/*
oauth:  /oauth/*         /v1/oauth/*         /rest/v1/oauth/*
static: /                 (optional SPA)
```

Do not 301 between prefixes; clients do not follow redirects for API POSTs reliably.
Register the same handler twice or strip both prefixes in middleware.

## 3. Origin strategies

### Strategy A — patch constants (recommended)

Rewrite each client's base URL to `https://boond.example.com/v1/` (or a subdomain) and
build the app with the new origin. Pros: clean, no DNS tricks, works with any host.
Cons: must rebuild/sign each client; extensions/store distribution; Safari Xcode
project; Android APK; desktop installer.

### Strategy B — reverse-proxy/DNS shim

Keep `api.raindrop.io`, `app.raindrop.io`, `up.raindrop.io`, `rdl.ink`,
`*.raindrop.page` resolving to the Boond deployment (via hosts file, internal DNS, or a
proxy) and terminate TLS with a certificate for those names. Pros: no client rebuild.
Cons: cannot legally/technically obtain certificates for domains you do not control;
unsafe for public deployments; breaks if the real domains are used. Only suitable for a
local lab or a device with a custom DNS/proxy.

### Strategy C — build-time environment overrides

Add `BOOND_API_URL` etc. to the webpack/React Native configs and default them to the
official values. Pros: one codebase builds for both. Cons: still requires a client
patch/build; the constants are currently hard-coded, so a patch is needed either way.

**Recommendation:** Strategy A for production; Strategy B only for testing on a device
you control; Strategy C as the implementation style of the patch (so upstream builds
still work).

## 4. Cookie and origin model

The clients send cookies cross-origin (`credentials: include`,
`app:src/data/modules/api.js#L173-L176`). For a self-hosted deployment:

### 4.1 Same registrable domain (best)

```
https://app.example.com   (patched web app)
https://api.example.com   (Boond API)
```

Set `BOOND_COOKIE_DOMAIN=.example.com`. The cookie is sent to both; `SameSite=Lax`
works for top-level navigation and same-site fetch. CORS allowlist includes the app
origin.

### 4.2 Single origin

```
https://example.com/         (app)
https://example.com/v1/      (API, reverse-proxied)
```

Host-only cookie; no CORS needed for same-origin; simplest. The app's `API_ENDPOINT_URL`
must be relative (`/v1/`) or same-origin absolute. Extensions can access it with host
permission.

### 4.3 Different sites

```
https://app.example.net
https://api.example.org
```

Cookies are third-party; Safari/ITP and Chrome third-party cookie restrictions break
login. Requires `SameSite=None; Secure` and still may fail. **Do not design for this.**
Use subdomains of one registrable domain or a single origin.

### 4.4 Extension origins

Chrome extensions fetch with `credentials: include`; the request `Origin` is
`chrome-extension://<id>`. Boond's CORS allowlist must include that origin or a
configured prefix. Firefox uses `moz-extension://<uuid>`; Safari uses
`safari-web-extension://<id>`. If you cannot know the ID ahead of time, allow a
configured list and document it. Do not use `Access-Control-Allow-Origin: *` with
credentials.

### 4.5 Safari

Safari 17+ profiles can have broken extension cookie jars. The client has a workaround
(`fix-safari-profile-cookies.js`). Boond should:
- serve the API on a subdomain of the app's registrable domain;
- set `SameSite=Lax`, not `None`;
- avoid redirect chains that lose cookies;
- test the patched Safari build separately.

## 5. Login and redirects

### 5.1 Web form login

The form posts to `${API_ENDPOINT_URL}auth/email/login` with `redirect` hidden
(`app:src/routes/account/login/index.js#L28`, `#L66`). Boond must:

- accept form-encoded body;
- set the cookie on the API origin (parent domain if configured);
- 303 to the validated `redirect` or app root.

If the app and API are on different origins, the redirect is a top-level navigation, so
`SameSite=Lax` cookies are sent on the subsequent app request. The login response's
`Set-Cookie` is accepted on the API response even cross-origin because it is a
top-level form POST (not fetch). Test this with the exact deployment.

### 5.2 `redirect` allowlist

The app stores `redirect` in sessionStorage and validates it against
`*.raindrop.io` (`app:src/routes/account/redirect.js#L26-L31`). Patch this to allow the
Boond app origin. Server-side, validate `redirect` to the app origin or a relative
path; never redirect to an arbitrary host (open redirect).

### 5.3 OAuth app authorization

External OAuth clients use `/oauth/authorize` on the site origin or API origin. For a
patched client, the developer console is inside the app; the generated authorize URL
must point to Boond. Boond should generate absolute URLs from `BOOND_PUBLIC_URL`, not
hard-code `raindrop.io`.

### 5.4 Desktop JWT

The desktop build must change the login URL to
`https://api.example.com/v1/auth/jwt?done_uri=rnio://account/jwt`. The API must allow
`rnio` and 303/302 to it. The desktop's deep-link handler passes everything after
`rnio:/` to the app hash; the app calls `POST /auth/jwt`. Test on Windows/macOS/Linux;
protocol registration differs.

### 5.5 Android native login

Change `GOOGLE_CLIENT_ID_ANDROID` / `APPLE_SIGN_IN_*` to the Boond deployment's OAuth
apps. Boond's native endpoints must accept the same query parameters the app sends:
`?access_token=…` for Google, `?code=…&identity_token=…&display_name=…` for Apple.
The Google web client ID must be a "Web application" type (the app comments say this).
The Android package/SHA-1 must be registered in Google Cloud.

## 6. API/AJAX compatibility

- Keep the `Content-Type` expectations: JSON for API, multipart for uploads.
- Keep `credentials: include`; do not switch to a bearer-only scheme.
- Keep the `auth:false` convention on 401; the client treats it as logout.
- Keep `result`/`item`/`items` envelopes; do not wrap in `data`.
- Keep 200 for actions; the client checks `result`.
- Keep `count` on list responses; the UI uses it for infinite scroll.
- Keep `lastAction`/`version` fields.
- Keep `perpage=40` working.
- Keep `sort` values exactly; invalid fallback `-created`.
- Keep the extension's `text/plain` `raindrops/links` format.
- Keep `?html`, `?json=1`, `?download` query switches.

## 7. Media and public URLs

The server returns absolute URLs. For self-host:

- Set `BOOND_MEDIA_URL=https://media.example.com` or `https://example.com/media`.
- Patch `WORKERS_BASE_URL`/`RENDER_URL`/`FAVICON_URL` to Boond equivalents:
  `https://example.com/favicon`, `https://example.com/render`.
- The patched app should use `BOOND_PUBLIC_PAGE_BASE` for public links instead of
  `https://{user.name}.raindrop.page`.
- If wildcard DNS/TLS is unavailable, use path-style public pages and patch
  `SharingLink`/`SharingFooter`.
- CSP: add the media/render hosts to `app:src/config/csp.js`; the current value only
  allows `app.raindrop.io`, gstatic, recaptcha, and Sentry.

## 8. Extension-specific patch list

1. `src/data/constants/app.js`: API/app/worker/AI URLs.
2. `src/config/links.js`: app/help/pro/dev URLs; remove AI/pro.
3. `src/target/extension/manifest/index.js`: add `*://api.example.com/*` and
   `*://app.example.com/*` to `host_permissions`; keep `optional_host_permissions` for
   page access. Firefox needs the API host to send cookies.
4. `src/target/extension/background/fix-safari-profile-cookies.js`: APEX derivation
   works if the API is `api.example.com` and the app is `app.example.com`; if both are
   the same host, the cookie mirror still works, but test.
5. `src/routes/account/redirect.js`: allow the Boond app origin.
6. `src/co/collections/sharing/public/link.js` and `footer.js`: configurable public base.
7. `src/target/extension/background/links.js`: no change; `raindrops/links` is server-side.
8. `src/assets/target/extension/welcome/logic.js`: hard-coded `/v1/user` fetch; change
   to the configured API URL.
9. Remove AI menu items/settings (`stella`, `ask`, AI suggestions).
10. Rebuild each vendor package; Safari Xcode project; store submission is out of scope.

## 9. Desktop patch list

1. `src/window.mjs`: load the patched webapp build; keep local file origin (cookies for
   `file://`? Electron uses a custom session; the app calls the API with cookies, which
   are stored in the Electron session for the API domain; test).
2. `src/navigation.mjs`: allow the Boond app/API hosts; keep external links opening in
   the browser.
3. `src/deeplink.mjs`: scheme can remain `rnio`; done_uri points to Boond.
4. `src/update.mjs`: disable auto-update or point to an operator-controlled feed; never
   silently update from Raindrop.io.
5. Patch the webapp constants as in §1.1, especially `auth/jwt`.
6. Rebuild/sign installers; auto-update signing keys.

## 10. Android patch list

1. `src/data/constants/app.js`: API/app/worker URLs.
2. `src/config.js`: help/site/pro links; remove AI (`stella`).
3. `.env`: Google/Apple client IDs, redirects.
4. `AndroidManifest.xml`: deep link scheme/host; cleartext only for local dev.
5. `NetworkGuard.kt`: User-Agent can stay; update if the API host changes.
6. `screens/auth/native/google.js` / `apple.ios.js`: provider config.
7. `push-notifications.js` + `FCM.kt`: use the operator's FCM project or disable push.
8. Remove IAP (`react-native-iap`) and Pro screens.
9. Rebuild APK/AAB; signing; Play Store is out of scope.
10. Certificate pinning: none found; if added, update pins.

## 11. Server compatibility contract

Boond MUST provide:

| Requirement | Setting/behaviour |
| --- | --- |
| API prefix aliases | `/v1`, `/rest/v1` |
| OAuth aliases | `/oauth`, `/v1/oauth`, `/rest/v1/oauth` |
| Configurable origins | `BOOND_PUBLIC_URL`, `API_URL`, `APP_URL`, `MEDIA_URL` |
| Cookie domain | `BOOND_COOKIE_DOMAIN` |
| CORS | `BOOND_ALLOWED_ORIGINS` incl. extension origins; credentials |
| Redirect allowlist | app origin, `rnio`, `raindrop`, `rniomacsafari` |
| Absolute URLs | all from config; no hard-coded raindrop.io |
| Public pages | wildcard subdomain or path fallback; configurable base |
| Media | `/media` handler or S3/CDN base |
| Favicon/render | `/favicon`, `/render` (optional) |
| Auth failure | `401` + `auth:false` |
| Envelopes | exact legacy shapes |
| Static app | optional serving of the patched SPA |
| Health | `/healthz`, `/readyz` |

## 12. Conformance harness

Use Playwright for web/extension and Appium/Detox for mobile:

1. **Web login**: open patched app, log in with email/password, assert cookie and
   `/user` call, load `/my/0`.
2. **Create bookmark**: paste URL, save, assert item appears and parse completes.
3. **Search**: query text/operator, assert results; filter sidebar counts.
4. **Trash/restore**: delete, open Trash, restore, assert.
5. **Sharing**: create invite link, second user joins, roles enforced.
6. **Upload**: 10 MB PDF uploads, downloads, appears in `file:true`.
7. **Export**: HTML/CSV/TXT/ZIP download and parse.
8. **Cache**: archive ready, open, `?json=1`, download.
9. **Extension save**: load fixture page, click save, badge changes, highlights sync.
10. **Desktop JWT**: login handoff opens app, session works, upload works.
11. **Android**: email + Google login, list/search/edit, upload, FCM registration,
    reader.

Intercept network in Playwright to assert exact paths and payloads. Use a fixture
account seeded by an admin command. Run against a disposable Compose stack.

## 13. Blockers and decisions

- Wildcard TLS for `*.example.com` public pages; if unavailable, use path pages and
  patch the two link components.
- Extension IDs for CORS; if the ID changes per build, configure a prefix or a fixed
  unpacked ID.
- OAuth provider credentials for Google/Apple; without them, native login returns 501.
- Store signing/distribution is outside this project; document that users must build
  unsigned/dev clients or sideload.
- The official update feeds must be disabled in self-hosted builds to avoid pulling
  Raindrop.io binaries.
- Legal: do not redistribute Raindrop.io trademarks/assets; the patched clients remain
  under their original licenses. This repository only specifies server behaviour.
