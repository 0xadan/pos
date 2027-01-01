// T-PC4-04 (tanda 2): «Resumen diario por WhatsApp». @PC-4 HU-19, RF-58, CP-09; backend real con POS_DRIVE=falso.
// Una venta en efectivo, el Cierre Z, «Turno cerrado», «Enviar resumen»: el recuadro trae el texto del backend (medios,
// diferencia, tope por CUIT con guiones, backup) y «Abrir WhatsApp» es un enlace a wa.me con ese mismo texto (no se
// hace clic: nunca sale a la red). «Copiar» pasa a «✓ Copiado». Desde F6 «Cierres» el mismo turno abre el mismo texto.
// Escenario «Aviso de backup fallido» (@PC-4 HU-19, RF-75, CP-19), al final del archivo.
// Un fallo del backend muestra solo «No se pudo armar el resumen» + «Reintentar» (sin el mensaje del backend).
import { chmodSync, existsSync, mkdirSync } from 'node:fs'
import { join } from 'node:path'
import { expect, test, type Locator, type Page } from '@playwright/test'
import {
  descartarAvisoQRAjeno,
  EAN_COCA,
  FRASE_BACKUP_E2E,
  LABEL_FONDO_FIJO,
  PIN_E2E,
  TITULO_ABRIR_TURNO,
  TXT_CODIGO_INEXISTENTE,
  cerrarTurnoPorAPI,
  escanearConLector,
  cerrarTurnoZ,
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
  esperadoDelTurno,
  sinRecordatorioTope,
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
  // Turno nuevo: otra spec del mismo backend puede haber dejado el efectivo en negativo (un cobro de cuenta anulado).
  await cerrarTurnoPorAPI(page)
  await asegurarTurnoAbierto(page)
  await asegurarCocaCola(page)
  await limpiarTicketSiExiste(page)
  await venderEfectivo(page)
  await page.reload()
  await expect(page.getByLabel('Código')).toBeFocused()
  const esperado = await esperadoDelTurno(page)
  expect(esperado.esperado_efectivo_centavos).toBeGreaterThanOrEqual(30_000)
  const contado = esperado.esperado_efectivo_centavos - 30_000

  await tecla(page, 'z')
  const conteo = page.getByRole('dialog', { name: TITULO_DECLARACION })
  await conteo.getByLabel('Monedas', { exact: true }).fill(String(contado / 100).replace('.', ','))
  await tecla(page, 'Enter')
  const z = page.getByRole('dialog', { name: TITULO_CIERRE_Z })
  await expect(z.getByTestId('declaracion-diferencia')).toHaveText('Faltan $300')
  await cerrarTurnoZ(z)
  await expect(z.getByTestId('cierre-cerrado')).toBeVisible()
  await expect(z.getByTestId('cierre-cerrado-detalle')).toContainText('faltaron $300 en el efectivo')

  // Enviar resumen: el texto del backend en el recuadro.
  await z.getByTestId('cierre-enviar-resumen').click()
  const resumen = page.getByRole('dialog', { name: 'Resumen del día' })
  await expect(resumen).toBeVisible()
  const recuadro = resumen.getByTestId('resumen-texto')
  await expect(recuadro).toContainText('Vendido: ')
  await expect(recuadro).toContainText('Efectivo: faltaron $300')
  await expect(recuadro).toContainText('Tope anual: ')
  // El mensaje nombra cada negocio; el CUIT con guiones queda en la lista de topes de la ventana.
  await expect(resumen).toContainText('20-30000001-1')
  await expect(recuadro).toContainText('Copia de seguridad: ')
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
  await expect(z.getByTestId('cierre-cerrado')).toBeVisible()
  await z.getByTestId('cierre-enviar-resumen').click()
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
  await expect(primera).toHaveAttribute('data-turno', String(esperado.turno_id))
  await primera.getByTestId('cierre-enviar-resumen').click()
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
  await cierres.getByTestId('cierre-fila').first().getByRole('button', { name: 'Mandar el resumen por WhatsApp' }).click()
  const error = resumen.getByTestId('resumen-error')
  await expect(error).toContainText('No se pudo armar el resumen')
  await expect(resumen).not.toContainText('Mensaje interno')
  await expect(resumen.getByTestId('resumen-copiar')).toBeDisabled()
  await expect(resumen.getByTestId('resumen-whatsapp')).toHaveAttribute('aria-disabled', 'true')
  await expect(resumen.getByTestId('resumen-whatsapp')).not.toHaveAttribute('href', /.*/)
  await page.unroute('**/api/caja/cierres/*/resumen-diario')
  await resumen.getByTestId('resumen-reintentar').click()
  await expect(resumen.getByTestId('resumen-texto')).toContainText('Vendido: ')
  await expect(resumen.getByTestId('resumen-copiar')).toBeEnabled()
  await tecla(page, 'Escape')
  await tecla(page, 'Escape')
  await expect(cierres).toHaveCount(0)
})

const AVISO_NO_SUBIDO = { codigo: 'BACKUP_NO_SUBIDO', nivel: 'advertencia', texto: 'El último backup no se subió a Drive.', datos: {} }
const AVISO_PENDIENTE = { codigo: 'PENDIENTE_CAE', nivel: 'advertencia', texto: 'Hay 3 facturas trabadas.', datos: {} }
const banda = (page: Page) => page.getByTestId('aviso-salud')

test.beforeEach(async ({ page }) => {
  await descartarAvisoQRAjeno(page)
  await sinRecordatorioTope(page)
})

async function abrirTurnoConF(page: Page): Promise<void> {
  await tecla(page, 'f')
  const apertura = page.getByRole('dialog', { name: TITULO_ABRIR_TURNO })
  await expect(apertura).toBeVisible()
  await apertura.getByLabel(LABEL_FONDO_FIJO).fill('20000')
  await page.keyboard.press('Enter')
  await expect(apertura).toHaveCount(0)
  await expect(page.getByTestId('resumen-turno')).toBeVisible()
}

async function abrirPreviaZ(page: Page) {
  await tecla(page, 'z')
  const conteo = page.getByRole('dialog', { name: TITULO_DECLARACION })
  await expect(conteo).toBeVisible()
  await conteo.getByLabel('Monedas', { exact: true }).fill('0')
  await tecla(page, 'Enter')
  const z = page.getByRole('dialog', { name: TITULO_CIERRE_Z })
  await expect(z).toBeVisible()
  return z
}

/** Esc en la previa vuelve al conteo y otra Esc lo cierra: la caja queda libre. */
async function cerrarPreviaZ(page: Page, z: Locator): Promise<void> {
  await tecla(page, 'Escape')
  await expect(page.getByTestId('conteo-confirmar')).toBeVisible()
  await tecla(page, 'Escape')
  await expect(z).toHaveCount(0)
  await expect(page.getByRole('dialog')).toHaveCount(0)
}

// (a) El texto del escenario con la forma exacta del contrato (la falla del Drive no se puede provocar por HTTP).
test('aviso de backup fallido (a): banda con «El último backup no se subió a Drive.» y el aviso en la previa del Z', async ({ page }) => {
  test.setTimeout(90_000)
  await abrirEmparejada(page, { saludReal: true })
  await page.route('**/api/salud/avisos', (r) => r.fulfill({ json: { avisos: [AVISO_NO_SUBIDO] } }))
  await asegurarTurnoAbierto(page)
  await page.reload()
  await expect(page.getByLabel('Código')).toBeFocused()
  await expect(banda(page).getByTestId('linea-aviso-texto')).toHaveText('El último backup no se subió a Drive.')
  await expect(banda(page).getByTestId('linea-aviso')).toHaveAttribute('data-nivel', 'advertencia')
  await expect(banda(page).getByTestId('linea-aviso-ver')).toHaveCount(0)
  const z = await abrirPreviaZ(page)
  await expect(z.getByTestId('linea-aviso-texto')).toHaveText('1 aviso del sistema')
  await cerrarPreviaZ(page, z)
})

/**
 * Sube los topes ya cargados para que nadie los pase: fiscal-tope.spec deja la categoría C en $10.000.000 y
 * facturacion-pendiente.spec factura esa misma suma; si caen en la misma parte, aparece «pasó el tope anual».
 */
async function sinTopesPasados(page: Page): Promise<void> {
  const topes = (await (await page.request.get('/api/fiscal/topes')).json()) as Array<{ id: number; vigencia_desde: string }>
  for (const t of topes) {
    const r = await page.request.put(`/api/fiscal/topes/${t.id}`, {
      headers: { Origin: ORIGEN },
      data: { tope_anual_centavos: 100_000_000_000, vigencia_desde: t.vigencia_desde, pin: PIN_E2E },
    })
    expect(r.status(), await r.text()).toBe(200)
  }
}

// (b) Backend real: backups sin permiso de escritura → el Z deja el backup FALLIDO → el turno nuevo trae la banda roja.
test('aviso de backup fallido (b): backup FALLIDO real, banda grave, «Ver los 2», ✕ por turno y previa del Z', async ({ page }) => {
  test.setTimeout(180_000)
  const dirBackups = join(process.env.POS_E2E_TMP ?? '', 'pos-e2e-datos', 'backups')
  await abrirEmparejada(page, { saludReal: true })
  await asegurarTurnoAbierto(page)
  await sinTopesPasados(page)
  const frase = await page.request.post('/api/backups/frase', {
    headers: { Origin: ORIGEN },
    data: { pin: PIN_E2E, frase: FRASE_BACKUP_E2E, confirmacion: FRASE_BACKUP_E2E },
  })
  expect(frase.status(), await frase.text()).toBe(204)
  if (!existsSync(dirBackups)) mkdirSync(dirBackups, { recursive: true, mode: 0o700 })
  chmodSync(dirBackups, 0o500)
  try {
    await cerrarTurnoPorAPI(page)
  } finally {
    chmodSync(dirBackups, 0o700)
  }
  await page.reload()
  await expect(page.getByText('El turno está cerrado')).toBeVisible()
  await abrirTurnoConF(page)

  // Banda roja con «Ver los 2» (backup + certificado de la semilla).
  const linea = banda(page).getByTestId('linea-aviso')
  await expect(linea).toHaveAttribute('data-nivel', 'grave')
  await expect(banda(page).getByTestId('linea-aviso-texto')).toHaveText('El último backup no se pudo crear.')
  await expect(banda(page).getByTestId('linea-aviso-ver')).toHaveText('Ver los 2')
  await banda(page).getByTestId('linea-aviso-ver').click()
  const lista = page.getByRole('dialog', { name: 'Cómo está el sistema' })
  await expect(lista.getByTestId('linea-aviso')).toHaveCount(2)
  await expect(lista).toContainText('El último backup no se pudo crear.')
  await expect(lista).toContainText('vence en')
  await tecla(page, 'Escape')
  await expect(lista).toHaveCount(0)

  // Observación 1: la previa del Z del turno nuevo (backend real, sin route) trae la misma línea.
  const zReal = await abrirPreviaZ(page)
  await expect(zReal.getByTestId('linea-aviso-texto')).toHaveText('2 avisos del sistema')
  await expect(zReal.getByTestId('linea-aviso-ver')).toHaveText('Ver los avisos')
  await cerrarPreviaZ(page, zReal)

  // Un PENDIENTE_CAE mockeado no aparece en la banda ni en «Ver los N», pero sí en la previa del Z.
  await page.route('**/api/salud/avisos', async (r) => {
    const real = (await (await r.fetch()).json()) as { avisos: unknown[] }
    await r.fulfill({ json: { avisos: [...real.avisos, AVISO_PENDIENTE] } })
  })
  await page.reload()
  await expect(banda(page).getByTestId('linea-aviso-ver')).toHaveText('Ver los 2')
  await banda(page).getByTestId('linea-aviso-ver').click()
  await expect(lista.getByTestId('linea-aviso')).toHaveCount(2)
  await expect(lista).not.toContainText('facturas trabadas')
  await tecla(page, 'Escape')
  const z = await abrirPreviaZ(page)
  await expect(z.getByTestId('linea-aviso-texto')).toHaveText('3 avisos del sistema')
  await expect(z.getByTestId('linea-aviso-ver')).toHaveText('Ver los avisos')
  await cerrarPreviaZ(page, z)
  await page.unroute('**/api/salud/avisos')

  // ✕ cierra la banda y no vuelve al recargar; en el turno nuevo vuelve y la previa del Z trae la línea.
  await banda(page).getByTestId('linea-aviso-cerrar').click()
  await expect(banda(page)).toHaveCount(0)
  await page.reload()
  await expect(page.getByTestId('resumen-turno')).toBeVisible()
  await expect(banda(page)).toHaveCount(0)
  await cerrarTurnoPorAPI(page)
  await page.reload()
  await abrirTurnoConF(page)
  // El segundo Z ya pudo crear el backup (carpeta de nuevo escribible): queda el certificado de la semilla, y la banda vuelve.
  await expect(banda(page).getByTestId('linea-aviso-texto')).toContainText('vence en')
  const z2 = await abrirPreviaZ(page)
  await expect(z2.getByTestId('linea-aviso-texto')).toHaveText(/^\d+ avisos? del sistema$/)
  await cerrarPreviaZ(page, z2)
})

// (c) Otro aviso de la caja tapa la banda y, al descartarlo, vuelve.
test('aviso de backup fallido (c): el código inexistente tapa la banda y al descartarlo vuelve', async ({ page }) => {
  test.setTimeout(90_000)
  await abrirEmparejada(page, { saludReal: true })
  await page.route('**/api/salud/avisos', (r) => r.fulfill({ json: { avisos: [AVISO_NO_SUBIDO] } }))
  await asegurarTurnoAbierto(page)
  await asegurarCocaCola(page)
  await limpiarTicketSiExiste(page)
  await page.reload()
  await expect(banda(page)).toBeVisible()
  await escanearConLector(page, '7799999999990')
  await expect(page.getByTestId('aviso-codigo-inexistente')).toContainText(TXT_CODIGO_INEXISTENTE('7799999999990'))
  await expect(banda(page)).toHaveCount(0)
  await page.keyboard.press('Escape')
  await expect(page.getByTestId('aviso-codigo-inexistente')).toHaveCount(0)
  await expect(banda(page)).toBeVisible()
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
