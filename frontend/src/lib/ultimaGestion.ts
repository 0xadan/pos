// Última pantalla de Gestión visitada (T-DIS-15). Se guarda solo la pantalla (no sus subrutas) en localStorage.
// Hoy no la lee nadie (el botón «Gestión» dejó de usarla en T-CERO-02).
import { esPantallaGestion } from './gestion'

export const CLAVE_ULTIMA_GESTION = 'pos.ultimaGestion'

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
