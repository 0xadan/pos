// Lógica pura de las comisiones por cuenta de cobro (RN-26, RN-21). T-PC5-06 tanda 2.
// La conversión % ↔ puntos básicos es entera, sobre el texto (nada de float).
import type { Comision, ComisionInformada, MedioComision } from './comisionesApi'
import { formatearPantalla, parsearPuntosBasicosNoNegativo } from './dinero'
import type { CuentaCobro } from './cuentasApi'

export const ERROR_RANGO = 'La comisión va de 0 % a 100 %.'
export const ERROR_CUOTAS = 'Las cuotas van de 1 a 99.'
const MENOS = '− '

export const MEDIOS: ReadonlyArray<{ id: MedioComision; texto: string }> = [
  { id: 'TRANSFERENCIA', texto: 'Transferencia' },
  { id: 'QR', texto: 'QR' },
  { id: 'TARJETA', texto: 'Tarjeta' },
]

/** Filtro de lo que se tipea o se pega: «0,99», «15», «5,» sí; «0,999», «1.234,5», «-1», «,5» no. Los espacios de los bordes se recortan antes. */
export function entradaComisionPermitida(texto: string): boolean {
  return /^(\d{1,3}([.,]\d{0,2})?)?$/.test(texto.trim())
}

export type ComisionParseada = { tipo: 'vacio' } | { tipo: 'ok'; pb: number } | { tipo: 'error'; mensaje: string }

export function parsearComision(texto: string): ComisionParseada {
  const t = texto.trim().replace(/[.,]$/, '')
  if (t === '') return { tipo: 'vacio' }
  const pb = parsearPuntosBasicosNoNegativo(t)
  if (pb === null || pb > 10000) return { tipo: 'error', mensaje: ERROR_RANGO }
  return { tipo: 'ok', pb }
}

/** Porcentaje exacto, sin ceros de más: 99 → «0,99 %», 1500 → «15 %», −150 → «− 1,5 %». */
export function textoPb(pb: number): string {
  const abs = Math.abs(pb)
  const entero = Math.trunc(abs / 100)
  const dec = String(abs % 100).padStart(2, '0').replace(/0+$/, '')
  return `${pb < 0 ? MENOS : ''}${entero}${dec === '' ? '' : `,${dec}`} %`
}

export type CuotasParseadas = { tipo: 'ok'; cuotas: number | null } | { tipo: 'error'; mensaje: string }

export function cuotasParaEnviar(medio: MedioComision, texto: string): CuotasParseadas {
  if (medio !== 'TARJETA') return { tipo: 'ok', cuotas: null }
  const t = texto.trim()
  if (t === '' || t === '1') return { tipo: 'ok', cuotas: null }
  if (!/^\d{1,2}$/.test(t)) return { tipo: 'error', mensaje: ERROR_CUOTAS }
  const n = Number(t)
  return n >= 2 && n <= 99 ? { tipo: 'ok', cuotas: n } : { tipo: 'error', mensaje: ERROR_CUOTAS }
}

export function textoMedio(medio: MedioComision, cuotas: number | null): string {
  if (medio === 'TRANSFERENCIA') return 'Transferencia'
  if (medio === 'QR') return 'QR'
  return cuotas === null || cuotas === 1 ? 'Tarjeta · 1 pago' : `Tarjeta · ${cuotas} cuotas`
}

const ORDEN: Record<MedioComision, number> = { TRANSFERENCIA: 0, QR: 1, TARJETA: 2 }

export function ordenarVigentes(filas: readonly Comision[]): Comision[] {
  return [...filas].sort((a, b) => ORDEN[a.medio] - ORDEN[b.medio] || (a.cuotas ?? 1) - (b.cuotas ?? 1) || a.id - b.id)
}

/** Del más nuevo al más viejo (por carga, y por id si empatan). */
export function ordenarHistorial(filas: readonly Comision[]): Comision[] {
  return [...filas].sort((a, b) => (a.createdAt < b.createdAt ? 1 : a.createdAt > b.createdAt ? -1 : b.id - a.id))
}

type CuentaMedios = Pick<CuentaCobro, 'admiteTransferencia' | 'admiteQr' | 'admiteTarjeta'>

/** El primer medio que admite la cuenta; si ninguno, Transferencia. */
export function medioInicial(c: CuentaMedios): MedioComision {
  if (c.admiteTransferencia) return 'TRANSFERENCIA'
  if (c.admiteQr) return 'QR'
  if (c.admiteTarjeta) return 'TARJETA'
  return 'TRANSFERENCIA'
}

export type CampoError = 'medio' | 'cuotas' | 'comision' | 'fecha' | 'general'

const CAMPOS: Record<string, CampoError> = {
  'Elegí Transferencia, QR o Tarjeta.': 'medio',
  'Las cuotas solo van con Tarjeta.': 'cuotas',
  [ERROR_CUOTAS]: 'cuotas',
  [ERROR_RANGO]: 'comision',
  'Esa fecha no es válida.': 'fecha',
  'Ya hay una comisión cargada: la nueva rige desde hoy o más adelante.': 'fecha',
}

/** A qué campo va un mensaje del backend; lo demás va al renglón bajo el formulario. */
export function campoDeError(mensaje: string): CampoError {
  return CAMPOS[mensaje] ?? 'general'
}

const ZONA = 'America/Argentina/Buenos_Aires'
const FORMATO = new Intl.DateTimeFormat('es-AR', { timeZone: ZONA, day: '2-digit', month: '2-digit', year: 'numeric', hour: '2-digit', minute: '2-digit', hourCycle: 'h23' })

function partes(iso: string): Record<string, string> | null {
  const d = new Date(iso)
  if (Number.isNaN(d.getTime())) return null
  const r: Record<string, string> = {}
  for (const p of FORMATO.formatToParts(d)) r[p.type] = p.value
  return r
}

/** «01/12/2026» a partir de AAAA-MM-DD o de un instante ISO (el día en Buenos Aires). */
export function fechaCorta(iso: string): string {
  const m = /^(\d{4})-(\d{2})-(\d{2})$/.exec(iso)
  if (m) return `${m[3]}/${m[2]}/${m[1]}`
  const p = partes(iso)
  return p ? `${p.day}/${p.month}/${p.year}` : iso
}

/** «28/11 10:14» en hora de Buenos Aires. */
export function fechaHoraCorta(iso: string): string {
  const p = partes(iso)
  return p ? `${p.day}/${p.month} ${p.hour}:${p.minute}` : iso
}

/** El bloque de arriba de la lista: qué cobra Mercado Pago, qué hay cargado y de dónde sale (RN-26). La primera frase es la del aviso de «Hoy». */
export function textoInformada(i: ComisionInformada): { titulo: string; detalle: string } {
  const medio = i.medio === 'TARJETA' ? `tarjeta en ${i.cuotas === null ? '1 pago' : `${i.cuotas} cuotas`}` : i.medio === 'QR' ? 'QR' : 'transferencia'
  const cargada = i.cargadaPb === null ? 'no tenés cargada la comisión' : `tenés cargado ${textoPb(i.cargadaPb)}`
  const recargo = i.medio === 'TARJETA' ? ' Revisá también el recargo por cuotas.' : ''
  return {
    titulo: `En ${medio} te cobran ${textoPb(i.promedioPb)} y ${cargada}.`,
    detalle: `Son ${i.pagos} pagos desde el ${fechaCorta(i.desde)}: ${formatearPantalla(i.montoCentavos)} cobrados y ${formatearPantalla(i.comisionCentavos)} descontados.${recargo}`,
  }
}

/** Para qué es la ventanita del PIN: dice cuenta, medio, porcentaje y fecha, así un «99» por «0,99» se ve antes. */
export function motivoPin(cuenta: string, medio: MedioComision, cuotas: number | null, pb: number, desde: string | null) {
  const cuando = desde === null || desde === '' ? 'hoy' : fechaCorta(desde)
  const que = medio === 'TARJETA' ? textoMedio(medio, cuotas).replace('Tarjeta · ', 'Tarjeta, ') : textoMedio(medio, cuotas)
  return { para: '', que: `Guardar ${textoPb(pb)} para ${que} en ${cuenta} desde ${cuando}.` }
}

/** Tras un error de red o 5xx al guardar: la fila nueva (id que no estaba antes) igual a la pedida, si el backend
 *  llegó a guardarla. Cuotas null y 1 son lo mismo. Sin esto, reintentar a ciegas duplicaría la comisión. */
export function filaGuardadaDe(
  idsAntes: ReadonlySet<number>,
  despues: { vigentes: readonly Comision[]; historial: readonly Comision[] },
  nuevo: { medio: MedioComision; cuotas: number | null; comisionPb: number },
): Comision | null {
  const q = (c: number | null): number => c ?? 1
  for (const f of [...despues.vigentes, ...despues.historial]) {
    if (idsAntes.has(f.id)) continue
    if (f.medio === nuevo.medio && q(f.cuotas) === q(nuevo.cuotas) && f.comisionPb === nuevo.comisionPb) return f
  }
  return null
}
