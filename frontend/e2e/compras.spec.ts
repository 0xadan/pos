// Compras manuales y proveedores (T-PC1-21, tanda C). RF-65, RF-66, CP-32,
// RF-37, RN-15, RN-17, @PC-1. Backend e2e con POS_EAN=falso.
//
// Contrato de pantalla que asume la spec:
//   - CajaPC: enlace «Compras» (href="#/compras", tabindex -1).
//   - #/compras: h1 «Compras», enlace «Volver a la caja» (barra lateral), enlaces de cabecera
//     «Proveedores» (#/compras/proveedores) y «Cargar una compra» (#/compras/nueva); miga «Compras» de vuelta
//     (T-DIS-06 carril B: subpantallas en vez de pestañas).
//   - Cargar compra: «Proveedor» (select), «N.º de factura», «Fecha» (hoy por defecto),
//     «Código o nombre» (con foco; Enter busca en
//     GET /api/productos?texto=; un solo resultado se elige solo). La lectura
//     del lector va ahí.
//   - Producto elegido: data-testid="linea-nombre"; segmentado (role tab) «Por unidad» (por
//     defecto) y «Por pack» (solo NORMAL). Unidad: «Cantidad» y «Costo unitario»; pesable: «Cantidad (kg)» y «Costo por kg»; pack: «Packs»,
//     «Unidades por pack», «Costo del pack» y data-testid="costo-unitario".
//     Enter agrega la línea y devuelve el foco a «Código o nombre».
//   - Líneas data-testid="compra-linea" con ✕ «Quitar <producto>»;
//     data-testid="compra-total"; botón «Guardar la compra» en «Totales y pago» → «Compra guardada.».
//   - Código desconocido: «Ese código no existe.» y botón «Crear producto» →
//     role="dialog" «Nuevo producto» (FormProducto). Al guardar se cierra solo
//     y deja el producto elegido; Esc lo cierra sin tocar el borrador.
//   - 409 numero_repetido: aviso en la pantalla (data-testid="aviso-numero-repetido") con
//     «Abrir esa compra» y «Guardar igual»; «Guardar la compra» queda deshabilitado.
//   - Lista: filas data-testid="compra-fila" (proveedor, número, total); la fila abre
//     #/compras/<id> → data-testid="compra-detalle".
//   - Proveedores: «+ Nuevo proveedor» → ficha en página (#/compras/proveedores/nuevo), campos «Nombre», «CUIT (opcional)»,
//     «Teléfono (opcional)», «Contacto (opcional)», «Días de visita (opcional)»,
//     «Notas (opcional)», «Guardar»; filas data-testid="proveedor-fila" con
//     «Editar», «Dar de baja» / «Reactivar»; casilla «Mostrar bajas».
import { expect, test, type Page } from '@playwright/test'
import {
  EAN_COCA,
  MS_HUMANO,
  ORIGEN,
  abrirEmparejada,
  asegurarCocaCola,
  asegurarProducto,
  asegurarTurnoAbierto,
  escanearConLector,
  limpiarTicketSiExiste,
  teclearHumano,
  tituloCaja,
  type ProductoE2E,
  irAGestion,
} from './ayudas'

const EAN_ACEITE = '7798021000017'
const ACEITE: ProductoE2E = { nombre: 'Aceite Compras E2E 900 ml', precioCentavos: 200_000, codigos: [{ codigo: EAN_ACEITE }] }
const QUESO: ProductoE2E = { nombre: 'Queso Compras E2E', tipo: 'PESABLE', plu: 350, precioKgCentavos: 1_400_000 }
/** El falso de EAN no lo encuentra y no es de ningún producto. */
const EAN_NUEVO = '7798021000994'

async function crearProveedorAPI(page: Page, nombre: string): Promise<number> {
  const r = await page.request.post('/api/proveedores', {
    headers: { Origin: ORIGEN },
    data: { nombre, cuit: null, telefono: null, contacto: null, dias_visita: null, notas: null },
  })
  expect(r.status(), await r.text()).toBe(201)
  return ((await r.json()) as { id: number }).id
}

async function comprasAPI(page: Page, proveedorId: number): Promise<Array<{ id: number; total_centavos: number }>> {
  const r = await page.request.get(`/api/compras?proveedor_id=${proveedorId}`)
  expect(r.status()).toBe(200)
  return (await r.json()) as Array<{ id: number; total_centavos: number }>
}

async function productoAPI(page: Page, id: number) {
  const r = await page.request.get(`/api/productos/${id}`)
  expect(r.status()).toBe(200)
  return (await r.json()) as { costo_centavos: number; precio_venta_centavos: number | null }
}

/** Pestaña «Compras» (lienzo 00f4): vuelve a la lista. */
async function volverALista(page: Page): Promise<void> {
  await page.getByTestId('pestanas-compras-compras').click()
  await expect(page.getByRole('heading', { name: 'Compras', level: 1 })).toBeVisible()
}

/** Al guardar se navega al detalle de la compra (T-PC5-09, tanda 4) y ahí se ve el aviso de éxito. */
async function compraGuardadaVisible(page: Page): Promise<void> {
  await expect(page).toHaveURL(/#\/compras\/\d+$/)
  await expect(page.getByTestId('compra-guardada-aviso')).toContainText('Compra guardada.')
  await expect(page.getByTestId('compra-detalle')).toBeVisible()
}

async function irACompras(page: Page): Promise<void> {
  await page.goto('/#/compras')
  await expect(page.getByRole('heading', { name: 'Compras', level: 1 })).toBeVisible()
}

async function nuevaCompra(page: Page, proveedor: string): Promise<void> {
  await page.getByTestId('cabecera-gestion').getByRole('link', { name: 'Cargar una compra' }).click()
  await expect(page.getByRole('heading', { name: 'Cargar una compra', level: 2 })).toBeVisible()
  await page.getByLabel('Proveedor').selectOption({ label: proveedor })
  await page.getByLabel('Código o nombre').focus()
}

/** Escanea el producto, carga cantidad y costo por unidad y agrega la línea. */
async function lineaPorUnidad(page: Page, codigo: string, nombre: string, cantidad: string, costo: string): Promise<void> {
  await page.waitForTimeout(MS_HUMANO)
  await escanearConLector(page, codigo)
  await expect(page.getByTestId('linea-nombre')).toHaveText(nombre)
  await page.getByLabel('Cantidad', { exact: true }).fill(cantidad)
  await page.getByLabel('Costo unitario').fill(costo)
  await page.getByLabel('Costo unitario').press('Enter')
}

// CP-32 RF-65 RF-37 RN-15 RN-17
test('CP-32: compra con pack y pesable actualiza costo e historial y no toca el precio', async ({ page }) => {
  await abrirEmparejada(page)
  const aceite = await asegurarProducto(page, ACEITE)
  const queso = await asegurarProducto(page, QUESO)
  const prov = await crearProveedorAPI(page, 'Distribuidora CP32 E2E')
  await irACompras(page)
  await nuevaCompra(page, 'Distribuidora CP32 E2E')
  await page.getByLabel('N.º de factura').fill('A-32')
  await page.getByLabel('Código o nombre').focus()

  await escanearConLector(page, EAN_ACEITE)
  await expect(page.getByTestId('linea-nombre')).toHaveText(ACEITE.nombre)
  await page.getByRole('tab', { name: 'Por pack' }).click()
  await page.getByLabel('Packs', { exact: true }).fill('2')
  await page.getByLabel('Unidades por pack').fill('12')
  await page.getByLabel('Costo del pack').fill('13200')
  await expect(page.getByTestId('costo-unitario')).toContainText('$1.100')
  await page.getByLabel('Costo del pack').press('Enter')
  await expect(page.getByTestId('compra-linea')).toHaveCount(1)

  const buscar = page.getByLabel('Código o nombre')
  await expect(buscar).toBeFocused()
  await teclearHumano(buscar, 'Queso Compras')
  await buscar.press('Enter')
  await expect(page.getByTestId('linea-nombre')).toHaveText(QUESO.nombre)
  await expect(page.getByRole('tab', { name: 'Por pack' })).toHaveCount(0)
  await page.getByLabel('Cantidad (kg)').fill('2,350')
  await page.getByLabel('Costo por kg').fill('8000')
  await page.getByLabel('Costo por kg').press('Enter')

  await expect(page.getByTestId('compra-linea')).toHaveCount(2)
  await expect(page.getByTestId('compra-total')).toContainText('$45.200')
  await page.getByRole('button', { name: 'Guardar la compra' }).click()
  await compraGuardadaVisible(page)

  expect(await productoAPI(page, aceite)).toMatchObject({ costo_centavos: 110_000, precio_venta_centavos: 200_000 })
  expect((await productoAPI(page, queso)).costo_centavos).toBe(800_000)
  expect(await comprasAPI(page, prov)).toMatchObject([{ total_centavos: 4_520_000 }])

  await volverALista(page)
  const fila = page.getByTestId('compra-fila').filter({ hasText: 'A-32' })
  await expect(fila).toContainText('Distribuidora CP32 E2E')
  await expect(fila).toContainText('$45.200')
  await fila.click()
  await expect(page.getByTestId('compra-detalle')).toContainText(ACEITE.nombre)
  await expect(page.getByTestId('compra-detalle')).toContainText(QUESO.nombre)

  // El historial del costo lo deja la compra (RF-65): se mira por la API (la ficha es del carril A).
  const h = await page.request.get(`/api/productos/${aceite}/historial`)
  expect(h.status()).toBe(200)
  expect((await h.json()) as unknown[]).toEqual(expect.arrayContaining([expect.objectContaining({ campo: 'COSTO', valor_nuevo_centavos: 110_000 })]))
})

// RF-65 RN-15
test('código desconocido: alta en modal sin perder el borrador; Esc cierra solo el modal', async ({ page }) => {
  await abrirEmparejada(page)
  await asegurarProducto(page, ACEITE)
  await crearProveedorAPI(page, 'Distribuidora Alta E2E')
  await irACompras(page)
  await nuevaCompra(page, 'Distribuidora Alta E2E')
  await lineaPorUnidad(page, EAN_ACEITE, ACEITE.nombre, '3', '1100')
  await expect(page.getByTestId('compra-linea')).toHaveCount(1)

  await page.waitForTimeout(MS_HUMANO)
  await escanearConLector(page, EAN_NUEVO)
  await expect(page.getByText('Ese código no existe.')).toBeVisible()
  await page.getByRole('button', { name: 'Crear producto' }).click()
  const modal = page.getByRole('dialog', { name: 'Nuevo producto' })
  await expect(modal.getByLabel('Código de barras')).toHaveValue(EAN_NUEVO)
  await page.keyboard.press('Escape')
  await expect(modal).toHaveCount(0)
  await expect(page.getByTestId('compra-linea')).toHaveCount(1)
  await expect(page.getByLabel('Proveedor').locator('option:checked')).toHaveText('Distribuidora Alta E2E')

  await page.getByRole('button', { name: 'Crear producto' }).click()
  await modal.getByLabel('Nombre').fill('Fideos Compras E2E')
  await modal.getByLabel('Categoría').selectOption({ label: 'General' })
  await modal.getByLabel('Precio de venta', { exact: true }).fill('900')
  await modal.getByRole('button', { name: 'Guardar' }).click()
  await expect(modal).toHaveCount(0)
  await expect(page.getByTestId('linea-nombre')).toHaveText('Fideos Compras E2E')
  await expect(page.getByTestId('compra-linea')).toHaveCount(1)
})

// RF-65 (auditoría I48): un producto a medio cargar no se pierde al guardar.
test('guardar con un producto a medio cargar avisa, no guarda y no borra lo escrito', async ({ page }) => {
  await abrirEmparejada(page)
  await asegurarProducto(page, ACEITE)
  await asegurarProducto(page, QUESO)
  const prov = await crearProveedorAPI(page, 'Distribuidora A Medias E2E')
  await irACompras(page)
  await nuevaCompra(page, 'Distribuidora A Medias E2E')
  await lineaPorUnidad(page, EAN_ACEITE, ACEITE.nombre, '10', '1000')
  await expect(page.getByTestId('compra-linea')).toHaveCount(1)
  const guardar = page.getByRole('button', { name: 'Guardar la compra' })

  // Producto elegido sin tocar «Agregar».
  const buscar = page.getByLabel('Código o nombre')
  await teclearHumano(buscar, 'Queso Compras')
  await buscar.press('Enter')
  await expect(page.getByTestId('linea-nombre')).toHaveText(QUESO.nombre)
  await page.getByLabel('Cantidad (kg)').fill('2')
  await page.getByLabel('Costo por kg').fill('8000')
  await guardar.click()
  await expect(page.getByRole('alert')).toContainText(`Te falta agregar ${QUESO.nombre}.`)
  await expect(page.getByLabel('Cantidad (kg)')).toBeFocused()
  await expect(page.getByLabel('Cantidad (kg)')).toHaveValue('2')
  await expect(page.getByLabel('Costo por kg')).toHaveValue('8000')
  expect(await comprasAPI(page, prov)).toHaveLength(0)

  // Elegido por error: «Cancelar» lo suelta, y el aviso se va con él.
  await page.getByTestId('cancelar-linea').click()
  await expect(page.getByTestId('linea-compra')).toHaveCount(0)
  await expect(page.getByRole('alert')).toHaveCount(0)

  // Renglón en cambio sin tocar «Guardar cambio».
  await page.getByTestId('linea-cambiar').click()
  await expect(page.getByLabel('Cantidad', { exact: true })).toHaveValue('10')
  await page.getByLabel('Cantidad', { exact: true }).fill('20')
  await guardar.click()
  await expect(page.getByRole('alert')).toContainText(`Te falta guardar el cambio de ${ACEITE.nombre}.`)
  await expect(page.getByLabel('Cantidad', { exact: true })).toHaveValue('20')
  expect(await comprasAPI(page, prov)).toHaveLength(0)

  await page.getByTestId('agregar-linea').click()
  await expect(page.getByTestId('compra-total')).toContainText('$20.000')
  await guardar.click()
  await compraGuardadaVisible(page)
  expect(await comprasAPI(page, prov)).toMatchObject([{ total_centavos: 2_000_000 }])
})

// RF-65: aviso de número repetido, confirmación y doble envío.
test('número repetido pide confirmación y el doble clic guarda una sola compra', async ({ page }) => {
  await abrirEmparejada(page)
  await asegurarProducto(page, ACEITE)
  const prov = await crearProveedorAPI(page, 'Distribuidora Repetida E2E')
  await irACompras(page)

  const cargar = async () => {
    await nuevaCompra(page, 'Distribuidora Repetida E2E')
    await page.getByLabel('N.º de factura').fill('B-7')
    await page.getByLabel('Código o nombre').focus()
    await lineaPorUnidad(page, EAN_ACEITE, ACEITE.nombre, '1', '1100')
    await expect(page.getByTestId('compra-linea')).toHaveCount(1)
  }

  await cargar()
  await page.getByRole('button', { name: 'Guardar la compra' }).dblclick()
  await compraGuardadaVisible(page)
  expect(await comprasAPI(page, prov)).toHaveLength(1)

  await volverALista(page)
  await cargar()
  await page.getByRole('button', { name: 'Guardar la compra' }).click()
  const aviso = page.getByTestId('aviso-numero-repetido')
  await expect(aviso).toContainText('Ya cargaste la factura B-7 de Distribuidora Repetida E2E.')
  await expect(aviso.getByRole('link', { name: 'Abrir esa compra' })).toBeVisible()
  await expect(page.getByRole('button', { name: 'Guardar la compra' })).toBeDisabled()
  await expect(page.getByTestId('compra-linea')).toHaveCount(1)
  expect(await comprasAPI(page, prov)).toHaveLength(1)

  await page.getByRole('button', { name: 'Guardar igual' }).click()
  await compraGuardadaVisible(page)
  expect(await comprasAPI(page, prov)).toHaveLength(2)
})

// RF-66
test('proveedores: alta, edición, baja y reactivación', async ({ page }) => {
  await abrirEmparejada(page)
  await irACompras(page)
  // Lienzo 00f4: lista a la izquierda y ficha en el panel de la derecha.
  await page.getByTestId('pestanas-compras-proveedores').click()
  await page.getByTestId('nuevo-proveedor').click()
  await expect(page).toHaveURL(/#\/compras\/proveedores\/nuevo$/)
  const panel = page.getByTestId('ficha-proveedor')
  await expect(panel.getByLabel('Nombre')).toBeFocused()
  await panel.getByLabel('Nombre').fill('Lácteos E2E')
  await panel.getByLabel('WhatsApp').fill('11 5555-0000')
  await panel.getByLabel('Visita').fill('martes')
  await panel.getByTestId('proveedor-guardar').click()
  await expect(page).toHaveURL(/#\/compras\/proveedores$/)
  const fila = page.getByTestId('proveedor-fila').filter({ hasText: 'Lácteos E2E' })
  await expect(fila).toBeVisible()

  await fila.click()
  await expect(panel.getByLabel('WhatsApp')).toHaveValue('11 5555-0000')
  await panel.getByLabel('Contacto').fill('Marta')
  await panel.getByTestId('proveedor-guardar').click()
  // La fila de la lámina muestra el rubro: lo editado se ve en la ficha.
  await expect(page.getByTestId('proveedor-hecho')).toBeVisible()
  await expect(panel.getByLabel('Contacto')).toHaveValue('Marta')
  await expect(panel.getByLabel('Visita')).toHaveValue('martes')

  await page.getByTestId('proveedor-baja').click()
  // La baja se confirma; el foco arranca en «Volver».
  await expect(page.getByTestId('proveedor-baja-confirmar').getByRole('button', { name: 'Volver', exact: true }).last()).toBeFocused()
  await page.getByTestId('proveedor-baja-confirmar-confirmar').click()
  await expect(fila).toHaveCount(0)
  await page.getByTestId('proveedores-ver-bajas').click()
  await expect(fila).toBeVisible()
  await fila.click()
  await page.getByTestId('proveedor-reactivar').click()
  await expect(page.getByTestId('proveedor-reactivar')).toHaveCount(0)
  // Sin más bajas, el enlace desaparece y la lista vuelve a los activos; si otra spec dejó alguno, se vuelve con el enlace.
  const lista = (await (await page.request.get('/api/proveedores?incluir_bajas=true')).json()) as unknown
  const todos = (Array.isArray(lista) ? lista : (lista as { proveedores: unknown[] }).proveedores) as Array<{ activo: boolean }>
  const otrasBajas = todos.filter((p) => !p.activo).length
  if (otrasBajas === 0) await expect(page.getByTestId('proveedores-ver-bajas')).toHaveCount(0)
  else {
    const volver = page.getByRole('button', { name: 'Volver a los activos' })
    if (await volver.isVisible()) await volver.click()
    await expect(page.getByTestId('proveedores-ver-bajas')).toHaveText(`Ver dados de baja (${otrasBajas})`)
  }
  await expect(fila).toBeVisible()
})

// Lámina Q-Proveedores: lo que se le compra, con lo más reciente arriba (no por nombre).
test('proveedor: los productos van por última compra', async ({ page }) => {
  await abrirEmparejada(page)
  const id = await crearProveedorAPI(page, `Orden ${Date.now()}`)
  const producto = (n: number, nombre: string, fecha: string) => ({ id: n, nombre, cada_dias: null, ultima_compra: fecha, costo_centavos: 100, stock_milesimas: null })
  await page.route(`**/api/proveedores/${id}/productos`, (ruta) =>
    ruta.fulfill({ json: { productos: [producto(1, 'Aceite', '2026-01-10'), producto(2, 'Zapallo', '2026-03-05')] } }),
  )
  await page.goto(`/#/compras/proveedores/${id}`)
  await expect(page.getByTestId('proveedor-productos').locator('tbody tr').first()).toContainText('Zapallo')
})

// RF-65: la caja no pierde el ticket al ir a Compras y Y sigue andando.
test('enlace desde la caja y vuelta con el ticket intacto; Y abre Pago a proveedor', async ({ page }) => {
  await abrirEmparejada(page)
  await asegurarTurnoAbierto(page)
  await asegurarCocaCola(page)
  await limpiarTicketSiExiste(page)
  await page.reload()
  await expect(page.getByLabel('Código')).toBeFocused()
  await escanearConLector(page, EAN_COCA)
  await expect(page.getByTestId('ticket-item')).toHaveCount(1)

  await irAGestion(page, 'Compras')
  await expect(page.getByRole('heading', { name: 'Compras', level: 1 })).toBeVisible()
  // En la lista, una lectura no hace nada (RN-15).
  await escanearConLector(page, EAN_COCA)
  await page.getByTestId('volver-a-la-caja').click()
  await expect(tituloCaja(page)).toBeVisible()
  await expect(page.getByTestId('ticket-item')).toHaveCount(1)
  await expect(page.getByLabel('Código')).toBeFocused()

  await page.waitForTimeout(MS_HUMANO)
  await page.keyboard.press('y')
  await expect(page.getByRole('dialog', { name: 'Pago a proveedor' })).toBeVisible()
  await page.keyboard.press('Escape')
  await limpiarTicketSiExiste(page)
})

// RF-65: el borrador sobrevive a salir a la caja y volver.
test('ir a la caja y volver conserva el borrador de la compra', async ({ page }) => {
  await abrirEmparejada(page)
  await asegurarTurnoAbierto(page)
  await asegurarProducto(page, ACEITE)
  await crearProveedorAPI(page, 'Distribuidora Borrador E2E')
  await irACompras(page)
  await nuevaCompra(page, 'Distribuidora Borrador E2E')
  await page.getByLabel('N.º de factura').fill('C-1')
  await page.getByLabel('Código o nombre').focus()
  await lineaPorUnidad(page, EAN_ACEITE, ACEITE.nombre, '3', '1100')
  await expect(page.getByTestId('compra-linea')).toHaveCount(1)

  await page.getByTestId('volver-a-la-caja').click()
  await expect(tituloCaja(page)).toBeVisible()
  await irAGestion(page, 'Compras')
  await page.getByTestId('cabecera-gestion').getByRole('link', { name: 'Cargar una compra' }).click()

  await expect(page.getByTestId('compra-linea')).toHaveCount(1)
  await expect(page.getByTestId('compra-total')).toContainText('$3.300')
  await expect(page.getByLabel('Proveedor').locator('option:checked')).toHaveText('Distribuidora Borrador E2E')
  await expect(page.getByLabel('N.º de factura')).toHaveValue('C-1')
})

// RF-65: se pierde la respuesta, se corrige algo y se reintenta con la misma
// clave. El total coincide pero la compra guardada es otra: avisar y no borrar.
test('clave repetida con otros datos: avisa y no borra las líneas', async ({ page }) => {
  await abrirEmparejada(page)
  await asegurarProducto(page, ACEITE)
  const prov = await crearProveedorAPI(page, 'Distribuidora Clave E2E')
  await irACompras(page)
  await nuevaCompra(page, 'Distribuidora Clave E2E')
  await page.getByLabel('N.º de factura').fill('D-1')
  await page.getByLabel('Código o nombre').focus()
  await lineaPorUnidad(page, EAN_ACEITE, ACEITE.nombre, '1', '1100')
  await expect(page.getByTestId('compra-linea')).toHaveCount(1)

  let perdida = false
  await page.route('**/api/compras', async (route) => {
    if (route.request().method() !== 'POST' || perdida) return route.fallback()
    perdida = true
    await route.fetch() // el backend la guarda
    await route.abort() // y la respuesta no llega
  })
  const guardar = page.getByRole('button', { name: 'Guardar la compra' })
  await guardar.click()
  await expect(page.getByRole('alert')).toBeVisible()
  expect(await comprasAPI(page, prov)).toHaveLength(1)

  await page.getByLabel('N.º de factura').fill('D-2')
  await guardar.click()
  await expect(page.getByText('Esa compra ya estaba guardada con otros datos. Revisala en Compras.')).toBeVisible()
  await expect(page.getByTestId('compra-linea')).toHaveCount(1)
  await expect(page.getByLabel('N.º de factura')).toHaveValue('D-2')
  await expect(page.getByTestId('compra-guardada-aviso')).toHaveCount(0)
  expect(await comprasAPI(page, prov)).toHaveLength(1)
})

// RF-65: el producto se creó pero el código falló; al volver queda elegido.
for (const [via, sufijo, ean] of [
  ['el botón', 'boton', '7798021000970'],
  ['Esc', 'esc', '7798021000963'],
] as const) {
  test(`alta desde compra con código fallido: al volver con ${via} queda elegido el producto`, async ({ page }) => {
    const nombre = `Arroz Sin Codigo ${sufijo} E2E`
    await abrirEmparejada(page)
    await crearProveedorAPI(page, `Distribuidora Codigo ${sufijo} E2E`)
    await page.route('**/api/productos/*/codigos', async (route) => {
      if (route.request().method() !== 'POST') return route.fallback()
      await route.fulfill({ status: 500, body: '' })
    })
    await irACompras(page)
    await nuevaCompra(page, `Distribuidora Codigo ${sufijo} E2E`)
    await page.waitForTimeout(MS_HUMANO)
    await escanearConLector(page, ean)
    await page.getByRole('button', { name: 'Crear producto' }).click()
    const modal = page.getByRole('dialog', { name: 'Nuevo producto' })
    await modal.getByLabel('Nombre').fill(nombre)
    await modal.getByLabel('Categoría').selectOption({ label: 'General' })
    await modal.getByLabel('Precio de venta', { exact: true }).fill('900')
    await modal.getByRole('button', { name: 'Guardar' }).click()
    await expect(modal).toContainText('El producto se guardó, pero el código no')

    if (via === 'Esc') await page.keyboard.press('Escape')
    else await modal.getByRole('button', { name: 'Volver a la compra' }).click()
    await expect(modal).toHaveCount(0)
    await expect(page.getByTestId('linea-nombre')).toHaveText(nombre)
    await expect(page.getByRole('button', { name: 'Crear producto' })).toHaveCount(0)
  })
}

// SIM-20261228 M2 (RF-65, RF-92): «Corregir» conserva el IVA y las percepciones de la boleta.
test('RF-92: corregir una compra con impuestos y guardarla igual deja los mismos', async ({ page }) => {
  await abrirEmparejada(page)
  const aceite = await asegurarProducto(page, ACEITE)
  const prov = await crearProveedorAPI(page, 'Distribuidora Impuestos E2E')
  const r = await page.request.post('/api/compras', {
    headers: { Origin: ORIGEN },
    data: {
      clave_solicitud: crypto.randomUUID(),
      proveedor_id: prov,
      fecha: '2026-01-05',
      numero_comprobante: 'I-1',
      aceptar_numero_repetido: false,
      iva_centavos: 210_000,
      percepciones_centavos: 30_000,
      lineas: [{ producto_id: aceite, modo: 'UNIDAD', cantidad_milesimas: 10_000, costo_unitario_centavos: 124_000, neto_centavos: 100_000 }],
    },
  })
  expect(r.status(), await r.text()).toBe(201)
  const { id } = (await r.json()) as { id: number }
  await page.goto(`/#/compras/${id}`)
  await page.getByTestId('compra-corregir').click()
  await page.getByRole('button', { name: 'Anular y corregir' }).click()
  await expect(page.getByTestId('compra-total')).toContainText('$12.400')
  await page.getByRole('button', { name: 'Guardar la compra' }).click()
  await compraGuardadaVisible(page)
  const nueva = Math.max(...(await comprasAPI(page, prov)).map((c) => c.id))
  expect(nueva).toBeGreaterThan(id)
  const guardada = await (await page.request.get(`/api/compras/${nueva}`)).json()
  expect(guardada).toMatchObject({ total_centavos: 1_240_000, iva_centavos: 210_000, percepciones_centavos: 30_000 })
})

// RF-65 RF-41: «Corregir» abre otra compra con los mismos datos, incluido el descuento de la boleta.
test('RF-65: corregir una compra con descuento la deja con el mismo total', async ({ page }) => {
  await abrirEmparejada(page)
  const aceite = await asegurarProducto(page, ACEITE)
  const prov = await crearProveedorAPI(page, 'Distribuidora Descuento E2E')
  const r = await page.request.post('/api/compras', {
    headers: { Origin: ORIGEN },
    data: {
      clave_solicitud: crypto.randomUUID(),
      proveedor_id: prov,
      fecha: '2026-01-05',
      numero_comprobante: 'D-1',
      aceptar_numero_repetido: false,
      descuento_centavos: 1_000_000,
      lineas: [{ producto_id: aceite, modo: 'UNIDAD', cantidad_milesimas: 100_000, costo_unitario_centavos: 100_000 }],
    },
  })
  expect(r.status(), await r.text()).toBe(201)
  const { id } = (await r.json()) as { id: number }
  await page.goto(`/#/compras/${id}`)
  await page.getByTestId('compra-corregir').click()
  await page.getByRole('button', { name: 'Anular y corregir' }).click()
  await expect(page.getByLabel('Descuento de la boleta')).toHaveValue('10000')
  await expect(page.getByTestId('compra-total')).toContainText('$90.000')
  await page.getByRole('button', { name: 'Guardar la compra' }).click()
  await compraGuardadaVisible(page)
  const compras = await comprasAPI(page, prov)
  expect(compras.map((c) => c.total_centavos)).toEqual([9_000_000, 9_000_000])
})
