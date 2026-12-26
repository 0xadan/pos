// Funciones puras de los modales de dinero de la caja (T-DIS-04 carril B; docs/tareas/T-DIS-04/01-relevamiento.md
// §§7–10 y 20.4): textos del lienzo, motivos en píldoras y la línea «El último turno cerró…». Importes en centavos
// enteros; nada de float. Las reglas (prorrateo del ajuste, concepto obligatorio) las valida el backend igual.
import { formatearPantalla } from './dinero'
import { entradaDesdeTexto } from './montoEntrada'

/** Entrada de porcentaje con el % adentro del campo, como el lienzo: «10» → «10 %». */
export function formatearPorcentajeEntrada(entrada: string): string {
  const e = entradaDesdeTexto(entrada)
  return e === '' ? '' : `${e} %`
}

/** Centavos enteros → entrada canónica de montoEntrada («20000», «1250,5»). */
export function entradaDeCentavos(centavos: number): string {
  const resto = centavos % 100
  const pesos = String((centavos - resto) / 100)
  if (resto === 0) return pesos
  const dec = String(resto).padStart(2, '0')
  return `${pesos},${dec.endsWith('0') ? dec[0] : dec}`
}

/** Atajos del fondo fijo (lienzo FondoFijo). Valores fijos: si el Dueño quiere otros, van a config/ en otra tarea. */
export const ATAJOS_FONDO: readonly { id: string; nombre: string; centavos: number }[] = [10_000, 20_000, 30_000].map((p) => ({
  id: String(p),
  nombre: formatearPantalla(p * 100),
  centavos: p * 100,
}))

/** Botón del pie con el importe («Retirar $5.000»); sin importe, solo el verbo («Abrir turno con» → «Abrir turno»). */
export function rotuloConImporte(verbo: string, centavos: number | null): string {
  if (centavos === null) return verbo.replace(/ con$/, '')
  return `${verbo} ${formatearPantalla(centavos)}`
}

export interface PreviaAjuste {
  totalActualCentavos: number
  /** Con signo: negativo en un descuento. */
  ajusteCentavos: number
  totalNuevoCentavos: number
}

/** Recuadro del Ajuste: «$23.200 − $2.320» / «Nuevo total $20.880» (cifras del backend). */
export function textoPreviaAjuste(p: PreviaAjuste): { cuenta: string; nuevo: string } {
  const signo = p.ajusteCentavos < 0 ? '−' : '+'
  return {
    cuenta: `${formatearPantalla(p.totalActualCentavos)} ${signo} ${formatearPantalla(Math.abs(p.ajusteCentavos))}`,
    nuevo: `Nuevo total ${formatearPantalla(p.totalNuevoCentavos)}`,
  }
}

export type TipoMovimiento = 'RETIRO' | 'INGRESO'
export type MotivoMovimiento = 'servicio' | 'cambio' | 'aporte' | 'otro'

/** Píldoras de retiro (lienzo Movimiento). */
export const MOTIVOS_RETIRO: readonly { id: MotivoMovimiento; nombre: string }[] = [
  { id: 'servicio', nombre: 'Pago de un servicio' },
  { id: 'cambio', nombre: 'Cambio' },
  { id: 'otro', nombre: 'Otro' },
]

/** Píldoras de ingreso (decisión 9 del Dueño). */
export const MOTIVOS_INGRESO: readonly { id: MotivoMovimiento; nombre: string }[] = [
  { id: 'cambio', nombre: 'Cambio' },
  { id: 'aporte', nombre: 'Aporte del Dueño' },
  { id: 'otro', nombre: 'Otro' },
]

export function motivosDe(tipo: TipoMovimiento): readonly { id: MotivoMovimiento; nombre: string }[] {
  return tipo === 'RETIRO' ? MOTIVOS_RETIRO : MOTIVOS_INGRESO
}

export type ResultadoConcepto = { ok: true; concepto: string | null } | { ok: false; mensaje: string; foco: 'motivo' | 'otro' }

/**
 * Concepto que se manda: el texto de la píldora o lo escrito en «Otro». El retiro puede ir sin concepto; el ingreso
 * no (RN-22: hoy el backend lo exige). Ninguna píldora manda un concepto vacío.
 */
export function conceptoMovimiento(tipo: TipoMovimiento, motivo: MotivoMovimiento | null, otro: string, detalle = ''): ResultadoConcepto {
  const opcion = motivo === null ? undefined : motivosDe(tipo).find((m) => m.id === motivo)
  const obligatorio = tipo === 'INGRESO'
  const extra = detalle.trim()
  if (opcion === undefined) {
    return obligatorio ? { ok: false, mensaje: 'Elegí el motivo del ingreso.', foco: 'motivo' } : { ok: true, concepto: extra || null }
  }
  if (opcion.id !== 'otro') return { ok: true, concepto: extra === '' ? opcion.nombre : `${opcion.nombre}: ${extra}` }
  const texto = otro.trim() || extra
  if (texto !== '') return { ok: true, concepto: texto }
  return obligatorio ? { ok: false, mensaje: 'Escribí el motivo del ingreso.', foco: 'otro' } : { ok: true, concepto: null }
}

/** Largo máximo de lo escrito en «Factura del proveedor» (el concepto admite 80 con «Factura » adelante). */
export const MAX_FACTURA_PROVEEDOR = 72

/** La factura del proveedor viaja en el concepto del movimiento (sin columna propia: sin migración). */
export function conceptoProveedor(factura: string): string | null {
  const t = factura.trim()
  return t === '' ? null : `Factura ${t}`
}

const PARTES_AR = new Intl.DateTimeFormat('en-CA', {
  timeZone: 'America/Argentina/Buenos_Aires',
  year: 'numeric',
  month: '2-digit',
  day: '2-digit',
  hour: '2-digit',
  minute: '2-digit',
  hourCycle: 'h23',
})

function partesAR(d: Date): { fecha: string; anio: string; mes: string; dia: string; hora: string } {
  const p = Object.fromEntries(PARTES_AR.formatToParts(d).map((x) => [x.type, x.value]))
  return { fecha: `${p.year}-${p.month}-${p.day}`, anio: p.year, mes: p.month, dia: p.day, hora: `${p.hour}:${p.minute}` }
}

function diaAnterior(fecha: string): string {
  const [a, m, d] = fecha.split('-').map(Number)
  const f = new Date(Date.UTC(a, m - 1, d - 1))
  return f.toISOString().slice(0, 10)
}

/** «desde las 08:00» si el turno se abrió hoy; si no, con el día: «desde ayer 08:00», «desde el 23/12 08:00». */
export function textoDesdeApertura(aperturaISO: string, ahora: Date): string {
  const pa = partesAR(new Date(aperturaISO))
  const ph = partesAR(ahora)
  if (pa.fecha === ph.fecha) return `desde las ${pa.hora}`
  if (pa.fecha === diaAnterior(ph.fecha)) return `desde ayer ${pa.hora}`
  return `desde el ${pa.dia}/${pa.mes}${pa.anio === ph.anio ? '' : `/${pa.anio}`} ${pa.hora}`
}

/** «El último turno cerró ayer a las 21:10.» en hora de Buenos Aires; null si la fecha no se entiende. */
export function textoUltimoCierre(cierreISO: string, ahora: Date): string | null {
  const c = new Date(cierreISO)
  if (Number.isNaN(c.getTime())) return null
  const pc = partesAR(c)
  const ph = partesAR(ahora)
  let cuando: string
  if (pc.fecha === ph.fecha) cuando = 'hoy'
  else if (pc.fecha === diaAnterior(ph.fecha)) cuando = 'ayer'
  else cuando = pc.anio === ph.anio ? `el ${pc.dia}/${pc.mes}` : `el ${pc.dia}/${pc.mes}/${pc.anio}`
  return `El último turno cerró ${cuando} a las ${pc.hora}.`
}
