// RF-14 RF-16 RF-30 RF-63 RN-06 RN-15 RN-18 RN-25 CP-88 @PC-5 HU-11 (propuesta 0130, T-NUE-135): una oferta por kilo de punta
// a punta: la ficha, los botones y el recuadro de la caja, el ticket, la búsqueda, el consultor y el cartel. Láminas 0130-1 a -4.
import { expect, test, type Page } from '@playwright/test'
import { ORIGEN, abrirEmparejada, asegurarTurnoAbierto, esperarConectada, filaUltimo, irAPantallaGestion, limpiarTicketSiExiste, volverALaCaja } from './ayudas'

test.use({ actionTimeout: 15_000, viewport: { width: 1366, height: 768 } })

const SUF = Date.now().toString(36).slice(-4)
const con = (data: object) => ({ headers: { Origin: ORIGEN }, data })
const DIR = process.env.POS_CAPTURAS_KILO

async function captura(page: Page, nombre: string): Promise<void> {
  if (DIR) await page.screenshot({ path: `${DIR}/${nombre}.png` })
  else await test.info().attach(nombre, { body: await page.screenshot(), contentType: 'image/png' })
}
function diaBA(dias: number): string {
  return new Intl.DateTimeFormat('en-CA', { timeZone: 'America/Argentina/Buenos_Aires' }).format(new Date(Date.now() + dias * 86_400_000))
}
async function alta(page: Page, nombre: string, categoria: string, precioKg: number, costoKg: number): Promise<{ id: number; plu: number }> {
  const cats = (await (await page.request.get('/api/categorias')).json()) as { id: number; nombre: string }[]
  const cat = cats.find((c) => c.nombre === categoria)
  if (!cat) throw new Error(`falta la categoría ${categoria}`)
  for (let i = 0; i < 10; i++) {
    const plu = 200 + ((Date.now() + i * 13) % 150)
    const r = await page.request.post('/api/productos', con({ referencia: null, nombre, marca: null, categoria_id: cat.id, proveedor_id: null, tipo: 'PESABLE', codigo_generico: null, plu, costo_centavos: costoKg, precio_venta_centavos: null, precio_kg_centavos: precioKg, margen_estimado_pb: null }))
    if (r.status() === 201) return { id: ((await r.json()) as { id: number }).id, plu }
  }
  throw new Error('no hay PLU libre')
}

test('oferta por kilo: se arma, la caja la cobra y sale en el cartel', async ({ page }) => {
  test.setTimeout(120_000)
  await abrirEmparejada(page)
  await asegurarTurnoAbierto(page)
  await limpiarTicketSiExiste(page)
  const nombre = `Tomate ${SUF}`
  const tomate = await alta(page, nombre, 'Verdulería', 200_000, 100_000)
  const jamon = await alta(page, `Jamón ${SUF}`, 'Fiambrería', 1_490_000, 800_000)
  const ids: number[] = []
  try {
    // La ficha (0130-1).
    await irAPantallaGestion(page, 'ofertas')
    await page.goto('/#/ofertas/nueva')
    await page.getByTestId('oferta-titulo').fill(`${nombre} de oferta`)
    await page.getByTestId('buscar-producto-oferta').fill(nombre)
    await page.getByTestId('oferta-resultado-busqueda').first().click()
    await expect(page.getByTestId('oferta-producto')).toContainText('se vende por peso')
    await expect(page.getByTestId('oferta-producto')).toContainText('$2.000 el kilo')
    await expect(page.getByTestId('oferta-normal-kilo')).toHaveText('Normal: $2.000 el kilo')
    await expect(page.getByTestId('oferta-aviso-balanza')).toContainText('Las etiquetas ya impresas se cobran por lo que dicen.')
    await page.getByLabel('Precio por kilo').fill('1500')
    await page.getByTestId('oferta-hasta').fill(diaBA(7))
    await expect(page.getByTestId('sim-margen')).toContainText('$500 por kilo')
    await page.getByTestId('oferta-guardar-activar').click()
    await expect(page.getByTestId('oferta-ok')).toBeVisible()
    ids.push(Number(/ofertas\/(\d+)/.exec(page.url())?.[1]))
    await captura(page, '1-ficha')
    await page.goto('/#/ofertas')
    await expect(page.getByTestId('oferta-fila').filter({ hasText: nombre }).getByTestId('oferta-precio-kilo')).toHaveText('$1.500 el kilo')
    await captura(page, '1b-lista')

    // La caja (0130-3 y -4).
    await volverALaCaja(page)
    await esperarConectada(page)
    await page.getByRole('tab', { name: /Verdulería/ }).click()
    const boton = page.getByTestId('boton-panel').filter({ hasText: nombre })
    await expect(boton.getByTestId('boton-oferta')).toHaveText('Oferta $2.000/kg')
    await expect(boton).toContainText('$1.500/kg')
    await boton.click()
    const recuadro = page.getByTestId('modal-pesable')
    await expect(recuadro).toContainText('$1.500 el kilo · Oferta, antes $2.000')
    await page.getByLabel('Gramos').fill('800')
    await expect(page.getByTestId('vista-previa-pesable')).toHaveText('$1.200')
    await captura(page, '4-recuadro')
    await page.keyboard.press('Enter')
    await expect(filaUltimo(page).getByTestId('item-oferta')).toHaveText('Oferta')
    await expect(filaUltimo(page)).toContainText('$1.500 el kilo')
    await expect(page.getByTestId('ticket-total')).toHaveText('$1.200')
    await expect(page.getByLabel('Código')).toBeFocused() // RN-15
    await captura(page, '3-caja')
    // Por importe se paga lo pedido y se lleva más.
    await page.getByLabel('Código').fill(String(tomate.plu))
    await page.keyboard.press('Enter')
    await recuadro.getByRole('tab', { name: 'Por importe' }).click()
    await page.getByLabel('Importe').fill('1500')
    await expect(page.getByTestId('vista-previa-pesable')).toHaveText('1,000 kg')
    await page.keyboard.press('Enter')
    await expect(page.getByTestId('ticket-total')).toHaveText('$2.700')
    await expect(filaUltimo(page)).toContainText('1,000 kg')

    // Búsqueda y consultor.
    await page.getByRole('button', { name: 'Buscar' }).click()
    await page.locator('#campo-busqueda').fill(nombre)
    const fila = page.getByTestId('resultado-busqueda').filter({ hasText: nombre })
    await expect(fila.getByTestId('resultado-oferta')).toHaveText('Oferta $2.000/kg')
    await expect(fila).toContainText('$1.500/kg')
    await captura(page, '5-busqueda')
    await page.keyboard.press('Escape')
    await page.getByRole('button', { name: 'Consultar precio' }).click()
    await page.getByLabel('Código o nombre').fill(String(tomate.plu))
    await page.keyboard.press('Enter')
    const ficha = page.getByTestId('ficha-consultor')
    await expect(ficha).toContainText('Oferta, antes $2.000')
    await expect(ficha).toContainText(/\$1\.500 el kilo hasta el \d\d\/\d\d/)
    await captura(page, '6-consultor')
    await page.keyboard.press('Escape')

    // El cartel (0130-2): verdulería, el kilo; fiambrería, los 100 g.
    const r = await page.request.post('/api/ofertas', con({ titulo: `Jamón ${SUF} de oferta`, tipo: 'PRECIO', precio_centavos: 1_200_000, items: [{ producto_id: jamon.id, cantidad_milesimas: 1000, rol: 'ITEM' }], vigencia_desde: `${diaBA(0)}T03:00:00Z`, vigencia_hasta: `${diaBA(5)}T02:59:59Z`, estado: 'ACTIVA' }))
    expect(r.status(), await r.text()).toBe(201)
    ids.push(((await r.json()) as { oferta: { id: number } }).oferta.id)
    for (const [titulo, precio, unidad, otro] of [[`${nombre} de oferta`, '1.500', 'el kilo', 'Antes $2.000 el kilo'], [`Jamón ${SUF} de oferta`, '1.200', 'los 100 g', '$12.000 el kilo']]) {
      await page.goto('/#/ofertas')
      const f = page.getByTestId('oferta-fila').filter({ hasText: titulo })
      await f.getByTestId('oferta-abrir').click()
      await page.getByTestId('oferta-publicar-ficha').click()
      const molde = page.getByTestId('cartel-molde')
      await expect(molde).toContainText(precio)
      await expect(molde).toContainText(unidad)
      await expect(molde).toContainText(otro)
      await captura(page, `2-cartel-${unidad.replace(/ /g, '-')}`)
    }
  } finally {
    for (const id of ids) await page.request.post(`/api/ofertas/${id}/finalizar`, con({}))
    for (const p of [tomate, jamon]) await page.request.post(`/api/productos/${p.id}/baja`, { headers: { Origin: ORIGEN } })
    await limpiarTicketSiExiste(page)
  }
})
