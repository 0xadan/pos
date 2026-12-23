<script lang="ts">
  import MarcoModal from '../marco/MarcoModal.svelte'
  // Subpantalla «Compras › Leer boleta» (RF-72, RF-41, CU-03; dibujos Almacén ComprasLeerBoleta, BoletaSubir,
  // BoletaLista, BoletaLeyendo y BoletaError*). Elegís el proveedor y la foto; «Leer boleta» manda la foto a Google
  // (una sola vez: cada lectura cuenta para el tope diario) y la boleta queda en el store, que es dueño del pedido.
  // Al leer pasa a la revisión (tanda 2: `RevisionBoleta`, «Elegir producto» y «Editar línea») y «Guardar compra»
  // confirma (tanda 3): un solo pedido en vuelo, con la clave de la lectura en todo reintento, y cada respuesta tiene su
  // aviso (BoletaRepetida, BoletaVencida, BoletaErrorYaCargada). Lo que devuelve la IA es texto (RN-24): se muestra
  // siempre como texto. Plan T-PC5-09, tandas 1 a 3.
  import type { ClienteReposicion } from '../../lib/reposicionApi'
  import ComoCargarla from './ComoCargarla.svelte'
  import { onMount, untrack } from 'svelte'
  import { abrirEdicion, contarTildadas, totalTildadas } from '../../lib/boleta'
  import type { ClienteBoleta } from '../../lib/boletaApi'
  import { MENSAJE_FOTO_INVALIDA, MENSAJE_FOTO_PESADA, claseErrorLectura, validarFotoLocal } from '../../lib/boletaVista'
  import type { CamposLinea } from '../../lib/compra'
  import type { ClienteCompras } from '../../lib/comprasApi'
  import { crearClienteCostoImpuestos } from '../../lib/costoImpuestos'
  import { puedeSumarImpuestos } from '../../lib/formProducto'
  import { impuestosDesdePreferencia, type ImpuestosBoleta } from '../../lib/impuestosBoleta'
  import { formatearPantalla } from '../../lib/dinero'
  import type { ClienteEAN } from '../../lib/ean'
  import { hrefGestion } from '../../lib/gestion'
  import type { Categoria, ClienteProductos } from '../../lib/productosApi'
  import { crearClienteProveedores, type FichaProveedor } from '../../lib/proveedores'
  import {
    abrirLectura,
    boletaEnCurso,
    cambiarImpuestosDeBoleta,
    cerrarAvisoGuardar,
    confirmarBoleta,
    consumirGuardada,
    descartarBoleta,
    elegirProductoBoleta,
    errorDeFotoLocal,
    leerBoleta,
    limpiarErrorDeLectura,
    listoBoleta,
    recalcularImpuestos,
    reintentarRevision,
  } from '../../stores/boleta.svelte'
  import { operador } from '../../stores/operador.svelte'
  import { irA } from '../../stores/ruta.svelte'
  import { api } from '../../stores/sesion.svelte'
  import AvisoGestion from '../gestion/AvisoGestion.svelte'
  import CabeceraGestion from '../gestion/CabeceraGestion.svelte'
  import Desplegable from '../gestion/Desplegable.svelte'
  import ModalWebcam from '../productos/ModalWebcam.svelte'
  import ModalEditarLineaBoleta from './ModalEditarLineaBoleta.svelte'
  import ModalBoletaRepetida from './ModalBoletaRepetida.svelte'
  import ModalElegirProducto from './ModalElegirProducto.svelte'
  import ModalNumeroRepetido from './ModalNumeroRepetido.svelte'
  import RevisionBoleta from './RevisionBoleta.svelte'

  interface Props {
    proveedores: FichaProveedor[]
    categorias: Categoria[]
    boletaApi: ClienteBoleta
    comprasApi: ClienteCompras
    reposicionApi: Pick<ClienteReposicion, 'pedidos'>
    productosApi: ClienteProductos
    eanApi: ClienteEAN
    alAbrirAlta: () => void
    /** Subruta `lectura/<id>`: la lectura del asistente que se abre ya en la revisión. */
    lecturaId?: number | null
  }
  let { proveedores, categorias, boletaApi, comprasApi, reposicionApi, productosApi, eanApi, alAbrirAlta, lecturaId = null }: Props = $props()

  // Modales de la revisión: «Editar línea» (índice y campos con que se abrió) y «Elegir producto» (índice de la línea).
  let editando = $state<{ i: number; campos: CamposLinea } | null>(null)
  // Impuestos de la boleta (RF-92): el cálculo es del backend; solo el Dueño ve y cambia la elección.
  const costoApi = crearClienteCostoImpuestos(api)
  const proveedoresApi = crearClienteProveedores(api)
  const puedeSumar = $derived(puedeSumarImpuestos(operador.estado.rol))
  let eligiendo = $state<number | null>(null)
  let modalElegir = $state<ReturnType<typeof ModalElegirProducto>>()

  let entrada = $state<HTMLInputElement>()
  let cargaFoto = 0
  let webcamAbierta = $state(false)

  const b = boletaEnCurso
  const clase = $derived(b.error === null ? null : claseErrorLectura(b.error.codigo))
  const bloqueado = $derived(clase?.bloquea === true)
  const puedeLeer = $derived(b.proveedorId !== null && b.foto !== null && !b.leyendo && !bloqueado)

  const aviso = $derived(b.avisoGuardar)
  // Con la boleta vencida o ya cargada no hay nada que guardar: hay que leerla de nuevo o ir a Compras.
  /** Lo que la franja de impuestos todavía no aplicó o no entiende. */
  let bloqueoImpuestos = $state<string | null>(null)
  const guardarBloqueado = $derived(aviso !== null && (aviso.tipo === 'vencida' || aviso.tipo === 'ya_cargada' || aviso.tipo === 'distinta'))
  const modalAbierto = $derived((aviso !== null && (aviso.tipo === 'numero_repetido' || aviso.tipo === 'boleta_repetida')))
  const nombreProveedor = $derived(proveedores.find((p) => p.id === b.estado?.proveedorId)?.nombre ?? '')

  onMount(() => {
    // El bloqueo de un tope o de una IA apagada dura «hasta salir de la pantalla».
    limpiarErrorDeLectura()
  })

  // `#/compras/boleta/lectura/<id>` (RF-83): la compra a revisar que dejó el asistente va directo a la revisión.
  $effect(() => {
    const id = lecturaId
    // Solo depende de la ruta: al guardar, el store se vacía y no tiene que volver a pedir la lectura.
    if (id !== null) untrack(() => void abrirLectura(boletaApi, id))
  })

  // La compra ya se guardó: se navega a ella (si la pantalla no estaba, se ve al volver).
  $effect(() => {
    if (b.guardadaId === null) return
    const id = consumirGuardada()
    if (id !== null) irA(hrefGestion('compras', id))
  })

  function elegirArchivo(ev: Event): void {
    const campo = ev.currentTarget as HTMLInputElement
    const f = campo.files?.[0]
    campo.value = '' // el mismo archivo se puede volver a elegir
    if (f === undefined) return
    ponerFoto(f, f.name)
  }

  // Misma ruta para «Subir foto» y «Sacar con la webcam»: valida tipo y tamaño y arma la vista previa con `data:`.
  function ponerFoto(f: Blob, nombre: string): void {
    const falla = validarFotoLocal(f)
    if (falla !== null) {
      errorDeFotoLocal(falla === MENSAJE_FOTO_PESADA ? 'boleta_muy_grande' : 'boleta_invalida', falla)
      return
    }
    const mia = ++cargaFoto
    const lector = new FileReader()
    lector.onload = () => {
      if (mia !== cargaFoto || typeof lector.result !== 'string') return
      b.foto = { blob: f, nombre, vista: lector.result }
      if (!bloqueado) b.error = null
    }
    lector.onerror = () => {
      if (mia === cargaFoto) errorDeFotoLocal('boleta_invalida', MENSAJE_FOTO_INVALIDA)
    }
    lector.readAsDataURL(f)
  }

  function desdeWebcam(foto: Blob): void {
    webcamAbierta = false
    ponerFoto(foto, 'boleta.jpg')
  }

  function webcamASelector(): void {
    webcamAbierta = false
    entrada?.click()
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

  /** Cómo pasa los precios ese proveedor; sin preferencia (o sin proveedor), «Ya es el precio final». */
  function impuestosDe(proveedorId: number | null): ImpuestosBoleta {
    const f = proveedores.find((p) => p.id === proveedorId)
    return impuestosDesdePreferencia(f === undefined ? null : { costoSinImpuestos: f.costoSinImpuestos, ivaPb: f.ivaPb, otrosImpuestosPb: f.otrosImpuestosPb })
  }

  /** Lee la boleta y, si el proveedor pasa los precios sin impuestos, los suma desde lo leído (el precio leído es el del proveedor). */
  async function leer(): Promise<void> {
    await leerBoleta(boletaApi)
    const e = b.estado
    if (!puedeSumar || e === null) return
    const imp = impuestosDe(e.proveedorId ?? b.proveedorId)
    if (imp.modo === 'SUMAR') await cambiarImpuestosDeBoleta(imp, costoApi, comprasApi)
  }

  function cambioProveedor(id: number | null): void {
    if (puedeSumar) void cambiarImpuestosDeBoleta(impuestosDe(id), costoApi, comprasApi)
  }

  function recordar(proveedorId: number, pref: Parameters<typeof proveedoresApi.guardarImpuestos>[1]): Promise<unknown> {
    return proveedoresApi.guardarImpuestos(proveedorId, pref)
  }

  function listoEditar(c: CamposLinea, ivaPropioPb: number | null): string | null {
    if (editando === null) return null
    const r = listoBoleta(editando.i, c, comprasApi, puedeSumar ? { ivaPropioPb, costo: costoApi } : undefined)
    if (!r.ok) return r.error
    editando = null
    return null
  }

  // «Leer otra» tira la revisión entera (y la lectura del día ya se gastó): se confirma.
  let confirmandoOtra = $state(false)

  function leerOtra(): void {
    confirmandoOtra = false
    const proveedor = b.proveedorId
    editando = null
    eligiendo = null
    descartarBoleta()
    b.proveedorId = proveedor
  }
</script>

<CabeceraGestion titulo={b.estado !== null ? 'Revisar boleta' : 'Leer boleta'}>
  {#snippet acciones()}
    {#if b.estado === null && !b.leyendo}<ComoCargarla activa="boleta" />{/if}
    <a class="boton-gestion" href={hrefGestion('compras')} data-testid="cancelar-boleta">Cancelar</a>
    {#if b.estado !== null}
      <button type="button" class="boton-gestion" data-testid="leer-otra" disabled={b.guardando} onclick={() => (confirmandoOtra = true)}>Leer otra</button>
      <button
        type="button"
        class="boton-gestion-primario bg-marca disabled:bg-superficie-2 disabled:text-tinta-3 disabled:opacity-100"
        data-testid="guardar-boleta"
        disabled={b.guardando || guardarBloqueado || bloqueoImpuestos !== null || contarTildadas(b.estado) === 0 || b.calculo.fase !== 'inactivo'}
        title={bloqueoImpuestos ?? undefined}
        onclick={() => void confirmarBoleta(boletaApi, undefined, recordar)}
        >{b.guardando ? 'Guardando…' : `Guardar compra · ${formatearPantalla(totalTildadas(b.estado))}`}</button
      >
    {:else}
      <button
        type="button"
        class="boton-gestion-primario bg-marca disabled:bg-superficie-2 disabled:text-tinta-3 disabled:opacity-100"
        data-testid="leer-boleta"
        disabled={!puedeLeer}
        onclick={() => void leer()}>{b.leyendo ? 'Leyendo…' : 'Leer boleta'}</button
      >
    {/if}
  {/snippet}
</CabeceraGestion>

{#if b.error !== null && clase !== null && !b.leyendo}
  <AvisoGestion tono={clase.tono} texto={b.error.mensaje} testid="boleta-aviso" onCerrar={bloqueado ? undefined : () => (b.error = null)}>
    {#snippet accion()}
      {@const cargada = b.error?.compraId}
      {#if cargada !== undefined}
        <a class="boton-fila border-current bg-superficie font-bold text-current" data-testid="boleta-ver-compra-cargada" href={hrefGestion('compras', cargada)}>Ver compra</a>
      {/if}
      {#if clase.cargarAMano}
        <a class="boton-fila border-current bg-superficie font-bold text-current" data-testid="boleta-cargar-a-mano" href={hrefGestion('compras', 'nueva')}>Cargar a mano</a>
      {/if}
    {/snippet}
  </AvisoGestion>
{/if}

{#if aviso !== null && b.estado !== null && !b.leyendo}
  {#if aviso.tipo === 'vencida'}
    <AvisoGestion tono="error" texto={aviso.mensaje} testid="boleta-aviso-guardar">
      {#snippet accion()}
        <button type="button" class="boton-fila border-current bg-superficie font-bold text-current" data-testid="boleta-leer-de-nuevo" onclick={leerOtra}>Leer de nuevo</button>
      {/snippet}
    </AvisoGestion>
  {:else if aviso.tipo === 'ya_cargada'}
    <AvisoGestion tono="error" texto={aviso.mensaje} testid="boleta-aviso-guardar">
      {#snippet accion()}
        <a class="boton-fila border-current bg-superficie font-bold text-current" data-testid="boleta-ir-a-compras" href={hrefGestion('compras')}>Ir a Compras</a>
      {/snippet}
    </AvisoGestion>
  {:else if aviso.tipo === 'distinta'}
    {@const compraId = aviso.compraId}
    <AvisoGestion tono="error" texto={aviso.mensaje} testid="boleta-aviso-guardar">
      {#snippet accion()}
        <a class="boton-fila border-current bg-superficie font-bold text-current" data-testid="boleta-ver-compra-guardada" href={hrefGestion('compras', compraId)}>Ver compra</a>
      {/snippet}
    </AvisoGestion>
  {:else if aviso.tipo === 'error'}
    <AvisoGestion tono="error" texto={aviso.mensaje} testid="boleta-aviso-guardar" onCerrar={cerrarAvisoGuardar} />
  {/if}
{/if}

{#if b.leyendo}
  <div class="flex min-h-0 flex-1 flex-col items-center justify-center gap-[0.75em] rounded-[0.75em] border border-borde bg-superficie leading-[normal]" role="status" data-testid="boleta-leyendo">
    <span aria-hidden="true" class="flex size-[4em] items-center justify-center rounded-full bg-info-fondo font-black text-foco"><span class="text-[1.75em] leading-none">…</span></span>
    <div class="text-[1.5em] font-bold">Leyendo la boleta…</div>
    <div class="text-tinta-suave">Puede tardar 45 segundos.</div>
  </div>
{:else if b.estado !== null && b.lectura !== null}
  <div inert={editando !== null || eligiendo !== null || modalAbierto} class="contents">
    <RevisionBoleta
      estado={b.estado}
      {proveedores}
      {reposicionApi}
      fallaPedido={b.fallaPedido}
      descartadas={b.lectura.descartadas}
      yaCargada={b.lectura.yaCargada}
      lecturasRestantes={b.lectura.lecturasRestantesHoy}
      venceEn={b.venceEn}
      alElegir={(i) => (eligiendo = i)}
      alEditar={abrirEditar}
      alReintentar={(i) => void reintentarRevision(i, comprasApi)}
      {puedeSumar}
      calculo={b.calculo}
      alAplicarImpuestos={(i) => void cambiarImpuestosDeBoleta(i, costoApi, comprasApi)}
      bind:bloqueoImpuestos
      alReintentarCalculo={() => void recalcularImpuestos(costoApi, comprasApi)}
      alCambiarProveedor={cambioProveedor}
    />
  </div>
{:else}
  <div class="flex min-h-0 flex-1 gap-[1em]">
    <div class="flex w-[22.5em] shrink-0 flex-col gap-[0.875em] rounded-[0.75em] border border-borde bg-superficie p-[1.25em] leading-[normal]">
      <div class="flex min-w-0 flex-col">
        <label class="etiqueta-campo" for="boleta-proveedor">Proveedor</label>
        <Desplegable id="boleta-proveedor" valor={b.proveedorId === null ? '' : String(b.proveedorId)} onchange={elegirProveedor}>
          <option value="">Elegí uno</option>
          {#each proveedores as p (p.id)}
            <option value={String(p.id)}>{p.nombre}</option>
          {/each}
        </Desplegable>
      </div>
      <div class="flex flex-col">
        <span class="etiqueta-campo">Foto de la boleta</span>
        <div class="flex flex-col gap-[0.5em]">
          <button type="button" class="boton-gestion w-full" data-testid="boleta-subir-foto" onclick={() => entrada?.click()}>Subir foto</button>
          <button type="button" class="boton-gestion w-full" data-testid="boleta-webcam" onclick={() => (webcamAbierta = true)}>Sacar con la webcam</button>
        </div>
        <input bind:this={entrada} type="file" class="hidden" accept="image/jpeg,image/png" tabindex="-1" aria-label="Foto de la boleta" data-testid="boleta-foto-input" onchange={elegirArchivo} />
      </div>
      <div class="text-[0.875em] leading-[normal] text-tinta-2">Leer boleta manda la foto a Google.</div>
    </div>
    <div class="flex min-w-0 flex-1 flex-col rounded-[0.75em] border border-borde bg-superficie p-[1.25em]">
      {#if b.foto !== null}
        <div class="flex min-h-0 flex-1 items-center justify-center overflow-hidden rounded-[0.75em] bg-borde">
          <img class="size-full object-contain" src={b.foto.vista} alt="Foto de la boleta" data-testid="boleta-foto-vista" />
        </div>
      {:else}
        <div class="flex min-h-0 flex-1 flex-col items-center justify-center gap-[0.5em] rounded-[0.75em] bg-fondo leading-[normal]" data-testid="boleta-sin-foto-marco">
          <svg class="size-[1.75em] text-tinta-3" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
            <rect x="3" y="5" width="18" height="14" rx="2" /><circle cx="9" cy="10" r="1.6" /><path d="m21 16-5-5-8 8" />
          </svg>
          <span class="text-[1.125em] text-tinta-2" data-testid="boleta-sin-foto">Sin foto</span>
        </div>
      {/if}
    </div>
  </div>
{/if}

{#if b.estado !== null && editando !== null}
  {@const l = b.estado.lineas[editando.i]}
  <ModalEditarLineaBoleta
    descripcion={l.leida.descripcion}
    textosLeidos={[l.leida.cantidadTexto, l.leida.packTexto, l.leida.precioTexto].filter((t): t is string => t !== null && t !== '').map((t) => `«${t}»`)}
    producto={l.producto}
    camposIniciales={editando.campos}
    cubierto={eligiendo !== null}
    alCambiarProducto={() => (eligiendo = editando?.i ?? null)}
    alListo={listoEditar}
    alCerrar={() => (editando = null)}
    impuestos={puedeSumar && b.estado.impuestos.modo === 'SUMAR' ? b.estado.impuestos : null}
    ivaInicial={l.ivaPropioPb}
    cliente={costoApi}
  />
{/if}

{#if b.estado !== null && eligiendo !== null}
  {@const i = eligiendo}
  {@const l = b.estado.lineas[i]}
  <ModalElegirProducto
    bind:this={modalElegir}
    leido={l.leida.descripcion}
    codigo={l.leida.codigo}
    candidatos={l.leida.candidatos}
    proveedores={proveedores}
    {categorias}
    {productosApi}
    {eanApi}
    {alAbrirAlta}
    alElegir={(p) => {
      // Primero se asigna (`i` sale de `eligiendo`) y después se cierra.
      void elegirProductoBoleta(i, p, comprasApi)
      eligiendo = null
    }}
    alCerrar={() => (eligiendo = null)}
  />
{/if}

{#if b.estado !== null && aviso?.tipo === 'numero_repetido'}
  <ModalNumeroRepetido
    mensaje={aviso.mensaje}
    proveedor={nombreProveedor}
    numero={b.estado.numero}
    alVolver={cerrarAvisoGuardar}
    alGuardarIgual={() => void confirmarBoleta(boletaApi, 'numero', recordar)}
  />
{/if}

{#if b.estado !== null && aviso?.tipo === 'boleta_repetida'}
  <ModalBoletaRepetida mensaje={aviso.mensaje} alVolver={cerrarAvisoGuardar} alGuardarIgual={() => void confirmarBoleta(boletaApi, 'foto', recordar)} />
{/if}

{#if webcamAbierta}
  <ModalWebcam onCapturar={desdeWebcam} onSubirArchivo={webcamASelector} onCerrar={() => (webcamAbierta = false)} />
{/if}

{#if confirmandoOtra}
  <MarcoModal titulo="¿Leer otra boleta?" onCerrar={() => (confirmandoOtra = false)} tamano="h-auto max-w-[35em]" ariaCerrar="Volver a la revisión" testid="leer-otra-confirmar">
    <p class="m-0 text-[1.0625em]">Se pierde lo que revisaste de esta boleta y no se guarda como compra. Leer otra usa una lectura más del día.</p>
    {#snippet pie()}
      <button type="button" class="boton-secundario boton-60" data-foco-inicial onclick={() => (confirmandoOtra = false)}>Volver</button>
      <button type="button" class="boton-primario boton-18" data-testid="leer-otra-aceptar" onclick={leerOtra}>Leer otra</button>
    {/snippet}
  </MarcoModal>
{/if}
