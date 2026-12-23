// Cliente HTTP del informe de ventas (Alt+Z; RF-64, CP-42, HU-19) y del informe de control (RF-76, HU-19,
// T-PC4-05). Los importes vienen calculados del backend: acá no se recalcula nada. T-PC1-22.
import type { Api } from './api'

export type VistaInforme = 'dia' | 'medio' | 'producto' | 'rubro'

export interface Periodo {
  desde: string
  hasta: string
}

export interface InformeVentas {
  tickets: number
  ventasCentavos: number
  devolucionesCentavos: number
  netoCentavos: number
  /** Ventas / tickets, redondeado en el backend (mitad lejos de cero); 0 sin ventas. T-DIS-04. */
  ticketPromedioCentavos?: number
  /** El mismo promedio en pesos enteros, redondeado una vez en el backend desde el exacto (lo que muestra el Informe). */
  ticketPromedioPesos?: number
  dias: Array<{
    fecha: string
    tickets: number
    ventasCentavos: number
    devolucionesCentavos: number
    netoCentavos: number
  }>
  /** `cobros`: pagos de ventas con ese medio (una devolución no cuenta). */
  medios: Array<{ medio: string; montoCentavos: number; cobros?: number }>
  productos: Array<{
    productoId: number | null
    nombre: string
    cantidadMilesimas: number
    unidad: string
    montoCentavos: number
  }>
  rubros: Array<{ rubroId: number | null; nombre: string; montoCentavos: number }>
}

export interface HoraPico {
  /** Hora de inicio y de fin, 0 a 24 (18 y 20 = «de 18 a 20 h»). */
  desdeHora: number
  hastaHora: number
  /** Parte de las ventas del período en esa franja, en puntos básicos (3100 = 31 %). */
  porcentajePb: number
}

interface TotalesJSON {
  tickets: number
  ventas_centavos: number
  devoluciones_centavos: number
  neto_centavos: number
}

interface InformeJSON extends TotalesJSON {
  ticket_promedio_centavos?: number
  ticket_promedio_pesos?: number
  dias: Array<TotalesJSON & { fecha: string }>
  medios: Array<{ medio: string; monto_centavos: number; cobros?: number }>
  productos: Array<{
    producto_id: number | null
    nombre: string
    cantidad_milesimas: number
    unidad: string
    monto_centavos: number
  }>
  rubros: Array<{ rubro_id: number | null; nombre: string; monto_centavos: number }>
}

/** `ANULACION` es la devolución. Los cuatro últimos son contrato pendiente del backend. */
export type TipoEventoControl = 'CAJON_SIN_VENTA' | 'ANULACION' | 'DESCUENTO' | 'TICKET_CANCELADO' | 'RENGLON_QUITADO' | 'RETIRO' | 'INGRESO'

/** Informe de control (RF-76): cajón sin venta, anulaciones y descuentos manuales. Montos siempre ≥ 0. */
export interface InformeControl {
  cajones: number
  anulaciones: number
  descuentos: number
  anuladoCentavos: number
  descontadoCentavos: number
  /** Tickets cancelados (contrato pendiente): sin dato, ausente. */
  cancelados?: number
  canceladoCentavos?: number
  usuarios: Array<{
    cancelados?: number
    canceladoCentavos?: number
    usuario: string
    cajones: number
    anulaciones: number
    descuentos: number
    anuladoCentavos: number
    descontadoCentavos: number
  }>
  /** En el orden de la API (del más viejo al más nuevo). */
  eventos: Array<{
    id: number
    /** ISO con -03:00, tal como lo manda el backend. */
    fechaHora: string
    tipo: TipoEventoControl
    usuario: string
    autorizante: string
    motivo: string
    detalle: string
    ventaId: number | null
    /** 0 en el cajón sin venta. */
    montoCentavos: number
  }>
}

interface ResumenControlJSON {
  cajones: number
  anulaciones: number
  descuentos: number
  anulado_centavos: number
  descontado_centavos: number
  cancelados?: number
  cancelado_centavos?: number
}

interface InformeControlJSON extends ResumenControlJSON {
  usuarios: Array<ResumenControlJSON & { usuario: string }>
  eventos: Array<{
    id: number
    fecha_hora: string
    tipo: TipoEventoControl
    usuario: string
    autorizante: string
    motivo: string
    detalle: string
    venta_id: number | null
    monto_centavos: number
  }>
}

function resumenControl(r: ResumenControlJSON) {
  return {
    cajones: r.cajones,
    anulaciones: r.anulaciones,
    descuentos: r.descuentos,
    anuladoCentavos: r.anulado_centavos,
    descontadoCentavos: r.descontado_centavos,
    ...(typeof r.cancelados === 'number' ? { cancelados: r.cancelados, canceladoCentavos: r.cancelado_centavos ?? 0 } : {}),
  }
}

function totales(t: TotalesJSON) {
  return {
    tickets: t.tickets,
    ventasCentavos: t.ventas_centavos,
    devolucionesCentavos: t.devoluciones_centavos,
    netoCentavos: t.neto_centavos,
  }
}

export function crearClienteInformes(api: Api) {
  return {
    async ventas({ desde, hasta }: Periodo): Promise<InformeVentas> {
      const q = new URLSearchParams({ desde, hasta })
      const r = await api.pedir<InformeJSON>('GET', `/api/informes/ventas?${q}`)
      return {
        ...totales(r),
        ...(r.ticket_promedio_centavos !== undefined ? { ticketPromedioCentavos: r.ticket_promedio_centavos } : {}),
        ...(r.ticket_promedio_pesos !== undefined ? { ticketPromedioPesos: r.ticket_promedio_pesos } : {}),
        dias: r.dias.map((d) => ({ fecha: d.fecha, ...totales(d) })),
        medios: r.medios.map((m) => ({ medio: m.medio, montoCentavos: m.monto_centavos, ...(m.cobros !== undefined ? { cobros: m.cobros } : {}) })),
        productos: r.productos.map((p) => ({
          productoId: p.producto_id,
          nombre: p.nombre,
          cantidadMilesimas: p.cantidad_milesimas,
          unidad: p.unidad,
          montoCentavos: p.monto_centavos,
        })),
        rubros: r.rubros.map((x) => ({ rubroId: x.rubro_id, nombre: x.nombre, montoCentavos: x.monto_centavos })),
      }
    },

    /** Franja de dos horas con más ventas del período (RF-64); null sin ventas. */
    async horaPico({ desde, hasta }: Periodo): Promise<HoraPico | null> {
      const r = await api.pedir<{ hora_desde: number; hora_hasta: number; porcentaje_pb: number } | null>(
        'GET',
        `/api/informes/ventas/hora-pico?${new URLSearchParams({ desde, hasta })}`,
      )
      return r ? { desdeHora: r.hora_desde, hastaHora: r.hora_hasta, porcentajePb: r.porcentaje_pb } : null
    },

    /** Imprime la vista del período (POST /api/informes/ventas/imprimir, T-DIS-04). 409 no_disponible si la impresora falla. */
    async imprimir(vista: VistaInforme, { desde, hasta }: Periodo): Promise<void> {
      await api.pedir<{ impreso: boolean }>('POST', '/api/informes/ventas/imprimir', { desde, hasta, vista })
    },

    /** GET /api/informes/control (RF-76, solo Dueño). */
    async control({ desde, hasta }: Periodo): Promise<InformeControl> {
      const q = new URLSearchParams({ desde, hasta })
      const r = await api.pedir<InformeControlJSON>('GET', `/api/informes/control?${q}`)
      return {
        ...resumenControl(r),
        usuarios: r.usuarios.map((u) => ({ usuario: u.usuario, ...resumenControl(u) })),
        eventos: r.eventos.map((e) => ({
          id: e.id,
          fechaHora: e.fecha_hora,
          tipo: e.tipo,
          usuario: e.usuario,
          autorizante: e.autorizante,
          motivo: e.motivo,
          detalle: e.detalle,
          ventaId: e.venta_id,
          montoCentavos: e.monto_centavos,
        })),
      }
    },

    urlCsvControl({ desde, hasta }: Periodo): string {
      return `/api/informes/control.csv?${new URLSearchParams({ desde, hasta })}`
    },

    urlCsv(vista: VistaInforme, { desde, hasta }: Periodo): string {
      return `/api/informes/ventas.csv?${new URLSearchParams({ vista, desde, hasta })}`
    },
  }
}
