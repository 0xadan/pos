// Cliente de rentabilidad (RF-22, RN-26, HU-12; T-PC5-06): GET /api/informes/rentabilidad y
// GET /api/informes/mapa-productos. Solo Dueño. Pasa de snake a camel con enteros validados: los importes (centavos),
// las cantidades (milésimas) y los porcentajes (puntos básicos) llegan calculados y no se recalculan acá.
// Los campos de capital parado (`capital_parado_centavos`, `capital_estimado`) se ignoran: son de T-PC6-04.
import type { Api } from './api'

export type TipoImporte = 'real' | 'estimada' | 'ninguna'
export type CategoriaMapa = 'ESTRELLA' | 'GANCHO' | 'INMOVILIZADO' | 'A_REVISAR' | 'SIN_CLASIFICAR'

export interface Importes {
  montoCentavos: number
  costoCentavos: number
  gananciaCentavos: number
  comisionCentavos: number
  netaCentavos: number
}

export interface FilaRentabilidad extends Importes {
  nombre: string
  gananciaTipo: TipoImporte
  comisionTipo: TipoImporte
}
export interface ProductoRentabilidad extends FilaRentabilidad {
  productoId: number | null
  cantidadMilesimas: number
  unidad: string
}
export interface RubroRentabilidad extends FilaRentabilidad {
  rubroId: number | null
}

export interface AvisoComision {
  cuentaCobroId: number
  cuenta: string
  medio: string
  cuotas: number | null
  mensaje: string
}

export interface InformeRentabilidad {
  desde: string
  hasta: string
  totales: Importes
  productos: ProductoRentabilidad[]
  rubros: RubroRentabilidad[]
  comisionesAparte: { cuentaCorrienteCentavos: number; cobrosRecibidosCentavos: number; ventasSinProductosCentavos: number }
  avisos: AvisoComision[]
}

export interface ProductoMapa {
  productoId: number
  nombre: string
  categoria: CategoriaMapa
  tickets: number
  montoCentavos: number
  netaCentavos: number
  margenNetoPb: number
  /** Margen sobre el costo, como en la ficha; null sin costo. No cambia la categoría. */
  margenSobreCostoPb: number | null
  /** Vendido y stock del producto (contrato pendiente en el backend): null mientras no lleguen. */
  cantidadMilesimas: number | null
  unidad: string
  stockMilesimas: number | null
  ticketPromedioCentavos: number
  gananciaTipo: TipoImporte
  comisionTipo: TipoImporte
  /** RF-22, RN-17: stock × costo del Inmovilizado, en centavos; null sin control de stock efectivo. */
  capitalParadoCentavos: number | null
  /** El costo del capital parado es estimado (se muestra «≈»). */
  capitalEstimado: boolean
}

export interface MapaProductos {
  dias: number
  desde: string
  hasta: string
  ticketPromedioCentavos: number
  umbrales: { margenAltoPb: number; margenBajoPb: number; ganchoTicketFactorPb: number; frecuenciaCortePb: number; inmovilizadoAltaDias: number }
  productos: ProductoMapa[]
  avisos: AvisoComision[]
}

interface ImportesJSON {
  monto_centavos: number
  costo_centavos: number
  ganancia_centavos: number
  comision_centavos: number
  neta_centavos: number
}
interface TiposJSON {
  nombre: string
  ganancia_tipo: string
  comision_tipo: string
}
interface RentabilidadJSON {
  desde: string
  hasta: string
  totales: ImportesJSON
  productos: Array<ImportesJSON & TiposJSON & { producto_id: number | null; cantidad_milesimas: number; unidad: string }>
  rubros: Array<ImportesJSON & TiposJSON & { rubro_id: number | null }>
  comisiones_aparte: { cuenta_corriente_centavos: number; cobros_recibidos_centavos: number; ventas_sin_productos_centavos: number }
  avisos: AvisoJSON[]
}
interface AvisoJSON {
  cuenta_cobro_id: number
  cuenta: string
  medio: string
  cuotas: number | null
  mensaje: string
}
interface MapaJSON {
  dias: number
  desde: string
  hasta: string
  ticket_promedio_centavos: number
  umbrales: { margen_alto_pb: number; margen_bajo_pb: number; gancho_ticket_factor_pb: number; frecuencia_corte_pb: number; inmovilizado_alta_dias: number }
  productos: Array<{
    producto_id: number
    nombre: string
    categoria: string
    tickets: number
    monto_centavos: number
    neta_centavos: number
    margen_neto_pb: number
    margen_sobre_costo_pb?: number | null
    cantidad_milesimas?: number | null
    unidad?: string
    stock_milesimas?: number | null
    ticket_promedio_centavos: number
    ganancia_tipo: string
    comision_tipo: string
    capital_parado_centavos?: number | null
    capital_estimado?: boolean
  }>
  avisos: AvisoJSON[]
}

function entero(n: unknown, campo: string): number {
  if (typeof n !== 'number' || !Number.isSafeInteger(n)) throw new Error(`${campo}: no es un entero`)
  return n
}
function enteroONulo(n: unknown, campo: string): number | null {
  return n === null || n === undefined ? null : entero(n, campo)
}
function booleano(b: unknown, campo: string): boolean {
  if (typeof b !== 'boolean') throw new Error(`${campo}: no es booleano`)
  return b
}
function tipo(t: string, campo: string): TipoImporte {
  if (t !== 'real' && t !== 'estimada' && t !== 'ninguna') throw new Error(`${campo}: tipo desconocido`)
  return t
}
const CATEGORIAS: readonly string[] = ['ESTRELLA', 'GANCHO', 'INMOVILIZADO', 'A_REVISAR', 'SIN_CLASIFICAR']

function importes(j: ImportesJSON): Importes {
  return {
    montoCentavos: entero(j.monto_centavos, 'monto_centavos'),
    costoCentavos: entero(j.costo_centavos, 'costo_centavos'),
    gananciaCentavos: entero(j.ganancia_centavos, 'ganancia_centavos'),
    comisionCentavos: entero(j.comision_centavos, 'comision_centavos'),
    netaCentavos: entero(j.neta_centavos, 'neta_centavos'),
  }
}
function avisos(a: AvisoJSON[]): AvisoComision[] {
  return a.map((x) => ({
    cuentaCobroId: entero(x.cuenta_cobro_id, 'cuenta_cobro_id'),
    cuenta: x.cuenta,
    medio: x.medio,
    cuotas: enteroONulo(x.cuotas, 'cuotas'),
    mensaje: x.mensaje,
  }))
}

export function crearClienteRentabilidad(api: Api) {
  return {
    /** GET /api/informes/rentabilidad?desde=&hasta= (400 `datos_invalidos` si el rango no sirve). */
    async rentabilidad({ desde, hasta }: { desde: string; hasta: string }): Promise<InformeRentabilidad> {
      const r = await api.pedir<RentabilidadJSON>('GET', `/api/informes/rentabilidad?${new URLSearchParams({ desde, hasta })}`)
      return {
        desde: r.desde,
        hasta: r.hasta,
        totales: importes(r.totales),
        productos: r.productos.map((p) => ({
          productoId: enteroONulo(p.producto_id, 'producto_id'),
          nombre: p.nombre,
          cantidadMilesimas: entero(p.cantidad_milesimas, 'cantidad_milesimas'),
          unidad: p.unidad,
          ...importes(p),
          gananciaTipo: tipo(p.ganancia_tipo, 'ganancia_tipo'),
          comisionTipo: tipo(p.comision_tipo, 'comision_tipo'),
        })),
        rubros: r.rubros.map((p) => ({
          rubroId: enteroONulo(p.rubro_id, 'rubro_id'),
          nombre: p.nombre,
          ...importes(p),
          gananciaTipo: tipo(p.ganancia_tipo, 'ganancia_tipo'),
          comisionTipo: tipo(p.comision_tipo, 'comision_tipo'),
        })),
        comisionesAparte: {
          cuentaCorrienteCentavos: entero(r.comisiones_aparte.cuenta_corriente_centavos, 'cuenta_corriente_centavos'),
          cobrosRecibidosCentavos: entero(r.comisiones_aparte.cobros_recibidos_centavos, 'cobros_recibidos_centavos'),
          ventasSinProductosCentavos: entero(r.comisiones_aparte.ventas_sin_productos_centavos, 'ventas_sin_productos_centavos'),
        },
        avisos: avisos(r.avisos),
      }
    },

    /** GET /api/informes/mapa-productos?dias=30|60 (RF-22). */
    async mapa(dias: 30 | 60): Promise<MapaProductos> {
      const r = await api.pedir<MapaJSON>('GET', `/api/informes/mapa-productos?${new URLSearchParams({ dias: String(dias) })}`)
      return {
        dias: entero(r.dias, 'dias'),
        desde: r.desde,
        hasta: r.hasta,
        ticketPromedioCentavos: entero(r.ticket_promedio_centavos, 'ticket_promedio_centavos'),
        umbrales: {
          margenAltoPb: entero(r.umbrales.margen_alto_pb, 'margen_alto_pb'),
          margenBajoPb: entero(r.umbrales.margen_bajo_pb, 'margen_bajo_pb'),
          ganchoTicketFactorPb: entero(r.umbrales.gancho_ticket_factor_pb, 'gancho_ticket_factor_pb'),
          frecuenciaCortePb: entero(r.umbrales.frecuencia_corte_pb, 'frecuencia_corte_pb'),
          inmovilizadoAltaDias: entero(r.umbrales.inmovilizado_alta_dias, 'inmovilizado_alta_dias'),
        },
        productos: r.productos.map((p) => {
          if (!CATEGORIAS.includes(p.categoria)) throw new Error('categoria: desconocida')
          return {
            productoId: entero(p.producto_id, 'producto_id'),
            nombre: p.nombre,
            categoria: p.categoria as CategoriaMapa,
            tickets: entero(p.tickets, 'tickets'),
            montoCentavos: entero(p.monto_centavos, 'monto_centavos'),
            netaCentavos: entero(p.neta_centavos, 'neta_centavos'),
            margenNetoPb: entero(p.margen_neto_pb, 'margen_neto_pb'),
            margenSobreCostoPb: enteroONulo(p.margen_sobre_costo_pb, 'margen_sobre_costo_pb'),
            cantidadMilesimas: enteroONulo(p.cantidad_milesimas, 'cantidad_milesimas'),
            unidad: p.unidad ?? '',
            stockMilesimas: enteroONulo(p.stock_milesimas, 'stock_milesimas'),
            ticketPromedioCentavos: entero(p.ticket_promedio_centavos, 'ticket_promedio_centavos'),
            gananciaTipo: tipo(p.ganancia_tipo, 'ganancia_tipo'),
            comisionTipo: tipo(p.comision_tipo, 'comision_tipo'),
            capitalParadoCentavos: enteroONulo(p.capital_parado_centavos, 'capital_parado_centavos'),
            capitalEstimado: p.capital_estimado === undefined ? false : booleano(p.capital_estimado, 'capital_estimado'),
          }
        }),
        avisos: avisos(r.avisos),
      }
    },
  }
}
