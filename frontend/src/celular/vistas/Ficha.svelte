<script lang="ts">
  // Láminas 04 y 04d «Ficha»: todo a la vista. El Cajero no ve costo ni ganancia (el backend no se los manda).
  import { onMount, untrack } from 'svelte'
  import { ErrorApi } from '../../lib/api'
  import { cuandoVisible } from '../../lib/fechaAR'
  import Barra from '../componentes/Barra.svelte'
  import CambiarPrecio from '../componentes/CambiarPrecio.svelte'
  import Esqueleto from '../componentes/Esqueleto.svelte'
  import Franja from '../componentes/Franja.svelte'
  import Icono from '../componentes/Icono.svelte'
  import ListaCostos from '../componentes/ListaCostos.svelte'
  import type { Rol } from '../lib/apiCelular'
  import { imprimirYa, textoFallo, SIN_IMPRIMIR, SUBE_SOLO, type Avisar } from '../lib/avisos'
  import { anotarProducto, deshacerCon, seCorto, type ColaDeProductos, type TipoDeProducto } from '../lib/anotarProducto'
  import { NO_ESTA } from '../lib/catalogoConCopia'
  import type { Cotizacion } from '../lib/costosCelular'
  import { cuando, ganancia, los100g, plata, type Catalogo, type Ficha } from '../lib/fichaCelular'
  import type { ProductosCelular } from '../lib/productosCelular'
  import { precioDeCopia } from '../lib/textoCopia'

  let {
    id,
    rol,
    catalogo,
    productos,
    franja,
    avisar,
    costos = undefined,
    anotaciones,
  }: {
    anotaciones: ColaDeProductos
    /** Encargado (lámina 04f): el costo en las listas, en la misma ficha. */
    costos?: () => Promise<Cotizacion[]>
    id: number
    rol: Rol
    catalogo: Catalogo
    productos: ProductosCelular
    franja: 'conectado' | 'sin_red'
    avisar: Avisar
  } = $props()

  // Fijo: «Deshacer» puede tocarse cuando ya se salió de la ficha (la vista se rehace por producto).
  // svelte-ignore state_referenced_locally
  const producto = id

  let ficha = $state.raw<Ficha | null>(null)
  let error = $state<string | null>(null)
  let cambiando = $state(false)
  let ocupado = $state(false)

  // Solo el Dueño cambia un precio que mueve otros productos.
  const puedeCambiar = $derived(ficha !== null && !ficha.sinPrecioFijo && ficha.precio !== null && (rol === 'DUENO' || ficha.grupo === null))

  let cotizaciones = $state.raw<Cotizacion[] | null>(null)

  async function cargar(): Promise<void> {
    error = null
    try {
      ficha = await catalogo.ficha(producto)
    } catch (e) {
      // La que se estaba viendo es de la PC y no se puede decir de cuándo es.
      if (e instanceof ErrorApi && e.codigo === NO_ESTA) ficha = null
      error = textoFallo(e)
    }
  }
  function cerrar(): void {
    cambiando = false
    if (franja === 'sin_red') void cargar()
  }
  // También al cortarse o volver la conexión. Con el cambio de precio abierto, no: se perdería lo escrito.
  $effect(() => {
    void franja
    if (!untrack(() => cambiando)) untrack(() => void cargar())
  })
  onMount(() => {
    void costos?.().then(
      (c) => (cotizaciones = c),
      () => {},
    )
  })

  /** Sin conexión, o si se corta justo: queda en el celular y sube solo (RN-29). */
  async function anotarSinRed(tipo: TipoDeProducto): Promise<void> {
    if (!ficha || anotaciones.tiene(tipo, producto)) return
    ocupado = true
    try {
      const deshacer = await anotarProducto(anotaciones, tipo, ficha)
      avisar(`${tipo === 'FALTANTE' ? 'Anotado' : 'Etiqueta pedida'}. ${SUBE_SOLO}`, deshacerCon(avisar, deshacer))
    } catch (e) {
      avisar(textoFallo(e))
    } finally {
      ocupado = false
    }
  }

  async function imprimir(): Promise<void> {
    ocupado = true
    try {
      const et = await productos.encolarEtiqueta(producto)
      const salida = await imprimirYa(productos, [et.id])
      avisar(salida === null ? SIN_IMPRIMIR : salida || 'Etiqueta impresa')
      await cargar()
    } catch (e) {
      if (seCorto(e)) return await anotarSinRed('ETIQUETA')
      avisar(textoFallo(e))
    } finally {
      ocupado = false
    }
  }

  async function faltante(anotar: boolean, conDeshacer = true): Promise<void> {
    ocupado = true
    try {
      if (anotar) await catalogo.anotarFaltante(producto)
      else await catalogo.quitarFaltante(producto)
      await cargar()
      if (conDeshacer) avisar(anotar ? 'Anotado en Faltantes' : 'Quitado de Faltantes', () => void faltante(!anotar, false))
    } catch (e) {
      if (seCorto(e) && anotar) return await anotarSinRed('FALTANTE')
      avisar(textoFallo(e))
    } finally {
      ocupado = false
    }
  }
</script>

<Barra titulo="Producto" atras={() => history.back()} />
<Franja estado={franja} />
<main class="cuerpo">
  {#if ficha}
    <div class="cab-prod">
      <div><b>{ficha.nombre}</b><small>{[ficha.codigo, ficha.rubro].filter(Boolean).join(' · ')}</small></div>
    </div>
    <div class="placa grande">
      <small>{ficha.pesable ? 'Precio por kilo' : 'Precio de venta'}</small>
      <strong>{ficha.precio === null ? 'Sin precio fijo' : plata(ficha.precio)}</strong>
      {#if ficha.pesable && ficha.precio !== null}<em>{los100g(ficha.precio)}</em>{/if}
      {#if ficha.costo !== null && ficha.precio !== null}
        <em>Costo {plata(ficha.costo)}{ficha.pesable ? ' el kilo' : ''}{ficha.conGanancia ? ` · ${ganancia(ficha.precio, ficha.costo)}` : ''}</em>
      {/if}
      {#if ficha.deCopia}<em>{precioDeCopia(ficha.deCopia)}</em>{/if}
    </div>
    {#if ficha.deCopia}
      <button type="button" class="btn lleno principal ancho" disabled><Icono nombre="lapiz" />Cambiar precio</button>
      {#if franja === 'sin_red'}
        <p class="nota">Para cambiar el precio hace falta conexión con el local.</p>
      {:else}
        <p class="nota">La PC no contestó.</p>
        <button type="button" class="btn borde ancho" onclick={() => void cargar()}>Probar de nuevo</button>
      {/if}
      {#if !ficha.sinPrecioFijo}
        {@const [pedida, anotado] = [anotaciones.tiene('ETIQUETA', id), anotaciones.tiene('FALTANTE', id)]}
        <div class="opciones acciones-ficha">
          <button type="button" class="btn borde" disabled={ocupado || pedida} onclick={() => void anotarSinRed('ETIQUETA')}><Icono nombre={pedida ? 'tilde' : 'etiqueta'} />Pedir etiqueta</button>
          <button type="button" class="btn borde" disabled={ocupado || anotado} onclick={() => void anotarSinRed('FALTANTE')}><Icono nombre={anotado ? 'tilde' : 'falta'} />Se acabó</button>
        </div>
      {/if}
    {:else if puedeCambiar}
      <button type="button" class="btn lleno principal ancho" onclick={() => (cambiando = true)}><Icono nombre="lapiz" />Cambiar precio</button>
    {:else if rol === 'ENCARGADO' && ficha.grupo !== null}
      <div class="caja-aviso info" role="status">
        <b><Icono nombre="error" />Este precio lo cambia solo el Dueño</b>{ficha.grupo.cantidad > 1
          ? `Comparte precio con otros ${ficha.grupo.cantidad - 1} productos.`
          : 'Está en un grupo de precio.'}
      </div>
    {:else if rol === 'CAJERO' && ficha.grupo !== null}
      <div class="caja-aviso apagado" role="status">
        <b><Icono nombre="apagado" />{ficha.grupo.cantidad > 1 ? `Comparte precio con otros ${ficha.grupo.cantidad - 1}` : 'Está en un grupo de precio'}</b>Lo cambia el Dueño.
      </div>
    {/if}
    {#if !ficha.deCopia}
      <div class="opciones acciones-ficha">
        <button type="button" class="btn borde" disabled={ocupado} onclick={() => void imprimir()}><Icono nombre="imprimir" />Imprimir etiqueta</button>
        {#if ficha.faltanteDesde === null}
          <button type="button" class="btn borde" disabled={ocupado} onclick={() => void faltante(true)}><Icono nombre="falta" />Se acabó</button>
        {:else}
          <button type="button" class="btn borde" disabled={ocupado} onclick={() => void faltante(false)}><Icono nombre="tilde" />Ya hay</button>
        {/if}
      </div>
    {/if}
    {#if cotizaciones}
      <h2 class="rotulo">Costo en las listas</h2>
      {#if cotizaciones.length === 0}
        <p class="nota">No hay listas de este producto</p>
      {:else}
        <ListaCostos {cotizaciones} />
      {/if}
    {/if}
    <div class="panel datos">
      {#if ficha.faltanteDesde !== null}
        <div class="dato">
          <span>Faltante</span><b class="estado aten"><Icono nombre="falta" />Anotado {cuandoVisible(new Date(ficha.faltanteDesde)).replace('Hoy', 'hoy')}</b>
        </div>
      {/if}
      {#if ficha.stock !== null}<div class="dato"><span>Stock</span><b>{ficha.stock}</b></div>{/if}
      {#if ficha.etiqueta}
        <div class="dato">
          <span>Etiqueta</span>
          {#if ficha.etiqueta.pendiente}
            <b class="estado aten"><Icono nombre="alerta" />Sin imprimir</b>
          {:else}
            <b class="estado listo"><Icono nombre="ok" />Impresa {cuando(ficha.etiqueta.impresaEn)}</b>
          {/if}
        </div>
      {/if}
      {#if ficha.oferta !== null}<div class="dato"><span>Oferta</span><b>{ficha.oferta}</b></div>{/if}
      {#if ficha.anterior !== null}<div class="dato"><span>Último precio</span><b>{ficha.anterior}</b></div>{/if}
      {#if ficha.proveedor !== null}<div class="dato"><span>Proveedor</span><b>{ficha.proveedor}</b></div>{/if}
      {#if ficha.vendido7 !== null}<div class="dato"><span>Vendido en 7 días</span><b>{ficha.vendido7}</b></div>{/if}
    </div>
  {:else if error}
    <p class="fallo" role="alert"><Icono nombre="error" />{error}</p>
    <button type="button" class="btn borde ancho" onclick={() => void cargar()}>Probar de nuevo</button>
  {:else}
    <Esqueleto />
  {/if}
</main>
{#if cambiando && ficha}
  <CambiarPrecio {ficha} {productos} {avisar} {cerrar} cambio={() => void cargar()} />
{/if}
