// Enrutado por hash sin librería: '#/' (inicio), las pantallas de gestión con sus subrutas
// ('#/productos/aumento', '#/configuracion/impresora'; T-DIS-06 tanda 0, lib/gestion.ts) y las pantallas
// de prueba ('#/prueba-ram', '#/prueba-teclas'). Cambiar el hash no recarga la página. T-PC1-08 (b).
import { PANTALLAS_GESTION, hashControlRedirigido, partesDeHash } from '../lib/gestion'
import { guardarUltimaGestion } from '../lib/ultimaGestion'
import { alIntentarSalir } from './sinGuardar.svelte'

// Las de Gestión y las que no tienen marco.
const PANTALLAS = [...PANTALLAS_GESTION, 'primer-uso', 'prueba-ram', 'prueba-teclas', 'visor-cliente'] as const

export type Ruta = 'inicio' | (typeof PANTALLAS)[number]

const RUTAS = new Set<string>(PANTALLAS)

export function rutaDe(hash: string): Ruta {
  const { pantalla } = partesDeHash(hash)
  return RUTAS.has(pantalla) ? (pantalla as Ruta) : 'inicio'
}

/** `partes`: lo que sigue a la pantalla en el hash ('#/productos/12' → ['12']). */
/** El hash vigente; `#/control` pasa a `#/informes/control` (T-DIS-19). */
function hashVigente(): string {
  if (typeof location === 'undefined') return '' // render en el servidor (pruebas de componentes)
  const nuevo = hashControlRedirigido(location.hash)
  if (nuevo === null) return location.hash
  location.replace(nuevo)
  return nuevo
}

const hashInicial = hashVigente()
export const ruta = $state<{ actual: Ruta; partes: string[] }>({ actual: rutaDe(hashInicial), partes: partesDeHash(hashInicial).partes })

/** Sigue los cambios del hash; devuelve la función que deja de seguirlos. */
export function seguirRuta(): () => void {
  let anterior = location.hash
  const alCambiar = () => {
    const hash = hashVigente()
    // Cambios sin guardar: se vuelve al hash anterior y se pregunta (stores/sinGuardar).
    if (!alIntentarSalir(anterior, hash)) {
      location.replace(anterior === '' ? '#/' : anterior)
      return
    }
    anterior = hash
    ruta.actual = rutaDe(hash)
    guardarUltimaGestion(ruta.actual)
    const partes = partesDeHash(hash).partes
    if (partes.join('/') !== ruta.partes.join('/')) ruta.partes = partes
  }
  alCambiar()
  window.addEventListener('hashchange', alCambiar)
  return () => window.removeEventListener('hashchange', alCambiar)
}

/** Navega a un hash de la app (sin recargar). */
export function irA(hash: string): void {
  if (location.hash !== hash) location.hash = hash
}
