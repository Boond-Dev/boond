import React, { useState, useCallback } from 'react'
import t from '~t'
import browser from '~target/extension/browser'

import { Title, Label, SubLabel, Text, Separator } from '~co/common/form'
import Button from '~co/common/button'
import { Error } from '~co/overlay/dialog'

function normalizeServerURL(raw) {
    let value = String(raw || '').trim()
    if (!value)
        throw new Error('Enter your Boond server URL')
    if (!/^[a-z]+:\/\//i.test(value))
        value = 'https://' + value

    let url
    try {
        url = new URL(value)
    } catch (e) {
        throw new Error('That is not a valid URL')
    }
    if (url.protocol !== 'http:' && url.protocol !== 'https:')
        throw new Error('Use an http:// or https:// URL')
    return url.origin
}

export default function SettingsExtensionServer() {
    const current = (typeof localStorage !== 'undefined' && localStorage.getItem('boond_server_url')) || ''
    const [value, setValue] = useState(current || 'https://')
    const [saving, setSaving] = useState(false)

    const save = useCallback(async ()=>{
        if (saving)
            return
        setSaving(true)
        try {
            const origin = normalizeServerURL(value)
            const host = new URL(origin).hostname
            const granted = await browser.permissions.request({ origins: [`*://${host}/*`] })
            if (!granted)
                throw new Error('Allow access to this server to continue')

            let response
            try {
                response = await fetch(origin + '/healthz', { credentials: 'include' })
            } catch (e) {
                throw new Error('Could not reach that Boond server')
            }
            if (!response.ok)
                throw new Error('That URL did not respond like a Boond server')

            localStorage.setItem('boond_server_url', origin)
            await browser.storage.local.set({ boond_server_url: origin })
            window.location.reload()
        } catch (e) {
            Error(e)
            setSaving(false)
        }
    }, [value, saving])

    return (
        <>
            <Title>Server</Title>
            <Label>Boond server URL</Label>
            <Text
                type='url'
                value={value}
                disabled={saving}
                autoComplete='url'
                spellCheck='false'
                placeholder='https://api.example.com'
                onChange={e=>setValue(e.target.value)} />
            <SubLabel>
                {current ? `Currently connected to ${current}` : 'No server configured yet.'}
                {' '}The API origin, not the web app origin. Changing it reloads the extension.
            </SubLabel>
            <div style={{marginTop: 10}}>
                <Button
                    variant='primary'
                    disabled={saving}
                    onClick={save}>
                    {saving ? 'Saving…' : 'Save and reconnect'}
                </Button>
            </div>
            <Separator />
        </>
    )
}

