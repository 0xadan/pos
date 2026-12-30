<script lang="ts">
  // Lámina K-Transferencia-repetida (RN-03, T-NUE-154). Encima del cobro o de la espera. Abre sin ningún botón enfocado:
  // un Enter de más o el del lector no puede decidir. Esc y la ✕ son «Es la misma: volver».
  import { formatearPantalla } from '../../lib/dinero'
  import { cuandoEnFrase } from '../../lib/cobrosRecibidosVista'
  import { cuantasHay, deQueEs } from '../../lib/transferenciaRepetida'
  import type { PreguntaRepetida } from '../../stores/transferenciaRepetida.svelte'
  import Boton from '../base/Boton.svelte'
  import Ventana from '../base/Ventana.svelte'

  let { pregunta, onEsOtra, onEsLaMisma }: { pregunta: PreguntaRepetida; onEsOtra: () => void; onEsLaMisma: () => void } = $props()
  const ahora = new Date()
</script>

<Ventana titulo="¿Es la misma transferencia?" onCerrar={onEsLaMisma} testid="transferencia-repetida" capa="encima" tamano="max-w-120" escCierra={false}>
  <p class="m-0 text-control">
    {cuantasHay(pregunta.parecidas.length)}
    {#if pregunta.montoCentavos === null}este importe{:else}<b>{formatearPantalla(pregunta.montoCentavos)}</b>{/if} en esta cuenta:
  </p>
  <ul class="m-0 list-none rounded-control border border-linea p-0">
    {#each pregunta.parecidas as p (p.clave)}
      <li class="flex min-h-11 items-center gap-2.5 border-b border-linea px-3 py-1 last:border-b-0" data-testid="transferencia-parecida">
        <b class="flex-1">{deQueEs(p)}</b>
        {#if p.aMano}<span class="text-detalle whitespace-nowrap text-tinta-suave">Cargado a mano</span>{/if}
        <span class="text-control whitespace-nowrap">{cuandoEnFrase(p.creado, ahora)}</span>
      </li>
    {/each}
  </ul>
  <p class="m-0 text-control">Mirá la hora en el comprobante del cliente.</p>

  {#snippet pie()}
    <Boton onclick={onEsLaMisma} data-testid="transferencia-es-la-misma">Es la misma: volver</Boton>
    <Boton variante="principal" onclick={onEsOtra} data-testid="transferencia-es-otra">Es otra: cobrar</Boton>
  {/snippet}
</Ventana>
