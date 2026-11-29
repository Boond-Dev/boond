//react
import './wdyr'
import React from 'react'
import { render } from 'react-dom'
import { target, environment } from '~target'
import Sentry from '~modules/vendors/sentry'

//polyfills
import 'form-request-submit-polyfill'
import 'intersection-observer'

//redux
import { Provider } from 'react-redux'
import { PersistGate } from 'redux-persist/es/integration/react'
import { withLocalReducer } from '~data'
import localReducers from './local/reducers'

import ServiceWorker from '~modules/sw/component'
import Translate from '~modules/translate/component'
import Routes from '~routes'
import Document from './routes/_document'
import App from './routes/_app'
import Splash from './routes/_splash'

if (
	process.env.APP_TARGET === 'extension' &&
	typeof localStorage !== 'undefined' &&
	!localStorage.getItem('boond_server_url')
) {
	// A popup is too small for the onboarding page. Open it in a full tab and
	// close the popup; a normal page can navigate in place.
	const ext = typeof browser !== 'undefined' ? browser :
		(typeof chrome !== 'undefined' ? chrome : null)
	const welcome = ext && ext.runtime && ext.runtime.getURL ?
		ext.runtime.getURL('/welcome/index.html') :
		'/welcome/index.html'

	try {
		if (
			ext && ext.tabs && ext.tabs.create &&
			/[?&]action|sidepanel\.html/.test(window.location.search + window.location.pathname)
		) {
			ext.tabs.create({ url: welcome, active: true })
			window.setTimeout(()=>window.close(), 50)
		} else {
			window.location.replace('/welcome/index.html')
		}
	} catch (e) {
		window.location.replace('/welcome/index.html')
	}
}

//init redux
const { store, persistor } = withLocalReducer(localReducers)

//render app
render(
	//!add other global components in co/screen/basic
	<Sentry>
		<Document>
			<ServiceWorker>
				<Provider store={store}>
					<PersistGate loading={<Splash />} persistor={persistor}>
						<Translate loading={<Splash />}>
							<App>
								<Routes />
							</App>
						</Translate>
					</PersistGate>
				</Provider>
			</ServiceWorker>
		</Document>
	</Sentry>,
	
	document.getElementById('react')
)

//load lazy scripts (ignored in firefox extension, prohibited)
if (!(target == 'extension' && environment.includes('firefox')))
	window.onload = ()=>
		window.requestAnimationFrame(()=>{
			for(const script of document.querySelectorAll('.lazy-script')){
				script.async = true
				script.src = script.getAttribute('data-src')
			}
		})