// «Publicar en WhatsApp» con varias ofertas, fotos del catálogo y texto con IA (RF-57, RF-73, RF-85; lámina P-WhatsApp;
// contratos en docs/tareas/BACKEND-PENDIENTE.md, «Difundir ofertas › WhatsApp»). Solo Dueño. «+ Guardar este» (diseños) quedó
// afuera del rediseño a propósito: la función sigue como estaba y no se usa.
import { ErrorApi, MENSAJE_GENERICO, type Api } from './api'
import { MENSAJE_NO_DISPONIBLE } from './gestionPanelesApi'
import { mapearPublicacion, type Publicacion } from './publicacionApi'

export interface FotoCatalogo {
  productoId: number
  nombre: string
  fotoUrl: string | null
}

export interface PiezaVarias {
  titulo: string
  texto: string
  ofertas: Publicacion[]
  fotos: FotoCatalogo[]
}

export interface PropuestaIA {
  texto: string
  cupo: { usados: number; total: number }
}

export interface ClienteDifundir {
  /** Una sola pieza con varias ofertas vigentes (1 a 6) y, si hay, fotos de otros productos. No guarda nada. */
  piezaConVarias(ofertaIds: number[], productoIds?: number[]): Promise<PiezaVarias>
  /** Fotos del catálogo para una pieza de una sola oferta. */
  sumarFotoDelCatalogo(ofertaId: number, productoIds: number[]): Promise<FotoCatalogo[]>
  /** Texto propuesto por la IA (cuenta en el cupo del día; pide el Dueño verificado). */
  proponerConIA(ofertaIds: number[]): Promise<PropuestaIA>
  guardarDiseno(p: { nombre: string; plantilla: string; colores: string }): Promise<{ id: number }>
}

function invalida(): never {
  throw new ErrorApi('error_interno', MENSAJE_GENERICO, 200)
}
function objeto(v: unknown): Record<string, unknown> {
  if (typeof v !== 'object' || v === null || Array.isArray(v)) invalida()
  return v as Record<string, unknown>
}
function texto(v: unknown): string {
  if (typeof v !== 'string') invalida()
  return v
}
function entero(v: unknown): number {
  if (typeof v !== 'number' || !Number.isSafeInteger(v)) invalida()
  return v
}
function lista(v: unknown): unknown[] {
  if (v === null || v === undefined) return []
  if (!Array.isArray(v)) invalida()
  return v
}
function foto(v: unknown): FotoCatalogo {
  const o = objeto(v)
  const u = o.foto_url === null || o.foto_url === undefined ? null : texto(o.foto_url)
  // Solo rutas del mismo origen: una foto ajena contaminaría el canvas.
  return { productoId: entero(o.producto_id), nombre: texto(o.nombre), fotoUrl: u !== null && u.startsWith('/') && !u.startsWith('//') ? u : null }
}

export function crearClienteDifundir(api: Api): ClienteDifundir {
  return {
    async piezaConVarias(ofertaIds, productoIds = []) {
      const cuerpo = { oferta_ids: ofertaIds, ...(productoIds.length > 0 ? { producto_ids: productoIds } : {}) }
      const o = objeto(await api.pedir<unknown>('POST', '/api/ofertas/publicacion', cuerpo))
      return { titulo: texto(o.titulo), texto: texto(o.texto), ofertas: lista(o.ofertas).map(mapearPublicacion), fotos: lista(o.fotos).map(foto) }
    },
    async sumarFotoDelCatalogo(ofertaId, productoIds) {
      const o = objeto(await api.pedir<unknown>('GET', `/api/ofertas/${ofertaId}/publicacion?producto_ids=${productoIds.join(',')}`))
      return lista(o.fotos).map(foto)
    },
    async proponerConIA(ofertaIds) {
      const o = objeto(await api.pedir<unknown>('POST', '/api/ofertas/publicacion/texto-ia', { oferta_ids: ofertaIds }))
      const c = objeto(o.cupo)
      return { texto: texto(o.texto), cupo: { usados: entero(c.usados), total: entero(c.total) } }
    },
    // Los diseños guardados quedaron afuera a propósito: no se usa.
    async guardarDiseno() {
      throw new ErrorApi('no_disponible', MENSAJE_NO_DISPONIBLE, 501)
    },
  }
}
