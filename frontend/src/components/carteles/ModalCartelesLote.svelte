<script lang="ts">
  // «Imprimir carteles» de varias ofertas a la vez (T-PC5-03, RF-16; lienzo CartelLote, decisiones 6 y 10 del plan).
  // Un solo «Dónde va» y «Copias» para todas; cada oferta sale con el último modelo que se usó para su tipo. En 80 mm
  // se saltea la venta cruzada y el botón dice cuántos salen. Va de a una; una «! En cola» sigue con la próxima y un
  // error corta y queda en el pie. En la Vidriera sale un solo PDF, uno por hoja.
  import { onMount, tick } from 'svelte'
  import { esTeclaVolver, teclaUsada, usarTecla } from '../../lib/volver'
  import MarcoModal from '../marco/MarcoModal.svelte'
  import ContadorCopias from './ContadorCopias.svelte'
  import PieCartel from './PieCartel.svelte'
  import TarjetaDondeVa from './TarjetaDondeVa.svelte'
  import VistaMolde from './VistaMolde.svelte'
  import type { ClienteCarteles, ImagenPdf, LoteCarteles, Partes } from '../../lib/cartelesApi'
  import { instalarLetrasPagina } from '../../lib/cartelesLetras'
  import { abrirVentanaPdf, descargarPdf, medidasDeSvg, mostrarPdf, svgAPng } from '../../lib/cartelesImprimir'
  import { cargaConError, cartelesDelLote, clasificarErrorImprimir, MENSAJE_EN_COLA, mensajeLoteParcial, PIE_VACIO, textoImprimirLote, textoTituloLote, type PieCartelEstado } from '../../lib/cartelesModal'
  import { esEpson, guardarUltimoModelo, MEDIOS, mediosDisponibles, modeloInicial, nombreModelo, tamanoDestino, type Medio } from '../../lib/cartelesModelos'

  interface Props {
    api: ClienteCarteles
    ids: number[]
    alCerrar: () => void
  }
  let { api, ids, alCerrar }: Props = $props()

  type Carga = { estado: 'cargando' } | { estado: 'listo'; lote: LoteCarteles } | { estado: 'error'; mensaje: string; reintentar: boolean }
  let carga = $state<Carga>({ estado: 'cargando' })
  let medio = $state<Medio>('mostrador')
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
  const modelos = $derived(salen.map((p) => ({ partes: p, modelo: modeloInicial(p, medio) ?? '' })))
  const medios = $derived(MEDIOS.map((m) => m.id).filter((m) => carteles.some((p) => mediosDisponibles(p).includes(m))))

  async function cargar(): Promise<void> {
    carga = { estado: 'cargando' }
    try {
      const lote = await api.lote(ids)
      // Mostrador si alguna lo admite; si todas son de Vidriera, Vidriera.
      const algunaEpson = lote.carteles.some((p) => mediosDisponibles(p).includes('mostrador'))
      medio = algunaEpson ? 'mostrador' : 'vidriera'
      carga = { estado: 'listo', lote }
    } catch (e) {
      const c = cargaConError(e)
      carga = c.estado === 'error' ? c : { estado: 'error', mensaje: 'Algo falló. Probá de nuevo.', reintentar: true }
    }
  }

  onMount(() => {
    void instalarLetrasPagina().catch(() => undefined)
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
    } finally {
      actual = null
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
</script>

<svelte:window onkeydown={alTeclear} />

<MarcoModal
  titulo={carga.estado === 'listo' ? textoTituloLote(carteles.length) : 'Carteles'}
  idTitulo="titulo-cartel-lote"
  onCerrar={alCerrar}
  ariaCerrar="Cerrar"
  cerrarDeshabilitado={ocupado}
  tamano="h-[43.75em] max-w-[77.5em]"
  claseCuerpo="flex min-h-0 flex-col gap-[0.875em] px-[1.5em] py-[1.25em]"
  alinearPie="libre"
  testid="modal-carteles-lote"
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
        <TarjetaDondeVa elegido={medio} disponibles={medios} deshabilitado={ocupado || carga.estado !== 'listo'} onElegir={(m) => (medio = m)} />
      </div>
      <div class="flex min-w-0 flex-1 flex-col gap-[0.875em]">
        <div class="flex min-h-0 flex-1 flex-col overflow-y-auto rounded-[0.75em] border border-borde" data-testid="cartel-lote-lista">
          {#if carga.estado === 'cargando'}
            <span data-testid="cartel-cargando" class="m-auto text-[1.0625em] font-semibold text-tinta-2">Cargando…</span>
          {:else}
            {#each modelos as m (m.partes.oferta_id)}
              <div class="flex h-[6.5em] shrink-0 items-center gap-[1em] border-b border-superficie-2 px-[1em]" data-testid="cartel-lote-fila-{m.partes.oferta_id}">
                <span class="pointer-events-none block shrink-0 [&>svg]:h-auto [&>svg]:w-[3.5em]">
                  <VistaMolde partes={m.partes} {medio} modelo={m.modelo} />
                </span>
                <span class="min-w-0 flex-1 truncate text-[1.0625em] font-semibold">{m.partes.titulo}</span>
                <span class="shrink-0 text-[0.9375em] text-tinta-2">{nombreModelo(m.modelo, m.partes.tipo)}</span>
              </div>
            {/each}
            {#if cuenta.salteadas > 0}
              <p data-testid="cartel-lote-salteadas" class="px-[1em] py-[0.75em] text-[0.875em] text-tinta-2">
                {cuenta.salteadas === 1 ? 'Una oferta no sale en este tipo de cartel.' : `${cuenta.salteadas} ofertas no salen en este tipo de cartel.`}
              </p>
            {/if}
          {/if}
        </div>
        {#if esEpson(medio)}
          <div class="flex shrink-0 justify-end">
            <ContadorCopias {copias} deshabilitado={ocupado} onCambiar={(n) => (copias = n)} />
          </div>
        {/if}
      </div>
    </div>
  {/if}
  <div bind:this={oculto} aria-hidden="true" class="pointer-events-none fixed -left-[9999px] top-0 [&>svg]:h-auto [&>svg]:w-[20em]">
    {#if actual !== null}
      <VistaMolde partes={actual.partes} {medio} modelo={actual.modelo} />
    {/if}
  </div>
  {#snippet pie()}
    <PieCartel pie={estadoPie} />
    {#if medio === 'vidriera' && carga.estado === 'listo'}
      <button type="button" class="boton-secundario boton-60" data-testid="cartel-guardar-pdf" disabled={!habilitado} onclick={() => void imprimir('guardar')}>Guardar PDF</button>
    {/if}
    <button type="button" class="boton-primario boton-crema" data-testid="cartel-imprimir" disabled={!habilitado} onclick={() => void imprimir('imprimir')}>{textoImprimirLote(salen.length)}</button>
  {/snippet}
</MarcoModal>
