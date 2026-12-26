// RF-08 RF-21 (T-NUE-140): la espera de la transferencia de una deuda se ve como la del QR y la de una venta, con los textos de
// siempre. HTML de svelte/server; los clics van en e2e/conectar-pantallas y e2e/transferencia-automatica.
import { render } from 'svelte/server'
import { describe, expect, it } from 'vitest'
import type { EsperaCC } from '../../lib/clientesApi'
import EsperaTransferenciaCC from './EsperaTransferenciaCC.svelte'

const nada = () => {}
const candidata = (id: number) => ({ id, montoCentavos: 800_000, creado: '2026-12-25T13:41:00Z' })
function html(espera: object): string {
  const e = { id: 1, montoCentavos: 800_000, cuentaCobroId: 2, buscando: true, venceEn: '2026-12-25T13:50:00Z', aviso: null, candidatas: [], ...espera } as unknown as EsperaCC
  return render(EsperaTransferenciaCC, { props: { espera: e, elegida: null, destino: 'almacen.mp', enviando: false, onElegir: nada, onRevisar: nada, onAMano: nada } }).body
}
const texto = (h: string) => h.replace(/<!--.*?-->/g, '').replace(/<[^>]+>/g, ' ').replace(/\s+/g, ' ')

describe('EsperaTransferenciaCC', () => {
  it('usa la franja y el estado de las demás esperas', () => {
    const h = html({})
    expect(h).toContain('data-testid="cobro-total"')
    expect(h).toContain('data-testid="estado-espera-titulo"')
    for (const t of ['A cobrar por transferencia', 'almacen.mp', '$8.000', 'Todavía no llegó', 'Que transfiera $8.000 a', 'Buscamos hasta las 10:50', 'Revisar ahora', 'Ya pagó: cargar a mano']) {
      expect(texto(h)).toContain(t)
    }
    for (const b of h.match(/<button[^>]*>/g) ?? []) expect(b).toContain('tabindex="-1"')
  })
  it('si no apareció, avisa y deja buscar de nuevo', () => {
    const h = html({ buscando: false })
    expect(h).toContain('data-tono="aviso"')
    for (const t of ['No apareció', 'Podés buscar de nuevo o cargarla a mano.', 'Buscar de nuevo']) expect(texto(h)).toContain(t)
    expect(h).not.toContain('Buscamos hasta')
  })
  it('las encontradas se eligen de la lista', () => {
    const h = html({ candidatas: [candidata(1), candidata(2)] })
    expect(texto(h)).toContain('Encontramos 2 transferencias de $8.000')
    expect(texto(h)).toContain('Elegí cuál es la de este cliente. Nunca se elige sola.')
    expect(h.match(/data-testid="cc-espera-candidata"/g)).toHaveLength(2)
  })
})
