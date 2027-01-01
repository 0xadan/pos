// Pieza de varias ofertas en una sola imagen (lámina P-WhatsApp; RF-57, RF-73): sello «OFERTAS DE LA SEMANA», un renglón
// por oferta (nombre, precio de antes tachado y precio; el primero en amarillo) y «Hasta el dd/mm · Comercio». Pura, sin
// DOM: `lienzo.ts` la pinta. El posteo es cuadrado (1080×1080); el estado, 1080×1920 dentro de las zonas libres.
// Los importes vienen del backend en centavos; acá no se calcula nada.
import { formatearPantalla, porcentajeSinCeros } from '../dinero'
import type { Publicacion } from '../publicacionApi'
import { cortarConPuntos, type Medir } from './ajuste'

export type Formato = 'posteo' | 'estado'

export type Operacion =
  | { tipo: 'rect'; x: number; y: number; ancho: number; alto: number; color: string; radio?: number }
  | {
      tipo: 'texto'
      texto: string
      x: number
      /** Línea de base (como SVG). */
      y: number
      tam: number
      color: string
      peso: number
      alinear: 'start' | 'middle' | 'end'
    }
  | { tipo: 'foto'; url: string; x: number; y: number; ancho: number; alto: number }
  | { tipo: 'tachado'; x: number; y: number; ancho: number; color: string }

export interface Pieza {
  ancho: number
  alto: number
  operaciones: Operacion[]
}

const ANCHO = 1080
const MARGEN = 64
const FONDO = '#13315C'
const LINEA = '#2B4A78'
const SUAVE = '#D7E0EE'
const AMARILLO = '#FFC627'
const BLANCO = '#FFFFFF'

export interface Renglon {
  nombre: string
  antes: string
  precio: string
  /** En fiambrería por kilo mandan los 100 g y el kilo va en chico («$11.900 el kilo»); vacío en las demás. */
  kilo: string
  /** Lo que hay que llevar en una venta cruzada; va en chico, sin tachar. */
  condicion?: string
  /** Escalera: un renglón por escalón, sin tachado; `precio` es el del primero. */
  escalones?: { rotulo: string; precio: string }[]
}

/** El renglón de una oferta: con un producto, su nombre; con varios, el título de la oferta. */
export function renglonDe(p: Publicacion): Renglon {
  if (p.cruzada) return { nombre: p.cruzada.en, antes: '', precio: p.cruzada.menos, kilo: '', condicion: `Llevando ${p.cruzada.lleva}` }
  // Por monto: desde qué importe y el porcentaje, sin precios (lámina P-WhatsApp-monto).
  if (p.montoMinimoCentavos !== undefined) return { nombre: `Llevando ${formatearPantalla(p.montoMinimoCentavos)} o más`, antes: '', precio: `${porcentajeSinCeros(p.descuentoPb ?? 0)} % menos`, kilo: '', condicion: 'en productos participantes' }
  // Por categoría: sin precios (lámina P-WhatsApp-categoria).
  if (p.categoria) return { nombre: p.categoria.nombre, antes: '', precio: `${porcentajeSinCeros(p.descuentoPb ?? 0)} % menos`, kilo: '', condicion: 'en productos participantes' }
  const uno = p.items.length === 1 ? p.items[0] : undefined
  if (p.precio100gCentavos !== undefined) {
    const cien = (c: number): string => `${formatearPantalla(c)}/100 g`
    const normal = p.normal100gCentavos ?? 0
    return { nombre: uno?.nombre ?? p.titulo, antes: normal > p.precio100gCentavos ? cien(normal) : '', precio: cien(p.precio100gCentavos), kilo: `${formatearPantalla(p.precioOfertaCentavos)} el kilo` }
  }
  if (p.escalones) {
    const escalones = p.escalones.map((e) => ({ rotulo: `${e.cantidadDesde} o más`, precio: formatearPantalla(e.precioCentavos) }))
    return { nombre: uno?.nombre ?? p.titulo, antes: '', precio: escalones[0].precio, kilo: '', escalones }
  }
  const porKg = p.tipo === 'PRECIO' && uno?.tipoProducto === 'PESABLE' ? '/kg' : ''
  const lote = p.tipo === 'CANTIDAD' && p.cantidadMinima !== null ? `${p.cantidadMinima} × ` : ''
  const antes = p.precioNormalCentavos > p.precioOfertaCentavos ? `${lote}${formatearPantalla(p.precioNormalCentavos)}${porKg}` : ''
  return { nombre: uno?.nombre ?? p.titulo, antes, precio: `${lote}${formatearPantalla(p.precioOfertaCentavos)}${porKg}`, kilo: '' }
}

/** «Hasta el 31/12»: la primera que vence manda (la vigencia termina a las 00:00 de Argentina del día siguiente). */
export function hastaDe(ofertas: readonly Publicacion[]): string {
  const fin = Math.min(...ofertas.map((o) => Date.parse(o.vigenciaHasta)))
  if (!Number.isFinite(fin)) return ''
  const t = new Date(fin - 3 * 3_600_000)
  const dos = (n: number) => String(n).padStart(2, '0')
  return `Hasta el ${dos(t.getUTCDate())}/${dos(t.getUTCMonth() + 1)}`
}

const ALTO_NOMBRE = 66
const ALTO_ESCALON = 97

/** El nombre y un renglón por escalón (lámina P-WhatsApp-escalera). `amarillo`: el primer precio, si es la primera. */
function deEscalera(r: Renglon, arriba: number, factor: number, amarillo: boolean, medir: Medir): Operacion[] {
  const t = (v: number) => Math.round(v * factor)
  const util = ANCHO - 2 * MARGEN
  const tamNombre = t(50)
  const nombre = medir(r.nombre, tamNombre, 800) <= util ? r.nombre : cortarConPuntos(r.nombre, util, tamNombre, medir)
  const ops: Operacion[] = [{ tipo: 'texto', texto: nombre, x: MARGEN, y: arriba + t(56), tam: tamNombre, color: BLANCO, peso: 800, alinear: 'start' }]
  const chica = t(46)
  const xPrecio = ANCHO - MARGEN - medir('c/u', chica, 500) - t(20)
  r.escalones!.forEach((e, k) => {
    const y = arriba + t(ALTO_NOMBRE + (k + 1) * ALTO_ESCALON - 16)
    ops.push(
      { tipo: 'texto', texto: e.rotulo, x: MARGEN, y, tam: chica, color: SUAVE, peso: 500, alinear: 'start' },
      { tipo: 'texto', texto: e.precio, x: xPrecio, y, tam: t(68), color: amarillo && k === 0 ? AMARILLO : BLANCO, peso: 900, alinear: 'end' },
      { tipo: 'texto', texto: 'c/u', x: ANCHO - MARGEN, y, tam: chica, color: SUAVE, peso: 500, alinear: 'end' },
    )
  })
  return ops
}

/**
 * «10 % menos» a la derecha; el nombre y la condición, partida antes de la última palabra, dentro de su columna.
 * `dosRenglones` (por monto): el nombre baja a un segundo renglón en vez de achicar el precio o cortarse.
 */
function deCategoria(r: Renglon, y: number, paso: number, tamNombre: number, primera: boolean, medir: Medir, dosRenglones: boolean): Operacion[] {
  const aire = 48
  const util = ANCHO - 2 * MARGEN
  let tamPrecio = Math.min(primera ? 96 : 70, Math.floor(paso * (primera ? 0.55 : 0.42)))
  while (!dosRenglones && tamPrecio > 56 && medir(r.nombre, tamNombre, 800) > util - medir(r.precio, tamPrecio, 900) - aire) tamPrecio -= 4
  const libre = util - medir(r.precio, tamPrecio, 900) - aire
  const cortado = (texto: string, tam: number, peso: number) => (medir(texto, tam, peso) <= libre ? texto : cortarConPuntos(texto, libre, tam, (t, n) => medir(t, n, peso)))
  const base = y + Math.round(paso * 0.45)
  const tam = Math.round(tamNombre * 0.8)
  const palabras = r.condicion!.split(' ')
  const lineas = [palabras.slice(0, -1).join(' '), palabras[palabras.length - 1]]
  const nombres = [r.nombre]
  if (dosRenglones && medir(r.nombre, tamNombre, 800) > libre) {
    const todas = r.nombre.split(' ')
    let n = todas.length - 1
    while (n > 1 && medir(todas.slice(0, n).join(' '), tamNombre, 800) > libre) n--
    nombres.splice(0, 1, todas.slice(0, n).join(' '), todas.slice(n).join(' '))
  }
  const baja = (nombres.length - 1) * Math.round(tamNombre * 1.1)
  return [
    { tipo: 'texto', texto: r.precio, x: ANCHO - MARGEN, y: y + Math.round(paso * 0.55), tam: tamPrecio, color: primera ? AMARILLO : BLANCO, peso: 900, alinear: 'end' },
    ...nombres.map((l, k): Operacion => ({ tipo: 'texto', texto: cortado(l, tamNombre, 800), x: MARGEN, y: base + k * Math.round(tamNombre * 1.1), tam: tamNombre, color: BLANCO, peso: 800, alinear: 'start' })),
    ...lineas.map((l, k): Operacion => ({ tipo: 'texto', texto: cortado(l, tam, 600), x: MARGEN, y: base + baja + tam + 14 + k * Math.round(tam * 1.25), tam, color: SUAVE, peso: 600, alinear: 'start' })),
  ]
}

export function armarPiezaVarias(ofertas: readonly Publicacion[], comercio: string, formato: Formato, medir: Medir): Pieza {
  const alto = formato === 'estado' ? 1920 : 1080
  const ops: Operacion[] = [{ tipo: 'rect', x: 0, y: 0, ancho: ANCHO, alto, color: FONDO }]
  const n = Math.max(ofertas.length, 1)
  const paso = Math.min(Math.floor(690 / n), 190)
  const renglones = ofertas.map(renglonDe)
  const tamNombre = Math.min(50, Math.floor(paso * 0.3))
  // Por categoría, la condición va partida en dos renglones (lámina P-WhatsApp-categoria): su renglón es más alto.
  // La de monto va igual y además su nombre baja a un segundo renglón (lámina P-WhatsApp-monto).
  const porMonto = ofertas.map((o) => o.montoMinimoCentavos !== undefined)
  const partido = ofertas.map((o, i) => o.categoria !== undefined || porMonto[i])
  const interlinea = Math.round(tamNombre * 0.8 * 1.25)
  // Una escalera ocupa lo que piden sus escalones; si no entra todo, cada renglón se achica en la misma proporción.
  const naturales = renglones.map((r, i) => (r.escalones ? ALTO_NOMBRE + r.escalones.length * ALTO_ESCALON + 16 : partido[i] ? paso + interlinea + (porMonto[i] ? Math.round(tamNombre * 1.1) : 0) : paso))
  const total = naturales.reduce((a, b) => a + b, 0)
  const tope = renglones.some((r) => r.escalones) || partido.includes(true) ? alto - 300 : 690
  const factor = total > tope ? tope / total : 1
  const altos = naturales.map((a) => Math.floor(a * factor))
  const bloque = 150 + (ofertas.length === 0 ? paso : altos.reduce((a, b) => a + b, 0)) + 90
  const arriba = Math.floor((alto - bloque) / 2)
  const sello = 'OFERTAS DE LA SEMANA'
  const anchoSello = Math.min(medir(sello, 50, 900) + 80, ANCHO - 2 * MARGEN)
  ops.push({ tipo: 'rect', x: (ANCHO - anchoSello) / 2, y: arriba, ancho: anchoSello, alto: 96, color: BLANCO, radio: 16 })
  ops.push({ tipo: 'texto', texto: sello, x: ANCHO / 2, y: arriba + 66, tam: 50, color: '#0E2647', peso: 900, alinear: 'middle' })
  let y = arriba + 140
  renglones.forEach((r, i) => {
    ops.push({ tipo: 'rect', x: MARGEN, y, ancho: ANCHO - 2 * MARGEN, alto: 3, color: LINEA })
    if (r.escalones) {
      ops.push(...deEscalera(r, y, factor, i === 0, medir))
      y += altos[i]
      return
    }
    if (partido[i]) {
      ops.push(...deCategoria(r, y, paso * factor, Math.round(tamNombre * factor), i === 0, medir, porMonto[i]))
      y += altos[i]
      return
    }
    // El precio se achica (hasta 56) antes de cortar el nombre.
    let tamPrecio = Math.min(i === 0 ? 96 : 70, Math.floor(paso * (i === 0 ? 0.55 : 0.42)))
    while (tamPrecio > 56 && medir(r.nombre, tamNombre, 800) > ANCHO - 2 * MARGEN - medir(r.precio, tamPrecio, 900) - 30) tamPrecio -= 4
    ops.push({ tipo: 'texto', texto: r.precio, x: ANCHO - MARGEN, y: y + Math.round(paso * 0.55), tam: tamPrecio, color: i === 0 ? AMARILLO : BLANCO, peso: 900, alinear: 'end' })
    const libre = ANCHO - 2 * MARGEN - medir(r.precio, tamPrecio, 900) - 30
    const nombre = medir(r.nombre, tamNombre, 800) <= libre ? r.nombre : cortarConPuntos(r.nombre, libre, tamNombre, medir)
    ops.push({ tipo: 'texto', texto: nombre, x: MARGEN, y: y + Math.round(paso * 0.45), tam: tamNombre, color: BLANCO, peso: 800, alinear: 'start' })
    const tam = Math.round(tamNombre * 0.8)
    const base = y + Math.round(paso * 0.45) + tam + 14
    if (r.kilo !== '') ops.push({ tipo: 'texto', texto: r.kilo, x: ANCHO - MARGEN, y: base, tam, color: SUAVE, peso: 600, alinear: 'end' })
    if (r.condicion) ops.push({ tipo: 'texto', texto: medir(r.condicion, tam, 600) <= ANCHO - 2 * MARGEN ? r.condicion : cortarConPuntos(r.condicion, ANCHO - 2 * MARGEN, tam, medir), x: MARGEN, y: base, tam, color: SUAVE, peso: 600, alinear: 'start' })
    if (r.antes !== '') {
      ops.push({ tipo: 'texto', texto: r.antes, x: MARGEN, y: base, tam, color: SUAVE, peso: 500, alinear: 'start' })
      ops.push({ tipo: 'tachado', x: MARGEN, y: base - Math.round(tam * 0.32), ancho: medir(r.antes, tam, 500), color: SUAVE })
    }
    y += altos[i]
  })
  const pie = [hastaDe(ofertas), comercio].filter((t) => t !== '').join(' · ')
  ops.push({ tipo: 'texto', texto: pie, x: ANCHO / 2, y: arriba + bloque - 20, tam: 40, color: SUAVE, peso: renglones.some((r) => r.escalones) ? 400 : 600, alinear: 'middle' })
  return { ancho: ANCHO, alto, operaciones: ops }
}

/**
 * Fotos de otros productos («+ Otra foto del catálogo»). En la pieza de una oferta van en recuadros a los costados del
 * producto (tres por lado); en la de varias, en una tira debajo (el posteo se alarga lo que ocupa la tira).
 */
export function conFotosExtra(pieza: Pieza, urls: readonly string[]): Pieza {
  const usables = urls.slice(0, 6)
  if (usables.length === 0) return pieza
  const lado = 150
  const deVarias = pieza.operaciones[0]?.tipo === 'rect' && pieza.operaciones[0].color === FONDO
  const extra = usables.flatMap((url, i): Operacion[] => {
    const hueco = 18
    const x = deVarias
      ? (pieza.ancho - usables.length * lado - (usables.length - 1) * hueco) / 2 + i * (lado + hueco)
      : i < 3 ? 40 : pieza.ancho - 40 - lado
    const y = deVarias ? pieza.alto - hueco - (pieza.alto === 1920 ? 200 : 0) : (pieza.alto === 1920 ? 485 : 200) + (i % 3) * (lado + hueco)
    return [
      { tipo: 'rect', x, y, ancho: lado, alto: lado, color: BLANCO, radio: 20 },
      { tipo: 'foto', url, x: x + 10, y: y + 10, ancho: lado - 20, alto: lado - 20 },
    ]
  })
  if (!deVarias || pieza.alto === 1920) {
    const operaciones = deVarias ? extra.map((o) => (o.tipo === 'rect' || o.tipo === 'foto' ? { ...o, y: o.y - lado } : o)) : extra
    return { ...pieza, operaciones: [...pieza.operaciones, ...operaciones] }
  }
  const alto = pieza.alto + lado + 36
  const [fondo, ...resto] = pieza.operaciones
  return { ancho: pieza.ancho, alto, operaciones: [{ ...fondo, alto } as Operacion, ...resto, ...extra] }
}
