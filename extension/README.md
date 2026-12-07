# Seenly extension

Chrome extension that adds a Track email switch beside Gmail's Send button and shows opens in a popup.

## Build

Needs Node.js 20 or newer.

```
npm install
npm run build
```

Settings are read at build time:

| Variable | Meaning | Default |
| --- | --- | --- |
| `SEENLY_API_URL` | Address of the Seenly backend | `http://localhost:8080` |
| `GOOGLE_CLIENT_ID` | Google OAuth client ID used for sign in | empty, sign in is disabled |

PowerShell example:

```
$env:SEENLY_API_URL="http://localhost:8080"
$env:GOOGLE_CLIENT_ID="your-client-id.apps.googleusercontent.com"
npm run build
```

## Load it in Chrome

1. Open `chrome://extensions` and switch on Developer mode.
2. Choose Load unpacked and select the `dist` folder.

The extension ID is fixed by the `key` in the manifest, so it is the same on every computer and from every folder: `cdekmhnbcdolenehijbcajbkocioahgg`

## Google sign in setup

1. In the Google Cloud Console, create a project and configure the OAuth consent screen. Add your own Google account as a test user.
2. Create an OAuth client ID of type Web application.
3. Add this authorized redirect URI: `https://cdekmhnbcdolenehijbcajbkocioahgg.chromiumapp.org/`
4. Build the extension with that client ID, and start the backend with the same value in `GOOGLE_CLIENT_ID`. The backend rejects tokens issued for any other client.

If you publish the extension in the Chrome Web Store, the store assigns its own ID. Remove the `key` line from `manifest.template.json` before uploading, and add the new redirect address to the Google OAuth client.

## Tests

```
npm test
npm run typecheck
```

## Known limits

- Chrome on desktop, Gmail in the browser only.
- The switch starts off for every new message.
- One tracking image goes into each message, so with several recipients Seenly cannot tell which of them opened it.
- Messages sent with Gmail's scheduled send are not tracked yet.
- Gmail's page structure is not documented and changes. The code finds the compose window, recipients and Send button from its current structure, and may need updating when Gmail changes.
