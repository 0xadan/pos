// RNF-04 RN-21 RN-15 CP-44 @PC-6 T-PC6-14 tanda 1: «Frase del backup» en Configuración → Backup (solo el Dueño).
// Dibujos: FraseSinCargar, FraseCargada, FraseCargar*, FraseCambiar, FrasePin, FrasePinCambiar (../pos-rediseno/bocetos/T-PC6-14).
// La API de la frase se simula con page.route (con estado) para no dejarle una frase cargada al backend compartido ni
// errarle el PIN al Dueño real; el contrato lo prueba Go (backups/adaptadores/http/frase_test.go). Todo con mouse (ADR 0028).
// Capturas: CAPTURAS_FRASE=<carpeta> guarda los estados a 1366×768 con el nombre de su dibujo.
import { expect, test, type Locator, type Page, type Route } from '@playwright/test'
import type { EstadoFraseJSON } from '../src/lib/backupsApi'
import { ORIGEN, PIN_E2E, abrirEmparejada, confirmarPinGestion, contarTonosError, duenoSinVerificar, escanearConLector, irAConfiguracion, tonosError, ventanaPin } from './ayudas'
import { bajarCajeros } from './ayudas'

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

async function llenar(m: Locator, frase: string, repetida = frase, pin = PIN_E2E): Promise<void> {
  await m.getByLabel(/^Contraseña( nueva)?$/).fill(frase)
  await m.getByLabel('Repetila', { exact: true }).fill(repetida)
  await m.getByLabel('PIN del Dueño', { exact: true }).fill(pin)
}

async function captura(page: Page, nombre: string): Promise<void> {
  if (CAPTURAS !== '') await page.screenshot({ path: `${CAPTURAS}/${nombre}.png` })
}

test('frase: @PC-6 RNF-04 sin cargar muestra el aviso, carga con PIN y queda «Cargada»', async ({ page }) => {
  const s = await simular(page, false)
  await abrirBackup(page)
  await expect(page.getByTestId('frase-aviso')).toContainText('Sin ella no se arma ninguna.')
  // Sin contraseña hay un solo cartel, arriba (propuesta 0160, punto 4).
  await expect(tarjeta(page)).toHaveCount(0)
  await expect(page.getByTestId('frase-aviso')).toContainText('Falta la contraseña de las copias.')
  await captura(page, 'FraseSinCargar')

  await page.getByTestId('cargar-contrasena').click()
  const m = modal(page, 'Contraseña de las copias')
  await expect(m).toBeVisible()
  await expect(m.getByTestId('frase-nota')).toContainText('Anotala en papel y guardala fuera de esta PC: no se puede recuperar.')
  await expect(m.getByTestId('frase-nota-anterior')).toHaveCount(0)
  await expect(m.getByLabel('Contraseña', { exact: true })).toHaveAttribute('type', 'password')
  await captura(page, 'FraseCargarVacia')
  await llenar(m, FRASE)
  await captura(page, 'FrasePin')
  await m.getByRole('button', { name: 'Guardar · PIN', exact: true }).click()
  await expect(m).toHaveCount(0)
  expect(s.pedidos).toEqual([{ pin: PIN_E2E, frase: FRASE, confirmacion: FRASE }])

  await expect(page.getByTestId('backup-frase-estado')).toContainText('La contraseña de las copias está cargada.')
  await expect(page.getByTestId('backup-frase-fecha')).toContainText('Se cargó el 15/12/2026.')
  await expect(page.getByTestId('frase-aviso')).toHaveCount(0)
  await expect(tarjeta(page).getByRole('button', { name: 'Cambiar la contraseña', exact: true })).toBeVisible()
  await captura(page, 'FraseCargada')
  // Nada de la frase ni del PIN queda en la pantalla ni en el navegador.
  expect(await page.locator('body').innerText()).not.toContain(FRASE)
  const guardado = await page.evaluate(() => JSON.stringify([{ ...localStorage }, { ...sessionStorage }]))
  expect(guardado).not.toContain(FRASE)
  expect(guardado).not.toContain(PIN_E2E)
})

test('frase: @PC-6 RNF-04 cambiar la frase pide el PIN y manda la nueva', async ({ page }) => {
  const s = await simular(page, true)
  await abrirBackup(page)
  await expect(page.getByTestId('backup-frase-estado')).toContainText('La contraseña de las copias está cargada.')
  await expect(page.getByTestId('backup-frase-fecha')).toContainText('Se cargó el 15/12/2026.')
  await expect(page.getByTestId('frase-aviso')).toHaveCount(0)
  await tarjeta(page).getByRole('button', { name: 'Cambiar la contraseña', exact: true }).click()
  const m = modal(page, 'Contraseña de las copias')
  await expect(m.getByTestId('frase-nota')).toBeVisible()
  await expect(m.getByTestId('frase-nota-anterior')).toBeVisible()
  await expect(m.getByLabel('Contraseña nueva', { exact: true })).toBeVisible()
  await llenar(m, 'otra frase 2027')
  await captura(page, 'FraseCambiar')
  await m.getByRole('button', { name: 'Guardar · PIN', exact: true }).click()
  await expect(m).toHaveCount(0)
  expect(s.pedidos).toEqual([{ pin: PIN_E2E, frase: 'otra frase 2027', confirmacion: 'otra frase 2027' }])
})

test('frase: @PC-6 RNF-04 vacía y distintas se dicen bajo el campo y no abren el PIN', async ({ page }) => {
  const s = await simular(page, false)
  await abrirBackup(page)
  await page.getByTestId('cargar-contrasena').click()
  const m = modal(page, 'Contraseña de las copias')
  await m.getByRole('button', { name: 'Guardar · PIN', exact: true }).click()
  await expect(m.getByLabel('Contraseña', { exact: true })).toHaveAttribute('aria-invalid', 'true')
  await expect(m.getByRole('alert')).toContainText('Escribí la contraseña.')
  await captura(page, 'FraseCargarVaciaError')
  await llenar(m, FRASE, 'caballo verde come pastos 1987')
  await m.getByRole('button', { name: 'Guardar · PIN', exact: true }).click()
  await expect(m.getByLabel('Repetila', { exact: true })).toHaveAttribute('aria-invalid', 'true')
  await expect(m.getByRole('alert')).toContainText('Las dos contraseñas no coinciden.')
  await captura(page, 'FraseCargarDistintas')
  await expect(ventanaPin(page)).toHaveCount(0)
  expect(s.pedidos).toHaveLength(0)
})

test('frase: @PC-6 RNF-04 frase inválida (400): texto corto bajo Frase y el modal sigue abierto', async ({ page }) => {
  const s = await simular(page, false)
  await abrirBackup(page)
  await page.getByTestId('cargar-contrasena').click()
  const m = modal(page, 'Contraseña de las copias')
  await llenar(m, ' con espacio ')
  s.proxima = { status: 400, codigo: 'frase_invalida', mensaje: 'La frase no puede empezar ni terminar con espacios, llevar saltos de línea o tabulaciones, ni pasar los 200 caracteres.' }
  await m.getByRole('button', { name: 'Guardar · PIN', exact: true }).click()
  await expect(m).toBeVisible()
  await expect(m.getByRole('alert')).toContainText('Sin espacios al principio o al final y hasta 200 caracteres.')
  await expect(m.getByLabel('Contraseña', { exact: true })).toHaveAttribute('aria-invalid', 'true')
  await captura(page, 'FraseCargarInvalida')
  expect(s.estado.cargada).toBe(false)
})

test('frase: @PC-6 RN-21 PIN incorrecto o bloqueado: la ventana queda con el error y no se carga nada', async ({ page }) => {
  const s = await simular(page, false)
  await abrirBackup(page)
  await page.getByTestId('cargar-contrasena').click()
  const m = modal(page, 'Contraseña de las copias')
  await llenar(m, FRASE, FRASE, '0000')
  s.proxima = { status: 403, codigo: 'pin_incorrecto', mensaje: 'PIN incorrecto.' }
  await m.getByRole('button', { name: 'Guardar · PIN', exact: true }).click()
  await expect(m.getByRole('alert')).toContainText('PIN incorrecto')
  expect(s.estado.cargada).toBe(false)
  // La contraseña queda escrita para reintentar.
  await expect(m.getByLabel('Contraseña', { exact: true })).toHaveValue(FRASE)
  // Cerrar sin guardar la descarta: al abrir de nuevo está vacía.
  await m.getByTestId('ventana-cerrar').click()
  await expect(m).toHaveCount(0)
  await expect(page.getByTestId('frase-aviso')).toContainText('Falta la contraseña de las copias.')
  await page.getByTestId('cargar-contrasena').click()
  await expect(modal(page, 'Contraseña de las copias').getByLabel('Contraseña', { exact: true })).toHaveValue('')
})

test('frase: @PC-6 RN-15 el lector se ignora con sonido de error en la ventana y en su PIN', async ({ page }) => {
  await contarTonosError(page)
  const s = await simular(page, false)
  await abrirBackup(page)
  await page.getByTestId('cargar-contrasena').click()
  const m = modal(page, 'Contraseña de las copias')
  const campo = m.getByLabel('Contraseña', { exact: true })
  await campo.focus()
  const antes = await tonosError(page)
  await escanearConLector(page, '7790895000997')
  await expect(campo).toHaveValue('')
  await expect.poll(() => tonosError(page)).toBeGreaterThan(antes)
  await expect(m).toBeVisible()
  await expect(m.getByRole('alert')).toContainText('Cerrá esta ventana antes de escanear.')
  expect(s.pedidos).toHaveLength(0)

  const v = m.getByLabel('PIN del Dueño', { exact: true })
  await v.focus()
  const antesPin = await tonosError(page)
  await escanearConLector(page, '7790895000997')
  await expect.poll(() => tonosError(page)).toBeGreaterThan(antesPin)
  await expect(v).toHaveValue('')
  expect(s.pedidos).toHaveLength(0)
  expect(s.estado.cargada).toBe(false)
})

test('frase: @PC-6 RNF-04 si no carga el estado, avisa y reintenta', async ({ page }) => {
  const s = await simular(page, false)
  s.estadoGet = 500
  await abrirBackup(page)
  await expect(page.getByTestId('frase-no-carga')).toContainText('No se pudieron cargar las copias.')
  await expect(tarjeta(page)).toHaveCount(0)
  await expect(page.getByTestId('frase-aviso')).toHaveCount(0)
  s.estadoGet = 200
  await page.getByTestId('frase-no-carga').getByRole('button', { name: 'Reintentar', exact: true }).click()
  await expect(page.getByTestId('frase-aviso')).toContainText('Falta la contraseña de las copias.')
})

// RN-21: el Cajero no ve la tarjeta ni pide la frase (la API le da 403).
test('frase: @PC-6 RN-21 el Cajero no ve «Frase del backup»', async ({ page }) => {
  const con = (data: object) => ({ headers: { Origin: ORIGEN }, data })
  await abrirEmparejada(page)
  const nombre = `Cajero${Math.random().toString(36).slice(2, 10).replace(/\d/g, 'x')}`
  await bajarCajeros(page)
  const alta = await page.request.post('/api/usuarios', con({ nombre, pin_cajero: '4321', pin: PIN_E2E }))
  expect(alta.status(), await alta.text()).toBe(201)
  const { usuario } = (await alta.json()) as { usuario: { id: number } }
  const dueno = ((await (await page.request.get('/api/usuarios')).json()) as { usuarios: Array<{ id: number; rol: string }> }).usuarios.find((u) => u.rol === 'DUENO')!
  const pedidos: string[] = []
  try {
    expect((await page.request.post('/api/operador', con({ usuario_id: usuario.id, pin: '4321' }))).status()).toBe(200)
    await page.reload()
    page.on('request', (r) => pedidos.push(new URL(r.url()).pathname))
    // El menú del Cajero no tiene «Configuración» (C-Venta): se entra por la dirección, que es lo que hay que cubrir.
    await page.goto('/#/configuracion/backup')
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

// U-082 (auditoría 2026-12-26): sin contraseña, «Hacer una copia ahora» abre «Cargar contraseña». La copia se simula:
// no se toca la frase del backend compartido.
test('frase: @PC-6 RNF-04 «Hacer una copia ahora» sin contraseña abre la ventana para cargarla', async ({ page }) => {
  await simular(page, false)
  await page.route('**/api/backups', async (route: Route) => {
    if (route.request().method() !== 'POST') return route.fallback()
    return route.fulfill({ status: 409, json: { error: { codigo: 'falta_frase', mensaje: 'Primero cargá la contraseña de las copias en Configuración, Copias de seguridad.' } } })
  })
  await abrirBackup(page)
  await duenoSinVerificar(page)
  await page.reload()
  await irAConfiguracion(page, 'backup')
  await expect(page.getByTestId('frase-aviso')).toBeVisible()
  await page.getByTestId('backup-ahora').click()
  await confirmarPinGestion(page)
  await expect(modal(page, 'Contraseña de las copias')).toBeVisible()
  await expect(page.getByTestId('backup-aviso')).toHaveCount(0)
})
