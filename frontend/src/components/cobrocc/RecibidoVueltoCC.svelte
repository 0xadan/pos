<script lang="ts">
  // «Efectivo recibido» y «Vuelto» del cobro de cuenta (T-DIS-05, tanda 6), compartido por la caja (Alt+W,
  // ModalCobroCC) y Gestión (clientes/ModalCobroCuenta). Solo presentación: el vuelto llega calculado (vueltoTextoCC).
  let {
    id,
    valor,
    activo,
    vueltoTexto,
    onInput,
    onFocus,
    campo = $bindable(),
  }: {
    id: string
    valor: string
    /** El teclado numérico escribe acá: lleva el aro de foco. */
    activo: boolean
    vueltoTexto: string
    onInput: (ev: Event & { currentTarget: HTMLInputElement }) => void
    onFocus: () => void
    campo?: HTMLInputElement
  } = $props()
</script>

<div class="grid shrink-0 grid-cols-2 gap-[0.75em]">
  <label class="flex flex-col gap-[0.375em]">
    <span class="text-[0.8125em] font-bold uppercase tracking-[0.05em] text-tinta-2">Efectivo recibido</span>
    <input
      {id}
      bind:this={campo}
      value={valor}
      oninput={onInput}
      onfocus={onFocus}
      class="sin-aro h-[2em] w-full rounded-[0.4167em] border bg-white px-[0.6667em] text-right text-[1.5em] font-bold tabular-nums text-tinta outline-none {activo
        ? 'border-2 border-foco shadow-[0_0_0_0.1667em_var(--color-foco-halo)]'
        : 'border-borde'}"
      type="text"
      inputmode="decimal"
      autocomplete="off"
      spellcheck="false"
      placeholder="Exacto"
    />
  </label>
  <div class="flex flex-col gap-[0.375em]">
    <span class="text-[0.8125em] font-bold uppercase tracking-[0.05em] text-tinta-2">Vuelto</span>
    <span class="flex h-[2em] items-center justify-end rounded-[0.4167em] bg-fondo px-[0.6667em] text-[1.5em] font-extrabold tabular-nums text-tinta" data-testid="cobro-cc-vuelto">{vueltoTexto}</span>
  </div>
</div>
