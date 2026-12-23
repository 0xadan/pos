// Modelos de etiqueta «de fábrica» que el lienzo 00f4 dibuja en «Etiquetas» (ProdEtiquetas: Precio grande, Oferta, Fiambre y Chica)
// y que el backend todavía no tiene (decisión del Dueño, 2026-12-20): se ven y se eligen, y al imprimir con uno de ellos la pantalla
// dice «Todavía no está disponible.» sin tocar la red. Explicado en docs/tareas/BACKEND-PENDIENTE.md. La clásica y los modelos
// que sube el Dueño siguen funcionando como siempre (lib/modelosEtiquetaApi).
import { ErrorApi } from './api'
import { MENSAJE_NO_DISPONIBLE } from './gestionPanelesApi'
import type { ModeloEtiqueta } from './modelosEtiquetaApi'

export type ClaveFabrica = 'precio-grande' | 'oferta' | 'fiambre' | 'chica'

export interface ModeloDeFabrica {
  clave: ClaveFabrica
  nombre: string
  medida: string
  /** «Trae: …» del renglón bajo la vista previa. */
  trae: string
  paraPesables: boolean
}

export const MODELOS_DE_FABRICA: readonly ModeloDeFabrica[] = [
  { clave: 'precio-grande', nombre: 'Precio grande', medida: '6 × 3 cm', trae: 'nombre, precio grande y precio por kilo', paraPesables: false },
  { clave: 'oferta', nombre: 'Oferta', medida: '6 × 3 cm', trae: 'nombre, precio, precio de antes y vigencia', paraPesables: false },
  { clave: 'fiambre', nombre: 'Fiambre', medida: '6 × 4 cm', trae: 'nombre, precio por 100 g y precio por kilo', paraPesables: true },
  { clave: 'chica', nombre: 'Chica', medida: '4 × 2 cm', trae: 'nombre y precio', paraPesables: false },
]

/** Los de fábrica que todavía no están entre los modelos reales (por nombre): para no mostrar uno dos veces. */
export function fabricaFaltante(modelos: readonly Pick<ModeloEtiqueta, 'nombre'>[]): readonly ModeloDeFabrica[] {
  const nombres = new Set(modelos.map((m) => m.nombre.trim().toLocaleLowerCase('es')))
  return MODELOS_DE_FABRICA.filter((f) => !nombres.has(f.nombre.toLocaleLowerCase('es')))
}

/**
 * ProdEtiquetas: imprime las etiquetas elegidas con un modelo de fábrica.
 * PENDIENTE-BACKEND (ver docs/tareas/BACKEND-PENDIENTE.md): no llama a la red.
 */
export async function imprimirConModeloDeFabrica(_clave: ClaveFabrica, _etiquetaIds: readonly number[]): Promise<never> {
  throw new ErrorApi('no_disponible', MENSAJE_NO_DISPONIBLE, 501)
}

/** «Mis modelos» (ProdModelos): los de etiqueta de fábrica que dibuja el lienzo (la Chica solo está en la columna de Etiquetas). */
export const FABRICA_EN_MIS_MODELOS: readonly ClaveFabrica[] = ['precio-grande', 'oferta', 'fiambre']

/** ProdModelos: el cartel de fábrica «Fiestas» (todavía sin backend). */
export const CARTEL_DE_FABRICA = { nombre: 'Fiestas', descripcion: 'Precio grande y vigencia · A4' } as const

/**
 * ProdModelos: «Probar» un modelo de fábrica (etiqueta o cartel), que imprime uno de prueba.
 * PENDIENTE-BACKEND (ver docs/tareas/BACKEND-PENDIENTE.md): no llama a la red.
 */
export async function probarModeloDeFabrica(_nombre: string): Promise<never> {
  throw new ErrorApi('no_disponible', MENSAJE_NO_DISPONIBLE, 501)
}
