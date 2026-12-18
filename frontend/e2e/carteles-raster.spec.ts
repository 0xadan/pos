// RF-16, ADR 0068, T-PC5-03 Tanda 1: sonda del paso SVG → imagen en Chromium real y con la CSP del backend
// (default-src 'self', img-src 'self' data:). Comprueba que la letra en data URL dentro del SVG se usa y
// no la de reserva, que el PNG sale de 576 px y que lo transparente sale blanco. No usa la caja: solo
// carga la página (la CSP viaja con ella) y corre `rasterizarSvg` tal cual en el navegador.
import { readFileSync } from 'node:fs'
import { join } from 'node:path'
import { expect, test } from '@playwright/test'
import { aplanarYUmbral, pngGris1Bit, rasterizarSvg } from '../src/lib/cartelesRaster'
import { buscarLetra, fontFaceDataUrl } from '../src/lib/cartelesLetrasTabla'

const CARPETA = join(import.meta.dirname, '../src/components/carteles/letras')

function faceDe(familia: 'CartelSans' | 'CartelSerif', peso: 400 | 700, estilo: 'normal' | 'italic'): string {
  const l = buscarLetra(familia, peso, estilo)
  if (!l) throw new Error('letra sin tabla')
  return fontFaceDataUrl(l, readFileSync(join(CARPETA, l.archivo)).toString('base64'))
}

function svg(ancho: number, alto: number, cuerpo: string, estilo = ''): string {
  return `<svg xmlns="http://www.w3.org/2000/svg" width="${ancho}" height="${alto}" viewBox="0 0 ${ancho} ${alto}"><defs><style>${estilo}</style></defs>${cuerpo}</svg>`
}

/** Extensión horizontal (en px) de los puntos negros. */
function anchoDeTinta(rgba: Uint8ClampedArray, ancho: number, alto: number): number {
  const p = aplanarYUmbral(rgba, ancho, alto)
  let min = ancho
  let max = -1
  for (let y = 0; y < alto; y++)
    for (let x = 0; x < ancho; x++)
      if (p[y * ancho + x] === 0) {
        if (x < min) min = x
        if (x > max) max = x
      }
  return max < min ? 0 : max - min + 1
}

test.beforeEach(async ({ page }) => {
  await page.goto('/')
})

test('RF-16 la página trae la CSP del backend (la sonda corre bajo ella)', async ({ page }) => {
  const r = await page.request.get('/')
  expect(r.headers()['content-security-policy']).toContain("default-src 'self'")
})

test('RF-16 el SVG sale a un PNG de 1 bit de 576 px de ancho', async ({ page }) => {
  const s = svg(576, 200, '<rect x="0" y="0" width="288" height="200" fill="#000"/>')
  const r = await page.evaluate(rasterizarSvg, { svg: s, ancho: 576, alto: 200 })
  expect([r.ancho, r.alto]).toEqual([576, 200])
  const puntos = aplanarYUmbral(Uint8ClampedArray.from(Object.values(r.rgba)), 576, 200)
  expect(puntos[0]).toBe(0)
  expect(puntos[575]).toBe(1)
  const png = await pngGris1Bit(puntos, 576, 200)
  expect(new DataView(png.buffer, png.byteOffset).getUint32(16)).toBe(576)
  expect([png[24], png[25]]).toEqual([1, 0])
})

test('RF-16 un texto en CartelSans mide lo que da la letra y no lo que mide la de reserva', async ({ page }) => {
  const texto = '<text x="20" y="150" font-family="CartelSans" font-weight="700" font-size="120">HHHH</text>'
  const conLetra = svg(800, 200, texto, faceDe('CartelSans', 700, 'normal'))
  const sinLetra = svg(800, 200, texto.replace('CartelSans', 'CartelNoExiste'))

  const esperado = await page.evaluate(
    async (b64) => {
      const bytes = Uint8Array.from(atob(b64), (c) => c.charCodeAt(0))
      const cara = new FontFace('SondaSans', bytes.buffer)
      await cara.load()
      document.fonts.add(cara)
      const c = document.createElement('canvas').getContext('2d')!
      c.font = '700 120px SondaSans'
      const m = c.measureText('HHHH')
      return m.actualBoundingBoxLeft + m.actualBoundingBoxRight
    },
    readFileSync(join(CARPETA, 'LiberationSans-Bold.ttf')).toString('base64'),
  )

  const a = await page.evaluate(rasterizarSvg, { svg: conLetra, ancho: 800, alto: 200 })
  const b = await page.evaluate(rasterizarSvg, { svg: sinLetra, ancho: 800, alto: 200 })
  const medidoConLetra = anchoDeTinta(Uint8ClampedArray.from(Object.values(a.rgba)), 800, 200)
  const medidoSinLetra = anchoDeTinta(Uint8ClampedArray.from(Object.values(b.rgba)), 800, 200)

  expect(Math.abs(medidoConLetra - esperado)).toBeLessThanOrEqual(2)
  expect(Math.abs(medidoSinLetra - esperado)).toBeGreaterThan(2)
})

test('RF-16 un rectángulo transparente sale blanco, no negro', async ({ page }) => {
  const s = svg(100, 50, '<rect x="0" y="0" width="100" height="50" fill="#000" fill-opacity="0"/>')
  const r = await page.evaluate(rasterizarSvg, { svg: s, ancho: 100, alto: 50 })
  const puntos = aplanarYUmbral(Uint8ClampedArray.from(Object.values(r.rgba)), 100, 50)
  expect(puntos.every((p) => p === 1)).toBe(true)
})
