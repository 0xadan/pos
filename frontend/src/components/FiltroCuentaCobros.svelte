<script lang="ts">
  // Filtro por cuenta de los cobros recibidos (lienzo CajaCobrosRecibidos 00f4): pestañas «Todas / <cuentas>»
  // en lugar del desplegable. `valor` es '' (todas) o el id de la cuenta como texto. Solo presentación.
  let {
    cuentas,
    valor,
    sinFoco = false,
    onElegir,
  }: {
    cuentas: ReadonlyArray<{ cuentaCobroId: number; cuentaNombre: string }>
    valor: string
    /** En la caja ningún control toma el foco (RN-15). */
    sinFoco?: boolean
    onElegir: (valor: string) => void
  } = $props()

  const opciones = $derived([{ valor: '', texto: 'Todas', testid: 'todas' }, ...cuentas.map((c) => ({ valor: String(c.cuentaCobroId), texto: c.cuentaNombre, testid: String(c.cuentaCobroId) }))])
  const evitarFoco = (ev: Event): void => {
    if (sinFoco) ev.preventDefault()
  }
</script>

<div
  role="radiogroup"
  aria-label="Cuenta"
  data-testid="filtro-cuenta-cobros"
  class="flex h-[2.75em] min-h-[2.75em] w-fit max-w-full gap-[0.25em] overflow-x-auto rounded-[0.625em] bg-superficie-2 p-[0.25em] text-[0.875em] leading-[normal]"
>
  {#each opciones as o (o.testid)}
    {@const activa = o.valor === valor}
    <button
      type="button"
      role="radio"
      aria-checked={activa}
      data-testid="filtro-cuenta-cobros-{o.testid}"
      tabindex={sinFoco ? -1 : undefined}
      class="flex-none cursor-pointer rounded-[0.5em] px-[0.9em] whitespace-nowrap {activa
        ? 'bg-superficie font-bold text-tinta shadow-papel'
        : 'bg-transparent font-semibold text-tinta-suave'}"
      onmousedown={evitarFoco}
      onclick={() => onElegir(o.valor)}>{o.texto}</button
    >
  {/each}
</div>
