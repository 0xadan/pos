// T-PC5-04, plan de pantalla (tanda 1), RF-56: «Sacar con la webcam» con la cámara falsa de Chromium
// (--use-fake-device-for-media-stream, sin permisos que pedir). «Sacar» sube un JPEG por la misma subida y cierra;
// con getUserMedia rechazado sale el panel «No se encontró la cámara» con «Reintentar» y «Subir foto».
// Con CAPTURAS_DIR=<carpeta> guarda ProductoFotoWebcam y ProductoFotoWebcamSinCamara (1366×768).
import { expect, test, type Browser, type Page } from '@playwright/test'
import { ORIGEN, PIN_E2E, abrirEmparejada, asegurarProducto, emparejar } from './ayudas'
import { pngJamon } from './fotos-prueba'

test.describe.configure({ mode: 'serial' })
test.use({
  viewport: { width: 1366, height: 768 },
  actionTimeout: 15_000,
  permissions: ['camera'],
  launchOptions: { args: ['--use-fake-device-for-media-stream', '--use-fake-ui-for-media-stream'] },
})

const CARPETA = process.env.CAPTURAS_DIR ?? ''
const NOMBRE = `Queso webcam e2e ${Math.random().toString(36).slice(2, 8)}`
let productoId = 0

async function cap(page: Page, nombre: string): Promise<void> {
  if (CARPETA === '') return
  await page.mouse.move(0, 0)
  await page.evaluate(async () => document.fonts.ready)
  await page.waitForTimeout(400)
  await page.screenshot({ path: `${CARPETA}/${nombre}.png` })
}

async function entrar(page: Page): Promise<void> {
  await abrirEmparejada(page)
  productoId = await asegurarProducto(page, { nombre: NOMBRE, precioCentavos: 90_000 })
  // «Cámara» solo está sin foto cargada.
  await page.request.delete(`/api/productos/${productoId}/foto`, { headers: { Origin: ORIGEN } })
  await page.goto(`/#/productos/${productoId}`)
  await expect(page.getByTestId('foto-producto')).toBeVisible()
  await expect(page.getByRole('heading', { name: NOMBRE, level: 2 })).toBeVisible()
}

// RF-56: con cámara, «Sacar» sube el cuadro como JPEG y cierra el modal; la cámara se apaga.
test('productos-foto-webcam: «Sacar» sube un JPEG y cierra', async ({ page }) => {
  await entrar(page)
  await expect(page.getByTestId('foto-vacia')).toBeVisible()
  let tipoSubida = ''
  let bytesSubida: Buffer | null = null
  await page.route('**/api/productos/*/foto', (r) => {
    if (r.request().method() === 'POST') {
      tipoSubida = r.request().headers()['content-type'] ?? ''
      bytesSubida = r.request().postDataBuffer()
    }
    return r.fallback()
  })
  await page.getByTestId('foto-webcam').click()
  const modal = page.getByTestId('modal-webcam')
  await expect(modal.getByRole('heading', { name: 'Sacar con la cámara' })).toBeVisible()
  const video = modal.locator('video')
  await expect.poll(() => video.evaluate((v: HTMLVideoElement) => v.videoWidth)).toBeGreaterThan(0)
  await cap(page, 'ProductoFotoWebcam')
  await page.getByTestId('webcam-sacar').click()
  await expect(modal).toHaveCount(0)
  await expect(page.getByTestId('foto-miniatura')).toBeVisible()
  await expect(page.getByTestId('foto-aviso')).toHaveCount(0)
  expect(tipoSubida).toBe('image/jpeg')
  expect(bytesSubida).not.toBeNull()
  expect([...bytesSubida!.subarray(0, 3)]).toEqual([0xff, 0xd8, 0xff])
  const r = await page.request.get(`/api/productos/${productoId}/foto`)
  expect(r.status()).toBe(200)
  expect(r.headers()['content-type']).toBe('image/jpeg')
  // La cámara se apagó: no queda ninguna pista viva en la página.
  await expect.poll(() => page.evaluate(() => document.querySelectorAll('video').length)).toBe(0)
})

// RF-56: sin cámara (getUserMedia rechazado) sale el panel con «Reintentar» y «Subir foto».
test('productos-foto-webcam: sin cámara, «Reintentar» y «Subir foto»', async ({ page }) => {
  await page.addInitScript(() => {
    const original = navigator.mediaDevices.getUserMedia.bind(navigator.mediaDevices)
    ;(window as unknown as { __sinCamara: boolean }).__sinCamara = true
    navigator.mediaDevices.getUserMedia = (c?: MediaStreamConstraints) =>
      (window as unknown as { __sinCamara: boolean }).__sinCamara ? Promise.reject(new DOMException('no hay', 'NotFoundError')) : original(c)
  })
  await entrar(page)
  await page.getByTestId('foto-webcam').click()
  const modal = page.getByTestId('modal-webcam')
  const panel = page.getByTestId('webcam-sin-camara')
  await expect(panel).toContainText('No se encontró la cámara')
  await expect(panel.getByRole('button', { name: 'Reintentar' })).toBeVisible()
  await expect(panel.getByRole('button', { name: 'Subir foto' })).toBeVisible()
  await expect(page.getByTestId('webcam-sacar')).toBeDisabled()
  await cap(page, 'ProductoFotoWebcamSinCamara')

  // Reintentar con la cámara ya disponible.
  await page.evaluate(() => {
    ;(window as unknown as { __sinCamara: boolean }).__sinCamara = false
  })
  await panel.getByRole('button', { name: 'Reintentar' }).click()
  await expect(panel).toHaveCount(0)
  await expect(modal.locator('video')).toBeVisible()
  await expect(page.getByTestId('webcam-sacar')).toBeEnabled()

  // Y otra vez sin cámara: «Subir foto» cierra el modal y abre el selector de archivos.
  await page.keyboard.press('Escape')
  await expect(modal).toHaveCount(0)
  await page.evaluate(() => {
    ;(window as unknown as { __sinCamara: boolean }).__sinCamara = true
  })
  await page.getByTestId('foto-webcam').click()
  await expect(page.getByTestId('webcam-sin-camara')).toBeVisible()
  const elegir = page.waitForEvent('filechooser')
  await page.getByTestId('webcam-sin-camara').getByRole('button', { name: 'Subir foto' }).click()
  const selector = await elegir
  await expect(modal).toHaveCount(0)
  await selector.setFiles({ name: 'queso.png', mimeType: 'image/png', buffer: pngJamon(320, 240) })
  await expect(page.getByTestId('foto-miniatura')).toBeVisible()
})

test.afterAll(async ({ browser }: { browser: Browser }) => {
  const ctx = await browser.newContext({ baseURL: ORIGEN })
  try {
    const page = await ctx.newPage()
    await page.goto('/')
    await emparejar(page, PIN_E2E)
    await expect(page.getByRole('heading', { name: 'Caja', exact: true })).toBeVisible()
    if (productoId > 0) {
      await ctx.request.delete(`/api/productos/${productoId}/foto`, { headers: { Origin: ORIGEN } })
      await ctx.request.post(`/api/productos/${productoId}/baja`, { headers: { Origin: ORIGEN } })
    }
  } finally {
    await ctx.close()
  }
})
