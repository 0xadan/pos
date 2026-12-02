// RNF-03 (la caja sigue sin depender de la red), S5 / 10.1 (WebSocket con reconexión) y hueco 10 (indicador de conexión,
// texto aprobado en la parada 1). Plan T-PC1-08 (a), Playwright "conexion":
// con page.routeWebSocket se corta el WS → "Sin conexión con el sistema.
// Reintentando…"; al liberar, vuelve a "Conectado" sin recargar. T-PC1-08 (a).
import { expect, test, type WebSocketRoute } from '@playwright/test'
import { TXT_CONECTADO, TXT_SIN_CONEXION, abrirEmparejada } from './ayudas'

test('conexion: corte y reconexión', async ({ page }) => {
  let cortado = false
  const abiertas: WebSocketRoute[] = []
  await page.routeWebSocket(/\/ws$/, (ws) => {
    if (cortado) {
      void ws.close({ code: 1011, reason: 'corte de prueba' })
      return
    }
    ws.connectToServer() // reenvía todo al backend real (con la cookie)
    abiertas.push(ws)
  })

  let recargas = 0
  page.on('load', () => recargas++)
  await abrirEmparejada(page)
  const recargasAntes = recargas

  // Corte: el backend "desaparece".
  cortado = true
  for (const ws of abiertas.splice(0)) await ws.close({ code: 1011, reason: 'corte de prueba' })
  await expect(page.getByText(TXT_SIN_CONEXION)).toBeVisible()
  await expect(page.getByText(TXT_CONECTADO, { exact: true })).toHaveCount(0)

  // Se libera: reconecta solo (espera creciente: 0,5 s, 1 s, 2 s…), sin recargar.
  cortado = false
  await expect(page.getByText(TXT_CONECTADO, { exact: true })).toBeVisible({ timeout: 45_000 })
  await expect(page.getByText(TXT_SIN_CONEXION)).toHaveCount(0)
  expect(recargas).toBe(recargasAntes)
})
