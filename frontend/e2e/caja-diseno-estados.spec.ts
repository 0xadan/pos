// T-DIS-02 Tanda 3 (decisión 4 del Dueño): estados vacío, sin turno, sin red, error y banda de avisos.
// RF-01, RF-20, RF-31, RF-39, RF-47, RN-15, RNF-03, CP-02, ADR 0028. Pruebas en rojo hasta implementar.
//
// Contrato de la interfaz (CajaAvisos.svelte, CajaTicket.svelte, CajaSinTurno.svelte, IndicadorConexion.svelte):
//   - Banda de avisos: UN solo elemento data-testid="banda-avisos" (role="alert" o "status"), siempre a la
//     vista cuando hay algún aviso y ausente (0 elementos) cuando no hay ninguno. Muestra solo el aviso de
//     mayor prioridad (QR > error de código > impresora > tope > reimpresión > informativos; ronda 1 de F4); los demás
//     avisos activos no están en el DOM. Los data-testid y textos de cada aviso actual se conservan, ahora
//     DENTRO de la banda:
//       código inexistente  -> data-testid="aviso-codigo-inexistente", texto «Ese código no existe.» + el
//                              código entre paréntesis y los botones «Crear producto ahora» y «Descartar (Esc)»
//       impresora           -> data-testid="aviso-impresora" (contenedor) y "aviso-impresora-ticket" / "-cajon" / "-caja"
//       QR                  -> "aviso-qr-pagado", "aviso-qr-sin-venta", "aviso-qr-no-cobrado"
//       tope                -> los de AvisoTope (sin testid propio: se identifica por su texto)
//       reimpresión         -> "mensaje-reimpresion"
//       informativo         -> "aviso-caja" (texto + «Cerrar (Esc)»)
//     La última venta NO va en la banda: es la tarjeta del estado vacío del ticket (abajo).
//   - Estado vacío del ticket: data-testid="ticket-vacio" (sin ítems), que CONTIENE a
//     data-testid="aviso-ultima-venta" con «Venta cobrada…: $total» y «Vuelto: $x» cuando hubo efectivo.
//     Con ítems en el ticket no hay ticket-vacio ni aviso-ultima-venta.
//   - Sin turno: data-testid="caja-sin-turno" con el texto «Sin turno abierto» y el botón «Abrir turno (F)»
//     de alto >= 44 px y ancho >= 44 px; el modal «Abrir turno» tiene el campo «Fondo fijo» y los botones
//     «Confirmar (Enter)» y «Cancelar (Esc)» también >= 44 px de alto. Se opera con click/tap, sin teclado.
//   - Conexión: cuando anda bien, el indicador no muestra texto. Al cortarse el WebSocket, un role=status
//     dice «Sin conexión con el sistema» (sin «Sin internet»). La caja sigue vendiendo en efectivo (RNF-03).
//   - Código inexistente: aviso-codigo-inexistente, un tono de error (RF-31), el ticket intacto y el foco
//     sigue en el campo Código (#campo-codigo).
import { expect, test, type Page, type WebSocketRoute } from '@playwright/test'
import {
  EAN_COCA,
  TXT_SIN_CONEXION,
  abrirEmparejada,
  asegurarCocaCola,
  asegurarTurnoAbierto,
  contarTonosError,
  escanearConLector,
  limpiarTicketSiExiste,
  tonosError, TITULO_COBRO, elegirMedio,} from './ayudas'

const EAN_INEXISTENTE = '7799999999990'
const TXT_CODIGO = 'Ese código no existe.'
const MSG_IMPRESORA = 'No se imprimió el ticket Nº 123. Revisá la impresora y apretá P para reimprimir.'

const banda = (page: Page) => page.getByTestId('banda-avisos')
const enCodigo = (page: Page) => page.evaluate(() => document.activeElement?.id ?? '')

async function prepararCaja(page: Page): Promise<void> {
  await abrirEmparejada(page)
  await asegurarTurnoAbierto(page)
  await asegurarCocaCola(page)
  await limpiarTicketSiExiste(page)
  await page.reload()
  await expect(page.getByLabel('Código')).toBeFocused()
}

async function altoMinimo(page: Page, loc: ReturnType<Page['getByRole']>): Promise<void> {
  const caja = await loc.boundingBox()
  expect(caja).not.toBeNull()
  expect(caja!.height).toBeGreaterThanOrEqual(44)
  expect(caja!.width).toBeGreaterThanOrEqual(44)
}

// RF-01 CP-02 RF-31 RN-15: el error de código vive en la banda, suena una vez y no saca el foco de Código.
test('estados: código inexistente en la banda, con tono de error y foco en Código', async ({ page }) => {
  await contarTonosError(page)
  await prepararCaja(page)
  await escanearConLector(page, EAN_COCA)
  await expect(page.getByTestId('ticket-item')).toHaveCount(1)
  const antes = await tonosError(page)

  await escanearConLector(page, EAN_INEXISTENTE)
  const aviso = banda(page).getByTestId('aviso-codigo-inexistente')
  await expect(aviso).toContainText(TXT_CODIGO)
  await expect(aviso).toContainText(EAN_INEXISTENTE)
  await expect(aviso.getByRole('button', { name: 'Crear producto ahora' })).toBeVisible()
  await expect(aviso.getByRole('button', { name: /Descartar/ })).toBeVisible()
  await expect(page.getByTestId('banda-avisos')).toHaveCount(1)
  // Un tono de error (RF-31) son 2 notas 'sawtooth' (audio.error()): +2 en el contador, no +1.
  expect(await tonosError(page)).toBe(antes + 2)
  expect(await enCodigo(page)).toBe('campo-codigo')
  await expect(page.getByTestId('ticket-item')).toHaveCount(1)
  await expect(page.getByTestId('ticket-total')).toHaveText('$1.500')

  // Descartar devuelve la banda a «sin avisos» y el foco sigue en Código.
  await page.keyboard.press('Escape')
  await expect(banda(page)).toHaveCount(0)
  expect(await enCodigo(page)).toBe('campo-codigo')
})

// Prioridad en pantalla: con error de código e impresora a la vez, solo se ve el de código; al descartarlo,
// aparece el de la impresora (los textos y testid de cada aviso se conservan).
test('estados: una sola banda; el error de código le gana a la impresora', async ({ page }) => {
  const sockets: WebSocketRoute[] = []
  await page.routeWebSocket(/\/ws$/, (ws) => {
    ws.connectToServer()
    sockets.push(ws)
  })
  await prepararCaja(page)
  const ses = await page.request.get('/api/sesion')
  const dispositivoId = ((await ses.json()) as { dispositivo: { id: number } }).dispositivo.id
  const ws = sockets.at(-1)!

  await expect(banda(page)).toHaveCount(0)
  ws.send(JSON.stringify({ tipo: 'impresora', datos: { estado: 'descartado', objeto: 'ticket', numero_ticket: 123, dispositivo_id: dispositivoId, mensaje: MSG_IMPRESORA } }))
  await expect(banda(page).getByTestId('aviso-impresora-ticket')).toContainText(MSG_IMPRESORA)
  await expect(page.getByRole('dialog')).toHaveCount(0)
  await expect(page.getByLabel('Código')).toBeFocused()

  await escanearConLector(page, EAN_INEXISTENTE)
  await expect(banda(page).getByTestId('aviso-codigo-inexistente')).toContainText(TXT_CODIGO)
  await expect(page.getByTestId('banda-avisos')).toHaveCount(1)
  await expect(page.getByTestId('aviso-impresora-ticket')).toHaveCount(0)

  await page.keyboard.press('Escape')
  await expect(page.getByTestId('aviso-codigo-inexistente')).toHaveCount(0)
  await expect(banda(page).getByTestId('aviso-impresora-ticket')).toContainText(MSG_IMPRESORA)
  await expect(page.getByTestId('banda-avisos')).toHaveCount(1)
})

// RF-20 CP-02 RN-15: tras cobrar en efectivo, el ticket vacío muestra la tarjeta con el vuelto de la última venta.
test('estados: la tarjeta de vuelto de la última venta está en el ticket vacío', async ({ page }) => {
  await prepararCaja(page)
  await expect(page.getByTestId('ticket-vacio')).toBeVisible()
  await expect(page.getByTestId('aviso-ultima-venta')).toHaveCount(0)

  await escanearConLector(page, EAN_COCA)
  await expect(page.getByTestId('ticket-total')).toHaveText('$1.500')
  await expect(page.getByTestId('ticket-vacio')).toHaveCount(0)
  await page.waitForTimeout(150) // pausa humana: Espacio justo después del lector sería ráfaga
  await page.keyboard.press(' ')
  const modal = page.getByRole('dialog', { name: TITULO_COBRO })
  await expect(modal).toBeVisible()
  await page.waitForTimeout(150)
  await elegirMedio(page, 'EFECTIVO')
  await modal.getByLabel('Efectivo recibido').fill('2000')
  await expect(modal.getByTestId('cobro-vuelto')).toHaveText('$500')
  await page.waitForTimeout(150)
  await page.keyboard.press('Enter')
  await expect(modal).toHaveCount(0)

  const tarjeta = page.getByTestId('ticket-vacio').getByTestId('aviso-ultima-venta')
  await expect(tarjeta).toContainText('$1.500')
  await expect(tarjeta).toContainText('Vuelto: $500')
  // No está en la banda de avisos.
  await expect(banda(page).getByTestId('aviso-ultima-venta')).toHaveCount(0)
  await expect(page.getByTestId('aviso-ultima-venta')).toHaveCount(1)

  // Al agregar un ítem nuevo, la tarjeta se va con el estado vacío.
  await escanearConLector(page, EAN_COCA)
  await expect(page.getByTestId('ticket-item')).toHaveCount(1)
  await expect(page.getByTestId('aviso-ultima-venta')).toHaveCount(0)
  await limpiarTicketSiExiste(page)
})

// RF-20 ADR 0028: sin turno, la apertura se opera con mouse/táctil (controles >= 44 px), sin teclado.
// El turno se simula en la lectura (no se toca el estado real del backend compartido por las specs).
test('estados: sin turno, la apertura es usable con mouse y táctil (>= 44 px)', async ({ page }) => {
  await page.route('**/api/caja/turno', (r) => {
    if (r.request().method() === 'GET') return r.fulfill({ status: 200, contentType: 'application/json', body: JSON.stringify({ turno: null }) })
    return r.fallback()
  })
  await abrirEmparejada(page)

  const sinTurno = page.getByTestId('caja-sin-turno')
  await expect(sinTurno).toBeVisible()
  await expect(sinTurno).toContainText('Sin turno abierto')
  await expect(page.getByTestId('resumen-turno')).toHaveCount(0)
  await expect(page.getByTestId('banda-avisos')).toHaveCount(0)

  const abrir = sinTurno.getByRole('button', { name: 'Abrir turno (F)' })
  await altoMinimo(page, abrir)
  await abrir.click()

  const modal = page.getByRole('dialog', { name: 'Abrir turno' })
  await expect(modal).toBeVisible()
  await expect(modal.getByLabel('Fondo fijo')).toBeFocused()
  await altoMinimo(page, modal.getByLabel('Fondo fijo'))
  await altoMinimo(page, modal.getByRole('button', { name: 'Confirmar (Enter)', exact: true }))
  const cancelar = modal.getByRole('button', { name: 'Cancelar (Esc)', exact: true })
  await altoMinimo(page, cancelar)
  await cancelar.click()
  await expect(modal).toHaveCount(0)
  await expect(sinTurno).toBeVisible()
})

// RNF-03 decisión 4: sin el WebSocket la caja avisa «Sin conexión con el sistema» y sigue cobrando efectivo.
test('estados: sin conexión con el sistema, la caja sigue vendiendo en efectivo', async ({ page }) => {
  let cortado = false
  const abiertas: WebSocketRoute[] = []
  await page.routeWebSocket(/\/ws$/, (ws) => {
    if (cortado) {
      void ws.close({ code: 1011, reason: 'corte de prueba' })
      return
    }
    ws.connectToServer()
    abiertas.push(ws)
  })
  await prepararCaja(page)

  // Anda bien: ningún aviso de conexión (ni «Sin internet», que queda para otra tarea).
  await expect(page.getByText(TXT_SIN_CONEXION)).toHaveCount(0)
  await expect(page.getByText(/Sin internet/i)).toHaveCount(0)

  cortado = true
  for (const ws of abiertas.splice(0)) await ws.close({ code: 1011, reason: 'corte de prueba' })
  const estado = page.getByRole('status').filter({ hasText: TXT_SIN_CONEXION })
  await expect(estado).toBeVisible()
  await expect(page.getByText(/Sin internet/i)).toHaveCount(0)
  // El texto de conexión no es un aviso de la banda.
  await expect(banda(page)).toHaveCount(0)

  // Offline en efectivo: escanear, cobrar con vuelto y ver la tarjeta de la venta.
  await page.getByLabel('Código').click()
  await escanearConLector(page, EAN_COCA)
  await expect(page.getByTestId('ticket-total')).toHaveText('$1.500')
  await page.waitForTimeout(150)
  await page.keyboard.press(' ')
  const modal = page.getByRole('dialog', { name: TITULO_COBRO })
  await expect(modal).toBeVisible()
  await page.waitForTimeout(150)
  await elegirMedio(page, 'EFECTIVO')
  await modal.getByLabel('Efectivo recibido').fill('2000')
  await page.waitForTimeout(150)
  await page.keyboard.press('Enter')
  await expect(modal).toHaveCount(0)
  await expect(page.getByTestId('ticket-vacio').getByTestId('aviso-ultima-venta')).toContainText('$1.500')
  await expect(estado).toBeVisible()

  // Se libera: reconecta sola y el indicador vuelve a callar.
  cortado = false
  await expect(page.getByText(TXT_SIN_CONEXION)).toHaveCount(0, { timeout: 45_000 })
})
