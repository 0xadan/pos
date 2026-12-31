<script lang="ts">
  // Láminas 04 y 04d «Ficha»: todo a la vista. El Cajero no ve costo ni ganancia (el backend no se los manda).
  import { onMount, untrack } from 'svelte'
  import { ErrorApi } from '../../lib/api'
  import type { NivelFaltante } from '../../lib/faltantesApi'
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
  import type { FotosCelular } from '../lib/fotoRapida'
  import FotoRapida from '../componentes/FotoRapida.svelte'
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
    fotos = undefined,
    anotaciones,
  }: {
    /** Sin nadie adentro no hay: la foto no está en la copia. */
    fotos?: FotosCelular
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
  /** La foto, cuando llega: la ficha no la espera. */
  let foto = $state.raw<{ url: string; vista: string } | null>(null)
  /** Lo que muestra la hoja, tomado al abrirla: si se corta la conexión, la ficha cambia y la hoja no. */
  let quitandoFondo = $state.raw<{ producto: { id: number; nombre: string }; vista: string; fotos: FotosCelular } | null>(null)
  const urlFoto = $derived(ficha?.foto ?? null)
  $effect(() => {
    const url = urlFoto
    if (url === null || !fotos) return void (foto = null)
    void fotos.ver(url).then((vista) => {
      if (url === urlFoto) foto = vista === null ? null : { url, vista }
    })
  })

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
  async function anotarSinRed(tipo: TipoDeProducto, nivel?: NivelFaltante): Promise<void> {
    if (!ficha || (tipo === 'FALTANTE' ? anotaciones.nivelAnotado(producto) === nivel : anotaciones.tiene(tipo, producto))) return
    ocupado = true
    try {
      const deshacer = await anotarProducto(anotaciones, tipo, ficha, nivel)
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

  /** null: ya hay. «Deshacer» vuelve a como estaba. */
  async function faltante(nivel: NivelFaltante | null, conDeshacer = true): Promise<void> {
    const antes = ficha?.faltante?.nivel ?? null
    ocupado = true
    try {
      if (nivel === null) await catalogo.quitarFaltante(producto)
      else await catalogo.anotarFaltante(producto, nivel)
      await cargar()
      if (conDeshacer) avisar(nivel === null ? 'Quitado de Faltantes' : nivel === 'POCO' ? 'Anotado: queda poco' : 'Anotado en Faltantes', () => void faltante(antes, false))
    } catch (e) {
      if (seCorto(e) && nivel !== null) return await anotarSinRed('FALTANTE', nivel)
      avisar(textoFallo(e))
    } finally {
      ocupado = false
    }
  }
</script>

{#snippet niveles(puesto: NivelFaltante | null, anotar: (n: NivelFaltante) => void)}
  {#each [['POCO', 'alerta', 'Queda poco'], ['ACABADO', 'falta', 'Se acabó']] as const as [nivel, icono, texto] (nivel)}
    <button type="button" class="btn borde" disabled={ocupado || puesto === nivel} onclick={() => anotar(nivel)}><Icono nombre={puesto === nivel ? 'tilde' : icono} />{texto}</button>
  {/each}
{/snippet}

<Barra titulo="Producto" atras={() => history.back()} />
<Franja estado={franja} />
<main class="cuerpo">
  {#if ficha}
    <div class="cab-prod" class:al-lado={foto !== null}>
      {#if foto}<img class="foto-ficha" src={foto.vista} alt="Foto de {ficha.nombre}" />{/if}
      <div>
        <b>{ficha.nombre}</b><small>{[ficha.codigo, ficha.rubro].filter(Boolean).join(' · ')}</small>
        {#if foto && fotos && rol === 'DUENO' && !ficha.deCopia && !fotos.porSubir(ficha.id)}<button
            type="button"
            class="btn texto"
            onclick={() => (quitandoFondo = { producto: { id: ficha!.id, nombre: ficha!.nombre }, vista: foto!.vista, fotos: fotos! })}>Quitar fondo</button>{/if}
      </div>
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
        {@const pedida = anotaciones.tiene('ETIQUETA', id)}
        <div class="opciones acciones-ficha">
          <button type="button" class="btn borde solo" disabled={ocupado || pedida} onclick={() => void anotarSinRed('ETIQUETA')}><Icono nombre={pedida ? 'tilde' : 'etiqueta'} />Pedir etiqueta</button>
          {@render niveles(anotaciones.nivelAnotado(id), (n) => void anotarSinRed('FALTANTE', n))}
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
        <button type="button" class="btn borde" class:solo={ficha.faltante === null} disabled={ocupado} onclick={() => void imprimir()}><Icono nombre="imprimir" />Imprimir etiqueta</button>
        {#if ficha.faltante !== null}
          <button type="button" class="btn borde" disabled={ocupado} onclick={() => void faltante(null)}><Icono nombre="tilde" />Ya hay</button>
        {/if}
        {#if !ficha.sinPrecioFijo}{@render niveles(ficha.faltante?.nivel ?? null, (n) => void faltante(n))}{/if}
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
      {#if ficha.faltante !== null}
        {@const poco = ficha.faltante.nivel === 'POCO'}
        <div class="dato">
          <span>Faltante</span><b class="estado aten"><Icono nombre={poco ? 'alerta' : 'falta'} />{poco ? 'Queda poco' : 'Se acabó'} · {cuandoVisible(new Date(ficha.faltante.desde)).replace('Hoy', 'hoy')}</b>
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
{#if quitandoFondo}
  <FotoRapida
    producto={quitandoFondo.producto}
    vista={quitandoFondo.vista}
    fotos={quitandoFondo.fotos}
    cerrar={() => {
      quitandoFondo = null
      void cargar()
    }}
  />
{/if}
{#if cambiando && ficha}
  <CambiarPrecio {ficha} {productos} {avisar} {cerrar} cambio={() => void cargar()} />
{/if}
