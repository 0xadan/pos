<script lang="ts">
  // Alta y edición de producto (RF-12, RF-40, CP-13). T-DIS-06 carril A: como el lienzo ProductoFicha y los
  // bocetos ProductoAlta y ProductoFichaPesable. Variante 'pagina' (#/productos/<id> y #/productos/nuevo): h1
  // con el nombre y miga «Productos › Ficha», «Volver a la lista», «Imprimir etiqueta» y «Guardar» en la cabecera,
  // formulario a la izquierda e historial de 300 px a la derecha; códigos como chips; «Dar de baja» al pie.
  // Variante 'modal' (Cargar compra, boceto CompraNuevoProducto; relevamiento completo 68): el modal entero con un
  // solo título, formulario plano en filas de tres (código y nombre; marca, categoría y proveedor; referencia y
  // tipo; costo, precio y «Calcular…»), la ✕ «Volver a la compra» y el pie «Guardar» siempre visible.
  // Rubro fijo por la categoría (2.7) y tipo en un segmentado de tres (2.10). En el alta, el código
  // de barras (tipeado o leído con el lector) consulta el EAN con Enter:
  // rellena solo los campos vacíos, atribuye a Open Food Facts si el dato vino
  // de ahí y deja el foco en costo. Sin conexión, aviso suave y se guarda
  // igual. «Calcular» pide el precio sugerido al backend (costo + margen,
  // redondeado hacia arriba al múltiplo) con el «Margen %» de al lado, que arranca
  // con el de la categoría y se puede cambiar (T-DIS-13). Plan T-PC1-20, tanda C.
  // «Sumar impuestos» se despliega dentro del formulario, debajo del costo (T-DIS-13).
  import { onMount, tick } from 'svelte'
  import { ErrorApi, MENSAJE_GENERICO, MENSAJE_SIN_CONEXION } from '../../lib/api'
  import { centavosAEntrada } from '../../lib/dinero'
  import { ATRIBUCION_OFF, URL_OFF, rellenarDesdeEAN, type ClienteEAN } from '../../lib/ean'
  import type { ClienteEtiquetas } from '../../lib/etiquetasApi'
  import {
    CAMPOS_VACIOS,
    MENSAJE_CONTENIDO_INVALIDO,
    camposDesdeProducto,
    centavosDeCampo,
    datosDesdeCampos,
    margenInicialDeCategoria,
    pedidoSugerencia,
    puedeSumarImpuestos,
    textoSugerencia,
    type CamposProducto,
  } from '../../lib/formProducto'
  import {
    crearClienteCostoImpuestos,
    estadoInicial,
    textoDesglose,
    type EstadoCosto,
    type LineaCosto,
    type PreferenciaImpuestos,
    type ResultadoCosto,
  } from '../../lib/costoImpuestos'
  import type { Categoria, ClienteProductos, Producto, Rubro, TipoProducto } from '../../lib/productosApi'
  import { crearClienteProveedores, type Proveedor } from '../../lib/proveedores'
  import { rubroDeCategoria } from '../../lib/productosVista'
  import AvisoGestion from '../gestion/AvisoGestion.svelte'
  import CabeceraGestion from '../gestion/CabeceraGestion.svelte'
  import CampoGestion from '../gestion/CampoGestion.svelte'
  import Desplegable from '../gestion/Desplegable.svelte'
  import MarcoModal from '../marco/MarcoModal.svelte'
  import Segmentado from '../marco/Segmentado.svelte'
  import CampoConUnidad from './CampoConUnidad.svelte'
  import CodigosProducto from './CodigosProducto.svelte'
  import { operador } from '../../stores/operador.svelte'
  import { api } from '../../stores/sesion.svelte'
  import BloqueCostoImpuestos, { type CostoCalculado } from '../costo/BloqueCostoImpuestos.svelte'
  import HistorialPrecio from './HistorialPrecio.svelte'
  import FotoProducto from './FotoProducto.svelte'
  import NotaVencimiento from './NotaVencimiento.svelte'
  import { partirAviso, type AvisoFoto } from '../../lib/fotoProducto'
  import { controlaStockAEnviar, vistaFilaStock } from '../../lib/stockFicha'
  import { stockGlobal } from '../../stores/stockGlobal.svelte'
  import FilaStock from './FilaStock.svelte'
  import ModalAjustarStock from './ModalAjustarStock.svelte'

  interface Props {
    productoId: number | null
    codigoInicial?: string
    categorias: Categoria[]
    proveedores: Proveedor[]
    productosApi: ClienteProductos
    eanApi: ClienteEAN
    etiquetasApi: ClienteEtiquetas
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
    /** La cola de etiquetas cambió (contador «Etiquetas · N»). */
    alCambiarEtiquetas?: () => void
  }
  let {
    productoId,
    codigoInicial = '',
    categorias,
    proveedores,
    productosApi,
    eanApi,
    etiquetasApi,
    alAbrir,
    alCerrar,
    alCrear,
    textoVolver = 'Volver a la lista',
    variante = 'modal',
    testid,
    rubros = [],
    alCambiarEtiquetas,
  }: Props = $props()

  /** Campo de los modales de la caja: 56 alto, padding 0 18 + 2 nativos del input, radio 12, texto 20 (boceto CompraNuevoProducto). */
  const CAMPO_MODAL = 'campo-chico h-[2.8em] px-[1em]'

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
  let consultando = $state(false)
  let atribucionOFF = $state(false)
  let avisoEAN = $state<string | null>(null)
  let existenteId = $state<number | null>(null)
  let guardando = $state(false)
  let error = $state<string | null>(null)
  /** Error del campo «Contenido neto» (RF-16): el del cliente o el 400 del contrato. */
  let errorContenido = $state<string | null>(null)
  let ok = $state<string | null>(null)
  let sugerencia = $state<string | null>(null)
  let versionHistorial = $state(0)
  /** Aviso de la tarjeta «Foto» (RF-56): error o info, arriba de la ficha, con ✕. */
  let avisoFoto = $state<AvisoFoto | null>(null)
  let consulta = 0
  /** Casilla «Controlar stock» (RF-19): sale del producto guardado y viaja solo si el Dueño verificado la cambió. */
  let controlaMarca = $state(false)
  let ajustandoStock = $state(false)

  let campoCodigo = $state<HTMLInputElement>()
  let campoNombre = $state<HTMLInputElement>()
  let campoCosto = $state<HTMLInputElement>()
  let codigos = $state<ReturnType<typeof CodigosProducto>>()

  // RN-21: la ficha del Cajero (o sin cargar el operador) es de solo lectura y sin costos ni márgenes (POST/PUT exigen costo: no podría guardar).
  const soloLectura = $derived(variante === 'pagina' && operador.estado.rol !== 'DUENO')
  // El historial se pide solo con el Dueño ya cargado: al recargar en la ficha el rol todavía es null y el GET daría 403.
  const puedeVerHistorial = $derived(operador.estado.rol === 'DUENO')
  const costoCentavos = $derived(centavosDeCampo(campos.costo))
  const rubro = $derived(rubroDeCategoria(campos.categoriaId, categorias, rubros))
  const vistaStock = $derived(
    variante === 'pagina'
      ? vistaFilaStock({ global: stockGlobal.activo, producto, categorias, duenoVerificado: operador.duenoVerificado })
      : vistaFilaStock({ global: false, producto: null, categorias, duenoVerificado: false }),
  )
  const titulo = $derived(id === null ? 'Nuevo producto' : (producto?.nombre ?? 'Producto'))
  let imprimiendo = $state(false)
  // RF-92 (RN-21): «Sumar impuestos» y los costos son solo del Dueño. El cálculo lo hace la API; el bloque que se
  // despliega debajo del costo deja el costo final en el campo Costo y la ficha muestra el desglose hasta guardar.
  const puedeSumar = $derived(puedeSumarImpuestos(operador.estado.rol))
  const costoApi = crearClienteCostoImpuestos(api)
  const proveedoresApi = crearClienteProveedores(api)
  interface CostoAplicado {
    costoCentavos: number
    linea: LineaCosto
    resultado: ResultadoCosto
  }
  let impuestosAbierto = $state(false)
  let estadoCosto = $state<EstadoCosto>(estadoInicial({ preferencia: null, productoExistente: false }))
  let notaCosto = $state<string | null>(null)
  /** Proveedor con el que se armó el estado del bloque; undefined = todavía no se abrió. */
  let proveedorDelEstado: number | null | undefined = undefined
  let costoAplicado = $state<CostoAplicado | null>(null)
  let fichasProveedor: Promise<Map<number, PreferenciaImpuestos>> | null = null
  /** Renglón «Costo final: $1.200 + IVA 21 % ($252) + …» mientras el campo Costo siga siendo el que se calculó. */
  const desgloseAplicado = $derived(
    costoAplicado && costoCentavos === costoAplicado.costoCentavos ? textoDesglose(costoAplicado.linea, costoAplicado.resultado) : null,
  )
  // «Margen %» de «Calcular» (RF-40, T-DIS-13): arranca con el de la categoría elegida y se puede cambiar.
  // Derivado escribible: al cambiar la categoría vuelve a su margen; lo tipeado vale hasta entonces.
  let margenCalculo = $derived(margenInicialDeCategoria(campos.categoriaId, categorias))
  const pedidoPrecio = $derived(pedidoSugerencia({ tipo: campos.tipo, costoCentavos, categoriaId: campos.categoriaId, margen: margenCalculo }))
  const puedeSugerir = $derived(pedidoPrecio !== null && pedidoPrecio.ok)
  const errorMargen = $derived(pedidoPrecio !== null && !pedidoPrecio.ok ? pedidoPrecio.error : null)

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

  /** Preferencia de impuestos del proveedor elegido (una sola lectura por formulario); sin dato, null. */
  async function preferenciaDe(proveedorId: number | null): Promise<PreferenciaImpuestos | null> {
    if (proveedorId === null) return null
    fichasProveedor ??= proveedoresApi.listarFichas(false).then(
      (l) => new Map(l.map((f) => [f.id, { costoSinImpuestos: f.costoSinImpuestos, ivaPb: f.ivaPb, otrosImpuestosPb: f.otrosImpuestosPb }])),
      () => new Map<number, PreferenciaImpuestos>(),
    )
    return (await fichasProveedor).get(proveedorId) ?? null
  }

  /** Despliega «Sumar impuestos»: la primera vez (o si cambió el proveedor sin precio tipeado) arranca como pasa los precios el proveedor. */
  async function alternarImpuestos(): Promise<void> {
    if (impuestosAbierto) {
      impuestosAbierto = false
      return
    }
    const prov = campos.proveedorId
    if (proveedorDelEstado === undefined || (proveedorDelEstado !== prov && estadoCosto.neto.trim() === '')) {
      const pref = await preferenciaDe(prov)
      const p = proveedores.find((x) => x.id === prov)
      // El costo cargado es el final (hueco 11): el precio del proveedor arranca vacío y, con un producto
      // existente, en «Ya es el precio final».
      estadoCosto = estadoInicial({ preferencia: pref, productoExistente: id !== null })
      notaCosto = pref?.costoSinImpuestos && p ? `Así pasa los precios ${p.nombre}. Podés cambiarlo para este costo.` : null
      proveedorDelEstado = prov
    }
    impuestosAbierto = true
  }

  function costoCalculado(c: CostoCalculado): void {
    campos.costo = c.costoCampo
    costoAplicado = { costoCentavos: c.costoCentavos, linea: c.linea, resultado: c.resultado }
  }

  async function consultarEAN(): Promise<void> {
    const c = codigo.trim()
    if (c === '' || id !== null) return
    const mia = ++consulta
    consultando = true
    avisoEAN = null
    atribucionOFF = false
    existenteId = null
    error = null
    try {
      const r = await eanApi.consultar(c)
      if (mia !== consulta) return
      const rel = rellenarDesdeEAN({ nombre: campos.nombre, marca: campos.marca }, r)
      campos.nombre = rel.campos.nombre
      campos.marca = rel.campos.marca
      atribucionOFF = rel.atribucionOFF
      existenteId = rel.productoExistenteId
      avisoEAN =
        rel.aviso ??
        (r.estado === 'no_encontrado' && rel.rellenados.length === 0 ? 'No encontramos datos de ese código. Cargalos a mano.' : null)
      await tick()
      ;(rel.foco === 'costo' ? campoCosto : campoNombre)?.focus()
    } catch (e) {
      if (mia === consulta) error = mensajeError(e)
    } finally {
      if (mia === consulta) consultando = false
    }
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

  async function sugerirPrecio(): Promise<void> {
    const p = pedidoPrecio
    if (p === null || !p.ok) return
    error = null
    try {
      const s = await productosApi.precioSugerido(p.costoCentavos, p.categoriaId, p.margenPb)
      const texto = centavosAEntrada(s.precioCentavos)
      if (campos.tipo === 'PESABLE') campos.precioKg = texto
      else campos.precio = texto
      sugerencia = textoSugerencia(s.margenPb, s.multiploCentavos)
    } catch (e) {
      error = mensajeError(e)
    }
  }

  async function guardar(ev: SubmitEvent): Promise<void> {
    ev.preventDefault()
    ev.stopPropagation()
    if (guardando) return
    error = null
    errorContenido = null
    ok = null
    const r = datosDesdeCampos(campos)
    if (!r.ok) {
      if (r.campo === 'contenido') errorContenido = r.error
      else error = r.error
      return
    }
    guardando = true
    // RN-21: solo el Dueño verificado manda `controla_stock`, y solo si cambió la casilla (en el alta no hay casilla).
    const marca = controlaStockAEnviar(vistaStock.casilla && id !== null && producto !== null, controlaMarca, producto?.controlaStock ?? false)
    if (marca !== undefined) r.datos.controlaStock = marca
    try {
      if (id === null) {
        const p = await productosApi.crear(r.datos)
        const c = codigo.trim()
        if (c !== '') {
          try {
            await productosApi.agregarCodigo(p.id, { codigo: c, unidadesPorPack: 1, precioPackCentavos: null })
          } catch (e) {
            error = `El producto se guardó, pero el código no: ${mensajeError(e)}`
          }
        }
        // Después del código: así la lista de códigos ya lo trae al aparecer.
        producto = p
        id = p.id
        ok = 'Producto guardado.'
        alCrear?.(p, error === null)
      } else {
        producto = await productosApi.modificar(id, r.datos)
        controlaMarca = producto.controlaStock
        campos = camposDesdeProducto(producto)
        ok = 'Cambios guardados.'
      }
      costoAplicado = null
      impuestosAbierto = false
      proveedorDelEstado = undefined
      versionHistorial++
    } catch (e) {
      const m = mensajeError(e)
      // El 400 del contrato sobre el contenido va en su campo (artboard ProductoContenidoNetoError).
      if (m === MENSAJE_CONTENIDO_INVALIDO) errorContenido = m
      else error = m
    } finally {
      guardando = false
    }
  }

  /** Tras ajustar el stock: se relee el producto sin tocar lo que se esté editando. */
  async function stockAjustado(): Promise<void> {
    ajustandoStock = false
    if (id === null) return
    try {
      const p = await productosApi.ver(id)
      if (producto !== null) producto = { ...producto, stockMilesimas: p.stockMilesimas, controlaStockEfectivo: p.controlaStockEfectivo }
    } catch (e) {
      error = mensajeError(e)
    }
  }

  async function cambiarActivo(): Promise<void> {
    if (id === null || producto === null) return
    error = null
    try {
      if (producto.activo) await productosApi.baja(id)
      else await productosApi.reactivar(id)
      await cargar(id)
    } catch (e) {
      error = mensajeError(e)
    }
  }

  /** «Imprimir etiqueta» (2.3): la suma a la cola y la imprime; si la impresora falla, queda en la cola (ADR 0021). */
  async function imprimirEtiqueta(): Promise<void> {
    if (id === null || imprimiendo) return
    imprimiendo = true
    error = null
    ok = null
    let enCola = false
    try {
      const e = await etiquetasApi.agregarProducto(id)
      enCola = true
      const r = await etiquetasApi.imprimir([e.id])
      if (r.fallidaId !== null || r.impresas.length === 0) error = `${r.mensaje || 'La impresora no respondió.'} La etiqueta quedó en la cola.`
      else ok = 'Etiqueta impresa.'
    } catch (e) {
      // Si ya estaba en la cola, no se pierde: se imprime después desde «Etiquetas».
      error = enCola ? `No se pudo imprimir: ${mensajeError(e)} La etiqueta quedó en la cola.` : mensajeError(e)
    } finally {
      imprimiendo = false
      alCambiarEtiquetas?.()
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


{#snippet aviso()}
  {#if error}
    <AvisoGestion tono="error" texto={error} onCerrar={() => (error = null)} />
  {/if}
  {#if ok}
    <AvisoGestion tono="exito" texto={ok} onCerrar={() => (ok = null)} />
  {/if}
  {#if avisoFoto}
    {@const partes = partirAviso(avisoFoto.texto)}
    <AvisoGestion tono={avisoFoto.tono} texto={partes.fuerte} resto={partes.resto} testid="foto-aviso" onCerrar={() => (avisoFoto = null)} />
  {/if}
{/snippet}

{#snippet estadoEAN()}
  {#if consultando}<span class="text-tinta-2" role="status">Buscando datos…</span>{/if}
  {#if atribucionOFF}
    <a class="text-info-texto underline" href={URL_OFF} target="_blank" rel="noopener noreferrer">{ATRIBUCION_OFF}</a>
  {/if}
  {#if avisoEAN}<span class="font-semibold text-aviso-texto" role="status">{avisoEAN}</span>{/if}
  {#if existenteId !== null}
    <span class="flex items-center gap-[0.75em] font-semibold text-aviso-texto" role="status">
      Ese código ya es de un producto.
      <button type="button" class="boton-fila" onclick={() => existenteId !== null && alAbrir(existenteId)}>Abrirlo</button>
    </span>
  {/if}
{/snippet}

{#snippet calcular(enModal: boolean)}
  <!-- «Margen %» al lado de «Calcular» (RF-40, T-DIS-13). -->
  <div class="flex items-end gap-[0.5em]">
    <div class="flex {enModal ? 'w-[5.5em]' : 'w-[7.5em]'} min-w-0 flex-col">
      <label class="etiqueta-campo" for="prod-margen-calculo">Margen %</label>
      <CampoConUnidad id="prod-margen-calculo" bind:valor={margenCalculo} sufijo="%" modal={enModal} derecha />
    </div>
    <button
      type="button"
      class="boton-gestion {enModal ? 'h-[3.7333em] px-[1.0667em]' : ''}"
      data-testid="calcular-precio"
      disabled={!puedeSugerir}
      onclick={() => void sugerirPrecio()}>Calcular</button
    >
  </div>
{/snippet}

{#snippet avisoMargen()}
  {#if errorMargen}
    <p class="m-0 text-[0.875em] font-semibold text-error" role="alert" data-testid="margen-calculo-error">✕ {errorMargen}</p>
  {/if}
{/snippet}

{#snippet impuestos(enModal: boolean)}
  <BloqueCostoImpuestos
    bind:estado={estadoCosto}
    abierto={impuestosAbierto}
    cliente={costoApi}
    nota={notaCosto}
    modal={enModal}
    alAlternar={() => void alternarImpuestos()}
    alCosto={costoCalculado}
  />
{/snippet}

{#snippet desgloseCosto()}
  {#if desgloseAplicado}
    <p class="m-0 text-[0.875em] text-tinta-2" data-testid="costo-desglose-ficha">{desgloseAplicado}</p>
  {/if}
{/snippet}

{#snippet camposModal()}
  <!-- Boceto CompraNuevoProducto: filas de tres columnas, campos de 56 y texto 20, gap 14. -->
  <div class="grid grid-cols-3 gap-[0.875em]">
    <div class="flex min-w-0 flex-col">
      <label class="etiqueta-campo" for="prod-codigo">Código de barras</label>
      <input
        id="prod-codigo"
        bind:this={campoCodigo}
        bind:value={codigo}
        onkeydown={(ev) => {
          if (ev.key === 'Enter') {
            ev.preventDefault()
            void consultarEAN()
          }
        }}
        class="{CAMPO_MODAL} num"
        type="text"
        inputmode="numeric"
        autocomplete="off"
        spellcheck="false"
        placeholder="Escaneá o escribí y Enter"
      />
    </div>
    <div class="col-span-2 flex min-w-0 flex-col">
      <label class="etiqueta-campo" for="prod-nombre">Nombre</label>
      <input id="prod-nombre" bind:this={campoNombre} bind:value={campos.nombre} class={CAMPO_MODAL} type="text" autocomplete="off" maxlength="100" />
    </div>
  </div>
  {#if consultando || atribucionOFF || avisoEAN || existenteId !== null}
    <div class="flex flex-wrap items-center gap-[0.75em] text-[0.875em]">{@render estadoEAN()}</div>
  {/if}

  <div class="grid grid-cols-3 gap-[0.875em]">
    <div class="flex min-w-0 flex-col">
      <label class="etiqueta-campo" for="prod-marca">Marca</label>
      <input id="prod-marca" bind:value={campos.marca} class={CAMPO_MODAL} type="text" autocomplete="off" maxlength="60" />
    </div>
    <div class="flex min-w-0 flex-col">
      <label class="etiqueta-campo" for="prod-categoria">Categoría</label>
      <Desplegable
        id="prod-categoria"
        modal
        valor={campos.categoriaId === null ? '' : String(campos.categoriaId)}
        onchange={(v) => (campos.categoriaId = v === '' ? null : Number(v))}
      >
        <option value="">Elegí una</option>
        {#each categorias as c (c.id)}<option value={String(c.id)}>{c.nombre}</option>{/each}
      </Desplegable>
    </div>
    <div class="flex min-w-0 flex-col">
      <label class="etiqueta-campo" for="prod-proveedor">Proveedor</label>
      <Desplegable
        id="prod-proveedor"
        modal
        valor={campos.proveedorId === null ? '' : String(campos.proveedorId)}
        onchange={(v) => (campos.proveedorId = v === '' ? null : Number(v))}
      >
        <option value="">Sin proveedor</option>
        {#each proveedores as p (p.id)}<option value={String(p.id)}>{p.nombre}</option>{/each}
      </Desplegable>
    </div>
  </div>

  <div class="grid grid-cols-3 gap-[0.875em]">
    <div class="flex min-w-0 flex-col">
      <label class="etiqueta-campo" for="prod-referencia">Referencia</label>
      <input id="prod-referencia" bind:value={campos.referencia} class="{CAMPO_MODAL} num" type="text" inputmode="numeric" autocomplete="off" maxlength="20" />
    </div>
    <div class="col-span-2 flex min-w-0 flex-col">
      <span class="etiqueta-campo">Tipo</span>
      <Segmentado opciones={TIPOS} elegido={campos.tipo} etiqueta="Tipo de producto" testid="tipo-producto" onElegir={(t) => (campos.tipo = t)} />
    </div>
  </div>

  <div class="grid grid-cols-3 gap-[0.875em]">
    <div class="flex min-w-0 flex-col">
      <label class="etiqueta-campo" for="prod-costo">{campos.tipo === 'PESABLE' ? 'Costo por kg' : 'Costo'}</label>
      <CampoConUnidad id="prod-costo" bind:valor={campos.costo} bind:campo={campoCosto} placeholder="0" importe modal derecha />
    </div>
    {#if campos.tipo === 'PRECIO_LIBRE'}
      <div class="flex min-w-0 flex-col">
        <label class="etiqueta-campo" for="prod-generico">Código genérico (01 a 09)</label>
        <input id="prod-generico" bind:value={campos.codigoGenerico} class="{CAMPO_MODAL} num" type="text" inputmode="numeric" autocomplete="off" maxlength="2" />
      </div>
      <div class="flex min-w-0 flex-col">
        <label class="etiqueta-campo" for="prod-margen">Margen estimado (%)</label>
        <CampoConUnidad id="prod-margen" bind:valor={campos.margen} sufijo="%" modal derecha />
      </div>
    {:else if campos.tipo === 'PESABLE'}
      <!-- Pesable: el PLU ocupa el lugar de «Calcular…», que baja a su propio renglón sin rótulo, así todo entra en
           los 460 del cuerpo a 1366×768 sin desplazar (relevamiento completo 68). -->
      <div class="flex min-w-0 flex-col">
        <label class="etiqueta-campo" for="prod-preciokg">Precio por kg</label>
        <CampoConUnidad id="prod-preciokg" bind:valor={campos.precioKg} importe modal derecha />
      </div>
      <div class="flex min-w-0 flex-col">
        <label class="etiqueta-campo" for="prod-plu">PLU (100 a 399)</label>
        <input id="prod-plu" bind:value={campos.plu} class="{CAMPO_MODAL} num" type="text" inputmode="numeric" autocomplete="off" maxlength="3" />
      </div>
    {:else}
      <div class="flex min-w-0 flex-col">
        <label class="etiqueta-campo" for="prod-precio">Precio</label>
        <CampoConUnidad id="prod-precio" bind:valor={campos.precio} importe modal derecha />
      </div>
      <div class="flex min-w-0 items-end">{@render calcular(true)}</div>
    {/if}
  </div>
  {#if campos.tipo === 'PESABLE'}
    <div class="flex items-end gap-[0.75em]">
      {@render calcular(true)}
      {#if sugerencia}<span class="pb-[1em] text-[0.875em] text-tinta-2" role="status">{sugerencia}</span>{/if}
    </div>
  {:else if sugerencia && campos.tipo === 'NORMAL'}
    <p class="m-0 text-[0.875em] text-tinta-2" role="status">{sugerencia}</p>
  {/if}
  {@render avisoMargen()}
  <!-- Sin artboard para el alta desde la compra: «Sumar impuestos» se despliega debajo del costo (T-DIS-13). -->
  {#if puedeSumar}{@render impuestos(true)}{/if}
  {@render desgloseCosto()}
{/snippet}

{#snippet campos_()}
  {#if id === null}
    <div class="grid grid-cols-3 gap-[0.875em]">
      <CampoGestion etiqueta="Código de barras" para="prod-codigo">
        <input
          id="prod-codigo"
          bind:this={campoCodigo}
          bind:value={codigo}
          onkeydown={(ev) => {
            if (ev.key === 'Enter') {
              ev.preventDefault()
              void consultarEAN()
            }
          }}
          class="campo-gestion num"
          type="text"
          inputmode="numeric"
          autocomplete="off"
          spellcheck="false"
          placeholder="Escaneá o escribí y Enter"
        />
      </CampoGestion>
      <div class="col-span-2 flex flex-wrap items-end gap-[0.75em] pb-[0.875em] text-[0.875em]">
        {@render estadoEAN()}
      </div>
    </div>
  {/if}

  <div class="grid grid-cols-3 gap-[0.875em]">
    <div class="col-span-2">
      <CampoGestion etiqueta="Nombre" para="prod-nombre">
        <input id="prod-nombre" bind:this={campoNombre} bind:value={campos.nombre} class="campo-gestion" type="text" autocomplete="off" maxlength="100" />
      </CampoGestion>
    </div>
    <CampoGestion etiqueta="Marca" para="prod-marca">
      <input id="prod-marca" bind:value={campos.marca} class="campo-gestion" type="text" autocomplete="off" maxlength="60" />
    </CampoGestion>
  </div>

  {#if variante === 'pagina' && id !== null && campos.tipo !== 'PESABLE'}
    <CodigosProducto bind:this={codigos} productoId={id} {productosApi} />
  {/if}

  <div class="grid grid-cols-4 gap-[0.875em]">
    <CampoGestion etiqueta="Categoría" para="prod-categoria">
      <Desplegable
        id="prod-categoria"
        valor={campos.categoriaId === null ? '' : String(campos.categoriaId)}
        onchange={(v) => (campos.categoriaId = v === '' ? null : Number(v))}
      >
        <option value="">Elegí una</option>
        {#each categorias as c (c.id)}<option value={String(c.id)}>{c.nombre}</option>{/each}
      </Desplegable>
    </CampoGestion>
    <CampoGestion etiqueta="Rubro" para="prod-rubro">
      <input id="prod-rubro" class="campo-gestion bg-fondo text-tinta-2" readonly tabindex="-1" value={rubro === '' ? '—' : rubro} />
    </CampoGestion>
    <CampoGestion etiqueta="Proveedor" para="prod-proveedor">
      <Desplegable
        id="prod-proveedor"
        valor={campos.proveedorId === null ? '' : String(campos.proveedorId)}
        onchange={(v) => (campos.proveedorId = v === '' ? null : Number(v))}
      >
        <option value="">Sin proveedor</option>
        {#each proveedores as p (p.id)}<option value={String(p.id)}>{p.nombre}</option>{/each}
      </Desplegable>
    </CampoGestion>
    <CampoGestion etiqueta="Referencia" para="prod-referencia">
      <input id="prod-referencia" bind:value={campos.referencia} class="campo-gestion num" type="text" inputmode="numeric" autocomplete="off" maxlength="20" />
    </CampoGestion>
  </div>

  <div class="flex flex-col">
    <span class="etiqueta-campo">Tipo</span>
    <Segmentado opciones={TIPOS} elegido={campos.tipo} etiqueta="Tipo de producto" testid="tipo-producto" onElegir={(t) => (campos.tipo = t)} />
  </div>

  <div class="grid grid-cols-3 gap-[0.875em]">
    {#if !soloLectura}
      <CampoGestion etiqueta={campos.tipo === 'PESABLE' ? 'Costo por kg' : 'Costo'} para="prod-costo">
        <CampoConUnidad id="prod-costo" bind:valor={campos.costo} bind:campo={campoCosto} prefijo="$" placeholder="0" importe />
      </CampoGestion>
    {/if}
    {#if campos.tipo === 'NORMAL'}
      <CampoGestion etiqueta="Precio de venta" para="prod-precio">
        <CampoConUnidad id="prod-precio" bind:valor={campos.precio} prefijo="$" grande importe />
      </CampoGestion>
      {#if !soloLectura}
        <!-- RF-16: contenido neto para el precio por kg/l del cartel; unidad en desplegable (g por defecto). -->
        <CampoGestion
          etiqueta="Contenido neto (opcional)"
          para="prod-contenido"
          error={errorContenido ?? undefined}
          ayuda={campos.unidadContenido === 'ML' ? 'Para el precio por litro del cartel.' : 'Para el precio por kilo del cartel.'}
        >
          <div class="flex gap-[0.5em]">
            <input
              id="prod-contenido"
              bind:value={campos.contenido}
              oninput={() => (errorContenido = null)}
              class="campo-gestion num min-w-0 flex-1 text-right"
              type="text"
              inputmode="numeric"
              autocomplete="off"
              maxlength="9"
              aria-invalid={errorContenido ? 'true' : undefined}
              aria-describedby={errorContenido ? 'prod-contenido-error' : 'prod-contenido-ayuda'}
            />
            <div class="w-[5.75em] flex-none">
              <Desplegable id="prod-contenido-unidad" etiqueta="Unidad del contenido neto" bind:valor={campos.unidadContenido}>
                <option value="G">g</option>
                <option value="ML">ml</option>
              </Desplegable>
            </div>
          </div>
        </CampoGestion>
      {/if}
    {:else if campos.tipo === 'PESABLE'}
      <CampoGestion etiqueta="Precio por kg" para="prod-preciokg">
        <CampoConUnidad id="prod-preciokg" bind:valor={campos.precioKg} prefijo="$" grande importe />
      </CampoGestion>
      <CampoGestion etiqueta="PLU (100 a 399)" para="prod-plu">
        <input id="prod-plu" bind:value={campos.plu} class="campo-gestion num" type="text" inputmode="numeric" autocomplete="off" maxlength="3" />
      </CampoGestion>
    {:else}
      <CampoGestion etiqueta="Código genérico (01 a 09)" para="prod-generico">
        <input id="prod-generico" bind:value={campos.codigoGenerico} class="campo-gestion num" type="text" inputmode="numeric" autocomplete="off" maxlength="2" />
      </CampoGestion>
      {#if !soloLectura}
        <CampoGestion etiqueta="Margen estimado (%)" para="prod-margen">
          <CampoConUnidad id="prod-margen" bind:valor={campos.margen} sufijo="%" />
        </CampoGestion>
      {/if}
    {/if}
  </div>

  {#if !soloLectura}
    <!-- «Sumar impuestos» se despliega acá, debajo del costo (T-DIS-13). -->
    {#if puedeSumar}{@render impuestos(false)}{/if}
    {@render desgloseCosto()}
    {#if campos.tipo !== 'PRECIO_LIBRE'}
      <div class="flex flex-wrap items-end gap-[0.75em]">
        {@render calcular(false)}
        {#if sugerencia}<span class="pb-[1em] text-[0.875em] text-tinta-2" role="status">{sugerencia}</span>{/if}
      </div>
      {@render avisoMargen()}
    {/if}
  {/if}

  {#if variante === 'pagina'}
    <FilaStock vista={vistaStock} controla={controlaMarca} onControla={(v) => (controlaMarca = v)} onAjustar={() => (ajustandoStock = true)} />
  {/if}

  {#if variante === 'pagina' && id !== null && campos.tipo === 'PESABLE'}
    <CodigosProducto bind:this={codigos} productoId={id} {productosApi} />
  {/if}
{/snippet}

{#if variante === 'pagina'}
  <!-- «Guardar» siempre a la vista (T-DIS-13, mejora 3 del Dueño): la cabecera con las acciones queda fija arriba
       aunque el contenido de gestión se desplace; tapa también el margen superior del contenido. -->
  <div class="sticky top-[-1.25em] z-10 -mt-[1.25em] bg-fondo pt-[1.25em]" data-testid="acciones-ficha">
  <CabeceraGestion
    {titulo}
    idTitulo="titulo-producto"
    miga={[
      { texto: 'Productos', href: '#/productos' },
      { texto: id === null ? 'Nuevo' : 'Ficha' },
    ]}
  >
    {#snippet insigniaMiga()}
      {#if producto?.notaVencimiento}
        <span class="insignia insignia-aviso min-w-0 max-w-[28em] truncate" data-testid="insignia-nota-vencimiento" title={producto.notaVencimiento}>! {producto.notaVencimiento}</span>
      {/if}
    {/snippet}
    {#snippet acciones()}
      <button type="button" class="boton-gestion" onclick={alCerrar}>{textoVolver}</button>
      {#if id !== null && producto !== null}
        <button type="button" class="boton-gestion" disabled={imprimiendo} onclick={() => void imprimirEtiqueta()}>Imprimir etiqueta</button>
      {/if}
      {#if !soloLectura}
        <button type="submit" form="form-producto" class="boton-gestion-primario" disabled={guardando}>{guardando ? 'Guardando…' : 'Guardar'}</button>
      {/if}
    {/snippet}
  </CabeceraGestion>
  </div>
  {@render aviso()}
  <div class="flex min-h-0 flex-1 gap-[1em]">
    <form
      id="form-producto"
      class="tarjeta-gestion min-h-0 min-w-0 flex-1 overflow-y-auto"
      aria-labelledby="titulo-producto"
      onsubmit={(ev) => void guardar(ev)}
    >
      <fieldset disabled={soloLectura} class="contents">
        {@render campos_()}
      </fieldset>
      <!-- RF-36: la nota la edita también el Cajero (sin PIN), por eso va fuera del fieldset de solo lectura. -->
      {#if id !== null && producto !== null}
        <NotaVencimiento
          productoId={id}
          nota={producto.notaVencimiento}
          {productosApi}
          alGuardar={(p) => {
            if (producto) producto = { ...producto, notaVencimiento: p.notaVencimiento }
          }}
        />
      {/if}
      {#if id !== null && producto !== null && !soloLectura}
        <div class="mt-auto flex pt-[0.25em]">
          <button type="button" class="boton-fila-peligro" onclick={() => void cambiarActivo()}>{producto.activo ? 'Dar de baja' : 'Reactivar'}</button>
        </div>
      {/if}
    </form>
    {#if id !== null && (producto !== null || puedeVerHistorial)}
      <!-- Columna de 300 px: la tarjeta Foto (también para el Cajero, fuera del fieldset de solo lectura) y el historial. -->
      <div class="flex min-h-0 w-[18.75em] shrink-0 flex-col gap-[1em] self-stretch">
        {#if producto !== null}
          <FotoProducto
            productoId={id}
            fotoUrl={producto.fotoUrl}
            esDueno={operador.estado.rol === 'DUENO'}
            alCambiar={(u) => {
              if (producto) producto = { ...producto, fotoUrl: u }
            }}
            alAviso={(a) => (avisoFoto = a)}
          />
        {/if}
        {#if puedeVerHistorial}
          <div class="flex min-h-0 flex-1 flex-col [&>section]:min-h-0 [&>section]:flex-1">
            <HistorialPrecio productoId={id} {productosApi} version={versionHistorial} />
          </div>
        {/if}
      </div>
    {/if}
  </div>
  {#if ajustandoStock && id !== null && producto !== null}
    <ModalAjustarStock
      productoId={id}
      nombre={producto.nombre}
      pesable={producto.tipo === 'PESABLE'}
      stockActualMilesimas={producto.stockMilesimas ?? 0}
      releerStock={async () => {
        const p = await productosApi.ver(id!)
        if (producto !== null) producto = { ...producto, stockMilesimas: p.stockMilesimas }
        return p.stockMilesimas ?? 0
      }}
      onCerrar={() => (ajustandoStock = false)}
      onHecho={() => void stockAjustado()}
    />
  {/if}
{:else}
  <MarcoModal
    titulo="Nuevo producto"
    onCerrar={alCerrar}
    tamano="h-[38.75em] max-w-[61.25em]"
    ariaCerrar={textoVolver}
    {testid}
  >
    <form id="form-producto-modal" class="contents" onsubmit={(ev) => void guardar(ev)}>
      {@render aviso()}
      {@render camposModal()}
    </form>
    {#snippet pie()}
      <button type="submit" form="form-producto-modal" class="boton-primario" disabled={guardando}>{guardando ? 'Guardando…' : 'Guardar'}</button>
    {/snippet}
  </MarcoModal>
{/if}

