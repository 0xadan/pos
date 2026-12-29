// Presentación de Clientes y de la cuenta del cliente (T-DIS-06 carril B).
// Puro, sin DOM. RF-21, RF-44, RF-71, RN-22. Los importes y el saldo corrido los calcula el
// backend (centavos enteros); acá solo se suman para las tarjetas de resumen y se les da formato.
import type { Antiguedad, Cliente, Deudor, MovimientoCC } from './clientesApi'
import { formatearPantalla, MAX_IMPORTE_CENTAVOS, parsearCentavos, miles } from './dinero'
import { sinComaFinal } from './montoEntrada'
import { numeroVentaCorto } from './ventasLista'
import { cuandoVisible, partesAR, type PartesAR } from './fechaAR'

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

/** Límite de fiado: 0 es «Sin tope» (3.7 [REGLA]: hoy 0 no quiere decir «no se le fía»). */
export function textoLimite(limiteCentavos: number): string {
  return limiteCentavos > 0 ? formatearPantalla(limiteCentavos) : 'Sin tope'
}

const NOMBRE_MEDIO: Record<string, string> = { EFECTIVO: 'efectivo', TRANSFERENCIA: 'transferencia', QR: 'QR', TARJETA: 'tarjeta' }

/** «efectivo», «transferencia», «QR», «tarjeta»; otro, como vino. */
export const nombreMedioCC = (medio: string): string => NOMBRE_MEDIO[medio] ?? medio

/** Texto del movimiento (L-Clientes): «Compra · venta 1.284», «Pagó», «Devolución · venta 1.170»; la nota se conserva. */
export function textoMovimiento(m: MovimientoCC): string {
  const venta = m.ventaNumeroTicket != null ? `venta ${numeroVentaCorto(m.ventaNumeroTicket)}` : m.ventaId !== null ? `venta ${m.ventaId}` : null
  const con = (base: string): string => (venta === null ? base : `${base} · ${venta}`)
  let base: string
  switch (m.tipo) {
    case 'CARGO':
      base = con('Compra')
      break
    case 'PAGO': {
      // T-NUE-48: con qué pagó; «facturado» = la factura del cobro ya está emitida.
      const facturado = m.factura !== undefined && m.factura !== null ? m.factura.estado === 'emitida' : m.facturado
      base = ['Pagó', m.medio ? NOMBRE_MEDIO[m.medio] : null, facturado ? 'facturado' : null].filter(Boolean).join(' · ')
      break
    }
    case 'SALDO_INICIAL':
      base = 'Deuda inicial'
      break
    case 'AJUSTE':
      if (m.anulacion) {
        const a = m.anulacion
        const quien = a.autorizoNombre === a.usuarioNombre ? a.usuarioNombre : `${a.usuarioNombre}, con el PIN de ${a.autorizoNombre}`
        return [`Se anuló el cobro del ${diaMes(a.cobroFechaHora)}`, a.motivo, quien].join(' · ')
      }
      base = m.correccionDeudaInicial ? 'Corrección de la deuda inicial' : m.montoCentavos < 0 && venta !== null ? con('Devolución') : 'Ajuste'
      break
  }
  return m.nota ? `${base} · ${m.nota}` : base
}

// --- Corregir la deuda inicial (RF-21, RN-01; propuesta 0123, ADR 0120) ---

/** Letras que admite el motivo de la corrección (la misma cuenta que el backend). */
export const MAX_MOTIVO_CORRECCION = 120

export interface ResumenCorreccionDeuda {
  texto: string
  /** Ya había pagado más que la deuda corregida. */
  aviso: { titulo: string; texto?: string } | null
}

/** Lo que se ve antes de guardar: «Se descuentan $45.000. Juan va a deber $5.000.» y, si ya pagó de más, el aviso. */
export function resumenCorreccionDeuda(
  c: Pick<Cliente, 'nombre' | 'saldoCentavos'>,
  anteriorCentavos: number,
  nuevaCentavos: number,
  pagadaCentavos: number,
): ResumenCorreccionDeuda {
  const diferencia = nuevaCentavos - anteriorCentavos
  const saldo = c.saldoCentavos + diferencia
  const cambio = diferencia < 0 ? `Se descuentan ${formatearPantalla(-diferencia)}.` : `Se agregan ${formatearPantalla(diferencia)}.`
  const queda =
    saldo > 0 ? `va a deber ${formatearPantalla(saldo)}` : saldo === 0 ? 'va a quedar al día' : `va a quedar con ${formatearPantalla(-saldo)} a favor`
  const deMas = pagadaCentavos - nuevaCentavos
  return {
    texto: `${cambio} ${c.nombre} ${queda}.`,
    aviso:
      deMas > 0
        ? {
            titulo: `Ya pagó ${formatearPantalla(pagadaCentavos)} de esta deuda: le quedan ${formatearPantalla(deMas)} a favor.`,
            // Tiene compras sin pagar: lo que queda a favor las baja (RN-01) y el saldo final no es ese.
            ...(saldo > -deMas ? { texto: 'Se descuentan de lo que compró.' } : {}),
          }
        : null,
  }
}

export type CorreccionDeudaValidada = { ok: true; nuevaCentavos: number; motivo: string } | { ok: false; campo: 'monto' | 'motivo'; error: string }

/** Lo escrito en la ventana. El backend valida lo mismo. */
export function validarCorreccionDeuda(monto: string, motivo: string, anteriorCentavos: number, fiadoHabilitado: boolean): CorreccionDeudaValidada {
  const mal = (campo: 'monto' | 'motivo', error: string): CorreccionDeudaValidada => ({ ok: false, campo, error })
  if (monto.trim() === '') return mal('monto', 'Escribí cuánto debía de verdad.')
  const nuevaCentavos = parsearCentavos(sinComaFinal(monto))
  if (nuevaCentavos === null || nuevaCentavos > MAX_IMPORTE_CENTAVOS) return mal('monto', 'La deuda inicial tiene que estar entre $0 y $100.000.000.')
  if (nuevaCentavos === anteriorCentavos) return mal('monto', 'Ese es el monto que ya figura.')
  if (nuevaCentavos > anteriorCentavos && !fiadoHabilitado) return mal('monto', 'Con el fiado apagado solo se puede bajar.')
  const m = motivo.trim()
  if (m === '') return mal('motivo', 'Escribí el motivo.')
  return { ok: true, nuevaCentavos, motivo: m }
}

// --- Anular un cobro de cuenta (RF-21, RN-22; propuesta 0122, ADR 0126) ---

/** Letras que admite el motivo de la anulación (la misma cuenta que el backend). */
export const MAX_MOTIVO_ANULACION = 120

export type MotivoAnulacion = 'cliente' | 'monto' | 'otro'
export const MOTIVOS_ANULACION: readonly { id: MotivoAnulacion; nombre: string }[] = [
  { id: 'cliente', nombre: 'Cliente equivocado' },
  { id: 'monto', nombre: 'Monto equivocado' },
  { id: 'otro', nombre: 'Otro' },
]

export function validarMotivoAnulacion(elegido: MotivoAnulacion | null, escrito: string): { ok: true; motivo: string } | { ok: false; error: string } {
  if (elegido === null) return { ok: false, error: 'Elegí el motivo.' }
  const motivo = elegido === 'otro' ? escrito.trim() : (MOTIVOS_ANULACION.find((m) => m.id === elegido)?.nombre ?? '')
  return motivo === '' ? { ok: false, error: 'Escribí el motivo.' } : { ok: true, motivo }
}

/** Cuánto debe ahora y cuánto va a deber al anular: rótulo e importe. */
export function resumenAnulacion(saldoCentavos: number, montoCentavos: number): [string, string][] {
  const despues = saldoCentavos + montoCentavos
  return [
    [saldoCentavos < 0 ? 'Ahora tiene a favor' : 'Debe ahora', formatearPantalla(Math.abs(saldoCentavos))],
    [despues < 0 ? 'Le van a quedar a favor' : 'Va a deber', formatearPantalla(Math.abs(despues))],
  ]
}

export interface AvisoAnulacion {
  tono: 'info' | 'atencion'
  titulo: string
  texto?: string
}

/** Lo que hay que saber antes de anular ese cobro: de qué caja se descuenta y que no se devuelve plata. */
export function avisosAnulacion(m: Pick<MovimientoCC, 'medio' | 'montoCentavos' | 'turnoCerrado'>): AvisoAnulacion[] {
  const avisos: AvisoAnulacion[] = []
  if (m.turnoCerrado) avisos.push({ tono: 'atencion', titulo: 'Ese cobro es de un turno cerrado.', texto: 'El descuento va a la caja de hoy.' })
  avisos.push(
    m.medio === 'EFECTIVO'
      ? { tono: 'info', titulo: `La caja va a esperar ${formatearPantalla(Math.abs(m.montoCentavos))} menos.` }
      : { tono: 'atencion', titulo: 'Esto no devuelve la plata.', texto: 'Si entró, cargala de nuevo al cliente correcto.' },
  )
  return avisos
}

export interface BloqueoAnulacion {
  texto: string
  detalle: string
  /** Se resuelve en Facturas. */
  enFacturas: boolean
}

const BLOQUEOS_ANULACION: Record<string, BloqueoAnulacion> = {
  requiere_nota_credito: { texto: 'Ese cobro tiene factura.', detalle: 'Primero hacé la nota de crédito por el total.', enFacturas: false },
  nota_credito_en_tramite: { texto: 'La nota de crédito todavía está en trámite.', detalle: 'Probá cuando ARCA la autorice.', enFacturas: false },
  nota_credito_rechazada: { texto: 'ARCA rechazó la nota de crédito de ese cobro.', detalle: 'Primero resolvela.', enFacturas: true },
  factura_en_tramite: { texto: 'La factura de ese cobro todavía está en trámite.', detalle: 'Probá cuando salga.', enFacturas: false },
  factura_rechazada: { texto: 'ARCA rechazó la factura de ese cobro.', detalle: 'Primero resolvela.', enFacturas: true },
  transferencia_a_elegir: { texto: 'Falta elegir a qué transferencia corresponde ese cobro.', detalle: 'Primero elegila.', enFacturas: true },
}

/** Por qué un cobro todavía no se puede anular, según su código; null si el código no es de la factura. */
export function textoBloqueoAnulacion(codigo: string | null | undefined): BloqueoAnulacion | null {
  return codigo ? (BLOQUEOS_ANULACION[codigo] ?? null) : null
}

/** «Hoy 13:41», «12/12 13:41» en hora de Buenos Aires (4.8). Si no se entiende, la deja como vino. */
export function fechaHoraCorta(iso: string, ahora: Date = new Date()): string {
  return cuandoVisible(new Date(iso), ahora) || iso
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

/** Id del cliente de la subruta `#/clientes/<id>`; null si es la lista. */
export function clienteIdDeRuta(partes: readonly string[]): number | null {
  const p = partes[0]
  if (p === undefined || !/^[0-9]{1,15}$/.test(p)) return null
  const n = Number(p)
  return n > 0 ? n : null
}

// --- Lista con panel (lienzo 00f4: CliListaPanel y CliCuentaPanel) ---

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

// --- Pantallas «POS desde cero» (L-Clientes, L-Deudores, L-Cliente-de-baja) ---

function partesFecha(iso: string): PartesAR | null {
  const f = new Date(iso)
  return Number.isNaN(f.getTime()) ? null : partesAR(f)
}

/** «20/12» en Buenos Aires; si no se entiende, la deja como vino. */
export function diaMes(iso: string): string {
  const p = partesFecha(iso)
  return p === null ? iso : `${p.dia}/${p.mes}`
}

/** «03/2025»: «Cliente desde». */
export function mesAnio(iso: string): string {
  const p = partesFecha(iso)
  return p === null ? iso : `${p.mes}/${p.anio}`
}

/** «DNI 14.552.871», «CUIT 20-12345678-9» (11 dígitos) o «—». */
export function textoDocumento(doc: string | null): string {
  if (doc === null || doc === '') return '—'
  if (/^\d{7,8}$/.test(doc)) return `DNI ${miles(doc)}`
  if (/^\d{11}$/.test(doc)) return `CUIT ${doc.slice(0, 2)}-${doc.slice(2, 10)}-${doc.slice(10)}`
  return doc
}

/** Días que lleva vencido lo más viejo; 0 si no hay nada vencido. */
export function diasVencido(c: Pick<Cliente, 'antiguedad' | 'plazoEfectivoDias'>): number {
  const a = c.antiguedad
  if (a === null || a.vencidoCentavos <= 0 || c.plazoEfectivoDias === null) return 0
  return Math.max(1, a.diasDeudaMasVieja - c.plazoEfectivoDias)
}

export interface EstadoFila {
  tono: 'listo' | 'error' | 'info' | 'apagado'
  texto: string
  /** Segundo renglón: en uno solo, con importes largos se cortaban los días de vencido. */
  detalle?: string
  sinIcono?: boolean
}

/** Estado de un cliente en la lista: ícono (por el tono) y palabra, nunca solo color. */
export function estadoFilaCliente(c: Cliente): EstadoFila {
  if (!c.activo) return { tono: 'apagado', texto: c.deletedAt ? `De baja desde el ${diaMes(c.deletedAt)}` : 'De baja' }
  if (c.saldoCentavos < 0) return { tono: 'listo', texto: `A favor ${formatearPantalla(-c.saldoCentavos)}` }
  if (c.saldoCentavos === 0) return { tono: 'listo', texto: 'Al día' }
  const debe = `Debe ${formatearPantalla(c.saldoCentavos)}`
  if (c.estadoDeuda === 'limite_superado') return { tono: 'error', texto: debe, detalle: 'pasó su límite' }
  const d = diasVencido(c)
  if (d > 0) return { tono: 'error', texto: debe, detalle: `vencido hace ${d} ${d === 1 ? 'día' : 'días'}` }
  // Deber sin nada vencido no pide nada: en gris y sin ícono (propuesta 0161, punto 27).
  return { tono: 'apagado', texto: debe, detalle: 'al día', sinIcono: true }
}

/** La columna de estado de Deudores: «Pasó su límite · vencido», «Vencido hace 12 días», «Dentro del plazo» o «Al día». */
export function estadoDeudor(c: Cliente): EstadoFila {
  const d = diasVencido(c)
  if (c.estadoDeuda === 'limite_superado') return { tono: 'error', texto: d > 0 ? 'Pasó su límite · vencido' : 'Pasó su límite' }
  if (d > 0) return { tono: 'error', texto: `Vencido hace ${d} ${d === 1 ? 'día' : 'días'}` }
  // El verde con tilde queda para quien no debe: al lado de una deuda se leería «no hay nada».
  if (c.saldoCentavos > 0) return { tono: 'apagado', texto: 'Dentro del plazo', sinIcono: true }
  return { tono: 'listo', texto: 'Al día' }
}

/** Fila de totales de Deudores, en centavos enteros. */
export function totalesDeudores(clientes: readonly Cliente[]): { debe: number; t0a30: number; t31a60: number; tMas60: number } {
  const t = { debe: 0, t0a30: 0, t31a60: 0, tMas60: 0 }
  for (const c of clientes) {
    t.debe += c.saldoCentavos
    t.t0a30 += c.antiguedad?.tramo0a30Centavos ?? 0
    t.t31a60 += c.antiguedad?.tramo31a60Centavos ?? 0
    t.tMas60 += c.antiguedad?.tramoMas60Centavos ?? 0
  }
  return t
}

/**
 * Qué fila trae marcada el buscador de clientes (-1: ninguna). Abierto desde el cobro con fiado y sin texto no marca
 * ninguna: Enter no le fía al primero de la lista sin haberlo elegido.
 */
export function filaInicial(e: { cantidad: number; preferida: number; buscando: boolean; sinMarcar: boolean }): number {
  if (e.cantidad === 0) return -1
  if (e.preferida >= 0) return e.preferida
  return e.sinMarcar && !e.buscando ? -1 : 0
}

/** Si a la factura de un cobro de cuenta se le puede hacer una nota de crédito. */
export function puedeAcreditar(f: { estado: string; comprobanteId: number | null; saldoCentavos?: number | null }): boolean {
  // Con saldo 0 ya está anulada entera (F-041); sin el dato decide el backend.
  return f.estado === 'emitida' && f.comprobanteId !== null && f.saldoCentavos !== 0
}

export function avisoDeudaCorregida(nuevaCentavos: number, yaRegistrado: boolean): string {
  // F-048: con la clave repetida no se corrigió de nuevo.
  if (yaRegistrado) return 'La corrección ya estaba registrada.'
  return nuevaCentavos > 0 ? `Deuda inicial corregida: ahora figura ${formatearPantalla(nuevaCentavos)}.` : 'Deuda inicial corregida: ahora no figura ninguna.'
}

export function tituloCobroAnulado(montoCentavos: number, yaRegistrado: boolean): string {
  if (yaRegistrado) return 'Ya estaba anulado: no se anuló dos veces.'
  return `Se anuló el cobro de ${formatearPantalla(montoCentavos)}.`
}
