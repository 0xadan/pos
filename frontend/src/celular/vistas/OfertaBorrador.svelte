<script lang="ts">
  // Lámina 04f §6: hacer una oferta por pasos, verla, cambiarla y descartarla. Queda en borrador hasta que el Dueño la
  // activa en la PC.
  import { onMount } from 'svelte'
  import type { Api } from '../../lib/api'
  import { fechaCorta, hoyAR } from '../../lib/fechaAR'
  import { crearClienteProductos } from '../../lib/productosApi'
  import BotonGrande from '../componentes/BotonGrande.svelte'
  import BuscarProducto from '../componentes/BuscarProducto.svelte'
  import CampoMonto from '../componentes/CampoMonto.svelte'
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
  import { leerMonto } from '../lib/montoCampo'
  import {
    diaDe,
    fechasOferta,
    huellaPrecio,
    nombreOferta,
    porDefecto,
    precioTrasElegir,
    vigencia,
    type ClienteOfertas,
    type DatosOferta,
    type OfertaCelular,
    type TipoBorrador,
  } from '../lib/ofertasCelular'
  import { atrasDe } from '../lib/pasos.svelte'

  let {
    id,
    api,
    ofertas,
    catalogo,
    yo,
    franja,
    avisar,
    listado,
  }: {
    /** null: una nueva. */
    id: number | null
    api: Pick<Api, 'pedir'>
    ofertas: ClienteOfertas
    catalogo: Catalogo
    yo: string
    franja: 'conectado' | 'sin_red'
    avisar: Avisar
    /** A dónde se vuelve. */
    listado: string
  } = $props()

  type Paso = 'ver' | 'elegir' | 'camara' | 'buscar' | 'tipo' | 'precio' | 'fechas' | 'resumen' | 'descartar'
  const NUMERO: Partial<Record<Paso, number>> = { elegir: 1, tipo: 2, precio: 3, fechas: 4 }

  // svelte-ignore state_referenced_locally
  let paso = $state<Paso>(id === null ? 'elegir' : 'ver')
  let antes = $state.raw<Paso[]>([])
  let previa = $state.raw<OfertaCelular | null>(null)
  let producto = $state.raw<{ id: number; nombre: string; pesable: boolean; precio: number | null; costo: number | null } | null>(null)
  let tipo = $state<TipoBorrador>('PRECIO')
  let textoPrecio = $state('')
  let cantidad = $state('2')
  let dias = $state(porDefecto(hoyAR()))
  let error = $state<string | null>(null)
  let ocupado = $state(false)
  let fallo = $state<FalloSimple | null>(null)
  let guardada = $state(false)
  let pendiente: (() => void) | null = null

  const precio = $derived(leerMonto(textoPrecio))
  const llevando = $derived(/^\d{1,5}$/.test(cantidad.trim()) && Number(cantidad) >= 2 ? Number(cantidad) : null)

  function datos(): DatosOferta | null {
    if (producto === null || precio === null || precio <= 0 || (tipo === 'CANTIDAD' && llevando === null)) return null
    return {
      // Un título puesto en la PC se conserva.
      titulo: previa !== null && previa.titulo !== previa.producto ? previa.titulo : '',
      tipo,
      productoId: producto.id,
      precio,
      ...(tipo === 'CANTIDAD' ? { cantidadMinima: llevando! } : {}),
      ...vigencia(dias, previa),
      dias: previa?.dias ?? [],
    }
  }

  // Lo que dice el servidor del precio escrito: solo vale para lo que se consultó.
  let evaluado = $state.raw<{ de: string; precioNormal: number; bajoMinimo: boolean } | null>(null)
  let sinEvaluar = $state<string | null>(null)
  const huella = $derived(huellaPrecio(producto?.id ?? null, tipo, precio, llevando))
  const actual = $derived(evaluado?.de === huella ? evaluado : null)
  const mal = $derived(
    actual === null
      ? null
      : (precio ?? 0) >= actual.precioNormal
        ? 'Tiene que ser más bajo que el precio normal.'
        : actual.bajoMinimo
          ? 'Queda por debajo del mínimo. Probá con un precio más alto.'
          : null,
  )
  const puedeSeguir = $derived(datos() !== null && mal === null && (actual !== null || sinEvaluar === huella))

  $effect(() => {
    if (paso !== 'precio') return
    const de = huella
    const d = datos()
    if (d === null) return
    let viva = true
    const espera = setTimeout(() => {
      ofertas.simular(d, id).then(
        (r) => viva && (evaluado = { de, ...r }),
        // Sin respuesta se puede seguir: lo controla el servidor al guardar.
        () => viva && (sinEvaluar = de),
      )
    }, 300)
    return () => {
      viva = false
      clearTimeout(espera)
    }
  })

  function atras(): void {
    const p = antes.at(-1)
    if (p === undefined) return
    antes = antes.slice(0, -1)
    paso = p
    fallo = null
    error = null
  }
  atrasDe(() => ocupado || (antes.length > 0 && !guardada), salvoOcupado(() => ocupado, atras))

  function ir(p: Paso): void {
    antes = [...antes, paso]
    paso = p
    error = null
  }

  async function cargarProducto(productoId: number): Promise<void> {
    const p = await crearClienteProductos(api as Api).ver(productoId)
    textoPrecio = precioTrasElegir(producto?.id ?? null, p.id, textoPrecio)
    producto = {
      id: p.id,
      nombre: p.nombre,
      pesable: p.tipo === 'PESABLE',
      precio: p.tipo === 'PESABLE' ? p.precioKgCentavos : p.tipo === 'NORMAL' ? p.precioVentaCentavos : null,
      costo: p.costoCentavos > 0 ? p.costoCentavos : null,
    }
    if (producto.pesable) tipo = 'PRECIO'
  }

  async function elegido(productoId: number): Promise<void> {
    try {
      await cargarProducto(productoId)
    } catch (e) {
      avisar(textoFallo(e))
      return
    }
    // La cámara o la búsqueda vuelven al primer paso antes de avanzar.
    paso = 'elegir'
    antes = []
    if (producto?.precio === null) {
      avisar('Ese producto no tiene precio fijo.')
      return
    }
    ir(producto?.pesable ? 'precio' : 'tipo')
  }

  async function cargar(): Promise<void> {
    if (id === null) return
    error = null
    try {
      previa = await ofertas.ver(id)
    } catch (e) {
      error = textoFallo(e)
    }
  }
  onMount(() => void cargar())

  async function cambiar(): Promise<void> {
    const o = previa
    if (o === null || o.productoId === null) return
    error = null
    try {
      await cargarProducto(o.productoId)
    } catch (e) {
      error = textoFallo(e)
      return
    }
    tipo = o.tipo === 'CANTIDAD' ? 'CANTIDAD' : 'PRECIO'
    textoPrecio = plata(o.precio).slice(1)
    cantidad = String(o.cantidadMinima ?? 2)
    dias = { desde: diaDe(o.desde), hasta: diaDe(o.hasta) }
    ir(o.pesable ? 'precio' : 'tipo')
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

  const guardar = () => {
    const d = datos()
    if (d !== null) void hacer(() => ofertas.guardar(d, id), () => (guardada = true))
  }
  const salir = () => location.replace(listado)
  // Lo descartado sale de la lista sin aviso.
  const descartar = () => void hacer(() => ofertas.descartar(id!), salir)

  const titulo = $derived(id === null ? 'Hacer una oferta' : 'Oferta')
  const precioTexto = $derived(producto?.pesable ? `${plata(precio ?? 0)} el kilo` : plata(precio ?? 0))
  const conPie = 'btn lleno principal ancho'
</script>

{#snippet numero()}<p class="paso">Paso {NUMERO[paso]} de 4</p>{/snippet}

{#snippet seguir(puede: boolean, hacia: Paso)}
  <button type="button" class={conPie} disabled={!puede} onclick={() => ir(hacia)}>Seguir</button>
{/snippet}

{#snippet filas(normal: number | null, oferta: string, desde: string, hasta: string, nombre: string)}
  <div class="panel datos">
    <div class="dato"><span>Producto</span><b>{nombre}</b></div>
    {#if normal !== null}<div class="dato"><span>Precio normal</span><b>{plata(normal)}</b></div>{/if}
    <div class="dato grande"><span>Precio de oferta</span><b>{oferta}</b></div>
    <div class="dato"><span>Desde</span><b>{fechaCorta(desde)}</b></div>
    <div class="dato"><span>Hasta</span><b>{fechaCorta(hasta)}</b></div>
  </div>
{/snippet}

{#if guardada}
  <Listo {titulo} {franja} texto="Oferta guardada" detalle="Espera al Dueño. Hasta entonces, la caja cobra el precio normal." volver={salir} />
{:else if fallo}
  <Fallo {titulo} {franja} {fallo} probar={() => pendiente?.()} volver={() => (fallo = null)} />
{:else if paso === 'elegir' || paso === 'camara' || paso === 'buscar'}
  <BuscarProducto
    titulo="Hacer una oferta"
    {franja}
    {catalogo}
    {paso}
    ir={(p) => ir(p)}
    elegido={(p) => void elegido(p)}
    noEsta={() => avisar('Este producto no está cargado')}
  >
    {#snippet antes()}
      {@render numero()}
      <h2 class="pregunta">¿De qué producto?</h2>
    {/snippet}
  </BuscarProducto>
{:else if paso === 'ver' && previa === null}
  <PantallaSimple {titulo} {franja}>
    {#if error}
      <p class="fallo" role="alert"><Icono nombre="error" />{error}</p>
      <button type="button" class="btn borde ancho" onclick={() => void cargar()}>Probar de nuevo</button>
    {:else}
      <Esqueleto />
    {/if}
  </PantallaSimple>
{:else if paso === 'ver' && previa}
  {@const o = previa}
  <PantallaSimple titulo="Oferta" {franja}>
    <div><EsperaAlDueno /></div>
    {#if o.editable}
      {@render filas(
        o.precioNormal,
        o.tipo === 'CANTIDAD' ? `Llevando ${o.cantidadMinima}, pagan ${plata(o.precio)}` : o.pesable ? `${plata(o.precio)} el kilo` : plata(o.precio),
        diaDe(o.desde),
        diaDe(o.hasta),
        o.producto,
      )}
    {:else}
      <p class="sobre">{nombreOferta(o)}<br />{fechasOferta(o)}</p>
    {/if}
    {#if o.armadaPor !== null && o.armadaPor !== yo}<p class="nota">Armada por {o.armadaPor}</p>{/if}
    {#if error}<p class="fallo" role="alert"><Icono nombre="error" />{error}</p>{/if}
    {#if o.editable}
      <button type="button" class="btn borde ancho" onclick={() => void cambiar()}><Icono nombre="lapiz" />Cambiar</button>
      <button type="button" class="btn texto peligro-texto ancho" onclick={() => ir('descartar')}><Icono nombre="basura" />Descartar</button>
    {:else}
      <p class="nota">Esta oferta se edita en la PC.</p>
    {/if}
  </PantallaSimple>
{:else if paso === 'descartar' && previa}
  <Confirmar
    titulo="Oferta"
    {franja}
    pregunta="¿Descartar esta oferta?"
    sobre={nombreOferta(previa)}
    boton={{ texto: 'Sí, descartar', icono: 'basura' }}
    peligro
    {ocupado}
    confirmar={descartar}
  >
    <p class="nota">Se borra de tu lista. No se puede deshacer.</p>
  </Confirmar>
{:else if paso === 'tipo' && producto}
  <PantallaSimple {titulo} {franja}>
    {@render numero()}
    <h2 class="pregunta">¿Cómo es la oferta?</h2>
    <p class="sobre">{producto.nombre}</p>
    <div class="botones-grandes">
      <BotonGrande
        icono="oferta"
        texto="Precio más bajo"
        detalle="Cada uno sale menos"
        onclick={() => {
          if (tipo !== 'PRECIO') textoPrecio = ''
          tipo = 'PRECIO'
          ir('precio')
        }}
      />
      <BotonGrande
        icono="caja"
        texto="Llevando varios"
        detalle="Por ejemplo, 2 por $3.500,00"
        onclick={() => {
          if (tipo !== 'CANTIDAD') textoPrecio = ''
          tipo = 'CANTIDAD'
          ir('precio')
        }}
      />
    </div>
  </PantallaSimple>
{:else if paso === 'precio' && producto}
  <PantallaSimple {titulo} {franja}>
    {@render numero()}
    {#if tipo === 'CANTIDAD'}
      <h2 class="pregunta">¿Cuántos, y a cuánto?</h2>
      <p class="sobre">
        {producto.nombre}<small>Cada uno sale {plata(producto.precio ?? 0)}{producto.costo === null ? '' : ` · costo ${plata(producto.costo)}`}</small>
      </p>
      <label class="campo" class:mal={llevando === null}>
        <span>Llevando</span>
        <span class="caja"><input type="text" inputmode="numeric" name="cantidad" autocomplete="off" bind:value={cantidad} /><span class="u">unidades</span></span>
      </label>
    {:else}
      <h2 class="pregunta">{producto.pesable ? '¿A cuánto queda el kilo?' : '¿A cuánto queda?'}</h2>
      <p class="sobre">{producto.nombre}</p>
      <div class="panel datos">
        <div class="dato grande"><span>Precio normal</span><b>{plata(producto.precio ?? 0)}</b></div>
        {#if producto.costo !== null}<div class="dato"><span>Costo</span><b>{plata(producto.costo)}</b></div>{/if}
      </div>
    {/if}
    <label class="campo importe" class:mal={mal !== null}>
      <span>{tipo === 'CANTIDAD' ? 'Pagan por todos' : 'Precio de oferta'}</span>
      <span class="caja"><span class="u" aria-hidden="true">$</span><CampoMonto name="oferta" bind:value={textoPrecio} aria-invalid={mal !== null} /></span>
    </label>
    {#if textoPrecio.trim() !== '' && precio === null}<p class="fallo" role="alert">No se entiende el importe.</p>{/if}
    {#if mal}<p class="fallo" role="alert"><Icono nombre="error" />{mal}</p>{/if}
    {#snippet accion()}{@render seguir(puedeSeguir, 'fechas')}{/snippet}
  </PantallaSimple>
{:else if paso === 'fechas'}
  {@const alReves = dias.desde !== '' && dias.hasta !== '' && dias.hasta < dias.desde}
  <PantallaSimple {titulo} {franja}>
    {@render numero()}
    <h2 class="pregunta">¿Desde cuándo y hasta cuándo?</h2>
    <label class="campo">
      <span>Desde</span>
      <span class="caja"><input type="date" name="desde" bind:value={dias.desde} /></span>
    </label>
    <label class="campo" class:mal={alReves}>
      <span>Hasta</span>
      <span class="caja"><input type="date" name="hasta" bind:value={dias.hasta} /></span>
    </label>
    {#if alReves}<p class="fallo" role="alert"><Icono nombre="error" />La fecha de fin tiene que ser después de la de inicio.</p>{/if}
    {#snippet accion()}{@render seguir(dias.desde !== '' && dias.hasta !== '' && !alReves, 'resumen')}{/snippet}
  </PantallaSimple>
{:else if producto}
  <Confirmar {titulo} {franja} pregunta="Vas a guardar esta oferta" boton={{ texto: 'Guardar para que el Dueño la vea', icono: 'tilde' }} {ocupado} confirmar={guardar}>
    {@render filas(
      actual?.precioNormal ?? (tipo === 'PRECIO' ? producto.precio : null),
      tipo === 'CANTIDAD' ? `Llevando ${llevando}, pagan ${plata(precio ?? 0)}` : precioTexto,
      dias.desde,
      dias.hasta,
      producto.nombre,
    )}
    <div class="caja-aviso info" role="status"><b><Icono nombre="reloj" />Empieza cuando el Dueño la active</b></div>
  </Confirmar>
{/if}
