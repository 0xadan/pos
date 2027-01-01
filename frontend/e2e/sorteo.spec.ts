// T-NUE-161: sorteo con cupones, por pantalla. RF-100, RN-32, RN-21, RN-30, CP-138, CP-139, CP-141, CP-142, CP-149.
// Láminas P-Sorteo*. Backend real con adaptadores falsos. `POS_CAPTURAS=<carpeta>` guarda capturas a 1920×1080.
//
// El reloj del backend de prueba es el real y no se puede adelantar, y el ganador se elige recién después del último
// día de compras: crear, vender, devolver, cupón gratis, suspender y la vista del Cajero van contra el backend (con
// fechas relativas a hoy); elegir el ganador y marcar el retiro van con las rutas del sorteo simuladas y el reloj de
// la pantalla fijo en el día del sorteo (la lógica real la cubren las pruebas Go de la tanda 2a).
//
// data-testid que asume:
//   pestaña: sorteos-pestana · lista: sorteos-nuevo, sorteo-fila
//   formulario: sorteo-nombre, sorteo-premio-buscar (BuscarProductoOferta), sorteo-desde, sorteo-hasta, sorteo-fecha,
//     sorteo-plazo, sorteo-monto, sorteo-tope, sorteo-enlace, sorteo-pin, sorteo-activar, sorteo-costo, sorteo-vista-cupon
//   detalle: sorteo-estado, conteo-en-juego, conteo-anulados, conteo-gratis, cupon-fila, sorteo-gratis, sorteo-gratis-hoy,
//     sorteo-suspender, sorteo-motivo, sorteo-reanudar, sorteo-elegir, sorteo-ganador (el panel), sorteo-retirar,
//     sorteo-elegir-otro, sorteo-el-sorteo (panel del Cajero)
//   ventana (role=dialog): sorteo-pin, sorteo-motivo y dialogo-confirmar
import { join } from 'node:path'
import { expect, test, type Locator, type Page } from '@playwright/test'
import { CUPONES_WIRE, FICHA_WIRE, SORTEADO_WIRE } from '../src/lib/fixtures/sorteo'
import {
  ORIGEN,
  PIN_E2E,
  abrirEmparejada,
  asegurarTurnoAbierto,
  bajarCajeros,
  escanearConLector,
  esperarConectada,
  esperarLetra,
  leerImpresoraFalsa,
  limpiarTicketSiExiste,
  tituloCaja,
} from './ayudas'
import { confirmarDevolucion, elegirMotivo } from './consultas-d'

test.describe.configure({ mode: 'serial' })
test.use({ actionTimeout: 15_000, viewport: { width: 1920, height: 1080 } })

const SUF = Date.now().toString(36).slice(-5)
const NOMBRE = `Reyes ${SUF}`
const PIN_CAJERO = '4321'
const con = (data: object) => ({ headers: { Origin: ORIGEN }, data })

async function captura(page: Page, nombre: string): Promise<void> {
  const dir = process.env.POS_CAPTURAS
  if (!dir) return
  await page.mouse.move(0, 0)
  await page.waitForTimeout(300)
  await page.screenshot({ path: join(dir, `${nombre}.png`) })
}

const diaBA = (offset: number): string =>
  new Intl.DateTimeFormat('en-CA', { timeZone: 'America/Argentina/Buenos_Aires' }).format(new Date(Date.now() + offset * 86_400_000))

interface Prod {
  nombre: string
  ean: string
}
let contador = 0
function ean13(base12: string): string {
  let suma = 0
  for (let i = 0; i < 12; i++) suma += Number(base12[i]) * (i % 2 === 0 ? 1 : 3)
  return `${base12}${(10 - (suma % 10)) % 10}`
}

async function producto(page: Page, nombre: string, precio: number, costo: number): Promise<Prod> {
  contador += 1
  const nom = `${nombre} ${SUF}`
  const cats = (await (await page.request.get('/api/categorias')).json()) as Array<{ id: number; nombre: string }>
  const r = await page.request.post(
    '/api/productos',
    con({
      referencia: null, nombre: nom, marca: null, categoria_id: (cats.find((c) => c.nombre === 'General') ?? cats[0]).id,
      proveedor_id: null, tipo: 'NORMAL', codigo_generico: null, plu: null, costo_centavos: costo, precio_venta_centavos: precio,
      precio_kg_centavos: null, margen_estimado_pb: null,
    }),
  )
  expect(r.status(), await r.text()).toBe(201)
  const { id } = (await r.json()) as { id: number }
  const ean = ean13(`7797${String(Date.now() % 10_000_000).padStart(7, '0')}${String(contador % 100).padStart(2, '0')}`)
  const c = await page.request.post(`/api/productos/${id}/codigos`, con({ codigo: ean, unidades_por_pack: 1, precio_pack_centavos: null }))
  expect(c.status(), await c.text()).toBe(201)
  return { nombre: nom, ean }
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

/** Deja al backend sin sorteo en marcha: si quedara uno, las ventas de las demás specs sacarían cupones. */
async function suspenderLosActivos(page: Page): Promise<void> {
  const r = await page.request.get('/api/sorteos')
  if (!r.ok()) return
  const { sorteos } = (await r.json()) as { sorteos: Array<{ id: number; situacion: string }> }
  for (const s of sorteos.filter((x) => x.situacion === 'EN_MARCHA' || x.situacion === 'PROGRAMADO')) {
    await page.request.post(`/api/sorteos/${s.id}/suspender`, con({ motivo: 'Fin de la prueba', pin: PIN_E2E }))
  }
}

const cupones = (page: Page): Locator => page.getByTestId('cupon-fila')

test('RF-100, CP-138, CP-139 y CP-149: crear el sorteo, vender, devolver, cupón gratis y suspender', async ({ page }) => {
  await abrirEmparejada(page)
  const premio = await producto(page, 'Fernet premio', 1_200_000, 600_000)
  const aceite = await producto(page, 'Aceite sorteo', 1_000_000, 600_000)
  try {
    await page.goto('/#/ofertas')
    await page.getByTestId('sorteos-pestana').click()
    await expect(page).toHaveURL(/#\/ofertas\/sorteos$/)
    await page.getByTestId('sorteos-nuevo').click()

    await page.getByTestId('sorteo-nombre').fill(NOMBRE)
    await page.getByTestId('sorteo-premio-buscar').fill(premio.nombre)
    await page.getByTestId('oferta-resultado-busqueda').filter({ hasText: premio.nombre }).click()
    await page.getByTestId('sorteo-desde').fill(diaBA(-1))
    await page.getByTestId('sorteo-hasta').fill(diaBA(5))
    await page.getByTestId('sorteo-fecha').fill(diaBA(6))
    await page.getByTestId('sorteo-plazo').fill('7')
    await page.getByTestId('sorteo-monto').fill('10000')
    await page.getByTestId('sorteo-tope').fill('5')
    await page.getByTestId('sorteo-enlace').fill('https://chat.whatsapp.com/PruebaE2E_1')
    await expect(page.getByTestId('sorteo-costo')).toContainText('$6.000')
    await expect(page.getByTestId('sorteo-vista-cupon')).toContainText(NOMBRE.toUpperCase())
    await captura(page, 'sorteo-nuevo')
    await page.getByTestId('sorteo-pin').fill(PIN_E2E)
    await page.getByTestId('sorteo-activar').click()
    await expect(page.getByTestId('sorteo-estado')).toHaveText('En marcha')
    await expect(page).toHaveURL(/#\/ofertas\/sorteos\/\d+$/)
    const ruta = new URL(page.url()).hash
    await expect(page.getByText('Todavía no se entregó ningún número.')).toBeVisible()

    // CP-138: $30.000 en efectivo dan 3 números y el cupón sale aparte del ticket.
    await cajaVacia(page)
    for (let i = 1; i <= 3; i++) {
      await escanearConLector(page, aceite.ean)
      await expect(page.getByTestId('ticket-total')).toHaveText(`$${i * 10}.000`)
    }
    const cobro = await page.request.post(
      '/api/caja/ticket/cobrar',
      con({ pagos: [{ medio: 'EFECTIVO', monto_centavos: 3_000_000, efectivo_recibido_centavos: 3_000_000 }], imprimir: false }),
    )
    expect(cobro.ok(), await cobro.text()).toBe(true)
    await expect.poll(() => leerImpresoraFalsa().includes(NOMBRE.toUpperCase())).toBe(true)

    await page.goto(`/${ruta}`)
    await expect(cupones(page)).toHaveCount(1)
    await expect(cupones(page).first()).toContainText('0001 a 0003')
    await expect(cupones(page).first()).toContainText('$30.000')
    await expect(page.getByTestId('conteo-en-juego')).toContainText('3')

    // CP-139: devuelve $10.000 y se anula el último.
    await cajaVacia(page)
    await page.keyboard.press('Alt+t')
    await page.getByTestId('venta-fila').first().click()
    await page.getByTestId('btn-deshacer-venta').click()
    await page.getByTestId('deshacer-devolver').check()
    await page.getByTestId('btn-seguir-deshacer').click()
    const dev = page.getByRole('dialog').filter({ has: page.getByTestId('btn-confirmar-devolucion') })
    await dev.getByTestId('devolucion-item').filter({ hasText: aceite.nombre }).getByTestId('devolucion-mas').click()
    await elegirMotivo(dev, 'Vencido o en mal estado')
    await confirmarDevolucion(page, dev)
    await expect(dev).toHaveCount(0)

    await page.goto(`/${ruta}`)
    await expect(cupones(page).first()).toContainText('0001 y 0002')
    await expect(cupones(page).first()).toContainText('Devolvió $10.000: 1 anulado')
    await expect(page.getByTestId('conteo-en-juego')).toContainText('2')
    await expect(page.getByTestId('conteo-anulados')).toContainText('1')

    await page.getByTestId('sorteo-gratis').click()
    await expect(cupones(page)).toHaveCount(2)
    await expect(cupones(page).first()).toContainText('Cupón gratis')
    await expect(cupones(page).first()).toContainText('0004')
    await expect(page.getByTestId('sorteo-gratis-hoy')).toHaveText('Hoy 1 de 10')
    await captura(page, 'sorteo-en-marcha')

    // RN-30: el Cajero ve «Ofertas», entra solo a Sorteos y no ve plata del premio ni de las ventas.
    const nombreCajero = `CajeroSorteo${SUF}`
    await bajarCajeros(page)
    const alta = await page.request.post('/api/usuarios', con({ nombre: nombreCajero, pin_cajero: PIN_CAJERO, pin: PIN_E2E }))
    expect(alta.status(), await alta.text()).toBe(201)
    const cajero = ((await alta.json()) as { usuario: { id: number } }).usuario
    const operar = async (id: number, pin: string) => expect((await page.request.post('/api/operador', con({ usuario_id: id, pin }))).status()).toBe(200)
    try {
      await operar(cajero.id, PIN_CAJERO)
      await page.goto('/')
      await page.reload()
      await expect(tituloCaja(page)).toBeVisible()
      await esperarConectada(page)
      await esperarLetra(page)
      await page.goto('/#/ofertas')
      await expect(page.getByTestId('sorteo-el-sorteo')).toContainText(premio.nombre)
      await expect(page.getByTestId('sorteo-el-sorteo')).toContainText('$10.000')
      await expect(page.getByTestId('nav-gestion-ofertas')).toBeVisible()
      for (const t of ['ofertas-pestana', 'ofertas-combos', 'nueva-oferta', 'sorteos-nuevo', 'sorteo-costo', 'sorteo-suspender', 'sorteo-elegir', 'sorteo-ganador']) {
        await expect(page.getByTestId(t)).toHaveCount(0)
      }
      await expect(cupones(page)).toHaveCount(2)
      await expect(cupones(page).filter({ hasText: '$' })).toHaveCount(0)
      await expect(cupones(page).last()).toContainText('1 anulado')
      await expect(page.getByText('$6.000')).toHaveCount(0)
      expect((await page.request.get('/api/sorteos')).status()).toBe(403)
      await captura(page, 'sorteo-cajero')
    } finally {
      const lista = (await (await page.request.get('/api/usuarios')).json()) as { usuarios: Array<{ id: number; rol: string }> }
      await operar(lista.usuarios.find((u) => u.rol === 'DUENO')!.id, PIN_E2E)
      await page.request.post('/api/operador/salir', con({}))
      await page.request.post(`/api/usuarios/${cajero.id}/baja`, con({ pin: PIN_E2E }))
    }

    // Suspender, con Esc para arrepentirse primero.
    await page.goto('/')
    await page.reload()
    await page.goto(`/${ruta}`)
    await page.getByTestId('sorteo-suspender').click()
    const ventana = page.getByRole('dialog')
    await expect(ventana).toContainText('Los 4 entregados se conservan')
    await page.keyboard.press('Escape')
    await expect(ventana).toHaveCount(0)
    await page.getByTestId('sorteo-suspender').click()
    await ventana.getByTestId('dialogo-confirmar').click()
    await expect(ventana).toContainText('Escribí el motivo.')
    await ventana.getByTestId('sorteo-motivo').fill('Se rompió la heladera')
    // El Dueño quedó verificado al volver a operar (ADR 0133): acá no se pide el PIN.
    await expect(ventana.getByTestId('sorteo-pin')).toHaveCount(0)
    await ventana.getByTestId('dialogo-confirmar').click()
    await expect(ventana).toHaveCount(0)
    await expect(page.getByTestId('sorteo-estado')).toHaveText('Suspendido')
    await expect(page.getByText('Se rompió la heladera')).toBeVisible()
    await captura(page, 'sorteo-suspendido')

    await page.goto('/#/ofertas/sorteos')
    await expect(page.getByTestId('sorteo-fila').filter({ hasText: NOMBRE })).toContainText('Suspendido')
    await captura(page, 'sorteos-lista')
  } finally {
    await suspenderLosActivos(page)
    await page.goto('/')
    await limpiarTicketSiExiste(page)
  }
})

test('CP-141 y CP-142: el Dueño elige el ganador con PIN y marca el premio retirado (rutas simuladas)', async ({ page }) => {
  await page.clock.setFixedTime(new Date('2027-01-06T13:05:00Z'))
  await abrirEmparejada(page, { verificado: true })

  let ficha: Record<string, unknown> = { ...FICHA_WIRE, situacion: 'LISTO_PARA_SORTEAR' }
  const pedidos: Array<{ ruta: string; cuerpo: Record<string, unknown> }> = []
  await page.route(/\/api\/sorteos(\/.*)?$/, async (ruta) => {
    const url = new URL(ruta.request().url())
    if (ruta.request().method() === 'GET') {
      if (url.pathname === '/api/sorteos/7') return ruta.fulfill({ json: ficha })
      if (url.pathname === '/api/sorteos/7/cupones') return ruta.fulfill({ json: { cupones: CUPONES_WIRE, total: CUPONES_WIRE.length } })
      return ruta.fulfill({ status: 404, json: { codigo: 'no_existe', mensaje: 'Ese sorteo no existe.' } })
    }
    const cuerpo = ruta.request().postDataJSON() as Record<string, unknown>
    pedidos.push({ ruta: url.pathname, cuerpo })
    if (url.pathname.endsWith('/ganador')) {
      ficha = SORTEADO_WIRE
      return ruta.fulfill({ json: { resultado: SORTEADO_WIRE.resultado } })
    }
    const retiro = { entregado_en: '2027-01-06T13:05:00Z', usuario: 'Carlos' }
    ficha = { ...SORTEADO_WIRE, situacion: 'RETIRADO', retiro }
    return ruta.fulfill({ json: { retiro } })
  })

  await page.goto('/#/ofertas/sorteos/7')
  await expect(page.getByTestId('sorteo-estado')).toHaveText('Listo para sortear')
  // Con Enter y Tab, sin mouse.
  await page.getByTestId('sorteo-elegir').focus()
  await page.keyboard.press('Enter')
  const ventana = page.getByRole('dialog')
  await expect(ventana).toContainText('Entran al sorteo')
  // Aunque el Dueño ya esté verificado, el PIN se pide igual (fila 66).
  await expect(ventana.getByTestId('sorteo-pin')).toBeFocused()
  await captura(page, 'sorteo-elegir-ganador')
  // A ritmo de persona: una ráfaga más `Enter` es una lectura del lector y en una ventana se ignora (RN-15).
  await page.keyboard.type(PIN_E2E, { delay: 120 })
  await page.keyboard.press('Enter')
  await expect(ventana).toHaveCount(0)
  await expect(page.getByTestId('sorteo-ganador')).toContainText('0147')
  await expect(page.getByTestId('sorteo-ganador')).toContainText('Quedan 7 días.')
  await expect(page.getByTestId('sorteo-elegir-otro')).toBeDisabled()
  await captura(page, 'sorteo-ganador')

  await page.getByTestId('sorteo-retirar').click()
  await expect(ventana).toContainText('no se puede deshacer')
  await expect(ventana.getByTestId('sorteo-pin')).toHaveCount(0)
  await captura(page, 'sorteo-retirar')
  await ventana.getByTestId('dialogo-confirmar').click()
  await expect(ventana).toHaveCount(0)
  await expect(page.getByTestId('sorteo-estado')).toHaveText('Premio retirado')
  await expect(page.getByTestId('sorteo-ganador')).toContainText('Los 4 productos salieron del stock.')
  await expect(page.getByTestId('sorteo-retirar')).toHaveCount(0)
  await captura(page, 'sorteo-retirado')

  expect(pedidos.map((p) => p.ruta)).toEqual(['/api/sorteos/7/ganador', '/api/sorteos/7/retiro'])
  expect(pedidos[0].cuerpo).toMatchObject({ pin: PIN_E2E })
  expect(String(pedidos[0].cuerpo.clave_solicitud)).not.toBe('')
  expect(pedidos[1].cuerpo).toMatchObject({ resultado_id: 31 })
  expect(pedidos[1].cuerpo).not.toHaveProperty('pin')
})
