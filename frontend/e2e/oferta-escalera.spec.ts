// T-NUE-158: oferta por escalera, por pantalla y con mouse. RF-14, RN-31, RN-18, RN-25, CP-133.
// Láminas P-Oferta-escalera-* y C-Descuento-oferta-bajo-margen (propuesta 0192). Backend real con adaptadores falsos.
// `POS_CAPTURAS=<carpeta>` guarda capturas a 1920×1080, la pantalla de la PC del local.
//
// data-testid nuevos que asume:
//   ficha: oferta-tipo-ESCALERA; escalon-agregar; escalones-contador («2 de 3»); escalera-escalon (un renglón por escalón,
//     en orden) y adentro escalon-cantidad, escalon-precio (los dos son el <input>), escalon-ganas, escalon-estado,
//     escalon-sacar y escalon-error
//   «¿Conviene?»: sim-escalon (un renglón por fila de la tabla: «1», «2», …, «N o más»)
//   ModalAjuste: ajuste-oferta-bajo-margen
// El resto ya existe (oferta-pin, oferta-guardar-activar, oferta-ok, oferta-margen de la lista, ticket-total, item-restar).
import { join } from 'node:path'
import { expect, test, type Page } from '@playwright/test'
import {
  ALCANCES_AJUSTE,
  BOTON_APLICAR_DESCUENTO,
  LABEL_CUANTO,
  ORIGEN,
  PIN_E2E,
  TITULO_AJUSTE,
  TITULO_COBRO,
  abrirEmparejada,
  abrirMas,
  asegurarTurnoAbierto,
  bajarCajeros,
  elegirMedio,
  escanearConLector,
  esperarConectada,
  limpiarTicketSiExiste,
} from './ayudas'

test.describe.configure({ mode: 'serial' })
test.use({ actionTimeout: 15_000, viewport: { width: 1920, height: 1080 } })

const PIN_CAJERO = '4321'

const SUF = Date.now().toString(36).slice(-5)
const con = (data: object) => ({ headers: { Origin: ORIGEN }, data })
const PIN_TEXTO = 'No llega a tu margen mínimo: se activa con el PIN del Dueño y queda registrado.'

async function captura(page: Page, nombre: string): Promise<void> {
  const dir = process.env.POS_CAPTURAS
  if (dir) await page.screenshot({ path: join(dir, `${nombre}.png`) })
}

interface Prod {
  id: number
  nombre: string
  ean: string
}
let contador = 0
function ean13(base12: string): string {
  let suma = 0
  for (let i = 0; i < 12; i++) suma += Number(base12[i]) * (i % 2 === 0 ? 1 : 3)
  return `${base12}${(10 - (suma % 10)) % 10}`
}

/** CP-133: producto a $1.000 con costo $700, con un EAN propio. */
async function producto(page: Page, nombre: string): Promise<Prod> {
  const cats = (await (await page.request.get('/api/categorias')).json()) as Array<{ id: number; nombre: string }>
  const cat = cats.find((c) => c.nombre === 'General') ?? cats[0]
  const nom = `${nombre} ${SUF}`
  const r = await page.request.post(
    '/api/productos',
    con({
      referencia: null, nombre: nom, marca: null, categoria_id: cat.id, proveedor_id: null, tipo: 'NORMAL', codigo_generico: null, plu: null,
      costo_centavos: 70_000, precio_venta_centavos: 100_000, precio_kg_centavos: null, margen_estimado_pb: null,
    }),
  )
  expect(r.status(), await r.text()).toBe(201)
  const { id } = (await r.json()) as { id: number }
  contador += 1
  const ean = ean13(`7798${String(Date.now() % 10_000_000).padStart(7, '0')}${String(contador % 100).padStart(2, '0')}`)
  const c = await page.request.post(`/api/productos/${id}/codigos`, con({ codigo: ean, unidades_por_pack: 1, precio_pack_centavos: null }))
  expect(c.status(), await c.text()).toBe(201)
  return { id, nombre: nom, ean }
}

interface OfertaAPI {
  id: number
  titulo: string
  tipo: string
  estado: string
  vigente: boolean
  escalones: Array<{ cantidad_desde: number; precio_centavos: number }>
}
async function buscarOferta(page: Page, titulo: string): Promise<OfertaAPI | undefined> {
  const r = await page.request.get('/api/ofertas')
  expect(r.status()).toBe(200)
  return ((await r.json()) as { ofertas: OfertaAPI[] }).ofertas.find((o) => o.titulo === titulo)
}
async function terminar(page: Page, titulo: string): Promise<void> {
  const o = await buscarOferta(page, titulo)
  if (!o) return
  await page.request.post(`/api/ofertas/${o.id}/finalizar`, con({}))
  await page.request.post('/api/ofertas/carteles/sacados', con({ oferta_ids: [o.id] }))
}

const diaBA = (offset: number): string =>
  new Intl.DateTimeFormat('en-CA', { timeZone: 'America/Argentina/Buenos_Aires' }).format(new Date(Date.now() + offset * 86_400_000))

const renglones = (page: Page) => page.getByTestId('escalera-escalon')

/** Desde Ofertas, con mouse: «Oferta nueva», título, tipo Escalera, producto, margen 10 % y fechas. */
async function nuevaEscalera(page: Page, titulo: string, p: Prod): Promise<void> {
  await page.goto('/#/ofertas')
  await page.getByTestId('nueva-oferta').click()
  await expect(page).toHaveURL(/#\/ofertas\/nueva$/)
  await page.getByTestId('oferta-titulo').fill(titulo)
  const tipo = page.getByTestId('oferta-tipo')
  await expect(tipo.getByText('Por monto', { exact: true })).toHaveCount(1)
  await expect(tipo.getByText('Sorteos', { exact: true })).toHaveCount(0)
  await page.getByTestId('oferta-tipo-ESCALERA').click()
  await expect(page.getByTestId('escalones-contador')).toHaveText('0 de 3')
  await expect(page.getByText('Sin escalones.')).toBeVisible()
  await expect(page.getByTestId('oferta-precio')).toHaveCount(0)

  await page.getByTestId('buscar-producto-oferta').fill(p.nombre)
  const fila = page.locator(`[data-testid="oferta-producto"][data-producto-id="${p.id}"]`)
  await expect(async () => {
    const res = page.getByTestId('oferta-resultado-busqueda').first()
    if (await res.isVisible()) await res.click()
    await expect(fila).toBeVisible({ timeout: 1000 })
  }).toPass()

  await page.getByTestId('oferta-margen-minimo').fill('10')
  await page.getByTestId('oferta-desde').fill(diaBA(-1))
  await page.getByTestId('oferta-hasta').fill(diaBA(30))
}

async function agregarEscalon(page: Page, cantidad: string, precio: string): Promise<void> {
  const i = await renglones(page).count()
  await page.getByTestId('escalon-agregar').click()
  const r = renglones(page).nth(i)
  await r.getByTestId('escalon-cantidad').fill(cantidad)
  await r.getByTestId('escalon-precio').fill(precio)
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
async function escanear(page: Page, ean: string, total: string): Promise<void> {
  await escanearConLector(page, ean)
  await expect(page.getByTestId('ticket-total')).toHaveText(total)
}

/** Cobra el ticket abierto en efectivo, justo. */
async function cobrarEfectivo(page: Page): Promise<void> {
  await page.keyboard.press(' ')
  const cobro = page.getByRole('dialog', { name: TITULO_COBRO })
  await expect(cobro).toBeVisible()
  await elegirMedio(page, 'EFECTIVO')
  await page.keyboard.press('j')
  await page.keyboard.press('Enter')
  await expect(cobro).toHaveCount(0)
}

interface Cajero {
  id: number
  nombre: string
}
async function crearCajero(page: Page): Promise<Cajero> {
  await bajarCajeros(page)
  const letras = Array.from({ length: 8 }, () => String.fromCharCode(97 + Math.floor(Math.random() * 26))).join('')
  const r = await page.request.post('/api/usuarios', con({ nombre: `Cajera${letras}`, pin_cajero: PIN_CAJERO, pin: PIN_E2E }))
  expect(r.status(), await r.text()).toBe(201)
  return ((await r.json()) as { usuario: Cajero }).usuario
}
async function operarComo(page: Page, id: number, pin: string): Promise<void> {
  const r = await page.request.post('/api/operador', con({ usuario_id: id, pin }))
  expect(r.status(), await r.text()).toBe(200)
}
/** Vuelve a dejar operando al Dueño, verificado. */
async function volverAlDueno(page: Page): Promise<void> {
  const lista = (await (await page.request.get('/api/usuarios')).json()) as { usuarios: Array<{ id: number; rol: string }> }
  await operarComo(page, lista.usuarios.find((u) => u.rol === 'DUENO')!.id, PIN_E2E)
}

// RF-14, RN-31: tres escalones sobre el piso ($770), con un error en su celda antes de guardar.
test('RF-14: el Dueño crea una escalera de tres escalones y la caja cobra todas las unidades al escalón alcanzado', async ({ page }) => {
  await abrirEmparejada(page)
  const p = await producto(page, 'Leche Escalera')
  const titulo = `Escalera leche ${SUF}`
  try {
    await nuevaEscalera(page, titulo, p)

    await page.getByTestId('oferta-guardar-activar').click()
    await expect(page.getByText('Agregá al menos un escalón.')).toBeVisible()
    expect(await buscarOferta(page, titulo)).toBeUndefined()

    // Un error va debajo de su celda: el precio igual al normal.
    await agregarEscalon(page, '2', '1000')
    const primero = renglones(page).nth(0)
    await expect(primero.getByTestId('escalon-error')).toHaveText('El precio de cada escalón tiene que ser menor al normal ($1.000).')
    await expect(page.getByText('Para ver cuánto ganás, corregí los escalones.')).toBeVisible()
    await primero.getByTestId('escalon-precio').fill('950')
    await expect(primero.getByTestId('escalon-error')).toHaveCount(0)

    // La cantidad repetida, en la celda de la cantidad del segundo.
    await agregarEscalon(page, '2', '900')
    const segundo = renglones(page).nth(1)
    await expect(segundo.getByTestId('escalon-error')).toHaveText('Cada escalón tiene que pedir más unidades que el anterior.')
    await expect(primero.getByTestId('escalon-error')).toHaveCount(0)
    await segundo.getByTestId('escalon-cantidad').fill('3')
    await expect(segundo.getByTestId('escalon-error')).toHaveCount(0)

    await agregarEscalon(page, '6', '850')
    await expect(page.getByTestId('escalones-contador')).toHaveText('3 de 3')
    await expect(page.getByTestId('escalon-agregar')).toBeDisabled()

    // «¿Conviene?» por escalón (el margen es sobre el costo).
    await expect(primero.getByTestId('escalon-ganas')).toContainText('$250 · 35,7 %')
    await expect(primero.getByTestId('escalon-estado')).toHaveText('Bien')
    const sim = page.getByTestId('sim-escalon')
    await expect(sim).toHaveCount(4)
    await expect(sim.nth(0)).toContainText('$300')
    await expect(sim.nth(1)).toContainText('$250')
    await expect(sim.nth(1)).toContainText('1,2 veces más')
    await expect(sim.nth(3)).toContainText('6 o más')
    await expect(sim.nth(3)).toContainText('$150')
    await expect(sim.nth(3)).toContainText('2 veces más')
    await expect(page.getByTestId('oferta-pin')).toHaveCount(0)
    await captura(page, 'escalera-ficha')

    await page.getByTestId('oferta-guardar-activar').click()
    await expect(page.getByTestId('oferta-ok')).toBeVisible()
    expect(await buscarOferta(page, titulo)).toMatchObject({
      tipo: 'ESCALERA',
      vigente: true,
      escalones: [
        { cantidad_desde: 2, precio_centavos: 95_000 },
        { cantidad_desde: 3, precio_centavos: 90_000 },
        { cantidad_desde: 6, precio_centavos: 85_000 },
      ],
    })

    // RF-16: con la escalera vigente, «Hacer el cartel» abre la vista previa con sus escalones (no se imprime).
    await page.goto('/#/ofertas')
    await page.getByTestId('oferta-fila').filter({ hasText: titulo }).getByTestId('oferta-abrir').click()
    await page.getByTestId('oferta-publicar-ficha').click()
    await expect(page).toHaveURL(/#\/etiquetas\/carteles$/)
    await page.getByTestId('cartel-medio-mostrador').click()
    const molde = page.getByTestId('cartel-molde')
    for (const t of ['2 o más', '3 o más', '6 o más', '$850', 'Llevando 1: $1.000']) await expect(molde).toContainText(t)
    await expect(page.getByTestId('cartel-modelo')).toContainText('Escalera')
    await captura(page, 'escalera-cartel')

    // RF-57: «Publicar en WhatsApp» trae el renglón con todos los escalones.
    await page.goto('/#/ofertas')
    await page.getByTestId('oferta-fila').filter({ hasText: titulo }).getByTestId('oferta-fila-whatsapp').click()
    await expect(page.getByTestId('publicar-texto')).toHaveValue(
      new RegExp(`• ${p.nombre}: 2 o más a \\*\\$950\\* c/u, 3 o más a \\*\\$900\\* c/u, 6 o más a \\*\\$850\\* c/u`),
    )
    await expect(page.getByTestId('publicar-canvas')).toBeVisible()
    await captura(page, 'escalera-whatsapp')
    await page.getByTestId('modal-publicar-cerrar').click()

    // Caja: 1 paga el normal; después todas pasan al precio del escalón alcanzado.
    await cajaVacia(page)

    // RF-30: Modo Búsqueda dice el primer escalón en el renglón. (El botón rápido no se puede fijar con mouse.)
    await page.keyboard.press('m')
    const busqueda = page.getByTestId('panel-busqueda')
    await expect(busqueda.getByLabel('Buscar')).toBeFocused()
    await busqueda.getByLabel('Buscar').fill(p.nombre)
    const resultado = busqueda.getByTestId('resultado-busqueda').filter({ hasText: p.nombre })
    await expect(resultado.getByTestId('resultado-por-cantidad')).toHaveText('2 o más: $950 c/u')
    await captura(page, 'escalera-busqueda')
    await page.getByTestId('cerrar-busqueda').click()
    await expect(busqueda).toHaveCount(0)
    await expect(page.getByLabel('Código')).toBeFocused()

    await escanear(page, p.ean, '$1.000')
    await escanear(page, p.ean, '$1.900')
    await escanear(page, p.ean, '$2.700')
    await escanear(page, p.ean, '$3.600')
    await escanear(page, p.ean, '$4.500')
    await escanear(page, p.ean, '$5.100')
    await captura(page, 'escalera-caja')
    // CP-143 / RN-18: al sacar una unidad baja al escalón que corresponde.
    await page.getByTestId('item-restar').click()
    await expect(page.getByTestId('ticket-total')).toHaveText('$4.500')
  } finally {
    await limpiarTicketSiExiste(page)
    await terminar(page, titulo)
  }
})

// CP-133: costo $700, mínimo 10 %, normal $1.000, 2 a $900 y 3 o más a $760: el segundo escalón pide al menos $770.
test('CP-133: un escalón bajo el piso pide el PIN del Dueño; después el descuento a mano avisa sin frenar', async ({ page }) => {
  await abrirEmparejada(page)
  const p = await producto(page, 'Yerba Escalera')
  const titulo = `Escalera bajo piso ${SUF}`
  let cajera: Cajero | null = null
  try {
    await nuevaEscalera(page, titulo, p)
    await agregarEscalon(page, '2', '900')
    await agregarEscalon(page, '3', '760')

    await expect(renglones(page).nth(0).getByTestId('escalon-estado')).toHaveText('Bien')
    await expect(renglones(page).nth(1).getByTestId('escalon-estado')).toHaveText('No llega a tu margen: desde $770')
    await expect(renglones(page).nth(1).getByTestId('escalon-ganas')).toContainText('$60 · 8,5 %')
    const ultimo = page.getByTestId('sim-escalon').nth(2)
    await expect(ultimo).toContainText('3 o más')
    await expect(ultimo).toContainText('5 veces más')
    await expect(page.getByText(PIN_TEXTO)).toBeVisible()
    await captura(page, 'escalera-bajo-margen')

    // Sin PIN no se activa.
    await page.getByTestId('oferta-guardar-activar').click()
    await expect(page.getByTestId('oferta-pin-error')).toBeVisible()
    await expect(page.getByTestId('oferta-ok')).toHaveCount(0)
    expect((await buscarOferta(page, titulo))?.vigente ?? false).toBe(false)

    const pin = page.getByTestId('oferta-pin')
    await pin.fill(PIN_E2E)
    await pin.press('Enter')
    await expect(page.getByTestId('oferta-ok')).toBeVisible()
    expect(await buscarOferta(page, titulo)).toMatchObject({ estado: 'ACTIVA', vigente: true })

    // En la lista, «Ganás» es el del escalón que menos deja.
    await page.goto('/#/ofertas')
    const fila = page.getByTestId('oferta-fila').filter({ hasText: titulo })
    await expect(fila).toContainText('Escalera')
    await expect(fila.getByTestId('oferta-margen')).toHaveText('8,5 %')

    await cajaVacia(page)
    await escanear(page, p.ean, '$1.000')
    await escanear(page, p.ean, '$1.800')
    await cobrarEfectivo(page)

    // RF-93: la ficha de la escalera vigente y con ventas, con «Cómo le fue», el cartel y WhatsApp.
    await page.goto('/#/ofertas')
    await fila.getByTestId('oferta-abrir').click()
    await expect(page.getByTestId('res-fila-tickets')).toContainText('Tickets que llevaron 1 · 2 · 3 o más')
    await expect(page.getByTestId('res-fila-tickets')).toContainText('0 · 1 · 0')
    await expect(page.getByTestId('oferta-publicar-ficha')).toHaveText('Hacer el cartel')
    await expect(page.getByTestId('oferta-whatsapp')).toHaveText('Publicar')
    await captura(page, 'escalera-guardada')

    await cajaVacia(page)
    await escanear(page, p.ean, '$1.000')
    await escanear(page, p.ean, '$1.800')

    // RN-31: el descuento a mano que deja la unidad bajo $770 avisa.
    await abrirMas(page, 'descuento')
    const modal = page.getByRole('dialog', { name: TITULO_AJUSTE })
    const todo = modal.getByRole('radio', { name: ALCANCES_AJUSTE[0] })
    if (await todo.count()) await todo.check()
    await modal.getByRole('radio', { name: '%', exact: true }).click()
    const aviso = modal.getByTestId('ajuste-oferta-bajo-margen')
    await modal.getByLabel(LABEL_CUANTO).fill('5')
    await expect(modal.getByTestId('ajuste-nuevo-total')).toContainText('$1.710')
    await expect(aviso).toHaveCount(0)
    await modal.getByLabel(LABEL_CUANTO).fill('20')
    await expect(modal.getByTestId('ajuste-nuevo-total')).toContainText('$1.440')
    await expect(aviso).toContainText(`${p.nombre} ya está en oferta.`)
    await expect(aviso).toContainText('Con este descuento queda por debajo del margen mínimo.')
    await captura(page, 'escalera-descuento-aviso')
    // No frena: se aplica igual. Con el Dueño ya verificado (entró a Ofertas) el modal no vuelve a pedir el PIN.
    const pinAjuste = modal.getByTestId('ajuste-pin')
    if (await pinAjuste.count()) await pinAjuste.fill(PIN_E2E)
    await modal.getByRole('button', { name: BOTON_APLICAR_DESCUENTO, exact: true }).click()
    await expect(modal).toHaveCount(0)
    await expect(page.getByTestId('ticket-total')).toHaveText('$1.440')

    // RN-31 con una Cajera: el mismo aviso, entre el total nuevo y el PIN del Dueño que le pide el descuento.
    await limpiarTicketSiExiste(page)
    cajera = await crearCajero(page)
    await operarComo(page, cajera.id, PIN_CAJERO)
    await cajaVacia(page)
    await escanear(page, p.ean, '$1.000')
    await escanear(page, p.ean, '$1.800')
    await abrirMas(page, 'descuento')
    if (await todo.count()) await todo.check()
    await modal.getByRole('radio', { name: '%', exact: true }).click()
    await modal.getByLabel(LABEL_CUANTO).fill('20')
    await expect(aviso).toContainText(`${p.nombre} ya está en oferta.`)
    await expect(pinAjuste).toBeVisible()
    const cajas = await Promise.all([modal.getByTestId('ajuste-nuevo-total'), aviso, pinAjuste].map((l) => l.boundingBox()))
    const [totalNuevo, delAviso, delPin] = cajas.map((c) => c!)
    expect(delAviso.y).toBeGreaterThanOrEqual(totalNuevo.y + totalNuevo.height)
    expect(delPin.y).toBeGreaterThanOrEqual(delAviso.y + delAviso.height)
    await captura(page, 'escalera-descuento-cajera')
    await page.keyboard.press('Escape')
    await expect(modal).toHaveCount(0)
    await expect(page.getByTestId('ticket-total')).toHaveText('$1.800')
  } finally {
    if (cajera !== null) await volverAlDueno(page)
    await page.reload()
    await limpiarTicketSiExiste(page)
    await terminar(page, titulo)
    if (cajera !== null) {
      await page.request.post(`/api/usuarios/${cajera.id}/baja`, con({ pin: PIN_E2E }))
      await page.request.post('/api/operador/salir', con({}))
    }
  }
})
