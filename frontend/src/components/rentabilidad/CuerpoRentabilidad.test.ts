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
  it('la fila de Yerba 1 kg (HU-12): «$7.000» de costo, «≈ $99» con aria-label estimada y «$2.901»', async () => {
    const h = dibujar(listo(await informe()))
    const fila = /<tr(?=[^>]*data-producto-id="12")[^>]*>.*?<\/tr>/s.exec(h)?.[0] ?? ''
    expect(texto(fila)).toContain('Yerba 1 kg')
    expect(texto(fila)).toContain('$10.000 $7.000')
    expect(texto(fila)).toContain('≈ $99')
    expect(fila).toContain('aria-label="estimada"')
    expect(texto(fila)).toContain('$2.901')
    expect(fila).not.toContain('≈ $7.000')
  })
  it('cuatro tarjetas, la neta primero', async () => {
    const h = dibujar(listo(await informe()))
    expect(h.indexOf('rent-tarjeta-neta')).toBeLessThan(h.indexOf('rent-tarjeta-vendido'))
    expect(texto(h)).toContain('Ganancia de diciembre ≈ $412.350 estimada')
  })
  // Auditoría 2026-12-26, U-013: varios avisos iguales eran un cartel de cuatro renglones que empujaba la tabla.
  it('con varios avisos: un solo renglón con la cantidad y «Cargar comisiones»', async () => {
    const h = dibujar(listo(await informe()))
    expect(h.match(/data-testid="rent-aviso"/g)).toHaveLength(1)
    // Revisión de dinero: dice de qué cuentas son, y no «sin cargar» (una tiene comisión, pero empezó después).
    expect(texto(h)).toContain('Hay pagos sin comisión en 2 cuentas (Almacén MP y Mercado Pago Local): se toman como cero.')
    expect(texto(h)).not.toContain('sin cargar')
    expect(texto(h)).not.toContain(rentJSON.avisos[0].mensaje)
    expect(h).toContain('data-testid="rent-cargar-comisiones"')
    expect(texto(h)).toContain('Cargar comisiones')
  })
  it('con un solo aviso: su mensaje, que dice de qué cuenta es', async () => {
    const h = dibujar(listo(await informe((j) => (j.avisos = [j.avisos[0]]))))
    expect(texto(h)).toContain(rentJSON.avisos[0].mensaje)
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
  it('error de fecha: cuatro «—» y sin tabla (el mensaje va en el período)', () => {
    const h = dibujar({ tipo: 'fecha', mensaje: 'Elegí un período de hasta un año.' })
    expect(h.match(/>—</g)).toHaveLength(4)
    expect(h).not.toContain('rent-tabla')
    expect(h).not.toContain('rent-fila')
    expect(h).not.toContain('rent-error')
  })
  it('vacío: «Sin ventas en el período.», sin «estimada» y sin franja', async () => {
    const h = dibujar(listo(await informe((j) => { j.productos = []; j.rubros = [] })))
    expect(texto(h)).toContain('Sin ventas en el período.')
    expect(h).toContain('data-testid="rent-vacio"')
    expect(texto(h)).not.toContain('estimada')
    expect(h).not.toContain('rent-otras-comisiones')
  })
  // RF-22
  it('error de carga: solo el aviso con «Reintentar», sin tarjetas ni tablas', () => {
    const h = dibujar({ tipo: 'error' })
    expect(texto(h)).toContain('No se pudo cargar el informe.')
    expect(h).toContain('data-testid="rent-error"')
    expect(texto(h)).toContain('Reintentar')
    expect(h).not.toContain('>—<')
    expect(h).not.toContain('data-testid="rent-vacio"')
  })
})
