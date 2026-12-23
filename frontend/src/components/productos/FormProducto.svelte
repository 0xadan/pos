<script lang="ts">
  // Alta y edición de producto (RF-12, RF-40, RF-93, CP-13, CP-77). Orquestador: estado, carga y guardado; lo visible está en
  // CamposFichaProducto (campos y bloque de precio), ColumnaFichaProducto (foto, stock e historial) y CamposModalProducto (la
  // variante `modal`, alta desde Cargar compra: sin grupo, foto ni historial). El EAN del alta y la foto que espera hasta
  // crear el producto viven en lib/consultaEAN.svelte.ts y lib/fotoAlta.svelte.ts. Variante 'pagina' (#/productos/<id> y
  // #/productos/nuevo): cabecera con «Volver», «Imprimir etiqueta» y «Guardar» fijo. Lo que se guarda no cambió: el costo final
  // en costo_centavos y el precio tal cual (RF-40). Grupo de precio (RF-93, ADR 0081): cambiar el precio o el costo de un
  // producto agrupado cambia todo el grupo y antes se confirma (ModalConfirmarGrupo, `confirmar_grupo`); en el alta se elige
  // un grupo o se crea uno nuevo (GrupoFichaProducto).
  import { onMount, tick } from 'svelte'
  import { crearVigia } from '../../lib/vigiaCambios'
  import { anotarSinGuardar } from '../../stores/sinGuardar.svelte'
  import { ErrorApi, MENSAJE_GENERICO, MENSAJE_SIN_CONEXION } from '../../lib/api'
  import { ConsultaEAN } from '../../lib/consultaEAN.svelte'
  import { indicadoresFuente, type ClienteEAN } from '../../lib/ean'
  import { CAMPOS_VACIOS, MENSAJE_CONTENIDO_INVALIDO, camposDesdeProducto, datosDesdeCampos, puedeSumarImpuestos, type CamposProducto } from '../../lib/formProducto'
  import { FotoAlta } from '../../lib/fotoAlta.svelte'
  import type { AvisoFoto } from '../../lib/fotoProducto'
  import { crearClienteFotos } from '../../lib/fotosApi'
  import { necesitaConfirmarGrupo, type EleccionGrupoAlta } from '../../lib/grupoPrecio'
  import { FichaGrupo } from '../../lib/fichaGrupo.svelte'
  import { crearProductoCompleto } from '../../lib/altaProducto'
  import { crearClienteGruposPrecio, esConfirmarGrupo } from '../../lib/gruposPrecioApi'
  import { PENDIENTE } from '../../lib/pendientesProductos'
  import { crearClienteGestionPaneles, mensajePendiente } from '../../lib/gestionPanelesApi'
  import AvisoGestion from '../gestion/AvisoGestion.svelte'
  import { normalizarNota } from '../../lib/notaVencimiento'
  import { rubroDeCategoria } from '../../lib/productosVista'
  import type { Categoria, ClienteProductos, DatosProducto, Producto, Rubro, TipoProducto } from '../../lib/productosApi'
  import type { Proveedor } from '../../lib/proveedores'
  import { controlaStockAEnviar, vistaFilaStock } from '../../lib/stockFicha'
  import { operador } from '../../stores/operador.svelte'
  import { api } from '../../stores/sesion.svelte'
  import { stockGlobal } from '../../stores/stockGlobal.svelte'
  import { pedirEtiquetasDeProductos } from '../../stores/eleccionEtiquetas.svelte'
  import { clasesRubro } from '../../lib/rubros'
  import MenuMas from '../gestion/MenuMas.svelte'
  import PanelFicha from '../gestion/PanelFicha.svelte'
  import MarcoModal from '../marco/MarcoModal.svelte'
  import AvisosFicha from './AvisosFicha.svelte'
  import BloquePrecioProducto from './BloquePrecioProducto.svelte'
  import CabeceraFichaProducto from './CabeceraFichaProducto.svelte'
  import CamposFichaProducto from './CamposFichaProducto.svelte'
  import CamposModalProducto from './CamposModalProducto.svelte'
  import CamposPanelProducto from './CamposPanelProducto.svelte'
  import FotoProducto from './FotoProducto.svelte'
  import ModalAjustarStock from './ModalAjustarStock.svelte'
  import CodigosProducto from './CodigosProducto.svelte'
  import ColumnaFichaProducto from './ColumnaFichaProducto.svelte'
  import EstadoEAN from './EstadoEAN.svelte'
  import GrupoFichaProducto from './GrupoFichaProducto.svelte'
  import ModalConfirmarGrupo from './ModalConfirmarGrupo.svelte'
  import NotaVencimiento from './NotaVencimiento.svelte'

  interface Props {
    productoId: number | null
    codigoInicial?: string
    categorias: Categoria[]
    proveedores: Proveedor[]
    productosApi: ClienteProductos
    eanApi: ClienteEAN
    alAbrir: (id: number) => void
    alCerrar: () => void
    /** Se llama al crear el producto; conCodigo es false si el código falló. */
    alCrear?: (p: Producto, conCodigo: boolean) => void
    textoVolver?: string
    /** 'panel' (ficha en el panel de la derecha de Productos, lienzo 00f4), 'pagina' (pantalla entera) o 'modal' (alta desde Cargar compra). */
    variante?: 'panel' | 'pagina' | 'modal'
    /** Se guardó o se creó el producto: la lista de la izquierda se vuelve a leer. */
    alGuardado?: () => void
    /** data-testid del modal. */
    testid?: string
    /** Para mostrar el rubro fijo de la categoría. */
    rubros?: Rubro[]
  }
  let { productoId, codigoInicial = '', categorias, proveedores, productosApi, eanApi, alAbrir, alCerrar, alCrear, alGuardado, textoVolver = 'Volver a la lista', variante = 'modal', testid, rubros = [] }: Props = $props()


  const MENSAJE_NO_ENCONTRADO = 'No encontramos ese producto.'

  const TIPOS: readonly { id: TipoProducto; nombre: string }[] = [
    { id: 'NORMAL', nombre: 'Por unidad' },
    { id: 'PESABLE', nombre: 'Pesable (kg)' },
  ]
  // Los genéricos (precio libre) se crean y se cambian en Productos › Genéricos (FichaGenerico), no acá.

  // svelte-ignore state_referenced_locally
  let id = $state<number | null>(productoId)
  let producto = $state<Producto | null>(null)
  let campos = $state<CamposProducto>({ ...CAMPOS_VACIOS })
  // svelte-ignore state_referenced_locally
  let codigo = $state(codigoInicial)
  let guardando = $state(false)
  let error = $state<string | null>(null)
  /** Error del campo «Contenido neto» (RF-16): el del cliente o el 400 del contrato. */
  let errorContenido = $state<string | null>(null)
  let ok = $state<string | null>(null)
  // Cambios sin guardar: salir de la ficha pregunta antes (no en el modal de la caja).
  const vigia = crearVigia()
  /** No se pudo leer el producto de la ficha (no existe o no hay red). */
  let errorCarga = $state<string | null>(null)
  let versionHistorial = $state(0)
  /** Aviso de la tarjeta «Foto» (RF-56), arriba de la ficha, con ✕. */
  let avisoFoto = $state<AvisoFoto | null>(null)
  /** Casilla «Controlar stock» (RF-19): sale del producto guardado y viaja solo si el Dueño verificado la cambió. */
  let controlaMarca = $state(false)
  let campoCodigo = $state<HTMLInputElement>()
  let campoNombre = $state<HTMLInputElement>()
  let bloque = $state<ReturnType<typeof BloquePrecioProducto>>()
  let codigos = $state<ReturnType<typeof CodigosProducto>>()
  let grupoFicha = $state<ReturnType<typeof GrupoFichaProducto>>()
  let nota = $state<ReturnType<typeof NotaVencimiento>>()

  let stockInicial = $state('')
  let notaInicial = $state('')
  /** «Avisar con» (stock mínimo, 64be): el backend todavía no lo guarda; lo escrito se intenta mandar al guardar. */
  let stockMinimo = $state('')
  /** «Vendiste 42 este mes · última compra 12/12»: vacío mientras el backend no lo dé. */
  let textoVentas = $state('')
  /** Aviso ámbar de lo que el backend todavía no tiene (stock inicial). */
  let avisoPendiente = $state<string | null>(null)
  let verFoto = $state(false)
  let ajustando = $state(false)
  /** Confirmación de «Dar de baja» y guarda contra el doble clic. */
  let confirmandoBaja = $state(false)
  let cambiandoActivo = $state(false)
  let cancelarBaja = $state<HTMLButtonElement>()

  const gruposApi = crearClienteGruposPrecio(api)
  const grupo = new FichaGrupo(gruposApi)
  const foto = new FotoAlta()
  // svelte-ignore state_referenced_locally
  const ean = new ConsultaEAN(eanApi, foto)
  const fotos = crearClienteFotos(api)
  const esDueno = $derived(operador.estado.rol === 'DUENO')
  // RN-21: la ficha del Cajero (o sin cargar el operador) es de solo lectura y sin costos ni márgenes (POST/PUT exigen costo: no podría guardar).
  const conFicha = $derived(variante !== 'modal')
  const soloLectura = $derived(conFicha && !esDueno)
  // RN-21: el costo, los impuestos y el margen son solo del Dueño; el cálculo lo hace la API (BloquePrecioProducto).
  const verCosto = $derived(puedeSumarImpuestos(operador.estado.rol) && !soloLectura)
  const rubro = $derived(rubroDeCategoria(campos.categoriaId, categorias, rubros))
  const titulo = $derived(id === null ? 'Nuevo producto' : (producto?.nombre ?? 'Producto'))
  const fuentesEAN = $derived(indicadoresFuente(ean.origen, { nombre: campos.nombre, marca: campos.marca }))
  const hayEstadoEAN = $derived(ean.consultando || fuentesEAN.length > 0 || ean.aviso !== null || ean.existenteId !== null)
  const grupoId = $derived(producto?.grupoPrecio?.id ?? null)
  const vistaStock = $derived(
    vistaFilaStock({ global: conFicha && stockGlobal.activo, producto: conFicha ? producto : null, categorias, duenoVerificado: conFicha && operador.duenoVerificado }),
  )

  function mensajeError(e: unknown): string {
    if (e instanceof ErrorApi) return e.codigo === 'sin_conexion' ? MENSAJE_SIN_CONEXION : e.message
    return MENSAJE_GENERICO
  }

  async function cargar(pid: number): Promise<void> {
    try {
      const p = await productosApi.ver(pid)
      producto = p
      controlaMarca = p.controlaStock
      campos = camposDesdeProducto(p)
    } catch (e) {
      // Sin el producto no hay nada que editar: se ve el error con «Volver a la lista» y sin formulario.
      if (producto === null && conFicha) errorCarga = e instanceof ErrorApi && e.estado === 404 ? MENSAJE_NO_ENCONTRADO : mensajeError(e)
      else error = mensajeError(e)
    }
  }

  // El detalle del grupo (hermanos con código y precio) es del Dueño: alimenta el aviso ámbar y la confirmación (CP-77).
  $effect(() => grupo.seguir(grupoId, esDueno && conFicha))

  /** El servidor cambió el grupo del producto (sumar, crear, sacar): se relee y la ficha toma el precio y el costo nuevos. */
  async function recargarPorGrupo(): Promise<void> {
    if (id === null) return
    try {
      const p = await productosApi.ver(id)
      const c = camposDesdeProducto(p)
      producto = p
      campos.precio = c.precio
      campos.costo = c.costo
      campos.impuestosIds = c.impuestosIds
      bloque?.reiniciar(true)
      grupo.version++
      versionHistorial++
    } catch (e) {
      error = mensajeError(e)
    }
  }

  function elegirGrupoAlta(e: EleccionGrupoAlta | null): void {
    if (grupo.elegirAlta(e, campos)) bloque?.reiniciar()
  }

  async function consultarEAN(): Promise<void> {
    const c = codigo.trim()
    if (c === '' || id !== null) return
    error = null
    const foco = await ean.consultar(c, campos, (e) => (error = mensajeError(e)))
    if (foco === null) return
    await tick()
    if (foco === 'costo') bloque?.enfocarPrecio()
    else campoNombre?.focus()
  }

  /** Lectura del lector (RN-15): llena el código principal si está vacío (y en el alta consulta el EAN); si no, el renglón vacío de «Otro código o pack». */
  export function recibirLectura(c: string): void {
    if ((id !== null || codigo.trim() !== '') && codigos !== undefined) {
      void codigos.recibirLectura(c)
      return
    }
    codigo = c
    if (id === null) void consultarEAN()
  }

  async function enviar(datos: DatosProducto, confirmarGrupo: boolean): Promise<void> {
    guardando = true
    grupo.pendiente = null
    try {
      if (id === null) {
        const r = await crearProductoCompleto({ productosApi, gruposApi, fotos, foto, datos, codigo, grupo: grupo.alta, mensaje: mensajeError })
        const creado = r.producto
        if (r.error !== null) error = r.error
        if (r.avisoFoto !== null) avisoFoto = r.avisoFoto
        ean.reiniciar()
        grupo.alta = null
        const cant = Number(stockInicial.trim().replace(',', '.'))
        if (PENDIENTE.stockInicial && stockInicial.trim() !== '' && Number.isFinite(cant)) {
          try {
            await crearClienteGestionPaneles().fijarStockInicial(creado.id, Math.round(cant * 1000))
          } catch (e) {
            avisoPendiente = `Stock inicial: ${mensajePendiente(e)}`
          }
        }
        const notaAlta = normalizarNota(notaInicial)
        if (notaAlta !== null) {
          try {
            await productosApi.cambiarNotaVencimiento(creado.id, notaAlta)
            creado.notaVencimiento = notaAlta
          } catch (e) {
            error = `La nota de vencimiento no se guardó: ${mensajeError(e)}`
          }
        }
        notaInicial = ''
        // Los renglones de «Otro código o pack» se guardan ahora que el producto existe.
        const errorCodigos = codigos ? await codigos.guardarAlta(creado.id) : null
        if (errorCodigos !== null) error = error === null ? errorCodigos : `${error} ${errorCodigos}`
        // Después del código: así la lista de códigos ya lo trae al aparecer.
        producto = creado
        id = creado.id
        ok = 'Producto guardado.'
        vigia.limpiar()
        alCrear?.(creado, error === null)
        alGuardado?.()
      } else {
        producto = await productosApi.modificar(id, confirmarGrupo ? { ...datos, confirmarGrupo: true } : datos)
        controlaMarca = producto.controlaStock
        campos = camposDesdeProducto(producto)
        ok = 'Cambios guardados.'
        vigia.limpiar()
        if (PENDIENTE.avisarCon && esDueno && stockMinimo.trim() !== '') {
          const min = Number(stockMinimo.trim().replace(',', '.'))
          try {
            if (!Number.isInteger(min) || min < 0) throw new Error('Avisar con: poné un número entero.')
            await crearClienteGestionPaneles().fijarStockMinimo(id, min)
          } catch (e) {
            avisoPendiente = e instanceof ErrorApi ? `Avisar con: ${mensajePendiente(e)}` : e instanceof Error ? e.message : null
          }
        }
        // La nota de vencimiento va con el «Guardar» general (el Dueño no tiene botón propio); si falla, el error queda en su campo.
        if (esDueno && nota && !(await nota.guardarSiCambio())) ok = null
        // Los códigos van con el mismo «Guardar»: si uno falla, el resto de la ficha ya quedó guardado.
        const errorCodigos = codigos ? await codigos.guardar() : null
        if (errorCodigos !== null) {
          error = errorCodigos
          ok = null
        }
        if (confirmarGrupo) grupo.version++
        alGuardado?.()
      }
      bloque?.reiniciar(id !== null)
      versionHistorial++
    } catch (e) {
      const m = mensajeError(e)
      // El 400 del contrato sobre el contenido va en su campo (artboard ProductoContenidoNetoError).
      if (m === MENSAJE_CONTENIDO_INVALIDO) errorContenido = m
      else if (id !== null && !confirmarGrupo && esConfirmarGrupo(e)) grupo.pendiente = datos
      else error = m
    } finally {
      guardando = false
    }
  }

  /** Esc cierra la ventana de la foto (y no sigue de largo a «volver a la caja»). */
  function alEscapeVentana(ev: KeyboardEvent): void {
    if (ev.key !== 'Escape' || !verFoto) return
    // Si hay otra ventana encima (confirmar quitar la foto, ajustar stock…), Esc es de ella.
    const dialogos = document.querySelectorAll('[role="dialog"]')
    const ultimo = dialogos[dialogos.length - 1]
    const id = ultimo?.getAttribute('data-testid')
    if (id !== 'modal-foto-producto') return
    ev.preventDefault()
    ev.stopPropagation()
    verFoto = false
  }

  async function guardar(ev: SubmitEvent): Promise<void> {
    ev.preventDefault()
    ev.stopPropagation()
    if (guardando) return
    error = errorContenido = ok = null
    guardando = true
    // Grupo de precio elegido, creado o sacado en la ficha: se aplica primero y la ficha toma el precio y el costo del grupo.
    if (id !== null && grupoFicha?.haCambiado()) {
      const errorGrupo = await grupoFicha.guardar()
      const sinTocar = producto !== null && campos.precio === camposDesdeProducto(producto).precio && campos.costo === camposDesdeProducto(producto).costo
      try {
        const p = await productosApi.ver(id)
        if (sinTocar) {
          const c = camposDesdeProducto(p)
          campos.precio = c.precio
          campos.costo = c.costo
        }
        producto = p
        bloque?.reiniciar()
        grupo.version++
        versionHistorial++
      } catch (e) {
        error = mensajeError(e)
      }
      if (errorGrupo !== null) {
        error = errorGrupo
        guardando = false
        return
      }
    }
    // El costo que se guarda es el final (con los impuestos que sumó la API); espera el cálculo si está en curso.
    const costo = (await bloque?.costoAGuardar()) ?? { ok: true as const, costo: campos.costo }
    const r = costo.ok ? datosDesdeCampos({ ...campos, costo: costo.costo }) : { ok: false as const, error: costo.error }
    // RF-92: si al costo le faltaba sumar impuestos, la ficha recuerda el costo sin impuestos y cuáles se tildaron.
    if (r.ok && costo.ok && 'netoCentavos' in costo && costo.netoCentavos !== undefined && (costo.impuestosIds ?? []).length > 0) {
      r.datos.costoNetoCentavos = costo.netoCentavos
      r.datos.costoImpuestosIds = costo.impuestosIds
    }
    if (!r.ok) {
      guardando = false
      if ('campo' in r && r.campo === 'contenido') errorContenido = r.error
      else error = r.error
      return
    }
    // RN-21: solo el Dueño verificado manda `controla_stock`, y solo si cambió la casilla (en el alta no hay casilla).
    const marca = controlaStockAEnviar(vistaStock.casilla && id !== null && producto !== null, controlaMarca, producto?.controlaStock ?? false)
    if (marca !== undefined) r.datos.controlaStock = marca
    // CP-77: cambiar el precio o el costo de un producto agrupado cambia todo el grupo: se confirma antes.
    const antes = { precioCentavos: producto?.precioVentaCentavos ?? null, costoCentavos: producto?.costoCentavos ?? null }
    if (id !== null && necesitaConfirmarGrupo(producto?.grupoPrecio ?? null, antes, { precioCentavos: r.datos.precioVentaCentavos, costoCentavos: r.datos.costoCentavos })) {
      guardando = false
      grupo.pendiente = r.datos
      return
    }
    await enviar(r.datos, false)
  }

  /** Dar de baja pide confirmar; reactivar no. */
  function pedirCambioActivo(): void {
    if (cambiandoActivo || producto === null) return
    if (producto.activo) confirmandoBaja = true
    else void cambiarActivo()
  }

  /** Baja o reactivación: después solo se relee `activo`, sin pisar lo que se esté editando en la ficha. */
  async function cambiarActivo(): Promise<void> {
    if (id === null || producto === null || cambiandoActivo) return
    cambiandoActivo = true
    error = null
    try {
      if (producto.activo) await productosApi.baja(id)
      else await productosApi.reactivar(id)
      const p = await productosApi.ver(id)
      if (producto !== null) producto = { ...producto, activo: p.activo }
      grupo.version++
      alGuardado?.()
    } catch (e) {
      error = mensajeError(e)
    } finally {
      cambiandoActivo = false
      confirmandoBaja = false
    }
  }

  // «Vendiste… última compra…» (64be): solo el Dueño, en un producto guardado; sin backend queda sin mostrar.
  $effect(() => {
    const pid = id
    textoVentas = ''
    stockMinimo = ''
    if (variante !== 'panel' || pid === null || !esDueno) return
    let vigente = true
    crearClienteGestionPaneles()
      .ventasYUltimaCompra(pid)
      .then((t) => {
        if (vigente) textoVentas = t
      })
      .catch(() => {})
    return () => {
      vigente = false
    }
  })

  // El modal de la baja arranca con el foco en «Cancelar» (la acción que no rompe nada).
  $effect(() => {
    if (confirmandoBaja) cancelarBaja?.focus()
  })

  async function releerStock(): Promise<number> {
    const p = await productosApi.ver(id!)
    if (producto !== null) producto = { ...producto, stockMilesimas: p.stockMilesimas, controlaStockEfectivo: p.controlaStockEfectivo }
    return p.stockMilesimas ?? 0
  }

  const subPanel = $derived(
    id === null
      ? ''
      : [campos.marca.trim(), campos.contenido.trim() !== '' ? `${campos.contenido.trim()} ${campos.unidadContenido === 'ML' ? 'ml' : 'g'}` : '', rubro].filter((x) => x !== '').join(' · '),
  )

  onMount(() => anotarSinGuardar(() => vigia.sucio || (codigos?.haCambiado() ?? false) || (grupoFicha?.haCambiado() ?? false)))

  onMount(() => {
    void stockGlobal.cargar()
    if (id !== null) void cargar(id)
    else {
      campoCodigo?.focus()
      if (codigo.trim() !== '') void consultarEAN()
    }
  })
</script>

{#snippet estadoEAN()}
  <EstadoEAN consultando={ean.consultando} fuentes={fuentesEAN} aviso={ean.aviso} existenteId={ean.existenteId} {alAbrir} />
{/snippet}

{#snippet modalBaja()}
  {#if confirmandoBaja && producto !== null}
    <MarcoModal
      titulo="¿Dar de baja el producto?"
      onCerrar={() => (confirmandoBaja = false)}
      cerrarDeshabilitado={cambiandoActivo}
      ariaCerrar="Cerrar"
      tamano="max-w-[36em]"
      testid="modal-baja-producto"
      onkeydown={(ev) => {
        if (ev.key === 'Escape' && !cambiandoActivo) {
          ev.preventDefault()
          ev.stopPropagation()
          confirmandoBaja = false
        }
      }}
    >
      <p class="m-0 text-[1.125em] font-bold">«{producto.nombre}» deja de aparecer en la caja y en las listas.</p>
      <p class="nota-modal">No se borra nada: lo podés reactivar cuando quieras.</p>
      {#snippet pie()}
        <button bind:this={cancelarBaja} type="button" class="boton-secundario" data-testid="baja-cancelar" disabled={cambiandoActivo} onclick={() => (confirmandoBaja = false)}>Cancelar</button>
        <button type="button" class="boton-peligro" data-testid="baja-confirmar" disabled={cambiandoActivo} onclick={() => void cambiarActivo()}>{cambiandoActivo ? 'Dando de baja…' : 'Dar de baja'}</button>
      {/snippet}
    </MarcoModal>
  {/if}
{/snippet}

<svelte:window onkeydowncapture={alEscapeVentana} />
{#if errorCarga !== null}
  <AvisoGestion tono="error" texto={errorCarga} testid="producto-error-carga">
    {#snippet accion()}
      <button type="button" class="boton-fila border-current bg-superficie font-bold text-current" onclick={alCerrar}>{textoVolver}</button>
    {/snippet}
  </AvisoGestion>
{:else if variante === 'panel'}
  <PanelFicha etiqueta="Ficha del producto" titulo={titulo} idTitulo="titulo-producto" sub={subPanel} testid="ficha-panel">
    {#snippet icono()}
      {@const vista = id === null ? foto.vista : (producto?.fotoUrl ?? null)}
      {@const cr = clasesRubro(rubro)}
      <button
        type="button"
        class="relative flex-none border-0 bg-transparent p-0"
        aria-label={id === null ? (foto.sugerida && !foto.sugeridaElegida ? 'Foto sugerida: tocá para usarla o cambiarla' : 'Agregar foto') : 'Cambiar foto'}
        title="Foto del producto"
        data-testid="foto-abrir"
        onclick={() => (verFoto = true)}
      >
        <span class="flex size-[3.5em] items-center justify-center overflow-hidden rounded-[0.75em] {vista ? cr.tinte : `border-2 border-dashed ${foto.sugerida && !foto.sugeridaElegida ? 'border-marca' : 'border-borde-fuerte'} bg-suave text-tinta-3`}">
          {#if vista}
            <img src={vista} alt="" class="size-full object-cover" />
          {:else}
            <svg class="size-[1.75em]" aria-hidden="true" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M4 8h3l2-3h6l2 3h3v11H4zM12 13m-3.5 0a3.5 3.5 0 1 0 7 0a3.5 3.5 0 1 0-7 0" /></svg>
          {/if}
        </span>
        {#if id === null && foto.sugerida && !foto.sugeridaElegida}
          <span class="absolute bottom-[-0.5em] left-1/2 h-[1.125em] -translate-x-1/2 rounded-full bg-marca px-[0.375em] text-[0.6875em] leading-[1.6364] font-bold whitespace-nowrap text-white">Sugerida</span>
        {/if}
      </button>
    {/snippet}
    {#snippet acciones()}
      {#if soloLectura}
        {#if id !== null}
          <button type="button" class="boton-fila !h-[2.75em] !text-[0.9375em] !font-bold" onclick={() => pedirEtiquetasDeProductos([id!])}>Imprimir etiqueta</button>
        {/if}
      {:else}
        {#if id !== null && producto !== null}
          <MenuMas
            soloIcono
            texto="Opciones del producto"
            testid="ficha-mas"
            items={[
              { id: 'etiqueta', texto: 'Imprimir etiqueta', onElegir: () => pedirEtiquetasDeProductos([id!]) },
              { id: 'foto', texto: 'Foto del producto', onElegir: () => (verFoto = true) },
              { id: 'baja', texto: producto.activo ? 'Dar de baja' : 'Reactivar', peligro: producto.activo, onElegir: () => pedirCambioActivo() },
            ]}
          />
        {/if}
        <button type="submit" form="form-producto" class="boton-gestion-primario !h-[2.75em] !px-[1.25em] !text-[1em]" disabled={guardando}>{guardando ? 'Guardando…' : 'Guardar'}</button>
      {/if}
    {/snippet}
    {#snippet subCustom()}
      <p class="m-0 mt-[0.125em] flex min-w-0 items-center gap-[0.5em] text-[0.875em] leading-[1.3571] text-tinta-2">
        {#if producto?.notaVencimiento}<span class="insignia insignia-aviso min-w-0 max-w-full truncate !py-0" data-testid="insignia-nota-vencimiento" title={producto.notaVencimiento}>! {producto.notaVencimiento}</span>{/if}
        <span class="truncate">{subPanel}</span>
      </p>
    {/snippet}
    <div class="min-h-0 flex-1 overflow-y-auto px-[1.125em] pt-[0.5em] pb-[0.5em]">
      {#if !verFoto}<AvisosFicha bind:error bind:ok bind:avisoFoto />{/if}
      {#if avisoPendiente}<AvisoGestion tono="aviso" texto={avisoPendiente} testid="aviso-pendiente" onCerrar={() => (avisoPendiente = null)} />{/if}
      <form id="form-producto" aria-labelledby="titulo-producto" use:vigia.vigilar onsubmit={(ev) => void guardar(ev)}>
        <CamposPanelProducto
          bind:campos bind:codigo bind:campoCodigo bind:campoNombre bind:bloque bind:codigos bind:grupoFicha bind:nota bind:stockInicial bind:notaInicial bind:stockMinimo {textoVentas}
          {id} {producto} {categorias} {proveedores} {rubro} {productosApi} {gruposApi} tipos={TIPOS}
          {verCosto} {soloLectura} {guardando} {errorContenido} {hayEstadoEAN} {estadoEAN}
          consultarEAN={() => void consultarEAN()}
          grupoAlta={grupo.alta}
          alElegirGrupoAlta={elegirGrupoAlta}
          alCambiarGrupo={() => void recargarPorGrupo()}
          alErrorGrupo={(m) => (error = m)}
          hermanos={grupo.detalle?.productos ?? null}
          alGuardarNota={(p) => producto && (producto = { ...producto, notaVencimiento: p.notaVencimiento })}
          alBorrarErrorContenido={() => (errorContenido = null)}
          {vistaStock}
          controla={controlaMarca}
          onControla={(v) => (controlaMarca = v)}
          onAjustar={() => (ajustando = true)}
          {versionHistorial}
        />
      </form>
    </div>
  </PanelFicha>
  {@render modalBaja()}
  {#if verFoto}
    <MarcoModal titulo="Foto del producto" onCerrar={() => (verFoto = false)} tamano="h-auto max-w-[34em]" ariaCerrar="Cerrar" testid="modal-foto-producto">
      <!-- Los avisos de la foto se ven acá (la ficha queda tapada por la ventana). -->
      <AvisosFicha bind:error bind:ok bind:avisoFoto />
      <div class="flex justify-center">
        {#if id === null}
          <FotoProducto
            sinMarco
            productoId={null}
            fotoUrl={foto.vista}
            {esDueno}
            alCambiar={() => {}}
            alAviso={(a) => (avisoFoto = a)}
            alElegirDiferida={(f, v) => foto.elegirDiferida(f, v)}
            sugerida={foto.sugerida}
            sugeridaElegida={foto.sugeridaElegida}
            atribucion={foto.sugeridaElegida ? foto.sugerida : null}
            alUsarSugerida={() => foto.usarSugerida()}
          />
        {:else if producto !== null}
          <FotoProducto
            sinMarco
            productoId={id}
            fotoUrl={producto.fotoUrl}
            {esDueno}
            atribucion={producto.fotoAtribucion ?? null}
            alCambiar={(u, conserva) => {
              if (producto) producto = { ...producto, fotoUrl: u, fotoAtribucion: conserva ? (producto.fotoAtribucion ?? null) : null }
              alGuardado?.()
            }}
            alAviso={(a) => (avisoFoto = a)}
          />
        {/if}
      </div>
    </MarcoModal>
  {/if}
  {#if ajustando && id !== null && producto !== null}
    <ModalAjustarStock
      productoId={id}
      nombre={producto.nombre}
      pesable={producto.tipo === 'PESABLE'}
      stockActualMilesimas={producto.stockMilesimas ?? 0}
      releerStock={releerStock}
      onCerrar={() => (ajustando = false)}
      onHecho={() => {
        ajustando = false
        void releerStock().catch(() => {})
      }}
    />
  {/if}
  {#if grupo.pendiente !== null && producto?.grupoPrecio}
    {@const datos = grupo.pendiente}
    <ModalConfirmarGrupo
      nombreGrupo={producto.grupoPrecio.nombre}
      cantidad={producto.grupoPrecio.cantidadProductos}
      nuevoPrecioCentavos={datos.precioVentaCentavos !== producto.precioVentaCentavos ? datos.precioVentaCentavos : null}
      nuevoCostoCentavos={datos.costoCentavos !== producto.costoCentavos ? datos.costoCentavos : null}
      filas={(grupo.detalle?.productos ?? []).map((h) => ({ id: h.id, nombre: h.nombre, codigo: h.codigoPrincipal, antesCentavos: h.precioVentaCentavos, antesCostoCentavos: h.costoCentavos }))}
      alConfirmar={() => void enviar(datos, true)}
      alCancelar={() => (grupo.pendiente = null)}
      ocupado={guardando}
    />
  {/if}
{:else if variante === 'pagina'}
  {@render modalBaja()}
  <CabeceraFichaProducto {titulo} {id} {producto} {soloLectura} {guardando} {textoVolver} {alCerrar} />
  <AvisosFicha bind:error bind:ok bind:avisoFoto />
  <div class="flex min-h-0 flex-1 gap-[1em]">
    <form id="form-producto" class="tarjeta-gestion min-h-0 min-w-0 flex-1 overflow-y-auto" aria-labelledby="titulo-producto" use:vigia.vigilar onsubmit={(ev) => void guardar(ev)}>
      <CamposFichaProducto
        bind:campos bind:codigo bind:campoCodigo bind:campoNombre bind:bloque bind:codigos bind:nota
        {id} {producto} {categorias} {proveedores} {rubro} {productosApi} {gruposApi} tipos={TIPOS}
        {verCosto} {soloLectura} {guardando} {errorContenido} {hayEstadoEAN} {estadoEAN}
        consultarEAN={() => void consultarEAN()}
        grupoAlta={grupo.alta}
        alElegirGrupoAlta={elegirGrupoAlta}
        alCambiarGrupo={() => void recargarPorGrupo()}
        alErrorGrupo={(m) => (error = m)}
        hermanos={grupo.detalle?.productos ?? null}
        alGuardarNota={(p) => producto && (producto = { ...producto, notaVencimiento: p.notaVencimiento })}
        alCambiarActivo={pedirCambioActivo}
        alBorrarErrorContenido={() => (errorContenido = null)}
      />
    </form>
    <ColumnaFichaProducto
      {id}
      {producto}
      {esDueno}
      puedeVerHistorial={esDueno}
      {productosApi}
      {versionHistorial}
      {vistaStock}
      controla={controlaMarca}
      onControla={(v) => (controlaMarca = v)}
      alStock={(p) => producto && (producto = { ...producto, stockMilesimas: p.stockMilesimas, controlaStockEfectivo: p.controlaStockEfectivo })}
      {foto}
      alCambiarFoto={(u, conserva) => {
        // Una foto propia (o ninguna) ya no lleva la atribución; quitar el fondo la conserva (RF-12).
        if (producto) producto = { ...producto, fotoUrl: u, fotoAtribucion: conserva ? (producto.fotoAtribucion ?? null) : null }
      }}
      alAvisoFoto={(a) => (avisoFoto = a)}
    />
  </div>
  {#if grupo.pendiente !== null && producto?.grupoPrecio}
    {@const datos = grupo.pendiente}
    <ModalConfirmarGrupo
      nombreGrupo={producto.grupoPrecio.nombre}
      cantidad={producto.grupoPrecio.cantidadProductos}
      nuevoPrecioCentavos={datos.precioVentaCentavos !== producto.precioVentaCentavos ? datos.precioVentaCentavos : null}
      nuevoCostoCentavos={datos.costoCentavos !== producto.costoCentavos ? datos.costoCentavos : null}
      filas={(grupo.detalle?.productos ?? []).map((h) => ({ id: h.id, nombre: h.nombre, codigo: h.codigoPrincipal, antesCentavos: h.precioVentaCentavos, antesCostoCentavos: h.costoCentavos }))}
      alConfirmar={() => void enviar(datos, true)}
      alCancelar={() => (grupo.pendiente = null)}
      ocupado={guardando}
    />
  {/if}
{:else}
  <MarcoModal titulo="Nuevo producto" onCerrar={alCerrar} tamano="h-[38.75em] max-w-[61.25em]" ariaCerrar={textoVolver} {testid}>
    <form id="form-producto-modal" class="contents" onsubmit={(ev) => void guardar(ev)}>
      <AvisosFicha bind:error bind:ok bind:avisoFoto />
      <CamposModalProducto
        bind:campos bind:codigo bind:campoCodigo bind:campoNombre bind:bloque
        {categorias} {proveedores} {productosApi} {verCosto} tipos={TIPOS} {hayEstadoEAN} {estadoEAN}
        consultarEAN={() => void consultarEAN()}
      />
    </form>
    {#snippet pie()}
      <button type="submit" form="form-producto-modal" class="boton-primario" disabled={guardando}>{guardando ? 'Guardando…' : 'Guardar'}</button>
    {/snippet}
  </MarcoModal>
{/if}
