// Cobro de cuenta (Alt+W) como las láminas L-Cobrar-efectivo y L-Cobrar-transferencia. RF-21, RF-44, RN-15, ADR 0028,
// @PC-1. Contrato: ventana-cobro-cc; «Cambiar cliente» (cc-cambiar) abre el buscador (cc-deudor-{id}); «Cuánto paga»
// con «Todo» (cc-todo); «Con qué paga» (radiogroup cc-medio); «Qué se paga» (cc-que-se-paga, cc-fila-previa; con varios
// cargos, cc-cliente-debe y cc-va-a-deber); «Recibió» y vuelto en efectivo; «Agregar nota» (cc-agregar-nota) y cobro-cc-confirmar en el pie.
import { expect, test, type Locator, type Page } from '@playwright/test'
import { ORIGEN, PIN_E2E, abrirEmparejada, asegurarProducto, asegurarTurnoAbierto, contarTonosError, dialogoCobroCC, escanearConLector, tonosError, limpiarTicketSiExiste, LABEL_PAGA_AHORA, LABEL_RECIBIDO_CC, TESTID_COBRAR_CC, elegirClienteCC, elegirMedioCC, elegirCuentaCC } from './ayudas'
import { crearCuentaMedios } from './ayudas-medios'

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
  const d = dialogoCobroCC(page)
  await expect(d).toBeVisible()
  await elegirClienteCC(d, id)
  return { d, id }
}

async function alto(loc: Locator): Promise<number> {
  return (await loc.boundingBox())!.height
}

for (const vista of [{ width: 1024, height: 768 }, { width: 1366, height: 768 }, { width: 1920, height: 1080 }]) {
  test(`cobro-cc-diseno ${vista.width}: monto, medio, qué se paga y «Cobrar $X», sin salirse de la pantalla`, async ({ page }) => {
    const { d, id } = await abrir(page, vista)
    const caja = (await d.boundingBox())!
    expect(caja.y + caja.height).toBeLessThanOrEqual(vista.height)
    const monto = d.getByLabel(LABEL_PAGA_AHORA)
    await expect(monto).toHaveValue('1.234,50')
    await expect(monto).toBeFocused()
    // Un solo cargo (propuesta 0160-8): solo la tabla, con lo que queda.
    const queda = d.getByTestId('cc-fila-previa').getByRole('cell').last()
    await expect(d.getByTestId('cc-fila-previa')).toContainText('$1.234,50')
    await expect(d.getByTestId('cc-cliente-debe')).toHaveCount(0)
    await expect(d.getByTestId('cc-medio-EFECTIVO')).toHaveAttribute('aria-pressed', 'true')
    await expect(queda).toHaveText('$0')
    const boton = d.getByTestId(TESTID_COBRAR_CC)
    await expect(boton).toHaveAccessibleName('Cobrar $1.234,50')
    await expect(d.getByTestId('cobro-cc-total')).toHaveText('$1.234,50')
    await monto.fill('1000')
    await expect(monto).toHaveValue('1.000')
    await expect(queda).toHaveText('$234,50')
    await d.getByTestId('cc-todo').click()
    await expect(monto).toHaveValue('1.234,50')
    // FIX-20261231: las flechas cambian de medio como en el cobro del ticket (con el cursor en la punta del monto).
    const cuenta = await crearCuentaMedios(page, { nombre: `Flechas CC ${Date.now()}`, medio: 'TRANSFERENCIA' })
    await page.reload()
    await expect(page.getByTestId('resumen-turno')).toBeVisible()
    await page.keyboard.press('Alt+w')
    await elegirClienteCC(d, id)
    await expect(monto).toBeFocused()
    await monto.press('End')
    await page.keyboard.press('ArrowRight')
    await expect(d.getByTestId('cc-medio-TRANSFERENCIA')).toHaveAttribute('aria-pressed', 'true')
    await page.keyboard.press('ArrowUp')
    await expect(d.getByTestId('cc-medio-EFECTIVO')).toHaveAttribute('aria-pressed', 'true')
    await page.request.post(`/api/cuentas-cobro/${cuenta}/baja`, con({ pin: PIN_E2E }))
    await d.getByTestId('marco-cobro-cerrar').click()
    await expect(d).toHaveCount(0)
  })
}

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
  const d = dialogoCobroCC(page)
  await expect(d).toBeVisible()
  await elegirClienteCC(d, idA)
  await expect(d).toContainText(`Ana Buscador ${sufijo}`)
  await expect(d.getByLabel(LABEL_PAGA_AHORA)).toHaveValue('1.234,50')

  await d.getByTestId('cc-cambiar').click()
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
  await expect(d).toContainText(`Beto Buscador ${sufijo}`)
  await expect(d.getByTestId('cc-fila-previa')).toContainText('$2.469')
  await expect(d.getByLabel(LABEL_PAGA_AHORA)).toHaveValue('2.469')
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
  await expect(recibido).toHaveValue('2.000')
  await expect(d.getByTestId('cobro-cc-vuelto')).toHaveText('$765,50')
  await page.keyboard.press('Enter')
  const res = d.getByTestId('cobro-cc-panel')
  await expect(res).toBeVisible()
  await expect(res).toContainText('pagó $1.234,50')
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
  await d.getByTestId('cc-cambiar').click()
  const buscar = d.getByLabel('Buscar cliente')
  await expect(buscar).toBeFocused()
  await page.keyboard.press('Escape')
  await expect(d.getByLabel('Buscar cliente')).toHaveCount(0)
  await expect(d).toBeVisible()
  await expect(d.getByLabel(LABEL_PAGA_AHORA)).toBeFocused()
  await expect(d.getByTestId('cc-fila-previa')).toBeVisible()
  await page.keyboard.press('Escape')
  await expect(d).toHaveCount(0)
})

test('cobro-cc-diseno: una lectura en «Cuánto paga» y en la nota no los ensucia ni cobra (RN-15, T-DIS-04 F4)', async ({ page }) => {
  const { d } = await abrir(page, { width: 1366, height: 768 })
  const cobros: string[] = []
  page.on('request', (r) => {
    if (r.method() === 'POST' && /cuenta-corriente|cobro-cc|\/cobros?$/.test(new URL(r.url()).pathname)) cobros.push(r.url())
  })
  await d.getByTestId('cc-agregar-nota').click()
  // Sin cuenta con tarjeta en la semilla: los campos de tarjeta usan el mismo manejador que la nota (alEscribirTexto).
  for (const [id, valor] of [['#cc-monto', '12'], ['#cc-nota', '12']] as const) {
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

// B1 (auditoría 2026-12-25), RF-21: con teclado real y no con fill(), que reemplaza el texto y tapa el error.
test('cobro-cc-diseno: lo que se teclea reemplaza el monto que viene puesto', async ({ page }) => {
  await abrirEmparejada(page)
  await asegurarTurnoAbierto(page)
  const sufijo = Date.now()
  const idA = await clienteConDeuda(page, `Ana Teclas ${sufijo}`, 4)
  const idB = await clienteConDeuda(page, `Beto Teclas ${sufijo}`, 2)
  await page.reload()
  await expect(page.getByTestId('resumen-turno')).toBeVisible()
  await page.keyboard.press('Alt+w')
  const d = dialogoCobroCC(page)
  const monto = d.getByLabel(LABEL_PAGA_AHORA)
  const teclear = async (texto: string, queda: string): Promise<void> => {
    await expect(monto).toBeFocused()
    await page.waitForTimeout(200)
    await page.keyboard.type(texto, { delay: 90 })
    await expect(monto).toHaveValue(queda)
  }
  // Al elegir el primer cliente.
  await elegirClienteCC(d, idA)
  await expect(monto).toHaveValue('4.938')
  await teclear('700', '700')
  // Al cambiar de cliente.
  await elegirClienteCC(d, idB)
  await expect(monto).toHaveValue('2.469')
  await teclear('800', '800')
  await elegirClienteCC(d, idA)
  await expect(monto).toHaveValue('4.938')
  await teclear('900', '900')
  // Con «Todo», con el campo ya enfocado.
  await d.getByTestId('cc-todo').click()
  await expect(monto).toHaveValue('4.938')
  await teclear('600', '600')
  // Al volver del buscador.
  await d.getByTestId('cc-cambiar').click()
  await expect(d.getByLabel('Buscar cliente')).toBeFocused()
  await page.keyboard.press('Escape')
  await teclear('500', '500')
  await page.keyboard.press('Enter')
  await expect(d.getByTestId('cobro-cc-panel')).toContainText('pagó $500')
})

test('cobro-cc-diseno: si paga más de lo que debe, pide confirmar antes de dejarlo a favor', async ({ page }) => {
  const { d } = await abrir(page, { width: 1366, height: 768 })
  const cobros: string[] = []
  page.on('request', (r) => {
    if (r.method() === 'POST' && new URL(r.url()).pathname.startsWith('/api/clientes/')) cobros.push(r.url())
  })
  const monto = d.getByLabel(LABEL_PAGA_AHORA)
  const aviso = d.getByTestId('cc-aviso-a-favor')
  await monto.fill('3000')
  // Un doble toque no cuenta como confirmación.
  await d.getByTestId(TESTID_COBRAR_CC).dblclick()
  await expect(aviso).toContainText('Queda a favor $1.765,50')
  await page.waitForTimeout(600)
  expect(cobros).toEqual([])
  // Con otro monto se vuelve a preguntar.
  await monto.fill('2000')
  await expect(aviso).toHaveCount(0)
  await page.keyboard.press('Enter')
  await expect(aviso).toContainText('Queda a favor $765,50')
  await page.waitForTimeout(600)
  expect(cobros).toEqual([])
  await page.keyboard.press('Enter')
  await expect(d.getByTestId('cobro-cc-panel')).toContainText('pagó $2.000')
  expect(cobros).toHaveLength(1)
})

// I8 (auditoría 2026-12-25), RF-21, RN-15: sin cliente en el ticket no se cobra a nadie que no se haya elegido.
test('cobro-cc-diseno: sin cliente elegido abre el buscador y Enter no cobra ni elige al que más debe', async ({ page }) => {
  await contarTonosError(page)
  await abrirEmparejada(page)
  await asegurarTurnoAbierto(page)
  const sufijo = Date.now()
  await clienteConDeuda(page, `Grande Elegir ${sufijo}`, 9)
  const chico = await clienteConDeuda(page, `Chico Elegir ${sufijo}`, 1)
  await page.reload()
  await expect(page.getByTestId('resumen-turno')).toBeVisible()
  const cobros: string[] = []
  page.on('request', (r) => {
    if (r.method() === 'POST' && new URL(r.url()).pathname.startsWith('/api/clientes/')) cobros.push(r.url())
  })
  await page.keyboard.press('Alt+w')
  const d = dialogoCobroCC(page)
  const buscar = d.getByLabel('Buscar cliente')
  await expect(buscar).toBeFocused()
  await expect(d.getByTestId('cc-buscador').locator('[aria-current="true"]')).toHaveCount(0)
  const tonos = await tonosError(page)
  await page.keyboard.press('Enter')
  await expect(d.getByRole('alert')).toContainText('Elegí un cliente.')
  await expect.poll(() => tonosError(page)).toBeGreaterThan(tonos)
  await page.keyboard.press('Enter')
  await expect(buscar).toBeVisible()
  expect(cobros).toEqual([])
  // Una lectura del lector se ignora con sonido de error: no queda en el buscador ni vacía la lista (RN-15).
  for (const escrito of ['', 'chico']) {
    await buscar.fill(escrito)
    await page.waitForTimeout(150)
    const antes = await tonosError(page)
    await escanearConLector(page, '7790001000017')
    await expect.poll(() => tonosError(page)).toBeGreaterThan(antes)
    await expect(buscar).toHaveValue(escrito)
    await expect(d.getByTestId(`cc-deudor-${chico}`)).toBeVisible()
  }
  expect(cobros).toEqual([])
  // Escribiendo el nombre, Enter elige.
  await buscar.fill(`chico ${sufijo}`)
  await expect(d.getByRole('alert')).toHaveCount(0)
  await expect(d.getByTestId(`cc-deudor-${chico}`)).toHaveAttribute('aria-current', 'true')
  await page.keyboard.press('Enter')
  await expect(d).toContainText(`Cobrar a Chico Elegir ${sufijo}`)
  await expect(d.getByLabel(LABEL_PAGA_AHORA)).toBeFocused()
  // Con uno elegido, «Cambiar cliente» y Enter sin escribir tampoco pasan al que más debe.
  await d.getByTestId('cc-cambiar').click()
  await expect(buscar).toBeFocused()
  await page.keyboard.press('Enter')
  await expect(d.getByRole('alert')).toContainText('Elegí un cliente.')
  await page.keyboard.press('Escape')
  await expect(d).toContainText(`Cobrar a Chico Elegir ${sufijo}`)
  await expect(d.getByRole('alert')).toHaveCount(0)
  await page.keyboard.press('Escape')
  await expect(d).toHaveCount(0)
  // Sin nadie elegido, un solo Esc cierra el cobro.
  await page.keyboard.press('Alt+w')
  await expect(buscar).toBeFocused()
  await page.keyboard.press('Escape')
  await expect(d).toHaveCount(0)
  expect(cobros).toEqual([])
})

test('cobro-cc-diseno: si el cliente del ticket no debe nada, lo dice y no pasa a otro', async ({ page }) => {
  await abrirEmparejada(page)
  await asegurarTurnoAbierto(page)
  const sufijo = Date.now()
  const deudor = await clienteConDeuda(page, `Otro Deudor ${sufijo}`, 1)
  const nombre = `Al Dia ${sufijo}`
  const alta = await page.request.post('/api/clientes', con({ nombre, limite_centavos: 2_000_000_000 }))
  const id = ((await alta.json()) as { cliente: { id: number } }).cliente.id
  await limpiarTicketSiExiste(page)
  await escanearConLector(page, '7798012345001')
  await expect(page.getByTestId('ticket-item')).toHaveCount(1)
  expect((await page.request.post('/api/caja/ticket/cliente', con({ cliente_id: id }))).status()).toBe(200)
  await page.reload()
  await expect(page.getByTestId('ticket-item')).toHaveCount(1)
  await page.keyboard.press('Alt+w')
  const d = dialogoCobroCC(page)
  await expect(d.getByTestId('cc-no-debe')).toContainText(`${nombre} no debe nada.`)
  await expect(d.getByLabel('Buscar cliente')).toBeFocused()
  await expect(d.getByLabel(LABEL_PAGA_AHORA)).toHaveCount(0)
  // El cliente del ticket que sí debe viene elegido, como siempre.
  await page.keyboard.press('Escape')
  await expect(d).toHaveCount(0)
  expect((await page.request.post('/api/caja/ticket/cliente', con({ cliente_id: deudor }))).status()).toBe(200)
  await page.reload()
  await expect(page.getByTestId('ticket-item')).toHaveCount(1)
  await page.keyboard.press('Alt+w')
  await expect(d).toContainText(`Cobrar a Otro Deudor ${sufijo}`)
  await expect(d.getByLabel(LABEL_PAGA_AHORA)).toBeFocused()
  await page.keyboard.press('Escape')
  await limpiarTicketSiExiste(page)
})

test('cobro-cc-diseno: la marca que falta se pide debajo de su campo, con el foco ahí (U-097)', async ({ page }) => {
  // `abrir` empareja y crea al cliente; la cuenta se da de alta después y el cobro se abre de nuevo para que la traiga.
  const { d, id } = await abrir(page, { width: 1366, height: 768 })
  await page.keyboard.press('Escape')
  await expect(d).toHaveCount(0)
  const cuit = '20123456786'  // el de las demás specs: 20111111112 lo da de alta configuracion.spec.ts desde la pantalla
  const lista = await page.request.get('/api/cuits')
  const { cuits } = (await lista.json()) as { cuits: Array<{ cuit: string }> }
  if (!cuits.some((c) => c.cuit === cuit)) await page.request.post('/api/cuits', con({ cuit, razon_social: 'Almacén Don José', pin: PIN_E2E }))
  const alta = await page.request.post('/api/cuentas-cobro', con({
    cuit, tipo: 'MANUAL', nombre: `Posnet CC ${Date.now()}`, alias: 'posnet.cc', cvu: null, terminal_id: null,
    admite_transferencia: false, admite_qr: false, admite_tarjeta: true, pin: PIN_E2E,
  }))
  expect(alta.status(), await alta.text()).toBe(201)
  const cuenta = ((await alta.json()) as { cuenta: { id: number } }).cuenta.id
  const cobros: string[] = []
  page.on('request', (r) => {
    if (r.method() === 'POST' && /\/api\/clientes\/\d+\/cobros$/.test(r.url())) cobros.push(r.url())
  })
  try {
    await page.keyboard.press('Alt+w')
    await expect(d).toBeVisible()
    await elegirClienteCC(d, id)
    await elegirMedioCC(d, 'TARJETA')
    await elegirCuentaCC(d, cuenta)
    const marca = d.getByLabel('Marca')
    // Dos Enter seguidos: el mismo error y ningún cobro.
    await page.keyboard.press('Enter')
    await page.keyboard.press('Enter')
    await expect(marca).toBeFocused()
    await expect(marca).toHaveAttribute('aria-invalid', 'true')
    await expect(d.getByRole('alert')).toHaveCount(1)
    await expect(d.getByRole('alert')).toHaveText('Ingresá la marca de la tarjeta.')
    expect(cobros).toHaveLength(0)
  } finally {
    await page.request.post(`/api/cuentas-cobro/${cuenta}/baja`, con({ pin: PIN_E2E }))
  }
})

// Cambiar de medio y volver no devuelve la cuenta a la primera (deuda).
test('cobro cc: volver a transferencia conserva la cuenta elegida', async ({ page }) => {
  const { d, id } = await abrir(page, { width: 1366, height: 768 })
  const marca = Date.now()
  const primera = await crearCuentaMedios(page, { nombre: `CC primera ${marca}`, medio: 'TRANSFERENCIA' })
  const segunda = await crearCuentaMedios(page, { nombre: `CC segunda ${marca}`, medio: 'TRANSFERENCIA' })
  try {
    await page.reload()
    await expect(page.getByTestId('resumen-turno')).toBeVisible()
    await page.keyboard.press('Alt+w')
    await elegirClienteCC(d, id)
    await elegirMedioCC(d, 'TRANSFERENCIA')
    await elegirCuentaCC(d, segunda)
    await elegirMedioCC(d, 'EFECTIVO')
    await elegirMedioCC(d, 'TRANSFERENCIA')
    await expect(d.getByTestId('cc-cuenta')).toHaveValue(String(segunda))
  } finally {
    for (const c of [primera, segunda]) await page.request.post(`/api/cuentas-cobro/${c}/baja`, { headers: { Origin: ORIGEN }, data: { pin: PIN_E2E } })
  }
})
