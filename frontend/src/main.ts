import { mount } from 'svelte'
// The build only finds the typefaces, to check their licences, if they are asked for here.
import '@fontsource-variable/fraunces/opsz.css'
import '@fontsource-variable/jetbrains-mono/wght.css'
import '@fontsource-variable/inter/wght.css'
import '@fontsource-variable/atkinson-hyperlegible-next/wght.css'
import './style.css'
import App from './App.svelte'

mount(App, { target: document.getElementById('app')! })
