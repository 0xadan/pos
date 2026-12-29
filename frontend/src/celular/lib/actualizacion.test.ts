// T-AND1-01 tanda 4. RF-23: versión nueva de la app. Si está esperando al abrir se aplica sola; en uso, solo avisa
// «Actualizar». El «hola» con otra versión dispara la búsqueda.
//
// Contrato (frontend/src/celular/lib/actualizacion.ts):
//   crearActualizacion({ registro, contenedor, recargar, alDisponible }) → { actualizar(), alSaludo(version) }
//   registro: el ServiceWorkerRegistration; contenedor: navigator.serviceWorker.
//   Para activar la versión en espera: trabajador.postMessage({ tipo: 'activar' }) (lo atiende sw.js) y se recarga una
//   vez cuando llega 'controllerchange'.
import { describe, expect, it, vi } from 'vitest'
import { crearActualizacion } from './actualizacion'

class Trabajador extends EventTarget {
  state = 'installing'
  postMessage = vi.fn()
  instalado(): void {
    this.state = 'installed'
    this.dispatchEvent(new Event('statechange'))
  }
}

class Registro extends EventTarget {
  waiting: Trabajador | null = null
  installing: Trabajador | null = null
  update = vi.fn(async () => undefined)
  llega(): Trabajador {
    const t = new Trabajador()
    this.installing = t
    this.dispatchEvent(new Event('updatefound'))
    this.installing = null
    this.waiting = t
    t.instalado()
    return t
  }
}

class Contenedor extends EventTarget {
  controller: object | null = {}
  cambia(): void {
    this.dispatchEvent(new Event('controllerchange'))
  }
}

function armar(antes: (r: Registro, c: Contenedor) => void = () => undefined) {
  const registro = new Registro()
  const contenedor = new Contenedor()
  antes(registro, contenedor)
  const recargar = vi.fn()
  const alDisponible = vi.fn()
  const a = crearActualizacion({ registro, contenedor, recargar, alDisponible })
  return { a, registro, contenedor, recargar, alDisponible }
}

describe('versión nueva de la app', () => {
  it('esperando al abrir: se aplica sola y recarga una vez', () => {
    const t = new Trabajador()
    const { contenedor, recargar, alDisponible } = armar((r) => (r.waiting = t))
    expect(t.postMessage).toHaveBeenCalledWith({ tipo: 'activar' })
    expect(alDisponible).not.toHaveBeenCalled()
    expect(recargar).not.toHaveBeenCalled()
    contenedor.cambia()
    contenedor.cambia()
    expect(recargar).toHaveBeenCalledTimes(1)
  })

  it('llega en uso: solo avisa; se aplica al tocar «Actualizar»', () => {
    const { a, registro, contenedor, recargar, alDisponible } = armar()
    const t = registro.llega()
    expect(alDisponible).toHaveBeenCalledTimes(1)
    expect(t.postMessage).not.toHaveBeenCalled()
    expect(recargar).not.toHaveBeenCalled()
    a.actualizar()
    expect(t.postMessage).toHaveBeenCalledWith({ tipo: 'activar' })
    contenedor.cambia()
    expect(recargar).toHaveBeenCalledTimes(1)
  })

  it('la primera instalación no avisa ni recarga', () => {
    const { registro, contenedor, recargar, alDisponible } = armar((_, c) => (c.controller = null))
    const t = registro.llega()
    contenedor.cambia()
    expect(alDisponible).not.toHaveBeenCalled()
    expect(t.postMessage).not.toHaveBeenCalled()
    expect(recargar).not.toHaveBeenCalled()
  })

  it('«hola» con otra versión busca la nueva; con la misma, no', () => {
    const { a, registro, recargar } = armar()
    a.alSaludo('1.4.0')
    a.alSaludo('1.4.0')
    expect(registro.update).not.toHaveBeenCalled()
    a.alSaludo('1.5.0')
    expect(registro.update).toHaveBeenCalledTimes(1)
    expect(recargar).not.toHaveBeenCalled()
  })
})
