// T-DIS-02 Tanda 1 (decisiones del Dueño 1, 4 y 6): cabecera nueva de la caja. RN-15, RF-27, RNF-03.
// Contrato de la interfaz (a implementar en CajaCabecera.svelte, MenuCaja.svelte y PanelTeclas.svelte):
//   - Resumen del turno como dato chico en la cabecera: data-testid="resumen-turno" con el texto
//     «Abrió <nombre> · hh:mm» (hora de Buenos Aires).
//   - Botón «Teclas»: data-testid="boton-teclas" (alterna las teclas visibles).
//   - Menús: botones con nombre «Caja y cierres» y «Gestión»; cada uno abre un panel con
//     data-testid="menu-caja-y-cierres"; «Gestión» es un botón (boton-gestion) que navega. Abrirlos NO saca el foco de Código
//     (id campo-codigo); Esc los cierra y deja el foco en Código.
//   - Teclas visibles: data-testid="teclas-visibles" (presente solo mientras se ven: Alt mantenido o
//     botón «Teclas»; ausente al soltar Alt, al perder el foco de la ventana y al abrir un modal).
//   - Sin etiqueta MODAL visible (indicador-modo queda en el DOM, sin ocupar espacio), sin texto «Conectado»; «Sin conexión con el
//     sistema» (sin «Reintentando…») cuando se corta el WebSocket.
import { expect, test, type Page, type WebSocketRoute } from '@playwright/test'
import { EAN_COCA, abrirEmparejada, esperarLetra, asegurarCocaCola, asegurarTurnoAbierto, contarTonosError, escanearConLector, limpiarTicketSiExiste, tonosError } from './ayudas'

const codigo = (page: Page) => page.locator('#campo-codigo')
const enCodigo = (page: Page) => page.evaluate(() => document.activeElement?.id ?? '')

async function prepararCaja(page: Page): Promise<void> {
  await abrirEmparejada(page)
  await asegurarTurnoAbierto(page)
  await limpiarTicketSiExiste(page)
  await codigo(page).focus()
}

// RF-20, T-DIS-02 decisión 1: «Abrió Dueño · 00:54» (la hora se enmascara: depende de cuándo se abrió).
// T-DIS-05 (lienzo, decisión 1): el lienzo no muestra el resumen del turno; queda en la cabecera solo para
// lectores de pantalla (sr-only, 1×1 px) y como señal de las specs.
test('cabecera: resumen del turno «Abrió <nombre> · hh:mm» solo para lectores de pantalla', async ({ page }) => {
  await prepararCaja(page)
  const resumen = page.getByTestId('resumen-turno')
  await expect(resumen).toHaveCount(1)
  const caja = await resumen.boundingBox()
  expect(caja?.width ?? 0).toBeLessThanOrEqual(1)
  expect(caja?.height ?? 0).toBeLessThanOrEqual(1)
  const texto = ((await resumen.textContent()) ?? '').replace(/\s+/g, ' ').trim()
  expect(texto.replace(/\d{2}:\d{2}/, 'hh:mm')).toMatch(/Abrió \S.* · hh:mm/)
  // Dato chico en la cabecera: dentro del header, no una franja aparte.
  await expect(page.locator('header').getByTestId('resumen-turno')).toHaveCount(1)
  await expect(resumen).not.toContainText('Efectivo esperado')
})

// Lienzo 00f4: la píldora de modo se conserva con un modal abierto y dice «MODAL» (en gris), para no mentir con
// ESCANEO cuando las letras no son comandos (RN-15).
async function cajaDelIndicador(page: Page): Promise<{ width: number; height: number } | null> {
  return page.getByTestId('indicador-modo').boundingBox()
}
test('cabecera: la píldora de modo sigue visible con un modal abierto y dice MODAL', async ({ page }) => {
  await prepararCaja(page)
  await expect(page.getByText('MODAL', { exact: true })).toHaveCount(0)
  const visible = await cajaDelIndicador(page)
  expect(visible?.width ?? 0).toBeGreaterThan(20)
  await page.keyboard.press('Alt+t') // Consultar ventas (modal)
  await expect(page.getByRole('dialog')).toBeVisible()
  await expect(page.getByTestId('indicador-modo')).toHaveText(/Lector en pausa|Ventana abierta/)
  const conModal = await cajaDelIndicador(page)
  expect(conModal?.width ?? 0).toBeGreaterThan(20)
  expect(conModal?.height ?? 0).toBeGreaterThan(20)
  await page.keyboard.press('Escape')
  await expect(page.getByRole('dialog')).toHaveCount(0)
  await expect(page.getByTestId('indicador-modo')).toHaveText('Modo Escaneo')
})

// Los menús no roban el foco del lector (RN-15): el lector sigue escribiendo en Código.
for (const [nombre, id] of [
  ['Caja y turno', 'menu-caja-y-cierres'],
] as const) {
  test(`cabecera: menú «${nombre}» abre sin sacar el foco de Código y Esc lo cierra devolviéndolo`, async ({ page }) => {
    await prepararCaja(page)
    expect(await enCodigo(page)).toBe('campo-codigo')

    await page.getByRole('button', { name: nombre }).click()
    await expect(page.getByTestId(id)).toBeVisible()
    expect(await enCodigo(page)).toBe('campo-codigo')

    await page.keyboard.press('Escape')
    await expect(page.getByTestId(id)).toHaveCount(0)
    expect(await enCodigo(page)).toBe('campo-codigo')
    // Y se puede abrir y cerrar de nuevo con el foco intacto.
    await page.getByRole('button', { name: nombre }).click()
    await expect(page.getByTestId(id)).toBeVisible()
    await page.keyboard.press('Escape')
    await expect(page.getByTestId(id)).toHaveCount(0)
    expect(await enCodigo(page)).toBe('campo-codigo')
  })
}

// T-DIS-02 decisión 6: Alt mantenido muestra los atajos; soltarlo los oculta.
test('teclas: Alt mantenido muestra las teclas y soltarlo las oculta', async ({ page }) => {
  await prepararCaja(page)
  await expect(page.getByTestId('teclas-visibles')).toHaveCount(0)
  await page.keyboard.down('Alt')
  await expect(page.getByTestId('teclas-visibles')).toBeVisible()
  await page.keyboard.up('Alt')
  await expect(page.getByTestId('teclas-visibles')).toHaveCount(0)
  expect(await enCodigo(page)).toBe('campo-codigo')
})

test('teclas: el botón «Teclas» abre la ayuda', async ({ page }) => {
  await prepararCaja(page)
  const boton = page.getByTestId('boton-teclas')
  await expect(boton).toBeVisible()
  await boton.click()
  await expect(page.getByTestId('modal-ayuda')).toBeVisible()
  await page.keyboard.press('Escape')
  await expect(page.getByTestId('modal-ayuda')).toHaveCount(0)
  expect(await enCodigo(page)).toBe('campo-codigo')
})

// RN-15: Alt+T sigue abriendo Consultar ventas y las teclas no quedan pegadas al abrir el modal.
test('teclas: Alt+T abre el modal, apaga las teclas y no quedan pegadas', async ({ page }) => {
  await prepararCaja(page)
  await page.keyboard.down('Alt')
  await expect(page.getByTestId('teclas-visibles')).toBeVisible()
  await page.keyboard.press('t')
  await expect(page.getByRole('dialog')).toBeVisible()
  await expect(page.getByTestId('teclas-visibles')).toHaveCount(0)
  await page.keyboard.up('Alt')
  await expect(page.getByTestId('teclas-visibles')).toHaveCount(0)
  await page.keyboard.press('Escape')
  await expect(page.getByRole('dialog')).toHaveCount(0)
  await expect(page.getByTestId('teclas-visibles')).toHaveCount(0)
})

test('teclas: Alt+W abre Cobro de cuenta y tampoco deja las teclas pegadas', async ({ page }) => {
  await prepararCaja(page)
  await page.keyboard.down('Alt')
  await page.keyboard.press('w')
  await expect(page.getByRole('dialog')).toBeVisible()
  await page.keyboard.up('Alt')
  await expect(page.getByTestId('teclas-visibles')).toHaveCount(0)
  await page.keyboard.press('Escape')
  await expect(page.getByRole('dialog')).toHaveCount(0)
})

test('teclas: Alt+1 (genérico) no rompe y se apaga al soltar', async ({ page }) => {
  await prepararCaja(page)
  await page.keyboard.down('Alt')
  await page.keyboard.press('1')
  await page.keyboard.up('Alt')
  await expect(page.getByTestId('teclas-visibles')).toHaveCount(0)
})

test('teclas: perder el foco de la ventana con Alt abajo apaga las teclas', async ({ page }) => {
  await prepararCaja(page)
  await page.keyboard.down('Alt')
  await expect(page.getByTestId('teclas-visibles')).toBeVisible()
  await page.evaluate(() => window.dispatchEvent(new Event('blur')))
  await expect(page.getByTestId('teclas-visibles')).toHaveCount(0)
  await page.keyboard.up('Alt')
})

// T-DIS-02 decisión 4 / RNF-03: sin texto cuando anda; «Sin conexión con el sistema» cuando falla.
test('conexión: no dice «Conectado» y avisa «Sin conexión con el sistema» al cortarse el WebSocket', async ({ page }) => {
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

  await page.goto('/')
  await prepararCajaSinConectado(page)
  await expect(page.getByText('Conectado', { exact: true })).toHaveCount(0)
  await expect(page.getByText(/Sin conexión con el sistema/)).toHaveCount(0)

  cortado = true
  for (const ws of abiertas.splice(0)) await ws.close({ code: 1011, reason: 'corte de prueba' })
  await expect(page.getByText(/Sin conexión con el sistema/)).toBeVisible()
  await expect(page.getByText('Conectado', { exact: true })).toHaveCount(0)

  cortado = false
  await expect(page.getByText(/Sin conexión con el sistema/)).toHaveCount(0, { timeout: 45_000 })
  await expect(page.getByText('Conectado', { exact: true })).toHaveCount(0)
})

// abrirEmparejada() de ayudas.ts espera el texto «Conectado»: acá ya no existe.
async function prepararCajaSinConectado(page: Page): Promise<void> {
  const { emparejar, tituloCaja } = await import('./ayudas')
  const boton = page.getByRole('button', { name: 'Emparejar' })
  if (await boton.isVisible().catch(() => false)) await emparejar(page)
  await expect(tituloCaja(page)).toBeVisible()
  await expect(codigo(page)).toBeVisible()
}

// T-DIS-02 F4 ronda 1 (caja M-7): el panel de teclas no tapa el botón Cobrar en 1366x768.
// T-DIS-05 (lienzo CajaTeclas): el panel va centrado abajo y cubre parte del ticket (como el diseño), pero no
// atrapa toques: Cobrar sigue clickeable.
test('teclas: el panel no atrapa toques sobre el botón Cobrar en 1366x768', async ({ page }) => {
  await page.setViewportSize({ width: 1366, height: 768 })
  await prepararCaja(page)
  await page.keyboard.down('Alt')
  const panel = page.getByTestId('teclas-visibles')
  await expect(panel).toBeVisible()
  expect(await panel.evaluate((el) => getComputedStyle(el).pointerEvents)).toBe('none')
  const cobrar = (await page.getByTestId('boton-cobrar').boundingBox())!
  const punto = await page.evaluate(({ x, y }) => document.elementFromPoint(x, y)?.closest('[data-testid]')?.getAttribute('data-testid') ?? '', { x: cobrar.x + cobrar.width / 2, y: cobrar.y + cobrar.height / 2 })
  expect(punto).toBe('boton-cobrar')
  await page.keyboard.up('Alt')
})

// T-DIS-02 F4 ronda 1 (caja I-3): con un menú desplegado la lectura se ignora con tono de error, y una
// tecla de atajo cierra el menú sin consumirse (Alt+T sigue abriendo Consultar ventas).
test('menús: con un menú abierto el lector se ignora con error y un atajo lo cierra', async ({ page }) => {
  await contarTonosError(page)
  await prepararCaja(page)
  await asegurarCocaCola(page)
  const antes = await tonosError(page)
  await page.getByRole('button', { name: 'Caja y turno' }).click()
  await expect(page.getByTestId('menu-caja-y-cierres')).toBeVisible()
  await escanearConLector(page, EAN_COCA)
  await expect.poll(() => tonosError(page)).toBeGreaterThan(antes)
  await expect(page.getByTestId('ticket-item')).toHaveCount(0)
  await expect(page.getByTestId('menu-caja-y-cierres')).toHaveCount(0)

  await page.getByRole('button', { name: 'Caja y turno' }).click()
  await expect(page.getByTestId('menu-caja-y-cierres')).toBeVisible()
  await page.keyboard.press('Alt+t')
  await expect(page.getByRole('dialog')).toBeVisible()
  await expect(page.getByTestId('menu-caja-y-cierres')).toHaveCount(0)
  await page.keyboard.press('Escape')
})

// T-DIS-07 tanda 0, ADR 0076: Inter va incluida en el binario (solo el subset latin); nada sale de 127.0.0.1.
test('letra: Inter se sirve desde el binario y la caja la usa, sin pedidos externos', async ({ page }) => {
  const externos: string[] = []
  const fuentes: { url: string; estado: number; tipo: string }[] = []
  page.on('request', (r) => {
    if (!/^(http:\/\/127\.0\.0\.1|ws:\/\/127\.0\.0\.1|data:|blob:)/.test(r.url())) externos.push(r.url())
  })
  page.on('response', (r) => {
    if (r.url().endsWith('.woff2')) fuentes.push({ url: r.url(), estado: r.status(), tipo: r.headers()['content-type'] ?? '' })
  })
  await abrirEmparejada(page)
  await esperarLetra(page)
  expect(await page.evaluate(() => document.fonts.check('700 16px Inter'))).toBe(true)
  const familia = await page.evaluate(() => getComputedStyle(document.querySelector('.caja') ?? document.body).fontFamily)
  expect(familia.startsWith('Inter')).toBe(true)
  expect(fuentes.length).toBe(1)
  expect(fuentes[0].estado).toBe(200)
  expect(fuentes[0].url).toContain('inter-latin-wght-normal')
  expect(externos).toEqual([])
})
