// Lámina 04f §9: qué se dice cuando no se pudo guardar o imprimir en la vista simple.
import { ErrorApi } from '../../lib/api'
import type { NombreIcono } from '../iconos'

export interface FalloSimple {
  icono: NombreIcono
  titulo: string
  texto: string
  /** «Probar de nuevo»: manda lo mismo, con la misma clave. */
  probar: boolean
}

const ADELANTADO: Record<string, string> = {
  ya_no_es_borrador: 'El Dueño ya la activó. No se puede cambiar.',
  pedido_no_editable: 'El Dueño ya lo mandó. No se puede cambiar.',
}

export function falloSimple(e: unknown, que: 'guardar' | 'imprimir' = 'guardar'): FalloSimple {
  const titulo = que === 'imprimir' ? 'No se mandó a imprimir' : 'No se guardó'
  const sigue = 'Lo que cargaste sigue acá.'
  if (e instanceof ErrorApi && e.codigo === 'sin_conexion') return { icono: 'sinred', titulo, texto: `No hay conexión con el local. ${sigue}`, probar: true }
  if (e instanceof ErrorApi && e.codigo === 'sin_permiso') return { icono: 'apagado', titulo: 'Esto lo hace solo el Dueño', texto: '', probar: false }
  // El Dueño se adelantó: no hay nada para reintentar.
  if (e instanceof ErrorApi && e.codigo in ADELANTADO) return { icono: 'apagado', titulo, texto: ADELANTADO[e.codigo], probar: false }
  const fallo = que === 'imprimir' ? titulo : 'No se pudo guardar'
  // Un rechazo con motivo: repetirlo da lo mismo.
  if (e instanceof ErrorApi && e.estado >= 400 && e.estado < 500) return { icono: 'error', titulo: fallo, texto: e.message, probar: false }
  return { icono: 'error', titulo: fallo, texto: sigue, probar: true }
}
