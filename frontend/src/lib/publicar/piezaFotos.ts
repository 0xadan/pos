// La imagen con foto para compartir desde el celular (RF-57, RF-73; láminas docs/diseno/android/04p-pantallas.html): una
// oferta con su foto en grande, o hasta seis en tarjetas. Pura, sin DOM: `lienzo.ts` la pinta. Los renglones son los mismos
// que en la pieza de la PC, así que dicen los mismos precios.
import type { Publicacion } from '../publicacionApi'
import { ajustarTexto, cortarConPuntos, type Medir } from './ajuste'
import { hastaDe, renglonDe, type Operacion, type Pieza, type Renglon } from './piezaVarias'

export type Tono = 'azul' | 'claro'
type Texto = Extract<Operacion, { tipo: 'texto' }>

const ANCHO = 1080
const MARGEN = 64
const UTIL = ANCHO - 2 * MARGEN
const HUECO = 24
const TINTA = '#0E2647'
const GRIS = '#4A5766'

interface Paleta {
  fondo: string
  tarjeta: string
  titulo: string
  suave: string
  precio: string
}
const PALETAS: Record<Tono, Paleta> = {
  azul: { fondo: '#13315C', tarjeta: '#FFFFFF', titulo: '#FFFFFF', suave: '#D7E0EE', precio: '#FFC627' },
  claro: { fondo: '#FFFFFF', tarjeta: '#E9EEF5', titulo: TINTA, suave: GRIS, precio: '#13315C' },
}
/** Lo que WhatsApp tapa en un Estado: nada importante ahí. */
const LIBRE_ESTADO = { arriba: 230, abajo: 270 }

/** Las fotos de una oferta, sin repetir; hasta cuatro. */
const fotosDe = (p: Publicacion): string[] => [...new Set(p.items.flatMap((i) => (i.fotoUrl === null ? [] : [i.fotoUrl])))].slice(0, 4)

/** El tamaño de letra, hasta `min`, con el que entra en una línea; si ni así, cortado. */
function unaLinea(texto: string, ancho: number, max: number, min: number, peso: number, medir: Medir): { texto: string; tam: number } {
  let tam = max
  while (tam > min && medir(texto, tam, peso) > ancho) tam -= 2
  return { texto: medir(texto, tam, peso) > ancho ? cortarConPuntos(texto, ancho, tam, medir) : texto, tam }
}

interface Caja {
  x: number
  y: number
  ancho: number
  alto: number
}

function ponerFotos(ops: Operacion[], fotos: string[], c: Caja): void {
  const cols = fotos.length > 1 ? 2 : 1
  const filas = Math.ceil(fotos.length / cols)
  const ancho = (c.ancho - (cols - 1) * HUECO) / cols
  const alto = (c.alto - (filas - 1) * HUECO) / filas
  fotos.forEach((url, i) => {
    // La que queda sola en la última fila va al medio.
    const sola = i === fotos.length - 1 && fotos.length % cols === 1 && cols > 1
    ops.push({ tipo: 'foto', url, x: sola ? c.x + (c.ancho - ancho) / 2 : c.x + (i % cols) * (ancho + HUECO), y: c.y + Math.floor(i / cols) * (alto + HUECO), ancho, alto })
  })
}

interface Letras {
  nombre: number
  nombreMin: number
  lineas: number
  chica: number
  precio: number
}

/** El nombre (o no), lo de antes, el precio y el kilo, uno abajo del otro y centrados. `y`: el borde de arriba. */
function textos(r: Renglon, conNombre: boolean, cx: number, y: number, ancho: number, l: Letras, col: { titulo: string; suave: string; precio: string }, medir: Medir): { ops: Operacion[]; alto: number } {
  const ops: Operacion[] = []
  let base = y
  const poner = (texto: string, tam: number, peso: number, color: string): Texto => {
    base += Math.round(tam * 1.16)
    const t: Texto = { tipo: 'texto', texto, x: cx, y: base - Math.round(tam * 0.24), tam, color, peso, alinear: 'middle' }
    ops.push(t)
    return t
  }
  if (conNombre) {
    const n = ajustarTexto(r.nombre, ancho, l.nombre, l.nombreMin, medir, l.lineas)
    for (const linea of n.lineas) poner(linea, n.tam, 800, col.titulo)
  }
  if (r.condicion) {
    const c = unaLinea(r.condicion, ancho, l.chica, Math.round(l.chica * 0.7), 600, medir)
    poner(c.texto, c.tam, 600, col.suave)
  }
  if (r.antes !== '') {
    const a = unaLinea(r.antes, ancho, l.chica, Math.round(l.chica * 0.7), 500, medir)
    const t = poner(a.texto, a.tam, 500, col.suave)
    const w = medir(a.texto, a.tam, 500)
    ops.push({ tipo: 'tachado', x: cx - w / 2, y: t.y - Math.round(a.tam * 0.32), ancho: w, color: col.suave })
  }
  if (r.escalones) {
    // Escalera: un renglón por escalón en lugar del precio.
    for (const e of r.escalones) {
      const t = unaLinea(`${e.rotulo}: ${e.precio} c/u`, ancho, Math.round(l.precio * 0.45), Math.round(l.chica * 0.7), 900, medir)
      poner(t.texto, t.tam, 900, col.precio)
    }
  } else {
    const p = unaLinea(r.precio, ancho, l.precio, Math.round(l.precio * 0.4), 900, medir)
    poner(p.texto, p.tam, 900, col.precio)
  }
  if (r.kilo !== '') {
    const k = unaLinea(r.kilo, ancho, l.chica, Math.round(l.chica * 0.7), 600, medir)
    poner(k.texto, k.tam, 600, col.suave)
  }
  return { ops, alto: base - y }
}

/** Una sola: la foto en grande. Sin foto, el nombre ocupa su lugar. */
function deUna(p: Publicacion, caja: Caja, pal: Paleta, medir: Medir): Operacion[] {
  const fotos = fotosDe(p)
  const letras: Letras = { nombre: 68, nombreMin: 44, lineas: 2, chica: 46, precio: 190 }
  const cx = ANCHO / 2
  const abajo = textos(renglonDe(p), fotos.length > 0, cx, 0, caja.ancho, letras, pal, medir)
  const y = caja.y + caja.alto - abajo.alto
  const ops: Operacion[] = []
  const alto = y - caja.y - HUECO
  if (fotos.length > 0) {
    ops.push({ tipo: 'rect', x: caja.x, y: caja.y, ancho: caja.ancho, alto, color: pal.tarjeta, radio: 32 })
    ponerFotos(ops, fotos, { x: caja.x + HUECO, y: caja.y + HUECO, ancho: caja.ancho - 2 * HUECO, alto: alto - 2 * HUECO })
  } else {
    const n = ajustarTexto(renglonDe(p).nombre, caja.ancho, 120, 64, medir, 4)
    const paso = Math.round(n.tam * 1.16)
    const primera = caja.y + (alto - n.lineas.length * paso) / 2 + n.tam
    n.lineas.forEach((texto, i) => ops.push({ tipo: 'texto', texto, x: cx, y: Math.round(primera + i * paso), tam: n.tam, color: pal.titulo, peso: 800, alinear: 'middle' }))
  }
  return [...ops, ...textos(renglonDe(p), fotos.length > 0, cx, y, caja.ancho, letras, pal, medir).ops]
}

/** De dos a seis: una tarjeta por oferta, en dos columnas. */
function deVarias(ofertas: readonly Publicacion[], caja: Caja, pal: Paleta, medir: Medir): Operacion[] {
  const filas = Math.ceil(ofertas.length / 2)
  const ancho = (caja.ancho - HUECO) / 2
  const alto = Math.min((caja.alto - (filas - 1) * HUECO) / filas, 760)
  const arriba = caja.y + (caja.alto - filas * alto - (filas - 1) * HUECO) / 2
  const letras: Letras = filas > 2 ? { nombre: 34, nombreMin: 28, lineas: 1, chica: 26, precio: 62 } : { nombre: 40, nombreMin: 30, lineas: 2, chica: 32, precio: 84 }
  const col = { titulo: TINTA, suave: GRIS, precio: '#13315C' }
  return ofertas.flatMap((p, i): Operacion[] => {
    const sola = i === ofertas.length - 1 && ofertas.length % 2 === 1
    const x = sola ? (ANCHO - ancho) / 2 : caja.x + (i % 2) * (ancho + HUECO)
    const y = arriba + Math.floor(i / 2) * (alto + HUECO)
    const fotos = fotosDe(p)
    const cx = x + ancho / 2
    const util = ancho - 2 * HUECO
    const r = renglonDe(p)
    const medido = textos(r, true, cx, 0, util, letras, col, medir).alto
    const libre = alto - medido - 2 * HUECO
    // Sin foto el texto queda al medio de la tarjeta.
    const yTexto = fotos.length > 0 ? y + alto - HUECO / 2 - medido : y + (alto - medido) / 2
    const ops: Operacion[] = [{ tipo: 'rect', x, y, ancho, alto, color: pal.tarjeta, radio: 24 }]
    if (fotos.length > 0) ponerFotos(ops, fotos, { x: x + HUECO, y: y + HUECO, ancho: util, alto: libre })
    return [...ops, ...textos(r, true, cx, yTexto, util, letras, col, medir).ops]
  })
}

export function armarPiezaFotos(ofertas: readonly Publicacion[], local: { comercio: string; direccion: string }, tono: Tono, alto: 1350 | 1920, medir: Medir): Pieza {
  const pal = PALETAS[tono]
  const arriba = alto === 1920 ? LIBRE_ESTADO.arriba : 56
  const fin = alto - (alto === 1920 ? LIBRE_ESTADO.abajo : 56)
  const ops: Operacion[] = [{ tipo: 'rect', x: 0, y: 0, ancho: ANCHO, alto, color: pal.fondo }]
  let y = arriba
  if (local.comercio !== '') {
    const c = unaLinea(local.comercio, UTIL, 56, 32, 900, medir)
    ops.push({ tipo: 'texto', texto: c.texto, x: ANCHO / 2, y: arriba + 50, tam: c.tam, color: pal.titulo, peso: 900, alinear: 'middle' })
    y += 90
  }
  const pie = unaLinea([hastaDe(ofertas), local.direccion].filter((t) => t !== '').join(' · '), UTIL, 40, 28, 600, medir)
  const caja: Caja = { x: MARGEN, y, ancho: UTIL, alto: fin - 66 - y }
  ops.push(...(ofertas.length === 1 ? deUna(ofertas[0], caja, pal, medir) : deVarias(ofertas, caja, pal, medir)))
  ops.push({ tipo: 'texto', texto: pie.texto, x: ANCHO / 2, y: fin - 10, tam: pie.tam, color: pal.suave, peso: 600, alinear: 'middle' })
  return { ancho: ANCHO, alto, operaciones: ops }
}
