// T-DIS-01 Tanda 1. RN-15, ADR-0013, F6 (ráfaga del lector dentro de un campo).
// Corre la MISMA tabla que rafaga.referencia.test.ts (testdata/rafaga.casos.ts)
// contra el módulo nuevo `rafaga.ts`. No copia los casos.
//
// CONTRATO de `src/lib/rafaga.ts` (fijado desde ModalCobro L574-615 y
// ModalConsultarVentas L145-180 / L221-235):
//
//   crearGuardaRafaga<S>({
//     capturar: () => S,                 // copia del estado del formulario ahora
//     aplicar: (previo: S) => void,      // vuelca `previo` al formulario
//     esDeRafaga: (ev: KeyboardEvent) => boolean,
//   }): {
//     alTeclear(ev: KeyboardEvent): void
//     restaurarSi(ev: Event, coincide: (previo: S) => boolean): boolean
//   }
//
// alTeclear: si esDeRafaga(ev): al empezar la ráfaga fija previo = candidato ?? capturar().
//   Si no y ev.key !== 'Shift': termina la ráfaga (previo = null) y fija
//   candidato = capturar() solo si key.length === 1 y sin ctrl/alt/meta/repeat; si no, null.
// restaurarSi: false si no hay ráfaga, no hay previo, ev.isTrusted o !coincide(previo).
//   Si restaura: llama aplicar(previo), deja enRafaga=false, previo=null, candidato=null
//   y devuelve true (aplicar NO lo hace el módulo por su cuenta; lo llama él una vez).
// Sin runas: el estado vive en la clausura; el módulo no expone sus campos, así que
// esta prueba lo observa por comportamiento (restaurarSi / aplicar / capturar).
import { describe, expect, it } from 'vitest'
import { CASOS_RAFAGA, type CasoRafaga } from './testdata/rafaga.casos'
import { crearGuardaRafaga } from './rafaga'

const CENTINELA = '<<capturado-ahora>>'

function armar(caso: CasoRafaga) {
  let campo = ''
  let usarCentinela = false
  const aplicados: string[] = []
  const guarda = crearGuardaRafaga<string>({
    capturar: () => (usarCentinela ? CENTINELA : campo),
    aplicar: (previo) => aplicados.push(previo),
    esDeRafaga: (ev) => (ev as unknown as { deRafaga?: boolean }).deRafaga === true,
  })
  const tecla = (t: object) => guarda.alTeclear(t as unknown as KeyboardEvent)
  for (const t of caso.teclas) {
    campo = t.campoAntes
    tecla(t)
  }
  usarCentinela = true
  const ev = (isTrusted: boolean) => ({ isTrusted }) as unknown as Event
  /** Sondea si hay ráfaga con previo; si la hay, restaura (consume el estado). */
  const sondear = () => {
    const antes = aplicados.length
    const r = guarda.restaurarSi(ev(false), () => true)
    return { r, previo: r ? aplicados[antes] : null }
  }
  /** Con ráfaga apagada, una tecla de ráfaga captura el candidato (o el centinela). */
  const candidatoObservado = () => {
    tecla({ key: '1', deRafaga: true })
    const { previo } = sondear()
    return previo === CENTINELA ? null : previo
  }
  return { guarda, aplicados, ev, sondear, candidatoObservado }
}

describe('crearGuardaRafaga: tabla compartida con la referencia (F6)', () => {
  for (const caso of CASOS_RAFAGA) {
    describe(caso.nombre, () => {
      const e = caso.esperado

      it('estado tras las teclas (ráfaga, previo, candidato)', () => {
        const a = armar(caso)
        const s = a.sondear()
        expect(s.r).toBe(e.enRafagaTrasTeclas)
        expect(s.previo).toBe(e.previo)
        if (!e.enRafagaTrasTeclas) {
          expect(armar(caso).candidatoObservado()).toBe(e.candidato)
        }
      })

      it('restaurarSi: restaura solo con isTrusted=false y valor igual al previo', () => {
        const a = armar(caso)
        const r = a.guarda.restaurarSi(a.ev(caso.restaurar.isTrusted), (previo) => previo === caso.restaurar.valorCampo)
        expect(r).toBe(e.restaura)
        expect(a.aplicados).toEqual(e.restaura ? [e.previo] : [])
      })

      it('estado final tras intentar restaurar (ráfaga, previo, candidato)', () => {
        const a = armar(caso)
        a.guarda.restaurarSi(a.ev(caso.restaurar.isTrusted), (previo) => previo === caso.restaurar.valorCampo)
        const antes = a.aplicados.length
        const s = a.sondear()
        expect(s.r).toBe(e.enRafagaFinal)
        expect(s.previo).toBe(e.enRafagaFinal ? e.previoFinal : null)
        expect(a.aplicados.length - antes).toBe(e.enRafagaFinal ? 1 : 0)
        if (!e.enRafagaFinal) expect(a.candidatoObservado()).toBe(e.candidatoFinal)
      })
    })
  }
})
