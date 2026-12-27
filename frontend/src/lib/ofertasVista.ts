// Funciones puras de la pantalla de Ofertas (lista, formulario y simulador). T-PC5-01 tandas 1 y 2.
// HU-11, RF-14, RF-85, RN-25, CP-58, CP-60. Importes en centavos enteros y porcentajes en puntos básicos
// (sin float, RNF-12); el formato de dinero sale de `dinero.formatearPantalla`. Las fechas se muestran y se
// arman en hora de Buenos Aires (UTC−3 fijo).
import { centavosAEntrada, formatearPantalla, parsearCentavos, parsearGramosEnteros } from './dinero'
import type { EvaluacionOferta, GrupoOferta, Oferta, TipoOferta } from './ofertasApi'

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

/** Ya no rige: terminada a mano o pasada de fecha. */
export function yaTermino(o: Oferta, ahora: Date): boolean {
  return o.estado === 'FINALIZADA' || (o.estado === 'ACTIVA' && vencida(o, ahora))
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

/** Oferta de precio de un producto por peso: el precio es por kilo (propuesta 0130). */
export function esPorKilo(o: { tipo: TipoOferta; items: readonly { tipoProducto: 'NORMAL' | 'PESABLE' }[] }): boolean {
  return o.tipo === 'PRECIO' && o.items[0]?.tipoProducto === 'PESABLE'
}

/** «$1.900 el kilo» en la lista de ofertas; null si no es por kilo o el título ya lo dice. */
export function textoPrecioKilo(o: Pick<Oferta, 'tipo' | 'items' | 'precioCentavos' | 'titulo'>): string | null {
  if (!esPorKilo(o) || o.precioCentavos === null) return null
  const t = `${formatearPantalla(o.precioCentavos)} el kilo`
  return o.titulo.includes(t) ? null : t
}

/** «hasta 20/12» (la lista de ofertas elegidas). */
export function textoHasta(o: Oferta): string {
  return `hasta ${diaMes(o.vigenciaHasta)}`
}

/** «18/12 al 22/12» (el segundo renglón de la lista de ofertas; el tipo va aparte). */
export function textoFechas(o: Pick<Oferta, 'vigenciaDesde' | 'vigenciaHasta'>): string {
  return `${diaMes(o.vigenciaDesde)} al ${diaMes(o.vigenciaHasta)}`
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
      return ofertas.filter((o) => yaTermino(o, ahora))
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
  /** Días que rige (1 = lunes); sin el campo, todos. */
  diasSemana?: number[]
  /** 'YYYY-MM-DD' en Buenos Aires. */
  desde: string
  hasta: string
  items: ItemForm[]
  /** La oferta es para todo el grupo de precio del producto (propuesta 0144); solo en PRECIO y CANTIDAD. */
  grupo?: GrupoOferta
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
  // La de un grupo se muestra con un solo producto y la casilla marcada.
  const items = o.grupo ? o.items.slice(0, 1) : o.items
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
    ...(o.diasSemana?.length ? { diasSemana: [...o.diasSemana] } : {}),
    desde,
    hasta,
    ...(o.grupo ? { grupo: o.grupo } : {}),
    items: items.map((i) => ({
      productoId: i.productoId,
      tipoProducto: i.tipoProducto,
      cantidad: cantidadAForm(i.cantidadMilesimas, i.tipoProducto === 'PESABLE'),
      rol: i.rol,
      nombre: i.nombre,
    })),
    original: { desde, hasta, vigenciaDesde: o.vigenciaDesde, vigenciaHasta: o.vigenciaHasta },
  }
}

/** Una oferta nueva igual a una que terminó (propuesta 0146): desde hoy y por la misma cantidad de días. */
export function formRepetida(o: Oferta, hoy: string): FormOferta {
  const f = formDesdeOferta(o)
  const [a, m, d] = hoy.split('-').map(Number)
  const dias = Math.max(0, Math.round((Date.parse(f.hasta) - Date.parse(f.desde)) / 86_400_000))
  return { ...f, desde: hoy, hasta: new Date(Date.UTC(a, m - 1, d + dias)).toISOString().slice(0, 10), original: null }
}

const NOMBRE_DIA = ['Lunes', 'Martes', 'Miércoles', 'Jueves', 'Viernes', 'Sábados', 'Domingos']
/** Opciones del selector «Días» de la ficha; `id` son los días separados por coma ('' = todos). */
export const OPCIONES_DIAS: readonly { id: string; nombre: string }[] = [
  { id: '', nombre: 'Todos los días' },
  { id: '1,2,3,4,5', nombre: 'Lunes a viernes' },
  { id: '6,7', nombre: 'Sábados y domingos' },
  { id: '5,6,7', nombre: 'Viernes a domingo' },
  ...NOMBRE_DIA.map((nombre, i) => ({ id: String(i + 1), nombre })),
]

/** Nombre de un juego de días guardado que no está entre las opciones. */
export function nombreDias(dias: readonly number[]): string {
  return dias.map((d) => NOMBRE_DIA[d - 1] ?? String(d)).join(', ')
}

/** Cantidad en milésimas con un decimal como mucho: «4,7», «9»; en pesables, «1,2 kg». */
export function textoCantidadCorta(milesimas: number, pesable = false): string {
  const d = Math.round(milesimas / 100)
  return `${Math.floor(d / 10)}${d % 10 === 0 ? '' : `,${d % 10}`}${pesable ? ' kg' : ''}`
}

/** La casilla de la ficha: «Todo el grupo Coca-Cola 1,5 L (4 productos)»; por cantidad dice que se mezclan. */
export function textoTodoElGrupo(g: GrupoOferta, tipo: TipoOferta): string {
  const cuantos = g.cantidadProductos === 1 ? '1 producto' : `${g.cantidadProductos} productos`
  return `Todo el grupo${g.nombre === '' ? '' : ` ${g.nombre}`} (${cuantos})${tipo === 'CANTIDAD' ? ', se pueden mezclar' : ''}`
}

/** Unidades enteras (≥ 1) o gramos enteros del campo → milésimas; null si no sirve. */
export function milesimasDe(i: ItemForm): number | null {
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
  if (unAlaVez && f.grupo) cuerpo.grupo_precio_id = f.grupo.id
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
  // Sin el campo, el backend entiende «todos los días» (también al modificar).
  if (f.diasSemana?.length) cuerpo.dias_semana = [...f.diasSemana]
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

export type CampoError = CampoForm | 'titulo' | 'productos' | 'complemento' | 'desde' | 'hasta'
export interface ErrorCampo {
  campo: CampoError
  mensaje: string
}

/** Todo lo que falta o está mal para guardar, junto y en el orden de la ficha. `modoDescuento`: el campo que se ve en una venta cruzada. */
export function erroresOferta(f: FormOferta, modoDescuento: 'pesos' | 'pct'): ErrorCampo[] {
  const malos = camposInvalidos(f)
  const r: ErrorCampo[] = []
  const falta = (campo: CampoError, mensaje: string) => r.push({ campo, mensaje })
  const mal = (campo: CampoForm) => r.push(...malos.filter((x) => x.campo === campo))
  const por = (rol: string) => f.items.filter((i) => i.rol === rol).length

  if (f.titulo.trim() === '') falta('titulo', 'Poné un título.')
  if (f.tipo === 'CRUZADA') {
    if (por('DISPARADOR') === 0) falta('productos', 'Elegí el producto que lleva.')
    if (por('COMPLEMENTO') === 0) falta('complemento', 'Elegí el producto que se le ofrece.')
  } else if (f.tipo === 'COMBO') {
    if (new Set(f.items.map((i) => i.productoId)).size < 2) falta('productos', 'Un combo lleva al menos dos productos distintos.')
  } else if (f.items.length !== 1) falta('productos', 'Elegí un producto.')
  mal('cantidadItem')

  if (f.tipo === 'CANTIDAD') {
    mal('cantidadMinima')
    const t = f.cantidadMinima.trim()
    if (t === '' || (cantidadMinimaValida(t) && Number(t) < 2)) falta('cantidadMinima', 'Poné cuántas unidades: 2 o más.')
  }
  if (f.tipo !== 'CRUZADA') {
    mal('precio')
    if (f.precio.trim() === '') falta('precio', 'Poné el precio.')
    else if (parsearCentavos(f.precio) === 0) falta('precio', 'El precio de la oferta tiene que ser mayor a $0.')
  } else {
    mal('descuentoPesos')
    mal('descuentoPct')
    const campo = modoDescuento === 'pct' ? 'descuentoPct' : 'descuentoPesos'
    if (f.descuentoPesos.trim() === '' && f.descuentoPct.trim() === '') falta(campo, 'Poné el descuento.')
    else if ((parsearCentavos(f.descuentoPesos) ?? parsearPb(f.descuentoPct)) === 0) falta(campo, 'El descuento tiene que ser mayor a 0.')
  }
  mal('margenMinimo')
  if (f.desde === '') falta('desde', 'Poné desde cuándo.')
  if (f.hasta === '') falta('hasta', 'Poné hasta cuándo.')
  else if (f.desde !== '' && f.hasta < f.desde) falta('hasta', 'Tiene que ser el mismo día que «Desde» o después.')
  return r
}

const NOMBRE_FALTANTE: Record<CampoError, string> = {
  titulo: 'el título',
  productos: 'el producto',
  complemento: 'el producto que se ofrece',
  cantidadItem: 'las cantidades',
  cantidadMinima: 'cuántas unidades',
  precio: 'el precio',
  descuentoPesos: 'el descuento',
  descuentoPct: 'el descuento',
  margenMinimo: 'el margen mínimo',
  desde: 'la fecha «Desde»',
  hasta: 'la fecha «Hasta»',
}

/** Lo que hay que completar para que «¿Conviene?» pueda calcular. */
export function faltaParaSimular(f: FormOferta): string[] {
  return erroresOferta(f, 'pesos').map((e) => (e.campo === 'productos' && f.tipo === 'COMBO' ? 'dos productos distintos' : NOMBRE_FALTANTE[e.campo]))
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

// --- Atajos de «Cuándo» (lienzo 00f4, OfeFichaPanel): Hoy | Este finde | Hasta fin de mes ---

export type AtajoCuando = 'hoy' | 'finde' | 'mes'

export const ATAJOS_CUANDO: readonly { id: AtajoCuando; nombre: string }[] = [
  { id: 'hoy', nombre: 'Hoy' },
  { id: 'finde', nombre: 'Este finde' },
  { id: 'mes', nombre: 'Hasta fin de mes' },
]

/**
 * El día en que termina la oferta con cada atajo, como 'YYYY-MM-DD' (`hoy` también). «Hoy»: hoy; «Este finde»: el domingo
 * que viene (hoy, si es domingo); «Hasta fin de mes»: el último día del mes. Solo aritmética de calendario, sin zona horaria.
 */
export function hastaDeAtajo(atajo: AtajoCuando, hoy: string): string {
  const [a, m, d] = hoy.split('-').map(Number)
  const dia = new Date(Date.UTC(a, m - 1, d))
  if (atajo === 'finde') dia.setUTCDate(dia.getUTCDate() + ((7 - dia.getUTCDay()) % 7))
  else if (atajo === 'mes') return `${a}-${dos(m)}-${dos(new Date(Date.UTC(a, m, 0)).getUTCDate())}`
  return `${dia.getUTCFullYear()}-${dos(dia.getUTCMonth() + 1)}-${dos(dia.getUTCDate())}`
}

/** Avisa una vez por cada cambio de día en Buenos Aires (las ofertas empiezan y terminan a la medianoche); devuelve cómo cortarlo. */
export function alCambiarElDia(avisar: () => void): () => void {
  let dia = hoyBA(new Date())
  const reloj = setInterval(() => {
    const hoy = hoyBA(new Date())
    if (hoy === dia) return
    dia = hoy
    avisar()
  }, 60_000)
  return () => clearInterval(reloj)
}

/** «2026-12-11» → «11/12» (para el renglón de detalle de la ficha). */
export function diaMesDeFecha(fecha: string): string {
  const [, m, d] = fecha.split('-')
  return m && d ? `${d}/${m}` : ''
}

// --- Resumen del panel sin oferta abierta ---

export interface PendienteOferta {
  id: number
  texto: string
}

/** Vigentes ahora (filtro «Activas»). */
/** P-Ofertas: vigentes, programadas, borradores y al final las terminadas; en cada grupo, el orden del backend. */
export function ordenarLista(ofertas: readonly Oferta[], ahora: Date): Oferta[] {
  const lugar = (o: Oferta): number => {
    if (o.estado === 'FINALIZADA' || (o.estado === 'ACTIVA' && vencida(o, ahora))) return 3
    if (o.estado === 'BORRADOR') return 2
    return Date.parse(o.vigenciaDesde) > ahora.getTime() ? 1 : 0
  }
  return [...ofertas].sort((a, b) => lugar(a) - lugar(b))
}

export function vigentes(ofertas: readonly Oferta[], ahora: Date): Oferta[] {
  return filtrar(ofertas, 'activas', [], ahora)
}

/** Cuándo vence una vigente: 'hoy' o 'manana' (día de Buenos Aires), o null. */
export function venceEn(o: Oferta, ahora: Date): 'hoy' | 'manana' | null {
  const fin = diaBA(o.vigenciaHasta)
  const hoy = hoyBA(ahora)
  if (fin === hoy) return 'hoy'
  const [a, m, d] = hoy.split('-').map(Number)
  const s = new Date(Date.UTC(a, m - 1, d + 1))
  return fin === `${s.getUTCFullYear()}-${dos(s.getUTCMonth() + 1)}-${dos(s.getUTCDate())}` ? 'manana' : null
}

export interface ResumenOfertas {
  vigentes: number
  vencenPronto: number
  bajoMargen: number
  pendientes: PendienteOferta[]
  /** Renglones que no entraron en `pendientes`. */
  masPendientes: number
}

/** Todo se cuenta en pantalla sobre la lista entera ya cargada. */
export function resumenOfertas(ofertas: readonly Oferta[], idsBajoMargen: readonly number[], ahora: Date, tope = 6): ResumenOfertas {
  const vig = vigentes(ofertas, ahora)
  const todos: PendienteOferta[] = []
  let vencen = 0
  for (const o of vig) {
    const v = venceEn(o, ahora)
    if (v !== null) vencen++
    if (v === 'hoy') todos.push({ id: o.id, texto: `${o.titulo} vence hoy` })
    else if (v === 'manana') todos.push({ id: o.id, texto: `${o.titulo} vence mañana (${diaMes(o.vigenciaHasta)})` })
  }
  const bajas = vig.filter((o) => idsBajoMargen.includes(o.id))
  for (const o of bajas) todos.push({ id: o.id, texto: `${o.titulo} gana ${textoMargenPb(o.evaluacion.margenPb)}, menos que tu mínimo` })
  for (const o of ofertas) if (o.estado === 'BORRADOR') todos.push({ id: o.id, texto: `${o.titulo} está en borrador, sin activar` })
  return {
    vigentes: vig.length,
    vencenPronto: vencen,
    bajoMargen: idsBajoMargen.length,
    pendientes: todos.slice(0, tope),
    masPendientes: Math.max(0, todos.length - tope),
  }
}

// --- Lista del rediseño (T-CERO-05, lámina P-Ofertas) ---

/** Días de Buenos Aires que faltan para que termine una vigente: 0 = hoy. */
export function diasParaVencer(o: Oferta, ahora: Date): number {
  return Math.round((Date.parse(diaBA(o.vigenciaHasta)) - Date.parse(hoyBA(ahora))) / (24 * HORA_MS))
}

/** «Vencen pronto»: vigente a la que le quedan 3 días o menos. */
export function vencePronto(o: Oferta, ahora: Date): boolean {
  return vigentes([o], ahora).length === 1 && Date.parse(o.vigenciaDesde) <= ahora.getTime() && diasParaVencer(o, ahora) <= 3
}

/** «vence hoy», «vence mañana», «vence en 3 días». */
export function textoVence(dias: number): string {
  if (dias <= 0) return 'vence hoy'
  return dias === 1 ? 'vence mañana' : `vence en ${dias} días`
}

/** U-132: antes de activar una oferta que pierde plata. El importe lo calcula el backend. */
export function preguntaPerdida(e: EvaluacionOferta, tipo: TipoOferta, pesable: boolean): string | null {
  if (e.margenCentavos >= 0) return null
  const porCada = tipo === 'PRECIO' ? (pesable ? ' por kilo' : ' por unidad') : tipo === 'COMBO' ? ' por combo' : tipo === 'CANTIDAD' ? ' por lote' : ''
  return `Con este precio perdés ${formatearPantalla(-e.margenCentavos)}${porCada}.`
}

/**
 * U-132: cuándo se pregunta antes de seguir con una oferta que pierde plata, y con qué palabras. Al activarla y al
 * guardar una que ya está activa (desde ahí se cobra); un borrador se guarda sin preguntar.
 */
export function paradaPorPerdida(destino: 'borrador' | 'activar' | 'guardar', activa: boolean): { titulo: string; verbo: string } | null {
  if (destino === 'activar') return { titulo: '¿Activarla igual?', verbo: 'Activar igual' }
  if (destino === 'guardar' && activa) return { titulo: '¿Guardarla igual?', verbo: 'Guardar igual' }
  return null
}

/** El «●» de la cabecera de la ficha; null si no hay nada para guardar (U-010: una nueva vacía no avisa). */
export function textoSinGuardar(modo: ModoFicha, sucio: boolean): string | null {
  if (!sucio || modo === 'terminada') return null
  return modo === 'nueva' ? 'Sin guardar' : 'Cambios sin guardar'
}
