<script lang="ts">
  // Efectivo (lienzo K-Efectivo, -falta): «Recibió» con la unidad en el campo, «Agregar», «Borrar», los billetes y el
  // vuelto. Botones sin foco (RN-15). Solo
  // presentación: el vuelto y los handlers llegan de ModalCobro.
  import type { AccionBillete } from '../../lib/cobro'
  import { formatearEntrada } from '../../lib/montoEntrada'
  import AvisoPuntoDecimal from '../AvisoPuntoDecimal.svelte'
  import Boton from '../base/Boton.svelte'
  import Campo from '../base/Campo.svelte'
  import RecuadroImporte from './RecuadroImporte.svelte'

  interface Props {
    tramoId: number
    recibido: string
    /** Entrada que quedó en pocos pesos por el punto del numérico; null si no. */
    marcaPunto?: string | null
    enviando: boolean
    vuelto: string
    teclas: { billete1000: string; billete2000: string; billete10000: string; billete20000: string; justo: string }
    onRecibidoInput: (ev: Event) => void
    onRecibidoKeydown: (ev: KeyboardEvent) => void
    onBillete: (accion: AccionBillete) => void
    /** Lo recibido no alcanza: lo que falta, en lugar del vuelto. */
    falta?: string | null
    /** «Agregar»: deja anotado este pago para seguir con otro medio. */
    onAgregar: () => void
  }
  const { tramoId, recibido, marcaPunto = null, enviando, vuelto, teclas, onRecibidoInput, onRecibidoKeydown, onBillete, falta = null, onAgregar }: Props = $props()

  const billetes = $derived([
    { accion: 'billete_1000', texto: '$1.000', tecla: teclas.billete1000 },
    { accion: 'billete_2000', texto: '$2.000', tecla: teclas.billete2000 },
    { accion: 'billete_10000', texto: '$10.000', tecla: teclas.billete10000 },
    { accion: 'billete_20000', texto: '$20.000', tecla: teclas.billete20000 },
  ] as { accion: AccionBillete; texto: string; tecla: string }[])
</script>

<div class="flex flex-col gap-3" data-testid="cobro-efectivo">
  <div class="flex flex-wrap items-end gap-3">
    <Campo
      id="cobro-recibido-{tramoId}"
      rotulo="Recibió"
      unidad="$"
      class="w-42.5 shrink-0"
      data-campo="recibido"
      inputmode="decimal"
      value={formatearEntrada(recibido).replace('$', '')}
      onkeydown={onRecibidoKeydown}
      oninput={onRecibidoInput}
    />
    <!-- Solo se ve al recibir de menos (U-119); guarda su lugar para que los billetes no se corran. -->
    <Boton tamano="encabezado" class={falta === null ? 'invisible' : ''} sinFoco disabled={enviando || falta === null} atajo={teclas.justo} data-testid="cobro-agregar" onclick={onAgregar}>Agregar</Boton>
    <Boton variante="fantasma" tamano="encabezado" sinFoco disabled={enviando} atajo="Retroceso" onclick={() => onBillete('retroceso')}>Borrar</Boton>
    <div class="billetes min-w-70 flex-1">
      <div class="mb-1 text-minimo font-semibold text-tinta-suave">Sumar billetes</div>
      <div class="flex gap-1.5">
        {#each billetes as b (b.accion)}
          <Boton tamano="codigo" sinFoco class="min-w-0 flex-1 px-1! text-panel!" disabled={enviando} atajo={b.tecla} onclick={() => onBillete(b.accion)}>{b.texto}</Boton>
        {/each}
      </div>
    </div>
  </div>

  <AvisoPuntoDecimal marca={marcaPunto} entrada={recibido} />

  {#if falta !== null}
    <RecuadroImporte etiqueta="Falta" importe={falta} testid="cobro-falta" />
  {:else}
    <RecuadroImporte etiqueta="Vuelto" importe={recibido.trim() === '' ? 'Enter: pagó justo' : vuelto} testid="cobro-vuelto" suave={recibido.trim() === '' || vuelto === '—'} />
  {/if}
</div>

<style>
  /* Con Alt las teclas ensanchan los botones: los billetes bajan a su propio renglón (lienzo K-Efectivo-con-Alt). */
  :global(.con-teclas) .billetes {
    flex-basis: 100%;
  }
</style>
