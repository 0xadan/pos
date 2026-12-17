// T-PC4-04 (tanda 2): «Resumen diario por WhatsApp». @PC-4 HU-19, RF-58, CP-09; backend real con POS_DRIVE=falso.
// Una venta en efectivo, el Cierre Z, «Turno cerrado», «Enviar resumen»: el recuadro trae el texto del backend (medios,
// diferencia, tope por CUIT con guiones, backup) y «Abrir WhatsApp» es un enlace a wa.me con ese mismo texto (no se
// hace clic: nunca sale a la red). «Copiar» pasa a «✓ Copiado». Desde F6 «Cierres» el mismo turno abre el mismo texto.
// Un fallo del backend muestra solo «No se pudo armar el resumen» + «Reintentar» (sin el mensaje del backend).
import { expect, test, type Page } from '@playwright/test'
import {
  EAN_COCA,
  FRASE_BACKUP_E2E,
  LABEL_FRASE_BACKUP,
  MS_HUMANO,
  ORIGEN,
  TITULO_CIERRE_Z,
  TITULO_DECLARACION,
  TITULO_REIMPRIMIR_CIERRE,
  abrirEmparejada,
  asegurarCocaCola,
  asegurarTurnoAbierto,
  limpiarTicketSiExiste,
  terminarZ,
} from './ayudas'

test.use({ actionTimeout: 15_000 })

async function tecla(page: Page, t: string): Promise<void> {
  await page.waitForTimeout(MS_HUMANO)
  await page.keyboard.press(t)
}

async function venderEfectivo(page: Page): Promise<void> {
  const e = await page.request.post('/api/caja/ticket/escanear', {
    headers: { Origin: ORIGEN },
    data: { codigo: EAN_COCA, origen: 'teclado', multiplicador: 1, importe_centavos: null },
  })
  expect(e.status(), await e.text()).toBe(200)
  const c = await page.request.post('/api/caja/ticket/cobrar', {
    headers: { Origin: ORIGEN },
    data: { pagos: [{ medio: 'EFECTIVO', monto_centavos: 150_000, efectivo_recibido_centavos: 150_000 }], imprimir: false },
  })
  expect(c.status(), await c.text()).toBe(200)
}

const textoDe = (page: Page) => page.getByTestId('resumen-texto').evaluate((el) => el.textContent ?? '')

test('resumen diario: Z → «Turno cerrado» → Enviar resumen (texto, WhatsApp, Copiar, error) y desde F6', async ({ page, context }) => {
  test.setTimeout(120_000)
  await context.grantPermissions(['clipboard-read', 'clipboard-write'], { origin: ORIGEN })
  await abrirEmparejada(page)
  await asegurarTurnoAbierto(page)
  await asegurarCocaCola(page)
  await limpiarTicketSiExiste(page)
  await venderEfectivo(page)
  await page.reload()
  await expect(page.getByLabel('Código')).toBeFocused()
  const esperado = (await (await page.request.get('/api/caja/turno/efectivo-esperado')).json()) as { esperado_efectivo_centavos: number; turno_id: number }
  expect(esperado.esperado_efectivo_centavos).toBeGreaterThanOrEqual(30_000)
  const contado = esperado.esperado_efectivo_centavos - 30_000

  await tecla(page, 'z')
  const conteo = page.getByRole('dialog', { name: TITULO_DECLARACION })
  await conteo.getByLabel('Monedas', { exact: true }).fill(String(contado / 100).replace('.', ','))
  await tecla(page, 'Enter')
  const z = page.getByRole('dialog', { name: TITULO_CIERRE_Z })
  await expect(z.getByTestId('declaracion-diferencia')).toHaveText('Faltan $300')
  await z.getByLabel(LABEL_FRASE_BACKUP).fill(FRASE_BACKUP_E2E)
  await tecla(page, 'Enter')
  await expect(z.getByText('Turno cerrado', { exact: true })).toBeVisible()
  await expect(z.getByTestId('cierre-cerrado-detalle')).toHaveText(`Cierre Z Nº ${esperado.turno_id} · Faltan $300`)

  // Enviar resumen: el texto del backend en el recuadro.
  await z.getByRole('button', { name: 'Enviar resumen' }).click()
  const resumen = page.getByRole('dialog', { name: 'Enviar resumen' })
  await expect(resumen).toBeVisible()
  const caja = await resumen.boundingBox()
  expect([caja?.width, caja?.height]).toEqual([640, 600])
  const recuadro = resumen.getByTestId('resumen-texto')
  await expect(recuadro).toContainText('Ventas por medio')
  await expect(recuadro).toContainText('Diferencia de caja: Faltan $300')
  await expect(recuadro).toContainText('Tope anual por CUIT:')
  await expect(recuadro).toContainText('20-30000001-1')
  await expect(recuadro).toContainText('Backup:')
  const texto = await textoDe(page)

  // «Abrir WhatsApp»: enlace a wa.me con el mismo texto; no se hace clic (nunca sale a la red).
  const wa = resumen.getByTestId('resumen-whatsapp')
  const href = (await wa.getAttribute('href')) ?? ''
  expect(href.startsWith('https://wa.me/?text=')).toBe(true)
  expect(new URL(href).searchParams.get('text')).toBe(texto)
  await expect(wa).toHaveAttribute('target', '_blank')

  // «Copiar» → «✓ Copiado» y vuelve.
  await resumen.getByRole('button', { name: 'Copiar' }).click()
  await expect(resumen.getByTestId('resumen-copiar')).toHaveText('✓ Copiado')
  expect(await page.evaluate(() => navigator.clipboard.readText())).toBe(texto)
  await expect(resumen.getByTestId('resumen-copiar')).toHaveText('Copiar', { timeout: 5000 })

  // Esc cierra el resumen y deja el «Turno cerrado»; Enter con el resumen abierto no cierra el Z.
  await resumen.getByRole('button', { name: 'Cerrar', exact: true }).click()
  await expect(resumen).toHaveCount(0)
  await expect(z.getByText('Turno cerrado', { exact: true })).toBeVisible()
  await z.getByRole('button', { name: 'Enviar resumen' }).click()
  await expect(resumen).toBeVisible()
  await tecla(page, 'Enter')
  await expect(resumen).toBeVisible()
  await tecla(page, 'Escape')
  await expect(resumen).toHaveCount(0)
  await expect(z).toBeVisible()
  await terminarZ(z)

  // Desde F6 «Cierres»: el mismo turno abre el mismo texto.
  await tecla(page, 'F6')
  const cierres = page.getByRole('dialog', { name: TITULO_REIMPRIMIR_CIERRE })
  await expect(cierres).toBeVisible()
  const primera = cierres.getByTestId('cierre-fila').first()
  await expect(primera).toContainText(`Nº ${esperado.turno_id}`)
  await primera.getByRole('button', { name: 'Enviar resumen' }).click()
  await expect(resumen).toBeVisible()
  expect(await textoDe(page)).toBe(texto)
  await tecla(page, 'Escape')
  await expect(resumen).toHaveCount(0)
  await expect(cierres).toBeVisible()
  await tecla(page, 'Escape')
  await expect(cierres).toHaveCount(0)

  // Error: solo el texto dibujado, los dos botones apagados y «Reintentar» carga.
  await page.route('**/api/caja/cierres/*/resumen-diario', (r) =>
    r.fulfill({ status: 500, json: { error: { codigo: 'interno', mensaje: 'Mensaje interno que no se pinta.' } } }),
  )
  await tecla(page, 'F6')
  await expect(cierres).toBeVisible()
  await cierres.getByTestId('cierre-fila').first().getByRole('button', { name: 'Enviar resumen' }).click()
  const error = resumen.getByTestId('resumen-error')
  await expect(error).toContainText('No se pudo armar el resumen')
  await expect(resumen).not.toContainText('Mensaje interno')
  await expect(resumen.getByTestId('resumen-copiar')).toBeDisabled()
  await expect(resumen.getByTestId('resumen-whatsapp')).toHaveAttribute('aria-disabled', 'true')
  await expect(resumen.getByTestId('resumen-whatsapp')).not.toHaveAttribute('href', /.*/)
  await page.unroute('**/api/caja/cierres/*/resumen-diario')
  await resumen.getByTestId('resumen-reintentar').click()
  await expect(resumen.getByTestId('resumen-texto')).toContainText('Ventas por medio')
  await expect(resumen.getByTestId('resumen-copiar')).toBeEnabled()
  await tecla(page, 'Escape')
  await tecla(page, 'Escape')
  await expect(cierres).toHaveCount(0)
})

test.afterAll(async ({ browser }) => {
  const page = await browser.newPage()
  try {
    await abrirEmparejada(page)
    await asegurarTurnoAbierto(page)
  } finally {
    await page.close()
  }
})
