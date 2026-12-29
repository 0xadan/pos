// Formulario de alta/edición de producto (RF-12, RF-40): pasa los textos del
// formulario a DatosProducto (centavos y puntos básicos enteros, sin float) y
// vuelta. Solo valida lo que hace falta para armar el pedido; las reglas
// (tipo, PLU, genéricos, topes) las valida el backend igual. Plan T-PC1-20, tanda C.
import { centavosAEntrada, parsearCentavos, miles, porcentajeSinCeros } from './dinero'
import { formatearEntrada } from './montoEntrada'
import type { RolOperador } from './operador'
import type { Categoria, DatosProducto, Producto, TipoProducto, UnidadContenido } from './productosApi'

export interface CamposProducto {
  nombre: string
  marca: string
  referencia: string
  categoriaId: number | null
  proveedorId: number | null
  tipo: TipoProducto
  costo: string
  precio: string
  precioKg: string
  plu: string
  codigoGenerico: string
  margen: string
  /** Contenido neto en g o ml enteros, con miles opcionales («2.250»); vacío = ninguno. */
  contenido: string
  unidadContenido: UnidadContenido
  /** Impuestos de compra tildados (ids): lo que le falta sumar a `costo`. Vacío = `costo` ya es el final. */
  impuestosIds?: number[]
  /** Ficha (T-NUE-26): IVA y otros impuestos como porcentaje sobre el costo, en puntos básicos; null = sin desglose. */
  costoIvaPb?: number | null
  costoOtrosPb?: number | null
}

export const CAMPOS_VACIOS: CamposProducto = {
  nombre: '',
  marca: '',
  referencia: '',
  categoriaId: null,
  proveedorId: null,
  tipo: 'NORMAL',
  costo: '',
  precio: '',
  precioKg: '',
  plu: '',
  codigoGenerico: '',
  margen: '',
  contenido: '',
  unidadContenido: 'G',
}

const PATRON_PORCENTAJE = /^([0-9]{1,5})(?:[.,]([0-9]{1,2}))?$/

/** Margen en % → puntos básicos (0..1.000.000); "35" → 3.500. */
export function parsearMargenPb(texto: string): number | null {
  const m = PATRON_PORCENTAJE.exec(texto.trim())
  if (m === null) return null
  const pb = Number(m[1]) * 100 + Number((m[2] ?? '').padEnd(2, '0'))
  return pb > 1_000_000 ? null : pb
}

/** Puntos básicos → texto editable: 3.500 → "35", 1.050 → "10,5". */
export const pbAEntrada: (pb: number) => string = porcentajeSinCeros

// «Margen %» al lado de «Calcular» (RF-40, T-DIS-13): arranca con el margen de la categoría y se puede cambiar; el
// precio lo calcula el backend (POST /api/catalogo/precio-sugerido con margen_pb), redondeado al más cercano.

/** Tope del margen propio que acepta el backend: 1.000 % (100.000 pb). */
export const MARGEN_SUGERIDO_MAX_PB = 100_000
export const MENSAJE_MARGEN_INVALIDO = 'El margen va de 0 a 1000 %.'

/** Texto con el que arranca «Margen %»: el margen de la categoría elegida si tiene (> 0); si no, vacío. */
export function margenInicialDeCategoria(categoriaId: number | null, categorias: readonly Categoria[]): string {
  const c = categorias.find((x) => x.id === categoriaId)
  return c !== undefined && c.margenObjetivoPb > 0 ? pbAEntrada(c.margenObjetivoPb) : ''
}

export type PedidoSugerencia =
  | { ok: true; costoCentavos: number; categoriaId: number | null; margenPb: number | null }
  | { ok: false; error: string }

/**
 * Pedido de «Calcular»: con margen escrito va ese (gana sobre el de la categoría); vacío usa el de la categoría.
 * null = no se puede calcular (precio libre, sin costo, o sin margen ni categoría): el botón queda apagado.
 */
export function pedidoSugerencia(o: { tipo: TipoProducto; costoCentavos: number | null; categoriaId: number | null; margen: string }): PedidoSugerencia | null {
  if (o.tipo === 'PRECIO_LIBRE' || o.costoCentavos === null || o.costoCentavos <= 0) return null
  const t = o.margen.trim()
  if (t === '') return o.categoriaId === null ? null : { ok: true, costoCentavos: o.costoCentavos, categoriaId: o.categoriaId, margenPb: null }
  const pb = parsearMargenPb(t)
  if (pb === null || pb > MARGEN_SUGERIDO_MAX_PB) return { ok: false, error: MENSAJE_MARGEN_INVALIDO }
  return { ok: true, costoCentavos: o.costoCentavos, categoriaId: o.categoriaId, margenPb: pb }
}

// Importe de un campo del producto (costo, precio, precio por kg). Relevamiento completo 76/77, regla de Fable:
//   - el punto es separador de miles SOLO si el entero cumple ^\d{1,3}(\.\d{3})+ («3.300», «1.234.567», «3.300,50»);
//   - sin puntos de miles, la coma es el decimal («3300,5»);
//   - un solo punto que no cumple el patrón de miles, y sin coma, es decimal como siempre («12.50» = $12,50);
//   - más de 2 decimales, mezclas ambiguas («1.234.5», «1,234.50») o letras: inválido (nunca se normaliza en silencio).
// Todo sobre texto y enteros (parsearCentavos), sin float.
const PATRON_MILES = /^(\d{1,3}(?:\.\d{3})+)(?:,(\d{0,2}))?$/
const PATRON_COMA = /^(\d+)(?:,(\d{0,2}))?$/
const PATRON_PUNTO = /^(\d+)\.(\d{1,2})$/

/** Texto del campo → centavos enteros; null si está vacío o no es un importe válido. */
export function centavosDeCampo(texto: string): number | null {
  const t = texto.trim()
  const m = PATRON_MILES.exec(t) ?? PATRON_COMA.exec(t) ?? PATRON_PUNTO.exec(t)
  if (m === null) return null
  const decimales = m[2] ?? ''
  return parsearCentavos(decimales === '' ? m[1].replaceAll('.', '') : `${m[1].replaceAll('.', '')},${decimales}`)
}

/** Vacío o un importe que se entiende. */
export function importeCampoValido(texto: string): boolean {
  return texto.trim() === '' || centavosDeCampo(texto) !== null
}

/** Texto válido → entrada canónica para editar («3300», «12,50»); null si no se entiende. */
export function entradaCanonica(texto: string): string | null {
  const c = centavosDeCampo(texto)
  return c === null ? null : centavosAEntrada(c)
}

/** Entrada canónica → texto del campo con miles, sin «$» (el recuadro lo dibuja aparte): "3300" → "3.300". */
export function importeVisible(entrada: string): string {
  return formatearEntrada(entrada).replace(/^\$/, '')
}

/** Tamaño del precio grande: desde nueve cifras ($1.000.000,00) baja un escalón, porque no entra en el recuadro a 1366. */
export function tamanoPrecio(texto: string): 'text-precio' | 'text-cifra' {
  return texto.replace(/\D/g, '').length >= 9 ? 'text-cifra' : 'text-precio'
}

/** «Sumar impuestos» y los costos son del Dueño (RN-21): el Cajero y la sesión sin cargar no lo ven (RF-92). */
export function puedeSumarImpuestos(rol: RolOperador | null): boolean {
  return rol === 'DUENO'
}

export const MENSAJE_CONTENIDO_INVALIDO = 'El contenido neto no es válido.'

const PATRON_CONTENIDO = /^(?:\d{1,3}(?:\.\d{3})+|\d+)$/

/** Contenido neto del campo → entero (g o ml); null si está vacío; NaN si no es un entero. Sin float. */
export function contenidoDeCampo(texto: string): number | null {
  const t = texto.trim()
  if (t === '') return null
  if (!PATRON_CONTENIDO.test(t)) return Number.NaN
  return Number(t.replaceAll('.', ''))
}

/** Entero → texto del campo con miles: 2250 → «2.250». */
function contenidoAEntrada(n: number): string {
  return miles(n)
}

function opcional(s: string): string | null {
  const t = s.trim()
  return t === '' ? null : t
}

function conNeto(p: Producto): boolean {
  return p.costoNetoCentavos != null && ((p.costoImpuestosIds ?? []).length > 0 || p.costoIvaPb != null || p.costoOtrosImpuestosPb != null)
}

export function camposDesdeProducto(p: Producto): CamposProducto {
  return {
    nombre: p.nombre,
    marca: p.marca ?? '',
    referencia: p.referencia ?? '',
    categoriaId: p.categoriaId,
    proveedorId: p.proveedorId,
    tipo: p.tipo,
    // Si el producto recuerda su costo sin impuestos, la ficha muestra ese y los impuestos tildados (RF-92).
    costo: centavosAEntrada(conNeto(p) ? (p.costoNetoCentavos as number) : p.costoCentavos),
    impuestosIds: conNeto(p) ? [...(p.costoImpuestosIds ?? [])] : [],
    costoIvaPb: conNeto(p) ? (p.costoIvaPb ?? null) : null,
    costoOtrosPb: conNeto(p) ? (p.costoOtrosImpuestosPb ?? null) : null,
    precio: p.precioVentaCentavos === null ? '' : centavosAEntrada(p.precioVentaCentavos),
    precioKg: p.precioKgCentavos === null ? '' : centavosAEntrada(p.precioKgCentavos),
    plu: p.plu === null ? '' : String(p.plu),
    codigoGenerico: p.codigoGenerico ?? '',
    margen: p.margenEstimadoPb === null ? '' : pbAEntrada(p.margenEstimadoPb),
    contenido: p.contenidoMilesimas === null ? '' : contenidoAEntrada(p.contenidoMilesimas),
    unidadContenido: p.unidadContenido ?? 'G',
  }
}

/** Campos cuyo error se muestra debajo y se lleva el foco (U-094). */
export type CampoObligatorio = 'nombre' | 'categoria' | 'precio'

export function datosDesdeCampos(c: CamposProducto): { ok: true; datos: DatosProducto } | { ok: false; error: string; campo?: CampoObligatorio | 'contenido' } {
  if (c.nombre.trim() === '') return { ok: false, error: 'Falta el nombre.', campo: 'nombre' }
  if (c.categoriaId === null) return { ok: false, error: 'Falta la categoría.', campo: 'categoria' }
  const costo = c.costo.trim() === '' ? 0 : centavosDeCampo(c.costo)
  if (costo === null) return { ok: false, error: 'El costo no es válido.' }
  const datos: DatosProducto = {
    referencia: opcional(c.referencia),
    nombre: c.nombre.trim(),
    marca: opcional(c.marca),
    categoriaId: c.categoriaId,
    proveedorId: c.proveedorId,
    tipo: c.tipo,
    codigoGenerico: null,
    plu: null,
    costoCentavos: costo,
    precioVentaCentavos: null,
    precioKgCentavos: null,
    margenEstimadoPb: null,
    contenidoMilesimas: null,
    unidadContenido: null,
  }
  if (c.tipo === 'NORMAL') {
    if (c.precio.trim() === '') return { ok: false, error: 'Ingresá el precio.', campo: 'precio' }
    const p = centavosDeCampo(c.precio)
    if (p === null) return { ok: false, error: 'El precio no es válido.', campo: 'precio' }
    datos.precioVentaCentavos = p
    // Solo «Por unidad» lleva contenido neto (RF-16); sin número no se manda la unidad.
    const n = contenidoDeCampo(c.contenido)
    if (n !== null && Number.isNaN(n)) return { ok: false, error: MENSAJE_CONTENIDO_INVALIDO, campo: 'contenido' }
    if (n !== null) {
      datos.contenidoMilesimas = n
      datos.unidadContenido = c.unidadContenido
    }
  } else if (c.tipo === 'PESABLE') {
    if (c.precioKg.trim() === '') return { ok: false, error: 'Ingresá el precio por kg.', campo: 'precio' }
    const p = centavosDeCampo(c.precioKg)
    if (p === null) return { ok: false, error: 'El precio por kg no es válido.', campo: 'precio' }
    if (!/^[0-9]{3}$/.test(c.plu.trim())) return { ok: false, error: 'El PLU va de 100 a 399.' }
    datos.precioKgCentavos = p
    datos.plu = Number(c.plu.trim())
  } else {
    const g = c.codigoGenerico.trim()
    if (!/^0[1-9]$/.test(g)) return { ok: false, error: 'El código genérico va de 01 a 09.' }
    const m = parsearMargenPb(c.margen)
    if (m === null) return { ok: false, error: 'Ingresá el margen estimado.' }
    datos.codigoGenerico = g
    datos.margenEstimadoPb = m
  }
  return { ok: true, datos }
}

/** Cuántos dígitos hay antes de la posición `pos` (para no mover el cursor al cambiar el formato). */
export function digitosAntes(texto: string, pos: number): number {
  return texto.slice(0, pos).replace(/\D/g, '').length
}

/** Posición justo después del dígito número `n` (0 = al principio); al final si no hay tantos. */
export function posicionTrasDigitos(texto: string, n: number): number {
  if (n <= 0) return 0
  let vistos = 0
  for (let i = 0; i < texto.length; i++) {
    if (/\d/.test(texto[i]) && ++vistos === n) return i + 1
  }
  return texto.length
}
