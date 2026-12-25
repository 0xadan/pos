<script lang="ts">
  // Consultor de precios V (RF-30, RN-15, RN-20, RF-34, RF-63), lienzo C-Consultor: campo «Código o nombre», precio
  // en amarillo y stock, oferta vigente y grupo de precio. Muestra el precio sin sumarlo al ticket y anda sin turno.
  // Enter consulta lo tecleado (un código por GET /api/caja/consultor/{codigo}; un texto, por nombre con ?q=) y una
  // lectura del lector llena el campo y consulta sola (RN-15); ambas las resuelve la caja. Con varios productos por
  // nombre, la lista para elegir con ↑/↓ y Enter o tocando (stores/consultorNombre). Para un pesable el precio es por kilo y para un pack se ve
  // el del pack y el de la unidad: nunca un precio a secas que engañe. «Se acabó» anota el producto para el pedido (RF-18).
  import { onMount } from 'svelte'
  import { productoDeFila, textoPack, type FilaBusqueda, type ProductoConsultado } from '../lib/busqueda'
  import { formatearPantalla, precioCada100g } from '../lib/dinero'
  import { enOferta } from '../lib/precioOferta'
  import { consultarFichaExtra, type FichaExtraConsultor } from '../lib/consultorFichaApi'
  import { consultorNombre } from '../stores/consultorNombre.svelte'
  import { faltantes } from '../stores/faltantes.svelte'
  import { api } from '../stores/sesion.svelte'
  import Boton from './base/Boton.svelte'
  import EtiquetaRubro from './base/EtiquetaRubro.svelte'
  import Icono from './base/Icono.svelte'
  import Ventana from './base/Ventana.svelte'
  import SeAcabo from './SeAcabo.svelte'

  let {
    codigo = $bindable(''),
    producto,
    error,
    cargando,
    respuesta,
    puedeAgregar = false,
    onAgregar = () => {},
    onCerrar,
  }: {
    codigo: string
    producto: ProductoConsultado | null
    error: string | null
    cargando: boolean
    /** Código de la última consulta respondida (ficha o error) y una marca por respuesta. */
    respuesta: { codigo: string; marca: number } | null
    /** Hay turno abierto: sin turno el ticket no admite productos. */
    puedeAgregar?: boolean
    /** «Agregar al ticket»: suma el producto consultado (por su código) y cierra. */
    onAgregar?: (codigo: string, ficha: ProductoConsultado) => void
    onCerrar: () => void
  } = $props()

  let campo: HTMLInputElement | undefined = $state()
  let listaEl: HTMLUListElement | undefined = $state()
  // Fila elegida de la lista por nombre (se olvida con cada consulta nueva).
  const elegida = $derived(consultorNombre.elegida)

  const ficha = $derived(elegida !== null ? productoDeFila(elegida) : producto)
  const errorSeAcabo = $derived(ficha === null ? null : faltantes.errorDe(ficha.productoId))
  const lista = $derived(elegida === null && producto === null && !error ? consultorNombre.resultados : [])
  const esFiambreria = $derived(ficha !== null && ficha.rubroNombre.toLowerCase() === 'fiambrería')
  const kiloValido = (c: number | null): number | null => (c !== null && c > 0 ? c : null)
  // Con una oferta de precio, el que se dice en voz alta es el de oferta; el normal queda como «antes» (propuesta 0130).
  const oferta = $derived(ficha === null ? null : enOferta(ficha))
  const precioKg = $derived(ficha === null ? null : kiloValido((oferta ?? ficha).precioKgCentavos))
  const pack = $derived(ficha !== null ? textoPack(ficha) : null)
  // Elegido de la lista por nombre no trae código: sirve el PLU o el código genérico.
  const codigoFicha = $derived(ficha === null ? '' : ficha.codigo || String(ficha.plu ?? ficha.codigoGenerico ?? ''))

  $effect(() => {
    campo?.focus()
  })

  onMount(() => void faltantes.cargar())

  // Stock, grupo y oferta llegan aparte; si fallan, la ficha queda sin esos renglones y se avisa.
  let extra = $state<FichaExtraConsultor | null>(null)
  let avisoExtra = $state<string | null>(null)
  $effect(() => {
    const cod = codigoFicha
    extra = null
    avisoExtra = null
    if (!cod) return
    let vigente = true
    // Elegido de la lista por nombre no hubo lectura: es como tecleado.
    consultarFichaExtra(api, cod, elegida === null ? consultorNombre.origen : 'teclado').then(
      (e) => vigente && (extra = e),
      () => vigente && (avisoExtra = 'No se pudieron traer el stock, la oferta y el grupo.'),
    )
    return () => (vigente = false)
  })
  // El importe libre pide el importe: se agrega desde el panel. El pesable abre el recuadro de peso.
  const agregable = $derived(ficha !== null && puedeAgregar && codigoFicha !== '' && ficha.tipo !== 'PRECIO_LIBRE')

  // Al llegar la ficha o el error, el campo queda seleccionado: el próximo código tecleado lo reemplaza. Si el
  // cajero ya escribió otra cosa mientras esperaba, no se le pisa.
  $effect(() => {
    const r = respuesta
    if (r === null || !campo) return
    campo.focus()
    if (campo.value.trim() === r.codigo.trim()) campo.select()
  })

  // La fila marcada con ↑/↓ siempre a la vista.
  $effect(() => {
    const el = listaEl?.children[consultorNombre.marcada] as HTMLElement | undefined
    el?.scrollIntoView?.({ block: 'nearest' })
  })

  function retenerFoco(ev: Event): void {
    if (ev.target !== campo) ev.preventDefault()
  }

  function precioFila(f: FilaBusqueda): string {
    if (f.tipo === 'PRECIO_LIBRE') return 'Importe libre'
    if (f.tipo === 'PESABLE') return f.precioKgCentavos !== null ? `${formatearPantalla(f.precioKgCentavos)}/kg` : 'Sin precio'
    return f.precioVentaCentavos !== null ? formatearPantalla(f.precioVentaCentavos) : 'Sin precio'
  }

  /** El precio que se dice en voz alta, con su rótulo. */
  const precio = $derived.by((): { rotulo: string; valor: string } | null => {
    if (ficha === null) return null
    if (ficha.tipo === 'PRECIO_LIBRE') return { rotulo: 'Precio', valor: 'Importe libre' }
    if (ficha.tipo === 'PESABLE') return precioKg === null ? null : { rotulo: oferta === null || ficha.precioKgCentavos === null ? 'Precio' : `Oferta, antes ${formatearPantalla(ficha.precioKgCentavos)}`, valor: `${formatearPantalla(precioKg)} el kilo` }
    if (ficha.precioVentaCentavos === null) return null
    if (pack !== null) return { rotulo: 'Precio del pack', valor: pack.replace(/^.*: /, '') }
    if (oferta?.precioVentaCentavos != null) return { rotulo: `Oferta, antes ${formatearPantalla(ficha.precioVentaCentavos)}`, valor: formatearPantalla(oferta.precioVentaCentavos) }
    return { rotulo: 'Precio', valor: formatearPantalla(ficha.precioVentaCentavos) }
  })
  const segundo = $derived.by((): { rotulo: string; valor: string } | null => {
    if (ficha === null) return null
    if (precioKg !== null && esFiambreria && ficha.tipo === 'PESABLE') return { rotulo: 'Cada 100 g', valor: formatearPantalla(precioCada100g(precioKg)) }
    if (pack !== null && ficha.precioVentaCentavos !== null) return { rotulo: pack.replace(/:.*$/, ''), valor: `Unidad: ${formatearPantalla(ficha.precioVentaCentavos)}` }
    return null
  })
</script>

<!-- svelte-ignore a11y_no_static_element_interactions -->
<div class="contents" onmousedown={retenerFoco} onpointerdown={retenerFoco}>
  <Ventana titulo="Consultar precio" idTitulo="titulo-consultor" {onCerrar} tamano="max-w-130" testid="modal-consultor">
    <label class="flex h-10 shrink-0 items-center gap-2 rounded-control border-2 border-azul px-2.5">
      <Icono nombre="codigo" class="text-tinta-suave" />
      <input
        id="campo-consultor"
        aria-label="Código o nombre"
        bind:this={campo}
        bind:value={codigo}
        class="sin-aro w-full min-w-0 border-0 bg-transparent p-0 text-panel font-semibold tabular-nums outline-none"
        type="text"
        autocomplete="off"
        spellcheck="false"
        placeholder="Código o nombre"
        data-foco-inicial
      />
    </label>

    <div class="flex min-h-0 flex-col gap-3" data-testid="ficha-consultor" aria-live="polite">
      {#if error}
        <p class="m-0 flex items-center gap-1.5 text-control font-semibold text-error"><Icono nombre="atencion" tamano={16} /><span role="alert">{error}</span></p>
        <p class="m-0 text-detalle text-tinta-suave">Probá con otro código o con el nombre.</p>
      {:else if ficha}
        <div class="flex items-center gap-2">
          {#if ficha.rubroNombre !== ''}<EtiquetaRubro rubro={ficha.rubroNombre} />{/if}
          <b class="min-w-0 text-panel">{ficha.nombre}</b>
        </div>
        <div class="flex gap-3">
          {#if precio !== null}
            <!-- El margen interior va en el hijo: en el propio hijo flexible cambia el reparto. -->
            <div class="min-w-0 flex-[1.3]">
              <div class="rounded-control bg-amarillo px-3 py-2 text-azul-oscuro">
                <div class="text-minimo font-bold">{precio.rotulo}</div>
                <div class="text-precio leading-[1.1] font-black tracking-[-0.03em] tabular-nums">{precio.valor}</div>
              </div>
            </div>
          {:else}
            <p class="m-0 flex flex-1 items-center gap-1.5 text-panel font-bold text-atencion">
              <Icono nombre="atencion" />{ficha.tipo === 'PESABLE' ? 'Sin precio por kilo' : 'Sin precio'}
            </p>
          {/if}
          {#if segundo !== null}
            <div class="min-w-0 flex-1 rounded-control border border-linea px-3 py-2">
              <div class="text-minimo font-bold text-tinta-suave">{segundo.rotulo}</div>
              <div class="text-cifra font-extrabold tabular-nums">{segundo.valor}</div>
            </div>
          {/if}
        </div>
        {#if extra}
          <dl class="m-0 rounded-control border border-linea text-control">
            {#each [['Stock', extra.stock === null ? 'No se controla' : `Quedan ${extra.stock}`], ['Oferta vigente', extra.oferta ?? 'No tiene'], ['Grupo de precio', extra.grupo ?? 'No tiene']] as [rotulo, valor] (rotulo)}
              <div class="flex min-h-8.5 items-center gap-2 border-b border-linea-renglon px-3 last:border-b-0">
                <dt class="flex-1">{rotulo}</dt>
                <dd class="m-0 text-right font-bold tabular-nums">{valor}</dd>
              </div>
            {/each}
          </dl>
        {:else if avisoExtra}
          <p class="m-0 flex items-center gap-1.5 text-detalle text-atencion" data-testid="consultor-extra-aviso"><Icono nombre="atencion" tamano={14} />{avisoExtra}</p>
        {/if}
        {#if errorSeAcabo}
          <p class="m-0 flex items-center gap-1.5 text-detalle text-error" role="alert" data-testid="se-acabo-error"><Icono nombre="atencion" tamano={14} />{errorSeAcabo}</p>
        {/if}
      {:else if lista.length > 0}
        <ul bind:this={listaEl} class="m-0 max-h-55 list-none overflow-y-auto rounded-control border border-linea p-0" aria-label="Productos encontrados" data-testid="consultor-lista">
          {#each lista as f, i (f.productoId)}
            {@const marcada = i === consultorNombre.marcada}
            {@const enOf = enOferta(f)}
            <li class="border-b border-linea-renglon last:border-b-0">
              <button
                type="button"
                tabindex="-1"
                data-testid="consultor-opcion"
                aria-current={marcada ? 'true' : undefined}
                class="flex h-11.5 w-full cursor-pointer items-center justify-between gap-3 border-0 px-3 text-left text-control {marcada
                  ? 'bg-azul-claro font-bold shadow-[inset_0.25rem_0_0_var(--color-azul)]'
                  : 'bg-transparent hover:bg-azul-muy-claro'}"
                onmousedown={(ev) => ev.preventDefault()}
                onclick={() => consultorNombre.elegir(i)}
              >
                <span class="min-w-0 flex-1 truncate">{f.nombre}</span>
                {#if enOf !== null}<span class="shrink-0 text-detalle font-normal text-tinta-suave tabular-nums"><b class="text-azul">Oferta</b> <s>{precioFila(f)}</s></span>{/if}
                <span class="shrink-0 font-bold tabular-nums">{precioFila(enOf ?? f)}</span>
              </button>
            </li>
          {/each}
        </ul>
        {#if consultorNombre.hayMas}
          <p class="m-0 text-detalle text-tinta-suave" data-testid="consultor-hay-mas">Hay más: escribí un poco más del nombre.</p>
        {:else if lista.length > 3}
          <p class="m-0 text-detalle text-tinta-suave" data-testid="consultor-hay-mas">{lista.length} productos: elegí con ↑ ↓ y Enter, o tocá uno.</p>
        {/if}
      {:else if cargando}
        <p class="m-0 py-3 text-control text-tinta-suave">Consultando…</p>
      {:else}
        <p class="m-0 py-3 text-control text-tinta-suave">Escaneá o escribí un producto. No se suma al ticket.</p>
      {/if}
    </div>
    {#snippet pie()}
      {#if !error && ficha && ficha.tipo !== 'PRECIO_LIBRE'}
        <SeAcabo productoId={ficha.productoId} nombre={ficha.nombre} anotado={faltantes.de(ficha.productoId)} tamano="normal" class="mr-auto" />
      {/if}
      <Boton sinFoco onclick={onCerrar}>Cerrar</Boton>
      <Boton variante="principal" sinFoco icono="mas" data-testid="consultor-agregar" disabled={!agregable} onclick={() => ficha && onAgregar(codigoFicha, ficha)}>Agregar al ticket</Boton>
    {/snippet}
  </Ventana>
</div>
