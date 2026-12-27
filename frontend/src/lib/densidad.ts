// Tamaño de la interfaz. La zona (`data-zona`: 'caja' o 'gestion') la fija App.svelte según la pantalla y app.css
// pone el tope de la letra de cada una: la caja y el cobro siguen cómodos y Gestión es la que se compacta.
// Ya no se elige por equipo (F-038): lo que haya quedado guardado se borra al arrancar.

export type Zona = 'caja' | 'gestion'

const CLAVE_VIEJA = 'pos.densidad'

/**
 * Letra base en px para una ventana, igual que `--caja-base` en app.css: la mayor con la que entra el dibujo de
 * 1366 × 768 a 16 px (85,375 × 48 em) mirando ancho y alto, entre 14 px y el tope.
 */
export function basePx(ancho: number, alto: number, tope: number): number {
  return Math.min(tope, Math.max(14, Math.min(ancho / 85.375, alto / 48)))
}

/** Borra el tamaño que se guardaba en este equipo. */
export function olvidarTamanoGuardado(almacen?: Pick<Storage, 'removeItem'>): void {
  try {
    ;(almacen ?? localStorage).removeItem(CLAVE_VIEJA)
  } catch {
    // Sin almacenamiento no hay nada que borrar.
  }
}

/** Refleja la zona en `<html data-zona>`. */
export function aplicarZona(z: Zona, raiz: HTMLElement = document.documentElement): void {
  raiz.dataset.zona = z
}
