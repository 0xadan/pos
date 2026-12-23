// Presentación de Clientes y de la cuenta del cliente (T-DIS-06 carril B; lienzo Clientes y ClienteFicha, boceto
// ClientesDeudores). Puro, sin DOM. RF-21, RF-44, RF-71, RN-22. Los importes y el saldo corrido los calcula el
// backend (centavos enteros); acá solo se suman para las tarjetas de resumen y se les da formato.
import type { Antiguedad, Cliente, Deudor, MovimientoCC } from './clientesApi'
import { formatearPantalla } from './dinero'
import { insigniaCliente } from './iniciales'

export type TonoInsigniaSaldo = 'exito' | 'aviso' | 'error'
export type TonoTarjeta = 'neutro' | 'aviso' | 'exito'

/** Tarjetas de la lista: deuda total, cuántos deben y cuántos hay. Solo clientes activos (3.2). */
export function resumenClientes(clientes: readonly Cliente[]): { deudaCentavos: number; conDeuda: number; clientes: number } {
  let deudaCentavos = 0
  let conDeuda = 0
  let total = 0
  for (const c of clientes) {
    if (!c.activo) continue
    total++
    if (c.saldoCentavos > 0) {
      deudaCentavos += c.saldoCentavos
      conDeuda++
    }
  }
  return { deudaCentavos, conDeuda, clientes: total }
}

/** Insignia del saldo: «✓ Al día» (verde), «Debe $…» (ámbar), «Debe $… · pasó el límite» (rojo; decisión 4). */
export function insigniaSaldo(c: Pick<Cliente, 'nombre' | 'saldoCentavos' | 'limiteCentavos' | 'estadoDeuda'>): { tono: TonoInsigniaSaldo; texto: string } {
  const i = insigniaCliente(c)
  return { tono: i.tono === 'al_dia' ? 'exito' : i.tono === 'superado' ? 'error' : 'aviso', texto: i.texto }
}

/** Límite de fiado: 0 es «Sin tope» (3.7 [REGLA]: hoy 0 no quiere decir «no se le fía»). */
export function textoLimite(limiteCentavos: number): string {
  return limiteCentavos > 0 ? formatearPantalla(limiteCentavos) : 'Sin tope'
}

export interface TarjetaCuenta {
  rotulo: string
  cifra: string
  tono: TonoTarjeta
}

/** Tarjetas de la cuenta (4.2): saldo, límite y lo que le queda. Sin tope, la tercera no va. */
export function tarjetasCuenta(c: Pick<Cliente, 'saldoCentavos' | 'limiteCentavos'>): TarjetaCuenta[] {
  const saldo: TarjetaCuenta =
    c.saldoCentavos > 0
      ? { rotulo: 'Debe', cifra: formatearPantalla(c.saldoCentavos), tono: 'aviso' }
      : c.saldoCentavos < 0
        ? { rotulo: 'A favor', cifra: formatearPantalla(-c.saldoCentavos), tono: 'exito' }
        : { rotulo: 'Saldo', cifra: 'Al día', tono: 'neutro' }
  const limite: TarjetaCuenta = { rotulo: 'Límite de fiado', cifra: textoLimite(c.limiteCentavos), tono: 'neutro' }
  if (c.limiteCentavos <= 0) return [saldo, limite]
  const quedan = c.limiteCentavos - Math.max(c.saldoCentavos, 0)
  const tercera: TarjetaCuenta =
    quedan > 0
      ? { rotulo: 'Le quedan', cifra: formatearPantalla(quedan), tono: 'exito' }
      : quedan === 0
        ? { rotulo: 'Le quedan', cifra: formatearPantalla(0), tono: 'neutro' }
        : { rotulo: 'Pasó el límite por', cifra: formatearPantalla(-quedan), tono: 'aviso' }
  return [saldo, limite, tercera]
}

/** Número de ticket con 4 cifras, como el lienzo («0081»). */
export function numeroTicket(n: number): string {
  return String(n).padStart(4, '0')
}

/** Texto del movimiento (4.7): «Compra · ticket 0081», «Pago», «Saldo inicial», «Ajuste»; la nota se conserva. */
export function textoMovimiento(m: MovimientoCC): string {
  let base: string
  switch (m.tipo) {
    case 'CARGO':
      base =
        m.ventaNumeroTicket != null
          ? `Compra · ticket ${numeroTicket(m.ventaNumeroTicket)}`
          : m.ventaId !== null
            ? `Compra · venta ${m.ventaId}`
            : 'Compra'
      break
    case 'PAGO':
      base = 'Pago'
      break
    case 'SALDO_INICIAL':
      base = 'Saldo inicial'
      break
    case 'AJUSTE':
      base = 'Ajuste'
      break
  }
  return m.nota ? `${base} · ${m.nota}` : base
}

/** Columnas Compra / Pago / Saldo (4.6): lo que suma va en Compra, lo que resta en Pago; el saldo es el del backend. */
export function columnasMovimiento(m: MovimientoCC): { compra: string; pago: string; saldo: string } {
  return {
    compra: m.montoCentavos > 0 ? formatearPantalla(m.montoCentavos) : '',
    pago: m.montoCentavos < 0 ? formatearPantalla(-m.montoCentavos) : '',
    saldo: m.saldoDespuesCentavos === undefined ? '' : formatearPantalla(m.saldoDespuesCentavos),
  }
}

const FORMATO_CORTO = new Intl.DateTimeFormat('es-AR', {
  timeZone: 'America/Argentina/Buenos_Aires',
  day: '2-digit',
  month: '2-digit',
  hour: '2-digit',
  minute: '2-digit',
  hourCycle: 'h23',
})

/** «12/12 13:41» en hora de Buenos Aires (4.8). Si no se entiende, la deja como vino. */
export function fechaHoraCorta(iso: string): string {
  const f = new Date(iso)
  if (Number.isNaN(f.getTime())) return iso
  const p = Object.fromEntries(FORMATO_CORTO.formatToParts(f).map((x) => [x.type, x.value]))
  // es-AR no siempre respeta '2-digit' en el día: se completa a mano.
  const dd = (v: string | undefined) => (v ?? '').padStart(2, '0')
  return `${dd(p.day)}/${dd(p.month)} ${dd(p.hour)}:${dd(p.minute)}`
}

function normalizar(t: string): string {
  return t
    .normalize('NFD')
    .replace(/\p{M}/gu, '')
    .toLocaleLowerCase('es-AR')
}

/** Filtra la lista de deudores en pantalla por nombre, teléfono o DNI (la API de deudores no busca). */
export function filtrarDeudores(deudores: readonly Deudor[], texto: string): Deudor[] {
  const q = normalizar(texto.trim())
  if (q === '') return [...deudores]
  return deudores.filter((d) => [d.cliente.nombre, d.cliente.telefono ?? '', d.cliente.docNro ?? ''].some((v) => normalizar(v).includes(q)))
}

/** Celda de un tramo de antigüedad: «—» con 0 o sin antigüedad (CP-62). */
export function celdaTramo(centavos: number | null): string {
  return centavos === null || centavos <= 0 ? '—' : formatearPantalla(centavos)
}

/** Insignia de la fila: «! $3.000»; null con vencido 0 o sin antigüedad. */
export function insigniaVencidoFila(a: Antiguedad | null): string | null {
  return a !== null && a.vencidoCentavos > 0 ? `! ${formatearPantalla(a.vencidoCentavos)}` : null
}

/** Aviso del modal de asignar cliente: «! Tiene $3.000 vencidos»; null si no corresponde. */
export function textoAvisoVencido(a: Antiguedad | null, saldoCentavos?: number): string | null {
  if (a === null || a.vencidoCentavos <= 0) return null
  if (saldoCentavos !== undefined && a.vencidoCentavos > saldoCentavos) return null
  return `! Tiene ${formatearPantalla(a.vencidoCentavos)} vencidos`
}

/** Texto de la lista de deudores vacía. */
export function textoVacioDeudores(minDias: number, texto: string): string {
  if (texto.trim() !== '') return 'Ningún deudor coincide con la búsqueda.'
  if (minDias >= 61) return 'Nadie debe hace más de 60 días.'
  if (minDias >= 31) return 'Nadie debe hace más de 30 días.'
  return 'Nadie debe nada.'
}

export const MENSAJE_PLAZO = 'El plazo de pago tiene que estar entre 1 y 365 días.'

/** Plazo de pago del modal: vacío = general (null); entero de 1 a 365. */
export function parsearPlazo(texto: string): { ok: true; valor: number | null } | { ok: false; error: string } {
  const t = texto.trim()
  if (t === '') return { ok: true, valor: null }
  if (!/^[0-9]+$/.test(t)) return { ok: false, error: MENSAJE_PLAZO }
  const n = Number(t)
  if (n < 1 || n > 365) return { ok: false, error: MENSAJE_PLAZO }
  return { ok: true, valor: n }
}

/** Indicación del campo vacío: «30 (general)», o «General» sin dato. */
export function indicacionPlazo(general: number | null): string {
  return general === null ? 'General' : `${general} (general)`
}

/** Plazo general: el efectivo del primer cliente sin plazo propio; null si no hay. */
export function plazoGeneral(clientes: readonly Cliente[]): number | null {
  const c = clientes.find((x) => x.plazoDias === null && x.plazoEfectivoDias !== null)
  return c?.plazoEfectivoDias ?? null
}

/** Id del cliente de la subruta `#/clientes/<id>`; null si es la lista. */
export function clienteIdDeRuta(partes: readonly string[]): number | null {
  const p = partes[0]
  if (p === undefined || !/^[0-9]{1,15}$/.test(p)) return null
  const n = Number(p)
  return n > 0 ? n : null
}

// --- Lista con panel (lienzo 00f4: CliListaPanel y CliCuentaPanel) ---

/** Fecha corta de un movimiento: «Hoy» o «14/12» (el lienzo no lleva la hora). `hoy` es AAAA-MM-DD en Buenos Aires. */
export function fechaMovimiento(iso: string, hoy: string): string {
  const f = new Date(iso)
  if (Number.isNaN(f.getTime())) return iso
  const p = Object.fromEntries(FORMATO_CORTO.formatToParts(f).map((x) => [x.type, x.value]))
  const dd = (v: string | undefined) => (v ?? '').padStart(2, '0')
  const ymd = new Intl.DateTimeFormat('en-CA', { timeZone: 'America/Argentina/Buenos_Aires', year: 'numeric', month: '2-digit', day: '2-digit' }).format(f)
  return ymd === hoy ? 'Hoy' : `${dd(p.day)}/${dd(p.month)}`
}

/** Renglón de detalle de la fila: el teléfono; pasado del límite, «! Pasó el límite de $20.000»; en «Con deuda», lo vencido. */
export function subCliente(c: Cliente, conDeuda: boolean): { texto: string; aviso: boolean } {
  if (c.estadoDeuda === 'limite_superado') return { texto: `! Pasó el límite de ${formatearPantalla(c.limiteCentavos)}`, aviso: true }
  if (conDeuda) {
    const v = c.antiguedad?.vencidoCentavos ?? 0
    return v > 0 ? { texto: `! ${formatearPantalla(v)} vencido`, aviso: true } : { texto: 'Nada vencido', aviso: false }
  }
  return { texto: c.telefono && c.telefono.trim() !== '' ? c.telefono : 'Sin teléfono', aviso: false }
}

/** Chip de la derecha de la fila: «Debe $12.500» (ámbar), «A favor $200» o «✓ Al día» (verde). */
export function chipCliente(c: Pick<Cliente, 'saldoCentavos'>): { texto: string; debe: boolean } {
  if (c.saldoCentavos > 0) return { texto: `Debe ${formatearPantalla(c.saldoCentavos)}`, debe: true }
  if (c.saldoCentavos < 0) return { texto: `A favor ${formatearPantalla(-c.saldoCentavos)}`, debe: false }
  return { texto: '✓ Al día', debe: false }
}

export interface PendienteHoy {
  clienteId: number
  texto: string
  /** «Enviar saldo» (WhatsApp) o «Ver cuenta». */
  boton: 'saldo' | 'cuenta'
}

/** «Para hacer hoy»: los que pasaron el límite, los que tienen algo vencido y los que deben sin vencido. Hasta 5. */
export function paraHacerHoy(clientes: readonly Cliente[]): PendienteHoy[] {
  const deben = clientes.filter((c) => c.activo && c.saldoCentavos > 0)
  const rango = (c: Cliente): number => (c.estadoDeuda === 'limite_superado' ? 0 : (c.antiguedad?.vencidoCentavos ?? 0) > 0 ? 1 : 2)
  return [...deben]
    .sort((a, b) => rango(a) - rango(b) || b.saldoCentavos - a.saldoCentavos)
    .slice(0, 5)
    .map((c) => {
      const venc = c.antiguedad?.vencidoCentavos ?? 0
      if (c.estadoDeuda === 'limite_superado') return { clienteId: c.id, texto: `${c.nombre} pasó su límite: debe ${formatearPantalla(c.saldoCentavos)}`, boton: 'saldo' as const }
      if (venc > 0) return { clienteId: c.id, texto: `${c.nombre} tiene ${formatearPantalla(venc)} vencido`, boton: 'saldo' as const }
      return { clienteId: c.id, texto: `${c.nombre} debe ${formatearPantalla(c.saldoCentavos)} (nada vencido)`, boton: 'cuenta' as const }
    })
}

/** Resumen de «Con deuda»: cuánto se debe, cuánto está vencido y cuántos pasaron el límite. */
export function resumenDeuda(clientes: readonly Cliente[]): { deudaCentavos: number; vencidoCentavos: number; pasaron: number; conDeuda: number } {
  let deudaCentavos = 0
  let vencidoCentavos = 0
  let pasaron = 0
  let conDeuda = 0
  for (const c of clientes) {
    if (!c.activo || c.saldoCentavos <= 0) continue
    conDeuda++
    deudaCentavos += c.saldoCentavos
    vencidoCentavos += c.antiguedad?.vencidoCentavos ?? 0
    if (c.estadoDeuda === 'limite_superado') pasaron++
  }
  return { deudaCentavos, vencidoCentavos, pasaron, conDeuda }
}
