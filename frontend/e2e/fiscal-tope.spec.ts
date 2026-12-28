// T-PC3-09 tanda 3: tope anual, proyección y recordatorio. RF-09, RF-11, RF-70, RN-02, RN-21,
// @PC-3 HU-21 «Recordatorio de recategorización» y «Proyección de tope», ADR 0028 (solo mouse).
//
// Contrato de pantalla:
//   - Configuración → región «Tope anual» (dentro de la sección CUITs), con
//     data-testid="tope-aclaracion" (texto de la aclaración del backend),
//     formulario con «Categoría», «Tope anual (pesos)», «Vigente desde» y botón
//     «Guardar tope» (pide «PIN del Dueño»); role="status" «Tope guardado».
//   - Por cada CUIT, un listitem de la región con data-testid="tope-porcentaje"
//     (p. ej. «60%»), data-testid="tope-facturado", data-testid="tope-proyeccion".
//   - Caja: aviso role="status" con nombre «Recategorización» y el texto de
//     textoRecordatorio, el facturado de cada CUIT y el botón «Entendido»
//     (descarte por turno + vencimiento en localStorage); no modal.
import { expect, test, type Locator, type Page } from '@playwright/test'
import { PIN_E2E, abrirEmparejada, asegurarTurnoAbierto, duenoSinVerificar, irAGestion, irASeccionConfiguracion } from './ayudas'

test.describe.configure({ mode: 'serial' })

const CUIT = '20300000011'

function resumen(extra: Record<string, unknown> = {}) {
  return {
    aclaracion: 'Mide lo facturado desde el POS, no los ingresos brutos que usa ARCA.',
    ventana: { desde: '2026-07-01', hasta: '2027-07-01' },
    cuits: [
      {
        cuit: CUIT, razon_social: 'Almacén con certificado por vencer', categoria: 'C', tope_anual_centavos: 1_000_000_000,
        facturado_centavos: 600_000_000, en_tramite_centavos: 0, categoria_invalida: false,
        porcentaje_pb: 6000, nivel: 'normal', margen_centavos: 400_000_000, proyeccion: { tipo: 'meses', meses: 5 },
      },
    ],
    cuit_sugerido: CUIT,
    recordatorio: null,
    ...extra,
  }
}

async function simular(page: Page, cuerpo: unknown): Promise<void> {
  await page.route('**/api/fiscal/tope', (r) => r.fulfill({ json: cuerpo }))
}

async function irATope(page: Page) {
  await irAGestion(page, 'Configuración')
  await irASeccionConfiguracion(page, 'facturacion')
  const region = page.getByRole('region', { name: 'Facturación y tope', exact: true })
  // Lienzo 00f4: la pantalla es la lista de CUIT con su ficha; el tope y las categorías están en la ficha.
  await region.getByTestId(`cuit-fila-${CUIT}`).click()
  return region
}

// RF-11 RN-21 RF-09: el tope se carga con PIN y la pantalla muestra % y aclaración (backend real).
test('tope: cargar el tope de la categoría con PIN muestra el porcentaje y la aclaración', async ({ page }) => {
  await abrirEmparejada(page)
  // La categoría del CUIT sembrado se fija por la API con PIN (como la guardaría el Dueño).
  const lista = await (await page.request.get('/api/fiscal/cuits')).json() as { cuits: Array<Record<string, unknown>> }
  const fila = lista.cuits.find((c) => c.cuit === CUIT)!
  const put = await page.request.put(`/api/fiscal/cuits/${CUIT}`, {
    data: {
      domicilio: fila.domicilio || 'Mitre 123', inicio_actividades: fila.inicio_actividades || '2019-03-01',
      iibb: fila.iibb, punto_venta: fila.punto_venta ?? 3, categoria: 'C', pin: PIN_E2E,
    },
  })
  expect(put.ok()).toBe(true)

  const region = await irATope(page)
  await expect(region.getByTestId('tope-aclaracion')).toContainText('ingresos brutos')
  await region.getByTestId('topes-categoria').getByRole('button', { name: 'Cambiar los topes' }).click()
  const topes = page.getByRole('dialog', { name: 'Cambiar los topes' })
  await topes.getByLabel('Categoría').selectOption('C')
  await topes.getByLabel('Tope anual', { exact: true }).fill('10000000')
  await topes.getByLabel('Vale desde').fill('01/01/2020')
  await topes.getByRole('button', { name: 'Guardar tope · PIN' }).click()
  const pin = page.getByRole('dialog', { name: 'PIN del Dueño' })
  await pin.getByLabel('PIN del Dueño', { exact: true }).fill(PIN_E2E)
  await pin.getByRole('button', { name: 'Aceptar', exact: true }).click()
  await expect(topes.getByRole('status').filter({ hasText: 'Tope guardado' })).toBeVisible()
  await topes.getByRole('button', { name: 'Volver', exact: true }).click()

  const fila2 = region.getByTestId('cuit-ficha')
  await expect(fila2.getByTestId('tope-facturado')).toContainText('de $10.000.000')
  const topesApi = await (await page.request.get('/api/fiscal/topes')).json() as Array<{ categoria: string; tope_anual_centavos: number }>
  expect(topesApi.find((t) => t.categoria === 'C')?.tope_anual_centavos).toBe(1_000_000_000)
})

// RF-11 RF-70 (I33): un tope de más de $100.000.000 se carga escrito como lo muestra la lista, y lo que no se entiende dice cómo escribirlo.
test('tope: se carga uno de más de cien millones con puntos de miles', async ({ page }) => {
  await abrirEmparejada(page)
  const region = await irATope(page)
  await region.getByTestId('topes-categoria').getByRole('button', { name: 'Cambiar los topes' }).click()
  const topes = page.getByRole('dialog', { name: 'Cambiar los topes' })
  await topes.getByLabel('Categoría').selectOption('K')
  await topes.getByLabel('Vale desde').fill('01/01/2020')
  await topes.getByLabel('Tope anual', { exact: true }).fill('108.357.08')
  await topes.getByRole('button', { name: 'Guardar tope · PIN' }).click()
  await expect(topes.getByText('No se entiende el tope. Escribilo así: 95.000.000,50.')).toBeVisible()
  await topes.getByLabel('Tope anual', { exact: true }).fill('108.357.084,05')
  await topes.getByRole('button', { name: 'Guardar tope · PIN' }).click()
  const pin = page.getByRole('dialog', { name: 'PIN del Dueño' })
  await pin.getByLabel('PIN del Dueño', { exact: true }).fill(PIN_E2E)
  await pin.getByRole('button', { name: 'Aceptar', exact: true }).click()
  await expect(topes.getByRole('status').filter({ hasText: 'Tope guardado' })).toBeVisible()
  await expect(topes.getByRole('listitem').filter({ hasText: 'Categoría K' })).toContainText('$108.357.084,05')
})

// @PC-3 HU-21 «Recordatorio de recategorización»: 1 de julio -> hasta el 5 de agosto.
test('tope: al abrir la caja el 1/7 sale el recordatorio con el facturado y «Entendido» lo cierra', async ({ page }) => {
  await simular(page, resumen({ recordatorio: { vence: '2027-08-05' } }))
  await abrirEmparejada(page)
  await asegurarTurnoAbierto(page)
  const aviso = page.getByRole('status', { name: 'Recategorización' })
  await expect(aviso).toContainText('Recategorización hasta el 5 de agosto')
  await expect(aviso).toContainText('Almacén con certificado por vencer')
  await expect(aviso).toContainText('6.000.000')
  // No bloquea: la caja sigue operable.
  await expect(page.getByRole('heading', { name: 'Caja', exact: true })).toBeVisible()
  await aviso.getByRole('button', { name: 'Entendido' }).click()
  await expect(aviso).toHaveCount(0)
  await page.reload()
  await expect(page.getByRole('heading', { name: 'Caja', exact: true })).toBeVisible()
  await expect(page.getByRole('status', { name: 'Recategorización' })).toHaveCount(0)
})

// @PC-3 HU-21 «Proyección de tope»: 60% del tope, 8% por mes -> 5 meses.
test('tope: un CUIT con el 60% facturado y 8% por mes muestra «a este ritmo pasás el tope en 5 meses»', async ({ page }) => {
  await simular(page, resumen())
  await abrirEmparejada(page)
  const region = await irATope(page)
  const fila = region.getByTestId('cuit-ficha')
  await expect(fila.getByRole('img', { name: 'Va por el 60 % del tope' })).toBeVisible()
  await expect(fila.getByTestId('tope-proyeccion')).toContainText('Estimación: a este ritmo pasás el tope en 5 meses.')
})

// RF-11 RN-02 RN-21 (ADR 0112): lo facturado afuera se carga por mes con PIN y suma al total del tope.
test('tope: cargar, corregir y borrar un mes facturado afuera', async ({ page }) => {
  await abrirEmparejada(page)
  const region = await irATope(page)
  const panel = region.getByTestId('facturado-afuera')
  await expect(panel.getByTestId('externo-total')).toHaveText('$0')
  const mes = new Intl.DateTimeFormat('en-CA', { timeZone: 'America/Argentina/Buenos_Aires' }).format(new Date()).slice(0, 7)
  const fila = panel.getByTestId(`externo-mes-${mes}`)

  // Con un PIN bueno ya puesto, la ventana no lo pide (ADR 0133); si el Dueño sale, el backend lo exige y aparece.
  const pedirDeNuevo = async (d: Locator): Promise<void> => {
    await expect(d.getByTestId('ventana-pin-aceptar')).toBeVisible()
    await expect(d.getByTestId('ventana-pin-campo')).toHaveCount(0)
    await duenoSinVerificar(page)
    await d.getByTestId('ventana-pin-aceptar').click()
  }
  const cargar = async (monto: string, conPinPrevio = false): Promise<void> => {
    await fila.getByTestId('externo-cargar').click()
    const d = page.getByTestId('modal-externo')
    await d.getByTestId('externo-monto').fill(monto)
    if (conPinPrevio) await pedirDeNuevo(d)
    await d.getByTestId('ventana-pin-campo').fill(PIN_E2E)
    await d.getByTestId('ventana-pin-aceptar').click()
    await expect(d).toHaveCount(0)
  }
  await cargar('1250,50')
  await expect(fila).toContainText('$1.250,50')
  await expect(panel.getByTestId('externo-total')).toHaveText('$1.250,50')
  await expect(region.getByTestId('tope-desglose')).toContainText('Facturado afuera $1.250,50')
  await cargar('2000', true)
  await expect(panel.getByTestId('externo-total')).toHaveText('$2.000')

  await fila.getByTestId('externo-borrar').click()
  const borrar = page.getByTestId('modal-externo-borrar')
  await pedirDeNuevo(borrar)
  await borrar.getByTestId('ventana-pin-campo').fill(PIN_E2E)
  await borrar.getByTestId('ventana-pin-aceptar').click()
  await expect(panel.getByTestId('externo-total')).toHaveText('$0')
  await expect(fila).toContainText('—')
})
