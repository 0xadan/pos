<script lang="ts">
  // Monto de un tramo digital en cobro mixto (T-DIS-03, tanda 3; T-DIS-05, tanda 5: 56 px como los controles del lienzo). Conserva id, data-campo y la edición del modal.
  interface Props {
    id: string
    etiqueta: string
    valor: string
    onInput: (ev: Event) => void
  }
  const { id, etiqueta, valor, onInput }: Props = $props()
</script>

<div>
  <label class="block text-[0.8125em] font-bold uppercase tracking-[0.05em] text-tinta-2" for={id}>{etiqueta}</label>
  <input
    {id}
    value={valor}
    data-campo="monto"
    oninput={onInput}
    class="mt-[0.375em] h-[2.3333em] w-full rounded-[0.5em] border border-borde bg-white px-[0.8333em] text-right text-[1.5em] font-extrabold tabular-nums text-tinta"
    type="text"
    inputmode="decimal"
    autocomplete="off"
    spellcheck="false"
  />
</div>
