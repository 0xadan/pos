// Estado vivo de cobros recibidos sin venta (RF-80, RN-23, RNF-03, CP-51).
// Escucha eventos WebSocket y respeta modalCobroAbierto para no sonar ni
// interrumpir un cobro en curso.
import { ErrorApi, MENSAJE_GENERICO, MENSAJE_SIN_CONEXION } from '../lib/api'
import { crearAudioWeb, type ReproductorAudio } from '../lib/audio'
import {
  cobroRecibidoDeJSON,
  crearClienteCobrosRecibidos,
  estadoCuentaCobrosDeJSON,
  evaluarAvisoCobrosNuevos,
  fusionarCobrosRecibidos,
  type ClienteCobrosRecibidos,
  type CobroRecibido,
  type EstadoCuentaCobros,
} from '../lib/cobrosRecibidos'
import type { MensajeWS } from '../lib/ws'
import { api } from './sesion.svelte'

const RESALTE_MS = 15_000
const LIMITE_LISTADO = 200

export interface EstadoCobrosRecibidosDatos {
  cobros: CobroRecibido[]
  cuentas: EstadoCuentaCobros[]
  resaltados: number[]
  cargando: boolean
  actualizando: boolean
  error: string | null
  modalCobroAbierto: boolean
}

function mensajeError(e: unknown): string {
  if (e instanceof ErrorApi) {
    return e.codigo === 'sin_conexion' ? MENSAJE_SIN_CONEXION : e.message
  }
  return MENSAJE_GENERICO
}

export function crearEstadoCobrosRecibidos(
  cliente: ClienteCobrosRecibidos,
  audio: ReproductorAudio,
) {
  const estado = $state<EstadoCobrosRecibidosDatos>({
    cobros: [],
    cuentas: [],
    resaltados: [],
    cargando: false,
    actualizando: false,
    error: null,
    modalCobroAbierto: false,
  })

  let lectura = 0
  let versionWS = 0
  let timerResalte: ReturnType<typeof setTimeout> | null = null

  function limpiarTimer(): void {
    if (timerResalte !== null) {
      clearTimeout(timerResalte)
      timerResalte = null
    }
  }

  function fijarResaltados(ids: number[]): void {
    limpiarTimer()
    estado.resaltados = [...ids]
    if (ids.length > 0) {
      timerResalte = setTimeout(() => {
        timerResalte = null
        estado.resaltados = []
      }, RESALTE_MS)
    }
  }

  async function cargar(): Promise<void> {
    const mia = ++lectura
    const wsAntes = versionWS
    estado.cargando = true
    try {
      const res = await cliente.listar({ limite: LIMITE_LISTADO })
      if (mia !== lectura) return
      estado.cobros =
        wsAntes === versionWS
          ? fusionarCobrosRecibidos([], res.cobros)
          : fusionarCobrosRecibidos(estado.cobros, res.cobros)
      if (wsAntes === versionWS) {
        estado.cuentas = res.cuentas
      } else {
        const prev = estado.cuentas
        estado.cuentas = res.cuentas.map((c) => {
          const p = prev.find((x) => x.cuentaCobroId === c.cuentaCobroId)
          if (p && p.ultimoIntentoEn > c.ultimoIntentoEn) return p
          return c
        })
      }
      estado.error = null
    } catch (e) {
      if (mia !== lectura) return
      estado.error = mensajeError(e)
    } finally {
      if (mia === lectura) estado.cargando = false
    }
  }

  async function actualizar(): Promise<void> {
    if (estado.actualizando) return
    estado.actualizando = true
    estado.error = null
    try {
      await cliente.actualizar()
      await cargar()
    } catch (e) {
      estado.error = mensajeError(e)
    } finally {
      estado.actualizando = false
    }
  }

  function alMensajeWS(m: MensajeWS): void {
    const datos = (typeof m.datos === 'object' && m.datos !== null ? m.datos : m) as Record<string, unknown>

    if (m.tipo === 'cobros_recibidos_nuevos') {
      versionWS++
      if (!Array.isArray(datos.cobros)) return
      const entrantes: CobroRecibido[] = []
      for (const item of datos.cobros) {
        try {
          entrantes.push(cobroRecibidoDeJSON(item))
        } catch {
          // Descarta ítems malformados sin romper el resto del flujo.
        }
      }
      const previosIds = estado.cobros.map((c) => c.id)
      const nuevos = entrantes.filter((c) => !previosIds.includes(c.id))
      estado.cobros = fusionarCobrosRecibidos(estado.cobros, entrantes)
      if (nuevos.length > 0) {
        const sonidoEvento = typeof datos.sonido === 'boolean' ? datos.sonido : undefined
        const ev = evaluarAvisoCobrosNuevos({
          entrantes: nuevos,
          cuentas: estado.cuentas,
          sonidoEvento,
          modalCobroAbierto: estado.modalCobroAbierto,
        })
        fijarResaltados(ev.resaltarIDs)
        if (ev.sonar) audio.ok()
      }
      return
    }

    if (m.tipo === 'cobros_recibidos_estado') {
      versionWS++
      try {
        const cta = estadoCuentaCobrosDeJSON(datos)
        if (!cta.verCobros) {
          estado.cuentas = estado.cuentas.filter((x) => x.cuentaCobroId !== cta.cuentaCobroId)
        } else {
          const idx = estado.cuentas.findIndex((x) => x.cuentaCobroId === cta.cuentaCobroId)
          estado.cuentas =
            idx >= 0
              ? estado.cuentas.map((x, i) => (i === idx ? cta : x))
              : [...estado.cuentas, cta]
        }
      } catch {
        // Evento malformado: ignorar.
      }
    }
  }

  function fijarModalCobroAbierto(abierto: boolean): void {
    estado.modalCobroAbierto = abierto
  }

  function limpiar(): void {
    lectura++
    versionWS++
    limpiarTimer()
    estado.cobros = []
    estado.cuentas = []
    estado.resaltados = []
    estado.cargando = false
    estado.actualizando = false
    estado.error = null
    estado.modalCobroAbierto = false
  }

  return {
    get estado() {
      return estado
    },
    cargar,
    actualizar,
    alMensajeWS,
    fijarModalCobroAbierto,
    limpiar,
  }
}

export const cobrosRecibidos = crearEstadoCobrosRecibidos(
  crearClienteCobrosRecibidos(api),
  crearAudioWeb(),
)
