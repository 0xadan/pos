// T-DIS-04, carril A — venta en curso (Pesable, Genérico, Producto nuevo, Cliente, Espera, Cancelar): los modales como el lienzo
// (docs/tareas/T-DIS-04/01-relevamiento.md §1–§6 y decisiones 1, 2 y 9 de ESTADO.md). Archivo del carril A: solo lo edita ese
// carril. Textos y ayudantes en e2e/ayudas.ts (solo lectura para los carriles).
// RF-01 RF-02 RF-21 RF-28 RF-29 RN-06 RN-15 RN-21 HU-02 HU-17 CP-01 CP-02 CP-38 CP-40 @PC-1
import { expect, test, type Page } from '@playwright/test'
import {
  ATAJOS_IMPORTE,
  ATAJOS_PESO,
  BOTON_AGREGAR,
  BOTON_CANCELAR_TICKET,
  BOTON_CREAR_PRODUCTO,
  BOTON_CREAR_Y_AGREGAR,
  BOTON_GUARDAR_EN_ESPERA,
  BOTON_RETOMAR,
  BOTON_VENDER_SIN_CLIENTE,
  EAN_COCA,
  ETIQUETA_POR_QUE,
  LABEL_GRAMOS,
  LABEL_NOMBRE,
  LABEL_PRECIO,
  MOTIVOS_CANCELAR,
  NOMBRE_ASIGNAR_A,
  TESTID_CERRAR_VENTANA,
  ORIGEN,
  PIN_E2E,
  PESTANAS_PESABLE,
  PLACEHOLDER_BUSCAR_CLIENTE,
  RE_CODIGO_INEXISTENTE,
  TITULO_CANCELAR_TICKET,
  TITULO_CLIENTE,
  TITULO_ESPERA,
  TITULO_GENERICO,
  TITULO_PESABLE,
  TITULO_PRODUCTO_NUEVO,
  abrirEmparejada,
  asegurarCocaCola,
  asegurarProducto,
  asegurarTurnoAbierto,
  contarTonosError,
  escanearConLector,
  esperarConectada,
  limpiarTicketSiExiste,
  teclearHumano,
  tonosError,
} from './ayudas'

test.describe.configure({ mode: 'serial' })

/** Pesable propio del carril (PLU libre: caja-ticket quiere el 101 sin usar). */
const SALAME = { nombre: 'Salame milán carril A', tipo: 'PESABLE', categoria: 'Fiambrería', plu: 377, precioKgCentavos: 1_000_000 } as const
const EAN_NUEVO_A = '7790000077701'
const SUFIJO = String(Date.now() % 100_000)

async function cajaLista(page: Page): Promise<void> {
  await contarTonosError(page)
  await abrirEmparejada(page)
  await asegurarTurnoAbierto(page)
  await asegurarCocaCola(page)
  await limpiarTicketSiExiste(page)
  await page.request.put('/api/caja/ticket/cliente', { headers: { Origin: ORIGEN }, data: { cliente_id: null } })
  await page.reload()
  await expect(page.getByTestId('resumen-turno')).toBeVisible()
  await esperarConectada(page)
  await expect(page.getByLabel('Código')).toBeFocused()
}

/** Escribe un código como persona y Enter (PLU, genérico o N*). */
async function teclearCodigo(page: Page, codigo: string): Promise<void> {
  await teclearHumano(page.getByLabel('Código'), codigo)
  await page.keyboard.press('Enter')
}

test('Pesable: pestañas, atajos, campo y recuadro (RN-06, RN-15)', async ({ page }) => {
  await cajaLista(page)
  await asegurarProducto(page, SALAME)
  await page.reload()
  await esperarConectada(page)

  await teclearCodigo(page, '377')
  const modal = page.getByRole('dialog', { name: TITULO_PESABLE(SALAME.nombre) })
  await expect(modal).toBeVisible()
  await expect(modal.getByRole('heading')).toContainText('$10.000 el kilo')
  await expect(modal.getByRole('tab')).toHaveText([...PESTANAS_PESABLE])
  await expect(modal.getByRole('tab', { name: PESTANAS_PESABLE[0] })).toHaveAttribute('aria-selected', 'true')
  const gramos = modal.getByLabel(LABEL_GRAMOS)
  await expect(gramos).toBeFocused()
  await expect(modal.getByTestId('atajo-valor')).toHaveText([...ATAJOS_PESO])
  await expect(modal.getByRole('button', { name: 'Cancelar (Esc)' })).toHaveCount(0)
  await expect(modal.getByTestId(TESTID_CERRAR_VENTANA)).toBeVisible()

  // Atajo 250 g → $2.500; el atajo no saca el foco del campo.
  await modal.getByTestId('atajo-valor').filter({ hasText: '250 g' }).click()
  await expect(gramos).toHaveValue('250')
  await expect(modal.getByTestId('vista-previa-pesable')).toHaveText('$2.500')
  await expect(gramos).toBeFocused()
  await teclearHumano(gramos, '0')
  await expect(gramos).toHaveValue('2.500')
  await expect(modal.getByTestId('vista-previa-pesable')).toHaveText('$25.000')
  await page.keyboard.press('Backspace')
  await page.keyboard.press('Backspace')
  await expect(gramos).toHaveValue('25')

  // RN-15: una lectura del lector en el recuadro se ignora con sonido de error y el campo queda igual.
  const antes = await tonosError(page)
  await escanearConLector(page, EAN_COCA)
  await expect.poll(() => tonosError(page)).toBeGreaterThan(antes)
  await expect(gramos).toHaveValue('25')
  await expect(modal).toBeVisible()

  // Tab pasa a «Por importe»: el importe calculado se ve con formato y el recuadro muestra los gramos.
  await page.keyboard.press('Tab')
  await expect(modal.getByRole('tab', { name: PESTANAS_PESABLE[1] })).toHaveAttribute('aria-selected', 'true')
  const importe = modal.getByLabel('Importe')
  await expect(importe).toBeFocused()
  await expect(importe).toHaveValue('$250')
  // Por importe no hay atajos (el lienzo no los dibuja).
  await expect(modal.getByTestId('atajo-valor')).toHaveCount(0)
  await importe.fill('')
  await teclearHumano(importe, '1000')
  await expect(importe).toHaveValue('$1.000')
  await expect(modal.getByTestId('vista-previa-pesable')).toHaveText('100 g')

  // RN-06: se manda el último editado (importe) aunque se vuelva a «Por peso».
  await modal.getByRole('tab', { name: PESTANAS_PESABLE[0] }).click()
  await expect(gramos).toHaveValue('100')
  await expect(modal.getByTestId('vista-previa-pesable')).toHaveText('$1.000')
  await modal.getByRole('button', { name: BOTON_AGREGAR, exact: true }).click()
  await expect(modal).toHaveCount(0)
  await expect(page.getByTestId('ticket-item')).toHaveCount(1)
  await expect(page.getByTestId('ticket-item').first()).toContainText('0,100 kg')
  await expect(page.getByTestId('ticket-total')).toHaveText('$1.000')
})

test('Genérico: título del lienzo, cantidad ×N y atajos (RF-28, CP-01)', async ({ page }) => {
  await cajaLista(page)

  await teclearCodigo(page, '02')
  let modal = page.getByRole('dialog', { name: TITULO_GENERICO('Pan'), exact: true })
  await expect(modal).toBeVisible()
  const campo = modal.getByLabel('Importe')
  await expect(campo).toBeFocused()
  await expect(modal.getByTestId('atajo-valor')).toHaveText([...ATAJOS_IMPORTE])
  await modal.getByTestId('atajo-valor').filter({ hasText: '$2.000' }).click()
  await expect(campo).toHaveValue('2.000')
  await page.keyboard.press('Backspace')
  await expect(campo).toHaveValue('200')
  await campo.fill('')
  await teclearHumano(campo, '1500')
  await expect(campo).toHaveValue('1.500')
  await page.keyboard.press('Enter')
  await expect(modal).toHaveCount(0)
  await expect(page.getByTestId('ticket-total')).toHaveText('$1.500')

  // Con multiplicador la cantidad lo dice y el importe se multiplica.
  await teclearCodigo(page, '3*02')
  modal = page.getByRole('dialog', { name: TITULO_GENERICO('Pan'), exact: true })
  await expect(modal).toBeVisible()
  await expect(modal.getByLabel('Cantidad')).toHaveValue('3')
  await modal.getByTestId('atajo-valor').filter({ hasText: '$500' }).click()
  await modal.getByRole('button', { name: BOTON_AGREGAR, exact: true }).click()
  await expect(modal).toHaveCount(0)
  await expect(page.getByTestId('ticket-total')).toHaveText('$3.000')
})

test('Producto nuevo: código leído editable por el lector, nombre y precio en fila (CP-02, CP-38)', async ({ page }) => {
  await cajaLista(page)
  await page.request.get(`/api/productos`)

  await escanearConLector(page, EAN_NUEVO_A)
  await expect(page.getByText(RE_CODIGO_INEXISTENTE)).toBeVisible()
  await page.getByRole('button', { name: BOTON_CREAR_PRODUCTO, exact: true }).click()
  const modal = page.getByRole('dialog', { name: TITULO_PRODUCTO_NUEVO, exact: true })
  await expect(modal).toBeVisible()
  const codigo = modal.getByLabel('Código leído')
  await expect(codigo).toHaveValue(EAN_NUEVO_A)
  const nombre = modal.getByLabel(LABEL_NOMBRE, { exact: true })
  await expect(nombre).toBeFocused()
  await expect(modal.getByLabel('Marca (opcional)')).toHaveCount(0)
  await expect(modal.getByLabel('Costo', { exact: true })).toBeVisible()
  await expect(modal.getByText('La foto, el proveedor y el stock se completan después en Productos.')).toHaveCount(0) // lienzo 64be: sin la nota del pie

  // RN-15: con el modal de código, una lectura reemplaza el código y el foco sigue en Nombre.
  await escanearConLector(page, `${EAN_NUEVO_A.slice(0, -1)}2`)
  await expect(codigo).toHaveValue(`${EAN_NUEVO_A.slice(0, -1)}2`)
  await codigo.fill(EAN_NUEVO_A)
  await nombre.click()
  await teclearHumano(nombre, `Galletitas A${SUFIJO}`)
  const precio = modal.getByLabel(LABEL_PRECIO, { exact: true })
  await precio.click()
  await teclearHumano(precio, '1850')
  await expect(precio).toHaveValue('1.850')
  await expect(modal.getByLabel('Categoría').locator('option:checked')).toHaveText('General')
  await modal.getByRole('button', { name: BOTON_CREAR_Y_AGREGAR, exact: true }).click()
  await expect(modal).toHaveCount(0)
  await expect(page.getByTestId('ticket-item').first()).toContainText(`Galletitas A${SUFIJO}`)
  await expect(page.getByTestId('ticket-total')).toHaveText('$1.850')
})

// CP-13 RF-12 ADR 0021: con el EAN encontrado (adaptador falso) completa el nombre y el foco pasa a Costo.
test('Producto nuevo: CP-13 con EAN encontrado el foco pasa a Precio', async ({ page }) => {
  await cajaLista(page)
  // La e2e corre sin redondeo (servidor.sh): acá se prende el de $50 para ver que el alta rápida redondea como la ficha.
  const ponerRedondeo = async (centavos: number) => {
    const { flags } = (await (await page.request.get('/api/configuracion')).json()) as { flags: { huella: string; valores: object } }
    const r = await page.request.put('/api/configuracion/flags', {
      headers: { Origin: ORIGEN },
      data: { huella: flags.huella, pin: PIN_E2E, valores: { ...flags.valores, redondeo_precio_multiplo_centavos: centavos } },
    })
    expect(r.status(), await r.text()).toBe(200)
  }
  await ponerRedondeo(5000)
  try {
    await altaRapidaConMargen(page)
  } finally {
    await ponerRedondeo(0)
  }
})

async function altaRapidaConMargen(page: Page): Promise<void> {
  await escanearConLector(page, '7790000000010')
  await expect(page.getByText(RE_CODIGO_INEXISTENTE)).toBeVisible()
  await page.getByRole('button', { name: BOTON_CREAR_PRODUCTO, exact: true }).click()
  const modal = page.getByRole('dialog', { name: TITULO_PRODUCTO_NUEVO, exact: true })
  await expect(modal.getByLabel(LABEL_NOMBRE, { exact: true })).toHaveValue('Galletitas de agua 300 g')
  await expect(modal.getByLabel(LABEL_PRECIO, { exact: true })).toBeFocused()
  const costo = modal.getByLabel('Costo', { exact: true })
  await costo.click()
  await teclearHumano(costo, '900')
  await expect(costo).toHaveValue('900')
  // RF-40 (M236): 12,5 % es 12,5 %, no 125 %. El precio va al múltiplo de redondeo ($50), como en la ficha.
  const margen = modal.getByLabel('Margen', { exact: true })
  await margen.click()
  await margen.press('ControlOrMeta+a')
  await teclearHumano(margen, '12,5')
  await expect(margen).toHaveValue('12,5')
  await expect(modal.getByLabel(LABEL_PRECIO, { exact: true })).toHaveValue('1.000')
  await expect(modal.getByTestId('rapido-cuenta')).toContainText('Pediste 12,5 %; queda 11,1 %.')
  await page.keyboard.press('Escape')
  await expect(modal).toHaveCount(0)
}

test('Cliente: deudores primero, búsqueda por teléfono y «Crear y asignar» (RF-21, decisión 9)', async ({ page }) => {
  await cajaLista(page)
  const crear = async (nombre: string, telefono: string, limite: number, saldo: number): Promise<void> => {
    const r = await page.request.post('/api/clientes', {
      headers: { Origin: ORIGEN },
      data: { nombre, telefono, doc_nro: null, limite_centavos: limite, saldo_inicial_centavos: saldo },
    })
    expect(r.status(), await r.text()).toBe(201)
  }
  await crear(`Alba Carril${SUFIJO}`, `11400${SUFIJO}`, 0, 0)
  await crear(`Zoe Carril${SUFIJO}`, `11500${SUFIJO}`, 5_000_000, 1_250_000)

  await page.keyboard.press('w')
  const modal = page.getByRole('dialog', { name: TITULO_CLIENTE, exact: true })
  await expect(modal).toBeVisible()
  const buscar = modal.getByPlaceholder(PLACEHOLDER_BUSCAR_CLIENTE)
  await expect(buscar).toBeFocused()
  await teclearHumano(buscar, `Carril${SUFIJO}`)
  const filas = modal.getByTestId('cliente-opcion')
  await expect(filas).toHaveCount(2)
  // Zoe debe: va primero aunque el orden alfabético diga Alba.
  await expect(filas.nth(0)).toContainText(`Zoe Carril${SUFIJO}`)
  await expect(filas.nth(0)).toContainText('Límite $50.000')
  await expect(filas.nth(0)).toContainText('Debe $12.500')
  await expect(filas.nth(1)).toContainText('Fiado sin tope')
  await expect(filas.nth(1)).toContainText('Al día')
  await expect(modal.getByRole('button', { name: NOMBRE_ASIGNAR_A })).toHaveText(`Asignar a Zoe Carril${SUFIJO}`)
  await page.keyboard.press('ArrowDown')
  await expect(modal.getByRole('button', { name: NOMBRE_ASIGNAR_A })).toHaveText(`Asignar a Alba Carril${SUFIJO}`)

  // Búsqueda por teléfono.
  await buscar.fill('')
  await teclearHumano(buscar, `11500${SUFIJO}`)
  await expect(filas).toHaveCount(1)
  await expect(filas.first()).toContainText(`Zoe Carril${SUFIJO}`)

  // Alta en la misma ventana: «Cliente nuevo» y «Crear y asignar».
  const alta = modal.getByTestId('cliente-alta')
  const nuevoNombre = alta.getByLabel('Cliente nuevo: nombre')
  await nuevoNombre.click()
  await teclearHumano(nuevoNombre, `Nuevo Carril${SUFIJO}`)
  // T-DIS-04 F4 (RN-15): una lectura en el nombre o el teléfono no los ensucia ni guarda el cliente.
  const altas: string[] = []
  page.on('request', (r) => {
    if (r.method() === 'POST' && new URL(r.url()).pathname === '/api/clientes') altas.push(r.url())
  })
  for (const campo of [nuevoNombre, alta.getByLabel('Teléfono')]) {
    const valor = await campo.inputValue()
    await campo.focus()
    await page.waitForTimeout(150)
    const antes = await tonosError(page)
    await escanearConLector(page, '7790001000017')
    await expect.poll(() => tonosError(page)).toBeGreaterThan(antes)
    await expect(campo).toHaveValue(valor)
  }
  await page.waitForTimeout(300)
  expect(altas).toEqual([])
  await nuevoNombre.focus()
  await page.waitForTimeout(150)
  await page.keyboard.press('Enter')
  await expect(modal).toHaveCount(0)
  await expect(page.getByTestId('cliente-ticket')).toContainText(`Nuevo Carril${SUFIJO}`)

  // «Vender sin cliente» lo saca.
  await page.keyboard.press('w')
  await expect(modal).toBeVisible()
  await modal.getByRole('button', { name: BOTON_VENDER_SIN_CLIENTE }).click()
  await expect(modal).toHaveCount(0)
  await expect(page.getByTestId('cliente-ticket')).toHaveCount(0)
})

test('Espera: guardar el actual, filas del lienzo y «Retomar» por fila (RF-02)', async ({ page }) => {
  await cajaLista(page)
  await escanearConLector(page, EAN_COCA)
  await expect(page.getByTestId('ticket-total')).toHaveText('$1.500')

  await page.keyboard.press('q')
  const modal = page.getByRole('dialog', { name: TITULO_ESPERA })
  await expect(modal).toBeVisible()
  // Guarda el actual (como F3) y cierra la ventana (propuesta 0138); al volver a abrirla está en la lista.
  await modal.getByRole('button', { name: BOTON_GUARDAR_EN_ESPERA }).click()
  await expect(page.getByTestId('ticket-item')).toHaveCount(0)
  await expect(modal).toHaveCount(0)
  await page.keyboard.press('q')
  await expect(modal).toBeVisible()
  const fila = modal.getByTestId('espera-fila').filter({ hasText: '1 artículo · Coca-Cola 2.25L' }).first()
  await expect(fila).toBeVisible()
  await expect(fila).toContainText('$1.500')
  await expect(modal.getByRole('button', { name: BOTON_GUARDAR_EN_ESPERA })).toHaveCount(0)
  await fila.getByRole('button', { name: BOTON_RETOMAR, exact: true }).click()
  await expect(modal).toHaveCount(0)
  await expect(page.getByTestId('ticket-total')).toHaveText('$1.500')
})

test('Cancelar: frase con artículos y total, motivos sin preelegir y «Otro» obligatorio (HU-17, RN-21)', async ({ page }) => {
  await cajaLista(page)
  await escanearConLector(page, EAN_COCA)
  await escanearConLector(page, EAN_COCA)
  await expect(page.getByTestId('ticket-total')).toHaveText('$3.000')

  await page.keyboard.press('F11')
  const modal = page.getByRole('dialog', { name: TITULO_CANCELAR_TICKET, exact: true })
  await expect(modal).toBeVisible()
  // Cuenta unidades (dos escaneos), no renglones.
  await expect(modal).toContainText('Se borran los 2 artículos ($3.000).')
  await expect(modal.getByText(ETIQUETA_POR_QUE, { exact: true })).toBeVisible()
  const pildoras = modal.getByRole('radio')
  await expect(pildoras).toHaveCount(MOTIVOS_CANCELAR.length)
  for (const m of MOTIVOS_CANCELAR) await expect(modal.getByRole('radio', { name: m })).not.toBeChecked()
  const boton = modal.getByRole('button', { name: BOTON_CANCELAR_TICKET, exact: true })
  await expect(boton).toBeDisabled()

  // Enter sin motivo: error y sonido; 2 elige «Error de carga».
  const antes = await tonosError(page)
  await page.keyboard.press('Enter')
  await expect(modal.getByRole('alert')).toHaveText('Elegí por qué se cancela.')
  await expect.poll(() => tonosError(page)).toBeGreaterThan(antes)
  await page.keyboard.press('2')
  await expect(modal.getByRole('radio', { name: MOTIVOS_CANCELAR[1] })).toBeChecked()
  await expect(boton).toBeEnabled()

  // «Otro» pide escribirlo.
  await modal.getByRole('radio', { name: MOTIVOS_CANCELAR[2] }).click()
  const motivo = modal.getByLabel('Motivo')
  await expect(motivo).toBeFocused()
  await page.keyboard.press('Enter')
  await expect(modal.getByRole('alert')).toHaveText('Escribí el motivo.')
  await teclearHumano(motivo, 'Se fue sin pagar')
  await page.keyboard.press('Enter')
  await expect(modal).toHaveCount(0)
  await expect(page.getByTestId('ticket-item')).toHaveCount(0)
})
