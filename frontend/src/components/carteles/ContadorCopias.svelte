<script lang="ts">
  // «Copias − 1 +» del modal Cartel (lienzo CartelMostrador y CartelCopiasTope; el contador es el de ModalDevolucion).
  // De 1 a 10: «−» y «+» se apagan en los topes. Nada de teclas nuevas.
  import { puedeRestarCopia, puedeSumarCopia } from '../../lib/cartelesModal'

  interface Props {
    copias: number
    onCambiar: (n: number) => void
    deshabilitado?: boolean
  }
  let { copias, onCambiar, deshabilitado = false }: Props = $props()
</script>

<div class="flex items-center gap-[0.375em]" data-testid="cartel-copias">
  <span class="mr-[0.375em] text-[0.875em] text-tinta-2">Copias</span>
  <button
    type="button"
    aria-label="Menos"
    data-testid="cartel-copias-menos"
    disabled={deshabilitado || !puedeRestarCopia(copias)}
    class="h-[3em] w-[3em] rounded-[0.6em] border border-borde bg-white text-[1.25em] disabled:bg-superficie-2 disabled:text-tinta-3"
    onclick={() => onCambiar(copias - 1)}>−</button
  >
  <span data-testid="cartel-copias-numero" class="num w-[2.8em] text-center text-[1.25em] font-extrabold">{copias}</span>
  <button
    type="button"
    aria-label="Más"
    data-testid="cartel-copias-mas"
    disabled={deshabilitado || !puedeSumarCopia(copias)}
    class="h-[3em] w-[3em] rounded-[0.6em] border border-borde bg-white text-[1.25em] disabled:bg-superficie-2 disabled:text-tinta-3"
    onclick={() => onCambiar(copias + 1)}>+</button
  >
</div>
