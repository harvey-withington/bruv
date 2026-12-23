import { mount } from 'svelte'
import './app.css'
import './lib/theme.svelte'
import App from './App.svelte'
import { desktopShell } from './lib/api/connection'
import { followNotificationTaps, registerWorker } from './lib/push.svelte'
import { refuseStrayDrops } from './lib/strayDrops'
import { reportUnexpectedErrors } from './lib/unexpected'

const target = document.getElementById('app')
if (!target) throw new Error('index.html has no #app element')

// Whatever fails without anything catching it is said, never silent.
reportUnexpectedErrors()

// A file dropped beside a drop target must not be opened by the browser.
refuseStrayDrops()

// In a browser the service worker keeps the app for when the server is
// out of reach (the desktop app carries its own), and a tapped
// notification takes the open page to what it is about.
if (!desktopShell()) registerWorker()
followNotificationTaps()

export default mount(App, { target })
