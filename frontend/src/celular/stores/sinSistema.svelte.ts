/* eslint-disable svelte/prefer-svelte-reactivity -- cada Map se arma y se reemplaza entero ($state.raw); las fechas solo se leen */
// Vender sin conexión con el local y pasar esas ventas a la caja (RF-95, RN-28). Las reglas:
// 1. Una venta está guardada recién cuando terminó de escribirse; si no se puede, el ticket sigue.
// 2. Cada venta lleva una clave que no cambia: pasarla dos veces no la repite.
// 3. Del celular sale solo lo que la caja contestó que tiene. Si se cortó en el medio, se manda de nuevo igual.
import { ErrorApi } from '../../lib/api'
import type { ItemTicket, OrigenCodigo } from '../../lib/ticket'
import type { ApiCelular, Operador } from '../lib/apiCelular'
import { textoFallo } from '../lib/avisos'
import { noAplicanDe, type ClienteCopia, type Copia, type OfertaNoAplica, type VendedorCopia } from '../lib/copia'
import { ErrorTicket, quitarRenglon, restarUno, sumarProducto, sumarUno, type Datos, type Pedido, type Renglon, type Ticket } from '../lib/ofertas'
import { textoPinDueno } from '../lib/textoPin'
import {
  armarVenta,
  buscarParaSumar,
  cuentasPara,
  faltaEnPago,
  filaDe,
  itemDe,
  leerCodigo,
  quedaDe,
  resumenDe,
  type MedioSinSistema,
  type Pago,
  type VentaGuardada,
} from '../lib/ventaSinSistema'
import type { AlmacenVentas, Borrador } from '../lib/ventasIDB'
import type { Cobro, Lectura } from './venta.svelte'

const RUTA = '/api/celular/ventas-sin-sistema'
export const POR_TANDA = 200
/** Las cargadas por error van todas juntas, en el primer pedido. */
const MAX_ANULADAS = 1000
const ESPERA_PASAR_MS = 60_000
export const SIN_LUGAR = 'No se pudo guardar: el celular no tiene lugar. El ticket sigue acá.'
const NO_SE_GUARDO = 'No se pudo guardar. Probá de nuevo.'
const SIN_DATOS = 'Este celular no tiene los datos guardados para vender.'
export const YA_MANDADA = 'Esta venta ya se mandó a la caja. Terminá de pasarlas primero.'

export interface Vendedor {
  id: number
  nombre: string
  /** Se eligió el nombre sin PIN. */
  sinComprobar: boolean
}

export interface CobroPosible {
  id: number
  monto_centavos: number
  fecha: string
  nombre_pagador?: string
  facturado: boolean
}

/** A nombre de quién sale la factura de una venta grande (RN-09). No se guarda en el celular. */
export interface Receptor {
  doc_tipo: 80 | 86 | 96
  doc_nro: string
  condicion_iva: number
}

export interface Revisada {
  clave: string
  estado: 'lista' | 'ya_pasada' | 'rechazada'
  motivo?: string
  supera_limite: boolean
  exceso_centavos: number
  espera_cobro: boolean
  precios: { descripcion: string; cobrado_centavos: number; actual_centavos: number }[]
  cobros: CobroPosible[]
  /** El cobro con que la caja la uniría sola. */
  cobro_seguro_id: number | null
  falta_receptor: boolean
  rubro_no_habilitado: boolean
  receptor_motivo?: string
}

interface Pasada {
  clave: string
  estado: 'pasada' | 'ya_pasada' | 'rechazada'
  motivo?: string
  unida: boolean
  esperando: boolean
}

export interface Resultado {
  entraron: VentaGuardada[]
  yaEstaban: VentaGuardada[]
  esperan: VentaGuardada[]
  quedaron: { venta: VentaGuardada; motivo: string }[]
  /** Cargadas por error que la caja anotó. */
  anuladas: number
}

const vacio = (): Resultado => ({ entraron: [], yaEstaban: [], esperan: [], quedaron: [], anuladas: 0 })

const porTandas = <T>(l: readonly T[]): T[][] => Array.from({ length: Math.ceil(l.length / POR_TANDA) }, (_, i) => l.slice(i * POR_TANDA, (i + 1) * POR_TANDA))

export function crearSinSistema(op: {
  api: Pick<ApiCelular, 'pedir'>
  copia: { readonly datos: Copia | null }
  almacen: AlmacenVentas
  nuevaClave: () => string
  ahora?: () => Date
}) {
  const ahora = op.ahora ?? (() => new Date())

  // ── Lo guardado ──
  let guardadas = $state.raw<VentaGuardada[]>([])
  const vigentes = $derived(guardadas.filter((v) => !v.por_error))
  const porError = $derived(guardadas.filter((v) => v.por_error))
  const resumen = $derived(resumenDe(vigentes))

  // ── La venta en curso ──
  let elegido = $state.raw<Vendedor | null>(null)
  let adentro = $state.raw<Vendedor | null>(null)
  let renglones = $state.raw<Renglon[]>([])
  let ocupado = $state(false)
  let error = $state<string | null>(null)
  let hecha = $state.raw<VentaGuardada | null>(null)
  /** La hora de la venta es la de abrir «Cobrar»: el cliente transfiere antes de que se toque «Guardar» (RN-28.5). */
  let hora: Date | null = null
  let clave: string | null = null
  let preciosDe = $state.raw<number | null>(null)
  /** Las escrituras del borrador, en orden. */
  let borradores: Promise<void> = Promise.resolve()

  const ticket = $derived(
    renglones.length === 0 ? null : { items: renglones.map(itemDe), totalFinalCentavos: renglones.reduce((s, r) => s + r.importe_centavos, 0) },
  )

  // ── Pasar a la caja ──
  let revision = $state.raw<{ pidePin: boolean; ventas: Map<string, Revisada> } | null>(null)
  let elegidos = $state.raw<ReadonlyMap<string, number | null>>(new Map())
  let receptores = $state.raw<ReadonlyMap<string, Receptor>>(new Map())
  const conReceptor = $derived(new Set(receptores.keys()))
  let cajaCerrada = $state(false)
  let seCorto = $state(false)
  let errorPasar = $state<string | null>(null)
  let resultado = $state.raw<Resultado | null>(null)
  let avisado: string | null = null
  let avisando: Promise<void> = Promise.resolve()
  /** Hasta haber leído lo guardado no se le dice a la PC que no hay nada para pasar. */
  let leida = false

  async function leerGuardadas(): Promise<void> {
    guardadas = (await op.almacen.leer()).sort((a, b) => b.lote.hora.localeCompare(a.lote.hora))
    leida = true
  }

  /** Si no se puede escribir, el ticket sigue en memoria. */
  function anotarBorrador(): void {
    const b: Borrador | null =
      clave === null || renglones.length === 0
        ? null
        : { clave, hora: hora?.toISOString() ?? null, precios: preciosDe, vendedor: elegido ?? adentro, renglones: renglones.map((r) => ({ ...r })) }
    borradores = borradores.then(() => op.almacen.guardarBorrador(b)).catch(() => {})
  }

  async function abrirBorrador(): Promise<void> {
    const b = await op.almacen.borrador()
    if (b === null || renglones.length > 0) return
    if (guardadas.some((v) => v.clave === b.clave)) {
      await op.almacen.guardarBorrador(null)
      return
    }
    renglones = b.renglones
    clave = b.clave
    hora = b.hora === null ? null : new Date(b.hora)
    preciosDe = b.precios
    // Se cerró la app: el PIN ya no vale, salvo que haya vuelto a entrar esa persona.
    elegido = b.vendedor === null || b.vendedor.id === adentro?.id ? null : { ...b.vendedor, sinComprobar: true }
  }

  function cambioElTicket(t: Ticket): number | null {
    if (renglones.length === 0) preciosDe = op.copia.datos?.meta.cuando ?? null
    renglones = t.renglones
    clave = renglones.length === 0 ? null : (clave ?? op.nuevaClave())
    hora = null
    error = null
    anotarBorrador()
    return t.ultimo
  }

  const datosDe = (c: Copia): Datos => ({ ofertas: c.partes.ofertas, productos: c.productos, agrupar: c.partes.comoVende?.agrupar })

  /** false: no se pudo y el ticket no cambió. */
  function cambiar(hacer: (d: Datos) => Ticket): { ultimo: number | null } | null {
    const c = op.copia.datos
    if (c === null) {
      error = SIN_DATOS
      return null
    }
    try {
      return { ultimo: cambioElTicket(hacer(datosDe(c))) }
    } catch (e) {
      if (!(e instanceof ErrorTicket)) throw e
      error = e.message
      return null
    }
  }

  const sumar = (p: Pedido) => cambiar((d) => sumarProducto(renglones, p, d, ahora()))

  function leer(codigos: string[], origen: OrigenCodigo): Lectura {
    const c = op.copia.datos
    if (c === null) return { tipo: 'error', mensaje: SIN_DATOS }
    const l = leerCodigo(c, codigos, origen)
    if (l.tipo === 'error') return l
    if (l.tipo === 'no_esta') return { tipo: 'no_esta', codigo: codigos[0] }
    const { producto } = l
    if (l.tipo === 'producto' && producto.tipo !== 'NORMAL') {
      return { tipo: producto.tipo === 'PESABLE' ? 'pesable' : 'libre', producto: filaDe(c, producto), codigo: l.codigo?.codigo ?? producto.codigo_generico ?? codigos[0] }
    }
    const r = sumar(l.tipo === 'producto' ? { producto, codigo: l.codigo } : { producto, gramos: l.gramos, importeCentavos: l.importeCentavos })
    if (r === null) return { tipo: 'error', mensaje: error ?? SIN_DATOS }
    return { tipo: 'sumado', item: itemEn(r.ultimo) }
  }

  const itemEn = (i: number | null): ItemTicket | null => (i === null ? null : (ticket?.items[i] ?? null))

  const conProducto = (id: number, pedido: Omit<Pedido, 'producto'> = {}): boolean => {
    const producto = op.copia.datos?.productos.get(id)
    if (!producto) {
      error = SIN_DATOS
      return false
    }
    return sumar({ producto, ...pedido }) !== null
  }

  function vaciar(): void {
    renglones = []
    hora = null
    clave = null
    preciosDe = null
    error = null
    anotarBorrador()
  }

  async function guardar(pago: Pago): Promise<boolean> {
    if (ocupado || ticket === null) return false
    const vendedor = elegido ?? adentro
    if (vendedor === null) {
      error = 'Elegí quién vende.'
      return false
    }
    if (ticket.totalFinalCentavos <= 0) {
      error = 'El total tiene que ser mayor a $0.'
      return false
    }
    error = faltaEnPago(pago, ticket.totalFinalCentavos)
    if (error !== null) return false
    ocupado = true
    // La misma clave si hay que probar de nuevo: escribirla dos veces deja una sola.
    clave ??= op.nuevaClave()
    try {
      const v = armarVenta({ clave, hora: hora ?? ahora(), vendedor, renglones, totalCentavos: ticket.totalFinalCentavos, pago })
      await borradores
      await op.almacen.guardar([v])
      guardadas = [v, ...guardadas.filter((x) => x.clave !== v.clave)]
      vaciar()
      hecha = v
      return true
    } catch {
      error = SIN_LUGAR
      return false
    } finally {
      ocupado = false
    }
  }

  async function marcarPorError(cual: string): Promise<boolean> {
    if (ocupado) return false
    ocupado = true
    try {
      // Lo guardado manda: se pudo haber mandado desde otra ventana.
      await leerGuardadas()
      const v = guardadas.find((x) => x.clave === cual)
      if (!v || v.por_error) return false
      if (v.mandada) {
        error = YA_MANDADA
        return false
      }
      const n = { ...v, por_error: true }
      await op.almacen.guardar([n])
      guardadas = guardadas.map((x) => (x.clave === cual ? n : x))
      revision = null
      error = null
      return true
    } catch {
      error = NO_SE_GUARDO
      return false
    } finally {
      ocupado = false
    }
  }

  function falloAlPasar(e: unknown): Cobro {
    const api = e instanceof ErrorApi ? e : null
    if (api?.codigo === 'sin_turno') {
      cajaCerrada = true
      return { ok: true }
    }
    if (api === null || api.codigo === 'sin_conexion' || api.codigo === 'error_interno' || api.estado >= 500) {
      seCorto = true
      return { ok: true }
    }
    if (!api.codigo.startsWith('pin_')) {
      errorPasar = textoFallo(api)
      return { ok: true }
    }
    return { ok: false, codigo: api.codigo, mensaje: textoPinDueno(api), ...(api.reintentarEnSeg === undefined ? {} : { esperaSeg: api.reintentarEnSeg }) }
  }

  /** Solo con cargadas por error también hay un pedido, sin ventas. */
  const tandas = (): VentaGuardada[][] => (vigentes.length === 0 && porError.length > 0 ? [[]] : porTandas(vigentes))

  function cuerpoDe(tanda: readonly VentaGuardada[], n: number) {
    return {
      ventas: tanda.map((v) => {
        const elegido = elegidos.get(v.clave)
        return {
          ...v.lote,
          cobro_recibido_id: elegido ?? null,
          // «Ninguno de estos»: la caja no la une con ningún cobro (RN-28.5).
          ...(elegido === null ? { ningun_cobro: true } : {}),
          receptor: receptores.get(v.clave) ?? null,
        }
      }),
      anuladas: n === 0 ? porError.slice(0, MAX_ANULADAS).map((v) => ({ clave: v.clave, hora: v.lote.hora, total_centavos: v.lote.total_centavos })) : [],
    }
  }

  async function revisar(): Promise<void> {
    if (ocupado) return
    ocupado = true
    errorPasar = null
    try {
      await leerGuardadas()
      const caja = await op.api.pedir<{ turno_abierto: boolean }>('GET', '/api/celular/caja')
      cajaCerrada = !caja.turno_abierto
      const ventas = new Map<string, Revisada>()
      let pidePin = false
      for (const [n, tanda] of tandas().entries()) {
        const r = await op.api.pedir<{ pide_pin: boolean; ventas: Revisada[] }>('POST', `${RUTA}/revisar`, cuerpoDe(tanda, n), { esperaMs: ESPERA_PASAR_MS })
        pidePin ||= r.pide_pin
        for (const v of r.ventas) ventas.set(v.clave, v)
      }
      revision = { pidePin, ventas }
      seCorto = false
      // Un cobro elegido que ya no está no se manda.
      elegidos = new Map([...elegidos].filter(([k, id]) => id === null || ventas.get(k)?.cobros.some((c) => c.id === id)))
    } catch (e) {
      errorPasar = textoFallo(e)
    } finally {
      ocupado = false
    }
  }

  /** Anota lo que contestó la caja y saca del celular lo que ya está allá. */
  async function anotar(
    tanda: readonly VentaGuardada[],
    respuesta: readonly Pasada[],
    registradas: readonly string[],
    hasta: Resultado,
  ): Promise<void> {
    const porClave = new Map(tanda.map((v) => [v.clave, v]))
    const salen: string[] = []
    const quedan: VentaGuardada[] = []
    for (const r of respuesta) {
      const v = porClave.get(r.clave)
      if (!v) continue
      if (r.estado === 'rechazada') {
        quedan.push({ ...v, mandada: false })
        hasta.quedaron.push({ venta: v, motivo: r.motivo ?? 'La caja no la aceptó.' })
        continue
      }
      salen.push(v.clave)
      ;(r.estado === 'pasada' ? hasta.entraron : hasta.yaEstaban).push(v)
      if (r.esperando) hasta.esperan.push(v)
    }
    // De las cargadas por error salen solo las que la caja dice que anotó.
    const anotadas = porError.filter((v) => registradas.includes(v.clave)).map((v) => v.clave)
    hasta.anuladas += anotadas.length
    salen.push(...anotadas)
    try {
      if (quedan.length > 0) await op.almacen.guardar(quedan)
      await op.almacen.sacar(salen)
    } catch {
      // Siguen guardadas: al pasarlas otra vez, la caja contesta que ya las tiene.
    }
    await leerGuardadas()
  }

  async function pasar(pin?: string): Promise<Cobro> {
    if (ocupado) return { ok: true }
    ocupado = true
    seCorto = false
    errorPasar = null
    const total = vacio()
    let mandadas: VentaGuardada[] = []
    try {
      await leerGuardadas()
      for (const [n, tanda] of tandas().entries()) {
        const nuevas = tanda.filter((v) => !v.mandada)
        // Antes de mandarla: si se corta, no se puede marcar por error algo que quizás ya entró.
        mandadas = nuevas.map((v) => ({ ...v, mandada: true }))
        try {
          await op.almacen.guardar(mandadas)
        } catch {
          mandadas = []
          throw new ErrorApi('sin_lugar', NO_SE_GUARDO, 0)
        }
        const r = await op.api.pedir<{ ventas: Pasada[]; anuladas_registradas?: string[] }>(
          'POST',
          `${RUTA}/pasar`,
          { ...cuerpoDe(tanda, n), ...(pin === undefined ? {} : { pin }) },
          { esperaMs: ESPERA_PASAR_MS },
        )
        await anotar(tanda, r.ventas, r.anuladas_registradas ?? [], total)
      }
      resultado = total
      revision = null
      elegidos = new Map()
      receptores = new Map()
      return { ok: true }
    } catch (e) {
      const r = falloAlPasar(e)
      // La caja contestó que no: no entró ninguna y se pueden volver a tocar.
      if (!seCorto && mandadas.length > 0) await op.almacen.guardar(mandadas.map((v) => ({ ...v, mandada: false }))).catch(() => {})
      await leerGuardadas().catch(() => {})
      if (total.entraron.length + total.yaEstaban.length + total.anuladas > 0) revision = null
      return r
    } finally {
      ocupado = false
      void avisar()
    }
  }

  /** «Tengo N ventas por $X» (RN-28.9): aunque nadie las pase, la PC lo sabe y lo muestra en el Cierre Z. */
  function avisar(): Promise<void> {
    avisando = avisando.then(async () => {
      if (!leida) await leerGuardadas().catch(() => {})
      if (!leida) return
      const ventas = vigentes.map((v) => ({ clave: v.clave, hora: v.lote.hora, total_centavos: v.lote.total_centavos, cuenta_cobro_id: v.lote.cuenta_cobro_id }))
      const huella = JSON.stringify(ventas)
      if (huella === avisado) return
      try {
        await op.api.pedir('PUT', `${RUTA}/pendientes`, { celular: await op.almacen.celular(op.nuevaClave), ventas })
        avisado = huella
      } catch {
        // Se prueba de nuevo la próxima vez que haya conexión.
      }
    })
    return avisando
  }

  return {
    /** Al abrir la app, esté vinculada o no. */
    abrir: (): Promise<void> => leerGuardadas().then(abrirBorrador).catch(() => {}),
    get guardadas() {
      return guardadas
    },
    /** Sin las cargadas por error. */
    get resumen() {
      return resumen
    },
    get porError() {
      return porError
    },
    avisar,
    /** Otra vinculación es otro celular para la PC: hay que avisarle de nuevo. */
    olvidarAviso(): void {
      avisado = null
    },

    // ── Quién vende ──
    get vendedor(): Vendedor | null {
      return elegido ?? adentro
    },
    get vendedores(): VendedorCopia[] {
      return op.copia.datos?.partes.vendedores ?? []
    },
    /** Las ofertas de hoy que acá no descuentan (RN-31). */
    get noAplican(): OfertaNoAplica[] {
      return op.copia.datos === null ? [] : noAplicanDe(op.copia.datos, ahora())
    },
    /** Quien está adentro ya puso su PIN. */
    fijarOperador(o: Operador | null): void {
      const n = o === null || o.rol === 'ENCARGADO' ? null : { id: o.usuarioId, nombre: o.nombre, sinComprobar: false }
      if (n?.id === adentro?.id) return
      adentro = n
      // Con un ticket a medias sigue siendo de quien lo empezó.
      if (n !== null && (elegido?.id === n.id || renglones.length === 0)) elegido = null
      if (n !== null && renglones.length > 0) anotarBorrador()
    },
    elegirVendedor(v: VendedorCopia): void {
      elegido = v.id === adentro?.id ? null : { id: v.id, nombre: v.nombre, sinComprobar: true }
      if (renglones.length > 0) anotarBorrador()
    },

    // ── El ticket: lo mismo que ofrece la venta con conexión a las pantallas ──
    get ticket() {
      return ticket
    },
    get ocupado() {
      return ocupado
    },
    get error() {
      return error
    },
    leer: (codigos: string[], origen: OrigenCodigo): Promise<Lectura> => Promise.resolve(leer(codigos, origen)),
    buscar: (q: string) => Promise.resolve({ resultados: op.copia.datos === null ? [] : buscarParaSumar(op.copia.datos, q) }),
    agregar: (id: number) => Promise.resolve(conProducto(id)),
    pesar: (id: number, gramos: number) => Promise.resolve(conProducto(id, { gramos })),
    pesarPorImporte: (id: number, importeCentavos: number) => Promise.resolve(conProducto(id, { importeCentavos })),
    libre(codigo: string, importeCentavos: number): Promise<boolean> {
      const c = op.copia.datos
      const l = c === null ? null : leerCodigo(c, [codigo], 'teclado')
      if (l?.tipo === 'producto') return Promise.resolve(conProducto(l.producto.id, { importeCentavos }))
      error = SIN_DATOS
      return Promise.resolve(false)
    },
    sumar: (i: number) => Promise.resolve(cambiar((d) => sumarUno(renglones, i, d, ahora())) !== null),
    restar: (i: number) => Promise.resolve(cambiar((d) => restarUno(renglones, i, d, ahora())) !== null),
    quitar: (i: number) => Promise.resolve(cambiar((d) => quitarRenglon(renglones, i, d, ahora())) !== null),
    cancelar: vaciar,

    // ── Cobrar ──
    /** Se abrió «Cobrar». */
    empezarACobrar(): void {
      hora ??= ahora()
      error = null
      if (renglones.length > 0) anotarBorrador()
    },
    /** De cuándo son los precios del ticket. */
    get preciosDe() {
      return preciosDe
    },
    /** El renglón que saldría de pesar eso, con la oferta por kilo: la vista previa (misma cuenta que el ticket). */
    vistaPesable(id: number, cuanto: { gramos: number } | { importeCentavos: number }): { gramos: number; importeCentavos: number } | null {
      const c = op.copia.datos
      const producto = c?.productos.get(id)
      if (!c || !producto) return null
      try {
        // Solo ese renglón: lo que ya está en el ticket no cambia lo que vale.
        const t = sumarProducto([], { producto, ...cuanto }, datosDe(c), ahora())
        return { gramos: t.renglones[0].cantidad_milesimas, importeCentavos: t.totalCentavos }
      } catch (e) {
        if (!(e instanceof ErrorTicket)) throw e
        return null
      }
    },
    get comoVende() {
      return op.copia.datos?.partes.comoVende ?? null
    },
    cuentas: (medio: MedioSinSistema) => (op.copia.datos === null ? [] : cuentasPara(op.copia.datos, medio, renglones)),
    clientes: () => op.copia.datos?.partes.clientes ?? [],
    queda: (c: ClienteCopia) => quedaDe(c, guardadas),
    guardar,
    get hecha() {
      return hecha
    },
    otraVenta(): void {
      hecha = null
    },
    marcarPorError,
    olvidarError(): void {
      error = null
    },

    // ── Pasar a la caja ──
    revisar,
    pasar,
    get revision() {
      return revision
    },
    get cajaCerrada() {
      return cajaCerrada
    },
    get seCorto() {
      return seCorto
    },
    get errorPasar() {
      return errorPasar
    },
    get elegidos() {
      return elegidos
    },
    elegirCobro(cual: string, cobro: number | null): void {
      elegidos = new Map([...elegidos, [cual, cobro]])
    },
    get conReceptor() {
      return conReceptor
    },
    /** Cambiar el cliente vuelve a revisar. */
    ponerReceptor(cual: string, r: Receptor): Promise<void> {
      receptores = new Map([...receptores, [cual, r]])
      return revisar()
    },
    get resultado() {
      return resultado
    },
    terminar(): void {
      resultado = null
      receptores = new Map()
    },
  }
}

export type SinSistema = ReturnType<typeof crearSinSistema>
