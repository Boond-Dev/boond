import { API_ENDPOINT_URL } from '~data/constants/app'

const loaded = new Map()

export function family(pack) {
    return `boond-icon-${pack}`
}

export function load(pack) {
    if (loaded.has(pack))
        return loaded.get(pack)

    const promise = (async ()=>{
        if (typeof FontFace === 'undefined')
            return false
        const face = new FontFace(family(pack), `url(${API_ENDPOINT_URL}icons/font/${pack})`)
        document.fonts.add(face)
        await face.load()
        return true
    })().catch(()=>false)

    loaded.set(pack, promise)
    return promise
}

export async function toDataURL(pack, glyph) {
    await load(pack)
    const size = 128
    const canvas = document.createElement('canvas')
    canvas.width = size
    canvas.height = size
    const ctx = canvas.getContext('2d')
    if (!ctx)
        return ''
    ctx.clearRect(0, 0, size, size)
    ctx.textAlign = 'center'
    ctx.textBaseline = 'middle'
    ctx.font = `112px "${family(pack)}"`
    ctx.fillText(glyph, size/2, size/2 + 4)
    return canvas.toDataURL('image/png')
}
