// Mermas y consumo (RF-51, CP-15, T-PC5-07). Sin DOM (Vitest corre en node): las vistas se prueban con el HTML que
// genera Svelte en el servidor; la carga, el error único y los períodos, con lib/mermasVista.ts y lib/periodo.ts. Los
// clics, el foco y el 201 real van en Playwright (e2e/mermas.spec.ts, tanda 3). Datos del dibujo Mermas (Almacén).
import { render } from 'svelte/server'
import { describe, expect, it } from 'vitest'
import type { ResumenMermas } from '../../lib/mermasApi'
import type { EstadoMermas, VistaMermas } from '../../lib/mermasVista'
import CuerpoMermas from './CuerpoMermas.svelte'
import ModalMermas from './ModalMermas.svelte'

const PERIODO = { desde: '2026-12-01', hasta: '2026-12-17' }
const noop = () => {}

function b(id: number, producto: string, tipo: 'MERMA' | 'CONSUMO_INTERNO', cant: number, pesable: boolean, costo: number, real: boolean, motivo: string, fh: string) {
  return { id, productoId: id, producto, pesable, tipo, cantidadMilesimas: cant, costoUnitarioCentavos: 1, costoCentavos: costo, costoReal: real, motivo, usuario: 'Dueño', fechaHora: fh }
}

// Orden de la API: la más nueva primero. Horas en UTC (Buenos Aires = UTC−3).
const MES: ResumenMermas = {
  ...PERIODO,
  mermas: [
    b(7, 'Yogur La Serenísima frutilla 190 g', 'MERMA', 3000, false, 255_000, true, 'Vencido', '2026-12-16T12:40:00Z'),
    b(6, 'Jamón cocido', 'MERMA', 350, true, 294_000, true, 'En mal estado', '2026-12-15T21:05:00Z'),
    b(5, 'Café La Virginia 250 g', 'CONSUMO_INTERNO', 1000, false, 320_000, true, 'Uso del local', '2026-12-13T14:20:00Z'),
    b(4, 'Huevos blancos x 30', 'MERMA', 1000, false, 480_000, true, 'Roto', '2026-12-05T13:15:00Z'),
  ],
  costoMermaCentavos: 1_029_000,
  costoConsumoCentavos: 320_000,
  costoTotalCentavos: 1_349_000,
  costoEstimado: false,
  porProducto: [
    { productoId: 4, producto: 'Huevos blancos x 30', pesable: false, tipo: 'MERMA', cantidadMilesimas: 1000, costoCentavos: 480_000 },
    { productoId: 5, producto: 'Café La Virginia 250 g', pesable: false, tipo: 'CONSUMO_INTERNO', cantidadMilesimas: 1000, costoCentavos: 320_000 },
    { productoId: 6, producto: 'Jamón cocido', pesable: true, tipo: 'MERMA', cantidadMilesimas: 350, costoCentavos: 294_000 },
  ],
}
const VACIO: ResumenMermas = { ...MES, mermas: [], porProducto: [], costoMermaCentavos: 0, costoConsumoCentavos: 0, costoTotalCentavos: 0 }

const listo = (resumen: ResumenMermas): EstadoMermas => ({ tipo: 'listo', resumen, periodo: PERIODO })

function cuerpo(estado: EstadoMermas, vista: VistaMermas = 'bajas', destacadoId: number | null = null): string {
  return render(CuerpoMermas, { props: { estado, vista, destacadoId, onReintentar: noop } }).body
}

function limpio(h: string): string {
  return h.replace(/<!--[\s\S]*?-->/g, '').replace(/<[^>]+>/g, ' ').replace(/\s+/g, ' ').trim()
}

describe('Mermas y consumo: cuerpo (RF-51, CP-15)', () => {
  it('tarjetas del dibujo con su formato de pesos', () => {
    const h = cuerpo(listo(MES))
    expect(h).toMatch(/data-testid="mermas-total"[^>]*>\$13\.490</)
    expect(h).toMatch(/data-testid="mermas-merma"[^>]*>\$10\.290</)
    expect(h).toMatch(/data-testid="mermas-consumo"[^>]*>\$3\.200</)
    expect(h).not.toContain('mermas-insignia-estimado')
    expect(h).not.toContain('role="alert"')
  })

  it('Bajas: siete columnas, la más nueva primero, cantidad por unidad o en kg', () => {
    const t = limpio(cuerpo(listo(MES)))
    expect(t).toContain('Fecha Producto Tipo Cantidad Costo Motivo Usuario')
    expect(t.indexOf('16/12 09:40')).toBeGreaterThan(-1)
    expect(t.indexOf('16/12 09:40')).toBeLessThan(t.indexOf('15/12 18:05'))
    expect(t).toContain('Yogur La Serenísima frutilla 190 g Merma 3 $2.550 Vencido Dueño')
    expect(t).toContain('Jamón cocido Merma 0,350 kg $2.940 En mal estado Dueño')
    expect(t).toContain('Café La Virginia 250 g Consumo interno 1 $3.200 Uso del local Dueño')
    expect((cuerpo(listo(MES)).match(/data-testid="merma-fila"/g) ?? []).length).toBe(4)
  })

  it('Por producto: cuatro columnas en el orden de la API', () => {
    const h = cuerpo(listo(MES), 'producto')
    const t = limpio(h)
    expect(t).toContain('Producto Tipo Cantidad Costo')
    expect(t).not.toContain('Fecha')
    expect(t).toContain('Huevos blancos x 30 Merma 1 $4.800')
    expect(t).toContain('Jamón cocido Merma 0,350 kg $2.940')
    expect((h.match(/data-testid="merma-producto-fila"/g) ?? []).length).toBe(3)
    expect(h).not.toContain('data-testid="merma-fila"')
  })

  it('costo estimado: insignia en el total y «Estimado» solo en las filas con costo_real=false', () => {
    const r: ResumenMermas = { ...MES, costoEstimado: true, mermas: MES.mermas.map((m) => (m.id === 6 ? { ...m, costoReal: false } : m)) }
    const h = cuerpo(listo(r))
    expect(h).toContain('data-testid="mermas-insignia-estimado"')
    expect(limpio(h)).toContain('Costo estimado')
    expect((h.match(/data-testid="merma-estimado"/g) ?? []).length).toBe(1)
    expect(limpio(cuerpo(listo(r), 'producto'))).not.toContain('Estimado ')
  })

  it('la fila destacada lleva data-destacado y el fondo; las demás no', () => {
    const h = cuerpo(listo(MES), 'bajas', 7)
    expect((h.match(/data-destacado="true"/g) ?? []).length).toBe(1)
    expect((h.match(/data-destacado="false"/g) ?? []).length).toBe(3)
    expect(h).toMatch(/bg-destacado[^>]*data-testid="merma-fila" data-destacado="true"/)
    expect(cuerpo(listo(MES))).not.toContain('data-destacado="true"')
  })

  it('vacío: $0 en las tarjetas, cabecera y «Sin bajas en el período.»', () => {
    const h = cuerpo(listo(VACIO))
    expect(limpio(h)).toContain('Sin bajas en el período.')
    expect(h).toContain('data-testid="mermas-vacio"')
    expect(limpio(h)).toContain('Probá con otro período.')
    expect(h).toMatch(/data-testid="mermas-total"[^>]*>\$0</)
    expect(h).not.toContain('data-testid="merma-fila"')
  })

  it('error: «No se pudo cargar el listado.», «Reintentar» y tarjetas «—»', () => {
    const h = cuerpo({ tipo: 'error' })
    expect(h).toContain('role="alert"')
    expect(limpio(h)).toContain('No se pudo cargar el listado.')
    expect(h).toContain('data-testid="mermas-reintentar"')
    expect(h).toMatch(/data-testid="mermas-total"[^>]*>—</)
    expect(h).toMatch(/data-testid="mermas-consumo"[^>]*>—</)
  })

  it('cargando: tarjetas «—» y sin alerta; fecha a medias o invertida avisa sin pedir', () => {
    const h = cuerpo({ tipo: 'cargando' })
    expect(h).toMatch(/data-testid="mermas-merma"[^>]*>—</)
    expect(h).toContain('data-testid="mermas-cargando"')
    expect(h).not.toContain('role="alert"')
    expect(limpio(cuerpo({ tipo: 'incompleto' }))).toContain('Completá las dos fechas.')
    // Período invertido: el aviso va junto a las fechas (como Ganancia); el cuerpo queda vacío, sin «Cargando».
    expect(cuerpo({ tipo: 'invertido' })).not.toContain('data-testid="mermas-cargando"')
  })
})

describe('Mermas y consumo: modal (RF-51, CP-15)', () => {
  const h = render(ModalMermas, { props: { onCerrar: noop, onDarDeBaja: noop } }).body
  const t = limpio(h)

  it('abre cargando: título, «Bajas | Por producto», «Este mes | Mes pasado | Otro rango» y la primaria', () => {
    expect(t).toContain('Mermas y consumo')
    expect(h).toContain('data-testid="mermas-modal"')
    expect(t).toContain('Bajas')
    expect(t).toContain('Por producto')
    expect(t).toContain('Este mes')
    expect(t).toContain('Mes pasado')
    expect(t).toContain('Otro rango')
    expect(t).toContain('+ Dar de baja')
    expect(h).toContain('data-testid="mermas-dar-de-baja"')
    expect(h).toMatch(/data-testid="mermas-total"[^>]*>—</)
  })

  it('«Este mes» es la píldora elegida y el pie no trae «✓ Baja registrada» sin baja nueva', () => {
    expect(h).toMatch(/aria-checked="true"[^>]*data-testid="mermas-periodo-pildora-mes"|data-testid="mermas-periodo-pildora-mes"[^>]*aria-checked="true"/)
    expect(t).not.toContain('✓ Baja registrada')
    expect(h).not.toContain('mermas-baja-hecha')
  })

  it('con una baja nueva, el modal sigue ofreciendo «+ Dar de baja»', () => {
    const con = render(ModalMermas, { props: { onCerrar: noop, onDarDeBaja: noop, destacadoId: 7 } }).body
    expect(limpio(con)).toContain('+ Dar de baja')
  })
})
