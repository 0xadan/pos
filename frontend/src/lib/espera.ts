// Cliente HTTP y helpers puros de tickets en espera (RF-02, RF-05, RNF-03,
// RNF-09, RNF-12, RNF-15). Sin reintentos automáticos en POST. Plan T-PC1-14.
import { ErrorApi, MENSAJE_GENERICO, type Api } from './api'
import { formatearKg } from './dinero'
import { mapearVenta, type ItemTicket, type VentaJSON, type VentaTicket } from './ticket'
import { partesAR } from './fechaAR'

export interface ResultadoListarEspera {
  tickets: VentaTicket[]
  cantidad: number
}

export interface ResultadoPausa {
  pausada: VentaTicket
  enEspera: number
}

export interface ResultadoRetoma {
  venta: VentaTicket
  autoPausada: VentaTicket | null
  enEspera: number
}

export interface ClienteEspera {
  listar(): Promise<ResultadoListarEspera>
  pausar(): Promise<ResultadoPausa>
  retomar(ventaId: number): Promise<ResultadoRetoma>
}

interface RespuestaListarEsperaJSON {
  tickets: VentaJSON[]
  cantidad: number
}

interface RespuestaPausarJSON {
  venta: VentaJSON | null
  pausada: VentaJSON | null
  en_espera: number
}

interface RespuestaRetomarJSON {
  venta: VentaJSON | null
  auto_pausada: VentaJSON | null
  en_espera: number
}

export function crearClienteEspera(api: Api): ClienteEspera {
  return {
    async listar() {
      const r = await api.pedir<RespuestaListarEsperaJSON>('GET', '/api/caja/espera')
      return {
        tickets: r.tickets.map(mapearVenta),
        cantidad: r.cantidad,
      }
    },

    async pausar() {
      const r = await api.pedir<RespuestaPausarJSON>('POST', '/api/caja/ticket/espera')
      if (r.pausada === null) throw new ErrorApi('error_interno', MENSAJE_GENERICO, 0)
      return {
        pausada: mapearVenta(r.pausada),
        enEspera: r.en_espera,
      }
    },

    async retomar(ventaId) {
      if (!Number.isSafeInteger(ventaId) || ventaId <= 0) {
        throw new ErrorApi('datos_invalidos', 'Ese ticket no es válido.', 0)
      }
      const r = await api.pedir<RespuestaRetomarJSON>('POST', `/api/caja/espera/${ventaId}/retomar`)
      if (r.venta === null) throw new ErrorApi('error_interno', MENSAJE_GENERICO, 0)
      return {
        venta: mapearVenta(r.venta),
        autoPausada: r.auto_pausada === null ? null : mapearVenta(r.auto_pausada),
        enEspera: r.en_espera,
      }
    },
  }
}

/**
 * Formatea una fecha ISO UTC en hora de America/Argentina/Buenos_Aires:
 * "HH:mm" si corresponde al mismo día BA que `ahora`; "dd/MM HH:mm" si es de otro día.
 */
export function formatearHoraEspera(fechaHoraIso: string, ahora: Date = new Date()): string {
  const fecha = new Date(fechaHoraIso)
  if (Number.isNaN(fecha.getTime()) || Number.isNaN(ahora.getTime())) return ''
  const f = partesAR(fecha)
  const h = partesAR(ahora)
  if (f.anio === h.anio && f.mes === h.mes && f.dia === h.dia) {
    return `${f.hora}:${f.minuto}`
  }
  return `${f.dia}/${f.mes} ${f.hora}:${f.minuto}`
}

/** De quién es un ticket en espera: cliente y seña; sin ninguno, «Sin cliente» (RF-02). */
export function quienEspera(t: Pick<VentaTicket, 'cliente' | 'sena'>): string {
  return [t.cliente?.nombre, t.sena].filter(Boolean).join(' · ') || 'Sin cliente'
}

/**
 * Detalle de una fila de Tickets en espera (T-DIS-04, lienzo Espera): «4 artículos · Rexona, Coca-Cola y 2 más»,
 * «1 artículo · Jamón cocido 0,300 kg». Cuenta las unidades que dice el backend, como la cabecera de la caja (RF-68);
 * hasta 3 productos se nombran todos y con más, los 2 primeros y «y N más». Pesables con sus kilos, sin floats.
 */
export function detalleEspera({ unidades, items }: Pick<VentaTicket, 'unidades' | 'items'>): string {
  const n = items.length
  const cuantos = `${unidades} ${unidades === 1 ? 'artículo' : 'artículos'}`
  if (n === 0) return cuantos
  const nombre = (it: ItemTicket): string =>
    it.tipo === 'PESABLE' ? `${it.descripcion} ${formatearKg(it.cantidadMilesimas)}` : it.descripcion
  const nombres = items.map(nombre)
  let lista: string
  if (n === 1) lista = nombres[0]
  else if (n <= 3) lista = `${nombres.slice(0, -1).join(', ')} y ${nombres[n - 1]}`
  // Con muchos, C-En-espera nombra los dos primeros por su primera palabra.
  else lista = `${items.slice(0, 2).map((it) => it.descripcion.split(' ')[0]).join(', ')} y ${n - 2} más`
  return `${cuantos} · ${lista}`
}
