# Boond web client

This directory contains a **connection-only patch** of the upstream Raindrop.io
web client (v5.8.6), plus a prebuilt static bundle.

The UI, layout, routes, and components are untouched. The patch changes only:

- API origin -> `BOOND_API_URL` / runtime `window.BOOND_CONFIG.apiUrl`
- app origin -> `BOOND_APP_URL` / runtime `window.BOOND_CONFIG.appUrl`
- public-page links -> path-style `/p/{username}/{slug}-{id}` on the Boond host
- login redirect host allowlist
- CSP and preconnect hosts
- disables upstream analytics/Sentry in self-hosted builds
- adds `/config.js` for runtime server selection

## Prebuilt bundle

`web/build/` is ready to serve. It is built with the Boond host in the CSP and
uses `config.js` for the API URL.

Edit `web/build/config.js` after deploying:

```js
window.BOOND_CONFIG = {
  apiUrl: "",                    // empty = same origin as this page
  appUrl: "",                    // empty = same origin
  publicPageBase: "",            // empty = same origin
  appHost: ""                    // optional redirect-host override
};
```

For the current deployment, same-origin works:

```text
https://boond.003274.xyz/       -> static app
https://boond.003274.xyz/v1/    -> Boond API
```

Then no API URL is needed in `config.js`.

## Caddy

```caddyfile
boond.003274.xyz {
    @boond path /v1/* /rest/v1/* /media/* /p/* /healthz /readyz /robots.txt /sitemap.xml
    handle @boond {
        reverse_proxy 127.0.0.1:4000
    }

    handle {
        root * /home/ubuntu/boond/web/build
        try_files {path} /index.html
        file_server
    }
}
```

The SPA routes (`/my/*`, `/settings/*`, `/add`) are served by `try_files`.
`/v1`, `/media`, `/p`, and health checks go to Boond.

## Rebuilding from upstream

The patch is supplied as complete replacement files in `web/overrides/`:

```sh
git clone https://github.com/raindropio/app.git /tmp/raindrop-app
cd /tmp/raindrop-app
git checkout 5.8.6            # or the matching upstream tag

# copy only the connection overrides
cp -R /path/to/boond/web/overrides/. .

npm ci --ignore-scripts
npm run build
```

Build environment:

```sh
export BOOND_SELFHOST=true
export BOOND_CSP_HOSTS=https://boond.003274.xyz
# Optional if you want to bake a specific API host instead of using config.js:
# export BOOND_API_URL=https://boond.003274.xyz
```

Result:

```text
dist/web/prod/
```

Copy it to `web/build/` and add `config.js`.

PowerShell equivalent:

```powershell
.\web\apply-overrides.ps1 -AppDir C:\src\raindrop-app
```

## Separate app and API origins

If the app is at `https://app.example.com` and Boond at `https://api.example.com`,
set:

```js
window.BOOND_CONFIG = {
  apiUrl: "https://api.example.com",
  appUrl: "https://app.example.com",
  publicPageBase: "https://api.example.com",
  appHost: "app.example.com"
};
```

Then configure Boond:

```dotenv
BOOND_PUBLIC_URL=https://api.example.com
BOOND_API_URL=https://api.example.com
BOOND_APP_URL=https://app.example.com
BOOND_MEDIA_URL=https://api.example.com/media
BOOND_ALLOWED_ORIGINS=https://app.example.com
BOOND_COOKIE_DOMAIN=.example.com
BOOND_SECURE_COOKIES=true
```

Cookies are cross-site in that setup; use a subdomain of the same registrable
domain so `SameSite=Lax` cookies are sent.

## License

The upstream Raindrop.io web client is MIT licensed; see `LICENSE.md`.
This patch is unofficial and is not affiliated with Raindrop.io.
