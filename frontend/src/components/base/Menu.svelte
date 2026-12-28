<script lang="ts">
  // Menú desplegable (S3): solo para acciones poco frecuentes. Borde sin sombra. Flechas, Inicio y Fin mueven; Esc
  // cierra y devuelve el foco al botón; tocar afuera cierra.
  import { tick } from 'svelte'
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
  }
  let { texto, items, icono = 'abajo', soloIcono = false, variante = 'secundario', tamano = 'normal', atajo, alinear = 'derecha', arriba = false, testid = 'menu-mas', deshabilitado = false, class: clase = '' }: Props = $props()

  let abierto = $state(false)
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
    if (!['ArrowDown', 'ArrowUp', 'Home', 'End'].includes(ev.key) || !raiz?.contains(document.activeElement)) return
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
