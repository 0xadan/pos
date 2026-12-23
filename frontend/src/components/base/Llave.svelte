<script lang="ts">
  // Prender o apagar una función (S2): `role="switch"` con la palabra «prendido / apagado» al lado (nunca solo color).
  // No cambia sola: avisa lo pedido y el valor lo fija el que la usa (suele pedir PIN).
  interface Props {
    prendida: boolean
    onCambiar: (prender: boolean) => void
    /** Qué se prende: nombre visible y accesible. */
    texto: string
    textoOculto?: boolean
    /** Palabras del estado (p. ej. «prendida» / «apagada»). */
    palabras?: readonly [string, string]
    deshabilitado?: boolean
    testid?: string
    class?: string
  }
  let { prendida, onCambiar, texto, textoOculto = false, palabras = ['prendido', 'apagado'], deshabilitado = false, testid, class: clase = '' }: Props = $props()
</script>

<span class="inline-flex min-w-0 items-center gap-2 text-control {clase}">
  <button
    type="button"
    role="switch"
    aria-checked={prendida}
    aria-label={texto}
    disabled={deshabilitado}
    data-testid={testid}
    onclick={() => onCambiar(!prendida)}
    class="flex h-5 w-9 shrink-0 cursor-pointer items-center rounded-full border-[1.5px] px-0.5 disabled:cursor-default disabled:opacity-45 {prendida ? 'justify-end border-azul bg-azul' : 'justify-start border-borde-control bg-superficie'}"
  >
    <span aria-hidden="true" class="size-3.25 rounded-full {prendida ? 'bg-white' : 'bg-borde-control'}"></span>
  </button>
  {#if !textoOculto}<span aria-hidden="true" class="min-w-0">{texto}</span>{/if}
  <b aria-hidden="true">{prendida ? palabras[0] : palabras[1]}</b>
</span>
