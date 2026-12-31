// Recibir un pedido renglón por renglón (RF-98, CP-117; láminas 04b y 04t). Se anota en la PC, donde «Llegó» abre la
// compra con esto; acá no cambian el stock ni los costos.
import type { Api } from '../../lib/api'
import { formatearKgCorto, parsearCantidadMilesimas } from '../../lib/dinero'
import { crearSolicitud } from './solicitud'

export interface PedidoPorRecibir {
  id: number
  proveedor: string
  cantidad: number
  enviadoEn: Date | null
  /** Ya se recibió y falta cargar la compra. */
  recibido: boolean
}

export interface RenglonRecepcion {
  itemId: number
  nombre: string
  pesable: boolean
  pack: number
  piezas: number | null
  /** Lo que falta recibir, en milésimas. */
  esperada: number
  /** null: sin tildar. 0: no llegó. */
  recibida: number | null
}

export interface PedidoARecibir {
  id: number
  proveedor: string
  abierto: boolean
  enviadoEn: Date | null
  fotos: number
  renglones: RenglonRecepcion[]
}

/** Lo mismo que MaxCantidadPedido del servidor. */
const MAX_CANTIDAD = 999_999_999
const fecha = (iso: string | null): Date | null => (iso === null ? null : new Date(iso))

export function crearRecepcion(api: Pick<Api, 'pedir'>, nuevaClave: () => string = () => crypto.randomUUID()) {
  const solicitud = crearSolicitud(nuevaClave)
  return {
    async enviados(): Promise<PedidoPorRecibir[]> {
      const r = await api.pedir<{ pedidos: Array<{ id: number; proveedor_nombre: string; cantidad_items: number; enviado_en: string | null; recepcion: object | null }> }>('GET', '/api/celular/pedidos/enviados')
      return r.pedidos.map((p) => ({ id: p.id, proveedor: p.proveedor_nombre, cantidad: p.cantidad_items, enviadoEn: fecha(p.enviado_en), recibido: p.recepcion !== null }))
    },
    async ver(id: number): Promise<PedidoARecibir> {
      const p = await api.pedir<{
        pedido_id: number
        proveedor_nombre: string
        estado: string
        enviado_en: string | null
        fotos: number
        renglones: Array<{ item_id: number; descripcion: string; tipo: string; unidades_por_pack: number; piezas: number | null; esperada_milesimas: number; recibida_milesimas: number | null }>
      }>('GET', `/api/celular/pedidos/${id}/recepcion`)
      return {
        id: p.pedido_id,
        proveedor: p.proveedor_nombre,
        abierto: p.estado === 'ENVIADO',
        enviadoEn: fecha(p.enviado_en),
        fotos: p.fotos,
        renglones: p.renglones.map((r) => ({
          itemId: r.item_id,
          nombre: r.descripcion,
          pesable: r.tipo === 'PESABLE',
          pack: r.unidades_por_pack,
          piezas: r.piezas,
          esperada: r.esperada_milesimas,
          recibida: r.recibida_milesimas,
        })),
      }
    },
    /** Con los mismos datos repite la clave hasta que entre. */
    async terminar(id: number, renglones: readonly RenglonRecepcion[]): Promise<void> {
      const datos = { renglones: renglones.map((r) => ({ item_id: r.itemId, esperada_milesimas: r.esperada, recibida_milesimas: r.recibida ?? 0 })) }
      await api.pedir('POST', `/api/celular/pedidos/${id}/recepcion`, { clave_solicitud: solicitud.clave({ id, ...datos }), ...datos })
      solicitud.cerrar()
    },
    /** La misma foto dos veces queda una sola: cuántas hay lo dice «ver». */
    async foto(id: number, foto: Blob): Promise<void> {
      await api.pedir('POST', `/api/celular/pedidos/${id}/recepcion/fotos`, foto)
    },
  }
}

export type ClienteRecepcion = ReturnType<typeof crearRecepcion>

// ── Textos ──

/** «2 packs», «12 unidades» o «7,85 kg». */
function cantidad(milesimas: number, r: Pick<RenglonRecepcion, 'pesable' | 'pack'>): { uno: boolean; texto: string } {
  if (r.pesable) return { uno: false, texto: formatearKgCorto(milesimas) }
  const porPack = r.pack > 1 && milesimas % (r.pack * 1000) === 0
  const n = milesimas / (porPack ? r.pack * 1000 : 1000)
  return { uno: n === 1, texto: `${n} ${porPack ? (n === 1 ? 'pack' : 'packs') : n === 1 ? 'unidad' : 'unidades'}` }
}

/** Lo pedido: «2 packs de 8», «6 unidades», «2 piezas · 8 kg». */
export function cuanto(r: RenglonRecepcion): string {
  const { texto } = cantidad(r.esperada, r)
  if (r.pesable) return r.piezas === null ? texto : `${r.piezas === 1 ? '1 pieza' : `${r.piezas} piezas`} · ${texto}`
  return texto.includes('pack') ? `${texto} de ${r.pack}` : texto
}

export function textoLlego(r: RenglonRecepcion): string | null {
  if (r.recibida === null) return null
  if (r.recibida === 0) return 'No llegó'
  const c = cantidad(r.recibida, r)
  return `${c.uno ? 'Llegó' : 'Llegaron'} ${c.texto}`
}

export function textoFalta(r: RenglonRecepcion): string | null {
  if (r.recibida === null || r.recibida === 0 || r.recibida >= r.esperada) return null
  const c = cantidad(r.esperada - r.recibida, r)
  return `${c.uno ? 'Falta' : 'Faltan'} ${c.texto}`
}

const productos = (n: number): string => (n === 1 ? '1 producto' : `${n} productos`)

/** Lo que se avisa antes de terminar; null si llegó todo. */
export function textoTerminar(rs: readonly RenglonRecepcion[]): string | null {
  const nada = rs.filter((r) => !r.recibida).length
  const menos = rs.filter((r) => textoFalta(r) !== null).length
  if (nada + menos === 0) return null
  const incompletos = `${menos === 1 ? 'llegó incompleto' : 'llegaron incompletos'}`
  const que = nada === 0 ? `${productos(menos)} ${incompletos}` : `${nada === 1 ? 'No llegó' : 'No llegaron'} ${productos(nada)}${menos === 0 ? '' : ` y ${menos} ${incompletos}`}`
  return `${que}. Queda anotado en el pedido.`
}

// ── Tildar ──

export const alternar = (r: RenglonRecepcion): RenglonRecepcion => ({ ...r, recibida: r.recibida ? null : r.esperada })
/** Lo ya anotado, aunque sea «No llegó», queda. */
export const llegoTodo = (rs: readonly RenglonRecepcion[]): RenglonRecepcion[] => rs.map((r) => (r.recibida === null ? { ...r, recibida: r.esperada } : r))
export const recibidos = (rs: readonly RenglonRecepcion[]): number => rs.filter((r) => (r.recibida ?? 0) > 0).length

/** Lo escrito en la hoja, en milésimas; null si no sirve. */
export function leerLlegada(texto: string, r: Pick<RenglonRecepcion, 'pesable' | 'pack'>, enPacks: boolean): number | null {
  if (texto.trim() === '') return null
  const n = parsearCantidadMilesimas(texto, r.pesable)
  if (n === null) return null
  const total = enPacks ? n * r.pack : n
  return total <= MAX_CANTIDAD ? total : null
}

/** Lo tildado y sin terminar, por pedido: salir a mirar otra cosa no obliga a contar de nuevo. */
export const borradores = new Map<number, readonly RenglonRecepcion[]>()

/** Al volver a entrar sin haber terminado: vale lo tildado, si de ese renglón se espera lo mismo. */
export function conBorrador(rs: readonly RenglonRecepcion[], antes: readonly RenglonRecepcion[]): RenglonRecepcion[] {
  return rs.map((r) => {
    const b = antes.find((x) => x.itemId === r.itemId && x.esperada === r.esperada)
    return b === undefined ? r : { ...r, recibida: b.recibida }
  })
}
