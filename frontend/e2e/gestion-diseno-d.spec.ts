// T-DIS-06, carril D: Cobros recibidos y Facturación pendiente como el lienzo (CobrosRecibidos, FacturacionPendiente)
// y los bocetos aprobados (CobrosRecibidos{Filtro,Vacia,SinRed}, PendienteEventos, PendienteVacia, ModalReenviar,
// ModalDescartar, ModalDestrabar, ModalConflicto). RF-80, RF-81, RN-23, RNF-03, RNF-04, CP-51, 7.4, RN-19, RN-21,
// ADR 0045, ADR 0047, API T-DIS-06 §3. @PC-3.
// Los datos de las pantallas se simulan con page.route (estados que el backend e2e no arma solo: serie trabada,
// conflicto con ARCA, cuentas sin conexión); lo que se prueba es la pantalla. El backend valida igual (sus pruebas
// Go cubren PIN, auditoría y bloqueos). La marca, la navegación y el PIN son de la tanda 0 (e2e/ayudas.ts).
import { expect, test, type Page, type Route } from '@playwright/test'
import { PIN_E2E, abrirEmparejada, confirmarPinGestion } from './ayudas'

test.use({ viewport: { width: 1366, height: 768 } })

const ahora = Date.now()
const haceMin = (m: number) => new Date(ahora - m * 60_000).toISOString()

const json = (r: Route, cuerpo: unknown, status = 200) => r.fulfill({ status, contentType: 'application/json', body: JSON.stringify(cuerpo) })

function cuentaEstado(id: number, nombre: string, p: Record<string, unknown> = {}) {
  return {
    cuenta_cobro_id: id,
    cuenta_nombre: nombre,
    ver_cobros: true,
    sonido_cobros: false,
    ultima_consulta_en: haceMin(5),
    ultimo_intento_en: haceMin(1),
    estado_consulta: 'OK',
    rubro_id: 1,
    ...p,
  }
}

function cobroJSON(id: number, p: Record<string, unknown> = {}) {
  return {
    id,
    cuenta_cobro_id: 71,
    cuenta_nombre: 'Mercado Pago Adán',
    operacion_id: `8988770000900${id}`,
    monto_centavos: 830_000,
    fecha_pago: haceMin(30),
    tipo: 'TRANSFERENCIA_CVU',
    estado: 'ARevisar',
    pago_id: null,
    ...p,
  }
}

function cuentaCobroJSON(id: number, nombre: string, p: Record<string, unknown> = {}) {
  return {
    id,
    cuit: '20300000011',
    tipo: 'MP',
    nombre,
    admite_transferencia: true,
    admite_qr: false,
    admite_tarjeta: false,
    activo: true,
    ver_cobros: true,
    facturar_automatico: true,
    facturar_desde: haceMin(600),
    rubro_id: 1,
    pausada: false,
    ...p,
  }
}

async function simularCobros(page: Page, cobros: unknown[], cuentas: unknown[]): Promise<void> {
  await page.route(/\/api\/cobros-recibidos(\?.*)?$/, (r) => json(r, { cobros, cuentas }))
  await page.route(/\/api\/cobros-recibidos\/actualizar$/, (r) => json(r, {}))
}

async function irA(page: Page, ruta: string, titulo: string): Promise<void> {
  await page.goto(`/${ruta}`)
  await expect(page.getByRole('heading', { name: titulo, level: 1 })).toBeVisible()
}

/** Las ventanas de Cobros llevan el PIN adentro (I-Nota-de-credito-y-pausa). */
async function confirmarPinCobros(page: Page, titulo: string) {
  const v = page.getByRole('dialog', { name: titulo })
  await expect(v).toBeVisible()
  await v.getByTestId('ventana-pin-campo').fill(PIN_E2E)
  await v.getByTestId('ventana-pin-aceptar').click()
  return v
}

test.describe('gestión, carril D: Cobros recibidos y Facturación pendiente', () => {
  test.beforeEach(async ({ page }) => {
    await abrirEmparejada(page)
  })

  // RF-80 RN-23 RNF-03 RNF-04 CP-51 (I-Cobros-recibidos): medio y operación; lo que el backend no manda sale con «—».
  test('cobros recibidos: tabla del lienzo y filtros por estado y cuenta', async ({ page }) => {
    await simularCobros(
      page,
      [
        cobroJSON(4, { e2e_fin: '4821' }),
        cobroJSON(3, { tipo: 'OTRO_INGRESO', monto_centavos: 210_000, motivo_a_revisar: 'tipo' }),
        cobroJSON(2, {
          estado: 'AFacturar',
          cuenta_cobro_id: 72,
          cuenta_nombre: 'Mercado Pago Local',
          monto_centavos: 1_500_000,
          comprobante: { id: 9, estado: 'FacturadaCAE', numero: 46, monto_centavos: 1_500_000, cobro_recibido_id: 2 },
        }),
        cobroJSON(1, { estado: 'NoEsVenta', monto_centavos: 4_000_000 }),
      ],
      [cuentaEstado(71, 'Mercado Pago Adán'), cuentaEstado(72, 'Mercado Pago Local')],
    )
    await irA(page, '#/cobros-recibidos', 'Cobros')

    const filas = page.getByTestId('fila-cobro-recibido')
    await expect(filas).toHaveCount(4)
    const tabla = page.getByTestId('tabla-cobros-recibidos')
    for (const t of ['Cuándo', 'Cuenta', 'Operación', 'Qué es', 'Importe', 'Estado']) {
      await expect(tabla.getByRole('columnheader', { name: t, exact: true })).toBeVisible()
    }
    // El más nuevo es de hace media hora: pasada la medianoche ya es de ayer y sale con la fecha.
    const enAR = (d: number) => new Intl.DateTimeFormat('es-AR', { day: '2-digit', month: '2-digit', timeZone: 'America/Argentina/Buenos_Aires' }).format(d)
    const delPago = Date.parse(haceMin(30))
    await expect(filas.first()).toContainText(enAR(delPago) === enAR(Date.now()) ? 'Hoy' : enAR(delPago))
    await expect(filas.first()).toContainText('Transferencia')
    await expect(filas.first().getByTestId('cobro-operacion')).toHaveText('#89887700009004')

    // El estado va con palabra (nunca solo color): con número solo cuando hay CAE.
    await expect(filas.nth(2)).toContainText('Facturado sin venta')
    await expect(filas.nth(2).getByTestId('cobro-factura-estado')).toHaveText('Factura C N° 46')
    await expect(filas.nth(2).getByTestId('boton-nc-cobro')).toHaveText('Nota de crédito')
    await expect(filas.nth(1).getByTestId('cobro-motivo-revisar')).toContainText('No es una transferencia')
    await expect(filas.nth(3)).toContainText('No es venta · lo marcó —')

    const chips = page.getByTestId('filtro-estado-cobros')
    await expect(chips.getByRole('radio', { name: 'Todos' })).toHaveAttribute('aria-checked', 'true')
    await chips.getByRole('radio', { name: 'Para revisar' }).click()
    await expect(filas).toHaveCount(2)

    await page.getByTestId('filtro-cuenta-cobros').selectOption('72')
    await expect(page.getByTestId('cobros-vacio')).toContainText('Ningún cobro coincide con el filtro.')
    await chips.getByRole('radio', { name: 'Todos' }).click()
    await expect(filas).toHaveCount(1)
  })

  // RF-80 (offline): lo que ya llegó se revisa igual; aviso con la hora de la última consulta.
  test('cobros recibidos: sin conexión y vacía', async ({ page }) => {
    await simularCobros(page, [], [cuentaEstado(71, 'Mercado Pago Adán', { estado_consulta: 'SIN_CONEXION' })])
    await irA(page, '#/cobros-recibidos', 'Cobros')
    const aviso = page.getByTestId('aviso-cobros-offline')
    await expect(aviso).toContainText('Sin conexión con Mercado Pago.')
    await expect(aviso).toContainText(/Se muestra lo último que se supo, de las \d{2}:\d{2}\. Se actualiza solo cuando vuelva\./)
    await expect(page.getByTestId('cobros-vacio')).toContainText('Todavía no entró ningún cobro.')
    await expect(page.getByTestId('cobros-vacio')).toContainText('Cuando entre plata a una cuenta sin pasar por la caja, aparece acá.')
  })

  // Auditoría 2026-12-20: «Facturar ›» desde Conciliación a un cobro viejo: se pide la lista larga y, si no está, se avisa.
  test('cobros recibidos: un cobro pedido por la ruta que no está en la lista avisa que es anterior', async ({ page }) => {
    const limites: string[] = []
    await page.route(/\/api\/cobros-recibidos(\?.*)?$/, (r) => {
      limites.push(new URL(r.request().url()).searchParams.get('limite') ?? '')
      return json(r, { cobros: [cobroJSON(1)], cuentas: [cuentaEstado(71, 'Mercado Pago Adán')] })
    })
    await page.route(/\/api\/cobros-recibidos\/actualizar$/, (r) => json(r, {}))
    await irA(page, '#/cobros-recibidos/999', 'Cobros')
    await expect(page.getByTestId('aviso-cobro-anterior')).toContainText('Ese cobro es anterior a los que se muestran acá.')
    expect(limites).toContain('500')
  })

  // Auditoría 2026-12-20: tras «Facturar» la fila queda «en trámite» y se resuelve sola cuando llega el CAE.
  test('cobros recibidos: una factura en trámite se vuelve a consultar sola hasta tener número', async ({ page }) => {
    let lecturas = 0
    const cbte = (estado: string, numero: number | null) => ({ id: 9, estado, numero, monto_centavos: 830_000, cobro_recibido_id: 1 })
    await page.route(/\/api\/cobros-recibidos(\?.*)?$/, (r) => {
      lecturas++
      const listo = lecturas > 2
      return json(r, {
        cobros: [cobroJSON(1, { estado: 'AFacturar', comprobante: listo ? cbte('FacturadaCAE', 51) : cbte('PendienteCAE', null) })],
        cuentas: [cuentaEstado(71, 'Mercado Pago Adán')],
      })
    })
    await page.route(/\/api\/cobros-recibidos\/actualizar$/, (r) => json(r, {}))
    await irA(page, '#/cobros-recibidos', 'Cobros')
    await expect(page.getByTestId('cobro-factura-estado')).toHaveText('Factura pedida: esperando a ARCA')
    await expect(page.getByTestId('cobro-factura-estado')).toHaveText('Factura C N° 51', { timeout: 10_000 })
  })

  // Relevamiento 8.3, ADR 0047, RN-21: pausar con un PIN = el mismo PUT por cuenta que Configuración.
  test('cobros recibidos: Pausar la facturación pide el PIN y pausa cada cuenta que factura sola', async ({ page }) => {
    await simularCobros(page, [cobroJSON(1)], [cuentaEstado(71, 'Mercado Pago Adán'), cuentaEstado(72, 'Mercado Pago Local')])
    const pedidos: Array<{ url: string; cuerpo: Record<string, unknown> }> = []
    let pausadas = false
    await page.route(/\/api\/cuentas-cobro(\?.*)?$/, (r) =>
      json(r, {
        cuentas: [
          cuentaCobroJSON(71, 'Mercado Pago Adán', pausadas ? { facturar_automatico: false, pausada: true } : {}),
          cuentaCobroJSON(72, 'Mercado Pago Local', pausadas ? { facturar_automatico: false, pausada: true } : {}),
          cuentaCobroJSON(73, 'Sin cobros', { ver_cobros: false }),
        ],
      }),
    )
    await page.route(/\/api\/cuentas-cobro\/\d+\/facturacion$/, (r) => {
      pedidos.push({ url: r.request().url(), cuerpo: r.request().postDataJSON() as Record<string, unknown> })
      return json(r, { cuenta: cuentaCobroJSON(71, 'x'), sin_cambios: false })
    })
    await irA(page, '#/cobros-recibidos', 'Cobros')
    const pausar = page.getByTestId('boton-pausar-facturacion')
    await expect(pausar).toHaveText('Pausar')
    await pausar.click()
    pausadas = true
    await confirmarPinCobros(page, 'Pausar la facturación automática')
    await expect(page.getByTestId('aviso-cobros')).toContainText('Facturación pausada.')
    expect(pedidos.map((p) => p.url.replace(/.*cuentas-cobro\//, ''))).toEqual(['71/facturacion', '72/facturacion'])
    for (const p of pedidos) expect(p.cuerpo).toMatchObject({ activo: false, rubro_id: 1 })
    await expect(pausar).toHaveText('Reanudar')
  })

  // Revisión F4 (8.3): si una cuenta falla a mitad, el aviso dice cuántas quedaron pausadas y cuáles no.
  test('cobros recibidos: pausar a medias avisa cuáles quedaron pausadas y cuáles no', async ({ page }) => {
    await simularCobros(page, [cobroJSON(1)], [cuentaEstado(71, 'Mercado Pago Adán'), cuentaEstado(72, 'Mercado Pago Local')])
    await page.route(/\/api\/cuentas-cobro(\?.*)?$/, (r) =>
      json(r, { cuentas: [cuentaCobroJSON(71, 'Mercado Pago Adán'), cuentaCobroJSON(72, 'Mercado Pago Local'), cuentaCobroJSON(74, 'MP Feria')] }),
    )
    await page.route(/\/api\/cuentas-cobro\/\d+\/facturacion$/, (r) =>
      r.request().url().endsWith('/71/facturacion')
        ? json(r, { cuenta: cuentaCobroJSON(71, 'x'), sin_cambios: false })
        : json(r, { error: { codigo: 'sin_conexion', mensaje: 'No hay conexión con el sistema.' } }, 503),
    )
    await irA(page, '#/cobros-recibidos', 'Cobros')
    await page.getByTestId('boton-pausar-facturacion').click()
    await confirmarPinCobros(page, 'Pausar la facturación automática')
    await expect(page.getByTestId('error-accion-cobro')).toContainText(
      'Se pausó la facturación de 1 de 3 cuentas (Mercado Pago Adán). Quedaron sin pausar: Mercado Pago Local y MP Feria.',
    )
    await expect(page.getByTestId('aviso-cobros')).toHaveCount(0)
  })

  // Revisión F4 (seguridad, RN-21): con el PIN bloqueado la ventana no deja reintentar; «Volver» sigue cerrando.
  test('PIN bloqueado: «Pausar» y el campo quedan deshabilitados y se puede cerrar', async ({ page }) => {
    await simularCobros(page, [cobroJSON(1)], [cuentaEstado(71, 'Mercado Pago Adán')])
    await page.route(/\/api\/cuentas-cobro(\?.*)?$/, (r) => json(r, { cuentas: [cuentaCobroJSON(71, 'Mercado Pago Adán')] }))
    let pedidos = 0
    await page.route(/\/api\/cuentas-cobro\/\d+\/facturacion$/, (r) => {
      pedidos++
      return json(r, { error: { codigo: 'pin_bloqueado', mensaje: 'Demasiados intentos. Probá en 5 minutos.' } }, 429)
    })
    await irA(page, '#/cobros-recibidos', 'Cobros')
    await page.getByTestId('boton-pausar-facturacion').click()
    const v = await confirmarPinCobros(page, 'Pausar la facturación automática')
    await expect(v.getByRole('alert')).toHaveText('Demasiados intentos. Probá en 5 minutos.')
    await expect(v.getByTestId('ventana-pin-aceptar')).toBeDisabled()
    await expect(v.getByTestId('ventana-pin-campo')).toHaveAttribute('readonly', '')
    expect(pedidos).toBe(1)
    await v.getByTestId('ventana-pin-volver').click()
    await expect(v).toHaveCount(0)
  })

  test.describe('facturación pendiente', () => {
    const comprobante = (id: number, p: Record<string, unknown> = {}) => ({
      id,
      venta_id: 80 + id,
      pago_id: id,
      cuit: '20300000011',
      punto_venta: 3,
      tipo_cbte: 11,
      numero: 40 + id,
      monto_centavos: 610_000,
      estado: 'PendienteCAE',
      intentos: 2,
      creado: haceMin(180),
      motivo: 'EN_TRAMITE',
      receptor: { doc_tipo: 96, doc_nro_enmascarado: '****1111', condicion_iva: 5 },
      rechazo: [],
      acciones: [],
      alerta: false,
      reintentable: false,
      ...p,
    })
    const LISTA = {
      alertas: 3,
      comprobantes: [
        comprobante(1, { reintentable: true }),
        comprobante(2, {
          estado: 'RechazadaARCA',
          motivo: 'RECHAZADO',
          monto_centavos: 830_000,
          rechazo: [{ codigo: '10015', mensaje: 'el DNI del cliente no es válido.' }],
          acciones: ['reenviar', 'descartar'],
        }),
        comprobante(3, { motivo: 'SERIE_TRABADA', acciones: ['destrabar'], reintentable: false }),
        comprobante(4, { intentos: 0, reintentable: false }),
      ],
      eventos: [
        { id: 11, evento: 'VentaFacturacionPedida', estado: 'ERROR', motivo: 'ERROR', venta_id: 86, intentos: 4, creado: haceMin(180), alerta: true },
        { id: 12, evento: 'VentaFacturacionPedida', estado: 'PENDIENTE', motivo: 'SIN_PUNTO_VENTA', venta_id: 87, intentos: 1, creado: haceMin(40), alerta: false },
      ],
      omitidos: [{ evento_id: 21, venta_id: 81, creado: haceMin(360), alerta: false }],
    }

    // RF-81: «Resolver» de un cobro con la factura rechazada abre esa factura, con su detalle; una que ya no está se avisa.
    test('Resolver: de Cobros recibidos a la factura rechazada', async ({ page }) => {
      await page.route(/\/api\/fiscal\/pendientes$/, (r) => json(r, LISTA))
      const cbte = { id: 2, estado: 'RechazadaARCA', numero: null, monto_centavos: 830_000, cobro_recibido_id: 1 }
      await simularCobros(page, [cobroJSON(1, { estado: 'AFacturar', comprobante: cbte })], [cuentaEstado(71, 'Mercado Pago Adán')])
      await irA(page, '#/cobros-recibidos', 'Cobros')
      await expect(page.getByTestId('fila-cobro-recibido')).toContainText('Factura rechazada por ARCA')
      await page.getByTestId('resolver-factura-cobro').click()
      const t = page.getByTestId('comprobante-pendiente-2')
      await expect(t).toHaveAttribute('aria-selected', 'true')
      await expect(page.getByTestId('rechazo-2')).toContainText('el DNI del cliente no es válido.')
      await expect(page.getByTestId('detalle-reenviar-2')).toBeVisible()
      await expect(page.getByTestId('aviso-factura-ausente')).toHaveCount(0)
      await page.goto('/#/facturacion-pendiente/999')
      await expect(page.getByTestId('aviso-factura-ausente')).toContainText('Esa factura ya no está pendiente.')
    })

    // 7.4 ADR 0045: estado con ícono y palabra, «Reintentar ahora» solo si es reintentable, detalle de la fila elegida.
    test('tabla del lienzo, Reintentar ahora (200 y 409) y detalle', async ({ page }) => {
      await page.route(/\/api\/fiscal\/pendientes$/, (r) => json(r, LISTA))
      const reintentos: string[] = []
      await page.route(/\/api\/fiscal\/pendientes\/\d+\/reintentar$/, (r) => {
        reintentos.push(r.request().url())
        return reintentos.length === 1
          ? json(r, { resultado: 'ADELANTADO' })
          : json(r, { error: { codigo: 'vencido', mensaje: 'Pasaron más de 5 días: hay que destrabarla con el PIN.' } }, 409)
      })
      await irA(page, '#/facturacion-pendiente', 'Facturas')

      const t1 = page.getByTestId('comprobante-pendiente-1')
      await expect(t1).toContainText('Factura C')
      await expect(t1).toContainText('Venta 81 ·')
      await expect(t1).toContainText('$6.100')
      await expect(page.getByTestId('motivo-1')).toHaveText('Reintentando: ARCA no respondió')
      await t1.click()
      await expect(page.getByTestId('datos-1')).toContainText('número reservado 0003-00000041')
      await expect(t1).toContainText('Punto de venta 3')
      await expect(page.getByTestId('datos-1')).toContainText('DNI ****1111 · Consumidor final')
      await expect(page.getByTestId('motivo-4')).toHaveText('En trámite: esperando a ARCA')
      await expect(page.getByTestId('reintentar-4')).toHaveCount(0)
      await expect(page.getByTestId('destrabar-3')).toHaveText('Destrabar')
      await expect(page.getByTestId('reintentar-3')).toHaveCount(0)
      // Eventos y omitidos van juntos en «Ventas sin factura».
      await page.getByTestId('pestana-sin').click()
      await expect(page.getByTestId('evento-pendiente-11')).toContainText('Falló y no se reintenta solo')
      await expect(page.getByTestId('evento-pendiente-12')).toContainText('El negocio no tiene punto de venta cargado')
      await expect(page.getByTestId('omitido-21')).toContainText('Faltan los datos del cliente')
      await page.getByTestId('pestana-facturas').click()

      const boton = page.getByTestId('reintentar-1')
      await boton.click()
      await expect(page.getByTestId('aviso-pendientes')).toContainText('Listo: se vuelve a mandar a ARCA apenas se pueda.')
      await boton.click()
      await expect(page.getByTestId('aviso-pendientes')).toContainText('Pasaron más de 5 días: hay que destrabarla con el PIN.')
      await expect(page.getByTestId('aviso-pendientes')).toHaveAttribute('data-tono', 'error')
      expect(reintentos).toHaveLength(2)

      // Rechazado: el texto de ARCA en la fila y en el detalle; Descartar, en el detalle.
      await expect(page.getByTestId('motivo-2')).toHaveText('Rechazada: el DNI del cliente no es válido')
      await expect(page.getByTestId('reenviar-2')).toHaveCount(0)
      await expect(page.getByTestId('descartar-2')).toHaveCount(0)
      await page.getByTestId('comprobante-pendiente-2').click()
      await expect(page.getByTestId('rechazo-2')).toHaveText('«el DNI del cliente no es válido.»')
      await expect(page.getByTestId('detalle-reenviar-2')).toHaveText('Corregir y reenviar')
      await page.getByTestId('descartar-2').click()
      const motivo = page.getByRole('dialog', { name: 'Descartar la factura' })
      await expect(motivo.getByTestId('motivo-seguir')).toHaveText('Descartar la factura')
      await page.keyboard.press('Escape')
      await expect(motivo).toHaveCount(0)
    })

    // ADR 0045: Destrabar pide motivo y PIN; si ARCA tiene otro, la comparación marca «≠ Distinto».
    test('Destrabar con conflicto y Reenviar con el cliente', async ({ page }) => {
      await page.route(/\/api\/fiscal\/pendientes$/, (r) => json(r, LISTA))
      await page.route(/\/api\/fiscal\/comprobantes\/3\/destrabar$/, (r) =>
        json(
          r,
          {
            error: {
              codigo: 'conflicto_arca',
              mensaje: 'ARCA tiene otro comprobante con ese número.',
              arca: { numero: 43, fecha_cbte: '2026-12-14', monto_centavos: 590_000, doc_tipo: 99, doc_nro_enmascarado: '0' },
              propio: { numero: 43, fecha_cbte: '2026-12-14', monto_centavos: 610_000, doc_tipo: 99, doc_nro_enmascarado: '0' },
            },
          },
          409,
        ),
      )
      await page.route(/\/api\/fiscal\/comprobantes\/2\/receptor$/, (r) => json(r, { doc_tipo: 96, doc_nro: '11111111', condicion_iva: 5 }))
      await irA(page, '#/facturacion-pendiente', 'Facturas')

      await page.getByTestId('destrabar-3').click()
      const motivo = page.getByRole('dialog', { name: 'Destrabar la factura' })
      await motivo.getByTestId('campo-motivo').fill('ARCA respondió tarde')
      await motivo.getByLabel('PIN del Dueño').fill(PIN_E2E)
      await motivo.getByTestId('motivo-seguir').click()
      const conflicto = page.getByRole('dialog', { name: 'ARCA tiene otra cosa con ese número' })
      await expect(conflicto).toBeVisible()
      const distinta = conflicto.locator('[data-difiere="si"]')
      await expect(distinta).toHaveCount(1)
      await expect(distinta).toContainText('Importe')
      await expect(distinta).toContainText('Distinto')
      await expect(conflicto.locator('[data-difiere="no"]')).toHaveCount(3)
      // El foco inicial no va a la acción de peligro: un Enter al abrir no destraba nada.
      await expect(conflicto.getByTestId('liberar-numero')).not.toBeFocused()
      await expect(conflicto.getByTestId('conflicto-inicio')).toBeFocused()
      await page.keyboard.press('Enter')
      await expect(conflicto).toBeVisible()
      await expect(conflicto.getByTestId('campo-motivo')).toHaveValue('ARCA respondió tarde')
      // I25: el número en ARCA solo se escribe con «Sí»; al volver a «No» se borra, no queda uno que se ignore.
      const numeroArca = conflicto.getByTestId('campo-numero-arca')
      await expect(numeroArca).toBeDisabled()
      await conflicto.getByTestId('ya-en-arca-si').check()
      await numeroArca.fill('44')
      await conflicto.getByTestId('ya-en-arca-no').check()
      await expect(numeroArca).toBeDisabled()
      await expect(numeroArca).toHaveValue('')
      await page.keyboard.press('Escape')
      await expect(conflicto).toHaveCount(0)

      await page.getByTestId('comprobante-pendiente-2').click()
      await page.getByTestId('detalle-reenviar-2').click()
      await confirmarPinGestion(page)
      const form = page.getByRole('dialog', { name: 'Corregir y reenviar' })
      await expect(form).toContainText('Factura C por $8.300 · venta 82')
      await expect(form.getByLabel('Número de documento')).toHaveValue('11.111.111')
      await expect(form.getByLabel('Documento', { exact: true })).toHaveValue('96')
      await expect(form.getByLabel('Condición frente al IVA')).toHaveValue('5')
      await expect(form.getByRole('button', { name: 'Reenviar a ARCA' })).toBeVisible()
      await form.getByRole('button', { name: 'Cerrar', exact: true }).click()
      await expect(form).toHaveCount(0)
    })

    // SIM-20261228 G2 (RF-38, RN-09): la que salió sin documento se reenvía igual, sin pedir uno.
    test('Reenviar una rechazada sin documento', async ({ page }) => {
      await page.route(/\/api\/fiscal\/pendientes$/, (r) => json(r, LISTA))
      await page.route(/\/api\/fiscal\/comprobantes\/2\/receptor$/, (r) => json(r, { doc_tipo: 99, doc_nro: '0', condicion_iva: 5 }))
      let cuerpo: { receptor?: unknown; motivo?: string } | null = null
      await page.route(/\/api\/fiscal\/comprobantes\/2\/reenviar$/, (r) => {
        cuerpo = r.request().postDataJSON() as typeof cuerpo
        return json(r, { id: 2, estado: 'PendienteCAE' })
      })
      await irA(page, '#/facturacion-pendiente', 'Facturas')
      await page.getByTestId('comprobante-pendiente-2').click()
      await page.getByTestId('detalle-reenviar-2').click()
      await confirmarPinGestion(page)
      const form = page.getByRole('dialog', { name: 'Corregir y reenviar' })
      await expect(form.getByLabel('Número de documento')).toHaveValue('')
      await form.getByTestId('campo-motivo').fill('ARCA estaba caída')
      await form.getByLabel('PIN del Dueño').fill(PIN_E2E)
      await form.getByRole('button', { name: 'Reenviar a ARCA' }).click()
      await expect(page.getByText('Se reenvió a ARCA.')).toBeVisible()
      expect(cuerpo).toMatchObject({ receptor: null, motivo: 'ARCA estaba caída' })
    })

    // Propuesta 0151: sin comprobantes trabados pero con ventas esperando, el panel de arriba lo dice.
    test('vacía con ventas esperando su factura', async ({ page }) => {
      await page.route(/\/api\/fiscal\/pendientes$/, (r) => json(r, { ...LISTA, alertas: 0, comprobantes: [] }))
      await irA(page, '#/facturacion-pendiente', 'Facturas')
      const panel = page.getByTestId('pendientes-vacio')
      await expect(panel).toContainText(/Hay (1 venta que todavía espera|\d+ ventas que todavía esperan) su factura\./)
      await expect(panel.getByTestId('ver-sin-factura')).toHaveText(/Ver (la venta|las \d+)/)
      await expect(panel).not.toContainText('Todas las facturas salieron.')
    })

    test('vacía', async ({ page }) => {
      await page.route(/\/api\/fiscal\/pendientes$/, (r) => json(r, { alertas: 0, comprobantes: [], eventos: [], omitidos: [] }))
      await irA(page, '#/facturacion-pendiente', 'Facturas')
      await expect(page.getByTestId('pendientes-vacio')).toContainText('Todas las facturas salieron.')
      // T-NUE-146 sacó la aclaración repetida: quedan el título y cuándo se revisó.
      await expect(page.getByTestId('pendientes-vacio')).toContainText(/Última revisión: Hoy \d{2}:\d{2}\./)
    })
  })
})
