// Estado puro del modal «Cartel» y del lote (RF-16, ADR 0068, plan T-PC5-03 decisiones 4, 5, 9, 10 y 13):
// carga, pie, qué apaga «Imprimir», rearmado ante `cartel_desactualizado`, copias y cuenta del lote.
// Sin DOM ni red: los componentes lo llaman.
import { ErrorApi } from './api'
import { MENSAJE_CARTEL_DESACTUALIZADO, textoErrorCartel, type Cartel, type Partes } from './cartelesApi'
import { subidoDe, vanEnMedio } from './cartelModelo'
import {
  esEpson,
  mediosDisponibles,
  medioInicial,
  modeloInicial,
  modelosDe,
  opcionesDestacar,
  orientacionEfectiva,
  porHojaPosibles,
  type Almacen,
  type Destacar,
  type Medio,
  type Orientacion,
  type PorHoja,
} from './cartelesModelos'

export const MENSAJE_NO_EXISTE = 'Esa oferta no existe.'
export const MENSAJE_ERROR = 'Algo falló. Probá de nuevo.'
export const MENSAJE_SOLO_DUENO = 'Esto lo puede hacer solo el Dueño.'
export const MENSAJE_EN_COLA = 'La impresora no responde.'

export const MIN_COPIAS = 1
export const MAX_COPIAS = 10

// ---------------------------------------------------------------------------------------------------------
// Carga de la oferta

export type CargaCartel =
  | { estado: 'cargando' }
  | { estado: 'listo'; partes: Partes }
  | { estado: 'error'; mensaje: string; reintentar: boolean }

/** 404 → «Esa oferta no existe.» sin reintento; 500 y lo demás → «Algo falló. Probá de nuevo.» con «Reintentar». */
export function cargaConError(e: unknown): CargaCartel {
  if (e instanceof ErrorApi) {
    if (e.estado === 404) return { estado: 'error', mensaje: MENSAJE_NO_EXISTE, reintentar: false }
    if (e.estado === 403) return { estado: 'error', mensaje: e.message || MENSAJE_SOLO_DUENO, reintentar: false }
    if (e.estado >= 500) return { estado: 'error', mensaje: MENSAJE_ERROR, reintentar: true }
  }
  return { estado: 'error', mensaje: textoErrorCartel(e), reintentar: true }
}

// ---------------------------------------------------------------------------------------------------------
// Pie

export type PieCartelEstado =
  | { tipo: 'vacio' }
  | { tipo: 'impreso' }
  | { tipo: 'en_cola'; mensaje: string }
  | { tipo: 'error'; mensaje: string }

export const PIE_VACIO: PieCartelEstado = { tipo: 'vacio' }

/** IMPRESA → «✓ Impreso»; PENDIENTE → «! En cola» + «La impresora no responde.». */
export function pieDeCartel(c: Cartel): PieCartelEstado {
  if (c.estado === 'IMPRESA') return { tipo: 'impreso' }
  return { tipo: 'en_cola', mensaje: MENSAJE_EN_COLA }
}

export interface ErrorImprimir {
  mensaje: string
  /** «Imprimir» queda apagado (la oferta ya no se puede imprimir, o no es del Dueño). */
  apagaImprimir: boolean
  /** Hay que pedir las partes otra vez y redibujar la vista previa. */
  rearmar: boolean
}

/**
 * `oferta_no_imprimible`, 403 y 404 apagan «Imprimir»; `cartel_desactualizado` rearma y lo deja prendido;
 * `cola_llena`, `cartel_en_cola`, `imagen_*`, `datos_invalidos`, 413 y 500 lo dejan prendido.
 */
export function clasificarErrorImprimir(e: unknown): ErrorImprimir {
  const mensaje = textoErrorCartel(e)
  if (e instanceof ErrorApi) {
    if (e.codigo === 'cartel_desactualizado') return { mensaje: MENSAJE_CARTEL_DESACTUALIZADO, apagaImprimir: false, rearmar: true }
    if (e.codigo === 'oferta_no_imprimible') return { mensaje, apagaImprimir: true, rearmar: false }
    if (e.estado === 403 || e.codigo === 'sin_permiso') return { mensaje: e.message || MENSAJE_SOLO_DUENO, apagaImprimir: true, rearmar: false }
    if (e.estado === 404) return { mensaje: MENSAJE_NO_EXISTE, apagaImprimir: true, rearmar: false }
  }
  return { mensaje, apagaImprimir: false, rearmar: false }
}

export interface CondicionesImprimir {
  carga: CargaCartel
  /** Un error de antes apagó el botón. */
  apagado: boolean
  /** Hay un pedido en vuelo. */
  ocupado: boolean
  /** «El cartel es demasiado largo.» u otro motivo del tamaño. */
  errorTamano: string | null
}

export function puedeImprimir(c: CondicionesImprimir): boolean {
  return c.carga.estado === 'listo' && !c.apagado && !c.ocupado && c.errorTamano === null
}

// ---------------------------------------------------------------------------------------------------------
// Copias

export function sumarCopia(n: number): number {
  return Math.min(MAX_COPIAS, n + 1)
}
export function restarCopia(n: number): number {
  return Math.max(MIN_COPIAS, n - 1)
}
export const puedeRestarCopia = (n: number): boolean => n > MIN_COPIAS
export const puedeSumarCopia = (n: number): boolean => n < MAX_COPIAS

// ---------------------------------------------------------------------------------------------------------
// Selección del modal

export interface Seleccion {
  medio: Medio
  /** Clave de `Partes.modelos`; null si el medio no tiene ninguno. */
  modelo: string | null
  copias: number
  porHoja: PorHoja
  /** La que eligió el Dueño; la efectiva depende del modelo y del «por hoja» (`orientacionEfectiva`). */
  orientacion: Orientacion
  destacar: Destacar
}

export function seleccionInicial(p: Partes, almacen?: Almacen | null, subidos: readonly number[] = []): Seleccion {
  const medio = medioInicial(p)
  return { medio, modelo: modeloInicial(p, medio, almacen, subidos), copias: 1, porHoja: 1, orientacion: 'vertical', destacar: 'precio' }
}

/** Ajusta lo que depende del modelo (por hoja posible, Destacar que exista). */
function normalizar(s: Seleccion, p: Partes): Seleccion {
  const porHoja = porHojaPosibles().includes(s.porHoja) ? s.porHoja : 1
  const destacar = opcionesDestacar(p).some((o) => o.id === s.destacar) ? s.destacar : 'precio'
  return { ...s, porHoja, destacar }
}

export function elegirMedio(s: Seleccion, p: Partes, medio: Medio, almacen?: Almacen | null, subidos: readonly number[] = []): Seleccion {
  if (!mediosDisponibles(p).includes(medio)) return s
  return normalizar({ ...s, medio, modelo: modeloInicial(p, medio, almacen, subidos) }, p)
}

/** El modelo sirve en el medio: uno fijo de `Partes.modelos` o uno subido por el Dueño (T-DIS-14) en la Epson. */
function sirve(p: Partes, medio: Medio, modelo: string, subidos: readonly number[]): boolean {
  const n = subidoDe(modelo)
  if (n !== null) return vanEnMedio(medio) && mediosDisponibles(p).includes(medio) && subidos.includes(n)
  return modelosDe(p, medio).includes(modelo)
}

export function elegirModelo(s: Seleccion, p: Partes, modelo: string, subidos: readonly number[] = []): Seleccion {
  if (!sirve(p, s.medio, modelo, subidos)) return s
  return normalizar({ ...s, modelo }, p)
}

export function elegirPorHoja(s: Seleccion, p: Partes, porHoja: PorHoja): Seleccion {
  return normalizar({ ...s, porHoja }, p)
}

/** Orientación con la que se dibuja (la del por hoja o el modelo si la fijan). */
export function orientacionDe(s: Seleccion): Orientacion {
  return orientacionEfectiva(s.orientacion, s.modelo ?? '', s.porHoja)
}

/**
 * Ante `cartel_desactualizado` se piden las partes otra vez y se conserva lo elegido mientras siga sirviendo
 * (medio, modelo, copias, por hoja, orientación, Destacar); lo que ya no sirve vuelve a lo de siempre.
 */
export function rearmar(s: Seleccion, nuevas: Partes, almacen?: Almacen | null, subidos: readonly number[] = []): Seleccion {
  const medios = mediosDisponibles(nuevas)
  const medio = medios.includes(s.medio) ? s.medio : medioInicial(nuevas)
  const modelo = s.modelo !== null && sirve(nuevas, medio, s.modelo, subidos) ? s.modelo : modeloInicial(nuevas, medio, almacen, subidos)
  return normalizar({ ...s, medio, modelo }, nuevas)
}

/** La Vidriera no lleva copias (sale una hoja por vez): solo la Epson. */
export function llevaCopias(medio: Medio): boolean {
  return esEpson(medio)
}

// ---------------------------------------------------------------------------------------------------------
// Lote

/** Sale si está ACTIVA y todavía no venció; en 80 mm y tira, solo si el medio tiene modelo (CRUZADA no). */
export function cartelesDelLote(carteles: Partes[], medio: Medio, ahora: Date = new Date()): { salen: Partes[]; salteadas: number } {
  const salen = carteles.filter((p) => p.estado === 'ACTIVA' && Date.parse(p.vigencia.hasta) > ahora.getTime() && modelosDe(p, medio).length > 0)
  return { salen, salteadas: carteles.length - salen.length }
}

/** Error de un lote que se cortó en el medio: «Salieron 2 de 3. <mensaje>». Si no salió ninguno, el mensaje solo. */
export function mensajeLoteParcial(salieron: number, total: number, mensaje: string): string {
  return salieron > 0 ? `Salieron ${salieron} de ${total}. ${mensaje}` : mensaje
}

/** «Imprimir 2 carteles»; con uno solo, «Imprimir 1 cartel»; sin ninguno, «Imprimir carteles». */
export function textoImprimirLote(n: number): string {
  if (n <= 0) return 'Imprimir carteles'
  return n === 1 ? 'Imprimir 1 cartel' : `Imprimir ${n} carteles`
}

export function textoTituloLote(n: number): string {
  return n === 1 ? 'Carteles · 1 oferta' : `Carteles · ${n} ofertas`
}
