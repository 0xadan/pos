// U-134 (RF-15): la casilla del encabezado de la cola marca o desmarca todas. Las que no tienen precio nunca se tildan.
import { describe, expect, it } from 'vitest'
import { destildadasAlMarcarTodas } from './etiquetasPantalla'
import pestana from '../components/etiquetas/PestanaEtiquetas.svelte?raw'

const cola = [
  { id: 1, precioCentavos: 100 },
  { id: 2, precioCentavos: 200 },
  { id: 3, precioCentavos: null },
]

describe('marcar todas las etiquetas', () => {
  it('desmarcar deja todas sin tildar', () => {
    expect(destildadasAlMarcarTodas(cola, [], false)).toEqual([1, 2, 3])
  })
  it('marcar las tilda todas, haya las que haya destildadas', () => {
    expect(destildadasAlMarcarTodas(cola, [1, 2, 3], true)).toEqual([])
    expect(destildadasAlMarcarTodas(cola, [2], true)).toEqual([])
  })
  it('con una sin precio la casilla queda a medias: si ya están todas las que se pueden, tocarla las desmarca', () => {
    expect(destildadasAlMarcarTodas(cola, [], true)).toEqual([1, 2, 3])
  })
  it('la tabla de la cola tiene la casilla del encabezado', () => {
    expect(pestana).toContain('onSeleccionarTodas={marcarTodas}')
  })
})
