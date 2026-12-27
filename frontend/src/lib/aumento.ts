// Aumento masivo de precios (RF-13): validación del pedido en la interfaz
// (porcentaje en puntos básicos, importe en centavos, negativos para bajar, al menos
// un filtro), cuerpo JSON y formateo de la vista previa. El cálculo y el
// redondeo viven solo en el backend. Plan T-PC1-20, tanda C.
import { ErrorApi } from './api'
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
  /** Redondeo a elección (ADR 0091); ausente = el configurado, 0 = sin redondear. */
  multiploCentavos?: number
  /** «Aumentar también el costo». */
  aumentarCosto?: boolean
}

export interface FilaAumento {
  productoId: number
  nombre: string
  campo: 'PRECIO' | 'PRECIO_KG'
  antesCentavos: number
  despuesCentavos: number
  /** Grupo de precio del producto (RF-93, insignia de la vista previa); null o sin la clave = ninguno. */
  grupoPrecioNombre?: string | null
  costoAntesCentavos?: number
  costoDespuesCentavos?: number
  /** Unidades del pack con precio propio que no se aumenta; null = sin pack. */
  packUnidades?: number | null
}

export interface CuerpoAumento {
  filtro: { categoria_id: number; rubro_id: number; marca: string; proveedor_id: number }
  tipo: TipoAumento
  valor_pb: number
  valor_centavos: number
  multiplo_centavos?: number
  aumentar_costo?: boolean
}

export const MENSAJE_FILTRO_VACIO = 'Elegí al menos un filtro: categoría, rubro, marca o proveedor.'
export const MENSAJE_VALOR_INVALIDO = 'Ingresá un aumento distinto de cero.'

const MAX_PB = 1_000_000
const MIN_PB = -9_999
const PATRON_PORCENTAJE = /^(-)?([0-9]{1,6})(?:[.,]([0-9]{1,2}))?$/

/** "10" → 1.000 pb, "-2,5" → -250. Rechaza 0, > 2 decimales, > 10.000 % y bajas de 100 % o más. */
export function parsearPorcentajeAumento(texto: string): number | null {
  if (texto.length > 20) return null
  const m = PATRON_PORCENTAJE.exec(texto.trim())
  if (m === null) return null
  const pb = (m[1] === '-' ? -1 : 1) * (Number(m[2]) * 100 + Number((m[3] ?? '').padEnd(2, '0')))
  if (!Number.isSafeInteger(pb) || pb === 0 || pb < MIN_PB || pb > MAX_PB) return null
  return pb
}

/** "150" → 15.000 centavos, "-150" → -15.000. Rechaza 0 y lo que `parsearCentavos` no entiende. */
export function parsearImporteAumento(texto: string): number | null {
  const t = texto.trim()
  const baja = t.startsWith('-')
  const c = parsearCentavos(baja ? t.slice(1) : t)
  return c === null || c <= 0 ? null : baja ? -c : c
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
    ...(p.multiploCentavos === undefined ? {} : { multiplo_centavos: p.multiploCentavos }),
    ...(p.aumentarCosto ? { aumentar_costo: true } : {}),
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

/** F-033: sin respuesta no se sabe si el aumento entró; decir «probá de nuevo» llevaba a aplicarlo dos veces. */
export function textoRespuestaPerdida(e: unknown): string | null {
  return e instanceof ErrorApi && e.codigo === 'sin_conexion' ? 'No llegó la respuesta: el aumento pudo haber entrado. Mirá los precios antes de repetirlo.' : null
}
