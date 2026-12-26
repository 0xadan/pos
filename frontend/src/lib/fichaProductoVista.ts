// Textos y comparaciones de la ficha de producto (lienzo «desde cero», P-Productos). Puro, sin DOM. Importes en
// centavos enteros: acá no se calcula ningún precio, solo se compara y se muestra lo que dio el backend.
import { formatearPantalla } from './dinero'
import { centavosDeCampo, type CamposProducto } from './formProducto'
import { formatearStock } from './stock'

export interface CambioFicha {
  /** «Precio de venta», «Nota de vencimiento»… */
  rotulo: string
  /** Cómo se nombra en la frase («el precio», «la nota de vencimiento»). */
  enFrase: { articulo: 'el' | 'la' | 'los'; nombre: string }
  antes: string
  despues: string
}

const VACIO = '—'

function importe(texto: string): string {
  const c = centavosDeCampo(texto)
  return c === null ? (texto.trim() === '' ? VACIO : texto.trim()) : formatearPantalla(c)
}

function plano(texto: string): string {
  return texto.trim() === '' ? VACIO : texto.trim()
}

type Campo = {
  clave: keyof CamposProducto
  rotulo: string
  articulo: 'el' | 'la' | 'los'
  nombre: string
  ver?: (c: CamposProducto) => string
}

/** Orden en que se nombran los cambios: primero lo que cambia la venta. */
const CAMPOS: readonly Campo[] = [
  { clave: 'precio', rotulo: 'Precio de venta', articulo: 'el', nombre: 'precio', ver: (c) => importe(c.precio) },
  { clave: 'precioKg', rotulo: 'Precio por kg', articulo: 'el', nombre: 'precio', ver: (c) => importe(c.precioKg) },
  { clave: 'costo', rotulo: 'Costo', articulo: 'el', nombre: 'costo', ver: (c) => importe(c.costo) },
  { clave: 'nombre', rotulo: 'Nombre', articulo: 'el', nombre: 'nombre' },
  { clave: 'marca', rotulo: 'Marca', articulo: 'la', nombre: 'marca' },
  { clave: 'contenido', rotulo: 'Contenido neto', articulo: 'el', nombre: 'contenido' },
  { clave: 'unidadContenido', rotulo: 'Unidad del contenido', articulo: 'la', nombre: 'unidad del contenido' },
  { clave: 'categoriaId', rotulo: 'Categoría', articulo: 'la', nombre: 'categoría' },
  { clave: 'proveedorId', rotulo: 'Proveedor', articulo: 'el', nombre: 'proveedor' },
  { clave: 'tipo', rotulo: 'Se vende', articulo: 'la', nombre: 'forma de venta' },
  { clave: 'plu', rotulo: 'PLU', articulo: 'el', nombre: 'PLU' },
  { clave: 'referencia', rotulo: 'Referencia', articulo: 'la', nombre: 'referencia' },
  { clave: 'codigoGenerico', rotulo: 'Código genérico', articulo: 'el', nombre: 'código genérico' },
  { clave: 'margen', rotulo: 'Margen estimado', articulo: 'el', nombre: 'margen' },
]

const DINERO: ReadonlySet<string> = new Set(['precio', 'precioKg', 'costo'])

function igual(clave: keyof CamposProducto, a: CamposProducto, b: CamposProducto): boolean {
  if (DINERO.has(clave)) {
    const x = String(a[clave] ?? '')
    const y = String(b[clave] ?? '')
    return (centavosDeCampo(x) ?? x.trim()) === (centavosDeCampo(y) ?? y.trim())
  }
  return String(a[clave] ?? '').trim() === String(b[clave] ?? '').trim()
}

export interface Nombres {
  categoria: (id: number | null) => string
  proveedor: (id: number | null) => string
}

/** Lo que cambió respecto de lo guardado, para «Cambios sin guardar» (antes → ahora). */
export function cambiosDeFicha(guardado: CamposProducto, actual: CamposProducto, nombres: Nombres): CambioFicha[] {
  const ver = (def: Campo, c: CamposProducto): string => {
    if (def.ver) return def.ver(c)
    if (def.clave === 'categoriaId') return nombres.categoria(c.categoriaId) || VACIO
    if (def.clave === 'proveedorId') return nombres.proveedor(c.proveedorId) || 'Sin proveedor'
    if (def.clave === 'tipo') return c.tipo === 'PESABLE' ? 'Por peso' : c.tipo === 'PRECIO_LIBRE' ? 'Precio libre' : 'Por unidad'
    if (def.clave === 'unidadContenido') return c.unidadContenido === 'ML' ? 'ml' : 'g'
    return plano(String(c[def.clave] ?? ''))
  }
  const salida = CAMPOS.filter((d) => !igual(d.clave, guardado, actual)).map((d) => ({
    rotulo: d.rotulo,
    enFrase: { articulo: d.articulo, nombre: d.nombre },
    antes: ver(d, guardado),
    despues: ver(d, actual),
  }))
  const impuestos = (c: CamposProducto) => `${[...(c.impuestosIds ?? [])].sort((a, b) => a - b).join(',')}|${c.costoIvaPb ?? 0}|${c.costoOtrosPb ?? 0}`
  if (impuestos(guardado) !== impuestos(actual)) salida.push({ rotulo: 'Impuestos del costo', enFrase: { articulo: 'los', nombre: 'impuestos' }, antes: VACIO, despues: 'cambiados' })
  return salida
}

/** Variación entre dos precios en décimas de % enteras, redondeada mitad lejos de cero; null sin base. Solo se muestra. */
export function variacionDecimas(antes: number | null, despues: number | null): number | null {
  if (antes === null || despues === null || antes <= 0) return null
  const num = BigInt(despues - antes) * 1000n
  const abs = num < 0n ? -num : num
  const q = (abs * 2n + BigInt(antes)) / (BigInt(antes) * 2n)
  return Number(num < 0n ? -q : q)
}

/** «+8,2 %», «−3,0 %», «—» sin base. */
export function textoVariacion(decimas: number | null): string {
  if (decimas === null) return VACIO
  const abs = Math.abs(decimas)
  return `${decimas < 0 ? '−' : '+'}${Math.trunc(abs / 10)},${abs % 10} %`
}

/** «18 unidades» → «18» y «u.»; «0,450 kg» → «0,450» y «kg». */
export function partirStock(milesimas: number, pesable: boolean): { valor: string; unidad: string } {
  const t = formatearStock(milesimas, pesable)
  const i = t.lastIndexOf(' ')
  const unidad = t.slice(i + 1)
  return { valor: t.slice(0, i), unidad: pesable ? unidad : 'u.' }
}

/** «142 u.» vendidas en el mes (o «1,250 kg»). */
export function textoCantidadVendida(milesimas: number, pesable: boolean): string {
  const p = partirStock(milesimas, pesable)
  return `${p.valor} ${p.unidad}`
}

/** «2026-12-15» → «15/12». */
export function diaMes(iso: string): string {
  const m = /^(\d{4})-(\d{2})-(\d{2})/.exec(iso)
  return m === null ? iso : `${m[3]}/${m[2]}`
}
