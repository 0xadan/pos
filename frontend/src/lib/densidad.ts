// Tamaño de la interfaz en este equipo (decisión del Dueño, 2026-12-20): «Compacto», «Normal» o «Grande». Queda en
// localStorage, como el menú corto de la barra de Gestión, y se refleja en `<html data-densidad>`; el CSS (app.css)
// hace el resto. La zona (`data-zona`: 'caja' o 'gestion') la fija App.svelte según la pantalla: la caja y el cobro
// siguen cómodos para tocar y Gestión es la que se compacta. Puro salvo `aplicarDensidad` y `aplicarZona`.

export type Densidad = 'compacto' | 'normal' | 'grande'
export type Zona = 'caja' | 'gestion'

export const CLAVE_DENSIDAD = 'pos.densidad'
export const DENSIDAD_POR_DEFECTO: Densidad = 'compacto'

export const OPCIONES_DENSIDAD: readonly { id: Densidad; texto: string }[] = [
  { id: 'compacto', texto: 'Compacto' },
  { id: 'normal', texto: 'Normal' },
  { id: 'grande', texto: 'Grande' },
]

/** Lo que dice el almacenamiento → la densidad a usar (algo desconocido o vacío = la de por defecto). */
export function densidadDe(guardada: string | null): Densidad {
  return guardada === 'compacto' || guardada === 'normal' || guardada === 'grande' ? guardada : DENSIDAD_POR_DEFECTO
}

/** Tope de la letra base en px, igual que `--caja-tope` en app.css. */
export function topeBasePx(densidad: Densidad, zona: Zona): number {
  if (densidad === 'grande') return 20
  if (zona === 'caja') return 18
  return densidad === 'compacto' ? 15 : 16
}

/**
 * Letra base en px para una ventana, igual que `--caja-base` en app.css: la mayor con la que entra el dibujo de
 * 1366 × 768 a 16 px (85,375 × 48 em) mirando ancho y alto, entre 14 px y el tope.
 */
export function basePx(ancho: number, alto: number, tope: number): number {
  return Math.min(tope, Math.max(14, Math.min(ancho / 85.375, alto / 48)))
}

type Almacen = Pick<Storage, 'getItem' | 'setItem'>

function almacen(): Almacen | null {
  try {
    return typeof localStorage === 'undefined' ? null : localStorage
  } catch {
    return null
  }
}

export function leerDensidad(a: Almacen | null = almacen()): Densidad {
  try {
    return densidadDe(a?.getItem(CLAVE_DENSIDAD) ?? null)
  } catch {
    return DENSIDAD_POR_DEFECTO
  }
}

export function guardarDensidad(d: Densidad, a: Almacen | null = almacen()): void {
  try {
    a?.setItem(CLAVE_DENSIDAD, d)
  } catch {
    // Sin almacenamiento: vale solo hasta cerrar la ventana.
  }
}

/** Refleja la densidad en `<html data-densidad>`. */
export function aplicarDensidad(d: Densidad, raiz: HTMLElement = document.documentElement): void {
  raiz.dataset.densidad = d
}

/** Refleja la zona en `<html data-zona>`. */
export function aplicarZona(z: Zona, raiz: HTMLElement = document.documentElement): void {
  raiz.dataset.zona = z
}
