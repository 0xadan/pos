// Estado del panel lateral derecho (RF-28, RF-63, RF-27, RNF-03, HU-02).
// Se carga al abrir turno y al reconectar WebSocket; limpiar() descarta
// respuestas viejas en vuelo. Importar este módulo no dispara pedidos HTTP.
// Plan T-PC1-12.
import { ErrorApi, MENSAJE_GENERICO, MENSAJE_SIN_CONEXION } from '../lib/api'
import { crearClientePanel, type ClientePanel, type PanelLateral } from '../lib/panel'
import { agruparPorRubro } from '../lib/panelRubros'
import type { EstadoConexion } from '../lib/ws'
import { api } from './sesion.svelte'
import type { CargaTurno } from './turno.svelte'

export interface EstadoPanelDatos {
  panel: PanelLateral | null
  cargando: boolean
  pestanaActiva: number
  error: string | null
}

export interface EstadoPanel {
  readonly estado: EstadoPanelDatos
  cargar(): Promise<void>
  limpiar(): void
  alCambiarEstadoTurno(carga: CargaTurno): void
  alCambiarConexion(e: EstadoConexion, turnoAbierto: boolean): void
  seleccionarPestana(indice: number): void
}

export function crearEstadoPanel(cliente: ClientePanel): EstadoPanel {
  const estado = $state<EstadoPanelDatos>({
    panel: null,
    cargando: false,
    pestanaActiva: 0,
    error: null,
  })

  let lectura = 0
  let turnoPrevio: CargaTurno | null = null
  let conexionPrevia: EstadoConexion | null = null

  function limpiar(): void {
    lectura++
    estado.panel = null
    estado.cargando = false
    estado.pestanaActiva = 0
    estado.error = null
  }

  async function cargar(): Promise<void> {
    const mia = ++lectura
    estado.cargando = true
    try {
      const p = agruparPorRubro(await cliente.obtener())
      if (mia !== lectura) return
      estado.panel = p
      estado.error = null
      if (estado.pestanaActiva > p.categorias.length) {
        estado.pestanaActiva = 0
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
      } else if (carga === 'sin_turno' && previo !== 'sin_turno') {
        // C-Sin-turno: el panel se ve igual, con los productos apagados (turno_id null).
        limpiar()
        void cargar()
      }
    },

    alCambiarConexion(e, turnoAbierto) {
      const previa = conexionPrevia
      conexionPrevia = e
      if (e === 'conectado' && previa !== 'conectado' && turnoAbierto) {
        void cargar()
      }
    },

    seleccionarPestana(indice) {
      if (estado.panel === null) return
      if (!Number.isSafeInteger(indice) || indice < 0 || indice > estado.panel.categorias.length) return
      estado.pestanaActiva = indice
    },
  }
}

export const clientePanel = crearClientePanel(api)
export const panel = crearEstadoPanel(clientePanel)
