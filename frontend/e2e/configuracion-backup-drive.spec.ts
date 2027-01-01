// RF-25 RN-07 CP-19 @PC-4 HU-06 "Backup del Cierre Z en Drive" — T-PC4-03 parte (b): sección «Backup» de Configuración.
// Plan: docs/tareas/T-PC4-03/02b-plan-pantalla.md; textos: diseno.md; contrato: backend/internal/backups/adaptadores/http/rutas.go.
// Backend con POS_DRIVE=falso (e2e/servidor.sh): código FALS-OK12, autoriza al 2.º sondeo. Todo con mouse (ADR 0028).
// Los estados que el falso no produce desde la interfaz se simulan con page.route sobre la respuesta de la API (tipadas con
// backupsApi.ts), sin ganchos de prueba en el backend. La cola sin red y la subida al volver ya están probadas en Go
// (TestZ_SinInternet_Offline_CP19, TestSubidor_VuelveInternet_Sube_CP19).
// Con CAPTURAS_BACKUP=<carpeta> (y CAPTURAS_SOLO=<Nombre,…> para algunos), la última prueba guarda los 11 estados a 1366×768 con el nombre de su dibujo.
// La spec deja Drive desconectado y un turno abierto (las specs comparten el backend).
import { expect, test, type Page, type Route } from '@playwright/test'
import type { BackupJSON, ConexionDriveJSON, EstadoDriveJSON, ListaBackupsJSON, SubidaJSON } from '../src/lib/backupsApi'
import {
  FRASE_BACKUP_E2E,
  ORIGEN,
  PIN_E2E,
  abrirEmparejada,
  irAConfiguracion,
  irASeccionConfiguracion,
  limpiarTicketSiExiste,
  ventanaPin,
} from './ayudas'

test.describe.configure({ mode: 'serial' })
test.use({ viewport: { width: 1366, height: 768 } })

const CAPTURAS = process.env.CAPTURAS_BACKUP ?? ''
/** Opcional: solo esos dibujos (separados por coma). */
const CAPTURAS_SOLO = (process.env.CAPTURAS_SOLO ?? '').split(',').filter((x) => x !== '')
const BOTON_CONECTAR = 'Conectar con Google Drive · PIN'
// Sin datos guardados, el botón abre la ventana de los datos de Google, con su propio «Conectar».
const ventanaDatos = (page: Page) => page.getByTestId('backup-datos')
const conectarConDatos = (page: Page) => ventanaDatos(page).getByRole('button', { name: 'Conectar · PIN', exact: true }).click()
const BOTON_DESCONECTAR = 'Desconectar · PIN'
const ID_CLIENTE = '123456789012-ab3cd4ef5gh6.apps.googleusercontent.com'
const SECRETO_CLIENTE = 'GOCSPX-secreto-e2e-1234'

const seccion = (page: Page) => page.getByRole('region', { name: 'Copias de seguridad', exact: true })
const tarjeta = (page: Page) => page.getByTestId('backup-drive')

/** PIN y «Aceptar» con el mouse. */
async function pinConMouse(page: Page, pin: string): Promise<void> {
  const v = ventanaPin(page)
  await expect(v).toBeVisible()
  await v.getByLabel('PIN del Dueño').fill(pin)
  await v.getByRole('button', { name: 'Aceptar', exact: true }).click()
}

async function estadoReal(page: Page): Promise<EstadoDriveJSON> {
  const r = await page.request.get('/api/backups/drive')
  expect(r.status()).toBe(200)
  return (await r.json()) as EstadoDriveJSON
}

/** Deja Drive desconectado por la API (por si una corrida anterior quedó a medias). */
async function desconectarPorAPI(page: Page): Promise<void> {
  await page.request.post('/api/backups/drive/conectar/cancelar', { headers: { Origin: ORIGEN } })
  if ((await estadoReal(page)).estado === 'DESCONECTADA') return
  const r = await page.request.post('/api/backups/drive/desconectar', { headers: { Origin: ORIGEN }, data: { pin: PIN_E2E } })
  expect(r.status(), await r.text()).toBe(204)
}

async function limpiarEstadoCaja(page: Page): Promise<void> {
  await limpiarTicketSiExiste(page)
  await page.request.post('/api/caja/ticket/cliente', { headers: { Origin: ORIGEN }, data: { cliente_id: null } })
  for (;;) {
    const r = await page.request.get('/api/caja/espera')
    if (r.status() !== 200) return
    const data = (await r.json()) as { tickets: Array<{ id: number }> }
    if (data.tickets.length === 0) return
    const ret = await page.request.post(`/api/caja/espera/${data.tickets[0].id}/retomar`, { headers: { Origin: ORIGEN } })
    if (ret.status() !== 200) return
    await limpiarTicketSiExiste(page)
  }
}

/** Abre un turno por la API si no hay (sin recargar: la prueba puede estar en Configuración). */
async function turnoAbiertoPorAPI(page: Page): Promise<number> {
  const t = (await (await page.request.get('/api/caja/turno')).json()) as { turno: null | { id: number } }
  if (t.turno !== null) return t.turno.id
  const ap = await page.request.post('/api/caja/turno/apertura', { headers: { Origin: ORIGEN }, data: { fondo_fijo_centavos: 2_000_000 } })
  expect(ap.status(), await ap.text()).toBe(201)
  return turnoAbiertoPorAPI(page)
}

/** Cierre Z por la API. La frase se carga antes, una vez y con PIN (ADR 0063: el Z no la pide; sin frase la fila sale SIN_FRASE). Devuelve el turno cerrado. */
async function cierreZ(page: Page): Promise<number> {
  const frase = await page.request.post('/api/backups/frase', {
    headers: { Origin: ORIGEN },
    data: { pin: PIN_E2E, frase: FRASE_BACKUP_E2E, confirmacion: FRASE_BACKUP_E2E },
  })
  expect(frase.status(), await frase.text()).toBe(204)
  const turno = await turnoAbiertoPorAPI(page)
  await limpiarEstadoCaja(page)
  const pv = await page.request.post('/api/caja/turno/cierre-z/previa', { headers: { Origin: ORIGEN }, data: { contado_efectivo_centavos: 0 } })
  expect(pv.status(), await pv.text()).toBe(200)
  const esperado = ((await pv.json()) as { esperado_efectivo_centavos: number }).esperado_efectivo_centavos
  const z = await page.request.post('/api/caja/turno/cierre-z', {
    headers: { Origin: ORIGEN },
    data: { contado_efectivo_centavos: Math.max(esperado, 0), esperado_visto_centavos: esperado },
  })
  expect(z.status(), await z.text()).toBe(200)
  return turno
}

// --- Respuestas simuladas (tipadas con backupsApi.ts) ---

// 14/12 21:40 en Buenos Aires = 15/12 00:40 UTC. Reloj fijo de las pruebas simuladas: 14/12 21:45.
const AHORA = '2026-12-15T00:45:00Z'
const CONEXION: ConexionDriveJSON = { codigo_usuario: 'WDJB-MJHT', url_verificacion: 'https://www.google.com/device', vence_en: '2026-12-15T01:10:00Z' }

function subida(estado: SubidaJSON['estado'], extra: Partial<SubidaJSON> = {}): SubidaJSON {
  return { estado, ultimo_error: '', intentos: 0, proximo_intento: null, subido_en: null, ...extra }
}

function fila(turno: number, creado: string, bytes: number, s: SubidaJSON | null, estado: BackupJSON['estado'] = 'CREADO'): BackupJSON {
  return { id: turno - 200, turno_id: turno, estado, archivo: `backup-${turno}.pos`, en_disco: estado === 'CREADO', tamano_bytes: bytes, error: '', creado_en: creado, subida: s }
}

const MB32 = 3_355_443
const MB31 = 3_250_586
const F214 = '2026-12-15T00:40:00Z'
const F213 = '2026-12-14T00:38:00Z'
const F212 = '2026-12-13T00:40:00Z'
const F211 = '2026-12-12T00:35:00Z'
const F210 = '2026-12-11T00:36:00Z'

const SOLO_EN_PC: BackupJSON[] = [fila(214, F214, MB32, null), fila(213, F213, MB32, null), fila(212, F212, MB31, null)]
const CONECTADA_FILAS: BackupJSON[] = [
  fila(214, F214, MB32, subida('SUBIENDO')),
  fila(213, F213, MB32, subida('PENDIENTE', { ultimo_error: 'sin_red', intentos: 1, proximo_intento: '2026-12-15T00:52:00Z' })),
  fila(212, F212, MB31, subida('ERROR', { ultimo_error: 'drive_lleno', intentos: 1 })),
  fila(211, F211, MB31, subida('SUBIDO', { intentos: 1, subido_en: F211 })),
  fila(210, F210, 0, null, 'FALLIDO'),
]
const REAUTORIZAR_FILAS: BackupJSON[] = [
  fila(214, F214, MB32, subida('PENDIENTE')),
  fila(213, F213, MB32, subida('PENDIENTE')),
  fila(212, F212, MB31, subida('SUBIDO', { subido_en: F212 })),
  fila(211, F211, MB31, subida('SUBIDO', { subido_en: F211 })),
]

interface Simulado {
  drive: EstadoDriveJSON | 'falla'
  lista: BackupJSON[]
  conectar?: { estado: number; cuerpo: ConexionDriveJSON | { error: { codigo: string; mensaje: string } } }
  reintentos: number[]
}

/** Intercepta las rutas de la sección con el estado de `sim` (mutable durante la prueba). */
async function simular(page: Page, sim: Simulado): Promise<void> {
  const json = (r: Route, estado: number, cuerpo: unknown) => r.fulfill({ status: estado, contentType: 'application/json', body: JSON.stringify(cuerpo) })
  await page.route('**/api/backups/drive', (r) =>
    sim.drive === 'falla' ? json(r, 500, { error: { codigo: 'error_interno', mensaje: 'Algo falló. Probá de nuevo.' } }) : json(r, 200, sim.drive),
  )
  await page.route(/\/api\/backups\?limite=\d+$/, (r) => json(r, 200, { backups: sim.lista } satisfies ListaBackupsJSON))
  await page.route('**/api/backups/drive/conectar', (r) => (sim.conectar ? json(r, sim.conectar.estado, sim.conectar.cuerpo) : r.continue()))
  await page.route('**/api/backups/drive/conectar/cancelar', (r) => r.fulfill({ status: 204 }))
  await page.route('**/api/backups/drive/desconectar', (r) => r.fulfill({ status: 204 }))
  await page.route(/\/api\/backups\/\d+\/reintentar$/, (r) => {
    sim.reintentos.push(Number(/\/api\/backups\/(\d+)\/reintentar$/.exec(r.request().url())![1]))
    return r.fulfill({ status: 204 })
  })
}

async function abrirSimulada(page: Page, sim: Simulado): Promise<void> {
  await simular(page, sim)
  await page.clock.setFixedTime(new Date(AHORA))
  await irAConfiguracion(page, 'backup')
  await expect(seccion(page)).toBeVisible()
}

/** Vuelve a entrar a la sección (remonta y recarga con el estado simulado de ahora). */
async function reentrar(page: Page): Promise<void> {
  await irASeccionConfiguracion(page, 'asistente-e-ia')
  await irASeccionConfiguracion(page, 'backup')
}

async function capturar(page: Page, nombre: string, conFoco = false): Promise<void> {
  if (!CAPTURAS || (CAPTURAS_SOLO.length > 0 && !CAPTURAS_SOLO.includes(nombre))) return
  if (!conFoco) await page.evaluate(() => (document.activeElement as HTMLElement | null)?.blur())
  await page.screenshot({ path: `${CAPTURAS}/${nombre}.png` })
}

test.describe('Backup a Google Drive en Configuración', () => {
  test.beforeEach(async ({ page }) => {
    await abrirEmparejada(page)
  })

  test('desconectada sin datos: PIN malo, PIN bueno, código FALS-OK12 y pasa sola a Conectada', async ({ page }) => {
    await desconectarPorAPI(page)
    await irAConfiguracion(page, 'backup')
    const s = seccion(page)
    await s.getByRole('button', { name: BOTON_CONECTAR, exact: true }).click()
    const datos = ventanaDatos(page)
    await datos.getByLabel('ID de cliente de Google').fill(ID_CLIENTE)
    await datos.getByLabel('Secreto de cliente').fill(SECRETO_CLIENTE)
    await expect(datos.getByLabel('Secreto de cliente')).toHaveAttribute('type', 'password')

    await conectarConDatos(page)
    await expect(ventanaPin(page).getByTestId('ventana-pin-que')).toHaveText('Conectar Google Drive')
    await pinConMouse(page, '0000')
    await expect(ventanaPin(page).getByRole('alert')).toContainText('PIN incorrecto.')
    await pinConMouse(page, PIN_E2E)
    await expect(ventanaPin(page)).toHaveCount(0)

    const modal = page.getByRole('dialog', { name: 'Conectar con Google Drive' })
    await expect(modal).toBeVisible()
    await expect(modal.getByTestId('backup-codigo')).toHaveText('FALS-OK12')
    await expect(modal).toContainText('Entrá a google.com/device')
    await expect(modal).toContainText('Escribí este código')
    await expect(modal).toContainText(/el código vence en \d+:\d\d/)
    await expect(modal.getByRole('status')).toContainText('Esperando que autorices…')
    // Nadie toca nada: el sondeo de 3 s ve la autorización del falso.
    await expect(modal).toHaveCount(0, { timeout: 15_000 })
    await expect(page.getByTestId('backup-drive-estado')).toHaveAttribute('data-estado', 'CONECTADA')
    await expect(page.getByTestId('backup-drive-estado')).toContainText('Conectado a Google Drive.')
    await expect(tarjeta(page)).toContainText('Las copias van a la carpeta «POS Backups»')
    await expect(s.getByRole('button', { name: BOTON_CONECTAR })).toHaveCount(0)
    // El secreto nunca vuelve en la API.
    expect(JSON.stringify(await estadoReal(page))).not.toContain(SECRETO_CLIENTE)
  })

  test('cierre Z con Drive conectado: la fila del turno llega a «✓ Subido»', async ({ page }) => {
    expect((await estadoReal(page)).estado).toBe('CONECTADA')
    const turno = await cierreZ(page)
    await irAConfiguracion(page, 'backup')
    const f = page.getByTestId(`backup-fila-${turno}`)
    await expect(f).toBeVisible()
    await expect(f).toContainText(/Cierre del turno (de .+|\d+)/)
    await expect(f.getByTestId('backup-insignia')).toContainText('Subida a Google Drive', { timeout: 30_000 })
    await turnoAbiertoPorAPI(page)
  })

  test('desconectar con PIN; un Z sin Drive queda «Solo en esta PC» (CP-19: el Z no depende de internet)', async ({ page }) => {
    await irAConfiguracion(page, 'backup')
    await expect(page.getByTestId('backup-drive-estado')).toHaveAttribute('data-estado', 'CONECTADA')
    await seccion(page).getByRole('button', { name: BOTON_DESCONECTAR, exact: true }).click()
    await expect(ventanaPin(page).getByTestId('ventana-pin-que')).toHaveText('Desconectar Google Drive')
    await pinConMouse(page, PIN_E2E)
    await expect(ventanaPin(page)).toHaveCount(0)
    // Desconectar borra también el ID y el secreto.
    expect(await estadoReal(page)).toEqual({ estado: 'DESCONECTADA', tiene_cliente: false, conexion: null, espacio_usado_bytes: null })
    await expect(seccion(page).getByRole('button', { name: BOTON_CONECTAR, exact: true })).toBeVisible()

    const turno = await cierreZ(page)
    await reentrar(page)
    await expect(page.getByTestId(`backup-fila-${turno}`).getByTestId('backup-insignia')).toHaveText('Solo en esta PC')
    await turnoAbiertoPorAPI(page)
  })

  test('estados simulados: Pendiente → Subido, Falló + Reintentar, Sin backup, Reautorizar, errores al conectar y lista que no carga', async ({ page }) => {
    const sim: Simulado = { drive: { estado: 'CONECTADA', tiene_cliente: true, conexion: null }, lista: structuredClone(CONECTADA_FILAS), reintentos: [] }
    await abrirSimulada(page, sim)
    const s = seccion(page)
    const insignia = (turno: number) => page.getByTestId(`backup-fila-${turno}`).getByTestId('backup-insignia')
    await expect(insignia(214)).toHaveText(/^Subiendo…/)
    await expect(insignia(213)).toHaveText('Esperando para subir')
    await expect(page.getByTestId('backup-fila-213')).toContainText('13/12 21:38')
    await expect(page.getByTestId('backup-fila-213')).toContainText('Cierre del turno 213')
    await expect(insignia(212)).toHaveText('No se subió: Drive lleno')
    await expect(insignia(211)).toHaveText('Subida a Google Drive')
    await expect(insignia(210)).toHaveText('No se guardó')

    // CP-19 en pantalla: la misma fila pasa de «Esperando para subir» a «Subida a Google Drive» con el sondeo de la lista (5 s).
    sim.lista = sim.lista.map((b) => (b.turno_id === 213 ? { ...b, subida: subida('SUBIDO', { intentos: 2, subido_en: AHORA }) } : b))
    await expect(insignia(213)).toContainText('Subida a Google Drive', { timeout: 12_000 })

    // Falló + Reintentar → POST /api/backups/{id}/reintentar y la fila vuelve a Pendiente.
    sim.lista = sim.lista.map((b) => (b.turno_id === 212 ? { ...b, subida: subida('PENDIENTE', { intentos: 1 }) } : b))
    await page.getByTestId('backup-fila-212').getByRole('button', { name: 'Reintentar', exact: true }).click()
    await expect.poll(() => sim.reintentos).toEqual([12])
    await expect(insignia(212)).toHaveText('Esperando para subir')

    // SIN_FRASE: el motivo (falta la contraseña) se dice una sola vez, arriba (propuesta 0160).
    sim.lista = [fila(209, F210, 0, null, 'SIN_FRASE')]
    await reentrar(page)
    await expect(insignia(209)).toHaveText('No se armó')
    await expect(page.getByTestId('backup-fila-209')).toContainText('Cierre del turno 209')

    // Lista vacía.
    sim.lista = []
    await reentrar(page)
    await expect(page.getByTestId('backup-vacio')).toHaveText('Todavía no hay copias.')

    // REAUTORIZAR.
    sim.drive = { estado: 'REAUTORIZAR', tiene_cliente: true, conexion: null }
    sim.lista = structuredClone(REAUTORIZAR_FILAS)
    await reentrar(page)
    await expect(page.getByTestId('backup-drive-estado')).toContainText('Hay que volver a conectar con Google Drive.')
    await expect(s.getByRole('button', { name: BOTON_CONECTAR, exact: true })).toBeVisible()
    await expect(s.getByRole('button', { name: 'Cambiar datos' })).toHaveCount(0)

    // sin_internet al conectar: aviso de una línea con el texto del contrato.
    sim.drive = { estado: 'DESCONECTADA', tiene_cliente: true, conexion: null }
    sim.lista = structuredClone(SOLO_EN_PC)
    sim.conectar = { estado: 503, cuerpo: { error: { codigo: 'sin_internet', mensaje: 'No hay internet. Probá de nuevo.' } } }
    await reentrar(page)
    await s.getByRole('button', { name: BOTON_CONECTAR, exact: true }).click()
    await pinConMouse(page, PIN_E2E)
    await expect(page.getByTestId('backup-aviso')).toHaveText(/No hay internet\. Probá de nuevo\./)
    await expect(page.getByTestId('backup-fila-214').getByTestId('backup-insignia')).toHaveText('Solo en esta PC')
    await page.getByTestId('backup-aviso').getByRole('button', { name: 'Cerrar aviso' }).click()
    await expect(page.getByTestId('backup-aviso')).toHaveCount(0)

    // datos_invalidos (con los datos guardados): se piden de nuevo en su ventana, sin jerga.
    sim.conectar = { estado: 400, cuerpo: { error: { codigo: 'datos_invalidos', mensaje: 'Pegá el client_id y el client_secret de Google.' } } }
    await s.getByRole('button', { name: BOTON_CONECTAR, exact: true }).click()
    await pinConMouse(page, PIN_E2E)
    const datos = ventanaDatos(page)
    await expect(datos.locator('#backup-datos-error')).toHaveText('Pegá el ID y el secreto de cliente de Google.')
    await expect(datos).not.toContainText('client_')
    await page.getByTestId('backup-datos-cancelar').click()

    // cliente_rechazado: los dos campos en rojo y el texto del contrato debajo.
    sim.drive = { estado: 'DESCONECTADA', tiene_cliente: false, conexion: null }
    sim.conectar = { estado: 400, cuerpo: { error: { codigo: 'cliente_rechazado', mensaje: 'Google no aceptó esos datos. Revisalos.' } } }
    await reentrar(page)
    await s.getByRole('button', { name: BOTON_CONECTAR, exact: true }).click()
    await datos.getByLabel('ID de cliente de Google').fill(ID_CLIENTE)
    await datos.getByLabel('Secreto de cliente').fill('malo')
    await conectarConDatos(page)
    await pinConMouse(page, PIN_E2E)
    await expect(datos.locator('#backup-datos-error')).toHaveText('Google no aceptó esos datos. Revisalos.')
    await expect(datos.getByLabel('ID de cliente de Google')).toHaveAttribute('aria-invalid', 'true')
    await expect(datos.getByLabel('Secreto de cliente')).toHaveAttribute('aria-invalid', 'true')
    // El secreto no queda en la pantalla después de un error.
    await expect(datos.getByLabel('Secreto de cliente')).toHaveValue('')
    await expect(datos.getByLabel('ID de cliente de Google')).toHaveValue(ID_CLIENTE)

    // datos_invalidos bajo los campos, con el texto sin jerga; cancelar el PIN también vacía el secreto.
    sim.conectar = { estado: 400, cuerpo: { error: { codigo: 'datos_invalidos', mensaje: 'Pegá el client_id y el client_secret de Google.' } } }
    await conectarConDatos(page)
    await pinConMouse(page, PIN_E2E)
    await expect(datos.locator('#backup-datos-error')).toHaveText('Pegá el ID y el secreto de cliente de Google.')
    await datos.getByLabel('Secreto de cliente').fill('otro')
    await conectarConDatos(page)
    await ventanaPin(page).getByTestId('ventana-pin-cerrar').click()
    await expect(ventanaPin(page)).toHaveCount(0)
    await expect(datos.getByLabel('Secreto de cliente')).toHaveValue('')
    await page.getByTestId('backup-datos-cancelar').click()

    // No carga: «No se pudieron cargar las copias.» + Reintentar.
    sim.drive = 'falla'
    await reentrar(page)
    await expect(page.getByTestId('backup-no-carga')).toContainText('No se pudieron cargar las copias.')
    sim.drive = { estado: 'CONECTADA', tiene_cliente: true, conexion: null }
    await page.getByTestId('backup-no-carga').getByRole('button', { name: 'Reintentar', exact: true }).click()
    await expect(page.getByTestId('backup-no-carga')).toHaveCount(0)
    await expect(page.getByTestId('backup-drive-estado')).toContainText('Conectado a Google Drive.')

    // Conexión en curso al entrar: el modal vuelve a abrirse; la ✕ cancela igual que «Volver».
    sim.drive = { estado: 'DESCONECTADA', tiene_cliente: true, conexion: CONEXION }
    await reentrar(page)
    const modal = page.getByRole('dialog', { name: 'Conectar con Google Drive' })
    await expect(modal.getByTestId('backup-codigo')).toHaveText('WDJB-MJHT')
    await expect(modal).toContainText(/el código vence en \d+:\d\d/)
    sim.drive = { estado: 'DESCONECTADA', tiene_cliente: true, conexion: null }
    await modal.getByRole('button', { name: 'Cerrar', exact: true }).click()
    await expect(modal).toHaveCount(0)
  })

  test('una copia cuyo archivo ya no está en la PC se marca y no se ofrece recuperar ni reintentar (FIX-20270101-copias)', async ({ page }) => {
    const sinArchivo = (b: BackupJSON): BackupJSON => ({ ...b, en_disco: false })
    const sim: Simulado = {
      drive: { estado: 'CONECTADA', tiene_cliente: true, conexion: null },
      lista: [
        fila(214, F214, MB32, subida('SUBIDO', { subido_en: F214 })),
        sinArchivo(fila(213, F213, MB32, subida('SUBIDO', { subido_en: F213 }))),
        sinArchivo(fila(212, F212, MB31, null)),
        sinArchivo(fila(211, F211, MB31, subida('ERROR', { ultimo_error: 'drive_lleno', intentos: 1 }))),
      ],
      reintentos: [],
    }
    await abrirSimulada(page, sim)
    const f = (turno: number) => page.getByTestId(`backup-fila-${turno}`)
    await expect(f(214).getByTestId('backup-insignia')).toHaveText('Subida a Google Drive')
    await expect(f(214).getByRole('button', { name: 'Recuperar', exact: true })).toBeVisible()
    await expect(f(213).getByTestId('backup-insignia')).toHaveText('Ya no está en la PC. Subida a Google Drive')
    await expect(f(212).getByTestId('backup-insignia')).toHaveText('Ya no está en la PC')
    await expect(f(211).getByTestId('backup-insignia')).toHaveText('Ya no está en la PC')
    for (const turno of [213, 212, 211]) await expect(f(turno).getByRole('button')).toHaveCount(0)
    await expect(seccion(page)).not.toContainText('Quedó guardada en la PC')
    await capturar(page, 'copia-sin-archivo')
  })

  test('capturas de los 11 dibujos (solo con CAPTURAS_BACKUP)', async ({ page }) => {
    test.skip(!CAPTURAS, 'sin CAPTURAS_BACKUP')
    const sim: Simulado = { drive: { estado: 'DESCONECTADA', tiene_cliente: false, conexion: null }, lista: structuredClone(SOLO_EN_PC), reintentos: [] }
    await abrirSimulada(page, sim)
    const s = seccion(page)

    await s.getByRole('button', { name: BOTON_CONECTAR, exact: true }).click()
    await ventanaDatos(page).getByLabel('ID de cliente de Google').fill(ID_CLIENTE)
    await ventanaDatos(page).getByLabel('Secreto de cliente').fill('GOCSPX-1234567890')
    await ventanaDatos(page).getByLabel('Secreto de cliente').focus()
    await capturar(page, 'BackupDesconectada', true)

    sim.drive = { estado: 'DESCONECTADA', tiene_cliente: true, conexion: null }
    await reentrar(page)
    await expect(tarjeta(page)).toBeVisible()
    await page.mouse.move(0, 760)
    await capturar(page, 'BackupDesconectadaConDatos')

    await s.getByRole('button', { name: BOTON_CONECTAR, exact: true }).click()
    const v = ventanaPin(page)
    await v.getByLabel('PIN del Dueño').fill('12')
    await page.mouse.move(0, 760)
    await capturar(page, 'BackupPin')
    await v.getByTestId('ventana-pin-cerrar').click()

    sim.conectar = { estado: 503, cuerpo: { error: { codigo: 'sin_internet', mensaje: 'No hay internet. Probá de nuevo.' } } }
    await s.getByRole('button', { name: BOTON_CONECTAR, exact: true }).click()
    await pinConMouse(page, PIN_E2E)
    await expect(page.getByTestId('backup-aviso')).toBeVisible()
    await page.mouse.move(0, 760)
    await capturar(page, 'BackupErrorConectar')

    sim.drive = { estado: 'DESCONECTADA', tiene_cliente: false, conexion: null }
    sim.conectar = { estado: 400, cuerpo: { error: { codigo: 'cliente_rechazado', mensaje: 'Google no aceptó esos datos. Revisalos.' } } }
    await reentrar(page)
    await s.getByRole('button', { name: BOTON_CONECTAR, exact: true }).click()
    await ventanaDatos(page).getByLabel('ID de cliente de Google').fill(ID_CLIENTE)
    await ventanaDatos(page).getByLabel('Secreto de cliente').fill('GOCSPX-1234567890')
    await conectarConDatos(page)
    await pinConMouse(page, PIN_E2E)
    await expect(ventanaDatos(page).locator('#backup-datos-error')).toBeVisible()
    await page.mouse.move(0, 760)
    await page.evaluate(() => (document.activeElement as HTMLElement | null)?.blur())
    await capturar(page, 'BackupDatosRechazados')

    sim.conectar = { estado: 202, cuerpo: CONEXION }
    sim.drive = { estado: 'DESCONECTADA', tiene_cliente: true, conexion: CONEXION }
    await reentrar(page)
    await expect(page.getByRole('dialog', { name: 'Conectar con Google Drive' })).toBeVisible()
    await page.mouse.move(0, 760)
    await capturar(page, 'BackupEsperando')
    sim.drive = { estado: 'CONECTADA', tiene_cliente: true, conexion: null }
    sim.lista = structuredClone(CONECTADA_FILAS)
    await page.getByRole('dialog', { name: 'Conectar con Google Drive' }).getByRole('button', { name: 'Volver', exact: true }).click()

    await reentrar(page)
    await expect(page.getByTestId('backup-fila-210')).toBeVisible()
    await page.mouse.move(0, 760)
    await capturar(page, 'BackupConectada')

    await s.getByRole('button', { name: BOTON_DESCONECTAR, exact: true }).click()
    await v.getByLabel('PIN del Dueño').fill('12')
    await page.mouse.move(0, 760)
    await capturar(page, 'BackupPinDesconectar')
    await v.getByTestId('ventana-pin-cerrar').click()

    sim.lista = []
    await reentrar(page)
    await expect(page.getByTestId('backup-vacio')).toBeVisible()
    await page.mouse.move(0, 760)
    await capturar(page, 'BackupSinBackups')

    sim.drive = { estado: 'REAUTORIZAR', tiene_cliente: true, conexion: null }
    sim.lista = structuredClone(REAUTORIZAR_FILAS)
    await reentrar(page)
    await expect(page.getByTestId('backup-fila-211')).toBeVisible()
    await page.mouse.move(0, 760)
    await capturar(page, 'BackupReautorizar')

    sim.drive = 'falla'
    await reentrar(page)
    await expect(page.getByTestId('backup-no-carga')).toBeVisible()
    await page.mouse.move(0, 760)
    await capturar(page, 'BackupNoCarga')
  })
})
