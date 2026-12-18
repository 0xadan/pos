<script lang="ts">
  // Grupo «De cartel» de «Mis modelos» (T-DIS-18, propuesta 0061; antes «Mis modelos de cartel», RF-16, T-DIS-14,
  // propuesta 0060, ADR 0078; boceto 05): tarjetas con la vista de cada modelo con los datos de una oferta, «Probar»
  // (imprime uno de prueba), «Dar de baja» (baja lógica, con confirmación) y «+ Subir un modelo»: el archivo se revisa en
  // el servidor ANTES de guardar (misma lista blanca que las etiquetas), se ve con la oferta y se puede imprimir de prueba
  // sin guardar. Todo se muestra como imagen (ADR 0077, D12). Solo el Dueño. Una lectura del lector se ignora (RN-15).
  import { onMount } from 'svelte'
  import { ErrorApi, MENSAJE_GENERICO } from '../../lib/api'
  import type { Partes } from '../../lib/cartelesApi'
  import { queTraeCartel, rellenoDeCartel } from '../../lib/cartelModelo'
  import { esErrorDeSvg, nombreDeArchivo, partirMensaje } from '../../lib/etiquetaModeloMuestra'
  import { modeloAPng } from '../../lib/etiquetaModeloRaster'
  import { esTeclaVolver, teclaUsada, usarTecla } from '../../lib/volver'
  import type { AnalisisModeloCartel, ClienteModelosCartel, ModeloCartel, ModeloCartelConSvg } from '../../lib/modelosCartelApi'
  import MarcoModal from '../marco/MarcoModal.svelte'
  import VistaModeloCartel from '../carteles/VistaModeloCartel.svelte'

  interface Props {
    modelosApi: ClienteModelosCartel
    /** Una oferta para ver los modelos con sus datos; sin ninguna no hay vista ni prueba. */
    partes: Partes | null
  }
  let { modelosApi, partes }: Props = $props()

  const TOPE = 20
  const relleno = $derived(partes === null ? null : rellenoDeCartel(partes))

  type Aviso = { tono: 'ok' | 'error'; titulo: string; resto: string }
  let modo = $state<'lista' | 'subir'>('lista')
  let modelos = $state<ModeloCartelConSvg[]>([])
  let cargando = $state(true)
  let errorCarga = $state(false)
  let aviso = $state<Aviso | null>(null)
  let eliminar = $state<ModeloCartel | null>(null)
  let ocupado = $state(false)

  // Subir
  let selector = $state<HTMLInputElement>()
  let archivo = $state<string | null>(null)
  let svg = $state<string | null>(null)
  let nombre = $state('')
  let analisis = $state<AnalisisModeloCartel | null>(null)
  let errorSvg = $state<{ titulo: string; resto: string } | null>(null)
  let errorNombre = $state<string | null>(null)
  let validando = $state(false)

  const nombreLimpio = $derived(nombre.trim())
  const puedeGuardar = $derived(modo === 'subir' && analisis !== null && svg !== null && nombreLimpio !== '' && !ocupado && !validando)
  const puedeProbarNuevo = $derived(modo === 'subir' && analisis !== null && svg !== null && !ocupado && !validando)

  function avisoDe(tono: 'ok' | 'error', m: string): Aviso {
    const p = partirMensaje(m)
    return { tono, titulo: p.titulo, resto: p.resto }
  }

  function textoError(e: unknown): string {
    return e instanceof ErrorApi ? e.message : MENSAJE_GENERICO
  }

  async function cargar(): Promise<void> {
    cargando = true
    errorCarga = false
    try {
      const lista = await modelosApi.listar()
      const con = await Promise.all(lista.map((m) => modelosApi.ver(m.id).catch(() => null)))
      modelos = con.filter((m): m is ModeloCartelConSvg => m !== null)
    } catch {
      errorCarga = true
    } finally {
      cargando = false
    }
  }

  function abrirSubir(): void {
    if (modelos.length >= TOPE) {
      aviso = { tono: 'error', titulo: `Ya hay ${TOPE} modelos de cartel.`, resto: 'Eliminá uno para subir otro.' }
      return
    }
    aviso = null
    archivo = svg = null
    nombre = ''
    analisis = errorSvg = null
    errorNombre = null
    modo = 'subir'
  }

  function aLaLista(): void {
    modo = 'lista'
    eliminar = null
  }

  /** Esc (o Alt+V): cierra la subida o la confirmación de baja; sin ninguna, no hace nada. */
  function alTeclear(ev: KeyboardEvent): void {
    if (teclaUsada(ev) || ev.repeat || !esTeclaVolver(ev) || (modo !== 'subir' && eliminar === null)) return
    usarTecla(ev)
    if (!ocupado) aLaLista()
  }

  async function validar(): Promise<void> {
    const s = svg
    if (s === null) return
    validando = true
    errorSvg = null
    analisis = null
    aviso = null
    try {
      analisis = await modelosApi.validar(s)
    } catch (e) {
      if (e instanceof ErrorApi && esErrorDeSvg(e.codigo)) errorSvg = partirMensaje(e.message)
      else aviso = avisoDe('error', 'No se pudo revisar el modelo. Probá de nuevo.')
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
      aviso = avisoDe('error', 'No se pudo leer el archivo. Probá de nuevo.')
      return
    }
    if (nombre.trim() === '') nombre = nombreDeArchivo(f.name)
    await validar()
  }

  async function guardar(): Promise<void> {
    const s = svg
    if (!puedeGuardar || s === null) return
    ocupado = true
    errorNombre = null
    aviso = null
    try {
      const r = await modelosApi.subir(nombreLimpio, s)
      aLaLista()
      aviso = { tono: 'ok', titulo: `Se guardó «${r.modelo.nombre}».`, resto: '' }
      await cargar()
    } catch (e) {
      if (e instanceof ErrorApi && (e.codigo === 'modelo_repetido' || e.codigo === 'datos_invalidos')) errorNombre = e.message
      else if (e instanceof ErrorApi && esErrorDeSvg(e.codigo)) {
        errorSvg = partirMensaje(e.message)
        analisis = null
      } else aviso = avisoDe('error', textoError(e))
    } finally {
      ocupado = false
    }
  }

  async function probar(m: ModeloCartelConSvg | null): Promise<void> {
    const s = m?.svg ?? svg
    const alto = m?.alto_px ?? analisis?.alto_px
    if (ocupado || s == null || alto == null || relleno === null) return
    ocupado = true
    aviso = null
    try {
      const png = await modeloAPng(s, alto, relleno)
      const r = m !== null ? await modelosApi.probar(m.id, png) : await modelosApi.probarSinGuardar(s, png)
      aviso = r.impresa ? { tono: 'ok', titulo: 'Salió el cartel de prueba.', resto: '' } : avisoDe('error', r.mensaje ?? 'La impresora no responde. La prueba no se imprimió.')
    } catch (e) {
      if (m === null && e instanceof ErrorApi && esErrorDeSvg(e.codigo)) errorSvg = partirMensaje(e.message)
      else aviso = avisoDe('error', e instanceof ErrorApi ? e.message : 'No se pudo armar el cartel de prueba.')
    } finally {
      ocupado = false
    }
  }

  async function confirmarBaja(): Promise<void> {
    const m = eliminar
    if (m === null || ocupado) return
    ocupado = true
    try {
      await modelosApi.baja(m.id)
      eliminar = null
      aviso = { tono: 'ok', titulo: `Se eliminó «${m.nombre}».`, resto: 'Los carteles que ya salieron no cambian.' }
      await cargar()
    } catch (e) {
      aviso = avisoDe('error', textoError(e))
    } finally {
      ocupado = false
    }
  }

  onMount(() => {
    void cargar()
  })
</script>

<svelte:window onkeydown={alTeclear} />

{#snippet avisoBloque()}
  {#if aviso}
    <div
      class="flex min-h-[3.25em] flex-none items-center gap-[0.75em] rounded-[0.75em] border py-[0.25em] pr-[0.25em] pl-[0.75em] {aviso.tono === 'ok'
        ? 'border-exito-borde bg-exito-fondo text-exito-texto'
        : 'border-aviso-borde bg-aviso-fondo text-aviso-texto'}"
      role={aviso.tono === 'ok' ? 'status' : 'alert'}
      data-testid="aviso-modelos-cartel"
    >
      <span class="flex h-[1.75em] w-[1.75em] flex-none items-center justify-center rounded-full font-black text-white {aviso.tono === 'ok' ? 'bg-exito' : 'bg-aviso'}" aria-hidden="true"
        >{aviso.tono === 'ok' ? '✓' : '!'}</span
      >
      <span class="min-w-0 flex-1 py-[0.25em] text-[0.9375em]"><b>{aviso.titulo}</b> {aviso.resto}</span>
      <button type="button" class="h-[2.75em] w-[2.75em] flex-none rounded-[0.5em] text-[1.125em]" aria-label="Cerrar aviso" onclick={() => (aviso = null)}>✕</button>
    </div>
  {/if}

{/snippet}

<section aria-label="Modelos de cartel" data-testid="modelos-cartel-grupo">
  <h2 class="m-0 mb-[0.5em] text-[0.8125em] font-bold tracking-[0.08em] text-tinta-2 uppercase">De cartel</h2>
  {@render avisoBloque()}
  {#if cargando}
    <p class="text-tinta-2" data-testid="modelos-cartel-cargando">Cargando los modelos…</p>
  {:else if errorCarga}
    <div class="flex items-center gap-[1em] rounded-[0.75em] border border-error-borde bg-error-fondo px-[1.25em] py-[0.875em] text-error-texto" role="alert" data-testid="modelos-cartel-error">
      <span class="flex h-[1.75em] w-[1.75em] flex-none items-center justify-center rounded-full bg-error font-black text-white" aria-hidden="true">✕</span>
      <span class="font-bold">No se pudieron cargar los modelos.</span>
      <button type="button" class="boton-secundario" onclick={() => void cargar()}>Reintentar</button>
    </div>
  {:else}
    {#if eliminar}
      <div class="mb-[0.75em] flex flex-none items-center gap-[0.75em] rounded-[0.75em] border border-error-borde bg-error-fondo px-[1em] py-[0.625em] text-error-texto" role="alertdialog" aria-label="Dar de baja el modelo" data-testid="modelo-cartel-confirmar-baja">
        <span class="min-w-0 flex-1"><b>¿Dar de baja «{eliminar.nombre}»?</b> Deja de aparecer en la galería. Los carteles que ya salieron no cambian.</span>
        <button type="button" class="boton-secundario" disabled={ocupado} onclick={() => (eliminar = null)}>Cancelar</button>
        <button type="button" class="boton-primario" data-primario data-testid="modelo-cartel-eliminar-si" disabled={ocupado} onclick={() => void confirmarBaja()}>Dar de baja</button>
      </div>
    {/if}
    <div class="grid grid-cols-4 gap-[1em]" data-testid="lista-modelos-cartel">
      {#each modelos as m (m.id)}
        <div class="flex flex-col overflow-hidden rounded-[1em] border border-borde bg-superficie" data-testid="modelo-cartel-tarjeta" data-modelo={m.nombre}>
          <div class="flex h-[9em] flex-none items-start justify-center overflow-hidden bg-superficie-2 px-[0.75em] pt-[0.75em]">
            <div class="w-full max-w-[6em]">
              {#if relleno !== null}
                <VistaModeloCartel svg={m.svg} alto={m.alto_px} {relleno} alt={`Modelo ${m.nombre}`} testid="modelo-cartel-miniatura" />
              {/if}
            </div>
          </div>
          <div class="flex flex-col gap-[0.5em] px-[0.875em] py-[0.75em]">
            <div class="min-w-0">
              <b class="block truncate text-[1.0625em]">{m.nombre}</b>
              <div class="truncate text-[0.8125em] text-tinta-2">{queTraeCartel(m.marcas, m.tiene_codigo_barras).join(' · ')}</div>
            </div>
            <div class="flex gap-[0.5em]">
              <button type="button" class="boton-secundario flex-1 font-semibold" data-testid="modelo-cartel-probar" disabled={ocupado || relleno === null} onclick={() => void probar(m)}>Probar</button>
              <button type="button" class="boton-peligro-claro flex-1 font-semibold" data-testid="modelo-cartel-eliminar" disabled={ocupado} onclick={() => (eliminar = m)}>Dar de baja</button>
            </div>
          </div>
        </div>
      {/each}
      <button
        type="button"
        class="flex min-h-[13em] flex-col items-center justify-center rounded-[1em] border-2 border-dashed border-marca-suave bg-suave text-[1.125em] font-bold"
        data-testid="modelos-cartel-subir"
        onclick={abrirSubir}
      >
        <span class="block text-[1.9em] leading-none font-normal" aria-hidden="true">+</span>Subir un modelo
      </button>
    </div>
  {/if}
</section>

{#if modo === 'subir'}
  <MarcoModal
    titulo="Subir un modelo de cartel"
    idTitulo="titulo-modelos-cartel"
    onCerrar={() => (ocupado ? undefined : aLaLista())}
    ariaCerrar="Cerrar"
    testidCerrar="modelos-cartel-cerrar"
    tamano="h-[41.5em] max-w-[68.75em]"
    testid="modal-modelos-cartel"
    claseCuerpo="flex min-h-0 flex-col gap-[1em] overflow-y-auto px-[1.5em] py-[1.25em]"
  >
  {@render avisoBloque()}
  <input
    bind:this={selector}
    type="file"
    accept=".svg,image/svg+xml"
    class="sr-only"
    tabindex="-1"
    aria-label="Archivo del modelo de cartel"
    data-testid="modelo-cartel-archivo"
    onchange={(ev) => void alElegirArchivo(ev)}
  />
  <div class="grid min-h-0 flex-1 grid-cols-[1fr_1.1fr] gap-[1.5em]">
    <div class="flex min-h-0 flex-col gap-[0.875em] overflow-y-auto pr-[0.25em]">
      <div>
        <div class="mb-[0.375em] font-bold">Archivo</div>
        <div class="flex items-center gap-[0.75em] rounded-[0.75em] border border-borde px-[1em] py-[0.625em]">
          <span class="min-w-0 flex-1 truncate {archivo === null ? 'text-tinta-2' : 'font-semibold'}" data-testid="modelo-cartel-nombre-archivo"
            >{archivo ?? 'Un archivo SVG de 576 de ancho, en blanco y negro'}</span
          >
          <button type="button" class="boton-secundario shrink-0" data-testid="modelo-cartel-elegir" onclick={() => selector?.click()}
            >{archivo === null ? 'Elegir archivo' : errorSvg ? 'Elegir otro' : 'Cambiar'}</button
          >
        </div>
      </div>
      {#if errorSvg}
        <div class="flex flex-none items-center gap-[0.75em] rounded-[0.75em] border border-error-borde bg-error-fondo px-[0.75em] py-[0.5em] text-error-texto" role="alert" data-testid="modelo-cartel-error">
          <span class="flex h-[1.75em] w-[1.75em] flex-none items-center justify-center rounded-full bg-error font-black text-white" aria-hidden="true">✕</span>
          <span class="text-[0.9375em]"><b>{errorSvg.titulo}</b> {errorSvg.resto}</span>
        </div>
        <p class="text-tinta-2">Este modelo no se puede usar.</p>
      {:else}
        <div>
          <label class="mb-[0.375em] block font-bold" for="modelo-cartel-nombre">Nombre</label>
          <input
            id="modelo-cartel-nombre"
            bind:value={nombre}
            oninput={() => (errorNombre = null)}
            maxlength="60"
            type="text"
            autocomplete="off"
            spellcheck="false"
            placeholder="Por ejemplo: Oferta de la semana"
            aria-invalid={errorNombre !== null}
            class="h-[3.25em] w-full rounded-[0.75em] border bg-white px-[1em] text-tinta {errorNombre ? 'border-[2.5px] border-error' : 'border-borde-fuerte'}"
          />
          {#if errorNombre}<p class="mt-[0.25em] font-semibold text-error-texto" role="alert" data-testid="modelo-cartel-error-nombre">{errorNombre}</p>{/if}
        </div>
        {#if analisis}
          <div>
            <div class="mb-[0.375em] font-bold">Qué trae</div>
            <ul class="flex flex-wrap gap-x-[1em] gap-y-[0.25em]" data-testid="modelo-cartel-que-trae">
              {#each queTraeCartel(analisis.marcas, analisis.tiene_codigo_barras) as f (f)}
                <li class="flex gap-[0.375em]"><span aria-hidden="true" class="font-black text-exito">✓</span>{f}</li>
              {/each}
            </ul>
            {#each analisis.avisos as a (a)}
              <p class="mt-[0.25em] text-[0.9375em] text-aviso-texto">{a}</p>
            {/each}
          </div>
        {:else if validando}
          <p class="text-tinta-2">Revisando el modelo…</p>
        {:else}
          <p class="text-tinta-2">
            El cartel se arma afuera, por ejemplo en Claude Design, y se sube acá. Tiene que decir <b>{'{{precio}}'}</b> donde va el precio. También puede
            llevar {'{{nombre}}'}, {'{{precio_antes}}'}, {'{{ahorro}}'}, {'{{porcentaje}}'}, {'{{vigencia}}'}, {'{{precio_kilo}}'}, {'{{precio_litro}}'} y el recuadro
            codigo_barras.
          </p>
        {/if}
      {/if}
    </div>
    <div class="flex min-h-0 flex-col items-center gap-[0.5em] overflow-y-auto rounded-[0.75em] bg-superficie-2 p-[1em]">
      {#if analisis !== null && svg !== null && relleno !== null && partes !== null}
        <div class="w-full max-w-[18em]">
          <VistaModeloCartel {svg} alto={analisis.alto_px} {relleno} testid="modelo-cartel-vista" />
        </div>
        <div class="text-[0.875em] text-tinta-2">Así sale con <b>{partes.titulo}</b></div>
      {:else}
        <p class="m-auto text-center text-tinta-2" data-testid="modelo-cartel-sin-vista">Elegí un archivo para ver cómo sale.</p>
      {/if}
    </div>
  </div>

    {#snippet pie()}
      <button type="button" class="boton-secundario" disabled={ocupado} onclick={aLaLista}>Volver a mis modelos</button>
      <button type="button" class="boton-secundario" data-testid="modelo-cartel-probar-nuevo" disabled={!puedeProbarNuevo || relleno === null} onclick={() => void probar(null)}>Imprimir uno de prueba</button>
      <button type="button" class="boton-primario" data-primario data-testid="modelo-cartel-guardar" disabled={!puedeGuardar} onclick={() => void guardar()}>Guardar modelo</button>
    {/snippet}
  </MarcoModal>
{/if}
