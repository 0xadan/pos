// Ventas hechas sin sistema que siguen en un celular (RN-28.9, CP-121). El Cierre Z lo avisa y no se frena.
import type { Api } from './api'
import { formatearPantalla } from './dinero'

interface AvisoJSON {
  con_ventas: { nombre: string; cantidad: number; total_centavos: number; dado_de_baja: boolean }[]
  sin_conectar: string[]
}

export interface AvisoCelular {
  titulo: string
  texto: string
}

export async function avisosDeCelulares(api: Api): Promise<AvisoCelular[]> {
  const r = await api.pedir<AvisoJSON>('GET', '/api/caja/ventas-en-celulares')
  return [
    ...r.con_ventas.map((c) => ({
      titulo: `«${c.nombre}${c.dado_de_baja ? ' (dado de baja)' : ''}» tiene ${c.cantidad === 1 ? '1 venta' : `${c.cantidad} ventas`} sin pasar por ${formatearPantalla(c.total_centavos)}.`,
      texto: `${c.cantidad === 1 ? 'Pasala' : 'Pasalas'} desde ese celular. Si cerrás antes, ${c.cantidad === 1 ? 'entra' : 'entran'} en el turno que sigue.`,
    })),
    ...r.sin_conectar.map((nombre) => ({ titulo: `«${nombre}» no se conectó desde que volvió el sistema.`, texto: 'Puede tener ventas guardadas.' })),
  ]
}
