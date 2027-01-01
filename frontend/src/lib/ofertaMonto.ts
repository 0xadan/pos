// Textos de la oferta por monto (RF-14, RN-31, T-NUE-160; láminas P-Oferta-monto-*). Todo sale de lo que calculó el
// backend: acá no se decide quién participa ni se hace plata.
import { ErrorApi } from './api'
import { textoMiles } from './combos'
import type { ResultadoOferta } from './combosApi'
import { formatearConMenos, formatearPantalla } from './dinero'
import type { EjemploMonto, LineaEjemplo, Participantes, ProductoAfuera } from './ofertasApi'
import { textoCantidadCorta, textoMargenPb } from './ofertasVista'
import { renglonesComision, textoFechaSalida, type RenglonComision } from './participantesOferta'

export const MENSAJE_FALTA_IMPORTE = 'Para ver cuánto ganás, escribí el importe y el descuento.'
export const MENSAJE_NINGUNO_LLEGA = 'Ningún producto llega a tu margen con ese descuento.'

/** En el orden de la lámina: [código, uno, varios]. */
const CUENTAS = [
  ['NO_LLEGA_AL_MARGEN', 'no llega a tu margen', 'no llegan a tu margen'],
  ['NO_CUBRE_COMISION', 'no cubre la comisión', 'no cubren la comisión'],
  ['SIN_COSTO', 'sin costo cargado', 'sin costo cargado'],
  ['PRECIO_LIBRE', 'de precio libre', 'de precio libre'],
] as const

/** «69 de 1.312 · 41 no llegan a tu margen · … · 2 para sumar». `sinSumar`: no hay «Sumarlo» (borrador o terminada). */
export function textoCuentaMonto(p: Pick<Participantes, 'total' | 'afuera' | 'porMotivo' | 'paraSumar'>, sinSumar = false): string {
  const partes = [`${textoMiles(p.afuera.length)} de ${textoMiles(p.total)}`]
  for (const [codigo, uno, varios] of CUENTAS) {
    const n = p.porMotivo?.[codigo] ?? 0
    if (n > 0) partes.push(`${textoMiles(n)} ${n === 1 ? uno : varios}`)
  }
  const sumar = p.paraSumar ?? 0
  if (!sinSumar && sumar > 0) partes.push(`${textoMiles(sumar)} para sumar`)
  return partes.join(' · ')
}

const MOTIVOS: Record<string, string> = {
  NO_LLEGA_AL_MARGEN: 'No llega a tu margen',
  NO_CUBRE_COMISION: 'No cubre la comisión',
  SIN_COSTO: 'Sin costo cargado',
  PRECIO_LIBRE: 'De precio libre',
  YA_TIENE_OFERTA: 'Ya tiene oferta',
  DESCUENTO_PROPIO: 'Ya tiene descuento',
  NUEVO: 'Producto nuevo',
}

export function textoMotivoMonto(a: Pick<ProductoAfuera, 'situacion' | 'motivo'>): string {
  if (a.situacion === 'NUEVO') return MOTIVOS.NUEVO
  if (a.situacion === 'VUELVE_A_CUMPLIR') return 'Vuelve a cumplir'
  return MOTIVOS[a.motivo ?? ''] ?? 'No puede ir en una oferta'
}

export type TonoMotivo = 'rojo' | 'gris' | 'azul'

export function tonoMotivo(a: Pick<ProductoAfuera, 'situacion' | 'motivo'>): TonoMotivo {
  if (a.situacion !== 'NO_CUMPLE') return 'azul'
  return a.motivo === 'NO_LLEGA_AL_MARGEN' || a.motivo === 'NO_CUBRE_COMISION' ? 'rojo' : 'gris'
}

/** Debajo del costo: «estimado» (gris) o cuándo subió o salió (ámbar). */
export function notaCostoMonto(a: ProductoAfuera): { texto: string; tono: 'ambar' | 'gris' } | null {
  if (a.costoEstimado && a.costoCentavos !== null) return { texto: 'estimado', tono: 'gris' }
  const fecha = textoFechaSalida(a)
  return fecha === null ? null : { texto: fecha, tono: 'ambar' }
}

export function textoMotivoEjemplo(motivo: string): string {
  return MOTIVOS[motivo] ?? 'No participa'
}

/** «2 Coca-Cola 2,25 L» o «0,300 kg · Jamón cocido». */
export function descripcionEjemplo(l: Pick<LineaEjemplo, 'descripcion' | 'cantidadMilesimas' | 'pesable'>): string {
  if (!l.pesable) return `${textoCantidadCorta(l.cantidadMilesimas)} ${l.descripcion}`
  const kilos = `${Math.floor(l.cantidadMilesimas / 1000)},${String(l.cantidadMilesimas % 1000).padStart(3, '0')}`
  return `${kilos} kg · ${l.descripcion}`
}

export function tituloEjemplo(e: Pick<EjemploMonto, 'ganaPb'>): string {
  const base = 'Ganás con este ticket de ejemplo'
  // A un decimal y hacia abajo: nunca muestra más margen del que hay.
  return e.ganaPb === null ? base : `${base} · ${textoMargenPb(Math.floor(e.ganaPb / 10) * 10)} sobre el costo`
}

/** Los totales de abajo del ticket de ejemplo. */
export function renglonesEjemplo(e: EjemploMonto, comision: Participantes['comision'], descuentoPb: number): RenglonComision[] {
  const r: RenglonComision[] = [
    { rotulo: 'Total del ticket', valor: formatearPantalla(e.totalCentavos) },
    { rotulo: `${textoMargenPb(descuentoPb)} sobre ${formatearPantalla(e.baseCentavos)}`, valor: formatearConMenos(-e.descuentoCentavos) },
    { rotulo: 'El cliente paga', valor: formatearPantalla(e.pagaCentavos) },
    { rotulo: 'Sin el descuento ganabas', valor: formatearConMenos(e.sinDescuentoGanaCentavos) },
  ]
  // La misma frase y las mismas cuotas que por categoría, sobre lo que deja el ticket entero.
  const menos = { conComisionCentavos: e.conComisionGanaCentavos } as ProductoAfuera
  for (const c of renglonesComision({ comision, menosDejan: comision.medio === null ? [] : [menos] })) {
    r.push({ rotulo: c.rotulo, valor: c.rotulo.startsWith('Con la comisión') && e.conComisionGanaCentavos !== null ? formatearConMenos(e.conComisionGanaCentavos) : c.valor })
  }
  return r
}

export function textoSinEjemplo(montoCentavos: number): string {
  return `Todavía no hay un ticket de ${formatearPantalla(montoCentavos)} o más para mostrar de ejemplo.`
}

/** Tickets por día a un decimal («3,2», «4»). No es plata. */
function porDia(tickets: number, dias: number): string {
  if (dias <= 0) return '—'
  const decimas = Math.round((tickets * 10) / dias)
  return `${textoMiles(Math.floor(decimas / 10))}${decimas % 10 === 0 ? '' : `,${decimas % 10}`}`
}

/** «Cómo le fue»; null = todavía no tuvo ventas. */
export function comoLeFueMonto(m: ResultadoOferta['monto'], montoCentavos: number): { rotulo: string; valor: string }[] | null {
  if (m === null || m === undefined || (m.tickets === 0 && m.conDescuento === 0)) return null
  return [
    { rotulo: `Tickets de ${formatearPantalla(montoCentavos)} o más por día`, valor: `${porDia(m.tickets, m.dias)} · antes ${porDia(m.antesTickets, m.antesDias)}` },
    { rotulo: `Descontaste en ${textoMiles(m.conDescuento)} ${m.conDescuento === 1 ? 'ticket' : 'tickets'}`, valor: formatearPantalla(m.descontadoCentavos) },
  ]
}

/** A qué va el error del backend: un campo, o debajo de los tres (`participantes`). */
export function campoDeErrorMonto(e: unknown): 'montoMinimo' | 'descuentoPct' | 'participantes' | null {
  if (!(e instanceof ErrorApi)) return null
  if (e.codigo === 'sin_participantes') return 'participantes'
  if (e.detalle.campo === 'monto_minimo_centavos') return 'montoMinimo'
  return e.detalle.campo === 'descuento_pb' ? 'descuentoPct' : null
}

export function textoErrorSumar(e: unknown): string {
  return e instanceof ErrorApi && e.codigo === 'no_cumple' ? 'Ese producto ya no llega a tu margen.' : 'Algo falló. Probá de nuevo.'
}
