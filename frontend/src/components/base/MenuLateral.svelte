<script lang="ts">
  // Menú izquierdo fijo (S4): 148 px de lámina (124 en pantallas de 1024), la sección activa en amarillo y los avisos
  // con número o ícono. Solo presentación: qué secciones ve cada uno y los datos llegan por props
  // (components/marco/MenuPrincipal).
  import type { Snippet } from 'svelte'
  import Icono from './Icono.svelte'
  import type { AvisoMenu, ItemMenuLateral } from './menuLateral'

  interface Props {
    items: readonly ItemMenuLateral[]
    activa: string
    /** Nombre del local. */
    marca: string
    avisos?: Readonly<Record<string, AvisoMenu | undefined>>
    /** Quién opera («Ana · Cajero») y, debajo, desde cuándo. */
    usuario?: string
    detalle?: string
    /** Sobre el usuario (indicador de conexión). */
    pie?: Snippet
    class?: string
  }
  let { items, activa, marca, avisos = {}, usuario, detalle, pie, class: clase = '' }: Props = $props()
</script>

<nav aria-label="Principal" data-testid="barra-gestion" class="sobre-azul flex w-37 shrink-0 flex-col gap-0.5 bg-azul px-2 py-3 max-[68.75rem]:w-31 {clase}">
  <div class="truncate px-3 pb-3 text-panel font-extrabold tracking-[-0.01em] text-white" title={marca}>{marca}</div>
  <div class="flex min-h-0 flex-1 flex-col gap-0.5 overflow-y-auto" data-testid="lista-gestion">
    {#each items as item, i (item.id)}
      {#if i > 0 && items[i - 1].grupo !== item.grupo}<div aria-hidden="true" class="mx-3 my-1.25 h-px shrink-0 bg-menu-linea"></div>{/if}
      {@const aviso = avisos[item.id]}
      <a
        href={item.href}
        data-testid={item.testid ?? `nav-gestion-${item.id}`}
        aria-current={item.id === activa ? 'page' : undefined}
        title={item.texto}
        class="flex h-8 shrink-0 items-center gap-1 rounded-[0.3125rem] px-3 max-[68.75rem]:px-2 text-control whitespace-nowrap no-underline {item.id === activa
          ? 'bg-amarillo font-bold text-azul-oscuro'
          : 'font-medium text-menu-texto hover:bg-azul-encima hover:text-white'}"
      >
        <span class="min-w-0 truncate">{item.texto}</span>
        {#if aviso && aviso.valor > 0}
          {#if aviso.tipo === 'numero'}
            <span data-testid="contador-nav-{item.id}" class="ml-auto shrink-0 rounded-full bg-white px-1.75 text-minimo font-bold text-azul">{aviso.valor}</span>
          {:else}
            <span data-testid="contador-nav-{item.id}" class="ml-auto flex shrink-0 {item.id === activa ? 'text-azul-oscuro' : 'text-menu-aviso'}" title="{aviso.valor} para resolver">
              <Icono nombre="atencion" tamano={15} /><span class="sr-only">{aviso.valor}</span>
            </span>
          {/if}
        {/if}
      </a>
    {/each}
  </div>
  {#if pie}<div class="flex shrink-0 px-1">{@render pie()}</div>{/if}
  {#if usuario}
    <div class="shrink-0 border-t border-menu-linea px-3 pt-2.5 pb-0.5 text-detalle leading-[1.4] text-menu-texto" data-testid="sesion-menu">
      <div class="font-bold text-white">{usuario}</div>
      {#if detalle}<div>{detalle}</div>{/if}
    </div>
  {/if}
</nav>
