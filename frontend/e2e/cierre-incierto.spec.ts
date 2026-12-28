// RF-31 RF-34 RN-21 @PC-1 (revisión visual completa, 2026-12-28): se corta la conexión al cerrar el turno y no se sabe si
// entró; «Reintentar» primero pregunta y nunca cierra dos veces. Y el retiro por más de lo que hay en el cajón avisa.
import { expect, test, type Page } from '@playwright/test'
import {
  LABEL_IMPORTE, TITULO_CIERRE_Z, TITULO_DECLARACION, TITULO_MOVIMIENTO, abrirEmparejada, asegurarTurnoAbierto,
  limpiarTicketSiExiste, ORIGEN, PIN_E2E,
} from './ayudas'

test.describe.configure({ mode: 'serial' })
const RUTA_Z = '**/api/caja/turno/cierre-z'

async function cajaLista(page: Page): Promise<void> {
  await abrirEmparejada(page)
  await asegurarTurnoAbierto(page)
  await limpiarTicketSiExiste(page)
  await page.reload()
  await expect(page.getByLabel('Código')).toBeFocused()
}

async function tecla(page: Page, t: string): Promise<void> {
  await page.waitForTimeout(200)
  await page.keyboard.press(t)
}

/** Abre el Cierre Z con $20.000 contados y toca «Cerrar el turno». */
async function mandarCierre(page: Page) {
  await tecla(page, 'z')
  await page.getByRole('dialog', { name: TITULO_DECLARACION }).or(page.getByRole('dialog', { name: TITULO_CIERRE_Z })).first().getByLabel('Monedas', { exact: true }).fill('20000')
  await tecla(page, 'Enter')
  const z = page.getByRole('dialog', { name: TITULO_CIERRE_Z })
  await expect(z.getByTestId('cierre-confirmar')).toHaveText('Cerrar el turno')
  await z.getByTestId('cierre-confirmar').click()
  return z
}

test('cierre: el turno se cerró pero se perdió la respuesta; «Reintentar» no lo cierra de nuevo', async ({ page }) => {
  await cajaLista(page)
  let mandados = 0
  await page.route(RUTA_Z, async (r) => {
    mandados++
    await r.fetch()
    await r.abort()
  })
  const z = await mandarCierre(page)
  await expect(z.getByTestId('cierre-incierto')).toContainText('No sabemos si el turno se cerró.')
  await expect(z.getByTestId('cierre-confirmar')).toHaveText('Reintentar')
  await z.getByTestId('cierre-confirmar').click()
  await expect(z.getByTestId('cierre-ya-cerrado')).toContainText('El turno ya estaba cerrado')
  expect(mandados).toBe(1)
  await z.getByTestId('cierre-ya-cerrado-listo').click()
  await expect(page.getByText('El turno está cerrado')).toBeVisible()
})

test('cierre: el pedido no salió; «Reintentar» cierra el turno', async ({ page }) => {
  await cajaLista(page)
  await page.route(RUTA_Z, (r) => r.abort())
  const z = await mandarCierre(page)
  await expect(z.getByTestId('cierre-incierto')).toBeVisible()
  await page.unroute(RUTA_Z)
  await z.getByTestId('cierre-confirmar').click()
  await expect(z.getByTestId('cierre-cerrado')).toBeVisible()
  await expect(z.getByTestId('cierre-ya-cerrado')).toHaveCount(0)
})

test('retiro: más de lo que hay en el cajón avisa y deja corregir', async ({ page }) => {
  await cajaLista(page)
  const { usuarios } = (await (await page.request.get('/api/usuarios')).json()) as { usuarios: Array<{ id: number; rol: string }> }
  const dueno = usuarios.find((u) => u.rol === 'DUENO')!
  const r = await page.request.post('/api/operador', { headers: { Origin: ORIGEN }, data: { usuario_id: dueno.id, pin: PIN_E2E } })
  expect(r.status(), await r.text()).toBe(200)
  await page.reload() // la caja lee que el Dueño ya está verificado
  await expect(page.getByLabel('Código')).toBeFocused()
  await tecla(page, 'r')
  const m = page.getByRole('dialog', { name: TITULO_MOVIMIENTO })
  await expect(m.getByTestId('efectivo-ahora')).toBeVisible()
  await m.getByLabel(LABEL_IMPORTE).fill('99000000')
  await expect(m.getByTestId('efectivo-de-mas')).toContainText('Es más de lo que hay en el cajón.')
  await m.getByLabel(LABEL_IMPORTE).fill('1')
  await expect(m.getByTestId('efectivo-de-mas')).toHaveCount(0)
})
