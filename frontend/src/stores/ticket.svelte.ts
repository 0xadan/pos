// Estado del ticket en curso (RF-01, RF-05, RF-20, RF-28, RF-31, RF-60, RF-68,
// RN-20, RN-21, CP-01, CP-02, RNF-03). El backend es la fuente de verdad de
// ítems, totales, contador de unidades y último destacado. Importar este
// módulo no dispara pedidos HTTP. Plan T-PC1-10.
import { ErrorApi, MENSAJE_GENERICO, MENSAJE_SIN_CONEXION, sinAvisoDeConexion } from '../lib/api'
import { crearAudioWeb, type ReproductorAudio } from '../lib/audio'
import { MAX_IMPORTE_CENTAVOS, MAX_MULTIPLICADOR } from '../lib/dinero'
import type { ClientePanel, ProductoCodigoCaja } from '../lib/panel'
import {
  type CuitFacturable,
  crearClienteTicket,
  type ClienteTicket,
  type OrigenCodigo,
  type PedidoAgregarAjuste,
  type PedidoAgregarPesable,
  type PedidoAgregarSenaEnvase,
  type PedidoCobrar,
  type PedidoProductoRapido,
  type ResultadoCobroTicket,
  type VentaTicket,
} from '../lib/ticket'
import { hoyLocal } from '../lib/fecha'
import { esAjusteOferta, ordenarTicket } from '../lib/lineaTicket'
import { textoVencido } from '../lib/vencimiento'
import type { EstadoConexion } from '../lib/ws'
import { parsearEntradaCodigo } from '../teclado/caja'
import { clientePanel } from './panel.svelte'
import { api } from './sesion.svelte'
import type { CargaTurno } from './turno.svelte'

export type ResultadoEscanear = 'agregado' | 'pedir_importe' | 'inexistente' | 'aviso' | 'error'

export type ResultadoConsultaCodigo =
  | { tipo: 'generico'; producto: ProductoCodigoCaja; multiplicador: number }
  | { tipo: 'pesable'; producto: ProductoCodigoCaja }
  | { tipo: 'aviso' }
  | { tipo: 'error' }

export interface EstadoTicketDatos {
  venta: VentaTicket | null
  cargando: boolean
  enviando: boolean
  /** Hay un cobro esperando respuesta (F-006): solo ese se puede dejar de esperar. */
  cobrando: boolean
  itemSeleccionadoId: number | null
  /** La fila está elegida a propósito (toque o ↑/↓): solo entonces se ven ✕ y + (T-DIS-05). */
  seleccionManual: boolean
  multiplicador: number
  codigoInexistente: string | null
  aviso: string | null
  error: string | null
  /** Código del último error de cobro (p. ej. falta_receptor); el modal reacciona al código, no al texto. */
  codigoError: string | null
  /** CUIT listos para facturar (respuesta de la tecla C, T-PC3-04). */
  cuitsFactura: CuitFacturable[]
}

export interface EstadoTicket {
  readonly estado: EstadoTicketDatos
  cargar(): Promise<void>
  limpiar(): void
  alCambiarEstadoTurno(carga: CargaTurno): void
  alCambiarConexion(e: EstadoConexion, turnoAbierto: boolean): void
  fijarMultiplicador(n: number): void
  /** Devuelve el multiplicador vigente y lo deja en 1 (la lectura se lo lleva). */
  tomarMultiplicador(): number
  limpiarEntrada(): void
  /** Solo el error y el código inexistente: no toca el multiplicador «3×». */
  limpiarError(): void
  cerrarAviso(): void
  moverSeleccion(delta: -1 | 1): void
  seleccionarItem(itemId: number): void
  escanear(entrada: string, origen: OrigenCodigo, importeCentavos?: number | null): Promise<ResultadoEscanear>
  suprimirSeleccionado(): Promise<void>
  /** Quita el renglón entero en un solo pedido, tenga las unidades que tenga. */
  quitarSeleccionado(): Promise<void>
  /** «+» de una línea: suma una unidad (T-DIS-05); la línea que quedó con el cambio queda elegida. */
  sumarItem(itemId: number): Promise<void>
  crearProductoRapido(p: Omit<PedidoProductoRapido, 'multiplicador'>): Promise<boolean>
  consultarCodigo(entrada: string): Promise<ResultadoConsultaCodigo>
  agregarPesable(p: PedidoAgregarPesable): Promise<boolean>
  agregarProductoPanel(productoId: number, multiplicador?: number): Promise<boolean>
  asignarCliente(clienteId: number | null): Promise<boolean>
  refrescarSiCliente(clienteId: number): Promise<void>
  rechazarMultiplicadorPesable(): void
  establecerVenta(v: VentaTicket | null): void
  cobrar(p: PedidoCobrar): Promise<ResultadoCobroTicket | null>
  /**
   * El cajero deja de esperar la respuesta del cobro (F-006): libera la caja SIN cortar el pedido, porque el backend
   * puede estar terminándolo. Si la respuesta llega después, se respeta. `false` si no había un cobro esperando.
   */
  soltarCobro(): boolean
  /** Tecla C / botón «Ticket / Factura» (RF-10). Sin argumento, alterna la marca vigente. */
  alternarFactura(facturar?: boolean): Promise<boolean>
  cancelar(motivo?: string): Promise<VentaTicket | null>
  agregarAjuste(p: PedidoAgregarAjuste): Promise<boolean>
  agregarSenaEnvase(p: PedidoAgregarSenaEnvase): Promise<boolean>
}

function seleccionPorDefecto(v: VentaTicket | null): number | null {
  const orden = ordenarTicket(v?.items ?? [])
  if (v === null || orden.length === 0) return null
  // El último agregado nunca es el ajuste de una oferta (AD-7).
  const visibles = orden.filter((i) => !esAjusteOferta(i))
  if (visibles.length === 0) return orden[orden.length - 1].id
  if (v.ultimoItemId !== null && visibles.some((i) => i.id === v.ultimoItemId)) {
    return v.ultimoItemId
  }
  return visibles[visibles.length - 1].id
}

export function crearEstadoTicket(
  cliente: ClienteTicket,
  audio: ReproductorAudio,
  panel?: Pick<ClientePanel, 'consultarCodigo'>,
): EstadoTicket {
  const estado = $state<EstadoTicketDatos>({
    venta: null,
    cargando: false,
    enviando: false,
    cobrando: false,
    itemSeleccionadoId: null,
    seleccionManual: false,
    multiplicador: 1,
    codigoInexistente: null,
    aviso: null,
    error: null,
    codigoError: null,
    cuitsFactura: [],
  })

  let lectura = 0
  let turnoPrevio: CargaTurno | null = null
  let conexionPrevia: EstadoConexion | null = null

  function establecerVenta(v: VentaTicket | null): void {
    lectura++
    estado.venta = v
    estado.cuitsFactura = []
    estado.cargando = false
    fijarPorDefecto(v)
    estado.multiplicador = 1
    estado.codigoInexistente = null
    estado.aviso = null
    estado.error = null
    estado.codigoError = null
  }

  function fijarPorDefecto(v: VentaTicket | null): void {
    estado.itemSeleccionadoId = seleccionPorDefecto(v)
    estado.seleccionManual = false
  }

  /** Lo recién agregado ya venció (RF-36, propuesta 0143): se avisa y la venta sigue. */
  function avisarSiVencio(v: VentaTicket): void {
    const it = v.items.find((i) => i.id === v.ultimoItemId)
    const texto = textoVencido(it?.venceEl, hoyLocal())
    if (it === undefined || texto === null) return
    estado.aviso = `${it.descripcion}: ${texto.charAt(0).toLowerCase()}${texto.slice(1)}. Quedó en el ticket.`
  }

  function limpiar(): void {
    establecerVenta(null)
  }

  // Cobros (F-006): el que espera respuesta y los que el cajero dejó de esperar.
  let cobros = 0
  let cobroEsperando = 0
  let cobrosSoltados: number[] = []

  async function cargar(): Promise<void> {
    const mia = ++lectura
    estado.cargando = true
    try {
      const v = await cliente.obtener()
      if (mia !== lectura) return
      estado.venta = v
      estado.error = null
      if (v === null || v.items.length === 0) {
        estado.itemSeleccionadoId = null
      } else if (estado.itemSeleccionadoId === null || !v.items.some((i) => i.id === estado.itemSeleccionadoId)) {
        fijarPorDefecto(v)
      }
    } catch (e) {
      if (mia !== lectura) return
      if (e instanceof ErrorApi && e.codigo === 'sin_turno') {
        limpiar()
        return
      }
      estado.error = e instanceof ErrorApi ? (e.codigo === 'sin_conexion' ? MENSAJE_SIN_CONEXION : e.message) : MENSAJE_GENERICO
    } finally {
      if (mia === lectura) estado.cargando = false
    }
  }

  async function sacarSeleccionado(pedir: (itemId: number) => Promise<VentaTicket>): Promise<void> {
    if (estado.enviando || estado.venta === null || estado.itemSeleccionadoId === null) return
    const itemId = estado.itemSeleccionadoId
    const idxPrevio = ordenarTicket(estado.venta.items).findIndex((i) => i.id === itemId)
    if (idxPrevio === -1) return

    estado.enviando = true
    estado.error = null
    try {
      const v = await pedir(itemId)
      lectura++
      estado.venta = v
      const orden = ordenarTicket(v.items)
      if (orden.length === 0) {
        estado.itemSeleccionadoId = null
      } else if (orden.some((i) => i.id === itemId)) {
        estado.itemSeleccionadoId = itemId
      } else {
        const vecino = Math.min(idxPrevio, orden.length - 1)
        estado.itemSeleccionadoId = orden[vecino].id
      }
    } catch (e) {
      audio.error()
      estado.error = e instanceof ErrorApi ? (e.codigo === 'sin_conexion' ? MENSAJE_SIN_CONEXION : e.message) : MENSAJE_GENERICO
    } finally {
      estado.enviando = false
    }
  }

  return {
    get estado() {
      return estado
    },

    cargar,
    limpiar,
    establecerVenta,

    alCambiarEstadoTurno(carga) {
      const previo = turnoPrevio
      turnoPrevio = carga
      if (carga === 'abierto') {
        if (previo !== 'abierto') void cargar()
      } else if (carga === 'sin_turno') {
        limpiar()
      }
    },

    alCambiarConexion(e, turnoAbierto) {
      const previa = conexionPrevia
      conexionPrevia = e
      if (e !== 'conectado' || previa === 'conectado') return
      // El aviso de que no había conexión ya no es cierto (F-021): se va solo. Cualquier otro error queda.
      if (estado.codigoError === 'sin_conexion' || estado.error === MENSAJE_SIN_CONEXION) {
        estado.error = null
        estado.codigoError = null
      }
      estado.aviso = sinAvisoDeConexion(estado.aviso)
      if (turnoAbierto) void cargar()
    },

    fijarMultiplicador(n) {
      if (!Number.isSafeInteger(n) || n < 1 || n > MAX_MULTIPLICADOR) return
      estado.multiplicador = n
      estado.error = null
    },

    tomarMultiplicador() {
      const n = estado.multiplicador
      estado.multiplicador = 1
      return n
    },

    limpiarEntrada() {
      estado.multiplicador = 1
      estado.codigoInexistente = null
      estado.error = null
      estado.codigoError = null
    },

    limpiarError() {
      estado.codigoInexistente = null
      estado.error = null
      estado.codigoError = null
    },

    cerrarAviso() {
      estado.aviso = null
    },

    moverSeleccion(delta) {
      const items = ordenarTicket(estado.venta?.items ?? [])
      if (items.length === 0) return
      const idx = items.findIndex((i) => i.id === estado.itemSeleccionadoId)
      if (idx === -1) {
        fijarPorDefecto(estado.venta)
        estado.seleccionManual = true
        return
      }
      const siguiente = Math.max(0, Math.min(items.length - 1, idx + delta))
      estado.itemSeleccionadoId = items[siguiente].id
      estado.seleccionManual = true
    },

    seleccionarItem(itemId) {
      if (!estado.venta?.items.some((i) => i.id === itemId)) return
      estado.itemSeleccionadoId = itemId
      estado.seleccionManual = true
    },

    async escanear(entrada, origen, importeCentavos = null) {
      if (estado.enviando) return 'error'
      const parsed = parsearEntradaCodigo(entrada)
      if (parsed === null) {
        audio.error()
        estado.codigoInexistente = null
        estado.error = 'Ingresá un código válido.'
        return 'error'
      }

      const tieneMult = entrada.includes('*')
      const mult = tieneMult ? parsed.multiplicador : estado.multiplicador

      if (origen === 'teclado' && parsed.esGenerico && (importeCentavos === undefined || importeCentavos === null)) {
        if (tieneMult) estado.multiplicador = parsed.multiplicador
        estado.error = null
        estado.codigoInexistente = null
        estado.aviso = null
        return 'pedir_importe'
      }

      if (importeCentavos !== undefined && importeCentavos !== null) {
        if (!Number.isSafeInteger(importeCentavos) || importeCentavos <= 0 || importeCentavos > MAX_IMPORTE_CENTAVOS) {
          audio.error()
          estado.error = 'Ingresá un importe mayor a $0.'
          return 'error'
        }
      }

      estado.enviando = true
      estado.error = null
      estado.aviso = null
      try {
        const v = await cliente.escanear({
          codigo: parsed.codigo,
          origen,
          multiplicador: mult,
          importeCentavos: importeCentavos ?? null,
        })
        lectura++
        estado.venta = v
        fijarPorDefecto(v)
        avisarSiVencio(v)
        estado.multiplicador = 1
        estado.codigoInexistente = null
        estado.error = null
        return 'agregado'
      } catch (e) {
        audio.error()
        if (e instanceof ErrorApi) {
          if (e.codigo === 'codigo_inexistente') {
            estado.codigoInexistente = parsed.codigo
            estado.multiplicador = mult
            estado.error = null
            return 'inexistente'
          }
          if (e.codigo === 'no_disponible') {
            estado.aviso = e.message
            estado.codigoInexistente = null
            estado.multiplicador = 1
            estado.error = null
            return 'aviso'
          }
          estado.error = e.codigo === 'sin_conexion' ? MENSAJE_SIN_CONEXION : e.message
          estado.codigoInexistente = null
          return 'error'
        }
        estado.error = MENSAJE_GENERICO
        return 'error'
      } finally {
        estado.enviando = false
      }
    },

    async sumarItem(itemId) {
      if (estado.enviando || estado.venta === null) return
      estado.enviando = true
      estado.error = null
      try {
        const v = await cliente.sumarItem(itemId)
        lectura++
        estado.venta = v
        const destino = v.ultimoItemId !== null && v.items.some((i) => i.id === v.ultimoItemId) ? v.ultimoItemId : itemId
        estado.itemSeleccionadoId = destino
        estado.seleccionManual = true
        audio.ok()
      } catch (e) {
        audio.error()
        estado.error = e instanceof ErrorApi ? (e.codigo === 'sin_conexion' ? MENSAJE_SIN_CONEXION : e.message) : MENSAJE_GENERICO
      } finally {
        estado.enviando = false
      }
    },

    suprimirSeleccionado: () => sacarSeleccionado((id) => cliente.suprimirItem(id)),
    quitarSeleccionado: () => sacarSeleccionado((id) => cliente.quitarItem(id)),

    async crearProductoRapido(p) {
      if (estado.enviando) return false
      estado.enviando = true
      estado.error = null
      estado.codigoError = null
      try {
        const res = await cliente.crearProductoRapido({
          ...p,
          multiplicador: estado.multiplicador,
        })
        lectura++
        estado.venta = res.venta
        fijarPorDefecto(res.venta)
        estado.codigoInexistente = null
        estado.multiplicador = 1
        estado.error = null
        return true
      } catch (e) {
        audio.error()
        estado.error = e instanceof ErrorApi ? (e.codigo === 'sin_conexion' ? MENSAJE_SIN_CONEXION : e.message) : MENSAJE_GENERICO
        estado.codigoError = e instanceof ErrorApi ? e.codigo : null
        return false
      } finally {
        estado.enviando = false
      }
    },

    async consultarCodigo(entrada) {
      if (estado.enviando || panel === undefined) return { tipo: 'error' }
      const parsed = parsearEntradaCodigo(entrada)
      if (parsed === null) {
        audio.error()
        estado.codigoInexistente = null
        estado.error = 'Ingresá un código válido.'
        return { tipo: 'error' }
      }

      const tieneMult = entrada.includes('*')
      const mult = tieneMult ? parsed.multiplicador : estado.multiplicador

      if (parsed.esPLU && mult > 1) {
        audio.error()
        estado.codigoInexistente = null
        estado.aviso = null
        estado.error = 'El multiplicador no aplica a productos pesables.'
        return { tipo: 'error' }
      }

      estado.enviando = true
      estado.error = null
      estado.aviso = null
      estado.codigoInexistente = null
      try {
        const producto = await panel.consultarCodigo(parsed.codigo)
        if (producto.tipo === 'PESABLE') {
          if (mult > 1) {
            audio.error()
            estado.error = 'El multiplicador no aplica a productos pesables.'
            return { tipo: 'error' }
          }
          return { tipo: 'pesable', producto }
        }
        if (tieneMult) estado.multiplicador = mult
        return { tipo: 'generico', producto, multiplicador: mult }
      } catch (e) {
        audio.error()
        if (e instanceof ErrorApi) {
          if (
            e.codigo === 'generico_no_cargado' ||
            e.codigo === 'plu_no_cargado' ||
            e.codigo === 'pesable_sin_precio' ||
            e.codigo === 'no_disponible'
          ) {
            estado.aviso = e.message
            estado.codigoInexistente = null
            estado.multiplicador = 1
            estado.error = null
            return { tipo: 'aviso' }
          }
          estado.error = e.codigo === 'sin_conexion' ? MENSAJE_SIN_CONEXION : e.message
          estado.codigoInexistente = null
          return { tipo: 'error' }
        }
        estado.error = MENSAJE_GENERICO
        return { tipo: 'error' }
      } finally {
        estado.enviando = false
      }
    },

    async agregarPesable(p) {
      if (estado.enviando) return false
      estado.enviando = true
      estado.error = null
      estado.aviso = null
      estado.codigoInexistente = null
      try {
        const v = await cliente.agregarPesable(p)
        lectura++
        estado.venta = v
        fijarPorDefecto(v)
        avisarSiVencio(v)
        estado.multiplicador = 1
        estado.error = null
        return true
      } catch (e) {
        audio.error()
        estado.error = e instanceof ErrorApi ? (e.codigo === 'sin_conexion' ? MENSAJE_SIN_CONEXION : e.message) : MENSAJE_GENERICO
        return false
      } finally {
        estado.enviando = false
      }
    },

    async agregarProductoPanel(productoId, multiplicador) {
      if (estado.enviando) return false
      const mult = multiplicador ?? estado.multiplicador
      estado.enviando = true
      estado.error = null
      estado.aviso = null
      estado.codigoInexistente = null
      try {
        const v = await cliente.agregarProducto({ productoId, multiplicador: mult })
        lectura++
        estado.venta = v
        fijarPorDefecto(v)
        avisarSiVencio(v)
        if (multiplicador === undefined) estado.multiplicador = 1
        estado.error = null
        return true
      } catch (e) {
        audio.error()
        estado.error = e instanceof ErrorApi ? (e.codigo === 'sin_conexion' ? MENSAJE_SIN_CONEXION : e.message) : MENSAJE_GENERICO
        return false
      } finally {
        estado.enviando = false
      }
    },

    rechazarMultiplicadorPesable() {
      audio.error()
      estado.codigoInexistente = null
      estado.aviso = null
      estado.error = 'El multiplicador no aplica a productos pesables.'
    },

    async asignarCliente(clienteId) {
      if (estado.enviando || !cliente.asignarCliente) return false
      estado.enviando = true
      estado.error = null
      estado.aviso = null
      try {
        const v = await cliente.asignarCliente(clienteId)
        lectura++
        estado.venta = v
        if (v === null || v.items.length === 0) {
          estado.itemSeleccionadoId = null
        } else if (estado.itemSeleccionadoId === null || !v.items.some((i) => i.id === estado.itemSeleccionadoId)) {
          fijarPorDefecto(v)
        }
        estado.codigoInexistente = null
        estado.error = null
        return true
      } catch (e) {
        audio.error()
        estado.error = e instanceof ErrorApi ? (e.codigo === 'sin_conexion' ? MENSAJE_SIN_CONEXION : e.message) : MENSAJE_GENERICO
        return false
      } finally {
        estado.enviando = false
      }
    },

    async refrescarSiCliente(clienteId) {
      const actualId = estado.venta?.cliente?.id ?? estado.venta?.clienteId ?? null
      if (actualId === clienteId) {
        await cargar()
      }
    },

    async alternarFactura(facturar) {
      if (estado.enviando || estado.venta === null || !cliente.alternarFactura) return false
      const nuevo = facturar ?? estado.venta.facturarManual !== true
      estado.enviando = true
      estado.error = null
      estado.aviso = null
      try {
        const r = await cliente.alternarFactura(nuevo)
        lectura++
        estado.venta = r.venta
        estado.cuitsFactura = r.cuits
        return true
      } catch (e) {
        audio.error()
        estado.error = e instanceof ErrorApi ? (e.codigo === 'sin_conexion' ? MENSAJE_SIN_CONEXION : e.message) : MENSAJE_GENERICO
        return false
      } finally {
        estado.enviando = false
      }
    },

    async cobrar(p) {
      if (estado.enviando || !cliente.cobrar) return null
      const mio = ++cobros
      cobroEsperando = mio
      estado.cobrando = true
      estado.enviando = true
      estado.error = null
      estado.codigoError = null
      estado.aviso = null
      try {
        const res = await cliente.cobrar(p)
        lectura++
        estado.venta = null
        estado.itemSeleccionadoId = null
        estado.multiplicador = 1
        estado.codigoInexistente = null
        estado.aviso = null
        estado.error = null
        audio.ok()
        // Respuesta de un cobro que ya no se esperaba: en pantalla puede haber otra cosa, se relee.
        if (cobrosSoltados.includes(mio)) void cargar()
        return res
      } catch (e) {
        // Ya no se esperaba: ni sonido ni un error que pise lo que hay en pantalla.
        if (cobrosSoltados.includes(mio)) return null
        audio.error()
        estado.error = e instanceof ErrorApi ? (e.codigo === 'sin_conexion' ? MENSAJE_SIN_CONEXION : e.message) : MENSAJE_GENERICO
        estado.codigoError = e instanceof ErrorApi ? e.codigo : null
        return null
      } finally {
        // Un cobro soltado ya liberó la caja: no le saca el «enviando» a lo que se esté haciendo ahora.
        if (cobrosSoltados.includes(mio)) cobrosSoltados = cobrosSoltados.filter((x) => x !== mio)
        else estado.enviando = false
        if (cobroEsperando === mio) {
          cobroEsperando = 0
          estado.cobrando = false
        }
      }
    },

    soltarCobro() {
      if (cobroEsperando === 0) return false
      cobrosSoltados = [...cobrosSoltados, cobroEsperando]
      cobroEsperando = 0
      estado.cobrando = false
      estado.enviando = false
      return true
    },

    async cancelar(motivo) {
      if (estado.enviando || !cliente.cancelar) return null
      estado.enviando = true
      estado.error = null
      estado.aviso = null
      try {
        const cancelada = await cliente.cancelar(motivo)
        lectura++
        estado.venta = null
        estado.itemSeleccionadoId = null
        estado.multiplicador = 1
        estado.codigoInexistente = null
        estado.aviso = null
        estado.error = null
        audio.ok()
        return cancelada
      } catch (e) {
        audio.error()
        estado.error = e instanceof ErrorApi ? (e.codigo === 'sin_conexion' ? MENSAJE_SIN_CONEXION : e.message) : MENSAJE_GENERICO
        return null
      } finally {
        estado.enviando = false
      }
    },

    async agregarAjuste(p) {
      if (estado.enviando || !cliente.agregarAjuste) return false
      estado.enviando = true
      estado.error = null
      estado.codigoError = null
      estado.aviso = null
      try {
        const v = await cliente.agregarAjuste(p)
        lectura++
        estado.venta = v
        fijarPorDefecto(v)
        estado.codigoInexistente = null
        estado.error = null
        return true
      } catch (e) {
        audio.error()
        estado.error = e instanceof ErrorApi ? (e.codigo === 'sin_conexion' ? MENSAJE_SIN_CONEXION : e.message) : MENSAJE_GENERICO
        estado.codigoError = e instanceof ErrorApi ? e.codigo : null
        return false
      } finally {
        estado.enviando = false
      }
    },

    async agregarSenaEnvase(p) {
      if (estado.enviando || !cliente.agregarSenaEnvase) return false
      estado.enviando = true
      estado.error = null
      estado.aviso = null
      try {
        const v = await cliente.agregarSenaEnvase(p)
        lectura++
        estado.venta = v
        fijarPorDefecto(v)
        estado.codigoInexistente = null
        estado.error = null
        return true
      } catch (e) {
        audio.error()
        estado.error = e instanceof ErrorApi ? (e.codigo === 'sin_conexion' ? MENSAJE_SIN_CONEXION : e.message) : MENSAJE_GENERICO
        return false
      } finally {
        estado.enviando = false
      }
    },
  }
}

export const clienteTicket = crearClienteTicket(api)
export const ticket = crearEstadoTicket(clienteTicket, crearAudioWeb(), clientePanel)
