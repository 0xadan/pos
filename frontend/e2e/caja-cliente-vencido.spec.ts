// T-PC4-07, tanda 2: aviso de saldo vencido en la banda del cliente de la caja (dibujo CajaClienteVencido).
// HU-07 @PC-4 «Aviso al asignar con W», CP-63, RF-86. Solo se parcha GET /api/clientes/{id} (vencido); el saldo y el
// límite son los reales del backend de e2e.
import { expect, test, type Page } from '@playwright/test'
import { ORIGEN, abrirEmparejada, asegurarCocaCola, asegurarTurnoAbierto, contarTonosError, escanearConLector, EAN_COCA, limpiarTicketSiExiste, tonosError, teclearHumano } from './ayudas'
import { abrirCobroFiado } from './ayudas-fiado'

const SUF = Date.now().toString(36).slice(-5)
const con = (data: unknown) => ({ headers: { Origin: ORIGEN }, data })

async function crearCliente(page: Page, nombre: string, limite: number, saldo: number): Promise<number> {
  const r = await page.request.post('/api/clientes', con({ nombre, telefono: null, doc_nro: null, limite_centavos: limite, saldo_inicial_centavos: saldo }))
  expect(r.status(), await r.text()).toBe(201)
  return ((await r.json()) as { cliente: { id: number } }).cliente.id
}

async function parchar(page: Page, id: number, vencido: number): Promise<void> {
  await page.route(new RegExp(`/api/clientes/${id}$`), async (r) => {
    const res = await r.fetch()
    const cuerpo = (await res.json()) as { cliente: Record<string, unknown> }
    const saldo = cuerpo.cliente.saldo_centavos as number
    cuerpo.cliente.antiguedad = {
      tramo_0_30_centavos: saldo - vencido,
      tramo_31_60_centavos: vencido,
      tramo_mas_60_centavos: 0,
      vencido_centavos: vencido,
      dias_deuda_mas_vieja: 40,
      deuda_mas_vieja_desde: '2026-11-01T12:00:00.000Z',
    }
    await r.fulfill({ response: res, json: cuerpo })
  })
}

async function preparar(page: Page): Promise<void> {
  await contarTonosError(page)
  await abrirEmparejada(page)
  await asegurarTurnoAbierto(page)
  await asegurarCocaCola(page)
  await limpiarTicketSiExiste(page)
  await page.request.post('/api/caja/ticket/cliente', con({ cliente_id: null }))
  await page.reload()
  await expect(page.getByTestId('resumen-turno')).toBeVisible()
}

async function asignarConW(page: Page, nombre: string): Promise<void> {
  await page.keyboard.press('w')
  const modal = page.getByRole('dialog', { name: 'Cliente de la venta' })
  await teclearHumano(modal.getByLabel('Buscar cliente'), nombre)
  await expect(modal.getByTestId('cliente-opcion').filter({ hasText: nombre }).first()).toBeVisible()
  await page.keyboard.press('Enter')
  await expect(modal).toHaveCount(0)
}

async function limpiar(page: Page): Promise<void> {
  await limpiarTicketSiExiste(page)
  await page.request.post('/api/caja/ticket/cliente', con({ cliente_id: null }))
}

test.describe('aviso de vencido en la caja (T-PC4-07, tanda 2)', () => {
  // HU-07 @PC-4 «Aviso al asignar con W», CP-63 (dibujo CajaClienteVencido) + caso 1 del plan
  test('CajaClienteVencido: con W la banda muestra «Debe $6.000» y «! Tiene $3.000 vencidos»', async ({ page }) => {
    await page.setViewportSize({ width: 1366, height: 768 })
    await preparar(page)
    const nombre = `Cliente Aviso ${SUF}`
    const id = await crearCliente(page, nombre, 2_000_000, 600_000)
    await parchar(page, id, 300_000)
    await asignarConW(page, nombre)
    const banda = page.getByTestId('cliente-ticket')
    await expect(banda.getByTestId('aviso-deuda-cliente')).toHaveText('Debe $6.000')
    await expect(banda.getByTestId('aviso-deuda-cliente')).toHaveAttribute('data-estado-deuda', 'dentro_limite')
    await expect(banda.getByTestId('aviso-vencido-cliente')).toHaveText('! Tiene $3.000 vencidos')
    expect(await tonosError(page)).toBe(0)
    const dir = `${process.env.TMPDIR ?? '/tmp'}/capturas`
    await page.screenshot({ path: `${dir}/CajaClienteVencido-r1.png` })
    await limpiar(page)
  })

  // Casos 2 y 3 del plan, CP-63
  test('fiado: bajo el límite no pide PIN ni suena; sobre el límite pide PIN', async ({ page }) => {
    await preparar(page)
    const nombre = `Fiado Venc ${SUF}`
    const id = await crearCliente(page, nombre, 2_000_000, 600_000)
    await parchar(page, id, 300_000)
    await escanearConLector(page, EAN_COCA)
    await expect(page.getByTestId('ticket-item')).toHaveCount(1)
    const dlg = await abrirCobroFiado(page, nombre)
    await expect(page.getByTestId('aviso-vencido-cliente')).toBeVisible()
    await dlg.getByTestId('boton-confirmar-cobro').click()
    await expect(dlg.getByTestId('cobro-pin')).toHaveCount(0)
    await expect(dlg).toHaveCount(0)
    expect(await tonosError(page)).toBe(0)
    await limpiar(page)
  })

  test('fiado sobre el límite con vencido pide PIN del Dueño', async ({ page }) => {
    await preparar(page)
    const nombre = `Fiado Limite ${SUF}`
    const id = await crearCliente(page, nombre, 1_000_000, 900_000)
    await parchar(page, id, 300_000)
    await escanearConLector(page, EAN_COCA)
    const dlg = await abrirCobroFiado(page, nombre)
    await dlg.getByTestId('boton-confirmar-cobro').click()
    await expect(dlg.getByTestId('cobro-pin')).toBeVisible()
    await expect(page.getByTestId('aviso-vencido-cliente')).toBeVisible()
    await page.keyboard.press('Escape')
    await limpiar(page)
  })

  // Caso 4 del plan
  test('la insignia sigue después de F3 y Q', async ({ page }) => {
    await preparar(page)
    const nombre = `Espera Venc ${SUF}`
    const id = await crearCliente(page, nombre, 2_000_000, 600_000)
    await parchar(page, id, 300_000)
    await asignarConW(page, nombre)
    await escanearConLector(page, EAN_COCA)
    await page.keyboard.press('F3')
    await expect(page.getByTestId('cliente-ticket')).toHaveCount(0)
    await page.keyboard.press('q')
    const modalQ = page.getByRole('dialog', { name: 'Tickets en espera' })
    await expect(modalQ).toBeVisible()
    await page.keyboard.press('Enter')
    await expect(modalQ).toHaveCount(0)
    await expect(page.getByTestId('aviso-vencido-cliente')).toHaveText('! Tiene $3.000 vencidos')
    await limpiar(page)
  })

  // Caso 5 del plan
  test('un cliente sin vencido no muestra el aviso', async ({ page }) => {
    await preparar(page)
    const nombre = `Sin Venc ${SUF}`
    const id = await crearCliente(page, nombre, 2_000_000, 600_000)
    await parchar(page, id, 0)
    await asignarConW(page, nombre)
    await expect(page.getByTestId('aviso-deuda-cliente')).toHaveText('Debe $6.000')
    await expect(page.getByTestId('aviso-vencido-cliente')).toHaveCount(0)
    await limpiar(page)
  })
})
