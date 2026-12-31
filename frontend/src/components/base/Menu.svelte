<script lang="ts">
  // Menú desplegable (S3): solo para acciones poco frecuentes. Borde sin sombra. Flechas, Inicio y Fin mueven; Esc
  // cierra y devuelve el foco al botón; tocar afuera cierra.
  // Con `disparador` es la lista de un campo (combobox): no dibuja botón, lo abre quien lo usa (`bind:abierto`), son
  // opciones que no toman el foco (queda en el campo, que mueve `activo`) y `children` se ve cuando no hay ninguna.
  import { tick, type Snippet } from 'svelte'
  import { esTeclaVolver, teclaUsada, usarTecla } from '../../teclado/volver'
  import Boton, { type TamanoBoton, type VarianteBoton } from './Boton.svelte'
  import Icono from './Icono.svelte'
  import type { NombreIcono } from './iconos'
  import type { ItemMenu } from './menu'

  interface Props {
    /** Texto del botón (y nombre del menú). */
    texto: string
    items: readonly ItemMenu[]
    icono?: NombreIcono
    soloIcono?: boolean
    variante?: VarianteBoton
    tamano?: TamanoBoton
    atajo?: string
    /** Hacia dónde se abre respecto del botón. */
    alinear?: 'izquierda' | 'derecha'
    /** Se abre hacia arriba (botones del pie del ticket). */
    arriba?: boolean
    testid?: string
    deshabilitado?: boolean
    class?: string
    disparador?: Snippet
    abierto?: boolean
    /** Opción marcada con las flechas o el mouse (-1, ninguna). */
    activo?: number
    idLista?: string
    children?: Snippet
  }
  let { texto, items, icono = 'abajo', soloIcono = false, variante = 'secundario', tamano = 'normal', atajo, alinear = 'derecha', arriba = false, testid = 'menu-mas', deshabilitado = false, class: clase = '', disparador, abierto = $bindable(false), activo = $bindable(-1), idLista, children }: Props = $props()

  let raiz: HTMLDivElement | undefined = $state()
  let boton: HTMLElement | undefined = $state()

  function cerrar(devolverFoco: boolean): void {
    abierto = false
    if (devolverFoco) boton?.focus()
  }

  const vivos = (): HTMLElement[] => (raiz ? [...raiz.querySelectorAll<HTMLElement>('[role="menuitem"]:not(:disabled)')] : [])

  async function alternar(): Promise<void> {
    abierto = !abierto
    if (!abierto) return
    await tick()
    vivos()[0]?.focus()
  }

  function alTeclear(ev: KeyboardEvent): void {
    if (!abierto) return
    if (!teclaUsada(ev) && esTeclaVolver(ev)) {
      usarTecla(ev)
      cerrar(true)
      return
    }
    if (disparador || !['ArrowDown', 'ArrowUp', 'Home', 'End'].includes(ev.key) || !raiz?.contains(document.activeElement)) return
    const lista = vivos()
    if (lista.length === 0) return
    ev.preventDefault()
    const i = lista.findIndex((e) => e === document.activeElement)
    const n = lista.length
    lista[ev.key === 'Home' ? 0 : ev.key === 'End' ? n - 1 : ev.key === 'ArrowDown' ? (i + 1) % n : (i - 1 + n) % n].focus()
  }

  function alTocar(ev: PointerEvent): void {
    if (abierto && raiz && !raiz.contains(ev.target as Node)) cerrar(false)
  }

  const ITEM = 'flex h-8.5 w-full cursor-pointer items-center gap-2 border-0 px-3 text-left text-control font-normal whitespace-nowrap no-underline disabled:cursor-default disabled:opacity-45'
</script>

<svelte:window onkeydowncapture={alTeclear} onpointerdown={alTocar} />

{#if disparador}
  <!-- El foco se va del campo y de su lista (Tab): se cierra. -->
  <div
    class="relative flex min-w-0 flex-col {clase}"
    bind:this={raiz}
    onfocusout={(ev) => {
      if (ev.relatedTarget && !raiz?.contains(ev.relatedTarget as Node)) cerrar(false)
    }}
  >
    {@render disparador()}
    {#if abierto}
      <!-- El mouse no le saca el foco al campo. -->
      <!-- svelte-ignore a11y_no_static_element_interactions -->
      <div
        class="absolute top-[calc(100%+0.25rem)] z-20 w-max min-w-90 max-w-120 rounded-control border border-borde-control bg-superficie py-1 {alinear === 'derecha' ? 'right-0' : 'left-0'}"
        data-testid="{testid}-lista"
        onmousedown={(ev) => ev.preventDefault()}
      >
        <div role="listbox" id={idLista} aria-label={texto} class="max-h-69 overflow-y-auto overscroll-contain">
          {#each items as it, i (it.id)}
            <!-- svelte-ignore a11y_click_events_have_key_events -->
            <div
              role="option"
              tabindex="-1"
              id="{idLista}-{i}"
              aria-selected={i === activo}
              class="flex h-8.5 cursor-pointer items-center gap-2 px-3 text-control text-tinta {i === activo ? 'bg-azul-muy-claro' : ''}"
              onmouseenter={() => (activo = i)}
              onclick={() => {
                cerrar(false)
                it.onElegir?.()
              }}
            >
              <span class="min-w-0 truncate {it.marca ? 'font-bold' : 'font-medium'}">{it.texto}</span>
              <span class="min-w-0 flex-1 truncate text-detalle text-tinta-suave">{it.nota}</span>
              {#if it.marca}<span class="flex shrink-0 items-center gap-1 text-detalle font-semibold text-listo"><Icono nombre="listo" tamano={13} />{it.marca}</span>{/if}
            </div>
          {/each}
        </div>
        {#if items.length === 0}{@render children?.()}{/if}
      </div>
    {/if}
  </div>
{:else}
<div class="relative inline-flex {clase}" bind:this={raiz}>
  <Boton
    bind:elemento={boton}
    {variante}
    {tamano}
    {icono}
    {soloIcono}
    nombre={soloIcono ? texto : undefined}
    {atajo}
    disabled={deshabilitado}
    aria-haspopup="menu"
    aria-expanded={abierto}
    data-testid={testid}
    onclick={() => void alternar()}>{texto}</Boton
  >
  {#if abierto}
    <div
      role="menu"
      aria-label={texto}
      data-testid="{testid}-lista"
      class="absolute z-20 flex w-max min-w-55 flex-col rounded-control border border-borde-control bg-superficie py-1 {alinear === 'derecha' ? 'right-0' : 'left-0'} {arriba
        ? 'bottom-[calc(100%+0.25rem)]'
        : 'top-[calc(100%+0.25rem)]'}"
    >
      {#each items as it (it.id)}
        {#if it.separador}<div aria-hidden="true" class="my-1 h-px bg-linea"></div>{/if}
        {#snippet cuerpo()}
          {#if it.icono}<Icono nombre={it.icono} />{/if}
          <span class="flex-1">{it.texto}</span>
          {#if it.detalle}<span class="text-detalle font-semibold text-tinta-suave">{it.detalle}</span>{/if}
          {#if it.atajo}<kbd class="tecla-alt">{it.atajo}</kbd>{/if}
        {/snippet}
        {#if it.href && !it.deshabilitado}
          <a role="menuitem" href={it.href} data-testid={it.testid} class="{ITEM} bg-transparent text-tinta hover:bg-azul-claro focus-visible:bg-azul-claro" onclick={() => cerrar(false)}>{@render cuerpo()}</a>
        {:else}
          <button
            type="button"
            role="menuitem"
            disabled={it.deshabilitado}
            data-testid={it.testid}
            class="{ITEM} bg-transparent enabled:hover:bg-azul-claro focus-visible:bg-azul-claro {it.peligro ? 'text-error' : 'text-tinta'}"
            onclick={() => {
              cerrar(false)
              it.onElegir?.()
            }}>{@render cuerpo()}</button
          >
        {/if}
      {/each}
    </div>
  {/if}
</div>
{/if}
