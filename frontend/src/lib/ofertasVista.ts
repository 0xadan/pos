// Funciones puras de la pantalla de Ofertas (lista, formulario y simulador). T-PC5-01 tandas 1 y 2.
// HU-11, RF-14, RF-85, RN-25, CP-58, CP-60. Importes en centavos enteros y porcentajes en puntos básicos
// (sin float, RNF-12); el formato de dinero sale de `dinero.formatearPantalla`. Las fechas se muestran y se
// arman en hora de Buenos Aires (UTC−3 fijo).
import { centavosAEntrada, formatearPantalla, parsearCentavos, parsearGramosEnteros } from './dinero'
import type { EvaluacionOferta, Oferta, TipoOferta } from './ofertasApi'

const HORA_MS = 3_600_000
const BA_MS = 3 * HORA_MS

// --- Lista ---

export type ChipOfertas = 'todas' | 'activas' | 'borradores' | 'terminadas' | 'bajo-piso'
export type MarcaOferta = 'bajo-piso' | 'costo-estimado'

/** Partes de una fecha en Buenos Aires: { a: año, m: mes 1..12, d: día }. */
function enBA(instante: string): { a: number; m: number; d: number } {
  const t = new Date(Date.parse(instante) - BA_MS)
  return { a: t.getUTCFullYear(), m: t.getUTCMonth() + 1, d: t.getUTCDate() }
}

const dos = (n: number) => String(n).padStart(2, '0')

function diaMes(instante: string): string {
  const f = enBA(instante)
  return `${dos(f.d)}/${dos(f.m)}`
}

function vencida(o: Oferta, ahora: Date): boolean {
  return Date.parse(o.vigenciaHasta) < ahora.getTime()
}

export function estadoVisible(o: Oferta, ahora: Date): string {
  if (o.estado === 'FINALIZADA') return 'Terminada'
  if (o.estado === 'BORRADOR') return 'Borrador'
  if (vencida(o, ahora)) return 'Vencida'
  if (Date.parse(o.vigenciaDesde) > ahora.getTime()) return `Empieza el ${diaMes(o.vigenciaDesde)}`
  return '✓ Vigente'
}

export const TEXTO_TIPO: Record<TipoOferta, string> = {
  PRECIO: 'Precio',
  CANTIDAD: 'Por cantidad',
  COMBO: 'Combo',
  CRUZADA: 'Venta cruzada',
}

export function subtitulo(o: Oferta): string {
  return `${TEXTO_TIPO[o.tipo]} · ${diaMes(o.vigenciaDesde)} al ${diaMes(o.vigenciaHasta)}`
}

/** Porcentaje desde pb con enteros: 2060 → «20,6 %», 1000 → «10 %», 825 → «8,25 %», −5 → «−0,05 %». */
export function textoMargenPb(pb: number | null): string {
  if (pb === null) return '—'
  const abs = Math.abs(pb)
  const entero = Math.floor(abs / 100)
  const resto = abs % 100
  const signo = pb < 0 && abs > 0 ? '−' : ''
  // Dos decimales solo si el segundo no es 0 (825 → «8,25»); si no, uno o ninguno.
  const dec = resto === 0 ? '' : resto % 10 === 0 ? `,${resto / 10}` : `,${String(resto).padStart(2, '0')}`
  return `${signo}${entero}${dec} %`
}

export function marca(o: Oferta, idsAlerta: readonly number[]): MarcaOferta | null {
  if (idsAlerta.includes(o.id)) return 'bajo-piso'
  return o.evaluacion.costoEstimado ? 'costo-estimado' : null
}

export function filtrar(ofertas: readonly Oferta[], chip: ChipOfertas, idsAlerta: readonly number[], ahora: Date): Oferta[] {
  switch (chip) {
    case 'todas':
      return [...ofertas]
    case 'activas':
      return ofertas.filter((o) => o.estado === 'ACTIVA' && !vencida(o, ahora))
    case 'borradores':
      return ofertas.filter((o) => o.estado === 'BORRADOR')
    case 'terminadas':
      return ofertas.filter((o) => o.estado === 'FINALIZADA' || (o.estado === 'ACTIVA' && vencida(o, ahora)))
    case 'bajo-piso':
      return ofertas.filter((o) => idsAlerta.includes(o.id))
  }
}

export function textoAvisoPiso(n: number): string {
  return n === 1 ? '1 oferta quedó bajo el margen mínimo.' : `${n} ofertas quedaron bajo el margen mínimo.`
}

// --- Fechas de Buenos Aires ---

export function inicioDiaBA(dia: string): string {
  return `${dia}T03:00:00.000Z`
}

export function finDiaBA(dia: string): string {
  const [a, m, d] = dia.split('-').map(Number)
  const sig = new Date(Date.UTC(a, m - 1, d + 1))
  return `${sig.getUTCFullYear()}-${dos(sig.getUTCMonth() + 1)}-${dos(sig.getUTCDate())}T02:59:59.999Z`
}

/** Hoy ('YYYY-MM-DD') en Buenos Aires. */
export function hoyBA(ahora: Date): string {
  return diaBA(ahora.toISOString())
}

/** 'YYYY-MM-DD' en Buenos Aires de un instante. */
function diaBA(instante: string): string {
  const f = enBA(instante)
  return `${f.a}-${dos(f.m)}-${dos(f.d)}`
}

// --- Porcentajes (AD-9) ---

/** «8,2» → 820, «15» → 1500, «8,25» → 825. Coma o punto, hasta 2 decimales; lo demás es null. */
export function parsearPb(texto: string): number | null {
  const t = texto.trim()
  const m = /^(\d{1,5})(?:[.,](\d{1,2}))?$/.exec(t)
  if (m === null) return null
  const dec = (m[2] ?? '').padEnd(2, '0')
  const pb = Number(m[1]) * 100 + Number(dec)
  return Number.isSafeInteger(pb) ? pb : null
}

/** pb → texto de campo: 1500 → «15», 825 → «8,25», 820 → «8,2». */
function pbAEntrada(pb: number): string {
  const entero = Math.floor(pb / 100)
  const dec = pb % 100
  if (dec === 0) return String(entero)
  return `${entero},${dec % 10 === 0 ? String(dec / 10) : String(dec).padStart(2, '0')}`
}

// --- Formulario ---

export interface ItemForm {
  productoId: number
  tipoProducto: 'NORMAL' | 'PESABLE'
  /** Texto del campo: unidades enteras (o gramos enteros si es pesable). */
  cantidad: string
  rol: string
  nombre?: string
}

export interface FormOferta {
  titulo: string
  tipo: TipoOferta
  cantidadMinima: string
  precio: string
  descuentoPesos: string
  descuentoPct: string
  margenMinimo: string
  /** 'YYYY-MM-DD' en Buenos Aires. */
  desde: string
  hasta: string
  items: ItemForm[]
  /** Instantes del backend: si la persona no toca la fecha, se mandan tal cual. */
  original: { desde: string; hasta: string; vigenciaDesde: string; vigenciaHasta: string } | null
}

export function formNuevo(margenPb: number | null, hoy: string): FormOferta {
  return {
    titulo: '',
    tipo: 'PRECIO',
    cantidadMinima: '',
    precio: '',
    descuentoPesos: '',
    descuentoPct: '',
    margenMinimo: margenPb === null ? '' : pbAEntrada(margenPb),
    desde: hoy,
    hasta: '',
    items: [],
    original: null,
  }
}

function cantidadAForm(milesimas: number, pesable: boolean): string {
  return pesable ? String(milesimas) : String(Math.floor(milesimas / 1000))
}

export function formDesdeOferta(o: Oferta): FormOferta {
  const desde = diaBA(o.vigenciaDesde)
  const hasta = diaBA(o.vigenciaHasta)
  return {
    titulo: o.titulo,
    tipo: o.tipo,
    cantidadMinima: o.cantidadMinima === null ? '' : String(o.cantidadMinima),
    precio: o.precioCentavos === null ? '' : centavosAEntrada(o.precioCentavos),
    descuentoPesos: o.descuentoCentavos === null ? '' : centavosAEntrada(o.descuentoCentavos),
    descuentoPct: o.descuentoPb === null ? '' : pbAEntrada(o.descuentoPb),
    margenMinimo: pbAEntrada(o.margenMinimoPb),
    desde,
    hasta,
    items: o.items.map((i) => ({
      productoId: i.productoId,
      tipoProducto: i.tipoProducto,
      cantidad: cantidadAForm(i.cantidadMilesimas, i.tipoProducto === 'PESABLE'),
      rol: i.rol,
      nombre: i.nombre,
    })),
    original: { desde, hasta, vigenciaDesde: o.vigenciaDesde, vigenciaHasta: o.vigenciaHasta },
  }
}

/** Unidades enteras (≥ 1) o gramos enteros del campo → milésimas; null si no sirve. */
function milesimasDe(i: ItemForm): number | null {
  const n = parsearGramosEnteros(i.cantidad)
  if (n === null) return null
  return i.tipoProducto === 'PESABLE' ? n : n * 1000
}

export type CampoForm = 'cantidadMinima' | 'precio' | 'descuentoPesos' | 'descuentoPct' | 'margenMinimo' | 'cantidadItem'
export interface CampoInvalido {
  campo: CampoForm
  mensaje: string
}

const cantidadMinimaValida = (t: string): boolean => /^\s*\d{1,6}\s*$/.test(t)

/** Cada campo NO vacío que el backend no entendería: nada se omite en silencio. El margen vacío sí (usa el por defecto). */
export function camposInvalidos(f: FormOferta): CampoInvalido[] {
  const r: CampoInvalido[] = []
  const lleno = (t: string) => t.trim() !== ''
  if (f.tipo === 'CANTIDAD' && lleno(f.cantidadMinima) && !cantidadMinimaValida(f.cantidadMinima)) {
    r.push({ campo: 'cantidadMinima', mensaje: 'Revisá la cantidad: solo números enteros.' })
  }
  if (f.tipo !== 'CRUZADA') {
    if (lleno(f.precio) && parsearCentavos(f.precio) === null) r.push({ campo: 'precio', mensaje: 'Revisá el precio: hasta 2 decimales.' })
  } else {
    if (lleno(f.descuentoPesos) && parsearCentavos(f.descuentoPesos) === null) r.push({ campo: 'descuentoPesos', mensaje: 'Revisá el descuento en $: hasta 2 decimales.' })
    if (lleno(f.descuentoPct) && parsearPb(f.descuentoPct) === null) r.push({ campo: 'descuentoPct', mensaje: 'Revisá el descuento en %: hasta 2 decimales.' })
  }
  if (lleno(f.margenMinimo) && parsearPb(f.margenMinimo) === null) r.push({ campo: 'margenMinimo', mensaje: 'Revisá el margen mínimo: hasta 2 decimales.' })
  const unAlaVez = f.tipo === 'PRECIO' || f.tipo === 'CANTIDAD'
  if (!unAlaVez && f.items.some((i) => milesimasDe(i) === null)) r.push({ campo: 'cantidadItem', mensaje: 'Revisá las cantidades: enteras y de 1 en adelante.' })
  return r
}

export function cuerpoOferta(f: FormOferta): Record<string, unknown> {
  const unAlaVez = f.tipo === 'PRECIO' || f.tipo === 'CANTIDAD'
  const items = f.items.map((i) => ({
    producto_id: i.productoId,
    // PRECIO y CANTIDAD llevan un ítem de 1 unidad; la cantidad de CANTIDAD es `cantidad_minima`.
    cantidad_milesimas: unAlaVez ? 1000 : (milesimasDe(i) ?? 0),
    rol: f.tipo === 'COMBO' || unAlaVez ? 'ITEM' : i.rol,
  }))
  const o = f.original
  const cuerpo: Record<string, unknown> = {
    titulo: f.titulo.trim(),
    tipo: f.tipo,
    vigencia_desde: o !== null && o.desde === f.desde ? o.vigenciaDesde : inicioDiaBA(f.desde),
    vigencia_hasta: o !== null && o.hasta === f.hasta ? o.vigenciaHasta : finDiaBA(f.hasta),
    items,
  }
  if (f.tipo === 'CANTIDAD') {
    const n = /^\s*\d{1,6}\s*$/.test(f.cantidadMinima) ? Number(f.cantidadMinima) : null
    if (n !== null) cuerpo.cantidad_minima = n
  }
  if (f.tipo !== 'CRUZADA') {
    const p = parsearCentavos(f.precio)
    if (p !== null) cuerpo.precio_centavos = p
  } else {
    const pesos = parsearCentavos(f.descuentoPesos)
    if (pesos !== null) cuerpo.descuento_centavos = pesos
    const pb = parsearPb(f.descuentoPct)
    if (pb !== null) cuerpo.descuento_pb = pb
  }
  const margen = parsearPb(f.margenMinimo)
  if (margen !== null) cuerpo.margen_minimo_pb = margen
  return cuerpo
}

export function listoParaSimular(f: FormOferta): boolean {
  if (f.titulo.trim() === '' || f.desde === '' || f.hasta === '') return false
  if (f.items.some((i) => milesimasDe(i) === null)) return false
  if (camposInvalidos(f).length > 0) return false
  const por = (rol: string) => f.items.filter((i) => i.rol === rol).length
  switch (f.tipo) {
    case 'PRECIO':
      return f.items.length === 1 && (parsearCentavos(f.precio) ?? 0) > 0
    case 'CANTIDAD': {
      const n = /^\s*\d{1,6}\s*$/.test(f.cantidadMinima) ? Number(f.cantidadMinima) : 0
      return f.items.length === 1 && n >= 2 && (parsearCentavos(f.precio) ?? 0) > 0
    }
    case 'COMBO':
      return f.items.length >= 2 && (parsearCentavos(f.precio) ?? 0) > 0
    case 'CRUZADA':
      return por('DISPARADOR') >= 1 && por('COMPLEMENTO') >= 1 && ((parsearCentavos(f.descuentoPesos) ?? 0) > 0 || (parsearPb(f.descuentoPct) ?? 0) > 0)
  }
}

// --- Simulador ---

export interface FilaSimulador {
  rotulo: string
  valor: string
}

export function filasSimulador(ev: EvaluacionOferta, tipo: TipoOferta): { filas: FilaSimulador[]; pie: string | null } {
  const seguro = ev.descuentoMaximoSeguroCentavos
  // Misma cuenta que el backend usa en el 409 (backend/internal/ofertas/servicio/ofertas.go:203): un seguro mayor al
  // precio normal no da un piso con sentido y se muestra «—».
  const piso = ev.precioNormalCentavos - seguro
  const ultima: FilaSimulador =
    tipo === 'CRUZADA'
      ? { rotulo: 'Descuento máximo seguro', valor: seguro > 0 ? formatearPantalla(seguro) : '—' }
      : { rotulo: 'Precio mínimo seguro', valor: seguro > 0 && piso >= 0 ? formatearPantalla(piso) : '—' }
  return {
    filas: [
      { rotulo: 'Precio normal', valor: formatearPantalla(ev.precioNormalCentavos) },
      { rotulo: 'Con la oferta', valor: formatearPantalla(ev.precioOfertaCentavos) },
      { rotulo: ev.costoEstimado ? 'Costo estimado' : 'Costo real', valor: formatearPantalla(ev.costoTotalCentavos) },
      { rotulo: 'Margen sin oferta', valor: formatearPantalla(ev.margenSinOfertaCentavos) },
      { rotulo: 'Margen mínimo', valor: formatearPantalla(ev.margenRequeridoCentavos) },
      ultima,
    ],
    pie: ev.ventasExtraCada100 === null ? null : `Para ganar lo mismo: ${ev.ventasExtraCada100} ventas más cada 100`,
  }
}

export type ModoFicha = 'nueva' | 'borrador' | 'activa' | 'con-ventas' | 'terminada'

export function modoFicha(o: Oferta | null, conVentas: boolean): ModoFicha {
  if (o === null) return 'nueva'
  if (o.estado === 'FINALIZADA') return 'terminada'
  if (o.estado === 'BORRADOR') return 'borrador'
  return conVentas ? 'con-ventas' : 'activa'
}

// --- Forzado de «bajo el piso» (AD-4) ---

export interface Forzado {
  mensaje: string | null
  pendiente: boolean
}

export const forzadoInicial = (): Forzado => ({ mensaje: null, pendiente: false })
export const forzadoBajoPiso = (_f: Forzado, mensaje: string): Forzado => ({ mensaje, pendiente: false })
export const forzadoPedir = (f: Forzado): Forzado => ({ mensaje: f.mensaje, pendiente: true })
export const forzadoEditar = (_f: Forzado): Forzado => ({ mensaje: null, pendiente: false })

/** El pedido con PIN se arma siempre del formulario vigente. */
export function cuerpoForzado(f: FormOferta, pin: string): Record<string, unknown> {
  return { ...cuerpoOferta(f), forzar_bajo_piso: true, pin }
}
