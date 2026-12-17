// Boleta en curso (RF-72, CU-03). Vive en el módulo, como `compraEnCurso`: es dueña del pedido en vuelo, así que si
// la persona sale de la pantalla y vuelve ve el resultado (la lectura ya contó para el tope de lecturas). La
// `claveSolicitud` nace con cada lectura y no se regenera nunca: con otra clave, confirmar da `boleta_ya_cargada`
// (el token es de un solo uso). Plan T-PC5-09, tanda 1.
import { ErrorApi, MENSAJE_GENERICO } from '../lib/api'
import type { ClienteBoleta, Lectura } from '../lib/boletaApi'
import { claseErrorLectura } from '../lib/boletaVista'

export interface FotoBoleta {
  blob: Blob
  nombre: string
  /** `data:` URL para la vista previa: la CSP no admite `blob:`. */
  vista: string
}

export interface ErrorLectura {
  codigo: string
  mensaje: string
}

export interface BoletaEnCurso {
  proveedorId: number | null
  foto: FotoBoleta | null
  leyendo: boolean
  lectura: Lectura | null
  /** UUID de la lectura vigente; se reusa en todo reintento de confirmar. */
  claveSolicitud: string | null
  error: ErrorLectura | null
}

function vacia(): BoletaEnCurso {
  return { proveedorId: null, foto: null, leyendo: false, lectura: null, claveSolicitud: null, error: null }
}

export const boletaEnCurso = $state<BoletaEnCurso>(vacia())

/** Descarta todo (leer otra, salir sin guardar). No toca un pedido en vuelo: ese termina y se ve al volver. */
export function descartarBoleta(): void {
  if (boletaEnCurso.leyendo) return
  Object.assign(boletaEnCurso, vacia())
}

/** Un error de la foto detectado en el cliente (mismos textos que el backend). No manda nada. */
export function errorDeFotoLocal(codigo: 'boleta_invalida' | 'boleta_muy_grande', mensaje: string): void {
  boletaEnCurso.foto = null
  boletaEnCurso.error = { codigo, mensaje }
}

/** Al entrar a la pantalla un error viejo no se arrastra (el bloqueo dura «hasta salir de la pantalla»). */
export function limpiarErrorDeLectura(): void {
  if (!boletaEnCurso.leyendo) boletaEnCurso.error = null
}

/**
 * Pide la lectura. Un solo pedido en vuelo y nunca se repite solo: cada lectura cuenta para el tope diario.
 * Con otra lectura (o leer de nuevo) nace una clave de confirmar nueva.
 */
export async function leerBoleta(cliente: ClienteBoleta): Promise<void> {
  const b = boletaEnCurso
  if (b.leyendo || b.proveedorId === null || b.foto === null) return
  b.leyendo = true
  b.error = null
  b.lectura = null
  b.claveSolicitud = null
  try {
    const l = await cliente.leer(b.proveedorId, b.foto.blob)
    b.lectura = l
    b.claveSolicitud = crypto.randomUUID()
  } catch (e) {
    const err = e instanceof ErrorApi ? { codigo: e.codigo, mensaje: e.message } : { codigo: 'error_interno', mensaje: MENSAJE_GENERICO }
    b.error = err
    if (claseErrorLectura(err.codigo).limpiaFoto) b.foto = null
  } finally {
    b.leyendo = false
  }
}
