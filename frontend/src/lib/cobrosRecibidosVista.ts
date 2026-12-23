// Vista de la pantalla Cobros recibidos (T-DIS-06 carril D; lienzo CobrosRecibidos y bocetos CobrosRecibidos*).
// Lógica pura: filtros, textos e insignias. RF-80, RF-81, RN-23. RNF-03, RNF-04, CP-51: nunca el nombre de quien
// paga; el detalle es el tipo de cobro y el número de operación. El backend decide y valida todo.
import { estadoFacturacionCuenta, type CobroConFactura, type CuentaFacturacion } from './cobrosFacturacion'
import type { CobroRecibido, EstadoCobroRecibido } from './cobrosRecibidos'

export type FiltroEstadoVista = EstadoCobroRecibido | 'todos'

/**
 * Chips del filtro de estado (lienzo 00f4, CobroRecibidos): «Para revisar», «Para facturar», «Facturado», «No es venta» y
 * «Todos». La cantidad va aparte (`cuentas` de `Chips`). El id `Recibido` es «Facturado».
 */
export function opcionesFiltroEstado(): { id: FiltroEstadoVista; texto: string }[] {
  return [
    { id: 'ARevisar', texto: 'Para revisar' },
    { id: 'AFacturar', texto: 'Para facturar' },
    { id: 'Recibido', texto: 'Facturado' },
    { id: 'NoEsVenta', texto: 'No es venta' },
    { id: 'todos', texto: 'Todos' },
  ]
}

/**
 * En qué chip cae un cobro: lo que espera una decisión o un comprobante es «Para facturar»; lo que ya tiene factura con CAE o
 * está atado a una venta de la caja es «Facturado» (id `Recibido`).
 */
export function categoriaCobro(c: Pick<CobroRecibido, 'estado' | 'pagoId' | 'comprobante'>): FiltroEstadoVista {
  if (c.estado === 'ARevisar' || c.estado === 'NoEsVenta') return c.estado
  if (c.estado === 'Recibido') return c.pagoId !== null ? 'Recibido' : 'AFacturar'
  const e = c.comprobante?.estado
  return e === 'FacturadaCAE' || e === 'ConNCParcial' || e === 'AnuladaConNC' ? 'Recibido' : 'AFacturar'
}

/** Cantidades de los chips «Para revisar» y «Para facturar». */
export function contarPorCategoria(cobros: readonly CobroRecibido[], f: Pick<FiltroVista, 'cuentas' | 'cuenta'>): { ARevisar: number; AFacturar: number } {
  const propios = cobros.filter((c) => deLaCuenta(c, f))
  return {
    ARevisar: propios.filter((c) => categoriaCobro(c) === 'ARevisar').length,
    AFacturar: propios.filter((c) => categoriaCobro(c) === 'AFacturar').length,
  }
}

/** «Qué es» de la fila (lienzo 00f4): el tipo de cobro en llano; la operación se ve al tocar la fila. */
export function queEsCobro(tipo: CobroRecibido['tipo']): string {
  return tipo === 'TRANSFERENCIA_CVU' ? 'Transferencia' : tipo === 'ENVIO_MP' ? 'Envío de dinero' : 'Otro ingreso'
}

export interface FiltroVista {
  /** Cuentas que se consultan (ver_cobros). */
  cuentas: readonly number[]
  /** Cuenta elegida en el desplegable; null = todas. */
  cuenta: number | null
  estado: FiltroEstadoVista
}

function deLaCuenta(c: CobroRecibido, f: Pick<FiltroVista, 'cuentas' | 'cuenta'>): boolean {
  if (!f.cuentas.includes(c.cuentaCobroId)) return false
  return f.cuenta === null || c.cuentaCobroId === f.cuenta
}

export function filtrarCobrosVista(cobros: readonly CobroRecibido[], f: FiltroVista): CobroRecibido[] {
  return cobros.filter((c) => deLaCuenta(c, f) && (f.estado === 'todos' || categoriaCobro(c) === f.estado))
}

export function contarARevisar(cobros: readonly CobroRecibido[], f: Pick<FiltroVista, 'cuentas' | 'cuenta'>): number {
  return cobros.filter((c) => deLaCuenta(c, f) && c.estado === 'ARevisar').length
}

const ZONA = 'America/Argentina/Buenos_Aires'
const formatoPartes = new Intl.DateTimeFormat('es-AR', {
  timeZone: ZONA,
  day: '2-digit',
  month: '2-digit',
  year: 'numeric',
  hour: '2-digit',
  minute: '2-digit',
  hourCycle: 'h23',
})

function partes(d: Date): Record<string, string> {
  const r: Record<string, string> = {}
  for (const p of formatoPartes.formatToParts(d)) r[p.type] = p.value
  return r
}

/** «14/12» y «13:52» en hora de Buenos Aires; de otro año, «31/12/25». */
export function fechaCortaBA(iso: string, ahora: Date): { dia: string; hora: string } {
  const d = new Date(iso)
  if (Number.isNaN(d.getTime())) return { dia: iso, hora: '' }
  const p = partes(d)
  const esteAnio = partes(ahora).year
  const dia = p.year === esteAnio ? `${p.day}/${p.month}` : `${p.day}/${p.month}/${p.year.slice(-2)}`
  return { dia, hora: `${p.hour}:${p.minute}` }
}

/** Segunda línea del detalle: número de operación (y final COELSA si viene). Sin datos del pagador. */
export function lineaOperacion(c: Pick<CobroRecibido, 'operacionId' | 'e2eFin'>): string {
  return c.e2eFin ? `Op. ${c.operacionId} · COELSA ···${c.e2eFin}` : `Op. ${c.operacionId}`
}

export type TonoInsigniaCobro = 'info' | 'exito' | 'neutra' | 'error'

/** Insignia de estado (relevamiento 8.7): A revisar azul; A facturar según su factura: con CAE «✓» verde, rechazada «✕» rojo, en trámite azul; el resto neutra. */
export function insigniaCobro(c: Pick<CobroConFactura, 'estado'> & { comprobante?: CobroConFactura['comprobante']; pagoId?: number | null }): {
  tono: TonoInsigniaCobro
  texto: string
} {
  switch (c.estado) {
    case 'ARevisar':
      return { tono: 'info', texto: 'Para revisar' }
    case 'AFacturar': {
      const e = c.comprobante?.estado
      const conCAE = e === 'FacturadaCAE' || e === 'ConNCParcial' || e === 'AnuladaConNC'
      if (e === 'RechazadaARCA') return { tono: 'error', texto: '✕ Rechazada' }
      if (e === 'PendienteCAE') return { tono: 'info', texto: '… En trámite' }
      return conCAE ? { tono: 'exito', texto: '✓ Facturado' } : { tono: 'info', texto: 'Para facturar' }
    }
    case 'NoEsVenta':
      return { tono: 'neutra', texto: 'No es venta' }
    default:
      // Recibido: atado a una venta de la caja = «✓ Facturado»; sin venta espera que el Dueño decida = «Para facturar».
      return c.pagoId != null ? { tono: 'exito', texto: '✓ Facturado' } : { tono: 'info', texto: 'Para facturar' }
  }
}

export interface CuentaParaPausar extends CuentaFacturacion {
  id: number
  activo: boolean
  verCobros?: boolean
  /** Para el aviso de un cambio a medias. */
  nombre?: string
}

export interface AccionFacturacionGlobal {
  accion: 'pausar' | 'reanudar'
  cuentas: { id: number; rubroId: number; nombre?: string }[]
}

function listaY(nombres: readonly string[]): string {
  return nombres.length <= 1 ? (nombres[0] ?? '') : `${nombres.slice(0, -1).join(', ')} y ${nombres[nombres.length - 1]}`
}

/** Aviso cuando el PUT de una cuenta falla después de cambiar otras (revisión F4): cuántas quedaron y cuáles no. */
export function textoCambioParcial(accion: 'pausar' | 'reanudar', hechas: readonly string[], faltan: readonly string[], motivo: string): string {
  const total = hechas.length + faltan.length
  const verbo = accion === 'pausar' ? 'pausó' : 'reanudó'
  const sin = accion === 'pausar' ? 'sin pausar' : 'sin reanudar'
  const quedo = faltan.length === 1 ? 'Quedó' : 'Quedaron'
  return `Se ${verbo} la facturación de ${hechas.length} de ${total} cuentas (${listaY(hechas)}). ${quedo} ${sin}: ${listaY(faltan)}. ${motivo}`
}

/**
 * «Pausar la facturación» de la cabecera (relevamiento 8.3): las cuentas activas que se consultan y facturan solas.
 * Si ninguna factura y alguna está pausada, «Reanudar». Mismo PUT por cuenta que Configuración (PIN, auditoría).
 */
export function accionFacturacionGlobal(cuentas: readonly CuentaParaPausar[]): AccionFacturacionGlobal | null {
  const vistas = cuentas.filter((c) => c.activo && c.verCobros === true && c.rubroId !== null)
  const con = (estado: 'ACTIVA' | 'PAUSADA') =>
    vistas
      .filter((c) => estadoFacturacionCuenta(c) === estado)
      .map((c) => ({ id: c.id, rubroId: c.rubroId as number, ...(c.nombre === undefined ? {} : { nombre: c.nombre }) }))
  const activas = con('ACTIVA')
  if (activas.length > 0) return { accion: 'pausar', cuentas: activas }
  const pausadas = con('PAUSADA')
  if (pausadas.length > 0) return { accion: 'reanudar', cuentas: pausadas }
  return null
}

/** Cobro que pide la ruta `#/cobros-recibidos/<id>` (T-PC5-08, HU-12): el id entero positivo o null. */
export function cobroPedido(partes: readonly string[]): number | null {
  const p = partes[0]
  if (p === undefined || !/^[1-9][0-9]{0,14}$/.test(p)) return null
  return Number(p)
}
