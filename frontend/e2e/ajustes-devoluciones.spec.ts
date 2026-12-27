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
//           menú «Más» (abrirMas): Seña
//           menú «Más»: Envase
//           menú «Más»: Devolver seña/envase
//   - ModalAjuste.svelte (E / D; T-DIS-04 carril B, como el lienzo):
//       - role="dialog" «Ajuste del ticket» con pestañas (tab) Recargo / Descuento; E y D eligen la inicial.
//       - Píldoras (radio) «Todo el ticket» / «Solo la línea» (solo con una línea elegida) y
//         «Porcentaje» / «Importe»; campo getByLabel('Cuánto') con la unidad adentro.
//       - Descuento: el PIN va en la ventanita «PIN del Dueño» al apretar «Aplicar descuento»; recargo sin PIN.
//       - Errores en role="alert". Enter confirma; Esc/Alt+V cierran.
//   - ModalAbrirCajon.svelte (G):
//       - role="dialog" con nombre "PIN del Dueño" (ventanita del PIN, T-DIS-04 tanda 0).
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
//       - En devoluciones de ventas con medios manuales (TRANSFERENCIA, QR, TARJETA; T-PC1-23):
//         Reparto por medio muestra inputs `#tramo-QR` / `#tramo-TRANSFERENCIA` / `#tramo-TARJETA`
//         con etiqueta `QR` / `Transferencia` / `Tarjeta` (y muestra dichos rótulos en detalle).
//   - ModalSenaEnvase.svelte (T-DIS-04 carril B): role="dialog" «Seña o envase», pestañas Agregar / Devolver
//       (la inicial según el botón), píldoras Seña / Envase, getByLabel('Importe') (foco al abrir).
//       - Agregar: getByLabel('Cantidad') con «Uno menos» / «Uno más», getByLabel('Descripción (opcional)').
//       - Devolver: getByLabel('Motivo'); el PIN va en la ventanita «PIN del Dueño» («Para devolver el envase»).
//   - Lector (RN-15): los 4 modales nuevos usan TipoModal = 'ignorar' (indicador-modo = "MODAL");
//     escanear con lector suena error y muestra [data-testid="aviso-lector"] = "Cerrá esta ventana antes de escanear.".
import { expect, test, type Page } from '@playwright/test'
import {
  ALCANCES_AJUSTE,
  TITULO_ARQUEO,
  TITULO_CLIENTE,
  TITULO_DECLARACION,
  TITULO_VENTAS,
  MS_HUMANO,
  ORIGEN, ORIGEN_WS,
  PIN_E2E,
  abrirEmparejada,
  abrirMas,
  asegurarProducto,
  asegurarTurnoAbierto,
  esperarFacturasConCae,
  prepararCuitFacturable,
  CUIT_FACTURABLE,
  contarTonosError,
  escanearConLector,
  leerImpresoraFalsa,
  limpiarTicketSiExiste,
  teclearHumano,
  ingresarPin,
  LABEL_PIN,
  LINEA_PIN_CAJON,
  LINEA_PIN_ENVASE,
  BOTON_APLICAR_DESCUENTO,
  BOTON_APLICAR_RECARGO,
  LABEL_CUANTO,
  LABEL_IMPORTE,
  LABEL_DESCRIPCION_OPCIONAL,
  NOMBRE_AGREGAR_SENA_ENVASE,
  NOMBRE_DEVOLVER_CON_PIN,
  TITULO_AJUSTE,
  TITULO_SENA_ENVASE,
  TITULO_VENTANA_PIN,
  ventanaPin,
  tonosError,
  esperarConectada, TITULO_COBRO, elegirMedio,  esperadoDelTurno,
} from './ayudas'
import { abrirDevolucion, confirmarDevolucion, elegirMotivo, sumarDevolucion } from './consultas-d'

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
  await esperarConectada(page)
  await expect(page.getByLabel('Código')).toBeFocused()
}

async function efectivoEsperadoAPI(page: Page): Promise<number> {
  return (await esperadoDelTurno(page)).esperado_efectivo_centavos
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
  const modalRecargo = page.getByRole('dialog', { name: TITULO_AJUSTE })
  await expect(modalRecargo).toBeVisible()
  await expect(modalRecargo.getByRole('tab', { name: 'Recargo' })).toHaveAttribute('aria-selected', 'true')
  await expect(page.getByTestId('indicador-modo')).toHaveText(/Lector en pausa|Ventana abierta/)
  await expect(modalRecargo.getByTestId('ajuste-pin')).toHaveCount(0)
  await modalRecargo.getByRole('radio', { name: ALCANCES_AJUSTE[1] }).check()
  await modalRecargo.getByRole('radio', { name: '$', exact: true }).click()
  await modalRecargo.getByLabel(LABEL_CUANTO).fill('500')
  await expect(modalRecargo.getByLabel(LABEL_CUANTO)).toHaveValue('$500')
  // «Nuevo total» del backend (POST /ajustes/previa): $5.000 + $500.
  await expect(modalRecargo.getByTestId('ajuste-previa-cuenta')).toHaveText('Recargo de $500')
  await expect(modalRecargo.getByTestId('ajuste-nuevo-total')).toHaveText('Nuevo total $5.500')
  await modalRecargo.getByRole('button', { name: BOTON_APLICAR_RECARGO, exact: true }).click()
  await expect(ventanaPin(page)).toHaveCount(0)

  await expect(modalRecargo).toHaveCount(0)
  await expect(page.getByTestId('indicador-modo')).toHaveText('Modo Escaneo')
  await expect(page.locator('[data-testid="ticket-item"][data-tipo="AJUSTE"]')).toHaveCount(1)
  await expect(page.getByTestId('ticket-total')).toHaveText('$5.500')

  // 2) Descuento con D (10% sobre Galletitas neto $2.500 = -$250): exige PIN del Dueño; rechaza inválido.
  await page.locator('[data-testid="ticket-item"][data-tipo="PRODUCTO"]', { hasText: 'Galletitas T19 B' }).click()
  await pausaHumana(page)
  await page.keyboard.press('d')
  const modalDesc = page.getByRole('dialog', { name: TITULO_AJUSTE })
  await expect(modalDesc).toBeVisible()
  await expect(modalDesc.getByRole('tab', { name: 'Descuento' })).toHaveAttribute('aria-selected', 'true')
  await expect(modalDesc.getByText('El descuento pide el PIN del Dueño.')).toBeVisible()
  await modalDesc.getByRole('radio', { name: ALCANCES_AJUSTE[1] }).check()
  await modalDesc.getByRole('radio', { name: '%', exact: true }).click()
  await modalDesc.getByLabel(LABEL_CUANTO).fill('10')
  await expect(modalDesc.getByLabel(LABEL_CUANTO)).toHaveValue('10')
  await expect(modalDesc.getByTestId('ajuste-nuevo-total')).toHaveText('Nuevo total $5.250')
  const campoPin = modalDesc.getByTestId('ajuste-pin')
  const aplicar = modalDesc.getByRole('button', { name: BOTON_APLICAR_DESCUENTO, exact: true })
  // Un error que no es del PIN (acá, el total cambió) se ve en la ventana, con lo tecleado intacto.
  await page.route('**/api/caja/ticket/ajustes', (r) =>
    r.request().method() === 'POST'
      ? r.fulfill({ status: 409, contentType: 'application/json', body: JSON.stringify({ error: { codigo: 'ajuste_supera_total', mensaje: 'El descuento supera el total del ticket.' } }) })
      : r.fallback(),
  { times: 1 })
  await campoPin.fill(PIN_E2E)
  await aplicar.click()
  await expect(modalDesc.getByRole('alert')).toHaveText('El descuento supera el total del ticket.')
  await expect(modalDesc.getByLabel(LABEL_CUANTO)).toHaveValue('10')
  await expect(page.locator('[data-testid="ticket-item"][data-tipo="AJUSTE"]')).toHaveCount(1)
  // PIN incorrecto: queda en la ventana y el campo se vacía.
  await campoPin.fill('0000')
  await aplicar.click()
  await expect(modalDesc.getByRole('alert')).toBeVisible()
  await expect(campoPin).toHaveValue('')
  await expect(page.locator('[data-testid="ticket-item"][data-tipo="AJUSTE"]')).toHaveCount(1)

  await campoPin.fill(PIN_E2E)
  await page.keyboard.press('Enter')
  await expect(modalDesc).toHaveCount(0)
  await expect(page.locator('[data-testid="ticket-item"][data-tipo="AJUSTE"]')).toHaveCount(2)
  await expect(page.getByTestId('ticket-total')).toHaveText('$5.250')
  // U-041 y U-036: cada ajuste dice a qué se le hizo, sin cantidad ni la palabra «AJUSTE».
  const ajustes = page.locator('[data-testid="ticket-item"][data-tipo="AJUSTE"]')
  await expect(ajustes.filter({ hasText: 'Descuento' }).getByTestId('item-nombre')).toHaveText('Descuento en Galletitas T19 B')
  await expect(ajustes.filter({ hasText: 'Recargo' }).getByTestId('item-nombre')).toHaveText(/^Recargo (en Galletitas T19 B|al ticket)$/)
  await expect(ajustes.getByTestId('item-cantidad')).toHaveText(['', ''])
  await expect(ajustes.first()).not.toContainText('AJUSTE')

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
  const modalCobro = page.getByRole('dialog', { name: TITULO_COBRO })
  await expect(modalCobro).toBeVisible()
  await pausaHumana(page)
  await elegirMedio(page, 'EFECTIVO')
  await pausaHumana(page)
  await page.keyboard.press('j')
  await pausaHumana(page)
  await page.keyboard.press('Enter')
  await expect(modalCobro).toHaveCount(0)

  const esperadoAntes = await efectivoEsperadoAPI(page)

  // Arqueo F2 antes de la devolución muestra esperadoAntes.
  await pausaHumana(page)
  await page.keyboard.press('F2')
  const modalF2Antes = page.getByRole('dialog', { name: TITULO_ARQUEO })
  await page.getByRole('dialog', { name: TITULO_DECLARACION }).getByLabel('Monedas', { exact: true }).fill('0')
  await page.keyboard.press('Enter')
  await expect(modalF2Antes.getByTestId('declaracion-esperado')).toHaveText(formatearPesos(esperadoAntes))
  await page.keyboard.press('Escape')
  await expect(modalF2Antes).toHaveCount(0)

  const impresoraDesde = leerImpresoraFalsa().length

  // Alt+T → seleccionar venta reciente → devolver Azúcar ($3.000) con motivo y PIN.
  await pausaHumana(page)
  await page.keyboard.press('Alt+t')
  const modalVentas = page.getByRole('dialog', { name: TITULO_VENTAS })
  await expect(modalVentas).toBeVisible()
  await expect(page.getByTestId('indicador-modo')).toHaveText(/Lector en pausa|Ventana abierta/)
  await modalVentas.getByTestId('venta-fila').first().click()

  const detalle = modalVentas.getByTestId('venta-detalle')
  await expect(detalle).toBeVisible()
  await expect(detalle.getByTestId('venta-detalle-estado')).toHaveText('Confirmada')

  const dev = await abrirDevolucion(page)
  await sumarDevolucion(dev, 'Azúcar T19 3000')
  await expect(dev.getByTestId('devolucion-resumen')).toHaveText(/^Devolvele en efectivo\s*\$3\.000\s*$/)
  await elegirMotivo(dev, 'Otro', 'Paquete roto')
  await confirmarDevolucion(page, dev)
  await expect(dev).toHaveCount(0)

  await expect(detalle.getByTestId('venta-detalle-estado')).toHaveText('Devuelta parcial')
  await page.keyboard.press('Escape')
  await expect(modalVentas).toHaveCount(0)

  // Efectivo esperado baja $3.000 (300.000 centavos) en API, en arqueo F2 y en Cierre X.
  const esperadoDespues = await efectivoEsperadoAPI(page)
  expect(esperadoDespues).toBe(esperadoAntes - 300_000)

  await expect.poll(() => leerImpresoraFalsa().subarray(impresoraDesde).indexOf(PULSO_PIN2), { timeout: 10_000 }).toBeGreaterThanOrEqual(0)

  await pausaHumana(page)
  await page.keyboard.press('F2')
  const modalF2Despues = page.getByRole('dialog', { name: TITULO_ARQUEO })
  await page.getByRole('dialog', { name: TITULO_DECLARACION }).getByLabel('Monedas', { exact: true }).fill('0')
  await page.keyboard.press('Enter')
  await expect(modalF2Despues.getByTestId('declaracion-esperado')).toHaveText(formatearPesos(esperadoDespues))
  await page.keyboard.press('Escape')

  await pausaHumana(page)
  await page.keyboard.press('x')
  const modalX = page.getByRole('dialog', { name: 'Cómo va el turno' })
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
  const modalW = page.getByRole('dialog', { name: TITULO_CLIENTE })
  await teclearHumano(modalW.getByLabel('Buscar cliente'), 'Cliente Anulacion')
  await expect(modalW.getByTestId('cliente-opcion').first()).toBeVisible()
  await page.keyboard.press('Enter')
  await expect(modalW).toHaveCount(0)

  await pausaHumana(page)
  await page.keyboard.press(' ')
  const modalCobro = page.getByRole('dialog', { name: TITULO_COBRO })
  await pausaHumana(page)
  await elegirMedio(page, 'FIADO')
  await expect(modalCobro.getByTestId('cobro-fiado')).toBeVisible()
  await pausaHumana(page)
  await page.keyboard.press('Enter')
  await expect(modalCobro).toHaveCount(0)

  expect(await saldoClienteAPI(page, cliente.id)).toBe(400_000)
  expect(await efectivoEsperadoAPI(page)).toBe(esperadoInicial)

  // Alt+T → seleccionar la venta fiada → devolución total con motivo y PIN.
  await pausaHumana(page)
  await page.keyboard.press('Alt+t')
  const modalVentas = page.getByRole('dialog', { name: TITULO_VENTAS })
  await expect(modalVentas).toBeVisible()
  await modalVentas.getByTestId('venta-fila').first().click()

  const detalle = modalVentas.getByTestId('venta-detalle')
  await expect(detalle.getByTestId('venta-detalle-estado')).toHaveText('Confirmada')
  const dev = await abrirDevolucion(page, 'anular')
  await expect(dev.getByTestId('devolucion-resumen')).toContainText('cuenta del cliente')
  await elegirMotivo(dev, 'Otro', 'Error de carga')
  await confirmarDevolucion(page, dev)
  await expect(dev).toHaveCount(0)

  await expect(detalle.getByTestId('venta-detalle-estado')).toHaveText('Anulada')
  await page.keyboard.press('Escape')
  await expect(modalVentas).toHaveCount(0)

  expect(await saldoClienteAPI(page, cliente.id)).toBe(0)
  expect(await efectivoEsperadoAPI(page)).toBe(esperadoInicial)
})

// RF-39, RN-21: tecla G abre la ventanita del PIN del Dueño (T-DIS-04 tanda 0, decisión 3), rechaza un PIN
// incorrecto (queda abierta con el error) y con el PIN válido abre el cajón y envía el pulso.
test('cajón: G con PIN del Dueño confirma apertura y envía pulso', async ({ page }) => {
  await prepararCaja(page)
  const impresoraDesde = leerImpresoraFalsa().length

  await pausaHumana(page)
  await page.keyboard.press('g')
  const modalG = ventanaPin(page)
  await expect(modalG).toBeVisible()
  await expect(modalG.getByTestId('ventana-pin-linea')).toHaveText(LINEA_PIN_CAJON)
  await expect(page.getByTestId('indicador-modo')).toHaveText(/Lector en pausa|Ventana abierta/)

  await ingresarPin(page, '0000')
  await expect(modalG.getByRole('alert')).toBeVisible()
  await expect(modalG.getByLabel(LABEL_PIN)).toHaveValue('')

  await ingresarPin(page, PIN_E2E)
  await expect(modalG).toHaveCount(0)
  await expect(page.getByTestId('indicador-modo')).toHaveText('Modo Escaneo')
  // U-003: es una buena noticia (verde, con ✕ y sin «Cerrar») y se va sola con la próxima lectura.
  const aviso = page.getByTestId('aviso-caja-info')
  await expect(aviso).toContainText('Cajón abierto.')
  await expect(aviso.getByRole('button', { name: 'Cerrar', exact: true })).toHaveCount(0)
  await expect(aviso.getByRole('button', { name: 'Cerrar aviso' })).toBeVisible()
  await expect(page.getByTestId('aviso-caja')).toHaveCount(0)
  await expect.poll(() => leerImpresoraFalsa().subarray(impresoraDesde).indexOf(PULSO_PIN2), { timeout: 10_000 }).toBeGreaterThanOrEqual(0)
  await asegurarProducto(page, { nombre: 'Azúcar T19 3000', precioCentavos: 300_000, codigos: [{ codigo: EAN_AZUCAR }] })
  await escanearConLector(page, EAN_AZUCAR)
  await expect(page.getByTestId('ticket-total')).toHaveText('$3.000')
  await expect(aviso).toHaveCount(0)
})

// RF-35, RN-21, RN-22, HU-17: botones rápidos + Seña y + Envase al ticket, cobro y devolución sin ticket con motivo y PIN.
test('señas y envases: agregar al ticket, cobrar y devolver sin ticket con PIN', async ({ page }) => {
  await prepararCaja(page)
  const esperadoInicial = await efectivoEsperadoAPI(page)

  // + Seña $1.500 (abre en «Recibís la plata» · Seña).
  await abrirMas(page, 'sena')
  const modalSena = page.getByRole('dialog', { name: TITULO_SENA_ENVASE })
  await expect(modalSena).toBeVisible()
  await expect(modalSena.getByRole('tab', { name: 'Recibís la plata' })).toHaveAttribute('aria-selected', 'true')
  await expect(modalSena.getByLabel(LABEL_IMPORTE)).toBeFocused()
  await modalSena.getByLabel(LABEL_IMPORTE).fill('1500')
  await modalSena.getByLabel(LABEL_DESCRIPCION_OPCIONAL).fill('Seña cajón')
  await expect(modalSena.getByRole('button', { name: NOMBRE_AGREGAR_SENA_ENVASE })).toHaveText('Agregar al ticket')
  await page.keyboard.press('Enter')
  await expect(modalSena).toHaveCount(0)
  await expect(page.locator('[data-testid="ticket-item"][data-tipo="SENA"]')).toHaveCount(1)

  // + Envase x2 a $500 = $1.000.
  await abrirMas(page, 'envase')
  const modalEnvase = page.getByRole('dialog', { name: TITULO_SENA_ENVASE })
  await expect(modalEnvase).toBeVisible()
  await modalEnvase.getByLabel(LABEL_IMPORTE).fill('500')
  await modalEnvase.getByLabel('Cantidad').fill('2')
  await expect(modalEnvase.getByLabel('Cantidad')).toHaveValue('2')
  await page.keyboard.press('Enter')
  await expect(modalEnvase).toHaveCount(0)
  await expect(page.locator('[data-testid="ticket-item"][data-tipo="ENVASE"]')).toHaveCount(1)
  await expect(page.getByTestId('ticket-total')).toHaveText('$2.500')

  // Cobrar en efectivo ($2.500)
  await pausaHumana(page)
  await page.keyboard.press(' ')
  const modalCobro = page.getByRole('dialog', { name: TITULO_COBRO })
  await pausaHumana(page)
  await elegirMedio(page, 'EFECTIVO')
  await pausaHumana(page)
  await page.keyboard.press('j')
  await pausaHumana(page)
  await page.keyboard.press('Enter')
  await expect(modalCobro).toHaveCount(0)

  expect(await efectivoEsperadoAPI(page)).toBe(esperadoInicial + 250_000)

  // Devolver envase sin ticket ($1.000) con motivo y PIN → baja efectivo esperado $1.000 y pulsa cajón.
  const impresoraDesde = leerImpresoraFalsa().length
  await abrirMas(page, 'devolver-sena-envase')
  const modalDevSena = page.getByRole('dialog', { name: TITULO_SENA_ENVASE })
  await expect(modalDevSena).toBeVisible()
  await expect(modalDevSena.getByRole('tab', { name: 'La devolvés' })).toHaveAttribute('aria-selected', 'true')
  await modalDevSena.getByLabel(LABEL_DESCRIPCION_OPCIONAL).fill('Envase')
  await modalDevSena.getByLabel(LABEL_IMPORTE).fill('1000')
  await modalDevSena.getByLabel('Motivo').fill('Devolvió envases')
  await expect(modalDevSena.getByRole('button', { name: NOMBRE_DEVOLVER_CON_PIN })).toHaveText('Devolver $1.000')
  await page.keyboard.press('Enter')
  const vPin = ventanaPin(page)
  await expect(vPin.getByTestId('ventana-pin-linea')).toHaveText(LINEA_PIN_ENVASE)
  // PIN incorrecto: queda en la ventanita; no se devuelve nada.
  await ingresarPin(page, '0000')
  await expect(vPin.getByRole('alert')).toBeVisible()
  expect(await efectivoEsperadoAPI(page)).toBe(esperadoInicial + 250_000)
  await ingresarPin(page, PIN_E2E)
  await expect(vPin).toHaveCount(0)
  await expect(modalDevSena).toHaveCount(0)

  await expect(page.getByTestId('aviso-caja-info')).toContainText(/devuelt[oa]: \$/)
  expect(await efectivoEsperadoAPI(page)).toBe(esperadoInicial + 150_000)
  await expect.poll(() => leerImpresoraFalsa().subarray(impresoraDesde).indexOf(PULSO_PIN2), { timeout: 10_000 }).toBeGreaterThanOrEqual(0)
})

// RF-27, RN-15, RNF-03: los 4 modales nuevos (ajuste E/D, abrir_cajon G, consultar_ventas Alt+T,
// sena_envase) operan en TipoModal = 'ignorar' e ignoran ráfagas del lector con sonido de error.
test('lector RN-15 y RNF-03: los 4 modales nuevos ignoran lecturas con sonido de error sin tráfico externo', async ({ page }) => {
  const ajenas: string[] = []
  page.on('request', (r) => {
    const u = r.url()
    if (!u.startsWith(ORIGEN + '/') && !u.startsWith(ORIGEN_WS + '/') && !u.startsWith('data:')) ajenas.push(u)
  })

  await prepararCaja(page)
  await asegurarProducto(page, { nombre: 'Mate Cocido T19 A', precioCentavos: 300_000, codigos: [{ codigo: EAN_3000 }] })
  await escanearConLector(page, EAN_3000)
  await expect(page.getByTestId('ticket-total')).toHaveText('$3.000')

  const aperturas: Array<{ nombre: string; abrir: () => Promise<void> }> = [
    { nombre: TITULO_AJUSTE, abrir: async () => page.keyboard.press('e') },
    { nombre: TITULO_VENTANA_PIN, abrir: async () => page.keyboard.press('g') },
    { nombre: TITULO_VENTAS, abrir: async () => page.keyboard.press('Alt+t') },
    { nombre: TITULO_SENA_ENVASE, abrir: async () => abrirMas(page, 'sena') },
  ]

  for (const m of aperturas) {
    await pausaHumana(page)
    await m.abrir()
    await expect(page.getByRole('dialog', { name: m.nombre })).toBeVisible()
    await expect(page.getByTestId('indicador-modo')).toHaveText(/Lector en pausa|Ventana abierta/)

    const errAntes = await tonosError(page)
    await escanearConLector(page, EAN_3000)
    await expect.poll(() => tonosError(page)).toBeGreaterThan(errAntes)
    await expect(page.getByTestId('aviso-lector')).toHaveText(AVISO_MODAL)

    await page.keyboard.press('Escape')
    await expect(page.getByRole('dialog', { name: m.nombre })).toHaveCount(0)
  }

  expect(ajenas).toEqual([])
})

async function asegurarCuentaDevAPI(
  page: Page,
  d: { cuit: string; nombre: string; terminal_id?: string | null; admite_qr: boolean; admite_tarjeta: boolean },
): Promise<number> {
  const res = await page.request.get('/api/cuentas-cobro?incluir_bajas=1')
  expect(res.status()).toBe(200)
  const { cuentas } = (await res.json()) as { cuentas: Array<{ id: number; nombre: string; activo: boolean }> }
  const existe = cuentas.find((c) => c.nombre === d.nombre)
  if (existe) {
    if (!existe.activo) {
      const ra = await page.request.post(`/api/cuentas-cobro/${existe.id}/reactivar`, {
        headers: { Origin: ORIGEN },
        data: { pin: PIN_E2E },
      })
      expect(ra.status(), await ra.text()).toBe(200)
    }
    return existe.id
  }
  const cr = await page.request.post('/api/cuentas-cobro', {
    headers: { Origin: ORIGEN },
    data: {
      cuit: d.cuit,
      tipo: 'MANUAL',
      nombre: d.nombre,
      alias: null,
      cvu: null,
      terminal_id: d.terminal_id ?? null,
      admite_transferencia: false,
      admite_qr: d.admite_qr,
      admite_tarjeta: d.admite_tarjeta,
      pin: PIN_E2E,
    },
  })
  expect(cr.status(), await cr.text()).toBe(201)
  return ((await cr.json()) as { cuenta: { id: number } }).cuenta.id
}

async function bajarCuentaDevAPI(page: Page, id: number): Promise<void> {
  await page.request.post(`/api/cuentas-cobro/${id}/baja`, {
    headers: { Origin: ORIGEN },
    data: { pin: PIN_E2E },
  })
}

async function venderDevAPI(page: Page, eans: string[], pagos: unknown[]): Promise<number> {
  for (const ean of eans) {
    const e = await page.request.post('/api/caja/ticket/escanear', {
      headers: { Origin: ORIGEN },
      data: { codigo: ean, origen: 'teclado', multiplicador: 1, importe_centavos: null },
    })
    expect(e.status(), await e.text()).toBe(200)
  }
  const c = await page.request.post('/api/caja/ticket/cobrar', {
    headers: { Origin: ORIGEN },
    data: { pagos, imprimir: false },
  })
  expect(c.status(), await c.text()).toBe(200)
  return ((await c.json()) as { venta: { id: number } }).venta.id
}

// RF-33, RF-53, RN-04, RN-08, RN-21, RN-22 @PC-1: devolución total de venta con
// Tarjeta Manual (+ recargo AJUSTE) y devolución parcial por QR manual desde Alt+T,
// sin abrir cajón y con descenso del remanente por medio.
test('tarjetaConciliadaEnZ_YDevolucion: devolución Alt+T por Tarjeta Manual y QR manual sin abrir cajón', async ({
  page,
}) => {
  await prepararCaja(page)
  // Con pago digital la devolución exige punto de venta (409 falta_punto_venta): CUIT sembrado con certificado, WSFE falso.
  const cuit = CUIT_FACTURABLE
  await prepararCuitFacturable(page, cuit)
  const sufijo = Date.now()
  const cuentaQRId = await asegurarCuentaDevAPI(page, {
    cuit,
    nombre: `Cuenta QR Dev ${sufijo}`,
    admite_qr: true,
    admite_tarjeta: false,
  })
  const cuentaTarjetaId = await asegurarCuentaDevAPI(page, {
    cuit,
    nombre: `Posnet Dev ${sufijo}`,
    terminal_id: 'TERM-DEV',
    admite_qr: false,
    admite_tarjeta: true,
  })

  try {
    const ean10000 = '7798001023215'
    await asegurarProducto(page, { nombre: 'Vino Caja Dev', precioCentavos: 1_000_000, codigos: [{ codigo: ean10000 }] })
    await asegurarProducto(page, { nombre: 'Café T19 7000', precioCentavos: 700_000, codigos: [{ codigo: EAN_7000 }] })
    await asegurarProducto(page, { nombre: 'Azúcar T19 3000', precioCentavos: 300_000, codigos: [{ codigo: EAN_AZUCAR }] })

    // 1) Venta cobrada con Tarjeta Manual ($10.000 + 10% recargo = $11.000) -> devolución total (Anulada, sin cajón).
    const ventaTarjetaId = await venderDevAPI(
      page,
      [ean10000],
      [
        {
          medio: 'TARJETA',
          monto_centavos: 1_000_000,
          cuenta_cobro_id: cuentaTarjetaId,
          marca_tarjeta: 'Visa',
          cuotas: 3,
          recargo_pb: 1000,
          lote: 'D001',
          cupon: `DEV-${sufijo}`,
        },
      ],
    )

    await esperarFacturasConCae(page, ventaTarjetaId, 1)

    // 2) Venta mixta Efectivo ($4.000) + QR ($6.000) -> devolución parcial de $3.000 por QR (sin cajón).
    const ventaMixtaId = await venderDevAPI(
      page,
      [EAN_7000, EAN_AZUCAR],
      [
        { medio: 'EFECTIVO', monto_centavos: 400_000, efectivo_recibido_centavos: 400_000 },
        { medio: 'QR', monto_centavos: 600_000, cuenta_cobro_id: cuentaQRId },
      ],
    )

    await esperarFacturasConCae(page, ventaMixtaId, 1)

    const esperadoAntes = await efectivoEsperadoAPI(page)
    const impresoraDesde = leerImpresoraFalsa().length

    await pausaHumana(page)
    await page.keyboard.press('Alt+t')
    const modalVentas = page.getByRole('dialog', { name: TITULO_VENTAS })
    await expect(modalVentas).toBeVisible()

    // Devolución total de la venta con Tarjeta Manual.
    await modalVentas.locator(`[data-testid="venta-fila"][data-venta-id="${ventaTarjetaId}"]`).click()
    const detalle = modalVentas.getByTestId('venta-detalle')
    await expect(detalle).toBeVisible()
    // T-DIS-04 carril D: el medio va en la columna «Medio» de la fila.
    await expect(modalVentas.locator(`[data-testid="venta-fila"][data-venta-id="${ventaTarjetaId}"]`)).toContainText('Tarjeta')
    await expect(detalle).toContainText('$11.000')
    const devTarjeta = await abrirDevolucion(page, 'anular')
    await elegirMotivo(devTarjeta, 'Otro', 'Anulación tarjeta manual')
    await confirmarDevolucion(page, devTarjeta)
    await expect(devTarjeta).toHaveCount(0)
    await expect(detalle.getByTestId('venta-detalle-estado')).toHaveText('Anulada')

    // Devolución parcial por QR de la venta mixta ($3.000 Azúcar).
    await modalVentas.locator(`[data-testid="venta-fila"][data-venta-id="${ventaMixtaId}"]`).click()
    await expect(detalle.getByTestId('venta-detalle-estado')).toHaveText('Confirmada')
    const devQR = await abrirDevolucion(page)
    await sumarDevolucion(devQR, 'Azúcar T19 3000')
    await expect(devQR.locator('#tramo-QR')).toBeVisible()
    await devQR.locator('#tramo-QR').fill('3000')
    await elegirMotivo(devQR, 'Otro', 'Reintegro por QR')

    const devRespPromise = page.waitForResponse(
      (r) => r.url().endsWith(`/api/ventas/${ventaMixtaId}/devoluciones`) && r.request().method() === 'POST',
    )
    // ADR 0133: el PIN de la devolución anterior dejó al Dueño verificado; ya no hay campo.
    await expect(devQR.getByLabel(LABEL_PIN)).toHaveCount(0)
    await devQR.getByTestId('btn-confirmar-devolucion').click()
    const devResp = await devRespPromise
    expect(devResp.status()).toBe(201)
    expect((await devResp.json()) as { abrir_cajon: boolean }).toMatchObject({ abrir_cajon: false })

    await expect(detalle.getByTestId('venta-detalle-estado')).toHaveText('Devuelta parcial')
    await page.keyboard.press('Escape')
    await expect(modalVentas).toHaveCount(0)

    // Ninguna devolución digital abrió el cajón ni modificó el efectivo esperado.
    await page.waitForTimeout(400)
    expect(leerImpresoraFalsa().subarray(impresoraDesde).indexOf(PULSO_PIN2)).toBe(-1)
    expect(await efectivoEsperadoAPI(page)).toBe(esperadoAntes)
  } finally {
    await bajarCuentaDevAPI(page, cuentaQRId)
    await bajarCuentaDevAPI(page, cuentaTarjetaId)
  }
})
