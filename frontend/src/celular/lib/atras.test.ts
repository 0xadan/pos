// T-AND1-02 (C6, C7): el «Atrás» del teléfono cierra la hoja, y no queda historial de más.
import { describe, expect, it, vi } from 'vitest'
import { crearAtras, salvoOcupado } from './atras'

function armar() {
  const entradas: Array<{ href: string; state: unknown }> = [{ href: '#/mas/vender', state: null }]
  let i = 0
  let oyente = () => {}
  const cola: Array<() => void> = []
  const ventana = {
    history: {
      get state() {
        return entradas[i].state
      },
      pushState(state: unknown) {
        entradas.splice(i + 1)
        entradas.push({ href: entradas[i].href, state })
        i++
      },
      back() {
        cola.push(() => {
          i--
          oyente()
        })
      },
    },
    location: {
      get href() {
        return entradas[i].href
      },
    },
    addEventListener: (_: 'popstate', f: () => void) => void (oyente = f),
  }
  const correr = () => {
    while (cola.length > 0) cola.shift()!()
  }
  const atras = crearAtras(ventana, (f) => void cola.push(f))
  /** El botón del teléfono. */
  const telefono = () => {
    ventana.history.back()
    correr()
  }
  /** Cambiar de sección tocando la barra: entrada nueva y el navegador avisa con «popstate». */
  const navegar = (href: string) => {
    entradas.splice(i + 1)
    entradas.push({ href, state: null })
    i++
    oyente()
    correr()
  }
  return { atras, correr, telefono, navegar, donde: () => i }
}

describe('atrás del teléfono', () => {
  it('cierra lo de arriba sin salir de la pantalla', () => {
    const a = armar()
    let cerradas = 0
    const soltar = a.atras.atrapar(() => {
      cerradas++
      soltar()
    })
    expect(a.donde()).toBe(1)
    a.telefono()
    expect(cerradas).toBe(1)
    expect(a.donde()).toBe(0)
  })

  it('cerrada desde la pantalla, no queda una entrada de más', () => {
    const a = armar()
    const soltar = a.atras.atrapar(() => {})
    soltar()
    a.correr()
    expect(a.donde()).toBe(0)
  })

  it('al pasar de una hoja a otra se usa la misma entrada', () => {
    const a = armar()
    a.atras.atrapar(() => {})()
    const soltar = a.atras.atrapar(() => {})
    a.correr()
    expect(a.donde()).toBe(1)
    soltar()
    a.correr()
    expect(a.donde()).toBe(0)
  })

  it('lo que no se cierra (la espera) vuelve a atrapar el siguiente «atrás»', () => {
    const a = armar()
    let preguntas = 0
    const soltar = a.atras.atrapar(() => preguntas++)
    a.telefono()
    a.telefono()
    expect(preguntas).toBe(2)
    expect(a.donde()).toBe(1)
    soltar()
    a.correr()
    expect(a.donde()).toBe(0)
  })
})

// T-AND1-02, F4.
describe('diálogos y cambio de sección', () => {
  it('el diálogo encima de la espera: «atrás» lo cierra y no llega a la espera', () => {
    const a = armar()
    let preguntas = 0
    let cierres = 0
    a.atras.atrapar(() => preguntas++)
    const soltar = a.atras.atrapar(() => {
      cierres++
      soltar()
    })
    a.telefono()
    expect([cierres, preguntas]).toEqual([1, 0])
    a.telefono()
    expect([cierres, preguntas]).toEqual([1, 1])
  })

  it('cambiar de sección con una hoja abierta no la «cierra por atrás», y la entrada vieja se saltea', () => {
    const a = armar()
    let cerradas = 0
    const soltar = a.atras.atrapar(() => cerradas++)
    a.navegar('#/productos')
    soltar()
    a.correr()
    expect(cerradas).toBe(0)
    expect(a.donde()).toBe(2)
    a.telefono()
    expect(a.donde()).toBe(0)
  })
})

// RF-99: mientras se guarda, «Volver» no se va.
describe('con algo guardándose', () => {
  it('no vuelve; al terminar, sí', () => {
    let ocupado = true
    const volver = vi.fn()
    const frenado = salvoOcupado(() => ocupado, volver)
    frenado()
    expect(volver).not.toHaveBeenCalled()
    ocupado = false
    frenado()
    expect(volver).toHaveBeenCalledTimes(1)
  })
})
