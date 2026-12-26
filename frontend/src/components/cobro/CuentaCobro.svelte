<script lang="ts">
  // «Cuenta que cobra» (lienzo K-Transferencia): la cuenta elegida en un recuadro, «Sugerida» si es la del negocio
  // con más margen y «Cambiar la cuenta», que abre la lista (ElegirCuenta). ← → cambian de cuenta sin abrirla.
  // El botón lleva data-campo="cuenta": ahí va el foco al elegir el medio o cuando falta elegir.
  import type { CuentaCobro } from '../../lib/cobro'
  import Boton from '../base/Boton.svelte'

  interface Props {
    cuentas: CuentaCobro[]
    cuentaId: number | null
    elegida: CuentaCobro | null
    /** «Cuenta que cobra» o «Terminal» (tarjeta con Point). */
    rotulo: string
    /** Alias y negocio que factura; vacío no se escribe. */
    detalle: string
    sugerida: boolean
    enviando: boolean
    onCambiar: () => void
    onElegir: (id: number) => void
  }
  const { cuentas, cuentaId, elegida, rotulo, detalle, sugerida, enviando, onCambiar, onElegir }: Props = $props()

  const terminal = $derived(rotulo === 'Terminal')

  function alTeclear(ev: KeyboardEvent): void {
    if (ev.key !== 'ArrowLeft' && ev.key !== 'ArrowRight') return
    if (ev.altKey || ev.ctrlKey || ev.metaKey || enviando) return
    ev.preventDefault()
    const i = cuentas.findIndex((c) => c.id === cuentaId)
    const j = i < 0 ? 0 : i + (ev.key === 'ArrowRight' ? 1 : -1)
    if (j >= 0 && j < cuentas.length && j !== i) onElegir(cuentas[j].id)
  }
</script>

<div class="flex shrink-0 flex-col gap-1" role="group" aria-label={rotulo} data-testid="cobro-cuenta" data-cuenta={cuentaId ?? ''}>
  <span class="text-minimo font-semibold text-tinta-suave" aria-hidden="true">{rotulo}</span>
  <div class="flex min-h-11.5 items-center gap-3 rounded-control border border-linea py-1 pr-2 pl-3">
    <span class="min-w-0 flex-1" data-testid="cobro-cuenta-elegida">
      {#if elegida}
        <b class="text-texto">{elegida.nombre}</b>
        {#if detalle}<span class="text-detalle text-tinta-suave">· {detalle}</span>{/if}
      {:else}
        <span class="font-semibold text-atencion">Elegí una cuenta…</span>
      {/if}
    </span>
    {#if elegida && sugerida}
      <span class="shrink-0 rounded-etiqueta border border-azul px-1.5 text-minimo font-bold text-azul">Sugerida</span>
    {/if}
    {#if cuentas.length > 1 || elegida === null}
      <Boton tamano="chico" sinFoco disabled={enviando} data-campo="cuenta" onkeydown={alTeclear} onclick={onCambiar}>
        {#if elegida === null}
          {terminal ? 'Elegir la terminal' : 'Elegir la cuenta'}
        {:else}
          <!-- K-Mixto-1024: «Cambiar» a secas; el nombre accesible sigue completo. -->
          <span>Cambiar <span class="max-xl:sr-only">{terminal ? 'la terminal' : 'la cuenta'}</span></span>
        {/if}
      </Boton>
    {/if}
  </div>
</div>
