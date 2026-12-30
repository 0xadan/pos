<script lang="ts">
  // El Dueño arma un pedido con la lista sugerida y lo manda a quien compra o al proveedor (RF-18, RF-78, RF-90;
  // láminas 04b «Armar el pedido» y 04n).
  import { onDestroy, onMount } from 'svelte'
  import type { Api } from '../../lib/api'
  import { crearClienteReposicion, type MotivoPedido, type Reposicion } from '../../lib/reposicionApi'
  import Barra from '../componentes/Barra.svelte'
  import BuscarProducto from '../componentes/BuscarProducto.svelte'
  import Confirmar from '../componentes/Confirmar.svelte'
  import ElegirProveedor from '../componentes/ElegirProveedor.svelte'
  import Esqueleto from '../componentes/Esqueleto.svelte'
  import Franja from '../componentes/Franja.svelte'
  import Hoja from '../componentes/Hoja.svelte'
  import HojaMandar from '../componentes/HojaMandar.svelte'
  import Icono from '../componentes/Icono.svelte'
  import Listo from '../componentes/Listo.svelte'
  import SelloMotivo from '../componentes/SelloMotivo.svelte'
  import { salvoOcupado } from '../lib/atras'
  import { textoFallo, type Avisar } from '../lib/avisos'
  import { plata, type Catalogo } from '../lib/fichaCelular'
  import { atrasDe } from '../lib/pasos.svelte'
  import { agregar, armar, cuantos, detalleDe, enBultos, mover, pedidos as enPedido, periodo, suma, type RenglonSugerido } from '../lib/pedidoSugerido'
  import { sinCosto, textoProductos, type ClientePedidos, type Comprador, type DatosEncargo, type Pedido, type Proveedor } from '../lib/pedidosCelular'
  import { crearUnoPorVez } from '../lib/unoPorVez'

  let {
    id: inicial,
    api,
    pedidos,
    catalogo,
    yo,
    franja,
    avisar,
    listado,
    mandada,
  }: {
    /** null: uno nuevo. */
    id: number | null
    api: Pick<Api, 'pedir'>
    pedidos: ClientePedidos
    catalogo: Catalogo
    yo: { usuarioId: number; nombre: string }
    franja: 'conectado' | 'sin_red'
    avisar: Avisar
    listado: string
    /** Baja la compra a este celular («Voy yo»). */
    mandada: () => Promise<void>
  } = $props()

  type Paso = 'proveedor' | 'lista' | 'elegir' | 'camara' | 'buscar' | 'descartar'
  type Hecho = { a: 'celular'; quien: Comprador; pedido: number } | { a: 'whatsapp'; enlace: string | null }

  // svelte-ignore state_referenced_locally
  const primero: Paso = inicial === null ? 'proveedor' : 'lista'
  // svelte-ignore state_referenced_locally
  let id = $state(inicial)
  let paso = $state<Paso>(primero)
  let proveedores = $state.raw<Proveedor[] | null>(null)
  let proveedor = $state.raw<Proveedor | null>(null)
  let repo = $state.raw<Reposicion | null>(null)
  let lista = $state.raw<RenglonSugerido[] | null>(null)
  let filtro = $state<MotivoPedido | null>(null)
  let error = $state<string | null>(null)
  let errorHoja = $state<string | null>(null)
  let ocupado = $state(false)
  let hoja = $state<'salir' | 'mandar' | 'whatsapp' | 'sin_telefono' | null>(null)
  let hecho = $state.raw<Hecho | null>(null)

  const van = $derived(enPedido(lista ?? []))
  const huella = $derived(JSON.stringify(van.map((r) => [r.productoId, r.cantidad, r.piezas])))
  /** Como estaba al abrirlo o al guardarlo. */
  let base = $state('')
  /** Lo que ya está en la PC tal cual: no se guarda de nuevo. */
  let enLaPC: string | null = null
  const cambio = $derived(lista !== null && huella !== base)
  const visibles = $derived((lista ?? []).filter((r) => filtro === null || r.motivo === filtro))
  const rubros = $derived([...new Set(visibles.map((r) => r.rubro))])
  const deMotivo = (m: MotivoPedido) => (lista ?? []).filter((r) => r.motivo === m).length
  const falta = $derived(sinCosto(van))
  const titulo = $derived(proveedor === null ? 'Pedido' : `Pedido a ${proveedor.nombre}`)

  const salir = () => location.replace(listado)
  function atras(): void {
    if (hecho !== null) salir()
    else if (paso !== 'lista') paso = 'lista'
    else if (cambio) hoja = 'salir'
    else {
      paso = 'proveedor'
      lista = null
      error = null
    }
  }
  atrasDe(() => ocupado || hecho !== null || paso !== primero || cambio, salvoOcupado(() => ocupado, atras))

  const turno = crearUnoPorVez()
  onDestroy(() => turno.anular())

  /** La lista sugerida del proveedor con lo que ya tenga guardado. */
  async function traer(p: Proveedor, previo: Pedido | null) {
    return { p, previo, r: await crearClienteReposicion(api as Api).reposicion({ proveedorId: p.id }) }
  }
  function poner({ p, previo, r }: Awaited<ReturnType<typeof traer>>): void {
    proveedor = p
    repo = r
    id = previo?.id ?? null
    lista = armar(r, p.id, previo?.renglones ?? null)
    base = huella
    enLaPC = null
    filtro = null
    paso = 'lista'
  }

  async function cargar(): Promise<void> {
    error = null
    if (inicial === null) {
      try {
        proveedores = await pedidos.proveedores()
      } catch (e) {
        error = textoFallo(e)
      }
      return
    }
    await turno.correr(
      async () => {
        const previo = await pedidos.ver(inicial)
        return traer({ id: previo.proveedorId, nombre: previo.proveedor }, previo)
      },
      poner,
      (e) => (error = textoFallo(e)),
    )
  }
  onMount(() => void cargar())

  async function elegirProveedor(p: Proveedor): Promise<void> {
    error = null
    await turno.correr(
      async () => {
        // Ya hay uno en espera para ese proveedor: se sigue ese.
        const hay = (await pedidos.listar()).find((x) => x.proveedorId === p.id)
        return traer(p, hay ? await pedidos.ver(hay.id) : null)
      },
      (t) => {
        poner(t)
        if (t.previo) avisar('Ya había un pedido en espera: seguí con ese')
      },
      (e) => (error = textoFallo(e)),
    )
  }

  async function elegido(productoId: number): Promise<void> {
    try {
      const f = await catalogo.ficha(productoId)
      if (f.sinPrecioFijo) avisar('Ese producto no se puede pedir.')
      else {
        if (van.some((r) => r.productoId === f.id)) avisar(`${f.nombre} ya está en el pedido`)
        lista = agregar(lista ?? [], f)
        filtro = null
      }
      paso = 'lista'
    } catch (e) {
      avisar(textoFallo(e))
    }
  }

  /** Lo deja en la PC y devuelve su id. Si ya está igual no lo toca: pudo haberse mandado y perderse la respuesta. */
  async function guardar(): Promise<number> {
    if (id !== null && enLaPC === huella) return id
    const va = huella
    id = await pedidos.guardar(proveedor!.id, van, id)
    base = va
    enLaPC = va
    return id
  }

  async function hacer(que: () => Promise<void>, fallar: (texto: string) => void): Promise<void> {
    if (ocupado) return
    ocupado = true
    errorHoja = null
    try {
      await que()
    } catch (e) {
      fallar(textoFallo(e))
    } finally {
      ocupado = false
    }
  }
  const enHoja = (texto: string) => (errorHoja = texto)

  const guardarYSalir = () =>
    void hacer(async () => {
      await guardar()
      salir()
    }, enHoja)

  async function mandar(d: DatosEncargo, quien: Comprador): Promise<void> {
    if (ocupado) return
    ocupado = true
    try {
      const pedido = await guardar()
      await pedidos.encargar(pedido, d)
      if (quien.id === yo.usuarioId) await mandada()
      hoja = null
      hecho = { a: 'celular', quien, pedido }
    } finally {
      ocupado = false
    }
  }

  const abrirWhatsApp = () => void hacer(async () => void (hoja = (await pedidos.tieneTelefono(await guardar())) ? 'whatsapp' : 'sin_telefono'), avisar)
  const enviar = () =>
    void hacer(async () => {
      const enlace = await pedidos.enviar(await guardar())
      hoja = null
      hecho = { a: 'whatsapp', enlace }
    }, enHoja)
  const descartar = () =>
    void hacer(async () => {
      await pedidos.descartar(id!)
      salir()
    }, avisar)
</script>

{#snippet fallo(texto: string | null)}
  {#if texto}<p class="fallo" role="alert"><Icono nombre="error" />{texto}</p>{/if}
{/snippet}

{#if hecho}
  {@const h = hecho}
  <Listo
    {titulo}
    {franja}
    texto={h.a === 'celular' ? 'Compra mandada' : 'Pedido mandado'}
    detalle={h.a === 'whatsapp' ? 'Falta tocar enviar en WhatsApp.' : h.quien.id === yo.usuarioId ? 'Ya la tenés en Inicio.' : `${h.quien.nombre} la ve en su celular.`}
    volver={salir}
  >
    {#snippet accion()}
      {#if h.a === 'whatsapp' && h.enlace}
        <a class="btn lleno principal ancho" href={h.enlace} target="_blank" rel="noopener noreferrer"><Icono nombre="compartir" />Abrir WhatsApp</a>
      {:else if h.a === 'celular' && h.quien.id === yo.usuarioId}
        <button type="button" class="btn lleno principal ancho" onclick={() => location.replace(`#/compra/${h.pedido}`)}>Empezar la compra</button>
      {/if}
      <button type="button" class="btn borde ancho" onclick={salir}>Volver a Pedidos</button>
    {/snippet}
  </Listo>
{:else if paso === 'proveedor'}
  <ElegirProveedor {proveedores} {franja} {error} paso={null} reintentar={() => void cargar()} elegir={(p) => void elegirProveedor(p)} />
{:else if paso === 'elegir' || paso === 'camara' || paso === 'buscar'}
  <BuscarProducto {titulo} {franja} {catalogo} {paso} ir={(p) => (paso = p)} elegido={(p) => void elegido(p)} noEsta={() => avisar('Este producto no está cargado')}>
    {#snippet antes()}<h2 class="pregunta">¿Qué producto agregás?</h2>{/snippet}
  </BuscarProducto>
{:else if paso === 'descartar'}
  <Confirmar
    {titulo}
    {franja}
    pregunta="¿Descartar este pedido?"
    sobre="{proveedor?.nombre} · {textoProductos(van.length)}"
    boton={{ texto: 'Sí, descartar', icono: 'basura' }}
    peligro
    {ocupado}
    confirmar={descartar}
  >
    <p class="nota">Se borra de tu lista. No se puede deshacer.</p>
  </Confirmar>
{:else}
  <Barra {titulo} atras={() => history.back()}>
    {#snippet acciones()}
      {#if lista}<button type="button" class="btn-icono" aria-label="Agregar un producto" onclick={() => (paso = 'elegir')}><Icono nombre="sumar" /></button>{/if}
    {/snippet}
  </Barra>
  <Franja estado={franja} />
  {#if lista === null || repo === null}
    <main class="cuerpo">
      {@render fallo(error)}
      {#if error}<button type="button" class="btn borde ancho" onclick={() => void cargar()}>Probar de nuevo</button>{:else}<Esqueleto />{/if}
    </main>
  {:else}
    <div class="cuenta-fija" data-testid="suma-pedido">
      <div class="n"><span>Suma</span><b>{plata(suma(lista))}</b><span>{textoProductos(cuantos(lista))}</span></div>
    </div>
    <main class="cuerpo">
      {#if lista.length === 0}
        <div class="vacio">
          <Icono nombre="ok" /><b>No hay nada para sugerir</b>
          <button type="button" class="btn borde" onclick={() => (paso = 'elegir')}><Icono nombre="sumar" />Agregar un producto</button>
        </div>
      {:else}
        <div class="chips fila" role="group" aria-label="Qué mirar">
          {#each [[null, periodo(repo)], ['SE_ACABO', `Se acabó · ${deMotivo('SE_ACABO')}`], ['QUEDA_POCO', `Queda poco · ${deMotivo('QUEDA_POCO')}`]] as const as [m, texto] (texto)}
            <button type="button" class="chip" aria-pressed={filtro === m} onclick={() => (filtro = m)}>{#if filtro === m}<Icono nombre="tilde" />{/if}{texto}</button>
          {/each}
        </div>
        {#each rubros as rubro (rubro)}
          <h2 class="rotulo">{rubro === '' ? 'Agregados' : rubro}</h2>
          <div class="panel">
            {#each visibles.filter((r) => r.rubro === rubro) as r (r.productoId)}
              {@const que = r.pesable ? 'kilo' : r.paso > 1 ? 'bulto' : 'unidad'}
              {@const un = que === 'unidad' ? 'Una' : 'Un'}
              <div class="renglon sugerido">
                <span class="t"><b>{r.nombre}</b><small>{detalleDe(r, yo.nombre)}</small></span>
                <span class="fin">
                  {#if r.motivo}<SelloMotivo motivo={r.motivo} />{/if}
                  <span class="contador">
                    <button type="button" class="btn-icono" aria-label="{un} {que} menos de {r.nombre}" disabled={r.cantidad === 0} onclick={() => (lista = mover(lista!, r.productoId, -1))}><Icono nombre="restar" /></button>
                    <b>{enBultos(r)}</b>
                    <button type="button" class="btn-icono" aria-label="{un} {que} más de {r.nombre}" onclick={() => (lista = mover(lista!, r.productoId, 1))}><Icono nombre="sumar" /></button>
                  </span>
                </span>
              </div>
            {/each}
          </div>
        {/each}
        {#if falta}<p class="nota">{falta}</p>{/if}
      {/if}
      {#if id !== null}
        <button type="button" class="btn texto peligro-texto ancho" disabled={ocupado} onclick={() => (paso = 'descartar')}><Icono nombre="basura" />Descartar</button>
      {/if}
    </main>
    <div class="pie-fijo-app">
      <button type="button" class="btn-icono con-borde" aria-label="Mandar el pedido por WhatsApp" disabled={ocupado || van.length === 0} onclick={abrirWhatsApp}><Icono nombre="compartir" /></button>
      <button type="button" class="btn lleno principal crece" disabled={ocupado || van.length === 0} onclick={() => (hoja = 'mandar')}>Mandar al celular…</button>
    </div>
  {/if}
  {#if hoja === 'mandar'}
    <HojaMandar opciones={pedidos.opciones} {mandar} cerrar={() => (hoja = null)} />
  {:else if hoja === 'salir'}
    <Hoja titulo="¿Guardar el pedido?" cerrar={() => ocupado || (hoja = null)}>
      <p class="nota">Queda en Pedidos, para seguirlo acá o en la PC.</p>
      {@render fallo(errorHoja)}
      {#snippet pie()}
        <button type="button" class="btn texto" disabled={ocupado} onclick={salir}>No guardar</button>
        <button type="button" class="btn lleno principal" disabled={ocupado || van.length === 0} onclick={guardarYSalir}>Guardar</button>
      {/snippet}
    </Hoja>
  {:else if hoja === 'whatsapp' || hoja === 'sin_telefono'}
    {@const puede = hoja === 'whatsapp'}
    <Hoja titulo="Mandar por WhatsApp" cerrar={() => ocupado || (hoja = null)}>
      <p class="nota">
        {puede
          ? `${textoProductos(van.length)} a ${proveedor?.nombre}. Una vez mandado, el pedido no se cambia.`
          : `${proveedor?.nombre} no tiene un teléfono que sirva. Se carga en Proveedores, en la PC.`}
      </p>
      {@render fallo(errorHoja)}
      {#snippet pie()}
        <button type="button" class="btn texto" disabled={ocupado} onclick={() => (hoja = null)}>Cancelar</button>
        <button type="button" class="btn lleno principal" disabled={!puede || ocupado} onclick={enviar}>{puede ? 'Mandar' : 'Sin teléfono'}</button>
      {/snippet}
    </Hoja>
  {/if}
{/if}
