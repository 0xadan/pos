// RF-08 RF-80 RN-23 RN-15 (ADR 0113, T-NUE-103): entra una transferencia que coincide con un ticket en espera. La caja
// avisa sin frenar el escaneo y deja retomarlo; en «Cobros recibidos» se ve el motivo y el ticket. Backend real con
// POS_MP=falso: el token «-recibidos-<n>» trae un cobro de $3.500 fechado un minuto antes de la consulta, por eso el
// ticket se arma y se espera antes de conectar el token.
import { expect, test } from '@playwright/test'
import {
  abrirEmparejada,
  asegurarProducto,
  asegurarTurnoAbierto,
  escanearConLector,
  esperarConectada,
  limpiarTicketSiExiste,
} from './ayudas'
import { actualizarCobros, borrarCuentaMP, crearCuentaMPConCobros } from './ayudas-conciliacion'

const EAN_JUSTO = '7798001023060'
const EAN_OTRO = '7798001023077'

test('ticketEnEspera: aviso de la transferencia, retomar y motivo en Cobros recibidos', async ({ page }) => {
  test.setTimeout(180_000)
  await abrirEmparejada(page)
  await asegurarTurnoAbierto(page)
  await limpiarTicketSiExiste(page)
  await asegurarProducto(page, { nombre: 'Dulce en espera e2e', precioCentavos: 350_000, codigos: [{ codigo: EAN_JUSTO }] })
  await asegurarProducto(page, { nombre: 'Galleta suelta e2e', precioCentavos: 90_000, codigos: [{ codigo: EAN_OTRO }] })
  await page.reload()
  await esperarConectada(page)
  // La conexión puede estar lista antes que el turno: sin turno cargado la lectura se ignora y el total queda en $0.
  await expect(page.getByTestId('resumen-turno')).toBeAttached()
  await expect(page.locator('#campo-codigo')).toBeFocused()

  await escanearConLector(page, EAN_JUSTO)
  await expect(page.getByTestId('ticket-total')).toHaveText('$3.500')
  await page.keyboard.press('F3')
  await expect(page.getByTestId('indicador-espera')).toBeVisible()
  await escanearConLector(page, EAN_OTRO)
  await expect(page.getByTestId('ticket-total')).toHaveText('$900')

  await page.waitForTimeout(65_000)
  const uid = Date.now()
  const id = await crearCuentaMPConCobros(page, `MP Espera ${uid}`, `TEST-usuario-${uid}-recibidos-9`)
  try {
    await actualizarCobros(page)
    const aviso = page.getByTestId('aviso-ticket-transferencia').filter({ hasText: '$3.500' }).first()
    await expect(aviso).toContainText(/Llegaron \$3\.500 por transferencia\.\s*Coincide con .*de las \d{2}:\d{2}/, { timeout: 20_000 })
    // RN-15: el aviso no roba el foco ni corta el escaneo.
    await expect(page.locator('#campo-codigo')).toBeFocused()
    // Recargar no lo pierde: el aviso por /ws sale una sola vez y la caja lo rearma al leer la lista.
    await page.reload()
    await esperarConectada(page)
    await expect(page.getByTestId('ticket-total')).toHaveText('$900')
    await expect(aviso).toContainText('Llegaron $3.500 por transferencia.', { timeout: 20_000 })
    const retomar = aviso.getByTestId('aviso-ticket-retomar').first()
    await expect(retomar).toContainText('Dejar este en espera y retomar')
    await retomar.click()
    await expect(page.getByTestId('ticket-total')).toHaveText('$3.500')
    await expect(page.getByTestId('indicador-espera')).toBeVisible()
    await expect(page.getByTestId('aviso-ticket-transferencia')).toHaveCount(0)

    await page.goto('/#/cobros-recibidos')
    await page.getByTestId('filtro-cuenta-cobros').selectOption(String(id))
    const fila = page.getByTestId('fila-cobro-recibido').filter({ hasText: '$3.500' })
    await expect(fila.getByTestId('cobro-motivo-revisar')).toHaveText('Coincide con un ticket sin cobrar')
    await expect(fila.getByTestId('ticket-esperando').first()).toContainText(/Ticket [\d.]+ de las \d{2}:\d{2} · \$3\.500 · abierto en la caja/)
  } finally {
    await borrarCuentaMP(page, id)
    await page.goto('/#/')
    await limpiarTicketSiExiste(page)
    const r = await page.request.get('/api/caja/espera')
    const { tickets } = (await r.json()) as { tickets: Array<{ id: number }> }
    for (const t of tickets) {
      await page.request.post(`/api/ventas/${t.id}/descartar`, { headers: { Origin: new URL(page.url()).origin }, data: { motivo: 'otro' } })
    }
  }
})
