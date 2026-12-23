// Estado de la IA para las pantallas de lectura (RF-41, RF-17): si está prendida, si hay clave y cuántas lecturas se
// usaron hoy (GET /api/ia/estado, N14). Solo lectura: el tope lo aplica el backend.
import type { Api } from './api'

export interface Uso {
  usadas: number
  tope: number
}

export interface UsoIA {
  habilitada: boolean
  clave: 'configurada' | 'falta' | 'danada'
  boletas: Uso | null
  listas: Uso | null
  fondos: Uso | null
}

interface EstadoJSON {
  habilitada: boolean
  clave: UsoIA['clave']
  uso?: { boletas?: Uso; listas?: Uso; fondos?: Uso }
}

export async function estadoUsoIA(api: Api): Promise<UsoIA> {
  const r = await api.pedir<EstadoJSON>('GET', '/api/ia/estado')
  return { habilitada: r.habilitada, clave: r.clave, boletas: r.uso?.boletas ?? null, listas: r.uso?.listas ?? null, fondos: r.uso?.fondos ?? null }
}

export interface MotivoSinLectura {
  codigo: 'ia_desactivada' | 'ia_sin_clave' | 'tope_lecturas'
  titulo: string
  texto: string
}

/** Por qué no se puede leer, antes de intentarlo (así no se gasta una lectura). null = se puede. */
export function motivoSinLectura(u: UsoIA, que: 'boletas' | 'listas'): MotivoSinLectura | null {
  if (!u.habilitada) return { codigo: 'ia_desactivada', titulo: 'La IA está apagada.', texto: 'Prendela en Configuración › Asistente e IA.' }
  if (u.clave !== 'configurada') return { codigo: 'ia_sin_clave', titulo: 'Falta cargar la clave de la IA.', texto: 'Cargala en Configuración › Asistente e IA.' }
  const uso = u[que]
  if (uso !== null && uso.usadas >= uso.tope) return { codigo: 'tope_lecturas', titulo: `Llegaste al tope de ${uso.tope} lecturas de hoy.`, texto: 'Mañana se renueva.' }
  return null
}
