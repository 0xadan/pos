<script lang="ts">
  // Modal «Cartel» de una oferta (T-PC5-03, RF-16, ADR 0068; lienzos CartelMostrador, CartelGondola, CartelEstante,
  // CartelVidriera, CartelFiambre y los estados). Tres columnas: «Dónde va», «Modelo» y la vista previa. Imprime en la
  // Epson (imagen de 1 bit por la cola) o guarda / abre el PDF de la Vidriera. Todo va por la API: la pantalla dibuja
  // las `Partes` que dice el backend y manda la `version` que usó. Esc y Alt+V cierran (como ModalEtiquetas); no hay
  // campo de código: una lectura del lector con el modal abierto se ignora con sonido de error (RN-15, lo hace la pantalla de Ofertas).
  import { onMount, tick } from 'svelte'
  import { esTeclaVolver, teclaUsada, usarTecla } from '../../lib/volver'
  import MarcoModal from '../marco/MarcoModal.svelte'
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
    type CargaCartel,
    type PieCartelEstado,
    type Seleccion,
  } from '../../lib/cartelesModal'
  import {
    esEpson,
    guardarUltimoModelo,
    MEDIOS,
    mediosDisponibles,
    moldeDe,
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
    alCerrar: () => void
    /** Para pruebas y para quien ya tiene las `Partes`: arranca con esto en vez de pedirlas. */
    cargaInicial?: CargaCartel
  }
  let { api, ofertaId, alCerrar, cargaInicial }: Props = $props()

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
  const molde = $derived(sel !== null && sel.modelo !== null ? moldeDe(sel.medio, sel.modelo) : null)
  const orientacion = $derived<Orientacion>(sel === null ? 'vertical' : orientacionDe(sel))
  const tamano = $derived.by(() => {
    if (sel === null || sel.modelo === null) return null
    if (esEpson(sel.medio)) return medidas === null ? null : tamanoDestino({ tipo: 'epson', anchoMm: medidas.anchoMm, altoMm: medidas.altoMm })
    return tamanoDestino({ tipo: 'a4', porHoja: sel.porHoja, orientacion })
  })
  const errorTamano = $derived(tamano?.error ?? null)
  const habilitado = $derived(puedeImprimir({ carga, apagado, ocupado, errorTamano }) && sel?.modelo != null)
  const titulo = $derived(partes === null ? 'Cartel' : `Cartel · ${partes.titulo}`)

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
      sel = seleccionInicial(p)
      carga = { estado: 'listo', partes: p }
    } catch (e) {
      carga = cargaConError(e)
    }
  }

  onMount(() => {
    void instalarLetrasPagina().catch(() => undefined)
    if (cargaInicial === undefined) void cargar()
  })

  /** El cartel cambió: se piden las partes otra vez, se redibuja y se conserva lo elegido si sigue sirviendo. */
  async function rearmarPartes(): Promise<void> {
    const p = await api.partes(ofertaId)
    sel = sel === null ? seleccionInicial(p) : rearmar(sel, p)
    carga = { estado: 'listo', partes: p }
  }

  async function imprimir(modo: 'imprimir' | 'guardar'): Promise<void> {
    if (!habilitado || partes === null || sel === null || sel.modelo === null || tamano === null) return
    const svg = vista?.querySelector('svg')
    if (!svg) return
    const { medio, modelo, copias, porHoja } = sel
    // En la Vidriera la ventana se abre ya, dentro del clic: después de un `await` el navegador la bloquea.
    const ventana = medio === 'vidriera' && modo === 'imprimir' ? abrirVentanaPdf() : null
    ocupado = true
    estadoPie = PIE_VACIO
    try {
      const png = await svgAPng(svg, tamano)
      if (esEpson(medio)) {
        const c = await api.imprimir(png, { copias, ofertaId, version: partes.version })
        estadoPie = pieDeCartel(c)
      } else {
        const imagenes: ImagenPdf[] = Array.from({ length: porHoja }, () => ({ png, ofertaId, version: partes.version }))
        const pdf = await api.pdf(porHoja, imagenes)
        if (modo === 'guardar') descargarPdf(pdf)
        else mostrarPdf(ventana, pdf)
      }
      guardarUltimoModelo(medio, partes.tipo, modelo)
    } catch (e) {
      ventana?.close()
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

  function alTeclear(ev: KeyboardEvent): void {
    if (teclaUsada(ev) || ev.repeat) return
    if (esTeclaVolver(ev)) {
      usarTecla(ev)
      if (!ocupado) alCerrar()
    }
  }

  const CHIP_ELEGIDO = 'border-2 border-foco bg-seleccion text-info-texto'
  const CHIP_LIBRE = 'border border-borde bg-white text-tinta hover:bg-fondo'
  const CHIP_APAGADO = 'border-0 bg-superficie-2 text-tinta-3'

  // Ancho de la vista previa (px del lienzo ÷ 16).
  const ANCHO_VISTA: Record<string, string> = {
    vertical80: '[&>svg]:w-[14.125em]',
    horizontal80: '[&>svg]:w-[31.25em]',
    tira: '[&>svg]:w-[33.75em]',
    a4: '[&>svg]:w-[16.375em]',
    fiambre: '[&>svg]:w-[16.375em]',
  }
  const anchoVista = $derived(molde === null ? '' : molde === 'a4' && orientacion === 'horizontal' && sel?.porHoja === 1 ? '[&>svg]:w-[23.1875em]' : ANCHO_VISTA[molde])
</script>

<svelte:window onkeydown={alTeclear} />

<MarcoModal
  {titulo}
  idTitulo="titulo-cartel"
  onCerrar={alCerrar}
  ariaCerrar="Cerrar"
  cerrarDeshabilitado={ocupado}
  tamano="h-[43.75em] max-w-[77.5em]"
  claseCuerpo="flex min-h-0 flex-col gap-[0.875em] px-[1.5em] py-[1.25em]"
  alinearPie="libre"
  testid="modal-cartel"
>
  {#if carga.estado === 'error'}
    <div role="alert" data-testid="cartel-carga-error" class="flex h-[3.25em] shrink-0 items-center gap-[0.75em] rounded-[0.75em] border border-error-borde bg-error-fondo pl-[0.75em] pr-[0.25em] text-error-texto">
      <span aria-hidden="true" class="flex h-[1.75em] w-[1.75em] shrink-0 items-center justify-center rounded-full bg-error font-black text-white">✕</span>
      <span class="flex-1 text-[0.9375em]"><b>{carga.mensaje}</b></span>
      {#if carga.reintentar}
        <button
          type="button"
          tabindex="-1"
          data-testid="cartel-reintentar"
          class="h-[3.1429em] shrink-0 whitespace-nowrap rounded-[0.5em] border border-current bg-white px-[0.875em] text-[0.875em] font-bold"
          onmousedown={(ev) => ev.preventDefault()}
          onclick={() => void cargar()}>Reintentar</button
        >
      {/if}
    </div>
  {:else}
    <div class="flex min-h-0 flex-1 gap-[1.25em]">
      <div class="flex w-[14.375em] shrink-0 flex-col gap-[0.5em]">
        <span class="text-[0.8125em] font-bold uppercase tracking-[0.05em] text-tinta-2">Dónde va</span>
        <TarjetaDondeVa
          elegido={sel?.medio ?? 'mostrador'}
          disponibles={partes === null ? (carga.estado === 'cargando' ? MEDIOS.map((m) => m.id) : []) : mediosDisponibles(partes)}
          deshabilitado={ocupado}
          onElegir={(m) => {
            if (partes !== null && sel !== null) sel = elegirMedio(sel, partes, m)
          }}
        />
        {#if partes !== null && sel !== null && sel.medio === 'vidriera' && sel.modelo !== null}
          <span class="mt-[0.375em] text-[0.8125em] font-bold uppercase tracking-[0.05em] text-tinta-2">Por hoja</span>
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
          {@const fija = orientacionFija(sel.modelo, sel.porHoja)}
          <div class="flex gap-[0.5em]" role="radiogroup" aria-label="Orientación" data-testid="cartel-orientacion">
            {#each [{ id: 'vertical', nombre: 'Vertical' }, { id: 'horizontal', nombre: 'Horizontal' }] as o (o.id)}
              {@const actual = o.id === orientacion}
              <button
                type="button"
                role="radio"
                tabindex="-1"
                aria-checked={actual}
                disabled={ocupado || (fija !== null && !actual)}
                data-testid="cartel-orientacion-{o.id}"
                class="h-[2.9333em] whitespace-nowrap rounded-full px-[1.0667em] text-[0.9375em] font-semibold {actual ? CHIP_ELEGIDO : fija !== null ? CHIP_APAGADO : CHIP_LIBRE}"
                onmousedown={(ev) => ev.preventDefault()}
                onclick={() => {
                  if (sel !== null && fija === null) sel = { ...sel, orientacion: o.id as Orientacion }
                }}>{o.nombre}</button
              >
            {/each}
          </div>
        {/if}
      </div>

      {#if carga.estado !== 'cargando'}
      <div class="flex w-[21.25em] shrink-0 flex-col gap-[0.5em]">
        <span class="text-[0.8125em] font-bold uppercase tracking-[0.05em] text-tinta-2">Modelo</span>
        {#if partes !== null && sel !== null}
          <GaleriaModelos
            {partes}
            medio={sel.medio}
            elegido={sel.modelo}
            deshabilitado={ocupado}
            onElegir={(m) => {
              if (partes !== null && sel !== null) sel = elegirModelo(sel, partes, m)
            }}
          />
        {/if}
      </div>
      {/if}

      <div class="flex min-w-0 flex-1 flex-col items-center justify-center gap-[0.875em] rounded-[0.875em] bg-superficie-2" data-testid="cartel-vista">
        {#if carga.estado === 'cargando'}
          <span aria-hidden="true" class="flex h-[2.2857em] w-[2.2857em] items-center justify-center rounded-full bg-info-fondo text-[1.75em] font-extrabold text-foco">…</span>
          <div data-testid="cartel-cargando" class="text-[1.5em] font-bold text-tinta">Cargando…</div>
        {:else if partes !== null && sel !== null && sel.modelo !== null}
          <div bind:this={vista} class="{anchoVista} [&>svg]:h-auto [&>svg]:max-w-full" data-testid="cartel-molde">
            <VistaMolde {partes} medio={sel.medio} modelo={sel.modelo} porHoja={sel.porHoja} orientacion={sel.orientacion} destacar={sel.destacar} />
          </div>
          {#if sel.medio === 'vidriera'}
            <div class="flex items-center gap-[0.5em]" data-testid="cartel-destacar">
              <span class="text-[0.875em] text-tinta-2">Destacar</span>
              {#each opcionesDestacar(partes) as o (o.id)}
                {@const actual = o.id === sel.destacar}
                <button
                  type="button"
                  tabindex="-1"
                  aria-pressed={actual}
                  disabled={ocupado}
                  data-testid="cartel-destacar-{o.id}"
                  class="h-[2.9333em] whitespace-nowrap rounded-full px-[1.0667em] text-[0.9375em] font-semibold {actual ? CHIP_ELEGIDO : CHIP_LIBRE}"
                  onmousedown={(ev) => ev.preventDefault()}
                  onclick={() => {
                    if (sel !== null) sel = { ...sel, destacar: o.id as Destacar }
                  }}>{o.nombre}</button
                >
              {/each}
            </div>
          {/if}
          {#if llevaCopias(sel.medio)}
            <ContadorCopias
              copias={sel.copias}
              deshabilitado={ocupado}
              onCambiar={(n) => {
                if (sel !== null) sel = { ...sel, copias: n }
              }}
            />
          {/if}
        {/if}
      </div>
    </div>
  {/if}
  {#snippet pie()}
    <PieCartel pie={estadoPie} />
    {#if sel?.medio === 'vidriera' && carga.estado === 'listo'}
      <button type="button" class="boton-secundario boton-60" data-testid="cartel-guardar-pdf" disabled={!habilitado} onclick={() => void imprimir('guardar')}>Guardar PDF</button>
    {/if}
    <button type="button" class="boton-primario boton-crema" data-testid="cartel-imprimir" disabled={!habilitado} onclick={() => void imprimir('imprimir')}>Imprimir</button>
  {/snippet}
</MarcoModal>
