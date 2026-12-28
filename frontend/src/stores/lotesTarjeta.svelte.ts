// Lotes de tarjeta (RN-22): uno solo para la pestaña de Cobros y su pantalla. Solo se pide con el Dueño (RN-21).
import { crearClienteLotes, type LotesTarjeta } from '../lib/lotesTarjeta'
import { crearVigencia } from '../lib/vigencia'
import { api } from './sesion.svelte'

export const clienteLotes = crearClienteLotes(api)

const estado = $state<LotesTarjeta & { cargado: boolean; error: boolean }>({ huboLotes: false, porControlar: [], controlados: [], cargado: false, error: false })
const vigencia = crearVigencia()

export const lotesTarjeta = {
  get estado() {
    return estado
  },
  /** Si falla queda lo último que se supo. */
  async cargar(): Promise<void> {
    const token = vigencia.nueva()
    try {
      const r = await clienteLotes.listar()
      if (vigencia.esVigente(token)) Object.assign(estado, r, { cargado: true, error: false })
    } catch {
      if (vigencia.esVigente(token)) estado.error = true
    }
  },
}
