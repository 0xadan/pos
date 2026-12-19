// Lógica pura de la tarjeta «Foto» de la ficha (RF-56, T-PC5-04): qué botones se ven y cuáles quedan apagados, qué
// línea va bajo los botones y cómo se avisa cada error del contrato. Sin DOM.
import { ErrorApi, MENSAJE_GENERICO, MENSAJE_SIN_CONEXION } from './api'
import type { ClienteFotos } from './fotosApi'
import type { AtribucionFoto } from './ean'

export interface EntradaTarjetaFoto {
  fotoUrl: string | null
  esDueno: boolean
  /** «Quitar fondo» en curso (hasta 45 s). */
  esperando: boolean
  /** La foto ya no tiene fondo (tras un 200 o un 409 ya_sin_fondo; se pierde al salir de la ficha). */
  sinFondo: boolean
  /** El backend dijo que se llegó al tope diario de fondos quitados. */
  tope: boolean
}

export interface BotonFoto {
  visible: boolean
  deshabilitado: boolean
}

export interface EstadoTarjetaFoto {
  tieneFoto: boolean
  subir: BotonFoto
  webcam: BotonFoto
  quitarFondo: BotonFoto & { texto: string }
  quitar: BotonFoto
  /** «Quitar fondo manda la foto a Google.»: ayuda (title) del botón, solo mientras está disponible. */
  lineaGoogle: boolean
  /** Aviso ámbar del tope, en el lugar de la línea de Google. */
  avisoTope: boolean
  espera: boolean
}

export const TEXTO_LINEA_GOOGLE = 'Quitar fondo manda la foto a Google.'
export const TEXTO_TOPE_FONDO = 'Llegaste al tope de fondos quitados de hoy.'
export const TEXTO_TOPE_FONDO_DETALLE = 'Probá mañana.'

export function estadoTarjetaFoto(e: EntradaTarjetaFoto): EstadoTarjetaFoto {
  const tieneFoto = e.fotoUrl !== null
  const verFondo = tieneFoto && e.esDueno
  const fondoApagado = e.esperando || e.sinFondo || e.tope
  return {
    tieneFoto,
    subir: { visible: true, deshabilitado: e.esperando },
    webcam: { visible: true, deshabilitado: e.esperando },
    quitarFondo: { visible: verFondo, deshabilitado: fondoApagado, texto: e.sinFondo ? '✓ Sin fondo' : 'Quitar fondo' },
    quitar: { visible: tieneFoto, deshabilitado: e.esperando },
    lineaGoogle: verFondo && !fondoApagado,
    avisoTope: verFondo && e.tope && !e.esperando,
    espera: e.esperando,
  }
}

export interface AvisoFoto {
  tono: 'info' | 'error'
  texto: string
}

const EN_INFO = new Set(['ya_sin_fondo', 'quitando_fondo'])

/** Aviso de arriba para un error de foto. null = no va ahí (el tope lo muestra la tarjeta). */
export function avisoDeErrorFoto(e: unknown): AvisoFoto | null {
  if (!(e instanceof ErrorApi)) return { tono: 'error', texto: MENSAJE_GENERICO }
  if (e.codigo === 'tope_quitar_fondo') return null
  if (e.codigo === 'sin_conexion') return { tono: 'error', texto: MENSAJE_SIN_CONEXION }
  return { tono: EN_INFO.has(e.codigo) ? 'info' : 'error', texto: e.message }
}

/** Efecto sobre la tarjeta de un código de error: la foto ya no tiene fondo, o se llegó al tope. */
export function efectoError(codigo: string): 'sinFondo' | 'tope' | null {
  if (codigo === 'ya_sin_fondo') return 'sinFondo'
  if (codigo === 'tope_quitar_fondo') return 'tope'
  return null
}

/** Parte un mensaje en la primera oración (en negrita) y el resto, cortando en el primer «. ». */
export function partirAviso(texto: string): { fuerte: string; resto: string } {
  const i = texto.indexOf('. ')
  if (i < 0) return { fuerte: texto, resto: '' }
  return { fuerte: texto.slice(0, i + 1), resto: texto.slice(i + 2).trim() }
}

/**
 * Alta de producto (T-DIS-21, RF-56): la foto elegida esperó en memoria y se sube justo después de crear el producto.
 * Si falla, el producto queda creado y vuelve el aviso «El producto se guardó, pero la foto no. …».
 */
export async function subirFotoDiferida(
  fotos: Pick<ClienteFotos, 'subir'>,
  productoId: number,
  foto: Blob,
): Promise<{ fotoUrl: string; aviso: null } | { fotoUrl: null; aviso: AvisoFoto }> {
  try {
    return { fotoUrl: (await fotos.subir(productoId, foto)).fotoUrl, aviso: null }
  } catch (e) {
    const a = avisoDeErrorFoto(e)
    return { fotoUrl: null, aviso: { tono: 'error', texto: `El producto se guardó, pero la foto no. ${a?.texto ?? MENSAJE_GENERICO}` } }
  }
}

/**
 * Alta de producto (T-DIS-22, RF-12): el Dueño eligió «Usar esta foto» antes de guardar; el backend la baja justo
 * después de crear el producto, igual que la foto subida. Si falla, el producto queda creado y vuelve el mismo aviso.
 */
export async function usarFotoSugeridaDiferida(
  fotos: Pick<ClienteFotos, 'usarSugerida'>,
  productoId: number,
  codigo: string,
): Promise<{ fotoUrl: string; atribucion: AtribucionFoto | null; aviso: null } | { fotoUrl: null; atribucion: null; aviso: AvisoFoto }> {
  try {
    const r = await fotos.usarSugerida(productoId, codigo)
    return { fotoUrl: r.fotoUrl, atribucion: r.atribucion, aviso: null }
  } catch (e) {
    const a = avisoDeErrorFoto(e)
    return {
      fotoUrl: null,
      atribucion: null,
      aviso: { tono: 'error', texto: `El producto se guardó, pero la foto no. ${a?.texto ?? MENSAJE_GENERICO}` },
    }
  }
}

/** La sugerencia se ofrece solo al Dueño, en el alta, mientras no la eligió y la miniatura se pudo cargar. */
export function ofrecerFotoSugerida(e: { haySugerida: boolean; esDueno: boolean; elegida: boolean; rota: boolean; esperando: boolean }): boolean {
  return e.haySugerida && e.esDueno && !e.elegida && !e.rota && !e.esperando
}
