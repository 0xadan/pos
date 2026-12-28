// T-PC3-01 tanda 3: Configuración → CUITs → datos fiscales y certificado, solo
// con mouse. RF-09, RN-21, RNF-04, ADR 0028, @PC-3.
// Backend con POS_ARCA=falso (servidor.sh) y -tags e2e: la semilla trae
//   20300000011  con certificado que vence en 29 días (muestra la alerta);
//   27300000024  sin certificado, con su par de prueba en
//                <POS_E2E_TMP>/pos-e2e-datos/e2e/{certificado.crt,clave.key}.
//
// Contrato de pantalla:
//   - Región «CUITs»: cada fila (listitem) suma, junto al CUIT, la etiqueta
//     data-testid="alerta-certificado" («! Vence en 29 días», «Certificado
//     vencido», «Sin certificado»; sin etiqueta con 31 días o más) y el botón
//     «Datos fiscales».
//   - Datos para la factura en la ficha del CUIT; certificado en un diálogo «Certificado nuevo de <razón social>» con «Cerrar»; campos «Domicilio»,
//     «Inicio de actividades», «Ingresos Brutos», «Punto de venta» y
//     «Categoría»; botón «Guardar datos» (pide «PIN del Dueño»).
//   - Certificado: inputs de archivo «Archivo del certificado (.crt)» y
//     «Archivo de la clave (.key)» (también hay pegado en los campos de texto
//     «Certificado (PEM)» y «Clave privada (PEM)»); botón «Cargar certificado»
//     (pide PIN). Tras cargar, role="status" «Certificado cargado».
//   - «Probar la conexión» (sin PIN): role="status" con «Conectado con ARCA» y
//     data-testid="entorno-arca" con «Entorno de ARCA: falso». El entorno es
//     solo texto: no hay selector.
//   - role="alert" con el error de validación o del backend.
import { join } from 'node:path'
import { expect, test, type Page } from '@playwright/test'
import { PIN_E2E, abrirEmparejada, irAGestion, irASeccionConfiguracion } from './ayudas'

test.describe.configure({ mode: 'serial' })

const PIN_MALO = PIN_E2E === '0000' ? '1111' : '0000'
const CUIT_CON_CERT = '20300000011'
const CUIT_PARA_CARGAR = '27300000024'

async function comoVigente(page: Page, cuit: string): Promise<void> {
  await page.route('**/api/fiscal/cuits', async (r) => {
    if (r.request().method() !== 'GET') return r.continue()
    const res = await r.fetch()
    const j = (await res.json()) as { cuits: Array<{ cuit: string; certificado: { estado: string; dias_restantes: number } }> }
    for (const c of j.cuits) if (c.cuit === cuit) Object.assign(c.certificado, { estado: 'VIGENTE', dias_restantes: 200 })
    await r.fulfill({ response: res, json: j })
  })
}
// Lienzo 00f4: la lista escribe «CUIT 20-30000001-1».
const conGuiones = (c: string): string => `${c.slice(0, 2)}-${c.slice(2, 10)}-${c.slice(10)}`

function carpetaPar(): string {
  const tmp = process.env.POS_E2E_TMP
  if (!tmp) throw new Error('POS_E2E_TMP no está definida (la fija playwright.config.ts)')
  return join(tmp, 'pos-e2e-datos', 'e2e')
}

interface FilaApi {
  cuit: string
  domicilio: string
  inicio_actividades: string
  iibb: string
  punto_venta: number | null
  categoria: string
  certificado: { estado: string; vence: string | null; dias_restantes: number; huella: string }
}

async function filaApi(page: Page, cuit: string): Promise<FilaApi> {
  const r = await page.request.get('/api/fiscal/cuits')
  const texto = await r.text()
  // RNF-04: la lista nunca trae certificado, clave ni tokens.
  expect(texto).not.toContain('BEGIN')
  expect(texto).not.toMatch(/"(token|sign|cert_pem|clave_pem)"/)
  return (JSON.parse(texto) as { cuits: FilaApi[] }).cuits.find((c) => c.cuit === cuit)!
}

async function confirmarPin(page: Page, pin = PIN_E2E): Promise<void> {
  const d = page.getByRole('dialog', { name: 'PIN del Dueño' })
  await expect(d).toBeVisible()
  await d.getByLabel('PIN del Dueño', { exact: true }).fill(pin)
  await d.getByRole('button', { name: 'Aceptar', exact: true }).click()
}

async function irACuits(page: Page) {
  await irAGestion(page, 'Configuración')
  await irASeccionConfiguracion(page, 'facturacion')
  return page.getByRole('region', { name: 'Facturación y tope', exact: true })
}

async function abrirFicha(page: Page, cuit: string) {
  const region = await irACuits(page)
  await region.getByTestId(`cuit-fila-${cuit}`).click()
  const ficha = region.getByTestId('cuit-ficha')
  await expect(ficha).toBeVisible()
  return ficha
}

// Lienzo 00f4: el certificado nuevo se carga en su modal, abierto desde la ficha del CUIT.
async function abrirCertificado(page: Page, cuit: string) {
  const ficha = await abrirFicha(page, cuit)
  await ficha.getByRole('button', { name: /^(Cargar el certificado.*|Renovar el certificado|Cambiar el certificado)$/ }).first().click()
  const modal = page.getByRole('dialog', { name: /^Certificado nuevo de / })
  await expect(modal).toBeVisible()
  return modal
}

// RF-09 h4, ADR 0028: la alerta se ve en la lista, sin abrir nada.
test('fiscal: el CUIT sembrado con certificado a 29 días muestra la alerta ámbar y el otro dice sin certificado', async ({ page }) => {
  await abrirEmparejada(page)
  const region = await irACuits(page)
  const con = region.getByRole('listitem').filter({ hasText: conGuiones(CUIT_CON_CERT) })
  await expect(con.getByTestId('alerta-certificado')).toHaveText('El certificado vence en 29 días')
  const sin = region.getByRole('listitem').filter({ hasText: conGuiones(CUIT_PARA_CARGAR) })
  await expect(sin.getByTestId('alerta-certificado')).toHaveText('Sin certificado')
  expect((await filaApi(page, CUIT_CON_CERT)).certificado).toMatchObject({ estado: 'POR_VENCER', dias_restantes: 29 })
})

// RF-09 RN-21: los datos fiscales se editan en la ficha, siempre con PIN del Dueño.
test('fiscal: cargar los datos fiscales con PIN (el PIN malo no guarda) y validación del formulario', async ({ page }) => {
  await abrirEmparejada(page)
  const ficha = await abrirFicha(page, CUIT_PARA_CARGAR)
  // Sin cambios, «Guardar» está inactivo.
  const guardar = page.getByTestId('cuit-guardar')
  await expect(guardar).toBeDisabled()

  // Punto de venta fuera de rango: error en pantalla, sin pedir PIN ni llamar al backend.
  await ficha.getByLabel('Punto de venta').fill('100000')
  await guardar.click()
  await expect(ficha.getByRole('alert')).toBeVisible()
  await expect(page.getByRole('dialog', { name: 'PIN del Dueño' })).toHaveCount(0)

  await ficha.getByLabel('Domicilio fiscal').fill('Belgrano 456, Rosario')
  await ficha.getByLabel('Inicio de actividades').fill('01/03/2019')
  await ficha.getByLabel('Ingresos Brutos').fill('901-123456-7')
  await ficha.getByLabel('Punto de venta').fill('3')
  await ficha.getByLabel('Categoría').selectOption('C')
  await guardar.click()

  await confirmarPin(page, PIN_MALO)
  await expect(page.getByRole('dialog', { name: 'PIN del Dueño' }).getByRole('alert')).toBeVisible()
  expect((await filaApi(page, CUIT_PARA_CARGAR)).domicilio).toBe('')

  await page.getByRole('dialog', { name: 'PIN del Dueño' }).getByLabel('PIN del Dueño', { exact: true }).fill(PIN_E2E)
  await page.getByRole('dialog', { name: 'PIN del Dueño' }).getByRole('button', { name: 'Aceptar', exact: true }).click()
  await expect(page.getByRole('status').filter({ hasText: 'Guardado' })).toBeVisible()

  expect(await filaApi(page, CUIT_PARA_CARGAR)).toMatchObject({
    domicilio: 'Belgrano 456, Rosario', inicio_actividades: '2019-03-01', iibb: '901-123456-7', punto_venta: 3, categoria: 'C',
  })
})

// RF-09 RN-21 RNF-04 h1 h2: el par de prueba se sube con mouse (archivos) y PIN.
test('fiscal: subir el .crt y el .key de prueba con PIN y la alerta desaparece (vence en más de 30 días)', async ({ page }) => {
  await abrirEmparejada(page)
  const modal = await abrirCertificado(page, CUIT_PARA_CARGAR)

  // Sin archivos no se puede cargar: el botón está inactivo y no pide PIN.
  await expect(modal.getByRole('button', { name: 'Cargar certificado · PIN' })).toBeDisabled()
  await expect(page.getByRole('dialog', { name: 'PIN del Dueño' })).toHaveCount(0)

  await modal.getByLabel('Archivo del certificado (.crt)').setInputFiles(join(carpetaPar(), 'certificado.crt'))
  await modal.getByLabel('Archivo de la clave (.key)').setInputFiles(join(carpetaPar(), 'clave.key'))
  // La clave nunca se muestra en pantalla ni se pega: solo se elige su archivo.
  await modal.getByRole('button', { name: 'Otra forma: pegar el certificado' }).click()
  await expect(modal.getByLabel('Clave privada (PEM)')).toHaveCount(0)
  await modal.getByRole('button', { name: 'Cargar certificado · PIN' }).click()
  await confirmarPin(page)
  await expect(modal.getByRole('status')).toContainText('Certificado cargado')

  const c = (await filaApi(page, CUIT_PARA_CARGAR)).certificado
  expect(c.estado).toBe('VIGENTE')
  expect(c.huella).not.toBe('')

  await modal.getByRole('button', { name: 'Volver', exact: true }).click()
  await expect(modal).toHaveCount(0)
  const fila = page.getByRole('region', { name: 'Facturación y tope', exact: true }).getByRole('listitem').filter({ hasText: conGuiones(CUIT_PARA_CARGAR) })
  await expect(fila.getByTestId('alerta-certificado')).toHaveCount(0)
})

// RF-09 ADR 0028: «Probar conexión» no pide PIN; el entorno es solo texto.
test('fiscal: Probar conexión muestra el vencimiento y el entorno de prueba como texto, sin selector', async ({ page }) => {
  await abrirEmparejada(page)
  // Con el certificado por vencer la ficha no ofrece «Probar la conexión» (lámina): se muestra vigente.
  await comoVigente(page, CUIT_CON_CERT)
  const ficha = await abrirFicha(page, CUIT_CON_CERT)

  // El entorno es una etiqueta: ningún select ni combobox lo cambia.
  await expect(ficha.getByTestId('entorno-arca')).toHaveText('Modo prueba')
  await expect(ficha.getByRole('combobox', { name: /entorno/i })).toHaveCount(0)

  await ficha.getByRole('button', { name: 'Probar la conexión' }).click()
  await expect(page.getByRole('dialog', { name: 'PIN del Dueño' })).toHaveCount(0)
  await expect(page.getByRole('status').filter({ hasText: 'Conectado con ARCA' }).first()).toBeVisible()
  await expect(ficha.getByTestId('entorno-arca')).toHaveText('Modo prueba')
  await expect(ficha.getByRole('alert')).toHaveCount(0)
})

// RF-09: con ARCA caída se ve solo el aviso rojo, nunca a la vez «Conectado con ARCA».
test('fiscal: si ARCA no responde al probar, no queda el cartel de «Conectado»', async ({ page }) => {
  await abrirEmparejada(page)
  await comoVigente(page, CUIT_CON_CERT)
  await page.route('**/wsaa/probar', (r) => r.fulfill({ status: 503, json: { error: { codigo: 'arca_no_disponible', mensaje: 'ARCA no responde.' } } }))
  const ficha = await abrirFicha(page, CUIT_CON_CERT)
  await ficha.getByRole('button', { name: 'Probar la conexión' }).click()
  await expect(ficha.getByRole('alert')).toContainText('ARCA no respondió.')
  await expect(ficha.getByText('Conectado con ARCA')).toHaveCount(0)
})

// T-NUE-110 (I41), RF-09 RN-21: antes de que salgan solas las facturas de lo cobrado sin punto de venta o certificado,
// se ven cuántas son y por cuánta plata. «Volver» no guarda; «Guardar y facturar» repite el pedido confirmado, con PIN.
async function conAtrasadas(page: Page, ruta: string): Promise<boolean[]> {
  const confirmados: boolean[] = []
  await page.route(ruta, async (r) => {
    if (r.request().method() === 'GET') return r.fallback()
    const si = (r.request().postDataJSON() as { confirmar_atrasadas?: boolean }).confirmar_atrasadas === true
    confirmados.push(si)
    if (si) return r.continue()
    await r.fulfill({ status: 409, json: { error: { codigo: 'facturas_atrasadas', mensaje: 'Van a salir facturas atrasadas. Hay que confirmarlo.', total_centavos: 160_000, facturas: [
      { venta_id: 40, pago_id: 51, cobrado: '2026-12-11T15:09:00.000Z', monto_centavos: 140_000 },
      { venta_id: null, pago_id: 52, cobrado: '2026-12-11T15:20:00.000Z', monto_centavos: 20_000 },
    ] } } })
  })
  return confirmados
}

test('fiscal: al guardar el punto de venta se confirman las facturas atrasadas', async ({ page }) => {
  await abrirEmparejada(page)
  const confirmados = await conAtrasadas(page, `**/api/fiscal/cuits/${CUIT_PARA_CARGAR}`)
  const ficha = await abrirFicha(page, CUIT_PARA_CARGAR)
  await ficha.getByLabel('Domicilio fiscal').fill('Belgrano 789, Rosario')
  await page.getByTestId('cuit-guardar').click()
  await confirmarPin(page)
  const aviso = page.getByRole('dialog', { name: /^Van a salir 2 facturas atrasadas por \$\s?1\.600/ })
  await expect(aviso.getByRole('listitem')).toHaveCount(2)
  await expect(aviso.getByRole('listitem').first()).toContainText('Venta 40')
  await aviso.getByRole('button', { name: 'Volver', exact: true }).click()
  await expect(aviso).toHaveCount(0)
  // Lo escrito sigue ahí, sin guardar.
  await expect(ficha.getByLabel('Domicilio fiscal')).toHaveValue('Belgrano 789, Rosario')
  expect((await filaApi(page, CUIT_PARA_CARGAR)).domicilio).not.toBe('Belgrano 789, Rosario')

  await page.getByTestId('cuit-guardar').click()
  await confirmarPin(page)
  await aviso.getByRole('button', { name: 'Guardar y facturar · PIN' }).click()
  await confirmarPin(page)
  await expect(page.getByRole('status').filter({ hasText: 'Guardado' })).toBeVisible()
  expect((await filaApi(page, CUIT_PARA_CARGAR)).domicilio).toBe('Belgrano 789, Rosario')
  expect(confirmados).toEqual([false, false, true])
})

test('fiscal: al cargar el certificado se confirman las facturas atrasadas', async ({ page }) => {
  await abrirEmparejada(page)
  const confirmados = await conAtrasadas(page, `**/api/fiscal/cuits/${CUIT_PARA_CARGAR}/certificado`)
  const modal = await abrirCertificado(page, CUIT_PARA_CARGAR)
  await modal.getByLabel('Archivo del certificado (.crt)').setInputFiles(join(carpetaPar(), 'certificado.crt'))
  await modal.getByLabel('Archivo de la clave (.key)').setInputFiles(join(carpetaPar(), 'clave.key'))
  await modal.getByRole('button', { name: 'Cargar certificado · PIN' }).click()
  await confirmarPin(page)
  await page.getByTestId('facturas-atrasadas').getByRole('button', { name: 'Guardar y facturar · PIN' }).click()
  await confirmarPin(page)
  await expect(modal.getByRole('status')).toContainText('Certificado cargado')
  expect(confirmados).toEqual([false, true])
})
