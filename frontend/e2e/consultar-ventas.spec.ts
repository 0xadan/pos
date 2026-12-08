// Consultar ventas y reimprimir (Alt+T; T-PC1-22; RF-47, RN-13, RN-15).
// Fija, en ModalConsultarVentas:
//   getByLabel('Desde') / getByLabel('Hasta') (type=date, hoy al abrir),
//   getByLabel('Buscar Nº de ticket') y botón "Buscar";
//   [data-testid="btn-reimprimir"] "Reimprimir (P)" en el detalle;
//   P con el foco en una [data-testid="venta-fila"] reimprime esa venta;
//   role="status": "Reimpresión del ticket Nº N enviada."
import { expect, test, type Page } from '@playwright/test'
import {
  MS_HUMANO,
  TXT_CONECTADO,
  abrirEmparejada,
  asegurarProducto,
  asegurarTurnoAbierto,
  escanearConLector,
  leerImpresoraFalsa,
  limpiarTicketSiExiste,
} from './ayudas'

const EAN = '7798001022019'
const hoy = () => new Intl.DateTimeFormat('en-CA', { timeZone: 'America/Argentina/Buenos_Aires' }).format(new Date())

async function vender(page: Page): Promise<void> {
  await escanearConLector(page, EAN)
  await expect(page.getByTestId('ticket-total')).toHaveText('$1.200')
  const cobro = page.getByRole('dialog', { name: 'Cobrar venta' })
  for (const tecla of [' ', '1', 'j', 'Enter']) {
    await page.waitForTimeout(MS_HUMANO)
    await page.keyboard.press(tecla)
    if (tecla === ' ') await expect(cobro).toBeVisible()
  }
  await expect(cobro).toHaveCount(0)
}

test('consultar ventas: RF-47 filtra por fecha y ticket y reimprime con botón y P', async ({ page }) => {
  await abrirEmparejada(page)
  await asegurarTurnoAbierto(page)
  await limpiarTicketSiExiste(page)
  await asegurarProducto(page, { nombre: 'Fideos T22', precioCentavos: 120_000, codigos: [{ codigo: EAN }] })
  await page.reload()
  await expect(page.getByTestId('resumen-turno')).toBeVisible()
  await expect(page.getByText(TXT_CONECTADO, { exact: true })).toBeVisible()
  await vender(page)
  await vender(page)

  const posts: string[] = []
  page.on('request', (r) => {
    if (r.method() === 'POST' && r.url().includes('reimprimir')) posts.push(new URL(r.url()).pathname)
  })

  await page.waitForTimeout(MS_HUMANO)
  await page.keyboard.press('Alt+t')
  const modal = page.getByRole('dialog', { name: 'Consultar ventas' })
  await expect(modal.getByLabel('Desde')).toHaveValue(hoy())
  await expect(modal.getByLabel('Hasta')).toHaveValue(hoy())

  // La venta anterior a la última (no es la que reimprime P en la caja).
  const filas = modal.getByTestId('venta-fila')
  const fila = filas.nth(1)
  const id = await fila.getAttribute('data-venta-id')
  const numero = /Ticket #(\d+)/.exec(await fila.innerText())![1]

  // Filtro por número de ticket.
  const buscar = modal.getByLabel('Buscar Nº de ticket')
  await buscar.fill(numero)
  await modal.getByRole('button', { name: 'Buscar', exact: true }).click()
  await expect(filas).toHaveCount(1)

  // P escrita en el filtro no reimprime.
  await buscar.fill('')
  await buscar.focus()
  await page.waitForTimeout(MS_HUMANO)
  await page.keyboard.press('p')
  await expect(buscar).toHaveValue('p')
  expect(posts).toEqual([])
  await buscar.fill(numero)
  await modal.getByRole('button', { name: 'Buscar', exact: true }).click()
  await expect(filas).toHaveCount(1)

  // P con el foco en la lista.
  let desde = leerImpresoraFalsa().length
  await filas.first().focus()
  await page.waitForTimeout(MS_HUMANO)
  await page.keyboard.press('p')
  await expect(modal.getByRole('status')).toHaveText(`Reimpresión del ticket Nº ${numero} enviada.`)
  expect(posts).toEqual([`/api/ventas/${id}/reimprimir`])
  await expect
    .poll(() => leerImpresoraFalsa().subarray(desde).includes(Buffer.from('REIMPRESI', 'latin1')), { timeout: 10_000 })
    .toBe(true)

  // Botón del detalle.
  await filas.first().click()
  desde = leerImpresoraFalsa().length
  await modal.getByTestId('btn-reimprimir').click()
  await expect.poll(() => posts.length).toBe(2)
  await expect.poll(() => leerImpresoraFalsa().length, { timeout: 10_000 }).toBeGreaterThan(desde)

  // Tras el botón, el foco vuelve a la fila: Enter no intenta devolver.
  await expect(filas.first()).toBeFocused()
  await page.waitForTimeout(MS_HUMANO)
  await page.keyboard.press('Enter')
  await expect(modal.getByTestId('venta-detalle')).toBeVisible()
  await expect(modal.getByRole('alert')).toHaveCount(0)

  // P fuera de un campo de texto reimprime la venta seleccionada.
  await modal.getByTestId('devolucion-total').focus()
  await page.waitForTimeout(MS_HUMANO)
  await page.keyboard.press('p')
  await expect.poll(() => posts.length).toBe(3)
  expect(posts[2]).toBe(`/api/ventas/${id}/reimprimir`)

  // Un período sin ventas vacía la lista.
  await buscar.fill('')
  await modal.getByLabel('Desde').fill('2020-01-01')
  await modal.getByLabel('Hasta').fill('2020-01-01')
  await modal.getByRole('button', { name: 'Buscar', exact: true }).click()
  await expect(modal.getByText('No hay ventas para mostrar.')).toBeVisible()

  // Con número de ticket el período no limita la búsqueda.
  await buscar.fill(numero)
  await modal.getByRole('button', { name: 'Buscar', exact: true }).click()
  await expect(filas).toHaveCount(1)

  // Año a medio tipear: no se consulta.
  const consultas: string[] = []
  page.on('request', (r) => {
    if (new URL(r.url()).pathname === '/api/ventas') consultas.push(r.url())
  })
  await buscar.fill('')
  await modal.getByLabel('Desde').fill('0202-01-01')
  await modal.getByRole('button', { name: 'Buscar', exact: true }).click()
  await expect(modal.getByRole('alert')).toHaveText('Completá las dos fechas.')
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
  const modal = page.getByRole('dialog', { name: 'Consultar ventas' })
  await expect(modal.getByText('Se ven las 200 más recientes. Buscá por número o achicá las fechas.')).toBeVisible()
})
