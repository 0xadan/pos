// Aumento masivo de precios (RF-13): validación del pedido en la interfaz
// (porcentaje en puntos básicos, importe en centavos, solo positivos, al menos
// un filtro), cuerpo JSON y formateo de la vista previa. El cálculo y el
// redondeo viven solo en el backend. Plan T-PC1-20, tanda C.
import { formatearPantalla, parsearCentavos } from './dinero'

export type TipoAumento = 'PORCENTAJE' | 'IMPORTE'

export interface FiltroAumento {
  categoriaId: number | null
  rubroId: number | null
  marca: string
  proveedorId: number | null
}

export interface PedidoAumento {
  filtro: FiltroAumento
  tipo: TipoAumento
  valorPb: number
  valorCentavos: number
}

export interface FilaAumento {
  productoId: number
  nombre: string
  campo: 'PRECIO' | 'PRECIO_KG'
  antesCentavos: number
  despuesCentavos: number
  /** Grupo de precio del producto (RF-93, insignia de la vista previa); null o sin la clave = ninguno. */
  grupoPrecioNombre?: string | null
}

export interface CuerpoAumento {
  filtro: { categoria_id: number; rubro_id: number; marca: string; proveedor_id: number }
  tipo: TipoAumento
  valor_pb: number
  valor_centavos: number
}

export const MENSAJE_FILTRO_VACIO = 'Elegí al menos un filtro: categoría, rubro, marca o proveedor.'
export const MENSAJE_VALOR_INVALIDO = 'Ingresá un aumento mayor a cero.'

const MAX_PB = 1_000_000
const PATRON_PORCENTAJE = /^([0-9]{1,6})(?:[.,]([0-9]{1,2}))?$/

/** "10" → 1.000 pb, "2,5" → 250. Rechaza 0, negativos, > 2 decimales y > 10.000%. */
export function parsearPorcentajeAumento(texto: string): number | null {
  if (texto.length > 20) return null
  const m = PATRON_PORCENTAJE.exec(texto.trim())
  if (m === null) return null
  const pb = Number(m[1]) * 100 + Number((m[2] ?? '').padEnd(2, '0'))
  if (!Number.isSafeInteger(pb) || pb <= 0 || pb > MAX_PB) return null
  return pb
}

/** "150" → 15.000 centavos. Rechaza 0 y lo que `parsearCentavos` no entiende. */
export function parsearImporteAumento(texto: string): number | null {
  const c = parsearCentavos(texto)
  return c === null || c <= 0 ? null : c
}

export function filtroVacio(f: FiltroAumento): boolean {
  return f.categoriaId === null && f.rubroId === null && f.marca.trim() === '' && f.proveedorId === null
}

export function validarAumento(
  f: FiltroAumento,
  tipo: TipoAumento,
  texto: string,
): { ok: true; pedido: PedidoAumento } | { ok: false; error: string } {
  if (filtroVacio(f)) return { ok: false, error: MENSAJE_FILTRO_VACIO }
  if (tipo === 'PORCENTAJE') {
    const pb = parsearPorcentajeAumento(texto)
    if (pb === null) return { ok: false, error: MENSAJE_VALOR_INVALIDO }
    return { ok: true, pedido: { filtro: f, tipo, valorPb: pb, valorCentavos: 0 } }
  }
  const c = parsearImporteAumento(texto)
  if (c === null) return { ok: false, error: MENSAJE_VALOR_INVALIDO }
  return { ok: true, pedido: { filtro: f, tipo, valorPb: 0, valorCentavos: c } }
}

export function cuerpoAumento(p: PedidoAumento): CuerpoAumento {
  return {
    filtro: {
      categoria_id: p.filtro.categoriaId ?? 0,
      rubro_id: p.filtro.rubroId ?? 0,
      marca: p.filtro.marca.trim(),
      proveedor_id: p.filtro.proveedorId ?? 0,
    },
    tipo: p.tipo,
    valor_pb: p.valorPb,
    valor_centavos: p.valorCentavos,
  }
}

export function formatearFilaAumento(f: FilaAumento): { nombre: string; campo: string; antes: string; despues: string } {
  return {
    nombre: f.nombre,
    campo: f.campo === 'PRECIO_KG' ? 'Precio por kg' : 'Precio',
    antes: formatearPantalla(f.antesCentavos),
    despues: formatearPantalla(f.despuesCentavos),
  }
}
