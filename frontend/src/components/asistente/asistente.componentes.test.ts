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
import TiraAdjunto from './TiraAdjunto.svelte'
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

// RF-83 (T-PC6-09, tanda 2): la boleta que se adjunta en el pie.
const adjuntoBase: AdjuntoVista = { foto: new Blob([new Uint8Array(1)], { type: 'image/jpeg' }), nombre: 'boleta-sur.jpg', bytes: 2516582, proveedorId: null, error: null }
const proveedores = [
  { id: 7, nombre: 'Distribuidora Sur' },
  { id: 8, nombre: '<b>Mayorista</b>' },
]

describe('TiraAdjunto', () => {
  const base = { adjunto: adjuntoBase, proveedores, onProveedor: noop, onQuitar: noop }
  it('foto de la boleta, nombre y peso, proveedor y «Quitar»', () => {
    const h = render(TiraAdjunto, { props: base }).body
    const t = texto(h)
    expect(t).toContain('Foto de la boleta')
    expect(t).toContain('boleta-sur.jpg · 2,4 MB')
    expect(t).toContain('Proveedor')
    expect(t).toContain('Distribuidora Sur')
    expect(h).toContain('asistente-adjunto-quitar')
    expect(h).not.toContain('aria-invalid="true"')
  })
  it('error de proveedor: el desplegable en rojo; la foto no', () => {
    const h = render(TiraAdjunto, { props: { ...base, adjunto: { ...adjuntoBase, error: 'proveedor' } } }).body
    expect(h).toContain('aria-invalid="true"')
    expect(h).not.toContain('data-error-foto')
  })
  it('error de foto: la miniatura en rojo', () => {
    const h = render(TiraAdjunto, { props: { ...base, adjunto: { ...adjuntoBase, error: 'foto' } } }).body
    expect(h).toContain('data-error-foto')
    expect(h).not.toContain('aria-invalid="true"')
  })
  it('el nombre del archivo y del proveedor son texto, nunca HTML', () => {
    const h = render(TiraAdjunto, { props: { ...base, adjunto: { ...adjuntoBase, nombre: '<img src=x onerror=alert(1)>.jpg' } } }).body
    expect(h).not.toContain('<img src=x')
    expect(h).not.toContain('<b>Mayorista</b>')
    expect(h).toContain('&lt;b>Mayorista&lt;/b>')
  })
})

describe('PiePregunta con adjunto', () => {
  const base = { texto: '', respondiendo: false, apagado: false, bordeRojo: false, onTexto: noop, onEnviar: noop, onCancelar: noop, proveedores }
  it('sin foto: «Adjuntar boleta» y un input de archivo que solo acepta JPG y PNG, sin tira', () => {
    const h = render(PiePregunta, { props: base }).body
    expect(texto(h)).toContain('Adjuntar boleta')
    expect(h).toContain('type="file"')
    expect(h).toContain('accept="image/jpeg,image/png"')
    expect(h).not.toContain('asistente-tira')
  })
  it('con foto: «Cambiar foto» y la tira arriba del campo', () => {
    const h = render(PiePregunta, { props: { ...base, adjunto: adjuntoBase } }).body
    expect(texto(h)).toContain('Cambiar foto')
    expect(h.indexOf('asistente-tira')).toBeGreaterThan(-1)
    expect(h.indexOf('asistente-tira')).toBeLessThan(h.indexOf('asistente-campo'))
  })
  it('respondiendo o con el cupo agotado: el botón apagado y sin tira', () => {
    const apagado = /<button[^>]*\sdisabled(=|\s|>)[^>]*data-testid="asistente-adjuntar"/
    expect(render(PiePregunta, { props: { ...base, respondiendo: true, adjunto: adjuntoBase } }).body).toMatch(apagado)
    expect(render(PiePregunta, { props: { ...base, respondiendo: true, adjunto: adjuntoBase } }).body).not.toContain('asistente-tira')
    expect(render(PiePregunta, { props: { ...base, apagado: true } }).body).toMatch(apagado)
    expect(render(PiePregunta, { props: base }).body).not.toMatch(apagado)
  })
})

describe('Conversacion: pregunta con boleta', () => {
  const base = { mensajes: [], pendiente: null, cargando: false, vacio: false, ejemplosActivos: true, onEjemplo: noop, proveedores }
  const duenoConBoleta = { clave: 'a', rol: 'DUENO' as const, texto: 'Cargala', estado: null, pasos: [], adjunto: { id: 3, proveedorId: 7, bytes: 2516582 }, borradores: [] }
  it('bajo la pregunta, «Boleta · <proveedor>» sin la foto', () => {
    const h = render(Conversacion, { props: { ...base, mensajes: [duenoConBoleta] } }).body
    expect(texto(h)).toContain('Cargala Boleta · Distribuidora Sur')
    expect(h).not.toContain('<img')
  })
  it('proveedor que ya no está en la lista: solo «Boleta»', () => {
    const h = render(Conversacion, { props: { ...base, mensajes: [{ ...duenoConBoleta, adjunto: { id: 3, proveedorId: 99, bytes: 1 } }] } }).body
    expect(texto(h)).toContain('Cargala Boleta')
    expect(texto(h)).not.toContain('Boleta ·')
  })
  it('mientras responde, la pregunta pendiente también lleva la boleta', () => {
    const h = render(Conversacion, { props: { ...base, pendiente: 'Cargala', adjuntoPendiente: { proveedorId: 7 } } }).body
    expect(texto(h)).toContain('Cargala Boleta · Distribuidora Sur')
  })
  it('un nombre de proveedor con HTML se ve literal', () => {
    const h = render(Conversacion, { props: { ...base, mensajes: [{ ...duenoConBoleta, adjunto: { id: 3, proveedorId: 8, bytes: 1 } }] } }).body
    expect(h).not.toContain('<b>Mayorista</b>')
  })
})

describe('TarjetasBorrador (RF-83, tanda 3)', () => {
  const cb = { onVerEtiquetas: noop, onVerImagen: noop, onCartel: noop, onRevisarOferta: noop, onRevisarCompra: noop, onVerCompra: noop, onLeerBoleta: noop, onVerPedido: noop, onComprobarCompra: noop }
  const todos = [
    { tipo: 'ETIQUETAS' as const, pasoId: 1, etiquetaIds: [1, 2, 3], yaEstaban: ['Pepsi 2,25 L'] },
    { tipo: 'OFERTA' as const, pasoId: 2, ofertaId: 9 },
    { tipo: 'COMPRA_A_REVISAR' as const, pasoId: 3, lecturaId: 5, venceEn: '2026-12-19T10:00:00Z' },
    { tipo: 'PEDIDO' as const, pasoId: 4, pedidoId: 12, yaHabia: false },
  ]
  it('una tarjeta por tipo, cada una con su botón', () => {
    const h = render(TarjetasBorrador, { props: { ...cb, borradores: todos, compras: { 5: { tipo: 'revisando', venceEn: '2026-12-19T10:00:00Z' } } } }).body
    const t = texto(h)
    expect(t).toContain('3 etiquetas en la cola')
    expect(t).toContain('1 ya estaba pendiente')
    expect(t).toContain('Ver en etiquetas')
    expect(t).toContain('Ver imagen')
    expect(t).toContain('Cartel')
    expect(t).toContain('Revisar oferta')
    expect(t).toContain('Compra a revisar')
    expect(t).toContain('A revisar')
    expect(t).toContain('Revisar compra')
    expect(t).toContain('Ver pedido')
    expect(h.match(/data-testid="asistente-borrador"/g)).toHaveLength(4)
  })
  it('sin borradores no dibuja nada', () => {
    expect(texto(render(TarjetasBorrador, { props: { ...cb, borradores: [], compras: {} } }).body)).toBe('')
  })
  it('etiquetas: singular y varias que ya estaban', () => {
    const una = texto(render(TarjetaEtiquetas, { props: { borrador: { tipo: 'ETIQUETAS', pasoId: 1, etiquetaIds: [1], yaEstaban: [] }, onVerEtiquetas: noop } }).body)
    expect(una).toContain('1 etiqueta en la cola')
    expect(una).not.toContain('ya estaba')
    const varias = texto(render(TarjetaEtiquetas, { props: { borrador: { tipo: 'ETIQUETAS', pasoId: 1, etiquetaIds: [1, 2], yaEstaban: ['<b>x</b>', 'y'] }, onVerEtiquetas: noop } }).body)
    expect(varias).toContain('2 ya estaban pendientes')
  })
  it('oferta: los tres botones aunque todavía no cargaron los datos', () => {
    const h = render(TarjetaOferta, { props: { borrador: { tipo: 'OFERTA', pasoId: 2, ofertaId: 9 }, onVerImagen: noop, onCartel: noop, onRevisarOferta: noop } }).body
    expect(texto(h)).toContain('Ver imagen Cartel Revisar oferta')
  })
  it('compra con 410: «! Vencida» y «Leer de nuevo» en lugar de «Revisar compra» (lienzo 00f4), sin la barra roja', () => {
    const h = render(TarjetaCompra, { props: { borrador: todos[2] as never, estado: { tipo: 'vencida' }, proveedor: 'Distribuidora Sur', onRevisarCompra: noop, onVerCompra: noop, onLeerBoleta: noop, onComprobar: noop } }).body
    const t = texto(h)
    expect(t).toContain('! Vencida')
    expect(t).toContain('Leer de nuevo')
    expect(t).not.toContain('Pasaron más de 24 horas')
    expect(t).not.toContain('Revisar compra')
    expect(h).toContain('data-testid="asistente-leer-boleta"')
  })
  it('compra con 409: «✓ Cargada», botón apagado y aviso con «Ver compra»', () => {
    const h = render(TarjetaCompra, { props: { borrador: todos[2] as never, estado: { tipo: 'cargada', compraId: 41 }, proveedor: 'Distribuidora Sur', onRevisarCompra: noop, onVerCompra: noop, onLeerBoleta: noop, onComprobar: noop } }).body
    const t = texto(h)
    expect(t).toContain('✓ Cargada')
    expect(t).toContain('Esa boleta ya se cargó como compra.')
    expect(t).toContain('Ver compra')
    expect(h).toMatch(/<button[^>]*\sdisabled(=|\s|>)[^>]*data-testid="asistente-revisar-compra"/)
  })
  it('compra abierta: botón activo y el proveedor', () => {
    const h = render(TarjetaCompra, { props: { borrador: todos[2] as never, estado: { tipo: 'revisando', venceEn: '2026-12-19T10:00:00Z' }, proveedor: 'Distribuidora Sur', onRevisarCompra: noop, onVerCompra: noop, onLeerBoleta: noop, onComprobar: noop } }).body
    expect(texto(h)).toContain('Distribuidora Sur')
    expect(h).not.toMatch(/<button[^>]*\sdisabled(=|\s|>)[^>]*data-testid="asistente-revisar-compra"/)
  })
  it('compra sin respuesta de la consulta (red o error): el botón queda activo y la revisión resuelve', () => {
    const h = render(TarjetaCompra, { props: { borrador: todos[2] as never, proveedor: 'Distribuidora Sur', onRevisarCompra: noop, onVerCompra: noop, onLeerBoleta: noop, onComprobar: noop } }).body
    expect(h).not.toMatch(/<button[^>]*\sdisabled(=|\s|>)[^>]*data-testid="asistente-revisar-compra"/)
  })
  it('pedido que ya había: la aclaración', () => {
    const h = render(TarjetaPedido, { props: { borrador: { tipo: 'PEDIDO', pasoId: 4, pedidoId: 12, yaHabia: true }, onVerPedido: noop } }).body
    expect(texto(h)).toContain('Ya había uno armado')
    expect(texto(h)).toContain('Ver pedido')
  })
  it('el nombre del proveedor con HTML se ve literal', () => {
    const h = render(TarjetaCompra, { props: { borrador: todos[2] as never, estado: { tipo: 'vencida' }, proveedor: '<img src=x onerror=alert(1)>', onRevisarCompra: noop, onVerCompra: noop, onLeerBoleta: noop, onComprobar: noop } }).body
    expect(h).not.toContain('<img src=x')
  })
})

describe('DatosUsados: motivo de un paso con error (decisión 6)', () => {
  it('pone el motivo bajo el nombre', () => {
    const h = render(DatosUsados, { props: { abierto: true, pasos: [paso(1, { herramienta: 'armar_reposicion', estado: 'ERROR', filas: 0, resultado: { error: 'Ya hice ese borrador en este pedido.' } })] } }).body
    expect(texto(h)).toContain('Ya hice ese borrador en este pedido.')
    expect(texto(h)).toContain('✕ Falló')
  })
  it('un paso bien no muestra motivo y un motivo con HTML es literal', () => {
    expect(texto(render(DatosUsados, { props: { abierto: true, pasos: [paso(1, { resultado: { error: 'x' } })] } }).body)).not.toContain(' x ')
    const h = render(DatosUsados, { props: { abierto: true, pasos: [paso(1, { estado: 'ERROR', resultado: { error: '<b>hola</b>' } })] } }).body
    expect(h).not.toContain('<b>hola</b>')
  })
})
