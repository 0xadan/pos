// Fotos de prueba para las specs de T-PC5-04 (RF-56): PNG armados a mano con zlib, sin librerías. La silueta
// (óvalo sobre un mostrador gris) se parece a las del dibujo Almacén, para que las capturas se comparen lado a lado.
import { deflateSync } from 'node:zlib'

function crc32(b: Buffer): number {
  let c = ~0
  for (const x of b) {
    c ^= x
    for (let k = 0; k < 8; k++) c = (c >>> 1) ^ (0xedb88320 & -(c & 1))
  }
  return ~c >>> 0
}

function trozo(tipo: string, datos: Buffer): Buffer {
  const largo = Buffer.alloc(4)
  largo.writeUInt32BE(datos.length)
  const cuerpo = Buffer.concat([Buffer.from(tipo, 'ascii'), datos])
  const crc = Buffer.alloc(4)
  crc.writeUInt32BE(crc32(cuerpo))
  return Buffer.concat([largo, cuerpo, crc])
}

/** PNG RGB opaco de ancho×alto: mostrador gris y un óvalo claro con borde (el «jamón» del dibujo). */
export function pngJamon(ancho = 640, alto = 480): Buffer {
  const cab = Buffer.alloc(13)
  cab.writeUInt32BE(ancho, 0)
  cab.writeUInt32BE(alto, 4)
  cab[8] = 8 // 8 bits
  cab[9] = 2 // RGB
  const fila = 1 + ancho * 3
  const crudo = Buffer.alloc(fila * alto)
  const cx = ancho * 0.5
  const cy = alto * 0.5
  const rx = ancho * 0.25
  const ry = alto * 0.2
  for (let y = 0; y < alto; y++) {
    crudo[y * fila] = 0
    for (let x = 0; x < ancho; x++) {
      const d = ((x - cx) / rx) ** 2 + ((y - cy) / ry) ** 2
      let rgb = y < alto * 0.7 ? [0xdb, 0xd3, 0xc0] : [0xcd, 0xc3, 0xad]
      if (d <= 1) rgb = d > 0.93 ? [0xbd, 0xb3, 0xa0] : [0xec, 0xe5, 0xd9]
      const o = y * fila + 1 + x * 3
      crudo[o] = rgb[0]
      crudo[o + 1] = rgb[1]
      crudo[o + 2] = rgb[2]
    }
  }
  return Buffer.concat([
    Buffer.from([0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a]),
    trozo('IHDR', cab),
    trozo('IDAT', deflateSync(crudo)),
    trozo('IEND', Buffer.alloc(0)),
  ])
}

/** Un WebP mínimo (firma RIFF/WEBP): el backend lo rechaza por la firma, sin decodificarlo. */
export function webpFalso(): Buffer {
  return Buffer.concat([Buffer.from('RIFF', 'ascii'), Buffer.from([0x1a, 0, 0, 0]), Buffer.from('WEBPVP8 ', 'ascii'), Buffer.alloc(20)])
}
