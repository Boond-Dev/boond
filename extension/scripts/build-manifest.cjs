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
fs.writeFileSync(path.join(outDir, 'manifest.json'), code)
console.log(`wrote ${path.join(outDir, 'manifest.json')}`)
