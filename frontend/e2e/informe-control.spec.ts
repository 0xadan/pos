// Informe de control (RF-76, HU-19 @PC-4 «Informe de aperturas de cajón y anulaciones», T-PC4-05; RN-15, RN-21).
// Fija, en Informes › Movimientos de caja: región "Informe de control"; período `control-periodo` (lista; «Otro rango» abre
// #control-desde / #control-hasta); [data-testid="control-tarjeta-<cajones|cancelados|descuentos>-cantidad"],
// "control-evento" (celdas [data-celda]: Cuándo, Qué pasó, Detalle, Importe, Quién, Autorizó), "control-usuario",
// "control-vacio", "control-error", "control-reintentar", "control-csv" («Descargar planilla», que pasa a
// «✓ Descargado»). Sin sonido de error salvo el lector (RN-15).
// Las specs comparten backend: los conteos se comparan contra la API, nunca contra absolutos.
import { readFileSync } from 'node:fs'
import { expect, test, type Page } from '@playwright/test'
import {
  ORIGEN,
  PIN_E2E,
  abrirEmparejada,
  asegurarTurnoAbierto,
  contarTonosError,
  elegirOtroRango,
  escanearConLector,
  esperarConectada,
  limpiarTicketSiExiste,
  tonosError,
} from './ayudas'

test.use({ locale: 'es-AR' })

interface EventoAPI {
  id: number
  fecha_hora: string
  tipo: string
  usuario: string
  autorizante: string
  motivo: string
}
interface InformeAPI {
  cajones: number
  anulaciones: number
  descuentos: number
  usuarios: { usuario: string }[]
  eventos: EventoAPI[]
}

const hoy = () => new Intl.DateTimeFormat('en-CA', { timeZone: 'America/Argentina/Buenos_Aires' }).format(new Date())
const MOTIVO = 'Seña cobrada de más T-PC4-05'

async function controlAPI(page: Page, desde: string, hasta: string): Promise<InformeAPI> {
  const r = await page.request.get(`${ORIGEN}/api/informes/control?desde=${desde}&hasta=${hasta}`)
  expect(r.status()).toBe(200)
  return (await r.json()) as InformeAPI
}

async function sembrar(page: Page): Promise<void> {
  for (let i = 0; i < 3; i++) {
    const r = await page.request.post(`${ORIGEN}/api/caja/cajon/abrir`, { headers: { Origin: ORIGEN }, data: { pin: PIN_E2E } })
    expect([200, 202]).toContain(r.status())
  }
  for (let i = 0; i < 2; i++) {
    const r = await page.request.post(`${ORIGEN}/api/caja/senas-envases/devolucion`, {
      headers: { Origin: ORIGEN },
      data: { tipo: 'SENA', monto_centavos: 100_000 + i, motivo: MOTIVO, pin: PIN_E2E, clave_solicitud: crypto.randomUUID() },
    })
    expect([200, 201]).toContain(r.status())
  }
}

async function abrirInforme(page: Page) {
  await page.goto('#/informes/control')
  const m = page.getByRole('region', { name: 'Informe de control' })
  await expect(m).toBeVisible()
  return m
}

test('informe de control: HU-19 RF-76 cajón sin venta y anulaciones de la semana, por usuario y CSV', async ({ page }) => {
  await contarTonosError(page)
  await abrirEmparejada(page)
  await asegurarTurnoAbierto(page)
  await limpiarTicketSiExiste(page)
  await sembrar(page)
  await page.reload()
  await esperarConectada(page)

  // Primero termina la carga del mes: si no, su respuesta se confunde con la de la semana.
  const pedidoInforme = () => page.waitForResponse((r) => r.url().includes('/api/informes/control?') && r.request().method() === 'GET' && r.status() === 200)
  const delMes = pedidoInforme()
  const m = await abrirInforme(page)
  await delMes
  const respuesta = pedidoInforme()
  await m.getByTestId('control-periodo').selectOption('semana')
  const url = new URL((await respuesta).url())
  const api = await controlAPI(page, url.searchParams.get('desde')!, url.searchParams.get('hasta')!)

  // Al menos lo sembrado, y la pantalla muestra lo mismo que la API.
  expect(api.cajones).toBeGreaterThanOrEqual(3)
  expect(api.anulaciones).toBeGreaterThanOrEqual(2)
  await expect(m.getByTestId('control-tarjeta-cajones-cantidad')).toHaveText(String(api.cajones))
  await expect(m.getByTestId('control-tarjeta-descuentos-cantidad')).toHaveText(String(api.descuentos))
  await expect(m.getByTestId('control-evento')).toHaveCount(api.eventos.length)

  // Del más nuevo al más viejo: cuándo, qué pasó, detalle, importe, quién y quién autorizó.
  const filas = m.getByTestId('control-evento')
  const mas = [...api.eventos].reverse()
  const hoyBA = new Intl.DateTimeFormat('en-CA', { timeZone: 'America/Argentina/Buenos_Aires' }).format(new Date())
  const primera = await filas.first().locator('[data-celda]').allInnerTexts()
  expect(primera[0]).toMatch(/^Hoy \d{2}:\d{2}$/)
  expect(primera[1].trim()).toBe(mas[0].tipo === 'ANULACION' ? 'Devolución' : mas[0].tipo === 'DESCUENTO' ? 'Descuento' : 'Cajón abierto sin venta')
  expect(primera[4]).not.toBe('')
  const celdas = await filas.evaluateAll((els) => els.map((e) => [...e.querySelectorAll('[data-celda]')].map((c) => (c as HTMLElement).innerText.trim())))
  for (const c of celdas) expect(c).toHaveLength(6)
  const cajon = celdas.find((c) => c[1] === 'Cajón abierto sin venta')!
  expect(cajon[3]).toBe('—')
  const anul = celdas.find((c) => c[1] === 'Devolución' && c[2].includes(MOTIVO))
  expect(anul, 'devolución con el motivo').toBeTruthy()
  // La API viene del más viejo al más nuevo; la pantalla la invierte (fecha y hora completas).
  expect(api.eventos.map((e) => e.fecha_hora)).toEqual([...api.eventos.map((e) => e.fecha_hora)].sort())
  expect(celdas.map((c) => c[0])).toEqual(mas.map((e) => `${e.fecha_hora.slice(0, 10) === hoyBA ? 'Hoy' : `${e.fecha_hora.slice(8, 10)}/${e.fecha_hora.slice(5, 7)}`} ${e.fecha_hora.slice(11, 16)}`))

  // Por usuario, al costado.
  await expect(m.getByTestId('control-usuario')).toHaveCount(api.usuarios.length)
  await expect(m.getByTestId('control-usuario').first()).toBeVisible()

  // CSV.
  const [descarga] = await Promise.all([page.waitForEvent('download'), m.getByTestId('control-csv').click()])
  expect(descarga.suggestedFilename()).toBe(`control-${url.searchParams.get('desde')}-a-${url.searchParams.get('hasta')}.csv`)
  const texto = readFileSync(await descarga.path(), 'utf8')
  expect(texto.startsWith('﻿')).toBe(true)
  const lineas = texto.slice(1).trimEnd().split('\r\n')
  expect(lineas[0]).toBe('Fecha;Tipo;Usuario;Autorizante;Motivo;Detalle;Venta;Importe')
  expect(lineas.length - 1).toBeGreaterThanOrEqual(api.eventos.length)
  await expect(m.getByTestId('control-csv')).toHaveText('✓ Descargado')

  // RN-15: el lector se ignora con tono de error; Esc cierra.
  const antes = await tonosError(page)
  await escanearConLector(page, '7798001022026')
  await expect.poll(() => tonosError(page)).toBeGreaterThan(antes)
  await expect(m.getByTestId('control-evento')).toHaveCount(api.eventos.length)
  await page.keyboard.press('Escape')
  await expect(m).toHaveCount(0)
})

test('informe de control: HU-19 período sin eventos y error con reintento', async ({ page }) => {
  await abrirEmparejada(page)
  await asegurarTurnoAbierto(page)
  await limpiarTicketSiExiste(page)

  const m = await abrirInforme(page)
  await elegirOtroRango(m, 'control', '2001-01-01', '2001-01-07')
  await expect(m.getByTestId('control-vacio')).toContainText('No hubo movimientos en este período.')
  await expect(m.getByTestId('control-tarjeta-cajones-cantidad')).toHaveText('0')
  await expect(m.getByTestId('control-csv')).toBeDisabled()

  // Error 500: panel con «Reintentar»; sin la ruta vuelve a cargar.
  await page.route('**/api/informes/control?*', (r) => r.fulfill({ status: 500, contentType: 'application/json', body: '{"error":{"codigo":"error_interno","mensaje":"Falló."}}' }))
  await m.getByTestId('control-periodo').selectOption('hoy')
  await expect(m.getByTestId('control-error')).toContainText('No se pudo cargar el informe.')
  await expect(m.getByTestId('control-csv')).toBeDisabled()
  await page.unroute('**/api/informes/control?*')
  // Enter sobre «Reintentar» pide una sola vez (la caja corta el click nativo y lo reparte a confirmar()).
  let pedidos = 0
  page.on('request', (r) => { if (/\/api\/informes\/control\?/.test(r.url())) pedidos++ })
  await m.getByTestId('control-reintentar').focus()
  await page.keyboard.press('Enter')
  await expect(m.getByTestId('control-error')).toHaveCount(0)
  await page.waitForTimeout(500)
  expect(pedidos).toBe(1)
  await expect(m.getByTestId('control-tarjeta-cajones-cantidad')).toHaveText(/^\d+$/)
  const api = await controlAPI(page, hoy(), hoy())
  await expect(m.getByTestId('control-evento')).toHaveCount(api.eventos.length)
})
