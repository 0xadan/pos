// Del SVG del cartel a un PNG de 1 bit (RF-16, ADR 0068, plan T-PC5-03 decisión 2). Todo es aritmética
// entera. Convención de los bits: 1 = blanco, 0 = negro (como un PNG gris de profundidad 1; el `GS v 0`
// de la impresora es al revés y lo resuelve el backend). Solo `rasterizarSvg` toca el navegador.

/** Gris entero 0..255 de un punto RGBA, con el alfa aplanado sobre blanco (transparente = blanco). */
function grisSobreBlanco(r: number, g: number, b: number, a: number): number {
  const rr = Math.floor((r * a + 255 * (255 - a)) / 255)
  const gg = Math.floor((g * a + 255 * (255 - a)) / 255)
  const bb = Math.floor((b * a + 255 * (255 - a)) / 255)
  return Math.floor((299 * rr + 587 * gg + 114 * bb) / 1000)
}

/** RGBA → un byte por punto (1 = blanco, 0 = negro). Umbral 128 sobre el gris `(299R + 587G + 114B) / 1000`. */
export function aplanarYUmbral(rgba: ArrayLike<number>, ancho: number, alto: number): Uint8Array {
  const n = ancho * alto
  if (rgba.length < n * 4) throw new Error('rgba más corto que ancho × alto × 4')
  const salida = new Uint8Array(n)
  for (let i = 0; i < n; i++) {
    const j = i * 4
    salida[i] = grisSobreBlanco(rgba[j], rgba[j + 1], rgba[j + 2], rgba[j + 3]) >= 128 ? 1 : 0
  }
  return salida
}

/** Un byte por punto → filas de ceil(ancho / 8) bytes, el primer punto en el bit más alto; el relleno es blanco (1). */
export function empaquetar1Bit(puntos: Uint8Array, ancho: number, alto: number): Uint8Array {
  const porFila = Math.ceil(ancho / 8)
  const salida = new Uint8Array(porFila * alto)
  for (let y = 0; y < alto; y++) {
    for (let x = 0; x < porFila * 8; x++) {
      const blanco = x >= ancho ? 1 : puntos[y * ancho + x] ? 1 : 0
      if (blanco) salida[y * porFila + (x >> 3)] |= 0x80 >> (x & 7)
    }
  }
  return salida
}

/** Gira 90° en sentido horario: el punto (x, y) pasa a (alto − 1 − y, x); el resultado mide alto × ancho. */
export function girar90(puntos: Uint8Array, ancho: number, alto: number): { puntos: Uint8Array; ancho: number; alto: number } {
  const salida = new Uint8Array(puntos.length)
  for (let y = 0; y < alto; y++) {
    for (let x = 0; x < ancho; x++) salida[x * alto + (alto - 1 - y)] = puntos[y * ancho + x]
  }
  return { puntos: salida, ancho: alto, alto: ancho }
}

let tablaCrc: Uint32Array | null = null

/** CRC-32 (el de PNG y zlib). Acepta bytes o un texto ASCII. */
export function crc32(datos: Uint8Array | string): number {
  if (tablaCrc === null) {
    tablaCrc = new Uint32Array(256)
    for (let n = 0; n < 256; n++) {
      let c = n
      for (let k = 0; k < 8; k++) c = c & 1 ? 0xedb88320 ^ (c >>> 1) : c >>> 1
      tablaCrc[n] = c >>> 0
    }
  }
  const bytes = typeof datos === 'string' ? Uint8Array.from(datos, (ch) => ch.charCodeAt(0) & 0xff) : datos
  let c = 0xffffffff
  for (const b of bytes) c = tablaCrc[(c ^ b) & 0xff] ^ (c >>> 8)
  return (c ^ 0xffffffff) >>> 0
}

function u32(n: number): Uint8Array {
  return new Uint8Array([(n >>> 24) & 0xff, (n >>> 16) & 0xff, (n >>> 8) & 0xff, n & 0xff])
}

function trozo(tipo: string, datos: Uint8Array): Uint8Array {
  const cuerpo = new Uint8Array(4 + datos.length)
  cuerpo.set(Uint8Array.from(tipo, (c) => c.charCodeAt(0)), 0)
  cuerpo.set(datos, 4)
  const salida = new Uint8Array(4 + cuerpo.length + 4)
  salida.set(u32(datos.length), 0)
  salida.set(cuerpo, 4)
  salida.set(u32(crc32(cuerpo)), 4 + cuerpo.length)
  return salida
}

async function deflate(datos: Uint8Array): Promise<Uint8Array> {
  const flujo = new Blob([datos as BlobPart]).stream().pipeThrough(new CompressionStream('deflate'))
  return new Uint8Array(await new Response(flujo).arrayBuffer())
}

/**
 * PNG gris de 1 bit (color 0, profundidad 1, sin entrelazado) desde los puntos (1 = blanco). Cada fila va con
 * filtro 0. Pesa una fracción del PNG de 32 bits de `canvas.toBlob`.
 */
export async function pngGris1Bit(puntos: Uint8Array, ancho: number, alto: number): Promise<Uint8Array> {
  const filas = empaquetar1Bit(puntos, ancho, alto)
  const porFila = Math.ceil(ancho / 8)
  const crudo = new Uint8Array((porFila + 1) * alto)
  for (let y = 0; y < alto; y++) crudo.set(filas.subarray(y * porFila, (y + 1) * porFila), y * (porFila + 1) + 1)
  const ihdr = new Uint8Array(13)
  ihdr.set(u32(ancho), 0)
  ihdr.set(u32(alto), 4)
  ihdr[8] = 1 // profundidad
  ihdr[9] = 0 // escala de grises
  const partes = [new Uint8Array([137, 80, 78, 71, 13, 10, 26, 10]), trozo('IHDR', ihdr), trozo('IDAT', await deflate(crudo)), trozo('IEND', new Uint8Array(0))]
  const salida = new Uint8Array(partes.reduce((s, p) => s + p.length, 0))
  let pos = 0
  for (const p of partes) {
    salida.set(p, pos)
    pos += p.length
  }
  return salida
}

/**
 * Dibuja el SVG (con `width`/`height` y las letras ya incrustadas) en un canvas blanco de ancho × alto y
 * devuelve sus puntos RGBA. AUTOCONTENIDA (un solo argumento, sin nada de afuera): se pasa tal cual a
 * `page.evaluate`.
 * Usa un `data:` (la CSP permite `img-src data:`, no `blob:`).
 */
export async function rasterizarSvg({ svg, ancho, alto }: { svg: string; ancho: number; alto: number }): Promise<{ ancho: number; alto: number; rgba: Uint8ClampedArray }> {
  const img = new Image()
  img.src = 'data:image/svg+xml;charset=utf-8,' + encodeURIComponent(svg)
  await img.decode()
  const canvas = document.createElement('canvas')
  canvas.width = ancho
  canvas.height = alto
  const ctx = canvas.getContext('2d', { willReadFrequently: true })
  if (ctx === null) throw new Error('El navegador no da un canvas.')
  const pintar = () => {
    ctx.fillStyle = '#fff'
    ctx.fillRect(0, 0, ancho, alto)
    ctx.drawImage(img, 0, 0, ancho, alto)
  }
  // Las letras en data URL dentro de una imagen SVG se resuelven al primer dibujo: se pinta, se cede un
  // turno y se vuelve a pintar.
  pintar()
  await new Promise<void>((r) => setTimeout(r, 50))
  pintar()
  const d = ctx.getImageData(0, 0, ancho, alto)
  return { ancho, alto, rgba: d.data }
}
