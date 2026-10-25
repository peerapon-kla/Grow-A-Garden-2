import { mount } from 'svelte'
import App from './App.svelte'
import './styles/tokens.css'
import './styles/layout.css'
import './styles/scene.css'
import './styles/ui.css'

const target = document.getElementById('app')
if (!target) throw new Error('ไม่พบ element #app')

const app = mount(App, { target })

export default app
