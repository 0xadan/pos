// Ayudas de Playwright (make test-e2e). El backend lo levanta el webServer de
// playwright.config.ts con e2e/servidor.sh: binario con -tags e2e, datos en
// una carpeta temporal, 127.0.0.1:7171 y `pos-server e2e-semilla` con
// POS_E2E_PIN = PIN_E2E. Las specs comparten ese backend: reemparejar
// invalida la cookie de los otros contextos, por eso el config tiene que
// correr con workers: 1 (sin fullyParallel). T-PC1-08 (a).
//
// Desde T-PC1-09 (decisión 11): el inicio es la vista de caja
// (views/CajaPC.svelte, git mv de Inicio.svelte) con el título «Caja», con o
// sin turno abierto. Solo caja-apertura.spec.ts abre turno (corre primero por
// orden alfabético y en modo serial); las demás specs ven la caja con o sin
// turno según el orden, por eso esperan el título y no un texto de estado.
//
// Textos y roles que asumen las specs (plan T-PC1-08 a, "Frontend"):
//   Emparejar.svelte: campo con etiqueta "PIN" (type=password, inputmode=numeric)
//                     y botón "Emparejar"; el error muestra el mensaje del backend.
//   CajaPC.svelte:    título (heading) "Caja" (T-PC1-09).
//   IndicadorConexion: sin texto cuando anda bien (T-DIS-02); "Sin conexión con el sistema" cuando falla.
//
// Desde T-PC1-11 (RN-15, plan "Plan de pruebas", convención Playwright): la
// caja distingue el lector por velocidad (ráfaga a menos de
// lector_umbral_ms = 50 ms terminada en Enter, ≥ 4 caracteres). Las specs
// simulan el lector con escanearConLector (5 ms entre teclas + Enter) y a la
// persona con teclearHumano (120 ms entre teclas) o fill(); escribir de un
// tirón 4 o más caracteres + Enter sería una lectura.
import { readFileSync } from 'node:fs'
import { join } from 'node:path'
import { expect, type Locator, type Page } from '@playwright/test'

export const PIN_E2E = process.env.POS_E2E_PIN ?? '7391'
// Puerto del backend e2e: 7171, o el que fija e2e/paralelo.sh para cada parte
// (POS_E2E_PUERTO), que corre con su propio backend y su carpeta temporal.
export const PUERTO_E2E = Number(process.env.POS_E2E_PUERTO ?? 7171)
export const ORIGEN = `http://127.0.0.1:${PUERTO_E2E}`
export const ORIGEN_WS = `ws://127.0.0.1:${PUERTO_E2E}`

export const TXT_SIN_CONEXION = 'Sin conexión con el sistema'
// T-DIS-05 tanda 3: textos del lienzo de la caja (aviso de código inexistente, estado vacío, búsqueda).
/** «No existe el código N.» (el aviso agrega «No se agregó nada al ticket.»). */
export const TXT_CODIGO_INEXISTENTE = (codigo: string): string => `No existe el código ${codigo}.`
/** Cualquier «No existe el código N.» (para las specs que no conocen el código). */
export const RE_CODIGO_INEXISTENTE = /No existe el código \d+\./
export const TXT_NADA_AGREGADO = 'No se agregó nada al ticket.'
export const BOTON_CREAR_PRODUCTO = 'Crear producto'
export const BOTON_CERRAR_AVISO = 'Cerrar aviso'
export const BOTON_BUSCAR = 'Buscar'
export const BOTON_REIMPRIMIR = 'Reimprimir'
export const TXT_ESCANEA_EMPEZAR = 'Escaneá un producto para empezar otra venta'
export const TXT_PLACEHOLDER_CODIGO = 'Escaneá o escribí un código'

/**
 * Espera la conexión en vivo: el indicador no dice nada cuando anda bien (T-DIS-02, decisión 4), así
 * que se espera el atributo `data-estado="conectado"` del indicador (condición positiva).
 */
export async function esperarConectada(page: Page): Promise<void> {
  await expect(page.locator('[data-testid="indicador-conexion"]').first()).toHaveAttribute('data-estado', 'conectado')
}

/**
 * Entra a Gestión con el botón de la cabecera de la caja (T-DIS-15: va directo a la última pantalla visitada, por
 * defecto Productos, sin panel) y toca `nombre` en la barra lateral. El enlace puede traer el contador pegado.
 */
export async function irAGestion(page: Page, nombre: string): Promise<void> {
  const barra = page.getByRole('navigation', { name: 'Gestión', exact: true })
  // Si ya se está dentro de Gestión (p. ej. después de un `goto` a una pantalla), no hay botón de la caja que tocar.
  if (!(await barra.isVisible())) await page.getByRole('button', { name: 'Gestión' }).click()
  await expect(barra).toBeVisible()
  const enlace = barra.getByRole('link', { name: new RegExp(`^${nombre}`) })
  await enlace.click()
  await expect(enlace).toHaveAttribute('aria-current', 'page')
}

/** Título de la vista de caja (con o sin turno abierto). T-PC1-09. */
export function tituloCaja(page: Page): Locator {
  return page.getByRole('heading', { name: 'Caja', exact: true })
}

export interface OpcionesEmparejar {
  /**
   * T-PC4-04: por defecto `GET /api/salud/avisos` responde `{avisos: []}`, porque la semilla trae un certificado que
   * vence en 29 días y todo backend e2e tendría el aviso `CERTIFICADO_POR_VENCER` (ensucia el Z y la banda de las demás
   * specs). Con `saludReal: true` no se intercepta: es el backend real el que contesta.
   */
  saludReal?: boolean
}

export async function emparejar(page: Page, pin = PIN_E2E, opciones: OpcionesEmparejar = {}): Promise<void> {
  if (!opciones.saludReal) await page.route('**/api/salud/avisos', (ruta) => ruta.fulfill({ json: { avisos: [] } }))
  await page.getByLabel('PIN').fill(pin)
  await page.getByRole('button', { name: 'Emparejar' }).click()
}

/** Abre la interfaz sin sesión, empareja y espera la caja conectada. */
export async function abrirEmparejada(page: Page, opciones: OpcionesEmparejar = {}): Promise<void> {
  await page.goto('/')
  await expect(page.getByRole('button', { name: 'Emparejar' })).toBeVisible()
  await emparejar(page, PIN_E2E, opciones)
  await expect(tituloCaja(page)).toBeVisible()
  await esperarConectada(page)
  await esperarLetra(page)
}

/**
 * Espera a que Inter termine de cargar (T-DIS-07): las medidas de las specs no dependen de que el cambio
 * de letra (swap) llegue a mitad de la prueba.
 */
export async function esperarLetra(page: Page): Promise<void> {
  await page.evaluate(async () => {
    await document.fonts.load('400 16px Inter')
    await document.fonts.ready
  })
}

/** Milisegundos entre teclas del lector simulado (muy por debajo de 50 ms). */
export const MS_LECTOR = 5
/** Milisegundos entre teclas de una persona (muy por encima de 50 ms). */
export const MS_HUMANO = 120

/**
 * Simula una lectura del lector: `codigo` a 5 ms por tecla y Enter enseguida,
 * sobre el elemento que tenga el foco. Devuelve performance.now() justo antes
 * del Enter (para medir RNF-01 desde el Enter). RN-15. T-PC1-11.
 */
export async function escanearConLector(page: Page, codigo: string): Promise<number> {
  await page.keyboard.type(codigo, { delay: MS_LECTOR })
  const t = performance.now()
  await page.keyboard.press('Enter')
  return t
}

/** Escribe `texto` en `loc` como una persona (120 ms entre teclas). T-PC1-11. */
export async function teclearHumano(loc: Locator, texto: string): Promise<void> {
  await loc.pressSequentially(texto, { delay: MS_HUMANO })
}

/**
 * Cuenta los tonos de error (RF-31): audio.error() usa osciladores
 * 'sawtooth'. Llamar antes de page.goto. Lee el total con tonosError(page).
 * T-PC1-11.
 */
export async function contarTonosError(page: Page): Promise<void> {
  await page.addInitScript(() => {
    const w = window as unknown as { __tonosError: number }
    w.__tonosError = 0
    const original = OscillatorNode.prototype.start
    OscillatorNode.prototype.start = function (this: OscillatorNode, ...args: [number?]) {
      if (this.type === 'sawtooth') w.__tonosError++
      return original.apply(this, args)
    }
  })
}

export async function tonosError(page: Page): Promise<number> {
  return page.evaluate(() => (window as unknown as { __tonosError?: number }).__tonosError ?? 0)
}

/**
 * Cuenta los tonos de aviso positivo (RF-80, CP-51): audio.ok() usa
 * osciladores 'sine'. Llamar antes de page.goto. Lee el total con tonosOk(page).
 */
export async function contarTonosOk(page: Page): Promise<void> {
  await page.addInitScript(() => {
    const w = window as unknown as { __tonosOk: number }
    w.__tonosOk = 0
    const original = OscillatorNode.prototype.start
    OscillatorNode.prototype.start = function (this: OscillatorNode, ...args: [number?]) {
      if (this.type === 'sine') w.__tonosOk++
      return original.apply(this, args)
    }
  })
}

export async function tonosOk(page: Page): Promise<number> {
  return page.evaluate(() => (window as unknown as { __tonosOk?: number }).__tonosOk ?? 0)
}

// --- Datos de caja compartidos por las specs de caja (T-PC1-10, movidos acá en T-PC1-11) ---

export const EAN_COCA = '7790895000997'

/** Abre el turno por API si no hay (con $20.000) y espera el resumen. T-PC1-10. */
export async function asegurarTurnoAbierto(page: Page): Promise<void> {
  const res = await page.request.get('/api/caja/turno')
  expect(res.status()).toBe(200)
  const data = (await res.json()) as { turno: null | { id: number } }
  if (data.turno === null) {
    const ap = await page.request.post('/api/caja/turno/apertura', {
      headers: { Origin: ORIGEN },
      data: { fondo_fijo_centavos: 2_000_000 },
    })
    expect(ap.status()).toBe(201)
    await page.reload()
    await expect(tituloCaja(page)).toBeVisible()
    await esperarConectada(page)
  }
  await expect(page.getByTestId('resumen-turno')).toBeVisible()
}

/** Abre el menú «Más» de la barra del ticket y elige una opción por su id (T-DIS-02): 'sena', 'envase', 'devolver-sena-envase', 'recargo', 'descuento', 'cancelar-ticket'. */
export async function abrirMas(page: Page, id: 'sena' | 'envase' | 'devolver-sena-envase' | 'recargo' | 'descuento' | 'cancelar-ticket'): Promise<void> {
  await page.getByTestId('boton-mas').click()
  // Lienzo 00f4: «Descuento o recargo» y «Seña o envase» son una entrada cada una; la solapa o el radio se elige adentro.
  const entrada = id === 'recargo' || id === 'descuento' ? 'ajuste' : id === 'cancelar-ticket' ? id : 'sena-envase'
  await page.getByTestId('menu-mas').getByTestId(`menu-item-${entrada}`).click()
  if (id === 'descuento') await page.getByRole('dialog').getByRole('tab', { name: 'Descuento' }).click()
  if (id === 'envase') await page.getByRole('dialog').getByRole('radio', { name: 'Envase' }).click()
  if (id === 'devolver-sena-envase') await page.getByRole('dialog').getByRole('tab', { name: 'Devolver' }).click()
}

/** Alterna la marca de factura con «Más › Factura en efectivo» (lienzo 64be: el botón «Factura» salió de la barra; la tecla C sigue). */
export async function alternarFacturaConMenu(page: Page): Promise<void> {
  await page.getByTestId('boton-mas').click()
  await page.getByTestId('menu-mas').getByTestId('menu-item-factura-efectivo').click()
}

/** La fila del último ítem agregado (fondo amarillo, `data-ultimo`). T-DIS-02. */
export const filaUltimo = (page: Page): Locator => page.locator('[data-testid="ticket-item"][data-ultimo="true"]')

/** Vacía el ticket en curso con Supr por API. T-PC1-10. */
export async function limpiarTicketSiExiste(page: Page): Promise<void> {
  for (;;) {
    const r = await page.request.get('/api/caja/ticket')
    if (r.status() !== 200) return
    const data = (await r.json()) as {
      venta: null | { items: Array<{ id: number }>; facturar_manual?: boolean }
    }
    if (!data.venta) return
    if (data.venta.items.length === 0) {
      // La venta vaciada conserva la marca de factura (C): se apaga para que no la herede el próximo ticket.
      if (data.venta.facturar_manual) {
        await page.request.put('/api/caja/ticket/factura', { headers: { Origin: ORIGEN }, data: { facturar: false } })
      }
      return
    }
    const item = data.venta.items[0]
    const s = await page.request.post(`/api/caja/ticket/items/${item.id}/supr`, {
      headers: { Origin: ORIGEN },
    })
    expect(s.status()).toBe(200)
  }
}

/** Da de alta «Coca-Cola 2.25L» ($1.500, EAN_COCA) si no existe. T-PC1-10. */
/**
 * RF-13, CP-74: dar de alta un producto deja su etiqueta pendiente («Producto nuevo»).
 * Las pruebas que cuentan lo que suma la cola parten de una cola sin la del producto,
 * así que la descartan.
 */
export async function descartarEtiquetasPendientesDe(page: Page, nombre: string): Promise<void> {
  const r = await page.request.get('/api/etiquetas?estado=PENDIENTE')
  expect(r.status()).toBe(200)
  for (const e of ((await r.json()) as Array<{ id: number; nombre: string }>).filter((x) => x.nombre === nombre)) {
    const d = await page.request.post(`/api/etiquetas/${e.id}/descartar`, { headers: { Origin: ORIGEN } })
    expect(d.status()).toBe(204)
  }
}

export async function asegurarCocaCola(page: Page): Promise<void> {
  const catsRes = await page.request.get('/api/categorias')
  expect(catsRes.status()).toBe(200)
  const cats = (await catsRes.json()) as Array<{ id: number; nombre: string }>
  const general = cats.find((c) => c.nombre === 'General') ?? cats[0]

  const prodsRes = await page.request.get('/api/productos')
  expect(prodsRes.status()).toBe(200)
  const prods = (await prodsRes.json()) as Array<{ id: number; nombre: string }>
  const existente = prods.find((p) => p.nombre === 'Coca-Cola 2.25L')
  if (existente) return

  const creado = await page.request.post('/api/productos', {
    headers: { Origin: ORIGEN },
    data: {
      referencia: null,
      nombre: 'Coca-Cola 2.25L',
      marca: null,
      categoria_id: general.id,
      proveedor_id: null,
      tipo: 'NORMAL',
      codigo_generico: null,
      plu: null,
      costo_centavos: 95_000,
      precio_venta_centavos: 150_000,
      precio_kg_centavos: null,
      margen_estimado_pb: null,
    },
  })
  expect(creado.status()).toBe(201)
  const prod = (await creado.json()) as { id: number }
  const cod = await page.request.post(`/api/productos/${prod.id}/codigos`, {
    headers: { Origin: ORIGEN },
    data: {
      codigo: EAN_COCA,
      unidades_por_pack: 1,
      precio_pack_centavos: null,
    },
  })
  expect([201, 409]).toContain(cod.status())
}

// --- Productos de prueba con marca, referencia, códigos y packs (T-PC1-13) ---
//
// RF-01 (búsqueda A/M/B), RF-30 (consultor V), RF-34 (pack), RF-63 (pesable),
// CP-25 (M + "Rexona" muestra resultados). asegurarProducto da de alta por la
// API del catálogo un producto si no hay uno activo con ese nombre (o, si es
// PESABLE, con ese PLU) y le agrega los códigos que falten (409 = ya estaba).
// Devuelve el id. Plan T-PC1-13 ("Datos"). T-PC1-13.

export interface CodigoE2E {
  codigo: string
  /** 1 = unidad (por defecto); > 1 = pack. */
  unidadesPorPack?: number
  precioPackCentavos?: number | null
}

export interface ProductoE2E {
  nombre: string
  marca?: string | null
  referencia?: string | null
  /** NORMAL por defecto. */
  tipo?: 'NORMAL' | 'PESABLE'
  /** Nombre de la categoría (por defecto «General»). */
  categoria?: string
  /** Precio de venta (NORMAL). */
  precioCentavos?: number
  /** Precio por kilo (PESABLE). */
  precioKgCentavos?: number
  /** PLU 100–399 (PESABLE). */
  plu?: number | null
  codigos?: CodigoE2E[]
}

interface ProductoListadoE2E {
  id: number
  nombre: string
  plu: number | null
  activo: boolean
}

export async function asegurarProducto(page: Page, p: ProductoE2E): Promise<number> {
  const tipo = p.tipo ?? 'NORMAL'
  const prodsRes = await page.request.get(`/api/productos?tipo=${tipo}`)
  expect(prodsRes.status()).toBe(200)
  const prods = (await prodsRes.json()) as ProductoListadoE2E[]
  const existente = prods.find((x) => x.activo && (tipo === 'PESABLE' ? x.plu === p.plu : x.nombre === p.nombre))
  let id = existente?.id
  if (id === undefined) {
    const catsRes = await page.request.get('/api/categorias')
    expect(catsRes.status()).toBe(200)
    const cats = (await catsRes.json()) as Array<{ id: number; nombre: string }>
    const cat = cats.find((c) => c.nombre === (p.categoria ?? 'General'))
    if (!cat) throw new Error(`categoría no encontrada: ${p.categoria ?? 'General'}`)
    const precio = tipo === 'PESABLE' ? (p.precioKgCentavos ?? 0) : (p.precioCentavos ?? 0)
    const creado = await page.request.post('/api/productos', {
      headers: { Origin: ORIGEN },
      data: {
        referencia: p.referencia ?? null,
        nombre: p.nombre,
        marca: p.marca ?? null,
        categoria_id: cat.id,
        proveedor_id: null,
        tipo,
        codigo_generico: null,
        plu: tipo === 'PESABLE' ? (p.plu ?? null) : null,
        costo_centavos: Math.floor(precio / 2),
        precio_venta_centavos: tipo === 'NORMAL' ? precio : null,
        precio_kg_centavos: tipo === 'PESABLE' ? precio : null,
        margen_estimado_pb: null,
      },
    })
    expect(creado.status(), await creado.text()).toBe(201)
    id = ((await creado.json()) as { id: number }).id
  }
  for (const c of p.codigos ?? []) {
    const r = await page.request.post(`/api/productos/${id}/codigos`, {
      headers: { Origin: ORIGEN },
      data: {
        codigo: c.codigo,
        unidades_por_pack: c.unidadesPorPack ?? 1,
        precio_pack_centavos: c.precioPackCentavos ?? null,
      },
    })
    expect([201, 409]).toContain(r.status())
  }
  return id
}

/** CP-25: «Rexona Desodorante Aerosol», marca Rexona, ref. 9110, $3.200. */
export const PRODUCTO_REXONA: ProductoE2E = {
  nombre: 'Rexona Desodorante Aerosol',
  marca: 'Rexona',
  referencia: '9110',
  precioCentavos: 320_000,
  codigos: [{ codigo: '7791293000011' }],
}
/** Orden alfabético sin acentos: Mañanita < Mate Playadito < Rosamonte. */
export const PRODUCTO_YERBA_MANANITA: ProductoE2E = {
  nombre: 'Yerba Mañanita 500 g',
  referencia: '9103',
  precioCentavos: 230_000,
  codigos: [{ codigo: '7790387015324' }],
}
export const PRODUCTO_YERBA_PLAYADITO: ProductoE2E = {
  nombre: 'Yerba Mate Playadito 1 kg',
  marca: 'Playadito',
  referencia: '9101',
  precioCentavos: 450_000,
  codigos: [{ codigo: '7793704000928' }],
}
export const PRODUCTO_YERBA_ROSAMONTE: ProductoE2E = {
  nombre: 'Yerba Rosamonte 500 g',
  marca: 'Rosamonte',
  referencia: '9102',
  precioCentavos: 280_000,
  codigos: [{ codigo: '7790411001507' }],
}
/** RF-34: unidad $1.000 (EAN_CERVEZA) y pack x6 a $5.000 (EAN_CERVEZA_PACK). */
export const EAN_CERVEZA = '7792799000011'
export const EAN_CERVEZA_PACK = '7792799000028'
export const PRODUCTO_CERVEZA: ProductoE2E = {
  nombre: 'Cerveza Quilmes lata 473',
  referencia: '4730',
  precioCentavos: 100_000,
  codigos: [{ codigo: EAN_CERVEZA }, { codigo: EAN_CERVEZA_PACK, unidadesPorPack: 6, precioPackCentavos: 500_000 }],
}
/** HU-02: PLU 101 Jamón cocido $12.000/kg en Fiambrería (darlo de baja al terminar: caja-ticket lo quiere libre). */
export const PRODUCTO_JAMON: ProductoE2E = {
  nombre: 'Jamón cocido',
  tipo: 'PESABLE',
  categoria: 'Fiambrería',
  plu: 101,
  precioKgCentavos: 1_200_000,
}

// --- Impresora falsa (T-PC1-17) ---
//
// RF-39 RF-47 CP-04: el backend e2e corre con POS_IMPRESORA=falso y escribe los
// bytes ESC/POS en <POS_DIR_DATOS>/impresora-falsa.bin (se crea en el primer
// envío y se agrega). POS_E2E_TMP la fija playwright.config.ts y servidor.sh
// la usa como carpeta temporal.

export function rutaImpresoraFalsa(): string {
  const tmp = process.env.POS_E2E_TMP
  if (!tmp) throw new Error('POS_E2E_TMP no está definida (la fija playwright.config.ts)')
  return join(tmp, 'pos-e2e-datos', 'impresora-falsa.bin')
}

/** Bytes impresos hasta ahora (vacío si todavía no se imprimió nada). */
export function leerImpresoraFalsa(): Buffer {
  try {
    return readFileSync(rutaImpresoraFalsa())
  } catch (e) {
    if ((e as NodeJS.ErrnoException).code === 'ENOENT') return Buffer.alloc(0)
    throw e
  }
}

/** CUIT sembrado por e2e-semilla con certificado vigente: único que emite contra el WSFE falso. */
export const CUIT_FACTURABLE = '20300000011'

/**
 * Deja un CUIT listo para facturar (domicilio, inicio, IIBB, punto de venta 3, categoría C).
 * Sin punto de venta una venta con pago digital no se puede devolver (409 falta_punto_venta).
 */
export async function prepararCuitFacturable(page: Page, cuit: string = CUIT_FACTURABLE): Promise<void> {
  const g = await page.request.put(`/api/fiscal/cuits/${cuit}`, {
    headers: { Origin: ORIGEN },
    data: { domicilio: 'Belgrano 123, Rosario', inicio_actividades: '2019-03-01', iibb: '901-123456-7', punto_venta: 3, categoria: 'C', pin: PIN_E2E },
  })
  if (g.status() !== 200) throw new Error(`No se pudo preparar el CUIT ${cuit}: ${g.status()} ${await g.text()}`)
}

/** Espera por API a que la venta tenga `cantidad` facturas (tipo 11) con CAE. */
export async function esperarFacturasConCae(page: Page, ventaId: number, cantidad: number): Promise<void> {
  await expect
    .poll(
      async () => {
        const r = await page.request.get(`/api/fiscal/comprobantes?venta_id=${ventaId}`)
        if (r.status() !== 200) return -1
        const j = (await r.json()) as Array<{ tipo_cbte: number; cae: string | null }>
        return j.filter((c) => c.tipo_cbte === 11 && c.cae).length
      },
      { timeout: 20_000 },
    )
    .toBe(cantidad)
}

// --- Cobro (T-DIS-03, tanda 1): los atajos pasan a <kbd> ocultos y el nombre accesible deja de llevarlos ---

/** Botones del pie del cobro por testid (el nombre accesible ya no lleva «(Enter)», «(Esc)» ni «(P)»). */
export const TESTID_CONFIRMAR_COBRO = 'boton-confirmar-cobro'
/** Botón punteado que despliega los medios para sumar al cobro (T-DIS-03, tanda 5). */
export const NOMBRE_SUMAR_MEDIO = 'Pagar solo una parte'
export const TESTID_CERRAR_COBRO = 'marco-cobro-cerrar'
/** Nombre de «Cancelar» y de «Confirmar e imprimir» sin atajo (RegExp: el <kbd> oculto no cuenta). */
export const NOMBRE_CANCELAR_COBRO = /^Cancelar\b/
export const NOMBRE_CONFIRMAR_IMPRIMIR = /^Confirmar e imprimir\b|^Cobrar e imprimir\b/

// T-DIS-05, tanda 1: textos y pasos del cobro que las tandas siguientes van a cambiar, en un solo lugar.
/** Nombre accesible del diálogo de cobro («Cobrar», como el lienzo; exacto para no confundirlo con otros «Cobrar…»). */
export const TITULO_COBRO = /^Cobrar$/
/** Campo «Recibido en efectivo» del cobro (el del cobro de cuenta sigue siendo «Efectivo recibido»: tanda 6). */
export const LABEL_RECIBIDO = 'Recibido en efectivo'
export type MedioCobro = 'EFECTIVO' | 'TRANSFERENCIA' | 'QR' | 'TARJETA' | 'FIADO'
const TECLA_MEDIO: Record<MedioCobro, string> = { EFECTIVO: 'Alt+1', TRANSFERENCIA: 'Alt+2', QR: 'Alt+3', TARJETA: 'Alt+4', FIADO: 'Alt+5' }
/**
 * Elige el medio en el cobro abierto con Alt+1…Alt+5 (T-DIS-05, decisión 13: los dígitos solos siempre
 * escriben el monto; el medio se cambia con Alt+N, ↑/↓ o tocándolo).
 */
export async function elegirMedio(page: Page, medio: MedioCobro): Promise<void> {
  await page.keyboard.press(TECLA_MEDIO[medio])
}
/** Elige la cuenta de cobro dentro de un panel del cobro (hoy un `<select>` «Cuenta de cobro»). */
export async function elegirCuenta(panel: Locator, id: number | string): Promise<void> {
  // T-DIS-05, tanda 5: chips role="radio" (hasta 4 cuentas) o <select> (más de 4) en data-campo="cuenta".
  const campo = panel.locator('[data-campo="cuenta"]')
  await expect(campo).toBeVisible()
  if ((await campo.evaluate((el) => el.tagName)) === 'SELECT') {
    await campo.selectOption(String(id))
    return
  }
  const chip = campo.locator(`[role="radio"][data-cuenta-id="${id}"]`)
  await chip.click()
  await expect(chip).toHaveAttribute('aria-checked', 'true')
}

/** Id de la cuenta elegida en un panel del cobro (chip marcado o valor del <select>); '' si no hay. */
export async function cuentaElegida(panel: Locator): Promise<string> {
  const campo = panel.locator('[data-campo="cuenta"]')
  if ((await campo.evaluate((el) => el.tagName)) === 'SELECT') return campo.inputValue()
  const marcado = campo.locator('[role="radio"][aria-checked="true"]')
  return (await marcado.count()) === 1 ? ((await marcado.getAttribute('data-cuenta-id')) ?? '') : ''
}
// T-DIS-05, tanda 6 (cobro de cuenta Alt+W como el lienzo): textos y pasos del cobro de cuenta.
/** Nombre accesible del diálogo. */
export const TITULO_COBRO_CC = 'Cobrar deuda'
/** Campo grande del monto («Paga ahora», como el lienzo; antes «Monto a cobrar»). */
export const LABEL_PAGA_AHORA = 'Paga ahora'
/** Campo del efectivo que entrega el cliente (no está en el lienzo; se conserva para el vuelto). */
export const LABEL_RECIBIDO_CC = 'Efectivo recibido'
/** Botón verde del pie: el nombre accesible es «Cobrar $X» (antes «Cobrar deuda»). */
export const TESTID_COBRAR_CC = 'cobro-cc-confirmar'
export const NOMBRE_COBRAR_CC = /^Cobrar \$/
export type MedioCC = 'EFECTIVO' | 'TRANSFERENCIA' | 'QR' | 'TARJETA'

/** Elige el cliente con «Cambiar» → buscador → el deudor. */
export async function elegirClienteCC(modal: Locator, id: number | string): Promise<void> {
  await modal.getByRole('button', { name: 'Cambiar', exact: true }).click()
  await modal.getByTestId(`cc-deudor-${id}`).click()
}

/** Elige el medio con los chips «Con». */
export async function elegirMedioCC(modal: Locator, medio: MedioCC): Promise<void> {
  await modal.getByTestId(`cc-medio-${medio}`).click()
}

/** Elige la cuenta de cobro con sus chips. */
export async function elegirCuentaCC(modal: Locator, id: number | string): Promise<void> {
  await modal.getByTestId(`cc-cuenta-${id}`).click()
}

// --- T-DIS-04 (modales de la caja como el lienzo). Definidas TODAS en la tanda 0: los carriles A–D solo las leen. ---
// Los modales pierden «Cancelar (Esc)» y el «(Enter)» de los botones: se cierran con la ✕ del marco común
// (components/marco/MarcoModal.svelte) y el nombre accesible es el texto del lienzo.

/** ✕ del marco común (el cobro conserva «Cerrar» y su testid `marco-cobro-cerrar`). */
export const NOMBRE_CERRAR_MODAL = 'Volver a la caja'
export const TESTID_CERRAR_MODAL = 'marco-modal-cerrar'

// Ventanita del PIN del Dueño (decisión 3; lienzo PIN): G, descuento, devolución y devolución de seña/envase.
export const TITULO_VENTANA_PIN = 'PIN del Dueño'
/** Campo real (invisible, con foco) de la ventanita: lo usan `fill` y el teclado físico. */
export const LABEL_PIN = 'PIN del Dueño'
export const NOMBRE_ACEPTAR_PIN = 'Aceptar'
export const TESTID_VENTANA_PIN = 'ventana-pin'
/** Renglones «para qué es» de la ventanita (decisión 9). */
export const PIN_PARA_CAJON = { para: 'Para', que: 'abrir el cajón' }
export const PIN_PARA_DESCUENTO = { para: 'Para hacer un', que: 'descuento al ticket' }
export const PIN_PARA_SENA = { para: 'Para devolver', que: 'la seña' }
export const PIN_PARA_ENVASE = { para: 'Para devolver', que: 'el envase' }
/** T-PC4-02: las ventanas de la CAJA pintan una sola línea [data-testid="ventana-pin-linea"] (dibujos PinDueno*). */
export const LINEA_PIN_CAJON = 'Abrir el cajón'
export const LINEA_PIN_DESCUENTO = 'Descuento al ticket'
export const LINEA_PIN_SENA = 'Devolver la seña'
export const LINEA_PIN_ENVASE = 'Devolver el envase'
/** «Para devolver» / «$4.500» (Devolución; el importe sale del modal). */
export const PIN_PARA_DEVOLUCION = { para: 'Para devolver' }

/** La ventanita abierta (dialog «PIN del Dueño»). */
export function ventanaPin(page: Page): Locator {
  return page.getByRole('dialog', { name: TITULO_VENTANA_PIN })
}

/**
 * Escribe el PIN en la ventanita y lo acepta. `como`: 'teclado' (fill + Enter, que llega por la caja como en
 * el uso real) o 'pantalla' (teclas del teclado en pantalla + «Aceptar»). No espera que se cierre: con un
 * PIN incorrecto la ventanita queda abierta con el error (role="alert"). Devuelve la ventanita.
 */
export async function ingresarPin(page: Page, pin: string = PIN_E2E, como: 'teclado' | 'pantalla' = 'teclado'): Promise<Locator> {
  const v = ventanaPin(page)
  await expect(v).toBeVisible()
  const campo = v.getByLabel(LABEL_PIN)
  await expect(campo).toBeFocused()
  if (como === 'teclado') {
    await campo.fill(pin)
    await page.keyboard.press('Enter')
  } else {
    for (const d of pin) await v.getByTestId('ventana-pin-teclado').locator(`[data-tecla="${d}"]`).click()
    await v.getByRole('button', { name: NOMBRE_ACEPTAR_PIN, exact: true }).click()
  }
  return v
}

// Carril A — venta en curso.
/** Pesable: el título es el nombre del producto (sin PLU). */
export const TITULO_PESABLE = (nombre: string): string => nombre
export const PESTANAS_PESABLE = ['Por peso', 'Por importe'] as const
export const LABEL_GRAMOS = 'Gramos'
export const ATAJOS_PESO = ['100 g', '250 g', '500 g', '1 kg'] as const
/** Genérico: «Fiambres · importe libre», con «· ×N» si hay multiplicador. */
export const TITULO_GENERICO = (nombre: string, multiplicador = 1): string =>
  multiplicador > 1 ? `${nombre} · importe libre · ×${multiplicador}` : `${nombre} · importe libre`
export const ATAJOS_IMPORTE = ['$500', '$1.000', '$2.000'] as const
export const BOTON_AGREGAR = 'Agregar'
export const TITULO_PRODUCTO_NUEVO = 'Producto nuevo'
export const BOTON_CREAR_Y_AGREGAR = 'Crear y agregar al ticket'
export const LABEL_NOMBRE = 'Nombre'
export const LABEL_PRECIO = 'Precio'
export const ETIQUETA_RUBRO = 'Rubro'
export const TITULO_CLIENTE = 'Cliente de la venta'
export const PLACEHOLDER_BUSCAR_CLIENTE = 'Buscá por nombre o teléfono'
export const BOTON_NUEVO_CLIENTE = '+ Nuevo cliente'
export const BOTON_VENDER_SIN_CLIENTE = 'Vender sin cliente'
/** «Asignar a María Gómez». */
export const NOMBRE_ASIGNAR_A = /^Asignar a /
export const TITULO_ESPERA = 'Tickets en espera'
export const BOTON_RETOMAR = 'Retomar'
export const BOTON_GUARDAR_EN_ESPERA = 'Guardar el actual en espera'
export const TITULO_CANCELAR_TICKET = '¿Cancelar el ticket?'
export const BOTON_CANCELAR_TICKET = 'Cancelar ticket'
export const ETIQUETA_POR_QUE = '¿Por qué?'
export const MOTIVOS_CANCELAR = ['El cliente no lo lleva', 'Error de carga', 'Otro'] as const

// Carril B — dinero y PIN.
export const TITULO_AJUSTE = 'Ajuste del ticket'
export const PESTANAS_AJUSTE = ['Recargo', 'Descuento'] as const
export const MODOS_AJUSTE = ['Porcentaje', 'Importe'] as const
/** Ajuste por ítem (desvío declarado: solo con una línea elegida). */
export const ALCANCES_AJUSTE = ['Todo el ticket', 'Solo la línea'] as const
export const LABEL_CUANTO = 'Cuánto'
export const BOTON_APLICAR_DESCUENTO = /^Aplicar descuento( · PIN)?$/
export const BOTON_APLICAR_RECARGO = 'Aplicar recargo'
export const TITULO_MOVIMIENTO = 'Movimiento de caja'
export const PESTANAS_MOVIMIENTO = ['Retiro', 'Ingreso'] as const
export const LABEL_IMPORTE = 'Importe'
export const ETIQUETA_MOTIVO = 'Motivo'
export const MOTIVOS_RETIRO = ['Pago de un servicio', 'Cambio', 'Otro'] as const
export const MOTIVOS_INGRESO = ['Cambio', 'Aporte del Dueño', 'Otro'] as const
/** «Retirar $5.000» / «Ingresar $5.000». */
export const NOMBRE_RETIRAR = /^Retirar$/ // lienzo 64be: sin importe en el botón
export const NOMBRE_INGRESAR = /^Ingresar \$/
export const TITULO_PAGO_PROVEEDOR = 'Pago a proveedor'
export const BOTON_NUEVO_PROVEEDOR = '+ Nuevo'
export const BOTON_CAMBIAR = 'Cambiar'
export const LABEL_FACTURA_PROVEEDOR = 'Factura del proveedor (opcional)'
/** «Pagar $45.000». */
export const NOMBRE_PAGAR = /^Pagar \$/
export const TITULO_ABRIR_TURNO = 'Abrí el turno para vender'
export const LABEL_FONDO_FIJO = '¿Con cuánto efectivo arranca el cajón?'
export const ATAJOS_FONDO = ['$10.000', '$20.000', '$30.000'] as const
/** «Abrir turno» (botón del modal de fondo fijo; lienzo 00f4). */
export const NOMBRE_ABRIR_TURNO_CON = /^Abrir turno$/
export const TITULO_SENA_ENVASE = 'Seña o envase'
export const PESTANAS_SENA_ENVASE = ['Agregar', 'Devolver'] as const
export const TIPOS_SENA_ENVASE = ['Seña', 'Envase'] as const
export const LABEL_CANTIDAD = 'Cantidad'
export const LABEL_DESCRIPCION_OPCIONAL = 'Descripción (opcional)'
/** «Agregar seña de $2.000» / «Agregar envase de $500». */
export const NOMBRE_AGREGAR_SENA_ENVASE = /^Agregar (seña|envase) de \$/
/** «Devolver $2.000 · PIN» (Seña/Envase y Devolución). */
export const NOMBRE_DEVOLVER_CON_PIN = /^Devolver \$.* · PIN$/
/** Nota de los modales que abren el cajón. */
export const TXT_SE_ABRE_EL_CAJON = 'Se abre el cajón al registrarlo.'

// Carril C — cierres e informe.
export const TITULO_DECLARACION = /contá el efectivo/i // F2: «Contá el efectivo del cajón»; Z, paso 1: «Cerrar el turno · 1 de 2: contá el efectivo»
export const BOTON_DECLARAR = 'Declarar'
export const BOTON_SEGUIR = 'Seguir'
/** F2, paso 2: resultado después de declarar. */
export const TITULO_ARQUEO = 'Resultado del arqueo'
/** Frase del backup que usan las specs que la cargan por API (el Cierre Z ya no la pide, T-PC6-14). */
export const FRASE_BACKUP_E2E = 'frase-backup-e2e'
/** Filas del conteo por billete (lienzo + $5.000, $200 y $100, decisión 7). */
export const DENOMINACIONES = ['$20.000', '$10.000', '$5.000', '$2.000', '$1.000', '$500', '$200', '$100', 'Monedas'] as const
export const TITULO_CIERRE_Z = /2 de 2: revisá y cerrá|Turno cerrado/ // el mismo diálogo, antes y después de cerrar
export const BOTON_CERRAR_TURNO = 'Cerrar el turno'
export const BOTON_SOLO_IMPRIMIR_X = 'Imprimir sin cerrar'
export const TITULO_CIERRE_X = 'Cómo va el turno'
export const BOTON_IMPRIMIR = 'Imprimir'
export const TITULO_REIMPRIMIR_CIERRE = 'Cierres'
export const TITULO_INFORME = 'Informe de ventas'
export const PESTANAS_INFORME = ['Por día', 'Por medio', 'Por producto', 'Por rubro'] as const
export const BOTON_DESCARGAR_CSV = 'Descargar planilla'
/** Píldoras de período del Informe y de Ventas (components/marco/PildorasPeriodo; decisión 8). */
export const PILDORAS_PERIODO = ['Hoy', 'Ayer', 'Esta semana'] as const
export const BOTON_OTRO_RANGO = 'Otro rango'
/** Elige «Otro rango» y escribe Desde / Hasta (AAAA-MM-DD). `id` = el de PildorasPeriodo ('informe' o 'ventas'). */
export async function elegirOtroRango(modal: Locator, id: string, desde: string, hasta: string): Promise<void> {
  const desdeCampo = modal.locator(`#${id}-desde`)
  if (!(await desdeCampo.isVisible())) await modal.getByTestId(`${id}-otro-rango`).click()
  await desdeCampo.fill(desde)
  await modal.locator(`#${id}-hasta`).fill(hasta)
}

// Carril D — consultas y ayuda.
export const TITULO_VENTAS = 'Consultar ventas'
export const PLACEHOLDER_BUSCAR_VENTA = 'Número o importe'
export const BOTON_REIMPRIMIR_TICKET_FACTURA = 'Reimprimir ticket y factura'
export const BOTON_DEVOLVER_PRODUCTOS = 'Devolver productos'
export const BOTON_ANULAR_VENTA = 'Anular venta'
/** «Devolver de la venta 0086» (número con 4 dígitos). */
export const TITULO_DEVOLUCION = (numero: number): string => `Devolver de la venta ${String(numero).padStart(4, '0')}`
export const MOTIVOS_DEVOLUCION = ['Vencido o en mal estado', 'Se equivocó', 'Otro'] as const
export const TITULO_CONSULTOR = 'Consultar precio'
export const LABEL_CODIGO_O_NOMBRE = 'Código o nombre'
export const TITULO_ETIQUETAS = 'Etiquetas'
export const BOTON_QUITAR_DE_LA_LISTA = 'Quitar de la lista'
/** «Imprimir 3 etiquetas» / «Imprimir 1 etiqueta». */
export const NOMBRE_IMPRIMIR_ETIQUETAS = /^Imprimir \d+ etiquetas?$/
export const TITULO_AYUDA = 'Teclas de la caja'
export const TEMAS_AYUDA = ['Venta', 'Cobro y panel', 'Turno y dinero', 'Otros'] as const

// --- T-DIS-06 (pantallas de gestión como el lienzo). Definidas TODAS en la tanda 0: los carriles A–D solo las leen. ---
// Marco común (components/gestion/MarcoGestion): barra lateral «Gestión» con «Volver a la caja» y las seis pantallas
// (enlaces con data-testid `nav-gestion-<id>` y contador `contador-nav-<id>`), cabecera con h1 y, en Configuración,
// la sub-navegación «Secciones» (una sección por vez, en la ruta #/configuracion/<id>). El PIN de gestión es la
// ventanita de la caja (ver `ventanaPin` e `ingresarPin` más arriba; Enter acepta, Esc cancela).

/** Enlace verde de la barra lateral (también el que usaban las pantallas como «Volver a caja»). */
export const NOMBRE_VOLVER_A_LA_CAJA = 'Ir a la caja'
export const TESTID_VOLVER_A_LA_CAJA = 'volver-a-la-caja'
export const TEXTO_SESION_GESTION = 'Sesión: Dueño'

export type PantallaGestionE2E = 'hoy' | 'productos' | 'ofertas' | 'etiquetas' | 'clientes' | 'compras' | 'cobros-recibidos' | 'facturacion-pendiente' | 'conciliacion' | 'informes' | 'asistente' | 'configuracion'

/** Las once pantallas (T-PC5-01 suma «Ofertas» después de Productos), en el orden de la barra lateral (tres grupos con rótulo, T-DIS-09): texto del menú, h1 de hoy y ruta. */
export const PANTALLAS_GESTION: ReadonlyArray<{ id: PantallaGestionE2E; texto: string; ruta: string }> = [
  { id: 'hoy', texto: 'Hoy', ruta: '#/hoy' }, // lienzo 64be: primera del menú del Dueño (el Cajero no la ve)
  { id: 'productos', texto: 'Productos', ruta: '#/productos' },
  { id: 'clientes', texto: 'Clientes', ruta: '#/clientes' },
  { id: 'ofertas', texto: 'Ofertas', ruta: '#/ofertas' },
  { id: 'etiquetas', texto: 'Etiquetas', ruta: '#/etiquetas' },
  { id: 'compras', texto: 'Compras', ruta: '#/compras' },
  { id: 'cobros-recibidos', texto: 'Cobros recibidos', ruta: '#/cobros-recibidos' },
  { id: 'facturacion-pendiente', texto: 'Facturas pendientes', ruta: '#/facturacion-pendiente' },
  { id: 'conciliacion', texto: 'Conciliación', ruta: '#/conciliacion' },
  { id: 'informes', texto: 'Informes', ruta: '#/informes' },
  { id: 'asistente', texto: 'Asistente', ruta: '#/asistente' },
  { id: 'configuracion', texto: 'Configuración', ruta: '#/configuracion' },
]

/** Subrutas que reemplazan las pestañas (relevamiento c.3). Los carriles agregan la ficha `#/productos/<id>`, etc. */
export const RUTA_GESTION = {
  productos: '#/productos',
  productosAumento: '#/productos/aumento',
  productosCategorias: '#/productos/categorias',
  etiquetas: '#/etiquetas',
  productosNuevo: '#/productos/nuevo',
  producto: (id: number | string): string => `#/productos/${id}`,
  ofertas: '#/ofertas',
  ofertasNueva: '#/ofertas/nueva',
  oferta: (id: number | string): string => `#/ofertas/${id}`,
  clientes: '#/clientes',
  cliente: (id: number | string): string => `#/clientes/${id}`,
  compras: '#/compras',
  comprasNueva: '#/compras/nueva',
  comprasProveedores: '#/compras/proveedores',
  compra: (id: number | string): string => `#/compras/${id}`,
  cobrosRecibidos: '#/cobros-recibidos',
  facturacionPendiente: '#/facturacion-pendiente',
  configuracion: (seccion: SeccionConfiguracionE2E = 'comercio'): string => `#/configuracion/${seccion}`,
} as const

export type SeccionConfiguracionE2E =
  | 'comercio'
  | 'impresora'
  | 'impresion'
  | 'balanza'
  | 'caja-y-teclas'
  | 'genericos'
  | 'fiado'
  | 'precios-y-stock'
  | 'cuentas-de-cobro'
  | 'cobros-recibidos'
  | 'facturacion'
  | 'tope-anual'
  | 'pin'
  | 'usuarios'
  | 'backup'
  | 'asistente-e-ia'
  | 'diagnostico'

/**
 * Las 17 secciones de Configuración (T-DIS-10: cuatro grupos, «Opciones» repartida), en el orden del menú; «Usuarios» solo la ve el Dueño verificado.
 * `region`: nombre accesible de la región que muestra HOY esa sección. Las llaves de «Caja y teclas» y «Cuentas de cobro» van en tarjetas
 * (`flags-caja`, `flags-cobros`) dentro de esas secciones.
 */
export const SECCIONES_CONFIGURACION: ReadonlyArray<{ id: SeccionConfiguracionE2E; texto: string; region: string; madre?: SeccionConfiguracionE2E; enlace?: string; en?: SeccionConfiguracionE2E }> = [
  // Lienzo 64be: 11 secciones. Comercio, Impresora, Impresión y Balanza son una sola, «Local y equipos» (id `comercio`);
  // las tres últimas siguen como alias (`en`) para las pruebas que las nombran: abren esa misma sección.
  { id: 'comercio', texto: 'Local y equipos', region: 'Local y equipos' },
  { id: 'impresora', texto: 'Impresora', region: 'Local y equipos', en: 'comercio' },
  { id: 'impresion', texto: 'Impresión', region: 'Local y equipos', en: 'comercio' },
  { id: 'balanza', texto: 'Balanza', region: 'Local y equipos', en: 'comercio' },
  { id: 'caja-y-teclas', texto: 'Caja y teclas', region: 'Atajos' },
  { id: 'genericos', texto: 'Genéricos', region: 'Genéricos' },
  { id: 'fiado', texto: 'Fiado', region: 'Fiado' },
  { id: 'precios-y-stock', texto: 'Precios y stock', region: 'Precios y stock' },
  { id: 'cuentas-de-cobro', texto: 'Cuentas de cobro', region: 'Cuentas de cobro' },
  // Lienzo 00f4: 14 secciones en el menú; estas tres son pantallas secundarias que se abren desde su sección (`madre`, por el `enlace`).
  { id: 'cobros-recibidos', texto: 'Cobros recibidos', region: 'Cobros recibidos', madre: 'cuentas-de-cobro', enlace: 'ir-cobros-recibidos' },
  { id: 'facturacion', texto: 'Facturación y tope', region: 'CUITs' },
  { id: 'tope-anual', texto: 'Tope anual', region: 'Tope anual', madre: 'facturacion', enlace: 'ir-tope-anual' },
  { id: 'pin', texto: 'PIN del Dueño', region: 'PIN del Dueño', madre: 'usuarios', enlace: 'usuario-cambiar-pin-dueno' },
  { id: 'usuarios', texto: 'Usuarios y PIN', region: 'Usuarios' },
  { id: 'backup', texto: 'Copias de seguridad', region: 'Copias de seguridad' },
  { id: 'asistente-e-ia', texto: 'Asistente e IA', region: 'Asistente e IA' },
  { id: 'diagnostico', texto: 'Diagnóstico', region: 'Diagnóstico' },
]

/** Barra lateral de gestión. */
export function barraGestion(page: Page): Locator {
  return page.getByRole('navigation', { name: 'Gestión', exact: true })
}

/** Va a una pantalla de gestión tocando la barra lateral (hay que estar ya en gestión). */
export async function irAPantallaGestion(page: Page, id: PantallaGestionE2E): Promise<void> {
  await page.getByTestId(`nav-gestion-${id}`).click()
  await expect(page.getByTestId(`nav-gestion-${id}`)).toHaveAttribute('aria-current', 'page')
}

/** «Volver a la caja» de la barra lateral; espera el título de la caja. */
export async function volverALaCaja(page: Page): Promise<void> {
  await page.getByTestId(TESTID_VOLVER_A_LA_CAJA).click()
  await expect(tituloCaja(page)).toBeVisible()
}

/** Sub-navegación de Configuración. */
export function seccionesConfiguracion(page: Page): Locator {
  return page.getByRole('navigation', { name: 'Secciones', exact: true })
}

/** Elige una sección de Configuración (por id o por texto del menú) y espera que se vea. */
export async function irASeccionConfiguracion(page: Page, seccion: SeccionConfiguracionE2E | string): Promise<void> {
  const s = SECCIONES_CONFIGURACION.find((x) => x.id === seccion || x.texto === seccion)
  if (!s) throw new Error(`Sección de Configuración desconocida: ${seccion}`)
  const destino = s.en ?? s.id
  const menu = s.madre ?? destino
  await page.getByTestId(`secciones-configuracion-${menu}`).click()
  await expect(page.getByTestId(`secciones-configuracion-${menu}`)).toHaveAttribute('aria-current', 'page')
  await expect(page.getByTestId('seccion-configuracion')).toHaveAttribute('data-seccion', menu)
  if (s.enlace) await page.getByTestId(s.enlace).click()
  await expect(page.getByTestId('seccion-configuracion')).toHaveAttribute('data-seccion', destino)
}

/** Sección de Configuración que muestra la región de hoy (`region` de SECCIONES_CONFIGURACION). */
export function seccionDeRegion(region: string): SeccionConfiguracionE2E {
  const s = SECCIONES_CONFIGURACION.find((x) => x.region === region)
  if (!s) throw new Error(`Región de Configuración desconocida: ${region}`)
  return s.id
}

/** Desde la caja (menú Gestión) o desde Gestión (barra lateral): Configuración y, si se pide, una sección. */
export async function irAConfiguracion(page: Page, seccion?: SeccionConfiguracionE2E | string): Promise<void> {
  // Ya en Gestión (segunda sección de una misma prueba) se entra por la barra lateral.
  if (await page.getByTestId('barra-gestion').isVisible()) await page.getByTestId('nav-gestion-configuracion').click()
  else await irAGestion(page, 'Configuración')
  await expect(page.getByRole('heading', { name: 'Configuración', exact: true, level: 1 })).toBeVisible()
  if (seccion !== undefined) await irASeccionConfiguracion(page, seccion)
}

/**
 * PIN del Dueño en gestión: la misma ventanita que la caja. Escribe el PIN y acepta (Enter por defecto o el
 * teclado en pantalla). No espera que se cierre (con PIN incorrecto queda abierta con role="alert").
 */
export async function confirmarPinGestion(page: Page, pin: string = PIN_E2E, como: 'teclado' | 'pantalla' = 'teclado'): Promise<Locator> {
  return ingresarPin(page, pin, como)
}

/** Cierra la ventanita del PIN sin enviar (✕). */
export async function cancelarPinGestion(page: Page): Promise<void> {
  await ventanaPin(page).getByTestId('ventana-pin-cerrar').click()
  await expect(ventanaPin(page)).toHaveCount(0)
}

/** T-DIS-07 (D8): rótulo del botón de cobros recibidos en la caja (la ventana y Gestión conservan «Cobros recibidos»). */
export const TXT_BOTON_COBROS = 'Cobros recibidos'

/**
 * T-PC4-04: el Cierre Z ya no cierra el modal solo: queda en «Turno cerrado» hasta «Listo» (RF-20, RF-58).
 * Espera ese estado y toca «Listo»; el modal se va y la caja recarga el turno.
 */
export async function terminarZ(z: Locator): Promise<void> {
  await expect(z.getByTestId('cierre-cerrado')).toBeVisible()
  await z.getByRole('button', { name: 'Listo', exact: true }).click()
  await expect(z).toHaveCount(0)
}

// --- Turno por API (T-PC4-08: compartido con caja-cierre.spec.ts y notas-turno.spec.ts) ---

export async function turnoAbiertoId(page: Page): Promise<number | null> {
  const r = await page.request.get('/api/caja/turno')
  expect(r.status()).toBe(200)
  const data = (await r.json()) as { turno: null | { id: number } }
  return data.turno?.id ?? null
}

/** Cierra por API el turno abierto (si hay) con el contado igual al esperado. */
export async function cerrarTurnoPorAPI(page: Page): Promise<void> {
  if ((await turnoAbiertoId(page)) === null) return
  const pv = await page.request.post('/api/caja/turno/cierre-z/previa', {
    headers: { Origin: ORIGEN },
    data: { contado_efectivo_centavos: 0 },
  })
  expect(pv.status(), await pv.text()).toBe(200)
  const esperado = ((await pv.json()) as { esperado_efectivo_centavos: number }).esperado_efectivo_centavos
  const z = await page.request.post('/api/caja/turno/cierre-z', {
    headers: { Origin: ORIGEN },
    data: { contado_efectivo_centavos: Math.max(esperado, 0), esperado_visto_centavos: esperado },
  })
  expect(z.status(), await z.text()).toBe(200)
}

/**
 * T-PC6-14: fija el `backup` que devuelve el Cierre Z sin tocar lo demás: el Z se hace de verdad en el backend y solo se
 * reemplaza ese campo en la respuesta. Así la pantalla no depende de si otra spec dejó la frase cargada en el backend
 * compartido, ni hace falta un adaptador que falle a pedido. `null` = sin campo `backup`.
 */
export async function fijarBackupZ(page: Page, backup: { estado: string; texto: string } | null): Promise<void> {
  await page.route('**/api/caja/turno/cierre-z', async (route) => {
    if (route.request().method() !== 'POST') return route.fallback()
    const respuesta = await route.fetch()
    if (respuesta.status() !== 200) return route.fulfill({ response: respuesta })
    const cuerpo = (await respuesta.json()) as Record<string, unknown>
    if (backup === null) delete cuerpo.backup
    else cuerpo.backup = { ...backup, frase_ignorada: false }
    return route.fulfill({ response: respuesta, json: cuerpo })
  })
}

/** Botón del pie del Cierre Z: desde T-PC6-14 es la única forma de cerrar (Enter no cierra). */
export async function cerrarTurnoZ(z: Locator): Promise<void> {
  await z.getByRole('button', { name: BOTON_CERRAR_TURNO }).click()
}

/**
 * En la suite de a una (CI), un cobro QR de una spec anterior puede quedar «sin confirmar» y su aviso llega por
 * WebSocket en medio de otra spec: tiene prioridad sobre la banda de salud y la tapa. Lo descarta con «Entendido».
 */
export async function descartarAvisoQRAjeno(page: Page): Promise<void> {
  await page.addLocatorHandler(page.getByRole('alert').filter({ hasText: 'No pudimos confirmar el cobro QR' }), async (aviso) => {
    await aviso.getByRole('button', { name: 'Entendido' }).click()
  })
}
