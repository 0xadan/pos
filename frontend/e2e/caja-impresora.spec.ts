// Caja VIII: impresora Epson y cajón (T-PC1-17). CP-04 de punta a punta con la
// impresora falsa (POS_IMPRESORA=falso → <POS_DIR_DATOS>/impresora-falsa.bin):
// efectivo con Enter abre el cajón y no imprime; P en Escaneo reimprime ese
// ticket sin tocar el que está en curso. P sin ticket avisa con sonido de
// error. En Búsqueda la p escribe. El aviso de la impresora (WS «impresora»)
// no bloquea la caja.
// RF-04, RF-39, RF-47, RN-15, CP-04, @PC-1 HU-04, RF-31, RNF-03.
//
// Contrato de pantalla que asume la spec (CajaPC.svelte, AvisoImpresora.svelte):
//   - Alt+P en Escaneo → POST /api/caja/ticket/reimprimir-ultimo (sin cuerpo).
//     Resultado en data-testid="mensaje-reimpresion" (role="status"):
//       202 → "Imprimiendo ticket Nº 123" (sonido ok);
//       404 sin_ticket → "No hay ticket para reimprimir." (sonido de error).
//   - Aviso WS {tipo:"impresora", datos:{estado, objeto, numero_ticket,
//     dispositivo_id, mensaje}} de este dispositivo → data-testid="aviso-impresora"
//     (role="alert", no es un diálogo) con el mensaje del backend. No toma el
//     foco ni cambia el modo: se puede seguir escaneando y cobrando.
//
// Bytes que se buscan en el archivo (config/impresora.json: 48 columnas, pin 2;
// golden en testdata/escpos/): pulso ESC p 0 25 250; inicio ESC @ ESC t 19;
// corte GS V 66 0; "Nº" = N + 0xA7 en PC858.
import { expect, test, type Page, type WebSocketRoute } from '@playwright/test'
import {
  EAN_COCA,
  MS_HUMANO,
  ORIGEN, ORIGEN_WS,
  abrirEmparejada,
  asegurarCocaCola,
  asegurarProducto,
  asegurarTurnoAbierto,
  contarTonosError,
  escanearConLector,
  leerImpresoraFalsa,
  limpiarTicketSiExiste,
  teclearHumano,
  tonosError,
  esperarConectada, LABEL_RECIBIDO, TITULO_COBRO, elegirMedio,} from './ayudas'

test.describe.configure({ mode: 'serial' })

const PULSO_PIN2 = Buffer.from([0x1b, 0x70, 0x00, 0x19, 0xfa])
const INICIO = Buffer.from([0x1b, 0x40, 0x1b, 0x74, 0x13])
const CORTE = Buffer.from([0x1d, 0x56, 0x42, 0x00])
const RUTA_REIMPRIMIR = '/api/caja/ticket/reimprimir-ultimo'
const MSG_SIN_TICKET = 'No hay ticket para reimprimir.'
const EAN_4950 = '7798001000041'

function ticketN(numero: number): Buffer {
  return Buffer.concat([Buffer.from('Ticket N', 'latin1'), Buffer.from([0xa7]), Buffer.from(` ${numero}`, 'latin1')])
}

function contar(b: Buffer, patron: Buffer): number {
  let n = 0
  for (let i = b.indexOf(patron); i !== -1; i = b.indexOf(patron, i + patron.length)) n++
  return n
}

async function pausaHumana(page: Page): Promise<void> {
  await page.waitForTimeout(MS_HUMANO)
}

async function prepararCaja(page: Page): Promise<void> {
  await contarTonosError(page)
  await abrirEmparejada(page)
  await asegurarTurnoAbierto(page)
  await asegurarCocaCola(page)
  await asegurarProducto(page, { nombre: 'Aceite CP04', precioCentavos: 495_000, codigos: [{ codigo: EAN_4950 }] })
  await limpiarTicketSiExiste(page)
  await page.reload()
  await expect(page.getByTestId('resumen-turno')).toBeVisible()
  await esperarConectada(page)
  await expect(page.getByLabel('Código')).toBeFocused()
}

/**
 * Espera a que el outbox termine lo pendiente de otras specs (tickets con P de
 * caja-cobro, por ejemplo) y devuelve el tamaño del archivo: dos lecturas
 * iguales separadas por 750 ms.
 */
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

function contarPostsReimprimir(page: Page): { n: number } {
  const c = { n: 0 }
  page.on('request', (r) => {
    if (r.method() === 'POST' && new URL(r.url()).pathname === RUTA_REIMPRIMIR) c.n++
  })
  return c
}

test.afterAll(async ({ browser }) => {
  const page = await browser.newPage()
  try {
    await abrirEmparejada(page)
    await limpiarTicketSiExiste(page)
  } finally {
    await page.close()
  }
})

// CP-04 + @PC-1 HU-04 + RF-39 + RF-47: $4.950 en efectivo, paga $5.000, Enter
// (preguntar / no_imprimir) → se abre el cajón, vuelto $50, no se imprime nada;
// después P en Escaneo reimprime ese ticket (con «REIMPRESIÓN») y el ticket en
// curso queda igual.
test('impresora: CP-04 @PC-1 HU-04 efectivo con Enter abre el cajón sin imprimir y P imprime', async ({ page }) => {
  const ajenas: string[] = []
  page.on('request', (r) => {
    const u = r.url()
    if (!u.startsWith(ORIGEN + '/') && !u.startsWith(ORIGEN_WS + '/') && !u.startsWith('data:')) ajenas.push(u)
  })
  await prepararCaja(page)
  const antes = await impresoraQuieta(page)
  const errores0 = await tonosError(page)
  const posts = contarPostsReimprimir(page)

  // 1) CP-04: Espacio, 1, $5.000, Enter.
  await escanearConLector(page, EAN_4950)
  await expect(page.getByTestId('ticket-total')).toHaveText('$4.950')
  await pausaHumana(page)
  await page.keyboard.press(' ')
  const modal = page.getByRole('dialog', { name: TITULO_COBRO })
  await expect(modal).toBeVisible()
  await pausaHumana(page)
  await elegirMedio(page, 'EFECTIVO')
  const recibido = modal.getByLabel(LABEL_RECIBIDO)
  await expect(recibido).toBeFocused()
  await recibido.fill('5000')
  await expect(modal.getByTestId('cobro-vuelto')).toHaveText('$50')
  await pausaHumana(page)
  const respCobro = page.waitForResponse((r) => new URL(r.url()).pathname === '/api/caja/ticket/cobrar')
  await page.keyboard.press('Enter')
  const cobro = await respCobro
  expect(cobro.status()).toBe(200)
  const numero = ((await cobro.json()) as { venta: { numero_ticket: number } }).venta.numero_ticket
  expect(numero).toBeGreaterThan(0)
  await expect(modal).toHaveCount(0)
  await expect(page.getByTestId('aviso-ultima-venta')).toContainText('$50')

  // Se abre el cajón (el pulso llega por el outbox, sin bloquear la caja).
  await expect.poll(() => leerImpresoraFalsa().subarray(antes).indexOf(PULSO_PIN2), { timeout: 15_000 }).toBe(0)

  // 2) Ticket en curso: P no lo toca.
  await escanearConLector(page, EAN_COCA)
  await expect(page.getByTestId('ticket-item')).toHaveCount(1)
  await expect(page.getByTestId('ticket-total')).toHaveText('$1.500')

  // 3) P en Escaneo imprime el ticket de la venta.
  await pausaHumana(page)
  await page.keyboard.press('Alt+p')
  await expect(page.getByTestId('mensaje-reimpresion')).toHaveText(`Imprimiendo ticket Nº ${numero}`)
  expect(posts.n).toBe(1)
  await expect(page.getByTestId('indicador-modo')).toHaveText('Modo Escaneo')
  await expect(page.getByLabel('Código')).toBeFocused()
  await expect(page.getByTestId('ticket-item')).toHaveCount(1)
  await expect(page.getByTestId('ticket-total')).toHaveText('$1.500')

  await expect.poll(() => leerImpresoraFalsa().subarray(antes).includes(CORTE), { timeout: 15_000 }).toBe(true)
  const nuevos = leerImpresoraFalsa().subarray(antes)
  // Todo lo nuevo: un pulso y después un solo ticket, el original (con Enter no se imprimió).
  expect(nuevos.indexOf(PULSO_PIN2)).toBe(0)
  expect(contar(nuevos, PULSO_PIN2)).toBe(1)
  expect(contar(nuevos, INICIO)).toBe(1)
  expect(nuevos.indexOf(INICIO)).toBe(PULSO_PIN2.length)
  expect(contar(nuevos, CORTE)).toBe(1)
  expect(nuevos.subarray(nuevos.length - CORTE.length).equals(CORTE)).toBe(true)
  expect(nuevos.includes(Buffer.from('REIMPRESI', 'latin1'))).toBe(false)
  expect(nuevos.includes(ticketN(numero))).toBe(true)
  expect(nuevos.includes(Buffer.from('$4.950,00', 'latin1'))).toBe(true)
  expect(nuevos.includes(Buffer.from('$5.000,00', 'latin1'))).toBe(true)
  expect(nuevos.includes(Buffer.from('$50,00', 'latin1'))).toBe(true)
  expect(nuevos.includes(Buffer.from('Coca-Cola', 'latin1'))).toBe(false)

  // 4) Pedido de nuevo: ahora sí es una reimpresión, sin pulso.
  const desde = leerImpresoraFalsa().length
  await pausaHumana(page)
  await page.keyboard.press('Alt+p')
  await expect
    .poll(() => leerImpresoraFalsa().subarray(desde).includes(Buffer.from('REIMPRESI', 'latin1')), { timeout: 15_000 })
    .toBe(true)
  expect(leerImpresoraFalsa().subarray(desde).includes(PULSO_PIN2)).toBe(false)

  expect(await tonosError(page)).toBe(errores0)
  expect(ajenas).toEqual([])
  await limpiarTicketSiExiste(page)
})

// RF-47 + RN-15: P sin ticket para reimprimir → sonido de error y mensaje, sin
// imprimir (el backend real ya tiene ventas de otras specs: el 404 se simula;
// el 404 real lo cubre TestHTTP_ReimprimirUltimo). En Búsqueda la p escribe.
test('impresora: RF-47 P sin ticket avisa con error y en Búsqueda la p escribe', async ({ page }) => {
  await prepararCaja(page)
  const posts = contarPostsReimprimir(page)
  await page.route(`**${RUTA_REIMPRIMIR}`, (r) =>
    r.fulfill({
      status: 404,
      contentType: 'application/json',
      body: JSON.stringify({ error: { codigo: 'sin_ticket', mensaje: MSG_SIN_TICKET } }),
    }),
  )
  const antes = await impresoraQuieta(page)
  const errores0 = await tonosError(page)

  await pausaHumana(page)
  await page.keyboard.press('Alt+p')
  await expect(page.getByTestId('mensaje-reimpresion')).toHaveText(MSG_SIN_TICKET)
  expect(posts.n).toBe(1)
  await expect.poll(() => tonosError(page)).toBeGreaterThan(errores0)
  await expect(page.getByTestId('indicador-modo')).toHaveText('Modo Escaneo')
  await expect(page.getByLabel('Código')).toBeFocused()

  // FIX-20261231: la «P» sola reimprime igual que Alt+P, sin escribir en el campo.
  await pausaHumana(page)
  await page.keyboard.press('p')
  await expect.poll(() => posts.n).toBe(2)
  await expect(page.getByLabel('Código')).toHaveValue('')

  // RN-15: en Búsqueda la p escribe y no reimprime.
  await pausaHumana(page)
  await page.keyboard.press('m')
  const campo = page.getByTestId('panel-busqueda').getByLabel('Buscar')
  await expect(campo).toBeFocused()
  await teclearHumano(campo, 'pp')
  await expect(campo).toHaveValue('pp')
  expect(posts.n).toBe(2)
  await page.keyboard.press('Escape')
  await expect(page.getByTestId('indicador-modo')).toHaveText('Modo Escaneo')

  await page.unroute(`**${RUTA_REIMPRIMIR}`)
  expect(await impresoraQuieta(page)).toBe(antes)
})

// RF-47 + RF-39: el aviso de la impresora (ticket descartado, cajón) se ve sin
// bloquear: se sigue escaneando y se abre el cobro. Solo los de este
// dispositivo. El aviso se inyecta en el WS real (no hay forma de hacer fallar
// la impresora falsa desde Playwright; la falla real la cubre TestAvisos).
test('impresora: RF-47 RF-39 el aviso de la impresora no bloquea la caja', async ({ page }) => {
  const sockets: WebSocketRoute[] = []
  await page.routeWebSocket(/\/ws$/, (ws) => {
    ws.connectToServer() // reenvía todo al backend real
    sockets.push(ws)
  })
  await prepararCaja(page)
  const ses = await page.request.get('/api/sesion')
  expect(ses.status()).toBe(200)
  const dispositivoId = ((await ses.json()) as { dispositivo: { id: number } }).dispositivo.id
  const ws = sockets.at(-1)
  expect(ws).toBeDefined()

  const aviso = (datos: Record<string, unknown>) =>
    ws!.send(
      JSON.stringify({
        tipo: 'impresora',
        datos: { estado: 'descartado', objeto: 'ticket', numero_ticket: 123, dispositivo_id: dispositivoId, ...datos },
      }),
    )

  // De otro dispositivo: no se muestra.
  aviso({ dispositivo_id: dispositivoId + 1000, mensaje: 'No se imprimió el ticket Nº 999. Revisá la impresora y apretá Alt+P para reimprimir.' })
  await page.waitForTimeout(300)
  await expect(page.getByTestId('aviso-impresora')).toHaveCount(0)

  // Ticket descartado: se ve, no es un diálogo, no cambia el modo ni el foco.
  const msgTicket = 'No se imprimió el ticket Nº 123. Revisá la impresora y apretá Alt+P para reimprimir.'
  aviso({ mensaje: msgTicket })
  const avisoVisible = page.getByTestId('aviso-impresora')
  await expect(avisoVisible).toContainText(msgTicket)
  await expect(page.getByRole('dialog')).toHaveCount(0)
  await expect(page.getByTestId('indicador-modo')).toHaveText('Modo Escaneo')
  await expect(page.getByLabel('Código')).toBeFocused()

  // Se sigue escaneando y cobrando con el aviso a la vista.
  await escanearConLector(page, EAN_COCA)
  await expect(page.getByTestId('ticket-item')).toHaveCount(1)
  await pausaHumana(page)
  await page.keyboard.press(' ')
  const modal = page.getByRole('dialog', { name: TITULO_COBRO })
  await expect(modal).toBeVisible()
  await page.keyboard.press('Escape')
  await expect(modal).toHaveCount(0)

  // Cajón: se suma al del ticket (un aviso por objeto).
  const msgCajon = 'No se pudo abrir el cajón. Revisá la impresora.'
  aviso({ objeto: 'cajon', numero_ticket: 124, mensaje: msgCajon })
  await expect(avisoVisible).toContainText(msgCajon)
  await expect(page.getByTestId('indicador-modo')).toHaveText('Modo Escaneo')

  await limpiarTicketSiExiste(page)
})
