<script lang="ts">
  // «Probar» un modelo de etiqueta guardado (RF-15, T-PC6-21 tanda 4; bocetos EtiquetaModeloProbar, …ElegirProducto,
  // …NoApto, …Pesable, …Predeterminado, EtiquetaModeloPrueba…): elegir el producto, ver «Qué trae» y cómo sale,
  // «Usar siempre este modelo» e imprimir una de prueba. La clásica no se prueba con imagen: se imprime desde la cola.
  import { onMount } from 'svelte'
  import { ErrorApi, MENSAJE_GENERICO, MENSAJE_SIN_CONEXION } from '../../lib/api'
  import { etiquetaAPng } from '../../lib/etiquetaModeloRaster'
  import { lineaProducto, partirMensaje, productoInicial, queTrae } from '../../lib/etiquetaModeloMuestra'
  import { pngABase64, soloPesables, type ClienteModelosEtiqueta, type DatosEtiqueta, type ModeloConSvg, type ModeloEtiqueta } from '../../lib/modelosEtiquetaApi'
  import type { ClienteProductos, Producto } from '../../lib/productosApi'
  import MarcoModal from '../marco/MarcoModal.svelte'
  import ElegirProductoModelo from './ElegirProductoModelo.svelte'
  import VistaEtiquetaModelo from './VistaEtiquetaModelo.svelte'

  interface Props {
    modelo: ModeloEtiqueta
    modelosApi: ClienteModelosEtiqueta
    productosApi: ClienteProductos
    onVolver: () => void
    /** Quedó como el predeterminado (el que llama recarga la lista y avisa). */
    onPredeterminado: (m: ModeloEtiqueta) => void
  }
  let { modelo, modelosApi, productosApi, onVolver, onPredeterminado }: Props = $props()

  let conSvg = $state<ModeloConSvg | null>(null)
  let producto = $state<Producto | null>(null)
  let datos = $state<DatosEtiqueta | null>(null)
  let eligiendo = $state(false)
  let cargando = $state(true)
  let sinProductos = $state(false)
  let aviso = $state<{ tono: 'error' | 'ok'; titulo: string; resto: string; reintentar?: boolean } | null>(null)
  let trabajando = $state(false)
  let predeterminado = $derived(modelo.predeterminado)
  let botonVolver = $state<HTMLButtonElement>()

  const noApto = $derived(datos !== null && datos.pesable && !modelo.clasica && !modelo.para_pesables)
  const soloKilo = $derived(datos !== null && !datos.pesable && soloPesables(modelo))
  const puedeProbar = $derived(!modelo.clasica && datos !== null && !noApto && !soloKilo && !trabajando && conSvg?.svg != null)

  function mensaje(e: unknown): string {
    if (e instanceof ErrorApi) return e.codigo === 'sin_conexion' ? MENSAJE_SIN_CONEXION : e.message
    return MENSAJE_GENERICO
  }

  async function cargarDatos(p: Producto): Promise<void> {
    try {
      datos = await modelosApi.datosProducto(p.id)
      producto = p
      if (aviso?.tono === 'error') aviso = null
    } catch (e) {
      aviso = { tono: 'error', ...partirMensaje(mensaje(e)) }
    }
  }

  async function arrancar(): Promise<void> {
    cargando = true
    try {
      conSvg = await modelosApi.ver(modelo.id)
      const lista = await productosApi.listar(soloPesables(modelo) ? { tipo: 'PESABLE' } : {})
      const p = productoInicial(lista, !modelo.clasica && !modelo.para_pesables)
      if (p === undefined) sinProductos = true
      else await cargarDatos(p)
    } catch (e) {
      aviso = { tono: 'error', ...partirMensaje(mensaje(e)) }
    } finally {
      cargando = false
    }
  }

  async function elegir(p: Producto): Promise<void> {
    eligiendo = false
    aviso = null
    await cargarDatos(p)
  }

  async function usarSiempre(): Promise<void> {
    if (trabajando || predeterminado) return
    trabajando = true
    try {
      const m = await modelosApi.predeterminado(modelo.id)
      predeterminado = true
      onPredeterminado(m)
    } catch (e) {
      aviso = { tono: 'error', ...partirMensaje(mensaje(e)) }
    } finally {
      trabajando = false
    }
  }

  export async function imprimirPrueba(): Promise<void> {
    const d = datos
    const s = conSvg?.svg
    const alto = conSvg?.alto_px
    if (eligiendo || !puedeProbar || d === null || s == null || alto == null) return
    trabajando = true
    aviso = null
    try {
      const png = pngABase64(await etiquetaAPng(s, alto, d))
      const r = await modelosApi.probar(modelo.id, { producto_id: d.producto_id, version: d.version, png })
      if (r.impresa) aviso = { tono: 'ok', titulo: 'Salió la etiqueta de prueba.', resto: '' }
      else aviso = { tono: 'error', ...partirMensaje(r.mensaje ?? 'La impresora no responde. La prueba no se imprimió.'), reintentar: true }
    } catch (e) {
      if (e instanceof ErrorApi && e.codigo === 'etiqueta_desactualizada' && producto !== null) await cargarDatos(producto)
      aviso = { tono: 'error', ...partirMensaje(mensaje(e)) }
    } finally {
      trabajando = false
    }
  }

  onMount(() => {
    botonVolver?.focus()
    void arrancar()
  })
</script>

<MarcoModal
  titulo={modelo.clasica ? modelo.nombre : `Probar «${modelo.nombre}»`}
  idTitulo="titulo-probar-modelo"
  capa="encima"
  onCerrar={onVolver}
  ariaCerrar="Cerrar"
  testidCerrar="probar-modelo-cerrar"
  tamano="h-[37.5em] max-w-[68.75em]"
  testid="modal-probar-modelo"
  claseCuerpo="flex flex-col gap-[0.875em] overflow-y-auto px-[1.5em] py-[1.25em]"
>
  {#if aviso}
    <div
      class="flex min-h-[3.25em] flex-none items-center gap-[0.75em] rounded-[0.75em] border py-[0.25em] pr-[0.5em] pl-[0.75em] {aviso.tono === 'ok'
        ? 'border-exito-borde bg-exito-fondo text-exito-texto'
        : 'border-aviso-borde bg-aviso-fondo text-aviso-texto'}"
      role={aviso.tono === 'ok' ? 'status' : 'alert'}
      data-testid="aviso-probar-modelo"
    >
      <span class="flex h-[1.75em] w-[1.75em] flex-none items-center justify-center rounded-full font-black text-white {aviso.tono === 'ok' ? 'bg-exito' : 'bg-aviso'}" aria-hidden="true"
        >{aviso.tono === 'ok' ? '✓' : '!'}</span
      >
      <span class="min-w-0 flex-1 py-[0.25em] text-[0.9375em]"><b>{aviso.titulo}</b> {aviso.resto}</span>
      {#if aviso.reintentar}
        <button type="button" class="boton-secundario" onclick={() => void imprimirPrueba()}>Reintentar</button>
      {:else}
        <button type="button" class="h-[2.75em] w-[2.75em] flex-none rounded-[0.5em] text-[1.125em]" aria-label="Cerrar aviso" onclick={() => (aviso = null)}>✕</button>
      {/if}
    </div>
  {/if}
  {#if noApto}
    <div class="flex flex-none items-center gap-[0.75em] rounded-[0.75em] border border-aviso-borde bg-aviso-fondo px-[0.75em] py-[0.5em] text-aviso-texto" role="status" data-testid="probar-modelo-no-apto">
      <span class="flex h-[1.75em] w-[1.75em] flex-none items-center justify-center rounded-full bg-aviso font-black text-white" aria-hidden="true">!</span>
      <span class="text-[0.9375em]"><b>Este modelo no sirve para fiambres.</b> Le falta el precio por kilo y cada 100 g.</span>
    </div>
  {/if}
  {#if soloKilo}
    <div class="flex-none rounded-[0.75em] border border-aviso-borde bg-aviso-fondo px-[0.75em] py-[0.5em] text-[0.9375em] text-aviso-texto" role="status"><b>Este modelo es solo para productos por kilo.</b> Elegí un pesable.</div>
  {/if}
  {#if eligiendo}
    <ElegirProductoModelo {productosApi} onElegir={(p) => void elegir(p)} onCancelar={() => (eligiendo = false)} />
  {:else if cargando}
    <p class="text-tinta-2">Cargando…</p>
  {:else if sinProductos}
    <p class="text-tinta-2">No hay productos con precio para probar.</p>
  {:else}
    <div class="grid min-h-0 flex-1 grid-cols-[1fr_1.2fr] gap-[1.5em]">
      <div class="flex flex-col gap-[1em]">
        <div>
          <div class="mb-[0.375em] font-bold">Producto</div>
          <div class="flex items-center gap-[0.75em] rounded-[0.75em] border border-borde px-[1em] py-[0.625em]">
            <div class="min-w-0 flex-1">
              <div class="truncate font-bold" data-testid="probar-modelo-producto">{producto?.nombre ?? ''}</div>
              <div class="num text-[0.875em] text-tinta-2">{producto ? lineaProducto(producto) : ''}</div>
            </div>
            <button type="button" class="boton-secundario shrink-0" onclick={() => (eligiendo = true)}>Cambiar</button>
          </div>
        </div>
        <div>
          <div class="mb-[0.375em] font-bold">Qué trae</div>
          <ul class="flex flex-col gap-[0.25em]" data-testid="que-trae">
            {#each queTrae(modelo.marcas, modelo.tiene_codigo_barras) as f (f.texto)}
              <li class="flex gap-[0.5em] {f.tiene ? '' : 'text-tinta-2'}"><span aria-hidden="true" class="w-[1em] font-black {f.tiene ? 'text-exito' : ''}">{f.tiene ? '✓' : '–'}</span>{f.texto}</li>
            {/each}
          </ul>
        </div>
        {#if modelo.predeterminado || predeterminado}
          <div class="flex items-center gap-[0.5em] font-semibold text-exito-texto" data-testid="es-predeterminado"><span aria-hidden="true" class="font-black">✓</span>Es la que se usa siempre</div>
        {:else}
          <label class="flex h-[3em] items-center gap-[0.75em] font-semibold">
            <input type="checkbox" class="casilla-marca m-0 size-[1.5em]" checked={trabajando} disabled={trabajando} onchange={() => void usarSiempre()} />
            Usar siempre este modelo
          </label>
        {/if}
      </div>
      <div class="flex min-h-0 flex-col items-center gap-[0.5em] rounded-[0.75em] bg-superficie-2 p-[1em]">
        <div class="flex min-h-0 w-full flex-1 items-center justify-center">
          {#if datos !== null && conSvg !== null}
            <VistaEtiquetaModelo svg={conSvg.svg} alto={conSvg.alto_px} {datos} testid="probar-modelo-vista" />
          {/if}
        </div>
        <div class="text-[0.875em] text-tinta-2">Así sale en la impresora</div>
      </div>
    </div>
  {/if}
  {#snippet pie()}
    {#if modelo.clasica}
      <span class="mr-auto text-[0.9375em] text-tinta-2">La clásica se prueba imprimiendo una etiqueta desde la lista.</span>
    {/if}
    <button bind:this={botonVolver} type="button" class="boton-secundario" data-testid="probar-modelo-volver" onclick={onVolver}>Volver a los modelos</button>
    {#if !modelo.clasica}<button type="button" class="boton-primario" data-primario disabled={!puedeProbar} data-testid="probar-modelo-imprimir" onclick={() => void imprimirPrueba()}>Imprimir una de prueba</button>{/if}
  {/snippet}
</MarcoModal>
