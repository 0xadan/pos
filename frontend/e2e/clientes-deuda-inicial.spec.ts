// T-NUE-122 (propuesta 0123, ADR 0120): corregir la deuda inicial de un cliente desde su ficha. RF-21, RN-01, RN-15,
// RN-21, CP-81, HU-07 @PC-4. El PIN se escribe siempre bien: el backend se comparte entre specs.
//
// Contrato de pantalla: dato-deuda-inicial con «Corregir» (corregir-deuda-inicial) en «Datos»; ventana
// modal-corregir-deuda con «Deuda inicial correcta», «Motivo», resultado-correccion, aviso-a-favor y el PIN del Dueño.
import { expect, test, type Page } from '@playwright/test'
import { LABEL_PIN, ORIGEN, PIN_E2E, RUTA_GESTION, abrirEmparejada, asegurarTurnoAbierto, escanearConLector, esperadoDelTurno } from './ayudas'
import { crearClienteFiado } from './ayudas-fiado'

const SUF = Date.now().toString(36).slice(-5)
const MOTIVO = 'Error al pasar el cuaderno'

const captura = (page: Page, nombre: string) => page.screenshot({ path: `test-results/T-NUE-122/${nombre}.png`, animations: 'disabled' })
const ventana = (page: Page) => page.getByTestId('modal-corregir-deuda')
const dato = (page: Page) => page.getByTestId('dato-deuda-inicial')

async function abrirVentana(page: Page, id: number) {
  await page.goto(`/${RUTA_GESTION.cliente(id)}`)
  await page.getByTestId('corregir-deuda-inicial').click()
  await expect(ventana(page).getByLabel('Deuda inicial correcta')).toBeFocused()
  return ventana(page)
}

test.beforeEach(async ({ page }) => {
  await page.setViewportSize({ width: 1366, height: 768 })
  await abrirEmparejada(page)
})

test('corregir una deuda inicial mal cargada: resultado, PIN, movimiento, edición y auditoría', async ({ page }) => {
  await asegurarTurnoAbierto(page)
  const nombre = `Juan Cuaderno ${SUF}`
  const id = await crearClienteFiado(page, nombre, 0, 5_000_000)
  const antes = await esperadoDelTurno(page)

  await page.goto(`/${RUTA_GESTION.cliente(id)}`)
  await expect(dato(page)).toContainText('$50.000')
  await captura(page, 'ficha')
  const w = await abrirVentana(page, id)
  await expect(w.getByTestId('deuda-que-figura')).toHaveText('Hoy figura: $50.000')

  // Sin monto o sin motivo no sale nada y el foco va a lo que falta.
  let pedidos = 0
  page.on('request', (r) => {
    if (r.url().endsWith('/deuda-inicial')) pedidos++
  })
  await page.keyboard.press('Enter')
  await expect(w.getByRole('alert')).toHaveText('Escribí cuánto debía de verdad.')
  await w.getByLabel('Deuda inicial correcta').fill('5000')
  await expect(w.getByTestId('resultado-correccion')).toHaveText(`Se descuentan $45.000. ${nombre} va a deber $5.000.`)
  await page.keyboard.press('Enter')
  await expect(w.getByRole('alert')).toHaveText('Escribí el motivo.')
  await expect(w.getByLabel('Motivo')).toBeFocused()

  // RN-15: lo que pasa por el lector no queda escrito ni confirma.
  await w.getByLabel('Motivo').fill(MOTIVO)
  await escanearConLector(page, '7790895000997')
  await expect(w.getByLabel('Motivo')).toHaveValue(MOTIVO)
  await expect(w.getByLabel('Motivo')).toBeFocused()

  await page.keyboard.press('Enter')
  await expect(w.getByRole('alert')).toHaveText('Escribí el PIN del Dueño.')
  await expect(w.getByLabel(LABEL_PIN)).toBeFocused()
  expect(pedidos).toBe(0)
  await captura(page, 'ventana-falta-pin')
  await w.getByLabel(LABEL_PIN).fill(PIN_E2E)
  await captura(page, 'ventana')
  await page.keyboard.press('Enter')
  await expect(w).toHaveCount(0)

  await expect(page.getByText('Deuda inicial corregida: ahora figura $5.000.')).toBeVisible()
  await expect(dato(page)).toContainText('$5.000')
  await expect(page.getByTestId('tarjetas-cuenta')).toContainText(/Debe\s*\$5\.000/)
  const movs = page.getByTestId('movimiento-fila')
  await expect(movs).toHaveCount(2)
  await expect(movs.first().getByRole('cell')).toHaveText([/Hoy \d{2}:\d{2}/, `Corrección de la deuda inicial · ${MOTIVO}`, '−$45.000', '$5.000'])
  await expect(movs.nth(1)).toContainText('Deuda inicial')
  await captura(page, 'ficha-corregida')
  // No pasa por la caja.
  expect(await esperadoDelTurno(page)).toEqual(antes)

  await page.getByTestId('cliente-editar').click()
  const editar = page.getByRole('dialog', { name: 'Editar cliente' })
  await expect(editar.getByLabel('Deuda inicial')).toHaveValue('5.000')
  await expect(editar.getByLabel('Deuda inicial')).toBeDisabled()
  const rotulo = editar.getByText('Ya debía (deuda inicial)')
  await expect(rotulo).toBeVisible()
  expect(await rotulo.evaluate((n) => n.scrollWidth <= n.clientWidth || getComputedStyle(n).overflow === 'visible')).toBe(true)
  await expect(editar).toContainText('La deuda inicial se corrige desde la ficha del cliente.')
  await captura(page, 'editar')
  await page.keyboard.press('Escape')

  await page.goto('/#/informes/control/auditoria')
  const fila = page.getByTestId(/^auditoria-fila-/).filter({ hasText: nombre })
  await expect(fila).toHaveCount(1)
  await expect(fila).toContainText('Deuda inicial corregida')
  await expect(fila).toContainText(`${nombre} · $50.000 → $5.000 · «${MOTIVO}»`)
  await captura(page, 'auditoria')
})

test('ya había pagado de más: avisa cuánto queda a favor', async ({ page }) => {
  await asegurarTurnoAbierto(page)
  const id = await crearClienteFiado(page, `Rosa Pagó ${SUF}`, 0, 5_000_000)
  const pago = await page.request.post(`/api/clientes/${id}/pagos`, { headers: { Origin: ORIGEN }, data: { clave_solicitud: crypto.randomUUID(), monto_centavos: 1_000_000, medio: 'EFECTIVO' } })
  expect(pago.ok(), await pago.text()).toBe(true)
  const w = await abrirVentana(page, id)
  await w.getByLabel('Deuda inicial correcta').fill('5000')
  await expect(w.getByTestId('aviso-a-favor')).toContainText('Ya pagó $10.000 de esta deuda: le quedan $5.000 a favor.')
  await captura(page, 'ventana-a-favor')
  await w.getByLabel('Motivo').fill(MOTIVO)
  await w.getByLabel(LABEL_PIN).fill(PIN_E2E)
  await w.getByRole('button', { name: 'Corregir', exact: true }).click()
  await expect(w).toHaveCount(0)
  await expect(page.getByTestId('tarjetas-cuenta')).toContainText(/A favor\s*\$5\.000/)
})

test('cargar la deuda vieja de quien no tenía; un envío sin respuesta se repite sin duplicar', async ({ page }) => {
  const nombre = `Pepe Olvido ${SUF}`
  const id = await crearClienteFiado(page, nombre, 0, 0)
  const w = await abrirVentana(page, id)
  await expect(dato(page)).toContainText('No tenía')
  await expect(w.getByTestId('deuda-que-figura')).toHaveText('Hoy no figura ninguna.')
  await w.getByLabel('Deuda inicial correcta').fill('8000')
  await expect(w.getByTestId('resultado-correccion')).toHaveText(`Se agregan $8.000. ${nombre} va a deber $8.000.`)
  await w.getByLabel('Motivo').fill('Faltó cargarla')
  await w.getByLabel(LABEL_PIN).fill(PIN_E2E)

  // El backend la guarda, pero la respuesta se pierde.
  await page.route('**/deuda-inicial', async (r) => {
    await r.fetch()
    await r.abort()
  }, { times: 1 })
  await page.keyboard.press('Enter')
  await expect(w.getByRole('alert')).toContainText('Sin conexión')
  await page.keyboard.press('Enter')
  await expect(w).toHaveCount(0)
  await expect(page.getByTestId('movimiento-fila')).toHaveCount(1)
  await expect(page.getByTestId('tarjetas-cuenta')).toContainText(/Debe\s*\$8\.000/)
})

test('si cambió mientras tanto, avisa y muestra la que figura; «Cancelar» no guarda y de baja no se corrige', async ({ page }) => {
  const id = await crearClienteFiado(page, `Lucía Cambio ${SUF}`, 0, 200_000)
  const w = await abrirVentana(page, id)
  const corregir = (anterior: number, nueva: number) =>
    page.request.post(`/api/clientes/${id}/deuda-inicial`, { headers: { Origin: ORIGEN }, data: { anterior_centavos: anterior, nueva_centavos: nueva, motivo: 'otra pantalla', clave_solicitud: crypto.randomUUID(), pin: PIN_E2E } })
  expect((await corregir(200_000, 300_000)).status()).toBe(201)
  await w.getByLabel('Deuda inicial correcta').fill('1000')
  await w.getByLabel('Motivo').fill(MOTIVO)
  await w.getByLabel(LABEL_PIN).fill(PIN_E2E)
  await page.keyboard.press('Enter')
  await expect(w.getByRole('alert')).toContainText('La deuda inicial cambió mientras la corregías.')
  await expect(w.getByTestId('deuda-que-figura')).toHaveText('Hoy figura: $3.000')
  await captura(page, 'ventana-cambio')
  await w.getByRole('button', { name: 'Volver', exact: true }).first().click()
  await expect(w).toHaveCount(0)
  await expect(page.getByTestId('corregir-deuda-inicial')).toBeFocused()
  await expect(page.getByTestId('movimiento-fila')).toHaveCount(2)

  expect((await corregir(300_000, 0)).status()).toBe(201)
  const baja = await page.request.post(`/api/clientes/${id}/baja`, { headers: { Origin: ORIGEN } })
  expect(baja.ok(), await baja.text()).toBe(true)
  await page.reload()
  await expect(dato(page)).toContainText('No tenía')
  await expect(page.getByTestId('corregir-deuda-inicial')).toHaveCount(0)
})
