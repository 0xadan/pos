// T-PC5-06 tanda 1 (HU-12 «Mapa de productos», CP-67): cuerpo del mapa, HTML inicial con svelte/server.
import { render } from 'svelte/server'
import { describe, expect, it, vi } from 'vitest'
import type { Api } from '../../lib/api'
import mapaJSON from '../../lib/fixtures/mapaProductos.json'
import type { EstadoMapa, GrupoMapa } from '../../lib/rentabilidad'
import { crearClienteRentabilidad, type MapaProductos } from '../../lib/rentabilidadApi'
import CuerpoMapa from './CuerpoMapa.svelte'

const texto = (h: string) => h.replace(/<!--[^>]*-->/g, '').replace(/<[^>]+>/g, ' ').replace(/\s+/g, ' ').trim()
const noop = () => {}

async function mapa(cambios: (j: typeof mapaJSON) => void = () => {}): Promise<MapaProductos> {
  const j = JSON.parse(JSON.stringify(mapaJSON)) as typeof mapaJSON
  cambios(j)
  return crearClienteRentabilidad({ pedir: vi.fn().mockResolvedValue(j) } as unknown as Api).mapa(30)
}
function dibujar(estado: EstadoMapa, grupo: GrupoMapa = 'ESTRELLA'): string {
  return render(CuerpoMapa, { props: { estado, grupo, onGrupo: noop, onReintentar: noop, onCargarComisiones: noop } }).body
}
const listo = (m: MapaProductos): EstadoMapa => ({ tipo: 'listo', mapa: m, dias: 30 })

describe('CuerpoMapa', () => {
  it('cuatro tarjetas con nombre, cantidad y frases; la elegida con aria-pressed', async () => {
    const h = dibujar(listo(await mapa()))
    for (const g of ['ESTRELLA', 'GANCHO', 'INMOVILIZADO', 'A_REVISAR']) expect(h).toContain(`data-testid="mapa-grupo-${g}"`)
    expect(h.match(/aria-pressed="true"/g)).toHaveLength(1)
    expect(h).toMatch(/aria-pressed="true"[^>]*data-testid="mapa-grupo-ESTRELLA"|data-testid="mapa-grupo-ESTRELLA"[^>]*aria-pressed="true"/)
    const t = texto(h)
    expect(t).toContain('Estrella · 2')
    expect(t).toContain('A revisar · 1')
    // Sin grupo abierto: los cuatro paneles con sus frases.
    const p = texto(render(CuerpoMapa, { props: { estado: listo(await mapa()), grupo: null, onGrupo: noop, onReintentar: noop, onCargarComisiones: noop } }).body)
    expect(p).toContain('Se venden mucho y dejan buen margen. Que no falten.')
    expect(p).toContain('Pierden plata: lo que dejan no cubre el costo y la comisión.')
  })
  it('tabla del grupo elegido: Producto, Tickets, Vendido, Ganancia y Margen', async () => {
    const h = dibujar(listo(await mapa()))
    expect(texto(h)).toContain('Producto Tickets Vendido Ganancia Margen')
    expect(h.match(/data-testid="mapa-fila"/g)).toHaveLength(2)
    expect(texto(h)).toContain('Queso cremoso')
    expect(texto(h)).toContain('29 %')
    expect(texto(h)).not.toContain('Producto nuevo')
  })
  it('la neta estimada lleva ≈ con aria-label', async () => {
    const h = dibujar(listo(await mapa()))
    expect(h).toContain('aria-label="estimada"')
    expect(texto(h)).toContain('≈ $40.320')
  })
  it('A revisar: neta y margen con «− »', async () => {
    const t = texto(dibujar(listo(await mapa()), 'A_REVISAR'))
    expect(t).toContain('− $44,25')
    expect(t).toContain('− 2 %')
  })
  it('grupo vacío: «Sin productos en este grupo.»', async () => {
    const m = await mapa((j) => (j.productos = j.productos.filter((p) => p.categoria !== 'GANCHO')))
    const h = dibujar(listo(m), 'GANCHO')
    expect(texto(h)).toContain('Sin productos en este grupo.')
    expect(h).toContain('data-testid="mapa-vacio"')
    expect(texto(h)).toContain('Gancho · 0')
  })
  it('inmovilizado sin ventas: Tickets 0 y Margen «—»', async () => {
    const h = dibujar(listo(await mapa()), 'INMOVILIZADO')
    expect(texto(h)).toContain('Sal fina 500 g 0 $0 $0 —')
  })
  it('avisos en la misma caja ámbar', async () => {
    const m = await mapa((j) => {
      ;(j as { avisos: unknown[] }).avisos = [{ cuenta_cobro_id: 1, cuenta: 'A', medio: 'QR', cuotas: null, mensaje: 'La cuenta «A» no tiene comisión de QR cargada: se toma como cero.' }]
    })
    const h = dibujar(listo(m))
    expect(h).toContain('data-testid="rent-aviso"')
    expect(h).toContain('rent-cargar-comisiones')
  })
  it('error de carga y 400 con su mensaje', () => {
    const h = dibujar({ tipo: 'error' })
    expect(texto(h)).toContain('No se pudo cargar el informe.')
    expect(h).toContain('Reintentar')
    const f = dibujar({ tipo: 'fecha', mensaje: 'Días inválidos.' })
    expect(texto(f)).toContain('Días inválidos.')
  })
  it('U-016: un grupo vacío va en gris y sin «Ver la tabla»; con productos, como siempre', async () => {
    const m = await mapa((j) => (j.productos = j.productos.filter((p) => p.categoria !== 'GANCHO' && p.categoria !== 'INMOVILIZADO')))
    const h = render(CuerpoMapa, { props: { estado: listo(m), grupo: null, onGrupo: noop, onReintentar: noop, onCargarComisiones: noop } }).body
    expect(h).not.toContain('data-testid="mapa-grupo-GANCHO"')
    expect(h).not.toContain('Ver la tabla')
    expect(h).toContain('data-testid="mapa-grupo-ESTRELLA"')
    expect(h).toMatch(/text-tinta-suave[^"]*">(?:(?!<\/span>).)*Mirar el precio/s)
    expect(h).not.toMatch(/text-azul[^"]*">(?:(?!<\/span>).)*Mirar el precio/s)
  })
  it('U-016: «0 productos» parados no lleva color de alarma', async () => {
    const m = await mapa((j) => (j.productos = j.productos.filter((p) => p.categoria !== 'INMOVILIZADO')))
    const h = render(CuerpoMapa, { props: { estado: listo(m), grupo: null, onGrupo: noop, onReintentar: noop, onCargarComisiones: noop } }).body
    const tarjeta = h.slice(h.indexOf('data-testid="mapa-tarjeta-parada"'), h.indexOf('data-testid="mapa-tarjeta-estrellas"'))
    expect(texto(tarjeta)).toContain('0 productos')
    expect(tarjeta).not.toContain('text-atencion')
  })
})
