// 10.4, ADR 0025, ADR 0028, RN-21, @PC-4 (T-PC4-01, tanda 3): en #/productos el botón
// «Exportar a la balanza» deja plu.csv completo en la carpeta de la balanza; un
// segundo clic dice que ya estaba al día; el archivo se regenera solo cuando
// cambia el precio por kilo de un pesable (outbox); en Configuración, la sección
// «Balanza» cambia la carpeta con el PIN del Dueño. Backend e2e con adaptadores falsos:
// el archivo vive en <POS_E2E_TMP>/pos-e2e-datos/balanza/plu.csv (ruta por defecto).
//
// Contrato de pantalla que asume la spec:
//   - Productos (#/productos): T-DIS-06 carril A (relevamiento c.3): «Exportar a la balanza» es un ítem
//     (role="menuitem") del menú «Más» de la cabecera. Resultado bajo la cabecera, en
//     data-testid="exportar-plu-resultado" (avisos role="status"): «Listo: se exportaron N pesables a
//     <ruta>/plu.csv.» o «El archivo ya estaba al día.». Mientras el pedido está en vuelo el ítem queda
//     deshabilitado: una sola llamada a POST /api/balanza/plu/exportar.
//     Una falla se muestra con role="alert" (cubierta en cmd/server/balanza_test.go y los Vitest).
//   - Configuración (#/configuracion): región «Balanza» (aria-label) con el campo «Archivo de PLU de la balanza»
//     y «Guardar»; con cambios pide el PIN (diálogo «PIN del Dueño», campo «PIN», «Confirmar»); resultado «Guardado.».
//   - Limpieza: baja del PLU 101 y ruta de la balanza vuelta a la de por defecto (vacía).
import { existsSync, readFileSync, rmSync } from 'node:fs'
import { join } from 'node:path'
import { expect, test, type Page } from '@playwright/test'
import { ORIGEN, PIN_E2E, abrirEmparejada } from './ayudas'

test.describe.configure({ mode: 'serial' })

function carpetaBalanza(): string {
  const tmp = process.env.POS_E2E_TMP
  if (!tmp) throw new Error('POS_E2E_TMP no está definida (la fija playwright.config.ts)')
  return join(tmp, 'pos-e2e-datos', 'balanza')
}
const rutaPLU = () => join(carpetaBalanza(), 'plu.csv')
const leerPLU = () => (existsSync(rutaPLU()) ? readFileSync(rutaPLU(), 'utf8') : '')

async function darDeBajaPLU(page: Page, plu: number): Promise<void> {
  const r = await page.request.get('/api/productos?tipo=PESABLE')
  expect(r.status()).toBe(200)
  for (const p of (await r.json()) as Array<{ id: number; plu: number | null; activo: boolean }>) {
    if (p.plu === plu && p.activo) {
      expect((await page.request.post(`/api/productos/${p.id}/baja`, { headers: { Origin: ORIGEN } })).status()).toBe(204)
    }
  }
}

function cuerpoJamon(categoriaId: number, precioKg: number) {
  return {
    referencia: null, nombre: 'Jamón Cocido', marca: null, categoria_id: categoriaId, proveedor_id: null,
    tipo: 'PESABLE', codigo_generico: null, plu: 101, costo_centavos: 800_000,
    precio_venta_centavos: null, precio_kg_centavos: precioKg, margen_estimado_pb: null,
  }
}

test('exportar a la balanza: botón, resultado, al día, doble clic y regeneración por cambio de precio (10.4)', async ({ page }) => {
  await abrirEmparejada(page)
  await darDeBajaPLU(page, 101)
  const cats = (await (await page.request.get('/api/categorias')).json()) as Array<{ id: number; nombre: string }>
  const cat = cats.find((c) => c.nombre === 'Fiambrería') ?? cats[0]
  const creado = await page.request.post('/api/productos', { headers: { Origin: ORIGEN }, data: cuerpoJamon(cat.id, 1_200_000) })
  expect(creado.status()).toBe(201)
  const id = ((await creado.json()) as { id: number }).id

  // El worker del outbox escribe solo tras el alta; se espera y se borra el archivo
  // para que el botón tenga algo que escribir.
  await expect.poll(leerPLU, { timeout: 15_000 }).toContain('101;Jamón Cocido;12000,00;PESABLE')
  rmSync(rutaPLU())

  await page.goto('/#/productos')
  await expect(page.getByRole('heading', { name: 'Productos', exact: true })).toBeVisible()
  const mas = page.getByRole('button', { name: 'Más' })
  const item = page.getByRole('menu', { name: 'Más' }).getByRole('menuitem', { name: 'Exportar a la balanza' })
  const resultado = page.getByTestId('exportar-plu-resultado')
  const boton = {
    async click(): Promise<void> {
      await mas.click()
      await expect(item).toBeEnabled()
      await item.click()
    },
  }

  // En vuelo, el ítem queda deshabilitado: una sola llamada.
  let llamadas = 0
  let soltar: () => void = () => {}
  const enVuelo = new Promise<void>((r) => (soltar = r))
  await page.route('**/api/balanza/plu/exportar', async (ruta) => {
    llamadas++
    if (llamadas === 1) await enVuelo
    await ruta.continue()
  })
  await boton.click()
  await mas.click()
  await expect(item).toBeDisabled()
  await page.keyboard.press('Escape')
  soltar()
  await expect(resultado).toContainText(/Listo: se exportó 1 pesable a .*plu\.csv\.|Listo: se exportaron \d+ pesables a .*plu\.csv\./)
  expect(llamadas).toBe(1)
  expect(leerPLU()).toContain('PLU;NOMBRE;PRECIO_KG;TIPO\r\n')
  expect(leerPLU()).toContain('101;Jamón Cocido;12000,00;PESABLE\r\n')
  await expect(page.getByRole('alert')).toHaveCount(0)

  // Segundo clic: nada cambió.
  await boton.click()
  await expect(resultado).toContainText('El archivo ya estaba al día.')

  // Cambia el precio por kilo: el archivo se regenera solo, sin tocar el botón (RF-40, 10.4).
  const mod = await page.request.put(`/api/productos/${id}`, { headers: { Origin: ORIGEN }, data: cuerpoJamon(cat.id, 1_500_000) })
  expect(mod.status()).toBe(200)
  await expect.poll(leerPLU, { timeout: 15_000 }).toContain('101;Jamón Cocido;15000,00;PESABLE')
  await boton.click()
  await expect(resultado).toContainText('El archivo ya estaba al día.')

  await page.unroute('**/api/balanza/plu/exportar')
  await darDeBajaPLU(page, 101)
})

test('configuración: la sección Balanza cambia el archivo con PIN y rige al instante (ADR 0025, RN-21)', async ({ page }) => {
  const otraCarpeta = join(carpetaBalanza(), '..', 'balanza-otra')
  const otroArchivo = join(otraCarpeta, 'plu.csv')
  await abrirEmparejada(page)
  await page.goto('/#/configuracion/balanza')
  await expect(page.getByRole('heading', { name: 'Configuración', exact: true })).toBeVisible()

  const region = page.getByRole('region', { name: 'Balanza', exact: true })
  const campo = region.getByLabel('Archivo de PLU de la balanza')
  await expect(campo).toBeVisible()
  await expect(region).toContainText('generico-1')

  async function guardarConPin(ruta: string): Promise<void> {
    await campo.fill(ruta)
    await region.getByRole('button', { name: 'Guardar' }).click()
    const d = page.getByRole('dialog', { name: 'PIN del Dueño' })
    await expect(d).toBeVisible()
    await d.getByLabel('PIN del Dueño', { exact: true }).fill(PIN_E2E)
    await d.getByRole('button', { name: 'Aceptar', exact: true }).click()
    await expect(region.getByRole('status')).toContainText('Guardado.')
  }

  try {
    await guardarConPin(otroArchivo)
    const r = await page.request.post('/api/balanza/plu/exportar', { headers: { Origin: ORIGEN } })
    expect(r.status()).toBe(200)
    expect(((await r.json()) as { archivo: string }).archivo).toBe(otroArchivo)
    expect(existsSync(otroArchivo)).toBe(true)
  } finally {
    await page.goto('/#/configuracion/balanza')
    const c2 = page.getByRole('region', { name: 'Balanza', exact: true }).getByLabel('Archivo de PLU de la balanza')
    if ((await c2.inputValue()) !== '') {
      await c2.fill('')
      await page.getByRole('region', { name: 'Balanza', exact: true }).getByRole('button', { name: 'Guardar' }).click()
      const d = page.getByRole('dialog', { name: 'PIN del Dueño' })
      await d.getByLabel('PIN del Dueño', { exact: true }).fill(PIN_E2E)
      await d.getByRole('button', { name: 'Aceptar', exact: true }).click()
      await expect(page.getByRole('region', { name: 'Balanza', exact: true }).getByRole('status')).toContainText('Guardado.')
    }
    rmSync(otraCarpeta, { recursive: true, force: true })
  }
})
