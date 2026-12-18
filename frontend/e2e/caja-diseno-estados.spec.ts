// T-DIS-02 Tanda 3 (decisión 4 del Dueño): estados vacío, sin turno, sin red, error y banda de avisos.
// RF-01, RF-20, RF-31, RF-39, RF-47, RN-15, RNF-03, CP-02, ADR 0028. Pruebas en rojo hasta implementar.
//
// Contrato de la interfaz (CajaAvisos.svelte, CajaTicket.svelte, CajaSinTurno.svelte, IndicadorConexion.svelte):
//   - Banda de avisos: UN solo elemento data-testid="banda-avisos" (role="alert" o "status"), siempre a la
//     vista cuando hay algún aviso y ausente (0 elementos) cuando no hay ninguno. Muestra solo el aviso de
//     mayor prioridad (QR > error de código > impresora > tope > reimpresión > informativos; ronda 1 de F4); los demás
//     avisos activos no están en el DOM. Los data-testid y textos de cada aviso actual se conservan, ahora
//     DENTRO de la banda:
//       código inexistente  -> data-testid="aviso-codigo-inexistente", como el lienzo (T-DIS-05): aviso rojo bajo
//                              el campo, «No existe el código N. No se agregó nada al ticket.», botón
//                              «Crear producto» y ✕ «Cerrar aviso»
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
//     de alto >= 44 px y ancho >= 44 px; el modal «Abrí el turno para vender» tiene el campo del fondo y los
//     botones «Abrir turno…» y la ✕ «Volver a la caja» también >= 44 px de alto. Se opera con click/tap, sin teclado.
//   - Conexión: cuando anda bien, el indicador no muestra texto. Al cortarse el WebSocket, un role=status
//     dice «Sin conexión con el sistema» (sin «Sin internet»). La caja sigue vendiendo en efectivo (RNF-03).
//   - Código inexistente: aviso-codigo-inexistente, un tono de error (RF-31), el ticket intacto y el foco
//     sigue en el campo Código (#campo-codigo).
import { expect, test, type Page, type WebSocketRoute } from '@playwright/test'
import {
  BOTON_CERRAR_AVISO,
  BOTON_CREAR_PRODUCTO,
  BOTON_REIMPRIMIR,
  BOTON_BUSCAR,
  EAN_COCA,
  TXT_CODIGO_INEXISTENTE,
  TXT_ESCANEA_EMPEZAR,
  TXT_NADA_AGREGADO,
  TXT_PLACEHOLDER_CODIGO,
  TXT_SIN_CONEXION,
  abrirEmparejada,
  asegurarCocaCola,
  asegurarProducto,
  asegurarTurnoAbierto,
  contarTonosError,
  escanearConLector,
  limpiarTicketSiExiste,
  tonosError, LABEL_RECIBIDO, TITULO_COBRO, elegirMedio,
  LABEL_FONDO_FIJO,
  NOMBRE_CERRAR_MODAL,
  TITULO_ABRIR_TURNO,
} from './ayudas'

const EAN_INEXISTENTE = '7799999999990'
const MSG_IMPRESORA = 'No se imprimió el ticket Nº 123. Revisá la impresora y apretá Alt+P para reimprimir.'

const banda = (page: Page) => page.getByTestId('banda-avisos')
const codigoCampo = (page: Page) => page.locator('#campo-codigo')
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
  await expect(aviso).toContainText(TXT_CODIGO_INEXISTENTE(EAN_INEXISTENTE))
  await expect(aviso).toContainText(TXT_NADA_AGREGADO)
  await expect(aviso.getByRole('button', { name: BOTON_CREAR_PRODUCTO, exact: true })).toBeVisible()
  await expect(aviso.getByRole('button', { name: BOTON_CERRAR_AVISO })).toBeVisible()
  // Lienzo (CajaError; T-DIS-07: columna de productos a la izquierda): el aviso va bajo el campo y sobre el panel, sin invadir el ticket,
  // el campo queda con el código y el borde rojo hasta la próxima lectura.
  const cajaAviso = (await aviso.boundingBox())!
  const cajaCampo = (await page.getByTestId('campo-codigo-caja').boundingBox())!
  const cajaPanel = (await page.getByTestId('panel-lateral').boundingBox())!
  const cajaTicket = (await page.getByTestId('ticket-lista').boundingBox())!
  expect(cajaAviso.y).toBeGreaterThanOrEqual(cajaCampo.y + cajaCampo.height - 1)
  expect(cajaAviso.y + cajaAviso.height).toBeLessThanOrEqual(cajaPanel.y + 1)
  expect(cajaAviso.x + cajaAviso.width).toBeLessThanOrEqual(cajaTicket.x)
  await expect(page.getByTestId('campo-codigo-caja')).toHaveAttribute('data-error', 'true')
  expect(await page.getByTestId('campo-codigo-caja').evaluate((el) => getComputedStyle(el).borderTopColor)).toBe('rgb(164, 35, 28)')
  await expect(codigoCampo(page)).toHaveAttribute('placeholder', EAN_INEXISTENTE)
  await expect(codigoCampo(page)).toHaveValue('')
  await expect(page.getByTestId('banda-avisos')).toHaveCount(1)
  // Un tono de error (RF-31) son 2 notas 'sawtooth' (audio.error()): +2 en el contador, no +1.
  expect(await tonosError(page)).toBe(antes + 2)
  expect(await enCodigo(page)).toBe('campo-codigo')
  await expect(page.getByTestId('ticket-item')).toHaveCount(1)
  await expect(page.getByTestId('ticket-total')).toHaveText('$1.500')

  // Descartar devuelve la banda a «sin avisos» y el foco sigue en Código.
  await page.keyboard.press('Escape')
  await expect(banda(page)).toHaveCount(0)
  await expect(page.getByTestId('campo-codigo-caja')).not.toHaveAttribute('data-error', 'true')
  await expect(codigoCampo(page)).toHaveAttribute('placeholder', TXT_PLACEHOLDER_CODIGO)
  expect(await enCodigo(page)).toBe('campo-codigo')
})

// Relevamiento completo (M4, lienzo CajaError): con la lista larga, al aparecer o irse la banda el último
// renglón sigue a la vista (la lista se achica y vuelve a correr al final).
function conVerificador(base12: string): string {
  const suma = [...base12].reduce((acc, d, i) => acc + Number(d) * (i % 2 === 0 ? 1 : 3), 0)
  return base12 + String((10 - (suma % 10)) % 10)
}

async function ultimoAlaVista(page: Page): Promise<void> {
  await expect(async () => {
    const lista = (await page.getByTestId('ticket-desplazable').boundingBox())!
    const fila = (await page.locator('[data-testid="ticket-item"][data-ultimo="true"]').boundingBox())!
    expect(fila.y).toBeGreaterThanOrEqual(lista.y - 1)
    expect(fila.y + fila.height).toBeLessThanOrEqual(lista.y + lista.height + 1)
  }).toPass({ timeout: 3_000 })
}

test('estados: el último renglón queda a la vista cuando aparece y se va la banda de error', async ({ page }) => {
  await prepararCaja(page)
  const codigos: string[] = []
  for (let i = 1; i <= 10; i++) {
    const codigo = conVerificador(`7799900000${String(i).padStart(2, '0')}`)
    codigos.push(codigo)
    await asegurarProducto(page, { nombre: `Renglón M4 ${i}`, precioCentavos: 10_000 * i, codigos: [{ codigo }] })
  }
  for (const [i, codigo] of codigos.entries()) {
    await escanearConLector(page, codigo)
    await expect(page.getByTestId('ticket-item')).toHaveCount(i + 1)
    await page.waitForTimeout(150)
  }
  // La lista tiene que desbordar para que la prueba diga algo.
  const desborda = await page.getByTestId('ticket-desplazable').evaluate((el) => el.scrollHeight > el.clientHeight)
  expect(desborda).toBe(true)
  await ultimoAlaVista(page)

  await escanearConLector(page, EAN_INEXISTENTE)
  await expect(banda(page).getByTestId('aviso-codigo-inexistente')).toBeVisible()
  await ultimoAlaVista(page)

  await page.keyboard.press('Escape')
  await expect(banda(page)).toHaveCount(0)
  await ultimoAlaVista(page)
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
  await expect(banda(page).getByTestId('aviso-codigo-inexistente')).toContainText(TXT_CODIGO_INEXISTENTE(EAN_INEXISTENTE))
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
  // Lienzo (CajaVacia): encabezado con rótulos (sin resumen) y el ícono con «Escaneá un producto…».
  await expect(page.getByTestId('ticket-cabecera')).toHaveText('Producto')
  await expect(page.getByTestId('ticket-resumen')).toHaveCount(0)
  await expect(page.getByTestId('ticket-vacio')).toContainText(TXT_ESCANEA_EMPEZAR)
  await expect(page.getByTestId('ticket-vacio')).not.toContainText('Todavía no hay ítems')

  await escanearConLector(page, EAN_COCA)
  await expect(page.getByTestId('ticket-total')).toHaveText('$1.500')
  await expect(page.getByTestId('ticket-vacio')).toHaveCount(0)
  await page.waitForTimeout(150) // pausa humana: Espacio justo después del lector sería ráfaga
  await page.keyboard.press(' ')
  const modal = page.getByRole('dialog', { name: TITULO_COBRO })
  await expect(modal).toBeVisible()
  await page.waitForTimeout(150)
  await elegirMedio(page, 'EFECTIVO')
  await modal.getByLabel(LABEL_RECIBIDO).fill('2000')
  await expect(modal.getByTestId('cobro-vuelto')).toHaveText('$500')
  await page.waitForTimeout(150)
  await page.keyboard.press('Enter')
  await expect(modal).toHaveCount(0)

  const tarjeta = page.getByTestId('ticket-vacio').getByTestId('aviso-ultima-venta')
  await expect(tarjeta).toContainText('Vuelto')
  await expect(tarjeta.getByTestId('ultima-venta-vuelto')).toHaveText('$500')
  // El vuelto es el protagonista: 4 em (64 px a 16 px de base), verde del lienzo.
  const tam = await tarjeta.getByTestId('ultima-venta-vuelto').evaluate((el) => parseFloat(getComputedStyle(el).fontSize))
  expect(tam).toBeGreaterThanOrEqual(60)
  // Decisión 3 del relevamiento completo: lo recibido en efectivo, no el total ($1.500).
  await expect(tarjeta.getByTestId('ultima-venta-detalle')).toHaveText(/^Cobrado \$2\.000 en efectivo · \d{2}:\d{2}$/)
  const reimprimir = tarjeta.getByRole('button', { name: BOTON_REIMPRIMIR })
  expect((await reimprimir.boundingBox())!.height).toBeGreaterThanOrEqual(44)
  await expect(tarjeta.getByRole('button', { name: 'Cerrar' })).toHaveCount(0)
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

  const modal = page.getByRole('dialog', { name: TITULO_ABRIR_TURNO })
  await expect(modal).toBeVisible()
  await expect(modal.getByLabel(LABEL_FONDO_FIJO)).toBeFocused()
  await altoMinimo(page, modal.getByLabel(LABEL_FONDO_FIJO))
  await altoMinimo(page, modal.getByRole('button', { name: /^Abrir turno/ }))
  const cancelar = modal.getByRole('button', { name: NOMBRE_CERRAR_MODAL, exact: true })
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
  await modal.getByLabel(LABEL_RECIBIDO).fill('2000')
  await page.waitForTimeout(150)
  await page.keyboard.press('Enter')
  await expect(modal).toHaveCount(0)
  await expect(page.getByTestId('ticket-vacio').getByTestId('aviso-ultima-venta')).toContainText('Cobrado $2.000 en efectivo') // lo recibido (decisión 3)
  await expect(estado).toBeVisible()

  // Se libera: reconecta sola y el indicador vuelve a callar.
  cortado = false
  await expect(page.getByText(TXT_SIN_CONEXION)).toHaveCount(0, { timeout: 45_000 })
})

// T-DIS-05 tanda 3 (lienzo Main/CajaBusqueda): botón «Buscar» con la tecla A, campo con el texto del lienzo y
// búsqueda como desplegable sobre el campo principal («Nombre»), con el pie del lienzo.
test('campo: placeholder y botón «Buscar» del lienzo; Buscar abre el desplegable sobre el campo «Nombre»', async ({ page }) => {
  await prepararCaja(page)
  await expect(codigoCampo(page)).toHaveAttribute('placeholder', TXT_PLACEHOLDER_CODIGO)
  const peso = await codigoCampo(page).evaluate((el) => getComputedStyle(el).fontWeight)
  expect(Number(peso)).toBeLessThan(600)
  await expect(page.getByRole('button', { name: 'Buscar por nombre' })).toHaveCount(0)
  const boton = page.getByTestId('boton-buscar-nombre')
  await expect(boton).toContainText(BOTON_BUSCAR)
  await expect(boton).toBeEnabled()
  expect((await boton.boundingBox())!.height).toBeGreaterThanOrEqual(44)

  await boton.click()
  await expect(page.getByTestId('indicador-modo')).toHaveText('BÚSQUEDA')
  const panel = page.getByTestId('panel-busqueda')
  await expect(panel).toBeVisible()
  // El campo principal cambia de rol: etiqueta «Nombre», fondo crema y borde ámbar (no hay otro campo aparte).
  await expect(page.getByTestId('campo-busqueda-caja')).toContainText('Nombre')
  expect(await page.getByTestId('campo-busqueda-caja').evaluate((el) => getComputedStyle(el).borderTopColor)).toBe('rgb(178, 106, 0)')
  const campo = (await page.getByTestId('campo-busqueda-caja').boundingBox())!
  const codigoCaja = (await page.getByTestId('campo-codigo-caja').boundingBox())!
  expect(Math.abs(campo.y - codigoCaja.y)).toBeLessThan(2)
  await expect(panel.getByLabel('Buscar')).toBeFocused()
  await panel.getByLabel('Buscar').fill('coca')
  const lista = page.getByTestId('lista-busqueda')
  await expect(lista.getByTestId('resultado-busqueda').first()).toBeVisible()
  // Pie del lienzo.
  await expect(lista).toContainText('Tocá uno para agregarlo · Esc vuelve a escanear')
  // Cada fila: nombre y precio, sin referencia ni código de barras.
  const fila = lista.getByTestId('resultado-busqueda').first()
  await expect(fila).toContainText('$')
  await expect(fila).not.toContainText('Ref.')
  await page.keyboard.press('Escape')
  await expect(panel).toHaveCount(0)
  await expect(page.getByTestId('indicador-modo')).toHaveText('ESCANEO')
  expect(await enCodigo(page)).toBe('campo-codigo')
})

// Lienzo CajaMas / CajaCierres: «pide PIN» donde corresponde, Cancelar ticket en rojo, grupos y textos cortos,
// «Fondo fijo» en Turno; «Notas» en Turno desde T-PC4-08 (lienzo CajaCierresNotas, sin pendientes no lleva contador).
test('menús: Más con «pide PIN» y Caja y cierres con los grupos y textos del lienzo', async ({ page }) => {
  await prepararCaja(page)
  await page.getByTestId('boton-mas').click()
  const mas = page.getByTestId('menu-mas')
  await expect(mas.getByTestId('menu-item-descuento')).toContainText('pide PIN')
  await expect(mas.getByTestId('menu-item-recargo')).not.toContainText('pide PIN')
  expect(await mas.getByTestId('menu-item-cancelar-ticket').evaluate((el) => getComputedStyle(el).color)).toBe('rgb(164, 35, 28)')
  await page.keyboard.press('Escape')

  await page.getByRole('button', { name: 'Caja y cierres' }).click()
  const menu = page.getByTestId('menu-caja-y-cierres')
  const textos = (await menu.locator('button, a').allInnerTexts()).map((t) => t.replace(/\s+/g, ' ').trim())
  const esperados = ['Retiro', 'Ingreso', 'Pago a proveedor', 'Abrir cajón pide PIN', 'Consultar ventas', 'Reimprimir último', 'Cobro de cuenta', 'Consultar precio', 'Etiquetas', 'Informe de ventas', 'Fondo fijo', 'Declaración', 'Cierre X', 'Cierre Z', 'Cierres anteriores', 'Notas']
  expect(textos).toEqual(esperados)
  for (const g of ['Dinero de la caja', 'Ventas', 'Turno']) await expect(menu).toContainText(g)
  await expect(menu).not.toContainText('Otros')
  await page.keyboard.press('Escape')
})

// Lienzo CajaTeclas: con Alt el botón «Teclas» se pinta amarillo; el panel va centrado, con las 15 acciones del
// lienzo, y no atrapa toques.
test('teclas: Alt pinta el botón amarillo y el panel centrado lista las acciones del lienzo', async ({ page }) => {
  await prepararCaja(page)
  const boton = page.getByTestId('boton-teclas')
  // T-DIS-07 tanda 3: sobre la cabecera `marca` el botón es transparente con borde claro (antes blanco).
  expect(await boton.evaluate((el) => getComputedStyle(el).backgroundColor)).toBe('rgba(0, 0, 0, 0)')
  await page.keyboard.down('Alt')
  const panel = page.getByTestId('teclas-visibles')
  await expect(panel).toBeVisible()
  expect(await boton.evaluate((el) => getComputedStyle(el).backgroundColor)).toBe('rgb(255, 226, 122)')
  for (const t of ['Retiro', 'Ingreso', 'Pago a proveedor', 'Cierre X', 'Cierre Z', 'Declaración', 'Abrir cajón', 'Reimprimir último', 'Consultar precio', 'Cobro de cuenta', 'Consultar ventas', 'Cancelar ticket', 'Recargo', 'Descuento', 'Ver en espera']) {
    await expect(panel).toContainText(t)
  }
  const p = (await panel.boundingBox())!
  const ancho = page.viewportSize()!.width
  expect(Math.abs(p.x + p.width / 2 - ancho / 2)).toBeLessThan(4)
  expect(await panel.evaluate((el) => getComputedStyle(el).pointerEvents)).toBe('none')
  await page.keyboard.up('Alt')
  await expect(panel).toHaveCount(0)
})

// Lienzo (barra de acciones): sin íconos y sin fila de enlaces bajo la barra; los enlaces de prueba van a Gestión.
test('barra: botones solo con texto y sin enlaces de prueba bajo la barra; las pruebas ya no están en el menú Gestión (T-DIS-09)', async ({ page }) => {
  await prepararCaja(page)
  for (const id of ['boton-asignar-cliente', 'boton-factura', 'boton-espera', 'boton-mas']) {
    await expect(page.getByTestId(id).locator('svg')).toHaveCount(0)
  }
  await expect(page.getByRole('link', { name: 'Prueba de memoria' })).toHaveCount(0)
  await page.getByRole('button', { name: 'Gestión' }).click()
  await expect(page.getByTestId('menu-gestion').getByRole('link', { name: 'Control' })).toBeVisible()
  await expect(page.getByTestId('menu-gestion').getByRole('link', { name: 'Prueba de memoria' })).toHaveCount(0)
  await expect(page.getByTestId('menu-gestion').getByRole('link', { name: 'Prueba de teclas' })).toHaveCount(0)
  await page.keyboard.press('Escape')
})
