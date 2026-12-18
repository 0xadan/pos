<script lang="ts">
  // «Subir un modelo de etiqueta» (RF-15, T-PC6-21 tanda 4; boceto EtiquetaModeloNuevo y sus estados): el archivo SVG se
  // revisa en el servidor ANTES de guardar (POST validar): «Qué trae», cómo sale con un producto y prueba impresa sin
  // guardar. Si el servidor no lo acepta, se muestra el motivo del contrato. Todo se muestra como imagen (D12).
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
  import MarcoModal from '../marco/MarcoModal.svelte'
  import ElegirProductoModelo from './ElegirProductoModelo.svelte'
  import VistaEtiquetaModelo from './VistaEtiquetaModelo.svelte'

  interface Props {
    modelosApi: ClienteModelosEtiqueta
    productosApi: ClienteProductos
    onVolver: () => void
    onGuardado: (m: ModeloEtiqueta) => void
  }
  let { modelosApi, productosApi, onVolver, onGuardado }: Props = $props()

  let selector = $state<HTMLInputElement>()
  let botonElegir = $state<HTMLButtonElement>()
  let archivo = $state<string | null>(null)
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

  async function alElegirArchivo(ev: Event): Promise<void> {
    const input = ev.currentTarget as HTMLInputElement
    const f = input.files?.[0]
    input.value = ''
    if (f === undefined) return
    archivo = f.name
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

  onMount(() => {
    botonElegir?.focus()
  })
</script>

<MarcoModal
  titulo="Subir un modelo de etiqueta"
  idTitulo="titulo-subir-modelo"
  capa="encima"
  onCerrar={onVolver}
  ariaCerrar="Cerrar"
  testidCerrar="subir-modelo-cerrar"
  tamano="h-[37.5em] max-w-[68.75em]"
  testid="modal-subir-modelo"
>
  <input bind:this={selector} type="file" accept=".svg,image/svg+xml" class="sr-only" tabindex="-1" aria-label="Archivo del modelo" data-testid="subir-modelo-archivo" onchange={(ev) => void alElegirArchivo(ev)} />
  {#if eligiendo}
    <ElegirProductoModelo
      {productosApi}
      onElegir={(p) => {
        eligiendo = false
        void cargarDatos(p)
      }}
      onCancelar={() => (eligiendo = false)}
    />
  {:else}
    <div class="grid min-h-0 flex-1 grid-cols-[1fr_1.1fr] gap-[1.5em]">
      <div class="flex min-h-0 flex-col gap-[0.875em] overflow-y-auto pr-[0.25em]">
        <div>
          <div class="mb-[0.375em] font-bold">Archivo</div>
          <div class="flex items-center gap-[0.75em] rounded-[0.75em] border border-borde px-[1em] py-[0.625em]">
            <span class="min-w-0 flex-1 truncate {archivo === null ? 'text-tinta-2' : 'font-semibold'}" data-testid="subir-modelo-nombre-archivo"
              >{archivo ?? 'Un archivo SVG de 576 de ancho, en blanco y negro'}</span
            >
            <button bind:this={botonElegir} type="button" class="boton-secundario shrink-0" data-testid="subir-modelo-elegir" onclick={() => selector?.click()}
              >{archivo === null ? 'Elegir archivo' : errorSvg ? 'Elegir otro' : 'Cambiar'}</button
            >
          </div>
        </div>
        {#if errorSvg}
          <div class="flex flex-none items-center gap-[0.75em] rounded-[0.75em] border border-error-borde bg-error-fondo px-[0.75em] py-[0.5em] text-error-texto" role="alert" data-testid="subir-modelo-error">
            <span class="flex h-[1.75em] w-[1.75em] flex-none items-center justify-center rounded-full bg-error font-black text-white" aria-hidden="true">✕</span>
            <span class="text-[0.9375em]"><b>{errorSvg.titulo}</b> {errorSvg.resto}</span>
          </div>
          <p class="text-tinta-2">Este modelo no se puede usar.</p>
        {:else}
          <div>
            <label class="mb-[0.375em] block font-bold" for="subir-modelo-nombre">Nombre</label>
            <input
              id="subir-modelo-nombre"
              bind:value={nombre}
              oninput={() => {
                nombreTocado = true
                errorNombre = null
              }}
              maxlength="60"
              type="text"
              autocomplete="off"
              spellcheck="false"
              placeholder="Por ejemplo: Góndola de almacén"
              aria-invalid={errorNombre !== null}
              class="h-[3.25em] w-full rounded-[0.75em] border bg-white px-[1em] text-tinta {errorNombre ? 'border-[2.5px] border-error' : 'border-borde-fuerte'}"
            />
            {#if errorNombre}<p class="mt-[0.25em] font-semibold text-error-texto" role="alert" data-testid="subir-modelo-error-nombre">{errorNombre}</p>{/if}
          </div>
          {#if errorRed}
            <div class="flex flex-none items-center gap-[0.75em] rounded-[0.75em] border border-error-borde bg-error-fondo px-[0.75em] py-[0.5em] text-error-texto" role="alert" data-testid="subir-modelo-error-red">
              <span class="flex h-[1.75em] w-[1.75em] flex-none items-center justify-center rounded-full bg-error font-black text-white" aria-hidden="true">✕</span>
              <span class="min-w-0 flex-1 text-[0.9375em]"><b>{partirMensaje(errorRed.texto).titulo}</b> {partirMensaje(errorRed.texto).resto}</span>
              <button type="button" class="boton-secundario" onclick={() => void (errorRed?.reintento === 'guardar' ? guardar() : validar())}>Reintentar</button>
            </div>
          {/if}
          {#if aviso}
            <div
              class="flex flex-none items-center gap-[0.75em] rounded-[0.75em] border px-[0.75em] py-[0.5em] {aviso.tono === 'ok' ? 'border-exito-borde bg-exito-fondo text-exito-texto' : 'border-aviso-borde bg-aviso-fondo text-aviso-texto'}"
              role={aviso.tono === 'ok' ? 'status' : 'alert'}
              data-testid="aviso-subir-modelo"
            >
              <span class="flex h-[1.75em] w-[1.75em] flex-none items-center justify-center rounded-full font-black text-white {aviso.tono === 'ok' ? 'bg-exito' : 'bg-aviso'}" aria-hidden="true">{aviso.tono === 'ok' ? '✓' : '!'}</span>
              <span class="min-w-0 flex-1 text-[0.9375em]"><b>{aviso.texto}</b> {aviso.resto ?? ''}</span>
              {#if aviso.reintentar}<button type="button" class="boton-secundario" onclick={() => void imprimirPrueba()}>Reintentar</button>{/if}
            </div>
          {/if}
          {#if analisis}
            <div>
              <div class="mb-[0.375em] font-bold">Qué trae</div>
              <ul class="flex flex-col gap-[0.25em]" data-testid="que-trae">
                {#each queTrae(analisis.marcas, analisis.tiene_codigo_barras) as f (f.texto)}
                  <li class="flex gap-[0.5em] {f.tiene ? '' : 'text-tinta-2'}"><span aria-hidden="true" class="w-[1em] font-black {f.tiene ? 'text-exito' : ''}">{f.tiene ? '✓' : '–'}</span>{f.texto}</li>
                {/each}
              </ul>
              {#if !analisis.para_pesables}
                <p class="mt-[0.5em] text-aviso-texto" data-testid="subir-modelo-no-pesables"><b>No sirve para fiambres.</b> Le falta el precio por kilo y cada 100 g.</p>
              {/if}
              {#each analisis.avisos as a (a)}
                <p class="mt-[0.25em] text-[0.9375em] text-aviso-texto">{a}</p>
              {/each}
            </div>
          {:else if archivo === null}
            <p class="text-tinta-2">El modelo se arma afuera, por ejemplo en Claude Design, y se sube acá. Tiene que traer el nombre y el precio del producto. Para fiambres, también el precio por kilo y cada 100 g.</p>
          {:else if validando}
            <p class="text-tinta-2">Revisando el modelo…</p>
          {/if}
        {/if}
      </div>
      <div class="flex min-h-0 flex-col items-center gap-[0.5em] rounded-[0.75em] bg-superficie-2 p-[1em]">
        {#if analisis !== null && svg !== null && datos !== null}
          <div class="flex min-h-0 w-full flex-1 items-center justify-center">
            <VistaEtiquetaModelo {svg} alto={analisis.alto_px} {datos} testid="subir-modelo-vista" />
          </div>
          <div class="text-[0.875em] text-tinta-2">Así sale en la impresora</div>
          <div class="flex w-full items-center gap-[0.5em] text-[0.875em]">
            <span class="min-w-0 flex-1 truncate">Con los datos de <b>{producto?.nombre ?? ''}</b>{producto ? ` · ${lineaProducto(producto)}` : ''}</span>
            <button type="button" class="boton-secundario shrink-0" onclick={() => (eligiendo = true)}>Cambiar</button>
          </div>
        {:else}
          <p class="m-auto text-center text-tinta-2" data-testid="subir-modelo-sin-vista">{analisis !== null ? 'No hay productos con precio para mostrar.' : 'Elegí un archivo para ver cómo sale.'}</p>
        {/if}
      </div>
    </div>
  {/if}
  {#snippet pie()}
    <button type="button" class="boton-secundario" data-testid="subir-modelo-probar" disabled={!puedeProbar} onclick={() => void imprimirPrueba()}>Imprimir una de prueba</button>
    <button type="button" class="boton-primario" data-primario data-testid="subir-modelo-guardar" disabled={!puedeGuardar} onclick={() => void guardar()}>Guardar modelo</button>
  {/snippet}
</MarcoModal>
