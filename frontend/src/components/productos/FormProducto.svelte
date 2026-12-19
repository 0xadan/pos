<script lang="ts">
  // Alta y edición de producto (RF-12, RF-40, CP-13). T-DIS-21: el bloque de precio es la forma B (precio de venta
  // arriba y solo; «Calcular desde el costo» en un renglón: BloquePrecioProducto), todos los campos a la vista y, en la
  // página, la columna derecha con Foto (RF-56; en el alta la foto elegida espera en memoria y se sube justo después de
  // crear el producto) e Historial de precios. Variante 'pagina' (#/productos/<id> y #/productos/nuevo): cabecera con
  // «Volver a la lista», «Imprimir etiqueta» (abre «Etiquetas y carteles» con el producto tildado) y «Guardar» fijo
  // arriba; «Dar de baja» al pie. Variante 'modal' (Cargar compra): el mismo bloque de precio, sin foto ni historial.
  // En el alta, el código de barras (tipeado o leído con el lector) consulta el EAN con Enter: rellena solo los campos
  // vacíos, atribuye a Open Food Facts si el dato vino de ahí y deja el foco en el precio. Sin conexión, aviso suave y
  // se guarda igual. Lo que se guarda no cambió: el costo final en costo_centavos y el precio tal cual (RF-40).
  import { onMount, tick } from 'svelte'
  import { ErrorApi, MENSAJE_GENERICO, MENSAJE_SIN_CONEXION } from '../../lib/api'
  import { indicadoresFuente, rellenarDesdeEAN, type ClienteEAN, type FotoSugerida, type OrigenEAN } from '../../lib/ean'
  import { crearClienteFotos } from '../../lib/fotosApi'
  import {
    CAMPOS_VACIOS,
    MENSAJE_CONTENIDO_INVALIDO,
    camposDesdeProducto,
    datosDesdeCampos,
    puedeSumarImpuestos,
    type CamposProducto,
  } from '../../lib/formProducto'
  import type { Categoria, ClienteProductos, Producto, Rubro, TipoProducto } from '../../lib/productosApi'
  import type { Proveedor } from '../../lib/proveedores'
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
  import { pedirEtiquetasDeProductos } from '../../stores/eleccionEtiquetas.svelte'
  import BloquePrecioProducto from './BloquePrecioProducto.svelte'
  import HistorialPrecio from './HistorialPrecio.svelte'
  import FotoProducto from './FotoProducto.svelte'
  import NotaVencimiento from './NotaVencimiento.svelte'
  import { partirAviso, subirFotoDiferida, usarFotoSugeridaDiferida, type AvisoFoto } from '../../lib/fotoProducto'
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
  let {
    productoId,
    codigoInicial = '',
    categorias,
    proveedores,
    productosApi,
    eanApi,
    alAbrir,
    alCerrar,
    alCrear,
    textoVolver = 'Volver a la lista',
    variante = 'modal',
    testid,
    rubros = [],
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
  /** De qué fuente vino cada campo autocompletado (RF-12, T-DIS-22); el indicador se va si el usuario cambia el dato. */
  let origenEAN = $state<OrigenEAN>({})
  /** Foto que sugiere una fuente para el código cargado, y si el Dueño ya eligió usarla (se baja al crear el producto). */
  let fotoSugerida = $state<FotoSugerida | null>(null)
  let sugeridaElegida = $state(false)
  let avisoEAN = $state<string | null>(null)
  let existenteId = $state<number | null>(null)
  let guardando = $state(false)
  let error = $state<string | null>(null)
  /** Error del campo «Contenido neto» (RF-16): el del cliente o el 400 del contrato. */
  let errorContenido = $state<string | null>(null)
  let ok = $state<string | null>(null)
  let versionHistorial = $state(0)
  /** Aviso de la tarjeta «Foto» (RF-56): error o info, arriba de la ficha, con ✕. */
  let avisoFoto = $state<AvisoFoto | null>(null)
  let consulta = 0
  /** Casilla «Controlar stock» (RF-19): sale del producto guardado y viaja solo si el Dueño verificado la cambió. */
  let controlaMarca = $state(false)
  let ajustandoStock = $state(false)

  let campoCodigo = $state<HTMLInputElement>()
  let campoNombre = $state<HTMLInputElement>()
  let bloque = $state<ReturnType<typeof BloquePrecioProducto>>()
  /** Foto elegida en el alta: espera en memoria hasta crear el producto (RF-56). */
  let fotoPendiente = $state<Blob | null>(null)
  let vistaFotoPendiente = $state<string | null>(null)
  let codigos = $state<ReturnType<typeof CodigosProducto>>()

  // RN-21: la ficha del Cajero (o sin cargar el operador) es de solo lectura y sin costos ni márgenes (POST/PUT exigen costo: no podría guardar).
  const soloLectura = $derived(variante === 'pagina' && operador.estado.rol !== 'DUENO')
  // El historial se pide solo con el Dueño ya cargado: al recargar en la ficha el rol todavía es null y el GET daría 403.
  const puedeVerHistorial = $derived(operador.estado.rol === 'DUENO')
  const rubro = $derived(rubroDeCategoria(campos.categoriaId, categorias, rubros))
  const vistaStock = $derived(
    variante === 'pagina'
      ? vistaFilaStock({ global: stockGlobal.activo, producto, categorias, duenoVerificado: operador.duenoVerificado })
      : vistaFilaStock({ global: false, producto: null, categorias, duenoVerificado: false }),
  )
  const titulo = $derived(id === null ? 'Nuevo producto' : (producto?.nombre ?? 'Producto'))
  // RN-21: el costo, los impuestos y el margen son solo del Dueño; el cálculo lo hace la API (BloquePrecioProducto).
  const verCosto = $derived(puedeSumarImpuestos(operador.estado.rol) && !soloLectura)
  const fotos = crearClienteFotos(api)
  const fuentesEAN = $derived(indicadoresFuente(origenEAN, { nombre: campos.nombre, marca: campos.marca }))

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

  async function consultarEAN(): Promise<void> {
    const c = codigo.trim()
    if (c === '' || id !== null) return
    const mia = ++consulta
    consultando = true
    avisoEAN = null
    origenEAN = {}
    // La sugerencia es del código anterior: se va (y también la vista previa, si ya la había elegido).
    if (sugeridaElegida) vistaFotoPendiente = null
    fotoSugerida = null
    sugeridaElegida = false
    existenteId = null
    error = null
    try {
      const r = await eanApi.consultar(c)
      if (mia !== consulta) return
      const rel = rellenarDesdeEAN({ nombre: campos.nombre, marca: campos.marca }, r)
      campos.nombre = rel.campos.nombre
      campos.marca = rel.campos.marca
      origenEAN = rel.origen
      fotoSugerida = r.fotoSugerida
      existenteId = rel.productoExistenteId
      avisoEAN =
        rel.aviso ??
        (r.estado === 'no_encontrado' && rel.rellenados.length === 0 ? 'No encontramos datos de ese código. Cargalos a mano.' : null)
      await tick()
      if (rel.foco === 'costo') bloque?.enfocarPrecio()
      else campoNombre?.focus()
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

  async function guardar(ev: SubmitEvent): Promise<void> {
    ev.preventDefault()
    ev.stopPropagation()
    if (guardando) return
    error = null
    errorContenido = null
    ok = null
    guardando = true
    // El costo que se guarda es el final (con los impuestos que sumó la API); espera el cálculo si está en curso.
    const costo = (await bloque?.costoAGuardar()) ?? { ok: true as const, costo: campos.costo }
    if (!costo.ok) {
      guardando = false
      error = costo.error
      return
    }
    const r = datosDesdeCampos({ ...campos, costo: costo.costo })
    if (!r.ok) {
      guardando = false
      if (r.campo === 'contenido') errorContenido = r.error
      else error = r.error
      return
    }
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
        // La foto elegida en el alta se sube ahora; si falla, el producto queda creado y se avisa (RF-56).
        let conFoto = p
        if (fotoPendiente !== null) {
          const r = await subirFotoDiferida(fotos, p.id, fotoPendiente)
          if (r.aviso === null) conFoto = { ...p, fotoUrl: r.fotoUrl }
          else avisoFoto = r.aviso
          fotoPendiente = null
          vistaFotoPendiente = null
        } else if (sugeridaElegida && fotoSugerida !== null) {
          // «Usar esta foto» (RF-12): la baja el backend ahora, con el código que quedó en el producto.
          const r = await usarFotoSugeridaDiferida(fotos, p.id, fotoSugerida.codigo)
          if (r.aviso === null) conFoto = { ...p, fotoUrl: r.fotoUrl, fotoAtribucion: r.atribucion }
          else avisoFoto = r.aviso
          vistaFotoPendiente = null
        }
        fotoSugerida = null
        sugeridaElegida = false
        origenEAN = {}
        // Después del código: así la lista de códigos ya lo trae al aparecer.
        producto = conFoto
        id = p.id
        ok = 'Producto guardado.'
        alCrear?.(conFoto, error === null)
      } else {
        producto = await productosApi.modificar(id, r.datos)
        controlaMarca = producto.controlaStock
        campos = camposDesdeProducto(producto)
        ok = 'Cambios guardados.'
      }
      bloque?.reiniciar()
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
  {#if fuentesEAN.length > 0}
    <span class="flex flex-wrap items-center gap-[0.5em]" data-testid="ean-fuentes">
      {#each fuentesEAN as f (f.campo)}
        <span class="insignia insignia-info" data-testid={`ean-fuente-${f.campo}`}>{f.etiqueta} · {f.fuente}</span>
      {/each}
    </span>
  {/if}
  {#if avisoEAN}<span class="font-semibold text-aviso-texto" role="status">{avisoEAN}</span>{/if}
  {#if existenteId !== null}
    <span class="flex items-center gap-[0.75em] font-semibold text-aviso-texto" role="status">
      Ese código ya es de un producto.
      <button type="button" class="boton-fila" onclick={() => existenteId !== null && alAbrir(existenteId)}>Abrirlo</button>
    </span>
  {/if}
{/snippet}

{#snippet bloquePrecio(enModal: boolean)}
  <BloquePrecioProducto bind:this={bloque} bind:campos {categorias} {productosApi} {verCosto} existente={id !== null} modal={enModal} />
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
  {#if consultando || fuentesEAN.length > 0 || avisoEAN || existenteId !== null}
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

  {#if campos.tipo === 'PRECIO_LIBRE'}
    <div class="grid grid-cols-3 gap-[0.875em]">
      <div class="flex min-w-0 flex-col">
        <label class="etiqueta-campo" for="prod-generico">Código genérico (01 a 09)</label>
        <input id="prod-generico" bind:value={campos.codigoGenerico} class="{CAMPO_MODAL} num" type="text" inputmode="numeric" autocomplete="off" maxlength="2" />
      </div>
      <div class="flex min-w-0 flex-col">
        <label class="etiqueta-campo" for="prod-margen">Margen estimado (%)</label>
        <CampoConUnidad id="prod-margen" bind:valor={campos.margen} sufijo="%" modal derecha />
      </div>
    </div>
  {:else}
    {#if campos.tipo === 'PESABLE'}
      <div class="grid grid-cols-3 gap-[0.875em]">
        <div class="flex min-w-0 flex-col">
          <label class="etiqueta-campo" for="prod-plu">PLU (100 a 399)</label>
          <input id="prod-plu" bind:value={campos.plu} class="{CAMPO_MODAL} num" type="text" inputmode="numeric" autocomplete="off" maxlength="3" />
        </div>
      </div>
    {/if}
    {@render bloquePrecio(true)}
  {/if}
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
          placeholder="Escaneá o escribí"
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

  <div class="grid grid-cols-3 gap-[0.875em]">
    <div class="col-span-2 flex min-w-0 flex-col">
      <span class="etiqueta-campo">Tipo</span>
      <Segmentado opciones={TIPOS} elegido={campos.tipo} etiqueta="Tipo de producto" testid="tipo-producto" onElegir={(t) => (campos.tipo = t)} />
    </div>
    {#if campos.tipo === 'NORMAL'}
      {#if !soloLectura}
        <!-- RF-16: contenido neto para el precio por kg/l del cartel; unidad en desplegable (g por defecto). -->
        <CampoGestion etiqueta="Contenido neto" para="prod-contenido" error={errorContenido ?? undefined}>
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
              aria-describedby={errorContenido ? 'prod-contenido-error' : undefined}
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
      <CampoGestion etiqueta="PLU (100 a 399)" para="prod-plu">
        <input id="prod-plu" bind:value={campos.plu} class="campo-gestion num" type="text" inputmode="numeric" autocomplete="off" maxlength="3" />
      </CampoGestion>
    {:else}
      <CampoGestion etiqueta="Código genérico (01 a 09)" para="prod-generico">
        <input id="prod-generico" bind:value={campos.codigoGenerico} class="campo-gestion num" type="text" inputmode="numeric" autocomplete="off" maxlength="2" />
      </CampoGestion>
    {/if}
  </div>

  {#if campos.tipo === 'PRECIO_LIBRE'}
    {#if !soloLectura}
      <div class="grid grid-cols-3 gap-[0.875em]">
        <CampoGestion etiqueta="Margen estimado (%)" para="prod-margen">
          <CampoConUnidad id="prod-margen" bind:valor={campos.margen} sufijo="%" />
        </CampoGestion>
      </div>
    {/if}
  {:else}
    {@render bloquePrecio(false)}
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
        <button type="button" class="boton-gestion" onclick={() => pedirEtiquetasDeProductos([id!])}>Imprimir etiqueta</button>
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
    {#if id === null || producto !== null || puedeVerHistorial}
      <!-- Columna de 300 px: la tarjeta Foto (también para el Cajero, fuera del fieldset de solo lectura) y el historial.
           En el alta la foto espera en memoria y no hay historial. -->
      <div class="flex min-h-0 w-[18.75em] shrink-0 flex-col gap-[1em] self-stretch">
        {#if id === null}
          <FotoProducto
            productoId={null}
            fotoUrl={vistaFotoPendiente}
            esDueno={operador.estado.rol === 'DUENO'}
            alCambiar={() => {}}
            alAviso={(a) => (avisoFoto = a)}
            alElegirDiferida={(f, v) => {
              fotoPendiente = f
              vistaFotoPendiente = v
              sugeridaElegida = false
            }}
            sugerida={fotoSugerida}
            {sugeridaElegida}
            atribucion={sugeridaElegida ? fotoSugerida : null}
            alUsarSugerida={() => {
              if (fotoSugerida === null) return
              fotoPendiente = null
              vistaFotoPendiente = fotoSugerida.url
              sugeridaElegida = true
            }}
          />
        {:else if producto !== null}
          <FotoProducto
            productoId={id}
            fotoUrl={producto.fotoUrl}
            esDueno={operador.estado.rol === 'DUENO'}
            atribucion={producto.fotoAtribucion ?? null}
            alCambiar={(u, conserva) => {
              // Una foto propia (o ninguna) ya no lleva la atribución; quitar el fondo la conserva (RF-12).
              if (producto) producto = { ...producto, fotoUrl: u, fotoAtribucion: conserva ? (producto.fotoAtribucion ?? null) : null }
            }}
            alAviso={(a) => (avisoFoto = a)}
          />
        {/if}
        {#if id !== null && puedeVerHistorial}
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

