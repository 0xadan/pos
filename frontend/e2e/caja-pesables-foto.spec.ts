// T-PC5-04, plan de pantalla (tanda 2), RF-56, RF-63, RN-15: los pesables del panel de la caja con foto, de punta a
// punta con el backend real. Dos pesables propios con foto y uno sin foto en Fiambrería: todos los botones de la
// pestaña quedan de la misma altura, con el PLU debajo del nombre y un hueco donde falta la foto; una pestaña sin
// ninguna foto queda como siempre. El precio nunca se trunca (1366×768 y 1920×1080). Con CAPTURAS_DIR=<carpeta
// absoluta> guarda CajaPesablesFoto y CajaPesablesFoto1920 (dibujos Almacén del mismo nombre). Al final borra sus
// fotos y da de baja sus productos.
import { expect, test, type Locator, type Page } from '@playwright/test'
import { ORIGEN, abrirEmparejada, asegurarCocaCola, asegurarTurnoAbierto, contarTonosError, limpiarTicketSiExiste, tonosError } from './ayudas'
import { pngJamon } from './fotos-prueba'

test.describe.configure({ mode: 'serial' })

const CARPETA = process.env.CAPTURAS_DIR ?? ''
const SUF = Math.random().toString(36).slice(2, 6)
const PESABLES = [
  { nombre: `Mortadela ${SUF}`, plu: 381, foto: true },
  { nombre: `Queso de máquina ${SUF}`, plu: 382, foto: true },
  { nombre: `Salamín ${SUF}`, plu: 383, foto: false },
  { nombre: `Queso cremoso de campo estacionado extra largo ${SUF}`, plu: 384, foto: true },
]
const ids = new Map<number, number>()
const con = { Origin: ORIGEN }

async function cap(page: Page, nombre: string): Promise<void> {
  if (CARPETA === '') return
  await page.mouse.move(0, 0)
  await page.evaluate(async () => document.fonts.ready)
  await page.waitForTimeout(300)
  await page.screenshot({ path: `${CARPETA}/${nombre}.png` })
}

async function crearPesables(page: Page): Promise<void> {
  const cats = (await (await page.request.get('/api/categorias')).json()) as Array<{ id: number; nombre: string }>
  const fiam = cats.find((c) => c.nombre === 'Fiambrería')
  if (!fiam) throw new Error('falta la categoría Fiambrería')
  const existentes = (await (await page.request.get('/api/productos?tipo=PESABLE')).json()) as Array<{ id: number; plu: number | null; activo: boolean }>
  for (const p of PESABLES) {
    const ya = existentes.find((e) => e.plu === p.plu && e.activo)
    if (ya) {
      ids.set(p.plu, ya.id)
      continue
    }
    const r = await page.request.post('/api/productos', {
      headers: con,
      data: {
        referencia: null, nombre: p.nombre, marca: null, categoria_id: fiam.id, proveedor_id: null, tipo: 'PESABLE',
        codigo_generico: null, plu: p.plu, costo_centavos: 600_000, precio_venta_centavos: null, precio_kg_centavos: 1_200_000,
        margen_estimado_pb: null,
      },
    })
    expect(r.status(), await r.text()).toBe(201)
    ids.set(p.plu, ((await r.json()) as { id: number }).id)
  }
  for (const p of PESABLES.filter((x) => x.foto)) {
    const r = await page.request.post(`/api/productos/${ids.get(p.plu)}/foto`, { headers: { ...con, 'Content-Type': 'image/png' }, data: pngJamon(320, 240) })
    expect(r.status(), await r.text()).toBe(200)
  }
}

async function abrirCaja(page: Page): Promise<void> {
  await contarTonosError(page)
  await abrirEmparejada(page)
  await asegurarTurnoAbierto(page)
  await asegurarCocaCola(page)
  await limpiarTicketSiExiste(page)
  await page.reload()
  await expect(page.getByTestId('panel-lateral')).toBeVisible()
}

const panelPestana = (page: Page) => page.getByTestId('panel-lateral').getByRole('tabpanel')
const botonDe = (page: Page, nombre: string) => panelPestana(page).getByTestId('boton-panel').filter({ hasText: nombre })

async function alturas(botones: Locator): Promise<number[]> {
  const out: number[] = []
  for (const b of await botones.all()) out.push(Math.round((await b.boundingBox())!.height * 10) / 10)
  return out
}

async function precioSinTruncar(botones: Locator): Promise<void> {
  for (const b of await botones.all()) {
    const pie = b.getByTestId('boton-pie')
    const m = await pie.evaluate((el) => ({ sw: el.scrollWidth, cw: el.clientWidth, sh: el.scrollHeight, ch: el.clientHeight, ov: getComputedStyle(el).textOverflow }))
    expect(m.sw).toBeLessThanOrEqual(m.cw)
    expect(m.sh).toBeLessThanOrEqual(m.ch + 1)
    expect(m.ov).not.toBe('ellipsis')
    const cajaB = (await b.boundingBox())!
    const cajaP = (await pie.boundingBox())!
    expect(cajaP.x + cajaP.width).toBeLessThanOrEqual(cajaB.x + cajaB.width + 0.5)
    expect(cajaP.y + cajaP.height).toBeLessThanOrEqual(cajaB.y + cajaB.height + 0.5)
  }
}

test.afterAll(async ({ browser }) => {
  const page = await browser.newPage()
  try {
    await abrirEmparejada(page)
    for (const id of ids.values()) {
      await page.request.delete(`/api/productos/${id}/foto`, { headers: con })
      await page.request.post(`/api/productos/${id}/baja`, { headers: con })
    }
  } finally {
    await page.close()
  }
})

test('prepara los pesables, tres con foto y uno sin foto', async ({ page }) => {
  await abrirEmparejada(page)
  await crearPesables(page)
  expect(ids.size).toBe(4)
})

for (const [ancho, alto, captura] of [
  [1366, 768, 'CajaPesablesFoto'],
  [1920, 1080, 'CajaPesablesFoto1920'],
] as const) {
  test(`pestaña con fotos a ${ancho}×${alto}: alturas iguales, PLU debajo, hueco, clic sin error y precio entero`, async ({ page }) => {
    await page.setViewportSize({ width: ancho, height: alto })
    await abrirCaja(page)
    await page.getByRole('tab', { name: /Fiambrería/ }).click()
    await expect(page.getByRole('tab', { name: /Fiambrería/ })).toHaveAttribute('aria-selected', 'true')
    const mia = botonDe(page, SUF)
    await expect(mia).toHaveCount(4)

    // Todos los botones de la pestaña (también los de otros pesables) con la misma altura.
    const todos = panelPestana(page).getByTestId('boton-panel')
    const hs = await alturas(todos)
    expect(new Set(hs).size).toBe(1)
    expect(hs[0]).toBeGreaterThan(100)

    const conFoto = botonDe(page, PESABLES[0].nombre)
    const sinFoto = botonDe(page, PESABLES[2].nombre)
    await expect(conFoto.locator('img')).toHaveCount(1)
    await expect(conFoto.locator('img')).toHaveAttribute('alt', '')
    await expect(conFoto.locator('img')).toHaveAttribute('draggable', 'false')
    await expect.poll(() => conFoto.locator('img').evaluate((i: HTMLImageElement) => i.complete && i.naturalWidth > 0)).toBe(true)
    await expect(sinFoto.locator('img')).toHaveCount(0)
    await expect(sinFoto.getByTestId('boton-foto-hueco')).toBeVisible()
    const hueco = (await sinFoto.getByTestId('boton-foto-hueco').boundingBox())!
    const mini = (await conFoto.getByTestId('boton-foto').boundingBox())!
    expect(Math.abs(hueco.width - mini.width)).toBeLessThan(1)
    expect(Math.abs(hueco.height - mini.height)).toBeLessThan(1)
    // Como el dibujo Almacén: letra de 1,12em y 2,5em (1366: 44,8 px) o 2,25em (1920: 50,4 px).
    const letra = await conFoto.evaluate((el) => parseFloat(getComputedStyle(el).fontSize))
    expect(mini.width / letra).toBeGreaterThan(ancho === 1920 ? 2.4 : 2.7)
    expect(mini.width / letra).toBeLessThan(ancho === 1920 ? 2.7 : 2.9)
    if (ancho === 1366) expect(Math.abs(mini.width - 44.8)).toBeLessThan(2)
    if (ancho === 1920) expect(Math.abs(mini.width - 50.4)).toBeLessThan(2)

    // PLU debajo del nombre y a la derecha de la miniatura.
    for (const b of [conFoto, sinFoto]) {
      const nombre = (await b.getByTestId('boton-nombre').boundingBox())!
      const plu = (await b.getByTestId('boton-plu').boundingBox())!
      expect(plu.y).toBeGreaterThanOrEqual(nombre.y + nombre.height - 1)
      expect(Math.abs(plu.x - nombre.x)).toBeLessThan(2)
    }
    await expect(sinFoto.getByTestId('boton-plu')).toHaveText('383')

    await precioSinTruncar(mia)

    // Un nombre largo (3 renglones) queda dentro del botón: nada se sale y el precio sigue entero.
    const largo = botonDe(page, PESABLES[3].nombre)
    const cb = (await largo.boundingBox())!
    for (const t of ['boton-foto', 'boton-nombre', 'boton-plu', 'boton-pie']) {
      const c = (await largo.getByTestId(t).boundingBox())!
      expect(c.x).toBeGreaterThanOrEqual(cb.x)
      expect(c.x + c.width).toBeLessThanOrEqual(cb.x + cb.width + 0.5)
      expect(c.y).toBeGreaterThanOrEqual(cb.y)
      expect(c.y + c.height).toBeLessThanOrEqual(cb.y + cb.height + 0.5)
    }
    await cap(page, captura)

    // RN-15: el botón no toma el foco y el clic abre el recuadro de pesable sin tono de error.
    const antes = await tonosError(page)
    await conFoto.click()
    const modal = page.getByRole('dialog')
    await expect(modal).toBeVisible()
    await expect(modal.getByLabel('Gramos')).toBeFocused()
    expect(await tonosError(page)).toBe(antes)
    await page.keyboard.press('Escape')
    await expect(modal).toBeHidden()
  })
}

test('con 10 pesables en 1366×768 las filas se comprimen parejas entre 6,2em y 7,8em y se llega a todas', async ({ page }) => {
  await page.setViewportSize({ width: 1366, height: 768 })
  await abrirCaja(page)
  const cats = (await (await page.request.get('/api/categorias')).json()) as Array<{ id: number; nombre: string }>
  const fiam = cats.find((c) => c.nombre === 'Fiambrería')!
  const nuevos: number[] = []
  // Otras specs del mismo backend ya usan PLU: se toman 7 libres del rango 100–399 (de arriba para abajo).
  const ocupados = new Set(((await (await page.request.get('/api/productos?tipo=PESABLE')).json()) as Array<{ plu: number | null; activo: boolean }>).filter((x) => x.activo).map((x) => x.plu))
  const libres: number[] = []
  for (let n = 399; n >= 100 && libres.length < 7; n--) if (!ocupados.has(n)) libres.push(n)
  expect(libres).toHaveLength(7)
  for (let i = 0; i < 7; i++) {
    const r = await page.request.post('/api/productos', {
      headers: con,
      data: {
        referencia: null, nombre: `Fiambre ${SUF}${i}`, marca: null, categoria_id: fiam.id, proveedor_id: null, tipo: 'PESABLE',
        codigo_generico: null, plu: libres[i], costo_centavos: 600_000, precio_venta_centavos: null, precio_kg_centavos: 1_200_000,
        margen_estimado_pb: null,
      },
    })
    expect(r.status(), await r.text()).toBe(201)
    nuevos.push(((await r.json()) as { id: number }).id)
  }
  try {
    await page.reload()
    await expect(page.getByTestId('panel-lateral')).toBeVisible()
    await page.getByRole('tab', { name: /Fiambrería/ }).click()
    const todos = panelPestana(page).getByTestId('boton-panel')
    expect(await todos.count()).toBeGreaterThanOrEqual(10)
    const hs = await alturas(todos)
    expect(Math.max(...hs) - Math.min(...hs)).toBeLessThanOrEqual(1)
    const letra = await todos.first().evaluate((el) => parseFloat(getComputedStyle(el).fontSize))
    expect(hs[0]).toBeGreaterThanOrEqual(6.2 * letra - 1)
    expect(hs[0]).toBeLessThanOrEqual(7.8 * letra + 1)
    // Se llega a la última fila: el panel hace scroll si hace falta y no queda cortada.
    const ultimo = todos.last()
    await ultimo.scrollIntoViewIfNeeded()
    const area = (await panelPestana(page).boundingBox())!
    const cu = (await ultimo.boundingBox())!
    expect(cu.y).toBeGreaterThanOrEqual(area.y - 1)
    expect(cu.y + cu.height).toBeLessThanOrEqual(area.y + area.height + 1)
    await precioSinTruncar(todos)
    await cap(page, 'CajaPesablesFoto10')
  } finally {
    for (const id of nuevos) await page.request.post(`/api/productos/${id}/baja`, { headers: con })
  }
})

test('una pestaña sin ninguna foto queda como hoy', async ({ page }) => {
  await page.setViewportSize({ width: 1366, height: 768 })
  await abrirCaja(page)
  await page.getByRole('tab', { name: /Almacén/ }).click()
  await expect(page.getByRole('tab', { name: /Almacén/ })).toHaveAttribute('aria-selected', 'true')
  const botones = panelPestana(page).getByTestId('boton-panel')
  expect(await botones.count()).toBeGreaterThan(0)
  await expect(panelPestana(page).getByTestId('boton-foto')).toHaveCount(0)
  await expect(panelPestana(page).getByTestId('boton-foto-hueco')).toHaveCount(0)
  await expect(panelPestana(page).getByTestId('boton-plu')).toHaveCount(0)
  await expect(panelPestana(page).locator('img')).toHaveCount(0)
})
