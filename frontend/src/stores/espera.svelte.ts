// Estado de tickets en espera (RF-02, RF-05, RF-20, RF-31, RF-68, RNF-03).
// Importar este módulo no dispara pedidos HTTP. Plan T-PC1-14.
import { ErrorApi, MENSAJE_GENERICO, MENSAJE_SIN_CONEXION } from '../lib/api'
import { crearAudioWeb, type ReproductorAudio } from '../lib/audio'
import { crearClienteEspera, type ClienteEspera } from '../lib/espera'
import type { VentaTicket } from '../lib/ticket'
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
}

export interface EstadoEspera {
  readonly estado: EstadoEsperaDatos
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
): EstadoEspera {
  const estado = $state<EstadoEsperaDatos>({
    abierto: false,
    tickets: [],
    cantidad: 0,
    seleccion: -1,
    cargando: false,
    enviando: false,
    error: null,
  })

  let lectura = 0
  let turnoPrevio: CargaTurno | null = null
  let conexionPrevia: EstadoConexion | null = null

  function limpiar(): void {
    lectura++
    estado.abierto = false
    estado.tickets = []
    estado.cantidad = 0
    estado.seleccion = -1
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
      estado.tickets = porHora(res.tickets)
      estado.cantidad = res.cantidad
      estado.error = null
      if (res.tickets.length === 0) {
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
    estado.cargando = true
    estado.error = null
    try {
      const res = await cliente.listar()
      if (mia !== lectura || !estado.abierto) return
      estado.tickets = porHora(res.tickets)
      estado.cantidad = res.cantidad
      // Arranca en el último guardado: Enter lo retoma.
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
    estado.cargando = false
    estado.error = null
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
      estado.tickets = []
      estado.seleccion = -1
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
      estado.seleccion = indice
    },

    pausar,
    retomarSeleccionado,
    retomar,
  }
}

export const clienteEspera = crearClienteEspera(api)
export const espera = crearEstadoEspera(clienteEspera, ticket, crearAudioWeb())
