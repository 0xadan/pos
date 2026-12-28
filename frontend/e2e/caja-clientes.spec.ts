// Caja VI: clientes, asignación al ticket (W), límite de fiado, cobro en
// efectivo de cuenta corriente (Alt+W), lista de deudores, ficha de
// movimientos y enlaces wa.me (#/clientes). T-PC1-15.
// Acepta: @PC-1 HU-07 (tramo PC-1/T-PC1-15), Acepta 1 (Alt+W baja saldo y
// suma al efectivo esperado RN-22), Acepta 2 (lista de deudores con wa.me).
// RF-21, RF-44, RF-71, RF-02, RF-05, RF-27, RF-31, RN-15, RN-22, CP-29,
// CP-37, CP-46, RNF-01, RNF-03, RNF-12, RNF-15, RNF-16.
//
// Contrato de pantalla que asume la spec (CajaPC.svelte,
// ModalAsignarCliente.svelte, ModalCobroCC.svelte, Clientes.svelte):
//   - Barra superior de CajaPC: enlace "Clientes" con href="#/clientes".
//   - Banner de cliente en CajaPC (visible aun con 0 ítems):
//     data-testid="cliente-ticket" con el nombre del cliente; cuando saldo > 0
//     muestra data-testid="aviso-deuda-cliente" con
//     data-estado-deuda="dentro_limite" | "limite_superado" y el saldo en $.
//   - resumen-turno NO muestra "Efectivo esperado" (arqueo ciego F2).
//   - ModalAsignarCliente (W): role="dialog" «Cliente de la venta» (T-DIS-04);
//     campo "Buscar cliente" con foco; filas data-testid="cliente-opcion" con
//     aria-selected; ↑/↓ navegan; Enter o clic asigna; «Vender sin cliente»;
//     ✕ «Volver a la caja».
//   - Cobro de cuenta (Alt+W): ventana-cobro-cc; «Cambiar cliente» (buscador), «Cuánto paga» y «Recibió»;
//     cobro-cc-vuelto; tras confirmar, cobro-cc-panel con el nuevo saldo, vuelto y enlace wa.me.
//   - Clientes (#/clientes): «Cliente nuevo», filas cliente-fila (deudor-fila-lista con «Con deuda»), ficha cuenta-cliente
//     con movimiento-fila, «Editar», «Dar de baja el cliente», «Reactivar» y «WhatsApp» (ventana con abrir-whatsapp).
import { expect, test, type Page } from '@playwright/test'
import {
  TESTID_CERRAR_VENTANA,
  EAN_COCA,
  MS_HUMANO,
  ORIGEN, ORIGEN_WS,
  abrirEmparejada,
  asegurarCocaCola,
  asegurarTurnoAbierto,
  contarTonosError,
  escanearConLector,
  limpiarTicketSiExiste,
  teclearHumano,
  tituloCaja,
  tonosError,
  esperarConectada,
  irAGestion, LABEL_PAGA_AHORA, LABEL_RECIBIDO_CC, elegirClienteCC,
  BOTON_VENDER_SIN_CLIENTE, TITULO_CLIENTE,
  TITULO_AYUDA,
} from './ayudas'

test.describe.configure({ mode: 'serial' })

const AVISO_MODAL = 'Cerrá esta ventana antes de escanear.'
const TXT_TICKET_VACIO = 'No hay ítems en el ticket para enviar a espera.'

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

async function limpiarTicketYClientes(page: Page): Promise<void> {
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

async function crearClienteAPI(
  page: Page,
  d: {
    nombre: string
    telefono?: string | null
    doc_nro?: string | null
    limite_centavos: number
    saldo_inicial_centavos: number
  },
): Promise<{ id: number; saldo_centavos: number }> {
  const r = await page.request.post('/api/clientes', {
    headers: { Origin: ORIGEN },
    data: {
      nombre: d.nombre,
      telefono: d.telefono ?? null,
      doc_nro: d.doc_nro ?? null,
      limite_centavos: d.limite_centavos,
      saldo_inicial_centavos: d.saldo_inicial_centavos,
    },
  })
  expect(r.status(), await r.text()).toBe(201)
  return ((await r.json()) as { cliente: { id: number; saldo_centavos: number } }).cliente
}

async function prepararCajaClientes(page: Page): Promise<void> {
  await contarTonosError(page)
  await abrirEmparejada(page)
  await asegurarTurnoAbierto(page)
  await asegurarCocaCola(page)
  await limpiarTicketYClientes(page)
  await page.reload()
  await expect(page.getByTestId('resumen-turno')).toBeVisible()
  await esperarConectada(page)
  await expect(page.getByLabel('Código')).toBeFocused()
}

test.afterAll(async ({ browser }) => {
  const page = await browser.newPage()
  try {
    await abrirEmparejada(page)
    await limpiarTicketYClientes(page)
  } finally {
    await page.close()
  }
})

/** Lo esperado en efectivo y lo cobrado de cuentas, por la previa del Z (solo el Dueño). */
async function esperadoConCobrosCC(page: Page): Promise<{ esperado_efectivo_centavos: number; cobros_cc_efectivo_centavos: number }> {
  const r = await page.request.post('/api/caja/turno/cierre-z/previa', { headers: { Origin: ORIGEN }, data: { contado_efectivo_centavos: 0 } })
  expect(r.status(), await r.text()).toBe(200)
  const p = (await r.json()) as { esperado_efectivo_centavos: number; resumen: { cobros_cc_efectivo_centavos: number } }
  return { esperado_efectivo_centavos: p.esperado_efectivo_centavos, cobros_cc_efectivo_centavos: p.resumen.cobros_cc_efectivo_centavos }
}

// @PC-1 HU-07 parcial + Acepta 1 + CP-29 + RN-22 + RF-21 + RF-44 + RF-71:
// Juan Pérez ($15.000, límite $20.000), W en ticket vacío con aviso amarillo,
// escaneo sin frenar, Alt+W $10.000 (recibido $20.000 -> vuelto $10.000),
// nuevo saldo $5.000, enlace wa.me y suma al efectivo esperado (+$10.000 = $30.000).
test('clientes: @PC-1 HU-07 y Acepta 1 — W en ticket vacío, Alt+W $10.000 con vuelto, wa.me y RN-22', async ({ page }) => {
  await prepararCajaClientes(page)

  const juan = await crearClienteAPI(page, {
    nombre: 'Juan Pérez',
    telefono: '11 5555-1234',
    doc_nro: '30111222',
    limite_centavos: 2_000_000,
    saldo_inicial_centavos: 1_500_000,
  })
  expect(juan.saldo_centavos).toBe(1_500_000)

  const espAntes = await esperadoConCobrosCC(page)

  // El resumen del turno en la caja NO debe revelar el efectivo esperado (arqueo ciego F2).
  await expect(page.getByTestId('resumen-turno')).not.toContainText('Efectivo esperado')

  // 1) W en ticket vacío (0 ítems) asigna a Juan y muestra aviso amarillo no bloqueante.
  await page.keyboard.press('w')
  const modalW = page.getByRole('dialog', { name: TITULO_CLIENTE })
  await expect(modalW).toBeVisible()
  await expect(page.getByTestId('indicador-modo')).toHaveText(/Lector en pausa|Ventana abierta/)

  const buscar = modalW.getByLabel('Buscar cliente')
  await expect(buscar).toBeFocused()
  await teclearHumano(buscar, 'perez')

  const opcionJuan = modalW.getByTestId('cliente-opcion').filter({ hasText: 'Juan Pérez' }).first()
  await expect(opcionJuan).toBeVisible()
  await page.keyboard.press('Enter')
  await expect(modalW).toHaveCount(0)

  await expect(page.getByTestId('indicador-modo')).toHaveText('Modo Escaneo')
  await expect(page.getByLabel('Código')).toBeFocused()
  await expect(page.getByTestId('cliente-ticket')).toContainText('Juan Pérez')
  const avisoDeuda = page.getByTestId('aviso-deuda-cliente')
  await expect(avisoDeuda).toHaveAttribute('data-estado-deuda', 'dentro_limite')
  await expect(avisoDeuda).toContainText('$15.000')

  // 2) Escanear producto con el aviso visible funciona sin fricción.
  await escanearConLector(page, EAN_COCA)
  await expect(page.getByTestId('ticket-item')).toHaveCount(1)
  await expect(page.getByTestId('ticket-total')).toHaveText('$1.500')
  await expect(page.getByTestId('cliente-ticket')).toContainText('Juan Pérez')

  // 3) Alt+W abre cobro de cuenta corriente, calcula vuelto $10.000 y baja saldo a $5.000.
  await pausaHumana(page)
  await page.keyboard.press('Alt+w')
  const modalCC = page.getByTestId('ventana-cobro-cc')
  await expect(modalCC).toBeVisible()
  await expect(page.getByTestId('indicador-modo')).toHaveText(/Lector en pausa|Ventana abierta/)

  await elegirClienteCC(modalCC, juan.id)
  const campoMonto = modalCC.getByLabel(LABEL_PAGA_AHORA)
  const campoRecibido = modalCC.getByLabel(LABEL_RECIBIDO_CC)
  await campoMonto.fill('')
  await teclearHumano(campoMonto, '10000')
  await campoRecibido.fill('')
  await teclearHumano(campoRecibido, '20000')
  await expect(modalCC.getByTestId('cobro-cc-vuelto')).toContainText('$10.000')

  const tCobro = performance.now()
  await page.keyboard.press('Enter')
  const resultado = modalCC.getByTestId('cobro-cc-panel')
  await expect(resultado).toBeVisible()
  expect(performance.now() - tCobro).toBeLessThan(1_000)

  await expect(resultado).toContainText('$10.000')
  await expect(modalCC.getByTestId('cobro-cc-recuadro-debe-ahora')).toContainText('$5.000')
  const enlaceWa = modalCC.locator('a[href^="https://wa.me/5491155551234"]')
  await expect(enlaceWa).toBeVisible()
  await expect(enlaceWa).toHaveAttribute('target', '_blank')
  await expect(enlaceWa).toHaveAttribute('rel', /noopener/)
  const href = await enlaceWa.getAttribute('href')
  const textoWa = new URL(href!).searchParams.get('text') ?? ''
  expect(textoWa).toContain('$10.000')
  expect(textoWa).toContain('$5.000')

  await page.keyboard.press('Escape')
  await expect(modalCC).toHaveCount(0)
  await expect(page.getByTestId('indicador-modo')).toHaveText('Modo Escaneo')
  // El banner del ticket en curso refrescó el saldo de Juan a $5.000.
  await expect(page.getByTestId('aviso-deuda-cliente')).toContainText('$5.000')

  // 4) RN-22: el efectivo esperado del turno sumó $10.000 netos (y total $30.000 en arranque limpio).
  const espDesp = await esperadoConCobrosCC(page)
  expect(espDesp.cobros_cc_efectivo_centavos).toBe(espAntes.cobros_cc_efectivo_centavos + 1_000_000)
  expect(espDesp.esperado_efectivo_centavos).toBe(espAntes.esperado_efectivo_centavos + 1_000_000)
})

// RF-71, RF-21, RF-02, RF-31: aviso rojo cuando saldo >= límite, F3 vacío con
// cliente falla con sonido de error, F3/Q conserva cliente y quitar cliente con W.
test('clientes: RF-71 límite superado en rojo, F3/Q conserva cliente y quitar con W', async ({ page }) => {
  await prepararCajaClientes(page)

  await crearClienteAPI(page, {
    nombre: 'María Límite',
    doc_nro: '28444555',
    limite_centavos: 2_000_000,
    saldo_inicial_centavos: 2_000_000,
  })

  // Asignar María en ticket vacío -> estado limite_superado (rojo).
  await page.keyboard.press('w')
  const modalW = page.getByRole('dialog', { name: TITULO_CLIENTE })
  await teclearHumano(modalW.getByLabel('Buscar cliente'), 'maria')
  await expect(modalW.getByTestId('cliente-opcion').filter({ hasText: 'María Límite' }).first()).toBeVisible()
  await page.keyboard.press('Enter')
  await expect(modalW).toHaveCount(0)

  const avisoDeuda = page.getByTestId('aviso-deuda-cliente')
  await expect(avisoDeuda).toHaveAttribute('data-estado-deuda', 'limite_superado')
  await expect(avisoDeuda).toContainText('$20.000')

  // F3 en ticket vacío con cliente asignado -> sonido de error y aviso sin pausar.
  const tonosAntes = await tonosError(page)
  await page.keyboard.press('F3')
  await expect.poll(() => tonosError(page)).toBeGreaterThan(tonosAntes)
  await expect(page.getByRole('alert')).toContainText(TXT_TICKET_VACIO)
  await page.keyboard.press('Escape')

  // Escanear producto, pausar con F3, ver cliente en Q y retomar conservando el cliente.
  await escanearConLector(page, EAN_COCA)
  await page.keyboard.press('F3')
  await expect(page.getByTestId('cliente-ticket')).toHaveCount(0)
  await expect(page.getByTestId('indicador-espera')).toHaveText('· 1')

  await page.keyboard.press('q')
  const modalQ = page.getByRole('dialog', { name: 'Tickets en espera' })
  await expect(modalQ.getByTestId('espera-fila').first()).toContainText('María Límite')
  await page.keyboard.press('Enter')
  await expect(modalQ).toHaveCount(0)

  await expect(page.getByTestId('cliente-ticket')).toContainText('María Límite')
  await expect(page.getByTestId('aviso-deuda-cliente')).toHaveAttribute('data-estado-deuda', 'limite_superado')

  // Quitar cliente desde W.
  await pausaHumana(page)
  await page.keyboard.press('w')
  await expect(modalW).toBeVisible()
  await modalW.getByRole('button', { name: BOTON_VENDER_SIN_CLIENTE }).click()
  await expect(modalW).toHaveCount(0)
  await expect(page.getByTestId('cliente-ticket')).toHaveCount(0)
})

// Acepta 2, RF-44, RF-71, RF-21, Sección 11, RNF-15: pantalla #/clientes con
// ABM (baja bloqueada con saldo != $0, baja OK con $0), cuenta con movimientos en
// hora BA y lista de deudores ordenada por saldo DESC, filtro >= 7 días y wa.me.
// T-DIS-06: lista con chips (Con deuda = deudores), la fila abre la cuenta (#/clientes/<id>),
// alta y edición (con «Dar de baja») en modal, cobro en efectivo desde la cuenta.
test('clientes: Acepta 2 — #/clientes ABM, movimientos BA, lista de deudores y wa.me', async ({ page }) => {
  await prepararCajaClientes(page)

  // Navegar desde el menú Gestión de la caja a #/clientes.
  await irAGestion(page, 'Clientes')
  await expect(page.getByRole('heading', { name: 'Clientes', level: 1 })).toBeVisible()

  // Alta por UI de Carlos SinTel con saldo inicial $5.000 y sin teléfono.
  await page.getByTestId('cabecera-gestion').getByRole('button', { name: 'Cliente nuevo' }).click()
  const alta = page.getByRole('dialog', { name: 'Cliente nuevo' })
  await alta.getByLabel('Nombre').fill('Carlos SinTel')
  await alta.getByLabel('Límite de fiado').fill('10000')
  await alta.getByLabel('Ya debía (saldo inicial)').fill('5000')
  await alta.getByRole('button', { name: 'Guardar' }).click()
  await expect(alta).toHaveCount(0)

  const filaCarlos = page.getByTestId('cliente-fila').filter({ hasText: 'Carlos SinTel' }).first()
  await expect(filaCarlos).toBeVisible()
  await expect(filaCarlos).toContainText('$5.000')

  // Baja lógica con saldo != $0 debe rechazarse con error sin darlo de baja.
  // Lienzo 00f4: la cuenta se abre en el panel de la derecha (sin miga ni «Volver»).
  await filaCarlos.click()
  await expect(page.getByTestId('cuenta-cliente').getByRole('heading', { name: 'Carlos SinTel', level: 2 })).toBeVisible()
  await page.getByTestId('cliente-dar-de-baja').click()
  const sinBaja = page.getByTestId('modal-sin-baja')
  await expect(sinBaja.getByRole('alert')).toContainText('debe $5.000')
  await page.keyboard.press('Escape')
  await expect(sinBaja).toHaveCount(0)
  await expect(filaCarlos).toBeVisible()

  // «Con deuda»: María ($20.000) arriba de Juan ($5.000) / Carlos ($5.000); el panel resume lo que se debe. Juan tiene
  // «Enviar el saldo» con wa.me y Carlos, sin teléfono, no lo muestra.
  // El orden por saldo se ve en «Ver deudores» (la lista con el filtro va por nombre).
  await page.goto('/#/clientes/deudores')
  await expect(page.getByTestId('deudor-fila').first()).toContainText('María Límite')
  await page.goto('/#/clientes')
  await page.getByTestId('filtro-clientes-deuda').click()
  const filasDeudores = page.getByTestId('deudor-fila-lista')
  await expect(filasDeudores.filter({ hasText: 'María Límite' }).first()).toContainText('$20.000')

  const filaDeudorJuan = filasDeudores.filter({ hasText: 'Juan Pérez' }).first()
  await filaDeudorJuan.click()
  await page.getByTestId('enviar-saldo').click()
  await expect(page.getByTestId('abrir-whatsapp')).toHaveAttribute('href', /^https:\/\/wa\.me\/5491155551234/)
  await page.keyboard.press('Escape')

  await filasDeudores.filter({ hasText: 'Carlos SinTel' }).first().click()
  await expect(page.getByTestId('enviar-saldo')).toBeDisabled()

  // Movimientos de Juan Pérez (el pago en la columna Pago); la fecha va sin hora (lienzo 00f4).
  await filaDeudorJuan.click()
  await expect(page.getByTestId('cuenta-cliente').getByRole('heading', { name: 'Juan Pérez', level: 2 })).toBeVisible()
  const movs = page.getByTestId('movimiento-fila')
  await expect(movs).toHaveCount(2)
  await expect(movs.nth(0)).toContainText('Pagó')
  await expect(movs.nth(0)).toContainText('$10.000')
  await expect(movs.nth(1)).toContainText('$15.000')
  await expect(movs.first()).toContainText(/\d{2}\/\d{2}/)

  // Saldar Carlos SinTel desde su cuenta y darlo de baja con saldo $0 OK.
  await page.getByTestId('filtro-clientes-todos').click()
  await page.getByTestId('cliente-fila').filter({ hasText: 'Carlos SinTel' }).first().click()
  await page.getByTestId('cobrar-cuenta').click()
  const cobro = page.getByTestId('ventana-cobro-cc')
  await expect(cobro.getByLabel('Cuánto paga')).toHaveValue('5.000')
  await expect(cobro.getByTestId('cc-fila-previa').getByRole('cell').last()).toHaveText('$0')
  await cobro.getByTestId('cobro-cc-confirmar').click()
  await cobro.getByTestId('cobro-cc-cerrar').click()
  await expect(cobro).toHaveCount(0)
  await expect(page.getByTestId('movimiento-fila')).toHaveCount(2)

  await page.getByTestId('cliente-dar-de-baja').click()
  await page.getByTestId('modal-baja-cliente-confirmar').click()
  await expect(page.getByTestId('aviso-de-baja')).toBeVisible()
  await expect(page.getByTestId('cliente-fila').filter({ hasText: 'Carlos SinTel' })).toHaveCount(0)

  // Volver a caja (#/).
  await page.getByTestId('volver-a-la-caja').click()
  await expect(tituloCaja(page)).toBeVisible()
})

// RN-15, CP-37, CP-46, RF-27, RF-31, RF-05, RNF-03, RNF-16: modales W y Alt+W en
// modo MODAL, lector ignorado (incluida ráfaga iniciada con W, ADR 0013), Esc y
// Alt+V cierran, ayuda H habilitada y cero peticiones externas ni errores de consola.
test('clientes: RN-15 y CP-37 aislamiento en modales W/Alt+W, ayuda H y offline sin red externa', async ({ page }) => {
  const erroresConsola: string[] = []
  const ajenas: string[] = []
  page.on('console', (m) => {
    const txt = m.text()
    if (m.type() === 'error' && !txt.includes('status of 409 (Conflict)')) erroresConsola.push(txt)
  })
  page.on('pageerror', (e) => erroresConsola.push(String(e)))
  page.on('request', (r) => {
    const u = r.url()
    if (!u.startsWith(ORIGEN + '/') && !u.startsWith(ORIGEN_WS + '/') && !u.startsWith('data:')) ajenas.push(u)
  })

  await prepararCajaClientes(page)
  const posts = capturarPosts(page)
  const indicador = page.getByTestId('indicador-modo')
  const modalW = page.getByRole('dialog', { name: TITULO_CLIENTE })
  const modalCC = page.getByTestId('ventana-cobro-cc')

  // 1) En modal W: letras escriben en Buscar cliente y lector se ignora con sonido y aviso.
  await page.keyboard.press('w')
  await expect(modalW).toBeVisible()
  await expect(indicador).toHaveText(/Lector en pausa|Ventana abierta/)
  const buscar = modalW.getByLabel('Buscar cliente')
  await teclearHumano(buscar, 'fam')
  await expect(buscar).toHaveValue('fam')
  await expect(page.getByTestId('panel-busqueda')).toHaveCount(0)

  const postsAntes = posts.length
  const tonosAntesW = await tonosError(page)
  await escanearConLector(page, EAN_COCA)
  await expect(page.getByTestId('aviso-lector')).toHaveText(AVISO_MODAL)
  await expect.poll(() => tonosError(page)).toBeGreaterThan(tonosAntesW)
  await expect(page.getByTestId('ticket-item')).toHaveCount(0)
  expect(posts.slice(postsAntes).filter((p) => p.ruta === '/api/caja/ticket/escanear')).toEqual([])

  await page.keyboard.press('Alt+v')
  await expect(modalW).toHaveCount(0)
  await expect(indicador).toHaveText('Modo Escaneo')

  // 2) Guardia ADR 0013: ráfaga que arranca con W desde ESCANEO no escanea nada al ticket.
  await pausaHumana(page)
  const tonosADR = await tonosError(page)
  const postsAntesADR = posts.length
  await escanearConLector(page, `W${EAN_COCA}`)
  await expect(modalW).toBeVisible()
  await expect(page.getByTestId('aviso-lector')).toHaveText(AVISO_MODAL)
  await expect.poll(() => tonosError(page)).toBeGreaterThan(tonosADR)
  await expect(page.getByTestId('ticket-item')).toHaveCount(0)
  expect(posts.slice(postsAntesADR).filter((p) => p.ruta === '/api/caja/ticket/escanear')).toEqual([])
  await page.keyboard.press('Escape')
  await expect(modalW).toHaveCount(0)

  // 3) En modal Alt+W: lector se ignora con sonido y aviso; Esc cierra.
  await pausaHumana(page)
  await page.keyboard.press('Alt+w')
  await expect(modalCC).toBeVisible()
  await expect(indicador).toHaveText(/Lector en pausa|Ventana abierta/)
  const tonosAntesCC = await tonosError(page)
  await escanearConLector(page, EAN_COCA)
  await expect(page.getByTestId('aviso-lector')).toHaveText(AVISO_MODAL)
  await expect.poll(() => tonosError(page)).toBeGreaterThan(tonosAntesCC)
  await expect(page.getByTestId('ticket-item')).toHaveCount(0)
  await page.keyboard.press('Escape')
  await expect(modalCC).toHaveCount(0)

  // 4) Ayuda H muestra W y Alt+W habilitadas.
  await pausaHumana(page)
  await page.keyboard.press('h')
  const ayuda = page.getByRole('dialog', { name: TITULO_AYUDA })
  await expect(ayuda).toBeVisible()
  for (const [accion, tecla] of [
    ['asignar_cliente', 'W'],
    ['cobro_cuenta_corriente', 'Alt+W'],
  ]) {
    const fila = ayuda.locator(`[data-testid="ayuda-fila"][data-acciones~="${accion}"]`)
    await expect(fila).toHaveCount(1)
    await expect(fila).toContainText(tecla)
    await expect(fila).not.toContainText('Próximamente')
    await expect(fila).not.toHaveAttribute('aria-disabled', 'true')
  }
  await page.keyboard.press('Escape')

  expect(erroresConsola).toEqual([])
  expect(ajenas).toEqual([])
})

// Corrección C2 de PC-3 (CAJERO-PC-3, ADR 0028): solo con toques, sin teclado, la caja abre
// asignar cliente (W) sin cliente previo, el cobro de cuenta corriente (Alt+W) y consultar
// ventas (Alt+T), con botones visibles de al menos 44 px. RF-21, RF-44, RF-33.
test.describe('clientes y ventas sin teclado (C2 de PC-3)', () => {
  test.use({ hasTouch: true })
  test('clientes: C2 de PC-3 — botones táctiles para asignar cliente, cobro de cuenta y consultar ventas', async ({ page }) => {
    await prepararCajaClientes(page)
    const nombre = `Cliente C2 ${Date.now()}`
    await crearClienteAPI(page, { nombre, limite_centavos: 1_000_000, saldo_inicial_centavos: 0 })
    await expect(page.getByTestId('cliente-ticket')).toHaveCount(0)

    // Asignar cliente sin cliente previo.
    const asignar = page.getByTestId('boton-asignar-cliente')
    await expect(asignar).toBeVisible()
    expect((await asignar.boundingBox())?.height ?? 0).toBeGreaterThanOrEqual(36) // C-Venta: la barra de acciones mide 36 px
    await asignar.tap()
    const modalW = page.getByRole('dialog', { name: TITULO_CLIENTE })
    await expect(modalW).toBeVisible()
    await modalW.getByLabel('Buscar cliente').fill(nombre)
    const opcion = modalW.getByTestId('cliente-opcion').filter({ hasText: nombre }).first()
    await expect(opcion).toBeVisible()
    await opcion.tap()
    await expect(modalW).toHaveCount(0)
    await expect(page.getByTestId('cliente-ticket')).toContainText(nombre)
    // Con cliente asignado queda «Cambiar (W)»; el botón de asignar no se duplica.
    await expect(asignar).toHaveCount(0)

    // Cobro de cuenta corriente (Alt+W).
    // C-Menus: vive en «Más».
    await page.getByTestId('boton-mas').tap()
    const cobroCC = page.getByTestId('menu-item-cobro-cuenta')
    await expect(cobroCC).toBeVisible()
    expect((await cobroCC.boundingBox())?.height ?? 0).toBeGreaterThanOrEqual(34)
    await cobroCC.tap()
    const modalCC = page.getByTestId('ventana-cobro-cc')
    await expect(modalCC).toBeVisible()
    await modalCC.getByRole('button', { name: /Cerrar|Cancelar/ }).first().tap()
    await expect(modalCC).toHaveCount(0)

    // Consultar ventas (Alt+T).
    await page.getByTestId('boton-mas').tap()
    const consultar = page.getByTestId('menu-item-consultar-ventas')
    await expect(consultar).toBeVisible()
    expect((await consultar.boundingBox())?.height ?? 0).toBeGreaterThanOrEqual(34)
    await consultar.tap()
    const modalV = page.getByRole('dialog', { name: 'Ventas' })
    await expect(modalV).toBeVisible()
    await modalV.getByTestId(TESTID_CERRAR_VENTANA).tap()
    await expect(modalV).toHaveCount(0)

    await limpiarTicketYClientes(page)
  })
})

// RF-21 (auditoría 2026-12-26, N-11): Enter y Esc seguidos mientras la búsqueda todavía no contestó. Enter esperaba
// la búsqueda y, aunque la ventana ya se había cerrado con Esc, asignaba igual el primero de la lista.
test('clientes: N-11 — Esc después de Enter, con la búsqueda sin contestar, no asigna el cliente', async ({ page }) => {
  await prepararCajaClientes(page)
  await crearClienteAPI(page, { nombre: `Nora Tardía ${Date.now()}`, limite_centavos: 1_000_000, saldo_inicial_centavos: 0 })
  const asignaciones: string[] = []
  page.on('request', (r) => {
    if (r.method() === 'POST' && new URL(r.url()).pathname === '/api/caja/ticket/cliente') asignaciones.push(r.postData() ?? '')
  })

  await page.keyboard.press('w')
  const modalW = page.getByRole('dialog', { name: TITULO_CLIENTE })
  await expect(modalW.getByTestId('cliente-opcion').first()).toBeVisible()

  // La búsqueda queda sin contestar hasta que la prueba la suelta.
  let soltar!: () => void
  const retenida = new Promise<void>((ok) => (soltar = ok))
  let retenidas = 0
  await page.route('**/api/clientes?*', async (ruta) => {
    retenidas++
    await retenida
    await ruta.fallback()
  })
  await teclearHumano(modalW.getByLabel('Buscar cliente'), 'nora')
  await expect.poll(() => retenidas).toBeGreaterThan(0)
  await page.waitForTimeout(MS_HUMANO * 3)
  await page.keyboard.press('Enter')
  await page.waitForTimeout(MS_HUMANO * 3)
  await page.keyboard.press('Escape')
  await expect(modalW).toHaveCount(0)

  soltar()
  await page.waitForTimeout(600)
  expect(asignaciones).toEqual([])
  await expect(page.getByTestId('aviso-deuda-cliente')).toHaveCount(0)
  const t = (await (await page.request.get('/api/caja/ticket')).json()) as { venta: { cliente?: unknown } | null }
  expect(t.venta?.cliente ?? null).toBeNull()
  await page.unroute('**/api/clientes?*')
  await limpiarTicketYClientes(page)
})
