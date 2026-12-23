// De un modelo SVG del Dueño y los datos de una etiqueta al PNG de 1 bit que se manda a imprimir (RF-15, ADR 0068
// extendido; plan T-PC6-21 tanda 3, D2 y D12). El SVG ya pasó la lista blanca del servidor. Acá se lee con
// `DOMParser` (documento aparte, nunca dentro de la página), se completan las marcas, se incrustan las letras y se
// dibuja como imagen en un canvas: el SVG no se inserta en el DOM ni con `{@html}`. Solo esta capa toca el
// navegador; la aritmética y el armado de textos están en etiquetaModelo.ts.
import { aplanarYUmbral, pngGris1Bit, rasterizarSvg } from './cartelesRaster'
import { fontFacesParaSvg, instalarLetrasPagina } from './cartelesLetras'
import { normalizarPeso } from './cartelesLetrasTabla'
import {
  ANCHO_ETIQUETA,
  achicarPrecio,
  anchoDisponible,
  barrasEan,
  familiaDe,
  partirNombre,
  reemplazarMarcasDe,
  tieneMarcaDePrecio,
  type Medidor,
  type TextosModelo,
} from './etiquetaModelo'
import type { DatosEtiqueta } from './modelosEtiquetaApi'

/**
 * Con qué se completa un modelo (T-DIS-14): los textos de cada marca y el código de barras. La etiqueta los saca de
 * `DatosEtiqueta` (textos del backend) y el cartel de `Partes` (cartelModelo.ts).
 */
export interface RellenoModelo {
  textos: TextosModelo
  codigoBarras: string | null
}

export function rellenoDeEtiqueta(d: DatosEtiqueta): RellenoModelo {
  return { textos: d.textos as unknown as TextosModelo, codigoBarras: d.codigo_barras }
}

const SVG_NS = 'http://www.w3.org/2000/svg'
const TAMANO_POR_DEFECTO = 16

function heredado(el: Element, atributo: string): string | null {
  for (let e: Element | null = el; e !== null; e = e.parentElement) {
    const v = e.getAttribute(atributo)
    if (v !== null) return v
  }
  return null
}

function numero(v: string | null, otro = 0): number {
  const n = v === null ? NaN : Number.parseFloat(v)
  return Number.isFinite(n) ? n : otro
}

/** Medidor con un canvas: ancho de un texto en la letra y el peso de este elemento (las letras ya están cargadas). */
function medidorDe(familia: string, peso: number, italica: boolean): Medidor {
  const ctx = document.createElement('canvas').getContext('2d')
  if (ctx === null) throw new Error('El navegador no da un canvas.')
  return (texto, tamano) => {
    ctx.font = `${italica ? 'italic ' : ''}${peso} ${tamano}px ${familia}`
    return ctx.measureText(texto).width
  }
}

function esSoloNombre(t: Element): boolean {
  return t.children.length === 0 && (t.textContent ?? '').trim() === '{{nombre}}'
}

function completarTexto(t: Element, datos: RellenoModelo, medir: (e: Element) => Medidor): void {
  const bruto = t.textContent ?? ''
  const x = numero(t.getAttribute('x'))
  const y = numero(t.getAttribute('y'))
  const anchor = heredado(t, 'text-anchor')
  const tamano = numero(heredado(t, 'font-size'), TAMANO_POR_DEFECTO)
  if (t.localName === 'text' && esSoloNombre(t)) {
    const ancho = anchoDisponible(x, anchor, t.hasAttribute('data-ancho') ? numero(t.getAttribute('data-ancho'), 0) : null)
    const r = partirNombre(datos.textos.nombre ?? '', ancho, tamano, medir(t))
    t.setAttribute('font-size', String(r.tamano))
    t.textContent = ''
    r.lineas.forEach((linea, i) => {
      const ts = t.ownerDocument.createElementNS(SVG_NS, 'tspan')
      ts.setAttribute('x', String(x))
      ts.setAttribute('y', String(y + Math.round(i * r.tamano * 1.1)))
      ts.textContent = linea
      t.appendChild(ts)
    })
    return
  }
  // Un renglón cuyas marcas están todas sin dato no sale: «Antes {{antes}}» sin precio anterior queda vacío.
  const marcas = Array.from(bruto.matchAll(/\{\{\s*([a-z0-9_]+)\s*\}\}/g), (m) => m[1])
  if (t.localName === 'text' && marcas.length > 0 && marcas.every((k) => Object.hasOwn(datos.textos, k) && !datos.textos[k])) {
    t.textContent = ''
    return
  }
  // Una sola pasada por nodo de texto (A7).
  const hojas: Node[] = []
  const recorrer = (n: Node) => {
    for (const h of Array.from(n.childNodes)) {
      if (h.nodeType === 3) hojas.push(h)
      else if (h.nodeType === 1) recorrer(h)
    }
  }
  recorrer(t)
  for (const h of hojas) h.nodeValue = reemplazarMarcasDe(h.nodeValue ?? '', datos.textos)
  if (tieneMarcaDePrecio(bruto)) {
    const ancho = anchoDisponible(x, anchor, null)
    const nuevo = achicarPrecio((t.textContent ?? '').trim(), ancho, tamano, medir(t))
    if (nuevo !== tamano) t.setAttribute('font-size', String(nuevo))
  }
}

/**
 * El SVG del modelo con las marcas completas, las barras del código y las letras incrustadas, de ancho 576 y el
 * alto del modelo. Lanza si el SVG no se puede leer. Devuelve texto: se dibuja como imagen, nunca se inserta.
 */
export async function completarSvg(svgModelo: string, altoPx: number, datos: DatosEtiqueta): Promise<string> {
  return completarSvgModelo(svgModelo, altoPx, rellenoDeEtiqueta(datos))
}

/** `completarSvg` para cualquier modelo (etiqueta o cartel): mismas letras, mismo nombre partido y mismas barras. */
export async function completarSvgModelo(svgModelo: string, altoPx: number, datos: RellenoModelo): Promise<string> {
  await instalarLetrasPagina()
  const doc = new DOMParser().parseFromString(svgModelo, 'image/svg+xml')
  const raiz = doc.documentElement
  if (doc.getElementsByTagName('parsererror').length > 0 || raiz.localName !== 'svg') throw new Error('El modelo no se puede leer.')
  raiz.setAttribute('xmlns', SVG_NS)
  raiz.setAttribute('width', String(ANCHO_ETIQUETA))
  raiz.setAttribute('height', String(altoPx))
  raiz.setAttribute('font-family', 'CartelSans')

  const textos = Array.from(doc.querySelectorAll('text, tspan'))
  // Primero la letra de cada elemento, para que el medidor y el rasterizador usen las propias.
  for (const t of textos) {
    t.setAttribute('font-family', familiaDe(heredado(t, 'font-family')))
    t.removeAttribute('style')
  }
  const medir = (e: Element): Medidor =>
    medidorDe(familiaDe(heredado(e, 'font-family')), normalizarPeso(heredado(e, 'font-weight') ?? '400'), heredado(e, 'font-style') === 'italic')
  for (const t of Array.from(doc.querySelectorAll('text'))) completarTexto(t, datos, medir)

  const recuadro = doc.getElementById('codigo_barras') ?? doc.querySelector('[id="codigo_barras"]')
  if (recuadro !== null) {
    const barras = barrasEan(datos.codigoBarras, {
      x: numero(recuadro.getAttribute('x')),
      y: numero(recuadro.getAttribute('y')),
      width: numero(recuadro.getAttribute('width')),
      height: numero(recuadro.getAttribute('height')),
    })
    let ref: Node = recuadro
    for (const b of barras) {
      const r = doc.createElementNS(SVG_NS, 'rect')
      r.setAttribute('x', String(b.x))
      r.setAttribute('y', String(b.y))
      r.setAttribute('width', String(b.width))
      r.setAttribute('height', String(b.height))
      r.setAttribute('fill', '#000')
      ref.parentNode?.insertBefore(r, ref.nextSibling)
      ref = r
    }
  }

  const serializador = new XMLSerializer()
  const css = await fontFacesParaSvg(serializador.serializeToString(raiz))
  const defs = doc.createElementNS(SVG_NS, 'defs')
  const estilo = doc.createElementNS(SVG_NS, 'style')
  estilo.textContent = css
  defs.appendChild(estilo)
  raiz.insertBefore(defs, raiz.firstChild)
  return serializador.serializeToString(raiz)
}

/** El PNG gris de 1 bit de 576 × `altoPx` de una etiqueta con modelo. */
export async function etiquetaAPng(svgModelo: string, altoPx: number, datos: DatosEtiqueta): Promise<Uint8Array> {
  return modeloAPng(svgModelo, altoPx, rellenoDeEtiqueta(datos))
}

/** El PNG gris de 1 bit de 576 × `altoPx` de cualquier modelo completo (etiqueta o cartel). */
export async function modeloAPng(svgModelo: string, altoPx: number, datos: RellenoModelo): Promise<Uint8Array> {
  const svg = await completarSvgModelo(svgModelo, altoPx, datos)
  const { rgba } = await rasterizarSvg({ svg, ancho: ANCHO_ETIQUETA, alto: altoPx })
  return pngGris1Bit(aplanarYUmbral(rgba, ANCHO_ETIQUETA, altoPx), ANCHO_ETIQUETA, altoPx)
}
