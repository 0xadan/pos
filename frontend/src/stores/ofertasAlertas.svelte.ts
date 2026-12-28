// Ofertas bajo el piso de margen (CP-60, RN-25): cuántas son y cuáles, desde GET /api/ofertas/alertas. Alimenta el
// contador de la barra de gestión, el aviso de la lista y la ficha. Descarta respuestas viejas; si falla, queda
// lo último que se vio (o 0) y no avisa: el aviso es una ayuda, no bloquea nada.
import { crearClienteOfertasApi, type ClienteOfertasApi } from '../lib/ofertasApi'
import { api } from './sesion.svelte'

export function crearOfertasAlertas(cliente: ClienteOfertasApi) {
  const estado = $state<{ ids: number[]; titulos: string[] }>({ ids: [], titulos: [] })
  let lectura = 0

  async function cargar(): Promise<void> {
    const mia = ++lectura
    try {
      const a = await cliente.alertas()
      if (mia === lectura) {
        estado.ids = a.map((x) => x.ofertaId)
        estado.titulos = a.map((x) => x.titulo)
      }
    } catch {
      // sin aviso
    }
  }

  return {
    get cantidad(): number {
      return estado.ids.length
    },
    get ids(): readonly number[] {
      return estado.ids
    },
    get titulos(): readonly string[] {
      return estado.titulos
    },
    cargar,
  }
}

export const clienteOfertas: ClienteOfertasApi = crearClienteOfertasApi(api)
export const ofertasAlertas = crearOfertasAlertas(clienteOfertas)
