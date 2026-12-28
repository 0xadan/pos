<script lang="ts">
  // Aviso antes de cargar el punto de venta o el certificado que faltaba (RF-09, RN-21): lo cobrado mientras tanto se
  // factura solo apenas se guarda. Muestra cuántas facturas son, por cuánta plata y cuáles; `preguntar` da true si el
  // Dueño sigue. Quien la usa repite el pedido confirmado, con PIN.
  import { onDestroy } from 'svelte'
  import { formatearPantalla } from '../../lib/dinero'
  import type { FacturasAtrasadas } from '../../lib/fiscalApi'
  import { tituloAtrasadas } from '../../lib/fiscalVista'
  import { porQueSeHizo } from '../../lib/pendientes'
  import Boton from '../base/Boton.svelte'
  import Ventana from '../base/Ventana.svelte'

  let pregunta = $state.raw<{ datos: FacturasAtrasadas; responder: (sigue: boolean) => void } | null>(null)

  export function preguntar(datos: FacturasAtrasadas): Promise<boolean> {
    return new Promise((responder) => (pregunta = { datos, responder }))
  }

  function responder(sigue: boolean): void {
    const p = pregunta
    pregunta = null
    p?.responder(sigue)
  }

  onDestroy(() => responder(false))
</script>

{#if pregunta}
  <Ventana titulo={tituloAtrasadas(pregunta.datos)} capa="encima" testid="facturas-atrasadas" onCerrar={() => responder(false)}>
    <p class="m-0">Son cobros anteriores, de cuando faltaban estos datos. Si alguno fue de práctica, no sigas y avisá a quien te instaló el sistema.</p>
    <ul class="m-0 max-h-60 list-none overflow-y-auto rounded-control border border-linea p-0 text-control">
      {#each pregunta.datos.facturas as f, i (i)}
        <li class="flex items-center justify-between gap-2 border-b border-linea-renglon px-2.5 py-1.5 last:border-b-0">
          <span class="min-w-0 truncate">{porQueSeHizo({ tipoCbte: 11, ventaId: f.ventaId, pagoId: f.pagoId, creado: f.cobrado }, new Date())}</span>
          <b>{formatearPantalla(f.montoCentavos)}</b>
        </li>
      {/each}
    </ul>
    {#snippet pie()}
      <Boton data-foco-inicial onclick={() => responder(false)}>Volver</Boton>
      <Boton variante="principal" icono="candado" onclick={() => responder(true)} aria-label="Guardar y facturar · PIN">Guardar y facturar</Boton>
    {/snippet}
  </Ventana>
{/if}
