<script lang="ts" module>
  export interface ItemMenuCaja {
    id: string
    texto: string
    /** Nota chica («pide PIN»): en el menú de la cabecera va debajo del texto, en el «Más» a la derecha. */
    nota?: string
    /** Pide el PIN del Dueño: candado antes del texto (« · PIN» solo en el nombre accesible). */
    candado?: boolean
    /** Renglón chico debajo del texto («sin cerrar», «Cobrar o devolver»; lienzo 00f4). */
    subtexto?: string
    /** Atajo; se ve solo con Alt o con el botón «Teclas». */
    tecla?: string
    /** Enlace de navegación (Gestión). Sin href es un botón. */
    href?: string
    deshabilitado?: boolean
    /** Opción destructiva (Cancelar ticket): fondo rojo suave, separada del resto. */
    peligro?: boolean
    onElegir?: () => void
  }
  export interface GrupoMenuCaja {
    titulo: string
    items: ItemMenuCaja[]
  }
</script>

<script lang="ts">
  import type { Snippet } from 'svelte'
  import Candado from '../configuracion/Candado.svelte'
  import { contarMenu, menusCaja } from '../../lib/menusCaja.svelte'
  // Menú desplegable de la cabecera de la caja (T-DIS-02, tanda 1). No toma el foco: el lector sigue
  // escribiendo en Código (RN-15). Cierra con Esc o tocando afuera. Solo presentación.
  let {
    etiqueta,
    testid,
    grupos,
    abierto,
    icono = 'lineas',
    variante = 'cabecera',
    rolItem,
    disparador,
    onAlternar,
    onCerrar,
  }: {
    etiqueta: string
    testid: string
    grupos: GrupoMenuCaja[]
    abierto: boolean
    icono?: 'lineas' | 'cuadros'
    /** `barra`: panel chico que sube desde la barra de acciones del ticket (menú «Más»). */
    variante?: 'cabecera' | 'barra'
    /** Rol de cada opción (el menú «Más» usa `menuitem`). */
    rolItem?: 'menuitem'
    /** Botón propio en lugar del de la cabecera; tiene que llevar `tabindex=-1` y no robar el foco. */
    disparador?: Snippet<[{ abierto: boolean; alternar: () => void; sinFoco: (ev: Event) => void }]>
    onAlternar: () => void
    /** `devolverFoco`: cerró por Esc o por tocar afuera (hay que devolver el foco a Código). */
    onCerrar: (devolverFoco: boolean) => void
  } = $props()

  let raiz: HTMLDivElement | undefined = $state()

  // Cuenta de menús abiertos: con uno abierto la lectura se ignora (RN-15).
  $effect(() => {
    if (!abierto) return
    contarMenu(1)
    return () => contarMenu(-1)
  })

  // Un modal que se abre cierra el menú (señal de lib/menusCaja).
  let cierreVisto = menusCaja.cierre
  $effect(() => {
    const c = menusCaja.cierre
    if (c === cierreVisto) return
    cierreVisto = c
    if (abierto) onCerrar(false)
  })

  const SOLO_MODIFICADOR = new Set(['Shift', 'Control', 'Alt', 'AltGraph', 'Meta', 'CapsLock'])

  $effect(() => {
    if (!abierto) return
    // Esta apertura del menú: si se cerró (o se abrió otro) antes del timeout, no se cierra de nuevo.
    let vigente = true
    const alTeclear = (ev: KeyboardEvent): void => {
      if (ev.key !== 'Escape') {
        // Cualquier otra tecla cierra el menú sin consumirla (el atajo sigue andando). Se cierra después
        // del evento para que la lectura que arranca vea el menú abierto y se ignore.
        if (!SOLO_MODIFICADOR.has(ev.key)) {
          setTimeout(() => {
            if (vigente) onCerrar(false)
          }, 0)
        }
        return
      }
      ev.preventDefault()
      ev.stopPropagation()
      onCerrar(true)
    }
    const alTocar = (ev: Event): void => {
      if (raiz && ev.target instanceof Node && raiz.contains(ev.target)) return
      onCerrar(true)
    }
    window.addEventListener('keydown', alTeclear, true)
    window.addEventListener('pointerdown', alTocar, true)
    return () => {
      vigente = false
      window.removeEventListener('keydown', alTeclear, true)
      window.removeEventListener('pointerdown', alTocar, true)
    }
  })

  const sinFoco = (ev: Event): void => ev.preventDefault()

  function elegir(item: ItemMenuCaja): void {
    if (item.deshabilitado) return
    onCerrar(false)
    item.onElegir?.()
  }

  // Diseño: cada opción es una baldosa de 4 em de alto; el menú es un panel ancho con grupos. El lienzo no fija
  // interlineado: rótulos y baldosas van con `leading-[normal]` (relevamiento completo, Caja y cierres y Gestión).
  const claseItemLista =
    'flex min-h-[3.5em] w-full items-center gap-[0.6em] rounded-[10px] px-[0.9em] text-left text-[1.0625em] font-semibold hover:bg-suave aria-disabled:cursor-not-allowed aria-disabled:text-tinta-3'
  const clasePeligro = 'mt-[0.35em] bg-error-fondo text-error hover:brightness-95'
  const claseItem =
    'flex h-[4em] w-full flex-col items-start justify-center gap-[0.1em] rounded-[12px] border border-borde bg-suave px-[0.9em] text-left leading-[normal] font-semibold text-tinta hover:bg-superficie-2 aria-disabled:cursor-not-allowed aria-disabled:text-tinta-3'
</script>

{#if abierto}
  <div class="fixed inset-0 z-20 bg-[rgba(27,29,31,0.35)]" aria-hidden="true"></div>
{/if}
<!-- En la barra del ticket es una celda más de la grilla de 4 columnas iguales (relevamiento completo, M1). -->
<div class={variante === 'barra' ? 'relative flex min-w-0' : 'relative'} bind:this={raiz}>
  {#if disparador}
    {@render disparador({ abierto, alternar: onAlternar, sinFoco })}
  {:else}
  <button
    type="button"
    tabindex="-1"
    aria-haspopup="true"
    aria-expanded={abierto}
    class="flex h-[3.15em] min-h-[44px] items-center gap-[0.45em] rounded-[8px] border border-marca-borde px-[0.9em] text-[0.875em] font-semibold text-white hover:bg-white/10 {abierto
      ? 'bg-white/15'
      : 'bg-transparent'}"
    onmousedown={sinFoco}
    onclick={onAlternar}
  >
    {#if icono === 'lineas'}
      <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" aria-hidden="true"><path d="M4 7h16M4 12h16M4 17h16"></path></svg>
    {:else}
      <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" aria-hidden="true"><rect x="3" y="3" width="7" height="7" rx="1"></rect><rect x="14" y="3" width="7" height="7" rx="1"></rect><rect x="3" y="14" width="7" height="7" rx="1"></rect><rect x="14" y="14" width="7" height="7" rx="1"></rect></svg>
    {/if}
    {etiqueta}
  </button>
  {/if}
  {#if abierto}
    <div
      data-testid={testid}
      role={rolItem === 'menuitem' ? 'menu' : undefined}
      aria-label={rolItem === 'menuitem' ? etiqueta : undefined}
      class="{variante === 'barra'
        ? 'absolute right-0 bottom-[calc(100%+0.5em)] z-30 flex max-h-[70vh] w-[23em] max-w-[calc(100vw-1.5em)] flex-col overflow-y-auto rounded-[14px] p-[0.5em]'
        : 'fixed top-[3.75em] right-[0.75em] z-30 flex max-h-[85vh] w-[50.5em] max-w-[calc(100vw-1.5em)] flex-col gap-[1em] overflow-y-auto rounded-[16px] p-[1.25em]'} bg-superficie shadow-[0_1px_2px_rgba(27,29,31,0.12),0_12px_32px_rgba(27,29,31,0.25)]"
    >
      {#each grupos as grupo (grupo.titulo)}
        <div>
          {#if grupo.titulo}
            <p class="mb-[0.5em] text-[0.8125em] leading-[normal] font-bold uppercase tracking-[0.05em] text-tinta-2">{grupo.titulo}</p>
          {/if}
          <div class="grid {variante === 'barra' ? 'grid-cols-1 gap-0' : 'grid-cols-4 gap-[0.5em]'}">
            {#each grupo.items as item (item.id)}
              {#if item.href}
                <a
                  href={item.href}
                  tabindex="-1"
                  data-testid="menu-item-{item.id}"
                  class={claseItem}
                  onmousedown={sinFoco}
                  onclick={() => onCerrar(false)}
                >
                  <span>{item.texto}</span>
                  {#if item.subtexto}<span class="text-[0.75em] font-semibold text-tinta-2">{item.subtexto}</span>{/if}
                </a>
              {:else}
                <button
                  type="button"
                  tabindex="-1"
                  data-testid="menu-item-{item.id}"
                  role={rolItem}
                  class={variante === 'barra' ? `${claseItemLista} ${item.peligro ? clasePeligro : 'text-tinta'}` : claseItem}
                  aria-disabled={item.deshabilitado ? 'true' : undefined}
                  aria-label={item.candado ? `${item.texto} · PIN` : undefined}
                  disabled={item.deshabilitado}
                  onmousedown={sinFoco}
                  onclick={() => elegir(item)}
                >
                  <span class="{variante === 'barra' ? 'flex-1' : ''} {item.candado ? 'inline-flex items-center gap-[0.4em]' : ''}">{#if item.candado}<Candado />{/if}{item.texto}{#if item.subtexto}<span class="block text-[0.8em] font-semibold text-tinta-2">{item.subtexto}</span>{/if}</span>
                  {#if item.nota}
                    <span class={variante === 'barra' ? 'text-[0.8125em] font-semibold opacity-80' : 'text-[0.75em] font-semibold text-aviso-texto'}>{item.nota}</span>
                  {/if}
                  {#if item.tecla}<kbd>{item.tecla}</kbd>{/if}
                </button>
              {/if}
            {/each}
          </div>
        </div>
      {/each}
    </div>
  {/if}
</div>
