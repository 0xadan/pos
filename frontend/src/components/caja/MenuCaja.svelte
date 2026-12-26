<script lang="ts" module>
  import type { NombreIcono } from '../base/iconos'

  export interface ItemMenuCaja {
    id: string
    texto: string
    icono?: NombreIcono
    /** Pide el PIN del Dueño: « · PIN» en el nombre accesible (la ventana que sigue lo pide). */
    candado?: boolean
    /** Atajo; se ve solo con Alt o con el botón «Teclas». */
    tecla?: string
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
  import Boton from '../base/Boton.svelte'
  import Icono from '../base/Icono.svelte'
  import { contarMenu, menusCaja } from '../../lib/menusCaja.svelte'
  // Menús de la caja (C-Menus): «Caja y turno» (arriba) y «Más» (desde las acciones del ticket). No toma el foco: el lector sigue
  // escribiendo en Código (RN-15). Cierra con Esc o tocando afuera. Solo presentación.
  let {
    etiqueta,
    testid,
    grupos,
    abierto,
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
    /** `barra`: sube desde las acciones del ticket (menú «Más»). */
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
</script>

<div class="relative flex shrink-0" bind:this={raiz}>
  {#if disparador}
    {@render disparador({ abierto, alternar: onAlternar, sinFoco })}
  {:else}
    <Boton tamano="chico" class="h-8!" sinFoco icono="abajo" aria-haspopup="true" aria-expanded={abierto} onclick={onAlternar}>{etiqueta}</Boton>
  {/if}
  {#if abierto}
    <div
      data-testid={testid}
      role={rolItem === 'menuitem' ? 'menu' : undefined}
      aria-label={rolItem === 'menuitem' ? etiqueta : undefined}
      class="absolute z-30 flex max-w-[calc(100vw-1.5rem)] flex-col overflow-y-auto rounded-control border border-borde-control bg-superficie py-1 text-tinta {variante === 'barra'
        ? 'right-0 bottom-[calc(100%-0.25rem)] max-h-[75vh] w-62'
        : 'top-[calc(100%+0.4rem)] right-0 max-h-[85vh] w-60'}"
    >
      {#each grupos as grupo, i (i)}
        <div class={i > 0 ? 'mt-1 border-t border-linea pt-1' : ''}>
          {#if grupo.titulo}
            <p class="m-0 flex h-6 items-center px-3 text-minimo font-bold text-tinta-suave">{grupo.titulo}</p>
          {/if}
          {#each grupo.items as item (item.id)}
            <button
              type="button"
              tabindex="-1"
              data-testid="menu-item-{item.id}"
              role={rolItem}
              class="flex min-h-8.5 w-full cursor-pointer items-center gap-2 border-0 bg-transparent px-3 text-left text-control font-medium disabled:cursor-default disabled:opacity-45 {item.peligro
                ? 'text-error enabled:hover:bg-error-fondo'
                : 'enabled:hover:bg-azul-muy-claro'}"
              aria-disabled={item.deshabilitado ? 'true' : undefined}
              aria-label={item.candado ? `${item.texto} · PIN` : undefined}
              disabled={item.deshabilitado}
              onmousedown={sinFoco}
              onclick={() => elegir(item)}
            >
              {#if item.icono}<Icono nombre={item.icono} tamano={15} />{/if}
              <span class="min-w-0 flex-1">{item.texto}</span>
              {#if item.tecla}<kbd class="tecla-alt">{item.tecla}</kbd>{/if}
            </button>
          {/each}
        </div>
      {/each}
    </div>
  {/if}
</div>
