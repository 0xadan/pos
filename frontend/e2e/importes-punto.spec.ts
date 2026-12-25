// RN-15, RF-06, RF-28, RF-05, RF-01 (auditoría 2026-12-25, I1): el «.» del teclado principal separa miles y el del
// numérico es la coma decimal. Si por eso el importe queda en pocos pesos, un aviso corto lo dice sin bloquear.
import { expect, test, type Locator, type Page } from '@playwright/test'
import {
  BOTON_CREAR_PRODUCTO, EAN_COCA, LABEL_PRECIO, LABEL_RECIBIDO, MS_HUMANO, ORIGEN, PESTANAS_PESABLE,
  TITULO_COBRO, TITULO_PRODUCTO_NUEVO, abrirEmparejada, asegurarCocaCola, asegurarProducto, asegurarTurnoAbierto,
  elegirMedio, escanearConLector, limpiarTicketSiExiste, teclearHumano,
} from './ayudas'

const PLU = 187

async function cajaLista(page: Page): Promise<Locator> {
  await abrirEmparejada(page)
  await asegurarTurnoAbierto(page)
  await asegurarCocaCola(page)
  await limpiarTicketSiExiste(page)
  await page.reload()
  await expect(page.getByTestId('resumen-turno')).toBeVisible()
  const codigo = page.getByLabel('Código')
  await expect(codigo).toBeFocused()
  return codigo
}

/** «1.250» con el punto del teclado numérico (con Bloq Num: `key` «.» y `code` «NumpadDecimal»). */
async function teclearConNumerico(campo: Locator, texto: string): Promise<void> {
  for (const c of texto) await campo.press(c === '.' ? 'Shift+NumpadDecimal' : c, { delay: MS_HUMANO })
}

const aviso = (d: Locator): Locator => d.getByTestId('aviso-punto-decimal')

/** Con el punto principal son miles; con el numérico, decimales y aviso, que se va al corregir. */
async function probarCampo(d: Locator, campo: Locator, signo = ''): Promise<void> {
  await campo.fill('')
  await teclearHumano(campo, '1.250')
  await expect(campo).toHaveValue(`${signo}1.250`)
  await expect(aviso(d)).toHaveCount(0)
  await campo.fill('')
  await teclearConNumerico(campo, '1.25')
  await expect(campo).toHaveValue(`${signo}1,25`)
  await expect(aviso(d)).toHaveCount(0)
  await campo.press('0', { delay: MS_HUMANO })
  await expect(campo).toHaveValue(`${signo}1,25`)
  await expect(aviso(d)).toHaveText('Quedó en $1,25. Para poner miles, escribilo sin punto.')
  await campo.fill('1250')
  await expect(aviso(d)).toHaveCount(0)
}

test('importe libre: «1.250» entra al ticket por $1.250 y el aviso no bloquea', async ({ page }) => {
  const codigo = await cajaLista(page)
  await teclearHumano(codigo, '02')
  await page.keyboard.press('Enter')
  const d = page.getByTestId('modal-generico')
  const importe = d.getByLabel('Importe')
  await expect(importe).toBeFocused()
  await teclearHumano(importe, '1.250')
  await page.waitForTimeout(MS_HUMANO)
  await page.keyboard.press('Enter')
  await expect(d).toHaveCount(0)
  await expect(page.getByTestId('ticket-total')).toHaveText('$1.250')

  await teclearHumano(codigo, '02')
  await page.keyboard.press('Enter')
  await probarCampo(d, importe)
  await importe.fill('')
  await teclearConNumerico(importe, '1.250')
  await expect(aviso(d)).toBeVisible()
  await page.waitForTimeout(MS_HUMANO)
  await page.keyboard.press('Enter')
  await expect(d).toHaveCount(0)
  await expect(page.getByTestId('ticket-total')).toHaveText('$1.251,25')
  await limpiarTicketSiExiste(page)
})

test('producto nuevo: el punto principal separa miles en Costo y en Precio', async ({ page }) => {
  await cajaLista(page)
  await escanearConLector(page, '7799999187012')
  await page.getByRole('button', { name: BOTON_CREAR_PRODUCTO, exact: true }).click()
  const d = page.getByRole('dialog', { name: TITULO_PRODUCTO_NUEVO, exact: true })
  await probarCampo(d, d.getByLabel(LABEL_PRECIO, { exact: true }), '$')
  await probarCampo(d, d.getByLabel('Costo', { exact: true }))
  await page.keyboard.press('Escape')
  await expect(d).toHaveCount(0)
})

test('pesable por importe: el punto principal separa miles', async ({ page }) => {
  const codigo = await cajaLista(page)
  const id = await asegurarProducto(page, { nombre: 'Queso punto de miles', tipo: 'PESABLE', categoria: 'Fiambrería', plu: PLU, precioKgCentavos: 1_000_000 })
  await teclearHumano(codigo, String(PLU))
  await page.keyboard.press('Enter')
  const d = page.getByTestId('modal-pesable')
  await d.getByRole('tab', { name: PESTANAS_PESABLE[1] }).click()
  await probarCampo(d, d.getByLabel('Importe'), '$')
  await expect(d.getByTestId('vista-previa-pesable')).toHaveText('125 g')
  await page.keyboard.press('Escape')
  await expect(d).toHaveCount(0)
  await page.request.post(`/api/productos/${id}/baja`, { headers: { Origin: ORIGEN } })
})

test('cobro: el punto principal separa miles en «Recibió»', async ({ page }) => {
  await cajaLista(page)
  await escanearConLector(page, EAN_COCA)
  await expect(page.getByTestId('ticket-item')).toHaveCount(1)
  await page.waitForTimeout(150)
  await page.keyboard.press(' ')
  const d = page.getByRole('dialog', { name: TITULO_COBRO })
  await expect(d).toBeVisible()
  await page.waitForTimeout(150)
  await elegirMedio(page, 'EFECTIVO')
  await probarCampo(d, d.getByLabel(LABEL_RECIBIDO))
  await page.keyboard.press('Escape')
  await limpiarTicketSiExiste(page)
})
