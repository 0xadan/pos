// Lista y panel de Proveedores (lienzo 00f4: ProvListaPanel, ProvFichaPanel). Puro, sin DOM.
import { formatearPantalla } from './dinero'
import type { PagoPendiente } from './agendaApi'
import type { FichaProveedor } from './proveedores'

export type ChipProveedores = 'todos' | 'por-pagar' | 'bajas'

export interface DeudaProveedor {
  /** La peor situación de los pagos pendientes: vencido, vence hoy o vence mañana (null: nada urgente). */
  situacion: 'VENCIDO' | 'VENCE_HOY' | 'VENCE_MANANA' | null
  /** Suma de los pagos pendientes en esa situación. */
  urgenteCentavos: number
  /** Suma de todos los pagos pendientes. */
  pendienteCentavos: number
  /** Cantidad de pagos pendientes. */
  cantidad: number
  /** De esos, cuántos están vencidos y cuántos no vienen de una compra. */
  vencidos: number
  aMano: number
}

const ORDEN = { VENCIDO: 0, VENCE_HOY: 1, VENCE_MANANA: 2 } as const

/** Lo que se le debe a cada proveedor (pagos PENDIENTES de la agenda, RF-43). */
export function deudasPorProveedor(pagos: readonly PagoPendiente[]): Map<number, DeudaProveedor> {
  const r = new Map<number, DeudaProveedor>()
  for (const p of pagos) {
    if (p.estado !== 'PENDIENTE') continue
    const d = r.get(p.proveedorId) ?? { situacion: null, urgenteCentavos: 0, pendienteCentavos: 0, cantidad: 0, vencidos: 0, aMano: 0 }
    d.pendienteCentavos += p.montoCentavos
    d.cantidad += 1
    if (p.situacion === 'VENCIDO') d.vencidos += 1
    if (p.compraId === null) d.aMano += 1
    const s = p.situacion === 'VENCIDO' || p.situacion === 'VENCE_HOY' || p.situacion === 'VENCE_MANANA' ? p.situacion : null
    if (s !== null && (d.situacion === null || ORDEN[s] < ORDEN[d.situacion])) {
      d.situacion = s
      d.urgenteCentavos = 0
    }
    if (s !== null && s === d.situacion) d.urgenteCentavos += p.montoCentavos
    r.set(p.proveedorId, d)
  }
  return r
}

function sinTildes(t: string): string {
  return t.normalize('NFD').replace(/\p{Diacritic}/gu, '').toLowerCase()
}

/** Filtra la lista: el chip y el buscador (nombre o teléfono). `todos` no incluye las bajas. */
export function filtrarProveedores(lista: readonly FichaProveedor[], chip: ChipProveedores, texto: string, deudas: ReadonlyMap<number, DeudaProveedor>): FichaProveedor[] {
  const q = sinTildes(texto.trim())
  const digitos = texto.replace(/\D/g, '')
  return lista.filter((p) => {
    if (chip === 'bajas' ? p.activo : !p.activo) return false
    if (chip === 'por-pagar' && (deudas.get(p.id)?.cantidad ?? 0) === 0) return false
    if (q === '') return true
    if (sinTildes(p.nombre).includes(q)) return true
    return digitos.length >= 3 && (p.telefono ?? '').replace(/\D/g, '').includes(digitos)
  })
}

/**
 * Pedido mínimo escrito en pesos («$80.000», «80000», «80.000,50») → centavos; vacío = null; ilegible = undefined.
 * El punto solo vale como separador de miles: «80000.50» no se adivina (se leería cien veces más).
 */
export function centavosDePedidoMinimo(texto: string): number | null | undefined {
  const limpio = texto.replace(/[$\s]/g, '')
  if (limpio === '') return null
  const m = /^(\d{1,3}(?:\.\d{3})+|\d{1,10})(?:,(\d{1,2}))?$/.exec(limpio)
  if (m === null) return undefined
  const pesos = m[1].replace(/\./g, '')
  if (pesos.length > 10) return undefined
  return Number(pesos) * 100 + (m[2] === undefined ? 0 : Number(m[2].padEnd(2, '0')))
}

/** «$80.000» para el campo «Pedido mínimo» (pesos enteros); sin mínimo, vacío. */
export function textoPedidoMinimo(centavos: number | null): string {
  return centavos === null ? '' : formatearPantalla(centavos)
}

