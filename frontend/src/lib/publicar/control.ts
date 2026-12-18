// Lógica del modal «Publicar» (RF-57, HU-11; T-PC5-02), sin DOM ni Svelte: el modal solo pinta el estado que avisa
// `alCambiar`. Qué hace: carga la oferta, copia imagen y texto, y marca la oferta como publicada al primer éxito
// (copiar imagen o texto, o abrir WhatsApp Web) mientras no esté FINALIZADA. Un solo pedido «publicada» a la vez, nunca
// reintenta; si el POST falla por la red no avisa (la copia ya se hizo). El mensaje del 409 no se muestra.
import { ErrorApi } from '../api'
import type { ClientePublicacion, Publicacion } from '../publicacionApi'
import { avisoEstado } from './textos'

export interface AvisoPublicar {
  tono: 'aviso' | 'error'
  texto: string
  /** Solo el error de carga ofrece «Reintentar». */
  reintentar?: boolean
}

export interface EstadoPublicar {
  carga: 'cargando' | 'lista' | 'error'
  publicacion: Publicacion | null
  /** `nombre_fantasia` ('' si no cargó o no hay). */
  comercio: string
  /** `publicadaEn` vigente (RFC 3339) o null. */
  publicadaEn: string | null
  imagenCopiada: boolean
  textoCopiado: boolean
  enLinea: boolean
  /** El 409 `oferta_finalizada` llegó con el modal abierto. */
  finalizada: boolean
  /** Falla de la última copia, si la hubo. */
  falloCopia: 'imagen' | 'texto' | null
}

export interface DependenciasPublicar {
  cliente: ClientePublicacion
  ofertaId: number
  obtenerComercio: () => Promise<string>
  /** Dibuja la pieza elegida y la copia como PNG al portapapeles; false si algo falló. */
  copiarImagen: () => Promise<boolean>
  copiarTexto: (texto: string) => Promise<boolean>
  enLinea: () => boolean
  alCambiar: (e: EstadoPublicar) => void
}

export function crearControlPublicar(dep: DependenciasPublicar) {
  let e: EstadoPublicar = {
    carga: 'cargando',
    publicacion: null,
    comercio: '',
    publicadaEn: null,
    imagenCopiada: false,
    textoCopiado: false,
    enLinea: dep.enLinea(),
    finalizada: false,
    falloCopia: null,
  }
  let enVuelo = false
  let vigente = true
  let ronda = 0

  function poner(parcial: Partial<EstadoPublicar>): void {
    if (!vigente) return
    e = { ...e, ...parcial }
    dep.alCambiar(e)
  }

  async function cargar(): Promise<void> {
    const mia = ++ronda
    poner({ carga: 'cargando', publicacion: null, falloCopia: null })
    try {
      const [p, comercio] = await Promise.all([dep.cliente.obtener(dep.ofertaId), dep.obtenerComercio().catch(() => '')])
      if (mia !== ronda) return
      poner({ carga: 'lista', publicacion: p, comercio, publicadaEn: p.publicadaEn, finalizada: false })
    } catch {
      if (mia !== ronda) return
      poner({ carga: 'error' })
    }
  }

  async function marcar(): Promise<void> {
    const p = e.publicacion
    if (p === null || p.estado === 'FINALIZADA' || e.finalizada || enVuelo) return
    enVuelo = true
    try {
      const r = await dep.cliente.marcarPublicada(dep.ofertaId)
      poner({ publicadaEn: r.publicadaEn })
    } catch (err) {
      if (err instanceof ErrorApi && err.codigo === 'oferta_finalizada') poner({ finalizada: true })
      // Cualquier otro fallo: sin aviso y sin insignia (la copia ya se hizo).
    } finally {
      enVuelo = false
    }
  }

  return {
    cargar,
    async copiarImagen(): Promise<void> {
      if (e.carga !== 'lista') return
      if (!(await dep.copiarImagen())) {
        poner({ falloCopia: 'imagen', imagenCopiada: false })
        return
      }
      poner({ imagenCopiada: true, falloCopia: null })
      await marcar()
    },
    async copiarTexto(texto: string): Promise<void> {
      if (e.carga !== 'lista') return
      if (!(await dep.copiarTexto(texto))) {
        poner({ falloCopia: 'texto', textoCopiado: false })
        return
      }
      poner({ textoCopiado: true, falloCopia: null })
      await marcar()
    },
    /** Se llama al hacer clic en el enlace (el navegador lo abre solo); sin internet no hace nada. */
    async abrirWhatsApp(): Promise<void> {
      if (e.carga !== 'lista' || !e.enLinea) return
      await marcar()
    },
    /** Cambió formato o plantilla: «Copiar imagen» vuelve a su estado. */
    imagenCambio(): void {
      if (e.imagenCopiada || e.falloCopia === 'imagen') poner({ imagenCopiada: false, falloCopia: e.falloCopia === 'imagen' ? null : e.falloCopia })
    },
    /** Se editó el texto: «Copiar texto» vuelve a su estado. */
    textoCambio(): void {
      if (e.textoCopiado || e.falloCopia === 'texto') poner({ textoCopiado: false, falloCopia: e.falloCopia === 'texto' ? null : e.falloCopia })
    },
    cambioRed(enLinea: boolean): void {
      poner({ enLinea })
    },
    cerrar(): void {
      vigente = false
    },
  }
}

/** El aviso de arriba del cuerpo: error de copia, estado de la oferta o falta de internet (en ese orden). */
export function avisoDe(e: EstadoPublicar): AvisoPublicar | null {
  if (e.carga === 'error') return { tono: 'error', texto: 'No se pudo cargar la oferta.', reintentar: true }
  if (e.falloCopia === 'imagen') return { tono: 'error', texto: 'No se pudo copiar la imagen.' }
  if (e.falloCopia === 'texto') return { tono: 'error', texto: 'No se pudo copiar el texto.' }
  if (e.carga !== 'lista' || e.publicacion === null) return null
  if (e.finalizada) return { tono: 'aviso', texto: 'Esta oferta ya terminó.' }
  const estado = avisoEstado(e.publicacion)
  if (estado !== null) return { tono: 'aviso', texto: estado }
  if (!e.enLinea) return { tono: 'aviso', texto: 'WhatsApp Web no abre sin internet.' }
  return null
}

/** La insignia «✓ Publicada…» no sale en una oferta finalizada. */
export function publicadaVisible(e: EstadoPublicar): string | null {
  if (e.publicacion === null || e.publicacion.estado === 'FINALIZADA' || e.finalizada) return null
  return e.publicadaEn
}
