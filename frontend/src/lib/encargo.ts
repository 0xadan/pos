// La compra encargada vista desde la PC (RF-78, RF-94, RN-27; láminas propuestas-2026-12-30-compra-encargada): mandarla,
// seguirla, la rendición y qué no coincide con la boleta. La cuenta y la lectura son las del celular de quien compra.
import { leerCompra, ultimoBulto, voyYo, type Compra, type CompraCruda, type RenglonCompra } from '../celular/lib/compra'
import { crearClientePedidos, type DatosEncargo } from '../celular/lib/pedidosCelular'
import { ErrorApi, MENSAJE_SIN_CONEXION, type Api } from './api'
import { costoUnitarioDePack, formatearPantalla, importeDeBultos, multiplicarDividirHaciaCero, parsearPuntosBasicosNoNegativo } from './dinero'
import { centavosDeCampo } from './formProducto'
import type { EstadoPedido, MotivoPedido, ResumenEncargo } from './reposicionApi'
import { textoBultos, textoCantidad } from './reposicionVista'

export type { Comprador, DatosEncargo } from '../celular/lib/pedidosCelular'

export interface EncargoPC extends Compra {
  gastado: number
  /** Negativo si puso plata de más. */
  vuelto: number
  respondidos: number
  terminadaEn: string | null
  ultimaRespuesta: string | null
  /** Las fotos de la boleta. */
  hojas: { id: number; sacadaEn: string }[]
}

interface EncargoCrudo extends CompraCruda {
  respondidos: number
  gastado_centavos: number
  vuelto_centavos: number
  cierre: { terminada_en: string } | null
  fotos: { id: number; created_at: string }[]
}

export function mapearEncargo(v: unknown): EncargoPC {
  const c = v as EncargoCrudo
  const compra = leerCompra(c)
  const horas = compra.renglones.flatMap((r) => (r.respuesta === null ? [] : [r.respuesta.hora]))
  return {
    ...compra,
    terminada: c.cierre !== null,
    terminadaEn: c.cierre?.terminada_en ?? null,
    gastado: c.gastado_centavos,
    vuelto: c.vuelto_centavos,
    respondidos: c.respondidos,
    ultimaRespuesta: horas.length === 0 ? null : horas.reduce((a, b) => (Date.parse(b) > Date.parse(a) ? b : a)),
    hojas: c.fotos.map((f) => ({ id: f.id, sacadaEn: f.created_at })),
  }
}

export const urlHoja = (pedidoId: number, hojaId: number): string => `/api/pedidos/${pedidoId}/encargo/fotos/${hojaId}`

export function crearClienteEncargo(api: Pick<Api, 'pedir'>, nuevaClave: () => string = () => crypto.randomUUID(), buscar: typeof fetch = (...a) => fetch(...a)) {
  const { opciones, encargar } = crearClientePedidos(api, nuevaClave)
  return {
    opciones,
    encargar,
    async ver(pedidoId: number): Promise<EncargoPC> {
      return mapearEncargo(await api.pedir<unknown>('GET', `/api/pedidos/${pedidoId}/encargo`))
    },
    /** La foto tal como se sacó, para leerla con la IA. */
    async hoja(pedidoId: number, hojaId: number): Promise<Blob> {
      let r: Response
      try {
        r = await buscar(urlHoja(pedidoId, hojaId), { credentials: 'same-origin' })
      } catch {
        throw new ErrorApi('sin_conexion', MENSAJE_SIN_CONEXION, 0)
      }
      if (!r.ok) throw new ErrorApi('sin_foto', 'La foto no está en esta PC.', r.status)
      return r.blob()
    },
  }
}
export type ClienteEncargo = ReturnType<typeof crearClienteEncargo>

// ── «Mandar la compra» ──

export type CampoEncargo = 'quien' | 'tope' | 'efectivo' | 'consultar'
export interface TextosEncargo {
  compradorId: number | null
  tope: string
  efectivo: string
  consultar: string
  conCostos: boolean
}

export function datosDeEncargo(t: TextosEncargo): { ok: true; datos: DatosEncargo } | { ok: false; campo: CampoEncargo; error: string } {
  const no = (campo: CampoEncargo, error: string) => ({ ok: false, campo, error }) as const
  if (t.compradorId === null) return no('quien', 'Elegí quién va a comprar.')
  const tope = centavosDeCampo(t.tope)
  if (tope === null || tope <= 0) return no('tope', 'Poné un tope mayor que cero.')
  const efectivo = t.efectivo.trim() === '' ? 0 : centavosDeCampo(t.efectivo)
  if (efectivo === null || efectivo < 0) return no('efectivo', 'Ese importe no es válido.')
  const consultarDesde = parsearPuntosBasicosNoNegativo(t.consultar)
  if (consultarDesde === null || consultarDesde < 100 || consultarDesde > 10_000) return no('consultar', 'El porcentaje va de 1 a 100.')
  return { ok: true, datos: { compradorId: t.compradorId, tope, efectivo, consultarDesde, conCostos: t.conCostos } }
}

// ── Textos ──

export interface EstadoTexto {
  tono: 'listo' | 'atencion' | 'error' | 'apagado' | 'info'
  texto: string
  icono?: 'cerrar' | 'atencion' | 'listo'
}

export function motivoPC(m: MotivoPedido | null | undefined): EstadoTexto | null {
  if (m === 'SE_ACABO') return { tono: 'error', texto: 'Se acabó', icono: 'cerrar' }
  if (m === 'QUEDA_POCO') return { tono: 'atencion', texto: 'Queda poco' }
  if (m === 'SE_VENDE') return { tono: 'apagado', texto: 'Se vende', icono: 'listo' }
  return null
}

const cuanto = (milesimas: number, porBulto: number, pesable: boolean): string => {
  if (pesable) return textoCantidad(milesimas, 'PESABLE')
  return textoBultos(milesimas, porBulto)?.replace('bulto', 'pack') ?? `${textoCantidad(milesimas, 'NORMAL')} u.`
}

export function pediste(r: RenglonCompra): string {
  const c = cuanto(r.cantidad, r.porBulto, r.pesable)
  return r.piezas === null ? c : `${r.piezas} ${r.piezas === 1 ? 'pieza' : 'piezas'} · ${c}`
}

export function respuestaPC(r: RenglonCompra): EstadoTexto | null {
  const x = r.respuesta
  switch (x?.resultado) {
    case undefined:
      return null
    case 'LLEVADO':
      // Un pesable puede venir con otros kilos que los pedidos.
      return { tono: 'listo', texto: r.pesable && x!.cantidad !== r.cantidad ? `Llevó ${textoCantidad(x!.cantidad, 'PESABLE')}` : 'Lo llevó' }
    case 'MENOS':
      return { tono: 'atencion', texto: `Llevó menos: ${cuanto(x!.cantidad, x!.porBulto, r.pesable)}` }
    case 'NO_HABIA':
      return { tono: 'apagado', texto: 'No había' }
    case 'CARO':
      return { tono: 'atencion', texto: 'Estaba caro' }
    case 'REEMPLAZO':
      return { tono: 'info', texto: 'Llevó otro' }
  }
}

/** Lo que cambió contra el último costo, cortado hacia cero; `avisar` desde el porcentaje con que se mandó. */
export function cambioDePrecio(r: RenglonCompra, desde: number): { texto: string; avisar: boolean } | null {
  const antes = ultimoBulto(r)
  const hoy = r.respuesta?.precioBulto ?? null
  if (antes === null || hoy === null || r.respuesta?.resultado === 'REEMPLAZO') return null
  if (hoy === antes) return { texto: 'Igual', avisar: false }
  const pb = multiplicarDividirHaciaCero(hoy - antes, 10_000, antes)
  const entero = Math.trunc(Math.abs(pb) / 100)
  return { texto: `${hoy > antes ? 'Subió' : 'Bajó'} ${entero === 0 ? 'menos de 1' : entero} %`, avisar: pb >= desde }
}

/** Cómo va, en la lista de pedidos; null: lo de cualquier pedido. */
export function estadoDeEncargo(estado: EstadoPedido, e: ResumenEncargo | null | undefined, renglones: number): EstadoTexto | null {
  if (estado !== 'ENVIADO' || !e || e.conCompra) return null
  if (e.terminada) return { tono: 'atencion', texto: 'Terminada · falta la boleta' }
  return { tono: 'info', texto: `En el celular · ${e.respondidos} de ${renglones}` }
}

/** El último renglón de la rendición; null si no llevó efectivo. */
export function rendicionPC(e: EncargoPC): { texto: string; importe: number } | null {
  if (e.efectivo === 0) return null
  const yo = voyYo(e)
  if (e.vuelto < 0) return { texto: yo ? 'Pusiste de más' : 'Puso de su plata', importe: -e.vuelto }
  return { texto: yo ? 'Te sobró' : 'Te devuelve', importe: e.vuelto }
}

// ── A la compra ──

export interface RenglonRespondido {
  productoId: number
  cantidadMilesimas: number
  unidadesPorPack: number
  costoPackCentavos: number
}

const loQueTrajo = (r: RenglonCompra): { id: number; nombre: string } => r.respuesta?.reemplazo ?? { id: r.productoId, nombre: r.nombre }

/**
 * Lo que se llevó, con el precio de hoy, para cargar la compra a mano. Va un renglón por producto (la compra no admite
 * repetidos): con el mismo bulto, el precio del pack promediado por lo que se llevó; con bultos distintos, por unidad,
 * importe total sobre cantidad. `promediados`: los que se llevaron a más de un precio.
 */
export function compraDeLoRespondido(e: Compra): { renglones: RenglonRespondido[]; sinResponder: number; promediados: string[] } {
  interface Parte {
    cantidad: number
    porBulto: number
    precio: number
  }
  const porProducto = new Map<number, { nombre: string; partes: Parte[] }>()
  for (const r of e.renglones) {
    const x = r.respuesta
    if (x === null || x.cantidad === 0 || x.precioBulto === null) continue
    const { id, nombre } = loQueTrajo(r)
    const p = porProducto.get(id) ?? { nombre, partes: [] }
    p.partes.push({ cantidad: x.cantidad, porBulto: x.porBulto, precio: x.precioBulto })
    porProducto.set(id, p)
  }
  const promediados: string[] = []
  const renglones = [...porProducto].map(([productoId, { nombre, partes }]): RenglonRespondido => {
    const uno = partes[0]!
    const cantidadMilesimas = partes.reduce((s, p) => s + p.cantidad, 0)
    // El precio por unidad, comparado sin dividir.
    if (partes.some((p) => p.precio * uno.porBulto !== uno.precio * p.porBulto)) promediados.push(nombre)
    if (partes.every((p) => p.porBulto === uno.porBulto)) {
      if (partes.every((p) => p.precio === uno.precio)) return { productoId, cantidadMilesimas, unidadesPorPack: uno.porBulto, costoPackCentavos: uno.precio }
      const pesado = partes.reduce((s, p) => s + p.precio * p.cantidad, 0)
      return { productoId, cantidadMilesimas, unidadesPorPack: uno.porBulto, costoPackCentavos: costoUnitarioDePack(pesado, cantidadMilesimas) }
    }
    const total = partes.reduce((s, p) => s + importeDeBultos(p.precio, p.cantidad, p.porBulto), 0)
    return { productoId, cantidadMilesimas, unidadesPorPack: 1, costoPackCentavos: costoUnitarioDePack(total * 1000, cantidadMilesimas) }
  })
  return { renglones, sinResponder: e.renglones.filter((r) => r.respuesta === null).length, promediados }
}

export interface RenglonBoleta {
  productoId: number
  nombre: string
  cantidadMilesimas: number
  costoUnitarioCentavos: number
}
export interface Diferencia {
  producto: string
  texto: string
}

/** Qué no coincide entre lo que se anotó en la compra y lo que dice la boleta. No traba nada: lo decide el Dueño. */
export function diferenciasConBoleta(e: Compra, boleta: readonly RenglonBoleta[]): Diferencia[] {
  const out: Diferencia[] = []
  const anotados = new Set<number>()
  for (const r of e.renglones) {
    const x = r.respuesta
    if (x === null || x.cantidad === 0 || x.precioBulto === null) continue
    const { id, nombre } = loQueTrajo(r)
    if (anotados.has(id)) continue
    anotados.add(id)
    const mios = e.renglones.filter((y) => y.respuesta !== null && y.respuesta.cantidad > 0 && loQueTrajo(y).id === id)
    const suyos = boleta.filter((b) => b.productoId === id)
    if (suyos.length === 0) {
      out.push({ producto: nombre, texto: 'lo llevó y no está en esta boleta.' })
      continue
    }
    const anoto = mios.reduce((s, y) => s + y.respuesta!.cantidad, 0)
    const dice = suyos.reduce((s, b) => s + b.cantidadMilesimas, 0)
    const texto = (m: number): string => (r.pesable ? textoCantidad(m, 'PESABLE') : `${textoCantidad(m, 'NORMAL')} u.`)
    if (anoto !== dice) out.push({ producto: nombre, texto: `anotó ${texto(anoto)} y la boleta dice ${texto(dice)}${r.pesable ? '.' : ''}` })
    // El costo por unidad de la boleta ya viene redondeado: hasta un centavo no es una diferencia.
    const unidad = costoUnitarioDePack(x.precioBulto, x.porBulto)
    // Si lo anotó a más de un precio, vale cualquiera de ellos.
    const anotadas = mios.flatMap((y) => (y.respuesta!.precioBulto === null ? [] : [costoUnitarioDePack(y.respuesta!.precioBulto, y.respuesta!.porBulto)]))
    const otro = suyos.find((b) => anotadas.every((a) => Math.abs(b.costoUnitarioCentavos - a) > 1))
    if (otro) out.push({ producto: nombre, texto: `anotó ${formatearPantalla(unidad)} ${r.pesable ? 'el kilo' : 'cada uno'} y la boleta dice ${formatearPantalla(otro.costoUnitarioCentavos)}.` })
  }
  for (const b of boleta) {
    if (anotados.has(b.productoId)) continue
    anotados.add(b.productoId)
    out.push({ producto: b.nombre, texto: 'está en la boleta y no anotó que lo llevó.' })
  }
  return out
}
