// T-PC4-05: estados del Informe de control (RF-76, HU-19), con el informe mockeado con page.route.
import { expect, test, type Locator, type Page } from '@playwright/test'
import { abrirEmparejada, asegurarTurnoAbierto, limpiarTicketSiExiste } from './ayudas'

test.use({ actionTimeout: 15_000, viewport: { width: 1366, height: 768 }, locale: 'es-AR' })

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
  await page.goto('#/informes/control')
  const m = page.getByRole('region', { name: 'Informe de control' })
  await expect(m).toBeVisible()
  await m.getByTestId('control-periodo').selectOption('semana')
  return m
}

test('estados: Control y ControlPorUsuario', async ({ page }) => {
  // La pantalla omite el año solo si es el de hoy: el reloj queda en el año de los datos,
  // unos días después para que ningún evento se lea como «Hoy» o «Ayer».
  await page.clock.setFixedTime(new Date('2026-12-18T15:00:00Z'))
  const m = await preparar(page, INFORME)
  await expect(m.getByTestId('control-evento')).toHaveCount(6)
  await expect(m.getByTestId('control-evento').first()).toContainText('12/12 13:41')
  await expect(m.getByTestId('control-usuario')).toHaveCount(2)
})

test('estados: ControlCsv', async ({ page }) => {
  const m = await preparar(page, INFORME)
  await expect(m.getByTestId('control-evento')).toHaveCount(6)
  await Promise.all([page.waitForEvent('download'), m.getByTestId('control-csv').click()])
  await expect(m.getByTestId('control-csv')).toHaveText('✓ Descargado')
})

test('estados: ControlVacio', async ({ page }) => {
  const m = await preparar(page, VACIO)
  // El dibujo es «Hoy» sin eventos.
  await m.getByTestId('control-periodo').selectOption('hoy')
  await expect(m.getByTestId('control-periodo')).toHaveValue('hoy')
  await expect(m.getByTestId('control-vacio')).toBeVisible()
})

test('estados: ControlError', async ({ page }) => {
  const m = await preparar(page, 500)
  await expect(m.getByTestId('control-error')).toBeVisible()
})
