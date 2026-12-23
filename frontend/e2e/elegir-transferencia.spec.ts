// RN-23.3 (auditoría M18, ADR 0084) @PC-3: dos transferencias iguales ya facturadas; Facturas pendientes pide elegir cuál es.
// La lista y la elección se simulan en el navegador: la regla se prueba en Go (pagos/servicio/transferencia_a_elegir_test.go).
import { expect, test } from '@playwright/test'
import { abrirEmparejada } from './ayudas'

test('RN-23.3 elegir a qué transferencia corresponde un cobro', async ({ page }) => {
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
            ? [{ pago_id: 9, venta_id: 40, numero_ticket: 41, cliente: '', cuenta_nombre: 'Mercado Pago', monto_centavos: 350_000, creado: '2026-12-22T15:02:00.000Z', candidatos: [candidato(1, '00', 'Facturado'), candidato(2, '01', 'Descartado')] }]
            : [],
      },
    }),
  )
  await page.route('**/api/transferencias-a-elegir/9', (r) => {
    elegido = r.request().postDataJSON()
    return r.fulfill({ json: { ok: true } })
  })

  await abrirEmparejada(page)
  await page.goto('/#/facturacion-pendiente')
  await page.getByRole('button', { name: /^Avisos/ }).or(page.getByRole('tab', { name: /^Avisos/ })).first().click()
  const tarjeta = page.getByTestId('a-elegir-9')
  await expect(tarjeta).toContainText('Ticket 41: ¿cuál es su transferencia?')
  await expect(tarjeta).toContainText('su factura se descartó: no se hace otra')
  const confirmar = tarjeta.getByRole('button', { name: 'Confirmar' })
  await expect(confirmar).toBeDisabled() // nada elegido de antemano
  await page.screenshot({ path: process.env.CAPTURA_ELEGIR ?? 'test-results/elegir-transferencia.png' })
  await tarjeta.getByRole('radio', { name: /Operación 6001/ }).check()
  await confirmar.click()
  await expect(page.getByText('Quedó anotado a qué transferencia corresponde.')).toBeVisible()
  await expect(tarjeta).toHaveCount(0)
  expect(elegido).toEqual({ cobro_id: 1 })
})
