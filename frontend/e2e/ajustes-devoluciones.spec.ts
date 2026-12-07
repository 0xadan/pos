// Caja X: ajustes E (recargo) y D (descuento con PIN), cascada Supr sobre
// ajustes vinculados, devolución parcial en efectivo (CP-41), anulación de
// venta fiada (HU-17), apertura de cajón sin venta G (RF-39, RN-21), señas y
// envases con y sin ticket (RF-35, RN-22) y lector ignorado en modales nuevos
// (RN-15). T-PC1-19.
//
// RF-27, RF-33, RF-35, RF-39, RN-08, RN-15, RN-21, RN-22, HU-17, CP-41, RNF-03.
//
// Contrato de pantalla que asume la spec (CajaPC.svelte y modales de T-PC1-19):
//   - CajaPC.svelte:
//       - Cada fila del ticket [data-testid="ticket-item"] expone data-tipo={it.tipo}
//         ('PRODUCTO' | 'GENERICO' | 'PESABLE' | 'AJUSTE' | 'SENA' | 'ENVASE').
//       - Banner de aviso/confirmación en caja: [data-testid="aviso-caja"].
//       - Botones rápidos de señas y envases (tabindex="-1"):
//           [data-testid="btn-rapido-sena"] ("+ Seña")
//           [data-testid="btn-rapido-envase"] ("+ Envase")
//           [data-testid="btn-devolver-sena-envase"] ("Devolver seña/envase")
//   - ModalAjuste.svelte (E / D):
//       - role="dialog" con nombre "Aplicar recargo" (E) o "Aplicar descuento" (D).
//       - Campos: getByLabel('Alcance') ('TOTAL' | 'ITEM'), getByLabel('Modo') ('IMPORTE' | 'PORCENTAJE'),
//         getByLabel('Valor'), getByLabel('Descripción').
//       - Solo en D: getByLabel('PIN del Dueño') (type="password"). En E no existe.
//       - Errores en role="alert" dentro del modal. Enter confirma; Esc/Alt+V cierran.
//   - ModalAbrirCajon.svelte (G):
//       - role="dialog" con nombre "Abrir cajón".
//       - getByLabel('PIN del Dueño') (type="password", foco al abrir).
//       - Errores en role="alert" dentro del modal. Al confirmar cierra y avisa en [data-testid="aviso-caja"].
//   - ModalConsultarVentas.svelte (Alt+T):
//       - role="dialog" con nombre "Consultar ventas".
//       - Lista de ventas: [data-testid="venta-fila"] (data-estado={v.estado}, click o Enter selecciona).
//       - Detalle: [data-testid="venta-detalle"] con [data-testid="venta-detalle-estado"]
//         ("Confirmada" | "Devuelta parcial" | "Anulada"),
//         filas [data-testid="devolucion-item"] con input [data-testid="devolucion-item-cantidad"],
//         checkbox getByLabel('Devolución total (anular venta)') ([data-testid="devolucion-total"]),
//         getByLabel('Motivo'), getByLabel('PIN del Dueño'),
//         botón [data-testid="btn-confirmar-devolucion"] ("Confirmar devolución").
//   - ModalSenaEnvase.svelte:
//       - Agregar (+ Seña / + Envase): role="dialog" "Agregar seña" / "Agregar envase",
//         getByLabel('Monto') (foco al abrir), getByLabel('Cantidad'), getByLabel('Descripción').
//       - Devolver sin ticket (Devolver seña/envase): role="dialog" "Devolver seña o envase",
//         getByLabel('Tipo') ('SENA' | 'ENVASE'), getByLabel('Monto'),
//         getByLabel('Motivo'), getByLabel('PIN del Dueño').
//   - Lector (RN-15): los 4 modales nuevos usan TipoModal = 'ignorar' (indicador-modo = "MODAL");
//     escanear con lector suena error y muestra [data-testid="aviso-lector"] = "Cerrá esta ventana antes de escanear.".
import { expect, test, type Page } from '@playwright/test'
import {
  MS_HUMANO,
  ORIGEN,
  PIN_E2E,
  TXT_CONECTADO,
  abrirEmparejada,
  asegurarProducto,
  asegurarTurnoAbierto,
  contarTonosError,
  escanearConLector,
  leerImpresoraFalsa,
  limpiarTicketSiExiste,
  teclearHumano,
  tonosError,
} from './ayudas'

test.describe.configure({ mode: 'serial' })

const AVISO_MODAL = 'Cerrá esta ventana antes de escanear.'
const PULSO_PIN2 = Buffer.from([0x1b, 0x70, 0x00, 0x19, 0xfa])

const EAN_3000 = '7798001019019'
const EAN_2000 = '7798001019026'
const EAN_7000 = '7798001019033'
const EAN_4000 = '7798001019040'
const EAN_AZUCAR = '7798001019057'

function formatearPesos(centavos: number): string {
  const entero = Math.trunc(centavos / 100)
  const resto = Math.abs(centavos % 100)
  const miles = Math.abs(entero)
    .toString()
    .replace(/\B(?=(\d{3})+(?!\d))/g, '.')
  const signo = centavos < 0 ? '-' : ''
  if (resto === 0) return `${signo}$${miles}`
  return `${signo}$${miles},${String(resto).padStart(2, '0')}`
}

async function pausaHumana(page: Page): Promise<void> {
  await page.waitForTimeout(MS_HUMANO)
}

async function limpiarEstadoCaja(page: Page): Promise<void> {
  await limpiarTicketSiExiste(page)
  await page.request.post('/api/caja/ticket/cliente', {
    headers: { Origin: ORIGEN },
    data: { cliente_id: null },
  })
}

async function prepararCaja(page: Page): Promise<void> {
  await contarTonosError(page)
  await abrirEmparejada(page)
  await asegurarTurnoAbierto(page)
  await limpiarEstadoCaja(page)
  await page.reload()
  await expect(page.getByTestId('resumen-turno')).toBeVisible()
  await expect(page.getByText(TXT_CONECTADO, { exact: true })).toBeVisible()
  await expect(page.getByLabel('Código')).toBeFocused()
}

async function efectivoEsperadoAPI(page: Page): Promise<number> {
  const r = await page.request.get('/api/caja/turno/efectivo-esperado')
  expect(r.status()).toBe(200)
  return ((await r.json()) as { esperado_efectivo_centavos: number }).esperado_efectivo_centavos
}

async function crearClienteAPI(
  page: Page,
  d: { nombre: string; limite_centavos: number; saldo_inicial_centavos: number },
): Promise<{ id: number; saldo_centavos: number }> {
  const r = await page.request.post('/api/clientes', {
    headers: { Origin: ORIGEN },
    data: {
      nombre: d.nombre,
      telefono: null,
      doc_nro: null,
      limite_centavos: d.limite_centavos,
      saldo_inicial_centavos: d.saldo_inicial_centavos,
    },
  })
  expect(r.status(), await r.text()).toBe(201)
  return ((await r.json()) as { cliente: { id: number; saldo_centavos: number } }).cliente
}

async function saldoClienteAPI(page: Page, id: number): Promise<number> {
  const r = await page.request.get(`/api/clientes/${id}`)
  expect(r.status()).toBe(200)
  return ((await r.json()) as { cliente: { saldo_centavos: number } }).cliente.saldo_centavos
}

test.afterAll(async ({ browser }) => {
  const page = await browser.newPage()
  try {
    await abrirEmparejada(page)
    await limpiarEstadoCaja(page)
    const tRes = await page.request.get('/api/caja/turno')
    if (tRes.status() === 200) {
      const { turno } = (await tRes.json()) as { turno: null | { id: number } }
      if (turno !== null) {
        const prev = await page.request.post('/api/caja/turno/cierre-z/previa', {
          headers: { Origin: ORIGEN },
          data: { contado_efectivo_centavos: 0 },
        })
        if (prev.status() === 200) {
          const { esperado_efectivo_centavos } = (await prev.json()) as { esperado_efectivo_centavos: number }
          await page.request.post('/api/caja/turno/cierre-z', {
            headers: { Origin: ORIGEN },
            data: {
              contado_efectivo_centavos: esperado_efectivo_centavos,
              esperado_visto_centavos: esperado_efectivo_centavos,
            },
          })
        }
      }
    }
  } finally {
    await page.close()
  }
})

// RF-27, RN-08, RN-21, HU-17: recargo con E (sin PIN), descuento con D (con PIN),
// líneas AJUSTE en ticket y cascada al suprimir el ítem vinculado con Supr.
test('ajustes: E sin PIN, D con PIN y Supr anula los ajustes vinculados del ítem', async ({ page }) => {
  await prepararCaja(page)
  await asegurarProducto(page, { nombre: 'Mate Cocido T19 A', precioCentavos: 300_000, codigos: [{ codigo: EAN_3000 }] })
  await asegurarProducto(page, { nombre: 'Galletitas T19 B', precioCentavos: 200_000, codigos: [{ codigo: EAN_2000 }] })

  await escanearConLector(page, EAN_3000)
  await expect(page.getByTestId('ticket-total')).toHaveText('$3.000')
  await escanearConLector(page, EAN_2000)
  await expect(page.getByTestId('ticket-total')).toHaveText('$5.000')

  // 1) Recargo con E sobre el ítem seleccionado (Galletitas $2.000 + $500 = $2.500; sin PIN).
  await pausaHumana(page)
  await page.keyboard.press('e')
  const modalRecargo = page.getByRole('dialog', { name: 'Aplicar recargo' })
  await expect(modalRecargo).toBeVisible()
  await expect(page.getByTestId('indicador-modo')).toHaveText('MODAL')
  await expect(modalRecargo.getByLabel('PIN del Dueño')).toHaveCount(0)
  await modalRecargo.getByLabel('Alcance').selectOption('ITEM')
  await modalRecargo.getByLabel('Modo').selectOption('IMPORTE')
  await modalRecargo.getByLabel('Valor').fill('500')
  await modalRecargo.getByRole('button', { name: /Aplicar/ }).click()

  await expect(modalRecargo).toHaveCount(0)
  await expect(page.getByTestId('indicador-modo')).toHaveText('ESCANEO')
  await expect(page.locator('[data-testid="ticket-item"][data-tipo="AJUSTE"]')).toHaveCount(1)
  await expect(page.getByTestId('ticket-total')).toHaveText('$5.500')

  // 2) Descuento con D (10% sobre Galletitas neto $2.500 = -$250): exige PIN del Dueño; rechaza inválido.
  await page.locator('[data-testid="ticket-item"][data-tipo="PRODUCTO"]', { hasText: 'Galletitas T19 B' }).click()
  await pausaHumana(page)
  await page.keyboard.press('d')
  const modalDesc = page.getByRole('dialog', { name: 'Aplicar descuento' })
  await expect(modalDesc).toBeVisible()
  await modalDesc.getByLabel('Alcance').selectOption('ITEM')
  await modalDesc.getByLabel('Modo').selectOption('PORCENTAJE')
  await modalDesc.getByLabel('Valor').fill('10')
  await modalDesc.getByLabel('PIN del Dueño').fill('0000')
  await modalDesc.getByRole('button', { name: /Aplicar/ }).click()
  await expect(modalDesc.getByRole('alert')).toBeVisible()

  await modalDesc.getByLabel('PIN del Dueño').fill(PIN_E2E)
  await modalDesc.getByRole('button', { name: /Aplicar/ }).click()
  await expect(modalDesc).toHaveCount(0)
  await expect(page.locator('[data-testid="ticket-item"][data-tipo="AJUSTE"]')).toHaveCount(2)
  await expect(page.getByTestId('ticket-total')).toHaveText('$5.250')

  // 3) Supr sobre Galletitas T19 B anula sus 2 AJUSTE vinculados; queda solo Mate Cocido ($3.000).
  await page.locator('[data-testid="ticket-item"][data-tipo="PRODUCTO"]', { hasText: 'Galletitas T19 B' }).click()
  await pausaHumana(page)
  await page.keyboard.press('Delete')
  await expect(page.locator('[data-testid="ticket-item"][data-tipo="AJUSTE"]')).toHaveCount(0)
  await expect(page.locator('[data-testid="ticket-item"]')).toHaveCount(1)
  await expect(page.getByTestId('ticket-total')).toHaveText('$3.000')
})

// RF-33, RN-08, RN-21, RN-22, HU-17, CP-41: venta efectivo $10.000 ($7.000 + $3.000),
// devolución parcial del ítem de $3.000 desde Alt+T con motivo y PIN -> Devuelta parcial
// y efectivo esperado en arqueo (F2) y Cierre X baja $3.000.
test('devolución: CP-41 HU-17 efectivo $10.000 → devuelve ítem $3.000 con Alt+T y baja arqueo', async ({ page }) => {
  await prepararCaja(page)
  await asegurarProducto(page, { nombre: 'Café T19 7000', precioCentavos: 700_000, codigos: [{ codigo: EAN_7000 }] })
  await asegurarProducto(page, { nombre: 'Azúcar T19 3000', precioCentavos: 300_000, codigos: [{ codigo: EAN_AZUCAR }] })

  await escanearConLector(page, EAN_7000)
  await escanearConLector(page, EAN_AZUCAR)
  await expect(page.getByTestId('ticket-total')).toHaveText('$10.000')

  await pausaHumana(page)
  await page.keyboard.press(' ')
  const modalCobro = page.getByRole('dialog', { name: 'Cobrar venta' })
  await expect(modalCobro).toBeVisible()
  await pausaHumana(page)
  await page.keyboard.press('1')
  await pausaHumana(page)
  await page.keyboard.press('j')
  await pausaHumana(page)
  await page.keyboard.press('Enter')
  await expect(modalCobro).toHaveCount(0)

  const esperadoAntes = await efectivoEsperadoAPI(page)

  // Arqueo F2 antes de la devolución muestra esperadoAntes.
  await pausaHumana(page)
  await page.keyboard.press('F2')
  const modalF2Antes = page.getByRole('dialog', { name: 'Declaración de caja' })
  await modalF2Antes.getByLabel('Efectivo contado').fill('0')
  await page.keyboard.press('Enter')
  await expect(modalF2Antes.getByTestId('declaracion-esperado')).toHaveText(formatearPesos(esperadoAntes))
  await page.keyboard.press('Escape')
  await expect(modalF2Antes).toHaveCount(0)

  const impresoraDesde = leerImpresoraFalsa().length

  // Alt+T → seleccionar venta reciente → devolver Azúcar ($3.000) con motivo y PIN.
  await pausaHumana(page)
  await page.keyboard.press('Alt+t')
  const modalVentas = page.getByRole('dialog', { name: 'Consultar ventas' })
  await expect(modalVentas).toBeVisible()
  await expect(page.getByTestId('indicador-modo')).toHaveText('MODAL')
  await modalVentas.getByTestId('venta-fila').first().click()

  const detalle = modalVentas.getByTestId('venta-detalle')
  await expect(detalle).toBeVisible()
  await expect(detalle.getByTestId('venta-detalle-estado')).toHaveText('Confirmada')

  const filaAzucar = detalle.getByTestId('devolucion-item').filter({ hasText: 'Azúcar T19 3000' })
  await filaAzucar.getByTestId('devolucion-item-cantidad').fill('1')
  await detalle.getByLabel('Motivo').fill('Paquete roto')
  await detalle.getByLabel('PIN del Dueño').fill(PIN_E2E)
  await detalle.getByTestId('btn-confirmar-devolucion').click()

  await expect(detalle.getByTestId('venta-detalle-estado')).toHaveText('Devuelta parcial')
  await page.keyboard.press('Escape')
  await expect(modalVentas).toHaveCount(0)

  // Efectivo esperado baja $3.000 (300.000 centavos) en API, en arqueo F2 y en Cierre X.
  const esperadoDespues = await efectivoEsperadoAPI(page)
  expect(esperadoDespues).toBe(esperadoAntes - 300_000)

  await expect.poll(() => leerImpresoraFalsa().subarray(impresoraDesde).indexOf(PULSO_PIN2), { timeout: 10_000 }).toBeGreaterThanOrEqual(0)

  await pausaHumana(page)
  await page.keyboard.press('F2')
  const modalF2Despues = page.getByRole('dialog', { name: 'Declaración de caja' })
  await modalF2Despues.getByLabel('Efectivo contado').fill('0')
  await page.keyboard.press('Enter')
  await expect(modalF2Despues.getByTestId('declaracion-esperado')).toHaveText(formatearPesos(esperadoDespues))
  await page.keyboard.press('Escape')

  await pausaHumana(page)
  await page.keyboard.press('x')
  const modalX = page.getByRole('dialog', { name: 'Cierre X' })
  await expect(modalX.getByTestId('resumen-cierre')).toContainText('Devoluciones en efectivo')
  await expect(modalX.getByTestId('resumen-cierre')).not.toContainText('Devoluciones en efectivo$0')
  await page.keyboard.press('Escape')
})

// RF-33, RN-21, RN-22, HU-17: venta fiada → anular desde Alt+T con motivo y PIN →
// estado Anulada y saldo CC actualizado sin mover efectivo de caja.
test('devolución: HU-17 venta fiada anulada desde Alt+T revierte saldo CC sin mover caja', async ({ page }) => {
  await prepararCaja(page)
  await asegurarProducto(page, { nombre: 'Fideos T19 4000', precioCentavos: 400_000, codigos: [{ codigo: EAN_4000 }] })
  const cliente = await crearClienteAPI(page, {
    nombre: `Cliente Anulacion ${Date.now()}`,
    limite_centavos: 5_000_000,
    saldo_inicial_centavos: 0,
  })
  const esperadoInicial = await efectivoEsperadoAPI(page)

  await escanearConLector(page, EAN_4000)
  await expect(page.getByTestId('ticket-total')).toHaveText('$4.000')

  await pausaHumana(page)
  await page.keyboard.press('w')
  const modalW = page.getByRole('dialog', { name: 'Asignar cliente' })
  await teclearHumano(modalW.getByLabel('Buscar cliente'), 'Cliente Anulacion')
  await expect(modalW.getByTestId('cliente-opcion').first()).toBeVisible()
  await page.keyboard.press('Enter')
  await expect(modalW).toHaveCount(0)

  await pausaHumana(page)
  await page.keyboard.press(' ')
  const modalCobro = page.getByRole('dialog', { name: 'Cobrar venta' })
  await pausaHumana(page)
  await page.keyboard.press('5')
  await expect(modalCobro.getByTestId('cobro-fiado')).toBeVisible()
  await pausaHumana(page)
  await page.keyboard.press('Enter')
  await expect(modalCobro).toHaveCount(0)

  expect(await saldoClienteAPI(page, cliente.id)).toBe(400_000)
  expect(await efectivoEsperadoAPI(page)).toBe(esperadoInicial)

  // Alt+T → seleccionar la venta fiada → devolución total con motivo y PIN.
  await pausaHumana(page)
  await page.keyboard.press('Alt+t')
  const modalVentas = page.getByRole('dialog', { name: 'Consultar ventas' })
  await expect(modalVentas).toBeVisible()
  await modalVentas.getByTestId('venta-fila').first().click()

  const detalle = modalVentas.getByTestId('venta-detalle')
  await expect(detalle.getByTestId('venta-detalle-estado')).toHaveText('Confirmada')
  await detalle.getByTestId('devolucion-total').check()
  await detalle.getByLabel('Motivo').fill('Error de carga')
  await detalle.getByLabel('PIN del Dueño').fill(PIN_E2E)
  await detalle.getByTestId('btn-confirmar-devolucion').click()

  await expect(detalle.getByTestId('venta-detalle-estado')).toHaveText('Anulada')
  await page.keyboard.press('Escape')
  await expect(modalVentas).toHaveCount(0)

  expect(await saldoClienteAPI(page, cliente.id)).toBe(0)
  expect(await efectivoEsperadoAPI(page)).toBe(esperadoInicial)
})

// RF-39, RN-21: tecla G abre ModalAbrirCajon, rechaza PIN inválido y con PIN válido confirma y pulsa cajón.
test('cajón: G con PIN del Dueño confirma apertura y envía pulso', async ({ page }) => {
  await prepararCaja(page)
  const impresoraDesde = leerImpresoraFalsa().length

  await pausaHumana(page)
  await page.keyboard.press('g')
  const modalG = page.getByRole('dialog', { name: 'Abrir cajón' })
  await expect(modalG).toBeVisible()
  await expect(page.getByTestId('indicador-modo')).toHaveText('MODAL')
  await expect(modalG.getByLabel('PIN del Dueño')).toBeFocused()

  await modalG.getByLabel('PIN del Dueño').fill('0000')
  await page.keyboard.press('Enter')
  await expect(modalG.getByRole('alert')).toBeVisible()

  await modalG.getByLabel('PIN del Dueño').fill(PIN_E2E)
  await page.keyboard.press('Enter')
  await expect(modalG).toHaveCount(0)
  await expect(page.getByTestId('indicador-modo')).toHaveText('ESCANEO')
  await expect(page.getByTestId('aviso-caja')).toContainText(/caj[oó]n/i)
  await expect.poll(() => leerImpresoraFalsa().subarray(impresoraDesde).indexOf(PULSO_PIN2), { timeout: 10_000 }).toBeGreaterThanOrEqual(0)
})

// RF-35, RN-21, RN-22, HU-17: botones rápidos + Seña y + Envase al ticket, cobro y devolución sin ticket con motivo y PIN.
test('señas y envases: agregar al ticket, cobrar y devolver sin ticket con PIN', async ({ page }) => {
  await prepararCaja(page)
  const esperadoInicial = await efectivoEsperadoAPI(page)

  // + Seña $1.500
  await page.getByTestId('btn-rapido-sena').click()
  const modalSena = page.getByRole('dialog', { name: 'Agregar seña' })
  await expect(modalSena).toBeVisible()
  await expect(modalSena.getByLabel('Monto')).toBeFocused()
  await modalSena.getByLabel('Monto').fill('1500')
  await modalSena.getByLabel('Descripción').fill('Seña cajón')
  await page.keyboard.press('Enter')
  await expect(modalSena).toHaveCount(0)
  await expect(page.locator('[data-testid="ticket-item"][data-tipo="SENA"]')).toHaveCount(1)

  // + Envase x2 a $500 = $1.000
  await page.getByTestId('btn-rapido-envase').click()
  const modalEnvase = page.getByRole('dialog', { name: 'Agregar envase' })
  await expect(modalEnvase).toBeVisible()
  await modalEnvase.getByLabel('Monto').fill('500')
  await modalEnvase.getByLabel('Cantidad').fill('2')
  await page.keyboard.press('Enter')
  await expect(modalEnvase).toHaveCount(0)
  await expect(page.locator('[data-testid="ticket-item"][data-tipo="ENVASE"]')).toHaveCount(1)
  await expect(page.getByTestId('ticket-total')).toHaveText('$2.500')

  // Cobrar en efectivo ($2.500)
  await pausaHumana(page)
  await page.keyboard.press(' ')
  const modalCobro = page.getByRole('dialog', { name: 'Cobrar venta' })
  await pausaHumana(page)
  await page.keyboard.press('1')
  await pausaHumana(page)
  await page.keyboard.press('j')
  await pausaHumana(page)
  await page.keyboard.press('Enter')
  await expect(modalCobro).toHaveCount(0)

  expect(await efectivoEsperadoAPI(page)).toBe(esperadoInicial + 250_000)

  // Devolver envase sin ticket ($1.000) con motivo y PIN → baja efectivo esperado $1.000 y pulsa cajón.
  const impresoraDesde = leerImpresoraFalsa().length
  await page.getByTestId('btn-devolver-sena-envase').click()
  const modalDevSena = page.getByRole('dialog', { name: 'Devolver seña o envase' })
  await expect(modalDevSena).toBeVisible()
  await modalDevSena.getByLabel('Tipo').selectOption('ENVASE')
  await modalDevSena.getByLabel('Monto').fill('1000')
  await modalDevSena.getByLabel('Motivo').fill('Devolvió envases')
  await modalDevSena.getByLabel('PIN del Dueño').fill(PIN_E2E)
  await page.keyboard.press('Enter')
  await expect(modalDevSena).toHaveCount(0)

  await expect(page.getByTestId('aviso-caja')).toBeVisible()
  expect(await efectivoEsperadoAPI(page)).toBe(esperadoInicial + 150_000)
  await expect.poll(() => leerImpresoraFalsa().subarray(impresoraDesde).indexOf(PULSO_PIN2), { timeout: 10_000 }).toBeGreaterThanOrEqual(0)
})

// RF-27, RN-15, RNF-03: los 4 modales nuevos (ajuste E/D, abrir_cajon G, consultar_ventas Alt+T,
// sena_envase) operan en TipoModal = 'ignorar' e ignoran ráfagas del lector con sonido de error.
test('lector RN-15 y RNF-03: los 4 modales nuevos ignoran lecturas con sonido de error sin tráfico externo', async ({ page }) => {
  const ajenas: string[] = []
  page.on('request', (r) => {
    const u = r.url()
    if (!u.startsWith(ORIGEN + '/') && !u.startsWith('ws://127.0.0.1:7171/') && !u.startsWith('data:')) ajenas.push(u)
  })

  await prepararCaja(page)
  await asegurarProducto(page, { nombre: 'Mate Cocido T19 A', precioCentavos: 300_000, codigos: [{ codigo: EAN_3000 }] })
  await escanearConLector(page, EAN_3000)
  await expect(page.getByTestId('ticket-total')).toHaveText('$3.000')

  const aperturas: Array<{ nombre: string; abrir: () => Promise<void> }> = [
    { nombre: 'Aplicar recargo', abrir: async () => page.keyboard.press('e') },
    { nombre: 'Abrir cajón', abrir: async () => page.keyboard.press('g') },
    { nombre: 'Consultar ventas', abrir: async () => page.keyboard.press('Alt+t') },
    { nombre: 'Agregar seña', abrir: async () => page.getByTestId('btn-rapido-sena').click() },
  ]

  for (const m of aperturas) {
    await pausaHumana(page)
    await m.abrir()
    await expect(page.getByRole('dialog', { name: m.nombre })).toBeVisible()
    await expect(page.getByTestId('indicador-modo')).toHaveText('MODAL')

    const errAntes = await tonosError(page)
    await escanearConLector(page, EAN_3000)
    await expect.poll(() => tonosError(page)).toBeGreaterThan(errAntes)
    await expect(page.getByTestId('aviso-lector')).toHaveText(AVISO_MODAL)

    await page.keyboard.press('Escape')
    await expect(page.getByRole('dialog', { name: m.nombre })).toHaveCount(0)
  }

  expect(ajenas).toEqual([])
})
