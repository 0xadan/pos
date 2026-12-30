<script lang="ts">
  // «Leer una boleta con IA» (RF-72, RF-41, CU-03; láminas Q-Boleta-subir, Q-Boleta-leyendo y Q-Boleta-revisar). Elegís
  // la foto y el proveedor; «Leer la boleta» la manda a Google (una sola vez: cada lectura cuenta para el tope diario) y
  // la boleta queda en el store, que es dueño del pedido. Al leer pasa a la revisión (`RevisionBoleta`, «Elegir
  // producto» y «Editar línea»), «Pasar a la compra» abre `CompraDeBoleta` y «Guardar la compra» confirma: un solo
  // pedido en vuelo, con la clave de la lectura en todo reintento, y cada respuesta tiene su aviso. Lo que devuelve la IA es texto (RN-24): nunca HTML.
  import type { ClienteReposicion } from '../../lib/reposicionApi'
  import { onMount, untrack } from 'svelte'
  import { abrirEdicion, agregarLineaBoleta, tildar, type ProductoBoleta } from '../../lib/boleta'
  import type { ClienteBoleta, EstadoBoletas, LecturaAnotada } from '../../lib/boletaApi'
  import { MENSAJE_FOTO_INVALIDA, MENSAJE_FOTO_PESADA, claseErrorLectura, motivoNoLeer, validarFotoLocal } from '../../lib/boletaVista'
  import type { CamposLinea } from '../../lib/compra'
  import type { ClienteCompras } from '../../lib/comprasApi'
  import { crearClienteCostoImpuestos } from '../../lib/costoImpuestos'
  import { puedeSumarImpuestos } from '../../lib/formProducto'
  import { impuestosDesdePreferencia, type ImpuestosBoleta } from '../../lib/impuestosBoleta'
  import type { ClienteEAN } from '../../lib/ean'
  import { hrefGestion } from '../../lib/gestion'
  import type { Categoria, ClienteProductos } from '../../lib/productosApi'
  import { crearClienteProveedores, type FichaProveedor } from '../../lib/proveedores'
  import { estadoUsoIA, motivoSinLectura, type UsoIA } from '../../lib/usoIA'
  import {
    abrirLectura,
    aplicarImpuestosDelProveedor,
    boletaEnCurso,
    cambiarImpuestosDeBoleta,
    cancelarLectura,
    cerrarAvisoGuardar,
    confirmarBoleta,
    consumirGuardada,
    descartarBoleta,
    elegirProductoBoleta,
    errorDeFotoLocal,
    inicioDeLectura,
    leerBoleta,
    limpiarErrorDeLectura,
    listoBoleta,
    recalcularImpuestos,
    reintentarRevision,
  } from '../../stores/boleta.svelte'
  import { operador } from '../../stores/operador.svelte'
  import { irA } from '../../stores/ruta.svelte'
  import { api } from '../../stores/sesion.svelte'
  import Aviso, { type TipoAviso } from '../base/Aviso.svelte'
  import Boton from '../base/Boton.svelte'
  import Icono from '../base/Icono.svelte'
  import ListaElegir from '../base/ListaElegir.svelte'
  import Panel from '../base/Panel.svelte'
  import Ventana from '../base/Ventana.svelte'
  import ModalWebcam from '../productos/ModalWebcam.svelte'
  import ComprasTabs from './ComprasTabs.svelte'
  import EsperaLectura from './EsperaLectura.svelte'
  import ModalEditarLineaBoleta from './ModalEditarLineaBoleta.svelte'
  import ModalBoletaRepetida from './ModalBoletaRepetida.svelte'
  import ModalElegirProducto from './ModalElegirProducto.svelte'
  import ModalNumeroRepetido from './ModalNumeroRepetido.svelte'
  import PanelArchivo from './PanelArchivo.svelte'
  import RevisionBoleta from './RevisionBoleta.svelte'
  import CompraDeBoleta from './CompraDeBoleta.svelte'
  import { fechaDM, horaAR } from '../../lib/fechaAR'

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
  let usoIA = $state<UsoIA | null>(null)
  // Última lectura y «esta foto ya la leíste» (T-NUE-36). Si no se puede saber, no se muestra nada.
  let anotadas = $state<EstadoBoletas | null>(null)
  let previa = $state<LecturaAnotada | null>(null)

  const b = boletaEnCurso
  const clase = $derived(b.error === null ? null : claseErrorLectura(b.error.codigo))
  // Lo que ya se sabe antes de leer (IA apagada, sin clave, tope del día) se avisa en lugar del recuadro.
  const previo = $derived(usoIA === null ? null : motivoSinLectura(usoIA, 'boletas'))
  const bloqueado = $derived(previo !== null || clase?.bloquea === true)
  // Sin IA (apagada o sin clave) no hay lecturas que contar: solo el aviso, con el acceso para activarla.
  const sinIA = $derived(['ia_sin_clave', 'ia_desactivada'].includes(b.error?.codigo ?? previo?.codigo ?? ''))
  const puedeLeer = $derived(b.proveedorId !== null && b.foto !== null && !b.leyendo && !bloqueado)

  const aviso = $derived(b.avisoGuardar)
  // Con la boleta vencida o ya cargada no hay nada que guardar: hay que leerla de nuevo o ir a Compras.
  /** Lo que la franja de impuestos todavía no aplicó o no entiende. */
  let bloqueoImpuestos = $state<string | null>(null)
  const guardarBloqueado = $derived(aviso !== null && (aviso.tipo === 'vencida' || aviso.tipo === 'ya_cargada' || aviso.tipo === 'distinta'))
  const modalAbierto = $derived(aviso !== null && (aviso.tipo === 'numero_repetido' || aviso.tipo === 'boleta_repetida'))
  const nombreProveedor = $derived(proveedores.find((p) => p.id === b.estado?.proveedorId)?.nombre ?? '')

  function tipoAviso(codigo: string): TipoAviso {
    if (codigo === 'ia_desactivada' || codigo === 'ia_sin_clave') return 'apagado'
    if (codigo === 'tope_lecturas') return 'atencion'
    if (codigo === 'ia_no_disponible' || codigo === 'sin_conexion') return 'sin-internet'
    return 'error'
  }

  function cargarAnotadas(sha?: string): void {
    const foto = b.foto
    void boletaApi.estado?.(sha).then(
      (e) => {
        anotadas = e
        if (b.foto === foto) previa = sha === undefined ? null : e.lecturaPrevia
      },
      () => (anotadas = null),
    )
  }

  /** La huella de la foto, para preguntar si ya se leyó (sin `crypto.subtle`, no se pregunta). */
  async function huella(f: Blob): Promise<string | undefined> {
    try {
      const h = await crypto.subtle.digest('SHA-256', await f.arrayBuffer())
      return Array.from(new Uint8Array(h), (x) => x.toString(16).padStart(2, '0')).join('')
    } catch {
      return undefined
    }
  }

  /** «hoy 10:12» o «21/12 10:12». */
  function cuando(instante: string): { dia: string; hora: string } {
    const d = new Date(instante)
    return { dia: fechaDM(d) === fechaDM(new Date()) ? 'hoy' : fechaDM(d), hora: horaAR(d) }
  }
  const proveedorDe = (id: number): string => proveedores.find((p) => p.id === id)?.nombre ?? ''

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
    cargarAnotadas()
    // La hoja que se eligió en una compra encargada llega ya puesta (RF-78).
    const foto = b.foto
    if (foto?.pedido !== undefined && b.estado === null) {
      void huella(foto.blob).then((sha) => {
        if (b.foto === foto && sha !== undefined) cargarAnotadas(sha)
      })
    }
  })

  // `#/compras/boleta/lectura/<id>` (RF-83): la compra a revisar que dejó el asistente va directo a la revisión.
  $effect(() => {
    const id = lecturaId
    // Solo depende de la ruta: al guardar, el store se vacía y no tiene que volver a pedir la lectura.
    if (id !== null) untrack(() => void abrirLectura(boletaApi, id))
  })

  // La lectura reabierta arranca con los impuestos de su proveedor, como al leer la foto; entrando directo por la ruta,
  // la lista de proveedores puede llegar después (RF-92).
  $effect(() => {
    const lista = proveedores
    if (puedeSumar && b.faltanImpuestosProveedor) untrack(() => void aplicarImpuestosDelProveedor(lista, costoApi, comprasApi))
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

  // Misma ruta para «Elegir un archivo», arrastrar y «Sacar con la cámara»: valida y arma la vista previa con `data:`.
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
      previa = null
      void huella(f).then((sha) => {
        if (mia === cargaFoto && sha !== undefined) cargarAnotadas(sha)
      })
      if (!bloqueado) b.error = null
    }
    lector.onerror = () => {
      if (mia === cargaFoto) errorDeFotoLocal('boleta_invalida', MENSAJE_FOTO_INVALIDA)
    }
    lector.readAsDataURL(f)
  }

  function soltar(ev: DragEvent): void {
    ev.preventDefault()
    const f = ev.dataTransfer?.files[0]
    if (f !== undefined && !bloqueado) ponerFoto(f, f.name)
  }

  function desdeWebcam(foto: Blob): void {
    webcamAbierta = false
    ponerFoto(foto, 'boleta.jpg')
  }

  function webcamASelector(): void {
    webcamAbierta = false
    entrada?.click()
  }

  /** Hay dónde poner una lectura: «Elegir producto» abierto, o la compra a la que se puede sumar un producto (RN-15). */
  export function elegirProductoAbierto(): boolean {
    if (eligiendo !== null || sumando !== null) return true
    return b.pasada === true && b.estado !== null && editando === null && !modalAbierto && !confirmandoOtra
  }

  // «Sumar un producto» en la compra: lo que se tipeó o escaneó; null = cerrado.
  let sumando = $state<string | null>(null)

  async function sumarProducto(p: ProductoBoleta): Promise<void> {
    const e = b.estado
    sumando = null
    if (e === null) return
    const i = agregarLineaBoleta(e, p)
    abrirEditar(i)
  }

  /** Cambiar el IVA de un renglón no lo saca de la compra. */
  async function cambiarIva(i: number, ivaPb: number): Promise<void> {
    const e = b.estado
    if (e === null) return
    const estaba = e.lineas[i].tildada
    e.lineas[i].ivaPropioPb = ivaPb === e.impuestos.ivaPb ? null : ivaPb
    e.lineas[i].editadaDeVerdad = true
    await recalcularImpuestos(costoApi, comprasApi, [i])
    if (estaba) tildar(e, i)
  }

  /** Cerrar «Editar línea» de un producto recién sumado y sin completar lo saca. */
  function cerrarEditar(): void {
    const e = b.estado
    const i = editando?.i
    editando = null
    if (e !== null && i !== undefined && e.lineas[i]?.agregada === true && e.lineas[i].propuesta === null) e.lineas.splice(i, 1)
  }

  export function altaAbierta(): boolean {
    return modalElegir?.altaAbierta() ?? false
  }

  /** La lectura del lector llena el buscador de «Elegir producto» (RN-15). */
  export function recibirLectura(codigo: string): void {
    if (eligiendo === null && sumando === null) sumando = codigo
    else modalElegir?.recibirLectura(codigo)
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
    cargarUso()
    const e = b.estado
    if (!puedeSumar || e === null) return
    const imp = impuestosDe(e.proveedorId ?? b.proveedorId)
    if (imp.modo === 'SUMAR') await cambiarImpuestosDeBoleta(imp, costoApi, comprasApi)
  }

  function cancelarYCargarAMano(): void {
    cancelarLectura()
    irA(hrefGestion('compras', 'nueva'))
  }

  function cambioProveedor(id: number | null): void {
    if (puedeSumar) void cambiarImpuestosDeBoleta(impuestosDe(id), costoApi, comprasApi)
  }

  const vencer = (pid: number, fecha: string): Promise<unknown> => productosApi.cambiarVencimiento(pid, fecha)

  function recordar(proveedorId: number, pref: Parameters<typeof proveedoresApi.guardarImpuestos>[1]): Promise<unknown> {
    return proveedoresApi.guardarImpuestos(proveedorId, pref)
  }

  function listoEditar(c: CamposLinea, ivaPropioPb: number | null): string | null {
    const e = b.estado
    if (editando === null || e === null) return null
    const i = editando.i
    // En la compra, completar un renglón no lo saca; el que se sumó a mano entra.
    const entra = b.pasada === true && (e.lineas[i].tildada || (e.lineas[i].agregada === true && e.lineas[i].propuesta === null))
    const r = listoBoleta(i, c, comprasApi, puedeSumar ? { ivaPropioPb, costo: costoApi } : undefined)
    if (!r.ok) return r.error
    if (entra) void r.revision.then(() => b.estado === e && tildar(e, i))
    editando = null
    return null
  }

  // «Descartar» tira la revisión entera (y la lectura del día ya se gastó): se confirma.
  let confirmandoOtra = $state(false)

  function leerOtra(): void {
    confirmandoOtra = false
    const proveedor = b.proveedorId
    editando = null
    eligiendo = null
    descartarBoleta()
    b.proveedorId = proveedor
    previa = null
    cargarUso()
    cargarAnotadas()
  }
</script>

<ComprasTabs activa="compras">
  {#snippet acciones()}
    <Boton tamano="encabezado" href={hrefGestion('compras')} data-testid="cancelar-boleta">Volver a la lista</Boton>
  {/snippet}
</ComprasTabs>

{#snippet avisoLectura()}
  {@const cargada = b.error?.compraId}
  {@const codigo = b.error?.codigo ?? previo?.codigo ?? ''}
  <div data-testid="boleta-aviso" data-tono={clase?.tono ?? 'aviso'} class="w-full">
    <Aviso
      tipo={tipoAviso(codigo)}
      titulo={b.error === null ? previo?.titulo : undefined}
      texto={b.error === null && !sinIA ? previo?.texto : undefined}
      onCerrar={b.error !== null && !bloqueado ? () => (b.error = null) : undefined}
      accion={(clase?.cargarAMano ?? previo !== null) ? { texto: 'Cargar a mano', href: hrefGestion('compras', 'nueva'), testid: 'boleta-cargar-a-mano' } : undefined}
    >
      {#if b.error !== null}<b>{b.error.mensaje}</b>{/if}
      {#snippet acciones()}
        {#if sinIA}
          <Boton tamano="chico" data-testid="boleta-ir-configuracion" href={hrefGestion('configuracion', 'asistente-e-ia')}>Configuración › Asistente e IA</Boton>
        {/if}
        {#if cargada !== undefined}
          <Boton tamano="chico" data-testid="boleta-ver-compra-cargada" href={hrefGestion('compras', cargada)}>Ver compra</Boton>
        {/if}
      {/snippet}
    </Aviso>
  </div>
{/snippet}

{#snippet avisoGuardar()}
  {#if aviso !== null}
    {#if aviso.tipo === 'vencida'}
      <Aviso tipo="error" testid="boleta-aviso-guardar" titulo={aviso.mensaje} accion={{ texto: 'Leer de nuevo', onclick: leerOtra, testid: 'boleta-leer-de-nuevo' }} />
    {:else if aviso.tipo === 'ya_cargada'}
      <Aviso tipo="error" testid="boleta-aviso-guardar" titulo={aviso.mensaje} accion={{ texto: 'Ir a Compras', href: hrefGestion('compras'), testid: 'boleta-ir-a-compras' }} />
    {:else if aviso.tipo === 'distinta'}
      <Aviso tipo="error" testid="boleta-aviso-guardar" titulo={aviso.mensaje} accion={{ texto: 'Ver compra', href: hrefGestion('compras', aviso.compraId), testid: 'boleta-ver-compra-guardada' }} />
    {:else if aviso.tipo === 'error'}
      <Aviso tipo="error" testid="boleta-aviso-guardar" titulo={aviso.mensaje} onCerrar={cerrarAvisoGuardar} />
    {/if}
  {/if}
{/snippet}

{#snippet accionesRevision()}
  <Boton variante="peligro" tamano="encabezado" data-testid="leer-otra" disabled={b.guardando} onclick={() => (confirmandoOtra = true)}>Descartar</Boton>
  <Boton variante="principal" tamano="encabezado" icono="listo" data-testid="pasar-compra" disabled={b.guardando} onclick={() => (b.pasada = true)}>Pasar a la compra</Boton>
{/snippet}

<input bind:this={entrada} type="file" class="hidden" accept="image/jpeg,image/png" tabindex="-1" aria-label="Foto de la boleta" data-testid="boleta-foto-input" onchange={elegirArchivo} />

<div class="flex min-h-0 flex-1 gap-3">
  {#if b.leyendo}
    <PanelArchivo titulo="La foto" imagen={b.foto?.vista ?? null} nombre={b.foto?.nombre ?? 'Boleta'} class="w-115 max-[1279px]:w-72" />
    <Panel titulo="Leer una boleta con IA" class="flex-1">
      <EsperaLectura titulo="Leyendo la boleta…" texto="Puede tardar hasta 45 segundos. Podés seguir usando el sistema: queda acá cuando vuelvas." desde={inicioDeLectura()} maximo={45} testid="boleta-leyendo">
        <Boton tamano="encabezado" data-testid="boleta-cancelar-lectura" onclick={cancelarYCargarAMano}>Cancelar y cargar a mano</Boton>
      </EsperaLectura>
    </Panel>
  {:else if b.estado !== null && b.lectura !== null}
    <div inert={editando !== null || eligiendo !== null || modalAbierto} class="contents">
      {#if b.pasada}
        <CompraDeBoleta
          venceDeFicha={(pid) => productosApi.ver(pid).then((p) => p.venceEl)}
          estado={b.estado}
          {proveedores}
          {reposicionApi}
          fallaPedido={b.fallaPedido}
          lecturasRestantes={b.lectura.lecturasRestantesHoy}
          yaCargada={b.lectura.yaCargada}
          venceEn={b.venceEn}
          avisos={avisoGuardar}
          {puedeSumar}
          calculo={b.calculo}
          guardando={b.guardando}
          {guardarBloqueado}
          alAplicarImpuestos={(i) => void cambiarImpuestosDeBoleta(i, costoApi, comprasApi)}
          bind:bloqueoImpuestos
          alReintentarCalculo={() => void recalcularImpuestos(costoApi, comprasApi)}
          alCambiarProveedor={cambioProveedor}
          alReintentar={(i) => void reintentarRevision(i, comprasApi)}
          alEditar={abrirEditar}
          alDescartar={() => (confirmandoOtra = true)}
          alSumarProducto={(t) => (sumando = t)}
          alCambiarIva={(i, pb) => void cambiarIva(i, pb)}
          alGuardar={() => void confirmarBoleta(boletaApi, undefined, recordar, vencer)}
        />
      {:else}
        <PanelArchivo titulo="La foto" imagen={b.foto?.vista ?? null} nombre={b.foto?.nombre ?? 'Boleta'} detalle={b.foto === null ? 'La foto no está en esta pantalla.' : undefined} />
        <RevisionBoleta
          estado={b.estado}
          {proveedores}
          descartadas={b.lectura.descartadas}
          yaCargada={b.lectura.yaCargada}
          totalLeidoCentavos={b.lectura.totalLeidoCentavos}
          acciones={accionesRevision}
          avisos={avisoGuardar}
          alElegir={(i) => (eligiendo = i)}
          alEditar={abrirEditar}
          alReintentar={(i) => void reintentarRevision(i, comprasApi)}
          alCambiarProveedor={cambioProveedor}
        />
      {/if}
    </div>
  {:else}
    <Panel titulo="Leer una boleta con IA" class="flex-1">
      {#if b.error !== null || previo !== null}{@render avisoLectura()}{/if}
      {#if previa !== null && previo === null}
        {@const c = cuando(previa.leidaEn)}
        {@const id = previa.lecturaId}
        <Aviso tipo="atencion" titulo="Esta foto ya la leíste {c.dia === 'hoy' ? 'hoy' : `el ${c.dia}`} a las {c.hora}." testid="boleta-ya-leida" accion={{ texto: 'Abrir esa lectura', testid: 'boleta-abrir-lectura', href: hrefGestion('compras', 'boleta', 'lectura', id) }} class="shrink-0" />
      {/if}
      {#if sinIA && b.foto === null}
        <!-- El aviso de arriba ya ofrece cargar a mano. -->
      {:else if (previo !== null || clase?.bloquea === true) && b.foto === null}
        <div class="flex min-h-0 flex-1 items-center justify-center text-center text-control text-tinta-suave">Mientras tanto podés cargar la compra a mano.</div>
      {:else if b.foto === null}
        <div
          class="flex min-h-0 flex-1 flex-col items-center justify-center gap-2.5 rounded-bloque border-2 border-dashed border-borde-control p-3 text-center"
          role="group"
          aria-label="Foto de la boleta"
          data-testid="boleta-sin-foto"
          ondragover={(ev) => ev.preventDefault()}
          ondrop={soltar}
        >
          <Icono nombre="imagen" tamano={40} class="text-tinta-suave" />
          <b class="text-panel">Arrastrá la foto de la boleta</b>
          <span class="text-control text-tinta-suave">JPG o PNG. Que se lean bien los renglones y el total.</span>
          <div class="flex flex-wrap justify-center gap-2">
            <Boton variante="principal" data-testid="boleta-subir-foto" onclick={() => entrada?.click()}>Elegir un archivo</Boton>
            <Boton data-testid="boleta-webcam" onclick={() => (webcamAbierta = true)}>Sacar con la cámara</Boton>
          </div>
        </div>
      {:else}
        <div
          class="flex min-h-0 flex-1 items-center justify-center overflow-hidden rounded-bloque border border-linea bg-fondo"
          role="group"
          aria-label="Foto elegida"
          ondragover={(ev) => ev.preventDefault()}
          ondrop={soltar}
        >
          <img class="size-full object-contain" src={b.foto.vista} alt="Foto de la boleta" data-testid="boleta-foto-vista" />
        </div>
        <div class="flex shrink-0 flex-wrap items-end gap-2">
          <ListaElegir
            id="boleta-proveedor"
            rotulo="Proveedor"
            class="w-80"
            value={b.proveedorId === null ? '' : String(b.proveedorId)}
            opciones={[{ id: '', nombre: 'Elegí uno' }, ...proveedores.map((p) => ({ id: String(p.id), nombre: p.nombre }))]}
            onchange={(v) => (b.proveedorId = v === '' ? null : Number(v))}
          />
          <span class="flex-1"></span>
          {#if !bloqueado && motivoNoLeer(b.proveedorId) !== null}
            <span class="self-center text-detalle font-semibold text-atencion" data-testid="leer-boleta-motivo">{motivoNoLeer(b.proveedorId)}</span>
          {/if}
          <Boton data-testid="boleta-subir-foto" onclick={() => entrada?.click()}>Cambiar la foto</Boton>
          <Boton data-testid="boleta-webcam" onclick={() => (webcamAbierta = true)}>Sacar con la cámara</Boton>
          <Boton variante="principal" data-testid="leer-boleta" disabled={!puedeLeer} onclick={() => void leer()}>Leer la boleta</Boton>
        </div>
      {/if}
    </Panel>
    {#if !sinIA}
    <Panel titulo="Lecturas" class="w-115 shrink-0 max-[1279px]:w-72">
      {#if usoIA?.boletas}
        <div class="rounded-control border border-linea text-control">
          <div class="flex h-7.5 items-center justify-between gap-2 px-2.5" data-testid="boleta-lecturas-hoy">
            <span>Lecturas de hoy</span><b>{usoIA.boletas.usadas} de {usoIA.boletas.tope}</b>
          </div>
          {#if anotadas?.ultima}
            {@const u = anotadas.ultima}
            {@const c = cuando(u.leidaEn)}
            <div class="flex h-7.5 items-center justify-between gap-2 border-t border-linea-renglon px-2.5" data-testid="boleta-ultima-lectura">
              <span class="shrink-0">Última lectura</span><b class="truncate">{c.dia} {c.hora}{proveedorDe(u.proveedorId) ? ` · ${proveedorDe(u.proveedorId)}` : ''}</b>
            </div>
          {/if}
        </div>
      {/if}
      <Aviso tipo="info" titulo="La foto se manda a Gemini para leerla." texto="Solo cuando tocás «Leer la boleta»." />
    </Panel>
    {/if}
  {/if}
</div>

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
    alCerrar={cerrarEditar}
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
    {proveedores}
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

{#if b.estado !== null && sumando !== null}
  <ModalElegirProducto
    bind:this={modalElegir}
    leido=""
    codigo={null}
    candidatos={[]}
    busquedaInicial={sumando}
    textoVolver="Volver a la compra"
    {proveedores}
    {categorias}
    {productosApi}
    {eanApi}
    {alAbrirAlta}
    alElegir={(p) => void sumarProducto(p)}
    alCerrar={() => (sumando = null)}
  />
{/if}

{#if b.estado !== null && aviso?.tipo === 'numero_repetido'}
  <ModalNumeroRepetido
    mensaje={aviso.mensaje}
    proveedor={nombreProveedor}
    numero={b.estado.numero}
    alVolver={cerrarAvisoGuardar}
    alGuardarIgual={() => void confirmarBoleta(boletaApi, 'numero', recordar, vencer)}
  />
{/if}

{#if b.estado !== null && aviso?.tipo === 'boleta_repetida'}
  <ModalBoletaRepetida mensaje={aviso.mensaje} alVolver={cerrarAvisoGuardar} alGuardarIgual={() => void confirmarBoleta(boletaApi, 'foto', recordar, vencer)} />
{/if}

{#if webcamAbierta}
  <ModalWebcam onCapturar={desdeWebcam} onSubirArchivo={webcamASelector} onCerrar={() => (webcamAbierta = false)} />
{/if}

{#if confirmandoOtra}
  <Ventana titulo="¿Descartar esta lectura?" onCerrar={() => (confirmandoOtra = false)} ariaCerrar="Volver a la revisión" testid="leer-otra-confirmar">
    <p class="m-0 text-control">Se pierde lo que revisaste de esta boleta y no se guarda como compra. Leer otra usa una lectura más del día.</p>
    {#snippet pie()}
      <Boton data-foco-inicial onclick={() => (confirmandoOtra = false)}>Volver</Boton>
      <Boton variante="peligro-lleno" data-testid="leer-otra-aceptar" onclick={leerOtra}>Descartar</Boton>
    {/snippet}
  </Ventana>
{/if}
