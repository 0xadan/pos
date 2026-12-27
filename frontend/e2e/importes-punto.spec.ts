// RN-15, RF-06, RF-28, RF-05, RF-01 (auditoría 2026-12-25, I1): el «.» del teclado principal separa miles y el del
// numérico es la coma decimal. Si por eso el importe queda en pocos pesos, un aviso corto lo dice sin bloquear.
import { expect, test, type Locator, type Page } from '@playwright/test'
import {
  BOTON_CREAR_PRODUCTO, EAN_COCA, LABEL_PRECIO, LABEL_RECIBIDO, MS_HUMANO, ORIGEN, PESTANAS_PESABLE,
  TITULO_COBRO, TITULO_PRODUCTO_NUEVO, abrirEmparejada, abrirMas, asegurarCocaCola, asegurarProducto, asegurarTurnoAbierto,
  dialogoCobroCC, elegirClienteCC, elegirMedio, escanearConLector, limpiarTicketSiExiste, teclearHumano,
} from './ayudas'

const PLU = 187
const PLU_GRAMOS = 188

async function cajaLista(page: Page): Promise<Locator> {
  await abrirEmparejada(page)
  await asegurarTurnoAbierto(page)
  await asegurarCocaCola(page)
  await limpiarTicketSiExiste(page)
  await page.reload()
  await expect(page.getByTestId('resumen-turno')).toBeVisible()
  const codigo = page.getByLabel('Código')
  await expect(codigo).toBeFocused()
  return codigo
}

/** «1.250» con el punto del teclado numérico (con Bloq Num: `key` «.» y `code` «NumpadDecimal»). */
async function teclearConNumerico(campo: Locator, texto: string): Promise<void> {
  for (const c of texto) await campo.press(c === '.' ? 'Shift+NumpadDecimal' : c, { delay: MS_HUMANO })
}

const aviso = (d: Locator): Locator => d.getByTestId('aviso-punto-decimal')

/** Con el punto principal son miles; con el numérico, decimales y aviso, que se va al corregir. */
async function probarCampo(d: Locator, campo: Locator, signo = ''): Promise<void> {
  await campo.fill('')
  await teclearHumano(campo, '1.250')
  await expect(campo).toHaveValue(`${signo}1.250`)
  await expect(aviso(d)).toHaveCount(0)
  await campo.fill('')
  await teclearConNumerico(campo, '1.25')
  await expect(campo).toHaveValue(`${signo}1,25`)
  await expect(aviso(d)).toHaveCount(0)
  await campo.press('0', { delay: MS_HUMANO })
  await expect(campo).toHaveValue(`${signo}1,25`)
  await expect(aviso(d)).toHaveText('Quedó en $1,25. Para poner miles, escribilo sin punto.')
  await campo.fill('1250')
  await expect(aviso(d)).toHaveCount(0)
}

test('importe libre: «1.250» entra al ticket por $1.250 y el aviso no bloquea', async ({ page }) => {
  const codigo = await cajaLista(page)
  await teclearHumano(codigo, '02')
  await page.keyboard.press('Enter')
  const d = page.getByTestId('modal-generico')
  const importe = d.getByLabel('Importe')
  await expect(importe).toBeFocused()
  await teclearHumano(importe, '1.250')
  await page.waitForTimeout(MS_HUMANO)
  await page.keyboard.press('Enter')
  await expect(d).toHaveCount(0)
  await expect(page.getByTestId('ticket-total')).toHaveText('$1.250')

  await teclearHumano(codigo, '02')
  await page.keyboard.press('Enter')
  await probarCampo(d, importe)
  await importe.fill('')
  await teclearConNumerico(importe, '1.250')
  await expect(aviso(d)).toBeVisible()
  await page.waitForTimeout(MS_HUMANO)
  await page.keyboard.press('Enter')
  await expect(d).toHaveCount(0)
  await expect(page.getByTestId('ticket-total')).toHaveText('$1.251,25')
  await limpiarTicketSiExiste(page)
})

test('producto nuevo: el punto principal separa miles en Costo y en Precio', async ({ page }) => {
  await cajaLista(page)
  await escanearConLector(page, '7799999187012')
  await page.getByRole('button', { name: BOTON_CREAR_PRODUCTO, exact: true }).click()
  const d = page.getByRole('dialog', { name: TITULO_PRODUCTO_NUEVO, exact: true })
  // Propuesta 0159-6 (Tanda 8.6): el Precio del alta rápida es un campo común, con el «$» afuera.
  await probarCampo(d, d.getByLabel(LABEL_PRECIO, { exact: true }))
  await probarCampo(d, d.getByLabel('Costo', { exact: true }))
  await page.keyboard.press('Escape')
  await expect(d).toHaveCount(0)
})

test('pesable por importe: el punto principal separa miles', async ({ page }) => {
  const codigo = await cajaLista(page)
  const id = await asegurarProducto(page, { nombre: 'Queso punto de miles', tipo: 'PESABLE', categoria: 'Fiambrería', plu: PLU, precioKgCentavos: 1_000_000 })
  await teclearHumano(codigo, String(PLU))
  await page.keyboard.press('Enter')
  const d = page.getByTestId('modal-pesable')
  await d.getByRole('tab', { name: PESTANAS_PESABLE[1] }).click()
  await probarCampo(d, d.getByLabel('Importe'), '$')
  await expect(d.getByTestId('vista-previa-pesable')).toHaveText('125 g')
  await page.keyboard.press('Escape')
  await expect(d).toHaveCount(0)
  await page.request.post(`/api/productos/${id}/baja`, { headers: { Origin: ORIGEN } })
})

test('cobro: el punto principal separa miles en «Recibió»', async ({ page }) => {
  await cajaLista(page)
  await escanearConLector(page, EAN_COCA)
  await expect(page.getByTestId('ticket-item')).toHaveCount(1)
  await page.waitForTimeout(150)
  await page.keyboard.press(' ')
  const d = page.getByRole('dialog', { name: TITULO_COBRO })
  await expect(d).toBeVisible()
  await page.waitForTimeout(150)
  await elegirMedio(page, 'EFECTIVO')
  await probarCampo(d, d.getByLabel(LABEL_RECIBIDO))
  await page.keyboard.press('Escape')
  await limpiarTicketSiExiste(page)
})

// Auditoría 2026-12-25, I3: la misma tecla en las demás ventanas con importes (RF-20, RF-21, RF-27, RF-35, RN-22).
test('descuento: «2.5» es 2,5 % con cualquiera de los dos puntos; en $ el principal separa miles', async ({ page }) => {
  await cajaLista(page)
  await escanearConLector(page, EAN_COCA)
  await expect(page.getByTestId('ticket-item')).toHaveCount(1)
  await page.waitForTimeout(150)
  await page.keyboard.press('d')
  const d = page.getByTestId('modal-ajuste')
  const cuanto = d.getByLabel('Cuánto')
  await expect(cuanto).toBeFocused()
  await teclearConNumerico(cuanto, '2.5')
  await expect(cuanto).toHaveValue('2,5')
  await cuanto.fill('')
  await teclearHumano(cuanto, '2.5')
  await expect(cuanto).toHaveValue('2,5')
  await expect(aviso(d)).toHaveCount(0)
  await d.getByRole('radio', { name: '$', exact: true }).click()
  await probarCampo(d, cuanto, '$')
  await page.keyboard.press('Escape')
  await limpiarTicketSiExiste(page)
})

test('retiro: la coma va donde está el cursor o en lugar de lo elegido', async ({ page }) => {
  await cajaLista(page)
  await page.keyboard.press('r')
  const d = page.getByTestId('modal-movimiento')
  const importe = d.getByLabel('Importe')
  await probarCampo(d, importe)
  await importe.fill('')
  await teclearConNumerico(importe, '1500.50')
  await expect(importe).toHaveValue('1.500,50')
  await importe.fill('150050')
  await importe.press('ArrowLeft')
  await importe.press('ArrowLeft')
  await page.waitForTimeout(150)
  await teclearConNumerico(importe, '.7')
  await expect(importe).toHaveValue('1.500,75')
  await importe.selectText()
  await page.waitForTimeout(150)
  await teclearConNumerico(importe, '.5')
  await expect(importe).toHaveValue('0,5')
  await page.keyboard.press('Escape')
})

test('seña, conteo del cierre y total contado: el punto del numérico es la coma', async ({ page }) => {
  await cajaLista(page)
  await abrirMas(page, 'sena')
  const sena = page.getByTestId('modal-sena-envase')
  await probarCampo(sena, sena.locator('#sena-monto'))
  await page.keyboard.press('Escape')
  await expect(sena).toHaveCount(0)

  await page.waitForTimeout(MS_HUMANO)
  await page.keyboard.press('F2')
  const contado = page.getByTestId('conteo-contado')
  await teclearConNumerico(page.getByLabel('Monedas', { exact: true }), '350.50')
  await expect(contado).toHaveText('$350,50')
  // «1.250» con el numérico queda en $1,25: la fila de Monedas lo avisa, como los demás importes.
  const conteo = page.getByRole('dialog')
  const monedas = page.getByLabel('Monedas', { exact: true })
  await expect(aviso(conteo)).toHaveCount(0)
  await monedas.fill('')
  await teclearConNumerico(monedas, '1.250')
  await expect(contado).toHaveText('$1,25')
  await expect(aviso(conteo)).toHaveText('Quedó en $1,25. Para poner miles, escribilo sin punto.')
  await monedas.fill('1250')
  await expect(contado).toHaveText('$1.250')
  await expect(aviso(conteo)).toHaveCount(0)
  await page.getByTestId('conteo-modo').click()
  const total = page.getByLabel('Total contado')
  await probarCampo(page.getByRole('dialog'), total)
  await page.keyboard.press('Escape')
})

test('cobro de cuenta: «1500.50» con el numérico no se cobra como 150.050', async ({ page }) => {
  await cajaLista(page)
  const con = (data: object) => ({ headers: { Origin: ORIGEN }, data })
  const alta = await page.request.post('/api/clientes', con({ nombre: `Punto CC ${Date.now()}`, limite_centavos: 2_000_000_000 }))
  expect(alta.status(), await alta.text()).toBe(201)
  const id = ((await alta.json()) as { cliente: { id: number } }).cliente.id
  await escanearConLector(page, EAN_COCA)
  await expect(page.getByTestId('ticket-item')).toHaveCount(1)
  expect((await page.request.post('/api/caja/ticket/cliente', con({ cliente_id: id }))).status()).toBe(200)
  const total = (await page.getByTestId('ticket-total').innerText()).replace(/[$.]/g, '')
  const f = await page.request.post('/api/caja/ticket/cobrar', con({ pagos: [{ medio: 'FIADO', monto_centavos: Number(total) * 100 }], imprimir: false }))
  expect(f.status(), await f.text()).toBe(200)
  await page.reload()
  await expect(page.getByTestId('resumen-turno')).toBeVisible()
  await page.keyboard.press('Alt+w')
  const d = dialogoCobroCC(page)
  await elegirClienteCC(d, id)
  const monto = d.locator('#cc-monto')
  await probarCampo(d, monto)
  // Tecla rápida (como del lector) y después el punto: no deshace lo escrito.
  await monto.fill('')
  await monto.press('1', { delay: MS_HUMANO })
  await page.waitForTimeout(MS_HUMANO)
  await page.keyboard.type('500')
  await page.waitForTimeout(150)
  await teclearConNumerico(monto, '.50')
  await expect(monto).toHaveValue('1.500,50')
  await probarCampo(d, d.locator('#cc-recibido'))
  await page.keyboard.press('Escape')
})

test('ficha del cliente y pago de la agenda: el punto del numérico es la coma', async ({ page }) => {
  await cajaLista(page)
  await page.goto('/#/clientes')
  await page.getByTestId('cabecera-gestion').getByRole('button', { name: 'Cliente nuevo' }).click()
  const c = page.getByTestId('modal-cliente')
  await probarCampo(c, c.locator('#cli-limite'))
  await probarCampo(c, c.locator('#cli-saldo-inicial'))
  await page.keyboard.press('Escape')
  await expect(c).toHaveCount(0)
  // «Anotar un pago» necesita al menos un proveedor activo.
  const prov = await page.request.post('/api/proveedores', { headers: { Origin: ORIGEN }, data: { nombre: `Punto agenda ${Date.now()}`, cuit: null, telefono: null, contacto: null, dias_visita: null, notas: null } })
  expect(prov.status(), await prov.text()).toBe(201)
  await page.goto('/#/compras/reposicion/agenda')
  await page.getByTestId('agenda-anotar').click()
  const p = page.getByTestId('modal-pago-nuevo')
  await probarCampo(p, p.getByLabel('Importe'), '$')
})

// RF-29, RN-06 (auditoría 2026-12-25, I2): un kilo y medio escrito «1,5» no entra como 15 gramos.
test('pesable: «1,5», «1.5» y «125,5» en Gramos avisan y no agregan; «1.250» son 1.250 g', async ({ page }) => {
  const codigo = await cajaLista(page)
  const id = await asegurarProducto(page, { nombre: 'Jamón gramos con coma', tipo: 'PESABLE', categoria: 'Fiambrería', plu: PLU_GRAMOS, precioKgCentavos: 1_200_000 })
  await teclearHumano(codigo, String(PLU_GRAMOS))
  await page.keyboard.press('Enter')
  const d = page.getByTestId('modal-pesable')
  const gramos = d.getByLabel('Gramos')
  const vista = d.getByTestId('vista-previa-pesable')
  await expect(gramos).toBeFocused()
  for (const texto of ['1,5', '1.5', '125,5']) {
    await gramos.fill('')
    await teclearHumano(gramos, texto)
    await expect(gramos).toHaveValue(texto)
    await expect(vista).toHaveText('—')
    await page.waitForTimeout(MS_HUMANO)
    await page.keyboard.press('Enter')
    await expect(d.getByRole('alert')).toHaveText('Escribí los gramos enteros: un kilo y medio son 1500.')
    await expect(d).toBeVisible()
  }
  await gramos.fill('')
  await teclearHumano(gramos, '1.250')
  await expect(d.getByRole('alert')).toHaveCount(0)
  await expect(vista).toHaveText('$15.000')
  await page.waitForTimeout(MS_HUMANO)
  await page.keyboard.press('Enter')
  await expect(d).toHaveCount(0)
  await expect(page.getByTestId('ticket-total')).toHaveText('$15.000')
  await limpiarTicketSiExiste(page)
  await page.request.post(`/api/productos/${id}/baja`, { headers: { Origin: ORIGEN } })
})
