// T-DIS-06, correcciones de la revisión F4 (caja y seguridad):
//   - RN-15: en Clientes la lectura del lector se ignora con error (no se escribe en «Paga ahora» ni envía el cobro);
//     en Productos, Aumento masivo y un diálogo encima («Quitar código») la ignoran con error, y la ficha sin modal
//     encima sigue llenando el código.
//   - Cierre coherente: Alt+V cierra la confirmación del aumento como Esc.
//   - Esc con el foco en un campo: el primero suelta el campo y el segundo vuelve.
//   - RNF-04: el certificado y la clave pegados se borran al cancelar el PIN.
import { expect, test, type Page } from '@playwright/test'
import {
  MS_HUMANO,
  ORIGEN,
  RUTA_GESTION,
  abrirEmparejada,
  asegurarProducto,
  asegurarTurnoAbierto,
  cancelarPinGestion,
  contarTonosError,
  escanearConLector,
  irAConfiguracion,
  tonosError,
  ventanaPin,
} from './ayudas'

const SUF = Date.now().toString(36).slice(-5)
const LECTURA = '7790895000997'

async function crearCliente(page: Page, nombre: string, saldoInicial: number): Promise<number> {
  const r = await page.request.post('/api/clientes', {
    headers: { Origin: ORIGEN },
    data: { nombre, telefono: null, doc_nro: null, limite_centavos: 5_000_000, saldo_inicial_centavos: saldoInicial },
  })
  expect(r.status(), await r.text()).toBe(201)
  return ((await r.json()) as { cliente: { id: number } }).cliente.id
}

async function leer(page: Page, codigo = LECTURA): Promise<void> {
  await page.waitForTimeout(MS_HUMANO)
  await escanearConLector(page, codigo)
}

test.describe('T-DIS-06, revisión F4', () => {
  // RN-15, CP-37: con «Cobrar» abierto la lectura no queda en el monto y su Enter no cobra.
  test('clientes: una lectura con el cobro abierto no cobra y suena el error', async ({ page }) => {
    await contarTonosError(page)
    await abrirEmparejada(page)
    await asegurarTurnoAbierto(page)
    const id = await crearCliente(page, `Lector Cobro ${SUF}`, 800_000)
    await page.goto(`/${RUTA_GESTION.cliente(id)}`)
    const movs = page.getByTestId('movimiento-fila')
    await expect(movs).toHaveCount(1)
    await page.getByTestId('cobrar-cuenta').click()
    const cobro = page.getByRole('dialog', { name: 'Cobrar deuda' })
    const monto = cobro.getByLabel('Paga ahora')
    await expect(monto).toHaveValue('$8.000')
    await monto.click()
    const antes = await tonosError(page)
    await leer(page)
    await expect.poll(() => tonosError(page)).toBeGreaterThan(antes)
    await expect(page.getByTestId('aviso-lector')).toHaveText('En esta pantalla no se puede escanear.')
    await expect(cobro).toBeVisible()
    await expect(monto).toHaveValue('$8.000')
    await page.waitForTimeout(500)
    const r = await page.request.get(`/api/clientes/${id}/movimientos`)
    expect(((await r.json()) as { movimientos: unknown[] }).movimientos).toHaveLength(1)

    // En la lista tampoco se escribe en el buscador.
    await page.keyboard.press('Escape')
    await expect(cobro).toHaveCount(0)
    await page.goto(`/${RUTA_GESTION.clientes}`)
    const buscar = page.getByLabel('Buscar clientes')
    await buscar.click()
    const antes2 = await tonosError(page)
    await leer(page)
    await expect.poll(() => tonosError(page)).toBeGreaterThan(antes2)
    await expect(buscar).toHaveValue('')
  })

  // RN-15: Aumento masivo y un diálogo encima ignoran la lectura con error; la ficha sin modal la recibe.
  test('productos: lectura en Aumento masivo y con «Quitar código» abierto suena el error; en la ficha llena el código', async ({ page }) => {
    await contarTonosError(page)
    await abrirEmparejada(page)
    const id = await asegurarProducto(page, {
      nombre: `Lector Prod ${SUF}`,
      precioCentavos: 100_000,
      codigos: [{ codigo: '7798006200014' }, { codigo: '7798006200021' }],
    })

    await page.goto(`/${RUTA_GESTION.productosAumento}`)
    await expect(page.getByRole('heading', { name: 'Aumento masivo', level: 1 })).toBeVisible()
    let antes = await tonosError(page)
    await leer(page)
    await expect.poll(() => tonosError(page)).toBeGreaterThan(antes)

    await page.goto(`/${RUTA_GESTION.producto(id)}`)
    await expect(page.getByRole('heading', { name: `Lector Prod ${SUF}`, level: 2 })).toBeVisible()
    await page.getByRole('button', { name: 'Cambiar código 7798006200021' }).click()
    await page.getByRole('button', { name: 'Quitar código 7798006200021' }).click()
    const quitar = page.getByRole('dialog', { name: 'Quitar código' })
    await expect(quitar).toBeVisible()
    antes = await tonosError(page)
    await leer(page)
    await expect.poll(() => tonosError(page)).toBeGreaterThan(antes)
    await expect(quitar).toBeVisible()
    await page.keyboard.press('Escape')
    await expect(quitar).toHaveCount(0)
    await page.getByRole('button', { name: 'Cancelar' }).click()
    await expect(page.getByLabel('Agregar código')).toHaveCount(0)
    await expect(page.getByTestId('codigo-chip')).toHaveCount(2)

    // Sin modal encima, la lectura abre «Agregar código» con el código leído.
    antes = await tonosError(page)
    await leer(page)
    await expect(page.getByLabel('Agregar código')).toHaveValue(LECTURA)
    expect(await tonosError(page)).toBe(antes)
  })

  // Cierre coherente con los demás modales: Alt+V cierra como Esc.
  test('Alt+V cierra la confirmación del aumento', async ({ page }) => {
    await abrirEmparejada(page)
    await asegurarProducto(page, { nombre: `AltV ${SUF}`, marca: `MarcaAltV${SUF}`, precioCentavos: 100_000 })
    await page.goto(`/${RUTA_GESTION.productosAumento}`)
    await page.getByLabel('Marca').fill(`MarcaAltV${SUF}`)
    await page.getByRole('tablist', { name: 'Tipo de aumento' }).getByRole('tab', { name: 'Importe fijo ($)' }).click()
    await page.getByLabel('Aumento ($)').fill('50')
    await page.getByRole('button', { name: 'Ver vista previa' }).click()
    await expect(page.getByRole('heading', { name: 'Así quedan' })).toBeVisible()
    await page.getByTestId('aumento-aplicar').click()
    const confirmar = page.getByRole('dialog', { name: 'Aplicar aumento' })
    await expect(confirmar).toBeVisible()
    await page.keyboard.press('Alt+v')
    await expect(confirmar).toHaveCount(0)
    await expect(page).toHaveURL(/#\/productos\/aumento$/)
  })

  // Esc dentro de un campo: primero suelta el foco; el segundo vuelve.
  test('Esc con el foco en un campo: el primero suelta el campo, el segundo vuelve', async ({ page }) => {
    await abrirEmparejada(page)
    await page.goto(`/${RUTA_GESTION.productosAumento}`)
    const marca = page.getByLabel('Marca')
    await marca.click()
    await expect(marca).toBeFocused()
    await page.keyboard.press('Escape')
    await expect(marca).not.toBeFocused()
    await expect(page).toHaveURL(/#\/productos\/aumento$/)
    await page.keyboard.press('Escape')
    await expect(page).toHaveURL(/#\/productos$/)
  })

  // RNF-04: lo pegado del certificado y la clave no queda en el modal si se cancela el PIN.
  test('datos fiscales: cancelar el PIN borra el certificado pegado y la clave elegida', async ({ page }) => {
    await abrirEmparejada(page)
    await irAConfiguracion(page, 'facturacion')
    const region = page.getByRole('region', { name: 'CUITs', exact: true })
    await region.locator('[data-testid^="cuit-fila-"]').first().click()
    await region.getByTestId('cuit-ficha').getByRole('button', { name: /^Cargar (certificado|el nuevo)$/ }).first().click()
    const modal = page.getByRole('dialog', { name: /^Certificado nuevo de / })
    await expect(modal).toBeVisible()
    await modal.getByRole('button', { name: 'Otra forma: pegar el certificado' }).click()
    const cert = modal.getByLabel('Certificado (PEM)')
    // Encabezado PEM armado en partes: es un texto de mentira, no una clave.
    const pem = (tipo: string) => `-----BEGIN ${tipo}-----\nMIIE\n-----END ${tipo}-----`
    // La clave ya no se pega: se elige su archivo.
    const clave = modal.getByLabel('Archivo de la clave (.key)')
    const archivoClave = { name: 'clave-prueba.key', mimeType: 'text/plain', buffer: Buffer.from(pem(['PRIVATE', 'KEY'].join(' '))) }
    await cert.fill(pem('CERTIFICATE'))
    await clave.setInputFiles(archivoClave)
    await expect(modal.getByText('clave-prueba.key')).toBeVisible()
    await modal.getByRole('button', { name: 'Cargar certificado · PIN' }).click()
    await expect(ventanaPin(page)).toBeVisible()
    await cancelarPinGestion(page)
    await expect(cert).toHaveValue('')
    await expect(modal.getByText('clave-prueba.key')).toHaveCount(0)

    // Alt+V cancela la ventanita del PIN igual que la ✕ (el bloqueo de atajos ya la había cancelado: RNF-16).
    await cert.fill(pem('CERTIFICATE'))
    await clave.setInputFiles(archivoClave)
    await modal.getByRole('button', { name: 'Cargar certificado · PIN' }).click()
    await expect(ventanaPin(page)).toBeVisible()
    await page.keyboard.press('Alt+v')
    await expect(ventanaPin(page)).toHaveCount(0)
    await expect(modal).toBeVisible()
    await expect(modal.getByText('clave-prueba.key')).toHaveCount(0)
  })
})
