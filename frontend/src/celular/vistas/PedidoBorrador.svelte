<script lang="ts">
  // Lámina 04f §7: armar un pedido, verlo, cambiarlo y descartarlo. Lo manda el Dueño, en la PC.
  import { onDestroy, onMount } from 'svelte'
  import { SvelteSet } from 'svelte/reactivity'
  import type { Api } from '../../lib/api'
  import { crearClienteFaltantes } from '../../lib/faltantesApi'
  import { crearClienteProductos } from '../../lib/productosApi'
  import BuscarProducto from '../componentes/BuscarProducto.svelte'
  import Confirmar from '../componentes/Confirmar.svelte'
  import Esqueleto from '../componentes/Esqueleto.svelte'
  import EsperaAlDueno from '../componentes/EsperaAlDueno.svelte'
  import Fallo from '../componentes/Fallo.svelte'
  import Icono from '../componentes/Icono.svelte'
  import Listo from '../componentes/Listo.svelte'
  import PantallaSimple from '../componentes/PantallaSimple.svelte'
  import { salvoOcupado } from '../lib/atras'
  import { textoFallo, type Avisar } from '../lib/avisos'
  import { falloSimple, type FalloSimple } from '../lib/falloSimple'
  import { plata, type Catalogo } from '../lib/fichaCelular'
  import { atrasDe } from '../lib/pasos.svelte'
  import { crearUnoPorVez } from '../lib/unoPorVez'
  import {
    cambiarCantidad,
    nuevoRenglon,
    sinCosto,
    textoCantidad,
    textoProductos,
    type ClientePedidos,
    type Pedido,
    type Proveedor,
    type Renglon,
  } from '../lib/pedidosCelular'

  let {
    id: inicial,
    api,
    pedidos,
    catalogo,
    yo,
    franja,
    avisar,
    listado,
  }: {
    /** null: uno nuevo. */
    id: number | null
    api: Pick<Api, 'pedir'>
    pedidos: ClientePedidos
    catalogo: Catalogo
    yo: string
    franja: 'conectado' | 'sin_red'
    avisar: Avisar
    listado: string
  } = $props()

  type Paso = 'ver' | 'proveedor' | 'productos' | 'elegir' | 'camara' | 'buscar' | 'faltantes' | 'resumen' | 'descartar'

  // El que se está cambiando: también el que ya esperaba para el proveedor elegido.
  // svelte-ignore state_referenced_locally
  let id = $state(inicial)
  // svelte-ignore state_referenced_locally
  let paso = $state<Paso>(inicial === null ? 'proveedor' : 'ver')
  let antes = $state.raw<Paso[]>([])
  let proveedores = $state.raw<Proveedor[] | null>(null)
  let proveedor = $state.raw<Proveedor | null>(null)
  let previo = $state.raw<Pedido | null>(null)
  let renglones = $state.raw<Renglon[]>([])
  let faltantes = $state.raw<{ id: number; nombre: string; pesable: boolean }[]>([])
  const marcados = new SvelteSet<number>()
  let filtro = $state('')
  let error = $state<string | null>(null)
  let ocupado = $state(false)
  let fallo = $state<FalloSimple | null>(null)
  let guardado = $state(false)
  let pendiente: (() => void) | null = null

  const visibles = $derived((proveedores ?? []).filter((p) => p.nombre.toLowerCase().includes(filtro.trim().toLowerCase())))
  const enPedido = (productoId: number) => renglones.some((r) => r.productoId === productoId)
  const aSumar = $derived(faltantes.filter((f) => marcados.has(f.id) && !enPedido(f.id)))
  const titulo = $derived(id === null ? 'Armar un pedido' : 'Pedido')

  function atras(): void {
    const p = antes.at(-1)
    if (p === undefined) return
    antes = antes.slice(0, -1)
    paso = p
    fallo = null
    error = null
  }
  atrasDe(() => ocupado || (antes.length > 0 && !guardado), salvoOcupado(() => ocupado, atras))

  function ir(p: Paso): void {
    antes = [...antes, paso]
    paso = p
    error = null
  }
  /** Vuelve a los productos sin dejar en el camino la búsqueda o la cámara. */
  function aProductos(): void {
    const i = antes.lastIndexOf('productos')
    if (i >= 0) antes = antes.slice(0, i)
    paso = 'productos'
  }

  async function cargarFaltantes(): Promise<void> {
    try {
      const productos = crearClienteProductos(api as Api)
      const anotados = await crearClienteFaltantes(api as Api).listar()
      const vistos = await Promise.all(anotados.map((f) => productos.ver(f.productoId)))
      // Lo de precio libre no se pide.
      faltantes = vistos.filter((p) => p.tipo !== 'PRECIO_LIBRE').map((p) => ({ id: p.id, nombre: p.nombre, pesable: p.tipo === 'PESABLE' }))
    } catch {
      faltantes = []
    }
  }

  async function cargar(): Promise<void> {
    error = null
    try {
      if (inicial === null) proveedores = await pedidos.proveedores()
      else {
        previo = await pedidos.ver(inicial)
        proveedor = { id: previo.proveedorId, nombre: previo.proveedor }
        renglones = previo.renglones
      }
    } catch (e) {
      error = textoFallo(e)
    }
  }
  onMount(() => {
    void cargar()
    void cargarFaltantes()
  })

  const eleccion = crearUnoPorVez()
  onDestroy(() => eleccion.anular())

  async function elegirProveedor(p: Proveedor): Promise<void> {
    error = null
    await eleccion.correr(
      async () => {
        // Ya hay uno en espera para ese proveedor: se sigue cargando ese.
        const hay = (await pedidos.listar()).find((x) => x.proveedorId === p.id)
        return hay ? await pedidos.ver(hay.id) : null
      },
      (hay) => {
        if (hay) {
          previo = hay
          id = hay.id
          renglones = hay.renglones
          avisar('Ya había un pedido en espera: seguí cargándolo')
        } else if (previo !== null) {
          previo = null
          id = null
          renglones = []
        }
        proveedor = p
        ir('productos')
      },
      (e) => (error = textoFallo(e)),
    )
  }

  function sumar(n: { id: number; nombre: string; pesable: boolean }): void {
    if (!enPedido(n.id)) renglones = [...renglones, nuevoRenglon(n.id, n.nombre, n.pesable)]
  }

  async function elegido(productoId: number): Promise<void> {
    try {
      const p = await crearClienteProductos(api as Api).ver(productoId)
      if (p.tipo === 'PRECIO_LIBRE') avisar('Ese producto no se puede pedir.')
      else if (enPedido(p.id)) avisar(`${p.nombre} ya está en el pedido`)
      else sumar({ id: p.id, nombre: p.nombre, pesable: p.tipo === 'PESABLE' })
      aProductos()
    } catch (e) {
      avisar(textoFallo(e))
    }
  }

  function verFaltantes(): void {
    marcados.clear()
    for (const f of faltantes) if (enPedido(f.id)) marcados.add(f.id)
    ir('faltantes')
  }

  async function hacer(que: () => Promise<void>, alSalir: () => void): Promise<void> {
    if (ocupado) return
    pendiente = () => void hacer(que, alSalir)
    ocupado = true
    fallo = null
    try {
      await que()
      alSalir()
    } catch (e) {
      fallo = falloSimple(e)
    } finally {
      ocupado = false
    }
  }

  let enviadoA = $state('')
  const guardar = () => {
    if (proveedor === null) return
    // «Pedido guardado» nombra a quien se mandó guardar.
    const a = proveedor
    const lineas = renglones
    void hacer(
      () => pedidos.guardar(a.id, lineas, id),
      () => {
        enviadoA = a.nombre
        guardado = true
      },
    )
  }
  const salir = () => location.replace(listado)
  const descartar = () => void hacer(() => pedidos.descartar(id!), salir)
</script>

{#snippet lineas(lista: Renglon[])}
  <div class="panel datos">
    {#each lista as r (r.productoId)}
      <div class="dato"><span>{r.nombre}</span><b>{textoCantidad(r)}</b></div>
    {/each}
  </div>
{/snippet}

{#if guardado}
  <Listo {titulo} {franja} texto="Pedido guardado" detalle="Espera al Dueño, que lo manda a {enviadoA}." volver={salir} />
{:else if fallo}
  <Fallo {titulo} {franja} {fallo} probar={() => pendiente?.()} volver={() => (fallo = null)} />
{:else if paso === 'proveedor'}
  <PantallaSimple titulo="Armar un pedido" {franja}>
    <p class="paso">Paso 1 de 2</p>
    <h2 class="pregunta">¿A qué proveedor?</h2>
    {#if error}
      <p class="fallo" role="alert"><Icono nombre="error" />{error}</p>
      <button type="button" class="btn borde ancho" onclick={() => void cargar()}>Probar de nuevo</button>
    {/if}
    {#if proveedores === null}
      {#if !error}<Esqueleto />{/if}
    {:else if proveedores.length === 0}
      <div class="vacio"><Icono nombre="camion" /><b>No hay proveedores cargados</b></div>
    {:else}
      {#if proveedores.length > 8}
        <label class="campo">
          <span>Buscar proveedor</span>
          <span class="caja"><input type="search" name="proveedor" autocomplete="off" bind:value={filtro} /></span>
        </label>
      {/if}
      <div class="panel">
        {#each visibles as p (p.id)}
          <button type="button" class="renglon" onclick={() => void elegirProveedor(p)}>
            <Icono nombre="camion" /><span class="t"><b>{p.nombre}</b></span><Icono nombre="ir" clase="ir" />
          </button>
        {/each}
      </div>
    {/if}
  </PantallaSimple>
{:else if paso === 'productos'}
  <PantallaSimple {titulo} {franja}>
    <p class="paso">Paso 2 de 2</p>
    <h2 class="pregunta">¿Qué le pedís?</h2>
    {#if renglones.length > 0}
      <div class="panel">
        {#each renglones as r (r.productoId)}
          <div class="renglon">
            <span class="t"><b>{r.nombre}</b></span>
            <span class="contador">
              <button type="button" class="btn-icono" aria-label="Restar uno a {r.nombre}" onclick={() => (renglones = cambiarCantidad(renglones, r.productoId, -1))}>
                <Icono nombre="restar" />
              </button>
              <b>{textoCantidad(r)}</b>
              <button type="button" class="btn-icono" aria-label="Sumar uno a {r.nombre}" onclick={() => (renglones = cambiarCantidad(renglones, r.productoId, 1))}>
                <Icono nombre="sumar" />
              </button>
            </span>
          </div>
        {/each}
      </div>
    {/if}
    <button type="button" class="btn borde ancho" onclick={() => ir('elegir')}><Icono nombre="sumar" />Agregar un producto</button>
    {#if faltantes.length > 0}
      <button type="button" class="btn borde ancho" onclick={verFaltantes}><Icono nombre="falta" />Agregar de los faltantes · {faltantes.length}</button>
    {/if}
    {#snippet accion()}
      <button type="button" class="btn lleno principal ancho" disabled={renglones.length === 0} onclick={() => ir('resumen')}>Seguir</button>
    {/snippet}
  </PantallaSimple>
{:else if paso === 'elegir' || paso === 'camara' || paso === 'buscar'}
  <BuscarProducto
    {titulo}
    {franja}
    {catalogo}
    {paso}
    ir={(p) => ir(p)}
    elegido={(p) => void elegido(p)}
    noEsta={() => avisar('Este producto no está cargado')}
  >
    {#snippet antes()}<h2 class="pregunta">¿Qué producto agregás?</h2>{/snippet}
  </BuscarProducto>
{:else if paso === 'faltantes'}
  <PantallaSimple titulo="Faltantes" {franja}>
    <h2 class="pregunta">¿Cuáles agregás?</h2>
    <div class="panel">
      {#each faltantes as f (f.id)}
        {@const esta = enPedido(f.id)}
        <button
          type="button"
          class="renglon"
          role="checkbox"
          aria-checked={marcados.has(f.id)}
          disabled={esta}
          onclick={() => (marcados.has(f.id) ? marcados.delete(f.id) : marcados.add(f.id))}
        >
          <span class="casilla"><Icono nombre="tilde" /></span>
          <span class="t"><b>{f.nombre}</b>{#if esta}<small>Ya está en el pedido</small>{/if}</span>
        </button>
      {/each}
    </div>
    {#snippet accion()}
      <button
        type="button"
        class="btn lleno principal ancho"
        disabled={aSumar.length === 0}
        onclick={() => {
          for (const f of aSumar) sumar(f)
          aProductos()
        }}
      >
        <Icono nombre="sumar" />Agregar {aSumar.length}
      </button>
    {/snippet}
  </PantallaSimple>
{:else if paso === 'ver' && previo === null}
  <PantallaSimple titulo="Pedido" {franja}>
    {#if error}
      <p class="fallo" role="alert"><Icono nombre="error" />{error}</p>
      <button type="button" class="btn borde ancho" onclick={() => void cargar()}>Probar de nuevo</button>
    {:else}
      <Esqueleto />
    {/if}
  </PantallaSimple>
{:else if paso === 'ver' && previo}
  {@const falta = sinCosto(previo.renglones)}
  <PantallaSimple titulo="Pedido" {franja}>
    <div><EsperaAlDueno /></div>
    <div class="panel datos">
      <div class="dato"><span>Proveedor</span><b>{previo.proveedor}</b></div>
      <div class="dato"><span>Productos</span><b>{previo.renglones.length}</b></div>
      <div class="dato grande"><span>Costo estimado</span><b>{previo.total === null ? 'Sin cargar' : plata(previo.total)}</b></div>
    </div>
    {#if falta}<p class="nota">{falta}</p>{/if}
    {#if previo.armadoPor !== yo}<p class="nota">Armado por {previo.armadoPor}</p>{/if}
    {@render lineas(previo.renglones)}
    <button type="button" class="btn borde ancho" onclick={() => ir('productos')}><Icono nombre="lapiz" />Cambiar</button>
    <button type="button" class="btn texto peligro-texto ancho" onclick={() => ir('descartar')}><Icono nombre="basura" />Descartar</button>
  </PantallaSimple>
{:else if paso === 'descartar' && previo}
  <Confirmar
    titulo="Pedido"
    {franja}
    pregunta="¿Descartar este pedido?"
    sobre="{previo.proveedor} · {textoProductos(previo.renglones.length)}"
    boton={{ texto: 'Sí, descartar', icono: 'basura' }}
    peligro
    {ocupado}
    confirmar={descartar}
  >
    <p class="nota">Se borra de tu lista. No se puede deshacer.</p>
  </Confirmar>
{:else}
  <Confirmar {titulo} {franja} pregunta="Vas a guardar este pedido" boton={{ texto: 'Guardar el pedido', icono: 'tilde' }} {ocupado} confirmar={guardar}>
    <div class="panel datos">
      <div class="dato"><span>Proveedor</span><b>{proveedor?.nombre}</b></div>
      <div class="dato"><span>Productos</span><b>{renglones.length}</b></div>
    </div>
    {@render lineas(renglones)}
    <div class="caja-aviso info" role="status"><b><Icono nombre="reloj" />Lo manda el Dueño</b></div>
  </Confirmar>
{/if}
