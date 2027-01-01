// Textos y cuentas de pantalla del sorteo con cupones (RF-100, RN-32, RN-21, RN-30, CP-138 a CP-142). Láminas
// P-Sorteo*. Puro, sin DOM: «hoy» llega siempre como «AAAA-MM-DD» y las horas se muestran en Buenos Aires. Los
// importes y el costo los calcula el backend; acá solo se muestran.
import { ErrorApi } from './api'
import { centavosAEntrada, formatearCantidadEntera, formatearPantalla, parsearCentavos } from './dinero'
import { diaMesDeFecha, fechaCorta, fechaDM2, fechaDMHora, horaAR } from './fechaAR'
import type { Anterior, Cupon, FichaSorteo, FilaSorteo, Situacion, SorteoEnMarcha } from './sorteosApi'
import type { RolGestion } from './gestion'

export const LISTA_VACIA = 'Todavía no armaste ningún sorteo.'
export const LISTA_VACIA_AYUDA = 'Empezá con «Sorteo nuevo».'
export const ERROR_LISTA = 'No se pudieron cargar los sorteos.'
export const ERROR_SORTEO = 'No se pudo cargar el sorteo.'
export const SORTEO_NO_EXISTE = 'Ese sorteo no existe.'
export const ERROR_CUPONES = 'No se pudieron cargar los cupones.'
export const SIN_SORTEO = 'No hay un sorteo en marcha.'
export const SIN_NUMEROS = 'Todavía no se entregó ningún número.'
export const SIN_RESULTADOS_CUPONES = 'Ningún cupón con ese número o ticket.'
const NO_HAY_NUMEROS = 'No hay números para sortear.'

/** «0147». */
export const numeroCupon = (n: number): string => String(n).padStart(4, '0')
/** «004871». */
export const numeroDeTicket = (n: number): string => String(n).padStart(6, '0')

// --- Estado ---

export interface EstadoSorteo {
  texto: string
  /** Los tonos e íconos de `Estado.svelte` que usa el sorteo. */
  tono: 'listo' | 'apagado' | 'info'
  icono?: 'reloj'
}

const ESTADOS: Record<Situacion, EstadoSorteo> = {
  BORRADOR: { texto: 'Borrador', tono: 'info' },
  PROGRAMADO: { texto: 'Programado', tono: 'apagado', icono: 'reloj' },
  EN_MARCHA: { texto: 'En marcha', tono: 'listo' },
  LISTO_PARA_SORTEAR: { texto: 'Listo para sortear', tono: 'info' },
  SUSPENDIDO: { texto: 'Suspendido', tono: 'apagado' },
  SORTEADO: { texto: 'Sorteado · sin retirar', tono: 'apagado', icono: 'reloj' },
  RETIRADO: { texto: 'Premio retirado', tono: 'listo' },
}
export const estadoDeSorteo = (s: Situacion): EstadoSorteo => ESTADOS[s]

// --- Lista ---

export const FILTROS_SORTEO: readonly string[] = ['Todos', 'En marcha', 'Borradores', 'Terminados']

const DEL_FILTRO: Record<string, readonly Situacion[]> = {
  'En marcha': ['PROGRAMADO', 'EN_MARCHA', 'LISTO_PARA_SORTEAR'],
  Borradores: ['BORRADOR'],
  Terminados: ['SORTEADO', 'RETIRADO'],
}

const sinTildes = (t: string): string => t.normalize('NFD').replace(/\p{Diacritic}/gu, '').toLowerCase().trim()

export function filtrarSorteos(filas: readonly FilaSorteo[], filtro: string, busqueda: string): FilaSorteo[] {
  const q = sinTildes(busqueda)
  const situaciones = DEL_FILTRO[filtro]
  return filas.filter((f) => (situaciones === undefined || situaciones.includes(f.situacion)) && (q === '' || sinTildes(f.nombre).includes(q)))
}

export function filaLista(f: FilaSorteo): {
  nombre: string
  estado: EstadoSorteo
  compras: string
  seSortea: string
  numeros: string
  premio: string
  ganador: string
} {
  return {
    nombre: f.nombre,
    estado: estadoDeSorteo(f.situacion),
    compras: f.desde !== null && f.hasta !== null ? `${diaMesDeFecha(f.desde)} al ${diaMesDeFecha(f.hasta)}` : 'sin fechas',
    seSortea: f.fechaSorteo === null ? '—' : diaMesDeFecha(f.fechaSorteo),
    numeros: f.situacion === 'BORRADOR' ? '—' : String(f.enJuego),
    premio: f.premioCentavos === 0 ? '—' : formatearPantalla(f.premioCentavos),
    ganador: f.ganador === null ? '—' : numeroCupon(f.ganador),
  }
}

/** Días de calendario entre dos fechas «AAAA-MM-DD». */
function diasEntre(desde: string, hasta: string): number {
  const dia = (f: string) => Date.UTC(Number(f.slice(0, 4)), Number(f.slice(5, 7)) - 1, Number(f.slice(8, 10)))
  return Math.round((dia(hasta) - dia(desde)) / 86_400_000)
}

export function tarjetasLista(filas: readonly FilaSorteo[], hoy: string): { rotulo: string; valor: string; nota?: string }[] {
  const f = filas.find((x) => x.situacion === 'EN_MARCHA')
  if (f === undefined || f.fechaSorteo === null) return []
  const dias = diasEntre(hoy, f.fechaSorteo)
  const nota = dias <= 0 ? 'hoy' : dias === 1 ? 'mañana' : `en ${dias} días`
  return [
    { rotulo: 'Números en juego', valor: String(f.enJuego) },
    { rotulo: 'Se sortea', valor: diaMesDeFecha(f.fechaSorteo), nota },
    { rotulo: 'El premio te cuesta', valor: formatearPantalla(f.premioCentavos) },
  ]
}

// --- Rutas y pestañas ---

export function hrefSorteos(destino?: 'nuevo' | number): string {
  return destino === undefined ? '#/ofertas/sorteos' : `#/ofertas/sorteos/${destino}`
}

export function pestanasOfertasPara(rol: RolGestion): { id: 'ofertas' | 'sorteos' | 'combos'; nombre: string; href: string; testid: string }[] {
  // El Cajero entra por «Ofertas»: ahí está su única pestaña (así «Esc» lo lleva a la caja).
  if (rol === 'CAJERO') return [{ id: 'sorteos', nombre: 'Sorteos', href: '#/ofertas', testid: 'sorteos-pestana' }]
  return [
    { id: 'ofertas', nombre: 'Ofertas', href: '#/ofertas', testid: 'ofertas-pestana' },
    { id: 'sorteos', nombre: 'Sorteos', href: hrefSorteos(), testid: 'sorteos-pestana' },
    { id: 'combos', nombre: 'Ideas: se llevan juntos', href: '#/ofertas/combos', testid: 'ofertas-combos' },
  ]
}

// --- Formulario ---

export interface ProductoForm {
  productoId: number
  nombre: string
  /** Unidades (o kilos, en un pesable). */
  cantidad: number
  costoCentavos: number | null
}

export interface FormSorteo {
  nombre: string
  premio: ProductoForm[]
  desde: string
  hasta: string
  fechaSorteo: string
  plazoDias: string
  /** En pesos, como se escribe. */
  montoPorNumero: string
  tope: string
  enlace: string
}

export type CampoSorteo = 'nombre' | 'premio' | 'desde' | 'hasta' | 'fechaSorteo' | 'plazoDias' | 'montoPorNumero' | 'tope' | 'enlace'

export function formNuevo(): FormSorteo {
  return { nombre: '', premio: [], desde: '', hasta: '', fechaSorteo: '', plazoDias: '', montoPorNumero: '', tope: '', enlace: '' }
}

export function formDesdeSorteo(f: FichaSorteo): FormSorteo {
  return {
    nombre: f.nombre,
    premio: f.premio.map((p) => ({ productoId: p.productoId, nombre: p.nombre, cantidad: p.cantidadMilesimas / 1000, costoCentavos: p.costoCentavos })),
    desde: f.desde ?? '',
    hasta: f.hasta ?? '',
    fechaSorteo: f.fechaSorteo ?? '',
    plazoDias: f.plazoDias === null ? '' : String(f.plazoDias),
    montoPorNumero: f.montoPorNumeroCentavos === null ? '' : centavosAEntrada(f.montoPorNumeroCentavos),
    tope: f.tope === null ? '' : String(f.tope),
    enlace: f.enlace ?? '',
  }
}

/** Entero mayor que cero, o null. */
export function enteroPositivo(t: string): number | null {
  const limpio = t.trim()
  if (!/^\d{1,6}$/.test(limpio)) return null
  const n = Number(limpio)
  return n > 0 ? n : null
}

const ENLACE = /^https:\/\/(chat\.whatsapp\.com|whatsapp\.com\/channel)\/[A-Za-z0-9_-]+$/
const LARGO_ENLACE = 120

function enlaceValido(t: string): boolean {
  const limpio = t.trim().split(/[?#]/)[0]
  return limpio.length <= LARGO_ENLACE && ENLACE.test(limpio)
}

export const PRODUCTO_SIN_COSTO = 'Ese producto no tiene costo cargado.'

export function erroresSorteo(form: FormSorteo, activar: boolean): Partial<Record<CampoSorteo, string>> {
  const e: Partial<Record<CampoSorteo, string>> = {}
  if (form.nombre.trim() === '') e.nombre = 'Escribí el nombre.'
  if (!activar) return e
  if (form.premio.length === 0) e.premio = 'Sumá al menos un producto al premio.'
  else if (form.premio.some((p) => p.costoCentavos === null || p.costoCentavos <= 0)) e.premio = PRODUCTO_SIN_COSTO
  const vacia = (['desde', 'hasta', 'fechaSorteo'] as const).find((c) => form[c] === '')
  if (vacia !== undefined) e[vacia] = 'Completá las fechas.'
  else {
    if (form.hasta < form.desde) e.hasta = 'El último día va después del primero.'
    if (form.fechaSorteo <= form.hasta) e.fechaSorteo = 'El sorteo va después del último día de compras.'
  }
  if (enteroPositivo(form.plazoDias) === null) e.plazoDias = 'Poné un número mayor que cero.'
  if ((parsearCentavos(form.montoPorNumero) ?? 0) === 0) e.montoPorNumero = 'Poné un monto mayor que cero.'
  if (enteroPositivo(form.tope) === null) e.tope = 'Poné un número mayor que cero.'
  if (form.enlace.trim() !== '' && !enlaceValido(form.enlace)) {
    e.enlace = 'El enlace tiene que empezar con https://chat.whatsapp.com/ o https://whatsapp.com/channel/.'
  }
  return e
}

const CAMPOS_API: Record<string, CampoSorteo> = {
  nombre: 'nombre',
  premio: 'premio',
  desde: 'desde',
  hasta: 'hasta',
  fecha_sorteo: 'fechaSorteo',
  plazo_dias: 'plazoDias',
  monto_por_numero_centavos: 'montoPorNumero',
  tope: 'tope',
  enlace: 'enlace',
}

/** Debajo de qué campo va el error del servidor; `arriba` si no es de ninguno. */
export function campoDeError(e: unknown): CampoSorteo | 'arriba' {
  const campo = e instanceof ErrorApi ? e.detalle.campo : undefined
  return (typeof campo === 'string' ? CAMPOS_API[campo] : undefined) ?? 'arriba'
}

export function premioDelCuerpo(form: FormSorteo): { producto_id: number; cantidad_milesimas: number }[] {
  return form.premio.map((p) => ({ producto_id: p.productoId, cantidad_milesimas: Math.round(p.cantidad * 1000) }))
}

export function cuerpoSorteo(
  form: FormSorteo,
  { activar, pin, claveSolicitud }: { activar: boolean; pin: string; claveSolicitud?: string },
): Record<string, unknown> {
  return {
    nombre: form.nombre.trim(),
    premio: premioDelCuerpo(form),
    desde: form.desde || null,
    hasta: form.hasta || null,
    fecha_sorteo: form.fechaSorteo || null,
    plazo_dias: enteroPositivo(form.plazoDias),
    monto_por_numero_centavos: parsearCentavos(form.montoPorNumero) || null,
    tope: enteroPositivo(form.tope),
    enlace: form.enlace.trim() || null,
    activar,
    pin,
    ...(claveSolicitud === undefined ? {} : { clave_solicitud: claveSolicitud }),
  }
}

/** Con números entregados (aunque estén anulados) solo cambian el nombre y el enlace. */
export function soloNombreYEnlace(f: FichaSorteo | null): boolean {
  return f !== null && f.enJuego + f.anulados > 0
}

export function bloqueCosto(c: { costoCentavos: number; margenPb: number | null; ventasDeMasCentavos: number | null }): {
  premio: string
  margen: string | null
  sePagaCon: string
  calculable: boolean
} {
  const calculable = c.margenPb !== null && c.ventasDeMasCentavos !== null
  return {
    premio: formatearPantalla(c.costoCentavos),
    // De cada $100 quedan `margenPb` centavos.
    margen: calculable ? formatearPantalla(c.margenPb as number) : null,
    sePagaCon: calculable ? `${formatearPantalla(c.ventasDeMasCentavos as number)} de ventas de más` : 'Todavía no se puede calcular.',
    calculable,
  }
}

export function textoEjemplos(ejemplos: readonly { compraCentavos: number; numeros: number }[]): string | null {
  if (ejemplos.length === 0) return null
  const partes = ejemplos.map((e, i) => `${i === 0 ? 'Una compra de ' : ''}${formatearPantalla(e.compraCentavos)} ${e.numeros === 0 ? 'no lleva número' : `lleva ${e.numeros}`}`)
  return `${partes.join(' · ')}.`
}

// --- Detalle ---

export interface Accion {
  habilitado: boolean
  nota: string | null
}

export interface AccionesDetalle {
  editar: boolean
  suspender: boolean
  cuponGratis: boolean
  reanudar: Accion | null
  elegir: Accion | null
  retirar: Accion | null
  elegirOtro: Accion | null
}

const si: Accion = { habilitado: true, nota: null }
const no = (nota: string | null): Accion => ({ habilitado: false, nota })

export function accionesDetalle(f: FichaSorteo, hoy: string): AccionesDetalle {
  const nada: AccionesDetalle = { editar: false, suspender: false, cuponGratis: false, reanudar: null, elegir: null, retirar: null, elegirOtro: null }
  const sorteoDesde = f.fechaSorteo === null ? null : `Se elige desde el ${diaMesDeFecha(f.fechaSorteo)}`
  switch (f.situacion) {
    case 'PROGRAMADO':
    case 'EN_MARCHA':
      return { ...nada, editar: true, suspender: true, cuponGratis: f.situacion === 'EN_MARCHA', elegir: no(sorteoDesde) }
    case 'LISTO_PARA_SORTEAR': {
      const temprano = f.fechaSorteo !== null && hoy < f.fechaSorteo
      const elegir = f.enJuego === 0 ? no(NO_HAY_NUMEROS) : temprano ? no(sorteoDesde) : si
      return { ...nada, editar: true, suspender: true, elegir }
    }
    case 'SUSPENDIDO': {
      // Con números entregados se reanuda igual, para sortear (RN-32, propuesta 0197).
      const pasado = f.hasta !== null && hoy > f.hasta && f.enJuego + f.anulados === 0
      return {
        ...nada,
        editar: true,
        reanudar: pasado ? no(`Se podía reanudar hasta el ${diaMesDeFecha(f.hasta as string)}`) : si,
        elegir: no('Suspendido: no se sortea'),
      }
    }
    case 'SORTEADO': {
      const anulado = f.resultado?.anuladoEn != null
      const vencido = f.otroDesde !== null && hoy >= f.otroDesde
      let elegirOtro = anulado || vencido ? si : no(f.otroDesde === null ? null : `Desde el ${diaMesDeFecha(f.otroDesde)}`)
      if (elegirOtro.habilitado && f.enJuego === 0) elegirOtro = no(NO_HAY_NUMEROS)
      return { ...nada, retirar: anulado ? no(null) : si, elegirOtro }
    }
    default:
      return nada
  }
}

/** Un día «AAAA-MM-DD» o un momento en UTC, como «dd/mm». */
function diaMes(t: string): string {
  return t.length === 10 ? diaMesDeFecha(t) : fechaDM2(new Date(t))
}

export function textoSuspension(f: FichaSorteo): { titulo: string; motivo: string } | null {
  if (f.situacion !== 'SUSPENDIDO' || f.suspendidoEl === null) return null
  return { titulo: `Suspendido el ${diaMes(f.suspendidoEl)}.`, motivo: f.motivoSuspension ?? '' }
}

export interface Renglon {
  rotulo: string
  valor: string
}

const dia = (f: string | null): string => (f === null ? '—' : fechaCorta(f))

export function filasCuando(f: Pick<FichaSorteo, 'situacion' | 'desde' | 'hasta' | 'fechaSorteo' | 'retiraHasta'>): Renglon[] {
  const filas = [
    { rotulo: 'Compras hasta', valor: dia(f.hasta) },
    { rotulo: 'Se sortea el', valor: dia(f.fechaSorteo) },
    { rotulo: 'Se retira hasta el', valor: dia(f.retiraHasta) },
  ]
  return f.situacion === 'PROGRAMADO' ? [{ rotulo: 'Compras desde', valor: dia(f.desde) }, ...filas] : filas
}

const momento = (iso: string): string => fechaDMHora(new Date(iso))

/** «004655 · 30/12 11:20», con el total si se pide. */
export function textoTicket(ticket: number | null, ventaEn: string | null, total: number | null = null): string {
  if (ticket === null) return 'Cupón gratis'
  const partes = [numeroDeTicket(ticket)]
  if (ventaEn !== null) partes.push(momento(ventaEn))
  if (total !== null) partes.push(formatearPantalla(total))
  return partes.join(' · ')
}

export interface PanelGanadorDatos {
  numero: string
  anulado: boolean
  filas: Renglon[]
  aviso: { tono: 'gris' | 'ambar' | 'rojo' | 'verde'; titulo: string; texto: string } | null
  principal: 'retirar' | 'otro' | null
}

function saleDelStock(productos: number): string {
  return productos === 1 ? 'El producto salió del stock.' : `Los ${productos} productos salieron del stock.`
}

function aviso(tono: 'gris' | 'ambar' | 'rojo' | 'verde', titulo: string, texto: string) {
  return { tono, titulo, texto }
}

export function panelGanador(f: FichaSorteo, hoy: string): PanelGanadorDatos | null {
  const r = f.resultado
  if (r === null) return null
  const numero = numeroCupon(r.numero)
  const anulado = r.anuladoEn !== null
  const vencido = hoy > r.retiraHasta
  const filas: Renglon[] = [
    { rotulo: 'Ticket', valor: textoTicket(r.numeroTicket, r.ventaEn, r.ventaTotalCentavos) },
    { rotulo: 'Elegido', valor: `${momento(r.elegidoEn)} · ${r.usuario}` },
  ]
  if (f.retiro !== null) {
    filas.push({ rotulo: 'Lo entregó', valor: f.retiro.usuario })
    const titulo = `Retirado el ${momento(f.retiro.entregadoEn)}.`
    return { numero, anulado, filas, aviso: aviso('verde', titulo, saleDelStock(f.premio.length)), principal: null }
  }
  if (anulado) {
    filas.push({ rotulo: 'Anulado', valor: `${momento(r.anuladoEn as string)} · devolución` })
    return { numero, anulado, filas, aviso: aviso('rojo', `El ${numero} quedó anulado por una devolución.`, 'Elegí otro ganador.'), principal: 'otro' }
  }
  filas.push({ rotulo: vencido ? 'Se retiraba hasta el' : 'Se retira hasta el', valor: fechaCorta(r.retiraHasta) })
  const dias = diasEntre(hoy, r.retiraHasta)
  const quedan = dias === 0 ? 'Vence hoy.' : dias === 1 ? 'Queda 1 día.' : `Quedan ${dias} días.`
  return {
    numero,
    anulado,
    filas,
    aviso: vencido
      ? aviso('ambar', `El plazo venció el ${diaMesDeFecha(r.retiraHasta)}.`, 'Todavía se lo podés entregar.')
      : aviso('gris', 'Todavía no lo retiraron.', quedan),
    principal: 'retirar',
  }
}

export function filasAnteriores(f: Pick<FichaSorteo, 'anteriores'>): { numero: string; ticket: string; elegido: string; que: string }[] {
  return f.anteriores.map((a: Anterior) => ({
    numero: numeroCupon(a.numero),
    ticket: textoTicket(a.numeroTicket, a.ventaEn),
    elegido: momento(a.elegidoEn),
    que: a.motivo === 'ANULADO' ? 'Anulado' : 'No lo retiró',
  }))
}

// --- Cupones ---

export function columnasCupones(rol: RolGestion): string[] {
  return rol === 'CAJERO' ? ['Cuándo', 'Ticket', 'Números'] : ['Cuándo', 'Ticket', 'Total', 'Números']
}

/** Números seguidos en un tramo: «0212 a 0214», «0203 y 0204». */
function tramos(numeros: readonly number[]): string[] {
  const r: number[][] = []
  for (const n of [...numeros].sort((a, b) => a - b)) {
    const ultimo = r[r.length - 1]
    if (ultimo !== undefined && ultimo[ultimo.length - 1] === n - 1) ultimo.push(n)
    else r.push([n])
  }
  return r.map((t) =>
    t.length === 1 ? numeroCupon(t[0]) : `${numeroCupon(t[0])} ${t.length === 2 ? 'y' : 'a'} ${numeroCupon(t[t.length - 1])}`,
  )
}

export interface FilaCupon {
  cuando: string
  ticket: string
  total: string | null
  numeros: { texto: string; anulado: boolean }[]
  aclaracion: { texto: string; tono: 'gris' | 'atencion' | 'apagado' } | null
  reimprimir: boolean
}

function aclaracionDe(c: Cupon, cajero: boolean, anulados: number, tope: number): FilaCupon['aclaracion'] {
  if (c.sinImprimir && anulados < c.numeros.length) return { texto: 'Sin imprimir', tono: 'atencion' }
  const cuantos = `${anulados} ${anulados === 1 ? 'anulado' : 'anulados'}`
  if (anulados > 0) {
    if (c.ventaAnulada) return { texto: `Venta anulada: ${cuantos}`, tono: 'apagado' }
    if (cajero || !c.devueltoCentavos) return { texto: cuantos, tono: 'apagado' }
    return { texto: `Devolvió ${formatearPantalla(c.devueltoCentavos)}: ${cuantos}`, tono: 'apagado' }
  }
  if (c.topeAplicado) return { texto: `Tope de ${tope}`, tono: 'gris' }
  if (!cajero && c.fiadoCentavos) return { texto: `Fiado ${formatearPantalla(c.fiadoCentavos)}: no suma`, tono: 'gris' }
  return null
}

export function filaCupon(c: Cupon, { rol, tope }: { rol: RolGestion; tope: number }): FilaCupon {
  const cajero = rol === 'CAJERO'
  const validos = c.numeros.filter((n) => !n.anulado).map((n) => n.numero)
  const anulados = c.numeros.filter((n) => n.anulado).map((n) => n.numero)
  return {
    cuando: momento(c.cuando),
    ticket: c.gratis || c.numeroTicket === null ? 'Cupón gratis' : numeroDeTicket(c.numeroTicket),
    total: cajero ? null : c.totalCentavos === null || c.gratis ? '—' : formatearPantalla(c.totalCentavos),
    numeros: [...tramos(validos).map((texto) => ({ texto, anulado: false })), ...tramos(anulados).map((texto) => ({ texto, anulado: true }))],
    aclaracion: aclaracionDe(c, cajero, anulados.length, tope),
    reimprimir: c.sinImprimir && validos.length > 0,
  }
}

/** Busca por número o por ticket, completo. */
export function filtrarCupones(cupones: readonly Cupon[], busqueda: string): Cupon[] {
  const q = busqueda.trim()
  if (q === '') return [...cupones]
  if (!/^\d+$/.test(q)) return []
  const n = Number(q)
  return cupones.filter((c) => c.numeroTicket === n || c.numeros.some((x) => x.numero === n))
}

export function textoVerMas(vistos: number, total: number | null): string | null {
  return total !== null && total > vistos ? `Se ven ${vistos} de ${total}` : null
}

/**
 * La página que sigue, sumada a lo cargado. Una página vacía dice que no hay más, aunque el total haya crecido con un
 * cupón nuevo (ese entra por arriba, al volver a leer).
 */
export function sumarPagina(
  cargados: Cupon[],
  pagina: { cupones: Cupon[]; total: number | null },
  tamano: number,
): { cupones: Cupon[]; total: number | null; paginaLlena: boolean } {
  if (pagina.cupones.length === 0) return { cupones: cargados, total: cargados.length, paginaLlena: false }
  return { cupones: [...cargados, ...pagina.cupones], total: pagina.total, paginaLlena: pagina.cupones.length === tamano }
}

// --- Vista del Cajero ---

export function tarjetasConteo(x: { enJuego: number; anulados: number; ventas: number; gratis: number }): Renglon[] {
  return [
    { rotulo: 'Números en juego', valor: String(x.enJuego) },
    { rotulo: 'Anulados', valor: String(x.anulados) },
    { rotulo: 'Ventas que participaron', valor: String(x.ventas) },
    { rotulo: 'Cupones gratis', valor: String(x.gratis) },
  ]
}

export const textoGratisHoy = (hoy: number, tope: number): string => `Hoy ${hoy} de ${tope}`

export function panelElSorteo(s: SorteoEnMarcha): { premio: { nombre: string; cantidad: string }[]; cuando: Renglon[]; numeros: Renglon[] } {
  return {
    premio: s.premio.map((p) => ({ nombre: p.nombre, cantidad: formatearCantidadEntera(p.cantidadMilesimas) })),
    cuando: filasCuando(s),
    numeros: [
      { rotulo: 'Un número cada', valor: formatearPantalla(s.montoPorNumeroCentavos) },
      { rotulo: 'Tope por compra', valor: `${s.tope} ${s.tope === 1 ? 'número' : 'números'}` },
    ],
  }
}

/** La hora sola, para armar el renglón del papel. */
export const horaDe = (iso: string): string => horaAR(new Date(iso))
