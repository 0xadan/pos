// T-DIS-06, carril C: Configuración como el lienzo (Configuracion) y los bocetos aprobados (LEEME-2: Config*,
// ModalDatosFiscales, ModalRubros, ModalConexionMP/Conectada). La tanda 0 dejó el marco y las ayudas compartidas en
// e2e/ayudas.ts (sección «T-DIS-06»): este carril solo las lee. Mismos campos, validaciones, secretos y PIN que antes.
// RF-07 (cuentas de cobro), RF-09 (datos fiscales), RF-47 (impresión), RF-54 (rubros), RN-21 (PIN), RNF-04 (token),
// RNF-10 (opciones de etapas futuras), ADR 0028 (controles de 44 px o más).
import { expect, test, type Locator, type Page } from '@playwright/test'
import {
  ORIGEN,
  PIN_E2E,
  abrirEmparejada,
  cancelarPinGestion,
  confirmarPinGestion,
  irAConfiguracion,
  irASeccionConfiguracion,
  ventanaPin,
} from './ayudas'

test.describe.configure({ mode: 'serial' })

const H = { Origin: ORIGEN }
const CUIT = '20300000011'
let secuencia = Date.now()

async function alto(l: Locator): Promise<number> {
  return (await l.boundingBox())!.height
}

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
    const r = page.getByRole('region', { name: 'Datos del comercio', exact: true })
    await expect(r.getByRole('heading', { name: 'Comercio', level: 2 })).toBeVisible()
    const guardar = r.getByRole('button', { name: 'Guardar · PIN' })
    const h2 = await r.getByRole('heading', { level: 2 }).boundingBox()
    const b = await guardar.boundingBox()
    expect(b!.y).toBeLessThan(h2!.y + h2!.height) // misma fila que el título
    expect(await alto(guardar)).toBeGreaterThanOrEqual(44)
    expect(await alto(r.getByLabel('Nombre de fantasía'))).toBeGreaterThanOrEqual(44)

    await r.getByLabel('Teléfono').fill(`11 ${secuencia}`)
    await guardar.click()
    await expect(ventanaPin(page).getByTestId('ventana-pin-que')).toHaveText('los cambios')
    await cancelarPinGestion(page)
    await expect(r.getByRole('status')).toHaveCount(0)
  })

  test('Impresora e Impresión: los valores fijos son chips de 44 px o más (RF-47)', async ({ page }) => {
    await abrirEmparejada(page)
    await irAConfiguracion(page, 'impresora')
    const imp = page.getByRole('region', { name: 'Impresora', exact: true })
    const columnas = imp.getByRole('radiogroup', { name: 'Columnas' })
    await expect(columnas.getByRole('radio')).toHaveText(['42', '48'])
    await expect(imp.getByRole('radiogroup', { name: 'Pin del cajón' }).getByRole('radio')).toHaveText(['2', '5'])
    for (const radio of await columnas.getByRole('radio').all()) expect(await alto(radio)).toBeGreaterThanOrEqual(44)
    await expect(imp.locator('select')).toHaveCount(0)

    await irASeccionConfiguracion(page, 'impresion')
    const ion = page.getByRole('region', { name: 'Impresión', exact: true })
    await expect(ion.getByRole('radiogroup', { name: 'Modo de impresión' }).getByRole('radio')).toHaveText(['Preguntar', 'Siempre', 'Nunca'])
    await expect(ion.getByRole('radiogroup', { name: 'Si pregunta, Enter hace' }).getByRole('radio')).toHaveText(['Imprimir', 'No imprimir'])
    // Sin cambios no pide el PIN.
    await ion.getByRole('button', { name: 'Guardar · PIN' }).click()
    await expect(ion.getByRole('status')).toContainText('No hay cambios para guardar.')
    await expect(ventanaPin(page)).toHaveCount(0)
  })

  test('Opciones: «Se pueden cambiar» y «Solo lectura» con Sí/No y su etapa (RNF-10)', async ({ page }) => {
    await abrirEmparejada(page)
    await irAConfiguracion(page, 'opciones')
    const op = page.getByRole('region', { name: 'Opciones', exact: true })
    await expect(op.getByRole('heading', { name: 'Se pueden cambiar' })).toBeVisible()
    await expect(op.getByRole('heading', { name: 'Solo lectura · se cambian en su etapa' })).toBeVisible()
    // stock_control_global pasó a editable al instante (T-PC6-04); su interruptor es pantalla diferida.
    const balanza = op.getByTestId('flag-balanza_serie_enabled')
    await expect(balanza).toContainText(/desde PC-\d/)
    await expect(balanza).toContainText(/Sí|No/)
    await expect(balanza.locator('input')).toHaveCount(0)
    expect(await alto(op.getByTestId('flag-fiado_enabled'))).toBeGreaterThanOrEqual(44)
  })

  test('Caja y teclas: tabla de 3 columnas, la tecla como kbd de 44 y «Apretá una tecla…» al esperar (RF-27)', async ({ page }) => {
    await abrirEmparejada(page)
    await irAConfiguracion(page, 'caja-y-teclas')
    const at = page.getByRole('region', { name: 'Atajos', exact: true })
    await expect(at.getByRole('heading', { name: 'Caja y teclas', level: 2 })).toBeVisible()
    await expect(at.getByRole('button', { name: 'Restaurar valores por defecto · PIN' })).toBeVisible()
    const campo = at.getByTestId('atajo-retiro').getByRole('textbox')
    expect(await alto(campo)).toBeGreaterThanOrEqual(44)
    await campo.focus()
    await expect(at.getByTestId('atajo-retiro')).toContainText('Apretá una tecla…')
    await expect(campo).toHaveValue('R')
  })

  test('Facturación y Tope anual: tarjetas por CUIT con su insignia y la tarjeta de alta debajo (RF-09, RF-11)', async ({ page }) => {
    await abrirEmparejada(page)
    await irAConfiguracion(page, 'facturacion')
    const cu = page.getByRole('region', { name: 'CUITs', exact: true })
    await expect(cu.getByRole('heading', { name: 'Facturación', level: 2 })).toBeVisible()
    const fila = cu.getByRole('listitem').filter({ hasText: CUIT })
    for (const nombre of ['Datos fiscales', 'Rubros habilitados', 'Editar']) {
      expect(await alto(fila.getByRole('button', { name: nombre }))).toBeGreaterThanOrEqual(44)
    }
    await expect(cu.getByRole('heading', { name: 'Nuevo CUIT' })).toBeVisible()
    await expect(cu.getByLabel('CUIT', { exact: true })).toHaveAttribute('placeholder', 'Solo números')

    await irASeccionConfiguracion(page, 'tope-anual')
    const tope = page.getByRole('region', { name: 'Tope anual', exact: true })
    await expect(tope.getByRole('heading', { name: 'Topes por categoría' })).toBeVisible()
    await expect(tope.getByRole('button', { name: 'Guardar tope · PIN' })).toBeVisible()
  })

  test('modales de Facturación: ✕ «Cerrar», Esc cierra y el foco vuelve; la clave nunca se muestra (RF-09, RF-54, RNF-04)', async ({ page }) => {
    await abrirEmparejada(page)
    await irAConfiguracion(page, 'facturacion')
    const fila = page.getByRole('region', { name: 'CUITs', exact: true }).getByRole('listitem').filter({ hasText: CUIT })

    const datos = fila.getByRole('button', { name: 'Datos fiscales' })
    await datos.click()
    const df = page.getByRole('dialog', { name: `Datos fiscales: ${CUIT}` })
    await expect(df.getByRole('button', { name: 'Guardar datos · PIN' })).toBeVisible()
    await expect(df.getByRole('button', { name: 'Cargar certificado · PIN' })).toBeVisible()
    await expect(df.getByText('Elegir .crt')).toBeVisible()
    await expect(df.getByLabel('Clave privada (PEM)')).toHaveValue('')
    expect(await alto(df.getByRole('button', { name: 'Cerrar' }))).toBeGreaterThanOrEqual(44)
    await page.keyboard.press('Escape')
    await expect(df).toHaveCount(0)
    await expect(datos).toBeFocused()

    const rubros = fila.getByRole('button', { name: 'Rubros habilitados' })
    await rubros.click()
    const mr = page.getByRole('dialog', { name: `Rubros habilitados: ${CUIT}` })
    await expect(mr.getByRole('button', { name: 'Guardar rubros · PIN' })).toBeVisible()
    await expect(mr.getByRole('button', { name: 'Cerrar' })).toBeVisible()
    // Relevamiento completo 98: sin rubros marcados, el aviso queda a la vista sobre el pie aunque la lista desborde.
    await expect(mr.getByRole('checkbox').first()).toBeVisible()
    for (const c of await mr.getByRole('checkbox', { checked: true }).all()) await c.uncheck()
    await expect(mr.getByText('Marcá al menos un rubro.')).toBeInViewport({ ratio: 1 })
    await mr.getByRole('button', { name: 'Cerrar' }).click()
    await expect(mr).toHaveCount(0)
    await expect(rubros).toBeFocused()
  })

  test('Cuentas de cobro como el lienzo: insignia, «Probar» sin PIN y «Editar» con todo lo de antes (RF-07, RNF-04)', async ({ page }) => {
    await abrirEmparejada(page)
    const nombre = `Diseño C ${++secuencia}`
    const id = await crearCuenta(page, nombre)
    try {
      const r = await page.request.post(`/api/cuentas-cobro/${id}/mp`, { headers: H, data: { token: `TEST-usuario-${secuencia}-a`, pin: PIN_E2E } })
      expect(r.status(), await r.text()).toBe(200)
      await irAConfiguracion(page, 'cuentas-de-cobro')
      const cc = page.getByRole('region', { name: 'Cuentas de cobro', exact: true })
      await expect(cc.getByRole('button', { name: '+ Conectar cuenta' })).toBeVisible()
      const fila = cc.getByRole('listitem').filter({ hasText: nombre })
      await expect(fila.getByTestId('insignia-cuenta')).toHaveText('✓ Conectada')
      await expect(fila.getByTestId('detalle-cuenta')).toHaveText(`CUIT ${CUIT} · QR sin caja elegida`)
      await expect(fila).not.toContainText('TEST-')

      const probar = fila.getByRole('button', { name: 'Probar' })
      expect(await alto(probar)).toBeGreaterThanOrEqual(44)
      await probar.click()
      await expect(cc.getByRole('status')).toContainText(`${nombre}: conexión verificada.`)
      await expect(ventanaPin(page)).toHaveCount(0)

      await fila.getByRole('button', { name: 'Editar' }).click()
      const ed = page.getByRole('dialog', { name: `Cuenta: ${nombre}` })
      for (const b of ['Guardar datos · PIN', 'Configurar…', 'Guardar cobros · PIN', 'Guardar facturación · PIN', 'Dar de baja · PIN']) {
        await expect(ed.getByRole('button', { name: b, exact: true })).toBeVisible()
      }
      await expect(ed.getByLabel('Ver cobros')).toBeVisible()
      await expect(ed.getByLabel('Facturar automáticamente')).toBeVisible()
      await expect(ed).not.toContainText('TEST-')
      await ed.getByRole('button', { name: 'Dar de baja · PIN' }).click()
      await expect(ventanaPin(page).getByTestId('ventana-pin-que')).toHaveText('los cambios')
      await cancelarPinGestion(page)
      // Al darla de baja el modal se cierra y el foco va a un control que existe (el «Editar» de esa cuenta).
      await ed.getByRole('button', { name: 'Dar de baja · PIN' }).click()
      await confirmarPinGestion(page)
      await expect(ed).toHaveCount(0)
      await expect(fila.getByTestId('insignia-cuenta')).toHaveText('Dada de baja')
      await expect(fila.getByRole('button', { name: 'Editar' })).toBeFocused()

      // Alta: un solo botón en el pie.
      await cc.getByRole('button', { name: '+ Conectar cuenta' }).click()
      const alta = page.getByRole('dialog', { name: 'Nueva cuenta de cobro' })
      await expect(alta.locator('footer').getByRole('button')).toHaveText(['Agregar · PIN'])
      await alta.getByRole('button', { name: 'Cerrar' }).click()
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
      await expect(fila.getByRole('button', { name: 'Reactivar' })).toBeVisible()
      // Sus datos se siguen pudiendo cambiar (como antes): «Editar» abre la cuenta con «Reactivar · PIN» y sin MP.
      const editar = fila.getByRole('button', { name: 'Editar' })
      await editar.click()
      const ed = page.getByRole('dialog', { name: `Cuenta: ${nombre}` })
      await expect(ed.getByRole('button', { name: 'Guardar datos · PIN' })).toBeVisible()
      await expect(ed.getByRole('button', { name: 'Reactivar · PIN' })).toBeVisible()
      await expect(ed.getByRole('button', { name: 'Dar de baja · PIN' })).toHaveCount(0)
      await page.keyboard.press('Escape')
      await expect(ed).toHaveCount(0)
      await expect(editar).toBeFocused()
      // Ninguna activa después de una dada de baja.
      const textos = await items.getByTestId('insignia-cuenta').allTextContents()
      const primeraBaja = textos.indexOf('Dada de baja')
      expect(textos.slice(primeraBaja).every((t) => t === 'Dada de baja')).toBe(true)
    } finally {
      await borrarCuenta(page, id)
    }
  })
})
