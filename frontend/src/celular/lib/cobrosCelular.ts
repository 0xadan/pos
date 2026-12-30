// Cobros recibidos en el celular (RF-81, lámina 04e): solo para mirar.
import type { Api } from '../../lib/api'
import { crearClienteCobrosRecibidos, type CobroRecibido } from '../../lib/cobrosRecibidos'
import { categoriaCobro } from '../../lib/cobrosRecibidosVista'
import { esHoyAR } from '../../lib/fechaAR'

export type FiltroCobros = 'hoy' | 'revisar'

export function cobrosDe(cobros: CobroRecibido[], filtro: FiltroCobros, ahora: Date = new Date()): CobroRecibido[] {
  return cobros.filter((c) => (filtro === 'hoy' ? esHoyAR(new Date(c.fechaPago), ahora) : categoriaCobro(c) === 'revisar'))
}

/** Los de las cuentas que se consultan. */
export async function cargarCobros(api: Api): Promise<CobroRecibido[]> {
  const r = await crearClienteCobrosRecibidos(api).listar()
  const miradas = new Set(r.cuentas.filter((c) => c.verCobros).map((c) => c.cuentaCobroId))
  return r.cobros.filter((c) => miradas.has(c.cuentaCobroId)).sort((a, b) => b.fechaPago.localeCompare(a.fechaPago) || b.id - a.id)
}
