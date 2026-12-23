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
  import { esTeclaVolver, teclaUsada, usarTecla } from '../../lib/volver'
  import Aviso from '../base/Aviso.svelte'
  import Boton from '../base/Boton.svelte'
  import Casilla from '../base/Casilla.svelte'
  import Estado from '../base/Estado.svelte'
  import Ventana from '../base/Ventana.svelte'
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
  let botonVolver = $state<HTMLElement>()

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

  /** Esc: con la elección de producto abierta solo la cancela. */
  function alTeclear(ev: KeyboardEvent): void {
    if (teclaUsada(ev) || ev.repeat || !esTeclaVolver(ev)) return
    usarTecla(ev)
    if (eligiendo) eligiendo = false
    else onVolver()
  }

  onMount(() => {
    botonVolver?.focus()
    void arrancar()
  })
</script>

<svelte:window onkeydown={alTeclear} />

<Ventana titulo={modelo.clasica ? modelo.nombre : `Probar «${modelo.nombre}»`} tamano="max-w-185" capa="encima" testid="modal-probar-modelo" testidCerrar="probar-modelo-cerrar" escCierra={false} onCerrar={onVolver}>
  {#if aviso}
    <Aviso tipo={aviso.tono === 'ok' ? 'listo' : 'atencion'} rol={aviso.tono === 'ok' ? 'status' : 'alert'} testid="aviso-probar-modelo" titulo={aviso.titulo} texto={aviso.resto} accion={aviso.reintentar ? { texto: 'Reintentar', onclick: () => void imprimirPrueba() } : undefined} onCerrar={aviso.reintentar ? undefined : () => (aviso = null)} />
  {/if}
  {#if noApto}
    <Aviso tipo="atencion" testid="probar-modelo-no-apto" titulo="Este modelo no sirve para fiambres." texto="Le falta el precio por kilo y cada 100 g." />
  {/if}
  {#if soloKilo}
    <Aviso tipo="atencion" titulo="Este modelo es solo para productos por kilo." texto="Elegí un pesable." />
  {/if}
  {#if eligiendo}
    <ElegirProductoModelo {productosApi} onElegir={(p) => void elegir(p)} onCancelar={() => (eligiendo = false)} />
  {:else if cargando}
    <p class="m-0 text-tinta-suave">Cargando…</p>
  {:else if sinProductos}
    <p class="m-0 text-tinta-suave">No hay productos con precio para probar.</p>
  {:else}
    <div class="flex gap-4">
      <div class="flex min-w-0 flex-1 flex-col gap-3">
        <div class="flex flex-col gap-0.75">
          <span class="text-minimo font-semibold text-tinta-suave">Producto</span>
          <div class="flex items-center gap-2 rounded-control border border-linea px-2.5 py-1.5">
            <div class="min-w-0 flex-1">
              <div class="truncate font-bold" data-testid="probar-modelo-producto">{producto?.nombre ?? ''}</div>
              <div class="num text-detalle text-tinta-suave">{producto ? lineaProducto(producto) : ''}</div>
            </div>
            <Boton tamano="chico" onclick={() => (eligiendo = true)}>Cambiar</Boton>
          </div>
        </div>
        <div class="flex flex-col gap-0.75">
          <span class="text-minimo font-semibold text-tinta-suave">Qué trae</span>
          <ul class="m-0 flex list-none flex-col gap-0.5 p-0 text-control" data-testid="que-trae">
            {#each queTrae(modelo.marcas, modelo.tiene_codigo_barras) as f (f.texto)}
              <li class={f.tiene ? '' : 'text-tinta-suave'}><span aria-hidden="true">{f.tiene ? '✓ ' : '– '}</span>{f.texto}</li>
            {/each}
          </ul>
        </div>
        {#if modelo.predeterminado || predeterminado}
          <Estado tono="listo" texto="Es la que se usa siempre" testid="es-predeterminado" />
        {:else}
          <Casilla texto="Usar siempre este modelo" checked={trabajando} disabled={trabajando} onchange={() => void usarSiempre()} />
        {/if}
      </div>
      <div class="flex w-72.5 shrink-0 flex-col gap-2">
        <div class="text-minimo font-semibold text-tinta-suave">Así sale en la impresora</div>
        <div class="flex justify-center rounded-control border border-linea bg-fondo p-4">
          {#if datos !== null && conSvg !== null}
            <div class="flex w-57.5 max-w-full justify-center border border-black bg-white text-[0.85rem]">
              <VistaEtiquetaModelo svg={conSvg.svg} alto={conSvg.alto_px} {datos} testid="probar-modelo-vista" />
            </div>
          {/if}
        </div>
      </div>
    </div>
  {/if}
  {#snippet pie()}
    {#if modelo.clasica}
      <span class="mr-auto text-control text-tinta-suave">La clásica se prueba imprimiendo una etiqueta desde la lista.</span>
    {/if}
    <Boton bind:elemento={botonVolver} data-testid="probar-modelo-volver" onclick={onVolver}>Volver</Boton>
    {#if !modelo.clasica}<Boton variante="principal" icono="impresora" data-primario disabled={!puedeProbar} data-testid="probar-modelo-imprimir" onclick={() => void imprimirPrueba()}>Imprimir una de prueba</Boton>{/if}
  {/snippet}
</Ventana>
