// Rentabilidad y mapa de productos (RF-22, RN-26, HU-12; T-PC5-06 tanda 1): lógica pura de la pantalla. Los importes
// llegan en centavos enteros del backend y se muestran solo con `formatearPantalla` (lib/dinero); los porcentajes
// llegan en puntos básicos y se pasan a texto con aritmética entera. Nada se recalcula acá.
import { ErrorApi } from './api'
import { pasoBarra } from './barras'
import { formatearPantalla } from './dinero'
import { MENSAJE_RANGO_INVERTIDO, rangoInvertido } from './rangoFechas'
import type { CategoriaMapa, InformeRentabilidad, MapaProductos, ProductoMapa, TipoImporte } from './rentabilidadApi'

export const SIN_DATO = '—'
export const MENSAJE_ERROR_RENTABILIDAD = 'No se pudo cargar el informe.'
export const MENSAJE_VACIO_RENTABILIDAD = 'Sin ventas en el período.'
export const MENSAJE_VACIO_GRUPO = 'Sin productos en este grupo.'

export type VistaRentabilidad = 'producto' | 'rubro' | 'mapa'
export const VISTAS_RENTABILIDAD: ReadonlyArray<{ id: VistaRentabilidad; nombre: string }> = [
  { id: 'producto', nombre: 'Por producto' },
  { id: 'rubro', nombre: 'Por rubro' },
  { id: 'mapa', nombre: 'Mapa de productos' },
]
export const DIAS_MAPA: ReadonlyArray<{ id: '30' | '60'; nombre: string }> = [
  { id: '30', nombre: '30 días' },
  { id: '60', nombre: '60 días' },
]

/** «$3.000»; los negativos van con «− » (U+2212) como lib/cierre, nunca con «-». */
export function importeConSigno(centavos: number): string {
  return centavos < 0 ? `− ${formatearPantalla(-centavos)}` : formatearPantalla(centavos)
}

/** 99 → «0,99 %», 80 → «0,8 %», 1500 → «15 %», −150 → «− 1,5 %». Exacto, sin float y sin ceros de más. */
export function textoPorcentajePb(pb: number): string {
  if (!Number.isSafeInteger(pb)) throw new RangeError(`puntos básicos no enteros: ${pb}`)
  const abs = Math.abs(pb)
  const enteros = Math.floor(abs / 100)
  const resto = String(abs % 100).padStart(2, '0').replace(/0+$/, '')
  const cuerpo = `${enteros}${resto === '' ? '' : `,${resto}`} %`
  return pb < 0 ? `− ${cuerpo}` : cuerpo
}

export interface Celda {
  texto: string
  /** La marca «≈» va delante (un `<span aria-label="estimada">`). */
  estimada: boolean
}

export function celdaGanancia(f: { gananciaCentavos: number; gananciaTipo: TipoImporte }): Celda {
  return { texto: importeConSigno(f.gananciaCentavos), estimada: f.gananciaTipo === 'estimada' }
}

/** Real sin marca, estimada con «≈»; ninguna da «—» (pero si trajera un importe, se muestra sin marca). */
export function celdaComision(f: { comisionCentavos: number; comisionTipo: TipoImporte }): Celda {
  if (f.comisionTipo === 'ninguna' && f.comisionCentavos === 0) return { texto: SIN_DATO, estimada: false }
  return { texto: importeConSigno(f.comisionCentavos), estimada: f.comisionTipo === 'estimada' }
}

/** «42» (u), «18,45 kg», «9,2 kg» (kg, sin ceros de más); sin unidad, «—». */
export function textoCantidad(milesimas: number, unidad: string): string {
  if (!Number.isSafeInteger(milesimas)) throw new RangeError(`milésimas no enteras: ${milesimas}`)
  if (unidad !== 'u' && unidad !== 'kg') return SIN_DATO
  const abs = Math.abs(milesimas)
  const resto = String(abs % 1000).padStart(3, '0').replace(/0+$/, '')
  const cuerpo = `${String(Math.floor(abs / 1000)).replace(/\B(?=(\d{3})+$)/g, '.')}${resto === '' ? '' : `,${resto}`}${unidad === 'kg' ? ' kg' : ''}`
  return milesimas < 0 ? `− ${cuerpo}` : cuerpo
}

export interface OtraComision {
  id: 'cuenta_corriente' | 'cobros_recibidos' | 'ventas_sin_productos'
  rotulo: string
  texto: string
}

/** Franja «Otras comisiones»: solo las partes distintas de cero (decisión 4). */
export function otrasComisiones(a: InformeRentabilidad['comisionesAparte']): OtraComision[] {
  const partes: Array<[OtraComision['id'], string, number]> = [
    ['cuenta_corriente', 'Cuenta corriente', a.cuentaCorrienteCentavos],
    ['cobros_recibidos', 'Cobros recibidos', a.cobrosRecibidosCentavos],
    ['ventas_sin_productos', 'Ventas sin productos', a.ventasSinProductosCentavos],
  ]
  return partes.filter(([, , c]) => c !== 0).map(([id, rotulo, c]) => ({ id, rotulo, texto: importeConSigno(c) }))
}

/** Paso 0..20 de la barra: la mayor neta llena; una neta ≤ 0 o un máximo ≤ 0 dejan la barra vacía. */
export function pasoBarraNeta(neta: number, maxNeta: number): number {
  if (neta <= 0 || maxNeta <= 0) return 0
  return pasoBarra(neta, maxNeta)
}

/** La mayor neta positiva de las filas (0 si no hay). */
export function maxNetaPositiva(filas: ReadonlyArray<{ netaCentavos: number }>): number {
  return filas.reduce((m, f) => (f.netaCentavos > m ? f.netaCentavos : m), 0)
}

/** Parte sobre lo vendido, en puntos básicos (mitad lejos de cero); null sin venta positiva. Solo para mostrar. */
export function parteSobreVendidoPb(centavos: number, vendidoCentavos: number): number | null {
  if (vendidoCentavos <= 0) return null
  const pb = Math.floor((Math.abs(centavos) * 20000 + vendidoCentavos) / (2 * vendidoCentavos))
  return centavos < 0 ? -pb : pb
}

/** «27,2 %»: un decimal (mitad lejos de cero). */
export function textoUnDecimalPb(pb: number): string {
  const decimas = Math.floor((Math.abs(pb) + 5) / 10)
  return `${pb < 0 && decimas > 0 ? '− ' : ''}${Math.floor(decimas / 10)},${decimas % 10} %`
}

export interface TarjetaRentabilidad {
  id: 'neta' | 'vendido' | 'margen' | 'comisiones'
  rotulo: string
  cifra: string
  /** Al lado del número: la parte que las comisiones se llevan de lo vendido. */
  parte?: string
}

/** Las cuatro tarjetas, la neta primero; «—» sin informe (cargando, error o fecha inválida). */
export function tarjetasRentabilidad(inf: InformeRentabilidad | null): TarjetaRentabilidad[] {
  const t = inf?.totales
  const c = (v: number | undefined): string => (v === undefined ? SIN_DATO : importeConSigno(v))
  const margen = t ? parteSobreVendidoPb(t.netaCentavos, t.montoCentavos) : null
  const comision = t ? parteSobreVendidoPb(t.comisionCentavos, t.montoCentavos) : null
  return [
    { id: 'neta', rotulo: 'Ganancia', cifra: c(t?.netaCentavos) },
    { id: 'vendido', rotulo: 'Vendido', cifra: c(t?.montoCentavos) },
    { id: 'margen', rotulo: 'Margen', cifra: margen === null ? SIN_DATO : textoUnDecimalPb(margen) },
    {
      id: 'comisiones',
      rotulo: 'Comisiones de Mercado Pago y tarjeta',
      cifra: c(t?.comisionCentavos),
      ...(comision === null ? {} : { parte: textoUnDecimalPb(comision) }),
    },
  ]
}

export interface FilaRentabilidadVista {
  /** Posición en la lista (la clave del `each` es índice + id). */
  indice: number
  /** `producto_id` o `rubro_id`; null si no tiene (no se ponen `data-` en ese caso). */
  id: number | null
  nombre: string
  cantidad: string
  vendido: string
  ganancia: Celda
  comision: Celda
  neta: string
  paso: number
  costo: Celda
  /** Ganancia neta sobre lo vendido; «—» sin costo o sin venta. */
  margen: Celda
  netaCelda: Celda
  /** Sin costo cargado: no hay ganancia que mostrar. */
  sinCosto: boolean
}

function derivadas(p: { montoCentavos: number; costoCentavos: number; netaCentavos: number; gananciaTipo: TipoImporte }) {
  const sinCosto = p.gananciaTipo === 'ninguna'
  const estimada = p.gananciaTipo === 'estimada'
  const margen = sinCosto ? null : parteSobreVendidoPb(p.netaCentavos, p.montoCentavos)
  return {
    costo: { texto: sinCosto ? SIN_DATO : importeConSigno(p.costoCentavos), estimada },
    margen: { texto: margen === null ? SIN_DATO : `${margen < 0 ? '− ' : ''}${Math.floor((Math.abs(margen) + 50) / 100)} %`, estimada: estimada && margen !== null },
    netaCelda: { texto: sinCosto ? SIN_DATO : importeConSigno(p.netaCentavos), estimada },
    sinCosto,
  }
}

export function filasProductos(inf: InformeRentabilidad): FilaRentabilidadVista[] {
  const max = maxNetaPositiva(inf.productos)
  return inf.productos.map((p, indice) => ({
    indice,
    id: p.productoId,
    nombre: p.nombre,
    cantidad: textoCantidad(p.cantidadMilesimas, p.unidad),
    vendido: importeConSigno(p.montoCentavos),
    ganancia: celdaGanancia(p),
    comision: celdaComision(p),
    neta: importeConSigno(p.netaCentavos),
    paso: pasoBarraNeta(p.netaCentavos, max),
    ...derivadas(p),
  }))
}

export function filasRubros(inf: InformeRentabilidad): FilaRentabilidadVista[] {
  const max = maxNetaPositiva(inf.rubros)
  return inf.rubros.map((p, indice) => ({
    indice,
    id: p.rubroId,
    nombre: p.nombre,
    cantidad: SIN_DATO,
    vendido: importeConSigno(p.montoCentavos),
    ganancia: celdaGanancia(p),
    comision: celdaComision(p),
    neta: importeConSigno(p.netaCentavos),
    paso: pasoBarraNeta(p.netaCentavos, max),
    ...derivadas(p),
  }))
}

/** ¿Hay algún «≈» en las filas? Decide si se ve la leyenda «≈ Estimada». */
export function hayEstimadas(filas: ReadonlyArray<{ ganancia: Celda; comision: Celda }>): boolean {
  return filas.some((f) => f.ganancia.estimada || f.comision.estimada)
}

/** En el mapa la neta lleva «≈» solo si la ganancia es estimada (decisión 7). */
export function hayEstimadasMapa(productos: readonly ProductoMapa[]): boolean {
  return productos.some((p) => p.categoria !== 'SIN_CLASIFICAR' && p.gananciaTipo === 'estimada')
}

// ---- Mapa de productos (RF-22) ----

export type GrupoMapa = Exclude<CategoriaMapa, 'SIN_CLASIFICAR'>

/** Los cuatro grupos en el orden de RF-22. «A revisar» es la regla real (RN-26): la ganancia neta es menor que cero. */
export const GRUPOS_MAPA: ReadonlyArray<{
  id: GrupoMapa
  nombre: string
  frases: readonly [string, string]
  accion: { texto: string; tono: 'listo' | 'info' | 'atencion' | 'error' }
}> = [
  { id: 'ESTRELLA', nombre: 'Estrella', frases: ['Se venden mucho y dejan buen margen.', 'Que no falten.'], accion: { texto: 'Cuidar', tono: 'listo' } },
  { id: 'GANCHO', nombre: 'Gancho', frases: ['Se venden mucho y dejan poco.', 'Traen gente: no subir de golpe.'], accion: { texto: 'Mirar el precio', tono: 'info' } },
  { id: 'INMOVILIZADO', nombre: 'Inmovilizado', frases: ['Casi no se venden', 'y tienen stock.'], accion: { texto: 'Liquidar o no reponer', tono: 'atencion' } },
  { id: 'A_REVISAR', nombre: 'A revisar', frases: ['Pierden plata:', 'lo que dejan no cubre el costo y la comisión.'], accion: { texto: 'Decidir', tono: 'error' } },
]

/** La ganancia sobre lo vendido, sin decimales: el mismo número en la tarjeta del grupo y en su lista. */
const margenMapa = (pb: number): string => `${pb < 0 ? '− ' : ''}${Math.floor((Math.abs(pb) + 50) / 100)} %`

/** El dato chico de cada renglón del mapa: «412 kg · 49 %», «2 u. · 14 en stock»; lo que no llega, «—». */
export function datoMapa(p: ProductoMapa, grupo: GrupoMapa): string {
  const enUnidad = (m: number | null): string => (m === null || (p.unidad !== 'u' && p.unidad !== 'kg') ? SIN_DATO : textoCantidad(m, p.unidad))
  const conUnidad = (m: number | null): string => (m !== null && p.unidad === 'u' ? `${enUnidad(m)} u.` : enUnidad(m))
  if (grupo === 'INMOVILIZADO') return `${conUnidad(p.cantidadMilesimas)} · ${enUnidad(p.stockMilesimas)} en stock`
  if (p.margenSobreCostoPb === null) return 'sin costo cargado'
  // El % de la lámina es la ganancia neta sobre lo vendido; sin costo cargado no hay.
  return `${conUnidad(p.cantidadMilesimas)} · ${margenMapa(p.margenNetoPb)}`
}

export function gruposMapa(productos: readonly ProductoMapa[]) {
  return GRUPOS_MAPA.map((g) => ({ ...g, cantidad: productos.filter((p) => p.categoria === g.id).length }))
}

export interface FilaMapaVista {
  indice: number
  id: number
  nombre: string
  tickets: string
  vendido: string
  neta: Celda
  margen: string
  paso: number
  /** Capital parado (RF-22, RN-17): `null` = «—»; «≈» si el costo es estimado. Solo se dibuja en Inmovilizado. */
  capital: Celda | null
}

export function filaMapa(p: ProductoMapa, indice: number, maxNeta: number): FilaMapaVista {
  return {
    indice,
    id: p.productoId,
    nombre: p.nombre,
    tickets: String(p.tickets),
    vendido: importeConSigno(p.montoCentavos),
    neta: { texto: importeConSigno(p.netaCentavos), estimada: p.gananciaTipo === 'estimada' },
    margen: p.margenSobreCostoPb === null ? SIN_DATO : margenMapa(p.margenNetoPb),
    paso: pasoBarraNeta(p.netaCentavos, maxNeta),
    capital: p.capitalParadoCentavos === null || p.capitalParadoCentavos === undefined ? null : { texto: importeConSigno(p.capitalParadoCentavos), estimada: p.capitalEstimado === true },
  }
}

/** Filas de un grupo: más tickets primero; empata por id, nombre y posición (siempre el mismo orden). */
export function filasGrupo(productos: readonly ProductoMapa[], cat: GrupoMapa): FilaMapaVista[] {
  const del = productos
    .map((p, i) => ({ p, i }))
    .filter(({ p }) => p.categoria === cat)
    .sort((a, b) => b.p.tickets - a.p.tickets || a.p.productoId - b.p.productoId || a.p.nombre.localeCompare(b.p.nombre, 'es') || a.i - b.i)
  const max = maxNetaPositiva(del.map(({ p }) => p))
  return del.map(({ p }, k) => filaMapa(p, k, max))
}

// ---- Cargas ----

export type EstadoRentabilidad =
  | { tipo: 'cargando' }
  | { tipo: 'incompleto' }
  | { tipo: 'error' }
  | { tipo: 'fecha'; mensaje: string }
  | { tipo: 'listo'; informe: InformeRentabilidad; periodo: { desde: string; hasta: string } }

export type EstadoMapa =
  | { tipo: 'cargando' }
  | { tipo: 'error' }
  | { tipo: 'fecha'; mensaje: string }
  | { tipo: 'listo'; mapa: MapaProductos; dias: 30 | 60 }

/** 400 `datos_invalidos` con el texto del backend; todo lo demás (403, 500, sin conexión), un único error. */
function fallo(e: unknown): { tipo: 'fecha'; mensaje: string } | { tipo: 'error' } {
  if (e instanceof ErrorApi && e.estado === 400 && e.codigo === 'datos_invalidos') return { tipo: 'fecha', mensaje: e.message }
  return { tipo: 'error' }
}

/** Carga con descarte de respuestas viejas; `reintentar` repite el último pedido; un período incompleto no pide. */
export function crearCargaRentabilidad(opciones: {
  pedir: (p: { desde: string; hasta: string }) => Promise<InformeRentabilidad>
  alCambiar: (e: EstadoRentabilidad) => void
  completo: (p: { desde: string; hasta: string }) => boolean
}) {
  let pedido = 0
  let ultimo: { desde: string; hasta: string } | null = null

  async function cargar(p: { desde: string; hasta: string }): Promise<void> {
    const n = ++pedido
    ultimo = p
    if (!opciones.completo(p)) {
      opciones.alCambiar({ tipo: 'incompleto' })
      return
    }
    if (rangoInvertido(p.desde, p.hasta)) {
      opciones.alCambiar({ tipo: 'fecha', mensaje: MENSAJE_RANGO_INVERTIDO })
      return
    }
    opciones.alCambiar({ tipo: 'cargando' })
    try {
      const informe = await opciones.pedir(p)
      if (n === pedido) opciones.alCambiar({ tipo: 'listo', informe, periodo: p })
    } catch (e) {
      if (n === pedido) opciones.alCambiar(fallo(e))
    }
  }

  return {
    cargar,
    async reintentar(): Promise<void> {
      if (ultimo !== null) await cargar(ultimo)
    },
  }
}

export function crearCargaMapa(opciones: { pedir: (dias: 30 | 60) => Promise<MapaProductos>; alCambiar: (e: EstadoMapa) => void }) {
  let pedido = 0
  let ultimo: 30 | 60 | null = null

  async function cargar(dias: 30 | 60): Promise<void> {
    const n = ++pedido
    ultimo = dias
    opciones.alCambiar({ tipo: 'cargando' })
    try {
      const mapa = await opciones.pedir(dias)
      if (n === pedido) opciones.alCambiar({ tipo: 'listo', mapa, dias })
    } catch (e) {
      if (n === pedido) opciones.alCambiar(fallo(e))
    }
  }

  return {
    cargar,
    async reintentar(): Promise<void> {
      if (ultimo !== null) await cargar(ultimo)
    },
  }
}

/**
 * Los avisos de comisión en un renglón (U-013). Con uno, el mensaje del backend; con varios, cuántas cuentas y cuáles.
 * No dice «sin cargar»: una cuenta puede tener comisión y pagos anteriores a ella.
 */
export function resumenAvisosComision(avisos: readonly { cuenta: string; mensaje: string }[]): string {
  if (avisos.length === 0) return ''
  if (avisos.length === 1) return avisos[0].mensaje
  const cuentas = [...new Set(avisos.map((a) => a.cuenta))]
  if (cuentas.length === 1) return `Hay pagos sin comisión en la cuenta «${cuentas[0]}», en ${avisos.length} medios: se toman como cero.`
  const nombres = cuentas.length <= 3 ? `${cuentas.slice(0, -1).join(', ')} y ${cuentas.at(-1)}` : `${cuentas.slice(0, 3).join(', ')} y ${cuentas.length - 3} más`
  return `Hay pagos sin comisión en ${cuentas.length} cuentas (${nombres}): se toman como cero.`
}
