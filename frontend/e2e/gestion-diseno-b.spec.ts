// T-DIS-06, carril B: Clientes y Compras como el lienzo (Clientes, ClienteFicha, Compras, CompraNueva) y los bocetos
// aprobados (ClientesDeudores, ClienteNuevo/Editar, CompraDetalle, CompraCodigoInexistente, CompraNumeroRepetido,
// Proveedores, ProveedorEditar). La tanda 0 dejó el marco de gestión y las ayudas compartidas en e2e/ayudas.ts
// (sección «T-DIS-06»): este carril solo las lee. Los flujos de compra (CP-32, RF-65, RF-66) siguen en compras.spec.ts.
//
// Contrato de pantalla:
//   - #/clientes: h1 «Clientes», «+ Nuevo cliente» (modal «Nuevo cliente»), tarjetas resumen-deuda / resumen-con-deuda /
//     resumen-clientes, buscador «Buscar clientes», chips filtro-clientes-(todos|deuda|bajas) y, con deuda,
//     filtro-mas-30-dias. Filas cliente-fila (la fila abre la cuenta) o deudor-fila.
//   - #/clientes/<id>: h1 con el nombre, miga «Clientes › Movimientos de la cuenta», «Editar» (modal «Editar cliente»
//     con «Dar de baja» / «Reactivar»), «Enviar saldo por WhatsApp», «Cobrar $…» (modal «Cobro de cuenta corriente»,
//     campo «Paga ahora», «Efectivo recibido», confirmar cobro-cuenta-confirmar), tarjetas-cuenta y movimiento-fila.
import { expect, test, type Page } from '@playwright/test'
import { ORIGEN, abrirEmparejada, asegurarTurnoAbierto, RUTA_GESTION } from './ayudas'

const SUF = Date.now().toString(36).slice(-5)

async function crearCliente(
  page: Page,
  d: { nombre: string; telefono?: string | null; limite: number; saldoInicial: number },
): Promise<number> {
  const r = await page.request.post('/api/clientes', {
    headers: { Origin: ORIGEN },
    data: { nombre: d.nombre, telefono: d.telefono ?? null, doc_nro: null, limite_centavos: d.limite, saldo_inicial_centavos: d.saldoInicial },
  })
  expect(r.status(), await r.text()).toBe(201)
  return ((await r.json()) as { cliente: { id: number } }).cliente.id
}

async function resumenAPI(page: Page): Promise<{ deuda: number; conDeuda: number; total: number }> {
  const r = await page.request.get('/api/clientes')
  const { clientes } = (await r.json()) as { clientes: Array<{ saldo_centavos: number; activo: boolean }> }
  const activos = clientes.filter((c) => c.activo)
  const deudores = activos.filter((c) => c.saldo_centavos > 0)
  return { deuda: deudores.reduce((s, c) => s + c.saldo_centavos, 0), conDeuda: deudores.length, total: activos.length }
}

function pesos(centavos: number): string {
  const p = Math.trunc(centavos / 100)
  const c = centavos % 100
  return `$${String(p).replace(/\B(?=(\d{3})+(?!\d))/g, '.')}${c === 0 ? '' : `,${String(c).padStart(2, '0')}`}`
}

test.describe('gestión, carril B: Clientes y Compras', () => {
  // RF-21 RF-44 RN-22 Sección 11 (lienzo Clientes, boceto ClientesDeudores; decisión 4: «pasó el límite» en rojo)
  test('clientes: tarjetas, alta en modal, insignias, «Sin tope», chips Con deuda y Dados de baja', async ({ page }) => {
    await abrirEmparejada(page)
    const maria = `María Lista ${SUF}`
    const rosa = `Rosa Límite ${SUF}`
    const juan = `Juan AlDía ${SUF}`
    await crearCliente(page, { nombre: maria, telefono: '11 5555-1234', limite: 5_000_000, saldoInicial: 1_250_000 })
    await crearCliente(page, { nombre: rosa, telefono: null, limite: 1_000_000, saldoInicial: 1_500_000 })
    await crearCliente(page, { nombre: juan, telefono: '11 4444-2020', limite: 0, saldoInicial: 0 })

    await page.goto(`/${RUTA_GESTION.clientes}`)
    await expect(page.getByRole('heading', { name: 'Clientes', level: 1 })).toBeVisible()
    const r = await resumenAPI(page)
    await expect(page.getByTestId('resumen-deuda')).toContainText(pesos(r.deuda))
    await expect(page.getByTestId('resumen-con-deuda')).toContainText(String(r.conDeuda))
    await expect(page.getByTestId('resumen-clientes')).toContainText(String(r.total))

    const filaMaria = page.getByTestId('cliente-fila').filter({ hasText: maria })
    await expect(filaMaria).toContainText('Debe $12.500')
    await expect(filaMaria).toContainText('$50.000')
    await expect(filaMaria.getByRole('link', { name: 'Enviar saldo' })).toHaveAttribute('href', /^https:\/\/wa\.me\/5491155551234/)
    const filaRosa = page.getByTestId('cliente-fila').filter({ hasText: rosa })
    await expect(filaRosa.locator('[data-tono="error"]')).toHaveText('Debe $15.000 · pasó el límite')
    await expect(filaRosa.getByRole('link', { name: 'Enviar saldo' })).toHaveCount(0)
    const filaJuan = page.getByTestId('cliente-fila').filter({ hasText: juan })
    await expect(filaJuan).toContainText('Sin tope')
    await expect(filaJuan).toContainText('✓ Al día')

    // Alta en modal; Esc cierra solo el modal.
    await page.getByTestId('cabecera-gestion').getByRole('button', { name: '+ Nuevo cliente' }).click()
    const modal = page.getByRole('dialog', { name: 'Nuevo cliente' })
    await expect(modal.getByLabel('Nombre')).toBeFocused()
    await page.keyboard.press('Escape')
    await expect(modal).toHaveCount(0)
    await expect(page.getByRole('heading', { name: 'Clientes', level: 1 })).toBeVisible()
    await page.getByTestId('cabecera-gestion').getByRole('button', { name: '+ Nuevo cliente' }).click()
    const carlos = `Carlos SinTel ${SUF}`
    await modal.getByLabel('Nombre').fill(carlos)
    await modal.getByLabel('Límite de fiado').fill('10000')
    await modal.getByLabel('Saldo inicial').fill('5000')
    await modal.getByRole('button', { name: 'Guardar cliente' }).click()
    await expect(modal).toHaveCount(0)
    await expect(page.getByTestId('cliente-fila').filter({ hasText: carlos })).toContainText('Debe $5.000')

    // Con deuda: la lista de deudores con antigüedad; sin teléfono, botón deshabilitado.
    await page.getByTestId('filtro-clientes-deuda').click()
    const deudorCarlos = page.getByTestId('deudor-fila').filter({ hasText: carlos })
    await expect(deudorCarlos.getByRole('button', { name: 'Sin teléfono' })).toBeDisabled()
    await expect(page.getByTestId('deudor-fila').filter({ hasText: maria }).getByRole('link', { name: 'Enviar WhatsApp' })).toBeVisible()
    await page.getByTestId('filtro-mas-30-dias').click()
    await expect(page.getByTestId('deudor-fila').filter({ hasText: SUF })).toHaveCount(0)
    await page.getByTestId('filtro-mas-30-dias').click()
    await page.getByLabel('Buscar clientes').fill(`Rosa Límite ${SUF}`)
    await expect(page.getByTestId('deudor-fila')).toHaveCount(1)
    await page.getByLabel('Buscar clientes').fill('')

    // «Ver movimientos» abre la cuenta.
    await deudorCarlos.click() // T-PC4-07: la fila abre la cuenta (sin botón «Ver movimientos»)
    await expect(page.getByRole('heading', { name: carlos, level: 1 })).toBeVisible()
    await expect(page.getByTestId('miga-gestion')).toHaveText(/^\s*Clientes\s*›\s*Movimientos de la cuenta\s*$/)
  })

  // RF-21 RF-44 RF-71 RN-22 (lienzo ClienteFicha): tarjetas, saldo corrido del backend, cobro en efectivo, edición y baja.
  test('cuenta del cliente: tarjetas, movimientos con saldo, cobro en efectivo y baja desde la edición', async ({ page }) => {
    await abrirEmparejada(page)
    await asegurarTurnoAbierto(page)
    const nombre = `Ana Cuenta ${SUF}`
    const id = await crearCliente(page, { nombre, telefono: '11 5555-0001', limite: 2_000_000, saldoInicial: 800_000 })

    await page.goto(`/${RUTA_GESTION.clientes}`)
    await page.getByTestId('cliente-fila').filter({ hasText: nombre }).click()
    await expect(page).toHaveURL(new RegExp(`#/clientes/${id}$`))
    await expect(page.getByRole('heading', { name: nombre, level: 1 })).toBeVisible()
    const tarjetas = page.getByTestId('tarjetas-cuenta')
    await expect(tarjetas).toContainText(/Debe\s*\$8\.000/)
    await expect(tarjetas).toContainText(/Límite de fiado\s*\$20\.000/)
    await expect(tarjetas).toContainText(/Le quedan\s*\$12\.000/)
    const movs = page.getByTestId('movimiento-fila')
    await expect(movs).toHaveCount(1)
    await expect(movs.first()).toContainText('Saldo inicial')
    await expect(movs.first()).toContainText(/\d{2}\/\d{2} \d{2}:\d{2}/)
    await expect(page.getByRole('link', { name: 'Enviar saldo por WhatsApp' })).toHaveAttribute('href', /^https:\/\/wa\.me\//)

    // Baja con deuda: el backend la rechaza y el modal queda abierto con el motivo.
    await page.getByTestId('cabecera-gestion').getByRole('button', { name: 'Editar' }).click()
    const editar = page.getByRole('dialog', { name: 'Editar cliente' })
    await editar.getByRole('button', { name: 'Dar de baja' }).click()
    await expect(editar.getByRole('alert')).toContainText(/saldo|deuda/i)
    await page.keyboard.press('Escape')
    await expect(editar).toHaveCount(0)

    // Cobro en efectivo: paga $5.000 con $10.000.
    await page.getByTestId('cobrar-cuenta').click()
    const cobro = page.getByRole('dialog', { name: 'Cobro de cuenta corriente' })
    await expect(cobro.getByLabel('Paga ahora')).toHaveValue('$8.000')
    await cobro.getByLabel('Paga ahora').fill('5000')
    await cobro.getByLabel('Efectivo recibido').fill('10000')
    // T-DIS-12: es el modal de la caja (Alt+W) con el cliente fijo: «Con» arranca en Efectivo y suma las cuentas de cobro que haya.
    await expect(cobro.getByTestId('cc-linea-saldo')).toHaveText('Queda debiendo $3.000.')
    await expect(cobro.getByTestId('cobro-cc-vuelto')).toHaveText('$5.000')
    await expect(cobro.getByRole('radiogroup', { name: 'Con' }).getByRole('radio').first()).toHaveText('Efectivo')
    await expect(cobro.getByTestId('cc-cliente-tarjeta').getByRole('button', { name: 'Cambiar' })).toHaveCount(0)
    await expect(cobro.getByRole('radio', { name: 'Efectivo' })).toHaveAttribute('aria-checked', 'true')
    await expect(cobro.locator('footer').getByLabel('Nota (opcional)')).toBeVisible()
    await cobro.getByTestId('cobro-cc-confirmar').click()
    await expect(cobro.getByTestId('cobro-cc-panel')).toHaveAttribute('data-estado', 'registrado')
    await cobro.getByTestId('cobro-cc-cerrar').click()
    await expect(cobro).toHaveCount(0)
    await expect(page.getByTestId('aviso-cobro')).toContainText('Cobro registrado: $5.000')
    await expect(page.getByTestId('aviso-cobro')).toContainText('Vuelto: $5.000')
    await expect(movs).toHaveCount(2)
    await expect(movs.first()).toContainText('Pago')
    await expect(movs.first()).toContainText('$5.000')
    await expect(movs.first()).toContainText('$3.000')
    await expect(tarjetas).toContainText(/Debe\s*\$3\.000/)

    // Salda con el teclado en pantalla y queda al día.
    await page.getByTestId('cobrar-cuenta').click()
    await expect(cobro.getByTestId('cc-linea-saldo')).toHaveText('✓ Queda al día.')
    await cobro.getByTestId('cobro-cc-confirmar').click()
    await expect(cobro.getByTestId('cobro-cc-panel')).toHaveAttribute('data-estado', 'registrado')
    await cobro.getByTestId('cobro-cc-cerrar').click()
    await expect(cobro).toHaveCount(0)
    await expect(tarjetas).toContainText(/Saldo\s*Al día/)
    await expect(page.getByTestId('cobrar-cuenta')).toHaveCount(0)

    // Con saldo $0 la baja pasa; la cuenta avisa y la lista la muestra en «Dados de baja», donde se reactiva.
    await page.getByTestId('cabecera-gestion').getByRole('button', { name: 'Editar' }).click()
    await editar.getByRole('button', { name: 'Dar de baja' }).click()
    await expect(editar).toHaveCount(0)
    await expect(page.getByText('Este cliente está dado de baja.')).toBeVisible()
    await page.getByTestId('miga-gestion').getByRole('link', { name: 'Clientes' }).click()
    await expect(page.getByTestId('cliente-fila').filter({ hasText: nombre })).toHaveCount(0)
    await page.getByTestId('filtro-clientes-bajas').click()
    await page.getByTestId('cliente-fila').filter({ hasText: nombre }).getByRole('button', { name: 'Reactivar' }).click()
    await expect(page.getByTestId('cliente-fila').filter({ hasText: nombre })).toHaveCount(0)
    await page.getByTestId('filtro-clientes-todos').click()
    await expect(page.getByTestId('cliente-fila').filter({ hasText: nombre })).toHaveCount(1)
  })

  // RF-44 (4.6 y 4.7): «Compra · ticket 0081» y el saldo corrido salen tal cual del backend.
  test('cuenta del cliente: nº de ticket y saldo corrido del backend; Esc vuelve a la lista', async ({ page }) => {
    await abrirEmparejada(page)
    const nombre = `María Ticket ${SUF}`
    const id = await crearCliente(page, { nombre, telefono: null, limite: 5_000_000, saldoInicial: 0 })
    const cli = { id, nombre, telefono: null, doc_nro: null, limite_centavos: 5_000_000, saldo_centavos: 1_250_000, estado_deuda: 'dentro_limite', activo: true, created_at: '', updated_at: '', deleted_at: null }
    const mov = (m: { id: number; tipo: string; venta_id: number | null; ticket: number | null; monto: number; saldo: number; fecha: string }) => ({
      id: m.id,
      cliente_id: id,
      venta_id: m.venta_id,
      turno_id: 1,
      usuario_id: 1,
      tipo: m.tipo,
      monto_centavos: m.monto,
      facturado: false,
      nota: null,
      fecha_hora: m.fecha,
      created_at: m.fecha,
      venta_numero_ticket: m.ticket,
      saldo_despues_centavos: m.saldo,
    })
    await page.route(`**/api/clientes/${id}/movimientos`, (route) =>
      route.fulfill({
        json: {
          cliente: cli,
          movimientos: [
            mov({ id: 3, tipo: 'CARGO', venta_id: 40, ticket: 81, monto: 420_000, saldo: 1_250_000, fecha: '2026-12-12T16:41:00Z' }),
            mov({ id: 2, tipo: 'PAGO', venta_id: null, ticket: null, monto: -500_000, saldo: 830_000, fecha: '2026-12-10T21:05:00Z' }),
            mov({ id: 1, tipo: 'CARGO', venta_id: 22, ticket: 44, monto: 1_330_000, saldo: 1_330_000, fecha: '2026-12-08T13:12:00Z' }),
          ],
        },
      }),
    )
    await page.goto(`/${RUTA_GESTION.cliente(id)}`)
    const movs = page.getByTestId('movimiento-fila')
    await expect(movs).toHaveCount(3)
    await expect(movs.nth(0)).toContainText('12/12 13:41')
    await expect(movs.nth(0)).toContainText('Compra · ticket 0081')
    await expect(movs.nth(0).getByRole('cell')).toHaveText(['12/12 13:41', 'Compra · ticket 0081', '$4.200', '', '$12.500'])
    await expect(movs.nth(1).getByRole('cell')).toHaveText(['10/12 18:05', 'Pago', '', '$5.000', '$8.300'])

    await page.keyboard.press('Escape')
    await expect(page).toHaveURL(/#\/clientes$/)
    await expect(page.getByRole('heading', { name: 'Clientes', level: 1 })).toBeVisible()
  })

  // RF-65 RF-66 (lienzo Compras, bocetos CompraDetalle y Proveedores): tarjetas del mes, chips de período, buscador,
  // detalle con miga y Esc, proveedores con modal.
  test('compras: tarjetas del mes, períodos, buscador, detalle y proveedores en modal', async ({ page }) => {
    await abrirEmparejada(page)
    const prov = `Lácteos Diseño ${SUF}`
    const r = await page.request.post('/api/proveedores', {
      headers: { Origin: ORIGEN },
      data: { nombre: prov, cuit: null, telefono: '3415559876', contacto: 'Carlos', dias_visita: null, notas: null },
    })
    expect(r.status()).toBe(201)

    await page.goto(`/${RUTA_GESTION.compras}`)
    await expect(page.getByRole('heading', { name: 'Compras', level: 1 })).toBeVisible()
    await expect(page.getByTestId('resumen-comprado')).toContainText('Comprado este mes')
    await expect(page.getByTestId('resumen-compras')).toContainText('Compras del mes')
    await expect(page.getByTestId('periodo-compras-este-mes')).toHaveAttribute('aria-checked', 'true')
    await expect(page.getByText(/Pagada|A pagar/)).toHaveCount(0)

    await page.getByTestId('periodo-compras-otro').click()
    await expect(page.getByLabel('Desde')).toBeVisible()
    await page.getByTestId('periodo-compras-todo').click()
    await expect(page.getByTestId('otro-rango')).toHaveCount(0)
    await page.getByLabel('Buscar compras').fill(`no existe ${SUF}`)
    await expect(page.getByTestId('compra-fila')).toHaveCount(0)
    await expect(page.getByTestId('compras-vacio')).toContainText('Ninguna compra coincide')

    // Proveedores: subpantalla con miga; la ficha es una página (T-DIS-21); Esc vuelve a Compras.
    await page.getByTestId('cabecera-gestion').getByRole('link', { name: 'Proveedores' }).click()
    await expect(page.getByTestId('miga-gestion')).toContainText(/Compras\s*›\s*Proveedores/)
    const tarjeta = page.getByTestId('proveedor-fila').filter({ hasText: prov })
    await expect(tarjeta).toContainText('Carlos · 3415559876')
    await tarjeta.getByRole('link', { name: 'Editar' }).click()
    await expect(page).toHaveURL(/#\/compras\/proveedores\/\d+$/)
    await expect(page.getByTestId('miga-gestion')).toContainText(/Compras\s*›\s*Proveedores\s*›\s*Ficha/)
    await expect(page.getByLabel('Nombre')).toHaveValue(prov)
    await expect(page.getByTestId('ultimas-compras')).toBeVisible()
    await page.getByLabel('Días de visita (opcional)').fill('martes')
    await page.getByRole('button', { name: 'Guardar' }).click()
    await expect(page).toHaveURL(/#\/compras\/proveedores$/)
    await expect(tarjeta).toContainText('martes')
    await tarjeta.getByRole('link', { name: 'Editar' }).click()
    await page.keyboard.press('Escape')
    await expect(page).toHaveURL(/#\/compras$/)
  })
})
