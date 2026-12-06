// Estado de la impresora en la caja: resultado de P (reimprimir el último
// ticket, RF-47) y último aviso WS de este dispositivo por objeto (ticket y
// cajón y caja; RF-39, RF-47, T-PC1-18). El aviso no bloquea: solo se muestra. Una falla nueva
// suena error una vez (RF-31). Importar el módulo no hace pedidos.
// Plan T-PC1-17, tanda 3; revisión ronda 1.
import { ErrorApi, MENSAJE_GENERICO, MENSAJE_SIN_CONEXION } from '../lib/api'
import { crearAudioWeb, type ReproductorAudio } from '../lib/audio'
import {
  crearClienteImpresora,
  leerAvisoImpresora,
  mensajeReimprimiendo,
  type AvisoImpresora,
  type ClienteImpresora,
  type ObjetoImpresora,
} from '../lib/impresora'
import type { MensajeWS } from '../lib/ws'
import { api } from './sesion.svelte'

export interface EstadoImpresoraDatos {
  enviando: boolean
  mensaje: { texto: string; error: boolean } | null
  avisos: Record<ObjetoImpresora, AvisoImpresora | null>
}

export interface EstadoImpresora {
  readonly estado: EstadoImpresoraDatos
  reimprimirUltimo(): Promise<boolean>
  alMensajeWS(m: MensajeWS, dispositivoId: number | null): void
  cerrarMensaje(): void
  cerrarAviso(objeto: ObjetoImpresora): void
}

function mensajeError(e: unknown): string {
  if (e instanceof ErrorApi) {
    return e.codigo === 'sin_conexion' ? MENSAJE_SIN_CONEXION : e.message
  }
  return MENSAJE_GENERICO
}

export function crearEstadoImpresora(cliente: ClienteImpresora, audio: ReproductorAudio): EstadoImpresora {
  const estado = $state<EstadoImpresoraDatos>({ enviando: false, mensaje: null, avisos: { ticket: null, cajon: null, caja: null } })

  return {
    get estado() {
      return estado
    },

    async reimprimirUltimo() {
      if (estado.enviando) {
        audio.error()
        return false
      }
      estado.enviando = true
      try {
        const r = await cliente.reimprimirUltimo()
        estado.mensaje = { texto: mensajeReimprimiendo(r.numeroTicket), error: false }
        audio.ok()
        return true
      } catch (e) {
        estado.mensaje = { texto: mensajeError(e), error: true }
        audio.error()
        return false
      } finally {
        estado.enviando = false
      }
    },

    alMensajeWS(m, dispositivoId) {
      if (dispositivoId === null) return
      const aviso = leerAvisoImpresora(m)
      if (aviso === null || aviso.dispositivoId !== dispositivoId) return
      if (aviso.estado === 'ok') {
        estado.avisos[aviso.objeto] = null
        return
      }
      // Suena si es una falla nueva para ese objeto: no había aviso, cambió el
      // estado (reintentando → descartado), es otro ticket o, en caja (todas
      // con numero_ticket 0), cambió el mensaje (retiro y después Cierre Z).
      const previo = estado.avisos[aviso.objeto]
      if (
        previo === null ||
        previo.estado !== aviso.estado ||
        previo.numeroTicket !== aviso.numeroTicket ||
        (aviso.objeto === 'caja' && previo.mensaje !== aviso.mensaje)
      ) {
        audio.error()
      }
      estado.avisos[aviso.objeto] = aviso
    },

    cerrarMensaje() {
      estado.mensaje = null
    },

    cerrarAviso(objeto) {
      estado.avisos[objeto] = null
    },
  }
}

export const impresora = crearEstadoImpresora(crearClienteImpresora(api), crearAudioWeb())
