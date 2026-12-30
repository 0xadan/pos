// T-AND1-03, RF-82 RN-24 HU-23 @AND-1 (láminas 04b y 04j): plazos, «Datos usados», borradores y textos.
import { describe, expect, it, vi } from 'vitest'
import { ErrorApi } from '../../lib/api'
import { MENSAJE_SIN_CONEXION_IA } from '../../lib/asistente'
import type { ClienteAsistente } from '../../lib/asistenteApi'
import { crearAsistente, type EstadoVista } from '../../lib/asistenteVista'
import { SIN_CONEXION_LOCAL } from './apiCelular'
import {
  ESPERA_CON_FOTO_MS,
  ESPERA_RESPUESTA_MS,
  apiAsistente,
  datosEnGlobo,
  datosUsados,
  sinRespuesta,
  tarjetaDe,
  textoCupo,
  textoUsados,
} from './asistenteCelular'

const ventas = {
  id: 1,
  numero: 1,
  herramienta: 'ventas_resumen',
  argumentos: { desde: '2026-12-30', hasta: '2026-12-30' },
  estado: 'OK',
  filas: 1,
  recortado: false,
  resultado: {
    desde: '2026-12-30',
    hasta: '2026-12-30',
    tickets: 2,
    neto_centavos: 900_050,
    neto: '$9.000,50',
    medios: [
      { nombre: 'EFECTIVO', monto_centavos: 600_000, monto: '$6.000' },
      { nombre: 'TRANSFERENCIA', monto_centavos: 300_050, monto: '$3.000,50' },
    ],
    rubros: [],
    dias: [{ fecha: '2026-12-30', tickets: 2, ventas: '$9.000,50', neto: '$9.000,50' }],
  },
}

describe('plazos', () => {
  it('la pregunta espera más que los 90 s del servidor; lo demás, lo de siempre', async () => {
    const pedir = vi.fn().mockResolvedValue({})
    const api = apiAsistente({ pedir })
    await api.pedir('POST', '/api/asistente/mensajes', { texto: 'a' })
    await api.pedir('POST', '/api/asistente/mensajes', new FormData())
    await api.pedir('GET', '/api/asistente/estado')
    expect(pedir.mock.calls.map((c) => c[3])).toEqual([{ esperaMs: ESPERA_RESPUESTA_MS }, { esperaMs: ESPERA_CON_FOTO_MS }, undefined])
    expect(ESPERA_RESPUESTA_MS).toBeGreaterThan(90_000)
    expect(ESPERA_CON_FOTO_MS).toBeGreaterThan(ESPERA_RESPUESTA_MS)
  })

  it('con la llave del Dueño vencida avisa para volver a pedir el PIN; con otro error, no', async () => {
    const alVencer = vi.fn()
    const pedir = vi.fn().mockRejectedValueOnce(new ErrorApi('sin_conexion', 'x', 0)).mockRejectedValue(new ErrorApi('sin_operador', 'x', 403))
    const api = apiAsistente({ pedir }, alVencer)
    await expect(api.pedir('GET', '/api/asistente/estado')).rejects.toThrow()
    expect(alVencer).not.toHaveBeenCalled()
    await expect(api.pedir('GET', '/api/asistente/estado')).rejects.toThrow()
    expect(alVencer).toHaveBeenCalledOnce()
  })
})

describe('datos usados', () => {
  it('en el globo, los medios con su nombre y el importe tal cual', () => {
    expect(datosEnGlobo([ventas])).toEqual([
      ['Efectivo', '$6.000,00'],
      ['Transferencia', '$3.000,50'],
    ])
  })
  it('con varias consultas, una que falló o filas anchas, el globo no repite nada', () => {
    expect(datosEnGlobo([ventas, ventas])).toEqual([])
    expect(datosEnGlobo([{ ...ventas, estado: 'ERROR' }])).toEqual([])
    expect(datosEnGlobo([{ ...ventas, resultado: { dias: ventas.resultado.dias } }])).toEqual([])
  })
  it('la hoja muestra todo lo que devolvió la consulta, sin centavos ni ids', () => {
    const [u] = datosUsados([ventas])
    expect(u.titulo).toBe('Ventas · 30/12')
    expect(u.grupos.map((g) => g.titulo)).toEqual(['', 'Por medio de pago', 'Por día'])
    expect(u.grupos[0].tabla.filas).toEqual([
      ['Tickets', '2'],
      ['Neto', '$9.000,50'],
    ])
    expect(u.grupos[1].tabla.filas[0]).toEqual(['Efectivo', '$6.000,00'])
    expect(JSON.stringify(u)).not.toMatch(/900050|centavos/)
  })
  it('un paso que falló dice el motivo y uno recortado lo avisa', () => {
    const [mal, corto] = datosUsados([
      { ...ventas, estado: 'ERROR', resultado: { error: 'El período es muy largo.' } },
      { ...ventas, recortado: true },
    ])
    expect([mal.motivo, mal.grupos]).toEqual(['El período es muy largo.', []])
    expect([corto.motivo, corto.recortado]).toEqual([null, true])
  })
  it('el botón nombra las consultas; con una sola, también el período', () => {
    expect(textoUsados([ventas])).toBe('Datos usados: ventas · 30/12')
    expect(textoUsados([ventas, { ...ventas, herramienta: 'productos_mas_vendidos', argumentos: { dias: 7 } }])).toBe('Datos usados: ventas, más vendidos')
  })
})

describe('borradores', () => {
  const ahora = new Date('2026-12-30T12:00:00Z')
  it('la compra se revisa en la PC, sin botón', () => {
    const b = { tipo: 'COMPRA_A_REVISAR' as const, pasoId: 1, lecturaId: 5, venceEn: '2026-12-31T11:58:00Z', totalCentavos: 24_185_000 }
    expect(tarjetaDe(b, false, ahora)).toEqual({ titulo: 'Compra a revisar · $241.850,00', texto: 'Revisala en la PC, en Compras. Vence en 23 h 58 min.' })
    expect(tarjetaDe({ ...b, venceEn: '2026-12-30T11:00:00Z' }, false, ahora).texto).toBe('Ya no está para revisar.')
  })
  it('ofertas, pedidos y etiquetas abren su lista, en cada vista', () => {
    const oferta = { tipo: 'OFERTA' as const, pasoId: 1, ofertaId: 3 }
    expect(tarjetaDe(oferta, false).boton).toEqual({ texto: 'Ver las ofertas', ruta: '#/compras/ofertas' })
    expect(tarjetaDe(oferta, true).boton?.ruta).toBe('#/ofertas')
    expect(tarjetaDe({ tipo: 'PEDIDO', pasoId: 1, pedidoId: 3, yaHabia: false }, false).boton?.ruta).toBe('#/compras/pedidos')
    expect(tarjetaDe({ tipo: 'ETIQUETAS', pasoId: 1, etiquetaIds: [1], yaEstaban: ['Yerba'] }, false).titulo).toBe('2 etiquetas en Imprimir')
    expect(tarjetaDe({ tipo: 'ETIQUETAS', pasoId: 1, etiquetaIds: [1], yaEstaban: [] }, false).titulo).toBe('1 etiqueta en Imprimir')
  })
})

describe('textos', () => {
  it('cupo, con lecturas de boleta solo si se usó una foto', () => {
    expect(textoCupo({ usados: 3, total: 30 }, null)).toBe('Te quedan 27 de 30 consultas hoy.')
    expect(textoCupo({ usados: 29, total: 30 }, null)).toBe('Te queda 1 de 30 consultas hoy.')
    expect(textoCupo({ usados: 3, total: 30 }, 28)).toBe('Te quedan 27 de 30 consultas y 28 lecturas de boleta hoy.')
  })
  it('lo que se arregla en la PC lo dice', () => {
    expect(sinRespuesta('desactivado')).toEqual({ titulo: 'El asistente está apagado', texto: 'Se prende en la PC, en Configuración › Asistente e IA.' })
    expect(sinRespuesta('sin_clave').titulo).toBe('Falta activar la IA')
    expect(sinRespuesta('clave_danada').titulo).toBe('No se puede leer la clave guardada')
  })
})

describe('se corta la conexión con el local', () => {
  async function conCorte(textoSinConexion?: string): Promise<EstadoVista> {
    let e!: EstadoVista
    const cliente = {
      estado: async () => ({ disponible: true, motivo: null, modelo: 'm', cupoDiario: 30, usadosHoy: 0, maxPasos: 6, plazoSegundos: 90, ocupado: false }),
      conversaciones: async () => ({ conversaciones: [], siguienteAntesDeId: null }),
      enviar: async () => {
        throw new ErrorApi('sin_conexion', SIN_CONEXION_LOCAL, 0)
      },
    } as unknown as ClienteAsistente
    const ctl = crearAsistente({ cliente, alCambiar: (n) => (e = n), textoSinConexion })
    await ctl.iniciar()
    ctl.escribir('¿Cuánto vendí?')
    await ctl.enviar()
    ctl.destruir()
    return e
  }
  it('no le echa la culpa a internet y la pregunta queda en el campo', async () => {
    const e = await conCorte(SIN_CONEXION_LOCAL)
    expect([e.aviso?.texto, e.texto]).toEqual([SIN_CONEXION_LOCAL, '¿Cuánto vendí?'])
  })
  it('en la PC sigue el texto de siempre', async () => {
    expect((await conCorte()).aviso?.texto).toBe(MENSAJE_SIN_CONEXION_IA)
  })
})
