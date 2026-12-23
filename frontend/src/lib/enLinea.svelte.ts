// Estado de internet de la PC (lienzo 64be, CajaSinConexion): la barra avisa solo cuando falla. Es la red del
// navegador (`online` / `offline`); el backend es local y sigue andando: efectivo y fiado se cobran igual.
import { hayInternet, suscribirRed } from './publicar/portapapeles'

let enLinea = $state(typeof navigator === 'undefined' ? true : hayInternet())
let suscripciones = 0
let baja: (() => void) | null = null

/** Se llama desde `onMount` de quien lo muestra; devuelve la baja. */
export function observarInternet(): () => void {
  if (typeof window === 'undefined') return () => {}
  if (suscripciones === 0) {
    enLinea = hayInternet()
    baja = suscribirRed((v) => (enLinea = v))
  }
  suscripciones++
  return () => {
    suscripciones--
    if (suscripciones === 0) {
      baja?.()
      baja = null
    }
  }
}

export const internet = {
  get enLinea(): boolean {
    return enLinea
  },
}
