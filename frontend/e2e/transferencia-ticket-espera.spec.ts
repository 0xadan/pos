// RF-08 RF-80 RN-23 RN-15 (ADR 0113, T-NUE-103): entra una transferencia que coincide con un ticket en espera. La caja
// avisa sin frenar el escaneo y deja retomarlo; en «Cobros recibidos» se ve el motivo y el ticket. Backend real con
// POS_MP=falso: el token «-recibidos-<n>» trae un cobro de $3.500 fechado un minuto antes de la consulta, por eso el
// ticket se arma y se espera antes de conectar el token.
import { expect, test, type Page } from '@playwright/test'
import {
  ORIGEN,
  PIN_E2E,
  TITULO_COBRO,
  abrirEmparejada,
  asegurarProducto,
  asegurarTurnoAbierto,
  cuentaElegida,
  elegirCuenta,
  escanearConLector,
  esperarConectada,
  limpiarTicketSiExiste,
} from './ayudas'
import { actualizarCobros, borrarCuentaMP, crearCuentaMPConCobros } from './ayudas-conciliacion'
import { crearCuentaMedios, guardarFlagsMedios, limpiarMedios } from './ayudas-medios'

const EAN_JUSTO = '7798001023060'
const EAN_OTRO = '7798001023077'

const capturar = async (page: Page, nombre: string): Promise<void> => {
  if (process.env.POS_CAPTURAS) await page.screenshot({ path: `${process.env.POS_CAPTURAS}/${nombre}.png` })
}

async function descartarEspera(page: Page): Promise<void> {
  const { tickets } = (await (await page.request.get('/api/caja/espera')).json()) as { tickets: Array<{ id: number }> }
  for (const t of tickets) {
    await page.request.post(`/api/ventas/${t.id}/descartar`, { headers: { Origin: ORIGEN }, data: { motivo: 'otro' } })
  }
}

// RF-08 RF-80 CP-86 (propuesta 0128): dos tickets iguales dejados en espera desde la búsqueda (F3 y botón) y una sola
// transferencia. La cuenta empieza a ver los cobros recién después, para que el cobro falso sea posterior a los tickets.
// Va primera: la otra deja su cobro de $3.500 a revisar y el ticket vaciado conserva su hora.
test('atenderAOtro: de la espera de la transferencia al ticket en espera, y del aviso a confirmarla', async ({ page }) => {
  test.setTimeout(240_000)
  await abrirEmparejada(page)
  await asegurarTurnoAbierto(page)
  await limpiarTicketSiExiste(page)
  await descartarEspera(page)
  await guardarFlagsMedios(page, { mp_integracion_enabled: true })
  await asegurarProducto(page, { nombre: 'Dulce en espera e2e', precioCentavos: 350_000, codigos: [{ codigo: EAN_JUSTO }] })
  await asegurarProducto(page, { nombre: 'Galleta suelta e2e', precioCentavos: 90_000, codigos: [{ codigo: EAN_OTRO }] })
  const uid = Date.now()
  const ids: number[] = []
  const verCobros = async (cuenta: number, ver_cobros: boolean): Promise<void> => {
    const r = await page.request.put(`/api/cuentas-cobro/${cuenta}/cobros`, { headers: { Origin: ORIGEN }, data: { ver_cobros, sonido_cobros: false, pin: PIN_E2E } })
    expect(r.status(), await r.text()).toBe(200)
  }
  const espera = page.getByTestId('esperando-transferencia')
  const enEspera = async (): Promise<number> => ((await (await page.request.get('/api/caja/espera')).json()) as { cantidad: number }).cantidad
  try {
    const id = await crearCuentaMedios(page, { nombre: `Transf atender ${uid}`, medio: 'TRANSFERENCIA', alias: 'elmolino.mp', token: `TEST-transf-nada-${uid}-recibidos-5` })
    ids.push(id)
    // Otra cuenta con «Ver cobros» y sin cobros: la primera espera es ahí y la plata entra en la otra. Su token es de otro
    // usuario de Mercado Pago; ahí la transferencia simulada aparece recién a los 10 s.
    const sinCobros = await crearCuentaMedios(page, { nombre: `Transf vacía ${uid}`, medio: 'TRANSFERENCIA', alias: 'elmolino.mp', token: `TEST-usuario-${uid}-vacia` })
    ids.push(sinCobros)
    await verCobros(sinCobros, true)
    await verCobros(id, false)
    await page.reload()
    await esperarConectada(page)
    await expect(page.getByTestId('resumen-turno')).toBeAttached()
    await expect(page.locator('#campo-codigo')).toBeFocused()
    for (const n of [1, 2]) {
      await escanearConLector(page, EAN_JUSTO)
      await expect(page.getByTestId('ticket-total')).toHaveText('$3.500')
      await page.getByTestId('boton-cobrar').click()
      const dialogo = page.getByRole('dialog', { name: TITULO_COBRO })
      await dialogo.getByTestId('medio-transferencia').click()
      await elegirCuenta(dialogo.getByTestId('cobro-transferencia'), n === 1 ? sinCobros : id)
      await page.getByTestId('boton-confirmar-cobro').click()
      await expect(espera.getByTestId('estado-espera-titulo')).toHaveText('Todavía no llegó')
      const atender = espera.getByTestId('transf-atender-otro')
      await expect(atender).toHaveText(/Atender a otro mientras llega\s*F3/)
      await expect(atender.locator('kbd')).toBeVisible()
      await capturar(page, `1-espera-${n}`)
      // RN-15: una lectura del lector no toca nada mientras se espera.
      if (n === 1) {
        await escanearConLector(page, EAN_OTRO)
        await expect(espera).toBeVisible()
        await page.keyboard.press('F3')
      } else await atender.click()
      await expect(espera).toHaveCount(0)
      await expect(page.getByTestId('aviso-caja-info')).toHaveText(
        n === 1 ? /Ticket en espera\.\s*Te avisamos cuando llegue la transferencia\./ : /Ticket en espera\.\s*Cuando te muestre la transferencia, retomalo con Q\./,
      )
      await expect(page.getByTestId('ticket-total')).toHaveText('$0')
      await expect(page.locator('#campo-codigo')).toBeFocused()
      // Ya se puede escanear: el cartel de la lectura ignorada no queda sobre la caja vacía.
      await expect(page.getByTestId('aviso-lector')).toHaveCount(0, { timeout: 500 })
      expect(await enEspera()).toBe(n)
      await capturar(page, `2-en-espera-${n}`)
    }
    await escanearConLector(page, EAN_OTRO)
    await expect(page.getByTestId('ticket-total')).toHaveText('$900')
    await expect(page.getByTestId('aviso-caja-info')).toHaveCount(0)

    await page.waitForTimeout(65_000)
    await verCobros(id, true)
    await actualizarCobros(page)
    const aviso = page.getByTestId('aviso-ticket-transferencia').filter({ hasText: '$3.500' }).first()
    const cobrar = aviso.getByTestId('aviso-ticket-retomar')
    await expect(cobrar).toHaveCount(2, { timeout: 20_000 })
    await expect(cobrar.first()).toHaveText(/^\s*Dejar este en espera y cobrar el de las \d{2}:\d{2} · \$3\.500\s*$/)
    await expect(page.locator('#campo-codigo')).toBeFocused()
    await capturar(page, '5-aviso-varios')

    await cobrar.first().click()
    // Retomado, con la transferencia encontrada y marcada; no se cobra sin confirmar.
    await expect(espera.getByTestId('transf-tarjeta')).toHaveCount(1, { timeout: 15_000 })
    await expect(espera.getByTestId('transf-tarjeta')).toHaveAttribute('aria-checked', 'true')
    await expect(espera.getByTestId('transf-atender-otro')).toHaveCount(0)
    await capturar(page, '6-encontrada')
    await page.keyboard.press('F3') // ya apareció: no hace nada
    await expect(espera).toBeVisible()
    expect(await enEspera()).toBe(2)
    await page.keyboard.press('Enter')
    await expect(espera).toHaveCount(0)
    await expect(page.getByTestId('aviso-ultima-venta')).toContainText('$3.500')
    await expect(page.getByTestId('aviso-ticket-transferencia')).toHaveCount(0)
    expect(await enEspera()).toBe(2) // el otro de $3.500 y el de $900
  } finally {
    await limpiarMedios(page, ids)
    await limpiarTicketSiExiste(page)
    await descartarEspera(page)
    await guardarFlagsMedios(page, { mp_integracion_enabled: false })
  }
})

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
  // Primero la otra: es la que el cobro propone sola, y la plata entra en la segunda.
  const otra = await crearCuentaMPConCobros(page, `MP Otra ${uid}`, `TEST-usuario-${uid}1-vacia`)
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
    await expect(retomar).toHaveText(/^\s*Dejar este en espera y cobrar\s*$/)
    await capturar(page, '4-aviso-otro-abierto')
    await page.keyboard.press('F3')
    await expect(page.getByTestId('ticket-total')).toHaveText('$0')
    await expect(retomar).toHaveText(/^\s*Retomar y cobrar\s*$/)
    await capturar(page, '3-aviso')
    await retomar.click()
    // Propuesta 0128: esta caja no busca transferencias sola (integración apagada): abre el cobro de siempre, en
    // Transferencia y con la cuenta donde entró la plata.
    const cobro = page.getByRole('dialog', { name: TITULO_COBRO })
    await expect(cobro.getByTestId('cobro-transferencia')).toBeVisible()
    expect(await cuentaElegida(cobro.getByTestId('cobro-transferencia'))).toBe(String(id))
    await page.keyboard.press('Escape')
    await expect(cobro).toHaveCount(0)
    await expect(page.getByTestId('ticket-total')).toHaveText('$3.500')
    await expect(page.getByTestId('indicador-espera')).toBeVisible()
    await expect(page.getByTestId('aviso-ticket-transferencia')).toHaveCount(0)
    // Sin el aviso, el cobro propone la primera de la lista (la otra, o una que dejó otra spec) y no la de la transferencia.
    await page.getByTestId('boton-cobrar').click()
    await cobro.getByTestId('medio-transferencia').click()
    await expect.poll(() => cuentaElegida(cobro.getByTestId('cobro-transferencia'))).toMatch(/^\d+$/)
    expect(await cuentaElegida(cobro.getByTestId('cobro-transferencia'))).not.toBe(String(id))
    await page.keyboard.press('Escape')
    await expect(cobro).toHaveCount(0)

    // RN-09: ahora la caja busca sola, pero al ticket le falta el DNI: abre el cobro en esa cuenta y dice por qué. El tope
    // no se puede bajar a $3.500, así que solo ese rechazo del backend va simulado.
    await page.keyboard.press('F3')
    await expect(page.getByTestId('ticket-total')).toHaveText('$0')
    await guardarFlagsMedios(page, { mp_integracion_enabled: true })
    await page.route('**/api/caja/ticket/cobro-transferencia', (r) =>
      r.fulfill({ status: 409, json: { error: { codigo: 'falta_receptor', mensaje: 'Falta el documento del cliente.' } } }),
    )
    // El aviso ya atendido no vuelve: se olvida ese cierre para usarlo otra vez.
    await page.evaluate(() => localStorage.removeItem('pos.cobros_avisos_cerrados'))
    await page.reload()
    await esperarConectada(page)
    await expect(retomar).toHaveText(/^\s*Retomar y cobrar\s*$/, { timeout: 20_000 })
    await retomar.click()
    // U-097: el aviso va una sola vez, debajo de Número.
    await expect(cobro.getByTestId('bloque-receptor').getByRole('alert')).toHaveText('Pedí DNI, CUIT o CUIL del cliente.')
    await expect(cobro.getByTestId('cobro-error')).toHaveCount(0)
    await capturar(page, '7-falta-dni')
    await cobro.getByRole('button', { name: 'Volver al cobro' }).click()
    await expect(cobro.getByTestId('cobro-transferencia')).toBeVisible()
    expect(await cuentaElegida(cobro.getByTestId('cobro-transferencia'))).toBe(String(id))
    await page.keyboard.press('Escape')
    await expect(cobro).toHaveCount(0)
    await expect(page.getByTestId('ticket-total')).toHaveText('$3.500')

    await page.goto('/#/cobros-recibidos')
    await page.getByTestId('filtro-cuenta-cobros').selectOption(String(id))
    const fila = page.getByTestId('fila-cobro-recibido').filter({ hasText: '$3.500' })
    await expect(fila.getByTestId('cobro-motivo-revisar')).toHaveText('Coincide con un ticket sin cobrar')
    await expect(fila.getByTestId('ticket-esperando').first()).toContainText(/Ticket [\d.]+ de las \d{2}:\d{2} · \$3\.500 · abierto en la caja/)
  } finally {
    await guardarFlagsMedios(page, { mp_integracion_enabled: false })
    await borrarCuentaMP(page, id)
    await borrarCuentaMP(page, otra)
    await page.goto('/#/')
    await limpiarTicketSiExiste(page)
    await descartarEspera(page)
  }
})
