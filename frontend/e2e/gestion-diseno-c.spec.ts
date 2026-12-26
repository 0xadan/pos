// T-DIS-06, carril C: Configuración como el lienzo (Configuracion) y los bocetos aprobados (LEEME-2: Config*,
// ModalDatosFiscales, ModalRubros, ModalConexionMP/Conectada). La tanda 0 dejó el marco y las ayudas compartidas en
// e2e/ayudas.ts (sección «T-DIS-06»): este carril solo las lee. Mismos campos, validaciones, secretos y PIN que antes.
// RF-07 (cuentas de cobro), RF-09 (datos fiscales), RF-47 (impresión), RF-54 (rubros), RN-21 (PIN), RNF-04 (token),
// RNF-10 (opciones de etapas futuras), ADR 0028 (controles de 44 px o más).
import { expect, test, type Page } from '@playwright/test'
import {
  ORIGEN,
  PIN_E2E,
  abrirEmparejada,
  cancelarPinGestion,
  confirmarPinGestion,
  irAConfiguracion,
  ventanaPin,
} from './ayudas'

test.describe.configure({ mode: 'serial' })

const H = { Origin: ORIGEN }
const CUIT = '20300000011'
let secuencia = Date.now()

async function crearCuenta(page: Page, nombre: string): Promise<number> {
  const r = await page.request.post('/api/cuentas-cobro', {
    headers: H,
    data: {
      cuit: CUIT, tipo: 'MANUAL', nombre, alias: null, cvu: null, terminal_id: null,
      admite_transferencia: false, admite_qr: true, admite_tarjeta: false, pin: PIN_E2E,
    },
  })
  expect(r.status(), await r.text()).toBe(201)
  return ((await r.json()) as { cuenta: { id: number } }).cuenta.id
}

async function borrarCuenta(page: Page, id: number): Promise<void> {
  await page.request.post(`/api/cuentas-cobro/${id}/mp/quitar`, { headers: H, data: { pin: PIN_E2E } })
  await page.request.post(`/api/cuentas-cobro/${id}/baja`, { headers: H, data: { pin: PIN_E2E } })
}

test.describe('gestión, carril C: Configuración', () => {
  test('cada sección con su h2, «Guardar · PIN» arriba a la derecha y el PIN lo pide al guardar (RN-21)', async ({ page }) => {
    await abrirEmparejada(page)
    await irAConfiguracion(page, 'comercio')
    // Lienzo 64be: Comercio, Impresora, Impresión y Balanza son una sola sección, «Local y equipos», con un solo «Guardar».
    const r = page.getByRole('region', { name: 'Local y equipos', exact: true })
    const guardar = r.getByRole('button', { name: 'Guardar · PIN' })
    const h1 = await page.getByRole('heading', { name: 'Configuración', level: 1 }).boundingBox()
    const g = await guardar.boundingBox()
    expect(Math.abs(g!.y + g!.height / 2 - (h1!.y + h1!.height / 2))).toBeLessThan(h1!.height) // en el encabezado

    await r.getByLabel('Teléfono').fill(`11 ${secuencia}`)
    await guardar.click()
    await expect(ventanaPin(page).getByTestId('ventana-pin-que')).toHaveText('los cambios')
    await cancelarPinGestion(page)
    await expect(r.getByRole('status').filter({ hasText: /guardad/i })).toHaveCount(0)
  })

  test('Local y equipos: letra y cajón en listas, ticket en opciones (RF-47)', async ({ page }) => {
    await abrirEmparejada(page)
    await irAConfiguracion(page, 'comercio')
    const imp = page.getByRole('region', { name: 'Local y equipos', exact: true })
    await expect(imp.getByTestId('chips-columnas').locator('option')).toHaveText([/48/, /42/])
    await expect(imp.getByTestId('chips-pin-cajon').locator('option')).toHaveText([/Conector 2/, /Conector 5/])
    const ticket = imp.getByTestId('chips-impresion-modo')
    await expect(ticket.getByRole('radio', { name: /Imprimir siempre/ })).toBeVisible()
    await expect(ticket.getByRole('radio', { name: /No imprimir/ })).toBeVisible()
    // Sin cambios, «Guardar» está inactivo y no pide el PIN.
    await expect(imp.getByRole('button', { name: 'Guardar · PIN' })).toBeDisabled()
    await expect(ventanaPin(page)).toHaveCount(0)
  })

  test('Balanza y Fiado: sin bloque «Solo lectura» (RNF-10, T-DIS-10)', async ({ page }) => {
    await abrirEmparejada(page)
    await irAConfiguracion(page, 'balanza') // la balanza vive en «Local y equipos»
    const op = page.getByTestId('seccion-configuracion')
    await expect(op.getByRole('heading', { name: 'Solo lectura · se cambian en su etapa' })).toHaveCount(0)
    await expect(op.getByTestId('flags-solo-lectura')).toHaveCount(0)
    await irAConfiguracion(page, 'fiado')
    await expect(page.getByTestId('flag-fiado_enabled').getByRole('switch')).toBeVisible()
  })

  test('Caja y teclas: tabla de acciones, la tecla como kbd y «Apretá la tecla nueva» al esperar (RF-27)', async ({ page }) => {
    await abrirEmparejada(page)
    await irAConfiguracion(page, 'caja-y-teclas')
    const at = page.getByRole('region', { name: 'Atajos', exact: true })
    await expect(at.getByRole('button', { name: 'Volver a las teclas de fábrica · PIN' })).toBeVisible()
    const renglon = at.getByTestId('atajo-retiro')
    await renglon.getByRole('button', { name: /^Cambiar la tecla de/ }).focus()
    await expect(at.getByTestId('atajo-esperando')).toContainText('Apretá la tecla nueva')
    await expect(renglon.getByTestId('atajo-tecla')).toHaveText('R')
  })

  test('Facturación y tope: lista de CUIT a la izquierda y ficha a la derecha; los topes en su ventana (RF-09, RF-11)', async ({ page }) => {
    await abrirEmparejada(page)
    // Con el certificado por vencer la ficha no ofrece «Probar la conexión» (lámina): se muestra vigente.
    await page.route('**/api/fiscal/cuits', async (r) => {
      if (r.request().method() !== 'GET') return r.continue()
      const res = await r.fetch()
      const j = (await res.json()) as { cuits: Array<{ cuit: string; certificado: { estado: string; dias_restantes: number } }> }
      for (const c of j.cuits) if (c.cuit === CUIT) Object.assign(c.certificado, { estado: 'VIGENTE', dias_restantes: 200 })
      await r.fulfill({ response: res, json: j })
    })
    await irAConfiguracion(page, 'facturacion')
    const cu = page.getByRole('region', { name: 'Facturación y tope', exact: true })
    await cu.getByTestId(`cuit-fila-${CUIT}`).click()
    await expect(cu.getByTestId('cuit-ficha').getByRole('button', { name: 'Probar la conexión' })).toBeVisible()
    await cu.getByTestId('cuit-agregar').click()
    const alta = page.getByRole('dialog', { name: 'Nuevo CUIT' })
    await expect(alta.getByLabel('CUIT', { exact: true })).toHaveAttribute('placeholder', 'Solo números')
    await page.keyboard.press('Escape')

    await cu.getByRole('button', { name: 'Cambiar los topes' }).click()
    await expect(page.getByRole('dialog', { name: 'Cambiar los topes' }).getByRole('button', { name: 'Guardar tope · PIN' })).toBeVisible()
  })

  test('ventana del certificado: ✕ «Cerrar», Esc cierra y el foco vuelve; la clave nunca se muestra (RF-09, RNF-04)', async ({ page }) => {
    await abrirEmparejada(page)
    await irAConfiguracion(page, 'facturacion')
    const region = page.getByRole('region', { name: 'Facturación y tope', exact: true })
    await region.getByTestId(`cuit-fila-${CUIT}`).click()
    const fila = region.getByTestId('cuit-ficha')

    const datos = fila.getByRole('button', { name: /^(Cargar el certificado.*|Renovar el certificado|Cambiar el certificado)$/ }).first()
    await datos.click()
    const df = page.getByRole('dialog', { name: /^Certificado nuevo de / })
    await expect(df.getByRole('button', { name: 'Cargar certificado · PIN' })).toBeVisible()
    await expect(df.getByText('Elegir archivo').first()).toBeVisible()
    await df.getByRole('button', { name: 'Otra forma: pegar el certificado' }).click()
    await expect(df.getByLabel('Clave privada (PEM)')).toHaveCount(0)
    await page.keyboard.press('Escape')
    await expect(df).toHaveCount(0)
    await expect(datos).toBeFocused()
    // RF-54: los rubros están en la ficha.
    await expect(fila.getByTestId('lista-rubros').getByRole('checkbox').first()).toBeVisible()
  })

  test('Cuentas de cobro: estado, «Probar la conexión» sin PIN y la ficha con todo (RF-07, RNF-04)', async ({ page }) => {
    await abrirEmparejada(page)
    const nombre = `Diseño C ${++secuencia}`
    const id = await crearCuenta(page, nombre)
    try {
      const r = await page.request.post(`/api/cuentas-cobro/${id}/mp`, { headers: H, data: { token: `TEST-usuario-${secuencia}-a`, pin: PIN_E2E } })
      expect(r.status(), await r.text()).toBe(200)
      await irAConfiguracion(page, 'cuentas-de-cobro')
      const cc = page.getByRole('region', { name: 'Cuentas de cobro', exact: true })
      await expect(cc.getByRole('button', { name: 'Cuenta nueva' })).toBeVisible()
      const fila = cc.getByRole('listitem').filter({ hasText: nombre })
      await expect(fila.getByTestId('insignia-cuenta')).toHaveText('Revisar') // QR sin caja elegida
      await expect(fila.getByTestId('detalle-cuenta')).toHaveText(`CUIT ${CUIT.slice(0, 2)}-${CUIT.slice(2, 10)}-${CUIT.slice(10)}`)
      await expect(fila).not.toContainText('TEST-')

      await fila.getByRole('button').click()
      const ficha = cc.getByTestId('cuenta-ficha')
      await ficha.getByRole('button', { name: 'Probar la conexión' }).click()
      await expect(cc.getByRole('status').filter({ hasText: `${nombre}: conexión verificada.` })).toBeVisible()
      await expect(ventanaPin(page)).toHaveCount(0)
      await expect(ficha.getByTestId('llave-ver-cobros')).toBeVisible()
      await expect(ficha.getByTestId('llave-facturar')).toBeVisible()
      await expect(ficha).not.toContainText('TEST-')

      await ficha.getByRole('button', { name: 'Dar de baja la cuenta · PIN' }).click()
      await cancelarPinGestion(page)
      await ficha.getByRole('button', { name: 'Dar de baja la cuenta · PIN' }).click()
      await confirmarPinGestion(page)
      await expect(fila.getByTestId('insignia-cuenta')).toHaveText('Dada de baja')

      await cc.getByRole('button', { name: 'Cuenta nueva' }).click()
      const alta = page.getByRole('dialog', { name: 'Nueva cuenta de cobro' })
      await alta.getByRole('button', { name: 'Volver', exact: true }).click()
      await expect(alta).toHaveCount(0)
    } finally {
      await borrarCuenta(page, id)
    }
  })

  test('las cuentas dadas de baja van al final, en gris, con «Reactivar» (RF-07)', async ({ page }) => {
    await abrirEmparejada(page)
    const nombre = `Diseño C baja ${++secuencia}`
    const id = await crearCuenta(page, nombre)
    try {
      await page.request.post(`/api/cuentas-cobro/${id}/baja`, { headers: H, data: { pin: PIN_E2E } })
      await irAConfiguracion(page, 'cuentas-de-cobro')
      const items = page.getByRole('region', { name: 'Cuentas de cobro', exact: true }).getByRole('listitem')
      const fila = items.filter({ hasText: nombre })
      await expect(fila.getByTestId('insignia-cuenta')).toHaveText('Dada de baja')
      await fila.getByRole('button').click()
      const ficha = page.getByTestId('cuenta-ficha')
      await expect(ficha.getByRole('button', { name: 'Reactivar · PIN' })).toBeVisible()
      await expect(ficha.getByRole('button', { name: 'Dar de baja la cuenta · PIN' })).toHaveCount(0)
      // Ninguna activa después de una dada de baja.
      const textos = await items.getByTestId('insignia-cuenta').allTextContents()
      const primeraBaja = textos.indexOf('Dada de baja')
      expect(textos.slice(primeraBaja).every((t) => t === 'Dada de baja')).toBe(true)
    } finally {
      await borrarCuenta(page, id)
    }
  })
})
