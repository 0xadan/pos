// T-DIS-01 Tanda 0 (caracterización, F5): los mensajes de error de ModalCobro.svelte en 1c8e6bc
// (`falla(mensaje, selector)` de armarTramo, pedirIntegrado, confirmar y enviarCobro), con su mensaje
// exacto y el campo que toma el foco. Cada caso: el modal no se cierra, no sale ningún POST a
// /api/caja/ticket/cobrar y suena un error. Con dos errores a la vez sale el primero del código.
// Cuentas Manuales y Point con Mercado Pago falso (TEST-point-*). RN-15 F5 @PC-1 @PC-2 @PC-3 T-DIS-01.
// Fuera de la caracterización (no se alcanzan por pantalla en 1c8e6bc): «Los pagos tienen que sumar $ X»
// (los montos de un cobro de 2 medios se completan solos y suman siempre el total).
import { expect, test, type Locator, type Page } from '@playwright/test'
import {
  NOMBRE_SUMAR_MEDIO,
  CUIT_FACTURABLE,
  EAN_COCA,
  PIN_E2E,
  abrirEmparejada,
  asegurarProducto,
  asegurarTurnoAbierto,
  contarTonosError,
  escanearConLector,
  limpiarTicketSiExiste,
  prepararCuitFacturable,
  tonosError,
  esperarConectada, TITULO_COBRO, elegirCuenta, alternarFacturaConMenu,
  pagarRestoCon,
} from './ayudas'
import {
  OSC_POR_SONIDO,
  bajaCuenta,
  cajaLista,
  capturarPosts,
  con,
  crearCuenta,
  pausaHumana,
  postsA,
  tecla,
  ticketConCoca,
} from './caracterizacion-ayudas'

test.describe.configure({ mode: 'serial' })
test.use({ actionTimeout: 10_000 })

const CUIT = '20123456786'
const CUIT_ALMACEN = '20333333334' // solo Almacén (como validacion-cobro.spec.ts)
const EAN_QUESO = '7798002099011'
const EAN_LINGOTE = '7798002099028'

const dialogo = (page: Page) => page.getByRole('dialog', { name: TITULO_COBRO })
const tramo = (page: Page, n: number) => dialogo(page).getByTestId('tramo-cobro').nth(n)
const confirmar = (page: Page) => dialogo(page).getByTestId('boton-confirmar-cobro')
const alerta = (page: Page) => dialogo(page).getByTestId('cobro-error')

async function guardarFlags(page: Page, valores: Record<string, unknown>): Promise<void> {
  const r = await page.request.get('/api/configuracion')
  const { flags } = (await r.json()) as { flags: { huella: string; valores: object } }
  const g = await page.request.put('/api/configuracion/flags', con({ huella: flags.huella, valores: { ...flags.valores, ...valores }, pin: PIN_E2E }))
  expect(g.status(), await g.text()).toBe(200)
}

async function asegurarCuit(page: Page, cuit: string, razon: string): Promise<void> {
  const r = await page.request.post('/api/cuits', con({ cuit, razon_social: razon, pin: PIN_E2E }))
  expect([201, 409], await r.text()).toContain(r.status())
}

const cuentas: number[] = []
let cuentaGeneral = 0
let cuentaAlmacen = 0
let cuentaPoint = 0

test.beforeAll(async ({ browser }) => {
  const page = await browser.newPage()
  try {
    await abrirEmparejada(page)
    await asegurarCuit(page, CUIT, 'Almacén Don José')
    await asegurarCuit(page, CUIT_ALMACEN, 'Almacén A carac')
    const rubros = (await (await page.request.get('/api/rubros')).json()) as Array<{ id: number; nombre: string }>
    const almacen = rubros.find((x) => x.nombre === 'Almacén')!
    const r = await page.request.put(`/api/fiscal/cuits/${CUIT_ALMACEN}/rubros`, con({ rubro_ids: [almacen.id], pin: PIN_E2E }))
    expect(r.status(), await r.text()).toBe(200)
    cuentaGeneral = await crearCuenta(page, { cuit: CUIT, nombre: `Carac cobro general ${Date.now()}`, transferencia: true, qr: true, tarjeta: true }, PIN_E2E)
    cuentaAlmacen = await crearCuenta(page, { cuit: CUIT_ALMACEN, nombre: `Carac cobro almacén ${Date.now()}`, transferencia: true }, PIN_E2E)
    cuentas.push(cuentaGeneral, cuentaAlmacen)
    await asegurarProducto(page, { nombre: 'Lingote carac cobro', precioCentavos: 500_000_000, codigos: [{ codigo: EAN_LINGOTE }] })
    await asegurarProducto(page, { nombre: 'Queso carac cobro', categoria: 'Fiambrería', precioCentavos: 100_000, codigos: [{ codigo: EAN_QUESO }] })
  } finally {
    await page.close()
  }
})

test.afterAll(async ({ browser }) => {
  const page = await browser.newPage()
  try {
    await abrirEmparejada(page)
    await limpiarTicketSiExiste(page)
    await page.request.post('/api/caja/ticket/cliente', con({ cliente_id: null }))
    for (const id of cuentas) await bajaCuenta(page, id, PIN_E2E)
    await guardarFlags(page, { mp_integracion_enabled: false, terminales: ['manual'] })
  } finally {
    await page.close()
  }
})

/**
 * T-DIS-05 tanda 5: la cuenta va en chips y un chip no se desmarca. «Sin cuenta» se alcanza como en CP-28:
 * ninguna cuenta del medio es apta y el cobro no preselecciona ninguna. La respuesta del backend se toca solo
 * en «apta» (las que no están en `aptas` pasan a no aptas, sin rubros faltantes). Va antes de abrir el cobro.
 */
async function soloAptas(page: Page, aptas: number[]): Promise<void> {
  await page.route('**/api/caja/ticket/aptitud-cobro', async (route) => {
    const real = await route.fetch()
    const cuerpo = (await real.json()) as { cuentas?: Array<{ id: number; apta: boolean; faltantes: number[] | null }> | null }
    cuerpo.cuentas = (cuerpo.cuentas ?? []).map((c) => (aptas.includes(c.id) ? c : { ...c, apta: false, faltantes: [] }))
    await route.fulfill({ response: real, json: cuerpo })
  })
}

/** Abre el cobro con una Coca-Cola ($1.500) y elige un medio (clic, con la lectura ya hecha). */
async function abrirCobro(page: Page, medio: 'efectivo' | 'transferencia' | 'qr' | 'tarjeta' | 'fiado'): Promise<void> {
  await cajaLista(page)
  await ticketConCoca(page)
  await page.getByTestId('boton-cobrar').click()
  await expect(dialogo(page)).toBeVisible()
  await dialogo(page).getByTestId(`medio-${medio}`).click()
  await expect(dialogo(page).getByTestId('tramos-cobro')).toBeVisible()
}

/**
 * Mixto desde Efectivo (lienzo 00f4: sin «Pagar solo una parte» en Efectivo ni en QR manual): un recibido que no alcanza y
 * «resto con…». Deja a la vista el tramo sumado, con el monto vacío.
 */
async function restoCon(page: Page, medio: 'transferencia' | 'qr' | 'tarjeta' | 'fiado'): Promise<void> {
  await dialogo(page).locator('[data-campo="recibido"]').fill('500')
  await pagarRestoCon(dialogo(page), medio)
  await campo(tramo(page, 1), 'monto').fill('')
}

async function sumar(page: Page, medio: 'efectivo' | 'transferencia' | 'qr' | 'tarjeta' | 'fiado'): Promise<void> {
  await dialogo(page).getByRole('button', { name: NOMBRE_SUMAR_MEDIO }).click()
  await dialogo(page).getByTestId(`sumar-medio-${medio}`).click()
}

/** Confirma y verifica mensaje exacto, sonido, modal abierto, ningún POST de cobro y el foco. */
async function afirmarFalla(page: Page, mensaje: string, foco: Locator | null, via: 'boton' | 'enter' = 'boton'): Promise<void> {
  const posts = capturarPosts(page)
  const antes = await tonosError(page)
  await pausaHumana(page)
  if (via === 'boton') {
    await confirmar(page).click()
  } else {
    // Con el aviso de rubro el botón queda deshabilitado: confirma Enter, con el foco fuera del aviso.
    await page.evaluate(() => (document.activeElement as HTMLElement | null)?.blur())
    await page.keyboard.press('Enter')
  }
  await expect(alerta(page).first()).toHaveText(mensaje)
  await expect.poll(() => tonosError(page)).toBe(antes + OSC_POR_SONIDO)
  await expect(dialogo(page)).toBeVisible()
  expect(postsA(posts, '/api/caja/ticket/cobrar')).toEqual([])
  if (foco !== null) await expect(foco).toBeFocused()
  // El botón no toma el foco (RN-15): sin campo que señalar, el foco sigue adentro de la ventana.
  else await expect.poll(() => dialogo(page).evaluate((el) => el.contains(document.activeElement))).toBe(true)
}

const campo = (t: Locator, nombre: string) => t.locator(`[data-campo="${nombre}"]`)

// --- ModalCobro: armarTramo (cuentas Manuales) ---

// F5 armarTramo efectivo: en un cobro de 2 medios el monto del primero arranca vacío.
test('cobro errores: efectivo con monto vacío en un cobro de 2 medios', async ({ page }) => {
  await abrirCobro(page, 'efectivo')
  await restoCon(page, 'transferencia')
  await dialogo(page).getByTestId('medio-efectivo').click()
  await campo(tramo(page, 0), 'monto').fill('')
  await afirmarFalla(page, 'Ingresá un monto en efectivo válido.', null)
})

test('cobro errores: efectivo recibido menor al monto', async ({ page }) => {
  await abrirCobro(page, 'efectivo')
  await campo(tramo(page, 0), 'recibido').fill('1000')
  // Lienzo 00f4 (CobroEfectivoFalta): en lugar del botón, «Falta $X»; Enter igual avisa y no cobra.
  await expect(dialogo(page).getByTestId('cobro-pie-falta')).toHaveText(/^Falta \$[\d.]+$/)
  await afirmarFalla(page, 'El efectivo recibido tiene que cubrir el monto en efectivo.', campo(tramo(page, 0), 'recibido'), 'enter')
})

test('cobro errores: efectivo recibido vacío', async ({ page }) => {
  await abrirCobro(page, 'efectivo')
  await afirmarFalla(page, 'Ingresá el efectivo recibido.', campo(tramo(page, 0), 'recibido'))
})

// Lienzo 00f4: el fiado ya no se puede poner primero (Fiado no lleva «Pagar solo una parte»); sumado como resto, al vaciar
// su monto el que avisa es el efectivo, que va primero. El mensaje «monto fiado válido» queda en tramosCobro.test.ts.
test('cobro errores: fiado como resto con el monto vacío (cliente asignado) avisa por el primer tramo', async ({ page }) => {
  await cajaLista(page)
  await ticketConCoca(page)
  const c = await page.request.post('/api/clientes', con({ nombre: `Carac cliente ${Date.now()}`, telefono: null, doc_nro: null, limite_centavos: 10_000_000, saldo_inicial_centavos: 0 }))
  expect(c.status(), await c.text()).toBe(201)
  const clienteId = ((await c.json()) as { cliente: { id: number } }).cliente.id
  const a = await page.request.post('/api/caja/ticket/cliente', con({ cliente_id: clienteId }))
  expect(a.status(), await a.text()).toBe(200)
  await page.reload()
  await expect(page.getByTestId('ticket-item')).toHaveCount(1)
  await page.getByTestId('boton-cobrar').click()
  await dialogo(page).getByTestId('medio-efectivo').click()
  await restoCon(page, 'fiado')
  await afirmarFalla(page, 'Ingresá un monto en efectivo válido.', null)
  await page.request.post('/api/caja/ticket/cliente', con({ cliente_id: null }))
})

for (const [medio, nombre] of [
  ['transferencia', 'transferencia'],
  ['qr', 'QR'],
] as const) {
  test(`cobro errores: ${nombre} sin cuenta de cobro`, async ({ page }) => {
    await soloAptas(page, [])
    await abrirCobro(page, medio)
    await afirmarFalla(page, `Elegí una cuenta de cobro para ${nombre}.`, campo(tramo(page, 0), 'cuenta'))
  })

  test(`cobro errores: ${nombre} con monto vacío y sin cuenta avisa primero el monto`, async ({ page }) => {
    // T-DIS-05 tanda 6: se ve un tramo por vez; la cuenta queda vacía antes de sumar el efectivo.
    await soloAptas(page, [])
    if (medio === 'qr') {
      // Lienzo 00f4: el QR manual no lleva «Pagar solo una parte»; el mixto sale del efectivo.
      await abrirCobro(page, 'efectivo')
      await restoCon(page, 'qr')
      await dialogo(page).getByTestId('medio-efectivo').click()
      await campo(tramo(page, 0), 'monto').fill('500')
      await dialogo(page).getByTestId('medio-qr').click()
    } else {
      await abrirCobro(page, medio)
      await sumar(page, 'efectivo')
    }
    // Con el efectivo ya completo, el QR sin cuenta avisa primero la cuenta (el monto vacío se cubre en tramosCobro.test.ts).
    await afirmarFalla(page, medio === 'qr' ? 'Elegí una cuenta de cobro para QR.' : `Ingresá un monto de ${nombre} válido.`, medio === 'qr' ? campo(tramo(page, 1), 'cuenta') : null)
  })
}

test('cobro errores: tarjeta con monto vacío', async ({ page }) => {
  await abrirCobro(page, 'tarjeta')
  await sumar(page, 'efectivo')
  await afirmarFalla(page, 'Ingresá un monto de tarjeta válido.', null)
})

test('cobro errores: tarjeta sin cuenta de cobro', async ({ page }) => {
  await soloAptas(page, [])
  await abrirCobro(page, 'tarjeta')
  await afirmarFalla(page, 'Elegí una cuenta de cobro para tarjeta.', campo(tramo(page, 0), 'cuenta'))
})

test('cobro errores: tarjeta con las cuotas vacías', async ({ page }) => {
  await abrirCobro(page, 'tarjeta')
  await campo(tramo(page, 0), 'cuotas').fill('')
  await afirmarFalla(page, 'Indicá la cantidad de cuotas (1 o más).', null)
})

test('cobro errores: tarjeta con recargo negativo', async ({ page }) => {
  await abrirCobro(page, 'tarjeta')
  await tramo(page, 0).getByLabel('Recargo (%)').fill('-1')
  await afirmarFalla(page, 'Ingresá un porcentaje de recargo válido (0 o más).', null)
})

// --- ModalCobro: pedirIntegrado (Point) ---

async function abrirPoint(page: Page, token: string, ean: string = EAN_COCA, total: string = '$1.500', soloPointApta = false): Promise<void> {
  await contarTonosError(page)
  await abrirEmparejada(page)
  await asegurarTurnoAbierto(page)
  await limpiarTicketSiExiste(page)
  await guardarFlags(page, { mp_integracion_enabled: true, terminales: ['manual', 'mp_point'] })
  cuentaPoint = await crearCuenta(page, { cuit: CUIT, nombre: `Carac point ${Date.now()}`, tarjeta: true }, PIN_E2E)
  cuentas.push(cuentaPoint)
  const mp = await page.request.post(`/api/cuentas-cobro/${cuentaPoint}/mp`, con({ token, pin: PIN_E2E }))
  expect(mp.status(), await mp.text()).toBe(200)
  const term = await page.request.put(`/api/cuentas-cobro/${cuentaPoint}/mp/terminal`, con({ terminal_id: 'TERM-1', pin: PIN_E2E }))
  expect(term.status(), await term.text()).toBe(200)
  if (soloPointApta) await soloAptas(page, [cuentaPoint])
  await page.reload()
  await expect(page.getByTestId('resumen-turno')).toBeVisible()
  await esperarConectada(page)
  await escanearConLector(page, ean)
  await expect(page.getByTestId('ticket-total')).toHaveText(total)
  await page.getByTestId('boton-cobrar').click()
  await dialogo(page).getByTestId('medio-tarjeta').click()
  await elegirCuenta(tramo(page, 0), cuentaPoint)
}

async function cerrarPoint(page: Page): Promise<void> {
  await page.request.post(`/api/cuentas-cobro/${cuentaPoint}/mp/quitar`, con({ pin: PIN_E2E }))
  await limpiarTicketSiExiste(page)
  await guardarFlags(page, { mp_integracion_enabled: false, terminales: ['manual'] })
}

test('cobro errores: Point con las cuotas vacías enfoca Cuotas', async ({ page }) => {
  await abrirPoint(page, 'TEST-point-ok-carac1')
  try {
    await campo(tramo(page, 0), 'cuotas').fill('')
    await afirmarFalla(page, 'Indicá la cantidad de cuotas (1 o más).', campo(tramo(page, 0), 'cuotas'))
  } finally {
    await cerrarPoint(page)
  }
})

test('cobro errores: Point con recargo negativo', async ({ page }) => {
  await abrirPoint(page, 'TEST-point-ok-carac2')
  try {
    await tramo(page, 0).getByLabel('Recargo (%)').fill('-1')
    await afirmarFalla(page, 'Ingresá un porcentaje de recargo válido (0 o más).', null)
  } finally {
    await cerrarPoint(page)
  }
})

test('cobro errores: Point con un recargo que pasa el tope', async ({ page }) => {
  // Con $5.000.000 (debajo del tope de RN-09) y 9999 % el total pasa el máximo de importe.
  await abrirPoint(page, 'TEST-point-ok-carac3', EAN_LINGOTE, '$5.000.000')
  try {
    await tramo(page, 0).getByLabel('Recargo (%)').fill('9999')
    await afirmarFalla(page, 'El total con recargo de tarjeta supera el tope permitido.', null)
  } finally {
    await cerrarPoint(page)
  }
})

test('cobro errores: Point con otro medio sin monto avisa «en cada pago» y enfoca el monto del primero', async ({ page }) => {
  await abrirPoint(page, 'TEST-point-ok-carac4')
  try {
    await sumar(page, 'efectivo')
    await afirmarFalla(page, 'Ingresá un monto válido en cada pago.', campo(tramo(page, 0), 'monto'))
  } finally {
    await cerrarPoint(page)
  }
})

test('cobro errores: Point con una transferencia sin cuenta avisa «en cada pago» y enfoca su cuenta', async ({ page }) => {
  // La transferencia sumada queda sin cuenta (ninguna apta, CP-28).
  await abrirPoint(page, 'TEST-point-ok-carac5', EAN_COCA, '$1.500', true)
  try {
    await sumar(page, 'transferencia')
    // T-DIS-05 tanda 6: se ve el tramo sumado; su monto completa el del primero.
    await campo(tramo(page, 1), 'monto').fill('1000')
    await expect(campo(tramo(page, 0), 'monto')).toHaveValue('500')
    await afirmarFalla(page, 'Elegí una cuenta de cobro en cada pago.', campo(tramo(page, 1), 'cuenta'))
  } finally {
    await cerrarPoint(page)
  }
})

// --- Fiscal: aviso de rubro y CUIT de la C ---

// F5 confirmar: con el aviso de rubro sin resolver, confirmar pide elegir otra cuenta o «Cobrar igual».
test('cobro errores: confirmar con el aviso de rubro pendiente', async ({ page }) => {
  await cajaLista(page)
  await escanearConLector(page, EAN_QUESO)
  await expect(page.getByTestId('ticket-total')).toHaveText('$1.000')
  await page.getByTestId('boton-cobrar').click()
  await dialogo(page).getByTestId('medio-transferencia').click()
  await elegirCuenta(tramo(page, 0), cuentaAlmacen)
  const aviso = dialogo(page).getByTestId('aviso-rubro')
  await expect(aviso).toBeVisible()
  // T-CERO-03: el aviso es un paso de la ventana; Enter hace lo que dice su botón (nunca cobra) y vuelve al cobro.
  await expect(dialogo(page).getByTestId('rubro-seguir')).toBeFocused()
  await page.keyboard.press('Enter')
  await expect(aviso).toHaveCount(0)
  await expect(dialogo(page).getByTestId('boton-confirmar-cobro')).toBeVisible()
})

// F5 enviarCobro: con C y 2 CUIT aptos, el efectivo no sale sin elegir con cuál se factura.
test('cobro errores: factura C con 2 CUIT sin elegir con cuál', async ({ page }) => {
  await cajaLista(page)
  await prepararCuitFacturable(page)
  const cuenta = await crearCuenta(page, { cuit: CUIT_FACTURABLE, nombre: `Carac cuit ${Date.now()}`, transferencia: true }, PIN_E2E)
  cuentas.push(cuenta)
  // El arnés tiene un solo CUIT facturable: la respuesta del backend se completa con un segundo.
  await page.route('**/api/caja/ticket/factura', async (route) => {
    const real = await route.fetch()
    const cuerpo = (await real.json()) as { cuits?: Array<{ cuit: string; razon_social: string }> }
    cuerpo.cuits = [...(cuerpo.cuits ?? []), { cuit: '20111111112', razon_social: 'Otro CUIT carac' }]
    await route.fulfill({ response: real, json: cuerpo })
  })
  await ticketConCoca(page)
  await alternarFacturaConMenu(page) // lienzo 64be: «Más › Factura en efectivo»
  await expect(page.getByTestId('ticket-factura-marca')).toBeVisible()
  await page.getByTestId('boton-cobrar').click()
  await dialogo(page).getByTestId('medio-efectivo').click()
  const selector = dialogo(page).getByTestId('selector-cuit-factura')
  await expect(selector).toBeVisible()
  await expect(selector.getByTestId('cuit-factura-elegido')).toHaveAttribute('data-cuit', '') // sin sugerido no hay ninguno elegido
  await campo(tramo(page, 0), 'recibido').fill('1500')
  await afirmarFalla(page, 'Elegí con qué CUIT se factura.', selector)
  await page.unroute('**/api/caja/ticket/factura')
  await tecla(page, 'Escape')
  await limpiarTicketSiExiste(page)
})
