// Confirmación de «Descartar» dentro de «Tickets en espera» (N1). La escribe ModalEspera y la lee operacionesCaja:
// con la pregunta abierta, Enter descarta y Esc vuelve a la lista (RN-15), sin pasar por CajaPC.
import { mensajeError } from '../lib/api'
import { formatearHoraEspera } from '../lib/espera'
import { crearAudioWeb } from '../lib/audio'
import type { MotivoCancelar } from '../lib/cancelarTicket'
import { descartarEnEspera, recuperarDescartado } from '../lib/descartarEsperaApi'
import type { VentaTicket } from '../lib/ticket'
import { espera } from './espera.svelte'
import { api } from './sesion.svelte'

/** El mismo plazo que el backend (`PlazoRecuperar`). */
const PLAZO_DESHACER_MS = 10 * 60_000

function crearDescarteEspera() {
  const audio = crearAudioWeb()
  let pendiente = $state.raw<VentaTicket | null>(null)
  let motivo = $state<MotivoCancelar | null>(null)
  let enviando = $state(false)
  let error = $state<string | null>(null)
  let deshaciendo = false
  // El «Deshacer» vale 10 minutos y en el mismo turno (ADR 0106): pasado eso, el aviso se va solo (F-019).
  let vence: ReturnType<typeof setTimeout> | undefined
  let turnoVisto: number | null | undefined
  let descartado = $state.raw<{ id: number; hora: string; totalCentavos: number; error: string | null } | null>(null)

  function limpiar(): void {
    pendiente = null
    motivo = null
    error = null
  }

  return {
    /** El último descartado, mientras se pueda deshacer. */
    get descartado() {
      return descartado
    },
    olvidar(): void {
      clearTimeout(vence)
      descartado = null
    },
    /** El turno de la caja, ya conocido (null: sin turno). Si cambió, lo descartado ya no se recupera. */
    alCambiarTurno(turnoId: number | null): void {
      if (turnoVisto !== undefined && turnoVisto !== turnoId) this.olvidar()
      turnoVisto = turnoId
    },
    async deshacer(): Promise<void> {
      const d = descartado
      if (d === null || deshaciendo) return
      deshaciendo = true
      try {
        await recuperarDescartado(api, d.id)
        descartado = null
        await espera.cargar()
      } catch (e) {
        audio.error()
        descartado = { ...d, error: mensajeError(e) }
      } finally {
        deshaciendo = false
      }
    },
    get pendiente(): VentaTicket | null {
      return pendiente
    },
    get motivo(): MotivoCancelar | null {
      return motivo
    },
    get enviando(): boolean {
      return enviando
    },
    get error(): string | null {
      return error
    },
    preguntar(t: VentaTicket): void {
      if (enviando) return
      limpiar()
      pendiente = t
    },
    elegir(m: MotivoCancelar): void {
      motivo = m
      error = null
    },
    cancelar(): void {
      if (!enviando) limpiar()
    },
    async confirmar(): Promise<void> {
      if (pendiente === null || enviando) return
      if (motivo === null) {
        audio.error()
        error = 'Elegí por qué se descarta.'
        return
      }
      enviando = true
      error = null
      try {
        await descartarEnEspera(api, pendiente.id, motivo)
        descartado = { id: pendiente.id, hora: formatearHoraEspera(pendiente.fechaHora), totalCentavos: pendiente.totalFinalCentavos, error: null }
        clearTimeout(vence)
        vence = setTimeout(() => (descartado = null), PLAZO_DESHACER_MS)
        limpiar()
        await espera.cargar()
      } catch (e) {
        audio.error()
        error = mensajeError(e)
      } finally {
        enviando = false
      }
    },
  }
}

export const descarteEspera = crearDescarteEspera()
