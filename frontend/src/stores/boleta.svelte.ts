// Boleta en curso (RF-72, CU-03). Vive en el módulo, como `compraEnCurso`: es dueña del pedido en vuelo, así que si
// la persona sale de la pantalla y vuelve ve el resultado (la lectura ya contó para el tope de lecturas). La
// `claveSolicitud` nace con cada lectura y no se regenera nunca: con otra clave, confirmar da `boleta_ya_cargada`
// (el token es de un solo uso). Plan T-PC5-09, tanda 1.
import { esErrorDePedidoElegido } from '../lib/agendaVista'
import { ErrorApi, MENSAJE_GENERICO, mensajeError } from '../lib/api'
import type { ClienteBoleta, Lectura } from '../lib/boletaApi'
import { alertasDesdeRevisiones } from '../lib/costoVista'
import { claseErrorLectura } from '../lib/boletaVista'
import {
  aceptarBoletaRepetida,
  aceptarNumeroRepetido,
  aplicarFinalesBoleta,
  aplicarPrecioFinalBoleta,
  aplicarRevision,
  cambiarImpuestosBoleta,
  elegirProducto,
  esLaMismaConfirmacion,
  estadoFila,
  estadoInicial,
  iniciarRevision,
  lineaARevisar,
  lineasEnviables,
  listoLinea,
  pedidoConfirmarBoleta,
  pedidoImpuestosBoleta,
  tildar,
  type EstadoBoleta,
  type ProductoBoleta,
} from '../lib/boleta'
import { MENSAJE_NO_RECORDO, impuestosDesdePreferencia, preferenciaDeImpuestos, type ImpuestosBoleta } from '../lib/impuestosBoleta'
import type { ClienteCostoImpuestos, PreferenciaImpuestos } from '../lib/costoImpuestos'
import type { CamposLinea } from '../lib/compra'
import type { ClienteCompras } from '../lib/comprasApi'
import { hoyAR } from '../lib/fechaAR'
import { guardarVencimientos } from '../lib/vencimientosCompra'
import { recordarCompraGuardada } from './compra.svelte'

export interface FotoBoleta {
  blob: Blob
  nombre: string
  /** `data:` URL para la vista previa: la CSP no admite `blob:`. */
  vista: string
  /** Una hoja de una compra encargada: la compra queda en ese pedido (RF-78). Se pierde al cambiar la foto. */
  pedido?: { id: number; proveedorId: number }
}

export interface ErrorLectura {
  codigo: string
  mensaje: string
  /** 409 `boleta_ya_cargada` al reabrir una lectura del asistente: la compra que ya la cargó. */
  compraId?: number
}

/** Lo que se ve cuando guardar no salió bien (tanda 3). Cada tipo tiene su aviso o su modal. */
export type AvisoGuardar =
  | { tipo: 'numero_repetido'; mensaje: string }
  | { tipo: 'boleta_repetida'; mensaje: string }
  /** 410 `boleta_vencida` o 404 `boleta_no_existe`: hay que leerla de nuevo. */
  | { tipo: 'vencida'; mensaje: string }
  /** 409 `boleta_ya_cargada`: el token es de un solo uso y ya se usó. */
  | { tipo: 'ya_cargada'; mensaje: string }
  /** Un 200 de repetición con otros datos que los enviados. */
  | { tipo: 'distinta'; mensaje: string; compraId: number }
  | { tipo: 'error'; mensaje: string }

export const MENSAJE_COMPRA_DISTINTA = 'Esa boleta ya se cargó con otros datos. Revisala en Compras.'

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
  /** Hay un `confirmar` en vuelo: bloquea el botón y la descarga de la boleta. */
  guardando: boolean
  avisoGuardar: AvisoGuardar | null
  /** Un intento terminó sin respuesta (sin conexión o 5xx): el siguiente 200 puede ser una repetición. */
  confirmacionIncierta: boolean
  /** La compra ya se guardó y falta navegar a ella (si la pantalla no estaba, se ve al volver). */
  guardadaId: number | null
  /** Sube cuando el backend rechaza el pedido elegido: el selector recarga y vuelve a «Sin pedido». */
  fallaPedido: number
  /** RF-83: la lectura del asistente que se está revisando y cuándo vence (null si se leyó acá). */
  lecturaId: number | null
  venceEn: string | null
  /** Lectura reabierta a la que todavía no se le aplicó cómo pasa los precios su proveedor (RF-92). */
  faltanImpuestosProveedor: boolean
  /** Cálculo de los costos finales con impuestos (RF-92): mientras no está «inactivo» no se puede guardar. */
  calculo: { fase: 'inactivo' | 'calculando' | 'error'; mensaje: string | null }
  /** Ya se tocó «Pasar a la compra»: se ve la compra en vez de la revisión. */
  pasada?: boolean
}

function vacia(): BoletaEnCurso {
  return {
    proveedorId: null, foto: null, leyendo: false, lectura: null, estado: null, claveSolicitud: null, error: null,
    guardando: false, avisoGuardar: null, confirmacionIncierta: false, guardadaId: null, fallaPedido: 0, lecturaId: null, venceEn: null,
    faltanImpuestosProveedor: false,
    calculo: { fase: 'inactivo', mensaje: null },
    pasada: false,
  }
}

export const boletaEnCurso = $state<BoletaEnCurso>(vacia())

/** Descarta todo (leer otra, salir sin guardar). No toca un pedido en vuelo: ese termina y se ve al volver. */
export function descartarBoleta(): void {
  if (boletaEnCurso.leyendo || boletaEnCurso.guardando) return
  pedidoCalculo++
  Object.assign(boletaEnCurso, vacia())
}

/** Deja lista una foto para leerla; false si hay una boleta sin terminar, que no se pisa. No manda nada a la IA. */
export function prepararBoleta(foto: FotoBoleta, proveedorId: number): boolean {
  const b = boletaEnCurso
  if (b.leyendo || b.guardando || b.estado !== null) return false
  descartarBoleta()
  b.foto = foto
  b.proveedorId = proveedorId
  return true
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

// Número de la lectura pedida: una cancelada no pisa nada cuando llega su respuesta.
let pedidoLectura = 0
let empezoEn = 0

/** Cuándo arrancó la lectura en curso (para contar los segundos aunque se salga y se vuelva a la pantalla). */
export function inicioDeLectura(): number {
  return empezoEn
}

/**
 * Deja de esperar la lectura («Cancelar y cargar a mano»). El pedido ya salió y cuenta para el tope del día: lo que
 * devuelva se descarta.
 */
export function cancelarLectura(): void {
  if (!boletaEnCurso.leyendo) return
  pedidoLectura++
  boletaEnCurso.leyendo = false
}

/**
 * Pide la lectura. Un solo pedido en vuelo y nunca se repite solo: cada lectura cuenta para el tope diario.
 * Con otra lectura (o leer de nuevo) nace una clave de confirmar nueva.
 */
export async function leerBoleta(cliente: ClienteBoleta): Promise<void> {
  const b = boletaEnCurso
  if (b.leyendo || b.proveedorId === null || b.foto === null) return
  const mio = ++pedidoLectura
  empezoEn = Date.now()
  b.leyendo = true
  b.error = null
  b.lectura = null
  b.estado = null
  b.pasada = false
  b.claveSolicitud = null
  b.avisoGuardar = null
  b.confirmacionIncierta = false
  try {
    const pedido = b.foto.pedido
    const l = await cliente.leer(b.proveedorId, b.foto.blob)
    if (mio !== pedidoLectura) return
    const clave = crypto.randomUUID()
    b.lectura = l
    b.claveSolicitud = clave
    const estado = estadoInicial(l, hoyAR(), clave)
    if (pedido !== undefined && pedido.proveedorId === l.proveedorId) estado.pedidoId = pedido.id
    b.estado = estado
  } catch (e) {
    if (mio !== pedidoLectura) return
    const err = e instanceof ErrorApi ? { codigo: e.codigo, mensaje: e.message } : { codigo: 'error_interno', mensaje: MENSAJE_GENERICO }
    b.error = err
    if (claseErrorLectura(err.codigo).limpiaFoto) b.foto = null
  } finally {
    if (mio === pedidoLectura) b.leyendo = false
  }
}

/**
 * Abre la lectura de un borrador del asistente (RF-83): `GET …/lecturas/{id}` y directo a la revisión, con la clave de
 * confirmar de esta lectura. Una lectura que ya está abierta no se vuelve a pedir (no pisa lo que se editó). 404 y 410
 * (vencida) y 409 (ya cargada, con la compra) dejan el aviso en `error`; el token y las líneas son texto (CP-54).
 */
export async function abrirLectura(cliente: ClienteBoleta, id: number): Promise<void> {
  const b = boletaEnCurso
  if (b.leyendo || b.guardando) return
  if (b.lecturaId === id && b.estado !== null) return
  descartarBoleta()
  b.leyendo = true
  try {
    const l = await cliente.lectura(id)
    const clave = crypto.randomUUID()
    b.proveedorId = l.proveedorId
    b.lectura = l
    b.lecturaId = l.lecturaId
    b.venceEn = l.venceEn
    b.claveSolicitud = clave
    b.estado = estadoInicial(l, hoyAR(), clave)
    b.faltanImpuestosProveedor = true
  } catch (e) {
    if (e instanceof ErrorApi && e.estado === 409 && e.codigo === 'boleta_ya_cargada') {
      const c = e.detalle.compra_id
      b.error = { codigo: e.codigo, mensaje: e.message, ...(typeof c === 'number' && Number.isSafeInteger(c) && c > 0 ? { compraId: c } : {}) }
    } else if (e instanceof ErrorApi && (e.estado === 410 || e.estado === 404)) {
      b.error = { codigo: 'boleta_vencida', mensaje: e.estado === 410 ? e.message : MENSAJE_VENCIDA }
    } else {
      b.error = e instanceof ErrorApi ? { codigo: e.codigo, mensaje: e.message } : { codigo: 'error_interno', mensaje: MENSAJE_GENERICO }
    }
  } finally {
    b.leyendo = false
  }
}

const MENSAJE_VENCIDA = 'Pasaron más de 24 horas desde que leíste la boleta. Leela de nuevo.'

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

// Número del último pedido de cálculo: una respuesta de un pedido viejo se descarta (RF-92).
let pedidoCalculo = 0

/**
 * Calcula el costo final de las líneas con los impuestos de la boleta (RF-92). El cálculo es del backend; acá solo se
 * manda el precio del proveedor de cada línea (nunca el final) y se aplica lo que vuelve. Mientras calcula o si falla,
 * `calculo` no está «inactivo» y no se puede guardar. Después revisa el costo de las líneas que cambiaron y, si
 * estaban tildadas y siguen buenas, las vuelve a tildar. `solo` limita el cálculo a esas líneas.
 */
export async function recalcularImpuestos(costo: ClienteCostoImpuestos, compras: ClienteCompras, solo?: number[]): Promise<void> {
  const b = boletaEnCurso
  const e = b.estado
  if (e === null) return
  const mio = ++pedidoCalculo
  const estaban = e.lineas.flatMap((l, i) => (l.tildada ? [i] : []))
  let tocadas: number[]
  if (e.impuestos.modo === 'FINAL') {
    tocadas = aplicarPrecioFinalBoleta(e)
    b.calculo = { fase: 'inactivo', mensaje: null }
  } else {
    const p = pedidoImpuestosBoleta(e)
    if (p === null) {
      b.calculo = { fase: 'inactivo', mensaje: null }
      return
    }
    const quedan = p.indices.map((_, k) => k).filter((k) => solo === undefined || solo.includes(p.indices[k]))
    b.calculo = { fase: 'calculando', mensaje: null }
    try {
      const r = await costo.calcular(quedan.map((k) => p.lineas[k]))
      if (mio !== pedidoCalculo || boletaEnCurso.estado !== e) return
      tocadas = aplicarFinalesBoleta(e, quedan.map((k) => p.indices[k]), r)
      b.calculo = { fase: 'inactivo', mensaje: null }
    } catch (err) {
      if (mio !== pedidoCalculo) return
      const mensaje = mensajeError(err)
      b.calculo = { fase: 'error', mensaje }
      return
    }
  }
  await Promise.all(
    tocadas.map(async (i) => {
      await pedirRevision(i, iniciarRevision(e, i), compras)
      if (estaban.includes(i) && mio === pedidoCalculo && estadoFila(e, i) === 'buena') tildar(e, i)
    }),
  )
}

/** «Aplicar a la boleta»: cambia los impuestos y recalcula todas las líneas desde su precio del proveedor. */
export function cambiarImpuestosDeBoleta(impuestos: ImpuestosBoleta, costo: ClienteCostoImpuestos, compras: ClienteCompras): Promise<void> {
  const e = boletaEnCurso.estado
  if (e === null) return Promise.resolve()
  boletaEnCurso.faltanImpuestosProveedor = false
  const antes = e.impuestos
  cambiarImpuestosBoleta(e, impuestos)
  // Solo cambió la casilla de recordar (o sigue «precio final»): no hay nada que recalcular.
  const igual = antes.modo === impuestos.modo && (impuestos.modo === 'FINAL' || (antes.ivaPb === impuestos.ivaPb && antes.otros === impuestos.otros))
  return igual ? Promise.resolve() : recalcularImpuestos(costo, compras)
}

/**
 * Lectura reabierta (asistente o «Abrir esa lectura»): suma los impuestos si su proveedor pasa los precios sin ellos,
 * igual que al leer la foto. Una sola vez por lectura; si el proveedor todavía no está en la lista, espera a que llegue,
 * y si la persona ya eligió los impuestos no los pisa.
 */
export function aplicarImpuestosDelProveedor(
  proveedores: readonly ({ id: number } & PreferenciaImpuestos)[],
  costo: ClienteCostoImpuestos,
  compras: ClienteCompras,
): Promise<void> {
  const b = boletaEnCurso
  if (!b.faltanImpuestosProveedor || b.estado === null) return Promise.resolve()
  const proveedorId = b.estado.proveedorId
  const f = proveedores.find((p) => p.id === proveedorId)
  if (f === undefined) return Promise.resolve()
  return cambiarImpuestosDeBoleta(impuestosDesdePreferencia(f), costo, compras)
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
  /** Con «Falta sumar impuestos»: el IVA de este producto y el cliente del cálculo (RF-92). */
  impuestos?: { ivaPropioPb: number | null; costo: ClienteCostoImpuestos },
): { ok: true; revision: Promise<void> } | { ok: false; error: string } {
  const e = boletaEnCurso.estado
  if (e === null) return { ok: false, error: 'No hay boleta para editar.' }
  const r = listoLinea(e, i, campos, impuestos?.ivaPropioPb ?? null)
  if (!r.ok) return r
  // Con impuestos por sumar, el costo recién tipeado todavía no es el final: se calcula y recién ahí se revisa.
  if (e.impuestos.modo === 'SUMAR' && impuestos !== undefined) return { ok: true, revision: recalcularImpuestos(impuestos.costo, compras, [i]) }
  return { ok: true, revision: pedirRevision(i, r.pedido, compras) }
}

/** «Reintentar» después de una revisión fallida: un pedido nuevo para la misma línea. */
export function reintentarRevision(i: number, compras: ClienteCompras): Promise<void> {
  const e = boletaEnCurso.estado
  if (e === null) return Promise.resolve()
  return pedirRevision(i, iniciarRevision(e, i), compras)
}

/**
 * Guarda la compra (RF-72, CU-03). Un solo pedido en vuelo (`guardando`) y nunca se repite solo. La clave de la
 * lectura no cambia en ningún reintento: con otra, el backend contestaría `boleta_ya_cargada` (el token es de un solo
 * uso). `aceptar` marca la confirmación de «Guardar igual» (número repetido o foto repetida); se conserva entre
 * reintentos y se reinicia en `lib/boleta` (AdD 7).
 *
 * Un 200 de repetición trae `alertas_costo: []` (AdD 2): si un intento anterior terminó sin respuesta, las tarjetas
 * se arman con las revisiones vigentes de las líneas enviadas; si a alguna le falta, va `alertasNoDisponibles`.
 */
export async function confirmarBoleta(
  cliente: ClienteBoleta,
  aceptar?: 'numero' | 'foto',
  /** «Recordarlo para <proveedor>» (RF-92): se llama solo con la compra ya guardada y la casilla marcada. */
  alRecordar?: (proveedorId: number, pref: PreferenciaImpuestos) => Promise<unknown>,
  /** Pasa el vencimiento a la ficha (RF-36), con la compra ya guardada. */
  alVencer?: (productoId: number, venceEl: string) => Promise<unknown>,
): Promise<void> {
  const b = boletaEnCurso
  const e = b.estado
  if (b.guardando || e === null || b.leyendo || b.calculo.fase !== 'inactivo') return
  if (aceptar === 'numero') aceptarNumeroRepetido(e)
  if (aceptar === 'foto') aceptarBoletaRepetida(e)
  const p = pedidoConfirmarBoleta(e)
  if (!p.ok) {
    b.avisoGuardar = { tipo: 'error', mensaje: p.error }
    return
  }
  // Lo que se necesita para armar la compra guardada, tomado al mandar (la pantalla puede cambiar mientras tanto).
  const enviadas = lineasEnviables(e)
  const aMedias = enviadas.find((l) => l.venceAMedias === true)
  if (aMedias !== undefined) {
    b.avisoGuardar = { tipo: 'error', mensaje: `Completá el vencimiento de ${aMedias.producto?.nombre ?? aMedias.leida.descripcion}: día, mes y año.` }
    return
  }
  const vencimientos = enviadas.flatMap((l) => (l.producto !== null && l.venceEl ? [{ productoId: l.producto.id, nombre: l.producto.nombre, venceEl: l.venceEl }] : []))
  const revisiones = enviadas.map((l) => l.revision)
  const pesables = enviadas.filter((l) => l.producto?.tipo === 'PESABLE').map((l) => l.producto!.id)
  b.guardando = true
  b.avisoGuardar = null
  try {
    const r = await cliente.confirmar(p.pedido)
    if (!esLaMismaConfirmacion(p.pedido, r)) {
      b.avisoGuardar = { tipo: 'distinta', mensaje: MENSAJE_COMPRA_DISTINTA, compraId: r.id }
      return
    }
    let alertasCosto = r.alertasCosto
    let alertasNoDisponibles = false
    if (alertasCosto.length === 0 && b.confirmacionIncierta) {
      const d = alertasDesdeRevisiones(revisiones)
      alertasCosto = d.alertas
      alertasNoDisponibles = d.noDisponibles
    }
    // Recordar falla suave: la compra ya está guardada y no se toca (RF-92).
    let avisoRecordar: string | null = null
    const pref = preferenciaDeImpuestos(e.impuestos)
    if (e.impuestos.recordar && alRecordar !== undefined && e.proveedorId !== null && pref !== null) {
      try {
        await alRecordar(e.proveedorId, pref)
      } catch {
        avisoRecordar = MENSAJE_NO_RECORDO
      }
    }
    const avisoVence = alVencer === undefined ? null : await guardarVencimientos(vencimientos, alVencer)
    recordarCompraGuardada({ id: r.id, origen: 'boleta', alertasCosto, avisoFoto: r.avisoFoto, pesables, alertasNoDisponibles, avisoRecordar, avisoVence })
    b.guardando = false
    descartarBoleta()
    b.guardadaId = r.id
  } catch (err) {
    if (!(err instanceof ErrorApi)) {
      b.confirmacionIncierta = true
      b.avisoGuardar = { tipo: 'error', mensaje: MENSAJE_GENERICO }
    } else {
      if (err.codigo === 'sin_conexion' || err.estado >= 500) b.confirmacionIncierta = true
      b.avisoGuardar = avisoDeError(err)
      if (esErrorDePedidoElegido(err.codigo, err.estado)) b.fallaPedido++
    }
  } finally {
    b.guardando = false
  }
}

function avisoDeError(e: ErrorApi): AvisoGuardar {
  switch (e.codigo) {
    case 'numero_repetido':
      return { tipo: 'numero_repetido', mensaje: e.message }
    case 'boleta_repetida':
      return { tipo: 'boleta_repetida', mensaje: e.message }
    case 'boleta_vencida':
    case 'boleta_no_existe':
      return { tipo: 'vencida', mensaje: e.message }
    case 'boleta_ya_cargada':
      return { tipo: 'ya_cargada', mensaje: e.message }
    default:
      return { tipo: 'error', mensaje: e.message }
  }
}

/** Una vuelta de «Volver» del modal: la aceptación no se manda y el aviso se cierra. */
export function cerrarAvisoGuardar(): void {
  boletaEnCurso.avisoGuardar = null
}

/** Devuelve el id de la compra guardada que falta mostrar (una sola vez) o null. */
export function consumirGuardada(): number | null {
  const id = boletaEnCurso.guardadaId
  boletaEnCurso.guardadaId = null
  return id
}
