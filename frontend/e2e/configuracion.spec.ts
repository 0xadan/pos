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
//   - Cada parte es una región (<section aria-label>): «Fiado», «Precios y stock»,
//     «Impresión», «Atajos», «Genéricos», «CUITs», «Cuentas de cobro».
//   - Resultado de guardar: role="status" en la región, «Guardado.» o «No hay
//     cambios para guardar.» (sin pedir PIN).
//   - PIN: ventanita «PIN del Dueño» de la caja (T-DIS-06): campo «PIN del Dueño», «Aceptar» y ✕.
//     PIN incorrecto: la ventanita sigue, con role="alert".
//   - Impresión: chips «Modo de impresión» (Preguntar|Siempre|Nunca, role="radio"), «Guardar · PIN» (T-DIS-06).
//   - Fiado, Precios y stock, Caja y teclas, Cuentas de cobro y Asistente e IA: data-testid="flag-<clave>" por flag (impresion_* van en
//     Impresión); los no editables ya no se muestran (lienzo 00f4). «Guardar · PIN».
//   - Cuentas de cobro: «+ Conectar cuenta» abre «Nueva cuenta de cobro»; «Editar» abre «Cuenta: <nombre>» (T-DIS-06).
//   - Atajos: data-testid="atajo-<accion>" con un campo de texto (solo
//     lectura) que captura la tecla apretada; rechazo en role="alert" de la
//     región. Una lectura del lector no cambia el campo y suena el error.
//   - Genéricos: data-testid="generico-<codigo>" con «Nombre», «Margen
//     estimado (%)» y «Guardar».
//   - CUITs: «CUIT», «Razón social», «Agregar».
//   - Cuentas de cobro: «Nombre», select «CUIT» (valor = CUIT), casilla
//     «Transferencia», «Agregar».
import { expect, test, type Locator, type Page } from '@playwright/test'
import {
  EAN_COCA,
  MS_HUMANO,
  ORIGEN,
  PIN_E2E,
  abrirEmparejada,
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
const SIN_CAMBIOS = 'No hay cambios para guardar.'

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

/** Los diálogos de cuenta conservan el aviso «No hay cambios para guardar.» (su «Guardar» no se apaga). */
async function avisoSinCambios(page: Page, r: Locator): Promise<void> {
  await r.getByRole('button', { name: 'Guardar' }).click()
  await expect(r.getByRole('status')).toContainText(SIN_CAMBIOS)
  await expect(dialogoPin(page)).toHaveCount(0)
}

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
  const modo = imp.getByRole('radiogroup', { name: 'Ticket al cobrar' })
  await expect(modo.getByRole('radio', { name: 'Preguntar' })).toHaveAttribute('aria-checked', 'true')
  await guardarSinCambios(page, imp)

  await modo.getByRole('radio', { name: 'Siempre' }).click()
  await imp.getByRole('button', { name: 'Guardar' }).click()
  await confirmarPin(page, PIN_MALO)
  await expect(dialogoPin(page).getByRole('alert')).toBeVisible()
  expect((await seccion(page, 'flags')).valores.impresion_modo).toBe('preguntar')

  await confirmarPin(page)
  await expect(dialogoPin(page)).toHaveCount(0)
  await expect(imp.getByRole('status')).toContainText('Guardado.')
  expect((await seccion(page, 'flags')).valores.impresion_modo).toBe('siempre')

  await page.reload()
  await expect(region(page, 'Local y equipos').getByRole('radio', { name: 'Siempre' })).toHaveAttribute('aria-checked', 'true')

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
  const op = region(page, 'Fiado')
  await expect(op.getByTestId('flag-fiado_enabled').getByRole('checkbox')).toBeEnabled()
  await guardarSinCambios(page, op)
})

// CP-46 RF-27 RN-15: no se asigna una tecla prohibida ni la del lector; un
// choque lo rechaza el backend y no se guarda.
test('configuracion: CP-46 atajo prohibido rechazado y el lector no asigna teclas', async ({ page }) => {
  await contarTonosError(page)
  await abrirEmparejada(page)
  await irAConfiguracion(page, 'Atajos')
  const at = region(page, 'Atajos')
  const campo = at.getByTestId('atajo-retiro').getByRole('textbox')
  await expect(campo).toHaveValue('R')
  const huella = (await seccion(page, 'atajos')).huella

  for (const tecla of ['F12', 'k']) {
    await campo.focus()
    await page.waitForTimeout(MS_HUMANO)
    await page.keyboard.press(tecla)
    await expect(at.getByRole('alert')).toContainText(tecla.toUpperCase())
    await expect(campo).toHaveValue('R')
  }

  const errores = await tonosError(page)
  await campo.focus()
  await page.waitForTimeout(MS_HUMANO)
  await escanearConLector(page, EAN_COCA)
  await expect(campo).toHaveValue('R')
  await expect.poll(() => tonosError(page)).toBeGreaterThan(errores)

  await page.waitForTimeout(MS_HUMANO)
  await page.keyboard.press('y') // ya es de pago a proveedores
  await expect(campo).toHaveValue('Y')
  await at.getByRole('button', { name: 'Guardar' }).click()
  if (await dialogoPin(page).isVisible()) await confirmarPin(page)
  await expect(page.getByRole('alert').filter({ hasText: 'retiro' })).toBeVisible()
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
  await irAConfiguracion(page, 'Genéricos')
  const fila = region(page, 'Genéricos').getByTestId('generico-02')
  await expect(fila.getByLabel('Nombre del genérico 02')).toHaveValue(original.nombre)
  try {
    await fila.getByLabel('Nombre del genérico 02').fill('Pan francés e2e')
    await fila.getByLabel('Margen estimado del 02').fill('35')
    // Lienzo 00f4: un solo «Guardar» para toda la tabla.
    await region(page, 'Genéricos').getByRole('button', { name: 'Guardar' }).click()
    await confirmarPin(page)
    await expect(dialogoPin(page)).toHaveCount(0)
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
  await irAConfiguracion(page, 'CUITs')
  const cuentas = async () => {
    const r = await page.request.get('/api/cuentas-cobro')
    return ((await r.json()) as { cuentas: Array<{ id: number; nombre: string; cuit: string; tipo: string; admite_transferencia: boolean }> }).cuentas
  }
  try {
    const cu = region(page, 'CUITs')
    await cu.getByTestId('cuit-agregar').click()
    await cu.getByLabel('CUIT', { exact: true }).fill(CUIT)
    await cu.getByLabel('Razón social').fill('Titular Config e2e')
    await cu.getByRole('button', { name: 'Agregar · PIN', exact: true }).click()
    await confirmarPin(page)
    await expect(dialogoPin(page)).toHaveCount(0)
    await expect(cu.getByText('Titular Config e2e').first()).toBeVisible()

    await irASeccionConfiguracion(page, seccionDeRegion('Cuentas de cobro'))
    const cc = region(page, 'Cuentas de cobro')
    await cc.getByRole('button', { name: '+ Conectar cuenta' }).click()
    const alta = page.getByRole('dialog', { name: 'Nueva cuenta de cobro' })
    await expect(alta.getByLabel('Nombre', { exact: true })).toBeFocused()
    await alta.getByLabel('Nombre', { exact: true }).fill(CUENTA)
    await alta.getByLabel('CUIT', { exact: true }).selectOption(CUIT)
    await alta.getByRole('checkbox', { name: 'Transferencia' }).check()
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

    // RN-16 RF-07: al editar no se cambia el CUIT; sin cambios no pide PIN.
    const fila = cc.getByRole('listitem').filter({ hasText: CUENTA })
    // Lienzo 64be: etiquetas por cada cosa que hace la cuenta, sin «·».
    await expect(fila).toContainText(`CUIT ${CUIT.slice(0, 2)}-${CUIT.slice(2, 10)}-${CUIT.slice(10)} Transferencia a mano`)
    await expect(fila.getByText('Manual', { exact: true })).toBeVisible()
    await expect(fila.getByRole('button', { name: 'Probar' })).toHaveCount(0)
    const editar = fila.getByRole('button', { name: 'Editar' })
    await editar.click()
    const ed = page.getByRole('dialog', { name: `Cuenta: ${CUENTA}` })
    await expect(ed.getByLabel('CUIT', { exact: true })).toBeDisabled()
    await avisoSinCambios(page, ed)
    await ed.getByRole('button', { name: 'Cerrar', exact: true }).click()
    await expect(ed).toHaveCount(0)
    await expect(editar).toBeFocused()
  } finally {
    const op = { headers: { Origin: ORIGEN }, data: { pin: PIN_E2E } }
    for (const c of (await cuentas()).filter((c) => c.nombre === CUENTA)) {
      await page.request.post(`/api/cuentas-cobro/${c.id}/baja`, op)
    }
    await page.request.post(`/api/cuits/${CUIT}/baja`, op)
  }
})

// RF-12 RN-21 (T-DIS-22, ADR 0080): las fuentes del alta por código se prenden y apagan con el «Guardar · PIN» de la
// sección; la atribución va detrás del «?» y no como frase fija.
test('configuracion: fuentes de códigos de barras desde «Precios y stock»', async ({ page }) => {
  await abrirEmparejada(page)
  const guardado = async () => (await seccion(page, 'flags')).valores.fuentes_codigos as { openfoodfacts: boolean; preciosclaros: boolean }
  expect(await guardado()).toEqual({ openfoodfacts: true, preciosclaros: true })
  await irAConfiguracion(page, 'precios-y-stock')
  const op = region(page, 'Precios y stock')
  const tarjeta = op.getByTestId('flag-fuentes_codigos')
  // Lienzo 00f4: un solo interruptor «Buscar nombre y foto cuando escaneás algo nuevo» prende o apaga las dos fuentes.
  await expect(tarjeta).toContainText('Buscar nombre y foto cuando escaneás algo nuevo')
  const precios = tarjeta.getByRole('checkbox')
  await expect(precios).toBeChecked()
  await expect(op.getByText('ODbL')).toHaveCount(0)
  await tarjeta.getByTestId('ayuda-fuentes-codigos').click()
  await expect(tarjeta.getByTestId('ayuda-texto-fuentes-codigos')).toHaveText(
    'Datos y fotos de productos: Open Food Facts (ODbL, CC BY-SA) y Precios Claros.',
  )
  const guardar = async (valor: boolean) => {
    await precios.setChecked(valor)
    await op.getByRole('button', { name: 'Guardar' }).click()
    await confirmarPin(page)
    await expect(dialogoPin(page)).toHaveCount(0)
    await expect.poll(guardado).toEqual({ openfoodfacts: valor, preciosclaros: valor })
    await expect(op.getByRole('status')).toContainText('Guardado.')
  }
  try {
    await guardar(false)
  } finally {
    await guardar(true)
  }
})

// RF-40 RNF-12 RN-21: el redondeo se escribe en pesos y se guarda en centavos.
test('configuracion: redondeo de precios desde la pantalla', async ({ page }) => {
  await abrirEmparejada(page)
  const original = (await seccion(page, 'flags')).valores.redondeo_precio_multiplo_centavos
  await irAConfiguracion(page, 'precios-y-stock')
  const op = region(page, 'Precios y stock')
  // Lienzo 00f4: «Redondear de a» es un selector No / $10 / $50 / $100 (antes, un campo de texto).
  const grupo = op.getByRole('radiogroup', { name: 'Redondear de a' })
  const guardado = async () => (await seccion(page, 'flags')).valores.redondeo_precio_multiplo_centavos
  const guardar = async (opcion: string, centavos: number) => {
    await grupo.getByRole('radio', { name: opcion, exact: true }).click()
    await op.getByRole('button', { name: 'Guardar' }).click()
    await confirmarPin(page)
    await expect(dialogoPin(page)).toHaveCount(0)
    await expect.poll(guardado).toBe(centavos)
    await expect(op.getByRole('status')).toContainText('Guardado.')
  }
  try {
    await guardar('$10', 1000)
    await guardar('No', 0)
    await guardar('$10', 1000)
    await guardar('$50', 5000)
    await page.reload()
    await expect(page.getByRole('region', { name: 'Precios y stock', exact: true }).getByRole('radio', { name: '$50', exact: true })).toHaveAttribute('aria-checked', 'true')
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
  const op = region(page, 'Fiado')
  const bloque = op.getByTestId('flag-fiado_plazo_dias')
  const campo = bloque.getByLabel('Plazo para pagar', { exact: true })
  const guardado = async () => (await seccion(page, 'flags')).valores.fiado_plazo_dias
  try {
    await expect(campo).toHaveValue(String(original))
    for (const malo of ['0', '366', '1,5', 'abc']) {
      await campo.fill(malo)
      await op.getByRole('button', { name: 'Guardar' }).click()
      await expect(bloque.getByRole('alert')).toHaveText('✕ El plazo de pago tiene que estar entre 1 y 365 días.')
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
    await expect(op.getByRole('status')).toContainText('Guardado.')
    await expect(op.getByText(/reinici/i)).toHaveCount(0)

    // La ficha de un cliente sin plazo propio muestra el general nuevo.
    await page.goto(`/${RUTA_GESTION.cliente(clienteId)}`)
    await page.getByRole('button', { name: 'Editar', exact: true }).click()
    const modal = page.getByRole('dialog', { name: 'Editar cliente' })
    await expect(modal.getByLabel('Plazo de pago (días)')).toHaveAttribute('placeholder', '45 (general)')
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
