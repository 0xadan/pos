<script lang="ts">
  // Pie del cobro (lienzo K-Efectivo): «Imprimir el ticket» (RF-47), lo que falta para poder cobrar, «Volver al
  // ticket» y el único botón principal con el verbo del medio. En partes va apilado en la columna derecha.
  import Boton from '../base/Boton.svelte'
  import Casilla from '../base/Casilla.svelte'
  import Icono from '../base/Icono.svelte'

  interface Props {
    enviando: boolean
    imprimir: boolean
    /** Con la impresión en «siempre» o «nunca» no se elige. */
    imprimirFijo: boolean
    teclaImprimir: string
    /** Texto del botón principal y lo que se cobra (nombre accesible y prueba). */
    etiqueta: string
    total: string
    totalConRecargo: string | null
    bloqueado: boolean
    /** Aviso corto junto a la casilla («Falta $X», «Falta el PIN del Dueño»). */
    aviso?: string | null
    avisoTestid?: string
    volver?: string
    /** En la columna derecha del cobro en partes. */
    apilado?: boolean
    avisoError?: boolean
    /** En partes con algo ya cobrado: «Devolver los $X y salir» en lugar de «Volver al ticket» (ADR 0094). */
    devolver?: string | null
    onDevolver?: () => void
    onImprimir: (marcada: boolean) => void
    onVolver: () => void
    onConfirmar: () => void
  }
  const {
    enviando, imprimir, imprimirFijo, teclaImprimir, etiqueta, total, totalConRecargo, bloqueado, aviso = null, avisoTestid,
    volver = 'Volver al ticket', apilado = false, avisoError = false, devolver = null, onDevolver, onImprimir, onVolver, onConfirmar,
  }: Props = $props()
</script>

{#snippet casilla()}
  <span class="flex shrink-0 items-center gap-2" role="presentation" onmousedown={(ev) => ev.preventDefault()}>
    <Casilla checked={imprimir} disabled={imprimirFijo || enviando} onchange={onImprimir} tabindex={-1}>Imprimir el ticket</Casilla>
    <kbd class="tecla-alt">{teclaImprimir}</kbd>
  </span>
{/snippet}

{#snippet principal()}
  <Boton
    variante="principal"
    tamano="grande"
    sinFoco
    class="[&_kbd]:bg-tinta! [&_kbd]:text-white! {apilado ? 'w-full px-2!' : 'w-62.5 max-sm:w-auto px-3!'}"
    data-testid="boton-confirmar-cobro"
    data-total={total}
    aria-label={enviando ? 'Cobrando…' : etiqueta.includes('$') ? etiqueta : `${etiqueta} ${total}`}
    disabled={enviando || bloqueado}
    atajo="Enter"
    onclick={onConfirmar}
  >
    <span>{enviando ? 'Cobrando…' : etiqueta}</span>
    {#if totalConRecargo !== null}<span class="sr-only" data-testid="cobro-total-con-recargo">Total a cobrar: {totalConRecargo}</span>{/if}
  </Boton>
{/snippet}

{#snippet secundario()}
  {#if devolver !== null}
    <Boton variante="peligro" sinFoco class={apilado ? 'h-9.5! w-full' : 'h-12!'} disabled={enviando} data-testid="devolver-partes" onclick={() => onDevolver?.()}>{devolver}</Boton>
  {:else}
    <Boton sinFoco class={apilado ? 'h-9.5! w-full' : 'h-12!'} disabled={enviando} atajo="Esc" onclick={onVolver}>{volver}</Boton>
  {/if}
{/snippet}

{#snippet falta()}
  {#if aviso !== null}
    <span class="flex min-w-0 items-center gap-1.5 text-control font-bold {avisoError ? 'text-error' : 'text-atencion'}" data-testid={avisoTestid} role="status">
      <Icono nombre="atencion" tamano={15} />{aviso}
    </span>
  {/if}
{/snippet}

{#if apilado}
  <div class="px-0.5">{@render casilla()}</div>
  {@render falta()}
  <span class="flex-1"></span>
  {@render principal()}
  {@render secundario()}
{:else}
  {@render casilla()}
  {@render falta()}
  <span class="flex-1"></span>
  {@render secundario()}
  {@render principal()}
{/if}
