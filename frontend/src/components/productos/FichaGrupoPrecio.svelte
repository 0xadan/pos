<script lang="ts">
  // Ficha de un grupo de precio en el panel de la derecha de Productos (lienzo 00f4, ProdGrupoPanel; RF-93, ADR 0081): arriba el
  // precio y el nombre del grupo, el cálculo y «Productos del grupo» (todo en una columna, sin plegables). Antes (bocetos 11 y 12): a la izquierda el nombre y el precio (con el cálculo
  // costo → impuestos → otros → margen siempre a la vista, sin plegables) y el aviso de que cambiarlos cambia todos los
  // productos; a la derecha «Productos del grupo» con «Sacar» en cada uno y «+ Sumar producto». Grupo vacío (12) y grupo
  // nuevo: el precio y el costo se completan solos con los del primer producto que se suma. Cambiar el precio o el costo
  // pide confirmar (ModalConfirmarGrupo, CP-77); sumar un producto con otro precio avisa (ModalPrecioDistinto, CP-79).
  import { crearVigia } from '../../lib/vigiaCambios'
  import { anotarSinGuardar } from '../../stores/sinGuardar.svelte'
  import { onDestroy, onMount } from 'svelte'
  import { centavosAEntrada, formatearPantalla } from '../../lib/dinero'
  import { PENDIENTE } from '../../lib/pendientesProductos'
  import { crearClienteGestionPaneles, type CostoNuevoGrupo } from '../../lib/gestionPanelesApi'
  import { CAMPOS_VACIOS, centavosDeCampo, type CamposProducto } from '../../lib/formProducto'
  import { textoCantidad } from '../../lib/grupoPrecio'
  import { esConfirmarGrupo, esPrecioDistinto, mensajeGrupo, type ClienteGruposPrecio, type GrupoConProductos } from '../../lib/gruposPrecioApi'
  import type { ClienteProductos, Producto } from '../../lib/productosApi'
  import { formatearStockUnidades } from '../../lib/stock'
  import AvisoGestion from '../gestion/AvisoGestion.svelte'
  import MenuMas from '../gestion/MenuMas.svelte'
  import PanelFicha from '../gestion/PanelFicha.svelte'
  import { hrefGestion } from '../../lib/gestion'
  import { pedirEtiquetasDeProductos } from '../../stores/eleccionEtiquetas.svelte'
  import CampoGestion from '../gestion/CampoGestion.svelte'
  import MarcoModal from '../marco/MarcoModal.svelte'
  import { teclaModal } from '../configuracion/foco'
  import BloquePrecioProducto from './BloquePrecioProducto.svelte'
  import IconoAviso from './IconoAviso.svelte'
  import IconoGrupo from './IconoGrupo.svelte'
  import ModalConfirmarGrupo from './ModalConfirmarGrupo.svelte'
  import ModalPrecioDistinto from './ModalPrecioDistinto.svelte'

  interface Props {
    /** null = grupo nuevo, todavía sin guardar (#/productos/grupos/nuevo). */
    grupoId: number | null
    gruposApi: ClienteGruposPrecio
    productosApi: ClienteProductos
    alVolver: () => void
    /** Tras crear el grupo: abre su ficha. */
    alCrear: (id: number) => void
    /** Algo cambió (guardar, sumar, sacar): la lista de la izquierda se vuelve a leer. */
    alGuardado?: () => void
    /** Se llegó acá recién creado el grupo: se ve «Grupo creado.» (la ficha se arma de nuevo al cambiar la ruta). */
    recienCreado?: boolean
  }
  let { grupoId, gruposApi, productosApi, alVolver, alCrear, alGuardado, recienCreado = false }: Props = $props()

  let grupo = $state<GrupoConProductos | null>(null)
  let nombre = $state('')
  let campos = $state<CamposProducto>({ ...CAMPOS_VACIOS })
  /** Sube con cada carga: el bloque de precio se arma de nuevo con lo que dice el servidor. */
  let version = $state(0)
  let bloque = $state<ReturnType<typeof BloquePrecioProducto>>()
  let cargado = $state(false)
  let error = $state<string | null>(null)
  /** No se pudo leer el grupo (no existe o no hay red): se ve el error con «Volver a la lista» y sin Guardar. */
  let errorCarga = $state<string | null>(null)
  // svelte-ignore state_referenced_locally
  let ok = $state<string | null>(recienCreado ? 'Grupo creado.' : null)
  const vigia = crearVigia()
  let trabajando = $state(false)
  /** Buscador de «Productos del grupo» (lienzo 00f4): escribe o escanea y ofrece «+ Sumar» en cada producto que aparece. */
  let buscar = $state('')
  let resultados = $state<Producto[]>([])
  let buscando = $state(false)
  let campoBuscar = $state<HTMLInputElement>()
  let pedidoBusqueda = 0
  let esperaBusqueda: ReturnType<typeof setTimeout> | undefined
  let errorSumar = $state<string | null>(null)
  /** «Parecidos» del grupo vacío: productos sueltos con un nombre que empieza como el del grupo. */
  let parecidos = $state<Producto[]>([])

  /** RN-15: el buscador de la ficha tiene campo de código; una lectura del lector lo llena y busca. Devuelve si la tomó. */
  export function recibirLectura(c: string): boolean {
    if (grupoId === null || trabajando) return false
    buscar = c
    clearTimeout(esperaBusqueda)
    void buscarProductos()
    campoBuscar?.focus()
    return true
  }

  async function buscarProductos(): Promise<void> {
    const t = buscar.trim()
    if (t === '') {
      resultados = []
      buscando = false
      return
    }
    const mio = ++pedidoBusqueda
    buscando = true
    try {
      const l = await productosApi.listar({ buscar: t, tipo: 'NORMAL' })
      if (mio === pedidoBusqueda) {
        resultados = l
        errorSumar = null
      }
    } catch (e) {
      if (mio === pedidoBusqueda) errorSumar = mensajeGrupo(e)
    } finally {
      if (mio === pedidoBusqueda) buscando = false
    }
  }

  function alEscribirBuscar(): void {
    clearTimeout(esperaBusqueda)
    esperaBusqueda = setTimeout(() => void buscarProductos(), 250)
  }

  async function cargarParecidos(): Promise<void> {
    parecidos = []
    if (grupo === null || cantidad > 0) return
    const t = grupo.nombre.trim().split(/\s+/).slice(0, 2).join(' ')
    if (t === '') return
    try {
      const l = await productosApi.listar({ buscar: t, tipo: 'NORMAL' })
      parecidos = l.filter((p) => p.tipo === 'NORMAL' && p.activo && p.grupoPrecio == null).slice(0, 4)
    } catch {
      // Los parecidos son una ayuda: sin ellos queda el buscador.
    }
  }

  /** Producto elegido con otro precio o costo que el grupo, esperando el «Sumar al grupo» (CP-79). */
  let distinto = $state<Producto | null>(null)
  /** Cambio de precio o costo esperando el «Cambiar los N precios» (CP-77). */
  let pendiente = $state<{ precio: number | null; costo: number | null } | null>(null)
  let borrando = $state(false)
  let dialogoBorrar = $state<HTMLDivElement>()

  const nuevo = $derived(grupoId === null)
  const cantidad = $derived(grupo?.cantidadProductos ?? 0)
  const vacio = $derived(cantidad === 0)
  const productos = $derived(grupo?.productos ?? [])

  /** Arma los campos del bloque de precio con lo que dice el servidor (el costo del grupo es el final). */
  function cargarCampos(g: GrupoConProductos, conNombre = true): void {
    if (conNombre) nombre = g.nombre
    campos = {
      ...CAMPOS_VACIOS,
      precio: g.precioVentaCentavos === null ? '' : centavosAEntrada(g.precioVentaCentavos),
      costo: g.costoCentavos === null ? '' : centavosAEntrada(g.costoCentavos),
    }
    version++
  }

  async function cargar(): Promise<void> {
    if (grupoId === null) {
      cargado = true
      return
    }
    try {
      const g = await gruposApi.ver(grupoId)
      grupo = g
      cargarCampos(g)
      cargado = true
    } catch (e) {
      if (cargado) error = mensajeGrupo(e)
      else errorCarga = mensajeGrupo(e)
    }
  }

  /**
   * Tras sacar o sumar un producto se vuelve a leer el grupo pero solo cambian los integrantes: lo que se escribió
   * (nombre, precio, costo) sin guardar se queda. Solo si el grupo pasó de vacío a con productos (o al revés) se
   * toman el precio y el costo del servidor, porque el grupo vacío todavía no mostraba el cálculo.
   */
  async function refrescarIntegrantes(): Promise<void> {
    if (grupoId === null) return
    const eraVacio = vacio
    const g = await gruposApi.ver(grupoId)
    grupo = g
    if (eraVacio !== (g.cantidadProductos === 0)) cargarCampos(g, false)
  }

  async function guardar(ev?: SubmitEvent): Promise<void> {
    ev?.preventDefault()
    if (trabajando) return
    error = ok = null
    const n = nombre.trim()
    if (n === '') {
      error = 'Escribí el nombre del grupo (hasta 60 letras).'
      return
    }
    if (grupoId === null) {
      trabajando = true
      try {
        const creado = await gruposApi.crear(n)
        vigia.limpiar()
        alGuardado?.()
        alCrear(creado.id)
      } catch (e) {
        error = mensajeGrupo(e)
      } finally {
        trabajando = false
      }
      return
    }
    if (grupo === null) return
    let precio: number | null = null
    let costo: number | null = null
    if (!vacio) {
      trabajando = true
      const c = (await bloque?.costoAGuardar()) ?? { ok: true as const, costo: campos.costo }
      trabajando = false
      if (!c.ok) {
        error = c.error
        return
      }
      const p = centavosDeCampo(campos.precio)
      const k = centavosDeCampo(c.costo)
      if (p === null) {
        error = 'El precio no es válido.'
        return
      }
      if (c.costo.trim() !== '' && k === null) {
        error = 'El costo no es válido.'
        return
      }
      if (p !== grupo.precioVentaCentavos) precio = p
      if (k !== null && k !== grupo.costoCentavos) costo = k
    }
    if (precio !== null || costo !== null) {
      pendiente = { precio, costo }
      return
    }
    await enviar(n, null, null, false)
  }

  async function enviar(n: string, precio: number | null, costo: number | null, confirmar: boolean): Promise<void> {
    if (grupoId === null || trabajando) return
    trabajando = true
    pendiente = null
    try {
      await gruposApi.modificar(grupoId, { nombre: n, precioVentaCentavos: precio, costoCentavos: costo, confirmarGrupo: confirmar })
      ok = 'Cambios guardados.'
      vigia.limpiar()
      await cargar()
      alGuardado?.()
    } catch (e) {
      if (!confirmar && esConfirmarGrupo(e)) pendiente = { precio, costo }
      else error = mensajeGrupo(e)
    } finally {
      trabajando = false
    }
  }

  async function sacar(productoId: number): Promise<void> {
    if (grupoId === null || trabajando) return
    trabajando = true
    error = ok = null
    try {
      await gruposApi.sacar(grupoId, productoId)
      await refrescarIntegrantes()
      alGuardado?.()
    } catch (e) {
      error = mensajeGrupo(e)
    } finally {
      trabajando = false
    }
  }

  async function sumar(p: Producto, confirmar: boolean): Promise<void> {
    if (grupoId === null || trabajando) return
    trabajando = true
    errorSumar = null
    try {
      await gruposApi.sumar(grupoId, p.id, confirmar)
      distinto = null
      buscar = ''
      resultados = []
      await refrescarIntegrantes()
      void cargarParecidos()
      alGuardado?.()
    } catch (e) {
      if (!confirmar && esPrecioDistinto(e)) distinto = p
      else errorSumar = mensajeGrupo(e)
    } finally {
      trabajando = false
    }
  }

  async function borrar(): Promise<void> {
    if (grupoId === null || trabajando) return
    trabajando = true
    try {
      await gruposApi.borrar(grupoId)
      alGuardado?.()
      alVolver()
    } catch (e) {
      borrando = false
      error = mensajeGrupo(e)
    } finally {
      trabajando = false
    }
  }

  /** «El costo subió…» (lienzo 00f4): lo da `gruposConCostoNuevo`, que el backend todavía no tiene; sin él no se ve el renglón. */
  let costoNuevo = $state<CostoNuevoGrupo | null>(null)
  async function cargarCostoNuevo(): Promise<void> {
    if (grupoId === null || !PENDIENTE.costoNuevo) return
    try {
      costoNuevo = (await crearClienteGestionPaneles().gruposConCostoNuevo())[grupoId] ?? null
    } catch {
      costoNuevo = null
    }
  }
  function usarPrecioSugerido(): void {
    if (costoNuevo === null) return
    campos = { ...campos, precio: centavosAEntrada(costoNuevo.precioSugeridoCentavos) }
    version++
  }

  onMount(() => anotarSinGuardar(() => vigia.sucio))

  onMount(() => {
    void cargar().then(() => cargarParecidos())
    void cargarCostoNuevo()
  })
  onDestroy(() => clearTimeout(esperaBusqueda))
  $effect(() => {
    dialogoBorrar?.focus()
  })
</script>

{#if errorCarga !== null}
  <AvisoGestion tono="error" texto={errorCarga} testid="grupo-error-carga">
    {#snippet accion()}
      <button type="button" class="boton-fila border-current bg-superficie font-bold text-current" onclick={alVolver}>Volver a la lista</button>
    {/snippet}
  </AvisoGestion>
{:else}
<PanelFicha etiqueta="Ficha del grupo" titulo={nuevo ? 'Nuevo grupo' : (grupo?.nombre ?? 'Grupo de precio')} idTitulo="titulo-grupo" sub={nuevo ? 'Grupo de precio nuevo · sin productos' : `Grupo de precio · ${textoCantidad(cantidad)}`} testid="ficha-grupo-panel">
  {#snippet icono()}
    <span class="flex size-[3.5em] flex-none items-center justify-center rounded-[0.75em] {nuevo ? 'border-2 border-dashed border-borde-fuerte bg-suave text-tinta-3' : 'bg-superficie-2 text-tinta-2'}"><IconoGrupo clase="size-[1.625em]" /></span>
  {/snippet}
  {#snippet acciones()}
    {#if !nuevo && (vacio || productos.length > 0)}
      <MenuMas
        soloIcono
        texto="Opciones del grupo"
        testid="ficha-mas"
        items={[
          ...(productos.length > 0 ? [{ id: 'etiquetas', texto: 'Imprimir etiquetas', onElegir: () => pedirEtiquetasDeProductos(productos.map((p) => p.id)) }] : []),
          ...(vacio ? [{ id: 'borrar', texto: 'Borrar grupo', peligro: true, testid: 'grupo-borrar', onElegir: () => (borrando = true) }] : []),
        ]}
      />
    {/if}
    <button type="submit" form="form-grupo" class="boton-gestion-primario !h-[2.75em] !px-[1.25em] !text-[1em]" disabled={trabajando}>{trabajando ? 'Guardando…' : nuevo ? 'Crear grupo' : 'Guardar'}</button>
  {/snippet}

  {#if cargado}
    <div class="flex min-h-0 flex-1 flex-col gap-[0.625em] overflow-y-auto px-[1.125em] pt-[0.75em] pb-[0.875em]">
      {#if error}<AvisoGestion tono="error" texto={error} onCerrar={() => (error = null)} />{/if}
      {#if ok}<AvisoGestion tono="exito" texto={ok} onCerrar={() => (ok = null)} />{/if}

      <form id="form-grupo" class="flex flex-col gap-[0.625em]" aria-labelledby="titulo-grupo" use:vigia.vigilar onsubmit={(ev) => void guardar(ev)}>
        {#snippet campoNombre()}
          <CampoGestion etiqueta="Nombre del grupo" para="grupo-nombre">
            <input id="grupo-nombre" bind:value={nombre} class="campo-gestion !h-[3.5em] !rounded-[0.75em]" type="text" autocomplete="off" maxlength="60" />
          </CampoGestion>
        {/snippet}
        {#if vacio}
          <!-- Sin productos el precio y el costo no se tocan; el grupo toma los del primero que se suma. -->
          <div class="grid grid-cols-[12.5em_minmax(0,1fr)] items-end gap-[0.75em]" data-testid="bloque-precio-vacio">
            <div class="flex flex-col">
              <span class="etiqueta-campo !mb-[0.25em]">Precio de venta</span>
              <div class="flex h-[3.5em] items-center rounded-[0.75em] border border-superficie-2 bg-suave px-[0.875em] text-[0.9375em] leading-[1.2667] text-tinta-2">Lo toma del primero que sumes</div>
            </div>
            {@render campoNombre()}
          </div>
        {:else}
          {#key version}
            <BloquePrecioProducto bind:this={bloque} bind:campos categorias={[]} {productosApi} verCosto existente panel grupo={campoNombre} />
          {/key}
          {#if PENDIENTE.costoNuevo && costoNuevo !== null}
            <div role="status" class="flex items-center gap-[0.75em] rounded-[0.75em] border border-aviso-borde-suave bg-aviso-fondo py-[0.625em] pr-[0.625em] pl-[0.875em] text-aviso-texto-2" data-testid="aviso-costo-nuevo">
              <span class="num min-w-0 flex-1 text-[0.9375em] leading-[1.3333]"><b>El costo subió de {formatearPantalla(costoNuevo.costoAnteriorCentavos)} a {formatearPantalla(costoNuevo.costoNuevoCentavos)}</b> con la compra del {new Date(costoNuevo.fechaCompra).toLocaleDateString('es-AR', { day: '2-digit', month: '2-digit', timeZone: 'America/Argentina/Buenos_Aires' })}. Con tu margen, el precio sería {formatearPantalla(costoNuevo.precioSugeridoCentavos)}.</span>
              <button type="button" class="boton-gestion-primario !h-[2.75em] !text-[0.9375em]" onclick={usarPrecioSugerido}>Usar {formatearPantalla(costoNuevo.precioSugeridoCentavos)}</button>
            </div>
          {/if}
          <div class="flex items-center gap-[0.625em] rounded-[0.625em] border border-aviso-borde bg-aviso-fondo px-[0.75em] py-[0.5em] text-[0.9375em] leading-[1.3333] text-aviso-texto" role="status" data-testid="aviso-grupo">
            <IconoAviso clase="size-[1.25em] flex-none" />
            <p class="m-0">Cambiar el precio o el costo cambia los <b>{textoCantidad(cantidad)}</b> y manda sus etiquetas a imprimir.</p>
          </div>
        {/if}
      </form>

      <div aria-hidden="true" class="h-px flex-none bg-superficie-2"></div>
      <div class="flex items-baseline gap-[0.5em]" data-testid="productos-del-grupo">
        <h3 id="titulo-productos-grupo" class="m-0 text-[0.8125em] leading-[1.3846] font-bold tracking-[0.06em] text-tinta-2 uppercase">Productos del grupo</h3>
        {#if !vacio}<span class="num text-[0.8125em] text-tinta-2">· {cantidad}</span>{/if}
      </div>
      <!-- Lienzo 00f4: el buscador va dentro de la ficha (escanear o buscar un producto para sumarlo), sin ventana. -->
      <label class="buscador-gestion flex h-[2.75em] flex-none items-center gap-[0.625em] rounded-[0.75em] border border-borde-fuerte bg-superficie px-[0.75em] {nuevo ? 'opacity-60' : ''}">
        <svg class="size-[1.25em] flex-none text-marca" aria-hidden="true" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M4 7V5a1 1 0 0 1 1-1h2M17 4h2a1 1 0 0 1 1 1v2M20 17v2a1 1 0 0 1-1 1h-2M7 20H5a1 1 0 0 1-1-1v-2M8 8v8M11 8v8M14 8v8M17 8v8" /></svg>
        <input
          bind:this={campoBuscar}
          bind:value={buscar}
          oninput={alEscribirBuscar}
          aria-label="Sumar un producto al grupo"
          data-testid="buscar-producto-sumar"
          class="sin-aro num min-w-0 flex-1 border-0 bg-transparent p-0 text-[1em] outline-none"
          type="text"
          autocomplete="off"
          spellcheck="false"
          disabled={nuevo}
          placeholder="Escaneá o buscá un producto para sumarlo"
        />
      </label>
      {#if errorSumar}<AvisoGestion tono="error" texto={errorSumar} testid="sumar-error" onCerrar={() => (errorSumar = null)} />{/if}
      {#snippet filaSumar(p: Producto)}
        {@const enOtro = p.grupoPrecio ?? null}
        <li class="flex min-h-[2.75em] items-center gap-[0.75em] border-b border-superficie-2 px-[0.75em] py-[0.25em] leading-[normal] last:border-b-0" data-testid="producto-opcion">
          <span class="min-w-0 flex-1">
            <span class="block truncate font-bold">{p.nombre}</span>
            {#if enOtro !== null}<span class="block truncate text-[0.8125em] text-aviso-texto">Ya está en el grupo «{enOtro.nombre}»</span>{/if}
          </span>
          <span class="num flex-none text-[0.875em] font-bold">{p.precioVentaCentavos === null ? '—' : formatearPantalla(p.precioVentaCentavos)}</span>
          <button type="button" class="boton-fila" disabled={trabajando || enOtro !== null} onclick={() => void sumar(p, false)}>+ Sumar</button>
        </li>
      {/snippet}
      {#if buscar.trim() !== ''}
        <ul class="m-0 max-h-[14em] flex-none list-none overflow-y-auto rounded-[0.75em] border border-borde p-0" data-testid="lista-productos-sumar">
          {#each resultados.filter((p) => p.tipo === 'NORMAL' && p.activo && !productos.some((x) => x.id === p.id)) as p (p.id)}
            {@render filaSumar(p)}
          {:else}
            <li class="px-[0.75em] py-[0.75em] text-tinta-2">{buscando ? 'Buscando…' : 'No hay productos con eso.'}</li>
          {/each}
        </ul>
      {:else if vacio}
        {#if nuevo}
          <p class="m-0 text-[0.9375em] text-tinta-2" data-testid="grupo-vacio">Guardá el grupo con su nombre y después sumá productos.</p>
        {:else}
          <p class="m-0 text-[0.9375em] leading-[1.3333] text-tinta-2" data-testid="grupo-vacio">{parecidos.length > 0 ? 'Escaneá el primero o tocá uno parecido:' : 'Escaneá el primero: el grupo toma su precio y su costo.'}</p>
          {#if parecidos.length > 0}
            <ul class="m-0 flex-none list-none overflow-hidden rounded-[0.75em] border border-borde p-0" data-testid="parecidos-grupo">
              {#each parecidos as p (p.id)}{@render filaSumar(p)}{/each}
            </ul>
          {/if}
        {/if}
      {:else}
        <ul class="m-0 flex-none list-none overflow-hidden rounded-[0.75em] border border-borde p-0" data-testid="lista-productos-grupo">
          {#each productos as p (p.id)}
            <li class="flex min-h-[2.75em] items-center gap-[0.75em] border-b border-superficie-2 px-[0.75em] py-[0.25em] leading-[normal] last:border-b-0" data-testid="producto-del-grupo">
              <a class="min-w-0 flex-1 truncate font-bold text-tinta no-underline hover:underline" href={hrefGestion('productos', p.id)} title="Abrir su ficha en Productos">{p.nombre}</a>
              {#if p.stockMilesimas !== null}<span class="num text-[0.875em] text-tinta-3">Stock {formatearStockUnidades(p.stockMilesimas).replace(' unidades', '').replace(' unidad', '')}</span>{/if}
              <button type="button" class="boton-fila !h-[2.75em]" title="Al sacarlo, se queda con el último precio y costo" data-testid="grupo-sacar-producto" disabled={trabajando} onclick={() => void sacar(p.id)}>Sacar</button>
            </li>
          {/each}
        </ul>
        <p class="m-0 text-[0.875em] text-tinta-2">Al sacar un producto del grupo, se queda con el último precio y costo.</p>
      {/if}
    </div>
  {/if}
</PanelFicha>
{/if}

{#if distinto !== null && grupo !== null}
  <ModalPrecioDistinto
    nombreGrupo={grupo.nombre}
    productoPrecioCentavos={distinto.precioVentaCentavos}
    productoCostoCentavos={distinto.costoCentavos}
    grupoPrecioCentavos={grupo.precioVentaCentavos}
    grupoCostoCentavos={grupo.costoCentavos}
    alConfirmar={() => distinto !== null && void sumar(distinto, true)}
    alCancelar={() => ((distinto = null), (errorSumar = null))}
    ocupado={trabajando}
    error={errorSumar}
  />
{/if}
{#if pendiente !== null && grupo !== null}
  {@const cambio = pendiente}
  <ModalConfirmarGrupo
    nombreGrupo={grupo.nombre}
    nuevoPrecioCentavos={cambio.precio}
    nuevoCostoCentavos={cambio.costo}
    filas={productos.map((p) => ({ id: p.id, nombre: p.nombre, codigo: p.codigoPrincipal, antesCentavos: p.precioVentaCentavos, antesCostoCentavos: p.costoCentavos }))}
    alConfirmar={() => void enviar(nombre.trim(), cambio.precio, cambio.costo, true)}
    alCancelar={() => (pendiente = null)}
    ocupado={trabajando}
  />
{/if}
{#if borrando}
  <MarcoModal
    titulo="Borrar grupo"
    onCerrar={() => (borrando = false)}
    ariaCerrar="Cerrar"
    tamano="max-w-[36em]"
    testid="modal-borrar-grupo"
    bind:dialogo={dialogoBorrar}
    onkeydown={(ev) => teclaModal(ev, dialogoBorrar, () => (borrando = false), trabajando)}
  >
    <p class="m-0 text-[1.125em] font-bold">¿Borrar el grupo «{grupo?.nombre}»?</p>
    <p class="nota-modal">Está vacío: no se pierde ningún producto.</p>
    {#snippet pie()}
      <button type="button" class="boton-secundario" onclick={() => (borrando = false)}>Cancelar</button>
      <button type="button" class="boton-peligro" disabled={trabajando} onclick={() => void borrar()}>Borrar grupo</button>
    {/snippet}
  </MarcoModal>
{/if}
