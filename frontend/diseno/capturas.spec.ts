// Recorrido de capturas para el rediseño (ver playwright.config.ts de esta
// carpeta). Cada captura es un test independiente: si una pantalla no abre, se
// guarda igual lo que se ve y el resto sigue. Al final queda capturas/INDICE.md.
import { appendFileSync, mkdirSync, writeFileSync } from 'node:fs'
import { join, resolve } from 'node:path'
import { expect, test, type Page, type WebSocketRoute } from '@playwright/test'
import {
  CUIT_FACTURABLE,
  EAN_CERVEZA,
  EAN_CERVEZA_PACK,
  EAN_COCA,
  ORIGEN,
  PIN_E2E,
  PRODUCTO_CERVEZA,
  PRODUCTO_JAMON,
  PRODUCTO_REXONA,
  PRODUCTO_YERBA_MANANITA,
  PRODUCTO_YERBA_PLAYADITO,
  PRODUCTO_YERBA_ROSAMONTE,
  esperarConectada,
  TXT_SIN_CONEXION,
  asegurarCocaCola,
  asegurarProducto,
  emparejar,
  escanearConLector,
  limpiarTicketSiExiste,
  prepararCuitFacturable,
  tituloCaja,
} from '../e2e/ayudas'

const DIR = resolve(process.env.POS_CAPTURAS_DIR ?? join(process.cwd(), '..', '..', 'pos-rediseno', 'capturas'))
const INDICE = join(DIR, 'INDICE.md')
const ORIGEN_HDR = { Origin: ORIGEN }

let numero = 0

// El índice se arranca una sola vez por corrida: el proceso principal fija
// POS_CAPTURAS_INICIADO y los workers (que se reinician tras una falla) la heredan.
if (!process.env.POS_CAPTURAS_INICIADO) {
  process.env.POS_CAPTURAS_INICIADO = '1'
  mkdirSync(DIR, { recursive: true })
  writeFileSync(
    INDICE,
    '# Capturas del POS para el rediseño\n\nDatos de ejemplo, adaptadores falsos. Cada captura está en 1366×768 y 1920×1080.\n\n| Archivo | Qué muestra |\n| :--- | :--- |\n',
  )
}

test.beforeEach(() => {
  numero = 0
})

async function foto(page: Page, nombre: string, descripcion: string, completa = false): Promise<void> {
  const proyecto = test.info().project.name
  numero++
  const base = `${test.info().title.slice(0, 2)}${numero > 1 ? String.fromCharCode(96 + numero) : ''}-${nombre}`
  await page.waitForTimeout(250)
  await page.screenshot({ path: join(DIR, `${base}-${proyecto}.png`), fullPage: completa })
  if (proyecto === '1366x768') appendFileSync(INDICE, `| \`${base}-*.png\` | ${descripcion} |\n`)
}

async function entrar(page: Page): Promise<void> {
  await page.goto('/')
  await expect(page.getByRole('button', { name: 'Emparejar' })).toBeVisible()
  await emparejar(page)
  await expect(tituloCaja(page)).toBeVisible()
  await esperarConectada(page)
}

async function post(page: Page, url: string, data: unknown): Promise<unknown> {
  const r = await page.request.post(url, { headers: ORIGEN_HDR, data })
  if (r.status() >= 300) throw new Error(`${url}: ${r.status()} ${await r.text()}`)
  return r.json()
}

async function turnoAbierto(page: Page): Promise<boolean> {
  const r = await page.request.get('/api/caja/turno')
  return ((await r.json()) as { turno: unknown }).turno !== null
}

async function abrirTurno(page: Page): Promise<void> {
  if (!(await turnoAbierto(page))) await post(page, '/api/caja/turno/apertura', { fondo_fijo_centavos: 2_000_000 })
  await page.reload()
  await expect(page.getByTestId('resumen-turno')).toBeVisible()
}

async function cajaLista(page: Page): Promise<void> {
  await entrar(page)
  await abrirTurno(page)
  await limpiarTicketSiExiste(page)
  await page.reload()
  await esperarConectada(page)
  await page.getByLabel('Código').focus()
}

async function tecla(page: Page, t: string): Promise<void> {
  await page.waitForTimeout(150)
  await page.keyboard.press(t)
  await page.getByRole('dialog').first().waitFor({ timeout: 5_000 }).catch(() => {})
}

async function ticketConItems(page: Page): Promise<void> {
  for (const ean of [EAN_COCA, EAN_COCA, '7793704000928', EAN_CERVEZA_PACK, PRODUCTO_REXONA.codigos![0].codigo]) {
    await escanearConLector(page, ean)
    await page.waitForTimeout(200)
  }
}

async function cuentaManual(page: Page, nombre = 'Mercado Pago Adán'): Promise<number> {
  const r = await page.request.get('/api/cuentas-cobro?incluir_bajas=1')
  const { cuentas } = (await r.json()) as { cuentas: Array<{ id: number; nombre: string }> }
  const existe = cuentas.find((c) => c.nombre === nombre)
  if (existe) return existe.id
  const c = (await post(page, '/api/cuentas-cobro', {
    cuit: CUIT_FACTURABLE,
    tipo: 'MANUAL',
    nombre,
    alias: null,
    cvu: null,
    terminal_id: null,
    admite_transferencia: false,
    admite_qr: true,
    admite_tarjeta: true,
    pin: PIN_E2E,
  })) as { cuenta?: { id: number }; id?: number }
  return c.cuenta?.id ?? c.id!
}

// Cuenta de Mercado Pago que ve cobros (aparece el pie «Pagos que no pasaron por la caja»). Una por resolución:
// la del 1366 ya tiene cobros y no admite otra cuenta de Mercado Pago.
async function cuentaQueVeCobros(page: Page): Promise<number> {
  const ancho = page.viewportSize()?.width ?? 0
  // Cuenta aparte de la de la captura 44 (esa necesita cambiar de token para que le lleguen cobros).
  const id = await cuentaManual(page, ancho >= 1600 ? 'Mercado Pago Pie 1920' : 'Mercado Pago Pie')
  // Si la cuenta ya quedó conectada por otra captura, no se vuelve a conectar (no admite cambiar de cuenta de MP).
  await page.request.post(`/api/cuentas-cobro/${id}/mp`, { headers: ORIGEN_HDR, data: { token: `TEST-usuario-${Date.now()}-inicial`, pin: PIN_E2E } })
  await page.request.put(`/api/cuentas-cobro/${id}/cobros`, { headers: ORIGEN_HDR, data: { ver_cobros: true, sonido_cobros: false, pin: PIN_E2E } })
  return id
}

// Deja la caja sin tickets en espera (la resolución anterior puede haber dejado uno): los retoma y los descarta.
async function vaciarEspera(page: Page): Promise<void> {
  const r = (await (await page.request.get('/api/caja/espera')).json()) as { tickets?: Array<{ id: number }> }
  for (const t of r.tickets ?? []) {
    await limpiarTicketSiExiste(page)
    await post(page, `/api/caja/espera/${t.id}/retomar`, {})
  }
  await limpiarTicketSiExiste(page)
  await page.reload()
  await esperarConectada(page)
  await page.getByLabel('Código').focus()
}

async function vender(page: Page, ean: string, pagos: unknown[]): Promise<void> {
  await post(page, '/api/caja/ticket/escanear', { codigo: ean, origen: 'teclado', multiplicador: 1, importe_centavos: null })
  await post(page, '/api/caja/ticket/cobrar', { pagos, imprimir: false })
}

// ---------------------------------------------------------------- recorrido

test('01 emparejar', async ({ page }) => {
  await page.goto('/')
  await expect(page.getByRole('button', { name: 'Emparejar' })).toBeVisible()
  await foto(page, 'emparejar', 'Primera vez en un equipo: pide el PIN del Dueño')
})

test('02 datos y caja sin turno', async ({ page }) => {
  await entrar(page)
  await asegurarCocaCola(page)
  for (const p of [PRODUCTO_REXONA, PRODUCTO_YERBA_MANANITA, PRODUCTO_YERBA_PLAYADITO, PRODUCTO_YERBA_ROSAMONTE, PRODUCTO_CERVEZA, PRODUCTO_JAMON]) {
    await asegurarProducto(page, p)
  }
  await prepararCuitFacturable(page)
  await cuentaManual(page)
  if (!(await turnoAbierto(page))) {
    await page.reload()
    await esperarConectada(page)
    await foto(page, 'caja-sin-turno', 'Caja sin turno abierto')
    await tecla(page, 'f')
    await foto(page, 'modal-fondo-fijo', 'Apertura del turno: fondo fijo (F)')
    await page.keyboard.press('Escape')
  }
  await abrirTurno(page)
  const clientes = (await (await page.request.get('/api/clientes')).json()) as unknown
  const lista = Array.isArray(clientes) ? clientes : ((clientes as { clientes?: unknown[] }).clientes ?? [])
  if (lista.length === 0) {
    await post(page, '/api/clientes', { nombre: 'María Gómez', telefono: '3415551234', doc_nro: '28123456', limite_centavos: 5_000_000, saldo_inicial_centavos: 1_250_000 })
    await post(page, '/api/clientes', { nombre: 'Juan Pérez', telefono: null, doc_nro: null, limite_centavos: 2_000_000, saldo_inicial_centavos: 0 })
    await post(page, '/api/proveedores', { nombre: 'Distribuidora Sur', cuit: null, telefono: '3415559876', contacto: 'Carlos', dias_visita: null, notas: null })
    const cuenta = await cuentaManual(page)
    await limpiarTicketSiExiste(page)
    await vender(page, EAN_COCA, [{ medio: 'EFECTIVO', monto_centavos: 150_000, efectivo_recibido_centavos: 200_000 }])
    await vender(page, EAN_CERVEZA, [{ medio: 'EFECTIVO', monto_centavos: 100_000, efectivo_recibido_centavos: 100_000 }])
    await vender(page, '7793704000928', [{ medio: 'QR', monto_centavos: 450_000, cuenta_cobro_id: cuenta }])
    await vender(page, '7791293000011', [{ medio: 'TARJETA', monto_centavos: 320_000, cuenta_cobro_id: cuenta, marca_tarjeta: 'Visa', cuotas: 1, lote: '10', cupon: '205' }])
  }
})

test('03 caja vacía', async ({ page }) => {
  await cajaLista(page)
  await foto(page, 'caja-vacia', 'Caja con turno abierto y ticket vacío, modo Escaneo')
  await foto(page, 'caja-vacia-completa', 'Caja vacía en página completa (botones de abajo: Cobrar, seña, envase)', true)
})

// T-DIS-07 tanda 2 (dibujo CajaVacia): ticket vacío con la tarjeta del vuelto de la última venta, Total $0 y Cobrar apagado.
test('03b caja vacia con vuelto', async ({ page }) => {
  await cajaLista(page)
  await limpiarTicketSiExiste(page)
  await page.reload()
  await esperarConectada(page)
  // Tras recargar hay que enfocar «Código» y esperar el ítem: si no, la lectura se pierde y Espacio no abre el cobro.
  await page.getByLabel('Código').focus()
  await escanearConLector(page, EAN_COCA)
  await expect(page.getByTestId('ticket-total')).toHaveText('$1.500')
  await tecla(page, 'Space')
  // El cobro abre con Efectivo elegido (T-DIS-05): un dígito escribiría el monto. F8 = billete de $20.000.
  await page.waitForTimeout(150)
  await page.keyboard.press('F8')
  await page.getByTestId('boton-confirmar-cobro').click()
  await expect(page.getByTestId('aviso-ultima-venta')).toBeVisible({ timeout: 20_000 })
  await foto(page, 'caja-vacia-vuelto', 'Caja vacía con el vuelto de la última venta (Almacén): Total $0 y Cobrar apagado')
})

test('04 caja con ticket', async ({ page }) => {
  await cajaLista(page)
  await ticketConItems(page)
  await foto(page, 'caja-ticket', 'Ticket con varios ítems; el último agregado aparece destacado')
  await foto(page, 'caja-ticket-completa', 'La misma caja en página completa: en 1366×768 el botón Cobrar queda debajo del borde', true)
  await page.keyboard.press('ArrowUp')
  await foto(page, 'caja-linea-seleccionada', 'Línea del ticket seleccionada con ↑')
  await tecla(page, 'c')
  await page.keyboard.press('Escape').catch(() => {})
  await foto(page, 'caja-factura', 'Ticket marcado para Factura con C')
})

// T-DIS-07 (comparación lado a lado con el dibujo Main de Almacén): panel con los genéricos 01–06 y tres pesables de
// Fiambrería (Jamón cocido 101, Queso cremoso 102, Salame milán 103) en Más usados; ticket con varios ítems y uno elegido.
// Los pesables nuevos se inyectan en la respuesta del panel (el snapshot de Más usados se fija al abrir el turno).
test('04b caja main almacen', async ({ page }) => {
  await cajaLista(page)
  await vaciarEspera(page)
  await cuentaQueVeCobros(page)
  await asegurarProducto(page, PRODUCTO_JAMON)
  await asegurarProducto(page, { nombre: 'Queso cremoso', tipo: 'PESABLE', categoria: 'Fiambrería', plu: 102, precioKgCentavos: 980_000 })
  await asegurarProducto(page, { nombre: 'Salame milán', tipo: 'PESABLE', categoria: 'Fiambrería', plu: 103, precioKgCentavos: 1_550_000 })
  await page.route('**/api/caja/panel', async (route) => {
    const resp = await route.fetch()
    const json = (await resp.json()) as { mas_usados: Array<Record<string, unknown>>; categorias: Array<{ productos: Array<Record<string, unknown>> }> }
    const pesables = json.categorias.flatMap((c) => c.productos).filter((p) => [101, 102, 103].includes(p.plu as number))
    for (const p of pesables) if (!json.mas_usados.some((m) => m.producto_id === p.producto_id)) json.mas_usados.push(p)
    await route.fulfill({ status: resp.status(), contentType: 'application/json', body: JSON.stringify(json) })
  })
  // Dos facturas sin resolver, para el chip de facturación pendiente de la cabecera.
  await page.route('**/api/fiscal/pendientes', (route) =>
    route.fulfill({ status: 200, contentType: 'application/json', body: JSON.stringify({ alertas: 2, comprobantes: [], eventos: [], omitidos: [] }) }),
  )
  await page.reload()
  await esperarConectada(page)
  // Con el turno ya cargado (si no, salta «Abrí la caja con F antes de escanear.» y tapa la cabecera).
  await expect(page.getByTestId('resumen-turno')).toBeVisible()
  await page.getByLabel('Código').focus()
  // Un ticket en espera (cabecera «En espera 1») y después el ticket de la captura.
  await escanearConLector(page, EAN_COCA)
  await page.waitForTimeout(200)
  await page.keyboard.press('F3')
  await expect(page.getByTestId('boton-espera')).toContainText('1')
  // Un pesable (250 g de Jamón cocido → «0,250») antes de los demás ítems.
  await page.getByTestId('boton-panel').filter({ hasText: 'Jamón cocido' }).first().click()
  const gramos = page.getByRole('dialog').first().getByLabel('Gramos')
  await gramos.pressSequentially('250', { delay: 80 })
  await page.keyboard.press('Enter')
  await expect(page.getByRole('dialog')).toHaveCount(0)
  await ticketConItems(page)
  await page.keyboard.press('ArrowUp')
  await expect(page.getByTestId('boton-cobros-recibidos')).toBeVisible()
  await expect(page.getByTestId('indicador-facturacion')).toBeVisible()
  await expect(page.getByText('Abrí la caja con F')).toHaveCount(0)
  await foto(page, 'caja-main', 'Caja armada (Almacén): productos a la izquierda con píldoras por rubro, ticket a la derecha, un renglón elegido, «En espera 1» y el pie de pagos')
  await page.unroute('**/api/caja/panel')
  await page.unroute('**/api/fiscal/pendientes')
})

test('05 producto inexistente', async ({ page }) => {
  await cajaLista(page)
  await escanearConLector(page, '7799999000071')
  await page.waitForTimeout(400)
  await foto(page, 'caja-codigo-inexistente', 'Aviso: el código escaneado no existe')
  await page.getByRole('button', { name: 'Crear producto', exact: true }).click({ timeout: 3_000 }).catch(() => {})
  await foto(page, 'modal-producto-rapido', 'Crear producto ahora desde la caja')
})

const MEDIOS: Array<[string, string, string]> = [
  ['1', 'efectivo', 'Cobro en efectivo con billete rápido F8 ($20.000) y vuelto'],
  ['2', 'transferencia', 'Cobro por transferencia: elegir cuenta de cobro'],
  ['3', 'qr', 'Cobro con QR: elegir cuenta de cobro'],
  ['4', 'tarjeta', 'Cobro con tarjeta (modo Manual: marca, lote y cupón)'],
  ['5', 'fiado', 'Fiado: pide el cliente'],
]

test('06 cobro', async ({ page }) => {
  await cajaLista(page)
  await ticketConItems(page)
  await tecla(page, 'Space')
  await foto(page, 'modal-cobro', 'Modal de cobro al abrir: medios 1–5')
  for (const [t, nombre, descripcion] of MEDIOS) {
    if (!(await page.getByRole('dialog').first().isVisible())) await tecla(page, 'Space')
    await page.waitForTimeout(150)
    // Alt+número elige el medio (con el modal abierto el dígito solo entraría como monto en Efectivo).
    await page.keyboard.press(`Alt+${t}`)
    await page.waitForTimeout(300)
    if (t === '1') await page.keyboard.press('F8')
    await foto(page, `modal-cobro-${nombre}`, descripcion)
    await page.keyboard.press('Escape')
    await page.waitForTimeout(300)
  }
})

const MODALES_CAJA: Array<[string, string, string, string, boolean]> = [
  // [número, tecla, nombre, descripción, con ítems en el ticket]
  ['07', 'a', 'modal-busqueda', 'Búsqueda de artículos (A), modo Búsqueda', false],
  ['08', 'v', 'modal-consultor', 'Consultor de precio (V)', false],
  ['09', 'w', 'modal-asignar-cliente', 'Asignar cliente al ticket (W)', true],
  ['10', 'Alt+w', 'modal-cobro-cuenta', 'Cobro de cuenta corriente (Alt+W)', false],
  ['11', 'q', 'modal-espera', 'Tickets en espera (Q)', false],
  ['12', 'e', 'modal-recargo', 'Recargo (E)', true],
  ['13', 'd', 'modal-descuento', 'Descuento (D, pide PIN)', true],
  ['14', 'F11', 'modal-cancelar-ticket', 'Cancelar ticket con motivo (F11)', true],
  ['15', 'r', 'modal-retiro', 'Retiro de valores (R)', false],
  ['16', 'Alt+i', 'modal-ingreso', 'Ingreso de valores (Alt+I)', false],
  ['17', 'y', 'modal-pago-proveedor', 'Pago a proveedor (Y)', false],
  ['18', 'F2', 'modal-declaracion', 'Declaración de caja, arqueo ciego (F2)', false],
  ['19', 'x', 'modal-cierre-x', 'Cierre X (X)', false],
  ['20', 'z', 'modal-cierre-z', 'Cierre Z (Z)', false],
  ['21', 'F6', 'modal-reimprimir-cierre', 'Reimprimir cierres (F6)', false],
  ['22', 'g', 'modal-abrir-cajon', 'Abrir cajón con PIN (G)', false],
  ['23', 'Alt+t', 'modal-consultar-ventas', 'Consultar ventas: reimprimir, anular, Nota de Crédito, facturas (Alt+T)', false],
  ['24', 'Alt+z', 'modal-informe-ventas', 'Informe de ventas (Alt+Z)', false],
  ['25', 'Alt+e', 'modal-etiquetas', 'Cola de etiquetas (Alt+E)', false],
  ['26', 'h', 'modal-ayuda', 'Ayuda con el mapa de teclas (H); las de etapas futuras deshabilitadas', false],
]

for (const [n, t, nombre, descripcion, conItems] of MODALES_CAJA) {
  test(`${n} ${nombre}`, async ({ page }) => {
    await cajaLista(page)
    if (conItems) await ticketConItems(page)
    await tecla(page, t)
    if (nombre === 'modal-busqueda') await page.keyboard.type('yerba', { delay: 120 })
    await foto(page, nombre, descripcion)
  })
}

test('27 espera con ticket', async ({ page }) => {
  await cajaLista(page)
  await ticketConItems(page)
  await page.waitForTimeout(150)
  await page.keyboard.press('F3')
  await page.waitForTimeout(500)
  await foto(page, 'caja-con-espera', 'Caja con un ticket en espera (indicador arriba)')
  await tecla(page, 'q')
  await foto(page, 'modal-espera-lista', 'Lista de tickets en espera para retomar')
})

test('28 genérico y pesable', async ({ page }) => {
  await cajaLista(page)
  await page.keyboard.type('01', { delay: 120 })
  await page.keyboard.press('Enter')
  await page.getByRole('dialog').first().waitFor({ timeout: 5_000 }).catch(() => {})
  await foto(page, 'modal-generico', 'Genérico de precio libre: pide el importe (01 + Enter)')
  await page.keyboard.press('Escape')
  await page.getByText('Jamón cocido').first().click({ timeout: 3_000 }).catch(() => {})
  await page.getByRole('dialog').first().waitFor({ timeout: 3_000 }).catch(() => {})
  await foto(page, 'modal-pesable', 'Pesable: gramos ↔ importe y precio por kg')
})

test('29 sin conexión', async ({ page }) => {
  let cortado = false
  const abiertas: WebSocketRoute[] = []
  await page.routeWebSocket(/\/ws$/, (ws) => {
    if (cortado) {
      void ws.close({ code: 1011, reason: 'corte para la captura' })
      return
    }
    ws.connectToServer()
    abiertas.push(ws)
  })
  await cajaLista(page)
  cortado = true
  for (const ws of abiertas.splice(0)) await ws.close({ code: 1011, reason: 'corte para la captura' })
  await expect(page.getByText(TXT_SIN_CONEXION)).toBeVisible()
  await foto(page, 'caja-sin-conexion', 'Caja sin conexión con el sistema (se reintenta sola)')
})

const PANTALLAS: Array<[string, string, string, string]> = [
  ['30', '#/productos', 'productos', 'Productos: lista y búsqueda'],
  ['31', '#/clientes', 'clientes', 'Clientes y cuenta corriente'],
  ['32', '#/compras', 'compras', 'Compras y proveedores'],
  ['33', '#/configuracion', 'configuracion', 'Configuración (página completa)'],
  ['34', '#/cobros-recibidos', 'cobros-recibidos', 'Cobros recibidos sin venta'],
  ['35', '#/facturacion-pendiente', 'facturacion-pendiente', 'Facturación pendiente'],
  // T-DIS-09 y T-DIS-10 (propuestas 0053 a 0057).
  ['50', '#/informes', 'informes-ventas', 'Informes › Ventas'],
  ['51', '#/informes/control', 'informes-control', 'Informes › Control'],
  ['52', '#/informes/rentabilidad', 'informes-rentabilidad', 'Informes › Rentabilidad'],
  ['53', '#/informes/mermas', 'informes-mermas', 'Informes › Mermas'],
  ['54', '#/asistente', 'asistente', 'Asistente en Gestión'],
  ['55', '#/configuracion/caja-y-teclas', 'config-caja-y-teclas', 'Configuración › Caja y teclas con «Lector y búsqueda»'],
  ['56', '#/configuracion/fiado', 'config-fiado', 'Configuración › Fiado'],
  ['57', '#/configuracion/precios-y-stock', 'config-precios-y-stock', 'Configuración › Precios y stock'],
  ['58', '#/configuracion/cuentas-de-cobro', 'config-cuentas-de-cobro', 'Configuración › Cuentas de cobro con «Cobro con Mercado Pago»'],
  ['59', '#/configuracion/diagnostico', 'config-diagnostico', 'Configuración › Diagnóstico'],
  ['66', '#/configuracion/asistente-e-ia', 'config-asistente-e-ia', 'Configuración › Asistente e IA con la casilla del asistente y la clave'],
  ['67', '#/conciliacion', 'conciliacion', 'Conciliación con su línea de ayuda'],
]

for (const [n, hash, nombre, descripcion] of PANTALLAS) {
  test(`${n} ${nombre}`, async ({ page }) => {
    await entrar(page)
    await page.goto(`/${hash}`)
    await page.waitForTimeout(1_200)
    await foto(page, nombre, `${descripcion} — lo que entra en pantalla`)
    await foto(page, `${nombre}-completa`, `${descripcion} — página completa`, true)
  })
}

test('36 ficha de producto', async ({ page }) => {
  await entrar(page)
  await page.goto('/#/productos')
  // T-DIS-06: la fila entera abre la ficha (#/productos/<id>); ya no hay botón «Editar».
  await page.getByTestId('producto-fila').filter({ hasText: /Yerba Mate Playadito/ }).first().click({ timeout: 5_000 })
  await expect(page).toHaveURL(/#\/productos\/\d+$/)
  await page.waitForTimeout(800)
  await foto(page, 'producto-ficha', 'Ficha de un producto: códigos, precio, historial', true)
})

test('37 cliente con deuda', async ({ page }) => {
  await entrar(page)
  await page.goto('/#/clientes')
  // T-DIS-06: la fila abre la cuenta del cliente (#/clientes/<id>).
  await page.getByTestId('cliente-fila').filter({ hasText: /María Gómez/ }).first().click({ timeout: 5_000 })
  await expect(page).toHaveURL(/#\/clientes\/\d+$/)
  await page.waitForTimeout(800)
  await foto(page, 'cliente-ficha', 'Cliente con saldo: movimientos y límite', true)
})

test('38 nueva compra', async ({ page }) => {
  await entrar(page)
  // T-DIS-06: «Cargar compra» es la subpantalla #/compras/nueva.
  await page.goto('/#/compras/nueva')
  await expect(page.getByRole('heading', { level: 1 })).toBeVisible()
  await page.waitForTimeout(800)
  await foto(page, 'compra-nueva', 'Carga manual de una compra', true)
})

// ---------------------------------------------------------------- T-DIS-07 tanda 3 (estados de la caja en estilo Almacén)
// Dibujos CajaError, CajaBusqueda, CajaMas, CajaTeclas, CajaSinRed y Main (pie de cobros iluminado). Ticket de 5 ítems.

test('39 error de codigo almacen', async ({ page }) => {
  await cajaLista(page)
  await ticketConItems(page)
  await escanearConLector(page, '7790000000001')
  await expect(page.getByTestId('aviso-codigo-inexistente')).toBeVisible()
  await foto(page, 'caja-error-codigo', 'Código inexistente (Almacén): banda roja claro bajo el campo, ✕ y «Crear producto»')
})

test('40 busqueda campo almacen', async ({ page }) => {
  await cajaLista(page)
  await ticketConItems(page)
  await page.getByTestId('boton-buscar-nombre').click()
  await expect(page.getByTestId('panel-busqueda')).toBeVisible()
  await page.getByTestId('panel-busqueda').getByLabel('Buscar').fill('coca')
  await expect(page.getByTestId('resultado-busqueda').first()).toBeVisible()
  await foto(page, 'caja-busqueda-campo', 'Búsqueda por nombre (Almacén): campo crema con borde ámbar, chip BÚSQUEDA y lista flotante')
})

// T-DIS-09 (propuestas 0054 y 0055): los dos menús de la cabecera de la caja.
test('60 menu caja y cierres', async ({ page }) => {
  await cajaLista(page)
  await page.getByRole('button', { name: 'Caja y cierres' }).click()
  await expect(page.getByTestId('menu-caja-y-cierres')).toBeVisible()
  await foto(page, 'menu-caja-y-cierres', 'Menú «Caja y cierres» en tres grupos, sin «Otros»')
})

// T-DIS-13 a T-DIS-17 (segunda tanda de mejora de la interfaz, propuesta 0060).
test('62 alta de producto con margen e impuestos', async ({ page }) => {
  await entrar(page)
  await page.goto('/#/productos/nuevo')
  await page.getByTestId('sumar-impuestos').click({ timeout: 5_000 })
  await page.waitForTimeout(600)
  await foto(page, 'producto-alta-margen-impuestos', 'Alta de producto: «Margen %» + «Calcular» e impuestos dentro del formulario')
})

test('63 ficha con Guardar a la vista', async ({ page }) => {
  await entrar(page)
  await page.goto('/#/productos')
  await page.getByTestId('producto-fila').filter({ hasText: /Yerba Mate Playadito/ }).first().click({ timeout: 5_000 })
  await expect(page).toHaveURL(/#\/productos\/\d+$/)
  await page.mouse.wheel(0, 3_000)
  await page.waitForTimeout(600)
  await foto(page, 'producto-ficha-abajo', 'Ficha de producto bajada hasta el final: «Guardar» sigue a la vista')
})

const SUF = Date.now().toString(36).slice(-5)

test('64 modelos de cartel', async ({ page }) => {
  await entrar(page)
  const con = (data: object) => ({ headers: ORIGEN_HDR, data })
  const cats = (await (await page.request.get('/api/categorias')).json()) as Array<{ id: number; nombre: string }>
  const dia = (d: number) => new Intl.DateTimeFormat('en-CA', { timeZone: 'America/Argentina/Buenos_Aires' }).format(new Date(Date.now() + d * 86_400_000))
  const desde = new Date(`${dia(-1)}T03:00:00.000Z`).toISOString()
  const hasta = new Date(`${dia(6)}T02:59:59.999Z`).toISOString()
  const p = await page.request.post(
    '/api/productos',
    con({ referencia: null, nombre: `Aceite Cartel ${SUF}`, marca: null, categoria_id: cats[0].id, proveedor_id: null, tipo: 'NORMAL', codigo_generico: null, plu: null, costo_centavos: 250_000, precio_venta_centavos: 450_000, precio_kg_centavos: null, margen_estimado_pb: null }),
  )
  expect(p.status(), await p.text()).toBe(201)
  const productoId = ((await p.json()) as { id: number }).id
  const titulo = `Aceite cartel ${SUF}`
  const o = await page.request.post(
    '/api/ofertas',
    con({ titulo, tipo: 'PRECIO', precio_centavos: 399_000, vigencia_desde: desde, vigencia_hasta: hasta, items: [{ producto_id: productoId, cantidad_milesimas: 1000, rol: 'ITEM' }] }),
  )
  expect(o.status(), await o.text()).toBe(201)
  await page.goto('/#/ofertas')
  await page.locator('[data-testid="oferta-fila"]', { hasText: titulo }).getByTestId('oferta-cartel').click({ timeout: 5_000 })
  await expect(page.getByTestId('modal-cartel')).toBeVisible()
  await page.getByTestId('cartel-medio-mostrador').click()
  await page.waitForTimeout(500)
  await foto(page, 'cartel-galeria', 'Cartel de oferta: galería de modelos con «Mis modelos»')
  await page.getByTestId('cartel-mis-modelos').click()
  await expect(page.getByTestId('modal-modelos-cartel')).toBeVisible()
  await page.waitForTimeout(400)
  await foto(page, 'cartel-mis-modelos', '«Mis modelos de cartel» del Dueño')
})

test('65 etiquetas por nombre', async ({ page }) => {
  await entrar(page)
  await page.goto('/#/productos')
  await page.getByTestId('boton-etiquetas').click({ timeout: 5_000 })
  await page.waitForTimeout(400)
  await page.keyboard.type('yerba', { delay: 90 })
  await page.waitForTimeout(800)
  await foto(page, 'etiquetas-por-nombre', 'Etiquetas: sumar un producto buscándolo por nombre')
})

test('41 menu mas almacen', async ({ page }) => {
  await cajaLista(page)
  await ticketConItems(page)
  await page.getByTestId('boton-mas').click()
  await expect(page.getByTestId('menu-mas')).toBeVisible()
  await foto(page, 'caja-mas', 'Menú Más (Almacén): recargo, descuento (pide PIN), seña, envase, cancelar ticket en rojo')
})

test('42 teclas almacen', async ({ page }) => {
  await cajaLista(page)
  await ticketConItems(page)
  await page.keyboard.press('ArrowUp') // renglón elegido: se ve «Supr» sobre el −
  await expect(page.getByTestId('item-restar')).toBeVisible()
  await page.keyboard.down('Alt')
  await expect(page.getByTestId('teclas-visibles')).toBeVisible()
  await foto(page, 'caja-teclas', 'Panel de teclas (Almacén): verde marca centrado, teclas amarillas, botón Teclas amarillo')
  await page.keyboard.up('Alt')
})

test('43 sin conexion almacen', async ({ page }) => {
  let cortado = false
  const abiertas: WebSocketRoute[] = []
  await page.routeWebSocket(/\/ws$/, (ws) => {
    if (cortado) {
      void ws.close({ code: 1011, reason: 'corte para la captura' })
      return
    }
    ws.connectToServer()
    abiertas.push(ws)
  })
  await cajaLista(page)
  await ticketConItems(page)
  cortado = true
  for (const ws of abiertas.splice(0)) await ws.close({ code: 1011, reason: 'corte para la captura' })
  await expect(page.getByText(TXT_SIN_CONEXION)).toBeVisible()
  await foto(page, 'caja-sin-conexion', 'Sin conexión (Almacén): cartel rojo lleno en la cabecera, la caja sigue con el ticket')
})

test('44 cobros iluminado almacen', async ({ page }) => {
  test.setTimeout(90_000)
  const uid = String(Date.now())
  await cajaLista(page)
  await ticketConItems(page)
  // Una cuenta propia por resolución: la del 1366 ya tiene cobros y no admite otra cuenta de Mercado Pago.
  const ancho = page.viewportSize()?.width ?? 0
  const id = await cuentaManual(page, ancho >= 1600 ? 'Mercado Pago Adán 1920' : 'Mercado Pago Adán')
  await post(page, `/api/cuentas-cobro/${id}/mp`, { token: `TEST-usuario-${uid}-inicial`, pin: PIN_E2E })
  await page.request.put(`/api/cuentas-cobro/${id}/cobros`, { headers: ORIGEN_HDR, data: { ver_cobros: true, sonido_cobros: false, pin: PIN_E2E } })
  await page.reload()
  await esperarConectada(page)
  await post(page, `/api/cuentas-cobro/${id}/mp`, { token: `TEST-usuario-${uid}-recibidos-1`, pin: PIN_E2E })
  await post(page, '/api/cobros-recibidos/actualizar', {})
  await expect(page.getByTestId('contador-cobros-recibidos')).toBeVisible()
  await foto(page, 'caja-cobros-iluminado', 'Pie «Pagos que no pasaron por la caja» iluminado (borde azul, fondo info, N nuevos) al llegar un cobro')
  await expect(page.getByTestId('boton-cobros-recibidos')).toHaveCSS('background-color', 'rgb(255, 255, 255)', { timeout: 25_000 })
  await foto(page, 'caja-cobros-reposo', 'Mismo pie pasados 15 s: reposo blanco con la píldora «N nuevos»')
})
