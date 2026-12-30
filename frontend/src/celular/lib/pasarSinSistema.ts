// Qué dice cada venta en «Pasar a la caja» (RN-28.4 y 28.5, láminas 04h). La caja decide de nuevo al pasarlas.
import { horaDeInstante } from '../../lib/fechaAR'
import type { NombreIcono } from '../iconos'
import type { CobroPosible, Revisada } from '../stores/sinSistema.svelte'
import { plata } from './fichaCelular'
import type { VentaGuardada } from './ventaSinSistema'

export interface Sello {
  tono: 'listo' | 'aten' | 'apagado' | 'error'
  icono: NombreIcono
  texto: string
  detalle: string
}

export interface Fila {
  venta: VentaGuardada
  sellos: Sello[]
  /** Los cobros entre los que se elige; vacío = no se toca. */
  cobros: CobroPosible[]
  entra: boolean
}

export const SIN_FACTURA = 'Entra sin factura y espera en Facturas'

/** El cobro con el que la caja la une sola: el único posible desde la hora de la venta. */
export function cobroSeguro(v: VentaGuardada, cobros: readonly CobroPosible[]): CobroPosible | null {
  const despues = cobros.filter((c) => Date.parse(c.fecha) >= Date.parse(v.lote.hora))
  return despues.length === 1 ? despues[0] : null
}

const coincide = (c: CobroPosible, detalle = ''): Sello => ({ tono: 'listo', icono: 'ok', texto: `Coincide con un cobro · ${horaDeInstante(c.fecha)}`, detalle })
const atencion = (texto: string, detalle: string): Sello => ({ tono: 'aten', icono: 'alerta', texto, detalle })

function selloDelCobro(v: VentaGuardada, libres: readonly CobroPosible[], elegido: number | null | undefined, disputados: ReadonlySet<number>): { sello: Sello; elige: boolean } {
  const suyo = libres.find((c) => c.id === elegido)
  if (suyo) return { sello: coincide(suyo), elige: true }
  if (elegido === null && libres.length > 0) return { sello: atencion('Sin cobro elegido', SIN_FACTURA), elige: true }
  const seguro = cobroSeguro(v, libres)
  if (seguro && !disputados.has(seguro.id)) return { sello: coincide(seguro), elige: false }
  if (libres.length === 0) return { sello: atencion('No aparece el cobro', SIN_FACTURA), elige: false }
  return { sello: atencion(libres.length === 1 ? 'Hay 1 cobro posible' : `Hay ${libres.length} cobros posibles`, 'Tocá para elegir'), elige: true }
}

export function filasDe(ventas: readonly VentaGuardada[], revisadas: ReadonlyMap<string, Revisada>, elegidos: ReadonlyMap<string, number | null>): Fila[] {
  /** Un cobro elegido para una venta ya no es de otra. */
  const libresDe = (v: VentaGuardada): CobroPosible[] => {
    const deOtras = new Set([...elegidos].filter(([k]) => k !== v.clave).map(([, id]) => id))
    return (revisadas.get(v.clave)?.cobros ?? []).filter((c) => !deOtras.has(c.id))
  }
  // Dos ventas iguales con un solo cobro: no se sabe de cuál es.
  const veces = new Map<number, number>()
  for (const v of ventas) for (const c of libresDe(v)) veces.set(c.id, (veces.get(c.id) ?? 0) + 1)
  const disputados = new Set([...veces].filter(([, n]) => n > 1).map(([id]) => id))

  return ventas.map((venta) => {
    const r = revisadas.get(venta.clave)
    if (!r) return { venta, sellos: [], cobros: [], entra: true }
    if (r.estado === 'rechazada') {
      return { venta, sellos: [{ tono: 'error', icono: 'error', texto: 'No se puede pasar', detalle: r.motivo ?? '' }], cobros: [], entra: false }
    }
    if (r.estado === 'ya_pasada') return { venta, sellos: [{ tono: 'apagado', icono: 'ok', texto: 'Ya está en la caja', detalle: '' }], cobros: [], entra: false }
    const sellos: Sello[] = []
    let cobros: CobroPosible[] = []
    if (r.espera_cobro) {
      const libres = libresDe(venta)
      const { sello, elige } = selloDelCobro(venta, libres, elegidos.get(venta.clave), disputados)
      sellos.push(sello)
      if (elige) cobros = libres
    }
    if (r.supera_limite) sellos.push(atencion(`Pasa el límite · ${plata(r.exceso_centavos)}`, venta.cliente ?? ''))
    if (r.precios.length > 0) {
      sellos.push(atencion('El precio hoy es otro', r.precios.map((p) => `${p.descripcion}: ${plata(p.cobrado_centavos)}, hoy ${plata(p.actual_centavos)}`).join(' · ')))
    }
    return { venta, sellos, cobros, entra: true }
  })
}
