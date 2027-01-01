// Funciones puras de la pantalla de Ofertas (lista, formulario y simulador). T-PC5-01 tandas 1 y 2.
// HU-11, RF-14, RF-85, RN-25, CP-58, CP-60. Importes en centavos enteros y porcentajes en puntos básicos
// (sin float, RNF-12); el formato de dinero sale de `dinero.formatearPantalla`. Las fechas se muestran y se
// arman en hora de Buenos Aires (UTC−3 fijo).
import { centavosAEntrada, formatearConMenos, formatearPantalla,parsearCentavos, parsearGramosEnteros, porcentajeSinCeros, precioElKilo } from './dinero'
import type { Apagada, CuerpoOferta, EvaluacionOferta, GrupoOferta, Oferta, Participantes, TipoOferta } from './ofertasApi'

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

/**
 * F-045: la oferta que ya quedó creada cuando se perdió la respuesta del alta. No alcanza con el título y el tipo:
 * tiene que tener los mismos productos y las mismas fechas, o el reintento pisaba otra.
 */
export function altaYaGuardada(lista: readonly Oferta[], enviado: CuerpoOferta, ahora: Date): Oferta | undefined {
  const c = enviado as unknown as { titulo: string; tipo: TipoOferta; vigencia_desde: string; vigencia_hasta: string; grupo_precio_id?: number; categoria_id?: number; monto_minimo_centavos?: number; descuento_pb?: number; items?: { producto_id: number }[] }
  const pedidos = (c.items ?? []).map((i) => i.producto_id)
  return lista.find((o) => {
    if (o.titulo !== c.titulo || o.tipo !== c.tipo || yaTermino(o, ahora)) return false
    if (diaBA(o.vigenciaDesde) !== diaBA(c.vigencia_desde) || diaBA(o.vigenciaHasta) !== diaBA(c.vigencia_hasta)) return false
    if (c.tipo === 'CATEGORIA') return o.categoria?.id === c.categoria_id
    if (c.tipo === 'MONTO') return o.montoMinimoCentavos === c.monto_minimo_centavos && o.descuentoPb === c.descuento_pb
    const suyos = new Set(o.items.map((i) => i.productoId))
    // La de un grupo vuelve con todos sus productos; el alta manda uno.
    if (c.grupo_precio_id !== undefined) return o.grupo?.id === c.grupo_precio_id
    return o.items.length === pedidos.length && pedidos.every((id) => suyos.has(id))
  })
}

export const ESTADO_APAGADA = 'Apagada sola: bajo el costo'

/** «Subió el costo a $1.700», «Quedó por debajo del costo de todo junto ($2.150)» (RN-25). */
export function motivoApagada(a: Apagada): string {
  const producto = a.productoNombre
  let de = ''
  if (producto === null) de = ' de todo junto'
  else if (a.porKilo) de = a.grupo ? ` del kilo de ${producto}` : ' del kilo'
  else if (a.grupo) de = ` de ${producto}`
  const costo = formatearPantalla(a.costoCentavos)
  return a.motivo === 'SUBIO_COSTO' ? `Subió el costo${de} a ${costo}` : `Quedó por debajo del costo${de} (${costo})`
}

/** El segundo renglón del aviso «Sacá el cartel de…», igual en Ofertas y en Hoy. */
export function detalleApagada(a: Apagada): string {
  return `${motivoApagada(a)}: se apagó sola y la caja cobra el precio normal.`
}

export const ESTADO_SIN_PRODUCTOS = 'Sin productos'

/** La oferta después de «Sumarlo»: la ruta devuelve los participantes; las cuentas del estado salen de ellos. */
export function conParticipantes(o: Oferta, p: Participantes): Oferta {
  return { ...o, participantes: p, participan: p.participan, salidos: p.afuera.filter((a) => a.salioEn !== null).length }
}

/** Por categoría o por monto: no tiene productos propios, participan los que conservan el margen (RN-31). */
export const porParticipantes = (tipo: TipoOferta): boolean => tipo === 'CATEGORIA' || tipo === 'MONTO'

/** RN-31: activa por categoría o por monto en la que hoy no participa ningún producto: la caja cobra el precio normal. */
export function sinProductos(o: Pick<Oferta, 'tipo' | 'estado' | 'participan' | 'participantes'>): boolean {
  return porParticipantes(o.tipo) && o.estado === 'ACTIVA' && (o.participan ?? o.participantes?.participan) === 0
}

export function estadoVisible(o: Oferta, ahora: Date): string {
  if (o.estado === 'FINALIZADA') return 'Terminada'
  if (o.estado === 'BORRADOR') return 'Borrador'
  if (vencida(o, ahora)) return 'Vencida'
  if (o.apagada) return ESTADO_APAGADA
  if (sinProductos(o)) return ESTADO_SIN_PRODUCTOS
  const salidos = o.salidos ?? 0
  if (salidos > 0) return salidos === 1 ? 'Salió 1 producto' : `Salieron ${salidos} productos`
  if (Date.parse(o.vigenciaDesde) > ahora.getTime()) return `Empieza el ${diaMes(o.vigenciaDesde)}`
  return '✓ Vigente'
}

export const TEXTO_TIPO: Record<TipoOferta, string> = {
  PRECIO: 'Precio',
  CANTIDAD: 'Por cantidad',
  ESCALERA: 'Escalera',
  COMBO: 'Combo',
  CRUZADA: 'Venta cruzada',
  CATEGORIA: 'Por categoría',
  MONTO: 'Por monto',
}

/** Columna «Vendido» de la lista: la de monto cuenta tickets (`vendido_milesimas` / 1000). */
export function textoVendidoLista(o: Oferta): string {
  if (o.estado === 'BORRADOR' || o.vendidoMilesimas === undefined) return '—'
  if (o.tipo === 'MONTO') {
    const n = Math.floor(o.vendidoMilesimas / 1000)
    return `${textoCantidadCorta(o.vendidoMilesimas)} ${n === 1 ? 'ticket' : 'tickets'}`
  }
  const pesable = o.items[0]?.tipoProducto === 'PESABLE'
  return `${textoCantidadCorta(o.vendidoMilesimas, pesable)}${pesable ? '' : ' u.'}`
}

/** Oferta de precio de un producto por peso: el precio es por kilo (propuesta 0130). */
export function esPorKilo(o: { tipo: TipoOferta; items: readonly { tipoProducto: 'NORMAL' | 'PESABLE' }[] }): boolean {
  return o.tipo === 'PRECIO' && o.items[0]?.tipoProducto === 'PESABLE'
}

/** «$1.900 el kilo» en la lista de ofertas; null si no es por kilo o el título ya lo dice. */
export function textoPrecioKilo(o: Pick<Oferta, 'tipo' | 'items' | 'precioCentavos' | 'titulo'>): string | null {
  if (!esPorKilo(o) || o.precioCentavos === null) return null
  const t = precioElKilo(o.precioCentavos)
  return o.titulo.includes(t) ? null : t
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
  if (!o.apagada && idsAlerta.includes(o.id)) return 'bajo-piso'
  if (porParticipantes(o.tipo)) return null
  return o.evaluacion.costoEstimado ? 'costo-estimado' : null
}

export function filtrar(ofertas: readonly Oferta[], chip: ChipOfertas, idsAlerta: readonly number[], ahora: Date): Oferta[] {
  switch (chip) {
    case 'todas':
      return [...ofertas]
    case 'activas':
      return ofertas.filter((o) => o.estado === 'ACTIVA' && !vencida(o, ahora) && !o.apagada && !sinProductos(o))
    case 'borradores':
      return ofertas.filter((o) => o.estado === 'BORRADOR')
    case 'terminadas':
      return ofertas.filter((o) => yaTermino(o, ahora))
    case 'bajo-piso':
      return ofertas.filter((o) => !o.apagada && idsAlerta.includes(o.id))
  }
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

// --- Formulario ---

export interface ItemForm {
  productoId: number
  tipoProducto: 'NORMAL' | 'PESABLE'
  /** Texto del campo: unidades enteras (o gramos enteros si es pesable). */
  cantidad: string
  rol: string
  nombre?: string
}

/** Un escalón como se escribe en la ficha. */
export interface EscalonForm {
  cantidad: string
  precio: string
}

export interface FormOferta {
  titulo: string
  tipo: TipoOferta
  cantidadMinima: string
  precio: string
  descuentoPesos: string
  descuentoPct: string
  /** Solo en una escalera (RF-14). */
  escalones: EscalonForm[]
  margenMinimo: string
  /** Días que rige (1 = lunes); sin el campo, todos. */
  diasSemana?: number[]
  /** 'YYYY-MM-DD' en Buenos Aires. */
  desde: string
  hasta: string
  items: ItemForm[]
  /** Solo en una oferta por categoría (RF-14); el porcentaje va en `descuentoPct`. */
  categoriaId: number | null
  /** Solo en una oferta por monto: desde qué importe vale; el porcentaje va en `descuentoPct`. */
  montoMinimo: string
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
    escalones: [],
    margenMinimo: margenPb === null ? '' : porcentajeSinCeros(margenPb),
    desde: hoy,
    hasta: '',
    items: [],
    categoriaId: null,
    montoMinimo: '',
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
    descuentoPct: o.descuentoPb === null ? '' : porcentajeSinCeros(o.descuentoPb),
    escalones: (o.escalones ?? []).map((e) => ({ cantidad: String(e.cantidadDesde), precio: centavosAEntrada(e.precioCentavos) })),
    margenMinimo: porcentajeSinCeros(o.margenMinimoPb),
    ...(o.diasSemana?.length ? { diasSemana: [...o.diasSemana] } : {}),
    desde,
    hasta,
    ...(o.grupo ? { grupo: o.grupo } : {}),
    categoriaId: o.categoria?.id ?? null,
    montoMinimo: o.montoMinimoCentavos === undefined || o.montoMinimoCentavos === null ? '' : centavosAEntrada(o.montoMinimoCentavos),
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
  return `Todo el grupo${g.nombre === '' ? '' : ` ${g.nombre}`} (${cuantos})${tipo === 'CANTIDAD' || tipo === 'ESCALERA' ? ', se pueden mezclar' : ''}`
}

/** Unidades enteras (≥ 1) o gramos enteros del campo → milésimas; null si no sirve. */
export function milesimasDe(i: ItemForm): number | null {
  const n = parsearGramosEnteros(i.cantidad)
  if (n === null) return null
  return i.tipoProducto === 'PESABLE' ? n : n * 1000
}

// --- Escalera (RF-14, RN-31, T-NUE-158) ---

export type CampoEscalon = 'cantidad_desde' | 'precio_centavos'
/** Los mismos campos y textos que contesta el backend; `escalon` null = de toda la tabla. */
export interface ErrorEscalon {
  escalon: number | null
  campo: CampoEscalon | null
  mensaje: string
}

export const MAX_ESCALONES = 3
export const MENSAJE_ESCALERA_PESABLE = 'Los productos por peso no van en una escalera.'

/** Unidades enteras de un escalón; null si no se entiende. */
export function cantidadEscalon(t: string): number | null {
  return /^\s*\d{1,9}\s*$/.test(t) ? Number(t) : null
}

/** A lo sumo un error por celda. `normal` null: todavía no se sabe el precio normal (o ya no se puede cambiar). */
export function erroresEscalones(escalones: readonly EscalonForm[], normal: number | null): ErrorEscalon[] {
  if (escalones.length === 0) return [{ escalon: null, campo: null, mensaje: 'Agregá al menos un escalón.' }]
  const r: ErrorEscalon[] = []
  if (escalones.length > MAX_ESCALONES) r.push({ escalon: null, campo: null, mensaje: `Hasta ${MAX_ESCALONES} escalones.` })
  let antes: number | null = null
  let precioAntes: number | null = null
  escalones.forEach((e, i) => {
    const n = cantidadEscalon(e.cantidad)
    let mal: string | null = null
    if (n === null || n < 2) mal = 'Cada escalón va desde 2 unidades.'
    else if (n > 100_000) mal = 'Esa cantidad es demasiado grande.'
    else if (antes !== null && n <= antes) mal = 'Cada escalón tiene que pedir más unidades que el anterior.'
    if (mal !== null) r.push({ escalon: i, campo: 'cantidad_desde', mensaje: mal })
    if (n !== null && n >= 2) antes = n

    const p = parsearCentavos(e.precio)
    let malPrecio: string | null = null
    if (e.precio.trim() === '') malPrecio = 'Poné el precio.'
    else if (p === null) malPrecio = 'Revisá el precio: hasta 2 decimales.'
    else if (p <= 0) malPrecio = 'El precio de la oferta tiene que ser mayor a $0.'
    else if (normal !== null && p >= normal) malPrecio = `El precio de cada escalón tiene que ser menor al normal (${formatearPantalla(normal)}).`
    else if (precioAntes !== null && p >= precioAntes) malPrecio = 'Cada escalón tiene que ser más barato que el anterior.'
    if (malPrecio !== null) r.push({ escalon: i, campo: 'precio_centavos', mensaje: malPrecio })
    if (p !== null && p > 0) precioAntes = p
  })
  return r
}

/** «o más» va solo en el último. */
export function rotuloEscalon(cantidadDesde: number, ultimo: boolean): string {
  return ultimo ? `${cantidadDesde} o más` : String(cantidadDesde)
}

/** 43 → «4,3 veces más», 50 → «5 veces más». */
export function textoVeces(decimas: number | null): string {
  if (decimas === null) return '—'
  return `${Math.floor(decimas / 10)}${decimas % 10 === 0 ? '' : `,${decimas % 10}`} veces más`
}

/** Porcentaje a un decimal, siempre hacia abajo: nunca muestra más margen del que hay. */
const pbTruncado = (pb: number): string => textoMargenPb(Math.floor(pb / 10) * 10)

/** «$110 · 7,9 %». */
export function textoGanasEscalon(margenCentavos: number, margenPb: number | null): string {
  return margenPb === null ? formatearConMenos(margenCentavos) : `${formatearConMenos(margenCentavos)} · ${pbTruncado(margenPb)}`
}

/** «Ganás» de la lista: en una escalera, el del escalón que menos deja. */
export function textoGanaLista(o: Oferta): string {
  // Por categoría, el del producto que menos deja; sin ninguno, raya.
  if (porParticipantes(o.tipo)) return (o.participan ?? o.participantes?.participan) === 0 || o.evaluacion.margenPb === null ? '—' : pbTruncado(o.evaluacion.margenPb)
  if (o.tipo !== 'ESCALERA') return textoMargenPb(o.evaluacion.margenPb)
  const todos = (o.evaluacion.escalones ?? []).flatMap((e) => (e.margenPb === null ? [] : [e.margenPb]))
  const pb = todos.length > 0 ? Math.min(...todos) : o.evaluacion.margenPb
  return pb === null ? '—' : pbTruncado(pb)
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
  if (f.tipo === 'ESCALERA' || porParticipantes(f.tipo)) {
    // Los escalones se miran aparte (`erroresEscalones`) y el descuento de categoría o monto, en `erroresOferta`.
  } else if (f.tipo !== 'CRUZADA') {
    if (lleno(f.precio) && parsearCentavos(f.precio) === null) r.push({ campo: 'precio', mensaje: 'Revisá el precio: hasta 2 decimales.' })
  } else {
    if (lleno(f.descuentoPesos) && parsearCentavos(f.descuentoPesos) === null) r.push({ campo: 'descuentoPesos', mensaje: 'Revisá el descuento en $: hasta 2 decimales.' })
    if (lleno(f.descuentoPct) && parsearPb(f.descuentoPct) === null) r.push({ campo: 'descuentoPct', mensaje: 'Revisá el descuento en %: hasta 2 decimales.' })
  }
  if (lleno(f.margenMinimo) && parsearPb(f.margenMinimo) === null) r.push({ campo: 'margenMinimo', mensaje: 'Revisá el margen mínimo: hasta 2 decimales.' })
  const unAlaVez = f.tipo === 'PRECIO' || f.tipo === 'CANTIDAD' || f.tipo === 'ESCALERA'
  if (!unAlaVez && f.items.some((i) => milesimasDe(i) === null)) r.push({ campo: 'cantidadItem', mensaje: 'Revisá las cantidades: enteras y de 1 en adelante.' })
  return r
}

export function cuerpoOferta(f: FormOferta): Record<string, unknown> {
  const o = f.original
  const fechas = {
    vigencia_desde: o !== null && o.desde === f.desde ? o.vigenciaDesde : inicioDiaBA(f.desde),
    vigencia_hasta: o !== null && o.hasta === f.hasta ? o.vigenciaHasta : finDiaBA(f.hasta),
  }
  if (porParticipantes(f.tipo)) return cuerpoSinProductos(f, fechas)
  const unAlaVez = f.tipo === 'PRECIO' || f.tipo === 'CANTIDAD' || f.tipo === 'ESCALERA'
  const items = f.items.map((i) => ({
    producto_id: i.productoId,
    // PRECIO y CANTIDAD llevan un ítem de 1 unidad; la cantidad de CANTIDAD es `cantidad_minima`.
    cantidad_milesimas: unAlaVez ? 1000 : (milesimasDe(i) ?? 0),
    rol: f.tipo === 'COMBO' || unAlaVez ? 'ITEM' : i.rol,
  }))
  const cuerpo: Record<string, unknown> = { titulo: f.titulo.trim(), tipo: f.tipo, ...fechas, items }
  if (unAlaVez && f.grupo) cuerpo.grupo_precio_id = f.grupo.id
  if (f.tipo === 'CANTIDAD') {
    const n = /^\s*\d{1,6}\s*$/.test(f.cantidadMinima) ? Number(f.cantidadMinima) : null
    if (n !== null) cuerpo.cantidad_minima = n
  }
  if (f.tipo === 'ESCALERA') {
    // Lo que no se entiende va en 0: no se envía (lo frena `erroresOferta`), pero cuenta como cambio.
    cuerpo.escalones = f.escalones.map((e) => ({ cantidad_desde: cantidadEscalon(e.cantidad) ?? 0, precio_centavos: parsearCentavos(e.precio) ?? 0 }))
  } else if (f.tipo !== 'CRUZADA') {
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

/** Sin productos, precios ni grupo: la categoría o el importe, y el porcentaje (T-NUE-159 y 160). */
function cuerpoSinProductos(f: FormOferta, fechas: { vigencia_desde: string; vigencia_hasta: string }): Record<string, unknown> {
  const cuerpo: Record<string, unknown> = { titulo: f.titulo.trim(), tipo: f.tipo, ...fechas }
  if (f.tipo === 'CATEGORIA' && f.categoriaId !== null) cuerpo.categoria_id = f.categoriaId
  // Lo que no se entiende va en 0: no se envía (lo frena `erroresOferta`), pero cuenta como cambio.
  if (f.tipo === 'MONTO' && f.montoMinimo.trim() !== '') cuerpo.monto_minimo_centavos = parsearCentavos(f.montoMinimo) ?? 0
  if (f.descuentoPct.trim() !== '') cuerpo.descuento_pb = parsearPb(f.descuentoPct) ?? 0
  const margen = parsearPb(f.margenMinimo)
  if (margen !== null) cuerpo.margen_minimo_pb = margen
  if (f.diasSemana?.length) cuerpo.dias_semana = [...f.diasSemana]
  return cuerpo
}

export const MENSAJE_SIN_CATEGORIA = 'Elegí una categoría.'
export const MENSAJE_DESCUENTO_CATEGORIA = 'El descuento va de 0,01 % a 99,99 %.'

/** El porcentaje de la categoría en pb, solo si está entre 0,01 % y 99,99 %. */
export function descuentoCategoria(texto: string): number | null {
  const pb = parsearPb(texto)
  return pb !== null && pb >= 1 && pb <= 9999 ? pb : null
}

export const MENSAJE_FALTA_MONTO = 'Escribí desde qué importe vale.'

/** El importe de una oferta por monto en centavos, solo si es mayor a cero. */
export function montoMinimoDe(texto: string): number | null {
  const c = parsearCentavos(texto)
  return c !== null && c > 0 ? c : null
}

/** RF-14: «5 % llevando $30.000 o más»; vacío hasta tener importe y descuento. */
export function tituloMonto(f: Pick<FormOferta, 'montoMinimo' | 'descuentoPct'>): string {
  const monto = montoMinimoDe(f.montoMinimo)
  const pb = descuentoCategoria(f.descuentoPct)
  return monto === null || pb === null ? '' : `${porcentajeSinCeros(pb)} % llevando ${formatearPantalla(monto)} o más`
}

export function listoParaSimular(f: FormOferta): boolean {
  if (f.titulo.trim() === '' || f.desde === '' || f.hasta === '') return false
  if (f.tipo === 'CATEGORIA') return f.categoriaId !== null && descuentoCategoria(f.descuentoPct) !== null && camposInvalidos(f).length === 0
  if (f.tipo === 'MONTO') return montoMinimoDe(f.montoMinimo) !== null && descuentoCategoria(f.descuentoPct) !== null && camposInvalidos(f).length === 0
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
    case 'ESCALERA':
      return f.items.length === 1 && erroresEscalones(f.escalones, null).length === 0
    case 'COMBO':
      return f.items.length >= 2 && (parsearCentavos(f.precio) ?? 0) > 0
    case 'CRUZADA':
      return por('DISPARADOR') >= 1 && por('COMPLEMENTO') >= 1 && ((parsearCentavos(f.descuentoPesos) ?? 0) > 0 || (parsearPb(f.descuentoPct) ?? 0) > 0)
  }
}

export type CampoError = CampoForm | 'montoMinimo' | 'categoria' |'escalones' | 'titulo' | 'productos' | 'complemento' | 'desde' | 'hasta'
export interface ErrorCampo {
  campo: CampoError
  mensaje: string
}

/** Todo lo que falta o está mal para guardar, junto y en el orden de la ficha. `modoDescuento`: el campo que se ve en una venta cruzada. */
export function erroresOferta(f: FormOferta, modoDescuento: 'pesos' | 'pct', normalEscalera: number | null = null): ErrorCampo[] {
  const malos = camposInvalidos(f)
  const r: ErrorCampo[] = []
  const falta = (campo: CampoError, mensaje: string) => r.push({ campo, mensaje })
  const mal = (campo: CampoForm) => r.push(...malos.filter((x) => x.campo === campo))
  const por = (rol: string) => f.items.filter((i) => i.rol === rol).length

  // Por monto el título se completa solo: sin importe y descuento no se pide.
  if (f.titulo.trim() === '' && (f.tipo !== 'MONTO' || tituloMonto(f) !== '')) falta('titulo', 'Poné un título.')
  if (f.tipo === 'MONTO') {
    if (montoMinimoDe(f.montoMinimo) === null) falta('montoMinimo', MENSAJE_FALTA_MONTO)
    if (descuentoCategoria(f.descuentoPct) === null) falta('descuentoPct', MENSAJE_DESCUENTO_CATEGORIA)
  } else if (f.tipo === 'CATEGORIA') {
    if (f.categoriaId === null) falta('categoria', MENSAJE_SIN_CATEGORIA)
    if (descuentoCategoria(f.descuentoPct) === null) falta('descuentoPct', MENSAJE_DESCUENTO_CATEGORIA)
  } else if (f.tipo === 'CRUZADA') {
    if (por('DISPARADOR') === 0) falta('productos', 'Elegí el producto que lleva.')
    if (por('COMPLEMENTO') === 0) falta('complemento', 'Elegí el producto que se le ofrece.')
  } else if (f.tipo === 'COMBO') {
    if (new Set(f.items.map((i) => i.productoId)).size < 2) falta('productos', 'Un combo lleva al menos dos productos distintos.')
  } else if (f.items.length !== 1) falta('productos', 'Elegí un producto.')
  else if (f.tipo === 'ESCALERA' && f.items[0].tipoProducto === 'PESABLE') falta('productos', MENSAJE_ESCALERA_PESABLE)
  mal('cantidadItem')

  if (f.tipo === 'CANTIDAD') {
    mal('cantidadMinima')
    const t = f.cantidadMinima.trim()
    if (t === '' || (cantidadMinimaValida(t) && Number(t) < 2)) falta('cantidadMinima', 'Poné cuántas unidades: 2 o más.')
  }
  if (porParticipantes(f.tipo)) {
    // Sin precio: ya se miró arriba.
  } else if (f.tipo === 'ESCALERA') {
    for (const e of erroresEscalones(f.escalones, normalEscalera)) falta('escalones', e.mensaje)
  } else if (f.tipo !== 'CRUZADA') {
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
  montoMinimo: 'el importe',
  categoria: 'la categoría',
  productos: 'el producto',
  complemento: 'el producto que se ofrece',
  cantidadItem: 'las cantidades',
  cantidadMinima: 'cuántas unidades',
  escalones: 'los escalones',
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
export const forzadoEditar = (_f: Forzado): Forzado => ({ mensaje: null, pendiente: false })

/** El pedido con PIN se arma siempre del formulario vigente. */
export function cuerpoForzado(f: FormOferta, pin: string): Record<string, unknown> {
  return { ...cuerpoOferta(f), forzar_bajo_piso: true, pin }
}

// --- Atajos de «Cuándo» (lienzo 00f4, OfeFichaPanel): Hoy | Este finde | Hasta fin de mes ---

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
  const porCada = tipo === 'PRECIO' ? (pesable ? ' por kilo' : ' por unidad') : tipo === 'ESCALERA' ? ' por unidad' : tipo === 'COMBO' ? ' por combo' : tipo === 'CANTIDAD' ? ' por lote' : ''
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

/** «La armó Marta» en un borrador que no armó quien mira (el Dueño), para revisarlo antes de activarlo (CP-126). */
export function textoArmadaPor(o: { estado: string; armadaPor?: string }, yo: string | undefined): string | null {
  return o.estado === 'BORRADOR' && o.armadaPor !== undefined && o.armadaPor !== yo ? `La armó ${o.armadaPor}` : null
}
