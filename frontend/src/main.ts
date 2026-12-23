// Entrada de la interfaz (T-PC1-08). El bloqueo de atajos del navegador y
// de gestos (RNF-16) se instala una sola vez, antes de montar.
import { mount } from 'svelte'
import './app.css'
import App from './App.svelte'
import { aplicarDensidad, leerDensidad } from './lib/densidad'
import { instalarBloqueo } from './teclado/instalar'

instalarBloqueo()
// Tamaño elegido en este equipo, antes de montar para que no se vea el salto.
aplicarDensidad(leerDensidad())

const destino = document.getElementById('app')
if (destino === null) throw new Error('falta #app en index.html')

export default mount(App, { target: destino })
