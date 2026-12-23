// T-DIS-04, carril B — dinero y PIN (Ajuste, Movimiento, Proveedor, Fondo fijo, Abrir cajón, Seña/Envase): los modales como el lienzo
// (docs/tareas/T-DIS-04/01-relevamiento.md §§7–10, 19, 20.3 y 20.4). Archivo del carril B: solo lo edita ese carril. Textos y ayudantes
// en e2e/ayudas.ts (solo lectura para los carriles; si falta algo, lo agrega el integrador).
// RF-20, RF-27, RF-50, RF-69, RN-08, RN-15, RN-21, RN-22.
import { expect, test, type Page } from '@playwright/test'
import {
  ALCANCES_AJUSTE,
  BOTON_APLICAR_DESCUENTO,
  BOTON_APLICAR_RECARGO,
  BOTON_CAMBIAR,
  BOTON_NUEVO_PROVEEDOR,
  EAN_COCA,
  LABEL_CUANTO,
  LABEL_FACTURA_PROVEEDOR,
  LABEL_IMPORTE,
  MOTIVOS_INGRESO,
  MOTIVOS_RETIRO,
  NOMBRE_CERRAR_MODAL,
  NOMBRE_PAGAR,
  NOMBRE_RETIRAR,
  ORIGEN,
  PESTANAS_AJUSTE,
  PESTANAS_MOVIMIENTO,
  LINEA_PIN_CAJON,
  TITULO_AJUSTE,
  TITULO_MOVIMIENTO,
  TITULO_PAGO_PROVEEDOR,
  TXT_SE_ABRE_EL_CAJON,
  abrirEmparejada,
  asegurarCocaCola,
  asegurarTurnoAbierto,
  escanearConLector,
  limpiarTicketSiExiste,
  ventanaPin,
} from './ayudas'

test.describe.configure({ mode: 'serial' })

const RUTA_MOVIMIENTOS = '/api/caja/movimientos'

async function cajaLista(page: Page): Promise<void> {
  await abrirEmparejada(page)
  await asegurarTurnoAbierto(page)
  await limpiarTicketSiExiste(page)
  await page.reload()
  await expect(page.getByLabel('Código')).toBeFocused()
}

async function tecla(page: Page, t: string): Promise<void> {
  await page.waitForTimeout(200)
  await page.keyboard.press(t)
}

/** Cuerpos de los POST a una ruta (sin mandar nada: solo escucha). */
function capturar(page: Page, ruta: string): Array<Record<string, unknown>> {
  const cuerpos: Array<Record<string, unknown>> = []
  page.on('request', (r) => {
    if (r.method() === 'POST' && new URL(r.url()).pathname === ruta) cuerpos.push(r.postDataJSON() as Record<string, unknown>)
  })
  return cuerpos
}

// RF-27, RN-08, RN-21: E y D abren el mismo modal en su pestaña; la pestaña cambia si se pide PIN; «Nuevo total»
// sale de la previa del backend; el recargo no abre la ventanita.
test('ajuste: pestañas, previa del backend y PIN solo en el descuento', async ({ page }) => {
  await cajaLista(page)
  await asegurarCocaCola(page)
  await escanearConLector(page, EAN_COCA)
  await expect(page.getByTestId('ticket-item')).toHaveCount(1)
  const total = (await page.getByTestId('ticket-total').textContent())!.trim()
  const previas = capturar(page, '/api/caja/ticket/ajustes/previa')

  await tecla(page, 'd')
  const m = page.getByRole('dialog', { name: TITULO_AJUSTE })
  await expect(m).toBeVisible()
  await expect(m.getByRole('tab')).toHaveText([...PESTANAS_AJUSTE])
  await expect(m.getByRole('tab', { name: 'Descuento' })).toHaveAttribute('aria-selected', 'true')
  await expect(m.getByLabel(LABEL_CUANTO)).toBeFocused()
  await expect(m.getByRole('radio', { name: 'Porcentaje' })).toHaveAttribute('aria-checked', 'true')
  // Con una línea elegida aparece el alcance (desvío declarado).
  await expect(m.getByRole('radio', { name: ALCANCES_AJUSTE[0] })).toHaveAttribute('aria-checked', 'true')
  await expect(m.getByTestId('ajuste-nuevo-total')).toHaveText(`Nuevo total ${total}`)

  // Teclado en pantalla: escribe en «Cuánto» sin sacarle el foco.
  await m.getByTestId('teclado-numerico').locator('[data-tecla="1"]').click()
  await m.getByTestId('teclado-numerico').locator('[data-tecla="0"]').click()
  await expect(m.getByLabel(LABEL_CUANTO)).toHaveValue('10 %')
  await expect(m.getByLabel(LABEL_CUANTO)).toBeFocused()
  await expect(m.getByTestId('ajuste-previa-cuenta')).toContainText(' − ')
  await expect.poll(() => previas.at(-1)).toEqual({ tipo: 'DESCUENTO', alcance: 'TOTAL', modo: 'PORCENTAJE', valor: 1000 })

  // Recargo: sin nota de PIN, otro botón, la previa suma.
  await m.getByRole('tab', { name: 'Recargo' }).click()
  await expect(m.getByText('El descuento pide el PIN del Dueño.')).toHaveCount(0)
  await expect(m.getByTestId('ajuste-previa-cuenta')).toContainText(' + ')
  await expect(m.getByRole('button', { name: BOTON_APLICAR_RECARGO, exact: true })).toBeVisible()

  // Descuento: «Aplicar descuento» abre la ventanita; ✕ la cierra y el modal sigue.
  await m.getByRole('tab', { name: 'Descuento' }).click()
  await m.getByRole('button', { name: BOTON_APLICAR_DESCUENTO, exact: true }).click()
  await expect(ventanaPin(page)).toBeVisible()
  await tecla(page, 'Escape')
  await expect(ventanaPin(page)).toHaveCount(0)
  await expect(m).toBeVisible()
  await expect(page.locator('[data-testid="ticket-item"][data-tipo="AJUSTE"]')).toHaveCount(0)

  await m.getByRole('button', { name: NOMBRE_CERRAR_MODAL }).click()
  await expect(m).toHaveCount(0)
  await limpiarTicketSiExiste(page)
})

// RF-20, RF-69, RN-22: R y Alt+I abren el mismo modal; píldoras sin preelegida; el ingreso exige motivo y «Otro»
// manda lo escrito; el retiro puede ir sin motivo. Se abre el cajón (nota).
test('movimiento: pestañas, motivos en píldoras y concepto obligatorio en el ingreso', async ({ page }) => {
  await cajaLista(page)
  const posts = capturar(page, RUTA_MOVIMIENTOS)

  await tecla(page, 'Alt+i')
  const m = page.getByRole('dialog', { name: TITULO_MOVIMIENTO })
  await expect(m).toBeVisible()
  await expect(m.getByRole('tab')).toHaveText([...PESTANAS_MOVIMIENTO])
  await expect(m.getByRole('tab', { name: 'Ingreso' })).toHaveAttribute('aria-selected', 'true')
  await expect(m.getByRole('radio')).toHaveText([...MOTIVOS_INGRESO])
  for (const r of await m.getByRole('radio').all()) await expect(r).toHaveAttribute('aria-checked', 'false')
  await expect(m.getByText(TXT_SE_ABRE_EL_CAJON)).toHaveCount(0) // lienzo 64be: sin la nota del cajón en el movimiento
  await expect(m.getByLabel(LABEL_IMPORTE)).toBeFocused()
  await m.getByLabel(LABEL_IMPORTE).fill('3000')
  await expect(m.getByLabel(LABEL_IMPORTE)).toHaveValue('$3.000')
  await expect(m.getByRole('button', { name: 'Ingresar', exact: true })).toHaveText('Ingresar') // lienzo 64be: sin importe en el botón (el importe se ve en su campo)

  // Sin motivo no se manda nada.
  await tecla(page, 'Enter')
  await expect(m.getByRole('alert')).toHaveText('Elegí el motivo del ingreso.')
  // «Otro» vacío tampoco; con texto, se manda lo escrito.
  await m.getByRole('radio', { name: 'Otro' }).click()
  const otro = m.getByLabel('Otro motivo')
  await expect(otro).toBeFocused()
  await tecla(page, 'Enter')
  await expect(m.getByRole('alert')).toHaveText('Escribí el motivo del ingreso.')
  expect(posts).toEqual([])
  await otro.fill('Cambio del banco')
  await tecla(page, 'Enter')
  await expect(m).toHaveCount(0)
  expect(posts).toEqual([{ tipo: 'INGRESO', monto_centavos: 300_000, concepto: 'Cambio del banco', proveedor_id: null }])

  // Retiro con píldora: manda su texto; el importe con el teclado en pantalla.
  await tecla(page, 'r')
  await expect(m.getByRole('tab', { name: 'Retiro' })).toHaveAttribute('aria-selected', 'true')
  await expect(m.getByRole('radio')).toHaveText([...MOTIVOS_RETIRO])
  for (const t of ['1', '00', '0']) await m.getByTestId('teclado-numerico').locator(`[data-tecla="${t}"]`).click()
  await expect(m.getByLabel(LABEL_IMPORTE)).toHaveValue('$1.000')
  await m.getByRole('radio', { name: 'Pago de un servicio' }).click()
  await m.getByRole('button', { name: NOMBRE_RETIRAR }).click()
  await expect(m).toHaveCount(0)
  expect(posts[1]).toEqual({ tipo: 'RETIRO', monto_centavos: 100_000, concepto: 'Pago de un servicio', proveedor_id: null })

  // Retiro sin motivo: va sin concepto (opcional, como hoy).
  await tecla(page, 'r')
  await m.getByLabel(LABEL_IMPORTE).fill('500')
  await tecla(page, 'Enter')
  await expect(m).toHaveCount(0)
  expect(posts[2]).toEqual({ tipo: 'RETIRO', monto_centavos: 50_000, concepto: null, proveedor_id: null })
})

// RF-50: un solo paso; «Cambiar» vuelve a la lista sin perder el importe; la factura viaja en el concepto.
test('proveedor: un paso, Cambiar conserva el importe y la factura va en el concepto', async ({ page }) => {
  await cajaLista(page)
  for (const nombre of ['Distribuidora Uno B E2E', 'Distribuidora Dos B E2E']) {
    await page.request.post('/api/proveedores', {
      headers: { Origin: ORIGEN },
      data: { nombre, cuit: null, telefono: null, contacto: null, dias_visita: null, notas: null },
    })
  }
  const posts = capturar(page, RUTA_MOVIMIENTOS)

  await tecla(page, 'y')
  const y = page.getByRole('dialog', { name: TITULO_PAGO_PROVEEDOR })
  await expect(y.getByLabel('Buscar proveedor')).toBeFocused()
  await expect(y.getByRole('button', { name: BOTON_NUEVO_PROVEEDOR, exact: true })).toBeVisible()
  await y.getByLabel('Buscar proveedor').fill('Uno B')
  await tecla(page, 'Enter')
  await expect(y.getByTestId('proveedor-elegido')).toHaveText('Distribuidora Uno B E2E')
  await expect(y.getByLabel(LABEL_IMPORTE)).toBeFocused()
  await y.getByLabel(LABEL_IMPORTE).fill('45000')
  await expect(y.getByRole('button', { name: NOMBRE_PAGAR })).toHaveText('Pagar $45.000')
  await expect(y.getByText(TXT_SE_ABRE_EL_CAJON)).toBeVisible()

  await y.getByRole('button', { name: new RegExp(BOTON_CAMBIAR) }).click()
  await expect(y.getByLabel('Buscar proveedor')).toBeFocused()
  await y.getByTestId('proveedor-fila').filter({ hasText: 'Distribuidora Dos B E2E' }).click()
  await expect(y.getByTestId('proveedor-elegido')).toHaveText('Distribuidora Dos B E2E')
  await expect(y.getByLabel(LABEL_IMPORTE)).toHaveValue('$45.000')

  await y.getByLabel(LABEL_FACTURA_PROVEEDOR).fill('A-0003-00012345')
  await y.getByRole('button', { name: NOMBRE_PAGAR }).click()
  await expect(y).toHaveCount(0)
  expect(posts).toHaveLength(1)
  expect(posts[0]).toMatchObject({ tipo: 'PAGO_PROVEEDOR', monto_centavos: 4_500_000, concepto: 'Factura A-0003-00012345' })
})

// RF-39, RN-21: G abre la ventanita del PIN como el lienzo (título, renglones, puntos de guía, teclado y Aceptar).
test('abrir cajón: G abre la ventanita del PIN del lienzo', async ({ page }) => {
  await cajaLista(page)
  await tecla(page, 'g')
  const v = ventanaPin(page)
  await expect(v).toBeVisible()
  await expect(v.getByTestId('ventana-pin-linea')).toHaveText(LINEA_PIN_CAJON)
  await expect(v.locator('[data-lleno]')).toHaveCount(4)
  await v.getByTestId('ventana-pin-teclado').locator('[data-tecla="1"]').click()
  await expect(v.locator('[data-lleno="true"]')).toHaveCount(1)
  const caja = await v.boundingBox()
  expect(Math.round(caja!.width)).toBe(440)
  expect(Math.round(caja!.height)).toBe(640)
  await tecla(page, 'Escape')
  await expect(v).toHaveCount(0)
})
