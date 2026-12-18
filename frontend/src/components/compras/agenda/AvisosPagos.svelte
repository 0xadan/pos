<script lang="ts">
  // Avisos de pagos a proveedores (RF-43; T-PC6-03, dibujo ComprasAvisoPagos): una línea por pago vencido (grave, rojo)
  // o que vence hoy o mañana (advertencia, ámbar), con «Ver agenda». El texto lo arma el backend; la pantalla le
  // agrega el punto final. Va en Compras y en Control, solo para el Dueño.
  import { textoAviso } from '../../../lib/agendaVista'
  import { hrefGestion } from '../../../lib/gestion'
  import { pagosAvisos } from '../../../stores/pagosAvisos.svelte'
  import AvisoGestion from '../../gestion/AvisoGestion.svelte'
</script>

{#if pagosAvisos.avisos.length > 0}
<!-- Los avisos van juntos, separados por 8 (dibujo ComprasAvisoPagos), no por el espacio entre secciones. -->
<div class="flex shrink-0 flex-col gap-[0.5em]">
{#each pagosAvisos.avisos as a (a.datos.pagoPendienteId)}
  <AvisoGestion tono={a.nivel === 'grave' ? 'error' : 'aviso'} texto={textoAviso(a)} testid="aviso-pago" testidTexto="aviso-pago-texto">
    {#snippet accion()}
      <a class="boton-fila border-current! bg-superficie font-bold text-inherit!" href={hrefGestion('compras', 'reposicion', 'agenda')}>Ver agenda</a>
    {/snippet}
  </AvisoGestion>
{/each}
</div>
{/if}
