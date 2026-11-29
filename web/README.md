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

This is the setup for a frontend domain such as
`https://boond-site.003274.xyz` with the API at
`https://boond.003274.xyz`.

### Build and run the web container

The repository includes [`Dockerfile`](Dockerfile), [`nginx.conf`](nginx.conf),
[`compose.yml`](compose.yml), and the GitHub workflow
[`build-web.yml`](../.github/workflows/build-web.yml).

Easiest path — use the dedicated Compose stack:

```sh
cd web
cp .env.example .env
# edit web/.env: set BOOND_API_URL to your API origin
docker compose pull
docker compose up -d
```

It listens on `127.0.0.1:3000` by default; point Charon at that. The dedicated
Compose project is named `boond-site`, so it does not conflict with the API stack.

Or run the image directly:

```sh
docker run --rm -p 3000:80 \
  -e BOOND_API_URL=https://boond.003274.xyz \
  -e BOOND_APP_URL=https://boond-site.003274.xyz \
  -e BOOND_PUBLIC_PAGE_BASE=https://boond.003274.xyz \
  -e BOOND_APP_HOST=boond-site.003274.xyz \
  ghcr.io/driftywinds/boond-site:latest
```

Build it locally:

```sh
docker build -t boond-site:dev web
```

The entrypoint writes `/config.js` at container startup, so the same image can be
pointed at any Boond server without rebuilding.

The workflow publishes:

```text
ghcr.io/driftywinds/boond-site:latest
ghcr.io/driftywinds/boond-site:web-v0.1.0
```

Point Charon at the container port `80` for `boond-site.003274.xyz`.

### Server `.env` changes

On the Boond server, add or change:

```dotenv
BOOND_PUBLIC_URL=https://boond.003274.xyz
BOOND_API_URL=https://boond.003274.xyz
BOOND_APP_URL=https://boond-site.003274.xyz
BOOND_MEDIA_URL=https://boond.003274.xyz/media
BOOND_PUBLIC_PAGE_DOMAIN=boond.003274.xyz

# The browser origin that calls the API.
BOOND_ALLOWED_ORIGINS=https://boond-site.003274.xyz

# Both hosts are subdomains of 003274.xyz, so a parent-domain cookie is same-site.
BOOND_COOKIE_DOMAIN=.003274.xyz
BOOND_SECURE_COOKIES=true
```

Recreate the server container so the cookie/CORS settings apply:

```sh
docker compose up -d --force-recreate boond
```

Existing sessions and host-only cookies are invalid after changing the cookie domain;
sign in again.

The API origin and app origin must share a registrable domain. If they do not,
`SameSite=Lax` cookies will not be sent on the cross-site API calls; that setup needs
an explicit cookie/CSRF design, not just CORS.

### Verify

```sh
curl -i -X OPTIONS https://boond.003274.xyz/v1/auth/email/login \
  -H 'Origin: https://boond-site.003274.xyz' \
  -H 'Access-Control-Request-Method: POST'

curl -I https://boond-site.003274.xyz/
```

The first should return `204` with:

```text
Access-Control-Allow-Origin: https://boond-site.003274.xyz
Access-Control-Allow-Credentials: true
```

Then open the site, sign in, and confirm collection/raindrop writes work.

### Runtime `config.js`

The container entrypoint generates:

```js
window.BOOND_CONFIG = {
  apiUrl: "https://boond.003274.xyz",
  appUrl: "https://boond-site.003274.xyz",
  publicPageBase: "https://boond.003274.xyz",
  appHost: "boond-site.003274.xyz"
};
```

If you do not use the container, set these values directly in
`web/build/config.js`.

## License

The upstream Raindrop.io web client is MIT licensed; see `LICENSE.md`.
This patch is unofficial and is not affiliated with Raindrop.io.
