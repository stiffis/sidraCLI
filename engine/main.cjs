const {app, BrowserWindow, components, session} = require('electron')
const fs = require('node:fs')
const path = require('node:path')
const native = require('../build/native/sidra.node')
const operate = require('./operation.cjs')
const origin = 'https://music.apple.com'
const navigationOrigins = new Set([origin, 'https://idmsa.apple.com', 'https://auth.music.apple.com', 'https://account.apple.com'])
const login = process.argv.includes('--login')
const hook = fs.readFileSync(path.join(__dirname, 'upstream/musicKitHook.js'), 'utf8')
const ua = 'Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/' +
  process.versions.chrome.split('.')[0] + '.0.0.0 Safari/537.36'
app.setName('sidraCLI')
app.userAgentFallback = ua

function allowed(target) {
  try {
    const u = new URL(target)
    return !u.username && !u.password && navigationOrigins.has(u.origin)
  } catch { return false }
}

app.whenReady().then(async () => {
  const profile = session.fromPartition('persist:sidraCLI-music')
  profile.setUserAgent(ua)
  const prefs = {session: profile, nodeIntegration: false, contextIsolation: true,
    sandbox: true, plugins: true, backgroundThrottling: false}
  const win = new BrowserWindow({width: 1100, height: 760, show: login, webPreferences: prefs})
  let exiting = false
  let generation = 0
  win.removeMenu()
  win.on('close', event => { if (!exiting) {event.preventDefault(); win.hide()} })
  app.on('before-quit', () => { exiting = true })
  // Every Apple sign-in popup uses the same cookie store and the same navigation rules.
  function restrict(contents) {
    for (const event of ['will-navigate', 'will-redirect']) {
      contents.on(event, (e, url) => { if (!allowed(url)) e.preventDefault() })
    }
    contents.setWindowOpenHandler(({url}) => allowed(url)
      ? {action: 'allow', overrideBrowserWindowOptions: {webPreferences: prefs}}
      : {action: 'deny'})
    contents.on('did-create-window', child => restrict(child.webContents))
  }
  restrict(win.webContents)
  win.webContents.on('dom-ready', () => {
    if (new URL(win.webContents.getURL()).origin !== origin) return
    const code = hook.replace('__SIDRA_DOCUMENT_GENERATION__', String(++generation))
      .replace('__SIDRA_SERVICE_HOSTS__', JSON.stringify(['music.apple.com']))
    win.webContents.executeJavaScript(code).catch(() => {})
  })

  async function dispatch(message) {
    const request = JSON.parse(message)
    if (request.op === 'lyrics') {
      const language = process.env.SIDRACLI_LYRICS_LANGUAGE || 'es'
      request.args.language = /^[a-z]{2,3}(?:-[a-z0-9]{2,8})*$/i.test(language) ? language : 'es'
    }
    const call = '(' + operate.toString() + ')(' + JSON.stringify(request) + ')'
    // Return plain error codes from the frame. Electron can redact thrown exceptions.
    const script = call + `.then(value => ({value}), e => {
      const status = Number(e?.status || e?.response?.status || e?.errors?.[0]?.status)
      const byStatus = {401:'auth', 403:'auth', 404:'missing', 429:'limited'}
      const known = ['loading','auth','missing','limited','unsupported','timeout','busy']
      return {error: byStatus[status] || (known.includes(e?.message) ? e.message : 'failed')}
    })`
    const deadline = Date.now() + 10000
    const waitForPage = ['search', 'recent', 'playlists', 'playlistTracks', 'detail', 'section'].includes(request.op)
    let result = {error: 'loading'}
    try {
      do {
        if (win.webContents.getURL().startsWith(origin + '/')) {
          result = await win.webContents.executeJavaScript(script, true)
        }
        if (!waitForPage || result.error !== 'loading' || exiting) break
        await new Promise(resolve => setTimeout(resolve, 250))
      } while (Date.now() < deadline)
    } catch {
      result = {error: 'loading'}
    }
    if (!exiting && result.error === 'auth' && ['start', 'enqueue'].includes(request.op)) win.show()
    if (!exiting) native.reply(JSON.stringify({...result, id: request.id}))
  }

  // Chromium schedules component updates independently of the terminal event loop.
  async function loadMusic() {
    if (components) await components.whenReady()
    await win.loadURL(origin)
  }
  loadMusic().catch(() => {
    if (!exiting) console.error('sidraCLI: Apple Music could not load. Check your connection and restart.')
  })
  const code = await native.start(dispatch)
  exiting = true
  app.exit(code)
}).catch(() => {
  console.error('sidraCLI: could not start the integrated player')
  app.exit(1)
})
