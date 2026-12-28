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
import TarjetasBorrador from './TarjetasBorrador.svelte'
import TarjetaCompra from './TarjetaCompra.svelte'
import TarjetaPedido from './TarjetaPedido.svelte'
import TarjetaEtiquetas from './TarjetaEtiquetas.svelte'
import TarjetaOferta from './TarjetaOferta.svelte'
import type { AdjuntoVista } from '../../lib/asistenteVista'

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
    expect(texto(h)).toContain('Usó 1 consulta: más vendidos. Ver los datos')
    expect(h).toContain('aria-expanded="false"')
    expect(h).not.toContain('asistente-pasos')
  })
  it('sin pasos no se dibuja nada', () => {
    expect(texto(render(DatosUsados, { props: { pasos: [] } }).body)).toBe('')
  })
  it('abierta: nombre en criollo, período, estado y filas; «Ver datos» solo con OK y filas', () => {
    const pasos = [
      paso(1),
      paso(2, { herramienta: 'cambiar_precio', estado: 'RECHAZADA', filas: 0, resultado: null, argumentos: {} }),
      paso(3, { estado: 'OK', filas: 0 }),
    ]
    const h = render(DatosUsados, { props: { pasos, abierto: true } }).body
    const t = texto(h)
    expect(t).toContain('Más vendidos · últimos 7 días Bien 1 fila')
    expect(t).toContain('Cambiar un precio Rechazada')
    expect(h.match(/data-testid="asistente-ver-datos"/g)).toHaveLength(1)
    expect(t).not.toContain('productos_mas_vendidos')
    expect(t).not.toContain('cambiar_precio')
  })
  it('los datos son texto y nunca muestran los centavos internos', () => {
    const h = render(DatosUsados, { props: { pasos: [paso(1)], abierto: true } }).body
    expect(h).not.toContain('7200000')
  })
})

describe('PanelNoDisponible', () => {
  it('sin clave: qué falta y «Cargar la clave»', () => {
    const h = render(PanelNoDisponible, { props: { motivo: 'sin_clave' } }).body
    expect(texto(h)).toContain('Falta activar la IA. Sin la clave el asistente no puede responder. Cargar la clave')
  })
  it('cupo agotado: cuántas eran y sin botón', () => {
    const h = render(PanelNoDisponible, { props: { motivo: 'cupo', cupo: 30 } }).body
    expect(texto(h)).toContain('Ya usaste las 30 consultas de hoy.')
    expect(h).not.toContain('<button')
  })
  it('el Dueño sin verificar puede cambiar de usuario y no va a Configuración', () => {
    const h = render(PanelNoDisponible, { props: { motivo: 'sin_verificar' } }).body
    expect(texto(h)).toContain('Cambiar de usuario')
    expect(h).not.toContain('asistente-ir-config')
  })
  // RF-82, RN-21, ADR 0133, FIX-20261228 R-5
  it('opera el Dueño sin verificar: «Falta tu PIN» y «Poner el PIN», sin «Cambiar de usuario»', () => {
    const h = render(PanelNoDisponible, { props: { motivo: 'sin_verificar', esDueno: true, onPonerPin: noop } }).body
    const t = texto(h)
    expect(t).toContain('Falta tu PIN Poné tu PIN de Dueño para usar el asistente. Poner el PIN')
    // RF-82, punto 64: el panel se llama «Conversación» y el motivo va una sola vez.
    expect(t).toContain('Conversación')
    expect(t.match(/Falta tu PIN/g)).toHaveLength(1)
    expect(h).toMatch(/<button[^>]*data-testid="asistente-poner-pin"/)
    expect(t).not.toContain('No es el Dueño')
    expect(t).not.toContain('Cambiar de usuario')
    expect(h).not.toContain('asistente-cambiar-usuario')
  })
  // RF-82, RN-21 (queda como hoy)
  it('opera un Cajero: «El asistente es solo para el Dueño.» con «Cambiar de usuario», sin pedir PIN', () => {
    const h = render(PanelNoDisponible, { props: { motivo: 'sin_verificar', esDueno: false } }).body
    expect(texto(h)).toContain('El asistente es solo para el Dueño.')
    expect(texto(h)).toContain('Cambiar de usuario')
    expect(h).not.toContain('asistente-poner-pin')
  })
})

describe('PiePregunta', () => {
  const base = { texto: '', respondiendo: false, apagado: false, bordeRojo: false, onTexto: noop, onEnviar: noop }
  it('«Preguntar» se ve activo con el campo vacío (lámina; el envío vacío lo ignora `asistenteVista`)', () => {
    const apagado = /<button(?=[^>]*data-testid="asistente-enviar")[^>]*\sdisabled=""/
    expect(render(PiePregunta, { props: base }).body).not.toMatch(apagado)
    expect(render(PiePregunta, { props: { ...base, respondiendo: true } }).body).toMatch(apagado)
    expect(render(PiePregunta, { props: { ...base, apagado: true } }).body).toMatch(apagado)
  })

  it('respondiendo: el campo apagado y avisa que espere', () => {
    const h = render(PiePregunta, { props: { ...base, texto: 'hola', respondiendo: true } }).body
    expect(h).toContain('Esperá a que termine de responder')
    // La pregunta enviada no queda escrita: taparía el aviso.
    expect(h).not.toContain('value="hola"')
    expect(h).toMatch(/<input[^>]*\sdisabled=""/)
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
  const base = { historial: hist, elegida: 7, hayMas: false, cargandoMas: false, bloqueada: false, ahora: new Date('2026-12-17T20:00:00Z'), onElegir: noop, onMas: noop }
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
  const base = { mensajes: [], pendiente: null, cargando: false }
  const respuesta = { clave: 'a', rol: 'ASISTENTE' as const, texto: 'Hay 3.', estado: 'RESPONDIDO', pasos: [], adjunto: null, borradores: [] }
  it('la respuesta nunca es HTML del modelo: el HTML se ve literal y solo las negritas ** se dibujan', () => {
    const h = render(Conversacion, { props: { ...base, mensajes: [{ ...respuesta, texto: '**hola** <b>x</b>' }] } }).body
    expect(h.replace(/<!--[^>]*-->/g, '')).toContain('<b>hola</b> &lt;b>x&lt;/b>')
    expect(h).not.toContain('<b>x</b>')
  })
  it('respondiendo: la pregunta, el paso y «Cancelar»', () => {
    const t = texto(render(Conversacion, { props: { ...base, pendiente: '¿Cuánto vendí?', paso: 2, maxPasos: 6 } }).body)
    expect(t).toContain('¿Cuánto vendí?')
    expect(t).toContain('Buscando en tus datos… paso 2 de 6 Cancelar')
  })
  it('«Armar una oferta con estos» solo si la respuesta nombra productos', () => {
    expect(render(Conversacion, { props: { ...base, mensajes: [{ ...respuesta, productoIds: [1, 2] }] } }).body).toContain('asistente-armar-oferta')
    expect(render(Conversacion, { props: { ...base, mensajes: [respuesta] } }).body).not.toContain('asistente-armar-oferta')
  })
})

// RF-83 (T-PC6-09, tanda 2): la boleta que se adjunta en el pie.
const adjuntoBase: AdjuntoVista = { foto: new Blob([new Uint8Array(1)], { type: 'image/jpeg' }), nombre: 'boleta-sur.jpg', bytes: 2516582, proveedorId: null, error: null }
const proveedores = [
  { id: 7, nombre: 'Distribuidora Sur' },
  { id: 8, nombre: '<b>Mayorista</b>' },
]

describe('PiePregunta con adjunto', () => {
  const base = { texto: '', respondiendo: false, apagado: false, bordeRojo: false, onTexto: noop, onEnviar: noop, proveedores }
  it('sin foto: «Adjuntar una boleta» y un input que solo acepta JPG y PNG, sin proveedor', () => {
    const h = render(PiePregunta, { props: base }).body
    expect(texto(h)).toContain('Adjuntar una boleta')
    expect(h).toContain('accept="image/jpeg,image/png"')
    expect(h).not.toContain('asistente-tira')
  })
  it('con foto: el proveedor, «Quitar la foto» y el nombre del archivo', () => {
    const h = render(PiePregunta, { props: { ...base, adjunto: adjuntoBase } }).body
    expect(texto(h)).toContain('Proveedor:')
    expect(h).toMatch(/<option value="quitar"[^>]*>Quitar la foto/)
    expect(texto(h)).toContain('boleta-sur.jpg')
    expect(h).not.toContain('aria-invalid="true"')
  })
  it('error de proveedor o de foto, marcado', () => {
    expect(render(PiePregunta, { props: { ...base, adjunto: { ...adjuntoBase, error: 'proveedor' } } }).body).toContain('aria-invalid="true"')
    expect(render(PiePregunta, { props: { ...base, adjunto: { ...adjuntoBase, error: 'foto' } } }).body).toContain('data-error-foto')
  })
  it('el nombre del archivo y del proveedor son texto, nunca HTML', () => {
    const h = render(PiePregunta, { props: { ...base, adjunto: { ...adjuntoBase, nombre: '<img src=x onerror=alert(1)>.jpg' } } }).body
    expect(h).not.toContain('<img src=x')
    expect(h).not.toContain('<b>Mayorista</b>')
  })
  it('respondiendo o con el cupo agotado, el botón apagado', () => {
    const apagado = /<button(?=[^>]*data-testid="asistente-adjuntar")[^>]*\sdisabled=""/
    expect(render(PiePregunta, { props: { ...base, respondiendo: true } }).body).toMatch(apagado)
    expect(render(PiePregunta, { props: { ...base, apagado: true } }).body).toMatch(apagado)
    expect(render(PiePregunta, { props: base }).body).not.toMatch(apagado)
  })
})

describe('Conversacion: pregunta con boleta', () => {
  const base = { mensajes: [], pendiente: null, cargando: false, proveedores }
  const duenoConBoleta = { clave: 'a', rol: 'DUENO' as const, texto: 'Cargala', estado: null, pasos: [], adjunto: { id: 3, proveedorId: 7, bytes: 2516582 }, borradores: [] }
  it('bajo la pregunta, «Boleta · <proveedor>» sin la foto', () => {
    const h = render(Conversacion, { props: { ...base, mensajes: [duenoConBoleta] } }).body
    expect(texto(h)).toContain('Boleta · Distribuidora Sur Cargala')
    expect(h).not.toContain('<img')
  })
  it('proveedor que ya no está en la lista: solo «Boleta»', () => {
    const h = render(Conversacion, { props: { ...base, mensajes: [{ ...duenoConBoleta, adjunto: { id: 3, proveedorId: 99, bytes: 1 } }] } }).body
    expect(texto(h)).toContain('Boleta Cargala')
    expect(texto(h)).not.toContain('Boleta ·')
  })
  it('mientras responde, la pregunta pendiente también lleva la boleta', () => {
    const h = render(Conversacion, { props: { ...base, pendiente: 'Cargala', adjuntoPendiente: { proveedorId: 7, nombre: 'boleta-sur.jpg' } } }).body
    expect(texto(h)).toContain('boleta-sur.jpg Cargala')
  })
  it('un nombre de proveedor con HTML se ve literal', () => {
    const h = render(Conversacion, { props: { ...base, mensajes: [{ ...duenoConBoleta, adjunto: { id: 3, proveedorId: 8, bytes: 1 } }] } }).body
    expect(h).not.toContain('<b>Mayorista</b>')
  })
})

describe('TarjetasBorrador (RF-83, tanda 3)', () => {
  const cb = { onVerEtiquetas: noop, onRevisarOferta: noop, onRevisarCompra: noop, onVerCompra: noop, onLeerBoleta: noop, onVerPedido: noop, onComprobarCompra: noop }
  const todos = [
    { tipo: 'ETIQUETAS' as const, pasoId: 1, etiquetaIds: [1, 2, 3], yaEstaban: ['Pepsi 2,25 L'] },
    { tipo: 'OFERTA' as const, pasoId: 2, ofertaId: 9 },
    { tipo: 'COMPRA_A_REVISAR' as const, pasoId: 3, lecturaId: 5, venceEn: '2026-12-19T10:00:00Z' },
    { tipo: 'PEDIDO' as const, pasoId: 4, pedidoId: 12, yaHabia: false },
  ]
  const compra = { borrador: todos[2] as never, proveedor: 'Distribuidora Sur', onRevisarCompra: noop, onVerCompra: noop, onLeerBoleta: noop, onComprobar: noop }
  it('una tarjeta por tipo, cada una con su botón', () => {
    const h = render(TarjetasBorrador, { props: { ...cb, borradores: todos, compras: { 5: { tipo: 'revisando', venceEn: '2026-12-19T10:00:00Z' } } } }).body
    const t = texto(h)
    expect(t).toContain('Etiquetas · 3 en la cola')
    expect(t).toContain('1 ya estaba pendiente')
    for (const boton of ['Abrir las etiquetas', 'Abrir la oferta', 'Revisar la compra', 'Abrir el pedido']) expect(t).toContain(boton)
    expect(t).toContain('Compra a revisar')
    expect(h.match(/data-testid="asistente-borrador"/g)).toHaveLength(4)
  })
  it('sin borradores no dibuja nada', () => {
    expect(texto(render(TarjetasBorrador, { props: { ...cb, borradores: [], compras: {} } }).body)).toBe('')
  })
  it('etiquetas: varias que ya estaban', () => {
    const varias = texto(render(TarjetaEtiquetas, { props: { borrador: { tipo: 'ETIQUETAS', pasoId: 1, etiquetaIds: [1, 2], yaEstaban: ['<b>x</b>', 'y'] }, onVerEtiquetas: noop } }).body)
    expect(varias).toContain('2 ya estaban pendientes')
  })
  it('oferta: el botón aunque todavía no cargaron los datos', () => {
    const h = render(TarjetaOferta, { props: { borrador: { tipo: 'OFERTA', pasoId: 2, ofertaId: 9 }, onRevisarOferta: noop } }).body
    expect(texto(h)).toContain('Abrir la oferta')
  })
  it('compra vencida: «Vencida» y «Leer de nuevo»', () => {
    const t = texto(render(TarjetaCompra, { props: { ...compra, estado: { tipo: 'vencida' } } }).body)
    expect(t).toContain('Vencida')
    expect(t).toContain('Leer de nuevo')
    expect(t).not.toContain('Revisar la compra')
  })
  it('compra ya cargada: lo dice y lleva a la compra', () => {
    const t = texto(render(TarjetaCompra, { props: { ...compra, estado: { tipo: 'cargada', compraId: 41 } } }).body)
    expect(t).toContain('Esa boleta ya se cargó como compra.')
    expect(t).toContain('Ver la compra')
    expect(t).not.toContain('Revisar la compra')
  })
  it('compra sin respuesta de la consulta (red o error): el botón queda activo y la revisión resuelve', () => {
    const h = render(TarjetaCompra, { props: compra }).body
    expect(h).not.toMatch(/<button(?=[^>]*data-testid="asistente-revisar-compra")[^>]*\sdisabled=""/)
  })
  it('pedido que ya había: la aclaración', () => {
    const h = render(TarjetaPedido, { props: { borrador: { tipo: 'PEDIDO', pasoId: 4, pedidoId: 12, yaHabia: true }, onVerPedido: noop } }).body
    expect(texto(h)).toContain('Ya había uno armado.')
  })
  it('el nombre del proveedor con HTML se ve literal', () => {
    const h = render(TarjetaCompra, { props: { ...compra, proveedor: '<img src=x onerror=alert(1)>' } }).body
    expect(h).not.toContain('<img src=x')
  })
})

describe('DatosUsados: motivo de un paso con error (decisión 6)', () => {
  it('pone el motivo bajo el nombre', () => {
    const h = render(DatosUsados, { props: { abierto: true, pasos: [paso(1, { herramienta: 'armar_reposicion', estado: 'ERROR', filas: 0, resultado: { error: 'Ya hice ese borrador en este pedido.' } })] } }).body
    expect(texto(h)).toContain('Ya hice ese borrador en este pedido.')
    expect(texto(h)).toContain('Falló')
  })
  it('un paso bien no muestra motivo y un motivo con HTML es literal', () => {
    expect(texto(render(DatosUsados, { props: { abierto: true, pasos: [paso(1, { resultado: { error: 'x' } })] } }).body)).not.toContain(' x ')
    const h = render(DatosUsados, { props: { abierto: true, pasos: [paso(1, { estado: 'ERROR', resultado: { error: '<b>hola</b>' } })] } }).body
    expect(h).not.toContain('<b>hola</b>')
  })
})
