// «Margen que quiero ganar» de la ficha de oferta: costos, precio normal y margen que resulta de los productos del
// formulario. Solo suma y multiplica enteros (centavos × milésimas, mitad lejos de cero, como ImporteLinea del backend);
// el precio desde costo + margen lo calcula el backend (precio-sugerido, redondeo al múltiplo más cercano). El margen es sobre el
// costo, la misma definición de precio-sugerido y de «¿Conviene?». Sin DOM.
import { centavosAEntrada, parsearCentavos } from './dinero'
import { textoMargenImplicito } from './precioProducto'
import { milesimasDe, parsearPb, type FormOferta } from './ofertasVista'

export interface DatosCosto {
  nombre: string
  /** Costo final por unidad (o por kg si es pesable); 0 = sin costo. */
  costoCentavos: number
  /** Precio normal por unidad o por kg; null si no tiene. */
  normalCentavos: number | null
}

export interface ResumenMargen {
  /** Costo de cada ítem del formulario (mismo orden), null si todavía no se puede calcular. */
  costos: (number | null)[]
  costoTotal: number
  normalTotal: number
  /** Normal de lo que se ofrece (CRUZADA); 0 en los demás tipos. */
  normalComplemento: number
  /** Normal de los disparadores (CRUZADA); 0 en los demás tipos. */
  normalDisparadores: number
}

export type EstadoMargen =
  | { ok: true; resumen: ResumenMargen }
  | { ok: false; motivo: 'sin-productos' | 'incompleto' }
  | { ok: false; motivo: 'falta-costo' | 'falta-precio'; nombre: string }

function linea(unitario: number, milesimas: number): number {
  return Number((BigInt(unitario) * BigInt(milesimas) + 500n) / 1000n)
}

/** Milésimas de cada ítem según el tipo (lo mismo que evalúa el backend); null si la cantidad no se entiende. */
function milesimasItem(f: FormOferta, i: number): number | null {
  if (f.tipo === 'PRECIO') return 1000
  if (f.tipo === 'CANTIDAD') return /^\s*\d{1,6}\s*$/.test(f.cantidadMinima) ? Number(f.cantidadMinima) * 1000 : null
  return milesimasDe(f.items[i])
}

export function estadoMargen(f: FormOferta, datos: Record<number, DatosCosto | undefined>): EstadoMargen {
  if (f.items.length === 0) return { ok: false, motivo: 'sin-productos' }
  // La escalera no tiene un precio que calcular desde el margen: lo dice cada escalón.
  if (f.tipo === 'ESCALERA' || f.tipo === 'CATEGORIA' || f.tipo === 'MONTO') return { ok: false, motivo: 'incompleto' }
  const r: ResumenMargen = { costos: [], costoTotal: 0, normalTotal: 0, normalComplemento: 0, normalDisparadores: 0 }
  let incompleto = false
  for (let i = 0; i < f.items.length; i++) {
    const it = f.items[i]
    const d = datos[it.productoId]
    if (d === undefined) {
      incompleto = true
      r.costos.push(null)
      continue
    }
    if (d.costoCentavos <= 0) return { ok: false, motivo: 'falta-costo', nombre: d.nombre }
    if (d.normalCentavos === null) return { ok: false, motivo: 'falta-precio', nombre: d.nombre }
    const m = milesimasItem(f, i)
    if (m === null) {
      incompleto = true
      r.costos.push(null)
      continue
    }
    const c = linea(d.costoCentavos, m)
    const n = linea(d.normalCentavos, m)
    r.costos.push(c)
    r.costoTotal += c
    r.normalTotal += n
    if (it.rol === 'COMPLEMENTO') r.normalComplemento += n
    else if (it.rol === 'DISPARADOR') r.normalDisparadores += n
  }
  return incompleto ? { ok: false, motivo: 'incompleto' } : { ok: true, resumen: r }
}

/** Precio de la oferta que hoy dice el formulario (centavos); en CRUZADA, normal − descuento. null si no se entiende. */
export function precioDelForm(f: FormOferta, r: ResumenMargen, modoDescuento: 'pesos' | 'pct'): number | null {
  if (f.tipo !== 'CRUZADA') {
    const p = parsearCentavos(f.precio)
    return p !== null && p > 0 ? p : null
  }
  const pb = modoDescuento === 'pct' ? parsearPb(f.descuentoPct) : null
  const desc = modoDescuento === 'pesos' ? parsearCentavos(f.descuentoPesos) : pb === null ? null : Number((BigInt(r.normalComplemento) * BigInt(pb)) / 10_000n)
  return desc === null ? null : r.normalTotal - desc
}

/** El margen que resulta del precio que hay escrito, como texto del recuadro; vacío si no hay o es negativo. */
export function textoMargenDelForm(f: FormOferta, r: ResumenMargen, modoDescuento: 'pesos' | 'pct'): string {
  const p = precioDelForm(f, r, modoDescuento)
  if (p === null || r.costoTotal <= 0) return ''
  // Truncado hacia cero, como el margen que calcula el backend (RN-25): la lista y la ficha dan el mismo número.
  return textoMargenImplicito(Number(((BigInt(p) - BigInt(r.costoTotal)) * 10_000n) / BigInt(r.costoTotal)))
}

export type PrecioDeMargen = { ok: true; precio: string } | { ok: true; descuentoPesos: string; rebajado: number } | { ok: false; aviso: string }

/** Del precio total que devolvió el backend al campo a escribir (en CRUZADA, el descuento del complemento). */
export function aplicarPrecioTotal(f: FormOferta, r: ResumenMargen, totalCentavos: number): PrecioDeMargen {
  if (f.tipo !== 'CRUZADA') return { ok: true, precio: centavosAEntrada(totalCentavos) }
  const rebajado = totalCentavos - r.normalDisparadores
  if (rebajado <= 0) return { ok: false, aviso: 'Ese margen no se alcanza ni con el complemento gratis.' }
  const descuento = r.normalTotal - totalCentavos
  if (descuento <= 0) return { ok: false, aviso: 'Con ese margen no hay descuento posible.' }
  return { ok: true, descuentoPesos: centavosAEntrada(descuento), rebajado }
}
