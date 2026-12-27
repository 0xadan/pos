// T-PC3-01 tanda 3. RF-09, RN-21, ADR 0028: lógica pura de la pantalla de
// datos fiscales.
//
// Contrato (lib/fiscalVista.ts):
//   alertaCertificado(c: CertificadoFiscal): { nivel: 'ninguna'|'ambar'|'rojo'|'gris'; texto: string }
//     POR_VENCER (≤ 30 días)  -> ámbar «Vence en N días» («Vence en 1 día», «Vence hoy»)
//     VENCIDO                 -> rojo «Certificado vencido»
//     SIN_CERTIFICADO         -> gris «Sin certificado»
//     VIGENTE (≥ 31 días)     -> ninguna, texto ''
//   etiquetaEntorno(entorno): string   // «Entorno de ARCA: falso|homologación|producción» (solo texto)
//   validarFormFiscal(form): { ok: true; datos } | { ok: false; errores: { [campo]: mensaje } }
//   leerPEM(texto, 'certificado'|'clave'): { ok: true; pem } | { ok: false; error }
import { describe, expect, it } from 'vitest'
import type { CertificadoFiscal } from './fiscalApi'
import { alertaCertificado, cartelConexionArca, etiquetaEntorno, leerPEM, validarFormFiscal, type FormFiscal } from './fiscalVista'

const cert = (estado: CertificadoFiscal['estado'], dias: number): CertificadoFiscal => ({
  estado, vence: estado === 'SIN_CERTIFICADO' ? null : '2027-01-09T12:00:00Z', diasRestantes: dias, huella: 'ab12',
})

describe('alertaCertificado (RF-09, h4: hasta 30 días alerta)', () => {
  it.each<[string, CertificadoFiscal, string, string]>([
    ['29 días: alerta ámbar', cert('POR_VENCER', 29), 'ambar', 'Vence en 29 días'],
    ['30 días: todavía alerta (borde)', cert('POR_VENCER', 30), 'ambar', 'Vence en 30 días'],
    ['31 días: sin alerta', cert('VIGENTE', 31), 'ninguna', ''],
    ['1 día: singular', cert('POR_VENCER', 1), 'ambar', 'Vence en 1 día'],
    ['vence hoy', cert('POR_VENCER', 0), 'ambar', 'Vence hoy'],
    ['vencido ayer: rojo', cert('VENCIDO', -1), 'rojo', 'Certificado vencido'],
    ['sin certificado: gris', cert('SIN_CERTIFICADO', 0), 'gris', 'Sin certificado'],
  ])('%s', (_, c, nivel, texto) => {
    expect(alertaCertificado(c)).toEqual({ nivel, texto })
  })
})

describe('etiquetaEntorno (RF-09, ADR 0028: texto, no selector)', () => {
  it.each([
    ['falso', 'Entorno de ARCA: falso'],
    ['homologacion', 'Entorno de ARCA: homologación'],
    ['produccion', 'Entorno de ARCA: producción'],
  ])('%s', (entorno, texto) => {
    expect(etiquetaEntorno(entorno)).toBe(texto)
  })
})

describe('validarFormFiscal (RF-09: punto de venta 1–99999, categoría A–K)', () => {
  const ok: FormFiscal = { domicilio: ' Mitre 123 ', inicioActividades: '2019-03-01', iibb: '901-123456-7', puntoVenta: '3', categoria: 'c' }

  it('un formulario completo devuelve los datos limpios y tipados', () => {
    expect(validarFormFiscal(ok)).toEqual({
      ok: true,
      datos: { domicilio: 'Mitre 123', inicioActividades: '2019-03-01', iibb: '901-123456-7', puntoVenta: 3, categoria: 'C' },
    })
  })

  it('todo es opcional: vacío es válido y el punto de venta queda null', () => {
    expect(validarFormFiscal({ domicilio: '', inicioActividades: '', iibb: '', puntoVenta: '', categoria: '' })).toEqual({
      ok: true,
      datos: { domicilio: '', inicioActividades: '', iibb: '', puntoVenta: null, categoria: '' },
    })
  })

  it.each([['1', 1], ['99999', 99999]])('punto de venta %s es válido (borde)', (texto, n) => {
    const r = validarFormFiscal({ ...ok, puntoVenta: texto })
    expect(r.ok && r.datos.puntoVenta).toBe(n)
  })

  it.each(['0', '100000', '-1', '3,5', 'abc', '1e3'])('punto de venta %s es inválido', (texto) => {
    const r = validarFormFiscal({ ...ok, puntoVenta: texto })
    expect(r.ok).toBe(false)
    expect(!r.ok && r.errores.puntoVenta).toBeTruthy()
  })

  it.each(['L', 'AB', '1'])('categoría %s es inválida', (c) => {
    const r = validarFormFiscal({ ...ok, categoria: c })
    expect(!r.ok && r.errores.categoria).toBeTruthy()
  })

  it.each(['A', 'K'])('categoría %s es válida (borde)', (c) => {
    expect(validarFormFiscal({ ...ok, categoria: c }).ok).toBe(true)
  })

  it.each(['01/03/2019', '2019-13-01', '2019-02-30', 'ayer'])('inicio de actividades %s es inválido', (f) => {
    const r = validarFormFiscal({ ...ok, inicioActividades: f })
    expect(!r.ok && r.errores.inicioActividades).toBeTruthy()
  })

  it('domicilio de 150 caracteres sí; de 151 no', () => {
    expect(validarFormFiscal({ ...ok, domicilio: 'a'.repeat(150) }).ok).toBe(true)
    const r = validarFormFiscal({ ...ok, domicilio: 'a'.repeat(151) })
    expect(!r.ok && r.errores.domicilio).toBeTruthy()
  })

  it('IIBB de 30 caracteres sí; de 31 no', () => {
    expect(validarFormFiscal({ ...ok, iibb: '9'.repeat(30) }).ok).toBe(true)
    const r = validarFormFiscal({ ...ok, iibb: '9'.repeat(31) })
    expect(!r.ok && r.errores.iibb).toBeTruthy()
  })

  it('informa todos los errores juntos, cada uno en su campo', () => {
    const r = validarFormFiscal({ ...ok, puntoVenta: '0', categoria: 'Z' })
    expect(!r.ok && Object.keys(r.errores).sort()).toEqual(['categoria', 'puntoVenta'])
  })
})

describe('leerPEM (RF-09 h1/h2, RNF-04: solo PEM, clave sin frase)', () => {
  // Etiquetas armadas como variable: no hay claves literales en el repo.
  const pem = (etiqueta: string, cuerpo: string, fin = '') => `-----BEGIN ${etiqueta}-----\n${cuerpo}\n-----END ${etiqueta}-----${fin}`
  const PRIV = 'PRIV' + 'ATE KEY'
  const CRT = pem('CERTIFICATE', 'MIIBAAAA')
  const KEY = pem(`RSA ${PRIV}`, 'MIIEBBBB')
  const KEY8 = pem(PRIV, 'MIIEBBBB')

  it('acepta el certificado y normaliza saltos de línea de Windows y espacios', () => {
    const r = leerPEM(`  ${CRT.replaceAll('\n', '\r\n')}\r\n\r\n`, 'certificado')
    expect(r).toEqual({ ok: true, pem: CRT + '\n' })
  })

  it('acepta la clave PKCS#1 y PKCS#8', () => {
    expect(leerPEM(KEY, 'clave').ok).toBe(true)
    expect(leerPEM(KEY8, 'clave').ok).toBe(true)
  })

  it('texto vacío: pide el archivo', () => {
    expect(leerPEM('   ', 'certificado').ok).toBe(false)
  })

  it('texto que no es PEM (por ejemplo un .p12 leído como texto) se rechaza con un mensaje claro', () => {
    const r = leerPEM('PK\u0003\u0004\u0000binario', 'certificado')
    expect(!r.ok && r.error).toMatch(/PEM/)
  })

  it('la clave en el campo del certificado, y al revés, se rechaza', () => {
    expect(leerPEM(KEY, 'certificado').ok).toBe(false)
    expect(leerPEM(CRT, 'clave').ok).toBe(false)
  })

  it('una clave con frase (cifrada) se rechaza', () => {
    const cifrada = pem(`ENCRYPTED ${PRIV}`, 'MIIFH')
    const vieja = pem(`RSA ${PRIV}`, 'Proc-Type: 4,ENCRYPTED\nDEK-Info: AES-256-CBC,AB\n\nMIIE')
    for (const texto of [cifrada, vieja]) {
      const r = leerPEM(texto, 'clave')
      expect(!r.ok && r.error).toMatch(/frase/)
    }
  })

  it('el mensaje de error nunca repite el contenido pegado (RNF-04)', () => {
    const r = leerPEM(`-----BEGIN RSA ${PRIV}-----\nSECRETO-centinela\n`, 'clave')
    expect(JSON.stringify(r)).not.toContain('SECRETO-centinela')
  })

  it('un archivo de más de 64 KiB se rechaza antes de enviarlo', () => {
    const grande = pem('CERTIFICATE', 'A'.repeat(65 * 1024))
    expect(leerPEM(grande, 'certificado').ok).toBe(false)
  })
})

// RF-09 (auditoría 2026-12-26, F-008): «Conectado con ARCA» se dice solo si alguna vez ARCA contestó con ese certificado.
describe('cartelConexionArca', () => {
  const base = { puntoVenta: 3, vence: '14/08/2027' }

  it('en Producción y probado, como la lámina', () => {
    expect(cartelConexionArca({ ...base, produccion: true, ultimaPrueba: 'hoy 08:02' })).toEqual({
      tipo: 'listo',
      titulo: 'Conectado con ARCA, en Producción.',
      texto: 'Probado hoy 08:02 · punto de venta 3 · el certificado vence el 14/08/2027.',
    })
  })

  it('en Producción sin probar nunca no dice «Conectado»', () => {
    expect(cartelConexionArca({ ...base, produccion: true, ultimaPrueba: '' })).toEqual({
      tipo: 'atencion',
      titulo: 'Todavía no se probó la conexión con ARCA.',
      texto: 'Tocá «Probar la conexión» · punto de venta 3 · el certificado vence el 14/08/2027.',
    })
  })

  it('en Modo prueba y probado, como la lámina', () => {
    expect(cartelConexionArca({ ...base, produccion: false, ultimaPrueba: 'el 20/12/2026 10:15' })).toEqual({
      tipo: 'info',
      titulo: 'Conectado con ARCA en Modo prueba.',
      texto: 'Las facturas no son reales. Sirve para probar antes de empezar.',
    })
  })

  it('en Modo prueba sin probar nunca tampoco', () => {
    expect(cartelConexionArca({ ...base, produccion: false, ultimaPrueba: '' })).toEqual({
      tipo: 'info',
      titulo: 'Modo prueba: todavía no se probó la conexión con ARCA.',
      texto: 'Las facturas no son reales. Sirve para probar antes de empezar.',
    })
  })

  it('sin punto de venta muestra la raya', () => {
    expect(cartelConexionArca({ produccion: true, ultimaPrueba: 'hoy 08:02', puntoVenta: null, vence: '—' }).texto).toBe(
      'Probado hoy 08:02 · punto de venta — · el certificado vence el —.',
    )
  })
})
