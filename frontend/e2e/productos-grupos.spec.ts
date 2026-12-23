// T-DIS-23 (RF-93, CP-77, CP-79, RN-21): grupos de precio de punta a punta con el backend real. Serial, con nombres al
// azar. Ficha 02/13, modales 07b/08/09, pestañas y ficha del grupo 10/11/12, insignia 10b en el aumento masivo y
// «sin scroll» en 1366×768. Los bocetos: ../pos-rediseno/bocetos/T-DIS-23/render/*.png.
//
// Contrato de pantalla que asume (a conciliar con dev-frontend):
//   - Ficha (#/productos/<id>): fila «Grupo de precio» con botón «Sumar a un grupo de precio» (sin grupo) o el nombre
//     del grupo, «Ver grupo» y «Sacar del grupo» (Dueño); el Cajero solo ve el nombre y «N productos».
//   - Modal «Sumar a un grupo de precio» (07/07b): buscador (textbox), una fila-botón por grupo, «+ Crear grupo nuevo»
//     (muestra el campo «Nombre del grupo nuevo») y botón «Crear grupo y sumar». Aviso «El precio es distinto» (botones «No sumarlo» y «Sumar con
//     el precio del grupo»). Confirmación «¿Cambiar el precio del grupo?» con el nombre del grupo, «3 productos», «Volver» y «Cambiar los 3».
//   - Productos: pestañas (enlaces) «Productos · N» y «Grupos de precio · N»; lista con una fila por grupo; #/productos/grupos/<id>
//     con h1 = nombre del grupo, buscador para sumar productos (sin ventana) y «Sacar» por producto; vacío: «Escaneá el primero…»
//   - Aumento masivo: la fila de un producto agrupado muestra el nombre del grupo (insignia).
import { expect, test, type Locator, type Page } from '@playwright/test'
import {
  ORIGEN,
  PIN_E2E,
  abrirEmparejada,
  asegurarProducto,
  descartarEtiquetasPendientesDe,
} from './ayudas'
import { bajarCajeros } from './ayudas'

test.describe.configure({ mode: 'serial' })
test.use({ viewport: { width: 1366, height: 768 }, actionTimeout: 15_000 })

const S = Math.random().toString(36).slice(2, 8)
const MARCA = `Marca${S}`
const GRUPO = `Coca ${S} 1,5 L`
const PRODUCTOS = {
  a: { nombre: `Coca ${S} Original 1,5 L`, precio: 250_000, marca: MARCA },
  b: { nombre: `Coca ${S} Zero 1,5 L`, precio: 250_000, marca: `Otra${S}` },
  c: { nombre: `Coca ${S} Light 1,5 L`, precio: 240_000, marca: `Otra${S}` },
}
const ids: { a: number; b: number; c: number; grupo: number; pesable: number } = { a: 0, b: 0, c: 0, grupo: 0, pesable: 0 }
const con = (data: object) => ({ headers: { Origin: ORIGEN }, data })

interface FichaApi {
  precio_venta_centavos: number | null
  costo_centavos: number
  grupo_precio: { id: number; nombre: string; cantidad_productos: number } | null
}

async function producto(page: Page, id: number): Promise<FichaApi> {
  const r = await page.request.get(`/api/productos/${id}`)
  expect(r.status()).toBe(200)
  return (await r.json()) as FichaApi
}

async function fichaDe(page: Page, id: number, nombre: string): Promise<void> {
  await page.goto(`/#/productos/${id}`)
  await expect(page.getByRole('heading', { name: nombre, level: 2 })).toBeVisible()
}

/** Ningún contenedor (ni la página) hace scroll vertical a 1366×768. */
async function sinScrollVertical(page: Page): Promise<void> {
  const conScroll = await page.evaluate(() => {
    const malos: string[] = []
    if (document.documentElement.scrollHeight > window.innerHeight + 1) malos.push('documento')
    for (const el of Array.from(document.querySelectorAll<HTMLElement>('body *'))) {
      if (el.tagName === 'NAV') continue // la lista de la izquierda se desplaza por diseño (lienzo 00f4)
      const oy = getComputedStyle(el).overflowY
      if ((oy === 'auto' || oy === 'scroll') && el.scrollHeight > el.clientHeight + 1 && el.clientHeight > 0) {
        malos.push(`${el.tagName.toLowerCase()}${el.id ? '#' + el.id : ''}.${el.className.toString().slice(0, 40)}`)
      }
    }
    return malos
  })
  expect(conScroll).toEqual([])
}

/** El modal queda entero dentro de la ventana de 1366×768. */
async function dentroDeLaVentana(modal: Locator): Promise<void> {
  const caja = await modal.boundingBox()
  expect(caja).not.toBeNull()
  expect(caja!.x).toBeGreaterThanOrEqual(0)
  expect(caja!.y).toBeGreaterThanOrEqual(0)
  expect(caja!.x + caja!.width).toBeLessThanOrEqual(1366)
  expect(caja!.y + caja!.height).toBeLessThanOrEqual(768)
}

const botonSumar = (page: Page) => page.getByRole('button', { name: /Sumar a un grupo de precio/ })

async function etiquetasPendientes(page: Page, nombre: string): Promise<number> {
  const r = await page.request.get('/api/etiquetas?estado=PENDIENTE')
  const lista = (await r.json()) as Array<{ nombre: string }>
  return lista.filter((e) => e.nombre === nombre).length
}

test('preparar: tres gaseosas de 1,5 L, dos a $2.500 y una a $2.400', async ({ page }) => {
  await abrirEmparejada(page)
  ids.a = await asegurarProducto(page, { nombre: PRODUCTOS.a.nombre, marca: PRODUCTOS.a.marca, precioCentavos: PRODUCTOS.a.precio })
  ids.b = await asegurarProducto(page, { nombre: PRODUCTOS.b.nombre, marca: PRODUCTOS.b.marca, precioCentavos: PRODUCTOS.b.precio })
  ids.c = await asegurarProducto(page, { nombre: PRODUCTOS.c.nombre, marca: PRODUCTOS.c.marca, precioCentavos: PRODUCTOS.c.precio })
  expect(ids.a).toBeGreaterThan(0)
})

// RF-93 CP-77 07b: desde la ficha se crea el grupo con este producto adentro («Crear grupo y sumar»).
test('crear grupo desde la ficha y sumar (07b)', async ({ page }) => {
  await abrirEmparejada(page)
  await fichaDe(page, ids.a, PRODUCTOS.a.nombre)
  await expect(page.getByText('Grupo de precio', { exact: true })).toBeVisible()
  await botonSumar(page).click()
  const modal = page.getByRole('dialog', { name: 'Sumar a un grupo de precio' })
  await expect(modal).toBeVisible()
  await dentroDeLaVentana(modal)
  await modal.getByTestId('grupo-crear-nuevo').click() // «+ Crear grupo nuevo» muestra el nombre y el pie
  await modal.getByLabel('Nombre del grupo nuevo').fill(GRUPO)
  await expect(modal.getByText('El grupo arranca con el precio y el costo de este producto')).toBeVisible()
  await dentroDeLaVentana(modal)
  await modal.getByRole('button', { name: 'Crear grupo y sumar' }).click()
  await expect(modal).toHaveCount(0)
  await expect(page.getByText(GRUPO, { exact: true }).first()).toBeVisible()
  const p = await producto(page, ids.a)
  expect(p.grupo_precio).toMatchObject({ nombre: GRUPO, cantidad_productos: 1 })
  ids.grupo = p.grupo_precio!.id
})

// RF-93 07: elegir un grupo existente con el mismo precio y costo: se suma sin aviso.
test('sumar un hermano con el mismo precio: sin aviso (07)', async ({ page }) => {
  await abrirEmparejada(page)
  await fichaDe(page, ids.b, PRODUCTOS.b.nombre)
  await botonSumar(page).click()
  const modal = page.getByRole('dialog', { name: 'Sumar a un grupo de precio' })
  await modal.getByRole('textbox').first().fill(`Coca ${S}`)
  await modal.getByRole('button', { name: new RegExp(GRUPO) }).click()
  await expect(page.getByRole('dialog', { name: 'El precio es distinto' })).toHaveCount(0)
  await expect(modal).toHaveCount(0)
  expect((await producto(page, ids.b)).grupo_precio).toMatchObject({ id: ids.grupo, cantidad_productos: 2 })
})

// RF-93 CP-79 08: producto $2.400 contra grupo $2.500: avisa, cancelar no cambia nada, confirmar toma el del grupo.
test('aviso de precio distinto: $2.400 contra $2.500 (08)', async ({ page }) => {
  await abrirEmparejada(page)
  await descartarEtiquetasPendientesDe(page, PRODUCTOS.c.nombre)
  await fichaDe(page, ids.c, PRODUCTOS.c.nombre)
  await botonSumar(page).click()
  const lista = page.getByRole('dialog', { name: 'Sumar a un grupo de precio' })
  await lista.getByRole('textbox').first().fill(`Coca ${S}`)
  await lista.getByRole('button', { name: new RegExp(GRUPO) }).click()

  const aviso = page.getByRole('dialog', { name: 'El precio es distinto' })
  await expect(aviso).toBeVisible()
  await dentroDeLaVentana(aviso)
  await expect(aviso).toContainText('$2.400')
  await expect(aviso).toContainText('$2.500')
  await expect(aviso).toContainText('$1.200')
  await expect(aviso).toContainText('$1.250')
  await aviso.getByRole('button', { name: 'No sumarlo' }).click()
  expect((await producto(page, ids.c)).grupo_precio).toBeNull()
  expect((await producto(page, ids.c)).precio_venta_centavos).toBe(240_000)

  await botonSumar(page).click()
  await page.getByRole('dialog', { name: 'Sumar a un grupo de precio' }).getByRole('button', { name: new RegExp(GRUPO) }).click()
  await page.getByRole('dialog', { name: 'El precio es distinto' }).getByRole('button', { name: 'Sumar con el precio del grupo' }).click()
  await expect(page.getByRole('dialog')).toHaveCount(0)
  const c = await producto(page, ids.c)
  expect(c.precio_venta_centavos).toBe(250_000)
  expect(c.grupo_precio).toMatchObject({ id: ids.grupo, cantidad_productos: 3 })
  expect(await etiquetasPendientes(page, PRODUCTOS.c.nombre)).toBe(1)
})

// RF-93 CP-77 09: $2.500 → $2.800 en un producto de 3: confirmar cambia los 3 y manda 3 etiquetas.
test('confirmar el cambio de precio del grupo: «3 productos» y 3 etiquetas (09)', async ({ page }) => {
  await abrirEmparejada(page)
  for (const p of Object.values(PRODUCTOS)) await descartarEtiquetasPendientesDe(page, p.nombre)
  await fichaDe(page, ids.a, PRODUCTOS.a.nombre)
  await expect(page.getByText('Este precio es del grupo')).toBeVisible()
  await page.getByLabel('Precio de venta', { exact: true }).fill('2800')
  await page.getByRole('button', { name: 'Guardar', exact: true }).click()

  const modal = page.getByRole('dialog', { name: '¿Cambiar el precio del grupo?' })
  await expect(modal).toBeVisible()
  await dentroDeLaVentana(modal)
  await expect(modal).toContainText(GRUPO)
  await expect(modal).toContainText('3 productos')
  await expect(modal).toContainText('$2.800')
  for (const p of Object.values(PRODUCTOS)) await expect(modal).toContainText(p.nombre)

  // «Volver» no toca nada.
  await modal.getByRole('button', { name: 'Volver' }).click()
  expect((await producto(page, ids.b)).precio_venta_centavos).toBe(250_000)

  await page.getByRole('button', { name: 'Guardar', exact: true }).click()
  await page.getByRole('dialog', { name: '¿Cambiar el precio del grupo?' }).getByRole('button', { name: 'Cambiar los 3' }).click()
  await expect(page.getByRole('dialog')).toHaveCount(0)
  for (const id of [ids.a, ids.b, ids.c]) expect((await producto(page, id)).precio_venta_centavos).toBe(280_000)
  for (const p of Object.values(PRODUCTOS)) expect(await etiquetasPendientes(page, p.nombre)).toBe(1)
})

// RF-93 10, 10b: pestañas y lista de grupos con el costo, la ganancia y el precio; insignia en la lista de productos.
test('pestañas Productos | Grupos de precio e insignia en la lista (10, 10b)', async ({ page }) => {
  await abrirEmparejada(page)
  await page.goto('/#/productos')
  const pestanias = page.getByTestId('pestanas-productos')
  await expect(pestanias.getByRole('link', { name: /^Productos/ })).toBeVisible()
  await page.getByLabel('Buscar productos').fill(PRODUCTOS.b.nombre)
  const fila = page.getByTestId('producto-fila').filter({ hasText: PRODUCTOS.b.nombre })
  await expect(fila).toContainText(GRUPO)
  await expect(fila).toContainText('$2.800')

  await pestanias.getByRole('link', { name: /Grupos de precio/ }).click()
  await expect(page).toHaveURL(/#\/productos\/grupos$/)
  await page.getByTestId('buscar-grupos').fill(GRUPO)
  const filaGrupo = page.getByText(GRUPO, { exact: true }).first()
  await expect(filaGrupo).toBeVisible()
  const contenedor = page.getByTestId('grupo-fila').filter({ hasText: GRUPO })
  await expect(contenedor).toContainText('3 productos')
  await expect(contenedor).toContainText('$2.800')
  await expect(contenedor).toContainText(/Original, Zero y Light|Light, Original y Zero|Light, Zero y Original|Original, Light y Zero/)
  await sinScrollVertical(page)
})

// RN-21 RF-93 13: el Cajero ve el nombre del grupo, pero no el costo, el margen ni el Guardar.
test('Cajero: ficha con el grupo, sin costo ni margen ni Guardar (13)', async ({ page }) => {
  await abrirEmparejada(page)
  const nombre = `CajeroG${Math.random().toString(36).slice(2, 8)}`
  await bajarCajeros(page)
  const alta = await page.request.post('/api/usuarios', con({ nombre, pin_cajero: '4321', pin: PIN_E2E }))
  expect(alta.status(), await alta.text()).toBe(201)
  const { usuario } = (await alta.json()) as { usuario: { id: number } }
  try {
    const op = await page.request.post('/api/operador', con({ usuario_id: usuario.id, pin: '4321' }))
    expect(op.status(), await op.text()).toBe(200)
    await page.goto(`/#/productos/${ids.b}`)
    await page.reload()
    await expect(page.getByRole('heading', { name: PRODUCTOS.b.nombre, level: 2 })).toBeVisible()
    await expect(page.getByText(GRUPO, { exact: true }).first()).toBeVisible()
    await expect(page.getByText('3 productos')).toBeVisible()
    await expect(page.getByRole('button', { name: 'Guardar', exact: true })).toHaveCount(0)
    await expect(page.getByRole('button', { name: 'Sacar del grupo' })).toHaveCount(0)
    await expect(page.getByRole('button', { name: /Sumar a un grupo/ })).toHaveCount(0)
    await expect(page.getByText('Margen')).toHaveCount(0)
    await expect(page.getByLabel('Costo', { exact: true })).toHaveCount(0)
    await expect(page.getByText('Este precio es del grupo')).toHaveCount(0)
    await sinScrollVertical(page)
    // El servidor lo respalda: 403 en las rutas de grupos y la ficha sin claves de costo. El 403 del PUT de precio de un
    // agrupado lo prueba http/grupos_precio_revision_test.go (TestHTTP_GruposPrecio_PUTCajero403_P4), no esta spec.
    expect((await page.request.get('/api/grupos-precio')).status()).toBe(403)
    const ficha = (await (await page.request.get(`/api/productos/${ids.b}`)).json()) as Record<string, unknown>
    expect(ficha).not.toHaveProperty('costo_centavos')
  } finally {
    const d = (await (await page.request.get('/api/usuarios')).json()) as { usuarios: Array<{ id: number; rol: string }> }
    const dueno = d.usuarios.find((u) => u.rol === 'DUENO')!
    await page.request.post('/api/operador', con({ usuario_id: dueno.id, pin: PIN_E2E }))
    await page.request.post('/api/operador/salir', con({}))
    await page.request.post(`/api/usuarios/${usuario.id}/baja`, con({ pin: PIN_E2E }))
  }
})

// RF-13 RF-93 10b: el aumento por marca alcanza a los hermanos del grupo y los marca con la insignia del grupo.
test('aumento masivo: los hermanos de otra marca entran con la insignia del grupo (10b)', async ({ page }) => {
  await abrirEmparejada(page)
  await page.goto('/#/productos')
  await page.getByTestId('pestana-aumento').click()
  await expect(page.getByTestId('pestana-aumento')).toHaveAttribute('aria-current', 'page')
  await page.locator('#aum-marca').selectOption(MARCA)
  await page.getByRole('tablist', { name: 'Tipo de aumento' }).getByRole('tab', { name: 'Porcentaje' }).click()
  await page.getByLabel('Aumento', { exact: true }).fill('10')
  await page.getByRole('button', { name: 'Ver cómo quedan' }).click()
  await expect(page.getByTestId('tabla-aumento')).toBeVisible()
  await expect(page.getByTestId('barra-aumento')).toContainText('Todavía no se cambió nada')
  // El grupo es una sola fila; los productos quedan en su ayuda (title).
  const fila = page.getByTestId('tabla-aumento').getByRole('row').filter({ hasText: GRUPO })
  await expect(fila).toHaveCount(1)
  await expect(fila).toContainText('grupo · 3 productos')
  await expect(fila).toHaveAttribute('title', new RegExp(PRODUCTOS.b.nombre))
  await expect(fila).toHaveAttribute('title', new RegExp(PRODUCTOS.c.nombre))
  await expect(fila).toContainText('$2.800')
  await expect(fila).toContainText('$3.080')
  // Solo se mira: no se aplica.
  for (const id of [ids.a, ids.b, ids.c]) expect((await producto(page, id)).precio_venta_centavos).toBe(280_000)
})

// RF-93 11: ficha del grupo con sus productos; «Sacar» deja el último precio y, vacío, se puede borrar.
test('ficha del grupo: sacar los productos y borrar el grupo vacío (11, 12)', async ({ page }) => {
  await abrirEmparejada(page)
  await page.goto(`/#/productos/grupos/${ids.grupo}`)
  await expect(page.getByRole('heading', { name: GRUPO, level: 2 })).toBeVisible()
  await expect(page.getByTestId('productos-del-grupo')).toContainText('Productos del grupo')
  for (const p of Object.values(PRODUCTOS)) await expect(page.getByTestId('lista-productos-grupo').getByText(p.nombre)).toBeVisible()
  await expect(page.getByTestId('buscar-producto-sumar')).toBeVisible()
  await sinScrollVertical(page)

  // Con productos no se borra (409 del contrato).
  const noBorra = await page.request.delete(`/api/grupos-precio/${ids.grupo}`, { headers: { Origin: ORIGEN } })
  expect(noBorra.status()).toBe(409)

  const botonesSacar = page.getByRole('button', { name: 'Sacar', exact: true })
  for (let restan = 3; restan > 0; restan--) {
    // Cada clic espera a que la lista baje: el siguiente «Sacar» no se aprieta sobre la fila que se está yendo.
    await expect(botonesSacar).toHaveCount(restan)
    await botonesSacar.first().click()
    await expect(botonesSacar).toHaveCount(restan - 1)
  }
  await expect(page.getByText('Escaneá el primero: el grupo toma su precio y su costo.')).toBeVisible()
  await expect(page.getByTestId('bloque-precio-vacio')).toContainText('Lo toma del primero que sumes')
  await sinScrollVertical(page)
  for (const id of [ids.a, ids.b, ids.c]) {
    const p = await producto(page, id)
    expect(p.grupo_precio).toBeNull()
    expect(p.precio_venta_centavos).toBe(280_000)
  }
  // Vacío: «Borrar grupo» pide confirmar y vuelve a la lista.
  await page.getByTestId('grupo-borrar').click()
  const confirmar = page.getByRole('dialog', { name: 'Borrar grupo' })
  await expect(confirmar).toContainText('Está vacío: no se pierde ningún producto.')
  await confirmar.getByRole('button', { name: 'Borrar grupo' }).click()
  await expect(page).toHaveURL(/#\/productos\/grupos$/)
  expect((await page.request.get(`/api/grupos-precio/${ids.grupo}`)).status()).toBe(404)
})

// RF-93 12: «Grupo nuevo» abre una ventana con el nombre y el buscador de productos; vacío no se crea sin nombre.
test('grupo nuevo: ventana con nombre y buscador (12)', async ({ page }) => {
  await abrirEmparejada(page)
  await page.goto('/#/productos/grupos')
  await page.getByRole('link', { name: 'Grupo nuevo' }).click()
  await expect(page).toHaveURL(/#\/productos\/grupos\/nuevo$/)
  const modal = page.getByRole('dialog', { name: /Grupo nuevo/ })
  await expect(modal.getByLabel('Nombre del grupo', { exact: true })).toBeEditable()
  await expect(modal.getByTestId('buscar-producto-sumar')).toBeVisible()
  await dentroDeLaVentana(modal)
  await page.keyboard.press('Escape')
  await expect(modal).toHaveCount(0)
  await expect(page).toHaveURL(/#\/productos\/grupos$/)
})

// RF-93: pesable y precio libre no van en grupos: sin fila en la ficha y 409 del servidor.
test('pesable: la ficha no tiene fila de grupo y el servidor lo rechaza', async ({ page }) => {
  await abrirEmparejada(page)
  ids.pesable = await asegurarProducto(page, { nombre: `Fiambre ${S}`, tipo: 'PESABLE', plu: 398, precioKgCentavos: 1_200_000 })
  await fichaDe(page, ids.pesable, (await (await page.request.get(`/api/productos/${ids.pesable}`)).json() as { nombre: string }).nombre)
  await expect(page.getByText('Grupo de precio', { exact: true })).toHaveCount(0)
  await expect(page.getByRole('button', { name: /Sumar a un grupo/ })).toHaveCount(0)
  const g = await page.request.post('/api/grupos-precio', con({ nombre: `Solo pesables ${S}` }))
  expect(g.status()).toBe(201)
  const gid = ((await g.json()) as { id: number }).id
  const r = await page.request.post(`/api/grupos-precio/${gid}/productos`, con({ producto_id: ids.pesable, confirmar_diferencia: false }))
  expect(r.status()).toBe(409)
  expect(((await r.json()) as { error: { codigo: string } }).error.codigo).toBe('solo_normales')
  await page.request.delete(`/api/grupos-precio/${gid}`, { headers: { Origin: ORIGEN } })
})

// RF-93 01, 02, 05, 06: ficha y alta del Dueño sin scroll vertical en 1366×768.
test('1366×768: ficha sin grupo, ficha con grupo y alta sin scroll vertical (01, 02, 05, 06)', async ({ page }) => {
  await abrirEmparejada(page)
  await fichaDe(page, ids.a, PRODUCTOS.a.nombre)
  await sinScrollVertical(page) // 01: sin grupo
  const g = await page.request.post('/api/grupos-precio', con({ nombre: `Ficha ${S}`, producto_id: ids.a }))
  expect(g.status(), await g.text()).toBe(201)
  await page.reload()
  await expect(page.getByText('Este precio es del grupo').or(page.getByText('Grupo de precio', { exact: true })).first()).toBeVisible()
  await sinScrollVertical(page) // 02: con grupo y aviso ámbar

  await page.goto('/#/productos/nuevo')
  await expect(page.getByRole('heading', { name: 'Producto nuevo', level: 2 })).toBeVisible()
  await sinScrollVertical(page) // 05: alta vacía
  await page.getByLabel('Nombre', { exact: true }).fill(`Alta ${S}`)
  await page.getByLabel('Precio de venta', { exact: true }).fill('1500')
  await sinScrollVertical(page) // 06: alta con datos
  const gid = ((await g.json()) as { id: number }).id
  await page.request.delete(`/api/grupos-precio/${gid}/productos/${ids.a}`, { headers: { Origin: ORIGEN } })
  await page.request.delete(`/api/grupos-precio/${gid}`, { headers: { Origin: ORIGEN } })
})
