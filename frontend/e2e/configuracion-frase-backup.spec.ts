// RNF-04 RN-21 RN-15 CP-44 @PC-6 T-PC6-14 tanda 1: «Frase del backup» en Configuración → Backup (solo el Dueño).
// Dibujos: FraseSinCargar, FraseCargada, FraseCargar*, FraseCambiar, FrasePin, FrasePinCambiar (../pos-rediseno/bocetos/T-PC6-14).
// La API de la frase se simula con page.route (con estado) para no dejarle una frase cargada al backend compartido ni
// errarle el PIN al Dueño real; el contrato lo prueba Go (backups/adaptadores/http/frase_test.go). Todo con mouse (ADR 0028).
// Capturas: CAPTURAS_FRASE=<carpeta> guarda los estados a 1366×768 con el nombre de su dibujo.
import { expect, test, type Locator, type Page, type Route } from '@playwright/test'
import type { EstadoFraseJSON } from '../src/lib/backupsApi'
import { ORIGEN, PIN_E2E, abrirEmparejada, contarTonosError, escanearConLector, irAConfiguracion, tonosError, ventanaPin } from './ayudas'

test.describe.configure({ mode: 'serial' })
test.use({ viewport: { width: 1366, height: 768 }, actionTimeout: 15_000 })

const CAPTURAS = process.env.CAPTURAS_FRASE ?? ''
const FRASE = 'caballo verde come pasto 1987'
const CARGADA_EN = '2026-12-15T12:00:00Z'

interface Pedido {
  pin: string
  frase: string
  confirmacion: string
}
interface Simulada {
  estado: EstadoFraseJSON
  pedidos: Pedido[]
  /** Respuesta del próximo POST (por defecto 204 y queda cargada). */
  proxima: { status: number; codigo: string; mensaje: string } | null
  estadoGet: number
}

/** GET y POST de /api/backups/frase simulados, con estado. */
async function simular(page: Page, cargada: boolean): Promise<Simulada> {
  const s: Simulada = { estado: { cargada, cargada_en: cargada ? CARGADA_EN : null }, pedidos: [], proxima: null, estadoGet: 200 }
  await page.route('**/api/backups/frase', async (route: Route) => {
    const r = route.request()
    if (r.method() === 'GET') {
      if (s.estadoGet !== 200) return route.fulfill({ status: s.estadoGet, json: { error: { codigo: 'interno', mensaje: 'Algo falló.' } } })
      return route.fulfill({ status: 200, json: s.estado })
    }
    s.pedidos.push(r.postDataJSON() as Pedido)
    if (s.proxima !== null) {
      const { status, codigo, mensaje } = s.proxima
      s.proxima = null
      return route.fulfill({ status, json: { error: { codigo, mensaje } } })
    }
    s.estado = { cargada: true, cargada_en: CARGADA_EN }
    return route.fulfill({ status: 204 })
  })
  return s
}

const seccion = (page: Page): Locator => page.getByRole('region', { name: 'Copias de seguridad', exact: true })
const tarjeta = (page: Page): Locator => page.getByTestId('backup-frase')
const modal = (page: Page, titulo: string): Locator => page.getByRole('dialog', { name: titulo, exact: true })

async function abrirBackup(page: Page): Promise<void> {
  await abrirEmparejada(page)
  await irAConfiguracion(page, 'backup')
  await expect(seccion(page)).toBeVisible()
}

async function pinConMouse(page: Page, pin: string): Promise<Locator> {
  const v = ventanaPin(page)
  await expect(v).toBeVisible()
  for (const d of pin) await v.getByTestId('ventana-pin-teclado').locator(`[data-tecla="${d}"]`).click()
  await v.getByRole('button', { name: 'Aceptar', exact: true }).click()
  return v
}

async function llenar(m: Locator, frase: string, repetida = frase): Promise<void> {
  await m.getByLabel(/^Contraseña( nueva)?$/).fill(frase)
  await m.getByLabel('Repetila', { exact: true }).fill(repetida)
}

async function captura(page: Page, nombre: string): Promise<void> {
  if (CAPTURAS !== '') await page.screenshot({ path: `${CAPTURAS}/${nombre}.png` })
}

test('frase: @PC-6 RNF-04 sin cargar muestra el aviso, carga con PIN y queda «Cargada»', async ({ page }) => {
  const s = await simular(page, false)
  await abrirBackup(page)
  await expect(page.getByTestId('frase-aviso')).toContainText('Al cerrar el turno no se guarda ninguna copia.')
  await expect(tarjeta(page)).toContainText('Contraseña de las copias')
  await expect(page.getByTestId('backup-frase-estado')).toHaveText('✕ Sin cargar')
  await captura(page, 'FraseSinCargar')

  await tarjeta(page).getByRole('button', { name: 'Cargar contraseña', exact: true }).click()
  const m = modal(page, 'Cargar contraseña')
  await expect(m).toBeVisible()
  await expect(m.getByTestId('frase-nota')).toHaveText('Anotala fuera de la computadora. Sin ella no se puede recuperar una copia.')
  await expect(m.getByTestId('frase-nota-anterior')).toHaveCount(0)
  await expect(m.getByLabel('Contraseña', { exact: true })).toHaveAttribute('type', 'password')
  await captura(page, 'FraseCargarVacia')
  await llenar(m, FRASE)
  // «Ver la frase» muestra los dos campos a la vez.
  await m.getByLabel('Ver la contraseña').check()
  await expect(m.getByLabel('Contraseña', { exact: true })).toHaveAttribute('type', 'text')
  await expect(m.getByLabel('Repetila', { exact: true })).toHaveAttribute('type', 'text')
  await m.getByRole('button', { name: 'Cargar contraseña · PIN', exact: true }).click()

  // El PIN se pide siempre; la frase no se manda hasta tenerlo.
  expect(s.pedidos).toHaveLength(0)
  const v = ventanaPin(page)
  await expect(v).toBeVisible()
  await expect(v).toContainText('Cargar la contraseña de las copias')
  await captura(page, 'FrasePin')
  await pinConMouse(page, PIN_E2E)
  await expect(m).toHaveCount(0)
  expect(s.pedidos).toEqual([{ pin: PIN_E2E, frase: FRASE, confirmacion: FRASE }])

  await expect(page.getByTestId('backup-frase-estado')).toHaveText('✓ Cargada')
  await expect(page.getByTestId('backup-frase-fecha')).toHaveText('Sin ella no se puede recuperar una copia. Cargada el 15/12/2026.')
  await expect(page.getByTestId('frase-aviso')).toHaveCount(0)
  await expect(tarjeta(page).getByRole('button', { name: 'Cambiar', exact: true })).toBeVisible()
  await captura(page, 'FraseCargada')
  // Nada de la frase ni del PIN queda en la pantalla ni en el navegador.
  expect(await page.locator('body').innerText()).not.toContain(FRASE)
  const guardado = await page.evaluate(() => JSON.stringify([{ ...localStorage }, { ...sessionStorage }]))
  expect(guardado).not.toContain(FRASE)
  expect(guardado).not.toContain(PIN_E2E)
})

test('frase: @PC-6 RNF-04 cambiar la frase avisa de la anterior, pide el PIN y manda la nueva', async ({ page }) => {
  const s = await simular(page, true)
  await abrirBackup(page)
  await expect(page.getByTestId('backup-frase-estado')).toHaveText('✓ Cargada')
  await expect(page.getByTestId('backup-frase-fecha')).toHaveText('Sin ella no se puede recuperar una copia. Cargada el 15/12/2026.')
  await expect(page.getByTestId('frase-aviso')).toHaveCount(0)
  await tarjeta(page).getByRole('button', { name: 'Cambiar', exact: true }).click()
  const m = modal(page, 'Cambiar contraseña')
  await expect(m.getByTestId('frase-nota-anterior')).toContainText('Las copias de antes se abren con la contraseña anterior.')
  await expect(m.getByTestId('frase-nota')).toBeVisible()
  await expect(m.getByLabel('Contraseña nueva', { exact: true })).toBeVisible()
  await llenar(m, 'otra frase 2027')
  await captura(page, 'FraseCambiar')
  await m.getByRole('button', { name: 'Cambiar contraseña · PIN', exact: true }).click()
  await expect(ventanaPin(page)).toContainText('Cambiar la contraseña de las copias')
  await captura(page, 'FrasePinCambiar')
  await pinConMouse(page, PIN_E2E)
  await expect(m).toHaveCount(0)
  expect(s.pedidos).toEqual([{ pin: PIN_E2E, frase: 'otra frase 2027', confirmacion: 'otra frase 2027' }])
})

test('frase: @PC-6 RNF-04 vacía y distintas se dicen bajo el campo y no abren el PIN', async ({ page }) => {
  const s = await simular(page, false)
  await abrirBackup(page)
  await tarjeta(page).getByRole('button', { name: 'Cargar contraseña', exact: true }).click()
  const m = modal(page, 'Cargar contraseña')
  await m.getByRole('button', { name: 'Cargar contraseña · PIN', exact: true }).click()
  await expect(m.getByLabel('Contraseña', { exact: true })).toHaveAttribute('aria-invalid', 'true')
  await expect(m.getByRole('alert')).toHaveText('✕ Escribí la contraseña.')
  await captura(page, 'FraseCargarVaciaError')
  await llenar(m, FRASE, 'caballo verde come pastos 1987')
  await m.getByLabel('Ver la contraseña').check()
  await m.getByRole('button', { name: 'Cargar contraseña · PIN', exact: true }).click()
  await expect(m.getByLabel('Repetila', { exact: true })).toHaveAttribute('aria-invalid', 'true')
  await expect(m.getByRole('alert')).toHaveText('✕ Las dos contraseñas no coinciden.')
  await captura(page, 'FraseCargarDistintas')
  await expect(ventanaPin(page)).toHaveCount(0)
  expect(s.pedidos).toHaveLength(0)
})

test('frase: @PC-6 RNF-04 frase inválida (400): texto corto bajo Frase y el modal sigue abierto', async ({ page }) => {
  const s = await simular(page, false)
  await abrirBackup(page)
  await tarjeta(page).getByRole('button', { name: 'Cargar contraseña', exact: true }).click()
  const m = modal(page, 'Cargar contraseña')
  await llenar(m, ' con espacio ')
  await m.getByRole('button', { name: 'Cargar contraseña · PIN', exact: true }).click()
  s.proxima = { status: 400, codigo: 'frase_invalida', mensaje: 'La frase no puede empezar ni terminar con espacios, llevar saltos de línea o tabulaciones, ni pasar los 200 caracteres.' }
  await pinConMouse(page, PIN_E2E)
  await expect(ventanaPin(page)).toHaveCount(0)
  await expect(m).toBeVisible()
  await expect(m.getByRole('alert')).toHaveText('✕ Sin espacios al principio o al final y hasta 200 caracteres.')
  await expect(m.getByLabel('Contraseña', { exact: true })).toHaveAttribute('aria-invalid', 'true')
  await captura(page, 'FraseCargarInvalida')
  expect(s.estado.cargada).toBe(false)
})

test('frase: @PC-6 RN-21 PIN incorrecto o bloqueado: la ventanita queda con el error y no se carga nada', async ({ page }) => {
  const s = await simular(page, false)
  await abrirBackup(page)
  await tarjeta(page).getByRole('button', { name: 'Cargar contraseña', exact: true }).click()
  const m = modal(page, 'Cargar contraseña')
  await llenar(m, FRASE)
  await m.getByRole('button', { name: 'Cargar contraseña · PIN', exact: true }).click()
  s.proxima = { status: 403, codigo: 'pin_incorrecto', mensaje: 'PIN incorrecto.' }
  const v = await pinConMouse(page, '0000')
  await expect(v.getByRole('alert')).toContainText('PIN incorrecto')
  await expect(v).toBeVisible()
  expect(s.estado.cargada).toBe(false)
  // Cancelar el PIN vuelve al modal con la frase todavía escrita.
  await v.getByTestId('ventana-pin-cerrar').click()
  await expect(ventanaPin(page)).toHaveCount(0)
  await expect(m).toBeVisible()
  await expect(m.getByLabel('Contraseña', { exact: true })).toHaveValue(FRASE)
  // Cerrar sin guardar descarta la frase: al abrir de nuevo está vacío.
  await m.getByTestId('marco-modal-cerrar').click()
  await expect(m).toHaveCount(0)
  await expect(page.getByTestId('backup-frase-estado')).toHaveText('✕ Sin cargar')
  await tarjeta(page).getByRole('button', { name: 'Cargar contraseña', exact: true }).click()
  await expect(modal(page, 'Cargar contraseña').getByLabel('Contraseña', { exact: true })).toHaveValue('')
})

test('frase: @PC-6 RN-15 el lector se ignora con sonido de error en el modal y en el PIN', async ({ page }) => {
  await contarTonosError(page)
  const s = await simular(page, false)
  await abrirBackup(page)
  await tarjeta(page).getByRole('button', { name: 'Cargar contraseña', exact: true }).click()
  const m = modal(page, 'Cargar contraseña')
  const campo = m.getByLabel('Contraseña', { exact: true })
  await campo.focus()
  const antes = await tonosError(page)
  await escanearConLector(page, '7790895000997')
  await expect(campo).toHaveValue('')
  await expect.poll(() => tonosError(page)).toBeGreaterThan(antes)
  await expect(m).toBeVisible()
  await expect(m.getByRole('alert')).toContainText('Cerrá esta ventana antes de escanear.')
  expect(s.pedidos).toHaveLength(0)

  await llenar(m, FRASE)
  await m.getByRole('button', { name: 'Cargar contraseña · PIN', exact: true }).click()
  const v = ventanaPin(page)
  await expect(v).toBeVisible()
  const antesPin = await tonosError(page)
  await escanearConLector(page, '7790895000997')
  await expect.poll(() => tonosError(page)).toBeGreaterThan(antesPin)
  await expect(v).toBeVisible()
  expect(s.pedidos).toHaveLength(0)
  expect(s.estado.cargada).toBe(false)
})

test('frase: @PC-6 RNF-04 si no carga el estado, avisa y reintenta', async ({ page }) => {
  const s = await simular(page, false)
  s.estadoGet = 500
  await abrirBackup(page)
  await expect(page.getByTestId('frase-no-carga')).toContainText('No se pudo cargar el backup.')
  await expect(tarjeta(page)).toHaveCount(0)
  await expect(page.getByTestId('frase-aviso')).toHaveCount(0)
  s.estadoGet = 200
  await page.getByTestId('frase-no-carga').getByRole('button', { name: 'Reintentar', exact: true }).click()
  await expect(page.getByTestId('backup-frase-estado')).toHaveText('✕ Sin cargar')
})

// RN-21: el Cajero no ve la tarjeta ni pide la frase (la API le da 403).
test('frase: @PC-6 RN-21 el Cajero no ve «Frase del backup»', async ({ page }) => {
  const con = (data: object) => ({ headers: { Origin: ORIGEN }, data })
  await abrirEmparejada(page)
  const nombre = `Cajero${Math.random().toString(36).slice(2, 10).replace(/\d/g, 'x')}`
  const alta = await page.request.post('/api/usuarios', con({ nombre, pin_cajero: '4321', pin: PIN_E2E }))
  expect(alta.status(), await alta.text()).toBe(201)
  const { usuario } = (await alta.json()) as { usuario: { id: number } }
  const dueno = ((await (await page.request.get('/api/usuarios')).json()) as { usuarios: Array<{ id: number; rol: string }> }).usuarios.find((u) => u.rol === 'DUENO')!
  const pedidos: string[] = []
  try {
    expect((await page.request.post('/api/operador', con({ usuario_id: usuario.id, pin: '4321' }))).status()).toBe(200)
    await page.reload()
    page.on('request', (r) => pedidos.push(new URL(r.url()).pathname))
    await irAConfiguracion(page, 'backup')
    await expect(seccion(page)).toBeVisible()
    await expect(page.getByTestId('backup-frase')).toHaveCount(0)
    await expect(page.getByTestId('frase-aviso')).toHaveCount(0)
    await expect(seccion(page)).not.toContainText('Contraseña de las copias')
    expect(pedidos).not.toContain('/api/backups/frase')
  } finally {
    await page.request.post('/api/operador', con({ usuario_id: dueno.id, pin: PIN_E2E }))
    await page.request.post('/api/operador/salir', con({}))
    await page.request.post(`/api/usuarios/${usuario.id}/baja`, con({ pin: PIN_E2E }))
  }
})
