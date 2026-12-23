// Última pantalla de Gestión visitada (T-DIS-15): el botón «Gestión» de la caja entra directo ahí, sin panel
// intermedio. Se guarda solo la pantalla (no sus subrutas) en localStorage; por defecto Productos. Lo vedado al
// Cajero (RN-21) no se ofrece: si la última no le corresponde, entra a Productos.
import { esPantallaGestion, hrefGestion, pantallaPermitida, type PantallaGestion, type RolGestion } from './gestion'

export const CLAVE_ULTIMA_GESTION = 'pos.ultimaGestion'
export const GESTION_POR_DEFECTO: PantallaGestion = 'productos'

/** Lo que dice el almacenamiento → la pantalla a abrir ('#/productos' si no hay nada válido o no está permitida). */
export function hrefUltimaGestion(guardada: string | null, rol: RolGestion): string {
  // Sin nada guardado, el Dueño entra por «Hoy» (lienzo 64be) y el Cajero por Productos.
  const inicial: PantallaGestion = rol === 'DUENO' ? 'hoy' : GESTION_POR_DEFECTO
  const p = guardada !== null && esPantallaGestion(guardada) && pantallaPermitida(guardada, rol) ? guardada : inicial
  return hrefGestion(p)
}

type Almacen = Pick<Storage, 'getItem' | 'setItem'>

function almacen(): Almacen | null {
  try {
    return typeof localStorage === 'undefined' ? null : localStorage
  } catch {
    return null
  }
}

/** Anota la pantalla si es de Gestión; otra cosa no pisa lo guardado. */
export function guardarUltimaGestion(pantalla: string, a: Almacen | null = almacen()): void {
  if (!esPantallaGestion(pantalla)) return
  try {
    a?.setItem(CLAVE_ULTIMA_GESTION, pantalla)
  } catch {
    // Sin almacenamiento: se usa la pantalla por defecto.
  }
}

export function leerUltimaGestion(a: Almacen | null = almacen()): string | null {
  try {
    return a?.getItem(CLAVE_ULTIMA_GESTION) ?? null
  } catch {
    return null
  }
}

/** Hash al que entra el botón «Gestión» de la caja. */
export function hashEntradaGestion(rol: RolGestion): string {
  return hrefUltimaGestion(leerUltimaGestion(), rol)
}
