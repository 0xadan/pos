<script lang="ts">
  import { tick } from 'svelte'
  import { esTeclaVolver, teclaUsada, usarTecla } from '../../lib/volver'
  // Menú «Más» de una cabecera de gestión (guía §3.11; relevamiento c.3: «Categorías y rubros» y «Exportar a la
  // balanza» en Productos). Botón secundario de 48 que abre un menú flotante (radio 14, sombra de modal, relleno 8)
  // con ítems de 56, 17/600; el de peligro último, en rojo claro. Cierra con Esc (sin dejar que la tecla salga de la
  // pantalla: `usarTecla`), al elegir o tocando afuera. Flechas, Inicio y Fin mueven entre los ítems; al abrir, el foco va al primero.
  export interface ItemMenuMas {
    id: string
    texto: string
    /** Enlace (subpantalla) o acción. */
    href?: string
    onElegir?: () => void
    deshabilitado?: boolean
    peligro?: boolean
    /** Dato a la derecha del texto (lienzo 00f4: «Etiquetas para imprimir  7»). */
    detalle?: string
    /** Línea separadora antes del ítem. */
    separador?: boolean
    testid?: string
  }

  interface Props {
    items: readonly ItemMenuMas[]
    texto?: string
    testid?: string
    /** Solo los tres puntitos «⋯» de 44 (panel de la derecha); `texto` queda como nombre accesible. */
    soloIcono?: boolean
  }
  let { items, texto = 'Más', testid = 'menu-mas', soloIcono = false }: Props = $props()

  let abierto = $state(false)
  let raiz: HTMLDivElement | undefined = $state()
  let boton: HTMLButtonElement | undefined = $state()

  function cerrar(devolverFoco: boolean): void {
    abierto = false
    if (devolverFoco) boton?.focus()
  }

  function itemsVivos(): HTMLElement[] {
    return raiz ? [...raiz.querySelectorAll<HTMLElement>('[role="menuitem"]:not(:disabled)')] : []
  }

  async function alternar(): Promise<void> {
    abierto = !abierto
    if (!abierto) return
    await tick()
    itemsVivos()[0]?.focus()
  }

  function alTeclear(ev: KeyboardEvent): void {
    if (!abierto) return
    if (!teclaUsada(ev) && esTeclaVolver(ev)) {
      usarTecla(ev)
      cerrar(true)
      return
    }
    if (!['ArrowDown', 'ArrowUp', 'Home', 'End'].includes(ev.key) || !raiz?.contains(document.activeElement)) return
    const vivos = itemsVivos()
    if (vivos.length === 0) return
    ev.preventDefault()
    const i = vivos.findIndex((e) => e === document.activeElement)
    const siguiente = ev.key === 'Home' ? 0 : ev.key === 'End' ? vivos.length - 1 : ev.key === 'ArrowDown' ? (i + 1) % vivos.length : (i - 1 + vivos.length) % vivos.length
    vivos[siguiente].focus()
  }

  function alTocar(ev: PointerEvent): void {
    if (abierto && raiz && !raiz.contains(ev.target as Node)) cerrar(false)
  }

  const CLASE_ITEM = 'flex h-[3.2941em] w-full items-center rounded-[0.5882em] px-[0.8235em] text-left text-[1.0625em] font-semibold no-underline'
</script>

<svelte:window onkeydowncapture={alTeclear} onpointerdown={alTocar} />

<div class="relative" bind:this={raiz}>
  <button
    bind:this={boton}
    type="button"
    class="boton-gestion {soloIcono ? '!size-[2.75em] !p-0 !text-[1em] leading-none' : ''}"
    aria-haspopup="menu"
    aria-expanded={abierto}
    aria-label={soloIcono ? texto : undefined}
    title={soloIcono ? texto : undefined}
    data-testid={testid}
    onclick={() => void alternar()}
  >
    {#if soloIcono}
      <span aria-hidden="true" class="text-[1.375em]">⋯</span>
    {:else}
      {texto}
      <svg class="size-[1.0667em]" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="m6 9 6 6 6-6"></path></svg>
    {/if}
  </button>
  {#if abierto}
    <div
      role="menu"
      aria-label={texto}
      data-testid="{testid}-lista"
      class="absolute top-[calc(100%+0.5em)] right-0 z-20 flex min-w-[16em] flex-col gap-[0.25em] rounded-[0.875em] bg-superficie p-[0.5em] shadow-modal"
    >
      {#each items as it (it.id)}
        {#if it.separador}<div aria-hidden="true" class="mx-[0.375em] my-[0.25em] h-px bg-superficie-2"></div>{/if}
        {#if it.href && !it.deshabilitado}
          <a role="menuitem" href={it.href} data-testid={it.testid} class="{CLASE_ITEM} justify-between gap-[0.75em] text-tinta hover:bg-fondo" onclick={() => cerrar(false)}>{it.texto}{#if it.detalle}<span class="num text-[0.8235em] font-semibold text-tinta-2">{it.detalle}</span>{/if}</a>
        {:else}
          <button
            type="button"
            role="menuitem"
            disabled={it.deshabilitado}
            data-testid={it.testid}
            class="{CLASE_ITEM} {it.peligro ? 'bg-error-fondo text-error' : 'text-tinta hover:bg-fondo'} disabled:text-tinta-3"
            onclick={() => {
              cerrar(false)
              it.onElegir?.()
            }}>{it.texto}</button
          >
        {/if}
      {/each}
    </div>
  {/if}
</div>
