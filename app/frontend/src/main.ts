import { mount } from 'svelte'
import './app.css'
import './lib/theme.svelte'
import App from './App.svelte'
import { followNotificationTaps } from './lib/push.svelte'

const target = document.getElementById('app')
if (!target) throw new Error('index.html has no #app element')

// A tapped notification takes the open page to what it is about.
followNotificationTaps()

export default mount(App, { target })
