// La pieza (imagen de la oferta) como lista pura de operaciones de dibujo (RF-57, RF-73, HU-11, HU-22). Medidas,
// tipografía y colores de los dibujos Almacén (../pos-rediseno/almacen/project/Pieza*.dc.html). Nada de DOM:
// `lienzo.ts` las pinta. Los importes se formatean con `formatearPantalla` y se restan en centavos enteros.
import { formatearPantalla } from '../dinero'
import type { ItemPublicacion, Publicacion } from '../publicacionApi'
import { ajustarTexto, cortarConPuntos, type Medir } from './ajuste'
import { PALETAS, type Paleta } from './paleta'
import type { Plantilla } from './plantillas'
import { ahorro, rotuloItem, tituloPieza, vigenciaPieza } from './textos'

export type Formato = 'posteo' | 'estado'

export interface DatosPieza {
  publicacion: Publicacion
  /** Nombre del comercio (`nombre_fantasia`). */
  comercio: string
}

interface Rotacion {
  grados: number
  cx: number
  cy: number
}

export type Operacion =
  | { tipo: 'rect'; x: number; y: number; ancho: number; alto: number; color: string; radio?: number; rotar?: Rotacion }
  | { tipo: 'circulo'; cx: number; cy: number; r: number; color: string }
  /** La onda: de (0, y) a (ancho, y1) con control en (ancho/2, control), rellena hasta `abajo`. */
  | { tipo: 'curva'; y: number; y1: number; control: number; abajo: number; ancho: number; color: string }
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
      espaciado?: number
      rotar?: Rotacion
    }
  | { tipo: 'foto'; url: string; x: number; y: number; ancho: number; alto: number }
  | { tipo: 'tachado'; x: number; y: number; ancho: number; color: string }

export interface Pieza {
  ancho: number
  alto: number
  operaciones: Operacion[]
}

/** Lo que tapa WhatsApp en una historia: nada importante en los 230 px de arriba ni en los 270 de abajo (HU-22). */
export const ZONAS_ESTADO = { arriba: 230, abajo: 270 } as const

const ANCHO = 1080
const MARGEN = 64
const TINTA = '#20251F'

/** Desplazamientos de cada bloque del Estado respecto del Posteo (medidos en los dibujos). */
interface Desvios {
  alto: number
  cabecera: number
  centro: number
  bajo: number
  banda: number
}
const DESVIOS: Record<Formato, Desvios> = {
  posteo: { alto: 1350, cabecera: 0, centro: 0, bajo: 0, banda: 0 },
  estado: { alto: 1920, cabecera: 190, centro: 285, bajo: 380, banda: 360 },
}

function texto(ops: Operacion[], o: Omit<Extract<Operacion, { tipo: 'texto' }>, 'tipo'>): void {
  ops.push({ tipo: 'texto', ...o })
}

/** Una sola línea que achica la letra y, al mínimo, corta con «…». */
function unaLinea(t: string, ancho: number, tamMax: number, tamMin: number, medir: Medir): { tam: number; texto: string } {
  for (let tam = tamMax; tam >= tamMin; tam--) if (medir(t, tam) <= ancho) return { tam, texto: t }
  return { tam: tamMin, texto: cortarConPuntos(t, ancho, tamMin, medir) }
}

function cabecera(ops: Operacion[], d: DatosPieza, pal: Paleta, plantilla: Plantilla, f: Desvios, medir: Medir): void {
  const finde = plantilla === 'finde'
  const yBase = 104 + f.cabecera
  const sello = finde ? { x: 716, ancho: 316, texto: 'FIN DE SEMANA', tam: 36 } : { x: 792, ancho: 240, texto: 'OFERTA', tam: 46 }
  if (d.comercio !== '') {
    const l = unaLinea(d.comercio, sello.x - MARGEN - 24, 46, 28, medir)
    texto(ops, { texto: l.texto, x: MARGEN, y: yBase, tam: l.tam, color: pal.comercio, peso: 800, alinear: 'start' })
  }
  const rotar = { grados: 4, cx: 890, cy: 88 + f.cabecera }
  ops.push({ tipo: 'rect', x: sello.x, y: 44 + f.cabecera, ancho: sello.ancho, alto: 84, color: pal.sello, radio: 42, rotar })
  texto(ops, { texto: sello.texto, x: sello.x + sello.ancho / 2, y: 102 + f.cabecera, tam: sello.tam, color: pal.selloTexto, peso: 900, alinear: 'middle', rotar })
}

function precioYBanda(ops: Operacion[], d: DatosPieza, pal: Paleta, f: Desvios, medir: Medir, conTitulo: boolean): void {
  const p = d.publicacion
  const bajo = f.bajo
  ops.push({ tipo: 'curva', y: 840 + bajo, y1: 840 + bajo, control: 760 + bajo, abajo: f.alto, ancho: ANCHO, color: pal.onda })

  const ahorrado = ahorro(p)
  // Título (decisión 6), hasta 2 líneas; con 2 se sube un poco para no pisar el precio.
  if (conTitulo) {
    const titulo = ajustarTexto(tituloPieza(p), ANCHO - 2 * MARGEN, 58, 36, medir)
    const paso = Math.round(titulo.tam * 0.98)
    const y0 = 924 + bajo - (titulo.lineas.length - 1) * 24
    titulo.lineas.forEach((l, i) => texto(ops, { texto: l, x: MARGEN, y: y0 + i * paso, tam: titulo.tam, color: pal.tinta, peso: 800, alinear: 'start' }))
  }

  const precio = formatearPantalla(p.precioOfertaCentavos)
  const anchoPrecio = ahorrado === null ? 940 : 660
  let tam = 196
  while (tam > 100 && medir(precio, tam) > anchoPrecio) tam -= 2
  texto(ops, { texto: precio, x: 52, y: 1120 + bajo, tam, color: pal.tinta, peso: 900, alinear: 'start', espaciado: -8 })

  // Oferta PRECIO de un pesable: el precio es por kg, no por la cantidad cargada (el backend lo evalúa con 1 kg).
  const unico = p.items.length === 1 ? p.items[0] : undefined
  if (p.tipo === 'PRECIO' && unico?.tipoProducto === 'PESABLE') {
    texto(ops, { texto: 'por kg', x: MARGEN, y: 1176 + bajo, tam: 40, color: pal.tinta, peso: 800, alinear: 'start' })
  }

  if (ahorrado !== null) {
    const antes = formatearPantalla(p.precioNormalCentavos)
    texto(ops, { texto: 'Antes', x: 1016, y: 1016 + bajo, tam: 38, color: pal.tinta, peso: 600, alinear: 'end' })
    texto(ops, { texto: antes, x: 1016, y: 1070 + bajo, tam: 56, color: pal.tinta, peso: 700, alinear: 'end' })
    const anchoAntes = medir(antes, 56, 700)
    ops.push({ tipo: 'tachado', x: 1016 - anchoAntes, y: 1070 + bajo - 17, ancho: anchoAntes, color: pal.tinta })
    const rotulo = `Ahorrás ${formatearPantalla(ahorrado)}`
    const ancho = 34 + 21 * rotulo.length // ancho del dibujo (Almacén), no el de la letra
    ops.push({ tipo: 'rect', x: 1016 - ancho, y: 1092 + bajo, ancho, alto: 62, color: pal.pildora, radio: 31 })
    texto(ops, { texto: rotulo, x: 1016 - ancho / 2, y: 1136 + bajo, tam: 36, color: pal.pildoraTexto, peso: 800, alinear: 'middle' })
  }

  const yBanda = 1250 + f.banda
  ops.push({ tipo: 'rect', x: 0, y: yBanda, ancho: ANCHO, alto: 100, color: pal.banda })
  const v = unaLinea(vigenciaPieza(p.vigenciaTexto), ANCHO - 2 * MARGEN, 44, 28, medir)
  texto(ops, { texto: v.texto, x: 540, y: yBanda + 65, tam: v.tam, color: pal.bandaTexto, peso: 800, alinear: 'middle' })
}

/** Foto de un ítem dentro de un recuadro (ajustada al cuadro por el ejecutor). */
function foto(ops: Operacion[], it: ItemPublicacion, x: number, y: number, ancho: number, alto: number): boolean {
  if (it.fotoUrl === null) return false
  ops.push({ tipo: 'foto', url: it.fotoUrl, x, y, ancho, alto })
  return true
}

/** Sin foto: el nombre va grande dentro del disco (decisión 4). */
function nombreEnDisco(ops: Operacion[], nombre: string, cx: number, cy: number, anchoMax: number, tamMax: number, tamMin: number, medir: Medir, maxLineas = 2): void {
  const a = ajustarTexto(nombre, anchoMax, tamMax, tamMin, medir, maxLineas)
  const paso = Math.round(a.tam * 1.18)
  a.lineas.forEach((l, i) => texto(ops, { texto: l, x: cx, y: cy + Math.round(a.tam * 0.28) + (i - (a.lineas.length - 1) / 2) * paso, tam: a.tam, color: TINTA, peso: 900, alinear: 'middle' }))
}

function unica(ops: Operacion[], d: DatosPieza, pal: Paleta, f: Desvios, medir: Medir): void {
  const it = d.publicacion.items[0]
  const cx = 540
  const cy = 489 + f.centro
  const r = f.alto === 1350 ? 295 : 330
  const sinFoto = it === undefined || it.fotoUrl === null
  ops.push({ tipo: 'circulo', cx, cy, r: sinFoto ? r + 5 : r, color: pal.disco })
  if (sinFoto) {
    nombreEnDisco(ops, it === undefined ? d.publicacion.titulo : tituloPieza(d.publicacion), cx, cy, 2 * r - 40, 78, 44, medir, 3)
    return
  }
  const lado = Math.round(r * 1.7)
  foto(ops, it, cx - lado / 2, cy - lado / 2, lado, lado)
}

function combo(ops: Operacion[], d: DatosPieza, pal: Paleta, f: Desvios, medir: Medir): void {
  const items = d.publicacion.items
  const n = Math.max(items.length, 1)
  const HUECO = 68
  const r = Math.min(216, Math.floor((ANCHO - 2 * MARGEN - (n - 1) * HUECO) / (2 * n)))
  const inicio = (ANCHO - (2 * n * r + (n - 1) * HUECO)) / 2
  const cy = 465 + f.centro
  items.forEach((it, i) => {
    const cx = inicio + r + i * (2 * r + HUECO)
    ops.push({ tipo: 'circulo', cx, cy, r, color: pal.disco })
    if (foto(ops, it, cx - r * 0.85, cy - r * 0.85, r * 1.7, r * 1.7)) {
      const l = ajustarTexto(rotuloItem(it), 2 * r + HUECO - 12, 40, 22, medir)
      l.lineas.forEach((t, k) => texto(ops, { texto: t, x: cx, y: cy + r + 58 + k * Math.round(l.tam * 1.15), tam: l.tam, color: pal.rotulo, peso: 700, alinear: 'middle' }))
    } else {
      nombreEnDisco(ops, rotuloItem(it), cx, cy, 2 * r - 40, Math.max(Math.round(r * 0.26), 20), 16, medir)
    }
  })
  const rm = Math.max(Math.round(r * 0.25), 24)
  for (let i = 0; i < items.length - 1; i++) {
    const cx = inicio + r + i * (2 * r + HUECO) + r + HUECO / 2
    const rc = Math.min(54, rm)
    ops.push({ tipo: 'circulo', cx, cy, r: rc, color: pal.mas })
    // «+» como dos barras blancas de 64×12 (trazo de 52 con puntas redondas), escaladas con el círculo.
    const e = rc / 54
    const largo = Math.round(64 * e), grueso = Math.max(Math.round(12 * e), 4)
    ops.push({ tipo: 'rect', x: cx - largo / 2, y: cy - grueso / 2, ancho: largo, alto: grueso, color: '#FFFFFF', radio: grueso / 2 })
    ops.push({ tipo: 'rect', x: cx - grueso / 2, y: cy - largo / 2, ancho: grueso, alto: largo, color: '#FFFFFF', radio: grueso / 2 })
  }
}

function grilla(ops: Operacion[], d: DatosPieza, pal: Paleta, f: Desvios, medir: Medir): void {
  const items = d.publicacion.items.slice(0, 4)
  const alto = f.alto === 1350 ? 291 : 386
  const y0 = f.alto === 1350 ? 160 : 350
  const paso = alto + 20
  items.forEach((it, i) => {
    const x = i % 2 === 0 ? 64 : 548
    const y = y0 + Math.floor(i / 2) * paso
    ops.push({ tipo: 'rect', x, y, ancho: 468, alto, color: pal.disco, radio: 32 })
    const conFoto = foto(ops, it, x + 54, y + 14, 360, alto - 74)
    const l = ajustarTexto(rotuloItem(it), 436, 32, 18, medir)
    if (conFoto) {
      l.lineas.forEach((t, k) => texto(ops, { texto: t, x: x + 234, y: y + alto - 26 + k * Math.round(l.tam * 1.15) - (l.lineas.length - 1) * Math.round(l.tam * 1.15), tam: l.tam, color: TINTA, peso: 700, alinear: 'middle' }))
    } else {
      nombreEnDisco(ops, rotuloItem(it), x + 234, y + alto / 2, 400, 56, 24, medir)
    }
  })
}

export function armarPieza(datos: DatosPieza, formato: Formato, plantilla: Plantilla, medir: Medir): Pieza {
  const f = DESVIOS[formato]
  const pal = PALETAS[plantilla]
  const varios = datos.publicacion.items.length > 1
  const ops: Operacion[] = [{ tipo: 'rect', x: 0, y: 0, ancho: ANCHO, alto: f.alto, color: pal.fondo }]
  cabecera(ops, datos, pal, plantilla, f, medir)
  if (plantilla === 'grilla') grilla(ops, datos, pal, f, medir)
  else if (plantilla === 'combo' || (plantilla === 'finde' && varios)) combo(ops, datos, pal, f, medir)
  else unica(ops, datos, pal, f, medir)
  const unicaLayout = plantilla !== 'grilla' && !(plantilla === 'combo' || (plantilla === 'finde' && varios))
  const it = datos.publicacion.items[0]
  const sinFoto = unicaLayout && (it === undefined || it.fotoUrl === null)
  // Sin foto el nombre ya es lo grande del disco: no se repite como título sobre el precio.
  precioYBanda(ops, datos, pal, f, medir, !sinFoto)
  return { ancho: ANCHO, alto: f.alto, operaciones: ops }
}
