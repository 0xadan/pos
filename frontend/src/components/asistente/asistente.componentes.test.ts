// T-PC5-10 tanda 4 (RF-82, HU-23): componentes del Asistente, HTML inicial con svelte/server.
import { render } from 'svelte/server'
import { describe, expect, it } from 'vitest'
import type { PasoAsistente } from '../../lib/asistente'
import type { ResumenConversacion } from '../../lib/asistenteApi'
import Conversacion from './Conversacion.svelte'
import DatosUsados from './DatosUsados.svelte'
import ListaHistorial from './ListaHistorial.svelte'
import PanelNoDisponible from './PanelNoDisponible.svelte'
import PiePregunta from './PiePregunta.svelte'

const texto = (h: string) => h.replace(/<!--[^>]*-->/g, '').replace(/<[^>]+>/g, ' ').replace(/\s+/g, ' ').trim()
const noop = () => {}

const paso = (n: number, cambios: Partial<PasoAsistente> = {}): PasoAsistente => ({
  id: n,
  numero: n,
  herramienta: 'productos_mas_vendidos',
  argumentos: { dias: 7, limite: 10 },
  estado: 'OK',
  resultado: { productos: [{ producto: 'Coca-Cola 2,25 L', cantidad: '48 u.', monto: '$72.000', monto_centavos: 7200000 }] },
  filas: 1,
  recortado: false,
  ...cambios,
})

describe('DatosUsados', () => {
  it('cerrada por defecto: solo la línea «Usó N consulta(s)» con aria-expanded', () => {
    const h = render(DatosUsados, { props: { pasos: [paso(1)] } }).body
    expect(texto(h)).toContain('Usó 1 consulta')
    expect(h).toContain('aria-expanded="false"')
    expect(h).not.toContain('asistente-pasos')
  })
  it('sin pasos no se dibuja nada', () => {
    expect(texto(render(DatosUsados, { props: { pasos: [] } }).body)).toBe('')
  })
  it('abierta: nombre corto y real, pedido, estado y filas; «Ver datos» solo con OK y filas', () => {
    const pasos = [
      paso(1),
      paso(2, { herramienta: 'cambiar_precio', estado: 'RECHAZADA', filas: 0, resultado: null, argumentos: {} }),
      paso(3, { estado: 'OK', filas: 0 }),
    ]
    const h = render(DatosUsados, { props: { pasos, abierto: true } }).body
    const t = texto(h)
    expect(t).toContain('Más vendidos productos_mas_vendidos dias: 7 · limite: 10 ✓ Bien 1')
    expect(t).toContain('cambiar_precio — ✕ Rechazada')
    expect(h.match(/data-testid="asistente-ver-datos"/g)).toHaveLength(1)
    // la función fuera de la tabla muestra solo su nombre real
    expect(t).not.toContain('cambiar_precio cambiar_precio')
  })
  it('los datos son texto y nunca muestran los centavos internos', () => {
    const h = render(DatosUsados, { props: { pasos: [paso(1)], abierto: true } }).body
    expect(h).not.toContain('7200000')
  })
})

describe('PanelNoDisponible', () => {
  it('con el texto del contrato y «Ir a Configuración»', () => {
    const h = render(PanelNoDisponible, { props: { motivo: 'sin_clave', texto: 'Falta cargar la clave de la IA.', onIrAConfiguracion: noop } }).body
    expect(texto(h)).toContain('Falta cargar la clave de la IA. Ir a Configuración')
  })
  it('el Dueño sin verificar no tiene botón', () => {
    const h = render(PanelNoDisponible, { props: { motivo: 'sin_verificar', texto: 'Entrá como Dueño con tu PIN para usar el asistente.', onIrAConfiguracion: noop } }).body
    expect(h).not.toContain('asistente-ir-config')
  })
})

describe('PiePregunta', () => {
  const base = { texto: '', respondiendo: false, apagado: false, bordeRojo: false, onTexto: noop, onEnviar: noop, onCancelar: noop }
  it('«Enviar» apagado con el campo vacío y activo con texto', () => {
    const apagado = /<button[^>]*\sdisabled(=|\s|>)[^>]*data-testid="asistente-enviar"/
    expect(render(PiePregunta, { props: base }).body).toMatch(apagado)
    expect(render(PiePregunta, { props: { ...base, texto: 'hola' } }).body).not.toMatch(apagado)
  })
  it('respondiendo: «Cancelar» y el campo apagado', () => {
    const h = render(PiePregunta, { props: { ...base, texto: 'hola', respondiendo: true } }).body
    expect(h).toContain('asistente-cancelar')
    expect(h).not.toContain('asistente-enviar')
    expect(h).toMatch(/<input[^>]*\sdisabled(=|\s|\/|>)/)
  })
  it('borde rojo solo con datos inválidos', () => {
    expect(render(PiePregunta, { props: { ...base, bordeRojo: true } }).body).toContain('border-error')
    expect(render(PiePregunta, { props: base }).body).not.toContain('border-error')
  })
})

describe('ListaHistorial', () => {
  const hist: ResumenConversacion[] = [
    { id: 7, primeraPregunta: '¿Qué fue lo más vendido esta semana?', creadoEn: '2026-12-17T13:42:10.000Z', mensajes: 2 } as unknown as ResumenConversacion,
    { id: 6, primeraPregunta: '¿Cuánto vendí ayer?', creadoEn: '2026-12-16T12:00:00.000Z', mensajes: 2 } as unknown as ResumenConversacion,
  ]
  const base = { historial: hist, elegida: 7, hayMas: false, cargandoMas: false, bloqueada: false, ahora: new Date('2026-12-17T20:00:00Z'), onElegir: noop, onNueva: noop, onMas: noop }
  it('fila elegida con aria-current y «Cargar más» solo con cursor', () => {
    const h = render(ListaHistorial, { props: base }).body
    expect(h.match(/aria-current="true"/g)).toHaveLength(1)
    expect(h).not.toContain('asistente-mas')
    expect(render(ListaHistorial, { props: { ...base, hayMas: true } }).body).toContain('asistente-mas')
  })
  it('sin historial dice «Todavía no hay consultas.»', () => {
    expect(texto(render(ListaHistorial, { props: { ...base, historial: [], elegida: null } }).body)).toContain('Todavía no hay consultas.')
  })
})

describe('Conversacion', () => {
  const base = { mensajes: [], pendiente: null, cargando: false, vacio: true, ejemplosActivos: true, onEjemplo: noop }
  it('vacía: los 4 ejemplos', () => {
    const h = render(Conversacion, { props: base }).body
    expect(h.match(/data-testid="asistente-ejemplo"/g)).toHaveLength(4)
  })
  it('la respuesta es texto plano: el HTML y el Markdown se ven literales', () => {
    const h = render(Conversacion, {
      props: { ...base, vacio: false, mensajes: [{ clave: 'a', rol: 'ASISTENTE', texto: '**hola** <b>x</b>', estado: 'RESPONDIDO', pasos: [], adjunto: null, borradores: [] }] },
    }).body
    expect(h).toContain('**hola** &lt;b>x&lt;/b>')
    expect(h).not.toContain('<b>x</b>')
  })
  it('respondiendo: la pregunta y «El asistente está respondiendo…»', () => {
    const t = texto(render(Conversacion, { props: { ...base, vacio: false, pendiente: '¿Cuánto vendí?' } }).body)
    expect(t).toContain('¿Cuánto vendí?')
    expect(t).toContain('El asistente está respondiendo…')
  })
})
