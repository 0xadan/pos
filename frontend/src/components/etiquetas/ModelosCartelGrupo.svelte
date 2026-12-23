<script lang="ts">
  // Grupo «De cartel» de «Modelos» (propuestas 0060, 0061 y 0068, RF-16, ADR 0078 y 0082): los modelos del sistema y los que
  // subió el Dueño, con las mismas tarjetas que los de etiqueta: «Usar siempre», «Probar» y el tacho. Los del sistema
  // eliminados quedan abajo, con «Volver a poner»; los que dejarían ofertas sin cartel no se pueden eliminar. «+ Subir un
  // modelo»: el archivo se revisa en el servidor ANTES de guardar. Los subidos se muestran como imagen (ADR 0077, D12).
  // Solo el Dueño. Una lectura del lector se ignora (RN-15).
  import { onMount } from 'svelte'
  import { ErrorApi, MENSAJE_GENERICO } from '../../lib/api'
  import type { Partes } from '../../lib/cartelesApi'
  import { idSubido, queTraeCartel, rellenoDeCartel } from '../../lib/cartelModelo'
  import { nombreModelo } from '../../lib/cartelesModelos'
  import { esErrorDeSvg, nombreDeArchivo, partirMensaje } from '../../lib/etiquetaModeloMuestra'
  import { lugaresDe, partesDeMuestra, textoLugares, type ClienteModelosFijos, type EstadoModelosFijos, type ModeloFijo } from '../../lib/modelosFijosApi'
  import { modeloAPng } from '../../lib/etiquetaModeloRaster'
  import { esTeclaVolver, teclaUsada, usarTecla } from '../../lib/volver'
  import type { AnalisisModeloCartel, ClienteModelosCartel, ModeloCartelConSvg } from '../../lib/modelosCartelApi'
  import ModalConfirmarSimple from '../ModalConfirmarSimple.svelte'
  import MarcoModal from '../marco/MarcoModal.svelte'
  import VistaModeloCartel from '../carteles/VistaModeloCartel.svelte'
  import VistaMolde from '../carteles/VistaMolde.svelte'
  import ModelosEliminados from './ModelosEliminados.svelte'
  import ProbarModeloCartel from './ProbarModeloCartel.svelte'
  import TarjetaModeloGrande from './TarjetaModeloGrande.svelte'

  interface Props {
    modelosApi: ClienteModelosCartel
    fijosApi: ClienteModelosFijos
    /** Una oferta para ver los modelos subidos con sus datos; sin ninguna se usa una de muestra. */
    partes: Partes | null
  }
  let { modelosApi, fijosApi, partes: partesOferta }: Props = $props()

  const partes = $derived(partesOferta ?? partesDeMuestra('precio_gigante'))

  const TOPE = 20
  const relleno = $derived(rellenoDeCartel(partes))

  type Aviso = { tono: 'ok' | 'error'; titulo: string; resto: string }
  let modo = $state<'lista' | 'subir'>('lista')
  let modelos = $state<ModeloCartelConSvg[]>([])
  let cargando = $state(true)
  let errorCarga = $state(false)
  let aviso = $state<Aviso | null>(null)
  /** Lo que se elimina o se prueba: uno subido o uno del sistema (por su clave). */
  type Cual = { subido: ModeloCartelConSvg } | { fijo: ModeloFijo }
  let eliminar = $state<Cual | null>(null)
  let probando = $state<Cual | null>(null)
  let fijos = $state<EstadoModelosFijos>({ modelos: [], predeterminado: null })
  const activos = $derived(fijos.modelos.filter((m) => m.activo))
  const nombreDe = (c: Cual): string => ('subido' in c ? c.subido.nombre : nombreModelo(c.fijo.clave, 'PRECIO'))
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
      const [lista, f] = await Promise.all([modelosApi.listar(), fijosApi.listar()])
      fijos = f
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
    probando = null
  }

  /** Esc (o Alt+V): cierra la subida o la confirmación de baja; sin ninguna, no hace nada. */
  function alTeclear(ev: KeyboardEvent): void {
    if (teclaUsada(ev) || ev.repeat || !esTeclaVolver(ev) || (modo !== 'subir' && eliminar === null && probando === null)) return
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

  /** Imprime de prueba el archivo que se está subiendo, sin guardarlo. */
  async function probarNuevo(): Promise<void> {
    const s = svg
    const alto = analisis?.alto_px
    if (ocupado || s === null || alto === undefined) return
    ocupado = true
    aviso = null
    try {
      const r = await modelosApi.probarSinGuardar(s, await modeloAPng(s, alto, relleno))
      aviso = r.impresa ? { tono: 'ok', titulo: 'Salió el cartel de prueba.', resto: '' } : avisoDe('error', r.mensaje ?? 'La impresora no responde. La prueba no se imprimió.')
    } catch (e) {
      if (e instanceof ErrorApi && esErrorDeSvg(e.codigo)) errorSvg = partirMensaje(e.message)
      else aviso = avisoDe('error', e instanceof ErrorApi ? e.message : 'No se pudo armar el cartel de prueba.')
    } finally {
      ocupado = false
    }
  }

  async function confirmarBaja(): Promise<void> {
    const c = eliminar
    if (c === null || ocupado) return
    ocupado = true
    try {
      if ('subido' in c) await modelosApi.baja(c.subido.id)
      else await fijosApi.baja(c.fijo.clave)
      aviso = { tono: 'ok', titulo: `Se eliminó «${nombreDe(c)}».`, resto: 'fijo' in c ? 'Quedó abajo, en «Eliminados».' : '' }
      await cargar()
    } catch (e) {
      aviso = avisoDe('error', textoError(e))
    } finally {
      eliminar = null
      ocupado = false
    }
  }

  async function cambiarFijos(pedido: Promise<EstadoModelosFijos>, listo: string): Promise<void> {
    ocupado = true
    try {
      fijos = await pedido
      aviso = { tono: 'ok', titulo: listo, resto: '' }
    } catch (e) {
      aviso = avisoDe('error', textoError(e))
    } finally {
      ocupado = false
    }
  }

  function usarSiempre(clave: string, nombre: string): void {
    if (ocupado) return
    if (fijos.predeterminado === clave) void cambiarFijos(fijosApi.predeterminado(null), 'Desde ahora se usa el último modelo que hayas usado.')
    else void cambiarFijos(fijosApi.predeterminado(clave), `Desde ahora se usa «${nombre}» donde se pueda.`)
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
  {#if modo === 'lista'}<div class="mb-[0.75em] empty:hidden">{@render avisoBloque()}</div>{/if}
  {#if cargando}
    <p class="text-tinta-2" data-testid="modelos-cartel-cargando">Cargando los modelos…</p>
  {:else if errorCarga}
    <div class="flex items-center gap-[1em] rounded-[0.75em] border border-error-borde bg-error-fondo px-[1.25em] py-[0.875em] text-error-texto" role="alert" data-testid="modelos-cartel-error">
      <span class="flex h-[1.75em] w-[1.75em] flex-none items-center justify-center rounded-full bg-error font-black text-white" aria-hidden="true">✕</span>
      <span class="font-bold">No se pudieron cargar los modelos.</span>
      <button type="button" class="boton-secundario" onclick={() => void cargar()}>Reintentar</button>
    </div>
  {:else}
    <div class="grid grid-cols-4 gap-[1em]" data-testid="lista-modelos-cartel">
      {#each activos as f (f.clave)}
        {@const nombre = nombreModelo(f.clave, 'PRECIO')}
        {@const siempre = fijos.predeterminado === f.clave}
        <TarjetaModeloGrande
          {nombre}
          siempre={siempre ? 'El que se usa siempre' : null}
          descripcion={`Para ${textoLugares(f.clave)}`}
          nota={f.se_puede_eliminar ? '' : 'No se puede eliminar: hay ofertas que lo necesitan'}
          verboProbar={lugaresDe(f.clave)[0] === 'vidriera' ? 'Ver' : 'Probar'}
          verboSiempre={siempre ? 'No usar siempre' : 'Usar siempre'}
          deshabilitado={ocupado}
          testid="modelo-cartel"
          onUsarSiempre={() => usarSiempre(f.clave, nombre)}
          onProbar={() => (probando = { fijo: f })}
          onEliminar={f.se_puede_eliminar ? () => (eliminar = { fijo: f }) : undefined}
        >
          <span class="flex h-full w-full items-center justify-center [&>svg]:h-full [&>svg]:w-auto [&>svg]:max-w-full" aria-hidden="true">
            <VistaMolde partes={partesDeMuestra(f.clave)} medio={lugaresDe(f.clave)[0]} modelo={f.clave} />
          </span>
        </TarjetaModeloGrande>
      {/each}
      {#each modelos as m (m.id)}
        {@const siempre = fijos.predeterminado === idSubido(m.id)}
        <TarjetaModeloGrande
          nombre={m.nombre}
          siempre={siempre ? 'El que se usa siempre' : null}
          descripcion={queTraeCartel(m.marcas, m.tiene_codigo_barras).join(' · ')}
          nota="Lo subiste vos"
          verboProbar="Probar"
          verboSiempre={siempre ? 'No usar siempre' : 'Usar siempre'}
          deshabilitado={ocupado}
          testid="modelo-cartel"
          onUsarSiempre={() => usarSiempre(idSubido(m.id), m.nombre)}
          onProbar={() => (probando = { subido: m })}
          onEliminar={() => (eliminar = { subido: m })}
        >
          <span class="flex h-full w-full items-center justify-center [&>img]:h-full [&>img]:w-auto [&>img]:max-w-full [&>img]:object-contain">
            <VistaModeloCartel svg={m.svg} alto={m.alto_px} {relleno} alt={`Modelo ${m.nombre}`} testid="modelo-cartel-miniatura" />
          </span>
        </TarjetaModeloGrande>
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
    <ModelosEliminados
      modelos={fijos.modelos.filter((m) => !m.activo).map((m) => ({ clave: m.clave, nombre: nombreModelo(m.clave, 'PRECIO') }))}
      deshabilitado={ocupado}
      testid="modelos-cartel-eliminados"
      onRestaurar={(c) => void cambiarFijos(fijosApi.restaurar(c), `Volvió «${nombreModelo(c, 'PRECIO')}».`)}
    />
  {/if}
</section>

{#if eliminar}
  {@const esFijo = 'fijo' in eliminar}
  {@const clave = 'fijo' in eliminar ? eliminar.fijo.clave : idSubido(eliminar.subido.id)}
  <ModalConfirmarSimple
    titulo={`¿Eliminar «${nombreDe(eliminar)}»?`}
    texto={esFijo ? 'Deja de aparecer entre los modelos. Lo podés volver a poner cuando quieras.' : 'Se elimina para siempre. Para usarlo de nuevo hay que volver a subir el archivo.'}
    detalle={fijos.predeterminado === clave ? 'Es el que se usa siempre: vuelve a usarse el último modelo que hayas usado.' : 'Los carteles que ya salieron no cambian.'}
    verbo="Eliminar modelo"
    peligro
    {ocupado}
    testid="modelo-cartel-eliminar-modal"
    alCerrar={() => (eliminar = null)}
    alConfirmar={() => void confirmarBaja()}
  />
{/if}

{#if probando}
  <ProbarModeloCartel cual={probando} nombre={nombreDe(probando)} {partes} {modelosApi} {fijosApi} onVolver={() => (probando = null)} />
{/if}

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
      {#if analisis !== null && svg !== null}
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
      <button type="button" class="boton-secundario" disabled={ocupado} onclick={aLaLista}>Volver a los modelos</button>
      <button type="button" class="boton-secundario" data-testid="modelo-cartel-probar-nuevo" disabled={!puedeProbarNuevo} onclick={() => void probarNuevo()}>Imprimir uno de prueba</button>
      <button type="button" class="boton-primario" data-primario data-testid="modelo-cartel-guardar" disabled={!puedeGuardar} onclick={() => void guardar()}>Guardar modelo</button>
    {/snippet}
  </MarcoModal>
{/if}
