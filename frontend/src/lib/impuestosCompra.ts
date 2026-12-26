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
  pb: number | null
}

/** Un renglón de la lista de Configuración: `pb` null es un impuesto «a mano», que no suma nada al costo. */
export interface ImpuestoConfig {
  id: number
  nombre: string
  pb: number | null
  esIva: boolean
}

export interface ListaImpuestos {
  impuestos: ImpuestoConfig[]
  /** Alícuotas de IVA quitadas (2100, 1050). */
  ivaQuitados: number[]
}

export interface ClienteImpuestosCompra {
  /** Los que se pueden sumar al costo (sin los «a mano»). */
  listar(): Promise<ImpuestoCompra[]>
  listarTodo(): Promise<ListaImpuestos>
  guardar(pin: string, impuestos: ImpuestoAGuardar[], iva?: { quitar: number[]; reponer: number[] }): Promise<ListaImpuestos>
}

function mapear(r: unknown): ListaImpuestos {
  const o = typeof r === 'object' && r !== null ? (r as Record<string, unknown>) : {}
  if (!Array.isArray(o.impuestos)) throw new ErrorApi('error_interno', MENSAJE_GENERICO, 0)
  const impuestos = o.impuestos.map((v) => {
    const i = v as Record<string, unknown>
    if (typeof i.id !== 'number' || typeof i.nombre !== 'string' || (typeof i.pb !== 'number' && i.pb !== null)) throw new ErrorApi('error_interno', MENSAJE_GENERICO, 0)
    return { id: i.id, nombre: i.nombre, pb: i.pb, esIva: i.es_iva === true }
  })
  return { impuestos, ivaQuitados: Array.isArray(o.iva_quitados) ? o.iva_quitados.filter((x): x is number => typeof x === 'number') : [] }
}

/** Los que suman al costo. */
export const conAlicuota = (l: readonly ImpuestoConfig[]): ImpuestoCompra[] => l.filter((i): i is ImpuestoCompra => i.pb !== null)

export function crearClienteImpuestosCompra(api: Api): ClienteImpuestosCompra {
  const listarTodo = async (): Promise<ListaImpuestos> => mapear(await api.pedir<unknown>('GET', '/api/catalogo/impuestos-compra'))
  return {
    listarTodo,
    async listar() {
      return conAlicuota((await listarTodo()).impuestos)
    },
    async guardar(pin, impuestos, iva) {
      const extra = { ...(iva?.quitar.length ? { quitar_iva: iva.quitar } : {}), ...(iva?.reponer.length ? { reponer_iva: iva.reponer } : {}) }
      return mapear(await api.pedir<unknown>('PUT', '/api/catalogo/impuestos-compra', { pin, impuestos, ...extra }))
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
