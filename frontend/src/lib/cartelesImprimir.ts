// Del <svg> de la vista previa a la imagen que se manda, y del PDF a la pantalla (RF-16, ADR 0068, plan
// T-PC5-03 decisiones 2 y 6). Solo `svgAPng`, `descargarPdf` y `abrirVentanaPdf` tocan el navegador.
import { aplanarYUmbral, girar90, pngGris1Bit, rasterizarSvg } from './cartelesRaster'
import { fontFacesParaSvg } from './cartelesLetras'
import type { TamanoDestino } from './cartelesModelos'

const SVG_NS = 'http://www.w3.org/2000/svg'

/** Ancho y alto del molde en mm, de su `viewBox` (los moldes se dibujan en mm). */
export function medidasDeSvg(svg: SVGSVGElement): { anchoMm: number; altoMm: number } {
  const v = svg.viewBox.baseVal
  return { anchoMm: v.width, altoMm: v.height }
}

/** Recorta la esquina de arriba a la izquierda (un byte por punto). */
export function recortarArribaIzquierda(puntos: Uint8Array, ancho: number, alto: number, anchoNuevo: number, altoNuevo: number): Uint8Array {
  if (anchoNuevo > ancho || altoNuevo > alto) throw new Error('El recorte es más grande que la imagen.')
  const salida = new Uint8Array(anchoNuevo * altoNuevo)
  for (let y = 0; y < altoNuevo; y++) salida.set(puntos.subarray(y * ancho, y * ancho + anchoNuevo), y * anchoNuevo)
  return salida
}

/** SVG listo para dibujarse como imagen: tamaño fijo, sin estilo de pantalla y con las letras incrustadas. */
async function svgIndependiente(svg: SVGSVGElement, ancho: number, alto: number): Promise<string> {
  const clon = svg.cloneNode(true) as SVGSVGElement
  clon.setAttribute('xmlns', SVG_NS)
  clon.setAttribute('width', String(ancho))
  clon.setAttribute('height', String(alto))
  clon.removeAttribute('style')
  clon.removeAttribute('class')
  const serializador = new XMLSerializer()
  const css = await fontFacesParaSvg(serializador.serializeToString(clon))
  const defs = document.createElementNS(SVG_NS, 'defs')
  const estilo = document.createElementNS(SVG_NS, 'style')
  estilo.textContent = css
  defs.appendChild(estilo)
  clon.insertBefore(defs, clon.firstChild)
  return serializador.serializeToString(clon)
}

/** Rasteriza el molde al tamaño de destino y lo devuelve como PNG gris de 1 bit. */
export async function svgAPng(svg: SVGSVGElement, t: TamanoDestino): Promise<Blob> {
  const texto = await svgIndependiente(svg, t.dibujoAncho, t.dibujoAlto)
  const { rgba } = await rasterizarSvg({ svg: texto, ancho: t.dibujoAncho, alto: t.dibujoAlto })
  let puntos = aplanarYUmbral(rgba, t.dibujoAncho, t.dibujoAlto)
  let ancho = t.dibujoAncho
  let alto = t.dibujoAlto
  if (t.recortar) {
    puntos = recortarArribaIzquierda(puntos, ancho, alto, t.ancho, t.alto)
    ancho = t.ancho
    alto = t.alto
  }
  if (t.girar) ({ puntos, ancho, alto } = girar90(puntos, ancho, alto))
  const png = await pngGris1Bit(puntos, ancho, alto)
  return new Blob([png as BlobPart], { type: 'image/png' })
}

/** Baja el PDF como `carteles.pdf`. */
export function descargarPdf(pdf: Blob): void {
  const url = URL.createObjectURL(pdf)
  const a = document.createElement('a')
  a.href = url
  a.download = 'carteles.pdf'
  document.body.appendChild(a)
  a.click()
  a.remove()
  setTimeout(() => URL.revokeObjectURL(url), 60_000)
}

/**
 * Abre una ventana en blanco ya, dentro del clic (después de un `await` el navegador la bloquea), para
 * ponerle el PDF cuando llegue. Null si no la dejó abrir.
 */
export function abrirVentanaPdf(): Window | null {
  return window.open('about:blank', '_blank')
}

/** Pone el PDF en la ventana abierta con `abrirVentanaPdf`; sin ventana, lo baja. */
export function mostrarPdf(ventana: Window | null, pdf: Blob): void {
  if (ventana === null || ventana.closed) {
    descargarPdf(pdf)
    return
  }
  const url = URL.createObjectURL(pdf)
  ventana.location.href = url
  setTimeout(() => URL.revokeObjectURL(url), 5 * 60_000)
}
