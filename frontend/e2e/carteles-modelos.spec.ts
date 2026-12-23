// T-DIS-14 (RF-16, propuesta 0060, ADR 0078): el Dueño sube un modelo de cartel SVG desde el modal «Cartel» («Mis
// modelos»), el servidor lo revisa con la misma lista blanca que las etiquetas (sin {{precio}} o con un enlace externo
// no se guarda), aparece en la galería de la Epson con la vista de la oferta y sale por la cola de carteles (GS v 0) con
// su modelo. Backend e2e con POS_IMPRESORA=falso. Cada prueba da de baja el modelo y termina la oferta que creó.
import { expect, test, type Page } from '@playwright/test'
import { ORIGEN, abrirEmparejada, irAGestion, leerImpresoraFalsa } from './ayudas'

test.describe.configure({ mode: 'serial' })
test.use({ actionTimeout: 20_000, viewport: { width: 1366, height: 768 } })

const SUF = Date.now().toString(36).slice(-5)
const con = (data: object) => ({ headers: { Origin: ORIGEN }, data })
const GS_V_0_72 = Buffer.from([0x1d, 0x76, 0x30, 0x00, 0x48, 0x00])

const CABECERA = '<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 576 400" width="576" height="400">'
const PRECIO = '<text x="288" y="260" text-anchor="middle" font-family="Liberation Sans" font-size="150" font-weight="bold" fill="black">{{precio}}</text>'
const SVG_VALIDO =
  CABECERA +
  '<rect x="0" y="0" width="576" height="400" fill="white"/>' +
  '<rect x="0" y="0" width="576" height="70" fill="black"/>' +
  '<text x="288" y="50" text-anchor="middle" font-family="Liberation Sans" font-size="40" font-weight="bold" fill="white">OFERTA</text>' +
  '<text x="20" y="120" font-family="Liberation Sans" font-size="32" fill="black">{{nombre}}</text>' +
  PRECIO +
  '<text x="20" y="320" font-family="Liberation Sans" font-size="24" fill="black">Antes {{precio_antes}} · Ahorrás {{ahorro}}</text>' +
  '<text x="20" y="370" font-family="Liberation Sans" font-size="20" fill="black">{{vigencia}}</text>' +
  '</svg>'
const SVG_SIN_PRECIO = CABECERA + '<text x="20" y="120" font-size="32" fill="black">{{nombre}}</text></svg>'
const SVG_CON_ENLACE = CABECERA + PRECIO + '<rect x="0" y="0" width="10" height="10" href="https://ejemplo.com/a.png"/></svg>'

function diaBA(offsetDias: number): string {
  return new Intl.DateTimeFormat('en-CA', { timeZone: 'America/Argentina/Buenos_Aires' }).format(new Date(Date.now() + offsetDias * 86_400_000))
}
function instante(offsetDias: number, fin: boolean): string {
  const [a, m, d] = diaBA(offsetDias + (fin ? 1 : 0)).split('-').map(Number)
  return fin ? new Date(Date.UTC(a, m - 1, d, 2, 59, 59, 999)).toISOString() : new Date(Date.UTC(a, m - 1, d, 3, 0, 0, 0)).toISOString()
}

async function ofertaDePrecio(page: Page): Promise<{ id: number; titulo: string }> {
  const cats = (await (await page.request.get('/api/categorias')).json()) as Array<{ id: number; nombre: string }>
  const cat = cats.find((c) => c.nombre === 'General') ?? cats[0]
  const p = await page.request.post(
    '/api/productos',
    con({
      referencia: null,
      nombre: `Aceite Modelo ${SUF}`,
      marca: null,
      categoria_id: cat.id,
      proveedor_id: null,
      tipo: 'NORMAL',
      codigo_generico: null,
      plu: null,
      costo_centavos: 250_000,
      precio_venta_centavos: 450_000,
      precio_kg_centavos: null,
      margen_estimado_pb: null,
    }),
  )
  expect(p.status(), await p.text()).toBe(201)
  const productoId = ((await p.json()) as { id: number }).id
  const titulo = `Aceite modelo ${SUF}`
  const r = await page.request.post(
    '/api/ofertas',
    con({ titulo, tipo: 'PRECIO', precio_centavos: 399_000, vigencia_desde: instante(-1, false), vigencia_hasta: instante(5, true), items: [{ producto_id: productoId, cantidad_milesimas: 1000, rol: 'ITEM' }] }),
  )
  expect(r.status(), await r.text()).toBe(201)
  return ((await r.json()) as { oferta: { id: number; titulo: string } }).oferta
}

async function darDeBaja(page: Page, nombre: string): Promise<void> {
  const r = await page.request.get('/api/carteles/modelos')
  if (r.status() !== 200) return
  for (const m of ((await r.json()) as { modelos: Array<{ id: number; nombre: string }> }).modelos) {
    if (m.nombre === nombre) await page.request.post(`/api/carteles/modelos/${m.id}/baja`, con({}))
  }
}

async function subirArchivo(page: Page, nombre: string, svg: string): Promise<void> {
  await page.getByTestId('modelo-cartel-archivo').setInputFiles({ name: nombre, mimeType: 'image/svg+xml', buffer: Buffer.from(svg, 'utf8') })
}

test('carteles: RF-16 el Dueño sube su modelo de cartel, lo ve con la oferta y lo imprime por la cola', async ({ page }) => {
  await abrirEmparejada(page)
  const o = await ofertaDePrecio(page)
  const nombreModelo = `Mi cartel ${SUF}`
  try {
    // «Modelos» (#/etiquetas/modelos) → «Subir un modelo» → «Cartel».
    await page.goto('/#/etiquetas/modelos')
    await expect(page.getByTestId('modelos-cartel-grupo')).toBeVisible()
    await page.getByTestId('modelos-subir').click()
    await page.getByTestId('subir-tipo-cartel').click()
    const admin = page.getByTestId('modal-modelos-cartel')
    await expect(admin).toBeVisible()

    // El mismo validador que las etiquetas: sin {{precio}} y con un enlace externo no se puede guardar.
    await subirArchivo(page, 'sin-precio.svg', SVG_SIN_PRECIO)
    await expect(admin.getByTestId('modelo-cartel-error')).toContainText('le falta el precio')
    await expect(admin.getByTestId('modelo-cartel-guardar')).toBeDisabled()
    await subirArchivo(page, 'con-enlace.svg', SVG_CON_ENLACE)
    await expect(admin.getByTestId('modelo-cartel-error')).toContainText('enlace')
    await expect(admin.getByTestId('modelo-cartel-guardar')).toBeDisabled()

    // Uno válido: qué trae, vista con la oferta, nombre y guardar.
    await subirArchivo(page, 'mi-cartel.svg', SVG_VALIDO)
    await expect(admin.getByTestId('modelo-cartel-que-trae')).toContainText('Precio')
    await expect(admin.getByTestId('modelo-cartel-vista')).toHaveAttribute('src', /^data:image\/svg\+xml/)
    await admin.getByLabel('Nombre').fill(nombreModelo)
    await admin.getByTestId('modelo-cartel-guardar').click()
    await expect(admin).toHaveCount(0)
    const grupo = page.getByTestId('modelos-cartel-grupo')
    await expect(grupo.getByTestId('aviso-modelos-cartel')).toContainText(`Se guardó «${nombreModelo}»`)
    await expect(grupo.locator(`[data-testid="modelo-cartel-tarjeta"][data-modelo="${nombreModelo}"]`)).toBeVisible()
    await test.info().attach('ModelosCartel', { body: await page.screenshot(), contentType: 'image/png' })

    // «Carteles» con la oferta tildada: en la galería del Mostrador, después de los fijos; elegido, la vista previa es el modelo con los datos de la oferta.
    await irAGestion(page, 'Ofertas')
    await page.locator('[data-testid="oferta-fila"]', { hasText: o.titulo }).getByTestId('oferta-abrir').click()
    await page.getByTestId('oferta-publicar-ficha').click()
    await expect(page).toHaveURL(/#\/etiquetas\/carteles$/)
    await expect(page.getByTestId('cartel-molde')).toBeVisible()
    await page.getByTestId('cartel-medio-mostrador').click()
    const propio = page.getByTestId('cartel-modelo').locator('option', { hasText: nombreModelo })
    await expect(propio).toHaveCount(1)
    await page.getByTestId('cartel-modelo').selectOption({ label: nombreModelo })
    await expect(page.getByTestId('cartel-vista-subido')).toHaveAttribute('src', /^data:image\/svg\+xml/)
    await test.info().attach('CartelConModelo', { body: await page.screenshot(), contentType: 'image/png' })

    // Imprimir: por la cola de carteles, como imagen, con el modelo.
    const antes = leerImpresoraFalsa().length
    await page.getByTestId('cartel-imprimir').click()
    await expect(page.getByTestId('cartel-impreso')).toContainText('Impreso')
    expect(leerImpresoraFalsa().subarray(antes).indexOf(GS_V_0_72)).toBeGreaterThanOrEqual(0)
    const cola = (await (await page.request.get('/api/carteles?estado=IMPRESA')).json()) as Array<{ oferta_id: number | null; modelo_cartel_id: number | null; alto_px: number }>
    const mio = cola.filter((c) => c.oferta_id === o.id)
    expect(mio).toHaveLength(1)
    expect(mio[0].modelo_cartel_id).not.toBeNull()
    expect(mio[0].alto_px).toBe(400)

    // El tacho de «Modelos», deja de estar en la galería.
    await page.goto('/#/etiquetas/modelos')
    const tarjeta = page.locator(`[data-testid="modelo-cartel-tarjeta"][data-modelo="${nombreModelo}"]`)
    await tarjeta.getByTestId('modelo-cartel-eliminar').click()
    await page.getByRole('button', { name: 'Eliminar modelo' }).click()
    await expect(page.getByTestId('modelos-cartel-grupo').getByTestId('aviso-modelos-cartel')).toContainText(`Se eliminó «${nombreModelo}»`)
    await expect(tarjeta).toHaveCount(0)
    await page.goto('/#/etiquetas/carteles')
    await expect(page.getByTestId('pestana-carteles')).toBeVisible()
    await expect(propio).toHaveCount(0)
  } finally {
    await darDeBaja(page, nombreModelo)
    await page.request.post(`/api/ofertas/${o.id}/finalizar`, con({}))
  }
})
