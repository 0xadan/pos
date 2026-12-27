<script lang="ts">
  // «Subir un modelo» de etiqueta (lámina P-Modelo-subir; RF-15, T-PC6-21): el archivo SVG se revisa en el servidor
  // ANTES de guardar (POST validar): «Trae», cómo sale con un producto y prueba impresa sin guardar. Si el servidor no
  // lo acepta, se muestra el motivo del contrato. Todo se muestra como imagen (D12).
  import { validarModeloSVG } from '../../lib/subidaVista'
  import { onMount } from 'svelte'
  import { ErrorApi, MENSAJE_GENERICO } from '../../lib/api'
  import { etiquetaAPng } from '../../lib/etiquetaModeloRaster'
  import { esErrorDeSvg, lineaProducto, nombreDeArchivo, partirMensaje, productoInicial, queTrae } from '../../lib/etiquetaModeloMuestra'
  import {
    pngABase64,
    type AnalisisModelo,
    type ClienteModelosEtiqueta,
    type DatosEtiqueta,
    type ModeloEtiqueta,
  } from '../../lib/modelosEtiquetaApi'
  import type { ClienteProductos, Producto } from '../../lib/productosApi'
  import { esTeclaVolver, teclaUsada, usarTecla } from '../../teclado/volver'
  import Aviso from '../base/Aviso.svelte'
  import Boton from '../base/Boton.svelte'
  import Campo from '../base/Campo.svelte'
  import Ventana from '../base/Ventana.svelte'
  import TipoModelo from '../etiquetas/TipoModelo.svelte'
  import ZonaArchivo from '../etiquetas/ZonaArchivo.svelte'
  import ElegirProductoModelo from './ElegirProductoModelo.svelte'
  import VistaEtiquetaModelo from './VistaEtiquetaModelo.svelte'

  interface Props {
    modelosApi: ClienteModelosEtiqueta
    productosApi: ClienteProductos
    onVolver: () => void
    onGuardado: (m: ModeloEtiqueta) => void
    /** Ya subió el máximo de modelos de etiqueta. */
    tope?: boolean
    /** El archivo que ya estaba elegido al cambiar de tipo. */
    archivoInicial?: File | null
    onArchivo?: (f: File) => void
    onTipo: (t: 'etiqueta' | 'cartel') => void
  }
  let { modelosApi, productosApi, onVolver, onGuardado, tope = false, archivoInicial = null, onArchivo, onTipo }: Props = $props()

  let botonElegir = $state<HTMLElement>()
  let archivo = $state<File | null>(null)
  let svg = $state<string | null>(null)
  let nombre = $state('')
  let nombreTocado = false
  let analisis = $state<AnalisisModelo | null>(null)
  let errorSvg = $state<{ titulo: string; resto: string } | null>(null)
  let errorRed = $state<{ texto: string; reintento: 'validar' | 'guardar' } | null>(null)
  let errorNombre = $state<string | null>(null)
  let aviso = $state<{ tono: 'ok' | 'error'; texto: string; resto?: string; reintentar?: boolean } | null>(null)
  let producto = $state<Producto | null>(null)
  let datos = $state<DatosEtiqueta | null>(null)
  let eligiendo = $state(false)
  let validando = $state(false)
  let guardando = $state(false)
  let probando = $state(false)

  const nombreLimpio = $derived(nombre.trim())
  const puedeGuardar = $derived(analisis !== null && svg !== null && nombreLimpio !== '' && !guardando && !validando)
  const noApto = $derived(datos !== null && datos.pesable && analisis !== null && !analisis.para_pesables)
  const puedeProbar = $derived(analisis !== null && datos !== null && !noApto && !probando && !validando)

  function textoError(e: unknown): string {
    return e instanceof ErrorApi ? e.message : MENSAJE_GENERICO
  }

  async function cargarProductoInicial(): Promise<void> {
    try {
      const lista = await productosApi.listar({})
      const p = productoInicial(lista, analisis !== null && !analisis.para_pesables)
      if (p === undefined) return
      datos = await modelosApi.datosProducto(p.id)
      producto = p
    } catch {
      datos = null
    }
  }

  async function cargarDatos(p: Producto): Promise<void> {
    try {
      datos = await modelosApi.datosProducto(p.id)
      producto = p
    } catch (e) {
      aviso = { tono: 'error', texto: partirMensaje(textoError(e)).titulo }
    }
  }

  async function validar(): Promise<void> {
    const s = svg
    if (s === null) return
    validando = true
    errorSvg = null
    errorRed = null
    analisis = null
    aviso = null
    try {
      analisis = await modelosApi.validar(s)
      if (datos === null) await cargarProductoInicial()
    } catch (e) {
      if (e instanceof ErrorApi && esErrorDeSvg(e.codigo)) errorSvg = partirMensaje(e.message)
      else errorRed = { texto: 'No se pudo revisar el modelo. Probá de nuevo.', reintento: 'validar' }
    } finally {
      validando = false
    }
  }

  async function elegirArchivo(f: File): Promise<void> {
    archivo = f
    onArchivo?.(f)
    const falla = validarModeloSVG(f)
    if (falla !== null) {
      svg = null
      analisis = null
      errorRed = null
      errorSvg = partirMensaje(falla)
      return
    }
    try {
      svg = await f.text()
    } catch {
      svg = null
      errorRed = { texto: 'No se pudo leer el archivo. Probá de nuevo.', reintento: 'validar' }
      return
    }
    if (!nombreTocado || nombre.trim() === '') {
      nombre = nombreDeArchivo(f.name)
      nombreTocado = false
    }
    errorNombre = null
    await validar()
  }

  export async function guardar(): Promise<void> {
    const s = svg
    if (eligiendo || !puedeGuardar || s === null) return
    guardando = true
    errorRed = null
    errorNombre = null
    aviso = null
    try {
      const r = await modelosApi.subir(nombreLimpio, s)
      onGuardado(r.modelo)
    } catch (e) {
      if (e instanceof ErrorApi && (e.codigo === 'modelo_repetido' || e.codigo === 'datos_invalidos')) errorNombre = e.message
      else if (e instanceof ErrorApi && e.codigo === 'modelos_tope') aviso = { tono: 'error', ...resumen(e.message) }
      else if (e instanceof ErrorApi && esErrorDeSvg(e.codigo)) {
        errorSvg = partirMensaje(e.message)
        analisis = null
      } else errorRed = { texto: 'No se pudo guardar el modelo. Probá de nuevo.', reintento: 'guardar' }
    } finally {
      guardando = false
    }
  }

  function resumen(m: string): { texto: string; resto: string } {
    const p = partirMensaje(m)
    return { texto: p.titulo, resto: p.resto }
  }

  export async function imprimirPrueba(): Promise<void> {
    const s = svg
    const a = analisis
    const d = datos
    if (eligiendo || !puedeProbar || s === null || a === null || d === null) return
    probando = true
    aviso = null
    try {
      const png = pngABase64(await etiquetaAPng(s, a.alto_px, d))
      const r = await modelosApi.probarSinGuardar(s, { producto_id: d.producto_id, version: d.version, png })
      if (r.impresa) aviso = { tono: 'ok', texto: 'Salió la etiqueta de prueba.' }
      else aviso = { tono: 'error', ...resumen(r.mensaje ?? 'La impresora no responde. La prueba no se imprimió.'), reintentar: true }
    } catch (e) {
      if (e instanceof ErrorApi && esErrorDeSvg(e.codigo)) errorSvg = partirMensaje(e.message)
      else aviso = { tono: 'error', ...resumen(textoError(e)) }
    } finally {
      probando = false
    }
  }

  /** Esc: con la elección de producto abierta solo la cancela; Enter nunca imprime ni guarda con ella abierta. */
  function alTeclear(ev: KeyboardEvent): void {
    if (teclaUsada(ev) || ev.repeat) return
    if (esTeclaVolver(ev)) {
      usarTecla(ev)
      if (eligiendo) eligiendo = false
      else onVolver()
    }
  }

  onMount(() => {
    botonElegir?.focus()
    if (archivoInicial !== null) void elegirArchivo(archivoInicial)
  })
</script>

<svelte:window onkeydown={alTeclear} />

<Ventana titulo="Subir un modelo" tamano="max-w-185" capa="encima" testid="modal-subir-modelo" testidCerrar="subir-modelo-cerrar" escCierra={false} claseCuerpo="flex gap-4 overflow-y-auto px-4 py-3.5" onCerrar={onVolver}>
  {#if eligiendo}
    <div class="min-w-0 flex-1">
      <ElegirProductoModelo
        {productosApi}
        onElegir={(p) => {
          eligiendo = false
          void cargarDatos(p)
        }}
        onCancelar={() => (eligiendo = false)}
      />
    </div>
  {:else}
    <div class="flex min-w-0 flex-1 flex-col gap-2.5">
      <TipoModelo tipo="etiqueta" {onTipo} deshabilitado={guardando || probando} />
      {#if tope}<Aviso tipo="atencion" titulo="Ya hay 20 modelos de etiqueta." texto="Eliminá uno para subir otro." />{/if}
      <Campo rotulo="Nombre" value={nombre} oninput={(ev) => { nombre = ev.currentTarget.value; nombreTocado = true; errorNombre = null }} maxlength={60} placeholder="Por ejemplo: Góndola de almacén" error={errorNombre} />
      {#if errorNombre}<span class="sr-only" data-testid="subir-modelo-error-nombre">{errorNombre}</span>{/if}
      <ZonaArchivo bind:botonElegir {archivo} testidEntrada="subir-modelo-archivo" testidElegir="subir-modelo-elegir" testidNombre="subir-modelo-nombre-archivo" etiquetaEntrada="Archivo del modelo" onArchivo={(f) => void elegirArchivo(f)} />
      {#if errorSvg}
        <Aviso tipo="error" rol="alert" testid="subir-modelo-error" titulo={errorSvg.titulo} texto={errorSvg.resto} />
      {:else if analisis}
        <Aviso tipo="listo" titulo="El archivo pasó la revisión." texto="Se puede guardar." />
        <ul class="m-0 flex list-none flex-wrap gap-x-3 gap-y-0.5 p-0 text-detalle" data-testid="que-trae">
          {#each queTrae(analisis.marcas, analisis.tiene_codigo_barras) as f (f.texto)}
            <li class={f.tiene ? '' : 'text-tinta-suave'}><span aria-hidden="true">{f.tiene ? '✓ ' : '– '}</span>{f.texto}</li>
          {/each}
        </ul>
        {#if !analisis.para_pesables}
          <p class="m-0 text-detalle text-atencion" data-testid="subir-modelo-no-pesables"><b>No sirve para fiambres.</b> Le falta el precio por kilo y cada 100 g.</p>
        {/if}
        {#each analisis.avisos as a (a)}<p class="m-0 text-detalle text-atencion">{a}</p>{/each}
      {:else if validando}
        <p class="m-0 text-tinta-suave">Revisando el modelo…</p>
      {:else if archivo === null}
        <p class="m-0 text-detalle text-tinta-suave">El modelo se arma afuera y se sube acá. Tiene que traer el nombre y el precio del producto. Para fiambres, también el precio por kilo y cada 100 g.</p>
      {/if}
      {#if errorRed}
        <Aviso tipo="error" rol="alert" testid="subir-modelo-error-red" titulo={partirMensaje(errorRed.texto).titulo} texto={partirMensaje(errorRed.texto).resto} accion={{ texto: 'Reintentar', onclick: () => void (errorRed?.reintento === 'guardar' ? guardar() : validar()) }} />
      {/if}
      {#if aviso}
        <Aviso tipo={aviso.tono === 'ok' ? 'listo' : 'atencion'} rol={aviso.tono === 'ok' ? 'status' : 'alert'} testid="aviso-subir-modelo" titulo={aviso.texto} texto={aviso.resto} accion={aviso.reintentar ? { texto: 'Reintentar', onclick: () => void imprimirPrueba() } : undefined} />
      {/if}
    </div>
    <div class="flex w-72.5 shrink-0 flex-col gap-2">
      <div class="text-minimo font-semibold text-tinta-suave">Así sale con un producto de verdad</div>
      <div class="flex justify-center rounded-control border border-linea bg-fondo p-4">
        {#if analisis !== null && svg !== null && datos !== null}
          <div class="flex w-57.5 max-w-full justify-center border border-black bg-white text-[0.85rem]">
            <VistaEtiquetaModelo {svg} alto={analisis.alto_px} {datos} testid="subir-modelo-vista" />
          </div>
        {:else}
          <p class="m-0 py-8 text-center text-tinta-suave" data-testid="subir-modelo-sin-vista">{analisis !== null ? 'No hay productos con precio para mostrar.' : 'Elegí un archivo para ver cómo sale.'}</p>
        {/if}
      </div>
      {#if analisis !== null && datos !== null}
        <div class="flex items-center gap-2 text-detalle">
          <span class="min-w-0 flex-1 truncate text-tinta-suave">Con <b>{producto?.nombre ?? ''}</b>{producto ? ` · ${lineaProducto(producto)}` : ''}</span>
          <Boton tamano="renglon" onclick={() => (eligiendo = true)}>Cambiar</Boton>
        </div>
      {/if}
      <Boton tamano="encabezado" icono="impresora" class="self-start" data-testid="subir-modelo-probar" disabled={!puedeProbar} onclick={() => void imprimirPrueba()}>Imprimir una de prueba</Boton>
    </div>
  {/if}
  {#snippet pie()}
    <Boton onclick={onVolver}>Volver</Boton>
    <Boton variante="principal" icono="listo" data-primario data-testid="subir-modelo-guardar" disabled={!puedeGuardar || tope} onclick={() => void guardar()}>Guardar el modelo</Boton>
  {/snippet}
</Ventana>
