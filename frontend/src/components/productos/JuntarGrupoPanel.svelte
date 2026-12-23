<script lang="ts">
  // «Juntar en un grupo» (lienzo 00f4, ProdListaJuntar y ProdGrupoPanel «juntar»; RF-93): con varios productos elegidos en la
  // lista, el panel pide el precio del grupo (entre los precios que ya tienen), el nombre, y muestra cómo van a quedar.
  // El grupo toma el costo más alto. «Crear grupo» llama a `juntarEnGrupo`, que el backend todavía no tiene: avisa en ámbar
  // «Todavía no está disponible.» (docs/tareas/BACKEND-PENDIENTE.md). Los números de acá son una vista previa; manda el backend.
  import { SvelteMap } from 'svelte/reactivity'
  import { formatearPantalla } from '../../lib/dinero'
  import { crearClienteGestionPaneles, mensajePendiente } from '../../lib/gestionPanelesApi'
  import type { Producto } from '../../lib/productosApi'
  import AvisoGestion from '../gestion/AvisoGestion.svelte'
  import CampoGestion from '../gestion/CampoGestion.svelte'
  import PanelFicha from '../gestion/PanelFicha.svelte'
  import IconoGrupo from './IconoGrupo.svelte'

  interface Props {
    elegidos: Producto[]
    alCreado?: (id: number) => void
  }
  let { elegidos, alCreado }: Props = $props()

  const api = crearClienteGestionPaneles()

  /** Nombre que sugiere: las palabras con las que empiezan todos («Galletitas Oreo»). */
  function prefijoComun(nombres: string[]): string {
    if (nombres.length === 0) return ''
    const palabras = nombres.map((n) => n.split(' '))
    const comun: string[] = []
    for (let i = 0; i < palabras[0].length; i++) {
      if (palabras.every((p) => p[i] === palabras[0][i])) comun.push(palabras[0][i])
      else break
    }
    return comun.join(' ') || nombres[0]
  }

  const opciones = $derived.by(() => {
    const m = new SvelteMap<number, number>()
    for (const p of elegidos) if (p.precioVentaCentavos !== null) m.set(p.precioVentaCentavos, (m.get(p.precioVentaCentavos) ?? 0) + 1)
    return [...m.entries()].map(([precio, n]) => ({ precio, n })).sort((a, b) => b.n - a.n || a.precio - b.precio)
  })
  let precioElegido = $state<number | null>(null)
  let nombre = $state('')
  let nombreTocado = $state(false)
  let error = $state<string | null>(null)
  let trabajando = $state(false)

  const precio = $derived(precioElegido !== null && opciones.some((o) => o.precio === precioElegido) ? precioElegido : (opciones[0]?.precio ?? null))
  const nombreVisible = $derived(nombreTocado ? nombre : prefijoComun(elegidos.map((p) => p.nombre)))
  const costoMax = $derived(elegidos.reduce<number | null>((m, p) => (p.costoCentavos === null ? m : m === null ? p.costoCentavos : Math.max(m, p.costoCentavos)), null))
  const ganancia = $derived(precio !== null && costoMax !== null ? precio - costoMax : null)
  const pct = $derived(ganancia !== null && costoMax !== null && costoMax > 0 ? (Math.round((ganancia * 1000) / costoMax) / 10).toString().replace('.', ',') : null)

  async function crear(ev: SubmitEvent): Promise<void> {
    ev.preventDefault()
    if (trabajando || precio === null) return
    if (nombreVisible.trim() === '') {
      error = 'Escribí el nombre del grupo (hasta 60 letras).'
      return
    }
    trabajando = true
    error = null
    try {
      const g = await api.juntarEnGrupo({ nombre: nombreVisible.trim(), productoIds: elegidos.map((p) => p.id), precioCentavos: precio })
      alCreado?.(g.id)
    } catch (e) {
      error = mensajePendiente(e)
    } finally {
      trabajando = false
    }
  }
</script>

<PanelFicha etiqueta="Juntar en un grupo" titulo="Juntar en un grupo" idTitulo="titulo-juntar" sub={elegidos.length === 1 ? '1 producto elegido' : `${elegidos.length} productos elegidos`} testid="juntar-panel">
  {#snippet icono()}
    <span class="flex size-[3.5em] flex-none items-center justify-center rounded-[0.75em] bg-superficie-2 text-tinta-2"><IconoGrupo clase="size-[1.625em]" /></span>
  {/snippet}
  {#snippet acciones()}
    <button type="submit" form="form-juntar" class="boton-gestion-primario !h-[2.75em] !px-[1.25em] !text-[1em]" disabled={trabajando || elegidos.length < 2} data-testid="juntar-crear">Crear grupo</button>
  {/snippet}
  <div class="flex min-h-0 flex-1 flex-col gap-[0.625em] overflow-y-auto px-[1.125em] pt-[0.75em] pb-[0.875em]">
    {#if error}<AvisoGestion tono="aviso" texto={error} testid="juntar-aviso" onCerrar={() => (error = null)} />{/if}
    {#if elegidos.length < 2}
      <p class="m-0 text-[0.9375em] text-tinta-2">Tildá dos o más productos de la lista para juntarlos en un grupo.</p>
    {/if}
    <form id="form-juntar" class="flex flex-col gap-[0.625em]" onsubmit={(ev) => void crear(ev)}>
      <div class="grid grid-cols-[17.5em_minmax(0,1fr)] items-end gap-[0.75em]">
        <div class="flex flex-col">
          <span class="etiqueta-campo !mb-[0.25em]" id="juntar-precio-rotulo">Precio del grupo</span>
          <div role="radiogroup" aria-labelledby="juntar-precio-rotulo" class="flex gap-[0.5em]">
            {#each opciones as o (o.precio)}
              <button
                type="button"
                role="radio"
                aria-checked={precio === o.precio}
                class="flex h-[3.5em] flex-1 flex-col items-center justify-center rounded-[0.75em] {precio === o.precio ? 'border-2 border-marca bg-marca-tinte' : 'border border-borde bg-superficie'}"
                onclick={() => (precioElegido = o.precio)}
              >
                <b class="num text-[1.375em] leading-[1.1818] font-extrabold">{formatearPantalla(o.precio)}</b>
                <span class="text-[0.8125em] leading-tight text-tinta-2">{o.n === 1 ? 'lo tiene 1' : `lo tienen ${o.n}`}</span>
              </button>
            {/each}
          </div>
        </div>
        <CampoGestion etiqueta="Nombre del grupo" para="juntar-nombre">
          <input
            id="juntar-nombre"
            class="campo-gestion !h-[3.5em] !rounded-[0.75em]"
            type="text"
            autocomplete="off"
            maxlength="60"
            value={nombreVisible}
            oninput={(ev) => {
              nombre = ev.currentTarget.value
              nombreTocado = true
            }}
          />
        </CampoGestion>
      </div>
    </form>
    {#if costoMax !== null && ganancia !== null}
      <p class="num m-0 text-[0.9375em] text-tinta-2">El grupo toma el costo más alto: <b class="text-tinta">{formatearPantalla(costoMax)}</b> · Ganás <b class="text-tinta">{formatearPantalla(ganancia)}</b>{#if pct !== null} ({pct} %){/if}</p>
    {/if}
    <div aria-hidden="true" class="h-px flex-none bg-superficie-2"></div>
    <h3 class="m-0 text-[0.8125em] leading-[1.3846] font-bold tracking-[0.06em] text-tinta-2 uppercase">Van a quedar así</h3>
    <ul class="m-0 flex-none list-none overflow-hidden rounded-[0.75em] border border-borde p-0" data-testid="juntar-lista">
      {#each elegidos as p (p.id)}
        <li class="flex min-h-[2.75em] items-center gap-[0.75em] border-b border-superficie-2 px-[0.75em] py-[0.25em] last:border-b-0">
          <span class="min-w-0 flex-1 truncate font-bold">{p.nombre}</span>
          {#if p.precioVentaCentavos !== null}
            {#if precio !== null && p.precioVentaCentavos !== precio}
              <span class="num text-[0.875em] font-bold text-aviso-texto">{formatearPantalla(p.precioVentaCentavos)} → {formatearPantalla(precio)}</span>
            {:else}
              <span class="num text-[0.875em] text-tinta-3">{formatearPantalla(p.precioVentaCentavos)}</span>
            {/if}
          {/if}
        </li>
      {/each}
    </ul>
  </div>
</PanelFicha>
