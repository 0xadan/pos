// T-PC5-06 tanda 1 (HU-12 @PC-5, CP-66): cuerpo del modal de rentabilidad, HTML inicial con svelte/server.
import { render } from 'svelte/server'
import { describe, expect, it, vi } from 'vitest'
import type { Api } from '../../lib/api'
import rentJSON from '../../lib/fixtures/rentabilidad.json'
import type { EstadoRentabilidad } from '../../lib/rentabilidad'
import { crearClienteRentabilidad, type InformeRentabilidad } from '../../lib/rentabilidadApi'
import CuerpoRentabilidad from './CuerpoRentabilidad.svelte'

const texto = (h: string) => h.replace(/<!--[^>]*-->/g, '').replace(/<[^>]+>/g, ' ').replace(/\s+/g, ' ').trim()
const noop = () => {}

async function informe(cambios: (j: typeof rentJSON) => void = () => {}): Promise<InformeRentabilidad> {
  const j = JSON.parse(JSON.stringify(rentJSON)) as typeof rentJSON
  cambios(j)
  return crearClienteRentabilidad({ pedir: vi.fn().mockResolvedValue(j) } as unknown as Api).rentabilidad({ desde: 'a', hasta: 'b' })
}
function dibujar(estado: EstadoRentabilidad, vista: 'producto' | 'rubro' = 'producto'): string {
  return render(CuerpoRentabilidad, { props: { estado, vista, onReintentar: noop, onCargarComisiones: noop } }).body
}
const listo = (inf: InformeRentabilidad): EstadoRentabilidad => ({ tipo: 'listo', informe: inf, periodo: { desde: inf.desde, hasta: inf.hasta } })

describe('CuerpoRentabilidad', () => {
  it('la fila de Yerba 1 kg (HU-12): «$3.000», «≈ $99» con aria-label estimada y «$2.901»', async () => {
    const h = dibujar(listo(await informe()))
    const fila = /<div[^>]*data-testid="rent-fila"[^>]*data-producto-id="12"[^>]*>.*?<\/div><\/div>|data-producto-id="12".*?data-testid="rent-celda-neta"[^>]*>[^<]*/s.exec(h)?.[0] ?? ''
    expect(texto(fila)).toContain('Yerba 1 kg')
    expect(texto(fila)).toContain('$3.000')
    expect(texto(fila)).toContain('≈ $99')
    expect(fila).toContain('aria-label="estimada"')
    expect(texto(fila)).toContain('$2.901')
    expect(fila).not.toContain('≈ $3.000')
  })
  it('cuatro tarjetas, la neta primero y oscura', async () => {
    const h = dibujar(listo(await informe()))
    expect(h.indexOf('rent-tarjeta-neta')).toBeLessThan(h.indexOf('rent-tarjeta-vendido'))
    expect(texto(h)).toContain('Ganancia neta $412.350')
    expect(h).toMatch(/data-testid="rent-tarjeta-neta"[^>]*data-tono="oscuro"|data-tono="oscuro"[^>]*data-testid="rent-tarjeta-neta"/)
  })
  it('con avisos: un renglón por mensaje y «Cargar comisiones»', async () => {
    const h = dibujar(listo(await informe()))
    expect(h.match(/data-testid="rent-aviso"/g)).toHaveLength(2)
    expect(texto(h)).toContain(rentJSON.avisos[0].mensaje)
    expect(texto(h)).toContain(rentJSON.avisos[1].mensaje)
    expect(h).toContain('data-testid="rent-cargar-comisiones"')
    expect(texto(h)).toContain('Cargar comisiones')
  })
  it('sin avisos no hay caja ni botón', async () => {
    const h = dibujar(listo(await informe((j) => (j.avisos = []))))
    expect(h).not.toContain('rent-avisos')
    expect(h).not.toContain('Cargar comisiones')
  })
  it('franja «Otras comisiones» solo con partes distintas de cero', async () => {
    const h = dibujar(listo(await informe()))
    const t = texto(h)
    expect(t).toContain('Otras comisiones Cuenta corriente $1.200')
    expect(t).toContain('Ventas sin productos $180')
    expect(t).not.toContain('Cobros recibidos')
    const sin = dibujar(listo(await informe((j) => (j.comisiones_aparte = { cuenta_corriente_centavos: 0, cobros_recibidos_centavos: 0, ventas_sin_productos_centavos: 0 }))))
    expect(sin).not.toContain('rent-otras-comisiones')
  })
  it('por rubro: sin columna Cantidad, el rubro sin id no lleva data-rubro-id', async () => {
    const h = dibujar(listo(await informe()), 'rubro')
    expect(texto(h)).not.toContain('Cantidad')
    expect(texto(h)).toContain('Rubro')
    expect(h).toContain('data-rubro-id="3"')
    expect(h.match(/data-testid="rent-fila"/g)).toHaveLength(2)
    expect(h.match(/data-rubro-id/g)).toHaveLength(1)
  })
  it('error de fecha: cuatro «—» y la tabla con encabezados en blanco', () => {
    const h = dibujar({ tipo: 'fecha', mensaje: 'Elegí un período de hasta un año.' })
    expect(h.match(/>—</g)).toHaveLength(4)
    expect(texto(h)).toContain('Producto Cantidad Vendido Ganancia Comisión Neta')
    expect(h).not.toContain('rent-fila')
    expect(h).not.toContain('rent-error')
  })
  it('vacío: «Sin ventas en el período.», tarjeta neta suave y sin franja', async () => {
    const h = dibujar(listo(await informe((j) => { j.productos = []; j.rubros = [] })))
    expect(texto(h)).toContain('Sin ventas en el período.')
    expect(h).toContain('data-testid="rent-vacio"')
    expect(h).toMatch(/data-testid="rent-tarjeta-neta"[^>]*data-tono="suave"|data-tono="suave"[^>]*data-testid="rent-tarjeta-neta"/)
    expect(h).not.toContain('rent-otras-comisiones')
  })
  it('error de carga: mensaje, Reintentar y tarjetas «—»', () => {
    const h = dibujar({ tipo: 'error' })
    expect(texto(h)).toContain('✕ No se pudo cargar el informe.')
    expect(h).toContain('data-testid="rent-error"')
    expect(texto(h)).toContain('Reintentar')
    expect(h.match(/>—</g)).toHaveLength(4)
  })
  it('cantidad: kg sin ceros de más y sin unidad «—»', async () => {
    const t = texto(dibujar(listo(await informe())))
    expect(t).toContain('18,45 kg')
    expect(t).toContain('9,2 kg')
  })
})
