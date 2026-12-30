<script lang="ts">
  // Láminas 04h: volvió la conexión y quedan ventas guardadas. Arriba de todo, en Inicio y en «Más».
  import { plata } from '../lib/fichaCelular'
  import { cuantasPorError, cuantasVentas } from '../lib/textoSinSistema'
  import Icono from './Icono.svelte'

  let { cantidad, totalCentavos, porError = 0 }: { cantidad: number; totalCentavos: number; /** Cargadas por error sin informar. */ porError?: number } = $props()
</script>

{#if cantidad === 0 && porError > 0}
  <div class="panel">
    <a class="renglon largo" href="#/mas/pasar">
      <Icono nombre="alerta" clase="advertencia" /><span class="t"><b>Informar {cuantasPorError(porError)} a la caja</b></span><Icono nombre="ir" clase="ir" />
    </a>
  </div>
{:else if cantidad > 0}
  <div class="panel">
    <a class="renglon largo" href="#/mas/pasar">
      <Icono nombre="alerta" clase="advertencia" /><span class="t"><b>Tenés {cuantasVentas(cantidad)} para pasar a la caja</b><small>{plata(totalCentavos)}</small></span
      ><Icono nombre="ir" clase="ir" />
    </a>
  </div>
{/if}
