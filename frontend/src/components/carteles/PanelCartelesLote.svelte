<script lang="ts">
  // Varios carteles a la vez en «Carteles de oferta» (T-DIS-18, propuesta 0061; antes «Imprimir carteles», T-PC5-03,
  // RF-16, decisiones 6 y 10 del plan). Un solo «Dónde va», modelo y «Copias» para todas; el modelo que se elige vale
  // para las ofertas a las que les sirve, y a las demás les toca el último que se usó para su tipo. En 80 mm se saltea
  // la venta cruzada y el botón dice cuántos salen. Va de a una; una «! En cola» sigue con la próxima y un error corta y
  // queda en el pie. En la Vidriera sale un solo PDF, uno por hoja.
  import { onMount, tick } from 'svelte'
  import ContadorCopias from './ContadorCopias.svelte'
  import GaleriaModelos from './GaleriaModelos.svelte'
  import PieCartel from './PieCartel.svelte'
  import TarjetaDondeVa from './TarjetaDondeVa.svelte'
  import VistaModeloCartel from './VistaModeloCartel.svelte'
  import VistaMolde from './VistaMolde.svelte'
  import type { ClienteCarteles, ImagenPdf, LoteCarteles, Partes } from '../../lib/cartelesApi'
  import { instalarLetrasPagina } from '../../lib/cartelesLetras'
  import { abrirVentanaPdf, descargarPdf, medidasDeSvg, mostrarPdf, svgAPng } from '../../lib/cartelesImprimir'
  import { cargaConError, cartelesDelLote, clasificarErrorImprimir, MENSAJE_EN_COLA, mensajeLoteParcial, PIE_VACIO, textoImprimirLote, type PieCartelEstado } from '../../lib/cartelesModal'
  import { esEpson, galeria, guardarUltimoModelo, MEDIOS, mediosDisponibles, modeloInicial, tamanoDestino, type Medio } from '../../lib/cartelesModelos'
  import { rellenoDeCartel, subidoDe } from '../../lib/cartelModelo'
  import { modeloAPng } from '../../lib/etiquetaModeloRaster'
  import type { ModeloCartelConSvg } from '../../lib/modelosCartelApi'

  interface Props {
    api: ClienteCarteles
    ids: number[]
    subidos?: ModeloCartelConSvg[]
    alImprimir?: () => void
  }
  let { api, ids, subidos = [], alImprimir }: Props = $props()

  type Carga = { estado: 'cargando' } | { estado: 'listo'; lote: LoteCarteles } | { estado: 'error'; mensaje: string; reintentar: boolean }
  let carga = $state<Carga>({ estado: 'cargando' })
  let medio = $state<Medio>('mostrador')
  let elegido = $state<string | null>(null)
  let copias = $state(1)
  let estadoPie = $state<PieCartelEstado>(PIE_VACIO)
  let ocupado = $state(false)
  let apagado = $state(false)
  let oculto = $state<HTMLDivElement>()
  let actual = $state<{ partes: Partes; modelo: string } | null>(null)

  const carteles = $derived(carga.estado === 'listo' ? carga.lote.carteles : [])
  const cuenta = $derived(cartelesDelLote(carteles, medio))
  const salen = $derived(cuenta.salen)
  const habilitado = $derived(carga.estado === 'listo' && salen.length > 0 && !ocupado && !apagado)
  const subido = $derived.by(() => {
    const n = subidoDe(elegido)
    return n === null || !esEpson(medio) ? null : (subidos.find((m) => m.id === n) ?? null)
  })
  /** El modelo de cada oferta: el elegido si le sirve; si no, el último que se usó para su tipo. */
  function modeloPara(p: Partes): string {
    if (elegido !== null && subido === null && galeria(p, medio).some((g) => g.id === elegido)) return elegido
    return modeloInicial(p, medio) ?? ''
  }
  const modelos = $derived(salen.map((p) => ({ partes: p, modelo: modeloPara(p) })))
  const medios = $derived(MEDIOS.map((m) => m.id).filter((m) => carteles.some((p) => mediosDisponibles(p).includes(m))))
  const primero = $derived(modelos[0])
  const elegidoVista = $derived(subido !== null ? elegido : (primero?.modelo ?? null))

  async function cargar(): Promise<void> {
    carga = { estado: 'cargando' }
    try {
      const lote = await api.lote(ids)
      // Mostrador si alguna lo admite; si todas son de Vidriera, Vidriera.
      const algunaEpson = lote.carteles.some((p) => mediosDisponibles(p).includes('mostrador'))
      medio = algunaEpson ? 'mostrador' : 'vidriera'
      elegido = null
      carga = { estado: 'listo', lote }
    } catch (e) {
      const c = cargaConError(e)
      carga = c.estado === 'error' ? c : { estado: 'error', mensaje: 'Algo falló. Probá de nuevo.', reintentar: true }
    }
  }

  onMount(() => {
    void instalarLetrasPagina().catch(() => undefined)
  })

  // Al cambiar las ofertas elegidas se vuelve a pedir el lote.
  let claveIds = ''
  $effect(() => {
    const k = ids.join(',')
    if (k === claveIds) return
    claveIds = k
    void cargar()
  })

  /** Pone este cartel fuera de pantalla y lo pasa a imagen. */
  async function imagenDe(p: Partes, modelo: string): Promise<{ png: Blob; error: string | null }> {
    actual = { partes: p, modelo }
    await tick()
    const svg = oculto?.querySelector('svg')
    if (!svg) throw new Error('No se dibujó el cartel.')
    const t = esEpson(medio) ? tamanoDestino({ tipo: 'epson', ...medidasDeSvg(svg) }) : tamanoDestino({ tipo: 'a4', porHoja: 1, orientacion: 'vertical' })
    if (t.error !== null) return { png: new Blob(), error: t.error }
    return { png: await svgAPng(svg, t), error: null }
  }

  async function imprimir(modo: 'imprimir' | 'guardar'): Promise<void> {
    if (!habilitado) return
    const ventana = medio === 'vidriera' && modo === 'imprimir' ? abrirVentanaPdf() : null
    ocupado = true
    estadoPie = PIE_VACIO
    let enCola = 0
    let salieron = 0
    try {
      if (esEpson(medio)) {
        for (const { partes, modelo } of modelos) {
          if (subido !== null) {
            const bytes = await modeloAPng(subido.svg, subido.alto_px, rellenoDeCartel(partes))
            const c = await api.imprimir(new Blob([new Uint8Array(bytes)], { type: 'image/png' }), { copias, ofertaId: partes.oferta_id, version: partes.version, modeloId: subido.id })
            salieron++
            if (c.estado !== 'IMPRESA') enCola++
            continue
          }
          const { png, error } = await imagenDe(partes, modelo)
          if (error !== null) {
            estadoPie = { tipo: 'error', mensaje: mensajeLoteParcial(salieron, modelos.length, error) }
            return
          }
          const c = await api.imprimir(png, { copias, ofertaId: partes.oferta_id, version: partes.version })
          salieron++
          if (c.estado !== 'IMPRESA') enCola++
          guardarUltimoModelo(medio, partes.tipo, modelo)
        }
        estadoPie = enCola === 0 ? { tipo: 'impreso' } : { tipo: 'en_cola', mensaje: MENSAJE_EN_COLA }
        alImprimir?.()
      } else {
        const imagenes: ImagenPdf[] = []
        for (const { partes, modelo } of modelos) {
          const { png } = await imagenDe(partes, modelo)
          imagenes.push({ png, ofertaId: partes.oferta_id, version: partes.version })
        }
        const pdf = await api.pdf(1, imagenes)
        if (modo === 'guardar') descargarPdf(pdf)
        else mostrarPdf(ventana, pdf)
        for (const { partes, modelo } of modelos) guardarUltimoModelo(medio, partes.tipo, modelo)
      }
    } catch (e) {
      ventana?.close()
      const r = clasificarErrorImprimir(e)
      estadoPie = { tipo: 'error', mensaje: mensajeLoteParcial(salieron, modelos.length, r.mensaje) }
      if (r.apagaImprimir) apagado = true
      if (salieron > 0) alImprimir?.()
    } finally {
      actual = null
      ocupado = false
    }
  }
</script>

{#if carga.estado === 'error'}
  <div role="alert" data-testid="cartel-carga-error" class="flex h-[3.25em] shrink-0 items-center gap-[0.75em] rounded-[0.75em] border border-error-borde bg-error-fondo pl-[0.75em] pr-[0.25em] text-error-texto">
    <span aria-hidden="true" class="flex h-[1.75em] w-[1.75em] shrink-0 items-center justify-center rounded-full bg-error font-black text-white">✕</span>
    <span class="flex-1 text-[0.9375em]"><b>{carga.mensaje}</b></span>
    {#if carga.reintentar}
      <button type="button" data-testid="cartel-reintentar" class="h-[3.1429em] shrink-0 whitespace-nowrap rounded-[0.5em] border border-current bg-white px-[0.875em] text-[0.875em] font-bold" onclick={() => void cargar()}>Reintentar</button>
    {/if}
  </div>
{/if}
<span class="shrink-0 text-[0.8125em] font-bold uppercase tracking-[0.05em] text-tinta-2">Dónde va</span>
<TarjetaDondeVa
  elegido={medio}
  disponibles={carga.estado === 'listo' ? medios : carga.estado === 'cargando' ? MEDIOS.map((m) => m.id) : []}
  deshabilitado={ocupado || carga.estado !== 'listo'}
  onElegir={(m) => {
    medio = m
    elegido = null
  }}
/>
<span class="shrink-0 text-[0.8125em] font-bold uppercase tracking-[0.05em] text-tinta-2">Modelo</span>
<div class="flex min-h-0 flex-1 gap-[0.75em]" data-testid="cartel-lote-lista">
  {#if primero !== undefined}
    <div class="flex w-[13.5em] shrink-0 flex-col">
      <GaleriaModelos partes={primero.partes} {medio} elegido={elegidoVista} deshabilitado={ocupado} {subidos} onElegir={(m) => (elegido = m)} />
    </div>
  {/if}
  <div class="flex min-h-0 min-w-0 flex-1 flex-col items-center justify-center gap-[0.75em] overflow-auto rounded-[0.875em] bg-superficie-2 p-[0.75em]" data-testid="cartel-vista">
    {#if carga.estado === 'cargando'}
      <span data-testid="cartel-cargando" class="text-[1.25em] font-bold text-tinta">Cargando…</span>
    {:else if primero !== undefined}
      <span class="pointer-events-none block [&>svg]:h-auto [&>svg]:w-[12em] [&>svg]:max-w-full" data-testid="cartel-lote-fila-{primero.partes.oferta_id}">
        {#if subido !== null}
          <VistaModeloCartel svg={subido.svg} alto={subido.alto_px} relleno={rellenoDeCartel(primero.partes)} alt={`Cartel ${subido.nombre}`} testid="cartel-vista-subido" />
        {:else}
          <VistaMolde partes={primero.partes} {medio} modelo={primero.modelo} />
        {/if}
      </span>
      <span class="num text-[0.9375em] text-tinta-2" data-testid="cartel-n-de">1 de {salen.length}</span>
    {/if}
    {#if carga.estado === 'listo' && cuenta.salteadas > 0}
      <p data-testid="cartel-lote-salteadas" class="text-[0.875em] text-tinta-2">
        {cuenta.salteadas === 1 ? 'Una oferta no sale en este tipo de cartel.' : `${cuenta.salteadas} ofertas no salen en este tipo de cartel.`}
      </p>
    {/if}
  </div>
</div>
<div bind:this={oculto} aria-hidden="true" class="pointer-events-none fixed -left-[9999px] top-0 [&>svg]:h-auto [&>svg]:w-[20em]">
  {#if actual !== null}
    <VistaMolde partes={actual.partes} {medio} modelo={actual.modelo} />
  {/if}
</div>
<PieCartel pie={estadoPie} />
<div class="flex shrink-0 items-center gap-[0.75em]">
  {#if esEpson(medio)}
    <ContadorCopias {copias} deshabilitado={ocupado} onCambiar={(n) => (copias = n)} />
  {/if}
  <span class="flex-1"></span>
  {#if medio === 'vidriera' && carga.estado === 'listo'}
    <button type="button" class="boton-secundario boton-60" data-testid="cartel-guardar-pdf" disabled={!habilitado} onclick={() => void imprimir('guardar')}>Guardar PDF</button>
  {/if}
  <button type="button" class="boton-primario h-[3.5em] min-w-[14em] text-[1.125em]" data-testid="cartel-imprimir" disabled={!habilitado} onclick={() => void imprimir('imprimir')}>{textoImprimirLote(salen.length)}</button>
</div>
