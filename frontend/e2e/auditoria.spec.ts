// T-PC6-06 pantalla. RF-46, HU-15 @PC-6 (mitad «veo la anulación en el tablero de auditoría»), RN-21: la pestaña
// «Auditoría» de Control. La devolución de Ana con autorizante «Dueño» se simula con page.route (el backend de e2e
// no tiene reloj ni una venta lista); el vacío, el 403 del Cajero y una acción real del Dueño van contra el backend.
import { expect, test, type Page } from '@playwright/test'
import { ORIGEN, PIN_E2E, abrirEmparejada } from './ayudas'
import { bajarCajeros } from './ayudas'

test.describe.configure({ mode: 'serial' })
test.use({ actionTimeout: 15_000, viewport: { width: 1366, height: 768 }, locale: 'es-AR' })

const con = (data: object) => ({ headers: { Origin: ORIGEN }, data })
const PIN_CAJERO = '4321'

const entrada = (id: number, accion: string, usuario: string, autorizante: string | null, detalle: object) => ({
  id, fecha_hora: '2026-12-16T10:05:00-03:00', accion, usuario: { id: 2, nombre: usuario },
  autorizante: autorizante ? { id: 1, nombre: autorizante } : null, dispositivo: { id: 1, nombre: 'Caja PC' },
  entidad: 'VENTA', entidad_id: 9, detalle,
})

async function simular(page: Page, entradas: object[]): Promise<void> {
  await page.route('**/api/auditoria?*', (r) =>
    r.fulfill({ status: 200, contentType: 'application/json', body: JSON.stringify({ entradas, siguiente_antes_de: null }) }),
  )
}

async function abrirAuditoria(page: Page): Promise<void> {
  await abrirEmparejada(page)
  await page.goto('/#/informes/control/auditoria')
  await expect(page.getByRole('heading', { name: 'Informes', exact: true })).toBeVisible()
  await expect(page.getByTestId('pestana-informes-auditoria')).toHaveAttribute('aria-current', 'page')
  // Arranca en «Solo con PIN» (lámina I-Auditoria): estas pruebas miran todo.
  await page.getByTestId('auditoria-pin').selectOption('todos')
}

test('HU-15: la devolución de Ana autorizada por el Dueño sale en el tablero y su detalle se despliega', async ({ page }) => {
  await simular(page, [entrada(5, 'DEVOLUCION_REGISTRADA', 'Ana', 'Dueño', { motivo: 'Vencido', monto_centavos: 120000 })])
  await abrirAuditoria(page)
  const fila = page.getByTestId('auditoria-fila-5')
  await expect(fila).toContainText('Devolución')
  await expect(fila).toContainText('Ana')
  await expect(fila).toContainText('Dueño')
  await expect(fila).toContainText('Caja PC')
  await page.getByTestId('auditoria-detalle-boton-5').click()
  const det = page.getByTestId('auditoria-detalle-5')
  await expect(det).toContainText('Motivo')
  await expect(det).toContainText('Vencido')
  await expect(det).toContainText('$1.200')
})

test('sin acciones en el período: «No hay acciones en ese período.»', async ({ page }) => {
  await simular(page, [])
  await abrirAuditoria(page)
  await expect(page.getByTestId('auditoria-vacia')).toContainText('No hay acciones en ese período.')
})

test('si no carga, avisa y «Reintentar» vuelve a pedir', async ({ page }) => {
  let falla = true
  await page.route('**/api/auditoria?*', (r) =>
    falla
      ? r.fulfill({ status: 500, contentType: 'application/json', body: '{"error":{"codigo":"error_interno","mensaje":"Algo falló. Probá de nuevo."}}' })
      : r.fulfill({ status: 200, contentType: 'application/json', body: JSON.stringify({ entradas: [], siguiente_antes_de: null }) }),
  )
  await abrirAuditoria(page)
  await expect(page.getByTestId('auditoria-error')).toBeVisible()
  falla = false
  await page.getByTestId('auditoria-reintentar').click()
  await expect(page.getByTestId('auditoria-vacia')).toBeVisible()
})

test('RN-21: el Cajero recibe 403 en la auditoría', async ({ page }) => {
  await abrirEmparejada(page)
  const nombre = `Cajero${Math.random().toString(36).slice(2, 10).replace(/[0-9]/g, 'x')}`
  await bajarCajeros(page)
  const r = await page.request.post('/api/usuarios', con({ nombre, pin_cajero: PIN_CAJERO, pin: PIN_E2E }))
  expect(r.status(), await r.text()).toBe(201)
  const { usuario } = (await r.json()) as { usuario: { id: number } }
  try {
    const op = await page.request.post('/api/operador', con({ usuario_id: usuario.id, pin: PIN_CAJERO }))
    expect(op.status(), await op.text()).toBe(200)
    const a = await page.request.get('/api/auditoria?desde=2026-01-01&hasta=2026-12-31')
    expect(a.status()).toBe(403)
  } finally {
    const lista = (await (await page.request.get('/api/usuarios')).json()) as { usuarios: Array<{ id: number; rol: string }> }
    const dueno = lista.usuarios.find((u) => u.rol === 'DUENO')!
    await page.request.post('/api/operador', con({ usuario_id: dueno.id, pin: PIN_E2E }))
    await page.request.post('/api/operador/salir', con({}))
    await page.request.post(`/api/usuarios/${usuario.id}/baja`, con({ pin: PIN_E2E }))
  }
})

test('contra el backend real: el Dueño abre Auditoría y ve la tabla de la semana (con la baja del Cajero)', async ({ page }) => {
  await abrirAuditoria(page)
  await expect(page.getByTestId('auditoria-tabla')).toBeVisible()
})
