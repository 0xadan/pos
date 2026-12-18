// Enrutado por hash sin librería: '#/' (inicio), las pantallas de gestión con sus subrutas
// ('#/productos/aumento', '#/configuracion/impresora'; T-DIS-06 tanda 0, lib/gestion.ts) y las pantallas
// de prueba ('#/prueba-ram', '#/prueba-teclas'). Cambiar el hash no recarga la página. T-PC1-08 (b).
import { partesDeHash } from '../lib/gestion'
import { guardarUltimaGestion } from '../lib/ultimaGestion'

export type Ruta = 'inicio' | 'clientes' | 'productos' | 'ofertas' | 'etiquetas' | 'compras' | 'configuracion' | 'cobros-recibidos' | 'facturacion-pendiente' | 'conciliacion' | 'informes' | 'asistente' | 'control' | 'prueba-ram' | 'prueba-teclas' | 'visor-cliente'

const RUTAS = new Set<string>(['clientes', 'productos', 'ofertas', 'etiquetas', 'compras', 'configuracion', 'cobros-recibidos', 'facturacion-pendiente', 'conciliacion', 'informes', 'asistente', 'control', 'prueba-ram', 'prueba-teclas', 'visor-cliente'])

export function rutaDe(hash: string): Ruta {
  const { pantalla } = partesDeHash(hash)
  return RUTAS.has(pantalla) ? (pantalla as Ruta) : 'inicio'
}

/** `partes`: lo que sigue a la pantalla en el hash ('#/productos/12' → ['12']). */
export const ruta = $state<{ actual: Ruta; partes: string[] }>({ actual: rutaDe(location.hash), partes: partesDeHash(location.hash).partes })

/** Sigue los cambios del hash; devuelve la función que deja de seguirlos. */
export function seguirRuta(): () => void {
  const alCambiar = () => {
    ruta.actual = rutaDe(location.hash)
    guardarUltimaGestion(ruta.actual)
    const partes = partesDeHash(location.hash).partes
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
