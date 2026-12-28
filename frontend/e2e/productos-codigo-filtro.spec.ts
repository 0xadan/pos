// RF-12, RN-15 (auditoría M238): en Gestión › Productos, escanear un código cargado abre su ficha aunque haya un filtro
// puesto o el producto esté dado de baja; «Ese código no está cargado» sale solo si no está en ningún producto.
import { expect, test } from '@playwright/test'
import { ORIGEN, abrirEmparejada, asegurarProducto, escanearConLector } from './ayudas'

test.use({ actionTimeout: 15_000 })

test('escanear con un filtro puesto abre el producto, también el dado de baja', async ({ page }) => {
  await abrirEmparejada(page)
  const sello = String(Date.now()).slice(-9)
  const codigo = `779${sello}0`
  const nombre = `Gaseosa Filtro ${sello}`
  const id = await asegurarProducto(page, { nombre, precioCentavos: 150_000, codigos: [{ codigo }] })
  const ficha = new RegExp(`#/productos/${id}$`)
  const pildora = (n: string) => page.getByRole('radio', { name: n, exact: true })

  await page.goto('/#/productos')
  await pildora('Pesables').click()
  await expect(pildora('Pesables')).toBeChecked()
  await escanearConLector(page, codigo)
  await expect(page).toHaveURL(ficha)
  await expect(page.getByTestId('codigo-no-cargado')).toHaveCount(0)
  // Lo que se ve elegido es lo que se buscó.
  await expect(pildora('Todos')).toBeChecked()

  expect((await page.request.post(`/api/productos/${id}/baja`, { headers: { Origin: ORIGEN } })).status()).toBe(204)
  await page.goto('/#/productos')
  await page.getByTestId('filtro-rubro').selectOption({ label: 'Fiambrería' })
  await escanearConLector(page, codigo)
  await expect(page).toHaveURL(ficha)
  await expect(page.getByTestId('producto-fila').filter({ hasText: nombre })).toContainText('De baja')
  await expect(page.getByTestId('filtro-rubro')).toHaveValue('')

  await page.goto('/#/productos')
  await escanearConLector(page, `778${sello}1`)
  await expect(page.getByTestId('codigo-no-cargado')).toBeVisible()
})
