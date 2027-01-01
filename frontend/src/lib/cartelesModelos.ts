// Medios, modelos y tamaños de los carteles (RF-16, ADR 0068, plan T-PC5-03 decisiones 2, 6, 7, 8 y 9).
// Qué modelos sirven lo dice el backend en `Partes.modelos`; acá solo se les pone nombre, se ordenan por medio y
// se calcula el tamaño de la imagen. Sin plata: todo es aritmética de puntos enteros.
import type { ModelosCartel, Partes, TipoOfertaCartel } from './cartelesApi'
import { cantidadDeBanda, importesGrandes, TEXTOS_CARTEL } from './cartelesTextos'
import { formatearPantalla } from './dinero'

export type Medio = 'gondola' | 'mostrador' | 'estante' | 'vidriera'
export type Orientacion = 'vertical' | 'horizontal'
export type PorHoja = 1 | 2 | 4
export type Destacar = 'precio' | 'ahorro'
/** Qué molde dibuja el medio. */
export type Molde = 'vertical80' | 'horizontal80' | 'tira' | 'a4' | 'fiambre'

export interface InfoMedio {
  id: Medio
  nombre: string
  detalle: string
  /** Clave de `Partes.modelos`. */
  clave: keyof ModelosCartel
}

/** En el orden del lienzo. */
export const MEDIOS: readonly InfoMedio[] = [
  { id: 'gondola', nombre: 'Góndola', detalle: 'Epson · horizontal', clave: 'horizontal' },
  { id: 'mostrador', nombre: 'Mostrador', detalle: 'Epson · vertical', clave: 'vertical' },
  { id: 'estante', nombre: 'Estante', detalle: 'Epson · tira', clave: 'tira' },
  { id: 'vidriera', nombre: 'Vidriera', detalle: 'Hoja A4', clave: 'a4' },
]

export function infoMedio(medio: Medio): InfoMedio {
  return MEDIOS.find((m) => m.id === medio) as InfoMedio
}

export function esEpson(medio: Medio): boolean {
  return medio !== 'vidriera'
}

/** Claves de `Partes.modelos` que sirven en ese medio. */
export function modelosDe(p: Partes, medio: Medio): string[] {
  return p.modelos[infoMedio(medio).clave]
}

/** Medios con al menos un modelo (la venta CRUZADA solo tiene Vidriera). */
export function mediosDisponibles(p: Partes): Medio[] {
  return MEDIOS.filter((m) => modelosDe(p, m.id).length > 0).map((m) => m.id)
}

/** Mostrador si se puede; si no, el primero que sirva. */
export function medioInicial(p: Partes): Medio {
  const d = mediosDisponibles(p)
  return d.includes('mostrador') ? 'mostrador' : (d[0] ?? 'mostrador')
}

const NOMBRES: Record<string, string> = {
  precio_gigante: 'Precio gigante',
  estrella: 'Estrella',
  antes_ahora: 'Antes y ahora',
  cinta: 'Cinta',
  semana: 'De la semana',
  estante: 'Estante',
  verduleria: 'Verdulería',
  dos_por_uno: '2x1',
  combo: 'Combo',
  porcentaje: 'Porcentaje',
  segunda_al_50: '2.ª al 50 %',
  pesable: 'Por kilo',
  solo_hoy: 'Solo hoy',
  fiambreria: 'Fiambrería',
  condicion: 'Condición',
  escalera: 'Escalera',
  categoria: 'Por categoría',
  monto: 'Por monto',
}

/** Escalera, categoría y monto salen solo con su modelo: un cartel subido no dice ni escalones ni porcentaje. */
export function admiteSubidos(p: Pick<Partes, 'tipo'>): boolean {
  return p.tipo !== 'ESCALERA' && p.tipo !== 'CATEGORIA' && p.tipo !== 'MONTO'
}

/** Nombre del modelo; el A4 `precio` se llama como el tipo de la oferta («Por cantidad», «Combo»). */
export function nombreModelo(clave: string, tipo: TipoOfertaCartel): string {
  if (clave === 'precio') return tipo === 'CANTIDAD' ? 'Por cantidad' : tipo === 'COMBO' ? 'Combo' : 'Precio'
  return NOMBRES[clave] ?? clave
}

export interface OpcionModelo {
  id: string
  nombre: string
}

/** Galería del medio: solo los modelos que sirven. Con uno solo, `galeriaUnica` dice que ya está elegido. */
export function galeria(p: Partes, medio: Medio): OpcionModelo[] {
  return modelosDe(p, medio).map((id) => ({ id, nombre: nombreModelo(id, p.tipo) }))
}

export function moldeDe(medio: Medio, modelo: string): Molde {
  if (medio === 'gondola') return 'horizontal80'
  if (medio === 'mostrador') return 'vertical80'
  if (medio === 'estante') return 'tira'
  return modelo === 'fiambreria' ? 'fiambre' : 'a4'
}

/** «Por hoja» que admite el modelo: 1, 2 y 4 para todos (lienzo CartelFiambre). */
export function porHojaPosibles(): PorHoja[] {
  return [1, 2, 4]
}

/** De a 2 siempre horizontal; fiambrería y de a 4, siempre vertical; de a 1 se elige (`null`). */
export function orientacionFija(modelo: string, porHoja: PorHoja): Orientacion | null {
  if (modelo === 'fiambreria') return 'vertical'
  if (porHoja === 2) return 'horizontal'
  // Categoría y monto no tienen lámina apaisada de a 1: vertical.
  if (porHoja === 4 || modelo === 'categoria' || modelo === 'monto') return 'vertical'
  return null
}

export function orientacionEfectiva(elegida: Orientacion, modelo: string, porHoja: PorHoja): Orientacion {
  return orientacionFija(modelo, porHoja) ?? elegida
}

/** Qué se destaca en la hoja: «3 x $4.200» o «$1.800»; «Ahorrás $300». Sin ahorro hay un solo chip, ya elegido. */
export function opcionesDestacar(p: Partes): { id: Destacar; nombre: string }[] {
  const n = cantidadDeBanda(p.banda)
  const g = importesGrandes(p)
  const precio = g.precio === null ? 'Precio' : n !== null && p.tipo === 'CANTIDAD' ? `${n} x ${formatearPantalla(g.precio)}` : formatearPantalla(g.precio)
  const opciones: { id: Destacar; nombre: string }[] = [{ id: 'precio', nombre: precio }]
  if (g.ahorro !== null) opciones.push({ id: 'ahorro', nombre: `${TEXTOS_CARTEL.ahorras} ${formatearPantalla(g.ahorro)}` })
  return opciones
}

// ---------------------------------------------------------------------------------------------------------
// Tamaño de la imagen (decisión 2)

const PUNTOS_POR_MM = 8
export const ANCHO_EPSON = 576
export const ALTO_MAXIMO_EPSON = 4000
export const MENSAJE_LARGO = 'El cartel es demasiado largo.'

/** `sinGirar`: la lista de ofertas es una tira que crece hacia abajo; aunque quede más ancha que alta (pocas ofertas), sale derecha. */
export type Destino = { tipo: 'epson'; anchoMm: number; altoMm: number; sinGirar?: boolean } | { tipo: 'a4'; porHoja: PorHoja; orientacion: Orientacion }

export interface TamanoDestino {
  /** Tamaño final de la imagen que se manda. */
  ancho: number
  alto: number
  /** El molde es apaisado: se dibuja a lo ancho y se gira 90° en sentido horario. */
  girar: boolean
  /** Tamaño al que se dibuja el SVG (en A4, la hoja entera; en Epson, antes de girar). */
  dibujoAncho: number
  dibujoAlto: number
  /** En A4 de a 2 o de a 4 la hoja trae varias copias: se manda solo la de arriba a la izquierda (ancho × alto). */
  recortar: boolean
  /** «El cartel es demasiado largo.» si no entra; con error no se imprime. */
  error: string | null
}

/**
 * Epson: 72 mm = 576 puntos; los moldes apaisados salen girados. A4 a 300 dpi: la hoja se dibuja entera
 * (2480 × 3508, o 3508 × 2480 de a 1 horizontal) y la imagen que se manda es un cartel: la hoja de a 1, la
 * mitad de arriba de a 2 (2480 × 1754) o el cuarto de arriba a la izquierda de a 4 (1240 × 1754).
 */
export function tamanoDestino(d: Destino): TamanoDestino {
  if (d.tipo === 'a4') {
    const horizontal = d.porHoja === 1 && d.orientacion === 'horizontal'
    const dibujoAncho = horizontal ? 3508 : 2480
    const dibujoAlto = horizontal ? 2480 : 3508
    const ancho = d.porHoja === 4 ? 1240 : dibujoAncho
    const alto = d.porHoja === 1 ? dibujoAlto : 1754
    return { ancho, alto, girar: false, dibujoAncho, dibujoAlto, recortar: d.porHoja !== 1, error: null }
  }
  const w = Math.round(d.anchoMm * PUNTOS_POR_MM)
  const h = Math.round(d.altoMm * PUNTOS_POR_MM)
  // La góndola ya mide el ancho del papel (72 mm) aunque sea apaisada: sale derecha. Solo la tira se gira.
  const girar = w > h && w !== ANCHO_EPSON && d.sinGirar !== true
  const ancho = girar ? h : w
  const alto = girar ? w : h
  return { ancho, alto, girar, dibujoAncho: w, dibujoAlto: h, recortar: false, error: alto > ALTO_MAXIMO_EPSON ? MENSAJE_LARGO : null }
}

// ---------------------------------------------------------------------------------------------------------
// Último modelo por tipo (decisión 9): por dispositivo, sin backend

export interface Almacen {
  getItem(k: string): string | null
  setItem(k: string, v: string): void
}

function almacenPorDefecto(): Almacen | null {
  try {
    return typeof localStorage === 'undefined' ? null : localStorage
  } catch {
    return null
  }
}

export function claveUltimoModelo(medio: Medio, tipo: TipoOfertaCartel): string {
  return `pos.carteles.modelo.${medio}.${tipo}`
}

export function guardarUltimoModelo(medio: Medio, tipo: TipoOfertaCartel, modelo: string, almacen: Almacen | null = almacenPorDefecto()): void {
  try {
    almacen?.setItem(claveUltimoModelo(medio, tipo), modelo)
  } catch {
    // sin lugar donde guardar: no pasa nada
  }
}

/**
 * El que se usa siempre si sirve en ese lugar; si no, el último usado para el tipo; si no, el primero de `Partes.modelos`
 * (o null si no hay). `subidos` son los ids de los modelos del Dueño que se pueden usar (solo en la Epson).
 */
export function modeloInicial(p: Partes, medio: Medio, almacen: Almacen | null = almacenPorDefecto(), subidos: readonly number[] = []): string | null {
  const modelos = modelosDe(p, medio)
  const siempre = p.modelo_predeterminado ?? null
  if (siempre !== null && (modelos.includes(siempre) || (esEpson(medio) && modelos.length > 0 && admiteSubidos(p) && subidos.some((id) => siempre === `subido:${id}`)))) return siempre
  let guardado: string | null
  try {
    guardado = almacen?.getItem(claveUltimoModelo(medio, p.tipo)) ?? null
  } catch {
    guardado = null
  }
  if (guardado !== null && modelos.includes(guardado)) return guardado
  return modelos[0] ?? null
}
