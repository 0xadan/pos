// T-PC6-05 pantalla: capturas 1366×768 de los estados dibujados en ../pos-rediseno/almacen/ (ControlPrecios*,
// ProductoNota*, ProductosNota, ConfigOpcionesPrecio*) para el comparador. La lista de Control se simula con
// page.route (datos del dibujo). Quedan en ../pos-rediseno/T-PC6-05/app/<Nombre>.png (o POS_CAPTURAS_DIR).
import { existsSync, mkdirSync } from 'node:fs'
import { tmpdir } from 'node:os'
import { join, resolve } from 'node:path'
import { expect, test, type Page } from '@playwright/test'
import { abrirEmparejada } from './ayudas'

test.use({ actionTimeout: 15_000, viewport: { width: 1366, height: 768 }, locale: 'es-AR' })

const REDISENO = resolve(process.cwd(), '../../pos-rediseno')
const DIR = process.env.POS_CAPTURAS_DIR ?? (existsSync(REDISENO) ? join(REDISENO, 'T-PC6-05', 'app') : join(tmpdir(), 'panel-control-capturas'))
mkdirSync(DIR, { recursive: true })

async function foto(page: Page, nombre: string): Promise<void> {
  await page.mouse.move(0, 0)
  await page.evaluate(() => document.fonts.ready)
  await page.waitForTimeout(250)
  await page.screenshot({ path: join(DIR, `${nombre}.png`) })
}

const f = (id: number, nombre: string, cat: string, rubro: string, dias: number, precio: number, kg = false) => ({
  producto_id: id, nombre, marca: null, referencia: null, tipo: kg ? 'PESABLE' : 'NORMAL', categoria_id: id, categoria_nombre: cat, rubro_nombre: rubro,
  precio_venta_centavos: kg ? null : precio, precio_kg_centavos: kg ? precio : null, precio_actualizado_en: '2026-09-17T12:00:00Z', dias_sin_cambio: dias,
})
const PRECIOS = [
  f(1, 'Lavandina Ayudín 1 L', 'Limpieza', 'Limpieza', 92, 115050),
  f(2, 'Aceitunas verdes sueltas', 'Fiambrería', 'Fiambrería', 78, 960000, true),
  f(3, 'Rexona Desodorante Aerosol', 'Perfumería', 'Perfumería', 64, 250000),
  f(4, 'Café La Virginia 250 g', 'Almacén', 'Almacén', 58, 320000),
  f(5, 'Pan rallado 500 g', 'Almacén', 'Almacén', 51, 110000),
  f(6, 'Arroz Gallo Oro 1 kg', 'Almacén', 'Almacén', 45, 190000),
  f(7, 'Queso sardo', 'Fiambrería', 'Fiambrería', 41, 1480000, true),
  f(8, 'Cerveza Quilmes lata 473 ml', 'Bebidas', 'Bebidas', 38, 85000),
  f(9, 'Fideos Matarazzo 500 g', 'Almacén', 'Almacén', 33, 130000),
  f(10, 'Yerba Mañanita 1 kg', 'Almacén', 'Almacén', 33, 420000),
  f(11, 'Jabón en polvo 800 g', 'Limpieza', 'Limpieza', 32, 380000),
  f(12, 'Salchichas x6', 'Fiambrería', 'Fiambrería', 31, 210000),
  f(13, 'Gaseosa cola 2,25 L', 'Bebidas', 'Bebidas', 31, 330000),
  f(14, 'Harina 000 1 kg', 'Almacén', 'Almacén', 31, 95000),
]

async function simular(page: Page, c: object | 500): Promise<void> {
  await page.route('**/api/productos/desactualizados*', (r) =>
    c === 500
      ? r.fulfill({ status: 500, contentType: 'application/json', body: '{"error":{"codigo":"error_interno","mensaje":"Algo falló."}}' })
      : r.fulfill({ status: 200, contentType: 'application/json', body: JSON.stringify(c) }),
  )
  await abrirEmparejada(page)
  await page.goto('/#/control') // T-DIS-19: redirige a #/informes/control
  await expect(page.getByRole('heading', { name: 'Informes', exact: true })).toBeVisible()
  await page.getByTestId('pestana-informes-precios').click()
}

test('ControlPrecios', async ({ page }) => {
  await simular(page, { dias: 30, actualizado_antes_de: '2026-11-18T12:00:00Z', total: 14, productos: PRECIOS })
  await expect(page.getByTestId('fila-precio')).toHaveCount(14)
  await foto(page, 'ControlPrecios')
})

test('ControlPreciosVacia', async ({ page }) => {
  await simular(page, { dias: 30, actualizado_antes_de: '2026-11-18T12:00:00Z', total: 0, productos: [] })
  await expect(page.getByTestId('precios-vacio')).toBeVisible()
  await foto(page, 'ControlPreciosVacia')
})

test('ControlPreciosError', async ({ page }) => {
  await simular(page, 500)
  await expect(page.getByTestId('control-error')).toBeVisible()
  await foto(page, 'ControlPreciosError')
})
