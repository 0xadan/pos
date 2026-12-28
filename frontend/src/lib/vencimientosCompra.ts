// Fechas de vencimiento que se ponen al cargar una compra (RF-36, propuesta 0143). La compra no las guarda: van a la
// ficha de cada producto con la compra ya guardada, así que si falla una la compra no se toca. Puro, sin DOM.
export interface VenceDeLinea {
  productoId: number
  nombre: string
  /** «AAAA-MM-DD». */
  venceEl: string
}

/** Guarda de a una (hay una sola escritura por vez en la base) y devuelve el aviso de las que no se pudieron; null = todas bien. */
export async function guardarVencimientos(lineas: readonly VenceDeLinea[], guardar: (productoId: number, venceEl: string) => Promise<unknown>): Promise<string | null> {
  const fallaron: string[] = []
  for (const l of lineas) {
    try {
      await guardar(l.productoId, l.venceEl)
    } catch {
      fallaron.push(l.nombre)
    }
  }
  if (fallaron.length === 0) return null
  const cuales = fallaron.length === 1 ? fallaron[0] : `${fallaron.slice(0, -1).join(', ')} y ${fallaron.at(-1)}`
  return `No se guardó el vencimiento de ${cuales}. Ponelo en Productos.`
}

/**
 * La ficha lleva una sola fecha: la del que vence primero. Si todavía rige una anterior a la nueva, puede quedar
 * mercadería de esa: se devuelve para ofrecer dejarla. null = no hay nada que preguntar.
 */
export function vencePrimero(actual: string | null, nueva: string, hoy: string): string | null {
  return actual !== null && nueva !== '' && actual >= hoy && actual < nueva ? actual : null
}
