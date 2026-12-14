// RF-03, RN-06, RN-15, RN-17, RN-20, @PC-4 HU-02 "Etiqueta de balanza con importe"
// (T-PC4-01, tanda 3): la ráfaga del lector con la etiqueta EAN-13 de la balanza
// agrega el pesable por el importe impreso; una etiqueta mal leída se rechaza
// con aviso y sonido; un PLU sin pesable avisa sin «Crear producto ahora»; con el
// cobro abierto la ráfaga se ignora (RN-15). Backend e2e con adaptadores falsos
// (e2e/servidor.sh), formato por defecto de config/features.json:
// { prefijos: ["20"], plu_digitos: 5, valor: "importe", valor_digitos: 5, decimales: 0 }.
//
// Códigos (12 dígitos + verificador EAN-13):
//   2000101012009 → PLU 101, $1.200 (valor 01200); con $12.000/kg son 100 g.
//   2000101012008 → mismo código con el verificador mal.
//   2000201012008 → PLU 201, sin pesable cargado.
//
// Contrato de pantalla que asume la spec (la etiqueta es una lectura más; no hay pantalla nueva):
//   - Ticket: fila data-testid="ticket-item" «Jamón Cocido», «$1.200», «0,100 kg»; ticket-total «$1.200».
//   - Rechazos: role="alert" con los textos del backend (no es «Ese código no existe.»),
//     sin botón «Crear producto ahora»; ticket intacto; suena el tono de error.
//   - Con el modal «Cobrar venta» abierto: data-testid="aviso-lector" = «Terminá el cobro antes de escanear».
//   - Limpieza al terminar: da de baja «Jamón Cocido» PLU 101 y vacía el ticket.
import { expect, test, type Page } from '@playwright/test'
import {
  MS_HUMANO,
  ORIGEN,
  abrirEmparejada,
  asegurarTurnoAbierto,
  contarTonosError,
  escanearConLector,
  limpiarTicketSiExiste,
  tonosError, TITULO_COBRO, BOTON_CREAR_PRODUCTO} from './ayudas'

test.describe.configure({ mode: 'serial' })

const ETIQUETA_JAMON_1200 = '2000101012009'
const ETIQUETA_INVALIDA = '2000101012008'
const ETIQUETA_PLU_201 = '2000201012008'

interface ProductoAPI {
  id: number
  nombre: string
  plu: number | null
  activo: boolean
}

async function darDeBajaPLU(page: Page, plu: number): Promise<void> {
  const r = await page.request.get('/api/productos?tipo=PESABLE')
  expect(r.status()).toBe(200)
  for (const p of (await r.json()) as ProductoAPI[]) {
    if (p.plu === plu && p.activo) {
      const baja = await page.request.post(`/api/productos/${p.id}/baja`, { headers: { Origin: ORIGEN } })
      expect(baja.status()).toBe(204)
    }
  }
}

/** «Jamón Cocido» PLU 101, $12.000/kg, costo $8.000/kg (datos del documento). */
async function prepararJamon(page: Page): Promise<void> {
  await darDeBajaPLU(page, 101)
  const cats = (await (await page.request.get('/api/categorias')).json()) as Array<{ id: number; nombre: string }>
  const cat = cats.find((c) => c.nombre === 'Fiambrería') ?? cats[0]
  const creado = await page.request.post('/api/productos', {
    headers: { Origin: ORIGEN },
    data: {
      referencia: null, nombre: 'Jamón Cocido', marca: null, categoria_id: cat.id, proveedor_id: null,
      tipo: 'PESABLE', codigo_generico: null, plu: 101, costo_centavos: 800_000,
      precio_venta_centavos: null, precio_kg_centavos: 1_200_000, margen_estimado_pb: null,
    },
  })
  expect(creado.status()).toBe(201)
}

test('etiqueta de balanza: importe $1.200 de Jamón Cocido, rechazos y cobro abierto (RF-03, RN-15, @PC-4 HU-02)', async ({ page }) => {
  await contarTonosError(page)
  await abrirEmparejada(page)
  await asegurarTurnoAbierto(page)
  await limpiarTicketSiExiste(page)
  await prepararJamon(page)
  await darDeBajaPLU(page, 201)
  await page.reload()

  const campoCodigo = page.getByLabel('Código')
  await campoCodigo.click()

  // Escenario: la ráfaga agrega la línea por el importe de la etiqueta.
  await escanearConLector(page, ETIQUETA_JAMON_1200)
  await expect(page.getByTestId('ticket-item')).toHaveCount(1)
  const fila = page.getByTestId('ticket-item').nth(0)
  await expect(fila).toContainText('Jamón Cocido')
  await expect(fila).toContainText('$1.200')
  await expect(fila).toContainText('0,100 kg')
  await expect(page.getByTestId('ticket-total')).toHaveText('$1.200')
  await expect(page.getByRole('alert')).toHaveCount(0)

  // Dígito verificador mal: aviso con sonido, ticket intacto, sin «Crear producto ahora».
  const tonos0 = await tonosError(page)
  await escanearConLector(page, ETIQUETA_INVALIDA)
  await expect(page.getByRole('alert')).toContainText('La etiqueta de la balanza no se leyó bien. Escaneala de nuevo.')
  await expect(page.getByRole('button', { name: BOTON_CREAR_PRODUCTO, exact: true })).toHaveCount(0)
  await expect.poll(() => tonosError(page)).toBeGreaterThan(tonos0)
  await expect(page.getByTestId('ticket-item')).toHaveCount(1)
  await expect(page.getByTestId('ticket-total')).toHaveText('$1.200')
  await page.keyboard.press('Escape')
  await expect(page.getByRole('alert')).toHaveCount(0)

  // PLU sin pesable cargado: aviso sin alta rápida.
  await escanearConLector(page, ETIQUETA_PLU_201)
  await expect(page.getByRole('alert')).toContainText('No hay un pesable cargado con el PLU 201.')
  await expect(page.getByRole('button', { name: BOTON_CREAR_PRODUCTO, exact: true })).toHaveCount(0)
  await expect(page.getByTestId('ticket-item')).toHaveCount(1)
  await expect(page.getByTestId('ticket-total')).toHaveText('$1.200')
  await page.keyboard.press('Escape')
  await expect(page.getByRole('alert')).toHaveCount(0)

  // RN-15: con el cobro abierto la ráfaga se ignora, con sonido y aviso.
  await page.waitForTimeout(MS_HUMANO)
  await page.keyboard.press(' ')
  const modal = page.getByRole('dialog', { name: TITULO_COBRO })
  await expect(modal).toBeVisible()
  const tonos1 = await tonosError(page)
  await escanearConLector(page, ETIQUETA_JAMON_1200)
  await expect.poll(() => tonosError(page)).toBeGreaterThan(tonos1)
  await expect(page.getByTestId('aviso-lector')).toHaveText('Terminá el cobro antes de escanear')
  await page.waitForTimeout(MS_HUMANO)
  await page.keyboard.press('Escape')
  await expect(modal).toHaveCount(0)
  await expect(page.getByTestId('ticket-item')).toHaveCount(1)
  await expect(page.getByTestId('ticket-total')).toHaveText('$1.200')

  // RF-60: otra etiqueta igual no agrupa, suma otra línea.
  await campoCodigo.click()
  await escanearConLector(page, ETIQUETA_JAMON_1200)
  await expect(page.getByTestId('ticket-item')).toHaveCount(2)
  await expect(page.getByTestId('ticket-total')).toHaveText('$2.400')

  await limpiarTicketSiExiste(page)
  await darDeBajaPLU(page, 101)
})
