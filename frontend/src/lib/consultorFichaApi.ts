// Datos extra de la ficha del consultor de precios (lienzo CajaConsultor 00f4): stock, grupo de precio y
// oferta vigente. El backend todavía no los devuelve con la consulta.
import { ErrorPendienteBackend } from './pendienteBackend'

export interface FichaExtraConsultor {
  /** «18» o «3,400 kg»; null si el producto no controla stock. */
  stock: string | null
  /** Nombre del grupo de precio (RF-93); null si no está en uno. */
  grupo: string | null
  /** «2 × $5.800 hasta el 31/12»; null sin oferta vigente. */
  oferta: string | null
}

// PENDIENTE-BACKEND (ver docs/tareas/BACKEND-PENDIENTE.md): GET /api/caja/consultor/{codigo}/extra
export async function consultarFichaExtra(_codigo: string): Promise<FichaExtraConsultor> {
  throw new ErrorPendienteBackend()
}
