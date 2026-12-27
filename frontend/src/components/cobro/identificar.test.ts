// RN-09 RF-06 (auditoría 2026-12-26, U-115): con el documento ya cargado queda «Cliente: DNI …» y, en vez del botón
// «Identificar cliente», un «Cambiar» al lado: un DNI mal tipeado se tiene que poder corregir antes de facturar.
import { describe, expect, it } from 'vitest'
import { derivarReceptor, ofrecerIdentificar, puedeCambiarDocumento } from '../../lib/fiscalCobro'

const receptor = (docNro: string) =>
  derivarReceptor({
    aptitud: { topeCentavos: 10_000_000, receptorFijado: null } as never, receptorForzado: false, receptorAbierto: true,
    hayComprobante: true, montoComprobanteCentavos: 250_000, docTipo: 96, docNro, condicionIva: '5',
  })

describe('botón «Identificar cliente»', () => {
  it('se ofrece sin documento o con uno que no vale', () => {
    expect(ofrecerIdentificar(true, receptor(''))).toBe('identificar')
    expect(ofrecerIdentificar(true, receptor('123'))).toBe('identificar')
  })

  it('con el documento cargado se ofrece cambiarlo, no identificar', () => {
    expect(ofrecerIdentificar(true, receptor('30123456'))).toBe('cambiar')
  })

  it('donde no se podía identificar, nada', () => {
    expect(ofrecerIdentificar(false, receptor(''))).toBeNull()
    expect(ofrecerIdentificar(false, receptor('30123456'))).toBeNull()
  })
})

// RN-09 (propuesta 0157): «Cambiar» solo mientras no se cobró ninguna parte, también al reabrir el cobro.
describe('corregir el documento', () => {
  const fijado = { docTipo: 96 as const, docNro: '30123465', condicionIva: 5 }
  const reabierto = (corrigiendo: boolean, docNro: string) =>
    derivarReceptor({
      aptitud: { topeCentavos: 10_000_000, receptorFijado: fijado } as never, receptorForzado: false, receptorAbierto: true,
      hayComprobante: true, montoComprobanteCentavos: 250_000, docTipo: 96, docNro, condicionIva: '5', corrigiendo,
    })

  it('con una parte ya cobrada no hay botón', () => {
    expect(ofrecerIdentificar(true, receptor('30123456'), 100_000)).toBeNull()
    expect(puedeCambiarDocumento(100_000)).toBe(false)
    expect(puedeCambiarDocumento(0)).toBe(true)
  })

  it('al reabrir, el documento fijado no se vuelve a mandar salvo que se lo corrija', () => {
    expect(reabierto(false, '30123456').aEnviar).toBeUndefined()
    expect(reabierto(true, '30123456')).toMatchObject({ visible: true, aEnviar: { docTipo: 96, docNro: '30123456', condicionIva: 5 } })
  })
})
