// Presentación de Clientes y de la cuenta del cliente (T-DIS-06 carril B).
// Puro, sin DOM. RF-21, RF-44, RF-71, RN-22. Los importes y el saldo corrido los calcula el
// backend (centavos enteros); acá solo se suman para las tarjetas de resumen y se les da formato.
import type { Antiguedad, Cliente, Deudor, MovimientoCC } from './clientesApi'
import { formatearPantalla, MAX_IMPORTE_CENTAVOS, parsearCentavos } from './dinero'
import { insigniaCliente } from './iniciales'
import { sinComaFinal } from './montoEntrada'
import { numeroVentaCorto } from './ventasLista'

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

// --- Pantallas «POS desde cero» (L-Clientes, L-Deudores, L-Cliente-de-baja) ---

function partesFecha(iso: string): Record<string, string> | null {
  const f = new Date(iso)
  if (Number.isNaN(f.getTime())) return null
  return Object.fromEntries(
    new Intl.DateTimeFormat('es-AR', { timeZone: 'America/Argentina/Buenos_Aires', day: '2-digit', month: '2-digit', year: 'numeric' })
      .formatToParts(f)
      .map((x) => [x.type, x.value]),
  )
}

/** «20/12» en Buenos Aires; si no se entiende, la deja como vino. */
export function diaMes(iso: string): string {
  const p = partesFecha(iso)
  return p === null ? iso : `${p.day.padStart(2, '0')}/${p.month.padStart(2, '0')}`
}

/** «03/2025»: «Cliente desde». */
export function mesAnio(iso: string): string {
  const p = partesFecha(iso)
  return p === null ? iso : `${p.month.padStart(2, '0')}/${p.year}`
}

/** «DNI 14.552.871», «CUIT 20-12345678-9» (11 dígitos) o «—». */
export function textoDocumento(doc: string | null): string {
  if (doc === null || doc === '') return '—'
  if (/^\d{7,8}$/.test(doc)) return `DNI ${doc.replace(/\B(?=(\d{3})+$)/g, '.')}`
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
  sinIcono?: boolean
}

/** Estado de un cliente en la lista: ícono (por el tono) y palabra, nunca solo color. */
export function estadoFilaCliente(c: Cliente): EstadoFila {
  if (!c.activo) return { tono: 'apagado', texto: c.deletedAt ? `De baja desde el ${diaMes(c.deletedAt)}` : 'De baja' }
  if (c.saldoCentavos < 0) return { tono: 'listo', texto: `A favor ${formatearPantalla(-c.saldoCentavos)}` }
  if (c.saldoCentavos === 0) return { tono: 'listo', texto: 'Al día' }
  const debe = `Debe ${formatearPantalla(c.saldoCentavos)}`
  if (c.estadoDeuda === 'limite_superado') return { tono: 'error', texto: `${debe} · pasó su límite` }
  const d = diasVencido(c)
  if (d > 0) return { tono: 'error', texto: `${debe} · vencido hace ${d} ${d === 1 ? 'día' : 'días'}` }
  // Deber sin nada vencido no pide nada: en gris y sin ícono (propuesta 0161, punto 27).
  return { tono: 'apagado', texto: `${debe} · al día`, sinIcono: true }
}

/** La columna de estado de Deudores: «Pasó su límite · vencido», «Vencido hace 12 días» o «Al día». */
export function estadoDeudor(c: Cliente): EstadoFila {
  const d = diasVencido(c)
  if (c.estadoDeuda === 'limite_superado') return { tono: 'error', texto: d > 0 ? 'Pasó su límite · vencido' : 'Pasó su límite' }
  if (d > 0) return { tono: 'error', texto: `Vencido hace ${d} ${d === 1 ? 'día' : 'días'}` }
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
