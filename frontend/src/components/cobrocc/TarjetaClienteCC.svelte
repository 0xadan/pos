<script lang="ts">
  // Tarjeta del cliente del cobro de cuenta (T-DIS-05, tanda 6; lienzo CobroCuenta): iniciales, nombre, «Debe $…» y
  // «Cambiar», que abre el buscador (sin onCambiar no va: Gestión cobra a un cliente fijo). Solo presentación.
  import { formatearPantalla } from '../../lib/dinero'
  import { inicialesCC } from '../../lib/cobroCuentaVista'

  let {
    nombre,
    deudaCentavos,
    buscando = false,
    deshabilitado = false,
    onCambiar,
    oscura = false,
  }: { nombre: string; deudaCentavos: number; buscando?: boolean; deshabilitado?: boolean; onCambiar?: () => void; oscura?: boolean } = $props()
</script>

<div
  class="flex min-h-[5em] shrink-0 items-center {oscura ? 'gap-[0.625em]' : 'gap-[0.875em]'} rounded-[0.75em] leading-[normal] px-[1em] py-[0.875em] {oscura
    ? 'flex-wrap border border-marca-borde-total bg-marca-total'
    : 'border-2 border-marca bg-marca-tinte'}"
  data-testid="cc-cliente-tarjeta"
>
  <span class="flex h-[2.75em] w-[2.75em] shrink-0 items-center justify-center rounded-full font-extrabold {oscura ? 'bg-white text-marca' : 'bg-marca text-white'}" aria-hidden="true">{inicialesCC(nombre)}</span>
  <span class="flex-1 {oscura ? 'min-w-[9em]' : 'min-w-0'}">
    <span class="block text-[1.1875em] font-bold {oscura ? 'line-clamp-2 break-words text-white' : 'truncate text-tinta'}">{nombre}</span>
    <span class="mt-[0.25em] inline-block whitespace-nowrap rounded-full bg-aviso-fondo px-[0.6667em] py-[0.1333em] text-[0.9375em] font-bold tabular-nums text-aviso-texto" data-testid="cc-cliente-debe">Debe {formatearPantalla(deudaCentavos)}</span>
  </span>
  {#if onCambiar}
  <button
    type="button"
    tabindex="-1"
    aria-expanded={buscando}
    disabled={deshabilitado}
    class="h-[3em] shrink-0 rounded-[0.625em] border px-[1em] font-semibold disabled:opacity-60 {oscura
      ? 'border-white/50 bg-transparent text-white hover:bg-white/10'
      : 'border-borde bg-white text-tinta hover:bg-fondo'}"
    onmousedown={(ev) => ev.preventDefault()}
    onclick={onCambiar}>Cambiar</button
  >
  {/if}
</div>
