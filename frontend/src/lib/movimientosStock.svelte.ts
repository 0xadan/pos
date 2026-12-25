// Movimientos de stock de un producto (RF-19, T-NUE-137, propuesta 0133): textos de cada renglón y carga de la pantalla
// (todo o sin las ventas, «Ver más» de a 50 y errores), con vigencia. Solo lectura y sin DOM. Los números los da el backend.
import { ErrorApi, MENSAJE_GENERICO, MENSAJE_SIN_CONEXION } from './api'
import { textoCantidadVendida } from './fichaProductoVista'
import type { ClienteStock, MovimientoStock } from './stockApi'
import { crearVigencia } from './vigencia'

function conMotivo(que: string, motivo: string | null): string {
  return motivo === null ? que : `${que}: «${motivo}»`
}

function deTicket(que: string, numero: number | null): string {
  return numero === null ? que : `${que}, ticket ${numero}`
}

/** La compra se nombra como en Compras: por su número de factura o «sin factura». */
function deCompra(que: string, m: MovimientoStock): string {
  const compra = `${que} ${m.compraNumero ?? 'sin factura'}`
  return m.proveedor === null ? compra : `${compra}, ${m.proveedor}`
}

/** «Venta, ticket 1532», «Compra 0001-48, Distribuidora Sur», «Ajuste: «Conté el estante»». */
export function quePaso(m: MovimientoStock): string {
  switch (m.tipo) {
    case 'VENTA':
      return deTicket('Venta', m.numeroTicket)
    case 'DEVOLUCION':
      return deTicket('Devolución', m.numeroTicket)
    case 'COMPRA':
      return deCompra('Compra', m)
    case 'COMPRA_ANULADA':
      return deCompra('Compra anulada', m)
    case 'MERMA':
      return conMotivo('Baja', m.motivo)
    case 'CONSUMO_INTERNO':
      return conMotivo('Consumo interno', m.motivo)
    case 'AJUSTE':
      return conMotivo('Ajuste', m.motivo)
    case 'STOCK_INICIAL':
      return 'Stock inicial'
    default:
      return 'Otro movimiento'
  }
}

/** «−2 u.», «+5,000 kg». */
export function cambioMovimiento(m: MovimientoStock, pesable: boolean): string {
  return `${m.deltaMilesimas > 0 ? '+' : ''}${textoCantidadVendida(m.deltaMilesimas, pesable)}`
}

export function quedoMovimiento(m: MovimientoStock, pesable: boolean): string {
  return textoCantidadVendida(m.stockNuevoMilesimas, pesable)
}

export type FiltroStock = 'todo' | 'sin-ventas'

function mensajeDe(e: unknown): string {
  if (!(e instanceof ErrorApi)) return MENSAJE_GENERICO
  return e.codigo === 'sin_conexion' ? MENSAJE_SIN_CONEXION : e.message
}

export function crearCargaMovimientos(productoId: number, cliente: Pick<ClienteStock, 'movimientos'>) {
  const vigencia = crearVigencia()
  const v = $state<{
    estado: 'cargando' | 'listo' | 'error'
    filtro: FiltroStock
    nombre: string
    pesable: boolean
    /** null = hoy no controla stock. */
    stockMilesimas: number | null
    movimientos: MovimientoStock[]
    siguiente: number | null
    mensaje: string
    masCargando: boolean
    errorMas: string
  }>({ estado: 'cargando', filtro: 'todo', nombre: '', pesable: false, stockMilesimas: null, movimientos: [], siguiente: null, mensaje: '', masCargando: false, errorMas: '' })

  /** Primera página con el filtro de ahora; invalida lo que esté en vuelo. */
  async function recargar(): Promise<void> {
    const t = vigencia.nueva()
    v.masCargando = false
    v.errorMas = ''
    if (v.estado === 'error') v.estado = 'cargando'
    try {
      const p = await cliente.movimientos(productoId, { sinVentas: v.filtro === 'sin-ventas' })
      if (!vigencia.esVigente(t)) return
      v.nombre = p.nombre
      v.pesable = p.pesable
      v.stockMilesimas = p.stockMilesimas
      v.movimientos = p.movimientos
      v.siguiente = p.siguienteAntesDeId
      v.estado = 'listo'
    } catch (e) {
      if (!vigencia.esVigente(t)) return
      v.estado = 'error'
      v.mensaje = mensajeDe(e)
    }
  }

  async function filtrar(filtro: FiltroStock): Promise<void> {
    if (filtro === v.filtro) return
    v.filtro = filtro
    await recargar()
  }

  /** Página siguiente, sin repetir; un error no borra lo que ya se ve. */
  async function verMas(): Promise<void> {
    if (v.siguiente === null || v.masCargando || v.estado !== 'listo') return
    const t = vigencia.nueva()
    v.masCargando = true
    v.errorMas = ''
    try {
      const p = await cliente.movimientos(productoId, { sinVentas: v.filtro === 'sin-ventas', antesDeId: v.siguiente })
      if (!vigencia.esVigente(t)) return
      const actuales = v.movimientos
      v.movimientos = [...actuales, ...p.movimientos.filter((m) => !actuales.some((a) => a.id === m.id))]
      v.siguiente = p.siguienteAntesDeId
    } catch (e) {
      if (vigencia.esVigente(t)) v.errorMas = mensajeDe(e)
    } finally {
      if (vigencia.esVigente(t)) v.masCargando = false
    }
  }

  return { vista: v, recargar, filtrar, verMas, cerrar: () => vigencia.invalidar() }
}
