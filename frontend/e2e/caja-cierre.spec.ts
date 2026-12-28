// Caja IX: movimientos y cierres de caja (T-PC1-18). R retiro, Alt+I ingreso
// de valores, Y pago a proveedor (con alta rápida), F2 declaración (arqueo
// ciego, no guarda), X Cierre X (sin esperado; Enter imprime), Z Cierre Z
// (contado → diferencia → confirmación → cierra, imprime y avisa los tickets
// en espera), F6 reimpresión de cierres. Backend e2e con adaptadores falsos e
// impresora falsa (POS_IMPRESORA=falso → <POS_DIR_DATOS>/impresora-falsa.bin);
// nunca la impresora real.
// RF-20, RF-27, RF-39 (propuesta 0009), RF-50, RF-69, RN-13, RN-15, RN-21,
// RN-22, CP-15 (retiro), CP-45, @PC-1 HU-06 (parcial), HU-18, HU-20, RNF-03,
// ADR 0018, ADR 0019, criterio «Z con diferencia calculada», supuestos 1, 2,
// 6, 10, 12 y 13 de docs/tareas/T-PC1-18/02-plan.md.
//
// Contrato de pantalla que asume la spec (CajaPC.svelte y los modales nuevos):
//   - Títulos (hueco 17 a): role="dialog" con nombre "Retiro de caja" (R),
//     "Ingreso a caja" (Alt+I), "Pago a proveedor" (Y), "Contá el efectivo del cajón"
//     (F2 y Z), "Cierre X" (X), "Reimprimir cierre" (F6). Con
//     cualquiera abierto, indicador-modo = "MODAL"; Esc / Alt+V cierran sin
//     pedir nada y vuelven a "ESCANEO" sin tocar el ticket.
//   - ModalMovimientoCaja (R / Alt+I): campo "Monto" (foco al abrir) y campo
//     "Concepto"; Enter confirma (POST /api/caja/movimientos) y cierra el
//     modal; el error del backend se ve dentro del modal (role="alert").
//   - ModalPagoProveedor (Y): campo "Buscar proveedor" (foco al abrir) que
//     filtra filas data-testid="proveedor-fila" (aria-selected="true" la
//     resaltada; ↑/↓ mueven); Enter sobre la lista elige la resaltada y la
//     muestra en data-testid="proveedor-elegido" con el foco en "Monto".
//     Botón "Nuevo proveedor" → campo "Nombre del proveedor" (foco); Enter
//     hace POST /api/proveedores y deja el proveedor elegido (foco en "Monto");
//     un nombre repetido muestra el mensaje del backend (role="alert").
//     Campos "Monto" y "Concepto"; Enter con proveedor elegido y monto confirma.
//   - ModalDeclaracion (F2 y Z; T-DIS-04 carril C, como el lienzo):
//       paso 1 «Contá el efectivo del cajón»: tabla por billete (campos "Billetes de $20.000" … "Billetes de $100"
//               y "Monedas", importe); foco en el primero; no muestra el esperado. Enter pasa a la fila siguiente;
//               Enter en "Monedas" (o «Declarar» / «Seguir») → POST /api/caja/turno/cierre-z/previa con el total.
//       F2, paso 2 «Resultado del conteo»: data-testid="declaracion-esperado" ("$30.000"),
//               data-testid="declaracion-contado", data-testid="declaracion-diferencia"
//               ("Sin diferencia" / "Faltan $200" / "Sobran $100") y el resumen (data-testid="resumen-cierre").
//               Enter o Esc cierran; no guarda nada.
//       Z, paso 2 «Cierre del turno»: lo mismo, la nota "Cerrar el turno no se puede deshacer." y el botón
//               «Cerrar turno (cierre Z)» (Enter no cierra, T-PC6-14) → POST /api/caja/turno/cierre-z → cierra el modal, la caja
//               queda "Sin turno abierto". Si hay tickets en espera, antes de cerrar avisa "Hay 1 ticket en espera. Al
//               cerrar se cancela." (data-testid="cierre-aviso-espera"); el cierre los cancela (los que tienen plata
//               cobrada sin cerrar pasan al turno siguiente).
//               409 esperado_cambio → resumen actualizado y el mensaje del backend (role="alert"); no cierra hasta
//               confirmar de nuevo. Esc vuelve al conteo.
//   - Z con un ticket en curso con ítems: no abre el modal; aviso
//     "Cobrá, cancelá o poné en espera el ticket antes de cerrar." (role="alert").
//   - ModalCierreX (X): POST /api/caja/turno/cierre-x {imprimir:false, hasta:null}
//     al abrir; data-testid="resumen-cierre" con totales por medio y del cajón (sin lista de movimientos). Ningún
//     texto "esperado", "diferencia" ni "contado" (sin «Debería haber»). Enter → POST cierre-x
//     {imprimir:true, hasta:<el hasta de lo que se vio>} y cierra; Esc cierra sin imprimir.
//   - ModalReimprimirCierre (F6, con o sin turno): filas data-testid="cierre-fila"
//     (más reciente primero, aria-selected="true" la resaltada, data-turno="<turno>"); ↑/↓ mueven; Enter → POST /api/caja/cierres/{turno}/reimprimir
//     y cierra el modal.
//   - ResumenCierre (X / F2 / Z):
//       filas [data-testid="cierre-medio-<Medio>"], una por medio y cuenta (nombre, ventas, lotes e importe).
//   - Conciliación de lotes en Cierre Z (T-PC1-23):
//       en paso 2 de ModalDeclaracion (modo 'cierre_z') cuando hay lotes de tarjeta:
//       botón [data-testid="lote-anotar"] y después [data-testid="conciliacion-lotes"] con filas [data-testid="conciliacion-lote-fila"],
//       input [data-testid="lote-declarado-input"] y checkbox [data-testid="lote-conciliado-check"].
//       Diferencias y lotes pendientes no bloquean el cierre Z.
//   - Lector (RN-15): en todos esos modales una lectura se ignora con sonido de
//     error y data-testid="aviso-lector" = "Cerrá esta ventana antes de escanear.".
//
// Bytes que se buscan en el archivo (config/impresora.json: 48 columnas,
// pin 2; golden en testdata/escpos/): pulso ESC p 0 25 250; "Nº" = N + 0xA7 y
// "Ó" = 0xE0 en PC858.
import { randomUUID } from 'node:crypto'
import { expect, test, type Locator, type Page } from '@playwright/test'
import {
  EAN_COCA,
  MS_HUMANO,
  ORIGEN, ORIGEN_WS,
  PIN_E2E,
  abrirEmparejada,
  asegurarCocaCola,
  asegurarProducto,
  asegurarTurnoAbierto,
  contarTonosError,
  escanearConLector,
  leerImpresoraFalsa,
  limpiarTicketSiExiste,
  tonosError,
  cerrarTurnoPorAPI,
  turnoAbiertoId,
  esperarConectada, LABEL_RECIBIDO, TITULO_COBRO, elegirMedio,
  cerrarTurnoZ, fijarBackupZ, TITULO_ARQUEO, TITULO_CIERRE_Z, TITULO_DECLARACION,
  BOTON_NUEVO_PROVEEDOR, LABEL_FONDO_FIJO, LABEL_IMPORTE, TESTID_CERRAR_VENTANA, TITULO_ABRIR_TURNO, TITULO_MOVIMIENTO, TITULO_PAGO_PROVEEDOR, TITULO_REIMPRIMIR_CIERRE,
  terminarZ,
  esperadoDelTurno,
} from './ayudas'
import { bajarCajeros } from './ayudas'

test.describe.configure({ mode: 'serial' })

const AVISO_MODAL = 'Cerrá esta ventana antes de escanear.'
// T-DIS-04 carril C: conteo por billete («Contá el efectivo del cajón»), resultado del F2 y Cierre del turno.
const TITULO_CONTEO = TITULO_DECLARACION
const TITULO_Z = TITULO_CIERRE_Z
const TXT_NO_SE_DESHACE = 'Se cierra solo con el botón: Enter no cierra.'
const TXT_Z_CON_TICKET = 'Cobralo, mandalo a espera o cancelalo.'
const TXT_UN_TICKET_EN_ESPERA = 'Hay 1 ticket en espera. Al cerrar se cancela.'
const MSG_ESPERADO_CAMBIO = 'El efectivo cambió mientras contabas.'
const MSG_NOMBRE_REPETIDO = 'Ya hay otro con ese nombre.'
const PROVEEDOR_HU20 = 'Distribuidora Sur'

const PULSO_PIN2 = Buffer.from([0x1b, 0x70, 0x00, 0x19, 0xfa])
const RUTA_MOVIMIENTOS = '/api/caja/movimientos'
const RUTA_CIERRE_X = '/api/caja/turno/cierre-x'
const RUTA_CIERRE_Z = '/api/caja/turno/cierre-z'

// Productos del turno «completo» (plan, "Datos de referencia").
const EAN_1700 = '7798001018005'
const EAN_2500 = '7798001018012'

interface PostCapturado {
  ruta: string
  cuerpo: unknown
}

function capturarPosts(page: Page): PostCapturado[] {
  const out: PostCapturado[] = []
  page.on('request', (r) => {
    if (r.method() !== 'POST') return
    let cuerpo: unknown
    try {
      cuerpo = r.postDataJSON()
    } catch {
      cuerpo = r.postData()
    }
    out.push({ ruta: new URL(r.url()).pathname, cuerpo })
  })
  return out
}

/** Peticiones que salen del origen del backend local (RNF-03). */
function vigilarAjenas(page: Page): string[] {
  const ajenas: string[] = []
  page.on('request', (r) => {
    const u = r.url()
    if (!u.startsWith(ORIGEN + '/') && !u.startsWith(ORIGEN_WS + '/') && !u.startsWith('data:')) ajenas.push(u)
  })
  return ajenas
}

function contar(b: Buffer, patron: Buffer): number {
  let n = 0
  for (let i = b.indexOf(patron); i !== -1; i = b.indexOf(patron, i + patron.length)) n++
  return n
}

function latin1(s: string): Buffer {
  return Buffer.from(s, 'latin1')
}

/** "CIERRE Z Nº 12" en PC858 (º = 0xA7). */
function cierreZN(turno: number): Buffer {
  return Buffer.concat([latin1('CIERRE Z N'), Buffer.from([0xa7]), latin1(` ${turno}`)])
}

/** "REIMPRESIÓN" en PC858 (Ó = 0xE0). */
const REIMPRESION = Buffer.concat([latin1('REIMPRESI'), Buffer.from([0xe0]), latin1('N')])

async function pausaHumana(page: Page): Promise<void> {
  await page.waitForTimeout(MS_HUMANO)
}

/** Espera a que el outbox termine lo pendiente y devuelve el tamaño del archivo. */
async function impresoraQuieta(page: Page): Promise<number> {
  let previo = -1
  for (let i = 0; i < 40; i++) {
    const n = leerImpresoraFalsa().length
    if (n === previo) return n
    previo = n
    await page.waitForTimeout(750)
  }
  throw new Error('la impresora falsa no dejó de recibir bytes')
}

/**
 * Lo impreso desde `desde` bytes: espera a que aparezca `patron` (sondeo
 * acotado) y a que la impresora quede quieta (el pulso y el impreso son dos
 * eventos del outbox).
 */
async function esperarImpreso(page: Page, desde: number, patron: Buffer): Promise<Buffer> {
  await expect.poll(() => leerImpresoraFalsa().subarray(desde).indexOf(patron), { timeout: 15_000 }).toBeGreaterThanOrEqual(0)
  await impresoraQuieta(page)
  return leerImpresoraFalsa().subarray(desde)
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
    await page.request.post('/api/caja/ticket/cliente', { headers: { Origin: ORIGEN }, data: { cliente_id: null } })
  }
}

/** Cierra el turno que haya y abre uno nuevo con `fondoCentavos`; caja lista en Escaneo. */
async function turnoNuevo(page: Page, fondoCentavos: number): Promise<number> {
  await limpiarEstadoCaja(page)
  await cerrarTurnoPorAPI(page)
  const ap = await page.request.post('/api/caja/turno/apertura', {
    headers: { Origin: ORIGEN },
    data: { fondo_fijo_centavos: fondoCentavos },
  })
  expect(ap.status(), await ap.text()).toBe(201)
  await limpiarEstadoCaja(page)
  await page.reload()
  await expect(page.getByTestId('resumen-turno')).toBeVisible()
  await esperarConectada(page)
  await expect(page.getByLabel('Código')).toBeFocused()
  const id = await turnoAbiertoId(page)
  if (id === null) throw new Error('no quedó un turno abierto')
  return id
}

async function prepararCaja(page: Page): Promise<void> {
  await contarTonosError(page)
  await abrirEmparejada(page)
  await asegurarTurnoAbierto(page)
  await asegurarCocaCola(page)
}

async function esperadoAPI(page: Page): Promise<number> {
  return (await esperadoDelTurno(page)).esperado_efectivo_centavos
}

/** Proveedor activo con ese nombre (lo da de alta si no está). */
async function asegurarProveedor(page: Page, nombre: string): Promise<number> {
  const l = await page.request.get('/api/proveedores')
  expect(l.status()).toBe(200)
  const existente = ((await l.json()) as Array<{ id: number; nombre: string; activo: boolean }>).find(
    (p) => p.nombre === nombre && p.activo,
  )
  if (existente) return existente.id
  const c = await page.request.post('/api/proveedores', {
    headers: { Origin: ORIGEN },
    data: { nombre, cuit: null, telefono: null, contacto: null, dias_visita: null, notas: null },
  })
  expect(c.status(), await c.text()).toBe(201)
  return ((await c.json()) as { id: number }).id
}

async function movimientoAPI(
  page: Page,
  d: { tipo: 'RETIRO' | 'INGRESO' | 'PAGO_PROVEEDOR'; monto_centavos: number; concepto?: string | null; proveedor_id?: number | null },
): Promise<void> {
  const r = await page.request.post(RUTA_MOVIMIENTOS, {
    headers: { Origin: ORIGEN },
    data: { concepto: null, proveedor_id: null, clave_solicitud: randomUUID(), ...d },
  })
  expect(r.status(), await r.text()).toBe(201)
}

/** Vende por API el producto `ean` y lo cobra con `pagos`. */
async function venderAPI(page: Page, ean: string, pagos: unknown[]): Promise<void> {
  const e = await page.request.post('/api/caja/ticket/escanear', {
    headers: { Origin: ORIGEN },
    data: { codigo: ean, origen: 'teclado', multiplicador: 1, importe_centavos: null },
  })
  expect(e.status(), await e.text()).toBe(200)
  const c = await page.request.post('/api/caja/ticket/cobrar', {
    headers: { Origin: ORIGEN },
    data: { pagos, imprimir: false },
  })
  expect(c.status(), await c.text()).toBe(200)
}

async function abrirConTecla(page: Page, tecla: string, titulo: string | RegExp) {
  await pausaHumana(page)
  await page.keyboard.press(tecla)
  const modal = page.getByRole('dialog', { name: titulo })
  await expect(modal).toBeVisible()
  await expect(page.getByTestId('indicador-modo')).toHaveText(/Lector en pausa|Ventana abierta/)
  return modal
}

/**
 * T-DIS-04: escribe el contado en «Monedas» (es un importe; la tabla por billete la cubre
 * modales-diseno-c) y Enter en esa última fila declara. Devuelve el diálogo del paso 2.
 */
async function declarar(page: Page, conteo: Locator, pesos: string, titulo: string | RegExp): Promise<Locator> {
  await conteo.getByLabel('Monedas', { exact: true }).fill(pesos)
  await pausaHumana(page)
  await page.keyboard.press('Enter')
  const paso2 = page.getByRole('dialog', { name: titulo })
  await expect(paso2).toBeVisible()
  return paso2
}

// RF-20, CP-45 (auditoría M4): «Ver los tickets» del Z no tira lo contado. Al cerrar la lista sin retomar ninguno
// vuelve solo el Cierre Z (U-083) y está el conteo por billete y la nota, y «Seguir» pide la previa de nuevo. Después de cerrar no queda nada.
test('cierre: CP-45 «Ver los tickets» conserva el conteo y la nota del Cierre Z', async ({ page }) => {
  await prepararCaja(page)
  await turnoNuevo(page, 2_000_000)
  await escanearConLector(page, EAN_COCA)
  await expect(page.getByTestId('ticket-total')).toHaveText('$1.500')
  await pausaHumana(page)
  await page.keyboard.press('F3')
  await expect(page.getByTestId('indicador-espera')).toHaveText('· 1')

  const conteo = await abrirConTecla(page, 'z', TITULO_CONTEO)
  await conteo.getByLabel('Billetes de $10.000', { exact: true }).fill('1')
  const z = await declarar(page, conteo, '9500', TITULO_Z)
  await z.getByLabel('Nota del cierre (opcional)').fill('Faltó cambio')
  await z.getByRole('button', { name: 'Ver los tickets' }).click()
  await expect(z).toHaveCount(0)
  await expect(page.getByRole('dialog')).toBeVisible()
  await page.keyboard.press('Escape')

  const otra = page.getByRole('dialog', { name: TITULO_CONTEO })
  await expect(otra).toBeVisible()
  await expect(otra.getByTestId('conteo-contado')).toHaveText('$19.500')
  await expect(otra.getByLabel('Billetes de $10.000', { exact: true })).toHaveValue('1')
  const previa = page.waitForRequest((r) => r.method() === 'POST' && r.url().endsWith('/api/caja/turno/cierre-z/previa'))
  await otra.getByTestId('conteo-confirmar').click()
  expect((await previa).postDataJSON()).toMatchObject({ contado_efectivo_centavos: 1_950_000 })
  const z2 = page.getByRole('dialog', { name: TITULO_Z })
  await expect(z2.getByTestId('declaracion-diferencia')).toContainText('$500')
  await expect(z2.getByLabel('Nota del cierre (opcional)')).toHaveValue('Faltó cambio')
  await cerrarTurnoZ(z2)
  await terminarZ(z2)

  // El turno siguiente empieza a contar de cero.
  await turnoNuevo(page, 2_000_000)
  const limpio = await abrirConTecla(page, 'z', TITULO_CONTEO)
  await expect(limpio.getByTestId('conteo-contado')).toHaveText('$0')
  await page.keyboard.press('Escape')
  await expect(limpio).toHaveCount(0)
})

test.afterAll(async ({ browser }) => {
  const page = await browser.newPage()
  try {
    await abrirEmparejada(page)
    await limpiarEstadoCaja(page)
    // Las specs que siguen esperan la caja abierta.
    await asegurarTurnoAbierto(page)
  } finally {
    await page.close()
  }
})

// @PC-1 HU-18 «Ingreso de valores»: fondo $20.000 + Alt+I $10.000 «Cambio del
// banco» → esperado $30.000 (RN-22, verificado por API). El Cierre X muestra el
// movimiento y no muestra el esperado (supuesto 1); Enter lo imprime con el
// mismo «hasta» que se vio (ADR 0019). F2 con $30.000 → «Diferencia $0»; no
// cierra el turno. El ingreso abre el cajón e imprime el ticket interno (propuesta 0009).
test('cierre: @PC-1 HU-18 ingreso de valores con Alt+I y figura en el Cierre X', async ({ page }) => {
  await prepararCaja(page)
  await turnoNuevo(page, 2_000_000)
  const posts = capturarPosts(page)
  const bytes0 = await impresoraQuieta(page)

  const modal = await abrirConTecla(page, 'Alt+i', TITULO_MOVIMIENTO)
  const monto = modal.getByLabel(LABEL_IMPORTE)
  await expect(monto).toBeFocused()
  await monto.fill('10000')
  await modal.getByRole('radio', { name: 'Otro', exact: true }).click()
  await modal.getByLabel('Detalle').fill('Cambio del banco')
  await page.keyboard.press('Enter')
  await expect(modal).toHaveCount(0)
  // U-053: la caja dice qué quedó anotado.
  await expect(page.getByTestId('aviso-caja-info')).toContainText('Ingreso de $10.000 anotado.')
  await expect(page.getByTestId('indicador-modo')).toHaveText('Modo Escaneo')
  expect(posts.filter((p) => p.ruta === RUTA_MOVIMIENTOS).map((p) => p.cuerpo)).toEqual([
    { tipo: 'INGRESO', monto_centavos: 1_000_000, concepto: 'Cambio del banco', proveedor_id: null, clave_solicitud: expect.any(String) },
  ])
  expect(await esperadoAPI(page)).toBe(3_000_000)

  // Cajón + ticket interno «INGRESO A CAJA».
  const impresoIngreso = await esperarImpreso(page, bytes0, latin1('INGRESO A CAJA'))
  expect(contar(impresoIngreso, PULSO_PIN2)).toBe(1)
  expect(impresoIngreso.indexOf(latin1('Cambio del banco'))).toBeGreaterThanOrEqual(0)

  // X: el movimiento con su concepto; nada de esperado.
  const respX = page.waitForResponse((r) => new URL(r.url()).pathname === RUTA_CIERRE_X)
  const x = await abrirConTecla(page, 'x', 'Cómo va el turno')
  const hastaVisto = ((await (await respX).json()) as { hasta: string }).hasta
  const resumenX = x.getByTestId('resumen-cierre')
  await expect(resumenX).toBeVisible()
  await expect(resumenX).toContainText('Ingresos')
  await expect(resumenX).toContainText('$10.000')
  // La lámina Z-Cierre-X dice que acá no se muestra: ni el importe esperado ni el bloque del arqueo.
  await expect(x).not.toContainText('$30.000')
  await expect(x.getByTestId('declaracion-esperado')).toHaveCount(0)
  await expect(x.getByTestId('declaracion-diferencia')).toHaveCount(0)
  const bytesX = await impresoraQuieta(page)
  await page.keyboard.press('Enter')
  await expect(x).toHaveCount(0)
  expect(posts.filter((p) => p.ruta === RUTA_CIERRE_X).map((p) => p.cuerpo)).toEqual([
    { imprimir: false, hasta: null },
    { imprimir: true, hasta: hastaVisto },
  ])
  const impresoX = await esperarImpreso(page, bytesX, latin1('CIERRE X'))
  expect(contar(impresoX, PULSO_PIN2)).toBe(0)

  // F2: arqueo ciego; paso 1 sin esperado, paso 2 con esperado y diferencia.
  const f2 = await abrirConTecla(page, 'F2', TITULO_CONTEO)
  await expect(f2.getByLabel('Billetes de $20.000')).toBeFocused()
  await expect(f2.getByTestId('declaracion-esperado')).toHaveCount(0)
  await expect(f2).not.toContainText('$30.000')
  const r2 = await declarar(page, f2, '30000', TITULO_ARQUEO)
  await expect(r2.getByTestId('declaracion-esperado')).toHaveText('$30.000')
  await expect(r2.getByTestId('declaracion-diferencia')).toHaveText('Diferencia $0')
  await page.keyboard.press('Enter')
  await expect(r2).toHaveCount(0)
  await expect(page.getByTestId('resumen-turno')).toBeVisible()
  expect(posts.filter((p) => p.ruta === RUTA_CIERRE_Z)).toEqual([])
  expect(posts.filter((p) => p.ruta === '/api/caja/turno/cierre-z/previa').map((p) => p.cuerpo)).toEqual([
    // «Declarar» deja anotado lo contado.
    { anotar: true, contado_efectivo_centavos: 3_000_000, detalle: [{ monedas_centavos: 3_000_000 }] },
  ])
})

// @PC-1 HU-20: en Y se da de alta «Distribuidora Sur» con «Nuevo proveedor»
// y se le pagan $40.000; el X muestra el pago con el proveedor y F2 refleja la
// baja del esperado. Después: elegir de la lista con el filtro y Enter, y un
// alta con nombre repetido muestra el mensaje del backend.
test('cierre: @PC-1 HU-20 alta rápida de Distribuidora Sur en Y y pago de $40.000', async ({ page }) => {
  await prepararCaja(page)
  await turnoNuevo(page, 5_000_000)
  const posts = capturarPosts(page)

  const y = await abrirConTecla(page, 'y', TITULO_PAGO_PROVEEDOR)
  await expect(y.getByLabel('Buscar proveedor')).toBeFocused()
  await y.getByRole('button', { name: BOTON_NUEVO_PROVEEDOR, exact: true }).click()
  const nombre = y.getByLabel('Nombre del proveedor')
  await expect(nombre).toBeFocused()
  await nombre.fill(PROVEEDOR_HU20)
  await page.keyboard.press('Enter')
  await expect(y.getByTestId('proveedor-elegido')).toHaveText(PROVEEDOR_HU20)
  const monto = y.getByLabel(LABEL_IMPORTE)
  await expect(monto).toBeFocused()
  const alta = posts.filter((p) => p.ruta === '/api/proveedores')
  expect(alta.map((p) => p.cuerpo)).toEqual([
    { nombre: PROVEEDOR_HU20, cuit: null, telefono: null, contacto: null, dias_visita: null, notas: null },
  ])
  await monto.fill('40000')
  await page.keyboard.press('Enter')
  await expect(y).toHaveCount(0)
  await expect(page.getByTestId('aviso-caja-info')).toContainText(`Pago de $40.000 a ${PROVEEDOR_HU20} anotado.`) // U-053
  const mov = posts.filter((p) => p.ruta === RUTA_MOVIMIENTOS).map((p) => p.cuerpo) as Array<Record<string, unknown>>
  expect(mov).toHaveLength(1)
  expect(mov[0]).toMatchObject({ tipo: 'PAGO_PROVEEDOR', monto_centavos: 4_000_000, concepto: null })
  expect(typeof mov[0].proveedor_id).toBe('number')
  expect(await esperadoAPI(page)).toBe(1_000_000)

  // X: el pago suma en «Pagos a proveedores».
  const x = await abrirConTecla(page, 'x', 'Cómo va el turno')
  await expect(x.getByTestId('resumen-cierre')).toContainText('−$40.000')
  await page.keyboard.press('Escape')
  await expect(x).toHaveCount(0)

  // F2: $50.000 − $40.000 = $10.000.
  const f2 = await abrirConTecla(page, 'F2', TITULO_CONTEO)
  const r2 = await declarar(page, f2, '10000', TITULO_ARQUEO)
  await expect(r2.getByTestId('declaracion-esperado')).toHaveText('$10.000')
  await expect(r2.getByTestId('declaracion-diferencia')).toHaveText('Diferencia $0')
  await page.keyboard.press('Escape')
  await expect(r2).toHaveCount(0)

  // Elegir de la lista: filtro + Enter.
  const y2 = await abrirConTecla(page, 'y', TITULO_PAGO_PROVEEDOR)
  await y2.getByLabel('Buscar proveedor').fill('Distribuidora Sur')
  const fila = y2.getByTestId('proveedor-fila').filter({ hasText: PROVEEDOR_HU20 })
  await expect(fila).toHaveCount(1)
  await expect(y2.getByTestId('proveedor-fila').first()).toHaveAttribute('aria-selected', 'true')
  await page.keyboard.press('Enter')
  await expect(y2.getByTestId('proveedor-elegido')).toHaveText(PROVEEDOR_HU20)
  await expect(y2.getByLabel(LABEL_IMPORTE)).toBeFocused()

  // Alta con nombre repetido: mensaje del backend, sin cerrar el modal.
  await y2.getByRole('button', { name: BOTON_NUEVO_PROVEEDOR, exact: true }).click()
  await y2.getByLabel('Nombre del proveedor').fill(PROVEEDOR_HU20)
  await page.keyboard.press('Enter')
  await expect(y2.getByRole('alert')).toHaveText(MSG_NOMBRE_REPETIDO)
  await expect(y2).toBeVisible()
  // Esc en el alta vuelve a la lista (conserva lo cargado); el segundo cierra.
  await page.keyboard.press('Escape')
  await expect(y2.getByLabel('Buscar proveedor')).toBeVisible()
  await page.keyboard.press('Escape')
  await expect(y2).toHaveCount(0)
  expect(posts.filter((p) => p.ruta === RUTA_MOVIMIENTOS)).toHaveLength(1)
})

// RF-50 RN-22 (M6, ADR 0019): el servidor registró el retiro y la respuesta se perdió. Al cerrar y reabrir la ventana se
// avisa y se reintenta con la misma clave: queda un solo retiro. Igual con el pago a proveedor.
test('cierre: un retiro o pago a proveedor con la respuesta perdida no se registra dos veces', async ({ page }) => {
  await prepararCaja(page)
  await turnoNuevo(page, 20_000_000)
  const posts = capturarPosts(page)
  const perderRespuesta = () =>
    page.route('**' + RUTA_MOVIMIENTOS, async (ruta) => {
      await ruta.fetch()
      await ruta.abort()
    }, { times: 1 })

  await perderRespuesta()
  const r = await abrirConTecla(page, 'r', TITULO_MOVIMIENTO)
  await r.getByLabel(LABEL_IMPORTE).fill('50000')
  await page.keyboard.press('Enter')
  const aviso = 'No sabemos si se registró el retiro de $50.000. Reintentá: no se registra dos veces.'
  await expect(r.getByTestId('movimiento-incierto')).toHaveText(aviso)
  await page.keyboard.press('Escape')
  await expect(r).toHaveCount(0)
  await abrirConTecla(page, 'r', TITULO_MOVIMIENTO)
  await expect(r.getByTestId('movimiento-incierto')).toHaveText(aviso)
  await expect(r.getByLabel(LABEL_IMPORTE)).toHaveValue('50.000')
  await page.keyboard.press('Enter')
  await expect(r.getByTestId('movimiento-ya-registrado')).toContainText('Ya se había registrado: $50.000')
  await page.keyboard.press('Enter')
  await expect(r).toHaveCount(0)
  expect(await esperadoAPI(page)).toBe(15_000_000)

  // El siguiente retiro igual es otro: clave nueva.
  await abrirConTecla(page, 'r', TITULO_MOVIMIENTO)
  await expect(r.getByTestId('movimiento-incierto')).toHaveCount(0)
  await r.getByLabel(LABEL_IMPORTE).fill('50000')
  await page.keyboard.press('Enter')
  await expect(r).toHaveCount(0)
  expect(await esperadoAPI(page)).toBe(10_000_000)

  // Pago a proveedor: vuelve con el proveedor y el importe cargados.
  const proveedor = `Proveedor cortado ${randomUUID().slice(0, 8)}`
  const y = await abrirConTecla(page, 'y', TITULO_PAGO_PROVEEDOR)
  await y.getByRole('button', { name: BOTON_NUEVO_PROVEEDOR, exact: true }).click()
  await y.getByLabel('Nombre del proveedor').fill(proveedor)
  await page.keyboard.press('Enter')
  await y.getByLabel(LABEL_IMPORTE).fill('30000')
  await perderRespuesta()
  await page.keyboard.press('Enter')
  await expect(y.getByTestId('proveedor-incierto')).toContainText('el pago de $30.000')
  await page.keyboard.press('Escape')
  await expect(y).toHaveCount(0)
  await abrirConTecla(page, 'y', TITULO_PAGO_PROVEEDOR)
  await expect(y.getByTestId('proveedor-elegido')).toHaveText(proveedor)
  await page.keyboard.press('Enter')
  await expect(y.getByTestId('proveedor-ya-registrado')).toContainText('Ya se había registrado: $30.000')
  await page.keyboard.press('Enter')
  await expect(y).toHaveCount(0)
  expect(await esperadoAPI(page)).toBe(7_000_000)

  const claves = posts.filter((p) => p.ruta === RUTA_MOVIMIENTOS).map((p) => (p.cuerpo as { clave_solicitud: string }).clave_solicitud)
  expect(claves).toHaveLength(5)
  expect(claves[1]).toBe(claves[0])
  expect(claves[2]).not.toBe(claves[0])
  expect(claves[4]).toBe(claves[3])
})

// RF-50 RN-22 (M6, ADR 0019): el pago de la agenda elegido no se pierde aunque la lista no cargue al reabrir, y el aviso
// del pago sin respuesta es solo de su proveedor.
test('cierre: el pago a proveedor sin respuesta conserva su pago de la agenda y no se confunde con otro proveedor', async ({ page }) => {
  await prepararCaja(page)
  await turnoNuevo(page, 20_000_000)
  const marca = randomUUID().slice(0, 8)
  const [nombreA, nombreB] = [`Agenda cortada ${marca}`, `Otro proveedor ${marca}`]
  const idA = await asegurarProveedor(page, nombreA)
  await asegurarProveedor(page, nombreB)
  const alta = await page.request.post('/api/pagos-pendientes', {
    headers: { Origin: ORIGEN },
    data: { clave_solicitud: randomUUID(), proveedor_id: idA, concepto: `Boleta ${marca}`, monto_centavos: 5_000_000, vence: new Date(Date.now() + 7 * 86_400_000).toISOString().slice(0, 10), aceptar_repetido: true },
  })
  expect(alta.status(), await alta.text()).toBe(201)
  const pagoId = ((await alta.json()) as { id: number }).id

  const y = await abrirConTecla(page, 'y', TITULO_PAGO_PROVEEDOR)
  const elegirProveedor = async (nombre: string) => {
    await y.getByLabel('Buscar proveedor').fill(nombre)
    await y.getByTestId('proveedor-fila').filter({ hasText: nombre }).click()
    await expect(y.getByTestId('proveedor-elegido')).toHaveText(nombre)
  }
  await elegirProveedor(nombreA)
  await y.getByTestId('pago-de-agenda').filter({ hasText: `Boleta ${marca}` }).click()
  await page.route('**' + RUTA_MOVIMIENTOS, async (ruta) => {
    await ruta.fetch()
    await ruta.abort()
  }, { times: 1 })
  await y.getByTestId('proveedor-confirmar').click()
  await expect(y.getByTestId('proveedor-incierto')).toContainText('el pago de $50.000')
  await page.keyboard.press('Escape')
  await expect(y).toHaveCount(0)

  // Reabre con el servidor todavía caído: ni la agenda ni el reintento responden.
  const caido = (url: URL) => url.pathname === '/api/pagos-pendientes' || url.pathname === RUTA_MOVIMIENTOS
  await page.route(caido, (ruta) => ruta.abort())
  await abrirConTecla(page, 'y', TITULO_PAGO_PROVEEDOR)
  await expect(y.getByTestId('proveedor-elegido')).toHaveText(nombreA)
  const confirmar = y.getByTestId('proveedor-confirmar')
  await confirmar.click()
  await expect(y.getByTestId('proveedor-incierto')).toContainText('Reintentá: no se registra dos veces.')

  // Con otro proveedor el aviso nombra al del pago sin respuesta y el botón no habla de reintentar.
  await y.getByRole('button', { name: `Cambiar proveedor: ${nombreA}` }).click()
  await elegirProveedor(nombreB)
  await expect(y.getByTestId('proveedor-incierto')).toHaveText(
    `No sabemos si se registró el pago de $50.000 a ${nombreA}. Para saberlo, volvé a elegir ese proveedor y reintentá.`,
  )
  await expect(confirmar).toHaveText('Registrar el pago')
  await y.getByRole('button', { name: `Cambiar proveedor: ${nombreB}` }).click()
  await elegirProveedor(nombreA)
  await expect(confirmar).toHaveText('Reintentar')

  // Vuelve el servidor: el pago ya estaba, no se anota otro y la agenda queda pagada.
  await page.unroute(caido)
  await confirmar.click()
  await expect(y.getByTestId('proveedor-ya-registrado')).toContainText('Ya se había registrado: $50.000')
  await page.keyboard.press('Enter')
  await expect(y).toHaveCount(0)
  expect(await esperadoAPI(page)).toBe(15_000_000)
  const pagos = (await (await page.request.get(`/api/pagos-pendientes?estado=PAGADO&proveedor_id=${idA}`)).json()) as Array<{ id: number; estado: string }>
  expect(pagos.find((p) => p.id === pagoId)?.estado).toBe('PAGADO')
})

// CP-15 (retiro) + @PC-1 HU-06 parcial: R $50.000 → el esperado baja $50.000
// (RN-22), abre el cajón e imprime «RETIRO DE CAJA»; F2 lo refleja y el Z cierra
// con «Sin diferencia».
test('cierre: CP-15 retiro con R descuenta del arqueo', async ({ page }) => {
  await prepararCaja(page)
  const turno = await turnoNuevo(page, 8_000_000)
  const posts = capturarPosts(page)
  const bytes0 = await impresoraQuieta(page)

  const r = await abrirConTecla(page, 'r', TITULO_MOVIMIENTO)
  await expect(r.getByLabel(LABEL_IMPORTE)).toBeFocused()
  await r.getByLabel(LABEL_IMPORTE).fill('50000')
  await r.getByRole('radio', { name: 'Otro', exact: true }).click()
  await r.getByLabel('Detalle (opcional)').fill('Depósito en el banco')
  await page.keyboard.press('Enter')
  await expect(r).toHaveCount(0)
  // U-053: antes la ventana se cerraba sin decir nada.
  await expect(page.getByTestId('aviso-caja-info')).toContainText('Retiro de $50.000 anotado.')
  expect(posts.filter((p) => p.ruta === RUTA_MOVIMIENTOS).map((p) => p.cuerpo)).toEqual([
    { tipo: 'RETIRO', monto_centavos: 5_000_000, concepto: 'Depósito en el banco', proveedor_id: null, clave_solicitud: expect.any(String) },
  ])
  expect(await esperadoAPI(page)).toBe(3_000_000)
  const impreso = await esperarImpreso(page, bytes0, latin1('RETIRO DE CAJA'))
  expect(contar(impreso, PULSO_PIN2)).toBe(1)

  const f2 = await abrirConTecla(page, 'F2', TITULO_CONTEO)
  const r2 = await declarar(page, f2, '30000', TITULO_ARQUEO)
  await expect(r2.getByTestId('declaracion-esperado')).toHaveText('$30.000')
  await expect(r2.getByTestId('declaracion-diferencia')).toHaveText('Diferencia $0')
  await page.keyboard.press('Enter')
  await expect(r2).toHaveCount(0)

  const conteoZ = await abrirConTecla(page, 'z', TITULO_CONTEO)
  const z = await declarar(page, conteoZ, '30000', TITULO_Z)
  await expect(z.getByTestId('declaracion-diferencia')).toHaveText('Diferencia $0')
  await expect(z.getByText(TXT_NO_SE_DESHACE)).toBeVisible()
  const bytesZ = await impresoraQuieta(page)
  await cerrarTurnoZ(z)
  await terminarZ(z)
  await expect(page.getByText('El turno está cerrado')).toBeVisible()
  expect(await turnoAbiertoId(page)).toBeNull()
  const impresoZ = await esperarImpreso(page, bytesZ, cierreZN(turno))
  expect(contar(impresoZ, PULSO_PIN2)).toBe(0)
})

// Criterio «Z con diferencia calculada» (RN-22, RF-20, supuesto 10): turno
// completo del plan — fondo $50.000; efectivo $1.700 pagado con $2.000;
// fiado $2.500; cobro CC en efectivo $3.000; Alt+I $10.000; R $5.000; Y
// $40.000 → esperado $19.700. Contado $19.500 → «Faltan $200» → Enter →
// confirmación con frase de backup (T-PC1-25) → Enter → la caja pide F.
test('cierre: Z con diferencia calculada', async ({ page }) => {
  await prepararCaja(page)
  await asegurarProducto(page, { nombre: 'Queso Cierre Z', precioCentavos: 170_000, codigos: [{ codigo: EAN_1700 }] })
  await asegurarProducto(page, { nombre: 'Salame Cierre Z', precioCentavos: 250_000, codigos: [{ codigo: EAN_2500 }] })
  const turno = await turnoNuevo(page, 5_000_000)
  const proveedor = await asegurarProveedor(page, PROVEEDOR_HU20)

  // Cliente con deuda previa de $5.000 y límite de $20.000 (para el fiado y el cobro CC).
  const cli = await page.request.post('/api/clientes', {
    headers: { Origin: ORIGEN },
    data: { nombre: `Cliente Cierre Z ${Date.now()}`, telefono: null, doc_nro: null, limite_centavos: 2_000_000, saldo_inicial_centavos: 500_000 },
  })
  expect(cli.status(), await cli.text()).toBe(201)
  const clienteId = ((await cli.json()) as { cliente: { id: number } }).cliente.id

  await venderAPI(page, EAN_1700, [{ medio: 'EFECTIVO', monto_centavos: 170_000, efectivo_recibido_centavos: 200_000 }])
  const asig = await page.request.post('/api/caja/ticket/cliente', { headers: { Origin: ORIGEN }, data: { cliente_id: clienteId } })
  expect(asig.status(), await asig.text()).toBe(200)
  await venderAPI(page, EAN_2500, [{ medio: 'FIADO', monto_centavos: 250_000 }])
  const cc = await page.request.post(`/api/clientes/${clienteId}/pagos`, {
    headers: { Origin: ORIGEN },
    data: { clave_solicitud: 'e2e-cierre-cc-1', monto_centavos: 300_000, efectivo_recibido_centavos: 300_000, nota: null },
  })
  expect(cc.status(), await cc.text()).toBe(201)
  await movimientoAPI(page, { tipo: 'INGRESO', monto_centavos: 1_000_000, concepto: 'Cambio del banco' })
  await movimientoAPI(page, { tipo: 'RETIRO', monto_centavos: 500_000, concepto: 'Depósito en el banco' })
  await movimientoAPI(page, { tipo: 'PAGO_PROVEEDOR', monto_centavos: 4_000_000, proveedor_id: proveedor })
  expect(await esperadoAPI(page)).toBe(1_970_000)
  await limpiarEstadoCaja(page)
  await page.reload()
  await expect(page.getByTestId('resumen-turno')).toBeVisible()
  await expect(page.getByLabel('Código')).toBeFocused()
  const posts = capturarPosts(page)

  const conteoZ = await abrirConTecla(page, 'z', TITULO_CONTEO)
  await expect(conteoZ.getByLabel('Billetes de $20.000')).toBeFocused()
  await expect(conteoZ.getByTestId('declaracion-esperado')).toHaveCount(0)
  const z = await declarar(page, conteoZ, '19500', TITULO_Z)
  await expect(z.getByTestId('declaracion-esperado')).toHaveText('$19.700')
  await expect(z.getByTestId('declaracion-contado')).toHaveText('$19.500')
  await expect(z.getByTestId('declaracion-diferencia')).toHaveText('Faltan $200')
  await expect(z.getByTestId('resumen-cierre')).toContainText('$50.000')
  await expect(z.getByTestId('resumen-cierre')).toContainText('Pagos a proveedores')
  // Todavía no cerró.
  expect(await turnoAbiertoId(page)).toBe(turno)
  // T-PC6-14: Enter no cierra el Z (solo el botón).
  await page.keyboard.press('Enter')
  await expect(z).toBeVisible()
  expect(await turnoAbiertoId(page)).toBe(turno)
  expect(posts.filter((p) => p.ruta === RUTA_CIERRE_Z)).toEqual([])
  await cerrarTurnoZ(z)
  await terminarZ(z)
  await expect(page.getByText('El turno está cerrado')).toBeVisible()
  await expect(page.getByRole('button', { name: 'Abrir turno', exact: true })).toBeVisible()
  expect(posts.filter((p) => p.ruta === RUTA_CIERRE_Z).map((p) => p.cuerpo)).toEqual([
    { contado_efectivo_centavos: 1_950_000, esperado_visto_centavos: 1_970_000, detalle: [{ monedas_centavos: 1_950_000 }], cobros_vistos: [] },
  ])

  const l = await page.request.get('/api/caja/cierres?limite=10')
  expect(l.status()).toBe(200)
  const ultimo = ((await l.json()) as Array<{ turno_id: number; diferencia_centavos: number }>)[0]
  expect(ultimo).toMatchObject({ turno_id: turno, diferencia_centavos: -20_000 })
})

// T-PC4-04 (RF-20, RF-58; decisiones 4 y 5 del Dueño): después del Z el modal queda en «Turno cerrado» (lo vendido y la
// diferencia) sin avisos; «Listo», la ✕, Esc y Enter vuelven a la caja sin turno. El turno recién cerrado figura en «Cierres» (F6).
test('cierre: el Z queda en «Turno cerrado» y Listo, la ✕, Esc y Enter vuelven a la caja', async ({ page }) => {
  await prepararCaja(page)
  await fijarBackupZ(page, { estado: 'LOCAL', texto: 'Copia local creada' })
  for (const salida of ['listo', 'cerrar', 'Escape', 'Enter'] as const) {
    await turnoNuevo(page, 2_000_000)
    const conteoZ = await abrirConTecla(page, 'z', TITULO_CONTEO)
    const z = await declarar(page, conteoZ, '19700', TITULO_Z)
    await cerrarTurnoZ(z)
    await expect(z.getByTestId('cierre-cerrado')).toBeVisible()
    await expect(z.getByTestId('cierre-cerrado-detalle')).toContainText('faltaron $300 en el efectivo')
    await expect(z.getByTestId('linea-aviso')).toHaveCount(0)
    await expect(z.getByTestId('cierre-cerrado-backup')).toContainText('La copia de seguridad se guardó en esta PC.')
    // Todavía no le avisó a la caja: sin turno en el backend, pero la pantalla sigue en el modal.
    expect(await turnoAbiertoId(page)).toBeNull()
    await expect(z.getByTestId('cierre-enviar-resumen')).toBeVisible()
    if (salida === 'listo') await z.getByRole('button', { name: 'Listo', exact: true }).click()
    else if (salida === 'cerrar') await z.getByTestId(TESTID_CERRAR_VENTANA).click()
    else await page.keyboard.press(salida)
    await expect(z).toHaveCount(0)
    await expect(page.getByText('El turno está cerrado')).toBeVisible()
  }
})

// T-PC6-14 (CP-44, RN-07): el Z no pide la frase del backup; el resultado muestra el estado del backup de ese Z. El Z se
// hace de verdad; `fijarBackupZ` solo pone el `backup` de la respuesta (el backend compartido puede tener o no la frase).
async function zHastaCerrado(page: Page, backup: { estado: string; texto: string }): Promise<{ z: Locator; posts: PostCapturado[] }> {
  await fijarBackupZ(page, backup)
  const posts = capturarPosts(page)
  const conteoZ = await abrirConTecla(page, 'z', TITULO_CONTEO)
  const z = await declarar(page, conteoZ, '20000', TITULO_Z)
  await expect(z.getByText(/frase/i)).toHaveCount(0)
  await cerrarTurnoZ(z)
  await expect(z.getByTestId('cierre-cerrado')).toBeVisible()
  return { z, posts }
}

test('cierre: (a) con la frase cargada el Z no la pide y dice que la copia quedó en esta PC (CP-44)', async ({ page }) => {
  await prepararCaja(page)
  await turnoNuevo(page, 2_000_000)
  const { z, posts } = await zHastaCerrado(page, { estado: 'LOCAL', texto: 'Copia local creada' })
  expect(posts.filter((p) => p.ruta === RUTA_CIERRE_Z).map((p) => Object.keys(p.cuerpo as object).sort())).toEqual([
    // Sin la frase: el Z manda lo contado (con su detalle) y lo que se vio (también los cobros, aunque sean ninguno).
    ['cobros_vistos', 'contado_efectivo_centavos', 'detalle', 'esperado_visto_centavos'],
  ])
  await expect(z.getByTestId('cierre-cerrado-backup')).toContainText('La copia de seguridad se guardó en esta PC.')
  await expect(z.getByTestId('linea-aviso')).toHaveCount(0)
  await terminarZ(z)
})

test('cierre: (b) SIN_FRASE: el Dueño ve que falta la contraseña de las copias y el turno cierra igual', async ({ page }) => {
  await prepararCaja(page)
  await turnoNuevo(page, 2_000_000)
  const { z } = await zHastaCerrado(page, { estado: 'SIN_FRASE', texto: 'No se hizo: faltó la contraseña de las copias' })
  const copia = z.getByTestId('cierre-cerrado-backup')
  await expect(copia).toHaveAttribute('data-estado', 'SIN_FRASE')
  await expect(copia).toContainText('Falta la contraseña de las copias:')
  await expect(copia).toContainText('cargala en Configuración.')
  expect(await turnoAbiertoId(page)).toBeNull()
  await terminarZ(z)
})

test('cierre: (b) SIN_FRASE: el Cajero ve el mismo aviso y no ve el resumen por WhatsApp', async ({ page }) => {
  await prepararCaja(page)
  await turnoNuevo(page, 2_000_000)
  const nombre = `CajeroZ${Math.random().toString(36).replace(/[^a-z]/g, '').slice(0, 8) || 'abcdefgh'}`
  const con = (data: object) => ({ headers: { Origin: ORIGEN }, data })
  await bajarCajeros(page)
  const c = await page.request.post('/api/usuarios', con({ nombre, pin_cajero: '4321', pin: PIN_E2E }))
  expect(c.status(), await c.text()).toBe(201)
  const cajero = ((await c.json()) as { usuario: { id: number } }).usuario
  try {
    expect((await page.request.post('/api/operador', con({ usuario_id: cajero.id, pin: '4321' }))).status()).toBe(200)
    await page.reload()
    await expect(page.getByLabel('Código')).toBeFocused()
    const { z } = await zHastaCerrado(page, { estado: 'SIN_FRASE', texto: 'No se hizo: faltó la contraseña de las copias' })
    await expect(z.getByTestId('cierre-cerrado-backup')).toContainText('No se hizo la copia de seguridad.')
    await expect(z.getByTestId('cierre-cerrado-backup')).toContainText('Avisale al Dueño.')
    await expect(z.getByTestId('cierre-enviar-resumen')).toHaveCount(0)
    await terminarZ(z)
  } finally {
    const lista = (await (await page.request.get('/api/usuarios')).json()) as { usuarios: Array<{ id: number; rol: string }> }
    const dueno = lista.usuarios.find((u) => u.rol === 'DUENO')
    if (dueno) await page.request.post('/api/operador', con({ usuario_id: dueno.id, pin: PIN_E2E }))
    await page.request.post(`/api/usuarios/${cajero.id}/baja`, con({ pin: PIN_E2E }))
  }
})

test('cierre: (c) NO_CREADO es aviso grave y NO_SUBIDO queda en ámbar; el Z cierra igual', async ({ page }) => {
  await prepararCaja(page)
  await turnoNuevo(page, 2_000_000)
  const grave = await zHastaCerrado(page, { estado: 'NO_CREADO', texto: 'No se pudo crear' })
  await expect(grave.z.getByTestId('cierre-cerrado-backup')).toContainText('No se pudo hacer la copia.')
  expect(await turnoAbiertoId(page)).toBeNull()
  await terminarZ(grave.z)

  await page.unroute('**/api/caja/turno/cierre-z')
  await turnoNuevo(page, 2_000_000)
  const ambar = await zHastaCerrado(page, { estado: 'NO_SUBIDO', texto: 'No se subió a Drive' })
  await expect(ambar.z.getByTestId('linea-aviso')).toHaveCount(0)
  const renglon = ambar.z.getByTestId('cierre-cerrado-backup')
  await expect(renglon).toContainText('No se pudo subir a Google Drive.')
  await expect(renglon.locator('div').first()).toHaveClass(/atencion/)
  await terminarZ(ambar.z)
})

test('cierre: (d) Enter no cierra el Z: solo el botón', async ({ page }) => {
  await prepararCaja(page)
  const turno = await turnoNuevo(page, 2_000_000)
  const posts = capturarPosts(page)
  const conteoZ = await abrirConTecla(page, 'z', TITULO_CONTEO)
  const z = await declarar(page, conteoZ, '20000', TITULO_Z)
  await page.keyboard.press('Enter')
  await pausaHumana(page)
  await page.keyboard.press('Enter')
  await expect(z).toBeVisible()
  await expect(z.getByTestId('cierre-cerrado')).toHaveCount(0)
  expect(await turnoAbiertoId(page)).toBe(turno)
  expect(posts.filter((p) => p.ruta === RUTA_CIERRE_Z)).toEqual([])
  await cerrarTurnoZ(z)
  await terminarZ(z)
  expect(await turnoAbiertoId(page)).toBeNull()
})

// CP-45 RF-20: un ticket en espera (F3) sin plata cobrada se cancela al cerrar el turno: el Z avisa antes
// «Hay 1 ticket en espera. Al cerrar se cancela.» y el turno siguiente arranca sin tickets en espera.
// El que tiene plata cobrada sin cerrar sí pasa (lo cubren las pruebas de Go de contabilidad).
test('cierre: CP-45 el ticket en espera se cancela al cerrar el turno', async ({ page }) => {
  await prepararCaja(page)
  await turnoNuevo(page, 2_000_000)

  await escanearConLector(page, EAN_COCA)
  await expect(page.getByTestId('ticket-total')).toHaveText('$1.500')
  await pausaHumana(page)
  await page.keyboard.press('F3')
  await expect(page.getByTestId('indicador-espera')).toHaveText('· 1')

  const conteoZ = await abrirConTecla(page, 'z', TITULO_CONTEO)
  const z = await declarar(page, conteoZ, '20000', TITULO_Z)
  await expect(z.getByTestId('declaracion-diferencia')).toHaveText('Diferencia $0')
  await expect(z.getByTestId('cierre-aviso-espera')).toContainText(TXT_UN_TICKET_EN_ESPERA)
  await cerrarTurnoZ(z)
  await terminarZ(z)
  await expect(page.getByText('El turno está cerrado')).toBeVisible()

  // F abre el turno siguiente: no queda nada en espera.
  await pausaHumana(page)
  await page.keyboard.press('f')
  const apertura = page.getByRole('dialog', { name: TITULO_ABRIR_TURNO })
  await expect(apertura).toBeVisible()
  await apertura.getByLabel(LABEL_FONDO_FIJO).fill('20000')
  await page.keyboard.press('Enter')
  await expect(apertura).toHaveCount(0)
  await expect(page.getByTestId('resumen-turno')).toBeVisible()
  await expect(page.getByTestId('indicador-espera')).toHaveCount(0)
  const r = await page.request.get('/api/caja/espera')
  expect(((await r.json()) as { cantidad: number }).cantidad).toBe(0)
})

// Supuesto 2: Z con un ticket en curso con ítems avisa y no cierra; el backend
// también lo rechaza (409 ticket_en_curso). El ticket queda intacto.
test('cierre: Z con ticket en curso avisa y no cierra', async ({ page }) => {
  await prepararCaja(page)
  const turno = await turnoNuevo(page, 2_000_000)
  const posts = capturarPosts(page)

  await escanearConLector(page, EAN_COCA)
  await expect(page.getByTestId('ticket-total')).toHaveText('$1.500')
  await pausaHumana(page)
  await page.keyboard.press('z')
  const bloqueado = page.getByTestId('modal-cierre-bloqueado')
  await expect(bloqueado).toContainText(TXT_Z_CON_TICKET)
  await page.keyboard.press('Escape')
  await expect(page.getByRole('dialog')).toHaveCount(0)
  await expect(page.getByTestId('ticket-total')).toHaveText('$1.500')
  expect(posts.filter((p) => p.ruta.startsWith(RUTA_CIERRE_Z))).toEqual([])

  const pv = await page.request.post('/api/caja/turno/cierre-z/previa', {
    headers: { Origin: ORIGEN },
    data: { contado_efectivo_centavos: 2_000_000 },
  })
  expect(pv.status()).toBe(200)
  const esperado = ((await pv.json()) as { esperado_efectivo_centavos: number }).esperado_efectivo_centavos
  const zApi = await page.request.post(RUTA_CIERRE_Z, {
    headers: { Origin: ORIGEN },
    data: { contado_efectivo_centavos: 2_000_000, esperado_visto_centavos: esperado },
  })
  expect(zApi.status()).toBe(409)
  expect(((await zApi.json()) as { error: { codigo: string } }).error.codigo).toBe('ticket_en_curso')
  expect(await turnoAbiertoId(page)).toBe(turno)

  // F2 sí anda con el ticket en curso (supuesto 12) y no lo toca.
  const f2 = await abrirConTecla(page, 'F2', TITULO_CONTEO)
  await page.keyboard.press('Escape')
  await expect(f2).toHaveCount(0)
  await expect(page.getByTestId('ticket-total')).toHaveText('$1.500')
  await limpiarTicketSiExiste(page)
})

// ADR 0019 (esperado_visto): si entra un cobro entre el resumen (paso 2) y la
// confirmación, el backend responde 409 esperado_cambio; la caja vuelve a
// mostrar el resumen actualizado con el mensaje del backend y no cierra hasta
// confirmar de nuevo.
test('cierre: esperado cambiado entre F2 y Enter vuelve a mostrar el resumen', async ({ page }) => {
  await prepararCaja(page)
  const turno = await turnoNuevo(page, 2_000_000)
  const posts = capturarPosts(page)

  const conteoZ = await abrirConTecla(page, 'z', TITULO_CONTEO)
  const z = await declarar(page, conteoZ, '20000', TITULO_Z)
  await expect(z.getByTestId('declaracion-esperado')).toHaveText('$20.000')
  await expect(z.getByTestId('declaracion-diferencia')).toHaveText('Diferencia $0')

  // Un cobro en efectivo de $1.500 por API mientras el resumen está a la vista.
  await venderAPI(page, EAN_COCA, [{ medio: 'EFECTIVO', monto_centavos: 150_000, efectivo_recibido_centavos: 150_000 }])

  await cerrarTurnoZ(z)
  const trabado = page.getByRole('dialog', { name: 'Todavía no se puede cerrar' })
  await expect(trabado.getByRole('alert')).toContainText(MSG_ESPERADO_CAMBIO)
  await page.keyboard.press('Escape') // vuelve al resumen actualizado
  await expect(z.getByTestId('declaracion-esperado')).toHaveText('$21.500')
  await expect(z.getByTestId('declaracion-diferencia')).toHaveText('Faltan $1.500')
  await expect(z).toBeVisible()
  expect(await turnoAbiertoId(page)).toBe(turno)

  // El botón confirma con el esperado nuevo.
  await cerrarTurnoZ(z)
  await terminarZ(z)
  await expect(page.getByText('El turno está cerrado')).toBeVisible()
  expect(posts.filter((p) => p.ruta === RUTA_CIERRE_Z).map((p) => p.cuerpo)).toEqual([
    { contado_efectivo_centavos: 2_000_000, esperado_visto_centavos: 2_000_000, detalle: [{ monedas_centavos: 2_000_000 }], cobros_vistos: [] },
    { contado_efectivo_centavos: 2_000_000, esperado_visto_centavos: 2_150_000, detalle: [{ monedas_centavos: 2_000_000 }], cobros_vistos: [] },
  ])
})

// Supuesto 6: F6 sin turno abierto lista los últimos Z (el más reciente
// primero) y reimprime el elegido con «REIMPRESIÓN»; el archivo de la
// impresora falsa crece.
test('cierre: F6 reimprime el último Z sin turno abierto', async ({ page }) => {
  await prepararCaja(page)
  await limpiarEstadoCaja(page)
  await cerrarTurnoPorAPI(page)
  await page.reload()
  await expect(page.getByText('El turno está cerrado')).toBeVisible()
  await esperarConectada(page)
  const l = await page.request.get('/api/caja/cierres?limite=10')
  expect(l.status()).toBe(200)
  const cierres = (await l.json()) as Array<{ turno_id: number }>
  expect(cierres.length).toBeGreaterThan(0)
  const ultimo = cierres[0].turno_id
  const posts = capturarPosts(page)
  const bytes0 = await impresoraQuieta(page)

  const f6 = await abrirConTecla(page, 'F6', TITULO_REIMPRIMIR_CIERRE)
  const filas = f6.getByTestId('cierre-fila')
  await expect(filas).toHaveCount(Math.min(cierres.length, 10))
  await expect(filas.first()).toHaveAttribute('aria-selected', 'true')
  await expect(filas.first()).toHaveAttribute('data-turno', String(ultimo))
  // Una diferencia de cinco cifras entra en un renglón, con los dos botones del Dueño.
  const efectivo = filas.first().getByTestId('cierre-efectivo')
  const original = await efectivo.textContent()
  await efectivo.evaluate((e) => (e.textContent = 'Sobraron $18.550'))
  expect((await efectivo.boundingBox())!.height).toBeLessThan(30)
  expect(await f6.evaluate((e) => e.scrollWidth <= e.clientWidth)).toBe(true)
  await efectivo.evaluate((e, t) => (e.textContent = t), original)
  if (cierres.length > 1) {
    await page.keyboard.press('ArrowDown')
    await expect(filas.nth(1)).toHaveAttribute('aria-selected', 'true')
    await page.keyboard.press('ArrowUp')
    await expect(filas.first()).toHaveAttribute('aria-selected', 'true')
  }
  await page.keyboard.press('Enter')
  await expect(f6).toHaveCount(0)
  expect(posts.filter((p) => p.ruta.startsWith('/api/caja/cierres/')).map((p) => p.ruta)).toEqual([
    `/api/caja/cierres/${ultimo}/reimprimir`,
  ])
  const impreso = await esperarImpreso(page, bytes0, REIMPRESION)
  expect(impreso.indexOf(cierreZN(ultimo))).toBeGreaterThanOrEqual(0)
  expect(contar(impreso, PULSO_PIN2)).toBe(0)
  expect(await turnoAbiertoId(page)).toBeNull()
})

// RN-15 + supuesto 12: en los modales de caja una lectura del lector se ignora
// con sonido de error y «Cerrá esta ventana antes de escanear.»; no llena los
// campos ni toca el ticket. Esc vuelve a Escaneo con el ticket intacto.
test('cierre: RN-15 lector ignorado en los modales de caja y Esc vuelve a Escaneo sin tocar el ticket', async ({ page }) => {
  await prepararCaja(page)
  await turnoNuevo(page, 2_000_000)
  await escanearConLector(page, EAN_COCA)
  await expect(page.getByTestId('ticket-total')).toHaveText('$1.500')
  const posts = capturarPosts(page)

  const casos: Array<{ tecla: string; titulo: string | RegExp; campo: string | null }> = [
    { tecla: 'r', titulo: TITULO_MOVIMIENTO, campo: LABEL_IMPORTE },
    { tecla: 'Alt+i', titulo: TITULO_MOVIMIENTO, campo: LABEL_IMPORTE },
    { tecla: 'y', titulo: TITULO_PAGO_PROVEEDOR, campo: 'Buscar proveedor' },
    { tecla: 'F2', titulo: TITULO_CONTEO, campo: 'Billetes de $20.000' },
    { tecla: 'x', titulo: 'Cómo va el turno', campo: null },
    { tecla: 'F6', titulo: TITULO_REIMPRIMIR_CIERRE, campo: null },
  ]
  for (const c of casos) {
    const modal = await abrirConTecla(page, c.tecla, c.titulo)
    if (c.campo === null) {
      await expect(modal, String(c.titulo)).toBeFocused()
      await page.keyboard.type('3*12', { delay: MS_HUMANO })
      await expect(page.locator('#campo-codigo'), String(c.titulo)).toHaveValue('')
      await expect(page.getByTestId('multiplicador-activo'), String(c.titulo)).toHaveCount(0)
    }
    const antes = await tonosError(page)
    await escanearConLector(page, EAN_COCA)
    await expect(page.getByTestId('aviso-lector'), String(c.titulo)).toHaveText(AVISO_MODAL)
    await expect.poll(() => tonosError(page), { message: String(c.titulo) }).toBeGreaterThan(antes)
    await expect(modal).toBeVisible()
    if (c.campo !== null) await expect(modal.getByLabel(c.campo), String(c.titulo)).toHaveValue('')
    await page.keyboard.press('Escape')
    await expect(modal).toHaveCount(0)
    await expect(page.getByTestId('indicador-modo')).toHaveText('Modo Escaneo')
    await expect(page.locator('#campo-codigo'), String(c.titulo)).toBeFocused()
    await expect(page.getByTestId('ticket-total')).toHaveText('$1.500')
    await expect(page.getByTestId('ticket-item')).toHaveCount(1)
  }

  // Z con el ticket vacío.
  await limpiarTicketSiExiste(page)
  await page.reload()
  await expect(page.getByTestId('resumen-turno')).toBeVisible()
  await expect(page.getByLabel('Código')).toBeFocused()
  const z = await abrirConTecla(page, 'z', TITULO_CONTEO)
  const antesZ = await tonosError(page)
  await escanearConLector(page, EAN_COCA)
  await expect(page.getByTestId('aviso-lector')).toHaveText(AVISO_MODAL)
  await expect.poll(() => tonosError(page)).toBeGreaterThan(antesZ)
  await expect(z.getByLabel('Billetes de $20.000')).toHaveValue('')
  await page.keyboard.press('Escape')
  await expect(z).toHaveCount(0)
  await expect(page.getByTestId('ticket-item')).toHaveCount(0)

  expect(posts.filter((p) => p.ruta === '/api/caja/ticket/escanear')).toEqual([])
  expect(posts.filter((p) => p.ruta === RUTA_MOVIMIENTOS || p.ruta.startsWith(RUTA_CIERRE_Z))).toEqual([])
  expect(await turnoAbiertoId(page)).not.toBeNull()
})

// RNF-03 (offline primero): R, Alt+I, Y con un proveedor existente, X con
// Enter y F2 funcionan sin ninguna petición fuera del backend local; las
// externas se cortan y se anotan.
test('cierre: sin peticiones externas', async ({ page }) => {
  const ajenas = vigilarAjenas(page)
  await page.route(
    (url) => !url.href.startsWith(ORIGEN + '/') && !url.href.startsWith(ORIGEN_WS + '/') && !url.href.startsWith('data:'),
    (r) => r.abort(),
  )
  await prepararCaja(page)
  await asegurarProveedor(page, PROVEEDOR_HU20)
  await turnoNuevo(page, 5_000_000)

  const r = await abrirConTecla(page, 'r', TITULO_MOVIMIENTO)
  await r.getByLabel(LABEL_IMPORTE).fill('1000')
  await page.keyboard.press('Enter')
  await expect(r).toHaveCount(0)

  const i = await abrirConTecla(page, 'Alt+i', TITULO_MOVIMIENTO)
  await i.getByLabel(LABEL_IMPORTE).fill('2000')
  await i.getByRole('radio', { name: 'Cambio', exact: true }).click()
  await page.keyboard.press('Enter')
  await expect(i).toHaveCount(0)

  const y = await abrirConTecla(page, 'y', TITULO_PAGO_PROVEEDOR)
  await y.getByLabel('Buscar proveedor').fill('Distribuidora Sur')
  await page.keyboard.press('Enter')
  await expect(y.getByTestId('proveedor-elegido')).toHaveText(PROVEEDOR_HU20)
  await y.getByLabel(LABEL_IMPORTE).fill('3000')
  await page.keyboard.press('Enter')
  await expect(y).toHaveCount(0)

  // $50.000 − $1.000 + $2.000 − $3.000 = $48.000.
  expect(await esperadoAPI(page)).toBe(4_800_000)

  const x = await abrirConTecla(page, 'x', 'Cómo va el turno')
  await expect(x.getByTestId('resumen-cierre')).toContainText('Pagos a proveedores')
  await page.keyboard.press('Enter')
  await expect(x).toHaveCount(0)

  const f2 = await abrirConTecla(page, 'F2', TITULO_CONTEO)
  const r2 = await declarar(page, f2, '48000', TITULO_ARQUEO)
  await expect(r2.getByTestId('declaracion-diferencia')).toHaveText('Diferencia $0')
  await page.keyboard.press('Escape')
  await expect(r2).toHaveCount(0)

  expect(ajenas).toEqual([])
})

// Regresiones de revisión F4: en Y, Enter reintenta si falló la carga inicial;
// Z limpia código pendiente y aviso de última venta para el turno siguiente.
test('cierre: Y reintenta carga fallida con Enter y Z limpia restos para el próximo turno', async ({ page }) => {
  await prepararCaja(page)
  await asegurarProveedor(page, PROVEEDOR_HU20)
  await turnoNuevo(page, 2_000_000)

  let intentos = 0
  await page.route('**/api/proveedores', async (route) => {
    if (route.request().method() === 'GET' && intentos === 0) {
      intentos++
      await route.abort()
      return
    }
    intentos++
    await route.continue()
  })
  const y = await abrirConTecla(page, 'y', TITULO_PAGO_PROVEEDOR)
  await expect(y.getByRole('alert')).toBeVisible()
  await expect(y.getByRole('button', { name: 'Reintentar', exact: true })).toBeVisible()
  await page.keyboard.press('Enter')
  await expect(y.getByRole('alert')).toHaveCount(0)
  await expect(y.getByTestId('proveedor-fila').filter({ hasText: PROVEEDOR_HU20 })).toHaveCount(1)
  expect(intentos).toBe(2)
  await page.keyboard.press('Escape')
  await expect(y).toHaveCount(0)
  await page.unroute('**/api/proveedores')

  await escanearConLector(page, EAN_COCA)
  await pausaHumana(page)
  await page.keyboard.press(' ')
  const cobro = page.getByRole('dialog', { name: TITULO_COBRO })
  await expect(cobro).toBeVisible()
  await pausaHumana(page)
  await elegirMedio(page, 'EFECTIVO')
  await cobro.getByLabel(LABEL_RECIBIDO).fill('1500')
  await page.keyboard.press('Enter')
  await expect(cobro).toHaveCount(0)
  await expect(page.getByTestId('aviso-ultima-venta')).toBeVisible()

  await page.locator('#campo-codigo').fill('12')
  const conteoZ = await abrirConTecla(page, 'z', TITULO_CONTEO)
  const z = await declarar(page, conteoZ, '21500', TITULO_Z)
  await expect(z.getByTestId('declaracion-diferencia')).toHaveText('Diferencia $0')
  await cerrarTurnoZ(z)
  await terminarZ(z)
  await expect(page.getByText('El turno está cerrado')).toBeVisible()

  await pausaHumana(page)
  await page.keyboard.press('f')
  const apertura = page.getByRole('dialog', { name: TITULO_ABRIR_TURNO })
  await expect(apertura).toBeVisible()
  await apertura.getByLabel(LABEL_FONDO_FIJO).fill('20000')
  await page.keyboard.press('Enter')
  await expect(apertura).toHaveCount(0)
  await expect(page.getByTestId('resumen-turno')).toBeVisible()
  await expect(page.locator('#campo-codigo')).toHaveValue('')
  await expect(page.getByTestId('aviso-ultima-venta')).toHaveCount(0)
})

async function asegurarCuitCierreAPI(page: Page, cuit: string, razonSocial: string): Promise<void> {
  const res = await page.request.get('/api/cuits?incluir_bajas=1')
  expect(res.status()).toBe(200)
  const { cuits } = (await res.json()) as { cuits: Array<{ cuit: string; activo: boolean }> }
  const existe = cuits.find((c) => c.cuit === cuit)
  if (!existe) {
    const cr = await page.request.post('/api/cuits', {
      headers: { Origin: ORIGEN },
      data: { cuit, razon_social: razonSocial, pin: PIN_E2E },
    })
    expect(cr.status(), await cr.text()).toBe(201)
  } else if (!existe.activo) {
    const ra = await page.request.post(`/api/cuits/${cuit}/reactivar`, {
      headers: { Origin: ORIGEN },
      data: { pin: PIN_E2E },
    })
    expect(ra.status(), await ra.text()).toBe(200)
  }
}

async function asegurarCuentaCierreAPI(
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

async function bajarCuentaCierreAPI(page: Page, id: number): Promise<void> {
  await page.request.post(`/api/cuentas-cobro/${id}/baja`, {
    headers: { Origin: ORIGEN },
    data: { pin: PIN_E2E },
  })
}

// RF-20, RF-53, RN-04, RN-22, CP-39 @PC-1: arqueo por cuenta y conciliación por
// lote de tarjeta en Cierre X y Cierre Z (con diferencia y pendiente, sin bloquear Z).
test('tarjetaConciliadaEnZ_YDevolucion: totales por cuenta en X/Z y conciliación de lotes en Z sin bloquear', async ({
  page,
}) => {
  await prepararCaja(page)
  await turnoNuevo(page, 2_000_000)

  const cuit = '20123456786'
  await asegurarCuitCierreAPI(page, cuit, 'Almacén Don José')
  const sufijo = Date.now()
  const nombreQR = `Cuenta QR Z ${sufijo}`
  const nombrePosnet = `Posnet Z ${sufijo}`
  const cuentaQRId = await asegurarCuentaCierreAPI(page, {
    cuit,
    nombre: nombreQR,
    admite_qr: true,
    admite_tarjeta: false,
  })
  const cuentaTarjetaId = await asegurarCuentaCierreAPI(page, {
    cuit,
    nombre: nombrePosnet,
    terminal_id: 'TERM-Z',
    admite_qr: false,
    admite_tarjeta: true,
  })

  try {
    const ean10000 = '7798001023116'
    const ean5000 = '7798001023123'
    await asegurarProducto(page, { nombre: 'Queso Z T23', precioCentavos: 1_000_000, codigos: [{ codigo: ean10000 }] })
    await asegurarProducto(page, { nombre: 'Dulce Z T23', precioCentavos: 500_000, codigos: [{ codigo: ean5000 }] })

    await venderAPI(page, EAN_COCA, [{ medio: 'QR', monto_centavos: 150_000, cuenta_cobro_id: cuentaQRId }])
    await venderAPI(page, ean10000, [
      {
        medio: 'TARJETA',
        monto_centavos: 1_000_000,
        cuenta_cobro_id: cuentaTarjetaId,
        marca_tarjeta: 'Visa',
        cuotas: 3,
        recargo_pb: 1000,
        lote: 'L001',
        cupon: `CZ1-${sufijo}`,
      },
    ])
    await venderAPI(page, ean5000, [
      {
        medio: 'TARJETA',
        monto_centavos: 500_000,
        cuenta_cobro_id: cuentaTarjetaId,
        marca_tarjeta: 'Mastercard',
        cuotas: 1,
        recargo_pb: 0,
        lote: 'L002',
        cupon: `CZ2-${sufijo}`,
      },
    ])

    // 1) Cierre X muestra una fila por medio y cuenta, con sus lotes.
    const modalX = await abrirConTecla(page, 'x', 'Cómo va el turno')
    const filas = modalX.locator('[data-testid^="cierre-medio-"]')
    await expect(filas.filter({ hasText: nombreQR })).toContainText('$1.500')
    const posnet = filas.filter({ hasText: nombrePosnet })
    await expect(posnet).toContainText('$16.000')
    await expect(posnet).toContainText('L001')
    await expect(posnet).toContainText('L002')
    await page.keyboard.press('Escape')
    await expect(modalX).toHaveCount(0)

    // 2) Cierre Z concilia L001 con diferencia (-$500) y deja L002 pendiente: NO bloquea el cierre.
    const conteoZ = await abrirConTecla(page, 'z', TITULO_CONTEO)
    const modalZ = await declarar(page, conteoZ, '20000', TITULO_Z)
    // Los campos de cada lote se abren con «Anotar».
    await modalZ.getByTestId('lote-anotar').first().click()
    await expect(modalZ.getByTestId('declaracion-diferencia')).toHaveText('Diferencia $0')

    const panelLotes = modalZ.getByTestId('conciliacion-lotes')
    await expect(panelLotes).toBeVisible()
    const filaL001 = panelLotes.getByTestId('conciliacion-lote-fila').filter({ hasText: 'L001' })
    await expect(filaL001).toContainText('$11.000')
    await filaL001.getByTestId('lote-declarado-input').fill('10500')
    await filaL001.getByTestId('lote-conciliado-check').check()

    // L002 queda pendiente (sin marcar).
    const filaL002 = panelLotes.getByTestId('conciliacion-lote-fila').filter({ hasText: 'L002' })
    await filaL002.getByTestId('lote-anotar').click()
    await expect(filaL002.getByTestId('lote-conciliado-check')).not.toBeChecked()

    // Auditoría M4: L002 conciliado y después otra venta en ese lote: al volver a pedir el resumen deja de estar
    // conciliado y conserva lo declarado; L001, que no cambió, sigue igual.
    await filaL002.getByTestId('lote-conciliado-check').check()
    await expect(filaL002.getByTestId('lote-declarado-input')).toHaveValue('5000')
    await venderAPI(page, ean5000, [
      {
        medio: 'TARJETA',
        monto_centavos: 500_000,
        cuenta_cobro_id: cuentaTarjetaId,
        marca_tarjeta: 'Mastercard',
        cuotas: 1,
        recargo_pb: 0,
        lote: 'L002',
        cupon: `CZ3-${sufijo}`,
      },
    ])
    await pausaHumana(page)
    await page.keyboard.press('Escape')
    await page.getByRole('dialog', { name: TITULO_CONTEO }).getByLabel('Monedas', { exact: true }).fill('0')
    await page.getByRole('dialog', { name: TITULO_CONTEO }).getByTestId('conteo-confirmar').click()
    await expect(filaL002).toContainText('$10.000')
    await expect(filaL002.getByTestId('lote-conciliado-check')).not.toBeChecked()
    await expect(filaL002.getByTestId('lote-declarado-input')).toHaveValue('5000')
    await expect(filaL001.getByTestId('lote-conciliado-check')).toBeChecked()
    await expect(filaL001.getByTestId('lote-declarado-input')).toHaveValue('10500')
    await filaL002.getByTestId('lote-declarado-input').fill('')

    // Enter en un lote pasa al siguiente; en el último no hace nada y no cierra.
    await filaL001.getByTestId('lote-declarado-input').focus()
    await page.keyboard.press('Enter')
    await expect(filaL002.getByTestId('lote-declarado-input')).toBeFocused()
    await pausaHumana(page)
    await page.keyboard.press('Enter')
    await expect(filaL002.getByTestId('lote-declarado-input')).toBeFocused()
    await expect(modalZ).toBeVisible()

    const zRespPromise = page.waitForResponse(
      (r) => r.url().endsWith(RUTA_CIERRE_Z) && r.request().method() === 'POST',
    )
    await cerrarTurnoZ(modalZ)
    const zResp = await zRespPromise
    expect(zResp.status()).toBe(200)
    const zBody = (await zResp.json()) as {
      lotes_pendientes: number
      lotes_con_diferencia: number
      conciliaciones_lote: Array<{
        lote: string
        esperado_centavos: number
        declarado_centavos: number | null
        diferencia_centavos: number | null
        conciliado: boolean
      }>
    }
    expect(zBody.lotes_pendientes).toBe(1)
    expect(zBody.lotes_con_diferencia).toBe(1)
    expect(zBody.conciliaciones_lote).toEqual(
      expect.arrayContaining([
        expect.objectContaining({
          lote: 'L001',
          esperado_centavos: 1_100_000,
          declarado_centavos: 1_050_000,
          diferencia_centavos: -50_000,
          conciliado: true,
        }),
        expect.objectContaining({
          lote: 'L002',
          esperado_centavos: 1_000_000,
          declarado_centavos: null,
          diferencia_centavos: null,
          conciliado: false,
        }),
      ]),
    )

    await terminarZ(modalZ)
    await expect(page.getByText('El turno está cerrado')).toBeVisible()
  } finally {
    await bajarCuentaCierreAPI(page, cuentaQRId)
    await bajarCuentaCierreAPI(page, cuentaTarjetaId)
  }
})
