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
  import { rubroDeCategoria } from '../../lib/productosVista'
  import type { Categoria, ClienteProductos, DatosProducto, Producto, Rubro, TipoProducto } from '../../lib/productosApi'
  import type { Proveedor } from '../../lib/proveedores'
  import { controlaStockAEnviar, vistaFilaStock } from '../../lib/stockFicha'
  import { operador } from '../../stores/operador.svelte'
  import { api } from '../../stores/sesion.svelte'
  import { stockGlobal } from '../../stores/stockGlobal.svelte'
  import MarcoModal from '../marco/MarcoModal.svelte'
  import AvisosFicha from './AvisosFicha.svelte'
  import BloquePrecioProducto from './BloquePrecioProducto.svelte'
  import CabeceraFichaProducto from './CabeceraFichaProducto.svelte'
  import CamposFichaProducto from './CamposFichaProducto.svelte'
  import CamposModalProducto from './CamposModalProducto.svelte'
  import CodigosProducto from './CodigosProducto.svelte'
  import ColumnaFichaProducto from './ColumnaFichaProducto.svelte'
  import EstadoEAN from './EstadoEAN.svelte'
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
    /** 'pagina' (pantalla de Productos, con cabecera e historial) o 'modal' (alta desde Cargar compra). */
    variante?: 'pagina' | 'modal'
    /** data-testid del modal. */
    testid?: string
    /** Para mostrar el rubro fijo de la categoría. */
    rubros?: Rubro[]
  }
  let { productoId, codigoInicial = '', categorias, proveedores, productosApi, eanApi, alAbrir, alCerrar, alCrear, textoVolver = 'Volver a la lista', variante = 'modal', testid, rubros = [] }: Props = $props()


  const TIPOS: readonly { id: TipoProducto; nombre: string }[] = [
    { id: 'NORMAL', nombre: 'Por unidad' },
    { id: 'PESABLE', nombre: 'Pesable (por kg)' },
    { id: 'PRECIO_LIBRE', nombre: 'Precio libre' },
  ]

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
  let versionHistorial = $state(0)
  /** Aviso de la tarjeta «Foto» (RF-56), arriba de la ficha, con ✕. */
  let avisoFoto = $state<AvisoFoto | null>(null)
  /** Casilla «Controlar stock» (RF-19): sale del producto guardado y viaja solo si el Dueño verificado la cambió. */
  let controlaMarca = $state(false)
  let campoCodigo = $state<HTMLInputElement>()
  let campoNombre = $state<HTMLInputElement>()
  let bloque = $state<ReturnType<typeof BloquePrecioProducto>>()
  let codigos = $state<ReturnType<typeof CodigosProducto>>()
  let nota = $state<ReturnType<typeof NotaVencimiento>>()

  const gruposApi = crearClienteGruposPrecio(api)
  const grupo = new FichaGrupo(gruposApi)
  const foto = new FotoAlta()
  // svelte-ignore state_referenced_locally
  const ean = new ConsultaEAN(eanApi, foto)
  const fotos = crearClienteFotos(api)
  const esDueno = $derived(operador.estado.rol === 'DUENO')
  // RN-21: la ficha del Cajero (o sin cargar el operador) es de solo lectura y sin costos ni márgenes (POST/PUT exigen costo: no podría guardar).
  const soloLectura = $derived(variante === 'pagina' && !esDueno)
  // RN-21: el costo, los impuestos y el margen son solo del Dueño; el cálculo lo hace la API (BloquePrecioProducto).
  const verCosto = $derived(puedeSumarImpuestos(operador.estado.rol) && !soloLectura)
  const rubro = $derived(rubroDeCategoria(campos.categoriaId, categorias, rubros))
  const titulo = $derived(id === null ? 'Nuevo producto' : (producto?.nombre ?? 'Producto'))
  const fuentesEAN = $derived(indicadoresFuente(ean.origen, { nombre: campos.nombre, marca: campos.marca }))
  const hayEstadoEAN = $derived(ean.consultando || fuentesEAN.length > 0 || ean.aviso !== null || ean.existenteId !== null)
  const grupoId = $derived(producto?.grupoPrecio?.id ?? null)
  const vistaStock = $derived(
    vistaFilaStock({ global: variante === 'pagina' && stockGlobal.activo, producto: variante === 'pagina' ? producto : null, categorias, duenoVerificado: variante === 'pagina' && operador.duenoVerificado }),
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
      error = mensajeError(e)
    }
  }

  // El detalle del grupo (hermanos con código y precio) es del Dueño: alimenta el aviso ámbar y la confirmación (CP-77).
  $effect(() => grupo.seguir(grupoId, esDueno && variante === 'pagina'))

  /** El servidor cambió el grupo del producto (sumar, crear, sacar): se relee y la ficha toma el precio y el costo nuevos. */
  async function recargarPorGrupo(): Promise<void> {
    if (id === null) return
    try {
      const p = await productosApi.ver(id)
      const c = camposDesdeProducto(p)
      producto = p
      campos.precio = c.precio
      campos.costo = c.costo
      bloque?.reiniciar()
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

  /** Lectura del lector: en el alta llena el código y consulta; en la edición va a "Agregar código". */
  export function recibirLectura(c: string): void {
    if (id !== null) {
      codigos?.recibirLectura(c)
      return
    }
    codigo = c
    void consultarEAN()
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
        // Después del código: así la lista de códigos ya lo trae al aparecer.
        producto = creado
        id = creado.id
        ok = 'Producto guardado.'
        alCrear?.(creado, error === null)
      } else {
        producto = await productosApi.modificar(id, confirmarGrupo ? { ...datos, confirmarGrupo: true } : datos)
        controlaMarca = producto.controlaStock
        campos = camposDesdeProducto(producto)
        ok = 'Cambios guardados.'
        // La nota de vencimiento va con el «Guardar» general (el Dueño no tiene botón propio); si falla, el error queda en su campo.
        if (esDueno && nota && !(await nota.guardarSiCambio())) ok = null
        if (confirmarGrupo) grupo.version++
      }
      bloque?.reiniciar()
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

  async function guardar(ev: SubmitEvent): Promise<void> {
    ev.preventDefault()
    ev.stopPropagation()
    if (guardando) return
    error = errorContenido = ok = null
    guardando = true
    // El costo que se guarda es el final (con los impuestos que sumó la API); espera el cálculo si está en curso.
    const costo = (await bloque?.costoAGuardar()) ?? { ok: true as const, costo: campos.costo }
    const r = costo.ok ? datosDesdeCampos({ ...campos, costo: costo.costo }) : { ok: false as const, error: costo.error }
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

  async function cambiarActivo(): Promise<void> {
    if (id === null || producto === null) return
    error = null
    try {
      if (producto.activo) await productosApi.baja(id)
      else await productosApi.reactivar(id)
      await cargar(id)
      grupo.version++
    } catch (e) {
      error = mensajeError(e)
    }
  }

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

{#if variante === 'pagina'}
  <CabeceraFichaProducto {titulo} {id} {producto} {soloLectura} {guardando} {textoVolver} {alCerrar} />
  <AvisosFicha bind:error bind:ok bind:avisoFoto />
  <div class="flex min-h-0 flex-1 gap-[1em]">
    <form id="form-producto" class="tarjeta-gestion min-h-0 min-w-0 flex-1 overflow-y-auto" aria-labelledby="titulo-producto" onsubmit={(ev) => void guardar(ev)}>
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
        alCambiarActivo={() => void cambiarActivo()}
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
