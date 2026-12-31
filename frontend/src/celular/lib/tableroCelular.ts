// El tablero del Dueño (RF-79, láminas 04q). Las cuentas vienen hechas de la PC: el día suma igual que el Cierre X.
import type { Api } from '../../lib/api'
import { crearClienteClientesApi } from '../../lib/clientesApi'
import { textoPb } from '../../lib/comisiones'
import { cuandoVisible, diaVisible, esHoyAR, fechaEnAR, horaAR } from '../../lib/fechaAR'
import { productosSinCosto } from '../../lib/hoyVista'
import { crearClienteRentabilidad } from '../../lib/rentabilidadApi'
import { validadores } from '../../lib/respuesta'
import { crearClienteSalud, type Aviso } from '../../lib/saludApi'
import type { NombreIcono } from '../iconos'
import { listaClientes } from './clientesCelular'
import { cargarCobros, cobrosDe } from './cobrosCelular'
import { plata } from './fichaCelular'

export interface Tablero {
  hasta: string
  hoyCentavos: number
  /** Hasta esta misma hora. */
  ayerCentavos: number
  ventas: number
  medios: { medio: string; hoyCentavos: number; ayerCentavos: number }[]
  turno: { operador: string; apertura: string; vendidoCentavos: number } | null
  ultimoCierre: { cierre: string; diferenciaCentavos: number } | null
  topes: { cuit: string; razonSocial: string; porcentajePb: number | null; nivel: string }[]
}

export interface Resolver {
  cobros: { cantidad: number; centavos: number }
  avisos: Aviso[]
  etiquetas: number
  deudores: { cantidad: number; centavos: number }
}

export interface RenglonResolver {
  icono: NombreIcono
  texto: string
  detalle?: string
  monto?: string
  ruta: string
}

const { objeto, enteroDesde: entero, texto, lista } = validadores({ estado: 0, sinTextoVacio: true })

export async function pedirTablero(api: Pick<Api, 'pedir'>): Promise<Tablero> {
  const r = objeto(await api.pedir<unknown>('GET', '/api/celular/tablero'))
  const con = <T>(v: unknown, f: (o: Record<string, unknown>) => T): T | null => (v === null || v === undefined ? null : f(objeto(v)))
  return {
    hasta: texto(r.hasta),
    hoyCentavos: entero(r.hoy_centavos),
    ayerCentavos: entero(r.ayer_centavos),
    ventas: entero(r.ventas),
    medios: lista(r.medios).map((x) => {
      const m = objeto(x)
      return { medio: texto(m.medio), hoyCentavos: entero(m.hoy_centavos), ayerCentavos: entero(m.ayer_centavos) }
    }),
    turno: con(r.turno, (t) => ({ operador: texto(t.operador), apertura: texto(t.apertura), vendidoCentavos: entero(t.vendido_centavos) })),
    ultimoCierre: con(r.ultimo_cierre, (c) => ({ cierre: texto(c.cierre), diferenciaCentavos: entero(c.diferencia_centavos) })),
    topes: lista(r.topes).map((x) => {
      const t = objeto(x)
      return { cuit: texto(t.cuit), razonSocial: String(t.razon_social ?? ''), porcentajePb: t.porcentaje_pb === null ? null : entero(t.porcentaje_pb), nivel: String(t.nivel ?? '') }
    }),
  }
}

/** La ganancia estimada de hoy, la misma de «Hoy» en la PC. */
export async function pedirGanancia(api: Api, ahora: Date): Promise<{ centavos: number; sinCosto: number }> {
  const hoy = fechaEnAR(ahora)
  const r = await crearClienteRentabilidad(api).rentabilidad({ desde: hoy, hasta: hoy })
  return { centavos: r.totales.netaCentavos, sinCosto: productosSinCosto(r.productos) }
}

/** Cada parte por su lado: la que no contesta queda sin definir. */
export async function pedirResolver(api: Api): Promise<Partial<Resolver>> {
  const si = <T>(p: Promise<T>): Promise<T | undefined> => p.catch(() => undefined)
  const suma = <T>(l: T[], f: (x: T) => number) => ({ cantidad: l.length, centavos: l.reduce((a, x) => a + f(x), 0) })
  const [cobros, avisos, etiquetas, deudores] = await Promise.all([
    si(cargarCobros(api).then((c) => suma(cobrosDe(c, 'revisar'), (x) => x.montoCentavos))),
    si(crearClienteSalud(api).avisos()),
    si(api.pedir<unknown[]>('GET', '/api/etiquetas?estado=PENDIENTE').then((l) => l.length)),
    si(
      crearClienteClientesApi(api)
        .listar()
        .then((c) => suma(listaClientes(c, 'deben'), (x) => x.saldoCentavos)),
    ),
  ])
  return { cobros, avisos, etiquetas, deudores }
}

export const horaDelCelular = (): Date => new Date()

export const contestoTodo = (r: Partial<Resolver>): r is Resolver => r.cobros !== undefined && r.avisos !== undefined && r.etiquetas !== undefined && r.deudores !== undefined

/** «Para resolver»: solo lo que tiene algo. */
export function renglonesResolver(r: Partial<Resolver>): RenglonResolver[] {
  const out: RenglonResolver[] = []
  const n = (cuantos: number, uno: string, varios: string): string => (cuantos === 1 ? uno : `${cuantos} ${varios}`)
  if (r.cobros?.cantidad) out.push({ icono: 'cobro', texto: n(r.cobros.cantidad, '1 cobro a revisar', 'cobros a revisar'), monto: plata(r.cobros.centavos), ruta: '#/mas/cobros' })
  if (r.avisos?.length) out.push({ icono: 'campana', texto: n(r.avisos.length, '1 aviso', 'avisos'), detalle: r.avisos[0].texto, ruta: '#/mas/avisos' })
  if (r.etiquetas) out.push({ icono: 'etiqueta', texto: n(r.etiquetas, '1 etiqueta para imprimir', 'etiquetas para imprimir'), ruta: '#/imprimir' })
  if (r.deudores?.cantidad) out.push({ icono: 'persona', texto: n(r.deudores.cantidad, '1 cliente debe', 'clientes deben'), monto: plata(r.deudores.centavos), ruta: '#/mas/clientes' })
  return out
}

const MEDIOS: Readonly<Record<string, string>> = { EFECTIVO: 'Efectivo', TRANSFERENCIA: 'Transferencia', QR: 'QR', TARJETA: 'Tarjeta', FIADO: 'Fiado' }
export const nombreMedio = (medio: string): string => MEDIOS[medio] ?? medio

export const cuantasHoy = (ventas: number): string => (ventas === 0 ? 'sin ventas' : ventas === 1 ? '1 venta' : `${ventas} ventas`)
/** «Vendido hoy»; lo que quedó de otro día sin conexión, «Vendido el 29/12». */
export const cuandoVendio = (visto: Date | null, ahora: Date): string => (visto === null || esHoyAR(visto, ahora) ? 'Vendido hoy' : `Vendido el ${diaVisible(visto, ahora)}`)
export const comoAyer = (centavos: number): string => (centavos === 0 ? 'nada' : plata(centavos))

const cuando = (iso: string, ahora: Date): string => cuandoVisible(new Date(iso), ahora)
const enFrase = (t: string): string => t.replace(/^Hoy/, 'hoy')

/** «Abrió Marta, 08:02»; si no fue hoy, con el día. */
export function quienAbrio(t: Pick<Tablero, 'turno'>, ahora: Date): string {
  if (t.turno === null) return 'La caja está cerrada'
  const d = new Date(t.turno.apertura)
  return `Abrió ${t.turno.operador}, ${esHoyAR(d, ahora) ? horaAR(d) : cuando(t.turno.apertura, ahora)}`
}

/** El turno que no es el día: viene de ayer, o hoy hubo más de uno. Es el total del Cierre X. */
export function esteTurno(t: Tablero, ahora: Date): { desde: string; monto: string } | null {
  if (t.turno === null || t.turno.vendidoCentavos === t.hoyCentavos) return null
  return { desde: `Desde ${enFrase(cuando(t.turno.apertura, ahora))}`, monto: plata(t.turno.vendidoCentavos) }
}

export function textoDiferencia(centavos: number): string {
  return centavos === 0 ? 'Sin diferencia' : centavos < 0 ? `Faltaron ${plata(-centavos)}` : `Sobraron ${plata(centavos)}`
}

export const cuandoCerro = (iso: string, ahora: Date): string => cuando(iso, ahora)

export function textoTope(porcentajePb: number | null): string {
  // Un decimal, para abajo, como en la PC: «100 %» recién cuando llega.
  return porcentajePb === null ? 'Sin tope cargado' : textoPb(Math.floor(porcentajePb / 10) * 10)
}
export const tonoTope = (nivel: string): 'aten' | 'error' | undefined => (nivel === 'amarilla' ? 'aten' : nivel === 'roja' || nivel === 'superado' ? 'error' : undefined)
