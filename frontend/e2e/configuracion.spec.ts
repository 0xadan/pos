// T-PC1-24: pantalla #/configuracion. Acepta (impresion_modo con PIN, rige en
// el cobro siguiente y persiste), flags de etapas futuras, sin cambios, atajo
// prohibido, genéricos, CUIT y cuenta Manual.
// RN-21, RNF-10, RF-07, RF-27, RF-47, RF-59, RN-15, CP-46, @PC-1 HU-04.
// El backend usa una copia temporal de config/ (servidor.sh). Cada prueba deja
// la configuración como estaba: las specs comparten el backend.
//
// Contrato de pantalla que asume la spec:
//   - CajaPC: enlace «Configuración» (href="#/configuracion"). La vista tiene
//     título «Configuración» y enlace «Volver a la caja» (barra lateral); una sección por vez con la
//     sub-navegación «Secciones» (T-DIS-06, decisión 3; ayudas `irAConfiguracion` y `seccionDeRegion`).
//   - Cada parte es una región (<section aria-label>): «Fiado, precios y stock»,
//     «Impresión», «Atajos», «Genéricos», «CUITs», «Cuentas de cobro».
//   - Resultado de guardar: role="status" en la región, «Guardado.» o «No hay
//     cambios para guardar.» (sin pedir PIN).
//   - PIN: ventanita «PIN del Dueño» de la caja (T-DIS-06): campo «PIN del Dueño», «Aceptar» y ✕.
//     PIN incorrecto: la ventanita sigue, con role="alert".
//   - Impresión: chips «Modo de impresión» (Preguntar|Siempre|Nunca, role="radio"), «Guardar · PIN» (T-DIS-06).
//   - Fiado, Precios y stock, Caja y teclas, Cuentas de cobro y Asistente e IA: data-testid="flag-<clave>" por flag (impresion_* van en
//     Impresión); los no editables ya no se muestran (lienzo 00f4). «Guardar · PIN».
//   - Cuentas de cobro: «Cuenta nueva» abre «Nueva cuenta de cobro»; elegir una cuenta abre su ficha.
//   - Atajos: data-testid="atajo-<accion>" con un campo de texto (solo
//     lectura) que captura la tecla apretada; rechazo en role="alert" de la
//     región. Una lectura del lector no cambia el campo y suena el error.
//   - Genéricos: data-testid="generico-<codigo>" con «Nombre», «Margen
//     estimado (%)» y «Guardar».
//   - Facturación y tope: ventana «Nuevo CUIT» con «CUIT», «Razón social», «Agregar».
//   - Cuentas de cobro: ventana «Nueva cuenta de cobro» con «Nombre», select «Negocio que factura» (valor = CUIT), casilla
//     «Transferencia», «Agregar».
import { expect, test, type Locator, type Page } from '@playwright/test'
import {
  EAN_COCA,
  MS_HUMANO,
  ORIGEN,
  PIN_E2E,
  abrirEmparejada,
  duenoSinVerificar,
  asegurarCocaCola,
  asegurarTurnoAbierto,
  contarTonosError,
  escanearConLector,
  leerImpresoraFalsa,
  limpiarTicketSiExiste,
  tituloCaja,
  tonosError,
  esperarConectada,
  irAConfiguracion as irAConfiguracionGestion,
  irASeccionConfiguracion,
  RUTA_GESTION,
  seccionDeRegion,
  LABEL_PIN,
  NOMBRE_ACEPTAR_PIN,
  TITULO_COBRO, elegirMedio, NOMBRE_IMPRIMIR,} from './ayudas'

test.describe.configure({ mode: 'serial' })

const PIN_MALO = PIN_E2E === '0000' ? '1111' : '0000'
const CUIT = '20111111112'
const CUENTA = 'Cuenta Config e2e'

interface SeccionE2E {
  huella: string
  valores: Record<string, unknown>
}

async function seccion(page: Page, nombre: string): Promise<SeccionE2E> {
  const r = await page.request.get('/api/configuracion')
  expect(r.status()).toBe(200)
  return ((await r.json()) as Record<string, SeccionE2E>)[nombre]
}

// T-DIS-06: una sección por vez; se entra a la que muestra la región.
async function irAConfiguracion(page: Page, regionNombre: string): Promise<void> {
  // Vale el nombre de la región o el id de la sección (las secciones nuevas de T-DIS-10 se piden por id).
  let seccion: string
  try {
    seccion = seccionDeRegion(regionNombre)
  } catch {
    seccion = regionNombre
  }
  await irAConfiguracionGestion(page, seccion)
}

const region = (page: Page, nombre: string) => page.getByRole('region', { name: nombre, exact: true })
const dialogoPin = (page: Page) => page.getByRole('dialog', { name: 'PIN del Dueño' })

async function confirmarPin(page: Page, pin = PIN_E2E): Promise<void> {
  const d = dialogoPin(page)
  await expect(d).toBeVisible()
  await d.getByLabel(LABEL_PIN, { exact: true }).fill(pin)
  await d.getByRole('button', { name: NOMBRE_ACEPTAR_PIN, exact: true }).click()
}

async function guardarSinCambios(page: Page, r: Locator): Promise<void> {
  // Lienzo 00f4: sin cambios, «Guardar» está inactivo (antes avisaba «No hay cambios para guardar.»).
  await expect(r.getByRole('button', { name: 'Guardar' })).toBeDisabled()
  await expect(dialogoPin(page)).toHaveCount(0)
}

/** ADR 0133: el primer PIN bueno deja al Dueño verificado; los guardados siguientes no vuelven a mostrar la ventana. */
function pinUnaVez(page: Page): () => Promise<void> {
  let verificado = false
  return async () => {
    if (!verificado) await confirmarPin(page)
    verificado = true
  }
}

/** Los diálogos de cuenta conservan el aviso «No hay cambios para guardar.» (su «Guardar» no se apaga). */
async function abrirCobro(page: Page): Promise<Locator> {
  await expect(page.getByLabel('Código')).toBeFocused()
  await escanearConLector(page, EAN_COCA)
  await expect(page.getByTestId('ticket-total')).toHaveText('$1.500')
  await page.waitForTimeout(MS_HUMANO)
  await page.keyboard.press(' ')
  const modal = page.getByRole('dialog', { name: TITULO_COBRO })
  await expect(modal).toBeVisible()
  await page.waitForTimeout(MS_HUMANO)
  await elegirMedio(page, 'EFECTIVO')
  await page.waitForTimeout(MS_HUMANO)
  await page.keyboard.press('j')
  return modal
}

async function prepararCaja(page: Page): Promise<void> {
  await abrirEmparejada(page)
  await asegurarTurnoAbierto(page)
  await asegurarCocaCola(page)
  await limpiarTicketSiExiste(page)
  await page.reload()
  await expect(page.getByTestId('resumen-turno')).toBeVisible()
  await esperarConectada(page)
}

test.afterAll(async ({ browser }) => {
  const page = await browser.newPage()
  try {
    await abrirEmparejada(page)
    const f = await seccion(page, 'flags')
    const r = await page.request.put('/api/configuracion/flags', {
      headers: { Origin: ORIGEN },
      data: {
        huella: f.huella,
        pin: PIN_E2E,
        valores: { ...f.valores, impresion_modo: 'preguntar', impresion_default: 'no_imprimir' },
      },
    })
    expect(r.status()).toBe(200)
    await limpiarTicketSiExiste(page)
  } finally {
    await page.close()
  }
})

// Acepta T-PC1-24: PIN malo no cambia; PIN bueno cambia, rige en el cobro
// siguiente sin reiniciar y sigue al recargar. RN-21 RF-47 @PC-1 HU-04.
test('configuracion: impresion_modo preguntar → siempre con PIN rige en el cobro y persiste', async ({ page }) => {
  await prepararCaja(page)

  // Control: en «preguntar» el cobro ofrece imprimir.
  const antesModal = await abrirCobro(page)
  await expect(antesModal.getByRole('checkbox', { name: NOMBRE_IMPRIMIR })).toBeEnabled()
  await page.keyboard.press('Escape')
  await expect(antesModal).toHaveCount(0)
  await limpiarTicketSiExiste(page)

  // Lienzo 64be: la impresión es una tarjeta de «Local y equipos» (un solo «Guardar · PIN»).
  await irAConfiguracion(page, 'Local y equipos')
  const imp = region(page, 'Local y equipos')
  const modo = imp.getByTestId('chips-impresion-modo')
  await expect(modo.getByTestId('chips-impresion-modo-preguntar')).toBeChecked()
  await guardarSinCambios(page, imp)

  await modo.getByTestId('chips-impresion-modo-siempre').check()
  await imp.getByRole('button', { name: 'Guardar' }).click()
  await confirmarPin(page, PIN_MALO)
  await expect(dialogoPin(page).getByRole('alert')).toBeVisible()
  expect((await seccion(page, 'flags')).valores.impresion_modo).toBe('preguntar')

  await confirmarPin(page)
  await expect(dialogoPin(page)).toHaveCount(0)
  await expect(imp.getByRole('status').filter({ hasText: 'Guardado.' })).toBeVisible()
  expect((await seccion(page, 'flags')).valores.impresion_modo).toBe('siempre')

  await page.reload()
  await expect(page.getByTestId('chips-impresion-modo-siempre')).toBeChecked()

  await page.getByTestId('volver-a-la-caja').click()
  await expect(tituloCaja(page)).toBeVisible()
  const modal = await abrirCobro(page)
  await expect(modal.getByRole('checkbox', { name: NOMBRE_IMPRIMIR })).toBeChecked()
  await expect(modal.getByRole('checkbox', { name: NOMBRE_IMPRIMIR })).toBeDisabled()
  const antes = leerImpresoraFalsa().length
  await page.waitForTimeout(MS_HUMANO)
  const resp = page.waitForResponse((r) => new URL(r.url()).pathname === '/api/caja/ticket/cobrar')
  await page.keyboard.press('Enter')
  const cobro = await resp
  expect(cobro.status()).toBe(200)
  expect(cobro.request().postDataJSON()).toMatchObject({ imprimir: true })
  await expect(modal).toHaveCount(0)
  await expect
    .poll(() => leerImpresoraFalsa().subarray(antes).includes(Buffer.from('Coca-Cola', 'latin1')), { timeout: 15_000 })
    .toBe(true)
})

// RNF-10: flags de etapas futuras visibles y deshabilitados; guardar sin
// cambios no pide PIN.
test('configuracion: flags de etapas futuras deshabilitados y guardar sin cambios sin PIN', async ({ page }) => {
  await abrirEmparejada(page)
  // Lienzo 00f4: ya no hay bloque «Solo lectura»; las llaves de etapas futuras no se muestran ni se editan.
  for (const seccion of ['cuentas-de-cobro', 'balanza']) {
    await irAConfiguracionGestion(page, seccion)
    await expect(page.getByTestId('flags-solo-lectura')).toHaveCount(0)
    await expect(page.getByTestId('flag-balanza_serie_enabled')).toHaveCount(0)
  }
  await irAConfiguracionGestion(page, 'fiado')
  const op = region(page, 'Fiado, precios y stock')
  await expect(op.getByTestId('flag-fiado_enabled').getByRole('switch')).toBeEnabled()
  await guardarSinCambios(page, op)
})

// CP-46 RF-27 RN-15: no se asigna una tecla prohibida ni la del lector; un
// choque lo rechaza el backend y no se guarda.
test('configuracion: CP-46 atajo prohibido rechazado y el lector no asigna teclas', async ({ page }) => {
  await contarTonosError(page)
  await abrirEmparejada(page)
  await irAConfiguracion(page, 'Atajos')
  const at = region(page, 'Atajos')
  const campo = at.getByTestId('atajo-retiro').getByRole('button', { name: /^Cambiar la tecla de/ })
  const tecla_ = at.getByTestId('atajo-retiro').getByTestId('atajo-tecla')
  await expect(tecla_).toHaveText('R')
  const huella = (await seccion(page, 'atajos')).huella

  for (const tecla of ['F12', 'k']) {
    await campo.focus()
    await page.waitForTimeout(MS_HUMANO)
    await page.keyboard.press(tecla)
    await expect(at.getByRole('alert')).toContainText(tecla.toUpperCase())
    await expect(tecla_).toHaveText('R')
  }

  const errores = await tonosError(page)
  await campo.focus()
  await page.waitForTimeout(MS_HUMANO)
  await escanearConLector(page, EAN_COCA)
  await expect(tecla_).toHaveText('R')
  await expect.poll(() => tonosError(page)).toBeGreaterThan(errores)

  await page.waitForTimeout(MS_HUMANO)
  await page.keyboard.press('y') // ya es de pago a proveedores
  await expect(at.getByRole('alert')).toContainText('Y')
  await expect(tecla_).toHaveText('R') // avisa y no la cambia
  expect((await seccion(page, 'atajos')).huella).toBe(huella)
})

// RF-59 RN-17 RN-20 RN-21: genérico editado con PIN.
test('configuracion: genérico 02 editado con PIN', async ({ page }) => {
  await abrirEmparejada(page)
  const lista = async () => {
    const r = await page.request.get('/api/configuracion/genericos')
    expect(r.status()).toBe(200)
    return (await r.json()) as Array<{ codigo: string; nombre: string; categoria_id: number; margen_estimado_pb: number }>
  }
  const original = (await lista()).find((g) => g.codigo === '02')!
  // Lienzo desde cero: los genéricos se manejan en Productos › Genéricos; la ruta vieja de Configuración lleva ahí.
  await page.goto('/#/configuracion/genericos')
  await expect(page).toHaveURL(/#\/productos\/genericos$/)
  await page.getByRole('link', { name: `Editar ${original.nombre}`, exact: true }).click()
  const ficha = page.getByTestId('ficha-generico')
  await expect(ficha.getByLabel('Nombre en la caja')).toHaveValue(original.nombre)
  try {
    await ficha.getByLabel('Nombre en la caja').fill('Pan francés e2e')
    await ficha.getByLabel('Margen estimado').fill('35')
    // El PIN va en la ficha solo si el Dueño no está ya verificado.
    const pin = ficha.getByTestId('generico-pin')
    if (await pin.isVisible()) await pin.fill(PIN_E2E)
    await ficha.getByRole('button', { name: 'Guardar', exact: true }).click()
    await expect(ficha.getByText('Genérico guardado.')).toBeVisible()
    await expect
      .poll(async () => (await lista()).find((g) => g.codigo === '02'))
      .toMatchObject({ nombre: 'Pan francés e2e', margen_estimado_pb: 3500 })
  } finally {
    const r = await page.request.put('/api/configuracion/genericos/02', {
      headers: { Origin: ORIGEN },
      data: {
        nombre: original.nombre,
        categoria_id: original.categoria_id,
        margen_estimado_pb: original.margen_estimado_pb,
        pin: PIN_E2E,
      },
    })
    expect(r.status()).toBe(200)
  }
})

// RF-07 RN-21: alta de CUIT y de cuenta Manual desde la pantalla.
test('configuracion: alta de CUIT y cuenta Manual con PIN', async ({ page }) => {
  await abrirEmparejada(page)
  await irAConfiguracion(page, 'facturacion')
  const cuentas = async () => {
    const r = await page.request.get('/api/cuentas-cobro')
    return ((await r.json()) as { cuentas: Array<{ id: number; nombre: string; cuit: string; tipo: string; admite_transferencia: boolean }> }).cuentas
  }
  try {
    const cu = region(page, 'Facturación y tope')
    await cu.getByTestId('cuit-agregar').click()
    const altaCuit = page.getByRole('dialog', { name: 'Nuevo CUIT' })
    await altaCuit.getByLabel('CUIT', { exact: true }).fill(CUIT)
    await altaCuit.getByLabel('Razón social').fill('Titular Config e2e')
    await altaCuit.getByRole('button', { name: 'Agregar · PIN', exact: true }).click()
    await confirmarPin(page)
    await expect(dialogoPin(page)).toHaveCount(0)
    await expect(cu.getByText('Titular Config e2e').first()).toBeVisible()

    await irASeccionConfiguracion(page, seccionDeRegion('Cuentas de cobro'))
    const cc = region(page, 'Cuentas de cobro')
    await cc.getByRole('button', { name: 'Cuenta nueva' }).click()
    const alta = page.getByRole('dialog', { name: 'Nueva cuenta de cobro' })
    await expect(alta.getByLabel('Nombre', { exact: true })).toBeFocused()
    await alta.getByLabel('Nombre', { exact: true }).fill(CUENTA)
    await alta.getByLabel('Negocio que factura').selectOption(CUIT)
    await alta.getByRole('checkbox', { name: 'Transferencia' }).check()
    await duenoSinVerificar(page) // ADR 0133: el PIN del CUIT lo había dejado verificado.
    await alta.getByRole('button', { name: 'Agregar · PIN' }).click()
    await confirmarPin(page)
    await expect(dialogoPin(page)).toHaveCount(0)
    await expect(alta).toHaveCount(0)
    await expect(cc.getByText(CUENTA)).toBeVisible()
    expect((await cuentas()).find((c) => c.nombre === CUENTA)).toMatchObject({
      cuit: CUIT,
      tipo: 'MANUAL',
      admite_transferencia: true,
    })

    // RN-16 RF-07: en la ficha no se cambia el CUIT; sin cambios «Guardar» está inactivo.
    const fila = cc.getByRole('listitem').filter({ hasText: CUENTA })
    await expect(fila.getByTestId('detalle-cuenta')).toContainText('transferencia a mano')
    await expect(fila.getByTestId('insignia-cuenta')).toHaveText('A mano')
    await fila.getByRole('button').click()
    const ficha = cc.getByTestId('cuenta-ficha')
    await expect(ficha.getByLabel('Negocio que factura')).toBeDisabled()
    await expect(cc.getByTestId('cuenta-guardar')).toBeDisabled()
  } finally {
    const op = { headers: { Origin: ORIGEN }, data: { pin: PIN_E2E } }
    for (const c of (await cuentas()).filter((c) => c.nombre === CUENTA)) {
      await page.request.post(`/api/cuentas-cobro/${c.id}/baja`, op)
    }
    await page.request.post(`/api/cuits/${CUIT}/baja`, op)
  }
})

// RF-07 RN-21 (M103): sin ningún CUIT, «Cuenta nueva» deja cargarlo ahí mismo y vuelve con ese negocio elegido; el
// nombre y el negocio se revisan antes de pedir el PIN. Los CUIT y las cuentas se responden acá: la base e2e ya trae.
test('configuracion: «Cuenta nueva» sin ningún CUIT cargado', async ({ page }) => {
  let cuits: Array<{ cuit: string; razon_social: string; activo: boolean }> = []
  let creada: Record<string, unknown> | null = null
  await page.route(/\/api\/cuits(\?|$)/, async (ruta) => {
    if (ruta.request().method() === 'POST') {
      cuits = [{ cuit: CUIT, razon_social: 'Titular Config e2e', activo: true }]
      return ruta.fulfill({ status: 201, json: cuits[0] })
    }
    return ruta.fulfill({ json: { cuits } })
  })
  await page.route('**/api/cuentas-cobro', async (ruta) => {
    if (ruta.request().method() !== 'POST') return ruta.continue()
    creada = ruta.request().postDataJSON() as Record<string, unknown>
    return ruta.fulfill({ status: 201, json: {} })
  })
  await abrirEmparejada(page)
  await irAConfiguracion(page, 'cuentas-de-cobro')
  await region(page, 'Cuentas de cobro').getByRole('button', { name: 'Cuenta nueva' }).click()
  const alta = page.getByRole('dialog', { name: 'Nueva cuenta de cobro' })
  await expect(alta).toContainText('Primero cargá el CUIT que factura.')
  await alta.getByRole('button', { name: 'CUIT nuevo' }).click()

  const altaCuit = page.getByRole('dialog', { name: 'Nuevo CUIT' })
  // Con un CUIT mal escrito el cursor queda en el campo y el error debajo.
  await altaCuit.getByLabel('CUIT', { exact: true }).fill('123')
  await altaCuit.getByRole('button', { name: 'Agregar · PIN', exact: true }).click()
  await expect(altaCuit.getByText('Escribí los 11 números del CUIT.')).toBeVisible()
  await expect(altaCuit.getByLabel('CUIT', { exact: true })).toBeFocused()
  await altaCuit.getByLabel('CUIT', { exact: true }).fill('20-11111111-2')
  await altaCuit.getByLabel('Razón social').fill('Titular Config e2e')
  await altaCuit.getByRole('button', { name: 'Agregar · PIN', exact: true }).click()
  await confirmarPin(page)
  await expect(altaCuit).toHaveCount(0)
  await expect(alta.getByLabel('Negocio que factura')).toHaveValue(CUIT)

  // Falta el nombre: lo dice en el campo y no pide el PIN.
  await alta.getByRole('button', { name: 'Agregar · PIN' }).click()
  await expect(alta.getByText('Escribí el nombre de la cuenta.')).toBeVisible()
  await alta.getByLabel('Negocio que factura').selectOption('')
  await alta.getByRole('button', { name: 'Agregar · PIN' }).click()
  await expect(alta.getByText('Elegí el negocio que factura.')).toBeVisible()
  await expect(dialogoPin(page)).toHaveCount(0)

  await alta.getByLabel('Nombre', { exact: true }).fill(CUENTA)
  await alta.getByLabel('Negocio que factura').selectOption(CUIT)
  await alta.getByRole('checkbox', { name: 'Transferencia' }).check()
  await alta.getByRole('button', { name: 'Agregar · PIN' }).click()
  await confirmarPin(page)
  await expect(alta).toHaveCount(0)
  expect(creada).toMatchObject({ cuit: CUIT, nombre: CUENTA })
})

// RF-12 RN-21 (T-DIS-22, ADR 0080): las fuentes del alta por código se prenden y apagan con el «Guardar · PIN» de la
// sección; la atribución queda como ayuda del texto y no como frase fija.
test('configuracion: fuentes de códigos de barras desde «Fiado, precios y stock»', async ({ page }) => {
  await abrirEmparejada(page)
  const guardado = async () => (await seccion(page, 'flags')).valores.fuentes_codigos as { openfoodfacts: boolean; preciosclaros: boolean; supermercados: boolean }
  expect(await guardado()).toEqual({ openfoodfacts: true, preciosclaros: true, supermercados: true })
  await irAConfiguracion(page, 'fiado')
  const op = region(page, 'Fiado, precios y stock')
  const tarjeta = op.getByTestId('flag-fuentes_codigos')
  const fuentes = [tarjeta.getByTestId('fuente-openfoodfacts').getByRole('switch'), tarjeta.getByTestId('fuente-preciosclaros').getByRole('switch'), tarjeta.getByTestId('fuente-supermercados').getByRole('switch')]
  for (const f of fuentes) await expect(f).toHaveAttribute('aria-checked', 'true')
  await expect(op.getByText('ODbL')).toHaveCount(0)
  await expect(tarjeta.getByTitle('Datos y fotos de productos: Open Food Facts (ODbL, CC BY-SA), Precios Claros, Carrefour y Jumbo.')).toBeVisible()
  const pin = pinUnaVez(page)
  const guardar = async (valor: boolean) => {
    for (const f of fuentes) if (((await f.getAttribute('aria-checked')) === 'true') !== valor) await f.click()
    await op.getByRole('button', { name: 'Guardar' }).click()
    await pin()
    await expect(dialogoPin(page)).toHaveCount(0)
    await expect.poll(guardado).toEqual({ openfoodfacts: valor, preciosclaros: valor, supermercados: valor })
    await expect(op.getByRole('status').filter({ hasText: 'Guardado.' })).toBeVisible()
  }
  try {
    await guardar(false)
  } finally {
    await guardar(true)
  }
})

// RF-92 (T-NUE-113, M102): sin la lista cargada no se agregan ni se guardan impuestos (lo que no viaja se da de baja);
// lo demás se guarda igual y «Reintentar» la trae.
test('configuracion: si los impuestos de las compras no cargan, no se pueden agregar ni se pisan', async ({ page }) => {
  await abrirEmparejada(page)
  const nombres = async () => ((await (await page.request.get('/api/catalogo/impuestos-compra')).json()) as { impuestos: Array<{ nombre: string }> }).impuestos.map((i) => i.nombre)
  const antes = await nombres()
  expect(antes.length).toBeGreaterThan(0)
  let falla = true
  let guardados = 0
  await page.route('**/api/catalogo/impuestos-compra', (r) => {
    if (r.request().method() === 'PUT') guardados++
    return falla ? r.fulfill({ status: 500, contentType: 'application/json', body: JSON.stringify({ error: { codigo: 'error_interno', mensaje: 'Algo falló.' } }) }) : r.fallback()
  })
  await irAConfiguracion(page, 'fiado')
  const op = region(page, 'Fiado, precios y stock')
  const panel = op.getByTestId('impuestos-compra')
  const aviso = panel.getByRole('alert').filter({ hasText: 'No se pudieron cargar los impuestos.' })
  const agregar = panel.getByTestId('impuesto-agregar')
  await expect(panel.getByRole('alert')).toBeVisible()
  await expect(agregar).toBeDisabled()
  await expect(aviso).toBeVisible()

  // Guardar otra cosa no manda impuestos ni esconde el aviso.
  const dias = op.locator('#flag-precio-dias')
  const original = await dias.inputValue()
  const pin = pinUnaVez(page)
  const guardarDias = async (v: string) => {
    await dias.fill(v)
    await op.getByRole('button', { name: 'Guardar' }).click()
    await pin()
    await expect(dialogoPin(page)).toHaveCount(0)
    await expect(op.getByRole('status').filter({ hasText: 'Guardado.' })).toBeVisible()
  }
  try {
    await guardarDias(original === '45' ? '46' : '45')
    await expect(aviso).toBeVisible()
  } finally {
    await guardarDias(original)
  }

  falla = false
  await aviso.getByRole('button', { name: 'Reintentar' }).click()
  await expect(aviso).toHaveCount(0)
  await expect(panel.getByRole('button', { name: /^Quitar / })).toHaveCount(antes.length)
  await expect(agregar).toBeEnabled()
  expect(guardados).toBe(0)
  expect(await nombres()).toEqual(antes)
})

// RF-40 RNF-12 RN-21: el redondeo se elige en la lista y se guarda en centavos.
test('configuracion: redondeo de precios desde la pantalla', async ({ page }) => {
  await abrirEmparejada(page)
  const original = (await seccion(page, 'flags')).valores.redondeo_precio_multiplo_centavos
  await irAConfiguracion(page, 'fiado')
  const op = region(page, 'Fiado, precios y stock')
  const lista = op.getByTestId('redondeo')
  const guardado = async () => (await seccion(page, 'flags')).valores.redondeo_precio_multiplo_centavos
  const pin = pinUnaVez(page)
  const guardar = async (centavos: number) => {
    await lista.selectOption(String(centavos))
    await op.getByRole('button', { name: 'Guardar' }).click()
    await pin()
    await expect(dialogoPin(page)).toHaveCount(0)
    await expect.poll(guardado).toBe(centavos)
    await expect(op.getByRole('status').filter({ hasText: 'Guardado.' })).toBeVisible()
  }
  try {
    await guardar(1000)
    await guardar(0)
    await guardar(1000)
    await guardar(5000)
    await page.reload()
    await expect(page.getByTestId('redondeo')).toHaveValue('5000')
  } finally {
    const f = await seccion(page, 'flags')
    const r = await page.request.put('/api/configuracion/flags', {
      headers: { Origin: ORIGEN },
      data: { huella: f.huella, pin: PIN_E2E, valores: { ...f.valores, redondeo_precio_multiplo_centavos: original } },
    })
    expect(r.status()).toBe(200)
  }
})

// T-PC4-07, tanda 3. RF-86, HU-07 @PC-4 (dibujo ConfigOpcionesPlazo): el plazo general del fiado se cambia en
// «Fiado» con PIN, se aplica al instante (sin aviso de reinicio) y la ficha de un cliente sin plazo propio lo
// muestra como «45 (general)». Fuera de rango: error bajo el campo y no se pide el PIN.
test('configuracion: plazo de pago del fiado con PIN y error de rango', async ({ page }) => {
  await abrirEmparejada(page)
  const original = (await seccion(page, 'flags')).valores.fiado_plazo_dias
  const nombre = `Plazo General ${Date.now().toString(36).slice(-5)}`
  const alta = await page.request.post('/api/clientes', {
    headers: { Origin: ORIGEN },
    data: { nombre, telefono: null, doc_nro: null, limite_centavos: 0, saldo_inicial_centavos: 0 },
  })
  expect(alta.status(), await alta.text()).toBe(201)
  const clienteId = ((await alta.json()) as { cliente: { id: number } }).cliente.id
  await irAConfiguracion(page, 'fiado')
  const op = region(page, 'Fiado, precios y stock')
  const bloque = op.getByTestId('flag-fiado_plazo_dias')
  const campo = bloque.getByLabel('Plazo general para pagar', { exact: true })
  const guardado = async () => (await seccion(page, 'flags')).valores.fiado_plazo_dias
  try {
    await expect(campo).toHaveValue(String(original))
    for (const malo of ['0', '366', '1,5', 'abc']) {
      await campo.fill(malo)
      await op.getByRole('button', { name: 'Guardar' }).click()
      await expect(bloque.getByRole('alert')).toHaveText('El plazo de pago tiene que estar entre 1 y 365 días.')
      await expect(campo).toHaveAttribute('aria-invalid', 'true')
      await expect(dialogoPin(page)).toHaveCount(0)
    }
    expect(await guardado()).toBe(original)

    await campo.fill('45')
    await expect(bloque.getByRole('alert')).toHaveCount(0)
    await op.getByRole('button', { name: 'Guardar' }).click()
    await confirmarPin(page)
    await expect(dialogoPin(page)).toHaveCount(0)
    await expect.poll(guardado).toBe(45)
    await expect(op.getByRole('status').filter({ hasText: 'Guardado.' })).toBeVisible()
    await expect(op.getByText(/reinici/i)).toHaveCount(0)

    // La ficha de un cliente sin plazo propio muestra el general nuevo.
    await page.goto(`/${RUTA_GESTION.cliente(clienteId)}`)
    await page.getByRole('button', { name: 'Editar', exact: true }).click()
    const modal = page.getByRole('dialog', { name: 'Editar cliente' })
    await expect(modal.getByLabel('Plazo para pagar')).toHaveValue('')
    await expect(modal.getByText('Plazo vacío: usa el general (45 días).')).toBeVisible()
  } finally {
    const f = await seccion(page, 'flags')
    const r = await page.request.put('/api/configuracion/flags', {
      headers: { Origin: ORIGEN },
      data: { huella: f.huella, pin: PIN_E2E, valores: { ...f.valores, fiado_plazo_dias: original } },
    })
    expect(r.status()).toBe(200)
    await page.request.post(`/api/clientes/${clienteId}/baja`, { headers: { Origin: ORIGEN } })
  }
})

// RF-71 (T-NUE-113, M104): el límite para clientes nuevos se guarda aparte de las llaves; cambiar solo eso avisa «Guardado.».
test('configuracion: cambiar solo el límite de fiado avisa que se guardó', async ({ page }) => {
  await abrirEmparejada(page)
  const URL_LIMITE = '/api/configuracion/fiado/limite'
  const guardado = async () => ((await (await page.request.get(URL_LIMITE)).json()) as { limite_centavos: number | null }).limite_centavos
  const original = await guardado()
  const cargado = page.waitForResponse((r) => r.url().endsWith(URL_LIMITE))
  await irAConfiguracion(page, 'fiado')
  await cargado
  const op = region(page, 'Fiado, precios y stock')
  const campo = op.getByLabel('Límite de deuda para clientes nuevos', { exact: true })
  const pin = pinUnaVez(page)
  try {
    for (const [texto, centavos] of [['50000', 5000000], ['', null]] as const) {
      await campo.fill(texto)
      await op.getByRole('button', { name: 'Guardar' }).click()
      await pin()
      await expect(dialogoPin(page)).toHaveCount(0)
      await expect.poll(guardado).toBe(centavos)
      await expect(op.getByRole('status').filter({ hasText: /Guardado|No hay cambios/ })).toHaveText('Guardado.')
      await expect(op.getByRole('button', { name: 'Guardar' })).toBeDisabled()
    }
  } finally {
    const r = await page.request.put(URL_LIMITE, { headers: { Origin: ORIGEN }, data: { limite_centavos: original, pin: PIN_E2E } })
    expect(r.ok()).toBe(true)
  }
})

// Auditoría 2026-12-26, U-059 (RN-21): salir de Configuración con algo sin guardar pregunta antes de perderlo.
test('configuracion: salir con cambios sin guardar pregunta, y «Guardar y salir» guarda', async ({ page }) => {
  await abrirEmparejada(page)
  const original = String((await seccion(page, 'comercio')).valores.telefono ?? '')
  await irAConfiguracion(page, 'Local y equipos')
  const telefono = region(page, 'Local y equipos').getByLabel('Teléfono', { exact: true })
  const pregunta = page.getByRole('dialog', { name: 'Hay cambios sin guardar' })
  try {
    await telefono.fill('11 5555-0000')
    await page.getByTestId('secciones-configuracion-fiado').click()
    await expect(pregunta).toBeVisible()
    await pregunta.getByTestId('sin-guardar-quedarse').click()
    await expect(telefono).toHaveValue('11 5555-0000')

    await page.getByTestId('secciones-configuracion-fiado').click()
    await pregunta.getByTestId('sin-guardar-guardar').click()
    await confirmarPin(page)
    await expect(page.getByTestId('seccion-configuracion')).toHaveAttribute('data-seccion', 'fiado')
    expect((await seccion(page, 'comercio')).valores.telefono).toBe('11 5555-0000')
  } finally {
    const c = await seccion(page, 'comercio')
    const r = await page.request.put('/api/configuracion/comercio', {
      headers: { Origin: ORIGEN },
      data: { huella: c.huella, pin: PIN_E2E, valores: { ...c.valores, telefono: original } },
    })
    expect(r.status()).toBe(200)
  }
})

