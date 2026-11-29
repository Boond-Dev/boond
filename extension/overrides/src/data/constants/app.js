const BOOND_RUNTIME = (typeof window !== 'undefined' && window.BOOND_CONFIG) || {}
const BOOND_ORIGIN = (typeof window !== 'undefined' && window.location) ? window.location.origin : ''
// Extension pages persist the chosen server in localStorage so the rest of the
// app can resolve links and API origins synchronously at module load.
const BOOND_STORED_ORIGIN = (
	process.env.APP_TARGET === 'extension' &&
	typeof localStorage !== 'undefined' &&
	localStorage.getItem('boond_server_url')
) || ''

const BOOND_STORED_HOST = BOOND_STORED_ORIGIN
	? (()=>{ try { return new URL(BOOND_STORED_ORIGIN).hostname } catch { return '' } })()
	: ''

export const
	APP_DOMAIN 			= BOOND_STORED_HOST || process.env.BOOND_APP_HOST || BOOND_RUNTIME.appHost || (typeof window !== 'undefined' ? window.location.hostname : 'raindrop.io')

const SELF_HOSTED_API = (BOOND_STORED_ORIGIN || process.env.BOOND_API_URL || BOOND_RUNTIME.apiUrl || BOOND_ORIGIN || '').replace(/\/+$/, '')
const SELF_HOSTED_APP = (BOOND_STORED_ORIGIN || process.env.BOOND_APP_URL || BOOND_RUNTIME.appUrl || BOOND_ORIGIN || '').replace(/\/+$/, '')

export const
	APP_BASE_URL 		= SELF_HOSTED_APP || `https://${APP_DOMAIN}`,
	PUBLIC_PAGE_BASE	= (BOOND_STORED_ORIGIN || process.env.BOOND_PUBLIC_PAGE_BASE || BOOND_RUNTIME.publicPageBase || BOOND_ORIGIN || '').replace(/\/+$/, ''),
	WORKERS_BASE_URL	= 'https://rdl.ink',
	LEGACY_WORKERS_BASE_URL=`https://stella.${APP_DOMAIN}`

export const
	RECAPTCHA_SITE_KEY = '6LfB38wUAAAAAMX3VuFcriTz-Tb-qw7MD966XNnk'

export const
	API_ENDPOINT_URL 	= `${SELF_HOSTED_API || (process.env.NODE_ENV == 'production' || RAINDROP_ENVIRONMENT == 'react-native' ? 'https://api.raindrop.io' : 'http://localhost:3000')}/v1/`,
	API_RETRIES 		= 3,
	API_TIMEOUT 		= 30000,
	FAVICON_URL 		= `${WORKERS_BASE_URL}/favicon`,
	RENDER_URL 			= `${WORKERS_BASE_URL}/render`,
	PREVIEW_URL			= 'https://preview.systems',
	BETA_AI_URL			= process.env.NODE_ENV == 'production' ? 'https://beta-ai.raindrop.io/ai' : 'http://localhost:5173/ai'