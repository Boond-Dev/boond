#!/usr/bin/env node
const fs = require('fs')
const path = require('path')

const file = process.argv[2] || 'extension/firefox/manifest.json'
const manifest = JSON.parse(fs.readFileSync(file, 'utf8'))
const allowed = new Set([
    'authenticationInfo', 'bookmarksInfo', 'browsingActivity',
    'financialAndPaymentInfo', 'healthInfo', 'locationInfo',
    'personalCommunications', 'personallyIdentifyingInfo', 'searchTerms',
    'technicalAndInteraction', 'websiteActivity', 'websiteContent'
])

if (manifest.manifest_version !== 3) {
    throw new Error(`${file}: expected manifest_version 3`)
}

const gecko = manifest.browser_specific_settings?.gecko
if (!gecko) {
    throw new Error(`${file}: missing browser_specific_settings.gecko`)
}
if (!gecko.id) {
    throw new Error(`${file}: missing browser_specific_settings.gecko.id`)
}

const consent = gecko.data_collection_permissions
if (!consent || !Array.isArray(consent.required) || consent.required.length === 0) {
    throw new Error(`${file}: missing data_collection_permissions.required`)
}
for (const value of consent.required) {
    if (value === 'none' && consent.required.length > 1) {
        throw new Error(`${file}: "none" cannot be combined with other required data types`)
    }
    if (value !== 'none' && !allowed.has(value)) {
        throw new Error(`${file}: unknown required data type "${value}"`)
    }
}
if (consent.optional !== undefined) {
    if (!Array.isArray(consent.optional)) {
        throw new Error(`${file}: data_collection_permissions.optional must be an array`)
    }
    for (const value of consent.optional) {
        if (!allowed.has(value)) {
            throw new Error(`${file}: unknown optional data type "${value}"`)
        }
    }
}

console.log(`OK ${path.resolve(file)}`)
