# Boond extension privacy policy

This policy applies to the Chrome and Firefox builds under `extension/`.

## What is stored locally

- The Boond server URL you enter during first-run setup.
- Browser-extension storage needed for the normal session/login flow.
- Local UI preferences.

These values stay in your browser profile. Boond does not operate a central
account, analytics, or telemetry service.

## What is transmitted

When you log in and use the extension, it sends the following to the **server URL
you configured**:

- Account credentials and session information.
- Page URLs, titles, descriptions, tags, highlights, notes, and other content you
  explicitly save.
- Collection and bookmark data needed to display the client.

That server is the one you chose; it may be operated by you or by someone you trust.

The client UI also loads bookmark thumbnails and favicons through Raindrop's public
image worker at `rdl.ink` (`/render/...` and `/favicon/...`). Those image requests
disclose the bookmark URL or domain to that third-party service. They do not include
your account credentials or saved notes. The collection icon picker uses Boond's own
catalog and does not call `rdl.ink`.

The extension does not send this data to Raindrop.io as an account service, and does
not send it to any Boond-operated server.

## What is not collected

- No analytics, crash reporting, advertising identifiers, or telemetry.
- No data is sold.
- No data is sent to a Boond-hosted service.

## Permissions

- `activeTab`, `scripting`, `tabs`: read/save the page you invoke the extension on.
- `storage`: persist the server URL and session-related UI state.
- Optional host permission: access the Boond server you enter.
- `contextMenus`: add the save-page action.

## Contact

For a hosted instance, contact the operator of that instance. For the open-source
project, use the repository issue tracker.
