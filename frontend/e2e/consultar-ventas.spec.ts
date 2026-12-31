// Consultar ventas y reimprimir (Alt+T; T-PC1-22; RF-47, RN-13, RN-15).
// Fija, en ModalConsultarVentas (T-DIS-04, como el lienzo):
//   lista «Período» (Hoy / Ayer / Esta semana / Otro rango, con #ventas-desde / #ventas-hasta);
//   getByLabel('Buscar venta') («Número o importe»), Enter busca;
//   botón «Reimprimir el ticket» al pie de la ventana;
//   P con el foco en una [data-testid="venta-fila"] reimprime esa venta;
//   role="status": "Imprimiendo ticket Nº N"
import { expect, test, type Page } from '@playwright/test'
import {
  MS_HUMANO,
  abrirEmparejada,
  asegurarProducto,
  asegurarTurnoAbierto,
  escanearConLector,
  leerImpresoraFalsa,
  limpiarTicketSiExiste,
  esperarConectada, TITULO_COBRO,} from './ayudas'
import { buscarVenta, listarPeriodo } from './consultas-d'

const EAN = '7798001022019'

async function vender(page: Page): Promise<void> {
  await escanearConLector(page, EAN)
  await expect(page.getByTestId('ticket-total')).toHaveText('$1.200')
  const cobro = page.getByRole('dialog', { name: TITULO_COBRO })
  for (const tecla of [' ', 'Alt+1', 'j', 'Enter']) {
    await page.waitForTimeout(MS_HUMANO)
    await page.keyboard.press(tecla)
    if (tecla === ' ') await expect(cobro).toBeVisible()
  }
  await expect(cobro).toHaveCount(0)
}

test('consultar ventas: RF-47 filtra por período y número y reimprime con botón y P', async ({ page }) => {
  await abrirEmparejada(page)
  await asegurarTurnoAbierto(page)
  await limpiarTicketSiExiste(page)
  await asegurarProducto(page, { nombre: 'Fideos T22', precioCentavos: 120_000, codigos: [{ codigo: EAN }] })
  await page.reload()
  await expect(page.getByTestId('resumen-turno')).toBeVisible()
  await esperarConectada(page)
  await vender(page)
  await vender(page)

  const posts: string[] = []
  page.on('request', (r) => {
    if (r.method() === 'POST' && r.url().includes('reimprimir')) posts.push(new URL(r.url()).pathname)
  })

  await page.waitForTimeout(MS_HUMANO)
  await page.keyboard.press('Alt+t')
  const modal = page.getByRole('dialog', { name: 'Ventas' })
  // T-DIS-04: período por píldoras (Hoy elegida al abrir) y buscador único con el foco.
  await expect(modal.getByLabel('Período')).toHaveValue('hoy')
  const buscar = modal.getByLabel('Buscar venta')
  await expect(buscar).toBeFocused()

  // La venta anterior a la última (no es la que reimprime P en la caja).
  const filas = modal.getByTestId('venta-fila')
  const fila = filas.nth(1)
  const id = await fila.getAttribute('data-venta-id')
  const numero = (await fila.getAttribute('data-numero'))!
  await expect(fila).toContainText(numero)

  // Filtro por número de ticket (un entero busca por número y por importe; $N no coincide con estas ventas).
  await buscarVenta(page, numero)
  await expect(filas).toHaveCount(1)

  // P escrita en el buscador no reimprime.
  await buscar.fill('')
  await buscar.focus()
  await page.waitForTimeout(MS_HUMANO)
  await page.keyboard.press('p')
  await expect(buscar).toHaveValue('p')
  expect(posts).toEqual([])
  await buscarVenta(page, numero)
  await expect(filas).toHaveCount(1)

  // P con el foco en la lista.
  let desde = leerImpresoraFalsa().length
  await filas.first().focus()
  await page.waitForTimeout(MS_HUMANO)
  await page.keyboard.press('Alt+p')
  await expect(modal.getByRole('status')).toHaveText(`Imprimiendo ticket Nº ${numero}`)
  expect(posts).toEqual([`/api/ventas/${id}/reimprimir`])
  // Se vendió sin imprimir: el primer pedido es el ticket original, sin la marca.
  await expect.poll(() => leerImpresoraFalsa().length, { timeout: 10_000 }).toBeGreaterThan(desde)
  expect(leerImpresoraFalsa().subarray(desde).includes(Buffer.from('REIMPRESI', 'latin1'))).toBe(false)

  // Botón del panel: el segundo pedido ya es reimpresión.
  await filas.first().click()
  desde = leerImpresoraFalsa().length
  await modal.getByRole('button', { name: 'Reimprimir el ticket', exact: true }).click()
  await expect.poll(() => posts.length).toBe(2)
  await expect
    .poll(() => leerImpresoraFalsa().subarray(desde).includes(Buffer.from('REIMPRESI', 'latin1')), { timeout: 10_000 })
    .toBe(true)

  // Tras el botón, el foco vuelve a la fila: Enter solo vuelve a elegirla.
  await expect(filas.first()).toBeFocused()
  await page.waitForTimeout(MS_HUMANO)
  await page.keyboard.press('Enter')
  await expect(modal.getByTestId('venta-detalle')).toBeVisible()
  await expect(modal.getByRole('alert')).toHaveCount(0)

  // P fuera de un campo de texto reimprime la venta elegida.
  await modal.focus()
  await page.waitForTimeout(MS_HUMANO)
  await page.keyboard.press('Alt+p')
  await expect.poll(() => posts.length).toBe(3)
  expect(posts[2]).toBe(`/api/ventas/${id}/reimprimir`)

  // Un período sin ventas vacía la lista (Otro rango).
  await buscar.fill('')
  await modal.getByLabel('Período').selectOption('otro')
  await modal.locator('#ventas-desde').fill('2020-01-01')
  await modal.locator('#ventas-hasta').fill('2020-01-01')
  await listarPeriodo(page)
  await expect(modal.getByText('No hay ventas para mostrar.')).toBeVisible()

  // Con número de ticket el período no limita la búsqueda.
  await buscarVenta(page, numero)
  await expect(filas).toHaveCount(1)

  // Año a medio tipear: no se consulta.
  await buscarVenta(page, '')
  await expect(modal.getByText('No hay ventas para mostrar.')).toBeVisible()
  const consultas: string[] = []
  page.on('request', (r) => {
    if (new URL(r.url()).pathname === '/api/ventas') consultas.push(r.url())
  })
  await modal.locator('#ventas-desde').fill('0202-01-01')
  await listarPeriodo(page)
  await expect(modal.getByRole('alert')).toHaveText('Poné la fecha como dd/mm/aaaa.')
  expect(consultas).toEqual([])

  // Un texto que no es número ni importe avisa sin consultar.
  await buscarVenta(page, 'abc')
  await expect(modal.getByRole('alert').filter({ hasText: 'Escribí un número de ticket o un importe.' })).toBeVisible()
  expect(consultas).toEqual([])
})

test('consultar ventas: avisa cuando la lista llega al tope de 200', async ({ page }) => {
  await abrirEmparejada(page)
  await asegurarTurnoAbierto(page)
  await limpiarTicketSiExiste(page)
  await page.route(/\/api\/ventas\?/, async (route) => {
    const respuesta = await route.fetch()
    const json = (await respuesta.json()) as Record<string, unknown>
    const clave = Object.keys(json).find((k) => Array.isArray(json[k]))!
    const base = (json[clave] as Array<Record<string, unknown>>)[0]
    await route.fulfill({ json: { ...json, [clave]: Array.from({ length: 200 }, (_, i) => ({ ...base, id: i + 1 })) } })
  })
  await page.waitForTimeout(MS_HUMANO)
  await page.keyboard.press('Alt+t')
  const modal = page.getByRole('dialog', { name: 'Ventas' })
  await expect(modal.getByText('Se ven las 200 más recientes. Buscá por número o achicá las fechas.')).toBeVisible()
})
