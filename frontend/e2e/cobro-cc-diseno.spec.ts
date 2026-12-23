// T-DIS-05 Tanda 6: el cobro de cuenta (Alt+W) como el lienzo (CobroCuenta). RF-21, RF-44, RN-15, ADR 0028, @PC-1.
// Contrato de pantalla que asume la spec (ModalCobroCC.svelte sobre MarcoCobro):
//   - Diálogo de 900 × 620 px a 1366 × 768; ✕ del marco (marco-cobro-cerrar) vuelve a la caja.
//   - Tarjeta del cliente (cc-cliente-tarjeta) con iniciales, nombre, «Debe $…» (cc-cliente-debe) y «Cambiar», que abre
//     el buscador (campo «Buscar cliente» y una fila por deudor: cc-deudor-{id}); no hay `<select>` de cliente ni la
//     fila «Saldo pendiente».
//   - «Paga ahora»: monto con formato («$1.234,50»), 72 px de alto y letra de 40 px, con el foco.
//   - «Con»: chips Efectivo / Transferencia / QR / Tarjeta (radiogroup cc-medio, radios cc-medio-{MEDIO}).
//   - Línea de saldo: «✓ Queda al día.» o «Queda debiendo $…».
//   - Teclado numérico de 12 teclas (cc-teclado); tocarlo no saca el foco del campo.
//   - «Efectivo recibido» y el vuelto (cobro-cc-vuelto) se conservan en efectivo; «Nota (opcional)» va en el pie, sin
//     scroll.
//   - Pie: botón verde cobro-cc-confirmar «$X ✓» (nombre «Cobrar $X», cobro-cc-total) con <kbd>Enter</kbd> oculto sin Alt.
//   - Controles visibles ≥ 44 px.
import { expect, test, type Locator, type Page } from '@playwright/test'
import { ORIGEN, abrirEmparejada, asegurarProducto, asegurarTurnoAbierto, contarTonosError, escanearConLector, tonosError, limpiarTicketSiExiste, LABEL_PAGA_AHORA, LABEL_RECIBIDO_CC, TESTID_COBRAR_CC, TITULO_COBRO_CC, elegirClienteCC, elegirMedioCC } from './ayudas'

test.use({ actionTimeout: 15_000 })
const con = (data: object) => ({ headers: { Origin: ORIGEN }, data })

async function clienteConDeuda(page: Page, nombre: string, unidades = 1): Promise<number> {
  const total = 123_450 * unidades
  await asegurarProducto(page, { nombre: 'Fiado diseño CC', precioCentavos: 123_450, codigos: [{ codigo: '7798012345001' }] })
  const alta = await page.request.post('/api/clientes', con({ nombre, limite_centavos: 2_000_000_000 }))
  expect(alta.status(), await alta.text()).toBe(201)
  const id = ((await alta.json()) as { cliente: { id: number } }).cliente.id
  await limpiarTicketSiExiste(page)
  for (let i = 0; i < unidades; i++) await escanearConLector(page, '7798012345001')
  expect((await page.request.post('/api/caja/ticket/cliente', con({ cliente_id: id }))).status()).toBe(200)
  const f = await page.request.post('/api/caja/ticket/cobrar', con({ pagos: [{ medio: 'FIADO', monto_centavos: total }], imprimir: false }))
  expect(f.status(), await f.text()).toBe(200)
  return id
}

async function abrir(page: Page, vista: { width: number; height: number }): Promise<{ d: Locator; id: number }> {
  await page.setViewportSize(vista)
  await contarTonosError(page)
  await abrirEmparejada(page)
  await asegurarTurnoAbierto(page)
  await limpiarTicketSiExiste(page)
  const id = await clienteConDeuda(page, `Diseño CC ${Date.now()}`)
  await page.reload()
  await expect(page.getByTestId('resumen-turno')).toBeVisible()
  await page.keyboard.press('Alt+w')
  const d = page.getByRole('dialog', { name: TITULO_COBRO_CC })
  await expect(d).toBeVisible()
  await elegirClienteCC(d, id)
  return { d, id }
}

async function alto(loc: Locator): Promise<number> {
  return (await loc.boundingBox())!.height
}

for (const vista of [{ width: 1366, height: 768 }, { width: 1920, height: 1080 }]) {
  test(`cobro-cc-diseno ${vista.width}: como el lienzo (tarjeta, Paga ahora, Con, teclado, botón «$X ✓»)`, async ({ page }) => {
    const { d } = await abrir(page, vista)
    const caja = (await d.boundingBox())!
    if (vista.width === 1366) {
      // Lienzo 00f4 (CobroCuenta): el mismo marco de 1040×688 que el cobro, con la franja verde.
      expect(Math.abs(caja.width - 1040)).toBeLessThanOrEqual(2)
      expect(Math.abs(caja.height - 688)).toBeLessThanOrEqual(2)
      await expect(d.getByRole('complementary', { name: 'Cliente y medio de pago' }).getByTestId('cc-cliente-tarjeta')).toBeVisible()
    }
    expect(caja.y + caja.height).toBeLessThanOrEqual(vista.height)

    // Tarjeta del cliente con «Cambiar»; sin <select> de cliente ni fila «Saldo pendiente».
    const tarjeta = d.getByTestId('cc-cliente-tarjeta')
    await expect(tarjeta).toBeVisible()
    await expect(d.getByTestId('cc-cliente-debe')).toHaveText('Debe $1.234,50')
    await expect(tarjeta.getByRole('button', { name: 'Cambiar', exact: true })).toBeVisible()
    await expect(d.locator('select#cc-cliente')).toHaveCount(0)
    await expect(d.getByText(/Saldo pendiente/)).toHaveCount(0)

    // «Paga ahora» con formato y el foco.
    const monto = d.getByLabel(LABEL_PAGA_AHORA)
    await expect(monto).toHaveValue('$1.234,50')
    await expect(monto).toBeFocused()
    expect(await alto(monto)).toBeGreaterThanOrEqual(56)
    expect(await monto.evaluate((e) => parseFloat(getComputedStyle(e).fontSize))).toBeGreaterThanOrEqual(40)

    // «Con»: chips, Efectivo elegido.
    const medios = d.getByTestId('cc-medio')
    await expect(medios).toHaveAttribute('role', 'radiogroup')
    await expect(d.getByTestId('cc-medio-EFECTIVO')).toHaveAttribute('aria-checked', 'true')
    await expect(d.getByText('✓ Queda al día.')).toBeVisible()

    // Teclado numérico de 12 teclas, ≥ 44 px.
    const teclas = d.getByTestId('cc-teclado').getByRole('button')
    await expect(teclas).toHaveCount(12)
    for (let i = 0; i < 12; i++) expect(await alto(teclas.nth(i))).toBeGreaterThanOrEqual(44)

    // Botón verde «$1.234,50 ✓».
    const boton = d.getByTestId(TESTID_COBRAR_CC)
    await expect(boton).toBeVisible()
    await expect(boton).toHaveAccessibleName('Cobrar $1.234,50')
    expect(await alto(boton)).toBeGreaterThanOrEqual(60)
    await expect(d.getByTestId('cobro-cc-total')).toHaveText('$1.234,50')
    await expect(boton).toHaveCSS('background-color', 'rgb(18, 63, 51)') // marca, como el lienzo 00f4

    // Nota visible sin scroll (en el pie) y controles ≥ 44 px.
    const nota = d.getByLabel('Nota (opcional)')
    const bn = (await nota.boundingBox())!
    expect(bn.y + bn.height).toBeLessThanOrEqual(caja.y + caja.height)
    for (const loc of [
      tarjeta.getByRole('button', { name: 'Cambiar', exact: true }),
      d.getByTestId('cc-medio-EFECTIVO'),
      d.getByTestId('cc-medio').getByRole('radio').last(),
      d.getByLabel(LABEL_RECIBIDO_CC),
      nota,
      d.getByTestId('marco-cobro-cerrar'),
    ]) {
      expect(await alto(loc)).toBeGreaterThanOrEqual(44)
    }
    await d.getByTestId('marco-cobro-cerrar').click()
    await expect(d).toHaveCount(0)
  })
}

test('cobro-cc-diseno: el teclado escribe en «Paga ahora» sin sacarle el foco y la línea de saldo acompaña', async ({ page }) => {
  const { d } = await abrir(page, { width: 1366, height: 768 })
  const monto = d.getByLabel(LABEL_PAGA_AHORA)
  const teclado = d.getByTestId('cc-teclado')
  for (let i = 0; i < 7; i++) await teclado.getByRole('button', { name: 'Retroceso' }).click()
  await expect(monto).toHaveValue('')
  for (const t of ['1', '00', '0']) await teclado.getByRole('button', { name: t, exact: true }).click()
  await expect(monto).toHaveValue('$1.000')
  await expect(monto).toBeFocused()
  await expect(d.getByText('Queda debiendo $234,50.')).toBeVisible()
  await expect(d.getByTestId('cobro-cc-total')).toHaveText('$1.000')
  // Escrito a mano también toma formato.
  await monto.fill('1234,5')
  await expect(monto).toHaveValue('$1.234,5')
  await expect(d.getByText('✓ Queda al día.')).toBeVisible()
  // Con un medio digital sin cuentas de cobro no hay chip; Efectivo siempre está.
  await expect(d.getByTestId('cc-medio-EFECTIVO')).toBeVisible()
})

test('cobro-cc-diseno: «Cambiar» abre el buscador, filtra y elige otro cliente', async ({ page }) => {
  await page.setViewportSize({ width: 1366, height: 768 })
  await contarTonosError(page)
  await abrirEmparejada(page)
  await asegurarTurnoAbierto(page)
  const sufijo = Date.now()
  const idA = await clienteConDeuda(page, `Ana Buscador ${sufijo}`, 1)
  const idB = await clienteConDeuda(page, `Beto Buscador ${sufijo}`, 2)
  await limpiarTicketSiExiste(page)
  await page.reload()
  await expect(page.getByTestId('resumen-turno')).toBeVisible()
  await page.keyboard.press('Alt+w')
  const d = page.getByRole('dialog', { name: TITULO_COBRO_CC })
  await expect(d).toBeVisible()
  await elegirClienteCC(d, idA)
  await expect(d.getByTestId('cc-cliente-tarjeta')).toContainText(`Ana Buscador ${sufijo}`)
  await expect(d.getByLabel(LABEL_PAGA_AHORA)).toHaveValue('$1.234,50')

  await d.getByRole('button', { name: 'Cambiar', exact: true }).click()
  const buscar = d.getByLabel('Buscar cliente')
  await expect(buscar).toBeFocused()
  await buscar.fill(`beto ${sufijo}`)
  await expect(d.getByTestId(`cc-deudor-${idA}`)).toHaveCount(0)
  const filaB = d.getByTestId(`cc-deudor-${idB}`)
  await expect(filaB).toContainText('$2.469')
  expect(await alto(filaB)).toBeGreaterThanOrEqual(44)
  // Enter elige el primero de la lista filtrada.
  await page.keyboard.press('Enter')
  await expect(d.getByLabel('Buscar cliente')).toHaveCount(0)
  await expect(d.getByTestId('cc-cliente-tarjeta')).toContainText(`Beto Buscador ${sufijo}`)
  await expect(d.getByTestId('cc-cliente-debe')).toHaveText('Debe $2.469')
  await expect(d.getByLabel(LABEL_PAGA_AHORA)).toHaveValue('$2.469')
  await expect(d.getByLabel(LABEL_PAGA_AHORA)).toBeFocused()
  await expect(d.getByTestId('cobro-cc-panel')).toHaveCount(0)
})

test('cobro-cc-diseno: atajos ocultos sin Alt, visibles con Alt y el cobro sigue por Enter', async ({ page }) => {
  const { d } = await abrir(page, { width: 1366, height: 768 })
  const kbd = d.getByTestId(TESTID_COBRAR_CC).locator('kbd')
  await expect(kbd).toBeHidden()
  await page.keyboard.down('Alt')
  await expect(kbd).toBeVisible()
  await page.keyboard.up('Alt')
  await expect(kbd).toBeHidden()
  await elegirMedioCC(d, 'EFECTIVO')
  // Efectivo recibido mayor que el monto: vuelto = 2.000 − 1.234,50 = 765,50.
  const recibido = d.getByLabel(LABEL_RECIBIDO_CC)
  await recibido.fill('2000')
  await expect(recibido).toHaveValue('$2.000')
  await expect(d.getByTestId('cobro-cc-vuelto')).toHaveText('$765,50')
  await page.keyboard.press('Enter')
  const res = d.getByTestId('cobro-cc-panel')
  await expect(res).toBeVisible()
  await expect(res).toContainText('Cobro registrado')
  await expect(res).toContainText('$1.234,50')
  await expect(d.getByTestId('cobro-cc-recuadro-pago')).toContainText('$1.234,50')
  await expect(d.getByTestId('cobro-cc-recuadro-vuelto')).toContainText('$765,50')
  await expect(d.getByTestId('cobro-cc-recuadro-debe-ahora')).toContainText('$0')
  await page.keyboard.press('Escape')
  await expect(d).toHaveCount(0)
})

test('cobro-cc-diseno: Esc con el buscador abierto cierra solo el buscador; el segundo Esc cierra el cobro', async ({ page }) => {
  // RN-15 / revisión F4: el Esc del buscador no se propaga al despacho global de la caja.
  const { d } = await abrir(page, { width: 1366, height: 768 })
  await d.getByRole('button', { name: 'Cambiar', exact: true }).click()
  const buscar = d.getByLabel('Buscar cliente')
  await expect(buscar).toBeFocused()
  await page.keyboard.press('Escape')
  await expect(d.getByLabel('Buscar cliente')).toHaveCount(0)
  await expect(d).toBeVisible()
  await expect(d.getByLabel(LABEL_PAGA_AHORA)).toBeFocused()
  await expect(d.getByTestId('cc-cliente-tarjeta')).toBeVisible()
  await page.keyboard.press('Escape')
  await expect(d).toHaveCount(0)
})

test('cobro-cc-diseno: una lectura en «Paga ahora» y en la nota no los ensucia ni cobra (RN-15, T-DIS-04 F4)', async ({ page }) => {
  const { d } = await abrir(page, { width: 1366, height: 768 })
  const cobros: string[] = []
  page.on('request', (r) => {
    if (r.method() === 'POST' && /cuenta-corriente|cobro-cc|\/cobros?$/.test(new URL(r.url()).pathname)) cobros.push(r.url())
  })
  // Sin cuenta con tarjeta en la semilla: los campos de tarjeta usan el mismo manejador que la nota (alEscribirTexto).
  for (const [id, valor] of [['#cc-monto', '$12'], ['#cc-nota', '12']] as const) {
    const campo = d.locator(id)
    await campo.fill('12')
    await expect(campo).toHaveValue(valor)
    await campo.focus()
    await page.waitForTimeout(150)
    const antes = await tonosError(page)
    await escanearConLector(page, '7790001000017')
    await expect.poll(() => tonosError(page), { message: id }).toBeGreaterThan(antes)
    await expect(campo, id).toHaveValue(valor)
  }
  await page.waitForTimeout(300)
  await expect(d).toBeVisible()
  expect(cobros).toEqual([])
})
