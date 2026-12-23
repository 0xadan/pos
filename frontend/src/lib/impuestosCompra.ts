// Impuestos de compra con nombre (RF-92): la lista se arma una vez en Configuración › Precios y stock y en cada ficha
// se tildan los que le falta sumar al costo. IVA 21 % e IVA 10,5 % son fijos y se excluyen entre sí; los demás se
// suman como «otros impuestos». Acá no se calcula ningún importe: solo se arma el pedido para el backend.
import { ErrorApi, MENSAJE_GENERICO, type Api } from './api'
import { parsearMargenPb, pbAEntrada } from './formProducto'

export interface ImpuestoCompra {
  id: number
  nombre: string
  pb: number
  esIva: boolean
}

/** Renglón que se manda al guardar la lista (los de IVA no se mandan). */
export interface ImpuestoAGuardar {
  id?: number
  nombre: string
  pb: number
}

export interface ClienteImpuestosCompra {
  listar(): Promise<ImpuestoCompra[]>
  guardar(pin: string, impuestos: ImpuestoAGuardar[]): Promise<ImpuestoCompra[]>
}

function mapear(r: unknown): ImpuestoCompra[] {
  const filas = typeof r === 'object' && r !== null ? (r as Record<string, unknown>).impuestos : undefined
  if (!Array.isArray(filas)) throw new ErrorApi('error_interno', MENSAJE_GENERICO, 0)
  return filas.map((v) => {
    const o = v as Record<string, unknown>
    if (typeof o.id !== 'number' || typeof o.nombre !== 'string' || typeof o.pb !== 'number') throw new ErrorApi('error_interno', MENSAJE_GENERICO, 0)
    return { id: o.id, nombre: o.nombre, pb: o.pb, esIva: o.es_iva === true }
  })
}

export function crearClienteImpuestosCompra(api: Api): ClienteImpuestosCompra {
  return {
    async listar() {
      return mapear(await api.pedir<unknown>('GET', '/api/catalogo/impuestos-compra'))
    },
    async guardar(pin, impuestos) {
      return mapear(await api.pedir<unknown>('PUT', '/api/catalogo/impuestos-compra', { pin, impuestos }))
    },
  }
}

/** «IVA 21 %» ya trae el número en el nombre; a los demás se les agrega: «Ingresos Brutos 3 %». */
export function rotuloImpuesto(i: ImpuestoCompra): string {
  return i.esIva ? i.nombre : `${i.nombre} ${pbAEntrada(i.pb)} %`
}

/** Tildar un IVA destilda el otro; los demás se suman. */
export function alternarImpuesto(lista: readonly ImpuestoCompra[], elegidos: readonly number[], id: number): number[] {
  if (elegidos.includes(id)) return elegidos.filter((e) => e !== id)
  const nuevo = lista.find((i) => i.id === id)
  if (nuevo === undefined) return [...elegidos]
  const base = nuevo.esIva ? elegidos.filter((e) => lista.find((i) => i.id === e)?.esIva !== true) : elegidos
  return [...base, id]
}

/** Lo que entiende `POST /api/catalogo/costo-con-impuestos`: el IVA elegido y la suma de los demás. */
export function pbDeElegidos(lista: readonly ImpuestoCompra[], elegidos: readonly number[]): { ivaPb: number; otrosPb: number } {
  let ivaPb = 0
  let otrosPb = 0
  for (const i of lista) {
    if (!elegidos.includes(i.id)) continue
    if (i.esIva) ivaPb = i.pb
    else otrosPb += i.pb
  }
  return { ivaPb, otrosPb }
}

/** Los ids que corresponden a cómo pasa los precios un proveedor (su IVA y, si hay uno igual, su «otros»). */
export function idsDePreferencia(lista: readonly ImpuestoCompra[], ivaPb: number, otrosPb: number): number[] {
  const ids: number[] = []
  const iva = lista.find((i) => i.esIva && i.pb === ivaPb)
  if (iva !== undefined) ids.push(iva.id)
  const otro = otrosPb > 0 ? lista.find((i) => !i.esIva && i.pb === otrosPb) : undefined
  if (otro !== undefined) ids.push(otro.id)
  return ids
}

/** «3», «10,5» → pb entre 1 y 10000; null si no se entiende. */
export function pbDeImpuesto(texto: string): number | null {
  const pb = parsearMargenPb(texto.replace('%', '').trim())
  return pb === null || pb < 1 || pb > 10_000 ? null : pb
}
