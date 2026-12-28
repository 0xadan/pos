// Enlaces que salen de la caja (WhatsApp, ficha de Open Food Facts). En un navegador los abre el propio navegador. La
// ventana de la caja (Tauri) no abre ventanas: se los pasa al navegador de la PC y contesta con un evento si se abrió
// (src-tauri/src/enlaces.rs; ADR 0001).

/** Lo manda la ventana de la caja después de cada enlace: `detail.abierto`. */
export const EVENTO_ENLACE = 'pos:enlace'

/** La ventana contesta a los 3 s como mucho; sin respuesta, el enlace no salió. */
const ESPERA_MS = 5000

type Ventana = EventTarget & { POS_VENTANA?: boolean; open: (url: string, destino: string) => unknown }
const actual = (): Ventana => window as unknown as Ventana

/** Si un evento de la ventana dice que el enlace se abrió. */
export function enlaceAbierto(e: Event): boolean {
  return (e as CustomEvent<{ abierto?: unknown } | null>).detail?.abierto === true
}

/**
 * Dice si se abrió el enlace que se está tocando. Se llama en el `onclick`, antes de que la ventana lo atienda.
 * Sin respuesta manda el evento ella misma, para que se vea el aviso.
 */
export function seAbrioEnlace(ventana: Ventana = actual()): Promise<boolean> {
  if (ventana.POS_VENTANA !== true) return Promise.resolve(true)
  return new Promise((resolver) => {
    const reloj = setTimeout(() => ventana.dispatchEvent(new CustomEvent(EVENTO_ENLACE, { detail: { abierto: false } })), ESPERA_MS)
    ventana.addEventListener(
      EVENTO_ENLACE,
      (e) => {
        clearTimeout(reloj)
        resolver(enlaceAbierto(e))
      },
      { once: true },
    )
  })
}

/** Abre en la ventana de la caja un enlace que se conoce recién ahora (no hay `<a>`). En un navegador no hace nada. */
export function abrirEnVentanaPOS(url: string, ventana: Ventana = actual()): Promise<boolean> {
  if (ventana.POS_VENTANA !== true) return Promise.resolve(false)
  const abierto = seAbrioEnlace(ventana)
  ventana.open(url, '_blank')
  return abierto
}
