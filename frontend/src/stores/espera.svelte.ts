// Estado de tickets en espera (RF-02, RF-05, RF-20, RF-31, RF-68, RNF-03).
// Importar este módulo no dispara pedidos HTTP. Plan T-PC1-14.
import { ErrorApi, MENSAJE_GENERICO, MENSAJE_SIN_CONEXION } from '../lib/api'
import { crearAudioWeb, type ReproductorAudio } from '../lib/audio'
import { crearClienteEspera, type ClienteEspera } from '../lib/espera'
import type { VentaTicket } from '../lib/ticket'
import { crearClienteVentaExtra } from '../lib/ventaExtraApi'
import type { EstadoConexion } from '../lib/ws'
import { api } from './sesion.svelte'
import { ticket, type EstadoTicket } from './ticket.svelte'
import type { CargaTurno } from './turno.svelte'

export interface EstadoEsperaDatos {
  abierto: boolean
  tickets: VentaTicket[]
  cantidad: number
  seleccion: number
  cargando: boolean
  enviando: boolean
  error: string | null
  /** La lista llegó: el error que haya no es de la carga. */
  listaCargada: boolean
  /** Lo que eligió la persona; null = lo que viene marcado al abrir. */
  elegida: 'actual' | 'lista' | null
  /** La seña que se está escribiendo: la de «Este ticket» o la del ticket guardado con ese id (RF-02). */
  editando: 'actual' | number | null
  textoFila: string
  /** Lo escrito en la seña de «Este ticket»; null = la que tiene. */
  borrador: string | null
}

/** Sobre qué actúa Enter en la lista. */
export type ObjetivoEspera = { tipo: 'actual'; id: number } | { tipo: 'ticket'; id: number }

export interface DepsEspera {
  /** El ticket abierto, si tiene productos: es la fila «Este ticket». */
  actual(): VentaTicket | null
  guardarSena(ventaId: number, sena: string): Promise<VentaTicket>
}

export interface EstadoEspera {
  readonly estado: EstadoEsperaDatos
  /** «Este ticket» es la fila marcada. */
  readonly enActual: boolean
  readonly senaActual: string
  /** null: no hay nada marcado o la lista todavía no cargó. */
  objetivo(): ObjetivoEspera | null
  /** Id del ticket de la fila `n` (1 a 9), o null. */
  ticketNumero(n: number): number | null
  seleccionarActual(): void
  /** Empieza a escribir la seña; sin argumento, la de la fila marcada. */
  editarSena(cual?: 'actual' | number): void
  escribirSena(texto: string): void
  /** Esc en el campo: la seña queda como estaba. */
  dejarSena(): void
  /** Guarda la seña del ticket guardado que se está editando. */
  guardarSena(): Promise<boolean>
  /** Guarda la seña de «Este ticket» si cambió; true también si no había nada que guardar. */
  guardarSenaActual(): Promise<boolean>
  cargar(): Promise<void>
  limpiar(): void
  alCambiarEstadoTurno(carga: CargaTurno): void
  alCambiarConexion(e: EstadoConexion, turnoAbierto: boolean): void
  abrir(): Promise<void>
  cerrar(): void
  moverSeleccion(delta: -1 | 1): void
  seleccionar(indice: number): void
  pausar(): Promise<boolean>
  retomarSeleccionado(): Promise<boolean>
  retomar(id: number): Promise<boolean>
}

function mensajeError(e: unknown): string {
  if (e instanceof ErrorApi) {
    return e.codigo === 'sin_conexion' ? MENSAJE_SIN_CONEXION : e.message
  }
  return MENSAJE_GENERICO
}

export function crearEstadoEspera(
  cliente: ClienteEspera,
  ticket: Pick<EstadoTicket, 'establecerVenta'>,
  audio: ReproductorAudio,
  deps: DepsEspera = { actual: () => null, guardarSena: () => Promise.reject(new ErrorApi('error_interno', MENSAJE_GENERICO, 0)) },
): EstadoEspera {
  const estado = $state<EstadoEsperaDatos>({
    abierto: false,
    tickets: [],
    cantidad: 0,
    seleccion: -1,
    cargando: false,
    enviando: false,
    error: null,
    listaCargada: false,
    elegida: null,
    editando: null,
    textoFila: '',
    borrador: null,
  })

  let lectura = 0
  let turnoPrevio: CargaTurno | null = null
  let conexionPrevia: EstadoConexion | null = null

  /** Al abrir y al cerrar: nada de la vez anterior (ni la lista) queda a mano de un Enter apurado. */
  function olvidarLista(): void {
    estado.tickets = []
    estado.seleccion = -1
    estado.listaCargada = false
    estado.elegida = null
    estado.editando = null
    estado.textoFila = ''
    estado.borrador = null
  }

  function limpiar(): void {
    lectura++
    estado.abierto = false
    olvidarLista()
    estado.cantidad = 0
    estado.cargando = false
    estado.enviando = false
    estado.error = null
  }

  async function cargar(): Promise<void> {
    const mia = ++lectura
    estado.cargando = true
    try {
      const res = await cliente.listar()
      if (mia !== lectura) return
      const marcado = estado.tickets[estado.seleccion]?.id
      estado.tickets = porHora(res.tickets)
      estado.cantidad = res.cantidad
      estado.error = null
      estado.listaCargada = true
      // La marca sigue al ticket, no al renglón.
      const sigue = estado.tickets.findIndex((t) => t.id === marcado)
      if (sigue >= 0) estado.seleccion = sigue
      else if (res.tickets.length === 0) {
        estado.seleccion = -1
      } else if (estado.seleccion < 0 || estado.seleccion >= res.tickets.length) {
        estado.seleccion = res.tickets.length - 1
      }
    } catch (e) {
      if (mia !== lectura) return
      if (e instanceof ErrorApi && e.codigo === 'sin_turno') {
        limpiar()
        return
      }
      estado.error = mensajeError(e)
    } finally {
      if (mia === lectura) estado.cargando = false
    }
  }

  /** C-En-espera: los más viejos arriba. */
  function porHora(tickets: VentaTicket[]): VentaTicket[] {
    return [...tickets].sort((a, b) => a.fechaHora.localeCompare(b.fechaHora))
  }

  async function abrir(): Promise<void> {
    const mia = ++lectura
    estado.abierto = true
    olvidarLista()
    estado.cargando = true
    estado.error = null
    try {
      const res = await cliente.listar()
      if (mia !== lectura || !estado.abierto) return
      estado.tickets = porHora(res.tickets)
      estado.cantidad = res.cantidad
      estado.listaCargada = true
      // Arranca en el último guardado: Enter lo retoma. Con productos en el ticket gana «Este ticket» (enActual).
      estado.seleccion = res.tickets.length - 1
    } catch (e) {
      if (mia !== lectura || !estado.abierto) return
      if (e instanceof ErrorApi && e.codigo === 'sin_turno') {
        limpiar()
        return
      }
      audio.error()
      estado.error = mensajeError(e)
    } finally {
      if (mia === lectura) estado.cargando = false
    }
  }

  function cerrar(): void {
    if (estado.enviando) return
    lectura++
    estado.abierto = false
    olvidarLista()
    estado.cargando = false
    estado.error = null
  }

  const enActual = (): boolean => deps.actual() !== null && (estado.elegida !== 'lista' || estado.tickets.length === 0)
  const listaLista = (): boolean => estado.listaCargada && !estado.cargando
  const senaActual = (): string => estado.borrador ?? deps.actual()?.sena ?? ''
  const limpiarSena = (s: string): string => s.trim().replace(/\s+/g, ' ')

  function objetivo(): ObjetivoEspera | null {
    const actual = deps.actual()
    if (actual !== null && enActual()) return { tipo: 'actual', id: actual.id }
    const t = listaLista() ? estado.tickets[estado.seleccion] : undefined
    return t === undefined ? null : { tipo: 'ticket', id: t.id }
  }

  function dejarDeEditar(): void {
    estado.editando = null
    estado.textoFila = ''
  }

  /** Pide la seña nueva; null si falló (ya avisó). */
  async function pedirSena(id: number, texto: string): Promise<VentaTicket | null> {
    estado.enviando = true
    estado.error = null
    try {
      return await deps.guardarSena(id, texto)
    } catch (e) {
      audio.error()
      estado.error = mensajeError(e)
      return null
    } finally {
      estado.enviando = false
    }
  }

  async function guardarSena(): Promise<boolean> {
    const id = estado.editando
    if (typeof id !== 'number' || estado.enviando) return false
    const texto = limpiarSena(estado.textoFila)
    if (texto !== (estado.tickets.find((t) => t.id === id)?.sena ?? '')) {
      const v = await pedirSena(id, texto)
      if (v === null) return false
      estado.tickets = estado.tickets.map((t) => (t.id === id ? v : t))
    }
    estado.error = null
    dejarDeEditar()
    return true
  }

  async function guardarSenaActual(): Promise<boolean> {
    const actual = deps.actual()
    if (actual === null || estado.borrador === null) return true
    if (estado.enviando) return false
    const texto = limpiarSena(estado.borrador)
    if (texto !== (actual.sena ?? '')) {
      const v = await pedirSena(actual.id, texto)
      if (v === null) return false
      ticket.establecerVenta(v)
    }
    estado.borrador = null
    return true
  }

  async function pausar(): Promise<boolean> {
    if (estado.enviando) return false
    estado.enviando = true
    estado.error = null
    try {
      const res = await cliente.pausar()
      lectura++
      estado.cantidad = res.enEspera
      estado.error = null
      ticket.establecerVenta(null)
      return true
    } catch (e) {
      audio.error()
      estado.error = mensajeError(e)
      return false
    } finally {
      estado.enviando = false
    }
  }

  async function retomar(id: number): Promise<boolean> {
    if (estado.enviando) return false
    if (!Number.isSafeInteger(id) || id <= 0) return false
    estado.enviando = true
    estado.error = null
    try {
      const res = await cliente.retomar(id)
      lectura++
      estado.cantidad = res.enEspera
      estado.abierto = false
      olvidarLista()
      estado.error = null
      ticket.establecerVenta(res.venta)
      return true
    } catch (e) {
      audio.error()
      estado.error = mensajeError(e)
      return false
    } finally {
      estado.enviando = false
    }
  }

  async function retomarSeleccionado(): Promise<boolean> {
    if (estado.seleccion < 0 || estado.seleccion >= estado.tickets.length) return false
    const elegido = estado.tickets[estado.seleccion]
    if (elegido === undefined) return false
    return retomar(elegido.id)
  }

  return {
    get estado() {
      return estado
    },

    get enActual() {
      return enActual()
    },
    get senaActual() {
      return senaActual()
    },
    objetivo,
    ticketNumero: (n) => (listaLista() ? (estado.tickets[n - 1]?.id ?? null) : null),

    cargar,
    limpiar,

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
      if (e === 'conectado' && previa !== 'conectado' && turnoAbierto) {
        void cargar()
      }
    },

    abrir,
    cerrar,

    moverSeleccion(delta) {
      const n = estado.tickets.length
      if (enActual()) {
        if (n === 0) return
        // «Este ticket» es la primera fila; ↑ da la vuelta al último guardado.
        estado.elegida = 'lista'
        estado.seleccion = delta === 1 ? 0 : n - 1
        return
      }
      if (delta === -1 && estado.seleccion === 0 && deps.actual() !== null) {
        estado.elegida = 'actual'
        return
      }
      if (estado.tickets.length === 0) {
        estado.seleccion = -1
        return
      }
      if (estado.seleccion < 0 || estado.seleccion >= estado.tickets.length) {
        estado.seleccion = 0
        return
      }
      estado.seleccion = Math.max(0, Math.min(estado.tickets.length - 1, estado.seleccion + delta))
    },

    seleccionar(indice) {
      if (!Number.isSafeInteger(indice) || indice < 0 || indice >= estado.tickets.length) return
      estado.elegida = 'lista'
      estado.seleccion = indice
      // Lo escrito en «Este ticket» se conserva (borrador).
      if (estado.editando !== estado.tickets[indice].id) dejarDeEditar()
    },

    seleccionarActual() {
      estado.elegida = 'actual'
      if (estado.editando !== 'actual') dejarDeEditar()
    },

    editarSena(cual) {
      if (estado.enviando) return
      const cualId = cual ?? (enActual() ? 'actual' : objetivo()?.id)
      if (cualId === undefined || cualId === estado.editando) return
      if (cualId === 'actual') {
        if (deps.actual() === null) return
        dejarDeEditar()
        estado.elegida = 'actual'
      } else {
        const i = estado.tickets.findIndex((t) => t.id === cualId)
        if (i < 0) return
        estado.elegida = 'lista'
        estado.seleccion = i
        estado.textoFila = estado.tickets[i].sena ?? ''
      }
      estado.error = null
      estado.editando = cualId
    },

    escribirSena(texto) {
      if (estado.editando === 'actual') estado.borrador = texto
      else if (estado.editando !== null) estado.textoFila = texto
    },

    dejarSena() {
      if (estado.enviando) return
      if (estado.editando === 'actual') estado.borrador = null
      estado.error = null
      dejarDeEditar()
    },

    guardarSena,
    guardarSenaActual,

    pausar,
    retomarSeleccionado,
    retomar,
  }
}

export const clienteEspera = crearClienteEspera(api)
/** El ticket abierto, solo si tiene productos. */
export const ticketConProductos = (): VentaTicket | null => {
  const v = ticket.estado.venta
  return v !== null && v.items.length > 0 ? v : null
}
export const espera = crearEstadoEspera(clienteEspera, ticket, crearAudioWeb(), {
  actual: ticketConProductos,
  guardarSena: crearClienteVentaExtra(api).guardarSena,
})
