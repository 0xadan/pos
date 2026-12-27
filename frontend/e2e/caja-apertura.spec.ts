// RF-20 (apertura del turno con fondo fijo; no se vende sin turno abierto),
// RF-63 (Más usados calculado al abrir), RF-59 (genéricos 01–06), sección 5
// (F «Fondo fijo (apertura)»; Esc / Alt+V cancelan), CP-46 (la F capturada
// recibe su acción solo en la caja), RNF-12 (importe entero; «20.000» no se
// entiende), criterio Acepta de T-PC1-09 (A1 sin turno ofrece F, A2 apertura
// auditada, A3 Más usados solo al abrir) y confirmaciones C4 (campo vacío,
// $0 a $100.000.000) y C5 (aviso + botón/atajo F; el modal no se abre solo).
// Plan T-PC1-09, "E2E". T-PC1-09.
//
// Es la única spec que abre turno (no hay cierre hasta T-PC1-18): corre en
// modo serial y primero por orden alfabético; el orden de las pruebas importa.
// La semilla e2e no tiene pesables ni ventas.
//
// Contrato de la pantalla que asume la spec (views/CajaPC.svelte y
// components/ModalFondoFijo.svelte):
//   - Título (heading) "Caja" (ayudas.tituloCaja).
//   - Sin turno: texto "Sin turno abierto" y botón "Abrir turno (F)"; nada de
//     data-testid="resumen-turno".
//   - Modal (T-DIS-04 carril B, lienzo FondoFijo): role="dialog" «Abrí el turno
//     para vender»; campo «¿Con cuánto efectivo arranca el cajón?» (vacío y con
//     foco al abrir) con el importe formateado adentro («$20.000»: los puntos
//     son miles, como en el cobro); atajos $10.000 / $20.000 / $30.000 y
//     teclado en pantalla; botón «Abrir turno con $20.000» (deshabilitado
//     mientras espera) y ✕ «Volver a la caja» (deshabilitada mientras espera;
//     Esc y Alt+V tampoco cierran); campo vacío → «Ingresá un importe válido»
//     sin pedir nada al backend; tocar fuera del campo no le saca el foco (PC
//     táctil, F4 ronda 1).
//   - Si no se pudo leer el turno: "No se pudo saber si la caja está
//     abierta."; Enter, F o el botón "Reintentar (Enter)" vuelven a leer.
//   - Con turno: data-testid="resumen-turno" con el fondo ("$20.000"), el
//     operador ("Dueño") y el dispositivo ("Caja PC").
//   - 409 turno_abierto: muestra "La caja ya está abierta." y pasa al resumen
//     sin reemparejar; el aviso se cierra con Esc o con «Cerrar».
//
// T-PC1-11 (regresión, RN-15): los importes se escriben con teclearHumano
// (120 ms entre teclas): 4 o más caracteres de un tirón + Enter serían una
// lectura del lector y el modal la ignoraría. Las aserciones no cambian.
import { expect, test, type Page, type Request } from '@playwright/test'
import {
  abrirEmparejada,
  cerrarTurnoPorAPI,
  escanearConLector,
  EAN_COCA,
  TITULO_CONSULTOR,
  contarTonosError,
  tonosError,
  asegurarCocaCola,
  asegurarTurnoAbierto,
  limpiarTicketSiExiste,
  teclearHumano,
  tituloCaja,
  esperarConectada,
  ATAJOS_FONDO,
  LABEL_FONDO_FIJO,
  TESTID_CERRAR_VENTANA,
  TITULO_ABRIR_TURNO,
} from './ayudas'
import { pausaHumana } from './caracterizacion-ayudas'

test.describe.configure({ mode: 'serial' })

// En el CI (un solo backend, specs en serie) una spec anterior puede dejar el turno abierto: esta parte de cero.
test.beforeAll(async ({ browser }) => {
  const page = await browser.newPage()
  try {
    await abrirEmparejada(page)
    await cerrarTurnoPorAPI(page)
  } finally {
    await page.close()
  }
})

const TXT_SIN_TURNO = 'La caja está cerrada'
const TXT_ILEGIBLE = 'Ingresá un importe válido'
const TXT_YA_ABIERTA = 'La caja ya está abierta.'
const TXT_ERROR_LECTURA = 'No se pudo saber si la caja está abierta.'
const TXT_GENERICO = 'Algo falló. Probá de nuevo.'
const RUTA_APERTURA = '/api/caja/turno/apertura'
function modal(page: Page) {
  return page.getByRole('dialog', { name: TITULO_ABRIR_TURNO })
}

function campoFondo(page: Page) {
  return modal(page).getByLabel(LABEL_FONDO_FIJO)
}

/** «Abrir turno» (lienzo 00f4: sin el importe). */
function botonConfirmar(page: Page) {
  return modal(page).getByTestId('fondo-confirmar')
}

function botonCerrar(page: Page) {
  return modal(page).getByTestId(TESTID_CERRAR_VENTANA)
}

function resumen(page: Page) {
  return page.getByTestId('resumen-turno')
}

/** Cuenta los POST de apertura que salen de la página. */
function contarAperturas(page: Page): { n: number } {
  const c = { n: 0 }
  page.on('request', (r: Request) => {
    if (r.method() === 'POST' && new URL(r.url()).pathname === RUTA_APERTURA) c.n++
  })
  return c
}

async function turnoDelBackend(page: Page): Promise<{ turno: null | { id: number; fondo_fijo_centavos: number } }> {
  const r = await page.request.get('/api/caja/turno')
  expect(r.status()).toBe(200)
  return r.json()
}

// RF-20 A1 C5: sin turno la caja lo dice, ofrece F y no hay venta.
test('caja: sin turno ofrece F', async ({ page }) => {
  await abrirEmparejada(page)
  await expect(tituloCaja(page)).toBeVisible()
  await expect(page.getByText(TXT_SIN_TURNO)).toBeVisible()
  await expect(page.getByRole('button', { name: 'Abrir turno', exact: true })).toBeVisible()
  await expect(resumen(page)).toHaveCount(0)
  await expect(modal(page)).toHaveCount(0) // C5: no se abre solo
  // U-089: también está en «Caja y turno».
  await page.getByRole('button', { name: 'Caja y turno' }).click()
  await expect(page.getByTestId('menu-item-abrir-turno')).toBeVisible()
  await page.keyboard.press('Escape')

  expect((await turnoDelBackend(page)).turno).toBeNull()
  const mu = await page.request.get('/api/caja/turno/mas-usados')
  expect(mu.status()).toBe(409)
  expect((await mu.json()).error.codigo).toBe('sin_turno')
})

// Sección 5 CP-46: la F solo abre el modal en la vista de caja.
test('caja: F en prueba-teclas no abre el modal', async ({ page }) => {
  await abrirEmparejada(page)
  await page.goto('/#/prueba-teclas')
  await expect(page.getByRole('heading', { name: 'Verificación de teclas' })).toBeVisible()
  await page.keyboard.press('f')
  await page.keyboard.press('Shift+F')
  await expect(modal(page)).toHaveCount(0)
  expect((await turnoDelBackend(page)).turno).toBeNull()

  await page.goto('/#/')
  await expect(tituloCaja(page)).toBeVisible()
  await expect(modal(page)).toHaveCount(0)
})

// RF-20 C4 C5 sección 5: F abre con el campo vacío y con foco; Esc y Alt+V
// cancelan sin abrir; el botón táctil también abre; recargar no lo abre solo.
test('caja: Esc cancela', async ({ page }) => {
  await abrirEmparejada(page)
  await expect(page.getByText(TXT_SIN_TURNO)).toBeVisible()

  await page.keyboard.press('f')
  await expect(modal(page)).toBeVisible()
  await expect(campoFondo(page)).toHaveValue('')
  await expect(campoFondo(page)).toBeFocused()
  await page.keyboard.press('Escape')
  await expect(modal(page)).toHaveCount(0)

  // Shift+F (o Bloq Mayús) también abre; Alt+V cancela.
  await page.keyboard.press('Shift+F')
  await expect(modal(page)).toBeVisible()
  await campoFondo(page).fill('500')
  await page.keyboard.press('Alt+v')
  await expect(modal(page)).toHaveCount(0)

  // Botón táctil; al reabrir, el campo vuelve vacío.
  await page.getByRole('button', { name: 'Abrir turno', exact: true }).click()
  await expect(modal(page)).toBeVisible()
  await expect(campoFondo(page)).toHaveValue('')
  await page.keyboard.press('Escape')
  await expect(modal(page)).toHaveCount(0)

  expect((await turnoDelBackend(page)).turno).toBeNull()
  await page.reload()
  await expect(page.getByText(TXT_SIN_TURNO)).toBeVisible()
  await expect(modal(page)).toHaveCount(0)
})

// RF-20 RNF-12, riesgo de miles: el campo muestra el importe con formato y
// los puntos son siempre miles («20.000» = $20.000, como en el cobro). Vacío
// no se entiende y no sale ningún pedido; las letras no entran (RN-15, modo
// Modal: tampoco son comandos).
test('caja: importe ilegible', async ({ page }) => {
  await abrirEmparejada(page)
  const aperturas = contarAperturas(page)
  await page.keyboard.press('f')
  await expect(modal(page)).toBeVisible()
  await campoFondo(page).fill('20.000')
  await expect(campoFondo(page)).toHaveValue('20.000')
  await expect(botonConfirmar(page)).toHaveText('Abrir turno')
  await campoFondo(page).fill('')
  await expect(botonConfirmar(page)).toHaveText('Abrir turno')
  await page.keyboard.press('Enter')
  await expect(modal(page).getByText(TXT_ILEGIBLE)).toBeVisible()
  await expect(modal(page)).toBeVisible()
  await campoFondo(page).pressSequentially('abc')
  await expect(campoFondo(page)).toHaveValue('')
  await expect(modal(page)).toBeVisible()
  await page.keyboard.press('Enter')
  await expect(modal(page).getByText(TXT_ILEGIBLE)).toBeVisible()
  expect(aperturas.n).toBe(0)
  await page.keyboard.press('Escape')
  await expect(modal(page)).toHaveCount(0)
  expect((await turnoDelBackend(page)).turno).toBeNull()
})

// RF-20, RN-15: con el turno y las teclas todavía cargando, F no se pierde y una
// lectura no avisa «Abrí la caja» hasta saber que está cerrada.
test('caja: F y una lectura mientras carga', async ({ page }) => {
  await abrirEmparejada(page)
  await esperarConectada(page)
  let soltar = () => {}
  const paso = new Promise<void>((r) => (soltar = r))
  for (const ruta of ['**/api/caja/turno', '**/api/caja/teclado']) {
    await page.route(ruta, async (r) => {
      await paso
      await r.continue()
    })
  }
  await page.reload()
  await expect(page.getByText('Cargando…')).toBeVisible()
  await page.keyboard.press('f')
  await escanearConLector(page, EAN_COCA)
  await page.keyboard.press('f')
  await expect(page.getByTestId('aviso-lector')).toHaveCount(0)
  await expect(modal(page)).toHaveCount(0)

  soltar()
  await expect(modal(page)).toBeVisible()
  await expect(campoFondo(page)).toHaveValue('')
  await expect(page.getByTestId('aviso-lector')).toContainText('Abrí la caja con F antes de escanear.')
  await page.keyboard.press('Escape')
  await expect(modal(page)).toHaveCount(0)
})

/** Recarga dejando el turno sin responder; `soltar` lo deja seguir y `fallar` lo corta. */
async function recargarSinTurno(page: Page): Promise<{ soltar: () => void; fallar: () => void }> {
  let resolver = (_ok: boolean) => {}
  const paso = new Promise<boolean>((r) => (resolver = r))
  await page.route('**/api/caja/turno', async (r) => {
    if (await paso) await r.continue()
    else await r.abort()
  })
  const teclas = page.waitForResponse('**/api/caja/teclado')
  await page.reload()
  await teclas
  await expect(page.getByText('Cargando…')).toBeVisible()
  return { soltar: () => resolver(true), fallar: () => resolver(false) }
}

// RF-20, RN-15: si la carga falla, lo leído mientras tanto no entra y se dice por qué, con un solo tono.
test('caja: la carga falla con lecturas en cola', async ({ page }) => {
  await contarTonosError(page)
  await abrirEmparejada(page)
  await esperarConectada(page)
  const carga = await recargarSinTurno(page)
  for (let i = 0; i < 3; i++) {
    await pausaHumana(page)
    await escanearConLector(page, EAN_COCA)
  }
  await expect(page.getByText('Cargando la caja…')).toBeVisible()
  expect(await tonosError(page)).toBe(0)

  carga.fallar()
  await expect(page.getByTestId('aviso-lector')).toHaveText('No se cargó la caja. Reintentá y escaneá de nuevo. No entraron 3 productos.')
  await expect(page.getByText(TXT_ERROR_LECTURA)).toBeVisible()
  // Un solo tono de error (son dos notas: dos osciladores).
  expect(await tonosError(page)).toBe(2)

  // Una lectura posterior al error tampoco dice «Abrí la caja».
  await pausaHumana(page)
  await escanearConLector(page, EAN_COCA)
  await expect(page.getByTestId('aviso-lector')).toHaveText('No se cargó la caja. Reintentá y escaneá de nuevo.')
  await expect.poll(() => tonosError(page)).toBe(4)
})

// RF-20: la F guardada no abre nada si después hubo un Esc, un clic o una ventana abierta.
test('caja: F descartada mientras carga', async ({ page }) => {
  await abrirEmparejada(page)
  await esperarConectada(page)
  for (const descartar of [() => page.keyboard.press('Escape'), () => page.mouse.click(5, 400)]) {
    const carga = await recargarSinTurno(page)
    await page.keyboard.press('f')
    await descartar()
    carga.soltar()
    await expect(page.getByText(TXT_SIN_TURNO)).toBeVisible()
    await expect(modal(page)).toHaveCount(0)
    await page.unroute('**/api/caja/turno')
  }

  // Consultor (V) abierto cuando termina la carga: queda él solo.
  const carga = await recargarSinTurno(page)
  await page.keyboard.press('v')
  const consultor = page.getByRole('dialog', { name: TITULO_CONSULTOR })
  await expect(consultor).toBeVisible()
  await page.keyboard.press('f')
  carga.soltar()
  await expect(page.getByText(TXT_SIN_TURNO)).toBeVisible()
  await expect(consultor).toBeVisible()
  await expect(modal(page)).toHaveCount(0)
})

// F4 ronda 1 (PC táctil): tocar el botón de abrir con el campo vacío muestra
// el error y el campo sigue con el foco: lo tecleado entra. Tocar el título,
// el fondo, un atajo o el teclado en pantalla tampoco le saca el foco.
test.describe('caja: táctil', () => {
  test.use({ hasTouch: true })

  test('caja: el campo conserva el foco al tocar', async ({ page }) => {
    await abrirEmparejada(page)
    const aperturas = contarAperturas(page)
    await page.keyboard.press('f')
    await expect(campoFondo(page)).toBeFocused()

    await botonConfirmar(page).tap()
    await expect(modal(page).getByText(TXT_ILEGIBLE)).toBeVisible()
    await expect(campoFondo(page)).toBeFocused()
    await page.keyboard.type('5')
    await expect(campoFondo(page)).toHaveValue('5')

    // Con el mouse (también en la PC del local) pasa lo mismo.
    await modal(page).getByRole('heading', { name: TITULO_ABRIR_TURNO }).tap()
    await expect(campoFondo(page)).toBeFocused()
    await page.mouse.click(5, 5) // velo, fuera del cuadro
    await expect(campoFondo(page)).toBeFocused()
    await expect(modal(page)).toBeVisible()
    await page.keyboard.type('0')
    await expect(campoFondo(page)).toHaveValue('50')
    await expect(campoFondo(page)).toBeFocused()
    await modal(page).getByRole('button', { name: ATAJOS_FONDO[2] }).tap()
    await expect(campoFondo(page)).toHaveValue('30.000')
    await expect(modal(page).getByRole('button', { name: ATAJOS_FONDO[2] })).toHaveAttribute('aria-pressed', 'true')
    await expect(campoFondo(page)).toBeFocused()
    await page.keyboard.press('Backspace')
    await expect(campoFondo(page)).toHaveValue('3.000')
    await expect(modal(page).getByRole('button', { name: ATAJOS_FONDO[2] })).toHaveAttribute('aria-pressed', 'false')

    // Tocar el campo no lo bloquea (sigue editable).
    await campoFondo(page).tap()
    await expect(campoFondo(page)).toBeFocused()
    expect(aperturas.n).toBe(0)

    await botonCerrar(page).tap()
    await expect(modal(page)).toHaveCount(0)
    expect((await turnoDelBackend(page)).turno).toBeNull()
  })
})

// F4 ronda 1: mientras la apertura espera respuesta, Esc, Alt+V y «Cancelar»
// no cierran el modal. Si el backend falla, el error se ve con el campo
// enfocado. El POST se retiene y se responde con un 500 simulado: no llega al
// backend.
test('caja: mientras espera no se cierra', async ({ page }) => {
  await abrirEmparejada(page)
  let soltar: () => void = () => {}
  const retenido = new Promise<void>((r) => (soltar = r))
  await page.route('**' + RUTA_APERTURA, async (r) => {
    await retenido
    await r.fulfill({ status: 500, contentType: 'application/json', body: '' })
  })

  await page.keyboard.press('f')
  await teclearHumano(campoFondo(page), '1000')
  const pedido = page.waitForRequest((r) => new URL(r.url()).pathname === RUTA_APERTURA)
  await page.keyboard.press('Enter')
  await pedido
  await expect(botonConfirmar(page)).toBeDisabled()
  await expect(botonCerrar(page)).toBeDisabled()
  await page.keyboard.press('Escape')
  await page.keyboard.press('Alt+v')
  await expect(modal(page)).toBeVisible()

  soltar()
  await expect(modal(page).getByText(TXT_GENERICO)).toBeVisible()
  await expect(modal(page)).toBeVisible()
  await expect(campoFondo(page)).toBeFocused()
  await expect(campoFondo(page)).toHaveValue('1.000')
  await expect(botonCerrar(page)).toBeEnabled()
  await page.unroute('**' + RUTA_APERTURA)

  await page.keyboard.press('Escape')
  await expect(modal(page)).toHaveCount(0)
  expect((await turnoDelBackend(page)).turno).toBeNull()
})

// F4 ronda 1: si no se pudo leer el turno, Enter o F reintentan (F no abre el
// modal). La lectura se hace fallar con page.route.
test('caja: Enter o F reintentan la lectura', async ({ page }) => {
  await abrirEmparejada(page)
  for (const tecla of ['Enter', 'f']) {
    await page.route('**/api/caja/turno', (r) => r.abort())
    await page.reload()
    await expect(page.getByText(TXT_ERROR_LECTURA)).toBeVisible()
    await esperarConectada(page)
    await page.unroute('**/api/caja/turno')
    await expect(page.getByText(TXT_ERROR_LECTURA)).toBeVisible()

    await page.keyboard.press(tecla)
    await expect(page.getByText(TXT_SIN_TURNO)).toBeVisible()
    await expect(page.getByText(TXT_ERROR_LECTURA)).toHaveCount(0)
    await expect(modal(page)).toHaveCount(0)
  }
})

// RF-20 A2, decisión 9: 20000 se ve como $20.000 adentro del campo; dos Enter seguidos hacen un
// solo POST; queda el resumen y sobrevive a recargar; F ya no abre el modal.
test('caja: abre con $20.000', async ({ page }) => {
  await abrirEmparejada(page)
  const aperturas = contarAperturas(page)
  await page.keyboard.press('f')
  await expect(campoFondo(page)).toBeFocused()
  await teclearHumano(campoFondo(page), '20000')
  await expect(campoFondo(page)).toHaveValue('20.000')
  await expect(botonConfirmar(page)).toHaveText('Abrir turno')
  await expect(modal(page).getByRole('button', { name: ATAJOS_FONDO[1] })).toHaveAttribute('aria-pressed', 'true')

  const respuesta = page.waitForResponse((r) => new URL(r.url()).pathname === RUTA_APERTURA)
  await page.keyboard.press('Enter')
  await page.keyboard.press('Enter')
  expect((await respuesta).status()).toBe(201)

  await expect(resumen(page)).toBeVisible()
  await expect(modal(page)).toHaveCount(0)
  await expect(resumen(page)).toContainText('$20.000')
  await expect(resumen(page)).toContainText('Dueño')
  await expect(resumen(page)).toContainText('Caja PC')
  await expect(page.getByText(TXT_SIN_TURNO)).toHaveCount(0)
  await expect(page.getByRole('button', { name: 'Abrir turno', exact: true })).toHaveCount(0)
  expect(aperturas.n).toBe(1)

  const t = (await turnoDelBackend(page)).turno
  expect(t?.fondo_fijo_centavos).toBe(2_000_000)

  await page.reload()
  await expect(resumen(page)).toBeVisible()
  await expect(resumen(page)).toContainText('$20.000')
  await page.keyboard.press('f')
  await expect(modal(page)).toHaveCount(0)
  expect(aperturas.n).toBe(1)
})

// RF-20, decisión 9: una pestaña que todavía cree que no hay turno confirma,
// recibe 409, avisa «La caja ya está abierta.» y pasa al resumen sin
// reemparejar. Su primera lectura del turno se simula vieja ({"turno":null}).
// F4 ronda 1: el aviso se cierra con Esc o con «Cerrar».
async function confirmarConTurnoViejo(b: Page): Promise<void> {
  await b.route('**/api/caja/turno', (r) =>
    r.fulfill({ status: 200, contentType: 'application/json', body: '{"turno":null}' }),
  )
  await b.goto('/')
  await expect(tituloCaja(b)).toBeVisible()
  await expect(b.getByText(TXT_SIN_TURNO)).toBeVisible()
  await b.keyboard.press('f')
  await expect(campoFondo(b)).toBeFocused()
  await teclearHumano(campoFondo(b), '15000')
  await b.unroute('**/api/caja/turno')

  const respuesta = b.waitForResponse((r) => new URL(r.url()).pathname === RUTA_APERTURA)
  await b.keyboard.press('Enter')
  expect((await respuesta).status()).toBe(409)
  await expect(b.getByText(TXT_YA_ABIERTA)).toBeVisible()
  await expect(resumen(b)).toBeVisible()
  await expect(resumen(b)).toContainText('$20.000')
  await expect(b.getByRole('button', { name: 'Emparejar' })).toHaveCount(0)
}

test('caja: otra pestaña recibe 409', async ({ page, context }) => {
  await abrirEmparejada(page)
  await expect(resumen(page)).toBeVisible()

  const b = await context.newPage()
  await confirmarConTurnoViejo(b)
  await b.keyboard.press('Escape')
  await expect(b.getByText(TXT_YA_ABIERTA)).toHaveCount(0)
  await expect(resumen(b)).toBeVisible()

  await confirmarConTurnoViejo(b)
  await b.getByTestId('aviso-caja').getByRole('button', { name: /^Cerrar/ }).click()
  await expect(b.getByText(TXT_YA_ABIERTA)).toHaveCount(0)
  await expect(resumen(b)).toBeVisible()
  await b.close()

  // Sigue siendo el turno de $20.000.
  expect((await turnoDelBackend(page)).turno?.fondo_fijo_centavos).toBe(2_000_000)
})

// RF-63 A3 RF-59: sin ventas ni pesables en la semilla, la lista del turno son
// los genéricos 01–06 en orden.
test('caja: Más usados al abrir', async ({ page }) => {
  await abrirEmparejada(page)
  const t = (await turnoDelBackend(page)).turno
  expect(t).not.toBeNull()
  const r = await page.request.get('/api/caja/turno/mas-usados')
  expect(r.status()).toBe(200)
  const m = (await r.json()) as {
    turno_id: number
    productos: Array<{ posicion: number; tipo: string; codigo_generico: string | null; plu: number | null; activo: boolean }>
  }
  expect(m.turno_id).toBe(t?.id)
  // Lo vendido por otras specs del mismo backend se suma después de los genéricos (RF-63): se miran los seis primeros.
  const fijos = m.productos.slice(0, 6)
  expect(fijos.map((p) => p.codigo_generico)).toEqual(['01', '02', '03', '04', '05', '06'])
  expect(fijos.map((p) => p.posicion)).toEqual([1, 2, 3, 4, 5, 6])
  for (const p of fijos) {
    expect(p.tipo).toBe('PRECIO_LIBRE')
    expect(p.plu).toBeNull()
    expect(p.activo).toBe(true)
  }
})

// RF-20: con la caja abierta, lo leído mientras carga entra al ticket sin ningún aviso.
test('caja: una lectura mientras carga entra al ticket', async ({ page }) => {
  await abrirEmparejada(page)
  await asegurarTurnoAbierto(page)
  await asegurarCocaCola(page)
  await limpiarTicketSiExiste(page)
  await esperarConectada(page)
  let soltar = () => {}
  const paso = new Promise<void>((r) => (soltar = r))
  await page.route('**/api/caja/turno', async (r) => {
    await paso
    await r.continue()
  })
  await page.reload()
  await expect(page.getByText('Cargando…')).toBeVisible()
  await escanearConLector(page, EAN_COCA)
  soltar()
  await expect(page.getByTestId('ticket-item')).toHaveCount(1)
  await expect(page.getByTestId('aviso-lector')).toHaveCount(0)
  await limpiarTicketSiExiste(page)
})

// RF-20: con la caja abierta, la F apretada mientras carga no hace nada.
test('caja: F mientras carga con la caja abierta', async ({ page }) => {
  await abrirEmparejada(page)
  await asegurarTurnoAbierto(page)
  await esperarConectada(page)
  const carga = await recargarSinTurno(page)
  await page.keyboard.press('f')
  carga.soltar()
  await expect(resumen(page)).toBeVisible()
  await expect(modal(page)).toHaveCount(0)
})

// Al salir de la caja con lecturas en cola, no se agregan después.
test('caja: salir con lecturas en cola no las agrega', async ({ page }) => {
  await abrirEmparejada(page)
  await asegurarTurnoAbierto(page)
  await asegurarCocaCola(page)
  await limpiarTicketSiExiste(page)
  await esperarConectada(page)
  let escaneos = 0
  page.on('request', (r) => {
    if (new URL(r.url()).pathname === '/api/caja/ticket/escanear') escaneos++
  })
  const carga = await recargarSinTurno(page)
  await escanearConLector(page, EAN_COCA)
  await page.goto('/#/prueba-teclas')
  await expect(page.getByRole('heading', { name: 'Verificación de teclas' })).toBeVisible()
  const turnoLeido = page.waitForResponse('**/api/caja/turno')
  carga.soltar()
  await turnoLeido
  await page.goto('/#/')
  await expect(resumen(page)).toBeVisible()
  await expect(page.getByTestId('ticket-item')).toHaveCount(0)
  expect(escaneos).toBe(0)
})
