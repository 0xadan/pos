// T-DIS-06, carril B: Clientes y Compras como el lienzo (Clientes, ClienteFicha, Compras, CompraNueva) y los bocetos
// aprobados (ClientesDeudores, ClienteNuevo/Editar, CompraDetalle, CompraCodigoInexistente, CompraNumeroRepetido,
// Proveedores, ProveedorEditar). La tanda 0 dejó el marco de gestión y las ayudas compartidas en e2e/ayudas.ts
// (sección «T-DIS-06»): este carril solo las lee. Los flujos de compra (CP-32, RF-65, RF-66) siguen en compras.spec.ts.
//
// Contrato de pantalla:
//   - #/clientes: h1 «Clientes», pestañas Clientes / Deudores, «Cliente nuevo», resumen-deuda / resumen-con-deuda (Dueño),
//     buscador «Buscar clientes», chips filtro-clientes-(todos|deuda|bajas). Filas cliente-fila o deudor-fila-lista.
//   - #/clientes/<id>: ficha cuenta-cliente a la derecha de la lista: «Editar», «Cobrar», «WhatsApp», «Dar de baja el
//     cliente» o «Reactivar», tarjetas-cuenta y movimiento-fila. El cobro es ventana-cobro-cc.
import { expect, test, type Page } from '@playwright/test'
import { ORIGEN, abrirEmparejada, asegurarProducto, asegurarTurnoAbierto, RUTA_GESTION } from './ayudas'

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
    await expect(page.getByTestId('pestana-clientes')).toContainText(String(r.total))

    const filaMaria = page.getByTestId('cliente-fila').filter({ hasText: maria })
    await expect(filaMaria).toContainText('Debe $12.500')
    await expect(filaMaria.getByTestId('cliente-chip-detalle')).toHaveText('al día')
    // La fila dice el teléfono y el estado con palabras.
    await expect(filaMaria).toContainText('11 5555-1234')
    const filaRosa = page.getByTestId('cliente-fila').filter({ hasText: rosa })
    await expect(filaRosa.getByTestId('cliente-chip')).toContainText('Debe $15.000')
    await expect(filaRosa.getByTestId('cliente-chip-detalle')).toHaveText('pasó su límite')
    const filaJuan = page.getByTestId('cliente-fila').filter({ hasText: juan })
    await expect(filaJuan).toContainText('Al día')

    // Alta en modal; Esc cierra solo el modal.
    await page.getByTestId('cabecera-gestion').getByRole('button', { name: 'Cliente nuevo' }).click()
    const modal = page.getByRole('dialog', { name: 'Cliente nuevo' })
    await expect(modal.getByLabel('Nombre')).toBeFocused()
    await page.keyboard.press('Escape')
    await expect(modal).toHaveCount(0)
    await expect(page.getByRole('heading', { name: 'Clientes', level: 1 })).toBeVisible()
    await page.getByTestId('cabecera-gestion').getByRole('button', { name: 'Cliente nuevo' }).click()
    const carlos = `Carlos SinTel ${SUF}`
    await modal.getByLabel('Nombre').fill(carlos)
    await modal.getByLabel('Límite de fiado').fill('10000')
    await modal.getByLabel('Deuda inicial').fill('5000')
    await modal.getByRole('button', { name: 'Guardar' }).click()
    await expect(modal).toHaveCount(0)
    await expect(page.getByTestId('cliente-fila').filter({ hasText: carlos })).toContainText('Debe $5.000')

    // Con deuda: la lista de deudores con antigüedad; sin teléfono, botón deshabilitado.
    await page.getByTestId('filtro-clientes-deuda').click()
    const deudorCarlos = page.getByTestId('deudor-fila-lista').filter({ hasText: carlos })
    await expect(deudorCarlos).toBeVisible()
    await page.getByLabel('Buscar clientes').fill(`Rosa Límite ${SUF}`)
    await expect(page.getByTestId('deudor-fila-lista')).toHaveCount(1)
    await page.getByLabel('Buscar clientes').fill('')

    // La fila abre la cuenta en el panel de la derecha; sin teléfono «WhatsApp» queda deshabilitado.
    await deudorCarlos.click()
    await expect(page.getByTestId('cuenta-cliente').getByRole('heading', { name: carlos, level: 2 })).toBeVisible()
    await expect(page.getByTestId('enviar-saldo')).toBeDisabled()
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
    await expect(page.getByTestId('cuenta-cliente').getByRole('heading', { name: nombre, level: 2 })).toBeVisible()
    const tarjetas = page.getByTestId('tarjetas-cuenta')
    await expect(tarjetas).toContainText(/Debe\s*\$8\.000/)
    await expect(tarjetas).toContainText(/Límite de fiado\s*\$20\.000/)
    await expect(tarjetas).toContainText('le quedan $12.000')
    const movs = page.getByTestId('movimiento-fila')
    await expect(movs).toHaveCount(1)
    await expect(movs.first()).toContainText('Deuda inicial')
    await expect(movs.first()).toContainText(/Hoy|\d{2}\/\d{2}/) // lienzo 00f4: la fecha va sin hora
    await page.getByTestId('enviar-saldo').click()
    await expect(page.getByTestId('abrir-whatsapp')).toHaveAttribute('href', /^https:\/\/wa\.me\//)
    await page.keyboard.press('Escape')

    // Baja con deuda: no se puede y la ventana dice por qué.
    await page.getByTestId('cliente-dar-de-baja').click()
    const sinBaja = page.getByTestId('modal-sin-baja')
    await expect(sinBaja.getByRole('alert')).toContainText('debe $8.000')
    await page.keyboard.press('Escape')
    await expect(sinBaja).toHaveCount(0)

    // Cobro en efectivo: paga $5.000 con $10.000.
    await page.getByTestId('cobrar-cuenta').click()
    const cobro = page.getByTestId('ventana-cobro-cc')
    await expect(cobro.getByLabel('Cuánto paga')).toHaveValue('8.000')
    await cobro.getByLabel('Cuánto paga').fill('5000')
    await cobro.getByLabel('Recibió').fill('10000')
    // T-DIS-12: es el modal de la caja (Alt+W) con el cliente fijo: «Con» arranca en Efectivo y suma las cuentas de cobro que haya.
    await expect(cobro.getByTestId('cc-fila-previa').getByRole('cell').last()).toHaveText('$3.000')
    await expect(cobro.getByTestId('cobro-cc-vuelto')).toHaveText('$5.000')
    await expect(cobro.getByRole('group', { name: 'Medio de pago' }).getByRole('button').first()).toHaveText('Efectivo')
    await expect(cobro.getByTestId('cc-cambiar')).toHaveCount(0)
    await expect(cobro.getByTestId('cc-medio-EFECTIVO')).toHaveAttribute('aria-pressed', 'true')
    await cobro.getByTestId('cc-agregar-nota').click()
    await expect(cobro.getByLabel('Nota (opcional)')).toBeVisible()
    await cobro.getByTestId('cobro-cc-confirmar').click()
    await expect(cobro.getByTestId('cobro-cc-panel')).toHaveAttribute('data-estado', 'registrado')
    await cobro.getByTestId('cobro-cc-cerrar').click()
    await expect(cobro).toHaveCount(0)
    await expect(movs).toHaveCount(2)
    await expect(movs.first()).toContainText('Pagó')
    await expect(movs.first()).toContainText('$5.000')
    await expect(movs.first()).toContainText('$3.000')
    await expect(tarjetas).toContainText(/Debe\s*\$3\.000/)

    // Salda lo que queda.
    await page.getByTestId('cobrar-cuenta').click()
    await expect(cobro.getByTestId('cc-fila-previa').getByRole('cell').last()).toHaveText('$0')
    await cobro.getByTestId('cobro-cc-confirmar').click()
    await expect(cobro.getByTestId('cobro-cc-panel')).toHaveAttribute('data-estado', 'registrado')
    await cobro.getByTestId('cobro-cc-cerrar').click()
    await expect(cobro).toHaveCount(0)
    await expect(tarjetas).toContainText(/Debe\s*\$0/)
    await expect(page.getByTestId('cobrar-cuenta')).toHaveCount(0)

    // Con saldo $0 la baja pasa; la cuenta avisa y la lista la muestra en «Dados de baja», donde se reactiva.
    await page.getByTestId('cliente-dar-de-baja').click()
    await page.getByTestId('modal-baja-cliente-confirmar').click()
    await expect(page.getByTestId('aviso-de-baja')).toContainText('Cliente dado de baja')
    await expect(page.getByTestId('cliente-fila').filter({ hasText: nombre })).toHaveCount(0)
    await page.getByTestId('filtro-clientes-bajas').click()
    // La ficha ya está abierta (tocar la fila elegida la cierra).
    await expect(page.getByTestId('cliente-fila').filter({ hasText: nombre })).toHaveAttribute('aria-current', 'true')
    await page.getByTestId('cliente-reactivar').click()
    await expect(page.getByTestId('cliente-fila').filter({ hasText: nombre })).toHaveCount(0)
    await page.getByTestId('filtro-clientes-todos').click()
    await expect(page.getByTestId('cliente-fila').filter({ hasText: nombre })).toHaveCount(1)
  })

  // RF-44 (4.6 y 4.7): «Compra · venta 81» y el saldo corrido salen tal cual del backend.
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
    await expect(movs.nth(0)).toContainText('12/12')
    await expect(movs.nth(0)).toContainText('Compra · venta 81')
    await expect(movs.nth(0).getByRole('cell')).toHaveText([/^12\/12/, 'Compra · venta 81', '+$4.200', '$12.500'])
    await expect(movs.nth(1).getByRole('cell')).toHaveText([/^10\/12/, 'Pagó', '−$5.000', '$8.300'])

    // La cuenta es el panel de la derecha de la lista (no hay «volver»).
    await expect(page.getByTestId('tabla-clientes')).toBeVisible()
    await expect(page.getByRole('heading', { name: 'Clientes', level: 1 })).toBeVisible()
  })

  // RF-65 RF-66 (lienzo Compras, bocetos CompraDetalle y Proveedores): tarjetas del mes, lista de período, buscador,
  // detalle con miga y Esc, proveedores con modal.
  test('compras: tarjetas del mes, períodos, buscador, detalle y ficha del proveedor', async ({ page }) => {
    await abrirEmparejada(page)
    const prov = `Lácteos Diseño ${SUF}`
    const r = await page.request.post('/api/proveedores', {
      headers: { Origin: ORIGEN },
      data: { nombre: prov, cuit: null, telefono: '3415559876', contacto: 'Carlos', dias_visita: null, notas: null },
    })
    expect(r.status()).toBe(201)
    // Una compra de este mes para que la lista tenga filas aun corriendo la spec sola.
    const provId = ((await r.json()) as { id: number }).id
    const prodId = await asegurarProducto(page, { nombre: `Compra Diseño ${SUF}`, precioCentavos: 100_000 })
    const c = await page.request.post('/api/compras', {
      headers: { Origin: ORIGEN },
      data: {
        clave_solicitud: crypto.randomUUID(),
        proveedor_id: provId,
        fecha: new Intl.DateTimeFormat('en-CA', { timeZone: 'America/Argentina/Buenos_Aires' }).format(new Date()),
        numero_comprobante: null,
        pedido_id: null,
        aceptar_numero_repetido: false,
        lineas: [{ producto_id: prodId, modo: 'UNIDAD', cantidad_milesimas: 1000, costo_unitario_centavos: 50_000 }],
      },
    })
    expect(c.status(), await c.text()).toBe(201)

    await page.goto(`/${RUTA_GESTION.compras}`)
    await expect(page.getByRole('heading', { name: 'Compras', level: 1 })).toBeVisible()
    await expect(page.getByTestId('resumen-comprado')).toContainText('Comprado este mes')
    await expect(page.getByTestId('resumen-por-pagar')).toContainText('Por pagar')
    await expect(page.getByTestId('periodo-compras')).toHaveValue('este-mes')
    // La columna «Pago» dice cómo quedó cada compra (RF-65, RF-43): las cargadas sin deuda, «Pagada».
    await expect(page.getByTestId('compra-pago').first()).toHaveText(/Pagada|Queda a pagar|Vencida|—/)

    await page.getByTestId('periodo-compras').selectOption('otro')
    await expect(page.getByLabel('Desde')).toBeVisible()
    await page.getByTestId('periodo-compras').selectOption('todo')
    await expect(page.getByTestId('otro-rango')).toHaveCount(0)
    await page.getByLabel('Buscar compras').fill(`no existe ${SUF}`)
    await expect(page.getByTestId('compra-fila')).toHaveCount(0)
    await expect(page.getByTestId('compras-vacio')).toContainText('Ninguna compra coincide')

    // Proveedores (lienzo 00f4): pestaña de Compras, lista a la izquierda y ficha en el panel de la derecha.
    await page.getByTestId('pestanas-compras-proveedores').click()
    const tarjeta = page.getByTestId('proveedor-fila').filter({ hasText: prov })
    await tarjeta.click()
    await expect(page).toHaveURL(/#\/compras\/proveedores\/\d+$/)
    const panel = page.getByTestId('ficha-proveedor')
    await expect(panel.getByLabel('Nombre')).toHaveValue(prov)
    await expect(panel.getByLabel('Contacto')).toHaveValue('Carlos')
    await expect(page.getByTestId('ultimas-compras')).toBeVisible()
    await panel.getByLabel('Visita').fill('martes')
    await panel.getByTestId('proveedor-guardar').click()
    await expect.poll(async () => JSON.stringify(await (await page.request.get('/api/proveedores')).json())).toContain('martes')
    await page.reload()
    await expect(panel.getByLabel('Visita')).toHaveValue('martes')
  })
})
