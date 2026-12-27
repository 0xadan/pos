// T-DIS-02 Tanda 2 (decisiones del Dueño 2, 3, 5 y 6): ticket, acciones, búsqueda y cobros recibidos.
// RF-01, RF-06, RF-27, RF-28, RF-60, RF-63, RF-80, RN-15, RN-23, RNF-03, ADR 0028. Pruebas en rojo hasta implementar.
//
// T-DIS-07 tanda 2 (D5, D7) reemplaza lo del Total-botón, la ✕ de los comunes y el amarillo: ahora «Cobrar» es un
// botón propio (boton-cobrar, sin ticket-total adentro), el Total vive en su tarjeta, los comunes llevan
// − cantidad + (item-restar / item-sumar) y el resto «Quitar» (quitar-item). Lo nuevo está en
// caja-diseno-ticket-almacen.spec.ts.
//
// Contrato de la interfaz (CajaTicket.svelte, CajaAccionesTicket.svelte, PanelBusqueda.svelte, CajaPC.svelte):
//   - El Total es el botón de cobrar: data-testid="boton-cobrar" es un <button> que CONTIENE a
//     data-testid="ticket-total" (monto) y, con un pago parcial, a data-testid="ticket-restante" con el
//     rótulo «Falta cobrar». Click o Espacio abren «Cobrar». No hay otro botón «Cobrar (Espacio)».
//   - Lista: data-testid="ticket-lista" con filas data-testid="ticket-item". La del último agregado lleva
//     data-ultimo="true"; la seleccionada, data-seleccionado="true" (ya existe). Cada fila tiene un botón
//     data-testid="quitar-item" (aria-label «Quitar <nombre>») que hace lo mismo que Supr sobre esa fila.
//     Sin franja oscura «item-destacado».
//   - Pesables: nombre y gramos (data-testid="item-nombre" y "item-cantidad" dentro de la fila) a
//     font-size >= 30 px (text-3xl); los NORMAL, más chicos.
//   - Pie del ticket: data-testid="ticket-resumen" con «N artículos · X kg» (N = filas; X = suma de
//     pesables en formato 0,250 kg; sin pesables, solo «N artículos»). contador-unidades (unidades) se
//     conserva en el DOM.
//   - Barra data-testid="barra-acciones" con 4 botones por nombre accesible: «Cliente», «Factura»,
//     «En espera» (con contador data-testid="indicador-espera") y «Más». Sin atajos en el nombre (solo con
//     Alt/Teclas). «Más» abre data-testid="menu-mas" con role=menuitem: «Recargo», «Descuento»,
//     «Cancelar ticket», «Seña», «Envase» y «Devolver seña/envase». Abrirlo no saca el foco de Código; Esc lo
//     cierra y devuelve el foco a Código.
//   - Cobros recibidos sin venta: botón de la fila «Avisos», data-testid="boton-cobros-recibidos"
//     («Cobros recibidos sin venta») con la píldora data-testid="contador-cobros-recibidos" («N nuevos», no
//     se ve sin pendientes; relevamiento completo, decisión 2); al tocarlo abre un
//     la columna «Cobros recibidos» en el lugar de los productos (data-testid="ventana-cobros-recibidos"), que no
//     es un modal (el lector sigue sumando), con la lista (cobro-recibido-item) y, por cobro, «Facturar» y «No es
//     venta». Esc cierra la columna.
//   - Búsqueda: data-testid="panel-busqueda" es una lista flotante (position absolute/fixed) pegada bajo el
//     campo Código: no empuja el ticket ni el Total.
//   - Multiplicador: data-testid="multiplicador-activo" «3×» dentro del campo Código, a la izquierda, al
//     tipear «3*».
import { expect, test, type Page } from '@playwright/test'
import {
  EAN_COCA,
  ORIGEN,
  PIN_E2E,
  abrirEmparejada,
  asegurarCocaCola,
  asegurarProducto,
  asegurarTurnoAbierto,
  duenoSinVerificar,
  escanearConLector,
  limpiarTicketSiExiste,
  teclearHumano, TITULO_COBRO, TXT_BOTON_COBROS,} from './ayudas'

const codigo = (page: Page) => page.locator('#campo-codigo')
const enCodigo = (page: Page) => page.evaluate(() => document.activeElement?.id ?? '')
const con = (data: object) => ({ headers: { Origin: ORIGEN }, data })

const QUESO = { nombre: 'Queso cremoso e2e', tipo: 'PESABLE', categoria: 'Fiambrería', plu: 392, precioKgCentavos: 1_000_000 } as const

async function prepararCaja(page: Page): Promise<void> {
  await abrirEmparejada(page)
  await asegurarTurnoAbierto(page)
  await asegurarCocaCola(page)
  await limpiarTicketSiExiste(page)
  await page.reload()
  await expect(codigo(page)).toBeVisible()
  await codigo(page).focus()
}

async function agregarPesable(page: Page, productoId: number, milesimas: number): Promise<void> {
  const r = await page.request.post('/api/caja/ticket/pesables', con({ producto_id: productoId, gramos_milesimas: milesimas }))
  expect(r.status(), await r.text()).toBeLessThan(300)
}

// RF-06, RN-15: el Total es el botón de cobrar.
test('ticket: Cobrar es un botón propio (click y Espacio) y «Falta cobrar» en la tarjeta del Total tras un pago parcial', async ({ page }) => {
  await prepararCaja(page)
  await escanearConLector(page, EAN_COCA)
  const cobrar = page.getByTestId('boton-cobrar')
  await expect(cobrar).toHaveJSProperty('tagName', 'BUTTON')
  await expect(page.getByTestId('ticket-total')).toHaveText('$1.500')
  await expect(cobrar.getByTestId('ticket-total')).toHaveCount(0)
  await expect(page.getByRole('button', { name: /Cobrar \(Espacio\)/ })).toHaveCount(0)

  await cobrar.click()
  const dialogo = page.getByRole('dialog', { name: TITULO_COBRO })
  await expect(dialogo).toBeVisible()
  await page.keyboard.press('Escape')
  await expect(dialogo).toHaveCount(0)

  await codigo(page).focus()
  await page.keyboard.press(' ')
  await expect(dialogo).toBeVisible()
  await page.keyboard.press('Escape')
  await expect(dialogo).toHaveCount(0)

  // Pago parcial: el backend no deja un parcial en efectivo por API (la suma tiene que ser el total), y el
  // tramo QR real ya lo cubre cobro-mixto-digital.spec.ts; acá se completa la respuesta del ticket con $500
  // ya cobrados para ver «Falta cobrar $1.000» en el botón.
  await page.route('**/api/caja/ticket', async (ruta) => {
    if (ruta.request().method() !== 'GET') return ruta.fallback()
    const resp = await ruta.fetch()
    const cuerpo = (await resp.json()) as Record<string, unknown>
    await ruta.fulfill({
      response: resp,
      json: {
        ...cuerpo,
        pagos_parciales: [{ medio: 'QR', cuenta_cobro_id: 1, monto_centavos: 50_000 }],
        restante_centavos: 100_000,
        cobro_abierto: false,
      },
    })
  })
  await page.reload()
  await expect(page.getByTestId('ticket-restante')).toHaveText('$1.000')
  await expect(page.getByText('Falta cobrar')).toBeVisible()
  await expect(cobrar).not.toContainText('Falta cobrar')
  await expect(page.getByTestId('ticket-total')).toHaveText('$1.500')
  await expect(cobrar).toBeEnabled()
  await page.unroute('**/api/caja/ticket')
  await limpiarTicketSiExiste(page)
})

// RF-60, RF-63: último destacado, fila seleccionada, quitar por fila, cabecera de artículos.
test('ticket: último destacado, fila seleccionada, botón quitar por fila y cabecera «N artículos · kg»', async ({ page }) => {
  await prepararCaja(page)
  const queso = await asegurarProducto(page, QUESO)
  await escanearConLector(page, EAN_COCA)
  await escanearConLector(page, EAN_COCA)
  await agregarPesable(page, queso, 250)
  await page.reload()
  await codigo(page).focus()

  const filas = page.getByTestId('ticket-item')
  await expect(filas).toHaveCount(2)
  await expect(page.getByTestId('item-destacado')).toHaveCount(0)
  await expect(page.getByTestId('ticket-total')).toHaveText('$5.500')

  // Propuesta 0059: el resumen está al pie, junto al Total; el encabezado solo lleva rótulos.
  await expect(page.getByTestId('ticket-cabecera')).toHaveText('Producto')
  const resumen = page.getByTestId('ticket-resumen')
  await expect(resumen).toContainText('3 artículos')
  await expect(resumen).toContainText('0,250 kg')
  await expect(page.getByTestId('contador-unidades')).toHaveText('3')

  // Último destacado: el último agregado (el pesable) lleva data-ultimo; solo uno.
  await expect(page.locator('[data-testid="ticket-item"][data-ultimo="true"]')).toHaveCount(1)
  await expect(page.locator('[data-testid="ticket-item"][data-ultimo="true"]')).toContainText('0,250 kg')

  // Sin selección hasta tocar una fila o usar ↑/↓; mientras tanto los controles van en el último agregado (C-Venta).
  await expect(page.locator('[data-testid="ticket-item"][data-seleccionado="true"]')).toHaveCount(0)
  await expect(page.getByTestId('quitar-item')).toHaveCount(1)
  await expect(page.locator('[data-testid="ticket-item"][data-ultimo="true"]').getByTestId('quitar-item')).toHaveCount(1)
  await expect(page.getByTestId('item-restar')).toHaveCount(0)
  await page.keyboard.press('ArrowUp')
  await expect(page.locator('[data-testid="ticket-item"][data-seleccionado="true"]')).toHaveCount(1)
  // La fila elegida lleva siempre el mismo tacho (y «− cantidad +» si es un común o un pack); una sola con controles.
  await expect(page.getByTestId('quitar-item')).toHaveCount(1)
  expect(await enCodigo(page)).toBe('campo-codigo')

  // T-DIS-07 D5/D6: la Coca (×2) no tiene ✕: su «−» baja a 1 y, con 1, la saca (como Supr); foco a Código.
  const coca = filas.filter({ hasText: 'Coca-Cola 2.25L' })
  await coca.click()
  await expect(coca.getByTestId('quitar-item')).toHaveCount(1)
  await coca.getByTestId('item-restar').click()
  await expect(coca.getByTestId('item-cantidad')).toHaveText('1')
  await coca.getByTestId('item-restar').click()
  await expect(filas.filter({ hasText: 'Coca-Cola 2.25L' })).toHaveCount(0)
  await expect(filas).toHaveCount(1)
  await expect(resumen).toContainText('1 artículo')
  expect(await enCodigo(page)).toBe('campo-codigo')
  await limpiarTicketSiExiste(page)
})

// T-DIS-05 (relevamiento 1.1, 1.2, 1.3, 1.4, 1.6, 1.8, 1.9): el ticket como el lienzo.
test('ticket: orden arriba→abajo, cantidad siempre visible, sin «Último» ni precio unitario', async ({ page }) => {
  await prepararCaja(page)
  await escanearConLector(page, EAN_COCA)
  await escanearConLector(page, EAN_COCA)
  await page.reload()
  await codigo(page).focus()
  const filas = page.getByTestId('ticket-item')
  await expect(filas).toHaveCount(1)
  await expect(filas.first().getByTestId('item-cantidad')).toHaveText('2')
  await expect(filas.first()).toContainText('$1.500 c/u')
  await expect(page.getByText('Último', { exact: true })).toHaveCount(0)
  await expect(filas.first()).not.toContainText('x2')

  const queso = await asegurarProducto(page, QUESO)
  await agregarPesable(page, queso, 250)
  await page.reload()
  await codigo(page).focus()
  await expect(filas).toHaveCount(2)
  // Arriba→abajo: la primera fila agregada queda arriba y pegada al encabezado.
  const [yEnc, y1, y2] = await Promise.all([
    page.getByTestId('ticket-cabecera').evaluate((el) => el.getBoundingClientRect().bottom),
    filas.nth(0).evaluate((el) => el.getBoundingClientRect().top),
    filas.nth(1).evaluate((el) => el.getBoundingClientRect().top),
  ])
  expect(y1).toBeGreaterThanOrEqual(yEnc - 1)
  expect(y2).toBeGreaterThan(y1)
  await expect(filas.nth(0)).toContainText('Coca-Cola 2.25L')
  // Encabezado con rótulos; el resumen de unidades está al pie, junto al Total.
  await expect(page.getByTestId('ticket-resumen')).toContainText('3 artículos · 0,250 kg')
  // Pesable: cantidad en kilos (0,250); el detalle lleva kg × precio.
  await expect(filas.nth(1).getByTestId('item-cantidad')).toHaveText('0,250 kg')
  await expect(filas.nth(1)).toContainText('$10.000 el kilo')
  await limpiarTicketSiExiste(page)
})

// T-DIS-07 D5: «− cantidad +» solo en el común elegido (48 px, sin robar el foco); «Quitar» en el resto; sin ✕ en comunes.
test('ticket: el + suma una unidad; − y + solo en el común elegido; pesables y genéricos con Quitar', async ({ page }) => {
  await prepararCaja(page)
  const queso = await asegurarProducto(page, QUESO)
  await escanearConLector(page, EAN_COCA)
  await agregarPesable(page, queso, 250)
  const g = await page.request.post('/api/caja/ticket/escanear', con({ codigo: '03', origen: 'teclado', multiplicador: 1, importe_centavos: 120_000 }))
  expect(g.status(), await g.text()).toBeLessThan(300)
  await page.reload()
  await codigo(page).focus()
  const filas = page.getByTestId('ticket-item')
  await expect(filas).toHaveCount(3)
  await expect(page.getByTestId('item-sumar')).toHaveCount(0)
  await expect(page.getByTestId('item-restar')).toHaveCount(0)

  const coca = filas.filter({ hasText: 'Coca-Cola 2.25L' })
  await coca.click()
  await expect(page.getByTestId('item-sumar')).toHaveCount(1)
  await expect(page.getByTestId('item-restar')).toHaveCount(1)
  await expect(page.getByTestId('quitar-item')).toHaveCount(1)
  expect(await enCodigo(page)).toBe('campo-codigo')

  await coca.getByTestId('item-sumar').click()
  await expect(coca.getByTestId('item-cantidad')).toHaveText('2')
  await expect(page.getByTestId('ticket-total')).toHaveText('$6.700')
  await expect(page.getByTestId('contador-unidades')).toHaveText('4')
  expect(await enCodigo(page)).toBe('campo-codigo')
  await expect(coca).toHaveAttribute('data-seleccionado', 'true')

  // Pesable y genérico seleccionados: «Quitar» sí, − y + no.
  for (const texto of ['0,250 kg', 'Importe libre']) {
    await filas.filter({ hasText: texto }).click()
    await expect(page.getByTestId('quitar-item')).toHaveCount(1)
    await expect(page.getByTestId('quitar-item')).toHaveAccessibleName(/^Quitar /)
    await expect(page.getByTestId('item-sumar')).toHaveCount(0)
    await expect(page.getByTestId('item-restar')).toHaveCount(0)
  }
  await limpiarTicketSiExiste(page)
})

// Decisión 3: barra de 4 acciones y menú «Más» con todo lo que el diseño no dibuja.
test('acciones: barra Cliente / En espera / Más sin atajos (lienzo 64be: «Factura» salió) y menú Más sin robar el foco', async ({ page }) => {
  await prepararCaja(page)
  await escanearConLector(page, EAN_COCA)
  const barra = page.getByTestId('barra-acciones')
  for (const nombre of ['Cliente', 'En espera', 'Descuento o recargo', 'Más']) {
    await expect(barra.getByRole('button', { name: new RegExp(`^${nombre}`) }), nombre).toBeVisible()
  }
  await expect(barra.getByRole('button')).toHaveCount(4)
  await expect(barra.getByRole('button', { name: /^Factura/ })).toHaveCount(0)
  await expect(barra.getByRole('button', { name: /\((W|C|F3|Espacio)\)/ })).toHaveCount(0)
  for (const nombre of ['+ Seña', '+ Envase', 'Devolver seña/envase', 'Consultar ventas', 'Cobro de cuenta']) {
    await expect(barra.getByText(nombre), `${nombre} ya no está suelto en la barra`).toHaveCount(0)
  }

  await barra.getByRole('button', { name: /^Más/ }).click()
  const menu = page.getByTestId('menu-mas')
  await expect(menu).toBeVisible()
  // «Descuento o recargo» es botón propio y «Pedir factura» vive en el pie del Total (C-Venta, C-Menus).
  await expect(page.getByTestId('boton-factura')).toBeVisible()
  for (const nombre of ['Seña o envase', 'Ventas y devoluciones', 'Cancelar el ticket']) {
    await expect(menu.getByRole('menuitem', { name: new RegExp(`^${nombre}`) }), nombre).toBeVisible()
  }
  expect(await enCodigo(page)).toBe('campo-codigo')
  await page.keyboard.press('Escape')
  await expect(menu).toHaveCount(0)
  expect(await enCodigo(page)).toBe('campo-codigo')
  await limpiarTicketSiExiste(page)
})

test('acciones: Seña y Cancelar ticket desde «Más» abren su ventana y devuelven el foco a Código', async ({ page }) => {
  await prepararCaja(page)
  await escanearConLector(page, EAN_COCA)
  const barra = page.getByTestId('barra-acciones')
  await barra.getByRole('button', { name: /^Más/ }).click()
  await page.getByTestId('menu-mas').getByRole('menuitem', { name: /^Seña/ }).click()
  await expect(page.getByRole('dialog')).toBeVisible()
  await page.keyboard.press('Escape')
  await expect(page.getByRole('dialog')).toHaveCount(0)
  expect(await enCodigo(page)).toBe('campo-codigo')

  await barra.getByRole('button', { name: /^Más/ }).click()
  await page.getByTestId('menu-mas').getByRole('menuitem', { name: /^Cancelar el ticket/ }).click()
  await expect(page.getByRole('dialog')).toBeVisible()
  await page.keyboard.press('Escape')
  await expect(page.getByRole('dialog')).toHaveCount(0)
  await expect(page.getByTestId('ticket-item')).toHaveCount(1)
  expect(await enCodigo(page)).toBe('campo-codigo')
  await limpiarTicketSiExiste(page)
})

// Decisión 5 (RF-80, RN-23, CP-51): botón con contador que abre la columna con la lista y sus acciones.
test('cobros recibidos: botón con contador abre una ventana con Facturar y No es venta', async ({ page }) => {
  test.setTimeout(60_000)
  await prepararCaja(page)
  const uid = String(Date.now())
  const cuit = '20123456786'
  const lista = await page.request.get('/api/cuits?incluir_bajas=1')
  const { cuits } = (await lista.json()) as { cuits: Array<{ cuit: string; activo: boolean }> }
  const existente = cuits.find((c) => c.cuit === cuit)
  if (!existente) await page.request.post('/api/cuits', con({ cuit, razon_social: 'Almacén Don José', pin: PIN_E2E }))
  else if (!existente.activo) await page.request.post(`/api/cuits/${cuit}/reactivar`, con({ pin: PIN_E2E }))
  const cuenta = await page.request.post(
    '/api/cuentas-cobro',
    con({
      cuit, tipo: 'MANUAL', nombre: `MP Diseño ${uid}`, alias: null, cvu: null, terminal_id: null,
      admite_transferencia: true, admite_qr: false, admite_tarjeta: false, pin: PIN_E2E,
    }),
  )
  expect(cuenta.status(), await cuenta.text()).toBe(201)
  const id = ((await cuenta.json()) as { cuenta: { id: number } }).cuenta.id
  try {
    expect((await page.request.post(`/api/cuentas-cobro/${id}/mp`, con({ token: `TEST-usuario-${uid}-inicial`, pin: PIN_E2E }))).status()).toBe(200)
    const cfg = await page.request.put(`/api/cuentas-cobro/${id}/cobros`, con({ ver_cobros: true, sonido_cobros: false, pin: PIN_E2E }))
    expect(cfg.status(), await cfg.text()).toBeLessThan(300)
    expect((await page.request.post(`/api/cuentas-cobro/${id}/mp`, con({ token: `TEST-usuario-${uid}-recibidos-1`, pin: PIN_E2E }))).status()).toBe(200)
    // Con rubro y sin facturación automática: «Facturar» queda disponible a mano.
    const rubros = (await (await page.request.get('/api/rubros')).json()) as Array<{ id: number; nombre: string }>
    const rubro = rubros.find((r) => r.nombre === 'Almacén')!.id
    expect((await page.request.put(`/api/cuentas-cobro/${id}/facturacion`, con({ activo: false, rubro_id: rubro, pin: PIN_E2E }))).status()).toBe(200)
    expect((await page.request.post('/api/cobros-recibidos/actualizar', con({}))).status()).toBe(200)
    // ADR 0133: el PIN de arriba dejó al Dueño verificado; sin esto «Facturar» no lo pediría.
    await duenoSinVerificar(page)
    await page.reload()

    await expect(page.getByTestId('panel-cobros-recibidos')).toHaveCount(0)
    const boton = page.getByTestId('boton-cobros-recibidos')
    await expect(boton).toBeVisible()
    await expect(page.getByTestId('contador-cobros-recibidos')).toHaveText('3 nuevos')
    await expect(boton).toHaveAccessibleName(new RegExp(`^${TXT_BOTON_COBROS}`))
    // C-Venta: el botón va al pie de la columna de rápidos, a la derecha del ticket.
    const pie = (await boton.boundingBox())!
    const panel = (await page.getByTestId('panel-lateral').boundingBox())!
    expect(pie.y).toBeGreaterThanOrEqual(panel.y + panel.height - 1)

    await boton.click()
    const ventana = page.getByTestId('ventana-cobros-recibidos')
    await expect(ventana).toBeVisible()
    await expect(ventana.getByTestId('cobro-recibido-item')).toHaveCount(3)
    await expect(ventana.getByRole('button', { name: 'Facturar' }).first()).toBeVisible()
    await expect(ventana.getByRole('button', { name: 'No es venta' }).first()).toBeVisible()
    // «Facturar» pregunta antes; Esc cierra solo la pregunta.
    await ventana.locator('[data-testid="boton-facturar-cobro"]:enabled').first().click()
    const pregunta = page.getByTestId('modal-facturar-cobro')
    await expect(pregunta).toContainText('Factura C a Consumidor Final')
    await page.keyboard.press('Escape')
    await expect(pregunta).toHaveCount(0)
    await expect(ventana).toBeVisible()
    await expect(ventana.locator('[data-testid="boton-facturar-cobro"]:enabled').first()).toBeFocused()
    // Confirmar sí factura: ese cobro dice «Factura pedida…» y deja de ofrecer los botones.
    const habilitados = ventana.locator('[data-testid="boton-facturar-cobro"]:enabled')
    const antes = await habilitados.count()
    await habilitados.first().click()
    // ADR 0111: pide el PIN del Dueño, con el foco en el campo; Enter confirma.
    const campoPin = pregunta.getByTestId('ventana-pin-campo')
    await expect(campoPin).toBeFocused()
    await campoPin.fill(PIN_E2E)
    await page.keyboard.press('Enter')
    await expect(ventana.getByTestId('cobro-factura-pedida')).toHaveCount(1)
    await expect(habilitados).toHaveCount(antes - 1)
    await expect(ventana.getByTestId('error-accion-cobro')).toHaveCount(0)
    await page.keyboard.press('Escape')
    await expect(ventana).toHaveCount(0)
    expect(await enCodigo(page)).toBe('campo-codigo')
  } finally {
    await page.request.post(`/api/cuentas-cobro/${id}/mp/quitar`, con({ pin: PIN_E2E }))
    await page.request.post(`/api/cuentas-cobro/${id}/baja`, con({ pin: PIN_E2E }))
  }
})

// RF-01, RF-27: la lista de resultados flota bajo el campo y no mueve el ticket ni el Total.
test('búsqueda: la lista de resultados es flotante bajo el campo Código', async ({ page }) => {
  await prepararCaja(page)
  await escanearConLector(page, EAN_COCA)
  const total = page.getByTestId('boton-cobrar')
  const antes = await total.boundingBox()
  const filaAntes = await page.getByTestId('ticket-item').first().boundingBox()

  await page.keyboard.press('a')
  const panel = page.getByTestId('panel-busqueda')
  await expect(panel).toBeVisible()
  await teclearHumano(panel.getByLabel('Buscar'), 'coca')
  await expect(page.getByTestId('resultado-busqueda').first()).toBeVisible()

  // T-DIS-05: el campo principal pasa a «Nombre» y el desplegable (lista-busqueda) flota bajo él.
  const lista = page.getByTestId('lista-busqueda')
  await expect(lista).toBeVisible()
  const campo = await page.getByTestId('campo-busqueda-caja').boundingBox()
  const listaCaja = await lista.boundingBox()
  expect(listaCaja!.y).toBeGreaterThanOrEqual(campo!.y + campo!.height - 2)
  const despues = await total.boundingBox()
  const filaDespues = await page.getByTestId('ticket-item').first().boundingBox()
  expect(despues!.y).toBeCloseTo(antes!.y, 0)
  expect(filaDespues!.y).toBeCloseTo(filaAntes!.y, 0)
  await page.keyboard.press('Escape')
  await limpiarTicketSiExiste(page)
})

// Criterio 2: con 30 ítems solo se desplaza la lista; Total y Cobrar siguen dentro del viewport.
for (const vista of [{ width: 1366, height: 768 }, { width: 1920, height: 1080 }]) {
  test(`ticket: 30 ítems a ${vista.width}x${vista.height} con Total y Cobrar dentro del viewport`, async ({ page }) => {
    test.setTimeout(60_000)
    await page.setViewportSize(vista)
    await prepararCaja(page)
    const queso = await asegurarProducto(page, QUESO)
    for (let i = 0; i < 30; i++) await agregarPesable(page, queso, 100 + i)
    await page.reload()
    await expect(page.getByTestId('ticket-item')).toHaveCount(30)
    // La lista no entra: el encabezado dice cuántos renglones hay (U-110).
    await expect(page.getByTestId('ticket-renglones')).toHaveText('· 30 renglones')
    const cobrar = page.getByTestId('boton-cobrar')
    await expect(cobrar).toBeVisible()
    const caja = await cobrar.boundingBox()
    expect(caja!.y).toBeGreaterThanOrEqual(0)
    expect(caja!.y + caja!.height).toBeLessThanOrEqual(vista.height)
    const total = await page.getByTestId('ticket-total').boundingBox()
    expect(total!.y + total!.height).toBeLessThanOrEqual(vista.height)
    // Solo scrollea la lista, no la página.
    expect(await page.evaluate(() => document.documentElement.scrollHeight <= window.innerHeight + 1)).toBe(true)
    await cobrar.click()
    await expect(page.getByRole('dialog', { name: TITULO_COBRO })).toBeVisible()
    await page.keyboard.press('Escape')
    await limpiarTicketSiExiste(page)
  })
}

// RF-60, RN-15: al tipear «3*» se ve 3× dentro del campo Código, a la izquierda.
test('código: al tipear «3*» se ve el multiplicador 3× a la izquierda del campo', async ({ page }) => {
  await prepararCaja(page)
  await expect(page.getByTestId('multiplicador-activo')).toHaveCount(0)
  await teclearHumano(codigo(page), '3*')
  const mult = page.getByTestId('multiplicador-activo')
  await expect(mult).toHaveText('3×')
  const m = await mult.boundingBox()
  const c = await page.getByTestId('campo-codigo-caja').boundingBox()
  const entrada = await codigo(page).boundingBox()
  expect(m!.x + m!.width).toBeLessThanOrEqual(entrada!.x + 1)
  expect(m!.x).toBeGreaterThanOrEqual(c!.x - 2)
  expect(m!.x + m!.width).toBeLessThanOrEqual(c!.x + c!.width / 2)
  expect(m!.y).toBeGreaterThanOrEqual(c!.y - 2)
  expect(m!.y + m!.height).toBeLessThanOrEqual(c!.y + c!.height + 2)
  expect(await enCodigo(page)).toBe('campo-codigo')
})

// Limpieza (al terminar el archivo, también si algo falló): da de baja el PLU 392 para no interferir con otras specs.
// F-053: si la baja no sale, falla en voz alta.
test.afterAll(async ({ browser }) => {
  const page = await browser.newPage()
  try {
    await abrirEmparejada(page)
    const quesos = async () => {
      const r = await page.request.get('/api/productos?tipo=PESABLE')
      expect(r.status(), await r.text()).toBe(200)
      const prods = (await r.json()) as Array<{ id: number; plu: number | null; activo: boolean }>
      return prods.filter((x) => x.plu === QUESO.plu && x.activo)
    }
    for (const p of await quesos()) {
      const r = await page.request.post(`/api/productos/${p.id}/baja`, { headers: { Origin: ORIGEN } })
      expect(r.ok(), `baja del PLU ${QUESO.plu}: ${r.status()} ${await r.text()}`).toBeTruthy()
    }
    expect(await quesos()).toEqual([])
  } finally {
    await page.close()
  }
})

// Auditoría 2026-12-26, U-090: sin un CUIT listo, «Pedir factura» está apagado y dice por qué.
test('factura: sin CUIT listo el botón está apagado, con el motivo al lado', async ({ page }) => {
  await page.route('**/api/caja/ticket/aptitud-cobro', async (route) => {
    const real = await route.fetch()
    await route.fulfill({ response: real, json: { ...((await real.json()) as object), cuits: [] } })
  })
  await prepararCaja(page)
  await escanearConLector(page, EAN_COCA)
  await expect(page.getByTestId('boton-factura')).toBeDisabled()
  await expect(page.getByTestId('factura-motivo')).toHaveText('No hay un CUIT listo')
})
