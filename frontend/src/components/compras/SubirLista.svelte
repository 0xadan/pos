<script lang="ts">
  // «Subir una lista» (RF-17, CU-03, CP-17, CP-54, RN-24; láminas Q-Listas-de-precios y Q-Lista-revisar). Elegís el
  // archivo (PDF, JPG o PNG hasta 10 MB, validado acá) y el proveedor; «Leer la lista» lo manda a Google una sola vez
  // (cada lectura cuenta para el tope diario) y la lista queda en el store, que es dueño del pedido. Al leer pasa a la
  // revisión y «Guardar N cotizaciones» confirma: un solo pedido en vuelo con la clave de la lectura en todo reintento.
  // Guardar una lista no cambia costos ni precios (RN-17). Lo que devuelve la IA es texto (RN-24).
  import { onMount } from 'svelte'
  import type { ClienteEAN } from '../../lib/ean'
  import { hrefGestion } from '../../lib/gestion'
  import {
    MENSAJE_FECHA,
    abrirEdicion,
    cambiarVigencia,
    contarTildadas,
    revisionVigente,
    type CamposLineaLista,
  } from '../../lib/lista'
  import type { ClienteListas } from '../../lib/listasApi'
  import { hayTrabajoEnLista } from '../../lib/comprasVista'
  import { MAX_LISTA_BYTES, claseErrorLeerLista, textoActual, motivoSinCotizaciones, textoGuardarCotizaciones, textoPeso, validarArchivoLista, MENSAJE_LISTA_PESADA } from '../../lib/listaVista'
  import type { Categoria, ClienteProductos } from '../../lib/productosApi'
  import type { FichaProveedor } from '../../lib/proveedores'
  import { estadoUsoIA, motivoSinLectura, type UsoIA } from '../../lib/usoIA'
  import {
    cerrarAvisoGuardarLista,
    confirmarLista,
    descartarLista,
    elegirProductoLista,
    errorDeArchivoLocal,
    leerLista,
    limpiarErrorDeLectura,
    listaEnCurso,
    listoLista,
  } from '../../stores/lista.svelte'
  import { irA } from '../../stores/ruta.svelte'
  import { api } from '../../stores/sesion.svelte'
  import Aviso, { type TipoAviso } from '../base/Aviso.svelte'
  import Boton from '../base/Boton.svelte'
  import Icono from '../base/Icono.svelte'
  import ListaElegir from '../base/ListaElegir.svelte'
  import Panel from '../base/Panel.svelte'
  import ModalConfirmarSimple from '../ModalConfirmarSimple.svelte'
  import ComprasTabs from './ComprasTabs.svelte'
  import EsperaLectura from './EsperaLectura.svelte'
  import ModalEditarLineaLista from './ModalEditarLineaLista.svelte'
  import ModalElegirProducto from './ModalElegirProducto.svelte'
  import ModalListaRepetida from './ModalListaRepetida.svelte'
  import PanelArchivo from './PanelArchivo.svelte'
  import RevisionLista from './RevisionLista.svelte'

  interface Props {
    proveedores: FichaProveedor[]
    categorias: Categoria[]
    listasApi: ClienteListas
    productosApi: ClienteProductos
    eanApi: ClienteEAN
    alAbrirAlta: () => void
  }
  let { proveedores, categorias, listasApi, productosApi, eanApi, alAbrirAlta }: Props = $props()

  // Modales de la revisión: «Editar línea» (índice y campos) y «Elegir producto» (índice).
  let editando = $state<{ i: number; campos: CamposLineaLista } | null>(null)
  let eligiendo = $state<number | null>(null)
  let modalElegir = $state<ReturnType<typeof ModalElegirProducto>>()
  let entrada = $state<HTMLInputElement>()
  let usoIA = $state<UsoIA | null>(null)
  let vista = $state<string | null>(null)

  const b = listaEnCurso
  const clase = $derived(b.error === null ? null : claseErrorLeerLista(b.error.codigo))
  const previo = $derived(usoIA === null ? null : motivoSinLectura(usoIA, 'listas'))
  const bloqueado = $derived(previo !== null || clase?.bloquea === true)
  const puedeLeer = $derived(b.proveedorId !== null && b.archivo !== null && !b.leyendo && !bloqueado)
  const sinIA = $derived(['ia_sin_clave', 'ia_desactivada'].includes(b.error?.codigo ?? previo?.codigo ?? ''))

  const aviso = $derived(b.avisoGuardar)
  // Con la lista vencida o ya guardada no hay nada que guardar: hay que leerla de nuevo o ir a las listas.
  const guardarBloqueado = $derived(aviso !== null && (aviso.tipo === 'vencida' || aviso.tipo === 'ya_cargada'))
  const errorFecha = $derived(aviso !== null && aviso.tipo === 'error' && aviso.mensaje === MENSAJE_FECHA ? aviso.mensaje : null)
  const modalAbierto = $derived(editando !== null || eligiendo !== null || aviso?.tipo === 'lista_repetida')
  const nombreProveedor = $derived(proveedores.find((p) => p.id === (b.estado?.proveedorId ?? b.proveedorId))?.nombre ?? '')
  const detalleArchivo = $derived(b.archivo === null ? undefined : `${formato(b.archivo.blob.type)} · ${textoPeso(b.archivo.blob.size)}`)

  function cargarUso(): void {
    void estadoUsoIA(api).then(
      (u) => (usoIA = u),
      () => (usoIA = null), // sin el estado se sigue igual: el backend avisa al leer
    )
  }

  onMount(() => {
    // El bloqueo de un tope o de una IA apagada dura «hasta salir de la pantalla».
    limpiarErrorDeLectura()
    cargarUso()
  })

  // Vista de la imagen elegida (`data:`; un PDF se muestra como hoja con su nombre).
  $effect(() => {
    const a = b.archivo
    vista = null
    if (a === null || !a.blob.type.startsWith('image/')) return
    const lector = new FileReader()
    lector.onload = () => {
      if (listaEnCurso.archivo === a && typeof lector.result === 'string') vista = lector.result
    }
    lector.readAsDataURL(a.blob)
  })

  // La lista ya se guardó: vuelve a la comparación, que muestra el aviso (con `avisoArchivo` si vino).
  $effect(() => {
    if (b.guardada !== null) irA(hrefGestion('compras', 'listas'))
  })

  function ponerArchivo(f: File): void {
    const falla = validarArchivoLista(f)
    if (falla !== null) {
      errorDeArchivoLocal(falla === MENSAJE_LISTA_PESADA ? 'lista_muy_grande' : 'lista_invalida', falla)
      return
    }
    b.archivo = { blob: f, nombre: f.name }
    if (!bloqueado) b.error = null
  }

  function elegirArchivo(ev: Event): void {
    const campo = ev.currentTarget as HTMLInputElement
    const f = campo.files?.[0]
    campo.value = '' // el mismo archivo se puede volver a elegir
    if (f !== undefined) ponerArchivo(f)
  }

  function soltar(ev: DragEvent): void {
    ev.preventDefault()
    const f = ev.dataTransfer?.files[0]
    if (f !== undefined && !bloqueado) ponerArchivo(f)
  }

  export function elegirProductoAbierto(): boolean {
    return eligiendo !== null
  }

  export function altaAbierta(): boolean {
    return modalElegir?.altaAbierta() ?? false
  }

  /** La lectura del lector llena el buscador de «Elegir producto» (RN-15). */
  export function recibirLectura(codigo: string): void {
    modalElegir?.recibirLectura(codigo)
  }

  export function recibirLecturaAlta(codigo: string): void {
    modalElegir?.recibirLecturaAlta(codigo)
  }

  function abrirEditar(i: number): void {
    const e = b.estado
    if (e === null) return
    editando = { i, campos: abrirEdicion(e, i) }
  }

  function listoEditar(c: CamposLineaLista): string | null {
    if (editando === null) return null
    const r = listoLista(editando.i, c)
    if (!r.ok) return r.error
    editando = null
    return null
  }

  let confirmandoOtra = $state(false)

  /** La lectura del día ya se gastó: si hay trabajo a mano se pregunta antes de tirarla. */
  function pedirSubirOtra(): void {
    if (hayTrabajoEnLista(b.estado)) confirmandoOtra = true
    else subirOtra()
  }

  function subirOtra(): void {
    confirmandoOtra = false
    const proveedor = b.proveedorId
    editando = null
    eligiendo = null
    descartarLista()
    b.proveedorId = proveedor
    cargarUso()
  }

  async function leer(): Promise<void> {
    await leerLista(listasApi)
    cargarUso()
    // Se propone según cómo pasa los precios ese proveedor.
    const e = b.estado
    if (e !== null && proveedores.find((p) => p.id === e.proveedorId)?.costoSinImpuestos === true) e.preciosConIva = false
  }

  function guardar(): void {
    cerrarAvisoGuardarLista()
    void confirmarLista(listasApi)
  }

  function formato(tipo: string): string {
    return tipo === 'application/pdf' ? 'PDF' : tipo === 'image/png' ? 'PNG' : 'JPG'
  }

  function tipoAviso(codigo: string): TipoAviso {
    if (codigo === 'ia_desactivada' || codigo === 'ia_sin_clave') return 'apagado'
    if (codigo === 'tope_lecturas') return 'atencion'
    if (codigo === 'ia_no_disponible' || codigo === 'sin_conexion') return 'sin-internet'
    return 'error'
  }
</script>

<ComprasTabs activa="listas">
  {#snippet acciones()}
    <Boton tamano="encabezado" href={hrefGestion('compras', 'listas')} data-testid="cancelar-lista">Volver</Boton>
  {/snippet}
</ComprasTabs>

{#snippet accionesRevision()}
  {#if b.estado !== null}
    <Boton variante="peligro" tamano="encabezado" data-testid="subir-otra" disabled={b.guardando} onclick={pedirSubirOtra}>Descartar</Boton>
    {#if motivoSinCotizaciones(contarTildadas(b.estado)) !== null && !guardarBloqueado}
      <span class="text-detalle text-tinta-suave" data-testid="guardar-lista-motivo">{motivoSinCotizaciones(contarTildadas(b.estado))}</span>
    {/if}
    <Boton variante="principal" tamano="encabezado" data-testid="guardar-lista" disabled={b.guardando || guardarBloqueado || contarTildadas(b.estado) === 0} onclick={guardar}
      >{b.guardando ? 'Guardando…' : textoGuardarCotizaciones(contarTildadas(b.estado))}</Boton
    >
  {/if}
{/snippet}

{#snippet avisoGuardar()}
  {#if aviso !== null}
    {#if aviso.tipo === 'vencida'}
      <Aviso tipo="error" testid="lista-aviso-guardar" titulo={aviso.mensaje} accion={{ texto: 'Subir de nuevo', onclick: subirOtra, testid: 'lista-subir-de-nuevo' }} />
    {:else if aviso.tipo === 'ya_cargada'}
      <Aviso tipo="error" testid="lista-aviso-guardar" titulo={aviso.mensaje} accion={{ texto: 'Ver las listas', href: hrefGestion('compras', 'listas'), testid: 'lista-ver-listas' }} />
    {:else if aviso.tipo === 'error' && errorFecha === null}
      <Aviso tipo="error" testid="lista-aviso-guardar" titulo={aviso.mensaje} onCerrar={cerrarAvisoGuardarLista} />
    {/if}
  {/if}
{/snippet}

<input bind:this={entrada} type="file" class="hidden" accept="application/pdf,image/jpeg,image/png" tabindex="-1" aria-label="Archivo de la lista" data-testid="lista-archivo-input" onchange={elegirArchivo} />

<div class="flex min-h-0 flex-1 gap-3">
  {#if b.leyendo}
    <PanelArchivo titulo="La lista" imagen={vista} nombre={b.archivo?.nombre ?? 'Lista'} detalle={detalleArchivo} class="w-115 max-[1279px]:w-72" />
    <Panel titulo="Leer una lista con IA" class="flex-1">
      <EsperaLectura titulo="Leyendo la lista…" texto="Puede tardar hasta un minuto. Podés seguir usando el sistema: queda acá cuando vuelvas." testid="lista-leyendo" />
    </Panel>
  {:else if b.estado !== null && b.lectura !== null}
    <PanelArchivo titulo="La lista" imagen={vista} nombre={b.archivo?.nombre ?? 'Lista'} detalle={detalleArchivo} testid="lista-panel-archivo" />
    <div inert={modalAbierto} class="contents">
      <RevisionLista
        estado={b.estado}
        proveedor={nombreProveedor}
        descartadas={b.lectura.descartadas}
        yaCargada={b.lectura.yaCargada !== null}
        {errorFecha}
        acciones={accionesRevision}
        avisos={avisoGuardar}
        alCambiarVigencia={(f) => {
          if (b.estado !== null) cambiarVigencia(b.estado, f)
          cerrarAvisoGuardarLista()
        }}
        alElegir={(i) => (eligiendo = i)}
        alEditar={abrirEditar}
      />
    </div>
  {:else}
    <Panel titulo="Leer una lista con IA" class="flex-1">
      {#if b.error !== null || previo !== null}
        {@const codigo = b.error?.codigo ?? previo?.codigo ?? ''}
        <div data-testid="lista-aviso" data-tono={clase?.tono ?? 'aviso'} class="shrink-0">
          <Aviso
            tipo={tipoAviso(codigo)}
            titulo={b.error?.mensaje ?? previo?.titulo}
            texto={b.error === null && !sinIA ? previo?.texto : undefined}
            onCerrar={b.error !== null && !bloqueado ? () => (b.error = null) : undefined}
          >
            {#snippet acciones()}
              {#if sinIA}
                <Boton tamano="chico" data-testid="lista-ir-configuracion" href={hrefGestion('configuracion', 'asistente-e-ia')}>Configuración › Asistente e IA</Boton>
              {/if}
            {/snippet}
          </Aviso>
        </div>
      {/if}
      {#if bloqueado && b.archivo === null}
        <div class="flex min-h-0 flex-1 items-center justify-center text-center text-control text-tinta-suave">Las listas ya cargadas se siguen comparando.</div>
      {:else if b.archivo === null}
        <div
          class="flex min-h-0 flex-1 flex-col items-center justify-center gap-2.5 rounded-bloque border-2 border-dashed border-borde-control p-3 text-center"
          role="group"
          aria-label="Archivo de la lista"
          data-testid="lista-sin-archivo"
          ondragover={(ev) => ev.preventDefault()}
          ondrop={soltar}
        >
          <Icono nombre="nota" tamano={40} class="text-tinta-suave" />
          <b class="text-panel">Arrastrá la lista del corredor</b>
          <span class="text-control text-tinta-suave">PDF, JPG o PNG de hasta {MAX_LISTA_BYTES / (1024 * 1024)} MB.</span>
          <Boton variante="principal" data-testid="lista-elegir-archivo" onclick={() => entrada?.click()}>Elegir un archivo</Boton>
        </div>
      {:else}
        <div
          class="flex min-h-0 flex-1 flex-col items-center justify-center gap-1.5 rounded-bloque border border-linea bg-fondo p-3"
          role="group"
          aria-label="Archivo elegido"
          data-testid="lista-archivo"
          ondragover={(ev) => ev.preventDefault()}
          ondrop={soltar}
        >
          <Icono nombre="nota" tamano={40} class="text-tinta-suave" />
          <b class="max-w-full truncate text-panel" data-testid="lista-archivo-nombre">{b.archivo.nombre}</b>
          <span class="text-control text-tinta-suave" data-testid="lista-archivo-peso">{detalleArchivo}</span>
        </div>
        <div class="flex shrink-0 flex-wrap items-end gap-2">
          <ListaElegir
            id="lista-proveedor"
            rotulo="Proveedor"
            class="w-80"
            value={b.proveedorId === null ? '' : String(b.proveedorId)}
            opciones={[{ id: '', nombre: 'Elegí uno' }, ...proveedores.map((p) => ({ id: String(p.id), nombre: p.nombre }))]}
            onchange={(v) => (b.proveedorId = v === '' ? null : Number(v))}
          />
          <span class="flex-1"></span>
          <Boton data-testid="lista-elegir-archivo" onclick={() => entrada?.click()}>Cambiar el archivo</Boton>
          <Boton variante="principal" data-testid="leer-lista" disabled={!puedeLeer} onclick={() => void leer()}>Leer la lista</Boton>
        </div>
      {/if}
    </Panel>
    {#if !sinIA}
      <Panel titulo="Lecturas" class="w-115 shrink-0 max-[1279px]:w-72">
        {#if usoIA?.listas}
          <div class="flex h-7.5 shrink-0 items-center justify-between gap-2 rounded-control border border-linea px-2.5 text-control">
            <span>Lecturas de hoy</span><b>{usoIA.listas.usadas} de {usoIA.listas.tope}</b>
          </div>
        {/if}
        <Aviso tipo="info" titulo="El archivo se manda a Gemini para leerlo." texto="Solo cuando tocás «Leer la lista»." />
      </Panel>
    {/if}
  {/if}
</div>

{#if b.estado !== null && editando !== null}
  {@const i = editando.i}
  {@const l = b.estado.lineas[i]!}
  {@const rev = revisionVigente(b.estado, i)}
  {@const actual = rev === null ? null : textoActual(rev.costoVigenteCentavos, l.producto?.tipo ?? 'NORMAL')}
  <ModalEditarLineaLista
    descripcion={l.leida.descripcion}
    textosLeidos={[l.leida.packTexto, l.leida.precioTexto].filter((t): t is string => t !== null && t !== '').map((t) => `«${t}»`)}
    producto={l.producto}
    camposIniciales={editando.campos}
    costoActual={actual === null ? null : actual.replace('Actual ', 'Costo actual ')}
    cubierto={eligiendo !== null}
    alCambiarProducto={() => (eligiendo = i)}
    alListo={listoEditar}
    alCerrar={() => (editando = null)}
  />
{/if}

{#if b.estado !== null && eligiendo !== null}
  {@const i = eligiendo}
  {@const l = b.estado.lineas[i]!}
  <ModalElegirProducto
    bind:this={modalElegir}
    leido={l.leida.descripcion}
    codigo={l.leida.codigoProveedor}
    candidatos={l.leida.candidatos}
    {proveedores}
    {categorias}
    {productosApi}
    {eanApi}
    {alAbrirAlta}
    textoVolver="Volver a la lista"
    alElegir={(p) => {
      // Primero se asigna (`i` sale de `eligiendo`) y después se cierra.
      elegirProductoLista(i, p)
      eligiendo = null
    }}
    alCerrar={() => (eligiendo = null)}
  />
{/if}

{#if confirmandoOtra}
  <ModalConfirmarSimple
    titulo="¿Descartar esta lista?"
    texto="Se pierde lo que corregiste en esta."
    detalle="La lectura de hoy ya se usó: para leer otra hay que volver a subir el archivo."
    verbo="Descartar"
    peligro
    testid="modal-subir-otra"
    alCerrar={() => (confirmandoOtra = false)}
    alConfirmar={subirOtra}
  />
{/if}

{#if b.estado !== null && aviso?.tipo === 'lista_repetida'}
  <ModalListaRepetida mensaje={aviso.mensaje} guardando={b.guardando} alVolver={cerrarAvisoGuardarLista} alGuardarIgual={() => void confirmarLista(listasApi, 'repetida')} />
{/if}
