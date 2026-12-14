// Presentación de Clientes y de la cuenta del cliente (T-DIS-06 carril B; lienzo Clientes y ClienteFicha, boceto
// ClientesDeudores). Puro, sin DOM. RF-21, RF-44, RF-71, RN-22. Los importes y el saldo corrido los calcula el
// backend (centavos enteros); acá solo se suman para las tarjetas de resumen y se les da formato.
import type { Cliente, Deudor, MovimientoCC } from './clientesApi'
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

/** Antigüedad de la deuda. */
export function textoDiasDeuda(dias: number): string {
  if (dias <= 0) return 'Hoy'
  return dias === 1 ? '1 día' : `${dias} días`
}

/** Id del cliente de la subruta `#/clientes/<id>`; null si es la lista. */
export function clienteIdDeRuta(partes: readonly string[]): number | null {
  const p = partes[0]
  if (p === undefined || !/^[0-9]{1,15}$/.test(p)) return null
  const n = Number(p)
  return n > 0 ? n : null
}
