<script lang="ts">
  // Subpágina «Subir lista» (RF-17, CU-03, CP-17, CP-54, RN-24; dibujos Almacén ListaSubir, ListaSubirArchivo,
  // ListaLeyendo, ListaError*, ListaRevision y los de guardar). Elegís el proveedor y el archivo (PDF, JPG o PNG hasta
  // 10 MB, validado acá); «Leer lista» lo manda a Google una sola vez (cada lectura cuenta para el tope diario) y la
  // lista queda en el store, que es dueño del pedido. Al leer pasa a la revisión y «Guardar lista» confirma: un solo
  // pedido en vuelo con la clave de la lectura en todo reintento. Guardar una lista no cambia costos ni precios
  // (RN-17). Lo que devuelve la IA es texto (RN-24). Plan T-PC6-01, tandas 3 y 4.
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
  import { MAX_LISTA_BYTES, claseErrorLeerLista, textoActual, textoPeso, validarArchivoLista, MENSAJE_LISTA_PESADA } from '../../lib/listaVista'
  import type { Categoria, ClienteProductos } from '../../lib/productosApi'
  import type { FichaProveedor } from '../../lib/proveedores'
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
  import { hoyAR } from './fecha'
  import AvisoGestion from '../gestion/AvisoGestion.svelte'
  import CabeceraGestion from '../gestion/CabeceraGestion.svelte'
  import Desplegable from '../gestion/Desplegable.svelte'
  import ModalConfirmarSimple from '../ModalConfirmarSimple.svelte'
  import ModalEditarLineaLista from './ModalEditarLineaLista.svelte'
  import ModalElegirProducto from './ModalElegirProducto.svelte'
  import ModalGuardarLista from './ModalGuardarLista.svelte'
  import ModalListaRepetida from './ModalListaRepetida.svelte'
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

  // Modales de la revisión: «Editar línea» (índice y campos), «Elegir producto» (índice) y «Guardar lista».
  let editando = $state<{ i: number; campos: CamposLineaLista } | null>(null)
  let eligiendo = $state<number | null>(null)
  let guardarAbierto = $state(false)
  let modalElegir = $state<ReturnType<typeof ModalElegirProducto>>()
  let entrada = $state<HTMLInputElement>()

  const b = listaEnCurso
  const clase = $derived(b.error === null ? null : claseErrorLeerLista(b.error.codigo))
  const bloqueado = $derived(clase?.bloquea === true)
  const puedeLeer = $derived(b.proveedorId !== null && b.archivo !== null && !b.leyendo && !bloqueado)
  const hoy = hoyAR()

  const aviso = $derived(b.avisoGuardar)
  // Con la lista vencida o ya guardada no hay nada que guardar: hay que leerla de nuevo o ir a las listas.
  const guardarBloqueado = $derived(aviso !== null && (aviso.tipo === 'vencida' || aviso.tipo === 'ya_cargada'))
  const errorEnModal = $derived(aviso !== null && aviso.tipo === 'error' && aviso.mensaje === MENSAJE_FECHA ? aviso.mensaje : null)
  const modalAbierto = $derived(editando !== null || eligiendo !== null || guardarAbierto || aviso?.tipo === 'lista_repetida')
  const nombreProveedor = $derived(proveedores.find((p) => p.id === (b.estado?.proveedorId ?? b.proveedorId))?.nombre ?? '')

  onMount(() => {
    // El bloqueo de un tope o de una IA apagada dura «hasta salir de la pantalla».
    limpiarErrorDeLectura()
  })

  // Cualquier aviso que no sea de la fecha cierra el modal de guardar (se ve en la pantalla o en su propio modal).
  $effect(() => {
    if (aviso !== null && errorEnModal === null) guardarAbierto = false
  })

  // La lista ya se guardó: vuelve a la comparación, que muestra el aviso (con `avisoArchivo` si vino).
  $effect(() => {
    if (b.guardada !== null) irA(hrefGestion('compras', 'listas'))
  })

  function elegirArchivo(ev: Event): void {
    const campo = ev.currentTarget as HTMLInputElement
    const f = campo.files?.[0]
    campo.value = '' // el mismo archivo se puede volver a elegir
    if (f === undefined) return
    const falla = validarArchivoLista(f)
    if (falla !== null) {
      errorDeArchivoLocal(falla === MENSAJE_LISTA_PESADA ? 'lista_muy_grande' : 'lista_invalida', falla)
      return
    }
    b.archivo = { blob: f, nombre: f.name }
    if (!bloqueado) b.error = null
  }

  function elegirProveedor(v: string): void {
    b.proveedorId = v === '' ? null : Number(v)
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
    guardarAbierto = false
    descartarLista()
    b.proveedorId = proveedor
  }

  function abrirGuardar(): void {
    cerrarAvisoGuardarLista()
    guardarAbierto = true
  }

  function cerrarGuardar(): void {
    guardarAbierto = false
    cerrarAvisoGuardarLista()
  }

  function formato(tipo: string): string {
    return tipo === 'application/pdf' ? 'PDF' : tipo === 'image/png' ? 'PNG' : 'JPG'
  }
</script>

<CabeceraGestion titulo={b.estado !== null ? 'Revisar lista' : 'Subir lista'}>
  {#snippet acciones()}
    <a class="boton-gestion" href={hrefGestion('compras', 'listas')} data-testid="cancelar-lista">Cancelar</a>
    {#if b.estado !== null}
      <button type="button" class="boton-gestion" data-testid="subir-otra" disabled={b.guardando} onclick={pedirSubirOtra}>Subir otra</button>
      <button
        type="button"
        class="boton-gestion-primario bg-marca disabled:bg-superficie-2 disabled:text-tinta-3 disabled:opacity-100"
        data-testid="guardar-lista"
        disabled={b.guardando || guardarBloqueado || contarTildadas(b.estado) === 0}
        onclick={abrirGuardar}>Guardar lista</button
      >
    {:else}
      <button
        type="button"
        class="boton-gestion-primario bg-marca disabled:bg-superficie-2 disabled:text-tinta-3 disabled:opacity-100"
        data-testid="leer-lista"
        disabled={!puedeLeer}
        onclick={() => void leerLista(listasApi)}>{b.leyendo ? 'Leyendo…' : 'Leer lista'}</button
      >
    {/if}
  {/snippet}
</CabeceraGestion>

{#if b.error !== null && clase !== null && !b.leyendo}
  <AvisoGestion tono={clase.tono} texto={b.error.mensaje} testid="lista-aviso" onCerrar={bloqueado ? undefined : () => (b.error = null)} />
{/if}

{#if aviso !== null && b.estado !== null && !b.leyendo}
  {#if aviso.tipo === 'vencida'}
    <AvisoGestion tono="error" texto={aviso.mensaje} testid="lista-aviso-guardar">
      {#snippet accion()}
        <button type="button" class="boton-fila border-current bg-superficie font-bold text-current" data-testid="lista-subir-de-nuevo" onclick={subirOtra}>Subir de nuevo</button>
      {/snippet}
    </AvisoGestion>
  {:else if aviso.tipo === 'ya_cargada'}
    <AvisoGestion tono="error" texto={aviso.mensaje} testid="lista-aviso-guardar">
      {#snippet accion()}
        <a class="boton-fila border-current bg-superficie font-bold text-current" data-testid="lista-ver-listas" href={hrefGestion('compras', 'listas')}>Ver las listas</a>
      {/snippet}
    </AvisoGestion>
  {:else if aviso.tipo === 'error' && errorEnModal === null}
    <AvisoGestion tono="error" texto={aviso.mensaje} testid="lista-aviso-guardar" onCerrar={cerrarAvisoGuardarLista} />
  {/if}
{/if}

{#if b.leyendo}
  <div class="flex min-h-0 flex-1 flex-col items-center justify-center gap-[0.75em] rounded-[0.75em] border border-borde bg-superficie leading-[normal]" role="status" data-testid="lista-leyendo">
    <span aria-hidden="true" class="flex size-[4em] items-center justify-center rounded-full bg-info-fondo font-black text-foco"><span class="text-[1.75em] leading-none">…</span></span>
    <div class="text-[1.5em] font-bold">Leyendo la lista…</div>
    <div class="text-tinta-suave">Puede tardar un minuto.</div>
  </div>
{:else if b.estado !== null && b.lectura !== null}
  <div inert={modalAbierto} class="contents">
    <RevisionLista
      estado={b.estado}
      descartadas={b.lectura.descartadas}
      yaCargada={b.lectura.yaCargada !== null}
      lecturasRestantes={b.lectura.lecturasRestantesHoy}
      {hoy}
      alElegir={(i) => (eligiendo = i)}
      alEditar={abrirEditar}
    />
  </div>
{:else}
  <div class="flex min-h-0 flex-1 gap-[1em]">
    <div class="flex w-[22.5em] shrink-0 flex-col gap-[0.875em] rounded-[0.75em] border border-borde bg-superficie p-[1.25em] leading-[normal]">
      <div class="flex min-w-0 flex-col">
        <label class="etiqueta-campo" for="lista-proveedor">Proveedor</label>
        <Desplegable id="lista-proveedor" valor={b.proveedorId === null ? '' : String(b.proveedorId)} onchange={elegirProveedor}>
          <option value="">Elegí uno</option>
          {#each proveedores as p (p.id)}
            <option value={String(p.id)}>{p.nombre}</option>
          {/each}
        </Desplegable>
      </div>
      <div class="flex flex-col">
        <span class="etiqueta-campo">Lista</span>
        <button type="button" class="boton-gestion w-full" data-testid="lista-elegir-archivo" disabled={bloqueado} onclick={() => entrada?.click()}>{b.archivo === null ? 'Elegir archivo' : 'Cambiar archivo'}</button>
        <input
          bind:this={entrada}
          type="file"
          class="hidden"
          accept="application/pdf,image/jpeg,image/png"
          tabindex="-1"
          aria-label="Archivo de la lista"
          data-testid="lista-archivo-input"
          onchange={elegirArchivo}
        />
      </div>
      <div class="text-[0.875em] leading-[normal] text-tinta-2">PDF, JPG o PNG de hasta {MAX_LISTA_BYTES / (1024 * 1024)} MB.</div>
      <div class="text-[0.875em] leading-[normal] text-tinta-2">Leer lista manda el archivo a Google.</div>
    </div>
    <div class="flex min-w-0 flex-1 flex-col rounded-[0.75em] border border-borde bg-superficie p-[1.25em]">
      {#if b.archivo !== null}
        <div class="flex min-h-0 flex-1 flex-col items-center justify-center gap-[0.375em] rounded-[0.75em] bg-fondo leading-[normal]" data-testid="lista-archivo">
          <span class="max-w-full truncate text-[1.25em] font-bold" data-testid="lista-archivo-nombre">{b.archivo.nombre}</span>
          <span class="text-tinta-2 tabular-nums" data-testid="lista-archivo-peso">{formato(b.archivo.blob.type)} · {textoPeso(b.archivo.blob.size)}</span>
        </div>
      {:else}
        <div class="flex min-h-0 flex-1 flex-col items-center justify-center gap-[0.5em] rounded-[0.75em] bg-fondo leading-[normal]" data-testid="lista-sin-archivo-marco">
          <svg class="size-[1.75em] text-tinta-3" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
            <path d="M14 3H7a2 2 0 0 0-2 2v14a2 2 0 0 0 2 2h10a2 2 0 0 0 2-2V8z" /><path d="M14 3v5h5" />
          </svg>
          <span class="text-[1.125em] text-tinta-2" data-testid="lista-sin-archivo">Sin archivo</span>
        </div>
      {/if}
    </div>
  </div>
{/if}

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
    titulo="¿Subir otra lista?"
    texto="Se pierde lo que corregiste en esta."
    detalle="La lectura de hoy ya se usó: para leer otra hay que volver a subir el archivo."
    verbo="Subir otra"
    testid="modal-subir-otra"
    alCerrar={() => (confirmandoOtra = false)}
    alConfirmar={subirOtra}
  />
{/if}

{#if b.estado !== null && guardarAbierto}
  <ModalGuardarLista
    proveedor={nombreProveedor}
    vigencia={b.estado.vigenciaDesde}
    cantidad={contarTildadas(b.estado)}
    error={errorEnModal}
    guardando={b.guardando}
    alCambiarVigencia={(f) => {
      if (b.estado !== null) cambiarVigencia(b.estado, f)
      cerrarAvisoGuardarLista()
    }}
    alVolver={cerrarGuardar}
    alGuardar={() => void confirmarLista(listasApi)}
  />
{/if}

{#if b.estado !== null && aviso?.tipo === 'lista_repetida'}
  <ModalListaRepetida mensaje={aviso.mensaje} guardando={b.guardando} alVolver={cerrarAvisoGuardarLista} alGuardarIgual={() => void confirmarLista(listasApi, 'repetida')} />
{/if}
