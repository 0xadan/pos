// T-PC6-06 pantalla (RF-46, HU-15 @PC-6): capturas 1366×768 de los 11 estados dibujados en
// ../pos-rediseno/almacen/ (Auditoria*) para el comparador. La auditoría, sus filtros y el contador de precios se
// simulan con page.route (datos del dibujo). Quedan en ../pos-rediseno/T-PC6-06/app/<Nombre>.png (o POS_CAPTURAS_DIR).
import { existsSync, mkdirSync } from 'node:fs'
import { tmpdir } from 'node:os'
import { join, resolve } from 'node:path'
import { expect, test, type Page } from '@playwright/test'
import { ORIGEN, PIN_E2E, abrirEmparejada } from './ayudas'

test.describe.configure({ mode: 'serial' })
test.use({ actionTimeout: 15_000, viewport: { width: 1366, height: 768 }, locale: 'es-AR' })

const REDISENO = resolve(process.cwd(), '../../pos-rediseno')
const DIR = process.env.POS_CAPTURAS_DIR ?? (existsSync(REDISENO) ? join(REDISENO, 'T-PC6-06', 'app') : join(tmpdir(), 'auditoria-capturas'))
mkdirSync(DIR, { recursive: true })

async function foto(page: Page, nombre: string): Promise<void> {
  await page.mouse.move(0, 0)
  await page.evaluate(() => document.fonts.ready)
  await page.waitForTimeout(250)
  await page.screenshot({ path: join(DIR, `${nombre}.png`) })
}

const DEVOLUCION = {
  devolucion_id: 312, venta_id: 845, tipo: 'VENTA', total: false, monto_centavos: 120000, motivo: 'Vencido',
  tramos: [{ medio: 'EFECTIVO', monto_centavos: 120000, sin_nota_credito: true }],
}
let serie = 1000
const e = (cuando: string, accion: string, usuario: string, autorizante: string | null, detalle: object = { motivo: 'Vencido' }) => {
  const [dia, hora] = cuando.split(' ')
  return {
    id: serie--, fecha_hora: `2026-12-${dia}T${hora}:00-03:00`, accion, usuario: { id: 2, nombre: usuario },
    autorizante: autorizante ? { id: 1, nombre: autorizante } : null, dispositivo: { id: 1, nombre: 'Caja PC' },
    entidad: 'VENTA', entidad_id: 9, detalle,
  }
}
const HOY = [
  e('16 12:48', 'RETIRO_CAJA', 'Ana', null),
  e('16 11:32', 'DESCUENTO_MANUAL', 'Ana', 'Dueño'),
  e('16 10:05', 'DEVOLUCION_REGISTRADA', 'Ana', 'Dueño', DEVOLUCION),
  e('16 09:47', 'PRECIO_CAMBIADO', 'Dueño', null),
  e('16 09:12', 'TICKET_CANCELADO', 'Ana', null),
  e('16 08:40', 'ITEM_BORRADO', 'Ana', null),
  e('16 08:02', 'TURNO_ABIERTO', 'Ana', null),
]
const FILTRADAS = [
  e('16 10:05', 'DEVOLUCION_REGISTRADA', 'Ana', 'Dueño', DEVOLUCION),
  e('15 17:40', 'DEVOLUCION_REGISTRADA', 'Ana', 'Dueño', DEVOLUCION),
  e('14 11:15', 'DEVOLUCION_REGISTRADA', 'Ana', 'Dueño', DEVOLUCION),
]
const RANGO = [
  ...HOY.slice(0, 3),
  e('15 21:04', 'CIERRE_Z', 'Dueño', null),
  e('15 17:40', 'DEVOLUCION_REGISTRADA', 'Ana', 'Dueño', DEVOLUCION),
  e('15 13:10', 'COBRO_DIGITAL_MANUAL', 'Ana', 'Dueño'),
  e('15 08:03', 'TURNO_ABIERTO', 'Ana', null),
  e('14 21:10', 'CIERRE_Z', 'Dueño', null),
  e('14 20:30', 'RETIRO_CAJA', 'Marta', null),
]
const PAGINA = [
  ...RANGO,
  e('14 10:26', 'CAJON_ABIERTO', 'Marta', 'Dueño'),
  e('14 09:58', 'PRECIO_CAMBIADO', 'Dueño', null),
  e('14 09:31', 'ITEM_BORRADO', 'Marta', null),
  e('14 09:05', 'PAGO_PROVEEDOR', 'Dueño', null),
  e('14 08:20', 'TICKET_REIMPRESO', 'Marta', null),
  e('14 08:01', 'TURNO_ABIERTO', 'Marta', null),
]
const FILTROS = {
  acciones: [
    'TURNO_ABIERTO', 'CAJON_ABIERTO', 'CONFIGURACION_CAMBIADA', 'COSTO_CAMBIADO', 'PRECIO_CAMBIADO', 'CIERRE_X', 'CIERRE_Z', 'COBRO_DIGITAL_MANUAL',
    'DESCUENTO_MANUAL', 'DEVOLUCION_REGISTRADA', 'FIADO_SOBRE_LIMITE', 'INGRESO_CAJA', 'ITEM_BORRADO', 'PAGO_PROVEEDOR', 'PIN_RECHAZADO', 'RECARGO_MANUAL',
    'CIERRE_REIMPRESO', 'TICKET_REIMPRESO', 'RETIRO_CAJA', 'TICKET_CANCELADO', 'USUARIO_CREADO',
  ],
  usuarios: [
    { id: 2, nombre: 'Ana', rol: 'CAJERO', activo: true },
    { id: 1, nombre: 'Dueño', rol: 'DUENO', activo: true },
    { id: 3, nombre: 'Lucas', rol: 'CAJERO', activo: false },
    { id: 4, nombre: 'Marta', rol: 'CAJERO', activo: true },
  ],
}
const json = (body: object, status = 200) => ({ status, contentType: 'application/json', body: JSON.stringify(body) })

type Respuesta = (url: URL) => { entradas: object[]; siguiente?: number | null } | 400 | 500

async function abrir(page: Page, respuesta: Respuesta): Promise<void> {
  await page.route('**/api/productos/desactualizados*', (r) => r.fulfill(json({ dias: 30, actualizado_antes_de: '2026-11-18T12:00:00Z', total: 14, productos: [] })))
  await page.route('**/api/auditoria/filtros', (r) => r.fulfill(json(FILTROS)))
  await page.route('**/api/auditoria?*', (r) => {
    const c = respuesta(new URL(r.request().url()))
    if (c === 500) return r.fulfill(json({ error: { codigo: 'error_interno', mensaje: 'Algo falló. Probá de nuevo.' } }, 500))
    if (c === 400) return r.fulfill(json({ error: { codigo: 'rango_invalido', mensaje: 'La fecha desde no puede ser posterior a la fecha hasta.' } }, 400))
    return r.fulfill(json({ entradas: c.entradas, siguiente_antes_de: c.siguiente ?? null }))
  })
  await abrirEmparejada(page)
  await page.goto('/#/informes/control/auditoria')
  await expect(page.getByRole('heading', { name: 'Informes', exact: true })).toBeVisible()
  await expect(page.getByTestId('pestana-informes-auditoria')).toHaveAttribute('aria-selected', 'true')
  await expect(page.getByTestId('pestana-informes-precios')).toContainText('14')
}
const idDevolucion = HOY[2].id

test('Auditoria', async ({ page }) => {
  await abrir(page, () => ({ entradas: HOY }))
  await expect(page.getByTestId(`auditoria-fila-${idDevolucion}`)).toBeVisible()
  await foto(page, 'Auditoria')
})

test('AuditoriaDetalle', async ({ page }) => {
  await abrir(page, () => ({ entradas: HOY }))
  await page.getByTestId(`auditoria-detalle-boton-${idDevolucion}`).click()
  await expect(page.getByTestId(`auditoria-detalle-${idDevolucion}`)).toContainText('Vencido')
  await foto(page, 'AuditoriaDetalle')
})

test('AuditoriaFiltro', async ({ page }) => {
  await abrir(page, (u) => ({ entradas: u.searchParams.get('accion') && u.searchParams.get('usuario_id') ? FILTRADAS : HOY }))
  await page.getByTestId('auditoria-periodo').getByText('Esta semana').click()
  await page.getByTestId('auditoria-accion').click()
  await page.getByTestId('auditoria-accion-op-DEVOLUCION_REGISTRADA').click()
  await page.getByTestId('auditoria-usuario').click()
  await page.getByTestId('auditoria-usuario-op-2').click()
  await expect(page.getByTestId(`auditoria-fila-${FILTRADAS[2].id}`)).toBeVisible()
  await foto(page, 'AuditoriaFiltro')
})

test('AuditoriaFiltroAccion', async ({ page }) => {
  await abrir(page, () => ({ entradas: HOY }))
  await page.getByTestId('auditoria-accion').click()
  await expect(page.getByTestId('auditoria-accion-lista')).toBeVisible()
  await foto(page, 'AuditoriaFiltroAccion')
})

test('AuditoriaFiltroUsuario', async ({ page }) => {
  await abrir(page, () => ({ entradas: HOY }))
  await page.getByTestId('auditoria-usuario').click()
  await expect(page.getByTestId('auditoria-usuario-lista')).toContainText('De baja')
  await foto(page, 'AuditoriaFiltroUsuario')
})

async function otroRango(page: Page, desde: string, hasta: string): Promise<void> {
  await page.getByTestId('auditoria-otro-rango').click()
  await page.locator('#auditoria-desde').fill(desde)
  await page.locator('#auditoria-hasta').fill(hasta)
  await page.locator('#auditoria-hasta').blur()
}

// Como el dibujo: «Desde / Hasta» en el mismo renglón que las píldoras y los desplegables.
async function enUnRenglon(page: Page): Promise<void> {
  const yDesde = (await page.locator('#auditoria-desde').boundingBox())!.y
  expect(Math.abs(yDesde - (await page.getByTestId('auditoria-accion').boundingBox())!.y)).toBeLessThan(2)
}

test('AuditoriaOtroRango', async ({ page }) => {
  await abrir(page, (u) => ({ entradas: u.searchParams.get('desde') === '2026-12-01' ? RANGO : HOY }))
  await otroRango(page, '2026-12-01', '2026-12-16')
  await expect(page.getByTestId(`auditoria-fila-${RANGO[7].id}`)).toBeVisible()
  await enUnRenglon(page)
  await foto(page, 'AuditoriaOtroRango')
})

test('AuditoriaFechaError', async ({ page }) => {
  await abrir(page, (u) => ((u.searchParams.get('desde') ?? '') > (u.searchParams.get('hasta') ?? '') ? 400 : { entradas: RANGO }))
  await otroRango(page, '2026-12-16', '2026-12-01')
  await expect(page.getByTestId('auditoria-error')).toContainText('La fecha desde no puede ser posterior a la fecha hasta.')
  await enUnRenglon(page)
  await foto(page, 'AuditoriaFechaError')
})

test('AuditoriaVerMas', async ({ page }) => {
  await abrir(page, () => ({ entradas: PAGINA, siguiente: PAGINA[PAGINA.length - 1].id }))
  await page.getByTestId('auditoria-periodo').getByText('Esta semana').click()
  await page.getByTestId('auditoria-ver-mas').scrollIntoViewIfNeeded()
  await page.getByTestId('auditoria-tabla').evaluate((t) => t.scrollTo(0, t.scrollHeight))
  await foto(page, 'AuditoriaVerMas')
})

test('AuditoriaVacia', async ({ page }) => {
  await abrir(page, () => ({ entradas: [] }))
  await expect(page.getByTestId('auditoria-vacia')).toBeVisible()
  await foto(page, 'AuditoriaVacia')
})

test('AuditoriaError', async ({ page }) => {
  await abrir(page, () => 500)
  await expect(page.getByTestId('auditoria-reintentar')).toBeVisible()
  await foto(page, 'AuditoriaError')
})

// Gestión con un Cajero: sin «Control» en la barra (diseno.md, decisión 1). Va contra el backend (operador real).
test('AuditoriaCajero', async ({ page }) => {
  const con = (data: object) => ({ headers: { Origin: ORIGEN }, data })
  await abrirEmparejada(page)
  let r = await page.request.post('/api/usuarios', con({ nombre: 'Ana', pin_cajero: '4321', pin: PIN_E2E }))
  if (r.status() !== 201) r = await page.request.post('/api/usuarios', con({ nombre: `Ana${Math.random().toString(36).slice(2, 8).replace(/[0-9]/g, 'x')}`, pin_cajero: '4321', pin: PIN_E2E }))
  expect(r.status(), await r.text()).toBe(201)
  const { usuario } = (await r.json()) as { usuario: { id: number } }
  try {
    const op = await page.request.post('/api/operador', con({ usuario_id: usuario.id, pin: '4321' }))
    expect(op.status(), await op.text()).toBe(200)
    await page.goto('/#/productos')
    await page.reload()
    await expect(page.getByRole('heading', { name: 'Productos', exact: true })).toBeVisible()
    await expect(page.getByTestId('barra-gestion').getByText('Ana')).toBeVisible()
    await expect(page.getByRole('link', { name: 'Control', exact: true })).toHaveCount(0)
    await foto(page, 'AuditoriaCajero')
  } finally {
    const lista = (await (await page.request.get('/api/usuarios')).json()) as { usuarios: Array<{ id: number; rol: string }> }
    const dueno = lista.usuarios.find((u) => u.rol === 'DUENO')!
    await page.request.post('/api/operador', con({ usuario_id: dueno.id, pin: PIN_E2E }))
    await page.request.post('/api/operador/salir', con({}))
    await page.request.post(`/api/usuarios/${usuario.id}/baja`, con({ pin: PIN_E2E }))
  }
})
