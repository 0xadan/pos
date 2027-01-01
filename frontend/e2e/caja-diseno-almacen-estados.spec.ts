// Estados de la caja con el diseño «desde cero» (C-Venta, C-Errores, C-Menus, C-Venta-con-Alt): pie de cobros,
// cabecera y estados. Reemplaza las medidas del estilo Almacén (T-DIS-07 tanda 3, ADR 0076).
// RF-80 RN-23 CP-51 RN-15 ADR-0028 @PC-2 HU-02 "Cobros recibidos sin venta" / "Cabecera y estados".
// El botón conserva `boton-cobros-recibidos` y `contador-cobros-recibidos`, dice «Cobros recibidos», va al pie de la
// columna de rápidos y se ilumina durante RESALTE_MS (15 s) al llegar un cobro. Sin aviso flotante.
import { expect, test, type Page, type WebSocketRoute } from '@playwright/test'
import {
  EAN_COCA,
  ORIGEN,
  PIN_E2E,
  TXT_BOTON_COBROS,
  TXT_SIN_CONEXION,
  abrirEmparejada,
  asegurarCocaCola,
  asegurarTurnoAbierto,
  contarTonosOk,
  escanearConLector,
  limpiarTicketSiExiste,
  sinRecordatorioTope,
  tonosOk,
} from './ayudas'

test.use({ actionTimeout: 15_000 })
test.beforeEach(({ page }) => sinRecordatorioTope(page))

const AZUL = 'rgb(19, 49, 92)'
const AZUL_CLARO = 'rgb(227, 236, 248)'
const BLANCO = 'rgb(255, 255, 255)'
const TINTA = 'rgb(20, 32, 46)'
const LINEA = 'rgb(211, 218, 227)'
const BORDE_CONTROL = 'rgb(135, 147, 163)'
const ROJO = 'rgb(179, 38, 30)'
const ERROR_FONDO = 'rgb(251, 237, 236)'
const ERROR_BORDE = 'rgb(228, 181, 177)'
const ERROR_CONTORNO = 'rgb(217, 161, 156)'
const TRANSPARENTE = 'rgba(0, 0, 0, 0)'
const con = (data: object) => ({ headers: { Origin: ORIGEN }, data })
const css = (loc: ReturnType<Page['locator']>, prop: string) => loc.evaluate((el, p) => getComputedStyle(el).getPropertyValue(p), prop)
const enCodigo = (page: Page) => page.evaluate(() => document.activeElement?.id ?? '')
const cabecera = (page: Page) => page.getByTestId('boton-teclas').locator('xpath=ancestor::header')

async function prepararCaja(page: Page): Promise<void> {
  await abrirEmparejada(page)
  await asegurarTurnoAbierto(page)
  await asegurarCocaCola(page)
  await limpiarTicketSiExiste(page)
  await page.reload()
  await expect(page.getByLabel('Código')).toBeFocused()
}

// D8, D11, RF-80, CP-51: iluminado al llegar un cobro (fondo azul claro, aro azul, «N nuevos», suena), sin aviso
// flotante, y a los 15 s reposo blanco con la píldora. Pie de la columna de rápidos, sin foco.
test('cobros recibidos: el pie se ilumina al llegar un cobro y vuelve a reposo con «N nuevos»', async ({ page }) => {
  test.setTimeout(90_000)
  await contarTonosOk(page)
  const uid = String(Date.now())
  const cuit = '20123456786'
  await abrirEmparejada(page)
  await asegurarTurnoAbierto(page)
  await asegurarCocaCola(page)
  await limpiarTicketSiExiste(page)
  const lista = (await (await page.request.get('/api/cuits?incluir_bajas=1')).json()) as { cuits: Array<{ cuit: string; activo: boolean }> }
  const existente = lista.cuits.find((c) => c.cuit === cuit)
  if (!existente) await page.request.post('/api/cuits', con({ cuit, razon_social: 'Almacén Don José', pin: PIN_E2E }))
  else if (!existente.activo) await page.request.post(`/api/cuits/${cuit}/reactivar`, con({ pin: PIN_E2E }))
  const alta = await page.request.post(
    '/api/cuentas-cobro',
    con({ cuit, tipo: 'MANUAL', nombre: `MP Almacén ${uid}`, alias: null, cvu: null, terminal_id: null, admite_transferencia: true, admite_qr: false, admite_tarjeta: false, pin: PIN_E2E }),
  )
  expect(alta.status(), await alta.text()).toBe(201)
  const id = ((await alta.json()) as { cuenta: { id: number } }).cuenta.id
  try {
    expect((await page.request.post(`/api/cuentas-cobro/${id}/mp`, con({ token: `TEST-usuario-${uid}-inicial`, pin: PIN_E2E }))).status()).toBe(200)
    const cfg = await page.request.put(`/api/cuentas-cobro/${id}/cobros`, con({ ver_cobros: true, sonido_cobros: true, pin: PIN_E2E }))
    expect(cfg.status(), await cfg.text()).toBeLessThan(300)
    await page.reload()
    await expect(page.getByLabel('Código')).toBeFocused()

    const boton = page.getByTestId('boton-cobros-recibidos')
    await expect(boton).toBeVisible()
    await expect(boton).toContainText(TXT_BOTON_COBROS)
    await expect(boton).not.toContainText('sin venta')

    // Posición: al pie de la columna de rápidos, a la derecha del ticket.
    const b = (await boton.boundingBox())!
    const panel = (await page.getByTestId('panel-lateral').boundingBox())!
    const ticket = (await page.getByTestId('ticket-lista').boundingBox())!
    expect(b.y).toBeGreaterThanOrEqual(panel.y + panel.height - 1)
    expect(b.x).toBeGreaterThanOrEqual(ticket.x + ticket.width)
    // RN-15: sin foco propio.
    await expect(boton).toHaveAttribute('tabindex', '-1')

    // Reposo sin pendientes: blanco con la línea de arriba y sin píldora.
    expect(await css(boton, 'background-color')).toBe(BLANCO)
    expect(await css(boton, 'border-top-color')).toBe(LINEA)
    await expect(page.getByTestId('contador-cobros-recibidos')).toHaveCount(0)

    // Llega un cobro por el WebSocket: se ilumina (D11) y suena (cuenta con sonido).
    const sonidosAntes = await tonosOk(page)
    expect((await page.request.post(`/api/cuentas-cobro/${id}/mp`, con({ token: `TEST-usuario-${uid}-recibidos-1`, pin: PIN_E2E }))).status()).toBe(200)
    expect((await page.request.post('/api/cobros-recibidos/actualizar', con({}))).status()).toBe(200)
    const pildora = page.getByTestId('contador-cobros-recibidos')
    await expect(pildora).toHaveText('3 nuevos')
    await expect.poll(() => css(boton, 'background-color')).toBe(AZUL_CLARO)
    expect(await css(boton, 'box-shadow')).toContain(AZUL)
    expect(await css(boton, 'color')).toBe(AZUL)
    expect(await css(pildora, 'background-color')).toBe(AZUL)
    expect(await css(pildora, 'color')).toBe(BLANCO)
    await expect.poll(() => tonosOk(page)).toBeGreaterThan(sonidosAntes)
    // Sin aviso flotante arriba (ADR 0076.4): ni en la banda ni en un aviso posicionado.
    await expect(page.getByTestId('banda-avisos')).toHaveCount(0)
    await expect(page.locator('[role="alert"], [role="status"]').filter({ hasText: /cobro|pago/i })).toHaveCount(0)
    expect(await enCodigo(page)).toBe('campo-codigo')

    // Pasados los 15 s de RESALTE_MS: reposo blanco, la píldora queda.
    await expect(async () => {
      expect(await css(boton, 'background-color')).toBe(BLANCO)
    }).toPass({ timeout: 25_000 })
    expect(await css(boton, 'box-shadow')).toBe('none')
    expect(await css(boton, 'color')).toBe(TINTA)
    await expect(pildora).toHaveText('3 nuevos')
    expect(await css(pildora, 'background-color')).toBe(AZUL)

    // Abre la columna «Cobros recibidos» (no es un modal: el foco sigue en Código) y Esc la cierra.
    await boton.click()
    const columna = page.getByTestId('ventana-cobros-recibidos')
    await expect(columna).toBeVisible()
    await expect.poll(() => enCodigo(page)).toBe('campo-codigo')
    await page.keyboard.press('Escape')
    await expect(columna).toHaveCount(0)
    expect(await enCodigo(page)).toBe('campo-codigo')
  } finally {
    await page.request.post(`/api/cuentas-cobro/${id}/mp/quitar`, con({ pin: PIN_E2E }))
    await page.request.post(`/api/cuentas-cobro/${id}/baja`, con({ pin: PIN_E2E }))
  }
})

// C-Venta: cabecera blanca de 52 px, chip de modo azul claro con ícono, «Teclas» sin borde y menús con borde.
test('cabecera: blanca, chip de modo azul claro, «Teclas» y «Caja y turno» de 32 px', async ({ page }) => {
  await prepararCaja(page)
  const h = cabecera(page)
  expect(await css(h, 'background-color')).toBe(BLANCO)
  expect(await css(h, 'color')).toBe(TINTA)
  expect(Math.round((await h.boundingBox())!.height)).toBe(52)

  const modo = page.getByTestId('indicador-modo')
  await expect(modo).toHaveText('Modo Escaneo')
  const chip = modo.locator('> *').first()
  expect(await css(chip, 'background-color')).toBe(AZUL_CLARO)
  expect(await css(chip, 'color')).toBe(AZUL)
  await expect(modo.locator('svg')).toHaveCount(1)

  const teclas = page.getByTestId('boton-teclas')
  expect(Math.round((await teclas.boundingBox())!.height)).toBe(32)
  await expect(teclas).toContainText('Teclas')
  expect(await css(teclas, 'border-top-color')).toBe(TRANSPARENTE)
  expect(await css(teclas, 'color')).toBe(AZUL)

  const menu = page.getByRole('button', { name: 'Caja y turno' })
  expect(Math.round((await menu.boundingBox())!.height)).toBe(32)
  expect(await css(menu, 'background-color')).toBe(BLANCO)
  expect(await css(menu, 'border-top-color')).toBe(BORDE_CONTROL)
  expect(await css(menu, 'color')).toBe(TINTA)

  // Búsqueda: el chip cambia el texto y el campo de búsqueda queda sobre el de código con borde azul de 2 px.
  await page.getByTestId('boton-buscar-nombre').click()
  await expect(modo).toHaveText('Modo Búsqueda')
  const campo = page.getByTestId('campo-busqueda-caja')
  expect(await css(campo, 'background-color')).toBe(BLANCO)
  expect(await css(campo, 'border-top-color')).toBe(AZUL)
  expect(await css(campo, 'border-top-width')).toBe('2px')
  await page.keyboard.press('Escape')
  await expect(modo).toHaveText('Modo Escaneo')
})

// C-Errores: aviso rojo al pie del ticket con su botón de 30 px; el campo Código con borde rojo.
test('error de código: aviso del lienzo (fondo, borde, alto y botón)', async ({ page }) => {
  await prepararCaja(page)
  await escanearConLector(page, EAN_COCA)
  await escanearConLector(page, '7790000000001')
  const aviso = page.getByTestId('banda-avisos').getByTestId('aviso-codigo-inexistente')
  await expect(aviso).toBeVisible()
  expect(await css(aviso, 'background-color')).toBe(ERROR_FONDO)
  expect(await css(aviso, 'border-top-color')).toBe(ERROR_BORDE)
  expect(await css(aviso, 'color')).toBe(TINTA)
  expect(Math.round((await aviso.boundingBox())!.height)).toBe(48)
  expect(Math.round((await aviso.getByRole('button', { name: 'Crear producto' }).boundingBox())!.height)).toBe(30)
  const campo = page.getByTestId('campo-codigo-caja')
  await expect(campo).toHaveAttribute('data-error', 'true')
  expect(await css(campo, 'border-top-color')).toBe(ERROR_CONTORNO)
  expect(await enCodigo(page)).toBe('campo-codigo')
})

// Sin conexión con el sistema: pastilla roja clara de 28 px en la cabecera; la caja sigue con el ticket.
test('sin conexión: pastilla roja en la cabecera y el ticket sigue', async ({ page }) => {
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
  await escanearConLector(page, EAN_COCA)
  cortado = true
  for (const ws of abiertas.splice(0)) await ws.close({ code: 1011, reason: 'corte de prueba' })
  const estado = page.getByTestId('indicador-conexion')
  await expect(estado).toContainText(TXT_SIN_CONEXION)
  expect(await css(estado, 'background-color')).toBe(ERROR_FONDO)
  expect(await css(estado, 'color')).toBe(ROJO)
  expect(Math.round((await estado.boundingBox())!.height)).toBe(28)
  const e = (await estado.boundingBox())!
  const h = (await cabecera(page).boundingBox())!
  expect(e.y).toBeGreaterThanOrEqual(h.y)
  expect(e.y + e.height).toBeLessThanOrEqual(h.y + h.height)
  await expect(page.getByTestId('ticket-item')).toHaveCount(1)
  cortado = false
  await expect(page.getByText(TXT_SIN_CONEXION)).toHaveCount(0, { timeout: 45_000 })
  await limpiarTicketSiExiste(page)
})

// C-Menus: menú blanco con borde, filas de 34 px y Cancelar el ticket en rojo.
test('menú Más: tarjeta del lienzo con filas de 34 px y «Cancelar el ticket» en rojo', async ({ page }) => {
  await prepararCaja(page)
  await escanearConLector(page, EAN_COCA)
  await page.getByTestId('boton-mas').click()
  const mas = page.getByTestId('menu-mas')
  await expect(mas).toBeVisible()
  expect(await css(mas, 'background-color')).toBe(BLANCO)
  expect(await css(mas, 'border-top-left-radius')).toBe('6px')
  for (const f of await mas.getByRole('menuitem').all()) expect(Math.round((await f.boundingBox())!.height)).toBe(34)
  expect(await css(mas.getByTestId('menu-item-cancelar-ticket'), 'color')).toBe(ROJO)
  await page.keyboard.press('Escape')
  expect(await enCodigo(page)).toBe('campo-codigo')
  await limpiarTicketSiExiste(page)
})

// C-Venta-con-Alt: la tarjeta de teclas va en el lugar de los avisos, blanca con borde; «Teclas» muestra su tecla.
test('panel Teclas: tarjeta blanca con borde, sobre la barra, y «Teclas» con su tecla', async ({ page }) => {
  await prepararCaja(page)
  await page.keyboard.down('Alt')
  const panel = page.getByTestId('teclas-visibles')
  await expect(panel).toBeVisible()
  expect(await css(panel, 'background-color')).toBe(BLANCO)
  expect(await css(panel, 'color')).toBe(TINTA)
  expect(await css(panel, 'border-top-color')).toBe(TINTA)
  expect(await css(panel, 'border-top-left-radius')).toBe('6px')
  const p = (await panel.boundingBox())!
  const barra = (await page.getByTestId('boton-mas').boundingBox())!
  expect(p.y + p.height).toBeLessThanOrEqual(barra.y)
  await expect(page.getByTestId('boton-teclas')).toContainText('H')
  await page.keyboard.up('Alt')
  await expect(panel).toHaveCount(0)
})
