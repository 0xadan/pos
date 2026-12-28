<script lang="ts">
  // «Efectivo en el cajón ahora» y «Queda después» (Z-Retiro, Z-Ingreso, Z-Pago-a-proveedor; RF-20, T-NUE-21). Solo el
  // Dueño ya verificado ve los números (arqueo ciego): se piden una sola vez al abrir y quedan auditados. A los demás,
  // «—» sin pedir nada. «Queda después» es una resta o suma de enteros en centavos.
  import { onMount } from 'svelte'
  import { crearClienteCaja } from '../../lib/cajaApi'
  import { formatearPantalla } from '../../lib/dinero'
  import { operador } from '../../stores/operador.svelte'
  import { api } from '../../stores/sesion.svelte'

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
        // Sin el dato queda «—»: registrar el movimiento no depende de esto.
      })
  })
</script>

<div class="shrink-0 rounded-control border border-linea text-control" data-testid="efectivo-en-cajon">
  <div class="flex min-h-7.5 items-center gap-2 border-b border-linea-renglon px-2.5">
    <span class="flex-1">Efectivo en el cajón ahora</span><b data-testid="efectivo-ahora">{efectivo === null ? '—' : formatearPantalla(efectivo)}</b>
  </div>
  <div class="flex min-h-7.5 items-center gap-2 px-2.5 font-extrabold">
    <span class="flex-1">Queda después</span><span data-testid="efectivo-despues">{despues === null ? '—' : formatearPantalla(despues)}</span>
  </div>
</div>
