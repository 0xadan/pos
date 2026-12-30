// T-AND1-02 tanda 5, RF-75 (lámina 04e «Avisos»): al abrir la pantalla los avisos pasan a «Vistos». No hay ruta para
// eso: queda en el celular.
//
// Contrato (frontend/src/celular/lib/avisosVistos.ts):
//   separarAvisos(avisos: Aviso[], almacen): { sinVer: Aviso[]; vistos: Aviso[] }
//   marcarVistos(avisos: Aviso[], almacen): void
import { describe, expect, it } from 'vitest'
import { marcarVistos, separarAvisos } from './avisosVistos'

const aviso = (codigo: string, texto: string) => ({ codigo, texto, nivel: 'advertencia' as const, datos: {} })

describe('avisos vistos', () => {
  it('lo ya abierto queda en Vistos; uno nuevo o con otro texto vuelve a Sin ver', () => {
    const datos = new Map<string, string>()
    const almacen = {
      getItem: (k: string) => datos.get(k) ?? null,
      setItem: (k: string, v: string) => void datos.set(k, v),
      removeItem: (k: string) => void datos.delete(k),
    }
    const copia = aviso('copia', 'La copia de ayer no se subió')
    const cert = aviso('certificado', 'Vence en 12 días')
    expect(separarAvisos([copia, cert], almacen).sinVer).toHaveLength(2)
    marcarVistos([copia, cert], almacen)
    expect(separarAvisos([copia, cert], almacen)).toEqual({ sinVer: [], vistos: [copia, cert] })
    const cambiado = aviso('certificado', 'Vence en 11 días')
    expect(separarAvisos([copia, cambiado], almacen)).toEqual({ sinVer: [cambiado], vistos: [copia] })
  })
})
