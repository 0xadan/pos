// T-DIS-03 tanda 3 y T-DIS-05 tanda 5: aspecto de la espera (QR, transferencia, Point), sin DOM.
// RF-08, RF-53, RF-77, RN-14, ADR 0028 (nunca solo color: cada tono lleva ícono y título).
//
// Contrato (frontend/src/lib/estadoVisualEspera.ts):
//   estadoVisualEspera(cobro, ahoraMs, destino?) → { tono, icono, titulo, texto, destacado }
//   Tono: 'error' = Rechazado (no en transferencia); 'aviso' = Vencido, sin conexión, 429, pago a revisar
//   o ventana de la transferencia terminada; el resto = 'espera'. Ícono: espera '…', aviso '!', error '✕'.
//   Títulos y textos del lienzo (T-DIS-05, decisión 1), sin «La factura se hace sola» ni «Sin internet»:
//   sin conexión el título dice el problema («Mercado Pago no responde», relevamiento 18.1).
//   botonesEspera(cobro, botones) → { principales, secundario }: «Revisar ahora» va aparte (decisión 9),
//   salvo sin conexión, donde es «Reintentar» y va primero (como el lienzo).
//   textoBotonEspera(cobro, boton) → texto del lienzo por medio.
//   pieEspera(botones) → 'esperando' | 'no-cobrado'.
import { describe, expect, it } from 'vitest'
import type { CobroQR } from './cobroQR'
import { botonesEspera, estadoVisualEspera, pieEspera, textoBotonEspera } from './estadoVisualEspera'

const AHORA = Date.parse('2026-12-13T15:00:00Z')

function cobro(parcial: Partial<CobroQR>): CobroQR {
  return {
    ventaId: 1, numero: 1, estado: 'EsperandoPago', cuentaCobroId: 1, montoCentavos: 1_300_000,
    venceEn: '2026-12-13T15:10:00Z', sinConexion: false, mensaje: '', imprimir: false, revisarPago: false,
    limitado: false, reintentoEn: null, medio: 'QR', candidatas: [], ventanaHasta: null, cuotas: 0,
    recargoPb: 0, recargoCentavos: 0, requiereAccion: false, cancelacionPendiente: false,
    ...parcial,
  }
}

const SIN_FACTURA = /factura se hace sola/i
const SIN_INTERNET = /sin internet/i

describe('estadoVisualEspera: QR', () => {
  it('esperando el pago: tono espera, «…» y el texto del lienzo', () => {
    for (const estado of ['Creado', 'EsperandoPago', 'Timeout']) {
      expect(estadoVisualEspera(cobro({ estado }), AHORA)).toEqual({
        tono: 'espera', icono: '…', titulo: 'Esperando el pago', texto: 'Que escanee el QR de la caja', destacado: '',
      })
    }
  })
  it('vencido: aviso «!», «El QR venció sin pago»', () => {
    expect(estadoVisualEspera(cobro({ estado: 'Vencido' }), AHORA)).toEqual({
      tono: 'aviso', icono: '!', titulo: 'El QR venció sin pago',
      texto: 'No se cobró nada. Podés generar otro o elegir otro medio.', destacado: '',
    })
  })
  it('rechazado: error «✕» con texto neutro', () => {
    const v = estadoVisualEspera(cobro({ estado: 'Rechazado' }), AHORA)
    expect(v).toMatchObject({ tono: 'error', icono: '✕', titulo: 'Mercado Pago rechazó el pago' })
    expect(v.texto).toBe('No se cobró nada. Podés generar otro o elegir otro medio.')
  })
  it('sin conexión: «!» y el título dice el problema, sin «Sin internet»', () => {
    const v = estadoVisualEspera(cobro({ estado: 'Timeout', sinConexion: true }), AHORA)
    expect(v).toMatchObject({ tono: 'aviso', icono: '!', titulo: 'Mercado Pago no responde' })
    expect(v.texto).toBe('No se puede ver si pagó. Si lo ves en el celular, cargalo a mano.')
    expect(v.titulo).not.toMatch(SIN_INTERNET)
  })
  it('pago a revisar con sinConexion: Mercado Pago contestó, no es «no responde»', () => {
    const c = cobro({ sinConexion: true, revisarPago: true })
    expect(estadoVisualEspera(c, AHORA)).toMatchObject({ tono: 'aviso', titulo: 'Esperando el pago', texto: 'Que escanee el QR de la caja' })
    expect(textoBotonEspera(c, 'verificar')).toBe('Revisar ahora')
    expect(botonesEspera(c, ['cancelar', 'verificar', 'manual'])).toEqual({ principales: ['cancelar', 'manual'], secundario: 'verificar' })
  })
  it('429 o pago a revisar: aviso con el título de la espera', () => {
    expect(estadoVisualEspera(cobro({ limitado: true }), AHORA)).toMatchObject({ tono: 'aviso', icono: '!', titulo: 'Esperando el pago' })
    expect(estadoVisualEspera(cobro({ revisarPago: true }), AHORA)).toMatchObject({ tono: 'aviso', titulo: 'Esperando el pago' })
  })
})

describe('estadoVisualEspera: Point', () => {
  const point = (p: Partial<CobroQR>) => cobro({ medio: 'POINT', cuotas: 1, ...p })
  it('esperando la terminal: «Pasá la tarjeta por el Point»', () => {
    expect(estadoVisualEspera(point({}), AHORA)).toEqual({
      tono: 'espera', icono: '…', titulo: 'Pasá la tarjeta por el Point', texto: 'El Point ya muestra el monto', destacado: '',
    })
  })
  it('cancelando: espera (no es un problema)', () => {
    expect(estadoVisualEspera(point({ cancelacionPendiente: true }), AHORA)).toMatchObject({
      tono: 'espera', titulo: 'Cancelando en el Point', texto: 'Confirmando la cancelación con Mercado Pago…',
    })
  })
  it('rechazado: «El Point rechazó la tarjeta» (lienzo)', () => {
    expect(estadoVisualEspera(point({ estado: 'Rechazado' }), AHORA)).toEqual({
      tono: 'error', icono: '✕', titulo: 'El Point rechazó la tarjeta',
      texto: 'No se cobró nada. Probá con otra tarjeta u otro medio.', destacado: '',
    })
  })
  it('vencido: aviso', () => {
    expect(estadoVisualEspera(point({ estado: 'Vencido' }), AHORA)).toMatchObject({
      tono: 'aviso', icono: '!', titulo: 'El cobro en el Point venció', texto: 'No se cobró nada. Podés reintentar o elegir otro medio.',
    })
  })
  it('sin conexión: aviso «Mercado Pago no responde»; requiereAccion sigue en espera', () => {
    expect(estadoVisualEspera(point({ sinConexion: true }), AHORA)).toMatchObject({
      tono: 'aviso', titulo: 'Mercado Pago no responde', texto: 'No se puede ver si pagó. Si el Point lo aprobó, cargalo a mano.',
    })
    expect(estadoVisualEspera(point({ requiereAccion: true }), AHORA).tono).toBe('espera')
  })
})

describe('estadoVisualEspera: transferencia', () => {
  const transf = (p: Partial<CobroQR>) => cobro({ medio: 'TRANSFERENCIA', ventanaHasta: '2026-12-13T15:05:00Z', ...p })
  it('buscando: «Por el monto exacto, al alias …» con el alias destacado aparte', () => {
    expect(estadoVisualEspera(transf({}), AHORA, { alias: 'local.adan.mp', cvu: '000123' })).toEqual({
      tono: 'espera', icono: '…', titulo: 'Esperando la transferencia', texto: 'Por el monto exacto, al alias ', destacado: 'local.adan.mp',
    })
  })
  it('sin alias: el CVU; sin ninguno, solo «Por el monto exacto»', () => {
    expect(estadoVisualEspera(transf({}), AHORA, { alias: null, cvu: '000123' })).toMatchObject({ texto: 'Por el monto exacto, al CVU ', destacado: '000123' })
    expect(estadoVisualEspera(transf({}), AHORA)).toMatchObject({ texto: 'Por el monto exacto', destacado: '' })
  })
  it('ventana terminada: aviso «!»; justo en el límite también', () => {
    const despues = Date.parse('2026-12-13T15:05:00Z')
    expect(estadoVisualEspera(transf({}), despues)).toMatchObject({ tono: 'aviso', icono: '!', titulo: 'Esperando la transferencia' })
    expect(estadoVisualEspera(transf({}), despues - 1).tono).toBe('espera')
  })
  it('sin conexión: el texto del lienzo; 429 o pago a revisar: aviso', () => {
    expect(estadoVisualEspera(transf({ sinConexion: true }), AHORA)).toMatchObject({
      tono: 'aviso', titulo: 'Mercado Pago no responde', texto: 'No se puede ver si llegó. Si la ves en el celular, cargala a mano.', destacado: '',
    })
    expect(estadoVisualEspera(transf({ limitado: true }), AHORA).tono).toBe('aviso')
    expect(estadoVisualEspera(transf({ revisarPago: true }), AHORA).tono).toBe('aviso')
  })
  it('Rechazado o Vencido en transferencia no es error: sigue esperando', () => {
    for (const estado of ['Rechazado', 'Vencido']) {
      const v = estadoVisualEspera(transf({ estado }), AHORA)
      expect(v.tono).toBe('espera')
      expect(v.titulo).toBe('Esperando la transferencia')
    }
  })
  it('nunca promete la factura ni dice «Sin internet»', () => {
    for (const p of [{}, { sinConexion: true }, { estado: 'Vencido' }, { estado: 'Rechazado' }]) {
      for (const medio of ['QR', 'POINT', 'TRANSFERENCIA'] as const) {
        const v = estadoVisualEspera(cobro({ medio, ...p }), AHORA)
        expect(`${v.titulo} ${v.texto}`).not.toMatch(SIN_FACTURA)
        expect(`${v.titulo} ${v.texto}`).not.toMatch(SIN_INTERNET)
      }
    }
  })
})

describe('textoBotonEspera: textos del lienzo por medio', () => {
  it('QR', () => {
    const c = cobro({})
    expect(textoBotonEspera(c, 'cancelar')).toBe('Cancelar el QR')
    expect(textoBotonEspera(c, 'manual')).toBe('Ya pagó: cargar a mano')
    expect(textoBotonEspera(c, 'verificar')).toBe('Revisar ahora')
    expect(textoBotonEspera(c, 'otro')).toBe('Generar otro QR')
    expect(textoBotonEspera(c, 'volver')).toBe('Elegir otro medio')
  })
  it('transferencia', () => {
    const c = cobro({ medio: 'TRANSFERENCIA' })
    expect(textoBotonEspera(c, 'cancelar')).toBe('Cancelar')
    expect(textoBotonEspera(c, 'manual')).toBe('Ya llegó: cargar a mano')
    expect(textoBotonEspera(c, 'verificar')).toBe('Revisar ahora')
  })
  it('Point: rechazado «Probar otra tarjeta», vencido «Reintentar en el Point»', () => {
    expect(textoBotonEspera(cobro({ medio: 'POINT' }), 'cancelar')).toBe('Cancelar en el Point')
    expect(textoBotonEspera(cobro({ medio: 'POINT' }), 'manual')).toBe('Cargar a mano')
    expect(textoBotonEspera(cobro({ medio: 'POINT', estado: 'Rechazado' }), 'otro')).toBe('Probar otra tarjeta')
    expect(textoBotonEspera(cobro({ medio: 'POINT', estado: 'Vencido' }), 'otro')).toBe('Reintentar en el Point')
    expect(textoBotonEspera(cobro({ medio: 'POINT', estado: 'Rechazado' }), 'volver')).toBe('Elegir otro medio')
  })
  it('sin conexión, «Revisar ahora» pasa a «Reintentar» (lienzo)', () => {
    expect(textoBotonEspera(cobro({ sinConexion: true }), 'verificar')).toBe('Reintentar')
  })
})

describe('botonesEspera: fila principal y «Revisar ahora» aparte', () => {
  it('esperando: cancelar y manual en la fila; revisar como secundario', () => {
    expect(botonesEspera(cobro({ medio: 'TRANSFERENCIA' }), ['cancelar', 'verificar', 'manual'])).toEqual({
      principales: ['cancelar', 'manual'], secundario: 'verificar',
    })
    expect(botonesEspera(cobro({}), ['cancelar', 'verificar'])).toEqual({ principales: ['cancelar'], secundario: 'verificar' })
  })
  it('sin conexión: «Reintentar» primero, después cargar a mano y cancelar', () => {
    expect(botonesEspera(cobro({ sinConexion: true }), ['cancelar', 'verificar', 'manual'])).toEqual({
      principales: ['verificar', 'manual', 'cancelar'], secundario: null,
    })
  })
  it('final: «Elegir otro medio» y después el reintento (lienzo)', () => {
    expect(botonesEspera(cobro({ estado: 'Vencido' }), ['otro', 'volver'])).toEqual({ principales: ['volver', 'otro'], secundario: null })
  })
})

describe('pieEspera', () => {
  it('esperando mientras hay que cancelar; «No cobrado» al terminar sin cobro', () => {
    expect(pieEspera(['cancelar', 'verificar'])).toBe('esperando')
    expect(pieEspera(['otro', 'volver'])).toBe('no-cobrado')
  })
})
