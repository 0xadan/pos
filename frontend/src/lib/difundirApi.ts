// Funciones que el lienzo 00f4 dibuja en «Difundir ofertas › WhatsApp» y que el backend todavía no tiene (decisión del Dueño,
// 2026-12-20): la pantalla está completa y cada llamada devuelve el error «Todavía no está disponible.» sin tocar la red.
// Cada una está explicada (artboard, endpoint propuesto) en docs/tareas/BACKEND-PENDIENTE.md.
import { ErrorApi } from './api'
import { MENSAJE_NO_DISPONIBLE } from './gestionPanelesApi'

function noDisponible(): never {
  throw new ErrorApi('no_disponible', MENSAJE_NO_DISPONIBLE, 501)
}

export interface PropuestaIA {
  texto: string
  plantilla: string
  fotosProductoIds: number[]
}

export interface ClienteDifundir {
  /** ProdPublicar: una sola pieza con varias ofertas tildadas (plantillas Combo y Grilla). */
  piezaConVarias(ofertaIds: number[]): Promise<{ publicacionId: number }>
  /** ProdPublicar «Proponer con IA»: texto, plantilla y orden con las fotos de los productos (usa 1 consulta del cupo diario). */
  proponerConIA(ofertaIds: number[]): Promise<PropuestaIA>
  /** ProdPublicar «+ Otra foto del catálogo»: suma la foto sin fondo de otro producto a la pieza. */
  sumarFotoDelCatalogo(productoId: number): Promise<void>
  /** ProdPublicar «Colores» y «+ Guardar este»: guarda el diseño (plantilla y colores) con un nombre propio. */
  guardarDiseno(p: { nombre: string; plantilla: string; colores: string }): Promise<{ id: number }>
}

export function crearClienteDifundir(): ClienteDifundir {
  return {
    // PENDIENTE-BACKEND (ver docs/tareas/BACKEND-PENDIENTE.md)
    async piezaConVarias() {
      return noDisponible()
    },
    // PENDIENTE-BACKEND (ver docs/tareas/BACKEND-PENDIENTE.md)
    async proponerConIA() {
      return noDisponible()
    },
    // PENDIENTE-BACKEND (ver docs/tareas/BACKEND-PENDIENTE.md)
    async sumarFotoDelCatalogo() {
      return noDisponible()
    },
    // PENDIENTE-BACKEND (ver docs/tareas/BACKEND-PENDIENTE.md)
    async guardarDiseno() {
      return noDisponible()
    },
  }
}
