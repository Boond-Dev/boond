import s from './items.module.styl'
import React from 'react'
import Lazy from '~co/virtual/lazy'
import { family, load, toFile } from './iconfont'

export default class CollectionPickerIconItems extends React.Component {
    onIconClick = async (e)=>{
        e.preventDefault()
        const el = e.currentTarget
        const pack = el.getAttribute('data-pack')
        const glyph = el.getAttribute('data-glyph')
        const png = el.getAttribute('data-link')

        // A server-provided image URL can be saved directly. Font-pack icons
        // are rendered to PNG first and go through the cover upload endpoint,
        // because collection covers must be http(s) URLs.
        if (png) {
            await this.props.onLink(png)
        } else if (pack && glyph) {
            const file = await toFile(pack, glyph, el.getAttribute('title'))
            if (!file)
                return
            await this.props.onFile(file)
        } else {
            return
        }
    }

    getTemplateKey = ({ title })=>title

    renderTemplate = ({ title, icons=[] }, index)=>(
        <div className={s.template} key={index}>
            <div className={s.section}>
                {title}
            </div>

            <div className={s.icons}>
                {icons.map(this.renderIcon)}
            </div>
        </div>
    )

    renderIcon = ({ png, glyph, pack, title }, index)=>{
        if (glyph && pack)
            load(pack)
        return (
            <a key={index} className={s.icon} href='' title={title}
                data-link={png || ''} data-glyph={glyph || ''} data-pack={pack || ''}
                onClick={this.onIconClick}>
                {png
                    ? <img src={png} crossOrigin='anonymous' loading='lazy' alt='' />
                    : <span className={s.glyph} style={{ fontFamily: `"${family(pack)}"` }}>{glyph}</span>}
            </a>
        )
    }

    render() {
        return (
            <div className={s.wrap}>
                <Lazy 
                    data={this.props.items}
                    keyExtractor={this.getTemplateKey}
                    initialNumToRender={1}>
                    {this.renderTemplate}
                </Lazy>
            </div>
        )
    }
}
