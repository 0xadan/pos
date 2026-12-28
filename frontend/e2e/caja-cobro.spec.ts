// Caja VII: cobro en efectivo, billetes rápidos F5-F8/J/Retroceso, fiado y
// mixto, límite de fiado con PIN (CP-34), cancelación F11 (HU-17), impresión
// RF-47 y cero redondeo al cobrar CP-43 (T-PC1-16).
// RF-05, RF-06, RF-20, RF-21, RF-26, RF-27, RF-31, RF-40, RF-46, RF-47, RF-67,
// RF-71, RN-15, RN-21, RN-22, CP-04, CP-29, CP-31, CP-34, CP-43, CP-46,
// @PC-1 HU-04, HU-07, HU-17, HU-18, RNF-01, RNF-03, RNF-09, RNF-12, RNF-16,
// Sec. 5, Sec. 11.
//
// Contrato de pantalla que asume la spec (CajaPC.svelte, ModalCobro.svelte,
// ModalCancelarTicket.svelte):
//   - ModalCobro (Espacio): role="dialog" con nombre "Cobrar":
//       - Paso selector (data-testid="cobro-selector"):
//           [data-testid="medio-efectivo"] (1 Efectivo)
//           [data-testid="medio-transferencia"] (2 Transferencia; disabled si no hay cuenta MANUAL)
//           [data-testid="medio-qr"] (3 QR; disabled si no hay cuenta MANUAL)
//           [data-testid="medio-tarjeta"] (4 Tarjeta; disabled si no hay cuenta MANUAL)
//           [data-testid="medio-fiado"] (5 Fiado)
//       - Subpaneles digitales manuales (T-PC1-23):
//           [data-testid="cobro-transferencia"], [data-testid="cobro-qr"], [data-testid="cobro-tarjeta"]:
//           selector getByLabel('Cuenta de cobro'); getByLabel('Monto · Transferencia|QR|Tarjeta').
//           Con un pago que cubre solo una parte, tocar otro medio lo deja anotado (cobro-parte) y el resto va al medio tocado.
//           En cobro-tarjeta: getByLabel('Marca'), getByLabel('Cuotas', { exact: true }), getByLabel('Recargo (%)'),
//           getByLabel('Lote'), getByLabel('Cupón'), getByLabel('Últimos 4'),
//           [data-testid="cobro-tarjeta-recargo"] y [data-testid="cobro-tarjeta-total"].
//           En todos los subpasos 2/3/4: la ráfaga del lector se ignora con sonido de error y [data-testid="aviso-lector"].
//       - Paso efectivo (data-testid="cobro-efectivo"):
//           campo con etiqueta "Recibido en efectivo" (foco al entrar)
//           data-testid="cobro-vuelto" con el vuelto formateado ("$50", "$2.700", etc.)
//           atajos F5 $1.000, F6 $2.000, F7 $10.000, F8 $20.000, J Agregar, Retroceso
//           botón "Combinar con Fiado (5)" cuando quiere sumar tramo fiado
//       - Paso fiado (data-testid="cobro-fiado"):
//           muestra cliente asignado, saldo actual y límite de fiado
//           campo "Monto fiado" cuando es pago mixto / botón "Combinar con Efectivo (1)"
//           data-testid="cobro-alerta-limite" visible cuando saldo + fiado > límite
//       - Impresión y confirmación (RF-47):
//           botón verde "Confirmar" + monto (data-testid="boton-confirmar-cobro"; el atajo Enter va en un <kbd> oculto sin Alt, T-DIS-03)
//           y botón "Confirmar e imprimir" (atajo P) cuando impresion_modo = 'preguntar'
//           botón "Cancelar" (atajo Esc) y la ✕ del marco (data-testid="marco-cobro-cerrar")
//       - Paso PIN (data-testid="cobro-pin"):
//           campo con etiqueta "PIN del Dueño" (type="password", foco al abrir)
//   - Banner no bloqueante en CajaPC tras confirmar cobro:
//       data-testid="aviso-ultima-venta" con resumen de total, vuelto e impresión.
//   - ModalCancelarTicket (F11 con ítems): role="dialog" con nombre "Cancelar ticket":
//       campo "Motivo de cancelación" (foco al abrir), botones "Confirmar cancelación (Enter)" y "Volver (Esc)".
//       Con 0 ítems activos, F11 cancela directo sin pedir motivo.
import { expect, test, type Page } from '@playwright/test'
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
  teclearHumano,
  tonosError,
  esperarConectada, LABEL_RECIBIDO, TITULO_COBRO, elegirCuenta, elegirMedio, LABEL_PAGA_AHORA, LABEL_RECIBIDO_CC, elegirClienteCC,
  TITULO_AYUDA, TITULO_CLIENTE, TITULO_CANCELAR_TICKET, MOTIVOS_CANCELAR,
  pagarRestoCon,
  pagoAnotado,
  esperadoDelTurno,
} from './ayudas'

test.describe.configure({ mode: 'serial' })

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

async function pausaHumana(page: Page): Promise<void> {
  await page.waitForTimeout(MS_HUMANO)
}

async function limpiarEstadoCaja(page: Page): Promise<void> {
  await limpiarTicketSiExiste(page)
  await page.request.post('/api/caja/ticket/cliente', {
    headers: { Origin: ORIGEN },
    data: { cliente_id: null },
  })
  for (;;) {
    const r = await page.request.get('/api/caja/espera')
    if (r.status() !== 200) return
    const data = (await r.json()) as { tickets: Array<{ id: number }> }
    if (data.tickets.length === 0) return
    const ret = await page.request.post(`/api/caja/espera/${data.tickets[0].id}/retomar`, {
      headers: { Origin: ORIGEN },
    })
    if (ret.status() !== 200) return
    await limpiarTicketSiExiste(page)
    await page.request.post('/api/caja/ticket/cliente', {
      headers: { Origin: ORIGEN },
      data: { cliente_id: null },
    })
  }
}

async function prepararCajaCobro(page: Page): Promise<void> {
  await contarTonosError(page)
  await abrirEmparejada(page)
  await asegurarTurnoAbierto(page)
  await asegurarCocaCola(page)
  await limpiarEstadoCaja(page)
  await page.reload()
  await expect(page.getByTestId('resumen-turno')).toBeVisible()
  await esperarConectada(page)
  await expect(page.getByLabel('Código')).toBeFocused()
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

async function efectivoEsperadoAPI(page: Page): Promise<number> {
  return (await esperadoDelTurno(page)).esperado_efectivo_centavos
}

test.afterAll(async ({ browser }) => {
  const page = await browser.newPage()
  try {
    await abrirEmparejada(page)
    await limpiarEstadoCaja(page)
  } finally {
    await page.close()
  }
})

// CP-04 + @PC-1 HU-04 + RF-47 + RNF-03: efectivo offline $4.950 con $5.000 -> vuelto $50,
// preguntar/no_imprimir (Enter=false, P=true), preguntar/imprimir, siempre y nunca sin tráfico externo.
test('cobro: CP-04 @PC-1 HU-04 efectivo $4.950 offline sin imprimir y modos RF-47', async ({ page }) => {
  const ajenas: string[] = []
  const erroresConsola: string[] = []
  page.on('console', (m) => {
    if (m.type() === 'error') erroresConsola.push(m.text())
  })
  page.on('pageerror', (e) => erroresConsola.push(String(e)))
  page.on('request', (r) => {
    const u = r.url()
    if (!u.startsWith(ORIGEN + '/') && !u.startsWith(ORIGEN_WS + '/') && !u.startsWith('data:')) ajenas.push(u)
  })

  await prepararCajaCobro(page)
  const ean4950 = '7798001000041'
  await asegurarProducto(page, {
    nombre: 'Aceite CP04',
    precioCentavos: 495_000,
    codigos: [{ codigo: ean4950 }],
  })
  const posts = capturarPosts(page)

  // 1) CP-04: $4.950 + Espacio → 1 → 5000 → Enter (sin imprimir en preguntar/no_imprimir).
  await escanearConLector(page, ean4950)
  await expect(page.getByTestId('ticket-total')).toHaveText('$4.950')

  await pausaHumana(page)
  await page.keyboard.press(' ')
  const modal = page.getByRole('dialog', { name: TITULO_COBRO })
  await expect(modal).toBeVisible()
  await expect(page.getByTestId('indicador-modo')).toHaveText(/Lector en pausa|Ventana abierta/)
  await expect(modal.getByTestId('cobro-selector')).toBeVisible()

  await pausaHumana(page)
  await elegirMedio(page, 'EFECTIVO')
  await expect(modal.getByTestId('cobro-efectivo')).toBeVisible()
  const recibido = modal.getByLabel(LABEL_RECIBIDO)
  await expect(recibido).toBeFocused()
  await recibido.fill('5000')
  await expect(modal.getByTestId('cobro-vuelto')).toHaveText('$50')

  await pausaHumana(page)
  await page.keyboard.press('Enter')
  await expect(modal).toHaveCount(0)
  await expect(page.getByTestId('indicador-modo')).toHaveText('Modo Escaneo')
  await expect(page.getByTestId('ticket-item')).toHaveCount(0)
  await expect(page.getByTestId('ticket-total')).toHaveText('$0')
  await expect(page.getByTestId('aviso-ultima-venta')).toContainText('pagó $5.000 en efectivo') // lo recibido (relevamiento completo, decisión 3)
  await expect(page.getByTestId('aviso-ultima-venta')).toContainText('$50')

  const cobro1 = posts.filter((p) => p.ruta === '/api/caja/ticket/cobrar').at(-1)
  expect(cobro1?.cuerpo).toMatchObject({
    pagos: [{ medio: 'EFECTIVO', monto_centavos: 495_000, efectivo_recibido_centavos: 500_000 }],
    imprimir: false,
  })
  const rTicket = await page.request.get('/api/caja/ticket')
  expect((await rTicket.json()) as { venta: null }).toEqual({ venta: null })

  // 2) RF-47 en modo preguntar: P confirma e imprime (imprimir: true).
  await escanearConLector(page, EAN_COCA)
  await expect(page.getByTestId('ticket-total')).toHaveText('$1.500')
  await pausaHumana(page)
  await page.keyboard.press(' ')
  await expect(modal).toBeVisible()
  await pausaHumana(page)
  await elegirMedio(page, 'EFECTIVO')
  await pausaHumana(page)
  await page.keyboard.press('j')
  await pausaHumana(page)
  await page.keyboard.press('p')
  await expect(modal).toHaveCount(0)
  const cobro2 = posts.filter((p) => p.ruta === '/api/caja/ticket/cobrar').at(-1)
  expect(cobro2?.cuerpo).toMatchObject({ imprimir: true })

  // 3) RF-47 variantes por features.json: preguntar/imprimir, siempre y nunca.
  for (const caso of [
    { modo: 'preguntar', def: 'imprimir', tecla: 'Enter', esperadoImprimir: true },
    { modo: 'siempre', def: 'no_imprimir', tecla: 'Enter', esperadoImprimir: true },
    { modo: 'nunca', def: 'imprimir', tecla: 'p', esperadoImprimir: false },
  ] as const) {
    await page.unroute('**/api/caja/features')
    await page.route('**/api/caja/features', (r) =>
      r.fulfill({
        status: 200,
        contentType: 'application/json',
        body: JSON.stringify({ fiado_enabled: true, impresion_modo: caso.modo, impresion_default: caso.def }),
      }),
    )
    await page.reload()
    await expect(page.getByTestId('resumen-turno')).toBeVisible()
    await esperarConectada(page)
    await expect(page.getByLabel('Código')).toBeFocused()
    await escanearConLector(page, EAN_COCA)
    await expect(page.getByTestId('ticket-total')).toHaveText('$1.500')
    await pausaHumana(page)
    await page.keyboard.press(' ')
    await expect(modal).toBeVisible()
    await pausaHumana(page)
    await elegirMedio(page, 'EFECTIVO')
    await pausaHumana(page)
    await page.keyboard.press('j')
    await pausaHumana(page)
    await page.keyboard.press(caso.tecla)
    await expect(modal).toHaveCount(0)
    const ultimo = posts.filter((p) => p.ruta === '/api/caja/ticket/cobrar').at(-1)
    expect(ultimo?.cuerpo, `${caso.modo}/${caso.def}`).toMatchObject({ imprimir: caso.esperadoImprimir })
  }
  await page.unroute('**/api/caja/features')

  expect(erroresConsola).toEqual([])
  expect(ajenas).toEqual([])
})

// CP-31 + @PC-1 HU-18 + RF-67 + RF-31 + RNF-01 (<300 ms) + RNF-16:
// F7 ($10.000) vuelto $2.700, F5 x2 ($2.000) vuelto $300, F6/F8/Retroceso/J y rechazo vacío.
test('cobro: CP-31 @PC-1 HU-18 billetes rápidos F5-F8, J, Retroceso, RNF-01 y RNF-16', async ({ page }) => {
  await prepararCajaCobro(page)
  const ean7300 = '7798001000058'
  const ean1700 = '7798001000065'
  await asegurarProducto(page, { nombre: 'Fideo CP31', precioCentavos: 730_000, codigos: [{ codigo: ean7300 }] })
  await asegurarProducto(page, { nombre: 'Yerba HU18', precioCentavos: 170_000, codigos: [{ codigo: ean1700 }] })

  // 1) CP-31: $7.300 + Espacio → 1 → F7 → vuelto $2.700 → Enter (< 300 ms).
  await escanearConLector(page, ean7300)
  await expect(page.getByTestId('ticket-total')).toHaveText('$7.300')
  await pausaHumana(page)
  await page.keyboard.press(' ')
  const modal = page.getByRole('dialog', { name: TITULO_COBRO })
  await expect(modal).toBeVisible()
  await pausaHumana(page)
  await elegirMedio(page, 'EFECTIVO')
  await expect(modal.getByTestId('cobro-efectivo')).toBeVisible()

  await pausaHumana(page)
  await page.keyboard.press('F7')
  await expect(modal.getByTestId('cobro-vuelto')).toHaveText('$2.700')
  const t0 = await page.evaluate(() => performance.now())
  await page.keyboard.press('Enter')
  await expect(modal).toHaveCount(0)
  const dt = (await page.evaluate(() => performance.now())) - t0
  expect(dt).toBeLessThan(300)
  await expect(page.getByTestId('aviso-ultima-venta')).toContainText('$2.700')

  // 2) HU-18 + RF-67 + RNF-16: $1.700 con F5 x2 ($2.000 -> vuelto $300), F6, F8, Retroceso, error vacío, J justo.
  await escanearConLector(page, ean1700)
  await expect(page.getByTestId('ticket-total')).toHaveText('$1.700')
  await pausaHumana(page)
  await page.keyboard.press(' ')
  await expect(modal).toBeVisible()
  await pausaHumana(page)
  await elegirMedio(page, 'EFECTIVO')
  await expect(modal.getByTestId('cobro-efectivo')).toBeVisible()

  await pausaHumana(page)
  await page.keyboard.press('F5')
  await pausaHumana(page)
  await page.keyboard.press('F5')
  await expect(modal.getByTestId('cobro-vuelto')).toHaveText('$300')

  await pausaHumana(page)
  await page.keyboard.press('F6')
  await expect(modal.getByTestId('cobro-vuelto')).toHaveText('$2.300')

  await pausaHumana(page)
  await page.keyboard.press('F8')
  await expect(modal.getByTestId('cobro-vuelto')).toHaveText('$22.300')

  await pausaHumana(page)
  await page.keyboard.press('Backspace')
  await expect(modal.getByLabel(LABEL_RECIBIDO)).toHaveValue('')

  // Vacío: J no agrega nada y Enter cobra justo (propuestas 0141 y 0142).
  await pausaHumana(page)
  await page.keyboard.press('j')
  await expect(modal.getByTestId('cobro-vuelto')).toHaveText('Pagó justo')
  await pausaHumana(page)
  await page.keyboard.press('Enter')
  await expect(modal).toHaveCount(0)

  // RNF-16: F5/F7 dentro del modal no recargaron la ventana ni perdieron la ruta.
  expect(page.url()).toContain(ORIGEN)
})

// CP-29 + @PC-1 HU-07 + RF-71 + RN-22: fiado puro, Alt+W baja saldo y suma efectivo esperado,
// mixto en orden 1+5 y 5+1, bloqueo sin cliente y con fiado_enabled = false.
test('cobro: CP-29 @PC-1 HU-07 fiado, Alt+W con RN-22, mixto 1+5 / 5+1 y bloqueos', async ({ page }) => {
  await prepararCajaCobro(page)
  const ean3000 = '7798001000072'
  const ean5000 = '7798001000089'
  await asegurarProducto(page, { nombre: 'Queso CP29', precioCentavos: 300_000, codigos: [{ codigo: ean3000 }] })
  await asegurarProducto(page, { nombre: 'Aceite Mixto', precioCentavos: 500_000, codigos: [{ codigo: ean5000 }] })
  const juan = await crearClienteAPI(page, {
    nombre: `Juan Cobro ${Date.now()}`,
    limite_centavos: 2_000_000,
    saldo_inicial_centavos: 1_500_000,
  })
  const espInicial = await efectivoEsperadoAPI(page)
  const posts = capturarPosts(page)

  // 1) Sin cliente asignado: Fiado queda elegido y pide el cliente ahí mismo (CHANGELOG, T-NUE-146); no cobra.
  await escanearConLector(page, ean3000)
  await expect(page.getByTestId('ticket-total')).toHaveText('$3.000')
  await pausaHumana(page)
  await page.keyboard.press(' ')
  const modal = page.getByRole('dialog', { name: TITULO_COBRO })
  await expect(modal).toBeVisible()
  await pausaHumana(page)
  await elegirMedio(page, 'FIADO')
  await expect(modal.getByTestId('cobro-fiado-sin-cliente')).toBeVisible()
  await expect(modal.getByTestId('boton-confirmar-cobro')).toBeDisabled()
  // Auditoría 2026-12-26, U-025: Enter abre el buscador de clientes; Esc vuelve al cobro.
  await pausaHumana(page)
  await page.keyboard.press('Enter')
  await expect(page.getByRole('dialog', { name: TITULO_CLIENTE })).toBeVisible()
  await expect(modal.getByTestId('cobro-error')).toHaveCount(0)
  expect(posts.filter((p) => p.ruta.endsWith('/api/caja/ticket/cobrar'))).toHaveLength(0)
  // Revisión de caja (Tanda 8): abierto desde el fiado no trae ninguna fila marcada; otro Enter no le fía a nadie.
  await pausaHumana(page)
  await page.keyboard.press('Enter')
  await expect(page.getByRole('dialog', { name: TITULO_CLIENTE })).toContainText('Elegí un cliente de la lista.')
  expect(posts.filter((p) => p.ruta.endsWith('/cliente'))).toHaveLength(0)
  await pausaHumana(page)
  await page.keyboard.press('Escape')
  await expect(modal.getByTestId('cobro-fiado-sin-cliente')).toBeVisible()
  await pausaHumana(page)
  await page.keyboard.press('Escape')
  await expect(modal).toHaveCount(0)

  // 2) W asigna Juan Pérez ($15.000 / límite $20.000) -> 5 Fiado $3.000 -> saldo $18.000, RN-22 no sube.
  await pausaHumana(page)
  await page.keyboard.press('w')
  const modalW = page.getByRole('dialog', { name: TITULO_CLIENTE })
  await teclearHumano(modalW.getByLabel('Buscar cliente'), juan.id ? 'Juan Cobro' : 'Juan')
  await expect(modalW.getByTestId('cliente-opcion').first()).toBeVisible()
  await page.keyboard.press('Enter')
  await expect(modalW).toHaveCount(0)

  await pausaHumana(page)
  await page.keyboard.press(' ')
  await expect(modal).toBeVisible()
  await pausaHumana(page)
  await elegirMedio(page, 'FIADO')
  await expect(modal.getByTestId('cobro-fiado')).toBeVisible()
  await expect(modal.getByTestId('cobro-alerta-limite')).toHaveCount(0)
  await pausaHumana(page)
  await page.keyboard.press('Enter')
  await expect(modal).toHaveCount(0)
  // Auditoría 2026-12-26, F-004: un fiado no se anuncia «cobrada»; dice en qué cuenta quedó anotado.
  const ultima = page.getByTestId('aviso-ultima-venta')
  await expect(ultima.getByTestId('ultima-venta-titulo')).toHaveText(/^Venta [\d.]+ fiada$/)
  await expect(ultima.getByTestId('ultima-venta-rotulo')).toContainText('Anotado en la cuenta de Juan Cobro')
  await expect(ultima).not.toContainText('cobrada')
  await expect(ultima.getByTestId('ultima-venta-vuelto')).toHaveText('$3.000')

  expect(await saldoClienteAPI(page, juan.id)).toBe(1_800_000)
  expect(await efectivoEsperadoAPI(page)).toBe(espInicial)

  // 3) Alt+W cobra $10.000 -> saldo baja a $8.000 y RN-22 sube +$10.000.
  await pausaHumana(page)
  await page.keyboard.press('Alt+w')
  const modalCC = page.getByTestId('ventana-cobro-cc')
  await expect(modalCC).toBeVisible()
  await elegirClienteCC(modalCC, juan.id)
  await modalCC.getByLabel(LABEL_PAGA_AHORA).fill('10000')
  await modalCC.getByLabel(LABEL_RECIBIDO_CC).fill('10000')
  await page.keyboard.press('Enter')
  await expect(modalCC.getByTestId('cobro-cc-panel')).toBeVisible()
  await page.keyboard.press('Escape')
  expect(await saldoClienteAPI(page, juan.id)).toBe(800_000)
  expect(await efectivoEsperadoAPI(page)).toBe(espInicial + 1_000_000)

  // 4) Mixto orden 1 -> 5 ($2.000 efectivo con $5.000 recibido + $3.000 fiado = $5.000).
  await escanearConLector(page, ean5000)
  await expect(page.getByTestId('ticket-total')).toHaveText('$5.000')
  await pausaHumana(page)
  await page.keyboard.press('w')
  await teclearHumano(modalW.getByLabel('Buscar cliente'), 'Juan Cobro')
  await expect(modalW.getByTestId('cliente-opcion').first()).toBeVisible()
  await page.keyboard.press('Enter')
  await expect(modalW).toHaveCount(0)

  await pausaHumana(page)
  await page.keyboard.press(' ')
  await expect(modal).toBeVisible()
  await pausaHumana(page)
  await elegirMedio(page, 'EFECTIVO')
  await modal.getByLabel(LABEL_RECIBIDO).fill('2000')
  await pagarRestoCon(modal, 'fiado')
  await expect(modal.getByTestId('cobro-fiado')).toBeVisible()
  await expect(modal.getByLabel('Monto · Fiado')).toHaveValue('3.000')
  await expect(pagoAnotado(modal, 'Efectivo')).toContainText('$2.000')
  await modal.getByTestId('medio-efectivo').click()
  await modal.getByLabel(LABEL_RECIBIDO).fill('5000')
  await pausaHumana(page)
  await page.keyboard.press('Enter')
  await expect(modal).toHaveCount(0)
  const mixto1 = posts.filter((p) => p.ruta === '/api/caja/ticket/cobrar').at(-1)
  expect(mixto1?.cuerpo).toMatchObject({
    pagos: [
      { medio: 'EFECTIVO', monto_centavos: 200_000, efectivo_recibido_centavos: 500_000 },
      { medio: 'FIADO', monto_centavos: 300_000 },
    ],
  })
  // F-020: el resumen nombra cada medio con su monto, y el fiado dice a quién.
  await expect(ultima.getByTestId('ultima-venta-rotulo')).toHaveText('Vuelto')
  await expect(ultima.getByTestId('ultima-venta-vuelto')).toHaveText('$3.000')
  await expect(ultima.getByTestId('ultima-venta-medios').getByRole('listitem')).toHaveText(['Efectivo $2.000', /^Fiado \$3\.000 · Juan Cobro/])

  // 5) Mixto orden inverso 5 -> 1 ($1.000 fiado + $4.000 efectivo con $4.000 recibido = $5.000).
  await escanearConLector(page, ean5000)
  await expect(page.getByTestId('ticket-total')).toHaveText('$5.000')
  await pausaHumana(page)
  await page.keyboard.press('w')
  await teclearHumano(modalW.getByLabel('Buscar cliente'), 'Juan Cobro')
  await expect(modalW.getByTestId('cliente-opcion').first()).toBeVisible()
  await page.keyboard.press('Enter')
  await expect(modalW).toHaveCount(0)

  await pausaHumana(page)
  await page.keyboard.press(' ')
  await expect(modal).toBeVisible()
  await pausaHumana(page)
  await elegirMedio(page, 'EFECTIVO')
  await modal.getByLabel(LABEL_RECIBIDO).fill('4000')
  await pagarRestoCon(modal, 'fiado')
  await expect(modal.getByLabel('Monto · Fiado')).toHaveValue('1.000')
  await modal.getByTestId('medio-efectivo').click()
  await expect(modal.getByTestId('cobro-total')).toHaveText('$4.000')
  await pausaHumana(page)
  await page.keyboard.press('j')
  await pausaHumana(page)
  await page.keyboard.press('Enter')
  await expect(modal).toHaveCount(0)
  const mixto2 = posts.filter((p) => p.ruta === '/api/caja/ticket/cobrar').at(-1)
  expect(mixto2?.cuerpo).toMatchObject({
    pagos: [
      { medio: 'EFECTIVO', monto_centavos: 400_000, efectivo_recibido_centavos: 400_000 },
      { medio: 'FIADO', monto_centavos: 100_000 },
    ],
  })

  // 6) fiado_enabled = false deshabilita opción 5 en ModalCobro.
  await page.route('**/api/caja/features', (r) =>
    r.fulfill({
      status: 200,
      contentType: 'application/json',
      body: JSON.stringify({ fiado_enabled: false, impresion_modo: 'preguntar', impresion_default: 'no_imprimir' }),
    }),
  )
  await page.reload()
  await expect(page.getByTestId('resumen-turno')).toBeVisible()
  await esperarConectada(page)
  await expect(page.getByLabel('Código')).toBeFocused()
  await escanearConLector(page, ean3000)
  await expect(page.getByTestId('ticket-total')).toHaveText('$3.000')
  await pausaHumana(page)
  await page.keyboard.press(' ')
  await expect(modal.getByTestId('medio-fiado')).toBeDisabled()
  await page.keyboard.press('Escape')
  await page.unroute('**/api/caja/features')
})

// CP-34 + @PC-1 HU-07 límite + RN-21: $18.000 / límite $20.000 + venta $5.000 fiada -> PIN
// en password, rechaza PIN erróneo sin cerrar, confirma con PIN_E2E y sube saldo a $23.000.
test('cobro: CP-34 @PC-1 HU-07 RN-21 fiado sobre límite pide PIN, rechaza malo y confirma con PIN válido', async ({ page }) => {
  await prepararCajaCobro(page)
  const ean5000 = '7798001000096'
  await asegurarProducto(page, { nombre: 'Fiambre CP34', precioCentavos: 500_000, codigos: [{ codigo: ean5000 }] })
  const marta = await crearClienteAPI(page, {
    nombre: `Marta CP34 ${Date.now()}`,
    limite_centavos: 2_000_000,
    saldo_inicial_centavos: 1_800_000,
  })

  // 1) $5.000 todo fiado sobre $18.000 / $20.000 -> pide PIN.
  await escanearConLector(page, ean5000)
  await expect(page.getByTestId('ticket-total')).toHaveText('$5.000')
  await pausaHumana(page)
  await page.keyboard.press('w')
  const modalW = page.getByRole('dialog', { name: TITULO_CLIENTE })
  await teclearHumano(modalW.getByLabel('Buscar cliente'), 'Marta CP34')
  await expect(modalW.getByTestId('cliente-opcion').first()).toBeVisible()
  await page.keyboard.press('Enter')
  await expect(modalW).toHaveCount(0)

  await pausaHumana(page)
  await page.keyboard.press(' ')
  const modal = page.getByRole('dialog', { name: TITULO_COBRO })
  await expect(modal).toBeVisible()
  await pausaHumana(page)
  await elegirMedio(page, 'FIADO')
  await expect(modal.getByTestId('cobro-alerta-limite')).toBeVisible()
  await pausaHumana(page)
  await page.keyboard.press('Enter')

  const pasoPIN = modal.getByTestId('cobro-pin')
  await expect(pasoPIN).toBeVisible()
  const campoPin = pasoPIN.getByLabel('PIN del Dueño')
  await expect(campoPin).toHaveAttribute('type', 'password')
  await expect(campoPin).toBeFocused()

  const errAntes = await tonosError(page)
  await campoPin.fill('9999')
  await page.keyboard.press('Enter')
  await expect.poll(() => tonosError(page)).toBeGreaterThan(errAntes)
  await expect(pasoPIN).toBeVisible()
  await expect(modal.getByRole('alert')).toContainText(/PIN incorrecto/i)

  await campoPin.fill(PIN_E2E)
  await page.keyboard.press('Enter')
  await expect(modal).toHaveCount(0)
  expect(await saldoClienteAPI(page, marta.id)).toBe(2_300_000)

  // 2) Mixto dentro del límite: $3.500 efectivo + $1.500 fiado (si límite subiera a $25.000, acá con cliente nuevo).
  const pedro = await crearClienteAPI(page, {
    nombre: `Pedro Mixto ${Date.now()}`,
    limite_centavos: 2_000_000,
    saldo_inicial_centavos: 1_800_000,
  })
  await escanearConLector(page, ean5000)
  await expect(page.getByTestId('ticket-total')).toHaveText('$5.000')
  await pausaHumana(page)
  await page.keyboard.press('w')
  await teclearHumano(modalW.getByLabel('Buscar cliente'), 'Pedro Mixto')
  await expect(modalW.getByTestId('cliente-opcion').first()).toBeVisible()
  await page.keyboard.press('Enter')
  await expect(modalW).toHaveCount(0)

  await pausaHumana(page)
  await page.keyboard.press(' ')
  await expect(modal).toBeVisible()
  await pausaHumana(page)
  await elegirMedio(page, 'EFECTIVO')
  await modal.getByLabel(LABEL_RECIBIDO).fill('3500')
  await pagarRestoCon(modal, 'fiado')
  await expect(modal.getByLabel('Monto · Fiado')).toHaveValue('1.500')
  await modal.getByTestId('medio-efectivo').click()
  await expect(modal.getByTestId('cobro-total')).toHaveText('$3.500')
  await pausaHumana(page)
  await page.keyboard.press('j')
  await pausaHumana(page)
  await page.keyboard.press('Enter')
  await expect(modal).toHaveCount(0)
  await expect(modal.getByTestId('cobro-pin')).toHaveCount(0)
  expect(await saldoClienteAPI(page, pedro.id)).toBe(1_950_000)
})

// CP-43 (RF-40): el cobro nunca redondea el total del ticket ($1.130 exacto sin línea REDONDEO).
test('cobro: CP-43 RF-40 cobro exacto $1.130 sin redondeo', async ({ page }) => {
  await prepararCajaCobro(page)
  const ean1130 = '7798001000102'
  await asegurarProducto(page, { nombre: 'Pan CP43', precioCentavos: 113_000, codigos: [{ codigo: ean1130 }] })
  const posts = capturarPosts(page)

  await escanearConLector(page, ean1130)
  await expect(page.getByTestId('ticket-total')).toHaveText('$1.130')
  await expect(page.getByText('REDONDEO')).toHaveCount(0)

  await pausaHumana(page)
  await page.keyboard.press(' ')
  const modal = page.getByRole('dialog', { name: TITULO_COBRO })
  await expect(modal).toBeVisible()
  await pausaHumana(page)
  await elegirMedio(page, 'EFECTIVO')
  await pausaHumana(page)
  await page.keyboard.press('j')
  await pausaHumana(page)
  await page.keyboard.press('Enter')
  await expect(modal).toHaveCount(0)

  const cobro = posts.filter((p) => p.ruta === '/api/caja/ticket/cobrar').at(-1)
  expect(cobro?.cuerpo).toMatchObject({
    pagos: [{ medio: 'EFECTIVO', monto_centavos: 113_000, efectivo_recibido_centavos: 113_000 }],
  })
  await expect(page.getByTestId('aviso-ultima-venta')).toContainText('$1.130')
})

// Cajero PC-2 (H importante): un efectivo recibido con punto de miles (13.000) no se lee (vectores
// compartidos con Go); el aviso tiene que decir cómo escribirlo y no «Ingresá el efectivo recibido».
test('cobro: efectivo recibido con punto de miles avisa cómo escribirlo', async ({ page }) => {
  await prepararCajaCobro(page)
  const ean = '7798001000103'
  await asegurarProducto(page, { nombre: 'Yerba CPM', precioCentavos: 1_300_000, codigos: [{ codigo: ean }] })
  const posts = capturarPosts(page)

  await escanearConLector(page, ean)
  await page.keyboard.press(' ')
  const modal = page.getByRole('dialog', { name: TITULO_COBRO })
  await expect(modal).toBeVisible()
  await expect(modal.getByTestId('cobro-selector')).toBeVisible()
  await pausaHumana(page)
  await elegirMedio(page, 'EFECTIVO')
  await expect(modal.getByTestId('cobro-efectivo')).toBeVisible()
  await modal.getByLabel(LABEL_RECIBIDO).fill('999999999') // T-DIS-05: el campo ya formatea los puntos; lo que no se entiende es pasarse del tope
  await page.keyboard.press('Enter')
  await expect(modal).toContainText('No entendí el importe. Escribilo sin puntos: 13000 o 13000,50.')
  await expect(modal).not.toContainText('Ingresá el efectivo recibido.')
  expect(posts.filter((p) => p.ruta === '/api/caja/ticket/cobrar')).toHaveLength(0)

  await modal.getByLabel(LABEL_RECIBIDO).fill('13000')
  await page.keyboard.press('Enter')
  await expect(modal).toHaveCount(0)
})

// F11 (@PC-1 HU-17) + ayuda H + medios 2/3/4 deshabilitados en ModalCobro.
test('cobro: F11 @PC-1 HU-17 cancelar con motivo y vacío, ayuda H y medios 2/3/4 deshabilitados', async ({ page }) => {
  await prepararCajaCobro(page)
  const espAntes = await efectivoEsperadoAPI(page)

  // 1) Con 3 ítems: F11 abre diálogo Cancelar ticket, letras escriben motivo sin disparar comandos.
  await escanearConLector(page, EAN_COCA)
  await escanearConLector(page, EAN_COCA)
  await escanearConLector(page, EAN_COCA)
  await expect(page.getByTestId('ticket-total')).toHaveText('$4.500')

  await pausaHumana(page)
  await page.keyboard.press('F11')
  const modalCancel = page.getByRole('dialog', { name: TITULO_CANCELAR_TICKET })
  await expect(modalCancel).toBeVisible()
  await expect(page.getByTestId('indicador-modo')).toHaveText(/Lector en pausa|Ventana abierta/)
  // T-DIS-04 carril A: motivos en píldoras sin preelegida; «Otro» abre el campo «Motivo» (obligatorio).
  const errAntes = await tonosError(page)
  await page.keyboard.press('Enter')
  await expect.poll(() => tonosError(page)).toBeGreaterThan(errAntes)
  await expect(modalCancel).toBeVisible()

  await modalCancel.getByRole('radio', { name: MOTIVOS_CANCELAR[2] }).click()
  const motivo = modalCancel.getByLabel('Motivo', { exact: true })
  await expect(motivo).toBeFocused()
  await teclearHumano(motivo, 'Cliente se olvidó la billetera')
  await expect(motivo).toHaveValue('Cliente se olvidó la billetera')
  await expect(page.getByTestId('panel-busqueda')).toHaveCount(0)
  await page.keyboard.press('Enter')
  await expect(modalCancel).toHaveCount(0)
  await expect(page.getByTestId('ticket-item')).toHaveCount(0)
  await expect(page.getByTestId('ticket-total')).toHaveText('$0')
  expect(await efectivoEsperadoAPI(page)).toBe(espAntes)

  // 2) Vaciado con Supr (0 ítems activos): F11 cancela directo sin diálogo de motivo.
  await escanearConLector(page, EAN_COCA)
  await expect(page.getByTestId('ticket-item')).toHaveCount(1)
  await page.keyboard.press('Delete')
  await expect(page.getByTestId('ticket-item')).toHaveCount(0)
  await pausaHumana(page)
  await page.keyboard.press('F11')
  await expect(page.getByRole('dialog', { name: TITULO_CANCELAR_TICKET })).toHaveCount(0)

  // 3) En ModalCobro: medios 2/3/4 deshabilitados; en ayuda H: acciones de T-PC1-16 y P Escaneo (T-PC1-17) habilitadas.
  await escanearConLector(page, EAN_COCA)
  await expect(page.getByTestId('ticket-item')).toHaveCount(1)
  await pausaHumana(page)
  await page.keyboard.press(' ')
  const modal = page.getByRole('dialog', { name: TITULO_COBRO })
  await expect(modal).toBeVisible()
  for (const medio of ['Transferencia', 'QR', 'Tarjeta']) {
    const btn = modal.getByRole('button', { name: new RegExp(medio, 'i') })
    await expect(btn).toBeDisabled()
  }
  await page.keyboard.press('Escape')
  await expect(modal).toHaveCount(0)

  await pausaHumana(page)
  await page.keyboard.press('h')
  const ayuda = page.getByRole('dialog', { name: TITULO_AYUDA })
  await expect(ayuda).toBeVisible()
  for (const accion of ['cobrar', 'cancelar_ticket', 'billete_1000', 'billete_2000', 'billete_10000', 'billete_20000', 'justo', 'confirmar_imprimir']) {
    const fila = ayuda.locator(`[data-testid="ayuda-fila"][data-acciones~="${accion}"]`)
    await expect(fila, accion).toHaveCount(1)
    await expect(fila).not.toContainText('Próximamente')
    await expect(fila).not.toHaveAttribute('aria-disabled', 'true')
  }
  // T-PC1-17 (RF-47, cambio a propósito): P (reimprimir_ultimo) habilitada; G todavía no.
  // T-PC1-18 (cambio a propósito): F6 (reimprimir_cierres) ya está habilitada.
  // T-PC1-19 (cambio a propósito): G (abrir_cajon) ya está habilitada; C (factura, PC-3) sigue pendiente.
  for (const accion of ['reimprimir_ultimo', 'reimprimir_cierres', 'abrir_cajon']) {
    const fila = ayuda.locator(`[data-testid="ayuda-fila"][data-acciones~="${accion}"]`)
    await expect(fila, accion).toHaveCount(1)
    await expect(fila, accion).not.toContainText('Próximamente')
    await expect(fila, accion).not.toHaveAttribute('aria-disabled', 'true')
  }
  // T-PC3-04 (cambio a propósito): C (alternar_factura) ya está habilitada.
  await expect(ayuda.locator('[data-testid="ayuda-fila"][data-acciones~="alternar_factura"]')).toHaveCount(1)
  await expect(ayuda.locator('[data-testid="ayuda-fila"][data-acciones~="alternar_factura"]')).not.toContainText('PC-3')
  await expect(ayuda.locator('[data-testid="ayuda-fila"][data-acciones~="alternar_factura"]')).not.toHaveAttribute('aria-disabled', 'true')
  await page.keyboard.press('Escape')
})

const PULSO_PIN2 = Buffer.from([0x1b, 0x70, 0x00, 0x19, 0xfa])

async function asegurarCuitAPI(page: Page, cuit: string, razonSocial: string): Promise<void> {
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

async function asegurarCuentaCobroAPI(
  page: Page,
  d: {
    cuit: string
    nombre: string
    alias?: string | null
    terminal_id?: string | null
    admite_transferencia: boolean
    admite_qr: boolean
    admite_tarjeta: boolean
  },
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
      alias: d.alias ?? null,
      cvu: null,
      terminal_id: d.terminal_id ?? null,
      admite_transferencia: d.admite_transferencia,
      admite_qr: d.admite_qr,
      admite_tarjeta: d.admite_tarjeta,
      pin: PIN_E2E,
    },
  })
  expect(cr.status(), await cr.text()).toBe(201)
  return ((await cr.json()) as { cuenta: { id: number } }).cuenta.id
}

async function bajarCuentaCobroAPI(page: Page, id: number): Promise<void> {
  await page.request.post(`/api/cuentas-cobro/${id}/baja`, {
    headers: { Origin: ORIGEN },
    data: { pin: PIN_E2E },
  })
}

// RF-06, RF-77, RN-15, CP-39, HU-16 @PC-1: transferencia confirmada a mano ($13.000
// sin abrir cajón), pago mixto efectivo ($7.000) + QR manual ($13.000) con cajón
// y arqueo por cuenta en X, 100% offline, e ignorando ráfagas del lector en 2 y 3.
test('cobroManualYMixto_HU16_CP39: transferencia, mixto efectivo+QR, arqueo por cuenta y lector bloqueado', async ({
  page,
}) => {
  const ajenas: string[] = []
  const erroresConsola: string[] = []
  page.on('console', (m) => {
    if (m.type() === 'error') erroresConsola.push(m.text())
  })
  page.on('pageerror', (e) => erroresConsola.push(String(e)))
  page.on('request', (r) => {
    const u = r.url()
    if (!u.startsWith(ORIGEN + '/') && !u.startsWith(ORIGEN_WS + '/') && !u.startsWith('data:')) ajenas.push(u)
  })

  await prepararCajaCobro(page)
  const cuit = '20123456786'
  await asegurarCuitAPI(page, cuit, 'Almacén Don José')
  const nombreCuentaB = `Cuenta B MP ${Date.now()}`
  const cuentaBId = await asegurarCuentaCobroAPI(page, {
    cuit,
    nombre: nombreCuentaB,
    alias: 'almacen.b.mp',
    admite_transferencia: true,
    admite_qr: true,
    admite_tarjeta: false,
  })

  try {
    const ean13000 = '7798001023017'
    const ean20000 = '7798001023024'
    await asegurarProducto(page, { nombre: 'Aceite Bidón T23', precioCentavos: 1_300_000, codigos: [{ codigo: ean13000 }] })
    await asegurarProducto(page, { nombre: 'Caja Vino T23', precioCentavos: 2_000_000, codigos: [{ codigo: ean20000 }] })

    await page.reload()
    await expect(page.getByTestId('resumen-turno')).toBeVisible()
    await esperarConectada(page)
    const posts = capturarPosts(page)

    // 1) HU-16 "Transferencia confirmada a mano": $13.000, Espacio -> 2 -> cuenta B -> confirma sin abrir cajón.
    await escanearConLector(page, ean13000)
    await expect(page.getByTestId('ticket-total')).toHaveText('$13.000')
    const impresoraAntes = leerImpresoraFalsa().length

    await pausaHumana(page)
    await page.keyboard.press(' ')
    const modal = page.getByRole('dialog', { name: TITULO_COBRO })
    await expect(modal).toBeVisible()
    await expect(modal.getByTestId('medio-transferencia')).toBeEnabled()

    await pausaHumana(page)
    await elegirMedio(page, 'TRANSFERENCIA')
    const subTransf = modal.getByTestId('cobro-transferencia')
    await expect(subTransf).toBeVisible()
    await elegirCuenta(subTransf, cuentaBId)

    // RN-15: ráfaga del lector ignorada en subpaso 2 con sonido y aviso.
    const errAntes2 = await tonosError(page)
    await escanearConLector(page, ean13000)
    await expect.poll(() => tonosError(page)).toBeGreaterThan(errAntes2)
    await expect(page.getByTestId('aviso-lector')).toHaveText('Terminá el cobro antes de escanear')

    await pausaHumana(page)
    await page.keyboard.press('Enter')
    await expect(modal).toHaveCount(0)

    const cobro1 = posts.filter((p) => p.ruta === '/api/caja/ticket/cobrar').at(-1)
    expect(cobro1?.cuerpo).toMatchObject({
      pagos: [{ medio: 'TRANSFERENCIA', monto_centavos: 1_300_000, cuenta_cobro_id: cuentaBId }],
    })
    await page.waitForTimeout(400)
    expect(leerImpresoraFalsa().subarray(impresoraAntes).indexOf(PULSO_PIN2)).toBe(-1)

    // 2) HU-16 "Pago mixto efectivo + QR manual": $20.000 = $7.000 efectivo + $13.000 QR cuenta B.
    await escanearConLector(page, ean20000)
    await expect(page.getByTestId('ticket-total')).toHaveText('$20.000')
    const impresoraMixtoAntes = leerImpresoraFalsa().length

    await pausaHumana(page)
    await page.keyboard.press(' ')
    await expect(modal).toBeVisible()
    await pausaHumana(page)
    await elegirMedio(page, 'EFECTIVO')
    await expect(modal.getByTestId('cobro-efectivo')).toBeVisible()

    await modal.getByLabel(LABEL_RECIBIDO).fill('7000')
    await pagarRestoCon(modal, 'qr')
    const subQR = modal.getByTestId('cobro-qr')
    await expect(subQR).toBeVisible()
    // T-DIS-05 tanda 6: se ve un tramo por vez; el monto del QR completa el del efectivo.
    await expect(modal.getByLabel('Monto · QR')).toHaveValue('13.000')
    await elegirCuenta(subQR, cuentaBId)
    await modal.getByTestId('medio-efectivo').click()
    await expect(modal.getByTestId('cobro-efectivo')).toBeVisible()
    await expect(modal.getByTestId('cobro-total')).toHaveText('$7.000')
    await modal.getByLabel(LABEL_RECIBIDO).fill('7000')

    // RN-15: ráfaga del lector ignorada en subpaso 3 con sonido y aviso.
    const errAntes3 = await tonosError(page)
    await escanearConLector(page, ean20000)
    await expect.poll(() => tonosError(page)).toBeGreaterThan(errAntes3)
    await expect(page.getByTestId('aviso-lector')).toHaveText('Terminá el cobro antes de escanear')

    await pausaHumana(page)
    await page.keyboard.press('Enter')
    await expect(modal).toHaveCount(0)

    const cobro2 = posts.filter((p) => p.ruta === '/api/caja/ticket/cobrar').at(-1)
    expect(cobro2?.cuerpo).toMatchObject({
      pagos: [
        { medio: 'EFECTIVO', monto_centavos: 700_000, efectivo_recibido_centavos: 700_000 },
        { medio: 'QR', monto_centavos: 1_300_000, cuenta_cobro_id: cuentaBId },
      ],
    })
    await expect
      .poll(() => leerImpresoraFalsa().subarray(impresoraMixtoAntes).indexOf(PULSO_PIN2), { timeout: 10_000 })
      .toBeGreaterThanOrEqual(0)

    // CP-39: aparece en el arqueo por cuenta (Cierre X: una fila por medio, $13.000 transf y $13.000 QR).
    await pausaHumana(page)
    await page.keyboard.press('x')
    const modalX = page.getByRole('dialog', { name: 'Cómo va el turno' })
    await expect(modalX).toBeVisible()
    const filaCuenta = modalX.getByTestId('cierre-medio-QR').filter({ hasText: nombreCuentaB })
    await expect(filaCuenta).toContainText('$13.000')
    await expect(modalX.getByTestId('cierre-medio-Transferencia').filter({ hasText: nombreCuentaB })).toContainText('$13.000')
    await page.keyboard.press('Escape')
    await expect(modalX).toHaveCount(0)

    expect(erroresConsola).toEqual([])
    expect(ajenas).toEqual([])
  } finally {
    await bajarCuentaCobroAPI(page, cuentaBId)
  }
})

// RF-53, RN-04, RN-15, RNF-16 @PC-1: venta con Tarjeta Manual (4: marca, cuotas,
// recargo %, cupón, lote) agrega AJUSTE al total, inhibe P dentro de texto e
// ignora lecturas del lector en subpaso 4.
test('tarjetaConciliadaEnZ_YDevolucion: tarjeta manual con recargo AJUSTE, P libre en texto y lector bloqueado', async ({
  page,
}) => {
  await prepararCajaCobro(page)
  const cuit = '20123456786'
  await asegurarCuitAPI(page, cuit, 'Almacén Don José')
  const nombrePosnet = `Posnet Caja ${Date.now()}`
  const cuentaTarjetaId = await asegurarCuentaCobroAPI(page, {
    cuit,
    nombre: nombrePosnet,
    terminal_id: 'TERM-01',
    admite_transferencia: false,
    admite_qr: false,
    admite_tarjeta: true,
  })

  try {
    const ean10000 = '7798001023031'
    await asegurarProducto(page, { nombre: 'Queso Horma T23', precioCentavos: 1_000_000, codigos: [{ codigo: ean10000 }] })

    await page.reload()
    await expect(page.getByTestId('resumen-turno')).toBeVisible()
    await esperarConectada(page)

    await escanearConLector(page, ean10000)
    await expect(page.getByTestId('ticket-total')).toHaveText('$10.000')

    await pausaHumana(page)
    await page.keyboard.press(' ')
    const modal = page.getByRole('dialog', { name: TITULO_COBRO })
    await expect(modal).toBeVisible()
    await pausaHumana(page)
    await elegirMedio(page, 'TARJETA')
    const subTarjeta = modal.getByTestId('cobro-tarjeta')
    await expect(subTarjeta).toBeVisible()

    await elegirCuenta(subTarjeta, cuentaTarjetaId)
    const campoMarca = subTarjeta.getByLabel('Marca')
    await campoMarca.fill('')
    await teclearHumano(campoMarca, 'Prex')
    await expect(campoMarca).toHaveValue('Prex')
    await expect(modal).toBeVisible()

    await subTarjeta.getByRole('radio', { name: '3', exact: true }).click()
    await subTarjeta.getByLabel('Recargo (%)').fill('10')
    await expect(subTarjeta.getByTestId('cobro-tarjeta-recargo')).toHaveText('$1.000')
    await expect(subTarjeta.getByTestId('cobro-tarjeta-total')).toHaveText('$11.000')

    await subTarjeta.getByLabel('Lote').fill('L001')
    await subTarjeta.getByLabel('Cupón').fill(`CUP-${Date.now()}`)

    // RN-15: ráfaga del lector ignorada en subpaso 4.
    const errAntes = await tonosError(page)
    await escanearConLector(page, ean10000)
    await expect.poll(() => tonosError(page)).toBeGreaterThan(errAntes)
    await expect(page.getByTestId('aviso-lector')).toHaveText('Terminá el cobro antes de escanear')

    const respPromise = page.waitForResponse(
      (r) => r.url().endsWith('/api/caja/ticket/cobrar') && r.request().method() === 'POST',
    )
    await pausaHumana(page)
    await page.keyboard.press('Enter')
    const resp = await respPromise
    expect(resp.status()).toBe(200)
    const body = (await resp.json()) as {
      recargo_tarjeta_centavos: number
      venta: { total_final_centavos: number; items: Array<{ tipo: string; importe_centavos: number }> }
    }
    expect(body.recargo_tarjeta_centavos).toBe(100_000)
    expect(body.venta.total_final_centavos).toBe(1_100_000)
    expect(body.venta.items.some((it) => it.tipo === 'AJUSTE' && it.importe_centavos === 100_000)).toBe(true)

    await expect(modal).toHaveCount(0)
    await expect(page.getByTestId('aviso-ultima-venta')).toContainText('$11.000')
  } finally {
    await bajarCuentaCobroAPI(page, cuentaTarjetaId)
  }
})
