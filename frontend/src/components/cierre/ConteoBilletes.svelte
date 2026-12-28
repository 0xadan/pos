<script lang="ts">
  // Tabla del conteo por billete (Z-Contar): cantidad por billete, subtotal y Monedas como importe. Enter / ↓ pasan a
  // la fila siguiente y ↑ a la anterior (Enter lo resuelve el que la monta). Solo presentación.
  import { FILAS_CONTEO, subtotalFila, type TextosConteo } from '../../lib/conteoBilletes'
  import { escribirComaNumerica } from '../../teclado/comaNumerica'
  import { formatearPantalla } from '../../lib/dinero'
  import { marcaPuntoDecimal } from '../../lib/montoEntrada'
  import AvisoPuntoDecimal from '../AvisoPuntoDecimal.svelte'

  let {
    textos,
    deshabilitado,
    onEscribir,
  }: {
    textos: TextosConteo
    deshabilitado: boolean
    onEscribir: (id: string, valor: string, ev: Event) => void
  } = $props()

  let raiz: HTMLDivElement | undefined = $state()

  export function enfocarFila(i: number): void {
    const c = raiz?.querySelector<HTMLInputElement>(`[data-fila-conteo="${Math.max(0, Math.min(FILAS_CONTEO.length - 1, i))}"]`)
    c?.focus()
    c?.select()
  }

  function alTeclear(ev: KeyboardEvent, i: number): void {
    if (FILAS_CONTEO[i].denominacionCentavos === null) escribirComaNumerica(ev)
    if (ev.altKey || ev.ctrlKey || ev.metaKey || (ev.key !== 'ArrowDown' && ev.key !== 'ArrowUp')) return
    ev.preventDefault()
    enfocarFila(i + (ev.key === 'ArrowDown' ? 1 : -1))
  }
</script>

<div bind:this={raiz} class="rounded-control border border-linea text-control" role="group" aria-label="Billetes">
  {#each FILAS_CONTEO as f, i (f.id)}
    {@const sub = subtotalFila(f, textos[f.id] ?? '')}
    <!-- svelte-ignore a11y_click_events_have_key_events, a11y_no_static_element_interactions -->
    <div class="flex h-9.5 cursor-pointer items-center gap-2.5 border-b border-linea-renglon px-2.5 last:border-b-0" data-testid="conteo-fila" onclick={() => enfocarFila(i)}>
      <b class="w-20 shrink-0 text-right">{f.rotulo}</b>
      <span class="w-2.5 shrink-0 text-tinta-suave">{f.denominacionCentavos === null ? '$' : '×'}</span>
      <input
        data-fila-conteo={i}
        aria-label={f.denominacionCentavos === null ? 'Monedas' : `Billetes de ${f.rotulo}`}
        class="sin-aro h-7.5 w-21 shrink-0 rounded-control border border-borde-control bg-superficie px-2.25 text-right font-semibold outline-none focus:border-azul focus:shadow-[inset_0_0_0_1px_var(--color-azul)]"
        type="text"
        inputmode={f.denominacionCentavos === null ? 'decimal' : 'numeric'}
        autocomplete="off"
        spellcheck="false"
        disabled={deshabilitado}
        value={textos[f.id] ?? ''}
        oninput={(ev) => onEscribir(f.id, ev.currentTarget.value, ev)}
        onkeydown={(ev) => alTeclear(ev, i)}
      />
      <span class="flex-1"></span>
      <b>{#if sub === null}?{:else if (textos[f.id] ?? '').trim() !== ''}{formatearPantalla(sub)}{/if}</b>
    </div>
    <!-- «1.250» con el numérico queda en $1,25 (auditoría 2026-12-25, I3). El texto es el tecleado, sin formato. -->
    {@const marca = f.denominacionCentavos === null ? marcaPuntoDecimal(textos[f.id] ?? '') : null}
    {#if marca !== null}
      <div class="px-2.5 pb-1.5"><AvisoPuntoDecimal {marca} entrada={marca} /></div>
    {/if}
  {/each}
</div>
