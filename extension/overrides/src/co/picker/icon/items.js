import s from './items.module.styl'
import React from 'react'
import Lazy from '~co/virtual/lazy'
import { family, load, toDataURL } from './iconfont'

export default class CollectionPickerIconItems extends React.Component {
    onIconClick = async (e)=>{
        e.preventDefault()
        const el = e.currentTarget
        const pack = el.getAttribute('data-pack')
        const glyph = el.getAttribute('data-glyph')
        const link = el.getAttribute('data-link') || (pack && glyph && await toDataURL(pack, glyph))
        if (!link)
            return
        await this.props.onLink(link)
        this.props.onClose()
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
                    ? <img src={png} loading='lazy' alt='' />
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