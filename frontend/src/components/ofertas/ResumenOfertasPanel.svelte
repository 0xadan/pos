<script lang="ts">
  // Panel de la derecha de Ofertas sin ninguna oferta abierta: tres tarjetas que filtran la lista, «Para hacer hoy», los dos
  // botones grandes (carteles y WhatsApp de las vigentes) y, debajo, las ideas de combos. Todo se cuenta en pantalla sobre la
  // lista entera ya cargada (misma forma que ResumenClientesPanel).
  import type { Snippet } from 'svelte'
  import type { Oferta } from '../../lib/ofertasApi'
  import { hrefGestion } from '../../lib/gestion'
  import { resumenOfertas, vigentes, type ChipOfertas } from '../../lib/ofertasVista'
  import PanelFicha from '../gestion/PanelFicha.svelte'

  interface Props {
    ofertas: readonly Oferta[]
    idsBajoMargen: readonly number[]
    ahora: Date
    /** Las tarjetas filtran la lista. */
    alFiltrar: (chip: ChipOfertas) => void
    alCartel: (ids: number[]) => void
    alWhatsApp: (ids: number[]) => void
    /** Las ideas de combos. */
    children?: Snippet
  }
  let { ofertas, idsBajoMargen, ahora, alFiltrar, alCartel, alWhatsApp, children }: Props = $props()

  const r = $derived(resumenOfertas(ofertas, idsBajoMargen, ahora))
  const vigIds = $derived(vigentes(ofertas, ahora).map((o) => o.id))
  const sinVigentes = $derived(vigIds.length === 0)
  const tarjeta = 'rounded-[0.75em] px-[1.125em] py-[0.875em] text-left leading-[normal] cursor-pointer transition-colors'
</script>

<PanelFicha etiqueta="Resumen de ofertas" sinCabecera testid="panel-vacio-oferta">
  <div class="flex min-h-0 flex-1 flex-col gap-[1em] overflow-hidden p-[1.375em]">
    <div class="flex max-h-[65%] min-h-0 flex-none flex-col gap-[1em] overflow-y-auto">
      {#if ofertas.length === 0}
        <div class="flex flex-col items-start gap-[0.5em]" data-testid="ofertas-resumen-vacio">
          <h2 class="m-0 text-[1.25em] leading-[1.3] font-extrabold">Todavía no hay ofertas</h2>
          <p class="m-0 text-[0.9375em] text-tinta-2">Armá la primera y la ves acá con su resumen.</p>
          <a class="boton-gestion-primario" href={hrefGestion('ofertas', 'nueva')} data-testid="nueva-oferta-resumen">+ Nueva oferta</a>
        </div>
      {:else}
        <div class="grid grid-cols-3 gap-[0.625em]">
          <button type="button" class="{tarjeta} border border-borde bg-superficie text-tinta hover:bg-fondo" data-testid="resumen-vigentes" onclick={() => alFiltrar('activas')}>
            <span class="block text-[0.875em] opacity-85">Vigentes</span>
            <span class="block text-[1.625em] font-extrabold tabular-nums">{r.vigentes}</span>
          </button>
          <button type="button" class="{tarjeta} border border-borde bg-superficie text-tinta hover:bg-fondo" data-testid="resumen-vencen" onclick={() => alFiltrar('activas')}>
            <span class="block text-[0.875em] opacity-85">Vencen pronto</span>
            <span class="block text-[1.625em] font-extrabold tabular-nums">{r.vencenPronto}</span>
          </button>
          <button
            type="button"
            class="{tarjeta} {r.bajoMargen > 0 ? 'bg-aviso-fondo text-aviso-texto' : 'border border-borde bg-superficie text-tinta hover:bg-fondo'}"
            data-testid="resumen-bajo-margen"
            onclick={() => alFiltrar('bajo-piso')}
          >
            <span class="block text-[0.875em] opacity-85">Bajo tu margen</span>
            <span class="block text-[1.625em] font-extrabold tabular-nums">{r.bajoMargen}</span>
          </button>
        </div>

        <div>
          <h3 class="m-0 mb-[0.5em] text-[0.8125em] font-bold tracking-[0.06em] text-tinta-2 uppercase">Para hacer hoy</h3>
          {#if r.pendientes.length === 0}
            <p class="m-0 text-tinta-2" data-testid="hacer-nada">Nada para hacer hoy.</p>
          {:else}
            <div class="overflow-hidden rounded-[0.75em] border border-borde" data-testid="para-hacer-hoy">
              {#each r.pendientes as h (h.texto)}
                <div class="flex min-h-[3.75em] items-center gap-[0.75em] border-b border-superficie-2 px-[0.875em] py-[0.5em]" data-testid="hacer-fila">
                  <span class="num min-w-0 flex-1 leading-[1.3125]">{h.texto}</span>
                  <a class="boton-gestion !h-[2.75em]" href={hrefGestion('ofertas', h.id)}>Ver</a>
                </div>
              {/each}
              {#if r.masPendientes > 0}
                <p class="m-0 px-[0.875em] py-[0.5em] text-[0.875em] text-tinta-2" data-testid="hacer-mas">y {r.masPendientes} más</p>
              {/if}
            </div>
          {/if}
        </div>

        <div class="flex flex-col gap-[0.5em]">
          <div class="flex flex-wrap gap-[0.625em]">
            <button type="button" class="boton-gestion-primario !h-[3em]" disabled={sinVigentes} data-testid="resumen-carteles" onclick={() => alCartel(vigIds)}>
              <svg class="size-[1.25em]" aria-hidden="true" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M6 9V3h12v6M6 18H4a1 1 0 0 1-1-1v-6a2 2 0 0 1 2-2h14a2 2 0 0 1 2 2v6a1 1 0 0 1-1 1h-2M6 14h12v7H6z" /></svg>
              {vigIds.length === 1 ? 'Imprimir el cartel de la vigente' : `Imprimir los carteles de las ${vigIds.length} vigentes`}
            </button>
            <button type="button" class="boton-gestion !h-[3em]" disabled={sinVigentes} data-testid="resumen-whatsapp" onclick={() => alWhatsApp(vigIds)}>
              <svg class="size-[1.25em]" aria-hidden="true" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M21 12a8 8 0 0 1-11.9 7L3 21l2-5.9A8 8 0 1 1 21 12z" /></svg>
              Mandar las vigentes por WhatsApp
            </button>
          </div>
          {#if sinVigentes}<p class="m-0 text-[0.875em] text-tinta-2" data-testid="resumen-sin-vigentes">No hay ofertas vigentes.</p>{/if}
        </div>
      {/if}
    </div>
    {#if children}{@render children()}{/if}
  </div>
</PanelFicha>
