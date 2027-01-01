// La copia de datos que el celular guarda para consultar sin conexión (RF-24). Todo puro: aplicar lo que cambió,
// controlar que haya quedado igual que en la PC, sacar lo que no puede ver otra persona, buscar y armar la ficha.
// Los importes son los que mandó el servidor. Lo único que se calcula es el precio sugerido, con lib/dinero.
import { MAX_IMPORTE_CENTAVOS, precioDesdeCosto } from '../../lib/dinero'
import { diaMesDeFecha, textoDiasElegidos } from '../../lib/fechaAR'
import { fechaEnAR } from '../../lib/periodo'
import type { Rol } from './apiCelular'
import { plata, precioVisible, type Ficha, type Renglon } from './fichaCelular'

/** Si cambia lo que se guarda, sube: una copia de otra versión no se lee. */
export const VERSION_COPIA = 2

export interface CodigoCopia {
  codigo: string
  unidades_por_pack: number
  precio_pack_centavos: number | null
}

export interface ProductoCopia {
  id: number
  nombre: string
  marca: string | null
  tipo: 'NORMAL' | 'PESABLE' | 'PRECIO_LIBRE'
  categoria_id: number
  codigo_generico: string | null
  plu: number | null
  precio_centavos: number | null
  codigos: CodigoCopia[]
  /** Solo si la bajó el Dueño. */
  costo_centavos?: number
  proveedor_id?: number
}

export interface OfertaCopia {
  id: number
  titulo: string
  tipo: 'PRECIO' | 'CANTIDAD' | 'COMBO' | 'CRUZADA'
  precio_centavos: number
  cantidad_minima: number
  descuento_centavos: number
  descuento_pb: number
  vigencia_desde: string
  vigencia_hasta: string
  /** 1 = lunes … 7 = domingo; vacío = todos. */
  dias_semana: number[]
  /** De un grupo de precio: por cantidad, sus productos se suman entre sí. Una copia vieja no lo trae. */
  mezcla?: boolean
  items: { producto_id: number; cantidad_milesimas: number; rol: string }[]
}

/** Una oferta que sin sistema no se aplica (la escalera, RN-31): solo para avisarla. */
export interface OfertaNoAplica {
  id: number
  titulo: string
  vigencia_desde: string
  vigencia_hasta: string
  /** 1 = lunes … 7 = domingo; vacío = todos. */
  dias_semana: number[]
}

export interface CuentaCopia {
  id: number
  nombre: string
  rubro_id: number | null
  transferencia: boolean
  qr: boolean
  tarjeta: boolean
}

export interface ClienteCopia {
  id: number
  nombre: string
  /** null = sin límite. */
  queda_centavos: number | null
}

/** Cómo son las etiquetas de la balanza (RF-03). */
export interface FormatoBalanza {
  prefijos: string[]
  plu_digitos: number
  valor: 'importe' | 'peso'
  valor_digitos: number
  decimales: number
}

/** Cómo vende la caja, para hacerlo igual sin conexión (RF-95). */
export interface ComoVende {
  fiado: boolean
  controlarLotes: boolean
  agrupar: boolean
  /** null = no se leen etiquetas de la balanza. */
  balanza: FormatoBalanza | null
}

/** Quien puede vender: el Dueño y los Cajeros. Nunca lleva PIN. */
export interface VendedorCopia {
  id: number
  nombre: string
  rol: 'DUENO' | 'CAJERO'
}

interface ConNombre {
  id: number
  nombre: string
}

export interface Partes {
  rubros: ConNombre[]
  /** `margen_pb`, la ganancia habitual: solo si la bajó el Dueño (RF-42). Una copia vieja no la trae. */
  categorias: (ConNombre & { rubro_id: number; margen_pb?: number })[]
  proveedores: ConNombre[]
  ofertas: OfertaCopia[]
  /** Una copia vieja no lo trae. */
  no_aplican?: OfertaNoAplica[]
  cuentas: CuentaCopia[]
  clientes: ClienteCopia[]
  vendedores: VendedorCopia[]
  /** null = la bajó el Encargado, que no vende. */
  comoVende: ComoVende | null
  /** A qué múltiplo se redondea un precio calculado (RF-40). Solo si la bajó el Dueño. */
  redondeo_centavos?: number
}

/** Lo que se pide aparte del catálogo. */
export type OtrasPartes = Omit<Partes, 'rubros' | 'categorias' | 'proveedores' | 'redondeo_centavos'>

export interface Control {
  productos: number
  codigos: number
  suma_precios_centavos: number
}

/** Lo que contesta GET /api/celular/copia/catalogo. */
export interface CatalogoBajado extends Pick<Partes, 'rubros' | 'categorias' | 'proveedores' | 'redondeo_centavos'> {
  cursor: string
  completa: boolean
  productos: ProductoCopia[]
  borrados: number[]
  control: Control
}

export interface Meta {
  version: number
  /** null = la próxima actualización baja todo. */
  cursor: string | null
  /** Con el permiso de quién se bajó. */
  rol: Rol
  /** Cuándo, con el reloj del celular. */
  cuando: number
  /** Cuándo se bajó entera por última vez. */
  entera: number
}

/** El control no ve un nombre o un costo que quedó viejo: una vez por día se baja todo. */
export const ENTERA_CADA_MS = 24 * 60 * 60 * 1000

export interface Copia {
  meta: Meta
  productos: Map<number, ProductoCopia>
  partes: Partes
}

/** Una escritura en el almacén: entera o nada. */
export interface Cambio {
  vaciar: boolean
  poner: ProductoCopia[]
  sacar: number[]
  meta: Meta
  partes: Partes
}

export interface AlmacenCopia {
  leer(): Promise<Copia | null>
  escribir(c: Cambio): Promise<void>
  borrar(): Promise<void>
}

export function aplicar(
  previa: Copia | null,
  bajado: CatalogoBajado,
  otras: OtrasPartes,
  rol: Rol,
  cuando: number,
): Copia {
  const productos = new Map(bajado.completa ? [] : previa?.productos)
  for (const id of bajado.borrados) productos.delete(id)
  for (const p of bajado.productos) productos.set(p.id, p)
  return {
    meta: { version: VERSION_COPIA, cursor: bajado.cursor, rol, cuando, entera: bajado.completa ? cuando : (previa?.meta.entera ?? 0) },
    productos,
    partes: { rubros: bajado.rubros, categorias: bajado.categorias, proveedores: bajado.proveedores, redondeo_centavos: bajado.redondeo_centavos, ...otras },
  }
}

/** Si lo guardado tiene los mismos productos, códigos y precios que la PC. Con su reloj atrasado, una diferencia puede perder un cambio. */
export function controlDa(c: Copia, control: Control): boolean {
  let codigos = 0
  let suma = 0
  for (const p of c.productos.values()) {
    codigos += p.codigos.length
    suma += p.precio_centavos ?? 0
  }
  return c.productos.size === control.productos && codigos === control.codigos && suma === control.suma_precios_centavos
}

/**
 * La copia sin lo que no puede ver la persona que entra (`null` = salió la que estaba). Devuelve la misma si no hay nada
 * que sacar. Lo que sale el Dueño son los costos (RF-95, CP-105); el Encargado no ve clientes ni cuentas.
 */
export function paraRol(c: Copia, rol: Rol | null): Copia {
  if (rol === c.meta.rol || (rol === null && c.meta.rol !== 'DUENO')) return c
  const productos = new Map<number, ProductoCopia>()
  for (const p of c.productos.values()) {
    const limpio = { ...p }
    delete limpio.costo_centavos
    delete limpio.proveedor_id
    productos.set(p.id, limpio)
  }
  const categorias = c.partes.categorias.map(({ id, nombre, rubro_id }) => ({ id, nombre, rubro_id }))
  const partes: Partes = { ...c.partes, proveedores: [], categorias, redondeo_centavos: undefined }
  if (rol === 'ENCARGADO') Object.assign(partes, { cuentas: [], clientes: [], vendedores: [], comoVende: null })
  return { meta: { ...c.meta, cursor: null, rol: rol ?? 'CAJERO' }, productos, partes }
}

export const plano = (t: string): string => t.normalize('NFD').replace(/\p{Diacritic}/gu, '').toLowerCase()

export const codigoDe = (p: ProductoCopia): string | null => p.codigos[0]?.codigo ?? p.codigo_generico ?? (p.plu === null ? null : String(p.plu))

export const rubroDe = (c: Copia, p: ProductoCopia): string => {
  const cat = c.partes.categorias.find((x) => x.id === p.categoria_id)
  return c.partes.rubros.find((x) => x.id === cat?.rubro_id)?.nombre ?? ''
}

/** Todas las palabras en el nombre o la marca, sin mirar tildes; o el principio de un código. Vacío = todos. */
export function filtrar(c: Copia, texto: string): ProductoCopia[] {
  const palabras = plano(texto).split(/\s+/).filter(Boolean)
  const codigo = /^\d+$/.test(texto.trim()) ? texto.trim() : null
  const van = [...c.productos.values()].filter((p) => {
    if (codigo !== null && (p.codigo_generico === codigo || String(p.plu) === codigo || p.codigos.some((x) => x.codigo.startsWith(codigo)))) return true
    const donde = plano(`${p.nombre} ${p.marca ?? ''}`)
    return palabras.every((x) => donde.includes(x))
  })
  return van.sort((a, b) => a.nombre.localeCompare(b.nombre, 'es'))
}

export const buscar = (c: Copia, texto: string): Renglon[] =>
  filtrar(c, texto).map((p) => ({
    id: p.id,
    nombre: p.nombre,
    detalle: [codigoDe(p), rubroDe(c, p)].filter(Boolean).join(' · '),
    precio: precioVisible({ pesable: p.tipo === 'PESABLE', precio: p.precio_centavos }),
    deCopia: cuandoDe(c),
  }))

/** Mismo orden que la PC (RN-20): código de barras y, si se escribió a mano, genérico y PLU. */
export function porCodigo(c: Copia, codigos: string[], origen: 'lector' | 'teclado'): { id: number; nombre: string; codigo: string } | null {
  const todos = [...c.productos.values()]
  for (const codigo of codigos) {
    const p =
      todos.find((x) => x.codigos.some((y) => y.codigo === codigo)) ??
      (origen === 'teclado' ? (todos.find((x) => x.codigo_generico === codigo) ?? todos.find((x) => String(x.plu) === codigo)) : undefined)
    if (p) return { id: p.id, nombre: p.nombre, codigo }
  }
  return null
}

export const noAplicanDe = (c: Copia, ahora: Date): OfertaNoAplica[] => (c.partes.no_aplican ?? []).filter((o) => rigeEn(o, ahora))

/** «Hasta el 05/01»; con días elegidos, «Martes y jueves · hasta el 31/01». */
export function vigenciaNoAplica(o: OfertaNoAplica): string {
  const hasta = `hasta el ${diaMesDeFecha(fechaEnAR(new Date(o.vigencia_hasta)))}`
  return o.dias_semana.length === 0 ? `H${hasta.slice(1)}` : `${textoDiasElegidos(o.dias_semana)} · ${hasta}`
}

export function rigeEn(o: Pick<OfertaCopia, 'vigencia_desde' | 'vigencia_hasta' | 'dias_semana'>, ahora: Date): boolean {
  if (ahora < new Date(o.vigencia_desde) || ahora > new Date(o.vigencia_hasta)) return false
  if (o.dias_semana.length === 0) return true
  // El día de la semana de la fecha en Buenos Aires, sin depender de la zona del teléfono.
  const dia = new Date(`${fechaEnAR(ahora)}T12:00:00Z`).getUTCDay()
  return o.dias_semana.includes(dia === 0 ? 7 : dia)
}

/** Como en la PC: la que empezó última y, si empezaron juntas, la última cargada. */
const masReciente = (a: OfertaCopia, b: OfertaCopia): number => Date.parse(b.vigencia_desde) - Date.parse(a.vigencia_desde) || b.id - a.id

/**
 * La oferta de hoy de un producto, elegida como en la PC: por cantidad si le gana al precio de hoy; si no, la de precio.
 * Como con conexión, se mira con el primer código: un pack no tiene oferta, y sin ningún código no se dice nada.
 */
export function ofertaDe(c: Copia, p: ProductoCopia, ahora: Date): string | null {
  if (codigoDe(p) === null) return null
  const primero = p.codigos[0]
  if (p.tipo === 'NORMAL' && primero && (primero.unidades_por_pack > 1 || primero.precio_pack_centavos !== null)) return 'Ninguna vigente'
  const normal = p.precio_centavos
  const suyas = c.partes.ofertas.filter((o) => rigeEn(o, ahora) && o.items.some((i) => i.producto_id === p.id))
  if (normal === null || p.tipo === 'PRECIO_LIBRE') return 'Ninguna vigente'
  const precios = suyas.filter((o) => o.tipo === 'PRECIO' && o.precio_centavos < normal).map((o) => o.precio_centavos)
  const hoy = Math.min(normal, ...precios)
  const [cantidad] = suyas
    .filter((o) => p.tipo === 'NORMAL' && o.tipo === 'CANTIDAD' && o.cantidad_minima >= 2 && o.precio_centavos < hoy * o.cantidad_minima)
    .sort((a, b) => a.precio_centavos * b.cantidad_minima - b.precio_centavos * a.cantidad_minima || masReciente(a, b))
  if (cantidad) return `${cantidad.cantidad_minima} × ${plata(cantidad.precio_centavos)}`
  return precios.length > 0 ? plata(hoy) : 'Ninguna vigente'
}

/** El precio de venta que daría un costo con la ganancia de su categoría (RF-40, RF-42). null si no se sabe la ganancia. */
export function sugeridoDe(c: Copia, costoCentavos: number, categoriaId: number): number | null {
  const margen = c.partes.categorias.find((x) => x.id === categoriaId)?.margen_pb
  if (margen === undefined || c.partes.redondeo_centavos === undefined) return null
  const precio = precioDesdeCosto(costoCentavos, margen, c.partes.redondeo_centavos)
  return precio > MAX_IMPORTE_CENTAVOS ? null : precio
}

/** La ficha con lo que hay en la copia. Lo que no se guarda (stock, etiqueta, grupo, último precio, vendido) va en null. */
export function fichaDe(c: Copia, id: number, conCosto: boolean, ahora: Date): Ficha | null {
  const p = c.productos.get(id)
  if (!p) return null
  return {
    id: p.id,
    nombre: p.nombre,
    pesable: p.tipo === 'PESABLE',
    sinPrecioFijo: p.tipo === 'PRECIO_LIBRE',
    precio: p.precio_centavos,
    costo: conCosto ? (p.costo_centavos ?? null) : null,
    conGanancia: conCosto,
    codigo: codigoDe(p),
    packs: Object.fromEntries(p.codigos.map((x) => [x.codigo, x.unidades_por_pack])),
    rubro: rubroDe(c, p),
    stock: null,
    grupo: null,
    etiqueta: null,
    oferta: ofertaDe(c, p, ahora),
    anterior: null,
    faltante: null,
    categoriaId: p.categoria_id,
    foto: null,
    proveedor: conCosto ? (c.partes.proveedores.find((x) => x.id === p.proveedor_id)?.nombre ?? null) : null,
    vendido7: null,
    deCopia: cuandoDe(c),
  }
}

export const horaDelCelular = (): Date => new Date()
/** De cuándo es, con la hora del celular. */
export const cuandoDe = (c: Copia): Date => new Date(c.meta.cuando)
