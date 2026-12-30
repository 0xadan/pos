<script lang="ts">
  // Lámina 04e «¿Es la misma transferencia?» (RN-03, T-NUE-154). Atrás es «Es la misma: volver»: no cobra.
  import { cuandoVisible } from '../../lib/fechaAR'
  import { cuantasHay, deQueEs, type TransferenciaParecida } from '../../lib/transferenciaRepetida'
  import { cierraConAtras } from '../lib/atras'
  import { plata } from '../lib/fichaCelular'

  let { parecidas, totalCentavos, responder }: { parecidas: TransferenciaParecida[]; totalCentavos: number; responder: (esOtra: boolean) => void } = $props()
  // Saca el foco del PIN: con el teclado abierto, «Listo» no contesta nada.
  const enfocar = (nodo: HTMLElement) => nodo.focus()
</script>

<div class="velo encima" role="presentation"></div>
<div class="dialogo encima" role="alertdialog" aria-modal="true" aria-labelledby="h-repetida" aria-describedby="d-repetida" tabindex="-1" use:enfocar use:cierraConAtras={() => responder(false)}>
  <h2 id="h-repetida">¿Es la misma transferencia?</h2>
  <p id="d-repetida">{cuantasHay(parecidas.length)} {plata(totalCentavos)} en esta cuenta. Mirá la hora en el comprobante del cliente.</p>
  <div class="panel">
    {#each parecidas as p (p.clave)}
      <div class="renglon"><span class="t"><b>{deQueEs(p)}</b><small>{cuandoVisible(new Date(p.creado))}{p.aMano ? ' · cargado a mano' : ''}</small></span></div>
    {/each}
  </div>
  <div class="acciones">
    <button type="button" class="btn texto" onclick={() => responder(false)}>Es la misma: volver</button>
    <button type="button" class="btn lleno principal" onclick={() => responder(true)}>Es otra: cobrar</button>
  </div>
</div>
