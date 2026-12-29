// Simulación 2026-12-29 (FIX-20261229-simulacion-3, L3 y L4). RF-06, RF-13, RF-23, RF-43: a 1366, los importes de ocho cifras
// se leen enteros en caja, cliente, producto y Hoy, y en la lista de clientes no se cortan los días de vencido.
import { expect, test, type Locator, type Page } from '@playwright/test'
import { PIN_E2E, abrirEmparejada, asegurarProducto, asegurarTurnoAbierto, escanearConLector, limpiarTicketSiExiste } from './ayudas'
import { crearClienteFiado } from './ayudas-fiado'

test.use({ actionTimeout: 15_000, viewport: { width: 1366, height: 768 }, locale: 'es-AR' })

const CARO = '7798003000942'
const PRECIO = 1_234_567_890 // $12.345.678,90

/** El texto entra en su caja, en un solo renglón, y no lo pisa el que sigue. */
async function seLeenEnteros(...en: Locator[]): Promise<void> {
  const cajas: Array<{ texto: string | null; izq: number; der: number; corte: number; renglones: number }> = []
  for (const l of en) {
    cajas.push(
      await l.evaluate((e) => {
        const r = document.createRange()
        r.selectNodeContents(e)
        const t = r.getBoundingClientRect()
        // Lo que de verdad se ve: se corta donde corta el primer padre con `overflow`.
        // Una celda de tabla con «…» corta en su borde de adentro.
        const s = getComputedStyle(e)
        let corte = s.textOverflow === 'ellipsis' ? e.getBoundingClientRect().right - parseFloat(s.paddingRight) : Infinity
        for (let p: Element | null = e; p !== null; p = p.parentElement) {
          if (getComputedStyle(p).overflowX !== 'visible') corte = Math.min(corte, p.getBoundingClientRect().right)
        }
        return { texto: e.textContent, izq: t.left, der: t.right, corte, renglones: new Set([...r.getClientRects()].map((x) => Math.round(x.top))).size }
      }),
    )
  }
  cajas.forEach((c, i) => {
    expect(c.der, `«${c.texto}» cortado`).toBeLessThanOrEqual(c.corte + 0.5)
    expect(c.renglones, `«${c.texto}» en más de un renglón`).toBe(1)
    if (i > 0) expect(cajas[i - 1].der, `«${cajas[i - 1].texto}» pisa a «${c.texto}»`).toBeLessThanOrEqual(c.izq)
  })
}

const clienteDePrueba = (page: Page): Promise<number> => crearClienteFiado(page, `Importes largos ${Date.now()}`, 1_000_000, 0)

test('L3: en la caja, precio e importe no se pisan ni los tapa el botón de quitar', async ({ page }) => {
  await abrirEmparejada(page)
  await asegurarTurnoAbierto(page)
  await limpiarTicketSiExiste(page)
  await asegurarProducto(page, { nombre: 'Heladera de ocho cifras', precioCentavos: PRECIO, codigos: [{ codigo: CARO }] })
  await escanearConLector(page, CARO)
  await escanearConLector(page, CARO)
  const fila = page.getByTestId('ticket-item').first()
  await expect(fila).toContainText('$24.691.357,80')
  await seLeenEnteros(fila.getByTestId('item-precio'), fila.getByTestId('item-importe'), fila.getByTestId('quitar-item'))
  await page.screenshot({ path: test.info().outputPath('caja.png') })
  await limpiarTicketSiExiste(page)
})

test('L3: en la ficha del cliente, importe y saldo no se pisan', async ({ page }) => {
  await abrirEmparejada(page)
  const id = await clienteDePrueba(page)
  await page.route(new RegExp(`/api/clientes/${id}/movimientos`), async (r) => {
    const resp = await r.fetch()
    const cuerpo = (await resp.json()) as Record<string, unknown>
    const mov = {
      id: 1, cliente_id: id, venta_id: 1, turno_id: 1, usuario_id: 1, tipo: 'CARGO', monto_centavos: 4_938_771_560, facturado: false, nota: null,
      fecha_hora: '2026-12-29T11:02:00Z', created_at: '2026-12-29T11:02:00Z', venta_numero_ticket: 1724, saldo_despues_centavos: 7_284_450_515,
    }
    await r.fulfill({ response: resp, json: { ...cuerpo, movimientos: [mov] } })
  })
  await page.goto(`/#/clientes/${id}`)
  const fila = page.getByTestId('movimiento-fila').first()
  await expect(fila).toContainText('$49.387.715,60')
  await seLeenEnteros(fila.getByRole('cell').nth(2), fila.getByRole('cell').nth(3))
  await page.screenshot({ path: test.info().outputPath('cliente.png') })
})

test('L3: en la ficha del producto se lee el precio entero', async ({ page }) => {
  await abrirEmparejada(page)
  const id = await asegurarProducto(page, { nombre: 'Heladera de ocho cifras', precioCentavos: PRECIO, codigos: [{ codigo: CARO }] })
  await page.goto(`/#/productos/${id}`)
  const campo = page.locator('#prod-precio')
  await expect(campo).toHaveValue('12.345.678,90')
  const alto = (): Promise<number> => campo.evaluate((c) => parseFloat(getComputedStyle(c).fontSize))
  const sobra = (): Promise<number> => campo.evaluate((c: HTMLInputElement) => c.scrollWidth - c.clientWidth)
  expect(await sobra()).toBeLessThanOrEqual(0)
  const chico = await alto()
  await page.screenshot({ path: test.info().outputPath('producto.png') })
  // El tope ($100.000.000), el primero que achica y el más largo que todavía va en grande.
  for (const [escrito, visto] of [['99999999,90', '99.999.999,90'], ['9999999,90', '9.999.999,90'], ['999999,90', '999.999,90'], ['99999999', '99.999.999']]) {
    await campo.fill(escrito)
    await page.keyboard.press('Tab')
    await expect(campo).toHaveValue(visto)
    expect(await sobra(), visto).toBeLessThanOrEqual(0)
  }
  const costo = page.locator('#prod-costo')
  await costo.fill('6172839,45')
  await page.keyboard.press('Tab')
  await expect(costo).toHaveValue('6.172.839,45')
  for (const width of [1366, 1920]) {
    await page.setViewportSize({ width, height: 768 })
    expect(await costo.evaluate((c: HTMLInputElement) => c.scrollWidth - c.clientWidth), `costo a ${width}`).toBeLessThanOrEqual(0)
  }
  await page.setViewportSize({ width: 1366, height: 768 })
  // Un precio común sigue con el número grande de siempre.
  await campo.fill('1950')
  await page.keyboard.press('Tab')
  await expect(campo).toHaveValue('1.950')
  expect(await alto()).toBeGreaterThan(chico)
})

test('L3: en Hoy se leen enteros las tarjetas, lo más vendido y los pagos', async ({ page }) => {
  await abrirEmparejada(page)
  await asegurarTurnoAbierto(page)
  const id = await clienteDePrueba(page)
  let enCajon = PRECIO
  const conJSON = async (ruta: RegExp, cambiar: (c: never) => unknown): Promise<void> => {
    await page.route(ruta, async (r) => {
      const resp = await r.fetch()
      if (!resp.ok()) return r.fulfill({ response: resp })
      return r.fulfill({ response: resp, json: cambiar((await resp.json()) as never) })
    })
  }
  await conJSON(/\/api\/informes\/ventas\?/, (c: object) => ({
    ...c, tickets: 3, ventas_centavos: PRECIO, neto_centavos: PRECIO, medios: [{ medio: 'QR', monto_centavos: PRECIO, cobros: 3 }],
    productos: [{ producto_id: 1, nombre: 'Heladera', cantidad_milesimas: 1000, unidad: 'u', monto_centavos: PRECIO }],
  }))
  await conJSON(/\/api\/informes\/rentabilidad\?/, (c: { totales: object }) => ({ ...c, totales: { ...c.totales, neta_centavos: PRECIO } }))
  await conJSON(/\/api\/caja\/turno\/efectivo-en-cajon/, (c: object) => ({ ...c, esperado_efectivo_centavos: enCajon }))
  await conJSON(/\/api\/clientes$/, (c: { clientes: Array<{ id: number }> }) => ({
    clientes: c.clientes.filter((x) => x.id === id).map((x) => ({ ...x, saldo_centavos: PRECIO, estado_deuda: 'limite_superado' })),
  }))
  await conJSON(/\/api\/pagos-pendientes\?/, () => [{
    id: 1, proveedor_id: 1, proveedor_nombre: 'Distribuidora', concepto: 'Boleta', monto_centavos: PRECIO, vence: '2026-12-30', estado: 'PENDIENTE',
    situacion: null, dias_para_vencer: 5, usuario_id: 1, usuario_nombre: 'Dueño', cerrado_por_usuario_id: null, cerrado_en: null,
    created_at: '2026-12-01T12:00:00Z', repite: null, compra_id: null, reabre_pago_id: null, reabierto_como_id: null,
  }])
  await page.goto('/#/hoy')
  await expect(page.getByTestId('hoy-te-deben')).toContainText('$12.345.678,90')
  await page.getByTestId('hoy-cajon-ver').click()
  const pin = page.getByTestId('ventana-hoy-cajon')
  const cajon = page.getByTestId('hoy-cajon-cifra').filter({ hasText: '$' })
  await expect(pin.or(cajon).first()).toBeVisible()
  if ((await pin.count()) > 0) {
    await pin.getByLabel('PIN del Dueño').fill(PIN_E2E)
    await page.keyboard.press('Enter')
  }
  await expect(cajon).toBeVisible()
  for (const t of ['hoy-vendido-cifra', 'hoy-ganancia-cifra', 'hoy-digital-cifra']) {
    await expect(page.getByTestId(t)).toContainText('$12.345.678,90')
    await seLeenEnteros(page.getByTestId(t))
  }
  await seLeenEnteros(page.getByTestId('hoy-vendido-fila').first().locator('b'))
  await seLeenEnteros(page.getByTestId('hoy-pago-fila').first().getByRole('cell').nth(2))
  // Al lado del botón: si no entra, baja de renglón en vez de cortarse.
  expect(await page.getByTestId('hoy-te-deben').evaluate((e) => e.scrollWidth - e.clientWidth)).toBeLessThanOrEqual(0)
  await expect(page.getByTestId('hoy-te-deben')).toHaveCSS('text-overflow', 'clip')
  await page.screenshot({ path: test.info().outputPath('hoy.png') })
  // Al lado del botón entran todos, también a 1280.
  for (const [centavos, visto] of [[PRECIO, '$12.345.678,90'], [123_456_750, '$1.234.567,50'], [45_678_950, '$456.789,50']] as const) {
    enCajon = centavos
    await page.reload()
    await page.getByTestId('hoy-cajon-ver').click()
    await expect(pin.or(cajon).first()).toBeVisible()
    if ((await pin.count()) > 0) {
      await pin.getByLabel('PIN del Dueño').fill(PIN_E2E)
      await page.keyboard.press('Enter')
    }
    await expect(cajon).toHaveText(visto)
    for (const width of [1366, 1280]) {
      await page.setViewportSize({ width, height: 768 })
      await seLeenEnteros(cajon, page.getByTestId('hoy-turno'))
    }
    await page.setViewportSize({ width: 1366, height: 768 })
  }
})

test('L4: en la lista de clientes se leen los días de vencido', async ({ page }) => {
  await abrirEmparejada(page)
  const id = await clienteDePrueba(page)
  await page.route(/\/api\/clientes(\?.*)?$/, async (r) => {
    if (r.request().method() !== 'GET') return r.fallback()
    const resp = await r.fetch()
    const cuerpo = (await resp.json()) as { clientes?: Array<Record<string, unknown>> } | Array<Record<string, unknown>>
    const poner = (c: Record<string, unknown>): Record<string, unknown> =>
      c.id === id
        ? { ...c, saldo_centavos: 117_992_020, plazo_efectivo_dias: 30, antiguedad: { tramo_0_30_centavos: 0, tramo_31_60_centavos: 0, tramo_mas_60_centavos: 117_992_020, dias_deuda_mas_vieja: 155, vencido_centavos: 117_992_020 } }
        : c
    await r.fulfill({ response: resp, json: Array.isArray(cuerpo) ? cuerpo.map(poner) : { ...cuerpo, clientes: cuerpo.clientes?.map(poner) } })
  })
  await page.goto('/#/clientes')
  const fila = page.getByTestId('cliente-fila').filter({ hasText: '$1.179.920,20' })
  await expect(fila).toContainText('vencido hace 125 días')
  await seLeenEnteros(fila.getByTestId('cliente-chip-detalle'))
  await page.screenshot({ path: test.info().outputPath('clientes.png') })
})
