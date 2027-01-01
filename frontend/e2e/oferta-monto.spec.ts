// T-NUE-160: descuento por monto, por pantalla y con mouse. RF-14, RF-63, RF-84, RF-38, RN-18, RN-31, CP-136, CP-137,
// CP-144, CP-145. Láminas P-Oferta-monto-*, C-Venta-descuento-*, C-Venta-falta-para-descuento, C-Descuento-* y
// C-Devolucion-*. Backend real con adaptadores falsos. `POS_CAPTURAS=<carpeta>` guarda capturas a 1920×1080.
//
// data-testid nuevos que asume:
//   ficha: oferta-tipo-MONTO; oferta-monto-minimo; sim-ejemplo (el panel del ticket de ejemplo o su frase)
//   «Descuento o recargo»: ajuste-monto (el aviso «No se suma…» / «Reemplaza…») y ajuste-monto-pausa
//   devolución: devolucion-monto (el bloque «Se devuelve» que sale de la previa)
// Reutiliza los de categoría y cruzada: participantes-cuenta, participante-afuera, participante-motivo, cruzada-texto,
// cruzada-cerrar, cruzada-agregar, ticket-item, item-nombre, ticket-total.
import { join } from 'node:path'
import { expect, test, type Locator, type Page } from '@playwright/test'
import {
  LABEL_IMPORTE,
  ORIGEN,
  PIN_E2E,
  TITULO_SENA_ENVASE,
  abrirEmparejada,
  abrirMas,
  asegurarTurnoAbierto,
  escanearConLector,
  esperarConectada,
  limpiarTicketSiExiste,
  teclearHumano,
} from './ayudas'

test.describe.configure({ mode: 'serial' })
test.use({ actionTimeout: 15_000, viewport: { width: 1920, height: 1080 } })

const SUF = Date.now().toString(36).slice(-5)
const TITULO = '5 % llevando $30.000 o más'
const RENGLON = 'Descuento 5 % por llevar $30.000 o más'
const con = (data: object) => ({ headers: { Origin: ORIGEN }, data })

async function captura(page: Page, nombre: string): Promise<void> {
  const dir = process.env.POS_CAPTURAS
  if (!dir) return
  await page.mouse.move(0, 0)
  await page.waitForTimeout(300)
  await page.screenshot({ path: join(dir, `${nombre}.png`) })
}

// Fechas relativas al reloj del backend, que acá es el real: ayer y dentro de un mes, siempre vigente.
const diaBA = (offset: number): string =>
  new Intl.DateTimeFormat('en-CA', { timeZone: 'America/Argentina/Buenos_Aires' }).format(new Date(Date.now() + offset * 86_400_000))

interface Prod {
  id: number
  nombre: string
  ean: string
  plu: number | null
}
let contador = 0
function ean13(base12: string): string {
  let suma = 0
  for (let i = 0; i < 12; i++) suma += Number(base12[i]) * (i % 2 === 0 ? 1 : 3)
  return `${base12}${(10 - (suma % 10)) % 10}`
}

async function categoriaGeneral(page: Page): Promise<number> {
  const cats = (await (await page.request.get('/api/categorias')).json()) as Array<{ id: number; nombre: string }>
  return (cats.find((c) => c.nombre === 'General') ?? cats[0]).id
}

/** `precio` es por unidad, o por kilo si `plu` no es null. */
async function producto(page: Page, nombre: string, precio: number, costo: number, plu: number | null = null): Promise<Prod> {
  contador += 1
  const nom = `${nombre} ${SUF}`
  const r = await page.request.post(
    '/api/productos',
    con({
      referencia: null, nombre: nom, marca: null, categoria_id: await categoriaGeneral(page), proveedor_id: null,
      tipo: plu === null ? 'NORMAL' : 'PESABLE', codigo_generico: null, plu, costo_centavos: costo,
      precio_venta_centavos: plu === null ? precio : null, precio_kg_centavos: plu === null ? null : precio, margen_estimado_pb: null,
    }),
  )
  expect(r.status(), await r.text()).toBe(201)
  const { id } = (await r.json()) as { id: number }
  if (plu !== null) return { id, nombre: nom, ean: '', plu }
  const ean = ean13(`7796${String(Date.now() % 10_000_000).padStart(7, '0')}${String(contador % 100).padStart(2, '0')}`)
  const c = await page.request.post(`/api/productos/${id}/codigos`, con({ codigo: ean, unidades_por_pack: 1, precio_pack_centavos: null }))
  expect(c.status(), await c.text()).toBe(201)
  return { id, nombre: nom, ean, plu }
}

async function crearOferta(page: Page, cuerpo: Record<string, unknown>): Promise<number> {
  const r = await page.request.post(
    '/api/ofertas',
    con({ vigencia_desde: `${diaBA(-1)}T03:00:00.000Z`, vigencia_hasta: `${diaBA(30)}T02:59:59.999Z`, items: [], ...cuerpo }),
  )
  expect(r.status(), await r.text()).toBe(201)
  return ((await r.json()) as { oferta: { id: number } }).oferta.id
}
const precioFijo = (page: Page, p: Prod, precio: number) =>
  crearOferta(page, { titulo: `${p.nombre} rebajado`, tipo: 'PRECIO', precio_centavos: precio, items: [{ producto_id: p.id, cantidad_milesimas: 1000, rol: 'ITEM' }] })
const porMonto = (page: Page) =>
  crearOferta(page, { titulo: TITULO, tipo: 'MONTO', monto_minimo_centavos: 3_000_000, descuento_pb: 500, margen_minimo_pb: 1000 })

async function terminarOfertas(page: Page, ids: readonly number[]): Promise<void> {
  for (const id of ids) {
    await page.request.post(`/api/ofertas/${id}/finalizar`, con({}))
    await page.request.post('/api/ofertas/carteles/sacados', con({ oferta_ids: [id] }))
  }
}

async function cajaVacia(page: Page): Promise<void> {
  await page.goto('/')
  await asegurarTurnoAbierto(page)
  await limpiarTicketSiExiste(page)
  await page.reload()
  await expect(page.getByTestId('resumen-turno')).toBeVisible()
  await esperarConectada(page)
  await expect(page.getByLabel('Código')).toBeFocused()
}
async function escanear(page: Page, p: Prod, total: string): Promise<void> {
  await escanearConLector(page, p.ean)
  await expect(page.getByTestId('ticket-total')).toHaveText(total)
}
/** Por la caja, como en el mostrador: el PLU y los gramos en el recuadro. */
async function pesar(page: Page, p: Prod, gramos: number, total: string): Promise<void> {
  await teclearHumano(page.getByLabel('Código'), String(p.plu))
  await page.keyboard.press('Enter')
  const modal = page.getByRole('dialog')
  await teclearHumano(modal.getByLabel('Gramos'), String(gramos))
  await page.keyboard.press('Enter')
  await expect(modal).toHaveCount(0)
  await expect(page.getByTestId('ticket-total')).toHaveText(total)
}

const renglones = (page: Page): Locator => page.getByTestId('ticket-item')
const ultimo = (page: Page): Locator => renglones(page).last()

test('RF-14 y CP-136: el Dueño arma el descuento por monto y la caja cobra el ticket de la lámina', async ({ page }) => {
  await abrirEmparejada(page)
  const plu = 100 + (Date.now() % 90) * 3
  const coca = await producto(page, 'Coca-Cola 2,25 L', 395_000, 300_080)
  const yerba = await producto(page, 'Yerba Playadito 1 kg', 465_000, 340_000)
  const jamon = await producto(page, 'Jamón cocido Paladini', 1_490_000, 1_040_000, plu)
  const pan = await producto(page, 'Pan lactal Fargo blanco', 320_000, 235_000)
  const tomate = await producto(page, 'Tomate redondo', 240_000, 150_000, plu + 1)
  const leche = await producto(page, 'Leche La Serenísima 1 L', 185_000, 138_000)
  const banana = await producto(page, 'Banana', 220_000, 140_000, plu + 2)
  const azucar = await producto(page, 'Azúcar Ledesma 1 kg', 140_000, 129_000)
  const galletitas = await producto(page, 'Galletitas Criollitas 3 u.', 235_000, 170_000)
  const ofertas: number[] = []
  try {
    ofertas.push(await precioFijo(page, coca, 350_000))

    await page.goto('/#/ofertas/nueva')
    await page.getByTestId('oferta-tipo-MONTO').click()
    await expect(page.getByTestId('oferta-titulo')).toHaveValue('')
    await expect(page.getByText('Para ver cuánto ganás, escribí el importe y el descuento.')).toBeVisible()
    await captura(page, 'monto-nueva')
    await page.getByTestId('oferta-guardar-activar').click()
    await expect(page.getByText('Escribí desde qué importe vale.')).toBeVisible()
    await expect(page.getByText('El descuento va de 0,01 % a 99,99 %.')).toBeVisible()
    await captura(page, 'monto-errores')

    await page.getByTestId('oferta-monto-minimo').fill('30000')
    await page.getByTestId('oferta-descuento-pct').fill('5')
    await page.getByTestId('oferta-margen-minimo').fill('10')
    await expect(page.getByTestId('oferta-titulo')).toHaveValue(TITULO)
    await page.getByTestId('oferta-desde').fill(diaBA(-1))
    await page.getByTestId('oferta-hasta').fill(diaBA(30))
    await expect(page.getByTestId('participantes-cuenta')).toContainText(/\d+ de [\d.]+ · /)
    const fuera = page.locator(`[data-testid="participante-afuera"][data-producto-id="${azucar.id}"]`)
    await expect(fuera.getByTestId('participante-motivo')).toHaveText('No llega a tu margen')
    await captura(page, 'monto-ficha')
    await page.getByTestId('oferta-guardar-activar').click()
    await expect(page.getByTestId('oferta-ok')).toBeVisible()
    const lista = (await (await page.request.get('/api/ofertas')).json()) as { ofertas: Array<{ id: number; tipo: string; estado: string }> }
    ofertas.push(...lista.ofertas.filter((o) => o.tipo === 'MONTO' && o.estado === 'ACTIVA').map((o) => o.id))

    // La caja: a $27.600 avisa cuánto falta, sin «Agregar».
    await cajaVacia(page)
    await escanear(page, coca, '$3.500')
    await escanear(page, coca, '$7.000')
    await escanear(page, yerba, '$11.650')
    await pesar(page, jamon, 300, '$16.120')
    await escanear(page, pan, '$19.320')
    await pesar(page, tomate, 725, '$21.060')
    await escanear(page, leche, '$22.910')
    await escanear(page, leche, '$24.760')
    await escanear(page, leche, '$26.610')
    await pesar(page, banana, 450, '$27.600')
    await expect(page.getByTestId('cruzada-texto')).toHaveText('Le faltan $2.400 para el 5 % de descuento.')
    await expect(page.getByTestId('cruzada-agregar')).toHaveCount(0)
    await expect(page.getByTestId('cruzada-cerrar')).toBeVisible()
    await captura(page, 'monto-falta')

    // Con la azúcar y las galletitas llega: $31.350 − $1.147,50 = $30.202,50.
    await escanear(page, azucar, '$29.000')
    await escanear(page, galletitas, '$30.202,50')
    await expect(page.getByTestId('cruzada-texto')).toHaveCount(0)
    await expect(ultimo(page)).toContainText(RENGLON)
    await expect(ultimo(page)).toContainText('sobre $22.950')
    await expect(ultimo(page)).toContainText(/[−-]\$1\.147,50/)
    await expect(renglones(page).filter({ hasText: 'por llevar' })).toHaveCount(1)
    await captura(page, 'monto-caja')

    // RF-14 decisión 37: con un ticket cobrado que llega, «¿Conviene?» lo usa de ejemplo.
    const cobro = await page.request.post(
      '/api/caja/ticket/cobrar',
      con({ pagos: [{ medio: 'EFECTIVO', monto_centavos: 3_020_250, efectivo_recibido_centavos: 3_020_250 }], imprimir: false }),
    )
    expect(cobro.ok(), await cobro.text()).toBe(true)
    await page.goto('/#/ofertas')
    const fila = page.getByTestId('oferta-fila').filter({ hasText: TITULO })
    await expect(fila.getByTestId('oferta-vendido')).toHaveText('1 ticket')
    await fila.getByTestId('oferta-abrir').click()
    const panel = page.getByTestId('sim-ejemplo')
    await expect(panel).toContainText(/[−-]\$232,50/)
    await expect(panel).toContainText('5 % sobre $22.950')
    await expect(panel).toContainText('El cliente paga')
    await expect(panel).toContainText('$30.202,50')
    await expect(page.getByText('Descontaste en 1 ticket')).toBeVisible()
    await captura(page, 'monto-con-ventas')
  } finally {
    await page.goto('/')
    await limpiarTicketSiExiste(page)
    await terminarOfertas(page, ofertas)
  }
})

interface Cp136 {
  yerba: Prod
  aceite: Prod
  pan: Prod
  ofertas: number[]
}

/** CP-136: 2 Yerbas a $7.500, 3 Aceites en oferta a $4.000 y un Pan que no llega al margen. */
async function armarCP136(page: Page): Promise<Cp136> {
  const yerba = await producto(page, 'Yerba CP136', 750_000, 400_000)
  const aceite = await producto(page, 'Aceite CP136', 450_000, 200_000)
  const pan = await producto(page, 'Pan caro CP136', 500_000, 480_000)
  const ofertas = [await precioFijo(page, aceite, 400_000), await porMonto(page)]
  return { yerba, aceite, pan, ofertas }
}
async function cargarCP136(page: Page, c: Cp136): Promise<void> {
  await cajaVacia(page)
  await escanear(page, c.yerba, '$7.500')
  await escanear(page, c.yerba, '$15.000')
  await escanear(page, c.aceite, '$19.000')
  await escanear(page, c.aceite, '$23.000')
  await escanear(page, c.aceite, '$27.000')
  await escanear(page, c.pan, '$31.250')
}

async function descuentoAMano(page: Page, pesos: string): Promise<Locator> {
  await abrirMas(page, 'descuento')
  const modal = page.getByRole('dialog')
  await modal.getByRole('radio', { name: '$', exact: true }).click()
  await modal.getByLabel('Cuánto').fill(pesos)
  // RN-21: el descuento lleva el PIN del Dueño en la misma ventana; con el Dueño ya verificado no lo vuelve a pedir.
  const pin = modal.getByTestId('ajuste-pin')
  if (await pin.isVisible()) await pin.fill(PIN_E2E)
  return modal
}

test('CP-137 y CP-144: el descuento a mano contra el de monto, y la devolución parcial', async ({ page }) => {
  await abrirEmparejada(page)
  const c = await armarCP136(page)
  try {
    await cargarCP136(page, c)
    await expect(ultimo(page)).toContainText(RENGLON)
    await expect(ultimo(page)).toContainText(/[−-]\$750(?![\d.,])/)

    // $1.000 a mano: gana el de mano.
    let modal = await descuentoAMano(page, '1000')
    await expect(modal.getByTestId('ajuste-monto')).toHaveText('Reemplaza al descuento por monto.')
    await expect(modal.getByTestId('ajuste-nuevo-total')).toHaveText('Nuevo total $31.000')
    await modal.getByTestId('ajuste-confirmar').click()
    await expect(page.getByTestId('ticket-total')).toHaveText('$31.000')
    await expect(renglones(page).filter({ hasText: 'por llevar' })).toHaveCount(0)
    await captura(page, 'monto-a-mano-gana')

    // $500 a mano: no suma y queda en pausa.
    await cargarCP136(page, c)
    modal = await descuentoAMano(page, '500')
    await expect(modal.getByTestId('ajuste-monto')).toHaveText('No se suma: vale el descuento por monto.')
    await expect(modal.getByTestId('ajuste-monto-pausa')).toHaveText('Descuento de $500, en pausa')
    await expect(modal.getByTestId('ajuste-confirmar')).toBeEnabled()
    await captura(page, 'monto-no-suma')
    await modal.getByTestId('ajuste-confirmar').click()
    await expect(page.getByTestId('ticket-total')).toHaveText('$31.250')
    const pausa = renglones(page).filter({ hasText: 'En pausa' })
    await expect(pausa).toContainText('Descuento')
    await expect(pausa).toContainText(/[−-]\$500 sin aplicar/)
    await expect(ultimo(page)).toContainText(RENGLON)
    await captura(page, 'monto-a-mano-en-pausa')

    // CP-144: cobrada sin el de mano, devuelve los 3 aceites y recibe $11.250.
    await cargarCP136(page, c)
    const cobro = await page.request.post(
      '/api/caja/ticket/cobrar',
      con({ pagos: [{ medio: 'EFECTIVO', monto_centavos: 3_125_000, efectivo_recibido_centavos: 3_125_000 }], imprimir: false }),
    )
    expect(cobro.ok(), await cobro.text()).toBe(true)
    await cajaVacia(page)
    const dev = await abrirDevolucion(page)
    await masUnidades(dev, c.aceite, 3)
    const seDevuelve = dev.getByTestId('devolucion-monto')
    await expect(seDevuelve).toContainText('$11.250')
    await expect(seDevuelve).toContainText('Pagó por lo que devuelve')
    await expect(seDevuelve).toContainText('$12.000')
    await expect(seDevuelve).toContainText('Menos el descuento que ya no corresponde')
    await expect(seDevuelve).toContainText(/[−-]\$750/)
    await expect(seDevuelve).toContainText('Con lo que se queda ya no llega a $30.000.')
    await expect(dev.getByTestId('btn-confirmar-devolucion')).toHaveText('Devolver $11.250')
    await captura(page, 'monto-devolucion')
    await dev.getByRole('radio', { name: 'Vencido o en mal estado' }).click()
    await dev.getByTestId('btn-confirmar-devolucion').click()
    await expect(dev).toHaveCount(0)
  } finally {
    await page.goto('/')
    await limpiarTicketSiExiste(page)
    await terminarOfertas(page, c.ofertas)
  }
})

/** Alt+T, la última venta, «Deshacer esta venta…» y «El cliente devuelve productos». */
async function abrirDevolucion(page: Page): Promise<Locator> {
  await page.keyboard.press('Alt+t')
  await page.getByTestId('venta-fila').first().click()
  await page.getByTestId('btn-deshacer-venta').click()
  await page.getByTestId('deshacer-devolver').check()
  await page.getByTestId('btn-seguir-deshacer').click()
  const dev = page.getByRole('dialog').filter({ has: page.getByTestId('btn-confirmar-devolucion') })
  await expect(dev).toBeVisible()
  return dev
}
async function masUnidades(dev: Locator, p: Prod, cuantas: number): Promise<void> {
  const fila = dev.getByTestId('devolucion-item').filter({ hasText: p.nombre })
  for (let i = 0; i < cuantas; i++) await fila.getByTestId('devolucion-mas').click()
}

test('CP-145: los envases no suman: sin descuento, y la devolución es la de siempre', async ({ page }) => {
  await abrirEmparejada(page)
  const cajon = await producto(page, 'Cajón CP145', 2_000_000, 1_000_000)
  const ofertas = [await porMonto(page)]
  try {
    await cajaVacia(page)
    await escanear(page, cajon, '$20.000')
    await abrirMas(page, 'envase')
    const envase = page.getByRole('dialog', { name: TITULO_SENA_ENVASE })
    await envase.getByLabel(LABEL_IMPORTE).fill('10000')
    await page.keyboard.press('Enter')
    await expect(envase).toHaveCount(0)
    await expect(page.getByTestId('ticket-total')).toHaveText('$30.000')
    await expect(renglones(page).filter({ hasText: 'por llevar' })).toHaveCount(0)
    await captura(page, 'monto-cp145')
    const cobro = await page.request.post(
      '/api/caja/ticket/cobrar',
      con({ pagos: [{ medio: 'EFECTIVO', monto_centavos: 3_000_000, efectivo_recibido_centavos: 3_000_000 }], imprimir: false }),
    )
    expect(cobro.ok(), await cobro.text()).toBe(true)
    await cajaVacia(page)
    const dev = await abrirDevolucion(page)
    await masUnidades(dev, cajon, 1)
    await expect(dev.getByTestId('btn-confirmar-devolucion')).toHaveText('Devolver $20.000')
    await expect(dev.getByText('Menos el descuento que ya no corresponde')).toHaveCount(0)
  } finally {
    await page.goto('/')
    await limpiarTicketSiExiste(page)
    await terminarOfertas(page, ofertas)
  }
})
