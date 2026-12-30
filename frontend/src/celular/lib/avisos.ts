// El aviso flotante (5 s) y lo que pasa con la etiqueta después de guardar un precio o un alta.
import { ErrorApi, mensajeError } from '../../lib/api'
import type { ProductosCelular } from './productosCelular'

export interface Aviso {
  texto: string
  deshacer?: () => void
}

export type Avisar = (texto: string, deshacer?: () => void) => void

export const DURA_AVISO_MS = 5000
/** La vuelta que hace la propia acción (a Productos después de guardar) llega enseguida: esa no lo cierra. */
export const VUELTA_PROPIA_MS = 500

export function crearAvisoFlotante(mostrar: (a: Aviso | null) => void, ahora: () => number = () => Date.now()) {
  let desde = 0
  let reloj: ReturnType<typeof setTimeout> | undefined
  function cerrar(): void {
    clearTimeout(reloj)
    mostrar(null)
  }
  const avisar: Avisar = (texto, deshacer) => {
    clearTimeout(reloj)
    desde = ahora()
    mostrar({ texto, deshacer })
    reloj = setTimeout(cerrar, DURA_AVISO_MS)
  }
  return {
    avisar,
    cerrar,
    /** Cambió la pantalla. */
    navego(): void {
      if (ahora() - desde > VUELTA_PROPIA_MS) cerrar()
    },
  }
}

export const SUBE_SOLO = 'Sube solo al volver la conexión'
export const YA_SUBIO = 'Ya salió para la PC. No se puede deshacer desde acá.'

export const SIN_IMPRIMIR = 'No se pudo imprimir. Quedó en Imprimir.'

/** null si no salieron todas; si salieron, lo que haya que avisar (o ''). Nunca rechaza: la etiqueta queda en la cola. */
export async function imprimirYa(productos: ProductosCelular, ids: number[]): Promise<string | null> {
  try {
    const r = await productos.imprimirEtiquetas(ids)
    return r.fallidaId === null ? (r.aviso ?? '') : null
  } catch {
    return null
  }
}

export function textoFallo(e: unknown, sinConexion = 'Sin conexión con el local.'): string {
  // Lámina 04f «Sin permiso».
  if (e instanceof ErrorApi && e.codigo === 'sin_permiso' && e.message.startsWith('Un encargado')) return 'Esto lo hace solo el Dueño'
  return e instanceof ErrorApi && e.codigo === 'sin_conexion' ? sinConexion : mensajeError(e)
}
