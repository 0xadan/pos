// La cámara falsa de Chromium: un código de barras dibujado acá.
import { writeFileSync } from 'node:fs'
import { tmpdir } from 'node:os'
import { join } from 'node:path'

/** Video Y4M (640×480) de un EAN-13 quieto, para --use-file-for-fake-video-capture. */
export function videoDe(ean: string): string {
  const L = ['0001101', '0011001', '0010011', '0111101', '0100011', '0110001', '0101111', '0111011', '0110111', '0001011']
  const paridad = ['LLLLLL', 'LLGLGG', 'LLGGLG', 'LLGGGL', 'LGLLGG', 'LGGLLG', 'LGGGLL', 'LGLGLG', 'LGLGGL', 'LGGLGL']
  const R = L.map((s) => [...s].map((b) => (b === '1' ? '0' : '1')).join(''))
  const G = R.map((s) => [...s].reverse().join(''))
  const d = [...ean].map(Number)
  const izquierda = d.slice(1, 7).map((n, i) => (paridad[d[0]][i] === 'L' ? L[n] : G[n]))
  const barras = `101${izquierda.join('')}01010${d.slice(7).map((n) => R[n]).join('')}101`
  const [ancho, alto, modulo] = [640, 480, 4]
  const x0 = (ancho - barras.length * modulo) / 2
  const y = Buffer.alloc(ancho * alto, 235)
  for (let fila = 140; fila < 340; fila++) {
    for (let i = 0; i < barras.length * modulo; i++) if (barras[Math.floor(i / modulo)] === '1') y[fila * ancho + x0 + i] = 16
  }
  const cuadro = Buffer.concat([Buffer.from('FRAME\n'), y, Buffer.alloc((ancho * alto) / 2, 128)])
  const ruta = join(process.env.POS_E2E_TMP ?? tmpdir(), `camara-${ean}.y4m`)
  writeFileSync(ruta, Buffer.concat([Buffer.from(`YUV4MPEG2 W${ancho} H${alto} F10:1 Ip A1:1 C420jpeg\n`), ...Array<Buffer>(10).fill(cuadro)]))
  return ruta
}
