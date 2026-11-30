import s from './index.module.styl'
import React from 'react'

export default class Icon extends React.PureComponent {
	render() {
		const { name, ...etc } = this.props

		if (!name) return null;
		
		var iconName
		try{iconName = '#'+require('~assets/icons/'+(etc.size?etc.size+'_':'')+name+'.svg').default.id}catch(e){}

		return (
			<IconWrap {...etc}>
				<svg>
					<use xlinkHref={iconName} />
				</svg>
			</IconWrap>
		);
	}
}

export class IconWrap extends React.PureComponent {
	render() {
		const { className='', size='', enlarge='', children, ...etc } = this.props

		return (
			<span 
				{...etc} 
				className={s.icon+' '+className}
				data-size={size}
				data-enlarge={enlarge}>
				{children}
			</span>
		);
	}
}

export function Avatar({ src, className='', ...etc }) {
	const [attempt, setAttempt] = React.useState(0)
	const [failed, setFailed] = React.useState(false)

	React.useEffect(()=>{
		setAttempt(0)
		setFailed(false)
	}, [src])

	if (!src || failed)
		return (
			<Icon 
				{...etc}
				className={s.avatarDefault + ' ' + className}
				name='user' />
		)

	let imgSrc = src
	if (attempt) {
		try {
			const u = new URL(src, window.location.href)
			u.searchParams.set('_boond_retry', String(attempt))
			imgSrc = u.toString()
		} catch (e) {}
	}

	return (
		<IconWrap 
			{...etc}
			className={s.avatar + ' ' + className}>
			<img 
				key={imgSrc}
				src={imgSrc}
				crossOrigin='anonymous'
				onError={()=>{
					if (attempt < 2)
						setAttempt(attempt + 1)
					else
						setFailed(true)
				}}
				alt=' ' />
		</IconWrap>
	);
}

export function Number({ className='', children, ...etc }) {
	const val = parseInt(children) || 0
	return (
		<IconWrap 
			{...etc}
			className={s.number + ' ' + className}>
			<span className={s.text}>
				{val > 9 ? '9+' : val}
			</span>
		</IconWrap>
	);
}