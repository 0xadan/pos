// T-PC3-08: facturación pendiente (contingencia fiscal). CU-02 CP-10 7.4 RN-19 RN-21 ADR 0028 @PC-3.
// Backend con POS_ARCA=falso, POS_MP=falso y POS_IMPRESORA=falso (servidor.sh): nunca ARCA ni la impresora reales.
// El WSFE falso rechaza (código 10015) el comprobante cuyo documento es 11111111; con otro número lo autoriza.
//
// Contrato de pantalla (#/facturacion-pendiente, views/FacturacionPendiente.svelte):
//   - Caja: enlace [data-testid="indicador-facturacion"] "N facturas trabadas" (dibujo Main de Almacén) solo si hay alertas; no toma el foco.
//   - Menú lateral: enlace «Facturas».
//   - Pantalla: h1 "Facturas"; renglón [data-testid="comprobante-pendiente-{id}"] con [motivo-{id}] y su botón
//     [reenviar-{id}] / [destrabar-{id}] / [reintentar-{id}]; el renglón elegido muestra abajo [rechazo-{id}] y
//     [descartar-{id}] (T-CERO-08).
//   - Reenviar: PIN (lee el receptor) → ventana «Corregir y reenviar» (Documento / Número / Condición y PIN) → aviso «Se reenvió a ARCA.».
//   - Descartar: ventana con motivo [campo-motivo] (aviso de no poner DNI/CUIT) y PIN → aviso «Quedó descartado.».
// La spec deja todo resuelto (reenvía o descarta): no deja comprobantes rechazados para las demás specs.
import { expect, test, type Page } from '@playwright/test'
import {
  ORIGEN,
  PIN_E2E,
  abrirEmparejada,
  asegurarProducto,
  asegurarTurnoAbierto,
  bajarCajeros,
  duenoSinVerificar,
  escanearConLector,
  limpiarTicketSiExiste,
} from './ayudas'

test.describe.configure({ mode: 'serial' })
test.use({ actionTimeout: 15_000 })

const CUIT = '20300000011' // sembrado por e2e-semilla con certificado vigente
const EAN_A = '7798001024011'
const EAN_B = '7798001024028'
const PRECIO_A = 1_000_000_000 // igual al tope de RN-09: solo así el receptor (DNI 11111111) viaja al comprobante
const PRECIO_B = 1_000_000_100
const EAN_C = '7798001024035'
const PRECIO_C = 1_000_000_200
const PIN_CAJERO = '4321'
const LECTURA_AJENA = '7798001099999'
const AVISO_LECTOR = 'En esta pantalla no se puede escanear.'
const con = (data: object) => ({ headers: { Origin: ORIGEN }, data })

interface PendienteAPI {
  comprobantes: Array<{ id: number; monto_centavos: number; motivo: string; estado: string }>
}

async function prepararFiscal(page: Page): Promise<number> {
  const g = await page.request.put(
    `/api/fiscal/cuits/${CUIT}`,
    con({ domicilio: 'Belgrano 123, Rosario', inicio_actividades: '2019-03-01', iibb: '901-123456-7', punto_venta: 3, categoria: 'C', pin: PIN_E2E }),
  )
  expect(g.status(), await g.text()).toBe(200)
  const r = await page.request.post(
    '/api/cuentas-cobro',
    con({
      cuit: CUIT, tipo: 'MANUAL', nombre: `Pendiente ${Date.now()}`, alias: null, cvu: null, terminal_id: null,
      admite_transferencia: true, admite_qr: false, admite_tarjeta: false, pin: PIN_E2E,
    }),
  )
  expect(r.status(), await r.text()).toBe(201)
  return ((await r.json()) as { cuenta: { id: number } }).cuenta.id
}

/** Vende una cosa por transferencia con el DNI que hace rechazar al WSFE falso. */
async function ventaRechazada(page: Page, cuenta: number, ean: string, nombre: string, precio: number): Promise<number> {
  await asegurarProducto(page, { nombre, precioCentavos: precio, codigos: [{ codigo: ean }] })
  await escanearConLector(page, ean)
  // El escaneo es un POST que la página manda sola: se espera el ítem en el ticket antes de cobrar por la API.
  await expect(page.getByRole('listbox', { name: 'Ticket' }).getByRole('option', { name: new RegExp(nombre) })).toHaveCount(1)
  const cobro = await page.request.post(
    '/api/caja/ticket/cobrar',
    con({
      pagos: [{ medio: 'TRANSFERENCIA', monto_centavos: precio, cuenta_cobro_id: cuenta }],
      receptor: { doc_tipo: 96, doc_nro: '11111111', condicion_iva: 5 },
      imprimir: false,
    }),
  )
  expect(cobro.status(), await cobro.text()).toBe(200)
  let id = 0
  await expect
    .poll(
      async () => {
        const r = await page.request.get('/api/fiscal/pendientes')
        const d = (await r.json()) as PendienteAPI
        id = d.comprobantes.find((c) => c.monto_centavos === precio && c.motivo === 'RECHAZADO')?.id ?? 0
        return id
      },
      { timeout: 30_000 },
    )
    .toBeGreaterThan(0)
  return id
}

async function irAPendientes(page: Page): Promise<void> {
  await page.goto('/#/facturacion-pendiente')
  await expect(page.getByRole('heading', { name: 'Facturas', level: 1 })).toBeVisible()
}

async function pedirPin(page: Page): Promise<void> {
  const pin = page.getByRole('dialog', { name: 'PIN del Dueño' })
  await pin.getByLabel('PIN del Dueño', { exact: true }).fill(PIN_E2E)
  await pin.getByRole('button', { name: 'Aceptar', exact: true }).click()
}

async function esperarSinTarjeta(page: Page, id: number): Promise<void> {
  await expect
    .poll(
      async () => {
        await page.getByTestId('actualizar-pendientes').click()
        return page.getByTestId(`comprobante-pendiente-${id}`).count()
      },
      { timeout: 30_000 },
    )
    .toBe(0)
}

const alto = async (loc: ReturnType<Page['locator']>) => (await loc.boundingBox())?.height ?? 0

test.beforeEach(async ({ page }) => {
  await abrirEmparejada(page)
  await asegurarTurnoAbierto(page)
  await limpiarTicketSiExiste(page)
})

// CU-02 7.4: rechazo por documento → indicador en la caja (que sigue usable) → Reenviar con el DNI corregido.
test('pendiente: el rechazo se ve en la caja y se corrige con Reenviar (DNI + PIN)', async ({ page }) => {
  test.setTimeout(120_000)
  const cuenta = await prepararFiscal(page)
  const id = await ventaRechazada(page, cuenta, EAN_A, 'Aceite Pendiente A', PRECIO_A)
  await limpiarTicketSiExiste(page)

  // Caja: el indicador aparece (tras el refresco) y no impide seguir vendiendo (CP-10).
  await page.goto('/#/')
  const indicador = page.getByTestId('indicador-facturacion')
  await expect(indicador).toHaveText(/^\s*\d+ facturas? trabadas?$/, { timeout: 70_000 })
  expect(await alto(indicador)).toBeGreaterThanOrEqual(28)
  await escanearConLector(page, EAN_A)
  await expect(page.getByTestId('ticket-total')).toHaveText('$10.000.000')
  await limpiarTicketSiExiste(page)

  await indicador.click()
  await expect(page.getByRole('heading', { name: 'Facturas', level: 1 })).toBeVisible()
  const tarjeta = page.getByTestId(`comprobante-pendiente-${id}`)
  await expect(tarjeta).toBeVisible()
  await expect(page.getByTestId(`motivo-${id}`)).toContainText('Rechazada')
  // El WSFE falso no guarda el XML de ARCA: la lista de rechazo llega vacía (la cubre Go); acá solo el motivo.
  await expect(page.getByTestId(`destrabar-${id}`)).toHaveCount(0)
  // «Corregir y reenviar» está solo en el detalle (propuesta 0161, punto 28).
  await expect(page.getByTestId(`reenviar-${id}`)).toHaveCount(0)
  await tarjeta.click()
  expect(await alto(page.getByTestId(`detalle-reenviar-${id}`))).toBeGreaterThanOrEqual(28)

  await page.getByTestId(`detalle-reenviar-${id}`).click()
  await pedirPin(page) // lee el receptor
  const form = page.getByRole('dialog', { name: 'Corregir y reenviar' })
  await expect(form.getByLabel('Número de documento')).toHaveValue('11.111.111')
  await form.getByLabel('Número de documento').fill('22222222')
  // RN-15: una ráfaga de lector + Enter en el campo no lo cambia, avisa y no avanza el paso.
  await escanearConLector(page, LECTURA_AJENA)
  await expect(form.getByLabel('Número de documento')).toHaveValue('22222222')
  await expect(page.getByText(AVISO_LECTOR)).toBeVisible()
  await expect(form).toBeVisible()
  await expect(page.getByRole('dialog', { name: 'PIN del Dueño' })).toHaveCount(0)
  // Con el PIN que se puso para leer el receptor, el Dueño queda verificado y el formulario no lo pide (ADR 0133).
  await expect(form.getByLabel('PIN del Dueño')).toHaveCount(0)
  // Si deja de estarlo, el backend lo exige y el campo aparece en la misma ventana.
  await duenoSinVerificar(page)
  await form.getByRole('button', { name: 'Reenviar a ARCA' }).click()
  await form.getByLabel('PIN del Dueño').fill(PIN_E2E)
  await form.getByRole('button', { name: 'Reenviar a ARCA' }).click()
  await expect(page.getByTestId('aviso-pendientes')).toContainText('Se reenvió a ARCA.')
  await esperarSinTarjeta(page, id)
})

// 7.4 RN-21: descartar pide motivo (con aviso de no poner el DNI) y PIN; el PIN malo no cambia nada.
test('pendiente: Descartar con motivo y PIN; con PIN malo no cambia nada', async ({ page }) => {
  test.setTimeout(120_000)
  const cuenta = await prepararFiscal(page)
  const id = await ventaRechazada(page, cuenta, EAN_B, 'Aceite Pendiente B', PRECIO_B)
  await limpiarTicketSiExiste(page)
  await irAPendientes(page)

  // Descartar vive en el detalle del renglón elegido.
  await page.getByTestId(`comprobante-pendiente-${id}`).click()
  // La preparación usó el PIN por la API (ADR 0133): el Dueño sale para que el PIN malo se pruebe de verdad.
  await duenoSinVerificar(page)
  await page.getByTestId(`descartar-${id}`).click()
  const motivo = page.getByRole('dialog', { name: 'Descartar la factura' })
  await expect(motivo.getByTestId('aviso-motivo')).toContainText('No pongas el DNI ni el CUIT en el motivo.')
  await motivo.getByTestId('motivo-seguir').click()
  await expect(motivo.getByRole('alert')).toHaveText('Escribí el motivo.')
  await motivo.getByTestId('campo-motivo').fill('El cliente no quiso factura')
  // RN-15: una ráfaga de lector + Enter en el motivo lo deja como estaba, avisa y no descarta.
  await escanearConLector(page, LECTURA_AJENA)
  await expect(motivo.getByTestId('campo-motivo')).toHaveValue('El cliente no quiso factura')
  await expect(page.getByText(AVISO_LECTOR)).toBeVisible()
  await expect(motivo).toBeVisible()

  await motivo.getByLabel('PIN del Dueño').fill('0000')
  await motivo.getByTestId('motivo-seguir').click()
  await expect(motivo.getByRole('alert')).toBeVisible()
  await expect(page.getByTestId(`comprobante-pendiente-${id}`)).toBeVisible()

  await motivo.getByLabel('PIN del Dueño').fill(PIN_E2E)
  await motivo.getByTestId('motivo-seguir').click()
  await expect(page.getByTestId('aviso-pendientes')).toContainText('Quedó descartado.')
  await esperarSinTarjeta(page, id)
})

// F-010 (auditoría 2026-12-26, decisión D3, ADR 0045): corregir y reenviar una factura rechazada es solo del Dueño.
// Operando un Cajero la pantalla no ofrece «Corregir y reenviar» y lo dice; por la API el backend corta con 403.
test('pendiente: con un Cajero no se ofrece «Corregir y reenviar» y la pantalla dice quién lo hace', async ({ page }) => {
  test.setTimeout(120_000)
  const cuenta = await prepararFiscal(page)
  const id = await ventaRechazada(page, cuenta, EAN_C, 'Aceite Pendiente C', PRECIO_C)
  await limpiarTicketSiExiste(page)
  await bajarCajeros(page)
  const alta = await page.request.post('/api/usuarios', con({ nombre: 'Cajera de facturas', pin_cajero: PIN_CAJERO, pin: PIN_E2E }))
  expect(alta.status(), await alta.text()).toBe(201)
  const { usuarios } = (await (await page.request.get('/api/usuarios')).json()) as { usuarios: Array<{ id: number; rol: string; nombre: string }> }
  const cajera = usuarios.find((u) => u.rol === 'CAJERO' && u.nombre === 'Cajera de facturas')!
  const dueno = usuarios.find((u) => u.rol === 'DUENO')!
  try {
    expect((await page.request.post('/api/operador', con({ usuario_id: cajera.id, pin: PIN_CAJERO }))).status()).toBe(200)
    await page.reload()
    await irAPendientes(page)
    await page.getByTestId(`comprobante-pendiente-${id}`).click()
    await expect(page.getByTestId(`motivo-${id}`)).toContainText('Rechazada')
    await expect(page.getByTestId(`detalle-reenviar-${id}`)).toHaveCount(0)
    await expect(page.getByTestId(`reenvia-dueno-${id}`)).toHaveText('Corregirla y reenviarla lo hace el Dueño.')
    // El backend corta igual: ni leer el receptor ni reenviar.
    const receptor = await page.request.post(`/api/fiscal/comprobantes/${id}/receptor`, con({ pin: PIN_E2E }))
    expect(receptor.status(), await receptor.text()).toBe(403)
    const reenvio = await page.request.post(`/api/fiscal/comprobantes/${id}/reenviar`, con({ pin: PIN_E2E }))
    expect(reenvio.status(), await reenvio.text()).toBe(403)
  } finally {
    // La spec no deja rechazados: el Dueño vuelve y la descarta.
    expect((await page.request.post('/api/operador', con({ usuario_id: dueno.id, pin: PIN_E2E }))).status()).toBe(200)
    await bajarCajeros(page)
    const d = await page.request.post(`/api/fiscal/comprobantes/${id}/descartar`, con({ motivo: 'Prueba del Cajero', pin: PIN_E2E }))
    expect(d.status(), await d.text()).toBe(200)
  }
})

// ADR 0028: se entra con un control visible, sin atajos nuevos. La ventana de Ventas no lo dibuja (C-Ventas).
test('pendiente: se entra desde el menú lateral', async ({ page }) => {
  await page.waitForTimeout(300)
  const entrada = page.getByRole('link', { name: /^Facturas/ })
  await entrada.click()
  await expect(page.getByRole('heading', { name: 'Facturas', level: 1 })).toBeVisible()
  await expect(page).toHaveURL(/#\/facturacion-pendiente$/)
})
