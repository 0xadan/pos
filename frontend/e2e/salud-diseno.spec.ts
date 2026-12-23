// T-PC4-04 (tanda 2): capturas y medidas de los estados dibujados en ../pos-rediseno/almacen/project/: CierreZAvisos,
// AvisosListaZ, CierreZCerrado, CierresEnviarResumen, Resumen, ResumenCopiado y ResumenError (1366×768). RF-58, RF-75.
// Los avisos y el resumen se mockean con page.route para tener los textos del dibujo; el Z es real. Las capturas
// quedan en POS_CAPTURAS_DIR (por defecto <tmp>/salud-capturas) para mirarlas junto al PNG del dibujo
// (`make lienzo LIENZO=../pos-rediseno/almacen PANTALLAS="…"`). Las medidas y posiciones son las del dibujo.
import { mkdirSync } from 'node:fs'
import { tmpdir } from 'node:os'
import { join } from 'node:path'
import { expect, test, type Locator, type Page } from '@playwright/test'
import {
  descartarAvisoQRAjeno,
  cerrarTurnoZ,
  fijarBackupZ,
  MS_HUMANO,
  TITULO_CIERRE_Z,
  TITULO_DECLARACION,
  abrirEmparejada,
  asegurarTurnoAbierto,
  cerrarTurnoPorAPI,
  terminarZ,
} from './ayudas'

test.use({ actionTimeout: 15_000, viewport: { width: 1366, height: 768 }, locale: 'es-AR' })

const DIR = process.env.POS_CAPTURAS_DIR ?? join(tmpdir(), 'salud-capturas')
mkdirSync(DIR, { recursive: true })

const AVISOS = [
  { codigo: 'BACKUP_NO_CREADO', nivel: 'grave', texto: 'El último backup no se pudo crear.', datos: {} },
  { codigo: 'DISCO_CASI_LLENO', nivel: 'advertencia', texto: 'Queda poco espacio en el disco (7,5 % libre).', datos: {} },
  { codigo: 'PENDIENTE_CAE', nivel: 'advertencia', texto: 'Hay 3 facturas trabadas hace más de 24 h.', datos: {} },
]

const TEXTO = `Resumen del cierre Z del 12/12/2026 21:05
Ventas por medio:
- Efectivo: $142.300
- Transferencia: $38.900
- QR: $27.400
- Tarjeta: $19.800
- Fiado: $12.000
Diferencia de caja: Faltan $300
Tope anual por CUIT:
- García Marta (27-30000002-4): 80,5 %
- López Juan (20-30000001-1): sin tope cargado
Backup: Subida a Drive pendiente`

const RESUMEN = {
  turno_id: 214,
  cierre: '2026-12-12T00:05:00.000Z',
  ventas_por_medio: [{ medio: 'EFECTIVO', monto_centavos: 14_230_000 }],
  diferencia_centavos: -30_000,
  topes: [],
  backup: { estado: 'PENDIENTE', texto: 'Subida a Drive pendiente' },
  texto: TEXTO,
  url_whatsapp: `https://wa.me/?text=${encodeURIComponent(TEXTO)}`,
}

const CIERRES = [
  { turno_id: 214, apertura: '2026-12-12T11:02:00.000Z', cierre: '2026-12-13T00:05:00.000Z', diferencia_centavos: -30_000 },
  { turno_id: 213, apertura: '2026-12-11T11:00:00.000Z', cierre: '2026-12-12T00:12:00.000Z', diferencia_centavos: 0 },
  { turno_id: 212, apertura: '2026-12-10T10:55:00.000Z', cierre: '2026-12-11T23:58:00.000Z', diferencia_centavos: 15_000 },
]

async function foto(page: Page, nombre: string): Promise<void> {
  await page.waitForTimeout(250)
  await page.screenshot({ path: join(DIR, `${nombre}.png`) })
}

/** Posición y tamaño del dibujo (px). */
async function medidas(d: Locator, x: number, y: number, ancho: number, alto: number): Promise<void> {
  const b = await d.boundingBox()
  expect(b, 'el diálogo se ve').not.toBeNull()
  expect([Math.round(b!.x), Math.round(b!.y), Math.round(b!.width), Math.round(b!.height)]).toEqual([x, y, ancho, alto])
}

test('salud: los estados del Z, del resumen y de «Cierres» miden y se ven como los dibujos', async ({ page, context }) => {
  test.setTimeout(120_000)
  await context.grantPermissions(['clipboard-read', 'clipboard-write'], { origin: 'http://127.0.0.1:' + (process.env.POS_E2E_PUERTO ?? '7171') })
  await abrirEmparejada(page, { saludReal: true })
  await page.route('**/api/salud/avisos', (r) => r.fulfill({ json: { avisos: AVISOS } }))
  await page.route('**/api/caja/cierres/*/resumen-diario', (r) => r.fulfill({ json: RESUMEN }))
  // Turno nuevo: con las ventas de otras specs del mismo backend la previa crece y las medidas dejan de ser las del dibujo.
  await cerrarTurnoPorAPI(page)
  await asegurarTurnoAbierto(page)
  await page.reload()
  await expect(page.getByLabel('Código')).toBeFocused()

  // Previa del Z con la línea y «Ver los 3» (CierreZAvisos).
  await page.waitForTimeout(MS_HUMANO)
  await page.keyboard.press('z')
  const conteo = page.getByRole('dialog', { name: TITULO_DECLARACION })
  const esperado = (await (await page.request.get('/api/caja/turno/efectivo-esperado')).json()) as { esperado_efectivo_centavos: number }
  const contado = Math.max(esperado.esperado_efectivo_centavos - 30_000, 0)
  await conteo.getByLabel('Monedas', { exact: true }).fill(String(contado / 100).replace('.', ','))
  await page.waitForTimeout(MS_HUMANO)
  await page.keyboard.press('Enter')
  const z = page.getByRole('dialog', { name: TITULO_CIERRE_Z })
  const linea = z.getByTestId('linea-aviso')
  await expect(linea).toHaveCount(1)
  await expect(linea).toContainText('El último backup no se pudo crear.')
  await expect(z.getByTestId('linea-aviso-ver')).toHaveText('Ver los 3')
  await medidas(z, 193, 54, 980, 660)
  const lb = (await linea.boundingBox())!
  expect([Math.round(lb.height), Math.round(lb.width)]).toEqual([52, 932])
  // El cierre no crece: el cuerpo no se desplaza.
  const cuerpo = z.locator(':scope > div')
  expect(await cuerpo.evaluate((el) => el.scrollHeight - el.clientHeight)).toBeLessThanOrEqual(0)
  await foto(page, 'CierreZAvisos')

  // La lista encima del cierre (AvisosListaZ): los 3 avisos, incluidas las facturas trabadas.
  await z.getByTestId('linea-aviso-ver').click()
  const lista = page.getByRole('dialog', { name: 'Avisos' })
  await expect(lista.getByTestId('linea-aviso')).toHaveCount(3)
  await expect(lista.getByLabel('Volver al cierre')).toBeVisible()
  await medidas(lista, 363, 154, 640, 460)
  await foto(page, 'AvisosListaZ')
  await page.keyboard.press('Escape')
  await expect(lista).toHaveCount(0)
  await expect(z).toBeVisible()

  // Cerrar el turno: «Turno cerrado» (CierreZCerrado).
  await fijarBackupZ(page, { estado: 'PENDIENTE', texto: 'Subida a Drive pendiente' })
  await page.waitForTimeout(MS_HUMANO)
  await cerrarTurnoZ(z)
  await expect(z.getByTestId('cierre-cerrado')).toBeVisible()
  await expect(z.getByTestId('linea-aviso')).toHaveCount(0)
  await medidas(z, 303, 124, 760, 520)
  await foto(page, 'CierreZCerrado')

  // Resumen (Resumen, ResumenCopiado, ResumenError).
  await z.getByRole('button', { name: 'Enviar resumen' }).click()
  const resumen = page.getByRole('dialog', { name: 'Enviar resumen' })
  await expect(resumen.getByTestId('resumen-texto')).toContainText('Backup: Subida a Drive pendiente')
  await medidas(resumen, 363, 84, 640, 600)
  await foto(page, 'Resumen')
  await resumen.getByRole('button', { name: 'Copiar' }).click()
  await expect(resumen.getByTestId('resumen-copiar')).toHaveText('✓ Copiado')
  await foto(page, 'ResumenCopiado')
  await page.keyboard.press('Escape')
  await page.unroute('**/api/caja/cierres/*/resumen-diario')
  await page.route('**/api/caja/cierres/*/resumen-diario', (r) => r.fulfill({ status: 500, json: { error: { codigo: 'interno', mensaje: 'x' } } }))
  await z.getByRole('button', { name: 'Enviar resumen' }).click()
  await expect(resumen.getByTestId('resumen-error')).toBeVisible()
  await foto(page, 'ResumenError')
  await page.keyboard.press('Escape')
  await terminarZ(z)

  // Lista de cierres con «Enviar resumen» en cada fila (CierresEnviarResumen).
  await page.route(/\/api\/caja\/cierres\?limite=/, (r) => r.fulfill({ json: CIERRES }))
  await page.waitForTimeout(MS_HUMANO)
  await page.keyboard.press('F6')
  const cierres = page.getByRole('dialog', { name: 'Cierres' })
  await expect(cierres.getByTestId('cierre-fila')).toHaveCount(3)
  await expect(cierres.getByRole('button', { name: 'Enviar resumen' })).toHaveCount(3)
  await medidas(cierres, 293, 168, 780, 432)
  await foto(page, 'CierresEnviarResumen')
  await page.keyboard.press('Escape')
  await asegurarTurnoAbierto(page)
})

// T-PC4-04 (tanda 3): la banda de la caja. CajaAvisoAdvertencia(1920), CajaAvisoGrave, CajaAvisosVarios(1920), AvisosLista.
test.beforeEach(async ({ page }) => {
  await descartarAvisoQRAjeno(page)
})

const GRAVE = { codigo: 'BACKUP_NO_CREADO', nivel: 'grave', texto: 'El último backup no se pudo crear.', datos: {} }
const ADVERTENCIA = { codigo: 'BACKUP_NO_SUBIDO', nivel: 'advertencia', texto: 'El último backup no se subió a Drive.', datos: {} }
const DISCO = { codigo: 'DISCO_CASI_LLENO', nivel: 'advertencia', texto: 'Queda poco espacio en el disco (7,5 % libre).', datos: {} }

test('salud: la banda de la caja y la lista «Ver los 2» miden y se ven como los dibujos', async ({ page }) => {
  test.setTimeout(120_000)
  await abrirEmparejada(page, { saludReal: true })
  let avisos: unknown[] = [ADVERTENCIA]
  await page.route('**/api/salud/avisos', (r) => r.fulfill({ json: { avisos } }))
  await asegurarTurnoAbierto(page)

  async function recargar(ancho: number, alto: number): Promise<void> {
    await page.setViewportSize({ width: ancho, height: alto })
    await page.reload()
    await expect(page.getByLabel('Código')).toBeFocused()
    await expect(page.getByTestId('aviso-salud')).toBeVisible()
  }
  /** La banda mide como el dibujo (770×54 a 1366; a 1920 la letra de la caja es de 18 px y mide 61) y sale de una sola línea. */
  async function banda(alto = 54): Promise<void> {
    const b = (await page.getByTestId('linea-aviso').boundingBox())!
    expect(Math.round(b.height)).toBe(alto)
    expect(await page.getByTestId('linea-aviso-texto').evaluate((el) => el.scrollWidth <= el.clientWidth)).toBe(true)
  }

  avisos = [ADVERTENCIA]
  await recargar(1366, 768)
  await expect(page.getByTestId('linea-aviso-ver')).toHaveCount(0)
  await expect(page.getByTestId('linea-aviso-cerrar')).toBeVisible()
  const b1 = (await page.getByTestId('linea-aviso').boundingBox())!
  // Lienzo 00f4: la fila «Avisos» va arriba del campo Código, así que la banda baja de 154 a 211.
  expect([Math.round(b1.x), Math.round(b1.y), Math.round(b1.width)]).toEqual([16, 211, 770])
  await banda()
  await foto(page, 'CajaAvisoAdvertencia')
  await recargar(1920, 1080)
  await banda(61)
  await foto(page, 'CajaAvisoAdvertencia1920')

  avisos = [GRAVE]
  await recargar(1366, 768)
  await expect(page.getByTestId('linea-aviso')).toHaveAttribute('data-nivel', 'grave')
  await banda()
  await foto(page, 'CajaAvisoGrave')

  avisos = [GRAVE, DISCO]
  await recargar(1366, 768)
  await expect(page.getByTestId('linea-aviso-ver')).toHaveText('Ver los 2')
  await banda()
  await foto(page, 'CajaAvisosVarios')
  await recargar(1920, 1080)
  await banda(61)
  await foto(page, 'CajaAvisosVarios1920')

  await recargar(1366, 768)
  await page.getByTestId('linea-aviso-ver').click()
  const lista = page.getByRole('dialog', { name: 'Avisos' })
  await expect(lista.getByTestId('linea-aviso')).toHaveCount(2)
  await medidas(lista, 363, 154, 640, 460)
  await foto(page, 'AvisosLista')
  await page.keyboard.press('Escape')
  await expect(lista).toHaveCount(0)
})
