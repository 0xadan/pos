// Boleta en curso (RF-72, CU-03). Vive en el módulo, como `compraEnCurso`: es dueña del pedido en vuelo, así que si
// la persona sale de la pantalla y vuelve ve el resultado (la lectura ya contó para el tope de lecturas). La
// `claveSolicitud` nace con cada lectura y no se regenera nunca: con otra clave, confirmar da `boleta_ya_cargada`
// (el token es de un solo uso). Plan T-PC5-09, tanda 1.
import { ErrorApi, MENSAJE_GENERICO } from '../lib/api'
import type { ClienteBoleta, Lectura } from '../lib/boletaApi'
import { claseErrorLectura } from '../lib/boletaVista'
import {
  aplicarRevision,
  elegirProducto,
  estadoInicial,
  iniciarRevision,
  lineaARevisar,
  listoLinea,
  type EstadoBoleta,
  type ProductoBoleta,
} from '../lib/boleta'
import type { CamposLinea } from '../lib/compra'
import type { ClienteCompras } from '../lib/comprasApi'
import { hoyAR } from '../components/compras/fecha'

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
  /** La revisión de las líneas (tanda 2); nace con la lectura y se descarta con ella. */
  estado: EstadoBoleta | null
  /** UUID de la lectura vigente; se reusa en todo reintento de confirmar. */
  claveSolicitud: string | null
  error: ErrorLectura | null
}

function vacia(): BoletaEnCurso {
  return { proveedorId: null, foto: null, leyendo: false, lectura: null, estado: null, claveSolicitud: null, error: null }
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
  b.estado = null
  b.claveSolicitud = null
  try {
    const l = await cliente.leer(b.proveedorId, b.foto.blob)
    const clave = crypto.randomUUID()
    b.lectura = l
    b.claveSolicitud = clave
    b.estado = estadoInicial(l, hoyAR(), clave)
  } catch (e) {
    const err = e instanceof ErrorApi ? { codigo: e.codigo, mensaje: e.message } : { codigo: 'error_interno', mensaje: MENSAJE_GENERICO }
    b.error = err
    if (claseErrorLectura(err.codigo).limpiaFoto) b.foto = null
  } finally {
    b.leyendo = false
  }
}

/**
 * Pide la revisión de costo de una línea (AdD 3). La respuesta solo se aplica si sigue siendo el último pedido de
 * la línea; si falla, la línea queda en «fallo» (no se puede tildar hasta «Reintentar»).
 */
async function pedirRevision(i: number, pedido: number | null, compras: ClienteCompras): Promise<void> {
  const e = boletaEnCurso.estado
  if (e === null || pedido === null) return
  const cuerpo = lineaARevisar(e, i)
  if (cuerpo === null) return
  try {
    const r = await compras.revisarCostos([cuerpo])
    const rev = r.revisiones.find((x) => x.productoId === cuerpo.productoId) ?? null
    aplicarRevision(e, i, pedido, rev)
  } catch {
    aplicarRevision(e, i, pedido, null)
  }
}

export function elegirProductoBoleta(i: number, p: ProductoBoleta, compras: ClienteCompras): Promise<void> {
  const e = boletaEnCurso.estado
  if (e === null) return Promise.resolve()
  return pedirRevision(i, elegirProducto(e, i, p), compras)
}

/** «Listo» de «Editar línea». Valida de inmediato; la revisión llega después (`revision`). */
export function listoBoleta(
  i: number,
  campos: CamposLinea,
  compras: ClienteCompras,
): { ok: true; revision: Promise<void> } | { ok: false; error: string } {
  const e = boletaEnCurso.estado
  if (e === null) return { ok: false, error: 'No hay boleta para editar.' }
  const r = listoLinea(e, i, campos)
  if (!r.ok) return r
  return { ok: true, revision: pedirRevision(i, r.pedido, compras) }
}

/** «Reintentar» después de una revisión fallida: un pedido nuevo para la misma línea. */
export function reintentarRevision(i: number, compras: ClienteCompras): Promise<void> {
  const e = boletaEnCurso.estado
  if (e === null) return Promise.resolve()
  return pedirRevision(i, iniciarRevision(e, i), compras)
}
