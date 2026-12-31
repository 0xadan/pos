// Piezas para armar los moldes de los carteles (RF-16, ADR 0068, plan T-PC5-03). Es el mismo juego de
// funciones con el que se dibujaron los artboards del lienzo (T, R, L, tach, badge, precio, cabecera,
// barras, cinta, salame, queso, tag), pasadas a TypeScript: cada una devuelve elementos SVG como datos y
// `Dibujo.svelte` los pinta. No calcula plata: solo recibe textos ya formateados. Las medidas de texto salen
// de las tablas de Liberation (`medidas.ts`), igual que en el lienzo.
import { anchoEm } from './medidas'

export type Familia = 'CartelSans' | 'CartelSerif'
export type Ancla = 'start' | 'middle' | 'end'

interface Base {
  /** `transform` del elemento (giro de la cinta, escala de las hojas de 2 y 4). */
  tr?: string
}
export interface ElTexto extends Base {
  k: 't'
  x: number
  y: number
  s: number
  txt: string
  peso: 400 | 700
  it?: boolean
  fam: Familia
  a: Ancla
  fill: string
  fit?: number
  ls?: number
}
export interface ElRect extends Base {
  k: 'r'
  x: number
  y: number
  w: number
  h: number
  r: number
  fill: string
  stroke?: string
  sw?: number
}
export interface ElLinea extends Base {
  k: 'l'
  x1: number
  y1: number
  x2: number
  y2: number
  sw: number
  stroke: string
  dash?: string
  round?: boolean
}
export interface ElPoligono extends Base {
  k: 'p'
  puntos: string
  fill: string
}
export interface ElCirculo extends Base {
  k: 'c'
  cx: number
  cy: number
  r: number
  fill: string
  stroke?: string
  sw?: number
}
/** Código de barras EAN (CodigoBarras.svelte). */
export interface ElEan extends Base {
  k: 'ean'
  x: number
  y: number
  codigo: string
  mod: number
  h: number
  dig: number
}
export type El = ElTexto | ElRect | ElLinea | ElPoligono | ElCirculo | ElEan

export const NEGRO = '#000'
export const BLANCO = '#FFF'

const r2 = (n: number): number => Math.round(n * 100) / 100
const r3 = (n: number): number => Math.round(n * 1000) / 1000

/** Ancho de un texto sans en unidades del dibujo (cuerpo `s`). */
export function W(txt: string, s: number, bold = true): number {
  return (anchoEm(txt, bold ? 'SANS_700' : 'SANS_400') * s) / 1000
}
/** Ancho de un texto con serifa (negrita, o cursiva 400). */
export function WS(txt: string, s: number, it = false): number {
  return (anchoEm(txt, it ? 'SERIF_400I' : 'SERIF_700') * s) / 1000
}

interface OpT {
  b?: boolean
  a?: Ancla
  fill?: string
  maxw?: number
  ls?: number
  fit?: number
  fam?: Familia
  it?: boolean
}
/** Texto sans. `maxw`: si no entra, se aprieta con `textLength`; `fit`: ancho fijo (siempre se aplica). */
export function T(x: number, y: number, txt: string, s: number, o: OpT = {}): ElTexto {
  const b = o.b ?? true
  const ls = o.ls ?? 0
  const el: ElTexto = { k: 't', x: r2(x), y: r2(y), s: r3(s), txt, peso: b ? 700 : 400, fam: o.fam ?? 'CartelSans', a: o.a ?? 'start', fill: o.fill ?? NEGRO }
  if (ls) el.ls = ls
  if (o.fit !== undefined) el.fit = r2(o.fit)
  else if (o.maxw !== undefined && W(txt, s, b) + ls * txt.length > o.maxw) el.fit = r2(o.maxw)
  return el
}
/** Texto con serifa (fiambrería): negrita, o cursiva 400 con `it`. */
export function TS(x: number, y: number, txt: string, s: number, o: OpT = {}): ElTexto {
  const it = o.it ?? false
  const ls = o.ls ?? 0
  const el: ElTexto = { k: 't', x: r2(x), y: r2(y), s: r3(s), txt, peso: it ? 400 : 700, fam: 'CartelSerif', a: o.a ?? 'start', fill: o.fill ?? NEGRO }
  if (it) el.it = true
  if (ls) el.ls = ls
  if (o.maxw !== undefined && WS(txt, s, it) + ls * txt.length > o.maxw) el.fit = r2(o.maxw)
  return el
}
export function R(x: number, y: number, w: number, h: number, r = 0, fill = NEGRO, stroke?: string, sw?: number): ElRect {
  const el: ElRect = { k: 'r', x: r2(x), y: r2(y), w: r2(w), h: r2(h), r, fill }
  if (stroke !== undefined) {
    el.stroke = stroke
    el.sw = sw
  }
  return el
}
export function L(x1: number, y1: number, x2: number, y2: number, sw = 0.35, stroke = NEGRO): ElLinea {
  return { k: 'l', x1: r2(x1), y1: r2(y1), x2: r2(x2), y2: r2(y2), sw: r3(sw), stroke }
}
export function P(puntos: [number, number][], fill = NEGRO): ElPoligono {
  return { k: 'p', puntos: puntos.map(([x, y]) => `${r2(x)},${r2(y)}`).join(' '), fill }
}
export function C(cx: number, cy: number, r: number, fill = NEGRO, stroke?: string, sw?: number): ElCirculo {
  const el: ElCirculo = { k: 'c', cx: r2(cx), cy: r2(cy), r: r2(r), fill }
  if (stroke !== undefined) {
    el.stroke = stroke
    el.sw = sw
  }
  return el
}
/** Aplica un `transform` a un grupo de elementos. */
export function con(els: El[], tr: string): El[] {
  return els.map((e) => ({ ...e, tr: e.tr ? `${tr} ${e.tr}` : tr }))
}

function origen(x: number, w: number, a: Ancla): number {
  return a === 'end' ? x - w : a === 'middle' ? x - w / 2 : x
}
/** Texto tachado (precio de antes). */
export function tach(x: number, y: number, txt: string, s: number, b = true, a: Ancla = 'start'): El[] {
  const w = W(txt, s, b)
  const x0 = origen(x, w, a)
  return [T(x, y, txt, s, { b, a }), L(x0 - 0.3, y - s * 0.33, x0 + w + 0.3, y - s * 0.33, Math.max(0.3, s * 0.09))]
}
/** Etiqueta negra (o blanca con borde) con texto. Devuelve también su ancho. */
export function badge(x: number, y: number, txt: string, s: number, pad = 1.2, inv = true, a: Ancla = 'start'): { els: El[]; w: number } {
  const w = W(txt, s) + 2 * pad
  const h = s * 1.25
  const x0 = origen(x, w, a)
  return {
    els: [R(x0, y - h * 0.78, w, h, 0.9, inv ? NEGRO : BLANCO, NEGRO, 0.35), T(x0 + w / 2, y, txt, s, { a: 'middle', fill: inv ? BLANCO : NEGRO })],
    w,
  }
}
/** Ancho del precio grande ($ chico, entero grande, centavos arriba). */
export function precioAncho(entero: string, cent: string, s: number): number {
  return W('$', s * 0.42) + 0.5 + W(entero, s) + 0.4 + W(cent, s * 0.38)
}
/** Precio alineado a la derecha en `xr`: `$` chico, entero grande, centavos arriba y subrayados. */
export function precio(xr: number, yb: number, entero: string, cent: string, s: number, maxw?: number, fill = NEGRO): { els: El[]; w: number } {
  let sc = s
  if (maxw !== undefined) while (precioAncho(entero, cent, sc) > maxw && sc > 4) sc -= 0.25
  const wc = W(cent, sc * 0.38)
  const wi = W(entero, sc)
  const wd = W('$', sc * 0.42)
  const xc = xr - wc
  const xi = xc - 0.4 - wi
  const xd = xi - 0.5 - wd
  const cap = sc * 0.72
  const yc = yb - cap + sc * 0.38 * 0.72
  return {
    els: [
      T(xd, yb - cap + sc * 0.42 * 0.72, '$', sc * 0.42, { fill }),
      T(xi, yb, entero, sc, { fill }),
      T(xc, yc, cent, sc * 0.38, { fill }),
      L(xc, yc + 0.9, xc + wc, yc + 0.9, Math.max(0.3, sc * 0.03), fill),
    ],
    w: precioAncho(entero, cent, sc),
  }
}
// ---------- Etiquetas de 80 mm: sin marco, a todo el ancho del papel (72 mm = 576 puntos) ----------
/** Ancho del papel imprimible y margen de rayas, recuadros y textos contra el borde. */
export const ANCHO80 = 72
export const BORDE = 0.4

/** Palabras en renglones de hasta `maxw` (una palabra sola más ancha queda en su renglón). */
export function envolver(txt: string, s: number, maxw: number): string[] {
  const o: string[] = []
  for (const palabra of txt.split(' ').filter((x) => x)) {
    const junto = o.length > 0 ? `${o[o.length - 1]} ${palabra}` : palabra
    if (o.length > 0 && W(junto, s) <= maxw) o[o.length - 1] = junto
    else o.push(palabra)
  }
  return o
}

/**
 * Nombre en renglones (dos, o `max` en las columnas angostas): si entra apretando poco, uno; si no, se parte,
 * achicando la letra hasta el 65 %. `y` es la línea base del primero; `extra`, lo que se corre lo que sigue.
 */
export function nombre(x: number, y: number, txt: string, s: number, maxw: number, a: Ancla = 'start', max = 2): { els: El[]; extra: number } {
  if (W(txt, s) <= maxw * 1.15) return { els: [T(x, y, txt, s, { a, maxw })], extra: 0 }
  let sc = s
  let r = envolver(txt, sc, maxw)
  while (sc > s * 0.65 && (r.length > max || r.some((t) => W(t, sc) > maxw * 1.15))) {
    sc -= 0.25
    r = envolver(txt, sc, maxw)
  }
  if (r.length > max) r = [...r.slice(0, max - 1), r.slice(max - 1).join(' ')]
  const paso = sc * 1.1
  return { els: r.map((t, i) => T(x, y + i * paso, t, sc, { a, maxw })), extra: (r.length - 1) * paso }
}

/**
 * Precio que llena de `x0` a `x1`: `$`, entero y centavos con la letra `s`; si no entra se aprieta (hasta
 * `min`) y recién después se achica; si sobra lugar, se estira hasta un 20 %.
 */
export function precioLleno(x0: number, x1: number, yb: number, entero: string, cent: string, s: number, o: { min?: number; fill?: string } = {}): El[] {
  const min = o.min ?? 0.75
  const fill = o.fill ?? NEGRO
  const avail = x1 - x0
  let sc = s
  while (precioAncho(entero, cent, sc) * min > avail && sc > 4) sc -= 0.25
  const natural = precioAncho(entero, cent, sc)
  const f = Math.min(avail / natural, 1.2)
  const wd = W('$', sc * 0.42) * f
  const wi = W(entero, sc) * f
  const wc = W(cent, sc * 0.38) * f
  const xd = x0 + (avail - natural * f) / 2
  const xi = xd + wd + 0.5 * f
  const xc = xi + wi + 0.4 * f
  const cap = sc * 0.72
  const yc = yb - cap + sc * 0.38 * 0.72
  return [
    T(xd, yb - cap + sc * 0.42 * 0.72, '$', sc * 0.42, { fill, fit: wd }),
    T(xi, yb, entero, sc, { fill, fit: wi }),
    T(xc, yc, cent, sc * 0.38, { fill, fit: wc }),
    L(xc, yc + 1, xc + wc, yc + 1, Math.max(0.4, sc * 0.035), fill),
  ]
}

/** Cabecera negra de las etiquetas de 80 mm: pastilla blanca con la banda, comercio (si hay lugar) y fecha. */
export function cabecera(w: number, pill: string, fecha: string, tienda: string, h = 9): El[] {
  const o: El[] = [R(0, 0, w, h)]
  const pw = Math.min(W(pill, 4) + 0.35 * pill.length + 3, 44)
  o.push(R(1, 1.4, pw, h - 2.8, 1.1, BLANCO))
  o.push(T(1 + pw / 2, h - 3, pill, 4, { a: 'middle', ls: 0.35, maxw: pw - 2 }))
  const libre = w - 1 - W(fecha, 3.4) - 1.5 - (1 + pw + 1.5)
  // El comercio va solo si se lee: apretado a menos del 80 % no entra.
  if (tienda && libre >= W(tienda, 2.8) * 0.8) o.push(T(1 + pw + 1.5 + libre / 2, h - 3.2, tienda, 2.8, { a: 'middle', fill: BLANCO, maxw: libre }))
  o.push(T(w - 1, h - 3.1, fecha, 3.4, { a: 'end', fill: BLANCO }))
  return o
}
/** Franja negra del pie con la vigencia, en los renglones que haga falta. `y` es su borde de arriba. */
export function pie(w: number, y: number, txt: string, s = 3.4): { els: El[]; h: number } {
  const corte = txt.indexOf(' O HASTA ')
  const partes = corte < 0 ? [txt] : [txt.slice(0, corte), txt.slice(corte + 1)]
  const renglones = partes.flatMap((p) => envolver(p, s, w - 2))
  const h = renglones.length * s * 1.25 + 2.6
  return {
    els: [R(0, y, w, h), ...renglones.map((t, i) => T(w / 2, y + 1.6 + s * 0.8 + i * s * 1.25, t, s, { a: 'middle', fill: BLANCO, maxw: w - 2 }))],
    h,
  }
}
/** Código de barras EAN (no dibuja nada si no hay código; los módulos los resuelve CodigoBarras). */
export function ean(x: number, y: number, codigo: string | null | undefined, mod = 0.25, h = 9, dig = 2.1): El[] {
  if (!codigo) return []
  return [{ k: 'ean', x: r2(x), y: r2(y), codigo, mod, h, dig }]
}

// ---------- Fiambrería: doble marco, guarda a cuadros, cinta, salame y queso, etiqueta de peso ----------
export function cuadros(x: number, y: number, w: number, c: number): El[] {
  const n = Math.floor(w / c)
  const x0 = x + (w - n * c) / 2
  const o: El[] = []
  for (let f = 0; f < 2; f++) for (let i = 0; i < n; i++) if ((i + f) % 2 === 0) o.push(R(x0 + i * c, y + f * c, c, c))
  return o
}
export function cinta(cx: number, y: number, w: number, h: number, txt: string, s: number): El[] {
  const k = h * 0.4
  const x0 = cx - w / 2
  const x1 = cx + w / 2
  return [
    P([[x0 - k, y], [x1 + k, y], [x1, y + h / 2], [x1 + k, y + h], [x0 - k, y + h], [x0, y + h / 2]]),
    TS(cx, y + h / 2 + s * 0.34, txt, s, { a: 'middle', fill: BLANCO, maxw: w - 2, ls: s * 0.08 }),
  ]
}
export function salame(cx: number, cy: number, r: number): El[] {
  const o: El[] = [C(cx, cy, r), C(cx, cy, r * 0.86, 'none', BLANCO, r * 0.05)]
  for (const [d, a] of [[0.45, 20], [0.3, 140], [0.6, 250], [0.55, 95], [0.12, 300], [0.62, 330], [0.42, 200], [0.6, 170]] as const) {
    o.push(C(cx + d * r * Math.cos((a * Math.PI) / 180), cy + d * r * Math.sin((a * Math.PI) / 180), r * 0.1, BLANCO))
  }
  return o
}
export function queso(cx: number, cy: number, s: number): El[] {
  const o: El[] = [P([[cx - s, cy + s * 0.55], [cx + s, cy + s * 0.55], [cx + s, cy - s * 0.6]])]
  for (const [dx, dy, r] of [[0.45, 0.25, 0.13], [0.7, -0.15, 0.1], [0.1, 0.38, 0.08], [0.78, 0.3, 0.07]] as const) o.push(C(cx + dx * s, cy + dy * s, r * s, BLANCO))
  return o
}
/** Etiqueta colgante con el peso. */
export function tag(x: number, y: number, w: number, h: number, txt: string, s: number): El[] {
  const p = h * 0.42
  const cx = x + p * 1.25 + (w - p * 1.25) / 2
  return [
    P([[x, y + h / 2], [x + p, y], [x + w, y], [x + w, y + h], [x + p, y + h]]),
    C(x + p * 0.85, y + h / 2, h * 0.09, BLANCO),
    T(cx, y + h / 2 + s * 0.36, txt, s, { a: 'middle', fill: BLANCO, maxw: w - p * 1.4 }),
  ]
}
export function marcoF(x: number, y: number, w: number, h: number, sw = 1.2, gap = 1.6, sw2 = 0.35): El[] {
  return [
    R(x, y, w, h, 0, 'none', NEGRO, sw),
    R(x + gap + sw / 2, y + gap + sw / 2, w - 2 * gap - sw, h - 2 * gap - sw, 0, 'none', NEGRO, sw2),
  ]
}
/** Línea de corte punteada (hojas de 2 y 4). */
export function corte(x1: number, y1: number, x2: number, y2: number): El {
  return { k: 'l', x1, y1, x2, y2, sw: 0.3, stroke: NEGRO, dash: '2 2' }
}

/** Ancho de un número grande (dígitos y puntos): como `digitos()` del lienzo. */
export function anchoDigitos(txt: string, porDigito: number, punto: number): number {
  let t = 0
  for (const ch of txt) t += ch === '.' || ch === ',' ? punto : porDigito
  return t
}
