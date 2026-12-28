// T-NUE-134 (propuesta 0134, ADR 0119): la tira «Estante» y el aviso «Sacá el cartel» de «Hoy». HU-11 @PC-5, RF-16, CP-95.
// Backend con POS_IMPRESORA=falso. `POS_CAPTURAS=<carpeta>` guarda capturas de lo nuevo.
import { join } from 'node:path'
import { expect, test, type Page } from '@playwright/test'
import { ORIGEN, abrirEmparejada } from './ayudas'

test.describe.configure({ mode: 'serial' })
test.use({ actionTimeout: 20_000, viewport: { width: 1366, height: 768 } })

const SUF = Date.now().toString(36).slice(-5)
const con = (data: object) => ({ headers: { Origin: ORIGEN }, data })
const enDias = (n: number): string => new Date(Date.now() + n * 86_400_000).toISOString()

async function captura(page: Page, nombre: string): Promise<void> {
  const dir = process.env.POS_CAPTURAS
  if (dir) await page.screenshot({ path: join(dir, `${nombre}.png`) })
}

async function ofertaDePrecio(page: Page, nombre: string): Promise<{ id: number; titulo: string }> {
  const cats = (await (await page.request.get('/api/categorias')).json()) as Array<{ id: number }>
  const p = await page.request.post(
    '/api/productos',
    con({
      referencia: null, nombre: `${nombre} ${SUF}`, marca: null, categoria_id: cats[0].id, proveedor_id: null, tipo: 'NORMAL', codigo_generico: null, plu: null,
      costo_centavos: 200_000, precio_venta_centavos: 420_000, precio_kg_centavos: null, margen_estimado_pb: null, contenido_milesimas: 1000, unidad_contenido: 'G',
    }),
  )
  expect(p.status(), await p.text()).toBe(201)
  const { id } = (await p.json()) as { id: number }
  const r = await page.request.post(
    '/api/ofertas',
    con({ titulo: `${nombre} a $3.500 ${SUF}`, tipo: 'PRECIO', precio_centavos: 350_000, vigencia_desde: enDias(-1), vigencia_hasta: enDias(5), items: [{ producto_id: id, cantidad_milesimas: 1000, rol: 'ITEM' }] }),
  )
  expect(r.status(), await r.text()).toBe(201)
  return ((await r.json()) as { oferta: { id: number; titulo: string } }).oferta
}

/** Otras specs imprimen carteles y terminan sus ofertas: se marcan como sacados para arrancar sin avisos. */
async function sinAvisos(page: Page): Promise<void> {
  const { avisos } = (await (await page.request.get('/api/ofertas/carteles/colgados')).json()) as { avisos: Array<{ oferta_id: number }> }
  if (avisos.length === 0) return
  const r = await page.request.post('/api/ofertas/carteles/sacados', con({ oferta_ids: avisos.map((a) => a.oferta_id) }))
  expect(r.status(), await r.text()).toBe(200)
}

async function terminarEnLaFicha(page: Page, id: number, conCartel: boolean): Promise<void> {
  await page.goto(`/#/ofertas/${id}`)
  await page.getByTestId('oferta-terminar').click()
  const v = page.getByTestId('modal-terminar-oferta')
  await expect(v).toContainText('No se puede deshacer.')
  await expect(v.getByText('Acordate de sacar el cartel.')).toHaveCount(conCartel ? 1 : 0)
  if (conCartel) await captura(page, 'terminar-con-cartel')
  await v.getByTestId('oferta-terminar-confirmar').click()
  await expect(v).toHaveCount(0)
}

test('CP-95: cartel impreso → al terminar la oferta, Hoy avisa hasta «Ya lo saqué»; sin cartel no avisa', async ({ page }) => {
  await abrirEmparejada(page)
  await sinAvisos(page)
  const yerba = await ofertaDePrecio(page, 'Yerba 1kg')
  const fideos = await ofertaDePrecio(page, 'Fideos')

  // La tira de una oferta de almacén: «Estante» primero, sin «HOY EN VERDULERÍA».
  await page.goto(`/#/ofertas/${yerba.id}`)
  await page.getByTestId('oferta-publicar-ficha').click()
  await expect(page.getByTestId('cartel-molde')).toBeVisible()
  await page.getByTestId('cartel-medio-estante').click()
  const modelo = page.getByTestId('cartel-modelo')
  await expect(modelo.locator('option').first()).toHaveText('Estante')
  await expect(modelo).toHaveValue('estante')
  await expect(page.getByTestId('cartel-molde')).toContainText('OFERTA')
  await expect(page.getByTestId('cartel-molde')).not.toContainText('VERDULERÍA')
  await captura(page, 'tira-estante')
  await page.getByTestId('cartel-imprimir').click()
  await expect(page.getByTestId('cartel-impreso')).toContainText('Impreso')

  // Vigente, no avisa.
  const aviso = page.getByTestId('hoy-aviso-cartel')
  const listo = (): Promise<void> => expect(page.getByTestId('hoy-actualizar')).toHaveText('Actualizar')
  await page.goto('/#/hoy')
  await expect(page.getByTestId('hoy-fecha')).toContainText('actualizado')
  await listo()
  await expect(aviso).toHaveCount(0)

  await terminarEnLaFicha(page, yerba.id, true)
  await terminarEnLaFicha(page, fideos.id, false)

  await page.goto('/#/hoy')
  await expect(aviso).toHaveCount(1)
  await expect(aviso).toContainText(`Sacá el cartel de ${yerba.titulo}.`)
  await expect(aviso).toContainText('Terminó hoy. La caja ya cobra el precio normal.')
  await listo()
  await captura(page, 'hoy-saca-el-cartel')
  await aviso.getByRole('button', { name: 'Ya lo saqué' }).click()
  await expect(aviso).toHaveCount(0)
  await page.reload()
  await listo()
  await expect(page.getByTestId('hoy-avisos')).toBeVisible()
  await expect(aviso).toHaveCount(0)
})

test('Hoy: con más de tres carteles, un renglón con los nombres; si falla lo dice y no se pierde', async ({ page }) => {
  const avisos = ['Yerba 1kg a $3.500', 'Fideos a $900', 'Leche 2 x $2.000', 'Aceite a $3.990', 'Galletitas a $1.200', 'Arroz a $1.500'].map((titulo, i) => ({
    oferta_id: i + 1, titulo, impreso_en: enDias(-6), termino_en: enDias(-1), termino_dia: '2026-12-20',
  }))
  const cuerpos: unknown[] = []
  await page.route('**/api/ofertas/carteles/colgados', (r) => r.fulfill({ json: { avisos } }))
  await page.route('**/api/ofertas/carteles/sacados', (r) => {
    cuerpos.push(r.request().postDataJSON())
    return cuerpos.length === 1 ? r.fulfill({ status: 500, json: { error: { codigo: 'error_interno', mensaje: 'No se pudo guardar.' } } }) : r.fulfill({ json: { avisos: [] } })
  })
  await abrirEmparejada(page)
  await page.goto('/#/hoy')
  const aviso = page.getByTestId('hoy-aviso-cartel')
  await expect(aviso).toHaveCount(1)
  await expect(aviso).toContainText('Sacá los carteles de 6 ofertas.')
  await expect(aviso).toContainText('Galletitas a $1.200 y Arroz a $1.500.')
  await expect(page.getByTestId('hoy-actualizar')).toHaveText('Actualizar')
  await captura(page, 'hoy-varios-carteles')
  await aviso.getByRole('button', { name: 'Ya los saqué' }).click()
  await expect(page.getByTestId('hoy-cartel-error')).toContainText('No se pudo guardar.')
  await expect(aviso).toHaveCount(1)
  await aviso.getByRole('button', { name: 'Ya los saqué' }).click()
  await expect(aviso).toHaveCount(0)
  await expect(page.getByTestId('hoy-cartel-error')).toHaveCount(0)
  expect(cuerpos).toEqual([{ oferta_ids: [1, 2, 3, 4, 5, 6] }, { oferta_ids: [1, 2, 3, 4, 5, 6] }])
})

test('Hoy con teclado: «Ya lo saqué» lleva el foco al aviso que sigue y, sin avisos, a «Actualizar»; si falla, no lo pierde', async ({ page }) => {
  let avisos = ['Yerba 1kg a $3.500', 'Fideos a $900'].map((titulo, i) => ({ oferta_id: i + 1, titulo, impreso_en: enDias(-6), termino_en: enDias(-1), termino_dia: '2026-12-20' }))
  let fallar = true
  await page.route('**/api/ofertas/carteles/colgados', (r) => r.fulfill({ json: { avisos } }))
  await page.route('**/api/ofertas/carteles/sacados', (r) => {
    if (fallar) return r.fulfill({ status: 500, json: { error: { codigo: 'error_interno', mensaje: 'No se pudo guardar.' } } })
    const { oferta_ids } = r.request().postDataJSON() as { oferta_ids: number[] }
    avisos = avisos.filter((a) => !oferta_ids.includes(a.oferta_id))
    return r.fulfill({ json: { avisos } })
  })
  await abrirEmparejada(page)
  await page.goto('/#/hoy')
  await expect(page.getByTestId('hoy-actualizar')).toHaveText('Actualizar')
  const boton = (titulo: string) => page.getByTestId('hoy-aviso-cartel').filter({ hasText: titulo }).getByTestId('hoy-cartel-sacado')

  await boton('Yerba').press('Enter')
  await expect(page.getByTestId('hoy-cartel-error')).toBeVisible()
  await expect(boton('Yerba')).toBeFocused()

  fallar = false
  await page.keyboard.press('Enter')
  await expect(boton('Yerba')).toHaveCount(0)
  await expect(boton('Fideos')).toBeFocused()

  await page.keyboard.press('Enter')
  await expect(page.getByTestId('hoy-aviso-cartel')).toHaveCount(0)
  await expect(page.getByTestId('hoy-actualizar')).toBeFocused()
})

test('Modelos: «Estante» está con los del sistema y no se puede eliminar; «Verdulería» sí', async ({ page }) => {
  await abrirEmparejada(page)
  await page.goto('/#/etiquetas/modelos')
  const de = (n: string) => page.locator(`[data-testid="modelo-cartel-tarjeta"][data-modelo="${n}"]`)
  await expect(de('Estante')).toBeVisible()
  await expect(de('Estante').getByTestId('modelo-cartel-eliminar')).toHaveCount(0)
  await expect(de('Verdulería').getByTestId('modelo-cartel-eliminar')).toBeVisible()
  await de('Estante').scrollIntoViewIfNeeded()
  await captura(page, 'modelos-estante')
})
