// T-DIS-01 Tanda 0. Transcripción LITERAL (no se edita después) de la máquina
// de ráfaga de ModalCobro.svelte (alTeclearModal + intentarRestaurarTrasRafaga)
// y ModalConsultarVentas.svelte (teclado de ráfaga + restaurarSiRafaga +
// aplicarSnapshot) en 1c8e6bc. El estado del formulario es un valor genérico
// `E` y `capturar` lo copia. RN-15 ADR-0013 F6.

export interface TeclaRef {
  key: string
  ctrlKey?: boolean
  altKey?: boolean
  metaKey?: boolean
  repeat?: boolean
  /** `esDeRafaga(ev)`: la tecla ya la marcó el lector como parte de una ráfaga. */
  deRafaga?: boolean
}

export interface MaquinaRafaga<E> {
  enRafaga: boolean
  candidatoPrevio: E | null
  previoALaRafaga: E | null
}

export function maquinaNueva<E>(): MaquinaRafaga<E> {
  return { enRafaga: false, candidatoPrevio: null, previoALaRafaga: null }
}

/** alTeclearModal (ModalCobro L603-616) y el bloque equivalente de ModalConsultarVentas. */
export function alTeclearModal<E>(m: MaquinaRafaga<E>, ev: TeclaRef, capturar: () => E): void {
  if (ev.deRafaga === true) {
    if (!m.enRafaga) {
      m.enRafaga = true
      m.previoALaRafaga = m.candidatoPrevio ?? capturar()
    }
  } else if (ev.key !== 'Shift') {
    m.enRafaga = false
    m.previoALaRafaga = null
    m.candidatoPrevio =
      ev.key.length === 1 && !ev.ctrlKey && !ev.altKey && !ev.metaKey && !ev.repeat ? capturar() : null
  }
}

/**
 * intentarRestaurarTrasRafaga (ModalCobro L593-601) / restaurarSiRafaga
 * (ModalConsultarVentas L174-178 + aplicarSnapshot). `coincide(previo)` compara
 * el valor del campo con el del estado previo. Devuelve el estado a restaurar
 * o null (no restaura).
 */
export function intentarRestaurarTrasRafaga<E>(
  m: MaquinaRafaga<E>,
  isTrusted: boolean,
  coincide: (previo: E) => boolean,
): E | null {
  if (!m.enRafaga || m.previoALaRafaga === null || isTrusted || !coincide(m.previoALaRafaga)) return null
  const previo = m.previoALaRafaga
  m.enRafaga = false
  m.previoALaRafaga = null
  m.candidatoPrevio = null
  return previo
}
