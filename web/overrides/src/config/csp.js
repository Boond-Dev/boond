module.exports = {
    hosts: `${process.env.BOOND_CSP_HOSTS || ''} https://www.gstatic.com https://recaptcha.net https://www.recaptcha.net https://www.gstatic.cn `+(process.env.SENTRY_RELEASE ? 'https://*.sentry.io https://sentry.io' : '')
}