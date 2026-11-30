import React, { useState } from 'react'
import { useDispatch } from 'react-redux'
import { API_ENDPOINT_URL } from '~data/constants/app'
import Api from '~data/modules/api'
import { load } from '~data/actions/backups'

import { Item, ItemIcon, ItemTitle } from '~co/common/list'
import Icon from '~co/common/icon'
import { LongDateTime } from '~modules/format/date'
import Button, { ButtonsGroup } from '~co/common/button'

export default function SettingsBackupsFilesItem({ _id, created, destination, remoteError }) {
    const dispatch = useDispatch()
    const [busy, setBusy] = useState(false)
    const [error, setError] = useState('')
    const remote = destination && destination != 'local'

    const upload = async () => {
        setBusy(true)
        try {
            await Api._post(`backup/${_id}/s3`, {})
            dispatch(load())
        } finally {
            setBusy(false)
        }
    }

    const removeRemote = async () => {
        if (!confirm('Remove this backup from S3?'))
            return
        setBusy(true)
        try {
            await Api._del(`backup/${_id}/s3`)
            dispatch(load())
        } finally {
            setBusy(false)
        }
    }

    return (
        <Item title={error || remoteError || undefined}>
            <ItemIcon><Icon name='cache_ready' /></ItemIcon>
            <ItemTitle><LongDateTime date={created}/></ItemTitle>

            <ButtonsGroup>
                <Button href={`${API_ENDPOINT_URL}backup/${_id}.html`} download>
                    <Icon name='download' size='micro' />
                    HTML
                </Button>

                <Button href={`${API_ENDPOINT_URL}backup/${_id}.csv`} download>
                    <Icon name='download' size='micro' />
                    CSV
                </Button>

                {remote ? (
                    <Button disabled={busy} onClick={removeRemote}>
                        Remove S3
                    </Button>
                ) : (
                    <Button disabled={busy} onClick={upload}>
                        Upload S3
                    </Button>
                )}
            </ButtonsGroup>
        </Item>
    )
}

