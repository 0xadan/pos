<script lang="ts">
  // Alta y edición de producto (RF-12, RF-40, CP-13). T-DIS-06 carril A: como el lienzo ProductoFicha y los
  // bocetos ProductoAlta y ProductoFichaPesable. Variante 'pagina' (#/productos/<id> y #/productos/nuevo): h1
  // con el nombre y miga «Productos › Ficha», «Volver a la lista», «Imprimir etiqueta» y «Guardar» en la cabecera,
  // formulario a la izquierda e historial de 300 px a la derecha; códigos como chips; «Dar de baja» al pie.
  // Variante 'embebido' (modal de Compras): la misma tarjeta con su título, «Volver» y «Guardar».
  // Rubro fijo por la categoría (2.7) y tipo en un segmentado de tres (2.10). En el alta, el código
  // de barras (tipeado o leído con el lector) consulta el EAN con Enter:
  // rellena solo los campos vacíos, atribuye a Open Food Facts si el dato vino
  // de ahí y deja el foco en costo. Sin conexión, aviso suave y se guarda
  // igual. "Calcular con el margen de la categoría" pide el precio sugerido al
  // backend (costo + margen, redondeado al múltiplo). Plan T-PC1-20, tanda C.
  import { onMount, tick } from 'svelte'
  import { ErrorApi, MENSAJE_GENERICO, MENSAJE_SIN_CONEXION } from '../../lib/api'
  import { centavosAEntrada, parsearCentavos } from '../../lib/dinero'
  import { ATRIBUCION_OFF, URL_OFF, rellenarDesdeEAN, type ClienteEAN } from '../../lib/ean'
  import type { ClienteEtiquetas } from '../../lib/etiquetasApi'
  import { CAMPOS_VACIOS, camposDesdeProducto, datosDesdeCampos, pbAEntrada, textoSugerencia, type CamposProducto } from '../../lib/formProducto'
  import type { Categoria, ClienteProductos, Producto, Rubro, TipoProducto } from '../../lib/productosApi'
  import type { Proveedor } from '../../lib/proveedores'
  import { rubroDeCategoria } from '../../lib/productosVista'
  import AvisoGestion from '../gestion/AvisoGestion.svelte'
  import CabeceraGestion from '../gestion/CabeceraGestion.svelte'
  import CampoGestion from '../gestion/CampoGestion.svelte'
  import Desplegable from '../gestion/Desplegable.svelte'
  import Segmentado from '../marco/Segmentado.svelte'
  import CampoConUnidad from './CampoConUnidad.svelte'
  import CodigosProducto from './CodigosProducto.svelte'
  import HistorialPrecio from './HistorialPrecio.svelte'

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
    /** 'pagina' (pantalla de Productos, con cabecera e historial) o 'embebido' (modal de Compras). */
    variante?: 'pagina' | 'embebido'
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
    variante = 'embebido',
    rubros = [],
    alCambiarEtiquetas,
  }: Props = $props()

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
  let ok = $state<string | null>(null)
  let sugerencia = $state<string | null>(null)
  let versionHistorial = $state(0)
  let consulta = 0

  let campoCodigo = $state<HTMLInputElement>()
  let campoNombre = $state<HTMLInputElement>()
  let campoCosto = $state<HTMLInputElement>()
  let codigos = $state<ReturnType<typeof CodigosProducto>>()

  const costoCentavos = $derived(parsearCentavos(campos.costo))
  const rubro = $derived(rubroDeCategoria(campos.categoriaId, categorias, rubros))
  const margenCategoria = $derived(categorias.find((c) => c.id === campos.categoriaId)?.margenObjetivoPb ?? null)
  const titulo = $derived(id === null ? 'Nuevo producto' : (producto?.nombre ?? 'Producto'))
  let imprimiendo = $state(false)
  const puedeSugerir = $derived(
    campos.tipo !== 'PRECIO_LIBRE' && campos.categoriaId !== null && costoCentavos !== null && costoCentavos > 0,
  )

  function mensajeError(e: unknown): string {
    if (e instanceof ErrorApi) return e.codigo === 'sin_conexion' ? MENSAJE_SIN_CONEXION : e.message
    return MENSAJE_GENERICO
  }

  async function cargar(pid: number): Promise<void> {
    try {
      const p = await productosApi.ver(pid)
      producto = p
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
    if (!puedeSugerir || costoCentavos === null || campos.categoriaId === null) return
    error = null
    try {
      const s = await productosApi.precioSugerido(costoCentavos, campos.categoriaId)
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
    ok = null
    const r = datosDesdeCampos(campos)
    if (!r.ok) {
      error = r.error
      return
    }
    guardando = true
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
        campos = camposDesdeProducto(producto)
        ok = 'Cambios guardados.'
      }
      versionHistorial++
    } catch (e) {
      error = mensajeError(e)
    } finally {
      guardando = false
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
    <CampoGestion etiqueta={campos.tipo === 'PESABLE' ? 'Costo por kg' : 'Costo'} para="prod-costo">
      <CampoConUnidad id="prod-costo" bind:valor={campos.costo} bind:campo={campoCosto} prefijo="$" placeholder="0" />
    </CampoGestion>
    {#if campos.tipo === 'NORMAL'}
      <CampoGestion etiqueta="Margen" para="prod-margen-categoria">
        <input
          id="prod-margen-categoria"
          class="campo-gestion num bg-fondo text-tinta-2"
          readonly
          tabindex="-1"
          value={margenCategoria === null ? '—' : `${pbAEntrada(margenCategoria)} %`}
        />
      </CampoGestion>
      <CampoGestion etiqueta="Precio de venta" para="prod-precio">
        <CampoConUnidad id="prod-precio" bind:valor={campos.precio} prefijo="$" grande />
      </CampoGestion>
    {:else if campos.tipo === 'PESABLE'}
      <CampoGestion etiqueta="Precio por kg" para="prod-preciokg">
        <CampoConUnidad id="prod-preciokg" bind:valor={campos.precioKg} prefijo="$" grande />
      </CampoGestion>
      <CampoGestion etiqueta="PLU (100 a 399)" para="prod-plu">
        <input id="prod-plu" bind:value={campos.plu} class="campo-gestion num" type="text" inputmode="numeric" autocomplete="off" maxlength="3" />
      </CampoGestion>
    {:else}
      <CampoGestion etiqueta="Código genérico (01 a 09)" para="prod-generico">
        <input id="prod-generico" bind:value={campos.codigoGenerico} class="campo-gestion num" type="text" inputmode="numeric" autocomplete="off" maxlength="2" />
      </CampoGestion>
      <CampoGestion etiqueta="Margen estimado (%)" para="prod-margen">
        <CampoConUnidad id="prod-margen" bind:valor={campos.margen} sufijo="%" />
      </CampoGestion>
    {/if}
  </div>

  {#if campos.tipo !== 'PRECIO_LIBRE'}
    <div class="flex flex-wrap items-center gap-[0.75em]">
      <button type="button" class="boton-fila" disabled={!puedeSugerir} onclick={() => void sugerirPrecio()}>Calcular con el margen de la categoría</button>
      {#if sugerencia}<span class="text-[0.875em] text-tinta-2" role="status">{sugerencia}</span>{/if}
    </div>
  {/if}

  {#if variante === 'pagina' && id !== null && campos.tipo === 'PESABLE'}
    <CodigosProducto bind:this={codigos} productoId={id} {productosApi} />
  {/if}
{/snippet}

{#if variante === 'pagina'}
  <CabeceraGestion
    {titulo}
    idTitulo="titulo-producto"
    miga={[
      { texto: 'Productos', href: '#/productos' },
      { texto: id === null ? 'Nuevo' : 'Ficha' },
    ]}
  >
    {#snippet acciones()}
      <button type="button" class="boton-gestion" onclick={alCerrar}>{textoVolver}</button>
      {#if id !== null && producto !== null}
        <button type="button" class="boton-gestion" disabled={imprimiendo} onclick={() => void imprimirEtiqueta()}>Imprimir etiqueta</button>
      {/if}
      <button type="submit" form="form-producto" class="boton-gestion-primario" disabled={guardando}>{guardando ? 'Guardando…' : 'Guardar'}</button>
    {/snippet}
  </CabeceraGestion>
  {@render aviso()}
  <div class="flex min-h-0 flex-1 gap-[1em]">
    <form
      id="form-producto"
      class="tarjeta-gestion min-h-0 min-w-0 flex-1 overflow-y-auto"
      aria-labelledby="titulo-producto"
      onsubmit={(ev) => void guardar(ev)}
    >
      {@render campos_()}
      {#if id !== null && producto !== null}
        <div class="mt-auto flex pt-[0.25em]">
          <button type="button" class="boton-fila-peligro" onclick={() => void cambiarActivo()}>{producto.activo ? 'Dar de baja' : 'Reactivar'}</button>
        </div>
      {/if}
    </form>
    {#if id !== null}
      <HistorialPrecio productoId={id} {productosApi} version={versionHistorial} />
    {/if}
  </div>
{:else}
  <form class="tarjeta-gestion" onsubmit={(ev) => void guardar(ev)}>
    <div class="flex items-center justify-between gap-[1em]">
      <h2 class="m-0 text-[1.375em] font-bold">{id === null ? 'Nuevo producto' : 'Editar producto'}</h2>
      <button type="button" class="boton-gestion" onclick={alCerrar}>{textoVolver}</button>
    </div>
    {@render aviso()}
    {@render campos_()}
    <div class="flex justify-end">
      <button type="submit" class="boton-gestion-primario" disabled={guardando}>{guardando ? 'Guardando…' : 'Guardar'}</button>
    </div>
  </form>
{/if}
