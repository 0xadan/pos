// Estado del turno de caja (RF-20). El backend es la fuente de verdad: se
// pide al montar la caja y cada vez que la conexión en vivo vuelve (RNF-03:
// al reconectar se pide el estado completo). Ante 409 turno_abierto se
// recarga (otra pantalla abrió). La apertura no se manda dos veces mientras
// espera. Importar este módulo no hace pedidos. T-PC1-09.
import { ErrorApi } from '../lib/api'
import type { NotaTurno } from '../lib/notasTurnoApi'
import { crearClienteTurno, type ClienteTurno, type Turno } from '../lib/turno'
import type { EstadoConexion } from '../lib/ws'
import { api } from './sesion.svelte'

export type CargaTurno = 'cargando' | 'sin_turno' | 'abierto' | 'error'

export interface EstadoTurno {
  readonly estado: { carga: CargaTurno; turno: Turno | null; enviando: boolean }
  cargar(): Promise<void>
  alCambiarConexion(e: EstadoConexion): void
  abrir(fondoFijoCentavos: number): Promise<NotaTurno[]>
}

export function crearEstadoTurno(cliente: ClienteTurno): EstadoTurno {
  const estado = $state<{ carga: CargaTurno; turno: Turno | null; enviando: boolean }>({
    carga: 'cargando',
    turno: null,
    enviando: false,
  })
  // Solo la última lectura pedida se aplica (dos GET cruzados no se pisan).
  let lectura = 0
  let conexionPrevia: EstadoConexion | null = null
  let enCurso: Promise<NotaTurno[]> | null = null

  function aplicar(t: Turno | null): void {
    estado.turno = t
    estado.carga = t !== null && t.estado === 'ABIERTO' ? 'abierto' : 'sin_turno'
  }

  async function cargar(): Promise<void> {
    const mia = ++lectura
    try {
      const t = await cliente.obtener()
      if (mia === lectura) aplicar(t)
    } catch {
      if (mia === lectura) estado.carga = 'error'
    }
  }

  async function enviar(fondo: number): Promise<NotaTurno[]> {
    try {
      const a = await cliente.abrir(fondo)
      lectura++ // una lectura vieja en vuelo no pisa el turno recién abierto
      aplicar(a.turno)
      return a.notasPendientes
    } catch (e) {
      if (e instanceof ErrorApi && e.codigo === 'turno_abierto') await cargar()
      throw e
    } finally {
      estado.enviando = false
      enCurso = null
    }
  }

  return {
    get estado() {
      return estado
    },
    cargar,
    alCambiarConexion(e) {
      const previa = conexionPrevia
      conexionPrevia = e
      if (e === 'conectado' && previa !== 'conectado') void cargar()
    },
    abrir(fondo) {
      if (enCurso !== null) return enCurso
      estado.enviando = true
      enCurso = enviar(fondo)
      return enCurso
    },
  }
}

/** Instancia de la app, con la api de la sesión. */
export const turno = crearEstadoTurno(crearClienteTurno(api))
