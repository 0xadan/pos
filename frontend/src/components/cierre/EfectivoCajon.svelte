<script lang="ts">
  // «Efectivo en el cajón ahora» y «Queda después» (Z-Retiro, Z-Ingreso, Z-Pago-a-proveedor; RF-20, T-NUE-21). Solo el
  // Dueño ya verificado ve los números (arqueo ciego): se piden una sola vez al abrir y quedan auditados. A los demás
  // no se les dibuja el recuadro. «Queda después» es una resta o suma de enteros en centavos.
  import { onMount } from 'svelte'
  import { crearClienteCaja } from '../../lib/cajaApi'
  import { formatearConMenos } from '../../lib/dinero'
  import { operador } from '../../stores/operador.svelte'
  import { api } from '../../stores/sesion.svelte'
  import Aviso from '../base/Aviso.svelte'
  import Icono from '../base/Icono.svelte'

  let {
    importeCentavos,
    signo,
  }: {
    /** Lo escrito en «Importe»; null si todavía no se entiende. */
    importeCentavos: number | null
    /** +1 ingreso, −1 retiro y pago. */
    signo: 1 | -1
  } = $props()

  const caja = crearClienteCaja(api)
  let efectivo = $state<number | null>(null)
  const despues = $derived(efectivo === null ? null : efectivo + signo * (importeCentavos ?? 0))

  onMount(() => {
    if (!operador.duenoVerificado) return
    void caja
      .efectivoEnCajon('')
      .then((c) => (efectivo = c))
      .catch(() => {
        // Sin el dato no se dibuja el recuadro: registrar el movimiento no depende de esto.
      })
  })
</script>

{#if efectivo !== null && despues !== null}
<div class="shrink-0 rounded-control border border-linea text-control" data-testid="efectivo-en-cajon">
  <div class="flex min-h-7.5 items-center gap-2 border-b border-linea-renglon px-2.5">
    <span class="flex-1">Efectivo en el cajón ahora</span><b data-testid="efectivo-ahora">{formatearConMenos(efectivo)}</b>
  </div>
  <div class="flex min-h-7.5 items-center gap-2 px-2.5 font-extrabold">
    <span class="flex-1">Queda después</span>
    <span class="flex items-center gap-1 {despues < 0 ? 'text-atencion' : ''}" data-testid="efectivo-despues">{#if despues < 0}<Icono nombre="atencion" tamano={15} />{/if}{formatearConMenos(despues)}</span>
  </div>
</div>
{#if despues < 0}
  <Aviso tipo="atencion" titulo="Es más de lo que hay en el cajón." texto="Revisá el importe." rol="alert" class="shrink-0" testid="efectivo-de-mas" />
{/if}
{/if}
