<script lang="ts">
  // Lista desplegable de Auditoría (T-PC6-06, decisión 9 del diseño; artboards AuditoriaFiltroAccion y
  // AuditoriaFiltroUsuario): etiqueta de 13 en mayúsculas, recuadro de 48 con chevron y, abierta, el panel con
  // `shadow-desplegable`, opciones de 48, la elegida en `seleccion` con «✓» y, en los usuarios dados de baja, la
  // insignia neutra «De baja». Mouse y táctil; con teclado: flechas, Enter, Espacio y Esc (que no vuelve de
  // pantalla). Se cierra con clic afuera.
  import { teclaLista } from '../../lib/listaDesplegable'
  import type { OpcionLista } from '../../lib/auditoriaVista'

  interface Props {
    id: string
    etiqueta: string
    opciones: readonly OpcionLista[]
    valor: string
    onElegir: (valor: string) => void
    /** Ancho del recuadro (clase literal de Tailwind en em). */
    ancho: string
    /** Ancho de la lista abierta (clase literal de Tailwind en em). */
    anchoLista: string
    /** Abre la lista de entrada (solo en pruebas de render). */
    abiertaInicial?: boolean
  }
  let { id, etiqueta, opciones, valor, onElegir, ancho, anchoLista, abiertaInicial = false }: Props = $props()

  // svelte-ignore state_referenced_locally
  let abierta = $state(abiertaInicial)
  let activo = $state(-1)
  let raiz: HTMLDivElement | undefined = $state()

  const elegida = $derived(opciones.find((o) => o.valor === valor) ?? opciones[0])
  const idLista = $derived(`${id}-lista`)

  function abrir(): void {
    abierta = true
    activo = Math.max(0, opciones.findIndex((o) => o.valor === valor))
  }
  function cerrar(): void {
    abierta = false
    activo = -1
  }
  function elegir(o: OpcionLista): void {
    cerrar()
    if (o.valor !== valor) onElegir(o.valor)
  }

  function alTeclear(ev: KeyboardEvent): void {
    if (ev.altKey || ev.ctrlKey || ev.metaKey) return
    const a = teclaLista(ev.key, abierta, activo, opciones.length)
    if (a === null) return
    ev.preventDefault()
    ev.stopPropagation()
    if (a.tipo === 'abrir') abrir()
    else if (a.tipo === 'mover') activo = a.indice
    else if (a.tipo === 'elegir') elegir(opciones[activo])
    else cerrar()
  }

  // Abierta: Esc cierra sin que la pantalla vuelva atrás (captura, como el menú de la caja) y un toque afuera cierra.
  $effect(() => {
    if (!abierta) return
    const esc = (ev: KeyboardEvent): void => {
      if (ev.key !== 'Escape') return
      ev.preventDefault()
      ev.stopImmediatePropagation()
      cerrar()
    }
    const afuera = (ev: Event): void => {
      if (raiz && ev.target instanceof Node && raiz.contains(ev.target)) return
      cerrar()
    }
    window.addEventListener('keydown', esc, true)
    window.addEventListener('pointerdown', afuera, true)
    return () => {
      window.removeEventListener('keydown', esc, true)
      window.removeEventListener('pointerdown', afuera, true)
    }
  })
</script>

<div class="relative flex flex-none flex-col gap-[0.375em] {ancho}" bind:this={raiz}>
  <span class="text-[0.8125em] font-bold tracking-[0.05em] text-tinta-2 uppercase" id="{id}-etiqueta">{etiqueta}</span>
  <button
    type="button"
    {id}
    role="combobox"
    aria-haspopup="listbox"
    aria-expanded={abierta}
    aria-controls={idLista}
    aria-labelledby="{id}-etiqueta {id}-valor"
    aria-activedescendant={abierta && activo >= 0 ? `${id}-op-${activo}` : undefined}
    data-testid={id}
    class="flex h-[3em] items-center gap-[0.5em] rounded-[0.625em] bg-superficie px-[0.75em] text-left text-[1em] leading-[normal] text-tinta {abierta
      ? 'border-[2.5px] border-foco shadow-[0_0_0_4px_var(--color-foco-halo)]'
      : 'border border-borde-fuerte'}"
    onclick={() => (abierta ? cerrar() : abrir())}
    onkeydown={alTeclear}
  >
    <span class="min-w-0 flex-1 overflow-hidden text-ellipsis whitespace-nowrap" id="{id}-valor">{elegida?.nombre ?? ''}</span>
    <svg class="size-[1.25em] flex-none text-tinta-2" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="m6 9 6 6 6-6"></path></svg>
  </button>
  {#if abierta}
    <div
      id={idLista}
      role="listbox"
      aria-label={etiqueta}
      data-testid="{id}-lista"
      class="absolute top-full right-0 z-[2] mt-[0.25em] flex max-h-[28.875em] flex-col gap-[0.125em] overflow-auto rounded-[0.75em] border border-borde bg-superficie p-[0.375em] shadow-desplegable {anchoLista}"
    >
      {#each opciones as o, i (o.valor)}
        <div
          id="{id}-op-{i}"
          role="option"
          tabindex="-1"
          aria-selected={o.valor === valor}
          data-testid="{id}-op-{o.valor === '' ? 'todas' : o.valor}"
          class="flex h-[3em] flex-none cursor-pointer items-center gap-[0.5em] rounded-[0.5em] px-[0.75em] leading-[normal] {o.valor === valor
            ? 'bg-seleccion font-bold text-info-texto'
            : i === activo
              ? 'bg-suave font-semibold'
              : 'font-semibold hover:bg-suave'}"
          onclick={() => elegir(o)}
          onkeydown={() => {}}
        >
          <span class="min-w-0 flex-1 overflow-hidden text-ellipsis whitespace-nowrap">{o.nombre}</span>
          {#if o.baja}<span class="flex-none rounded-[0.5em] bg-superficie-2 px-[0.5em] py-[0.1875em] text-[0.8125em] font-bold text-tinta-suave">De baja</span>{/if}
          {#if o.valor === valor}<span aria-hidden="true" class="font-black">✓</span>{/if}
        </div>
      {/each}
    </div>
  {/if}
</div>
