// Cliente de la API del turno de caja (RF-20). El fondo viaja como entero en
// centavos (RNF-12). Sin reintentos: un error de red en la apertura no se
// repite a ciegas. T-PC1-09.
import { ErrorApi, MENSAJE_GENERICO, type Api } from './api'
import { MAX_IMPORTE_CENTAVOS } from './dinero'
import { mapearNota, type NotaTurno, type NotaTurnoJSON } from './notasTurnoApi'

export interface Turno {
  id: number
  estado: 'ABIERTO' | 'CERRADO'
  fondoFijoCentavos: number
  /** Tal cual del backend (UTC, "…000Z"). */
  apertura: string
  usuario: { id: number; nombre: string }
  dispositivo: { id: number; nombre: string }
}

/** Apertura: el turno y las notas pendientes que dejó el turno anterior (RF-91). */
export interface AperturaTurno {
  turno: Turno
  notasPendientes: NotaTurno[]
}

export interface ClienteTurno {
  obtener(): Promise<Turno | null>
  abrir(fondoFijoCentavos: number): Promise<AperturaTurno>
}

interface TurnoJSON {
  id: number
  estado: 'ABIERTO' | 'CERRADO'
  fondo_fijo_centavos: number
  apertura: string
  usuario: { id: number; nombre: string }
  dispositivo: { id: number; nombre: string }
}

interface RespuestaTurno {
  turno: TurnoJSON | null
  notas_pendientes?: NotaTurnoJSON[] | null
}

const MENSAJE_FONDO = 'El fondo fijo tiene que ser un importe entre $0 y $100.000.000.'

function mapear(t: TurnoJSON): Turno {
  return {
    id: t.id,
    estado: t.estado,
    fondoFijoCentavos: t.fondo_fijo_centavos,
    apertura: t.apertura,
    usuario: { id: t.usuario.id, nombre: t.usuario.nombre },
    dispositivo: { id: t.dispositivo.id, nombre: t.dispositivo.nombre },
  }
}

export function crearClienteTurno(api: Api): ClienteTurno {
  return {
    async obtener() {
      const r = await api.pedir<RespuestaTurno>('GET', '/api/caja/turno')
      return r.turno === null ? null : mapear(r.turno)
    },
    async abrir(fondoFijoCentavos) {
      if (!Number.isSafeInteger(fondoFijoCentavos) || fondoFijoCentavos < 0 || fondoFijoCentavos > MAX_IMPORTE_CENTAVOS) {
        throw new ErrorApi('datos_invalidos', MENSAJE_FONDO, 0)
      }
      const r = await api.pedir<RespuestaTurno>('POST', '/api/caja/turno/apertura', {
        fondo_fijo_centavos: fondoFijoCentavos,
      })
      if (r.turno === null) throw new ErrorApi('error_interno', MENSAJE_GENERICO, 0)
      return { turno: mapear(r.turno), notasPendientes: (r.notas_pendientes ?? []).map(mapearNota) }
    },
  }
}
