<script lang="ts">
  // Campo grande del lienzo (T-DIS-04 tanda 0): 72 px, radio 12, cifra 40/800 a la derecha con el formato adentro
  // («$2.500», «10 %») y una unidad opcional («g», 22 px). El texto que se ve lo arma el que lo usa (p. ej.
  // formatearEntrada de lib/montoEntrada.ts): este componente no interpreta números. Con foco, borde 2,5 px azul
  // y halo; sin foco, borde gris. El `input` es real: la guarda de ráfaga y el teclado físico siguen igual.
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

<div class="flex flex-col">
  <label class="etiqueta-campo" for={id}>{etiqueta}</label>
  <span
    class="flex h-[calc(4.5em+4px)] items-center gap-[0.5em] rounded-[0.75em] border-[2.5px] {invalido ? 'border-error' : 'border-borde-fuerte'} px-[1.25em] focus-within:border-foco focus-within:shadow-[0_0_0_4px_var(--color-foco-halo)]"
  >
    <input
      {id}
      bind:this={campo}
      value={valor}
      data-campo={dataCampo}
      data-testid={testid}
      aria-invalid={invalido ? 'true' : undefined}
      aria-describedby={invalido ? describedby : undefined}
      oninput={onInput}
      onkeydown={onKeydown}
      disabled={deshabilitado}
      class="sin-aro w-full min-w-0 border-0 bg-transparent px-[2px] py-[1px] text-right text-[2.5em] font-extrabold tabular-nums text-tinta outline-0"
      type="text"
      {inputmode}
      autocomplete="off"
      spellcheck="false"
      {placeholder}
    />
    {#if unidad}<span class="shrink-0 text-[1.375em] text-tinta-2">{unidad}</span>{/if}
  </span>
</div>
