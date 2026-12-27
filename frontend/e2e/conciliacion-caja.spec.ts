// T-PC5-08 tanda 3: «Revisar ›» de la conciliación abre Consultar ventas (Alt+T) con la venta pedida, sin escribir
// nada (RF-89, HU-12 @PC-5); y el ítem «Conciliación» del menú de la caja es solo del Dueño (RN-21).
// La conciliación se parcha con una inconsistencia de una venta real cobrada en efectivo.
import { expect, test, type Page } from '@playwright/test'
import fixture from '../src/lib/fixtures/conciliacionCP68.json' with { type: 'json' }
import { MS_HUMANO, ORIGEN, PIN_E2E, TITULO_COBRO, abrirEmparejada, asegurarProducto, asegurarTurnoAbierto, escanearConLector, esperarConectada, limpiarTicketSiExiste } from './ayudas'
import { mesActualBA } from './ayudas-conciliacion'
import { modalVentas } from './consultas-d'

test.use({ actionTimeout: 15_000, locale: 'es-AR' })

const EAN = '7798001022077'
// F-053: el mes y el día se calculan cuando se usan, no al cargar el archivo (la corrida puede cruzar de mes).
const hoy = () => new Intl.DateTimeFormat('en-CA', { timeZone: 'America/Argentina/Buenos_Aires' }).format(new Date())
const con = (data: object) => ({ headers: { Origin: ORIGEN }, data })

async function vender(page: Page): Promise<void> {
  await escanearConLector(page, EAN)
  await expect(page.getByTestId('ticket-total')).toHaveText('$1.200')
  const cobro = page.getByRole('dialog', { name: TITULO_COBRO })
  for (const tecla of [' ', 'Alt+1', 'j', 'Enter']) {
    await page.waitForTimeout(MS_HUMANO)
    await page.keyboard.press(tecla)
    if (tecla === ' ') await expect(cobro).toBeVisible()
  }
  await expect(cobro).toHaveCount(0)
}

async function ultimaVenta(page: Page): Promise<{ id: number; numero: number }> {
  const r = await page.request.get('/api/ventas')
  const { ventas } = (await r.json()) as { ventas: Array<{ id: number; numero_ticket: number }> }
  const v = ventas.reduce((a, b) => (b.id > a.id ? b : a))
  return { id: v.id, numero: v.numero_ticket }
}

/** Parcha GET /api/fiscal/conciliacion con las inconsistencias dadas (sin tocar el backend). */
async function parchar(page: Page, inconsistencias: object[]): Promise<void> {
  await page.route('**/api/fiscal/conciliacion?*', async (ruta) => {
    const mes = new URL(ruta.request().url()).searchParams.get('mes') ?? mesActualBA()
    await ruta.fulfill({ json: { ...fixture, mes, cuit: '', inconsistencias, facturado_en_otro_mes: [], notas_credito: [], devoluciones: [] } })
  })
}

const incons = (tipo: string, pantalla: string, extra: object) => ({
  tipo, cuit: fixture.cuits[0].cuit, fecha: hoy(), detalle: 'x', monto_centavos: 120_000, monto_comprobante_centavos: null,
  acciones: ['revisar'], pantalla, ...extra,
})

test('HU-12 RF-89: «Revisar ›» abre Alt+T con la venta, sin POST; Esc cierra', async ({ page }) => {
  test.setTimeout(120_000)
  await abrirEmparejada(page)
  await asegurarTurnoAbierto(page)
  await limpiarTicketSiExiste(page)
  await asegurarProducto(page, { nombre: 'Fideos Conc', precioCentavos: 120_000, codigos: [{ codigo: EAN }] })
  await page.reload()
  await expect(page.getByTestId('resumen-turno')).toBeVisible()
  await esperarConectada(page)
  await vender(page)
  const v = await ultimaVenta(page)
  await parchar(page, [
    incons('monto_distinto', 'comprobantes', { pago_id: 1, venta_id: v.id, venta_numero: v.numero, comprobante_id: 1 }),
    incons('devolucion_sin_nc', 'devoluciones', { venta_id: v.id, venta_numero: v.numero, devolucion_id: 1 }),
    incons('monto_distinto', 'comprobantes', { pago_id: 2 }),
    incons('monto_distinto', 'comprobantes', { pago_id: 3, venta_id: 999_999_999, venta_numero: 999_999_999 }),
  ])
  const posts: string[] = []
  page.on('request', (r) => {
    if (r.method() !== 'GET') posts.push(`${r.method()} ${new URL(r.url()).pathname}`)
  })

  // Las de «monto distinto» van en su pestaña (I-Conciliacion); la devolución, en «Para revisar».
  const abrirFila = async (pestana: 'revisar' | 'monto', n: number) => {
    await page.goto(`/#/conciliacion/${mesActualBA()}`)
    await expect(page.getByTestId('pestana-revisar')).toHaveText('Para revisar · 1')
    await expect(page.getByTestId('pestana-monto')).toHaveText('Monto distinto · 3')
    await page.getByTestId(`pestana-${pestana}`).click()
    await page.getByTestId('fila-inconsistencia').nth(n).getByTestId('accion-revisar').click()
  }
  for (const pestana of ['monto', 'revisar'] as const) {
    await abrirFila(pestana, 0)
    await expect(page).toHaveURL(/\/#\/$/)
    const m = modalVentas(page)
    await expect(m).toBeVisible()
    await expect(m.getByTestId('venta-detalle')).toContainText(new RegExp(`Venta ${v.numero}\\b`))
    await page.keyboard.press('Escape')
    await expect(m).toHaveCount(0)
  }

  // Sin venta (cuenta corriente): Alt+T abre sin venta elegida.
  await abrirFila('monto', 1)
  await expect(modalVentas(page)).toBeVisible()
  await expect(modalVentas(page).getByTestId('venta-detalle')).toHaveCount(0)
  await page.keyboard.press('Escape')

  // La venta pedida no aparece: se abre sin elegir y sin error.
  await abrirFila('monto', 2)
  await expect(modalVentas(page)).toBeVisible()
  await expect(modalVentas(page).getByTestId('venta-detalle')).toHaveCount(0)
  await expect(modalVentas(page).getByRole('alert')).toHaveCount(0)
  await page.keyboard.press('Escape')

  // El pedido es de un solo uso: Alt+T a mano no lo repite.
  await page.keyboard.press('Alt+t')
  await expect(modalVentas(page)).toBeVisible()
  await expect(modalVentas(page).getByTestId('venta-detalle')).toHaveCount(0)
  expect(posts).toEqual([])
})

test('RN-21: Cobros trae la pestaña «Conciliación del mes» para el Dueño y no para el Cajero', async ({ page }) => {
  await abrirEmparejada(page)
  await page.goto('/#/')
  await esperarConectada(page)
  const dueno = (await (await page.request.get('/api/usuarios')).json()) as { usuarios: Array<{ id: number; rol: string }> }
  const duenoId = dueno.usuarios.find((u) => u.rol === 'DUENO')!.id
  await page.goto('/#/cobros-recibidos')
  await expect(page.getByTestId('pestana-conciliacion')).toBeVisible()
  await page.goto('/#/')
  const nombre = `Cajero${Math.random().toString(36).slice(2, 10).replace(/[0-9]/g, 'x')}`
  const r = await page.request.post('/api/usuarios', con({ nombre, pin_cajero: '4321', pin: PIN_E2E }))
  expect(r.status(), await r.text()).toBe(201)
  const { usuario } = (await r.json()) as { usuario: { id: number } }
  try {
    await page.request.post('/api/operador', con({ usuario_id: usuario.id, pin: '4321' }))
    await page.reload()
    await esperarConectada(page)
      await expect(page.getByTestId('nav-gestion-facturacion-pendiente')).toBeVisible()
    await page.goto('/#/cobros-recibidos')
    await expect(page.getByRole('heading', { name: 'Cobros', exact: true, level: 1 })).toBeVisible()
    await expect(page.getByTestId('pestana-conciliacion')).toHaveCount(0)
  } finally {
    await page.request.post('/api/operador', con({ usuario_id: duenoId, pin: PIN_E2E }))
    await page.request.post('/api/operador/salir', con({}))
    await page.request.post(`/api/usuarios/${usuario.id}/baja`, con({ pin: PIN_E2E }))
  }
})
