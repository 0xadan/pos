// T-DIS-07 tanda 3 (estilo Almacén, ADR 0076): pie de cobros, cabecera y estados de la caja.
// Dibujos Main/CajaVacia (pie), CajaBusqueda, CajaError, CajaSinRed, CajaMas, CajaTeclas.
// RF-80 RN-23 CP-51 RN-15 ADR-0028 @PC-2 HU-02 "Cobros recibidos sin venta" / "Cabecera y estados".
// Contrato (02-plan.md, D8 y D11): el botón conserva `boton-cobros-recibidos` y `contador-cobros-recibidos`, dice
// «Pagos que no pasaron por la caja», va al pie de la columna de productos a ancho completo y se ilumina durante
// RESALTE_MS (15 s) al llegar un cobro; después vuelve a reposo con la píldora «N nuevos». Sin aviso flotante.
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
  tonosOk,
} from './ayudas'

test.use({ actionTimeout: 15_000 })

const MARCA = 'rgb(18, 63, 51)'
const BLANCO = 'rgb(255, 255, 255)'
const FOCO = 'rgb(31, 79, 163)'
const INFO_FONDO = 'rgb(228, 236, 250)'
const INFO_TEXTO = 'rgb(23, 60, 125)'
const BORDE = 'rgb(220, 211, 193)'
const ROJO = 'rgb(164, 35, 28)'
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

// D8, D11, RF-80, CP-51: iluminado al llegar un cobro (borde foco, fondo info, «N nuevos», suena), sin aviso flotante,
// y a los 15 s reposo blanco con la píldora. Pie a ancho completo bajo el panel de productos, ≥ 44 px, sin foco.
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

    // Posición: al pie de la columna de productos, a ancho completo (como el campo Código), sin tocar el ticket.
    const b = (await boton.boundingBox())!
    const campo = (await page.getByTestId('campo-codigo-caja').boundingBox())!
    const panel = (await page.getByTestId('panel-lateral').boundingBox())!
    const ticket = (await page.getByTestId('ticket-lista').boundingBox())!
    expect(b.y).toBeGreaterThanOrEqual(panel.y + panel.height - 1)
    // Ancho completo de la columna de productos (la fila del campo es campo + «Buscar»; el panel ocupa todo el ancho).
    expect(Math.abs(b.width - panel.width)).toBeLessThan(2)
    expect(b.width).toBeGreaterThan(campo.width)
    expect(b.x + b.width).toBeLessThanOrEqual(ticket.x)
    expect(b.height).toBeGreaterThanOrEqual(44)
    // RN-15: sin foco propio.
    await expect(boton).toHaveAttribute('tabindex', '-1')

    // Reposo sin pendientes: blanco con borde claro y sin píldora.
    expect(await css(boton, 'background-color')).toBe(BLANCO)
    expect(await css(boton, 'border-top-color')).toBe(BORDE)
    await expect(page.getByTestId('contador-cobros-recibidos')).toHaveCount(0)

    // Llega un cobro por el WebSocket: se ilumina (D11) y suena (cuenta con sonido).
    const sonidosAntes = await tonosOk(page)
    expect((await page.request.post(`/api/cuentas-cobro/${id}/mp`, con({ token: `TEST-usuario-${uid}-recibidos-1`, pin: PIN_E2E }))).status()).toBe(200)
    expect((await page.request.post('/api/cobros-recibidos/actualizar', con({}))).status()).toBe(200)
    const pildora = page.getByTestId('contador-cobros-recibidos')
    await expect(pildora).toHaveText('3 nuevos')
    expect(await css(boton, 'background-color')).toBe(INFO_FONDO)
    expect(await css(boton, 'border-top-color')).toBe(FOCO)
    expect(await css(boton, 'border-top-width')).toBe('2px')
    expect(await css(boton, 'color')).toBe(INFO_TEXTO)
    expect(await css(pildora, 'background-color')).toBe(FOCO)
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
    expect(await css(boton, 'border-top-color')).toBe(BORDE)
    expect(await css(boton, 'border-top-width')).toBe('1px')
    await expect(pildora).toHaveText('3 nuevos')
    expect(await css(pildora, 'background-color')).toBe(INFO_FONDO)

    // Abre la ventana «Cobros recibidos» (el nombre de la ventana no cambia, D8) y Esc devuelve el foco a Código.
    await boton.click()
    await expect(page.getByRole('dialog', { name: 'Cobros recibidos' })).toBeVisible()
    await page.keyboard.press('Escape')
    expect(await enCodigo(page)).toBe('campo-codigo')
  } finally {
    await page.request.post(`/api/cuentas-cobro/${id}/mp/quitar`, con({ pin: PIN_E2E }))
    await page.request.post(`/api/cuentas-cobro/${id}/baja`, con({ pin: PIN_E2E }))
  }
})

// Dibujos de la cabecera: 3,75 em en `marca`, texto blanco, chip de modo blanco con ícono, «Teclas» solo ícono
// 2,75 em con borde blanco al 32 %, menús transparentes con borde claro.
test('cabecera: marca, chip de modo blanco, Teclas solo ícono y menús transparentes (≥ 44 px)', async ({ page }) => {
  await prepararCaja(page)
  const h = cabecera(page)
  expect(await css(h, 'background-color')).toBe(MARCA)
  expect(await css(h, 'color')).toBe(BLANCO)
  expect(Math.round((await h.boundingBox())!.height)).toBe(60)

  const modo = page.getByTestId('indicador-modo')
  await expect(modo).toHaveText('ESCANEO')
  expect(await css(modo, 'background-color')).toBe(BLANCO)
  expect(await css(modo, 'color')).toBe(MARCA)
  await expect(modo.locator('svg')).toHaveCount(1)

  const teclas = page.getByTestId('boton-teclas')
  const t = (await teclas.boundingBox())!
  expect(t.width).toBeGreaterThanOrEqual(44)
  expect(Math.abs(t.width - t.height)).toBeLessThan(1)
  expect((await teclas.innerText()).trim()).toBe('')
  expect(await css(teclas, 'border-top-color')).toBe('rgba(255, 255, 255, 0.32)')
  expect(await css(teclas, 'color')).toBe(BLANCO)

  const menu = page.getByRole('button', { name: 'Caja y cierres' })
  expect((await menu.boundingBox())!.height).toBeGreaterThanOrEqual(44)
  expect(await css(menu, 'background-color')).toBe('rgba(0, 0, 0, 0)')
  expect(await css(menu, 'border-top-color')).toBe('rgba(255, 255, 255, 0.32)')
  expect(await css(menu, 'color')).toBe(BLANCO)

  // Búsqueda: el chip pasa a ámbar lleno, el campo a crema con borde ámbar de 2,5 px y halo.
  await page.getByTestId('boton-buscar-nombre').click()
  await expect(modo).toHaveText('BÚSQUEDA')
  expect(await css(modo, 'background-color')).toBe('rgb(178, 106, 0)')
  expect(await css(modo, 'color')).toBe(BLANCO)
  const campo = page.getByTestId('campo-busqueda-caja')
  expect(await css(campo, 'background-color')).toBe('rgb(255, 248, 236)')
  // 2,5 px del lienzo: Chromium ajusta el borde calculado al píxel de pantalla (2 px a 1×).
  expect(await css(campo, 'border-top-width')).toBe('2px')
  expect(await css(campo, 'box-shadow')).toContain('rgb(245, 217, 168)')
  await page.keyboard.press('Escape')
  await expect(modo).toHaveText('ESCANEO')
})

// CajaError: banda rojo claro de 3,25 em más el borde (54 px, como el dibujo) con borde y texto rojos; sus botones ≥ 44 px; el campo Código con halo rojo.
test('error de código: banda del lienzo (fondo, borde, alto y botones ≥ 44 px)', async ({ page }) => {
  await prepararCaja(page)
  await escanearConLector(page, EAN_COCA)
  await escanearConLector(page, '7790000000001')
  const aviso = page.getByTestId('banda-avisos').getByTestId('aviso-codigo-inexistente')
  await expect(aviso).toBeVisible()
  expect(await css(aviso, 'background-color')).toBe('rgb(251, 231, 229)')
  expect(await css(aviso, 'border-top-color')).toBe('rgb(227, 163, 158)')
  expect(await css(aviso, 'color')).toBe('rgb(126, 26, 21)')
  expect(Math.round((await aviso.boundingBox())!.height)).toBe(54)
  for (const b of await aviso.getByRole('button').all()) expect((await b.boundingBox())!.height).toBeGreaterThanOrEqual(44)
  const campo = page.getByTestId('campo-codigo-caja')
  await expect(campo).toHaveAttribute('data-error', 'true')
  expect(await css(campo, 'border-top-color')).toBe(ROJO)
  expect(await css(campo, 'box-shadow')).toContain('rgb(242, 201, 197)')
  expect(await enCodigo(page)).toBe('campo-codigo')
})

// CajaSinRed: «Sin conexión» en rojo lleno (≥ 44 px) sobre la cabecera; la caja sigue con el ticket.
test('sin conexión: cartel rojo lleno en la cabecera, ≥ 44 px, y el ticket sigue', async ({ page }) => {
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
  expect(await css(estado, 'background-color')).toBe(ROJO)
  expect(await css(estado, 'color')).toBe(BLANCO)
  expect((await estado.boundingBox())!.height).toBeGreaterThanOrEqual(44)
  const e = (await estado.boundingBox())!
  const h = (await cabecera(page).boundingBox())!
  expect(e.y).toBeGreaterThanOrEqual(h.y)
  expect(e.y + e.height).toBeLessThanOrEqual(h.y + h.height)
  await expect(page.getByTestId('ticket-item')).toHaveCount(1)
  cortado = false
  await expect(page.getByText(TXT_SIN_CONEXION)).toHaveCount(0, { timeout: 45_000 })
  await limpiarTicketSiExiste(page)
})

// CajaMas: menú blanco de radio 14 con filas ≥ 56 px (ADR 0028), «pide PIN» y Cancelar ticket en rojo.
test('menú Más: tarjeta del lienzo con filas ≥ 56 px y teclas a la derecha', async ({ page }) => {
  await prepararCaja(page)
  await escanearConLector(page, EAN_COCA)
  await page.getByTestId('boton-mas').click()
  const mas = page.getByTestId('menu-mas')
  await expect(mas).toBeVisible()
  expect(await css(mas, 'background-color')).toBe(BLANCO)
  expect(await css(mas, 'border-top-left-radius')).toBe('14px')
  for (const f of await mas.getByRole('menuitem').all()) expect((await f.boundingBox())!.height).toBeGreaterThanOrEqual(56)
  await expect(mas.getByTestId('menu-item-descuento')).toContainText('pide PIN')
  expect(await css(mas.getByTestId('menu-item-cancelar-ticket'), 'color')).toBe(ROJO)
  await page.keyboard.press('Escape')
  expect(await enCodigo(page)).toBe('campo-codigo')
  await limpiarTicketSiExiste(page)
})

// CajaTeclas: el panel va en `marca` con texto blanco y radio 14; el botón Teclas se pinta amarillo con Alt.
test('panel Teclas: fondo marca, texto blanco, radio 14 y sin atrapar toques', async ({ page }) => {
  await prepararCaja(page)
  await page.keyboard.down('Alt')
  const panel = page.getByTestId('teclas-visibles')
  await expect(panel).toBeVisible()
  expect(await css(panel, 'background-color')).toBe(MARCA)
  expect(await css(panel, 'color')).toBe(BLANCO)
  expect(await css(panel, 'border-top-left-radius')).toBe('14px')
  expect(await css(panel, 'pointer-events')).toBe('none')
  expect(await css(page.getByTestId('boton-teclas'), 'background-color')).toBe('rgb(255, 226, 122)')
  await page.keyboard.up('Alt')
  await expect(panel).toHaveCount(0)
})
