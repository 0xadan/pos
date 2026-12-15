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
  }: { nombre: string; deudaCentavos: number; buscando?: boolean; deshabilitado?: boolean; onCambiar?: () => void } = $props()
</script>

<div
  class="flex min-h-[5em] shrink-0 items-center gap-[0.875em] rounded-[0.75em] border-2 leading-[normal] border-foco bg-seleccion px-[1em] py-[0.875em]"
  data-testid="cc-cliente-tarjeta"
>
  <span class="flex h-[2.75em] w-[2.75em] shrink-0 items-center justify-center rounded-full bg-foco font-extrabold text-white" aria-hidden="true">{inicialesCC(nombre)}</span>
  <span class="min-w-0 flex-1">
    <span class="block truncate text-[1.1875em] font-bold text-tinta">{nombre}</span>
    <span class="text-[0.9375em] font-bold tabular-nums text-aviso-texto" data-testid="cc-cliente-debe">Debe {formatearPantalla(deudaCentavos)}</span>
  </span>
  {#if onCambiar}
  <button
    type="button"
    tabindex="-1"
    aria-expanded={buscando}
    disabled={deshabilitado}
    class="h-[3em] shrink-0 rounded-[0.625em] border border-borde bg-white px-[1.25em] font-semibold text-tinta hover:bg-fondo disabled:opacity-60"
    onmousedown={(ev) => ev.preventDefault()}
    onclick={onCambiar}>Cambiar</button
  >
  {/if}
</div>
