#!/usr/bin/env node
const fs = require('fs')
const path = require('path')

const [appDir, outDir, vendor = 'chrome'] = process.argv.slice(2)
if (!appDir || !outDir) {
    console.error('usage: build-manifest.cjs <app-dir> <output-dir> [chrome|firefox]')
    process.exit(2)
}

const manifest = require(path.resolve(appDir, 'src/target/extension/manifest/index.js'))
fs.mkdirSync(outDir, { recursive: true })
const emitFile = (name, data) => {
    const file = path.join(outDir, name)
    fs.mkdirSync(path.dirname(file), { recursive: true })
    fs.writeFileSync(file, data)
}
const { code } = manifest({ vendor, production: true }, { emitFile })
const json = JSON.parse(code)

// Browser manifests require numeric dot-separated versions. The public
// Boond version is stored separately in extension/version.json so AMO/Chrome
// uploads get a new version while the display label uses vUpstream-vOurversion.
const versionInfo = require(path.resolve(__dirname, '..', 'version.json'))
json.version = versionInfo.manifest
if (vendor !== 'firefox')
    json.version_name = versionInfo.display

// The saved-page indicator needs the active tab URL. Upstream keeps `tabs`
// optional, but without it the badge map never loads. Make it a required
// permission so the checkmark works immediately after install/update.
json.permissions = [...new Set([...(json.permissions || []), 'tabs'])]
json.optional_permissions = (json.optional_permissions || []).filter(p => p !== 'tabs')

// Store/install icons use the dedicated extension icon, not the project logo
// used by the web app. Overwrite the upstream-emitted brand icons in place so
// both browsers keep their existing manifest paths.
for (const size of ['16', '32', '48', '128']) {
    const source = path.join(appDir, 'src/assets/target/extension', `icon_${size}.png`)
    fs.writeFileSync(path.join(outDir, 'assets', `icon_${size}.png`), fs.readFileSync(source))
}

// This is a separate, self-hosted-compatible client, not the upstream product.
// Use the project name and homepage in store listings.
json.name = 'Boond'
json.short_name = 'Boond'
json.homepage_url = 'https://github.com/boond-dev/server'

// AMO requires this for new Firefox submissions. Keep the declaration in our
// build policy rather than editing the vendored upstream manifest.
if (vendor === 'firefox') {
    const gecko = json.browser_specific_settings?.gecko || {}
    if (process.env.BOOND_FIREFOX_ID)
        gecko.id = process.env.BOOND_FIREFOX_ID
    if (process.env.BOOND_EXTENSION_AUTHOR)
        json.author = process.env.BOOND_EXTENSION_AUTHOR
    gecko.data_collection_permissions = {
        required: [
            'authenticationInfo',
            'bookmarksInfo',
            'browsingActivity',
            'personallyIdentifyingInfo',
            'websiteContent'
        ]
    }
    json.browser_specific_settings = {
        ...(json.browser_specific_settings || {}),
        gecko
    }
}

fs.writeFileSync(path.join(outDir, 'manifest.json'), JSON.stringify(json, null, 2))
console.log(`wrote ${path.join(outDir, 'manifest.json')}`)


