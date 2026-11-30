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

function draw(pack, glyph) {
    const size = 128
    const canvas = document.createElement('canvas')
    canvas.width = size
    canvas.height = size
    const ctx = canvas.getContext('2d')
    if (!ctx)
        return null
    ctx.clearRect(0, 0, size, size)
    ctx.textAlign = 'center'
    ctx.textBaseline = 'middle'
    ctx.font = `112px "${family(pack)}"`
    ctx.fillText(glyph, size/2, size/2 + 4)
    return canvas
}

// Convert a font glyph into a PNG File so it can go through the normal cover
// upload endpoint. Covers are stored as URLs; a data: URL is rejected by the
// server's media URL validator.
export async function toFile(pack, glyph, title='icon') {
    if (!pack || !glyph || !(await load(pack)))
        return null

    const canvas = draw(pack, glyph)
    if (!canvas || typeof File === 'undefined')
        return null

    const blob = await new Promise(resolve=>canvas.toBlob(resolve, 'image/png'))
    if (!blob)
        return null

    const name = String(title || 'icon')
        .replace(/[^a-z0-9._-]+/gi, '-')
        .replace(/^-+|-+$/g, '')
        .slice(0, 48) || 'icon'

    return new File([blob], `${name}.png`, { type: 'image/png' })
}
