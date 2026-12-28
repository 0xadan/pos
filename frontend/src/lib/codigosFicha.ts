// Códigos de barras de la ficha como campos comunes (RF-12): lo que el Dueño escribe se compara contra lo cargado y se
// convierte en la lista de operaciones que se mandan con el «Guardar» de la ficha. Sin DOM. Unidades vacías = 1; precio
// de pack vacío = sin precio de pack. Orden: primero quitar, cambiar y modificar; al final agregar.
import { parsearMultiplicador } from './dinero'
import { centavosDeCampo } from './formProducto'
import type { NuevoCodigo } from './productosApi'

export interface OriginalCodigo {
  codigo: string
  unidades: number
  pack: number | null
}

export interface EntradaCodigo {
  clave: number
  /** Lo que había guardado; null = renglón nuevo. */
  original: OriginalCodigo | null
  codigo: string
  unidades: string
  pack: string
}

export type OperacionCodigo =
  | { tipo: 'quitar'; clave: number; codigo: string }
  | { tipo: 'cambiar'; clave: number; viejo: string; nuevo: NuevoCodigo }
  | { tipo: 'modificar'; clave: number; codigo: string; unidades: number; pack: number | null }
  | { tipo: 'agregar'; clave: number; nuevo: NuevoCodigo }

export interface PlanCodigos {
  operaciones: OperacionCodigo[]
  /** Error de validación por clave de renglón. */
  errores: Map<number, string>
}

export const MENSAJE_UNIDADES = 'Las unidades van de 1 a 1000.'
export const MENSAJE_PACK = 'El precio del pack no es válido.'

export function planificarCodigos(entradas: readonly EntradaCodigo[]): PlanCodigos {
  const errores = new Map<number, string>()
  const primeras: OperacionCodigo[] = []
  const agregados: OperacionCodigo[] = []
  for (const e of entradas) {
    const codigo = e.codigo.trim()
    if (codigo === '') {
      if (e.original !== null) primeras.push({ tipo: 'quitar', clave: e.clave, codigo: e.original.codigo })
      continue
    }
    const u = e.unidades.trim() === '' ? 1 : parsearMultiplicador(e.unidades)
    if (u === null) {
      errores.set(e.clave, MENSAJE_UNIDADES)
      continue
    }
    const pp = e.pack.trim() === '' ? null : centavosDeCampo(e.pack)
    if (e.pack.trim() !== '' && (pp === null || pp <= 0)) {
      errores.set(e.clave, MENSAJE_PACK)
      continue
    }
    const nuevo: NuevoCodigo = { codigo, unidadesPorPack: u, precioPackCentavos: pp }
    if (e.original === null) agregados.push({ tipo: 'agregar', clave: e.clave, nuevo })
    else if (e.original.codigo !== codigo) primeras.push({ tipo: 'cambiar', clave: e.clave, viejo: e.original.codigo, nuevo })
    else if (e.original.unidades !== u || e.original.pack !== pp) primeras.push({ tipo: 'modificar', clave: e.clave, codigo, unidades: u, pack: pp })
  }
  return { operaciones: [...primeras, ...agregados], errores }
}
