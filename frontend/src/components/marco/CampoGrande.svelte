<script lang="ts">
  // VIEJO: se borra en T-CERO-10. Envoltorio de base/Campo en tamaño grande (con su propio input, controlado).
  // Campo grande del lienzo (T-DIS-04 tanda 0): 72 px, radio 12, cifra 40/800 a la derecha con el formato adentro
  // («$2.500», «10 %») y una unidad opcional («g», 22 px). El texto que se ve lo arma el que lo usa (p. ej.
  // formatearEntrada de lib/montoEntrada.ts): este componente no interpreta números. Con foco, borde 2,5 px azul
  // y halo; sin foco, borde gris. El `input` es real: la guarda de ráfaga y el teclado físico siguen igual.
  import Campo from '../base/Campo.svelte'

  interface Props {
    id: string
    etiqueta: string
    /** Texto visible del campo (ya formateado). */
    valor: string
    onInput: (ev: Event) => void
    onKeydown?: (ev: KeyboardEvent) => void
    unidad?: string
    placeholder?: string
    inputmode?: 'decimal' | 'numeric' | 'text'
    /** data-campo del input (las specs y los modales lo buscan). */
    dataCampo?: string
    deshabilitado?: boolean
    /** El input, para enfocarlo. */
    campo?: HTMLInputElement
    /** data-testid del input (opcional). */
    testid?: string
    /** Campo con error: borde rojo y `aria-invalid` (el mensaje lo dibuja el que lo usa, enlazado con `describedby`). */
    invalido?: boolean
    /** Id del mensaje de error (aria-describedby). */
    describedby?: string
  }
  let {
    id,
    etiqueta,
    valor,
    onInput,
    onKeydown,
    unidad,
    placeholder,
    inputmode = 'decimal',
    dataCampo,
    deshabilitado = false,
    campo = $bindable(),
    testid,
    invalido = false,
    describedby,
  }: Props = $props()
</script>

<Campo {id} rotulo={etiqueta} {unidad} {invalido} tamano="grande" disabled={deshabilitado} aria-describedby={invalido ? describedby : undefined}>
  {#snippet children({ id: idCampo, describe })}
    <input
      id={idCampo}
      bind:this={campo}
      value={valor}
      data-campo={dataCampo}
      data-testid={testid}
      aria-invalid={invalido ? 'true' : undefined}
      aria-describedby={describe}
      oninput={onInput}
      onkeydown={onKeydown}
      disabled={deshabilitado}
      class="sin-aro w-full min-w-0 border-0 bg-transparent p-0 text-right text-precio font-black outline-none"
      type="text"
      {inputmode}
      autocomplete="off"
      spellcheck="false"
      {placeholder}
    />
  {/snippet}
</Campo>
