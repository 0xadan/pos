// RN-23.3 (auditoría M18, ADR 0084) @PC-3: dos transferencias iguales ya facturadas; Facturas pendientes pide elegir cuál es.
// La lista y la elección se simulan en el navegador: la regla se prueba en Go (pagos/servicio/transferencia_a_elegir_test.go).
import { expect, test, type Page } from '@playwright/test'
import { abrirEmparejada, PIN_E2E } from './ayudas'

// Rutas simuladas: un pago que espera y dos cobros candidatos. `elegido()` es lo último que mandó la pantalla.
async function simular(page: Page, pedirPin = false, dos = false): Promise<() => unknown> {
  let elegido: unknown = null
  await page.route('**/api/fiscal/pendientes', (r) =>
    r.fulfill({
      json: {
        alertas: elegido === null ? 1 : 0,
        comprobantes: [],
        omitidos: [],
        eventos:
          elegido === null
            ? [{ id: 5, evento: 'VentaFacturacionPedida', estado: 'PENDIENTE', motivo: 'ELEGIR_TRANSFERENCIA', codigo: null, venta_id: 40, pago_id: null, intentos: 0, creado: '2026-12-22T15:00:00.000Z', alerta: true }]
            : [],
      },
    }),
  )
  const candidato = (id: number, minuto: string, estado: string) => ({
    id, operacion_id: `600${id}`, fecha_pago: `2026-12-22T15:${minuto}:00.000Z`, estado: 'AFacturar', comprobante: { estado },
  })
  await page.route('**/api/transferencias-a-elegir', (r) =>
    r.fulfill({
      json: {
        transferencias:
          elegido === null
            ? [{ pago_id: 9, venta_id: 40, numero_ticket: 41, cliente: '', cuenta_nombre: 'Mercado Pago', monto_centavos: 350_000, creado: '2026-12-22T15:02:00.000Z', candidatos: [candidato(1, '00', 'Facturado'), candidato(2, '01', 'Descartado')] }, ...(dos ? [{ pago_id: 10, venta_id: 43, numero_ticket: 42, cliente: '', cuenta_nombre: 'Mercado Pago', monto_centavos: 350_000, creado: '2026-12-22T15:02:00.000Z', candidatos: [candidato(1, '00', 'Facturado'), candidato(2, '01', 'Descartado')] }] : [])]
            : [],
      },
    }),
  )
  await page.route('**/api/transferencias-a-elegir/9', (r) => {
    const cuerpo = r.request().postDataJSON() as { pin?: string }
    // Como el backend: sin PIN y sin el Dueño verificado contesta pin_requerido.
    if (pedirPin && !cuerpo.pin) return r.fulfill({ status: 403, json: { error: { codigo: 'pin_requerido', mensaje: 'Ingresá el PIN del Dueño para elegir a qué cobro corresponde.' } } })
    elegido = cuerpo
    return r.fulfill({ json: { ok: true } })
  })

  return () => elegido
}

test('RN-23.3 elegir a qué transferencia corresponde un cobro', async ({ page }) => {
  const elegido = await simular(page)
  await abrirEmparejada(page, { verificado: true })
  await page.goto('/#/facturacion-pendiente')
  const tarjeta = page.getByTestId('a-elegir-9')
  await expect(tarjeta).toContainText('Ticket 41: ¿cuál es su cobro?')
  await expect(tarjeta).toContainText('Su factura se descartó: no se hace otra')
  const confirmar = tarjeta.getByRole('button', { name: 'Confirmar' })
  await expect(confirmar).toBeDisabled() // nada elegido de antemano
  await page.screenshot({ path: process.env.CAPTURA_ELEGIR ?? 'test-results/elegir-transferencia.png' })
  await tarjeta.getByRole('radio', { name: /Operación 6001/ }).check()
  await expect(tarjeta.getByLabel('PIN del Dueño')).toHaveCount(0)
  await confirmar.click()
  await expect(page.getByText('Quedó anotado qué cobro es.')).toBeVisible()
  await expect(tarjeta).toHaveCount(0)
  expect(elegido()).toEqual({ cobro_id: 1, pin: '' }) // el Dueño ya verificado no escribe el PIN (ADR 0133)
})

// RN-21 (auditoría 2026-12-26, B-024 y F-018; ADR 0084 enmendado): elegir es solo del Dueño, con su PIN en la misma
// tarjeta. Sin el Dueño verificado, el campo aparece al marcar una opción y sin PIN no sale ningún pedido.
test('B-024: el Dueño sin verificar elige con su PIN en la misma tarjeta', async ({ page }) => {
  const elegido = await simular(page, true)
  await abrirEmparejada(page) // como al prender la PC: el Dueño sin verificar
  await page.goto('/#/facturacion-pendiente')
  const tarjeta = page.getByTestId('a-elegir-9')
  await expect(tarjeta.getByLabel('PIN del Dueño')).toHaveCount(0)
  await tarjeta.getByRole('radio', { name: /Ninguna de estas/ }).check()
  const pin = tarjeta.getByLabel('PIN del Dueño')
  await expect(pin).toBeVisible()
  await tarjeta.getByRole('button', { name: 'Confirmar' }).click()
  await expect(tarjeta).toContainText('Escribí el PIN del Dueño.')
  expect(elegido()).toBeNull()
  await pin.fill(PIN_E2E)
  await tarjeta.getByRole('button', { name: 'Confirmar' }).click()
  await expect(page.getByText('Este cobro se factura aparte.')).toBeVisible()
  expect(elegido()).toEqual({ ninguna: true, pin: PIN_E2E })
})

// F-018: operando un Cajero la tarjeta se ve, pero no ofrece elegir y dice quién lo hace.
test('F-018: con un Cajero la tarjeta no ofrece elegir y dice que lo hace el Dueño', async ({ page }) => {
  const elegido = await simular(page)
  await abrirEmparejada(page)
  await page.route((u) => u.pathname === '/api/operador', (r) =>
    r.request().method() === 'GET'
      ? r.fulfill({ json: { operador: { usuario_id: 2, nombre: 'Ana', rol: 'CAJERO', dueno_verificado: false } } })
      : r.fallback(),
  )
  await page.reload()
  await expect(page.getByTestId('indicador-operador')).toContainText('Ana')
  await page.goto('/#/facturacion-pendiente')
  const tarjeta = page.getByTestId('a-elegir-9')
  await expect(tarjeta).toContainText('Ticket 41: ¿cuál es su cobro?')
  await expect(page.getByTestId('elige-dueno-9')).toHaveText('Elegir cuál es lo hace el Dueño.')
  await expect(tarjeta.getByRole('button', { name: 'Confirmar' })).toHaveCount(0)
  await expect(tarjeta.getByRole('radio', { name: /Operación 6001/ })).toBeDisabled()
  await expect(tarjeta.getByLabel('PIN del Dueño')).toHaveCount(0)
  expect(elegido()).toBeNull()
})

// Revisor de seguridad (B-024): el PIN se escribe en una sola tarjeta. Al marcar una opción en otra, no pasa escrito.
test('B-024: el PIN escrito en una tarjeta no aparece en la otra', async ({ page }) => {
  const elegido = await simular(page, true, true)
  await abrirEmparejada(page)
  await page.goto('/#/facturacion-pendiente')
  const a = page.getByTestId('a-elegir-9')
  const b = page.getByTestId('a-elegir-10')
  await a.getByRole('radio', { name: /Ninguna de estas/ }).check()
  await a.getByLabel('PIN del Dueño').fill(PIN_E2E)
  await b.getByRole('radio', { name: /Ninguna de estas/ }).check()
  await expect(a.getByLabel('PIN del Dueño')).toHaveCount(0)
  await expect(b.getByLabel('PIN del Dueño')).toHaveValue('')
  // Confirmar la primera sin volver a escribirlo no manda nada: pide el PIN ahí.
  await a.getByRole('button', { name: 'Confirmar' }).click()
  await expect(a).toContainText('Escribí el PIN del Dueño.')
  await expect(b.getByLabel('PIN del Dueño')).toHaveCount(0)
  expect(elegido()).toBeNull()
})
