// Qué dice cada venta en «Pasar a la caja» (RN-28.4 y 28.5, láminas 04h). La caja decide de nuevo al pasarlas.
import { validarDocumento } from '../../lib/cobro'
import { horaDeInstante } from '../../lib/fechaAR'
import type { NombreIcono } from '../iconos'
import type { CobroPosible, Receptor, Revisada } from '../stores/sinSistema.svelte'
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
  /** null = no hay que identificar al cliente (RN-09). */
  cliente: 'falta' | 'cargado' | null
  /** Por qué la caja no acepta el documento cargado. */
  motivoCliente: string
}

export const SIN_FACTURA = 'Entra sin factura y espera en Facturas'

/** El cobro con el que la caja la une sola: lo dice ella. El celular no calcula ventanas (RN-28.5). */
export function cobroSeguro(seguroId: number | null, libres: readonly CobroPosible[]): CobroPosible | null {
  return libres.find((c) => c.id === seguroId) ?? null
}

/** Las condiciones que ofrece la hoja (láminas 04i); con 1, 4 y 6 solo CUIT (ADR 0041). */
export const CONDICIONES_SIN_SISTEMA = [
  { id: 5, nombre: 'Consumidor final' },
  { id: 1, nombre: 'Responsable inscripto' },
  { id: 6, nombre: 'Monotributo' },
  { id: 4, nombre: 'Exento' },
] as const

export const soloCuit = (condicion: number): boolean => [1, 4, 6].includes(condicion)

/** null = el documento no vale para esa condición. */
export function validarReceptorSinSistema(tipo: 80 | 86 | 96, nro: string, condicion: number): Receptor | null {
  if (soloCuit(condicion) && tipo !== 80) return null
  const r = validarDocumento(tipo, nro)
  return r.valido ? { doc_tipo: r.docTipo, doc_nro: r.docNro, condicion_iva: condicion } : null
}

const coincide = (c: CobroPosible, detalle = ''): Sello => ({ tono: 'listo', icono: 'ok', texto: `Coincide con un cobro · ${horaDeInstante(c.fecha)}`, detalle })
const atencion = (texto: string, detalle: string): Sello => ({ tono: 'aten', icono: 'alerta', texto, detalle })

function selloDelCobro(seguroId: number | null, libres: readonly CobroPosible[], elegido: number | null | undefined, disputados: ReadonlySet<number>): { sello: Sello; elige: boolean } {
  const suyo = libres.find((c) => c.id === elegido)
  if (suyo) return { sello: coincide(suyo), elige: true }
  if (elegido === null && libres.length > 0) return { sello: atencion('Sin cobro elegido', SIN_FACTURA), elige: true }
  const seguro = cobroSeguro(seguroId, libres)
  if (seguro && !disputados.has(seguro.id)) return { sello: coincide(seguro), elige: false }
  if (libres.length === 0) return { sello: atencion('No aparece el cobro', SIN_FACTURA), elige: false }
  return { sello: atencion(libres.length === 1 ? 'Hay 1 cobro posible' : `Hay ${libres.length} cobros posibles`, 'Tocá para elegir'), elige: true }
}

export function filasDe(
  ventas: readonly VentaGuardada[],
  revisadas: ReadonlyMap<string, Revisada>,
  elegidos: ReadonlyMap<string, number | null>,
  conReceptor: ReadonlySet<string> = new Set(),
): Fila[] {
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
    const nada = { venta, cobros: [], cliente: null, motivoCliente: '' }
    const r = revisadas.get(venta.clave)
    if (!r) return { ...nada, sellos: [], entra: true }
    if (r.estado === 'rechazada') {
      return { ...nada, sellos: [{ tono: 'error', icono: 'error', texto: 'No se puede pasar', detalle: r.motivo ?? '' }], entra: false }
    }
    if (r.estado === 'ya_pasada') return { ...nada, sellos: [{ tono: 'apagado', icono: 'ok', texto: 'Ya está en la caja', detalle: '' }], entra: false }
    const sellos: Sello[] = []
    let cobros: CobroPosible[] = []
    if (r.espera_cobro) {
      const libres = libresDe(venta)
      const { sello, elige } = selloDelCobro(r.cobro_seguro_id, libres, elegidos.get(venta.clave), disputados)
      sellos.push(sello)
      if (elige) cobros = libres
    }
    const falta = r.falta_receptor || !!r.receptor_motivo
    const cliente = falta ? 'falta' : conReceptor.has(venta.clave) ? 'cargado' : null
    if (cliente === 'falta') sellos.push(atencion('Falta identificar al cliente', 'Tocá para cargarlo'))
    if (cliente === 'cargado') sellos.push({ tono: 'listo', icono: 'ok', texto: 'Cliente identificado', detalle: 'Tocá para cambiarlo' })
    if (r.rubro_no_habilitado) sellos.push(atencion('Rubro no habilitado', 'La cuenta no factura algún producto de esta venta'))
    if (r.supera_limite) sellos.push(atencion(`Pasa el límite · ${plata(r.exceso_centavos)}`, venta.cliente ?? ''))
    if (r.precios.length > 0) {
      sellos.push(atencion('El precio hoy es otro', r.precios.map((p) => `${p.descripcion}: ${plata(p.cobrado_centavos)}, hoy ${plata(p.actual_centavos)}`).join(' · ')))
    }
    return { venta, sellos, cobros, entra: !falta, cliente, motivoCliente: r.receptor_motivo ?? '' }
  })
}
