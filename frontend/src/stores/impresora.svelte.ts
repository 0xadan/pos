// Estado de la impresora en la caja: resultado de P (reimprimir el último
// ticket, RF-47) y último aviso WS de este dispositivo por objeto (ticket y
// cajón y caja; RF-39, RF-47, T-PC1-18). El aviso no bloquea: solo se muestra. Una falla nueva
// suena error una vez (RF-31). Importar el módulo no hace pedidos.
// Plan T-PC1-17, tanda 3; revisión ronda 1.
import { mensajeError } from '../lib/api'
import { crearAudioWeb, type ReproductorAudio } from '../lib/audio'
import {
  crearClienteImpresora,
  leerAvisoImpresora,
  mensajeReimprimiendo,
  type AvisoImpresora,
  type ClienteImpresora,
  type ObjetoImpresora,
} from '../lib/impresora'
import type { EstadoConexion, MensajeWS } from '../lib/ws'
import { api } from './sesion.svelte'

const OBJETOS: readonly ObjetoImpresora[] = ['ticket', 'cajon', 'caja']
/** El corte se nota un poco después de que pasa: lo avisado en estos segundos de antes también se pudo perder. */
const MARGEN_CORTE_S = 5

export interface EstadoImpresoraDatos {
  enviando: boolean
  mensaje: { texto: string; error: boolean } | null
  avisos: Record<ObjetoImpresora, AvisoImpresora | null>
}

export interface EstadoImpresora {
  readonly estado: EstadoImpresoraDatos
  reimprimirUltimo(): Promise<boolean>
  alMensajeWS(m: MensajeWS, dispositivoId: number | null): void
  /** Después de un corte pregunta cómo quedó la impresora: un aviso que se perdió no se repite. */
  alCambiarConexion(e: EstadoConexion, dispositivoId: number | null): void
  cerrarMensaje(): void
  cerrarAviso(objeto: ObjetoImpresora): void
}

/** `ahora` en milisegundos, que no salte si se corrige la hora de la PC. */
export function crearEstadoImpresora(cliente: ClienteImpresora, audio: ReproductorAudio, ahora: () => number = () => performance.now()): EstadoImpresora {
  const estado = $state<EstadoImpresoraDatos>({ enviando: false, mensaje: null, avisos: { ticket: null, cajon: null, caja: null } })
  /** Cuándo se cortó la conexión; sigue puesto hasta poder preguntar. */
  let corteDesde: number | null = null
  /** Cambios de cada objeto: lo que llega o se cierra mientras se pregunta es más nuevo que la respuesta. */
  const novedades: Record<ObjetoImpresora, number> = { ticket: 0, cajon: 0, caja: 0 }
  const cerradoEn: Record<ObjetoImpresora, number> = { ticket: -Infinity, cajon: -Infinity, caja: -Infinity }

  function mostrar(aviso: AvisoImpresora): void {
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
  }

  async function releer(dispositivoId: number, desde: number): Promise<void> {
    const antes = { ...novedades }
    let vigentes
    try {
      vigentes = await cliente.avisos()
    } catch {
      return // el corte sigue anotado: se pregunta en la próxima conexión
    }
    if (corteDesde !== desde) return
    corteDesde = null
    const corteS = (ahora() - desde) / 1000 + MARGEN_CORTE_S
    for (const objeto of OBJETOS) {
      if (novedades[objeto] !== antes[objeto]) continue
      const v = vigentes.find((x) => x.aviso.objeto === objeto && x.aviso.dispositivoId === dispositivoId)
      // Sin falla vigente, lo que se reintentaba salió. Uno final queda hasta que lo cierren.
      if (v === undefined) {
        if (estado.avisos[objeto]?.estado === 'reintentando') estado.avisos[objeto] = null
      }
      // Uno de antes del corte ya se había visto: si no está, es que lo cerraron.
      // Lo mismo si lo cerraron durante el corte (el servidor redondea los segundos para abajo).
      else if (v.haceSegundos <= corteS && v.haceSegundos + 1 < (ahora() - cerradoEn[objeto]) / 1000) mostrar(v.aviso)
    }
  }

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
      novedades[aviso.objeto]++
      if (aviso.estado === 'ok') {
        estado.avisos[aviso.objeto] = null
        return
      }
      mostrar(aviso)
    },

    alCambiarConexion(e, dispositivoId) {
      if (e === 'sin_conexion') corteDesde ??= ahora()
      else if (e === 'conectado' && corteDesde !== null && dispositivoId !== null) void releer(dispositivoId, corteDesde)
    },

    cerrarMensaje() {
      estado.mensaje = null
    },

    cerrarAviso(objeto) {
      novedades[objeto]++
      cerradoEn[objeto] = ahora()
      estado.avisos[objeto] = null
    },
  }
}

export const impresora = crearEstadoImpresora(crearClienteImpresora(api), crearAudioWeb())
