// Dígitos sueltos sobre un grupo sin campo (las cuotas del cobro). El primer dígito de una lectura del lector llega
// igual que uno tecleado (RN-15): por eso se espera antes de usarlo y la tecla siguiente de la ráfaga lo descarta, con
// Enter o sin él. Cualquier otra tecla a mano (Enter, Tab, flechas) lo usa en el momento. Pura, sin DOM.
import { demoraNumeroMs } from './teclasListaEspera'

export interface OpcionesDigitoDiferido {
  umbralMs: () => number
  esDeRafaga: (ev: KeyboardEvent) => boolean
  /** Los dígitos escritos a mano desde la última vez. */
  hacer: (digitos: string) => void
}

export interface DigitoDiferido {
  /** true: la tecla era un dígito y la tomó. */
  alTeclear(ev: KeyboardEvent): boolean
  cancelar(): void
}

export function crearDigitoDiferido(op: OpcionesDigitoDiferido): DigitoDiferido {
  let digitos = ''
  let reloj: ReturnType<typeof setTimeout> | null = null

  function cancelar(): void {
    if (reloj !== null) clearTimeout(reloj)
    reloj = null
    digitos = ''
  }

  function usar(): void {
    const d = digitos
    cancelar()
    if (d !== '') op.hacer(d)
  }

  return {
    alTeclear(ev) {
      if (ev.key === 'Shift') return false
      const digito = /^\d$/.test(ev.key) && !ev.altKey && !ev.ctrlKey && !ev.metaKey
      if (op.esDeRafaga(ev)) {
        cancelar()
        if (digito) ev.preventDefault()
        return digito
      }
      if (!digito) {
        usar()
        return false
      }
      ev.preventDefault()
      digitos += ev.key
      if (reloj !== null) clearTimeout(reloj)
      reloj = setTimeout(usar, demoraNumeroMs(op.umbralMs()))
      return true
    },
    cancelar,
  }
}
