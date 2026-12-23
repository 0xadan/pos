<script lang="ts">
  // Un cartel en «Carteles de oferta» (T-DIS-18, propuesta 0061; antes el modal «Cartel», T-PC5-03, RF-16, ADR 0068):
  // «Dónde va» en cuatro botones, la galería de modelos, la vista previa, las copias e «Imprimir». Imprime en la Epson
  // (imagen de 1 bit por la cola) o guarda / abre el PDF de la Vidriera. Todo va por la API: se dibujan las `Partes` que
  // dice el backend y se manda la `version` que se usó. T-DIS-14 (ADR 0078): en la Epson la galería suma los modelos que
  // subió el Dueño; salen por la misma cola, como imagen, con `modelo_id`. Los modelos subidos los lee la pestaña.
  import { onMount, tick, untrack } from 'svelte'
  import { ErrorApi } from '../../lib/api'
  import { rellenoDeCartel, subidoDe } from '../../lib/cartelModelo'
  import type { ModoLista } from '../../lib/cartelesLista.svelte'
  import { modeloAPng } from '../../lib/etiquetaModeloRaster'
  import type { ModeloCartelConSvg } from '../../lib/modelosCartelApi'
  import VistaModeloCartel from './VistaModeloCartel.svelte'
  import VistaLista from './VistaLista.svelte'
  import Segmentado from '../marco/Segmentado.svelte'
  import ContadorCopias from './ContadorCopias.svelte'
  import GaleriaModelos from './GaleriaModelos.svelte'
  import PieCartel from './PieCartel.svelte'
  import TarjetaDondeVa from './TarjetaDondeVa.svelte'
  import VistaMolde from './VistaMolde.svelte'
  import type { ClienteCarteles, ImagenPdf, Partes } from '../../lib/cartelesApi'
  import { instalarLetrasPagina } from '../../lib/cartelesLetras'
  import { abrirVentanaPdf, descargarPdf, medidasDeSvg, mostrarPdf, svgAPng } from '../../lib/cartelesImprimir'
  import {
    cargaConError,
    clasificarErrorImprimir,
    elegirMedio,
    elegirModelo,
    elegirPorHoja,
    llevaCopias,
    orientacionDe,
    pieDeCartel,
    PIE_VACIO,
    puedeImprimir,
    rearmar,
    seleccionInicial,
    textoImprimirLote,
    type CargaCartel,
    type PieCartelEstado,
    type Seleccion,
  } from '../../lib/cartelesModal'
  import {
    esEpson,
    guardarUltimoModelo,
    MEDIOS,
    mediosDisponibles,
    opcionesDestacar,
    orientacionFija,
    porHojaPosibles,
    tamanoDestino,
    type Destacar,
    type Orientacion,
    type PorHoja,
  } from '../../lib/cartelesModelos'

  interface Props {
    api: ClienteCarteles
    ofertaId: number
    /** Modelos de cartel del Dueño, con su SVG. */
    subidos?: ModeloCartelConSvg[]
    /** Vuelve a leer los modelos subidos (uno se dio de baja). */
    recargarSubidos?: () => Promise<void>
    /** Después de imprimir (puede haber quedado un cartel en la cola). */
    alImprimir?: () => void
    /** Para pruebas y para quien ya tiene las `Partes`: arranca con esto en vez de pedirlas. */
    cargaInicial?: CargaCartel
    /** Modelo «Lista de todas» (un modelo más de la galería); sin esto no se ofrece. */
    lista?: ModoLista
  }
  let { api, ofertaId, subidos = [], recargarSubidos, alImprimir, cargaInicial, lista }: Props = $props()

  const idsSubidos = $derived(subidos.map((m) => m.id))

  // svelte-ignore state_referenced_locally
  let carga = $state<CargaCartel>(cargaInicial ?? { estado: 'cargando' })
  // svelte-ignore state_referenced_locally
  let sel = $state<Seleccion | null>(cargaInicial?.estado === 'listo' ? seleccionInicial(cargaInicial.partes) : null)
  let estadoPie = $state<PieCartelEstado>(PIE_VACIO)
  let apagado = $state(false)
  let ocupado = $state(false)
  let vista = $state<HTMLDivElement>()
  let medidas = $state<{ anchoMm: number; altoMm: number } | null>(null)

  const partes = $derived<Partes | null>(carga.estado === 'listo' ? carga.partes : null)
  const subido = $derived.by(() => {
    const n = subidoDe(sel?.modelo)
    return n === null ? null : (subidos.find((m) => m.id === n) ?? null)
  })
  const orientacion = $derived<Orientacion>(sel === null ? 'vertical' : orientacionDe(sel))
  const tamano = $derived.by(() => {
    if (sel === null || sel.modelo === null) return null
    // Un modelo subido mide 576 × su alto y sale derecho.
    if (subido !== null) return { ancho: 576, alto: subido.alto_px, girar: false, dibujoAncho: 576, dibujoAlto: subido.alto_px, recortar: false, error: null }
    if (esEpson(sel.medio)) return medidas === null ? null : tamanoDestino({ tipo: 'epson', anchoMm: medidas.anchoMm, altoMm: medidas.altoMm })
    return tamanoDestino({ tipo: 'a4', porHoja: sel.porHoja, orientacion })
  })
  const errorTamano = $derived(tamano?.error ?? null)
  const habilitado = $derived(puedeImprimir({ carga, apagado, ocupado, errorTamano }) && sel?.modelo != null)

  // El tamaño de la Epson sale del molde que se dibujó (el alto cambia con el contenido).
  $effect(() => {
    void [partes, sel?.medio, sel?.modelo]
    void tick().then(() => {
      const svg = vista?.querySelector('svg')
      medidas = svg ? medidasDeSvg(svg) : null
    })
  })

  async function cargar(): Promise<void> {
    carga = { estado: 'cargando' }
    try {
      const p = await api.partes(ofertaId)
      sel = seleccionInicial(p, undefined, idsSubidos)
      carga = { estado: 'listo', partes: p }
    } catch (e) {
      carga = cargaConError(e)
    }
  }

  // Si cambian los modelos subidos (uno nuevo o dado de baja), se rearma lo elegido.
  $effect(() => {
    const ids = idsSubidos
    untrack(() => {
      if (sel !== null && partes !== null) sel = rearmar(sel, partes, undefined, ids)
    })
  })

  onMount(() => {
    void instalarLetrasPagina().catch(() => undefined)
    if (cargaInicial === undefined) void cargar()
  })

  /** El cartel cambió: se piden las partes otra vez, se redibuja y se conserva lo elegido si sigue sirviendo. */
  async function rearmarPartes(): Promise<void> {
    const p = await api.partes(ofertaId)
    sel = sel === null ? seleccionInicial(p, undefined, idsSubidos) : rearmar(sel, p, undefined, idsSubidos)
    carga = { estado: 'listo', partes: p }
  }

  async function imprimir(modo: 'imprimir' | 'guardar'): Promise<void> {
    if (!habilitado || partes === null || sel === null || sel.modelo === null || tamano === null) return
    const conModelo = subido
    const svg = vista?.querySelector('svg')
    if (!svg && conModelo === null) return
    const { medio, modelo, copias, porHoja } = sel
    // En la Vidriera la ventana se abre ya, dentro del clic: después de un `await` el navegador la bloquea.
    const ventana = medio === 'vidriera' && modo === 'imprimir' ? abrirVentanaPdf() : null
    ocupado = true
    estadoPie = PIE_VACIO
    try {
      if (conModelo !== null) {
        const bytes = await modeloAPng(conModelo.svg, conModelo.alto_px, rellenoDeCartel(partes))
        const c = await api.imprimir(new Blob([new Uint8Array(bytes)], { type: 'image/png' }), { copias, ofertaId, version: partes.version, modeloId: conModelo.id })
        estadoPie = pieDeCartel(c)
        alImprimir?.()
        return
      }
      if (!svg) return
      const png = await svgAPng(svg, tamano)
      if (esEpson(medio)) {
        const c = await api.imprimir(png, { copias, ofertaId, version: partes.version })
        estadoPie = pieDeCartel(c)
        alImprimir?.()
      } else {
        const imagenes: ImagenPdf[] = Array.from({ length: porHoja }, () => ({ png, ofertaId, version: partes.version }))
        const pdf = await api.pdf(porHoja, imagenes)
        if (modo === 'guardar') descargarPdf(pdf)
        else mostrarPdf(ventana, pdf)
      }
      guardarUltimoModelo(medio, partes.tipo, modelo)
    } catch (e) {
      ventana?.close()
      // El modelo subido se eliminó (o ya no está): se avisa, se vuelve a leer la galería e «Imprimir» sigue prendido.
      if (conModelo !== null && e instanceof ErrorApi && (e.codigo === 'modelo_de_baja' || e.codigo === 'no_existe')) {
        estadoPie = { tipo: 'error', mensaje: e.message }
        await recargarSubidos?.()
        return
      }
      const r = clasificarErrorImprimir(e)
      estadoPie = { tipo: 'error', mensaje: r.mensaje }
      if (r.apagaImprimir) apagado = true
      if (r.rearmar) {
        try {
          await rearmarPartes()
        } catch (e2) {
          const r2 = clasificarErrorImprimir(e2)
          estadoPie = { tipo: 'error', mensaje: r2.mensaje }
          if (r2.apagaImprimir) apagado = true
        }
      }
    } finally {
      ocupado = false
    }
  }

  const CHIP_ELEGIDO = 'border-2 border-marca bg-marca-tinte text-marca'
  const CHIP_LIBRE = 'border border-borde bg-white text-tinta hover:bg-fondo'
  const CHIP_APAGADO = 'border-0 bg-superficie-2 text-tinta-3'
</script>

{#if carga.estado === 'error'}
  <div role="alert" data-testid="cartel-carga-error" class="flex h-[3.25em] shrink-0 items-center gap-[0.75em] rounded-[0.75em] border border-error-borde bg-error-fondo pl-[0.75em] pr-[0.25em] text-error-texto">
    <span aria-hidden="true" class="flex h-[1.75em] w-[1.75em] shrink-0 items-center justify-center rounded-full bg-error font-black text-white">✕</span>
    <span class="flex-1 text-[0.9375em]"><b>{carga.mensaje}</b></span>
    {#if carga.reintentar}
      <button
        type="button"
        data-testid="cartel-reintentar"
        class="h-[3.1429em] shrink-0 whitespace-nowrap rounded-[0.5em] border border-current bg-white px-[0.875em] text-[0.875em] font-bold"
        onclick={() => void cargar()}>Reintentar</button
      >
    {/if}
  </div>
{/if}
<span class="shrink-0 text-[0.8125em] font-bold uppercase tracking-[0.05em] text-tinta-2">Dónde va</span>
<TarjetaDondeVa
  elegido={sel?.medio ?? 'mostrador'}
  disponibles={partes === null ? (carga.estado === 'cargando' ? MEDIOS.map((m) => m.id) : []) : mediosDisponibles(partes)}
  deshabilitado={ocupado}
  sinElegir={lista?.activa === true}
  onElegir={(m) => {
    lista?.salir()
    if (partes !== null && sel !== null) sel = elegirMedio(sel, partes, m, undefined, idsSubidos)
  }}
/>
{#if lista?.activa !== true && partes !== null && sel !== null && sel.medio === 'vidriera' && sel.modelo !== null}
  {@const fija = orientacionFija(sel.modelo, sel.porHoja)}
  <div class="flex shrink-0 flex-wrap items-center gap-[0.75em]">
    <span class="text-[0.875em] text-tinta-2">Por hoja</span>
    <div class="w-[10em]">
      <Segmentado
        etiqueta="Por hoja"
        testid="cartel-por-hoja"
        compacto
        deshabilitado={ocupado}
        opciones={porHojaPosibles().map((n) => ({ id: String(n), nombre: String(n) }))}
        elegido={String(sel.porHoja)}
        onElegir={(id) => {
          if (partes !== null && sel !== null) sel = elegirPorHoja(sel, partes, Number(id) as PorHoja)
        }}
      />
    </div>
    <div class="flex gap-[0.5em]" role="radiogroup" aria-label="Orientación" data-testid="cartel-orientacion">
      {#each [{ id: 'vertical', nombre: 'Vertical' }, { id: 'horizontal', nombre: 'Horizontal' }] as o (o.id)}
        {@const actual = o.id === orientacion}
        <button
          type="button"
          role="radio"
          aria-checked={actual}
          disabled={ocupado || (fija !== null && !actual)}
          data-testid="cartel-orientacion-{o.id}"
          class="h-[2.9333em] whitespace-nowrap rounded-full px-[1.0667em] text-[0.9375em] font-semibold {actual ? CHIP_ELEGIDO : fija !== null ? CHIP_APAGADO : CHIP_LIBRE}"
          onclick={() => {
            if (sel !== null && fija === null) sel = { ...sel, orientacion: o.id as Orientacion }
          }}>{o.nombre}</button
        >
      {/each}
    </div>
  </div>
{/if}

<span class="shrink-0 text-[0.8125em] font-bold uppercase tracking-[0.05em] text-tinta-2">Modelo</span>
<div class="flex min-h-0 flex-1 gap-[0.75em]">
  {#if carga.estado !== 'cargando' && partes !== null && sel !== null}
      <GaleriaModelos
        {partes}
        medio={sel.medio}
        elegido={sel.modelo}
        deshabilitado={ocupado}
        {subidos}
        {lista}
        onElegir={(m) => {
          lista?.salir()
          if (partes !== null && sel !== null) sel = elegirModelo(sel, partes, m, idsSubidos)
        }}
      />
  {/if}
  {#if lista?.activa === true}
    <VistaLista modo={lista} />
  {:else}
  <div class="flex min-h-0 min-w-0 flex-1 flex-col items-center gap-[0.5em] rounded-[0.875em] bg-superficie-2 p-[0.75em]" data-testid="cartel-vista">
    {#if carga.estado === 'cargando'}
      <div data-testid="cartel-cargando" class="flex min-h-0 flex-1 items-center text-[1.25em] font-bold text-tinta">Cargando…</div>
    {:else if partes !== null && sel !== null && sel.modelo !== null}
      {#if subido !== null}
        <div class="min-h-0 w-[14em] max-w-full flex-1 overflow-auto" data-testid="cartel-molde">
          <VistaModeloCartel svg={subido.svg} alto={subido.alto_px} relleno={rellenoDeCartel(partes)} alt={`Cartel ${subido.nombre}`} testid="cartel-vista-subido" />
        </div>
      {:else}
        <div bind:this={vista} class="min-h-0 w-full flex-1 [&>svg]:mx-auto [&>svg]:h-full [&>svg]:w-auto [&>svg]:max-w-full [&>svg]:rounded-[0.5em]" data-testid="cartel-molde">
          <VistaMolde {partes} medio={sel.medio} modelo={sel.modelo} porHoja={sel.porHoja} orientacion={sel.orientacion} destacar={sel.destacar} />
        </div>
      {/if}
      {#if sel.medio === 'vidriera'}
        <div class="flex items-center gap-[0.5em]" data-testid="cartel-destacar">
          <span class="text-[0.875em] text-tinta-2">Destacar</span>
          {#each opcionesDestacar(partes) as o (o.id)}
            {@const actual = o.id === sel.destacar}
            <button
              type="button"
              aria-pressed={actual}
              disabled={ocupado}
              data-testid="cartel-destacar-{o.id}"
              class="h-[2.9333em] whitespace-nowrap rounded-full px-[1.0667em] text-[0.9375em] font-semibold {actual ? CHIP_ELEGIDO : CHIP_LIBRE}"
              onclick={() => {
                if (sel !== null) sel = { ...sel, destacar: o.id as Destacar }
              }}>{o.nombre}</button
            >
          {/each}
        </div>
      {/if}
    {/if}
  </div>
  {/if}
</div>
<!-- En su propia fila: PieCartel crece (flex-1) y suelto en la columna se quedaba con media pantalla. -->
<div class="flex shrink-0"><PieCartel pie={lista?.activa === true ? lista.pie : estadoPie} /></div>
{#if lista?.activa === true}
  <div class="flex shrink-0 items-center gap-[0.75em]">
    <button type="button" class="boton-primario h-[3.5em] min-w-0 flex-1 text-[1.125em]" data-testid="cartel-imprimir" disabled={!lista.puedeImprimir} onclick={() => void lista.imprimir()}>Imprimir la lista</button>
  </div>
{:else}
<div class="flex shrink-0 items-center gap-[0.75em]">
  {#if sel !== null && llevaCopias(sel.medio)}
    <ContadorCopias
      copias={sel.copias}
      deshabilitado={ocupado}
      onCambiar={(n) => {
        if (sel !== null) sel = { ...sel, copias: n }
      }}
    />
  {/if}
  {#if sel?.medio === 'vidriera' && carga.estado === 'listo'}
    <button type="button" class="boton-secundario boton-60" data-testid="cartel-guardar-pdf" disabled={!habilitado} onclick={() => void imprimir('guardar')}>Guardar PDF</button>
  {/if}
  <button type="button" class="boton-primario h-[3.5em] min-w-0 flex-1 text-[1.125em]" data-testid="cartel-imprimir" disabled={!habilitado} onclick={() => void imprimir('imprimir')}>{textoImprimirLote(1)}</button>
</div>
{/if}
