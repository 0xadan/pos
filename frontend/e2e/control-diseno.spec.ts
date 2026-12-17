// T-PC4-05 (tanda 2): capturas 1366×768 de los estados dibujados en ../pos-rediseno/almacen/project/: Control, ControlPorUsuario,
// ControlVacio, ControlError y ControlCsv (RF-76, HU-19). El informe se mockea con page.route para tener los datos del dibujo
// (Marta, Dueño). Quedan en POS_CAPTURAS_DIR (por defecto <tmp>/control-capturas) para mirarlas junto al PNG del dibujo
// (`make lienzo LIENZO=../pos-rediseno/almacen PANTALLAS="Control ControlPorUsuario ControlVacio ControlError ControlCsv"`).
import { mkdirSync } from 'node:fs'
import { tmpdir } from 'node:os'
import { join } from 'node:path'
import { expect, test, type Locator, type Page } from '@playwright/test'
import { abrirEmparejada, asegurarTurnoAbierto, limpiarTicketSiExiste } from './ayudas'

test.use({ actionTimeout: 15_000, viewport: { width: 1366, height: 768 }, locale: 'es-AR' })

const DIR = process.env.POS_CAPTURAS_DIR ?? join(tmpdir(), 'control-capturas')
mkdirSync(DIR, { recursive: true })

const ev = (id: number, fecha: string, tipo: string, usuario: string, autorizante: string, motivo: string, monto: number) => ({
  id, fecha_hora: `2026-12-${fecha}:00-03:00`, tipo, usuario, autorizante, motivo, detalle: '', venta_id: null, monto_centavos: monto,
})
// La API manda del más viejo al más nuevo; la pantalla lo invierte.
const INFORME = {
  cajones: 3, anulaciones: 2, descuentos: 1, anulado_centavos: 605_050, descontado_centavos: 50_000,
  usuarios: [
    { usuario: 'Marta', cajones: 2, anulaciones: 1, descuentos: 1, anulado_centavos: 125_050, descontado_centavos: 50_000 },
    { usuario: 'Dueño', cajones: 1, anulaciones: 1, descuentos: 0, anulado_centavos: 480_000, descontado_centavos: 0 },
  ],
  eventos: [
    ev(1, '07T09:15', 'CAJON_SIN_VENTA', 'Marta', 'Dueño', '', 0),
    ev(2, '09T11:02', 'ANULACION', 'Marta', 'Dueño', 'Producto vencido', 125_050),
    ev(3, '10T17:48', 'DESCUENTO', 'Marta', 'Dueño', '', 50_000),
    ev(4, '10T19:20', 'CAJON_SIN_VENTA', 'Dueño', '', '', 0),
    ev(5, '11T10:30', 'ANULACION', 'Dueño', '', 'Se cobró dos veces', 480_000),
    ev(6, '12T13:41', 'CAJON_SIN_VENTA', 'Marta', 'Dueño', '', 0),
  ],
}
const VACIO = { cajones: 0, anulaciones: 0, descuentos: 0, anulado_centavos: 0, descontado_centavos: 0, usuarios: [], eventos: [] }

async function foto(page: Page, nombre: string): Promise<void> {
  await page.mouse.move(0, 0)
  await page.evaluate(() => document.fonts.ready)
  await page.waitForTimeout(250)
  await page.screenshot({ path: join(DIR, `${nombre}.png`) })
}

async function preparar(page: Page, cuerpo: object | 500): Promise<Locator> {
  await page.route('**/api/informes/control?*', (r) =>
    cuerpo === 500
      ? r.fulfill({ status: 500, contentType: 'application/json', body: '{"error":{"codigo":"error_interno","mensaje":"Falló."}}' })
      : r.fulfill({ status: 200, contentType: 'application/json', body: JSON.stringify(cuerpo) }),
  )
  await page.route('**/api/informes/control.csv?*', (r) =>
    r.fulfill({ status: 200, contentType: 'text/csv', headers: { 'Content-Disposition': 'attachment; filename="control.csv"' }, body: '﻿Fecha\r\n' }),
  )
  await abrirEmparejada(page)
  await asegurarTurnoAbierto(page)
  await limpiarTicketSiExiste(page)
  await page.getByRole('button', { name: 'Caja y cierres' }).click()
  await page.getByTestId('menu-item-informe-control').click()
  const m = page.getByRole('dialog', { name: 'Informe de control' })
  await expect(m).toBeVisible()
  await m.getByRole('radio', { name: 'Esta semana' }).click()
  return m
}

test('capturas: Control y ControlPorUsuario', async ({ page }) => {
  const m = await preparar(page, INFORME)
  await expect(m.getByTestId('control-evento')).toHaveCount(6)
  await expect(m.getByTestId('control-evento').first()).toContainText('12/12 13:41')
  await foto(page, 'Control')
  await m.getByRole('tab', { name: 'Por usuario' }).click()
  await expect(m.getByTestId('control-usuario')).toHaveCount(2)
  await foto(page, 'ControlPorUsuario')
})

test('capturas: ControlCsv', async ({ page }) => {
  const m = await preparar(page, INFORME)
  await expect(m.getByTestId('control-evento')).toHaveCount(6)
  await Promise.all([page.waitForEvent('download'), m.getByTestId('control-csv').click()])
  await expect(m.getByTestId('control-csv')).toHaveText('✓ Descargado')
  await foto(page, 'ControlCsv')
})

test('capturas: ControlVacio', async ({ page }) => {
  const m = await preparar(page, VACIO)
  // El dibujo es «Hoy» sin eventos.
  await m.getByRole('radio', { name: 'Hoy', exact: true }).click()
  await expect(m.getByRole('radio', { name: 'Hoy', exact: true })).toHaveAttribute('aria-checked', 'true')
  await expect(m.getByTestId('control-vacio')).toBeVisible()
  await foto(page, 'ControlVacio')
})

test('capturas: ControlError', async ({ page }) => {
  const m = await preparar(page, 500)
  await expect(m.getByTestId('control-error')).toBeVisible()
  await foto(page, 'ControlError')
})
