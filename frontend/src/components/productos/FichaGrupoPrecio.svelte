<script lang="ts">
  // Ficha de un grupo de precio (P-Grupos; RF-93, ADR 0081): nombre, precio, costo e impuestos, el cálculo, el aviso de
  // costo nuevo y «Productos del grupo» con «Sacar» y el buscador (acepta el lector). Cambiar precio o costo pide
  // confirmar (CP-77); sumar un producto con otro precio avisa (CP-79). Borrar solo si no tiene productos. El precio y el
  // costo los guarda el backend; lo que se ve antes es una vista previa.
  import { onDestroy, onMount, untrack } from 'svelte'
  import { crearClienteCostoImpuestos, etiquetaIva, etiquetaOtros } from '../../lib/costoImpuestos'
  import { centavosAEntrada, formatearPantalla } from '../../lib/dinero'
  import { centavosDeCampo, importeVisible } from '../../lib/formProducto'
  import { esConfirmarGrupo, esPrecioDistinto, mensajeGrupo, type ClienteGruposPrecio, type CostoNuevoGrupo, type DesgloseCosto, type GrupoConProductos } from '../../lib/gruposPrecioApi'
  import { pbDeElegidos, rotuloImpuesto } from '../../lib/impuestosCompra'
  import { gananciaCentavos, margenImplicitoPb, gananciaVisible } from '../../lib/precioProducto'
  import type { ClienteProductos, Producto } from '../../lib/productosApi'
  import { formatearStockUnidades } from '../../lib/stock'
  import { hrefGestion } from '../../lib/gestion'
  import { precargarOferta } from '../../stores/ofertaPrecargada'
  import { irA } from '../../stores/ruta.svelte'
  import { pedirEtiquetasDeProductos } from '../../stores/eleccionEtiquetas.svelte'
  import { impuestosCompra } from '../../stores/impuestosCompra.svelte'
  import { api } from '../../stores/sesion.svelte'
  import { anotarSinGuardar } from '../../stores/sinGuardar.svelte'
  import Aviso from '../base/Aviso.svelte'
  import Guardado from './Guardado.svelte'
  import Boton from '../base/Boton.svelte'
  import Buscador from '../base/Buscador.svelte'
  import Campo from '../base/Campo.svelte'
  import ListaElegir from '../base/ListaElegir.svelte'
  import Ventana from '../base/Ventana.svelte'
  import ModalConfirmarGrupo from './ModalConfirmarGrupo.svelte'
  import ModalPrecioDistinto from './ModalPrecioDistinto.svelte'

  interface Props {
    grupoId: number
    gruposApi: ClienteGruposPrecio
    productosApi: ClienteProductos
    alVolver: () => void
    /** Algo cambió (guardar, sumar, sacar): la lista de la izquierda se vuelve a leer. */
    alGuardado?: () => void
    /** Se llegó acá recién creado el grupo: se ve «Grupo creado.». */
    recienCreado?: boolean
  }
  let { grupoId, gruposApi, productosApi, alVolver, alGuardado, recienCreado = false }: Props = $props()

  const costoApi = crearClienteCostoImpuestos(api)
  void impuestosCompra.cargar()

  let grupo = $state<GrupoConProductos | null>(null)
  let nombre = $state('')
  let precio = $state('')
  let costo = $state('')
  /** Impuesto que falta sumarle al costo escrito; 0 = ya está incluido, -1 = los que tiene guardados. */
  let impuestoId = $state(0)
  let costoFinalApi = $state<number | null>(null)
  let error = $state<string | null>(null)
  let errorCarga = $state<string | null>(null)
  // svelte-ignore state_referenced_locally
  let ok = $state<string | null>(recienCreado ? 'Grupo creado.' : null)
  let trabajando = $state(false)
  let recienGuardado = $state(false)
  let buscar = $state('')
  let resultados = $state<Producto[]>([])
  let buscando = $state(false)
  let campoBuscar = $state<HTMLInputElement>()
  let pedidoBusqueda = 0
  let pedidoCosto = 0
  let esperaBusqueda: ReturnType<typeof setTimeout> | undefined
  let errorSumar = $state<string | null>(null)
  /** «Parecidos» del grupo vacío: productos sueltos cuyo nombre empieza como el del grupo. */
  let parecidos = $state<Producto[]>([])
  /** Producto elegido con otro precio o costo que el grupo (CP-79). */
  let distinto = $state<Producto | null>(null)
  /** Cambio de precio o costo esperando la confirmación (CP-77). */
  let pendiente = $state<{ precio: number | null; costo: number | null; desglose?: DesgloseCosto | null } | null>(null)
  let borrando = $state(false)
  let costoNuevo = $state<CostoNuevoGrupo | null>(null)

  const cantidad = $derived(grupo?.cantidadProductos ?? 0)
  const vacio = $derived(cantidad === 0)
  const productos = $derived(grupo?.productos ?? [])
  const importeEntrada = (c: number | null): string => (c === null ? '' : importeVisible(centavosAEntrada(c)))
  const guardado = $derived(grupo?.desglose ?? null)
  const impuestoGuardado = $derived(guardado === null ? 0 : -1)
  /** Lo que va en el campo «Costo»: el precio sin impuestos, si hay desglose. */
  const costoDelCampo = (g: GrupoConProductos): string => importeEntrada(g.desglose?.netoCentavos ?? g.costoCentavos)
  const sucio = $derived(
    grupo !== null &&
      (nombre.trim() !== grupo.nombre ||
        (!vacio && (precio !== importeEntrada(grupo.precioVentaCentavos) || costo !== costoDelCampo(grupo) || impuestoId !== impuestoGuardado))),
  )
  const nombreGuardado = $derived.by(() => {
    if (guardado === null) return ''
    const elegidos = impuestosCompra.lista.filter((i) => guardado.ids.includes(i.id))
    if (elegidos.length > 0 && elegidos.length === guardado.ids.length) return elegidos.map(rotuloImpuesto).join(' + ')
    return [guardado.ivaPb > 0 ? `IVA ${etiquetaIva(guardado.ivaPb)}` : '', guardado.otrosPb > 0 ? `otros ${etiquetaOtros(guardado.otrosPb)}` : ''].filter(Boolean).join(' + ')
  })
  const opcionesImpuesto = $derived([
    { id: 0, nombre: 'Ya incluidos' },
    ...(nombreGuardado === '' ? [] : [{ id: -1, nombre: `+ ${nombreGuardado}` }]),
    ...impuestosCompra.lista.map((i) => ({ id: i.id, nombre: `+ ${rotuloImpuesto(i)}` })).filter((o) => o.nombre !== `+ ${nombreGuardado}`),
  ])
  const costoFinal = $derived(impuestoId === 0 ? centavosDeCampo(costo) : costoFinalApi)
  const precioCentavos = $derived(centavosDeCampo(precio))
  const ganancia = $derived(gananciaCentavos(costoFinal, precioCentavos))
  const margenPb = $derived(margenImplicitoPb(costoFinal, precioCentavos))
  const textoMargen = $derived(margenPb === null ? '' : ` (${String(Math.round(margenPb / 10) / 10).replace('.', ',')} %)`)

  /** Qué se le suma al costo escrito con la opción elegida. */
  function impuestosElegidos(): Omit<DesgloseCosto, 'netoCentavos'> {
    if (impuestoId === -1 && guardado !== null) return { ids: guardado.ids, ivaPb: guardado.ivaPb, otrosPb: guardado.otrosPb }
    return { ids: [impuestoId], ...pbDeElegidos(impuestosCompra.lista, [impuestoId]) }
  }

  async function costoConImpuestos(): Promise<number | null> {
    const neto = centavosDeCampo(costo)
    if (impuestoId === 0 || neto === null) return neto
    const { ivaPb, otrosPb } = impuestosElegidos()
    const r = await costoApi.calcular([{ netoCentavos: neto, ivaPb, otrosImpuestosPb: otrosPb }])
    return r[0].finalCentavos
  }

  // Vista previa del costo final cuando faltan impuestos.
  $effect(() => {
    void [costo, impuestoId]
    if (impuestoId === 0) return
    const mio = ++pedidoCosto
    untrack(() => {
      costoFinalApi = null
      void costoConImpuestos().then(
        (c) => mio === pedidoCosto && (costoFinalApi = c),
        (e) => mio === pedidoCosto && (error = mensajeGrupo(e)),
      )
    })
  })

  /** RN-15: la lectura del lector llena el buscador de la ficha. */
  export function recibirLectura(c: string): boolean {
    if (trabajando) return false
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

  function alEscribirBuscar(v: string): void {
    buscar = v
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

  /** Pone en los campos lo que dice el servidor (el costo del grupo es el final). */
  function cargarCampos(g: GrupoConProductos, conNombre = true): void {
    if (conNombre) nombre = g.nombre
    precio = importeEntrada(g.precioVentaCentavos)
    costo = costoDelCampo(g)
    impuestoId = g.desglose ? -1 : 0
  }

  async function cargarCostoNuevo(): Promise<void> {
    try {
      costoNuevo = (await gruposApi.costoNuevo())[grupoId] ?? null
    } catch {
      costoNuevo = null
    }
  }

  async function cargar(): Promise<void> {
    try {
      const g = await gruposApi.ver(grupoId)
      grupo = g
      cargarCampos(g)
      void cargarCostoNuevo()
    } catch (e) {
      if (grupo !== null) error = mensajeGrupo(e)
      else errorCarga = mensajeGrupo(e)
    }
  }

  /**
   * Tras sacar o sumar un producto solo cambian los integrantes: lo escrito sin guardar se queda. Solo si el grupo pasó
   * de vacío a con productos (o al revés) se toman el precio y el costo del servidor.
   */
  async function refrescarIntegrantes(): Promise<void> {
    const eraVacio = vacio
    const g = await gruposApi.ver(grupoId)
    grupo = g
    if (eraVacio !== (g.cantidadProductos === 0)) cargarCampos(g, false)
  }

  async function guardar(ev?: SubmitEvent): Promise<void> {
    ev?.preventDefault()
    if (trabajando || grupo === null) return
    error = ok = null
    recienGuardado = false
    const n = nombre.trim()
    if (n === '') {
      error = 'Escribí el nombre del grupo (hasta 60 letras).'
      return
    }
    let p: number | null = null
    let k: number | null = null
    let d: DesgloseCosto | null | undefined
    if (!vacio) {
      const pv = centavosDeCampo(precio)
      if (pv === null) {
        error = 'El precio no es válido.'
        return
      }
      trabajando = true
      let final: number | null
      try {
        final = await costoConImpuestos()
      } catch (e) {
        error = mensajeGrupo(e)
        return
      } finally {
        trabajando = false
      }
      if (costo.trim() !== '' && final === null) {
        error = 'El costo no es válido.'
        return
      }
      if (pv !== grupo.precioVentaCentavos) p = pv
      if (final !== null && final !== grupo.costoCentavos) k = final
      const neto = centavosDeCampo(costo)
      if (impuestoId === 0) d = guardado === null ? undefined : null
      else if (neto !== null && (impuestoId !== impuestoGuardado || costo !== costoDelCampo(grupo))) d = { netoCentavos: neto, ...impuestosElegidos() }
    }
    if (p !== null || k !== null) {
      pendiente = { precio: p, costo: k, desglose: d }
      return
    }
    await enviar(n, null, null, false, true, d)
  }

  async function enviar(n: string, p: number | null, k: number | null, confirmar: boolean, mandarEtiquetas = true, desglose?: DesgloseCosto | null): Promise<void> {
    if (trabajando) return
    trabajando = true
    pendiente = null
    try {
      await gruposApi.modificar(grupoId, { nombre: n, precioVentaCentavos: p, costoCentavos: k, confirmarGrupo: confirmar, mandarEtiquetas, ...(desglose === undefined ? {} : { desglose }) })
      recienGuardado = true
      await cargar()
      alGuardado?.()
    } catch (e) {
      if (!confirmar && esConfirmarGrupo(e)) pendiente = { precio: p, costo: k, desglose }
      else error = mensajeGrupo(e)
    } finally {
      trabajando = false
    }
  }

  function cambiarAlSugerido(): void {
    if (costoNuevo === null) return
    precio = importeEntrada(costoNuevo.precioSugeridoCentavos)
    void guardar()
  }

  async function sacar(productoId: number): Promise<void> {
    if (trabajando) return
    trabajando = true
    error = ok = null
    recienGuardado = false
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

  async function sumar(p: Producto, confirmar: boolean, mandarEtiquetas = true): Promise<void> {
    if (trabajando) return
    trabajando = true
    errorSumar = null
    try {
      await gruposApi.sumar(grupoId, p.id, confirmar, mandarEtiquetas)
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

  function armarOferta(): void {
    precargarOferta({ productoId: productos[0].id, todoElGrupo: true })
    irA(hrefGestion('ofertas', 'nueva'))
  }

  async function borrar(): Promise<void> {
    if (trabajando) return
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

  onMount(() => anotarSinGuardar(() => sucio))
  onMount(() => void cargar().then(() => cargarParecidos()))
  onDestroy(() => clearTimeout(esperaBusqueda))
</script>

{#snippet filaSumar(p: Producto)}
  {@const enOtro = p.grupoPrecio ?? null}
  <li class="flex min-h-10 items-center gap-2.5 border-b border-linea-renglon px-3 py-1" data-testid="producto-opcion">
    <span class="min-w-0 flex-1">
      <span class="block truncate font-semibold">{p.nombre}</span>
      {#if enOtro !== null}<span class="block truncate text-minimo text-atencion">Ya está en el grupo «{enOtro.nombre}»</span>{/if}
    </span>
    <b>{p.precioVentaCentavos === null ? '—' : formatearPantalla(p.precioVentaCentavos)}</b>
    <Boton tamano="renglon" disabled={trabajando || enOtro !== null} onclick={() => void sumar(p, false)}>Sumar</Boton>
  </li>
{/snippet}

<section class="flex min-h-0 min-w-0 flex-1 flex-col overflow-hidden rounded-bloque border border-linea bg-superficie" aria-label={grupo?.nombre ?? 'Grupo de precio'} data-testid="ficha-grupo-panel">
  {#if errorCarga !== null}
    <Aviso tipo="error" texto={errorCarga} rol="alert" testid="grupo-error-carga" class="m-3" accion={{ texto: 'Volver a la lista', onclick: alVolver }} />
  {:else if grupo !== null}
    <header class="flex h-11 shrink-0 items-center gap-2 border-b border-linea px-3">
      <h2 id="titulo-grupo" class="m-0 min-w-0 truncate text-panel font-extrabold">{grupo.nombre}</h2>
      <span class="flex-1"></span>
      {#if productos.length > 0}
        <Boton tamano="chico" disabled={trabajando || sucio} data-testid="grupo-armar-oferta" onclick={armarOferta}>Armar oferta</Boton>
        <Boton tamano="chico" icono="impresora" onclick={() => pedirEtiquetasDeProductos(productos.map((p) => p.id))}>{productos.length === 1 ? 'Imprimir la etiqueta' : `Imprimir las ${productos.length} etiquetas`}</Boton>
      {/if}
      {#if sucio}
        <span class="inline-flex items-center gap-1.25 text-detalle font-bold whitespace-nowrap text-atencion"><span class="size-2 rounded-full bg-atencion"></span>Cambios sin guardar</span>
      {/if}
      <Guardado visible={recienGuardado && !sucio} testid="grupo-guardado" />
      <Boton variante="principal" tamano="chico" icono="listo" type="submit" form="form-grupo" disabled={trabajando}>{trabajando ? 'Guardando…' : 'Guardar'}</Boton>
    </header>

    <div class="flex min-h-0 flex-1 flex-col gap-2.5 overflow-y-auto p-3">
      {#if error}<Aviso tipo="error" texto={error} rol="alert" onCerrar={() => (error = null)} />{/if}
      {#if ok}<Aviso tipo="listo" texto={ok} onCerrar={() => (ok = null)} />{/if}

      <form id="form-grupo" class="flex flex-col gap-2.5" aria-labelledby="titulo-grupo" onsubmit={(ev) => void guardar(ev)}>
        {#if vacio}
          <!-- Sin productos el precio y el costo no se tocan: el grupo toma los del primero que se suma. -->
          <div class="flex items-end gap-2" data-testid="bloque-precio-vacio">
            <Campo rotulo="Nombre del grupo" bind:value={nombre} maxlength={60} class="flex-2" />
            <Campo rotulo="Precio" value="Lo toma del primero que sumes" disabled class="flex-2" />
          </div>
        {:else}
          <div class="flex flex-wrap items-end gap-2">
            <Campo rotulo="Nombre del grupo" bind:value={nombre} maxlength={60} class="min-w-52 flex-2" />
            <Campo rotulo="Precio" bind:value={precio} unidad="$" inputmode="decimal" class="min-w-24 flex-1" />
            <Campo rotulo="Costo" bind:value={costo} unidad="$" inputmode="decimal" class="min-w-24 flex-1" />
            <ListaElegir rotulo="Impuestos" bind:value={impuestoId} opciones={opcionesImpuesto} class="min-w-36 flex-[1.3]" />
          </div>
          <div class="text-control" data-testid="aviso-grupo">
            <b>Costo {costoFinal === null ? '—' : formatearPantalla(costoFinal)} · {ganancia === null ? 'Ganás —' : `${gananciaVisible(ganancia).verbo} ${gananciaVisible(ganancia).importe}${textoMargen}`}</b>
            <span class="text-tinta-suave">· vale para {cantidad === 1 ? 'el producto' : `los ${cantidad} productos`}.</span>
          </div>
        {/if}
      </form>

      {#if costoNuevo !== null && !vacio}
        <Aviso
          tipo="atencion"
          titulo="Cambió el costo: {formatearPantalla(costoNuevo.costoNuevoCentavos)} en la compra del {new Date(costoNuevo.fechaCompra).toLocaleDateString('es-AR', { day: '2-digit', month: '2-digit', timeZone: 'America/Argentina/Buenos_Aires' })} (antes {formatearPantalla(costoNuevo.costoAnteriorCentavos)})."
          texto="Precio sugerido: {formatearPantalla(costoNuevo.precioSugeridoCentavos)}. El precio no se cambia solo."
          accion={{ texto: 'Cambiar el precio del grupo', onclick: cambiarAlSugerido }}
          testid="aviso-costo-nuevo"
        />
      {/if}

      <h3 id="titulo-productos-grupo" class="m-0 flex h-6 shrink-0 items-center border-b border-linea text-detalle font-bold text-azul" data-testid="productos-del-grupo">Productos del grupo · {cantidad}</h3>
      <Buscador
        etiqueta="Escaneá o buscá un producto para sumarlo"
        value={buscar}
        bind:elemento={campoBuscar}
        oninput={(ev) => alEscribirBuscar(ev.currentTarget.value)}
        data-testid="buscar-producto-sumar"
      />
      {#if errorSumar}<Aviso tipo="error" texto={errorSumar} rol="alert" testid="sumar-error" onCerrar={() => (errorSumar = null)} />{/if}
      {#if buscar.trim() !== ''}
        <ul class="m-0 max-h-56 shrink-0 list-none overflow-y-auto rounded-control border border-linea p-0" data-testid="lista-productos-sumar">
          {#each resultados.filter((p) => p.tipo === 'NORMAL' && p.activo && !productos.some((x) => x.id === p.id)) as p (p.id)}
            {@render filaSumar(p)}
          {:else}
            <li class="px-3 py-2.5 text-tinta-suave">{buscando ? 'Buscando…' : 'No hay productos con eso.'}</li>
          {/each}
        </ul>
      {:else if vacio}
        <p class="m-0 text-control text-tinta-suave" data-testid="grupo-vacio">{parecidos.length > 0 ? 'Escaneá el primero o tocá uno parecido:' : 'Escaneá el primero: el grupo toma su precio y su costo.'}</p>
        {#if parecidos.length > 0}
          <ul class="m-0 shrink-0 list-none overflow-hidden rounded-control border border-linea p-0" data-testid="parecidos-grupo">
            {#each parecidos as p (p.id)}{@render filaSumar(p)}{/each}
          </ul>
        {/if}
      {:else}
        <div class="shrink-0 overflow-hidden rounded-control border border-linea">
          <table class="w-full table-fixed border-collapse text-control" aria-label="Integrantes" data-testid="lista-productos-grupo">
            <thead class="sobre-azul bg-azul text-minimo font-bold text-white">
              <tr class="h-6.5">
                <th class="pl-3 text-left">Producto</th>
                <th class="w-35 text-left">Código</th>
                <th class="w-18 pr-2.5 text-right">Stock</th>
                <th class="w-19"><span class="sr-only">Sacar</span></th>
              </tr>
            </thead>
            <tbody>
              {#each productos as p (p.id)}
                <tr class="h-10 border-b border-linea-renglon" data-testid="producto-del-grupo">
                  <td class="truncate pl-3"><a class="text-tinta no-underline hover:underline" href={hrefGestion('productos', p.id)} title="Abrir su ficha en Productos">{p.nombre}</a></td>
                  <td class="truncate">{p.codigoPrincipal ?? '—'}</td>
                  <td class="pr-2.5 text-right">{p.stockMilesimas === null ? '—' : formatearStockUnidades(p.stockMilesimas).replace(/ unidad(es)?$/, '')}</td>
                  <td><Boton tamano="renglon" title="Al sacarlo, se queda con el último precio y costo" data-testid="grupo-sacar-producto" disabled={trabajando} onclick={() => void sacar(p.id)}>Sacar</Boton></td>
                </tr>
              {/each}
            </tbody>
          </table>
        </div>
      {/if}

      <span class="flex-1"></span>
      <div class="flex shrink-0 items-center gap-2.5 border-t border-linea pt-2">
        <span class="flex-1 text-detalle text-tinta-suave">Solo se puede borrar un grupo sin productos.</span>
        <Boton variante={vacio ? 'peligro' : 'punteado'} tamano="chico" disabled={!vacio || trabajando} data-testid="grupo-borrar" onclick={() => (borrando = true)}>Borrar el grupo</Boton>
      </div>
    </div>
  {/if}
</section>

{#if distinto !== null && grupo !== null}
  <ModalPrecioDistinto
    nombreGrupo={grupo.nombre}
    nombreProducto={distinto.nombre}
    productoPrecioCentavos={distinto.precioVentaCentavos}
    productoCostoCentavos={distinto.costoCentavos}
    grupoPrecioCentavos={grupo.precioVentaCentavos}
    grupoCostoCentavos={grupo.costoCentavos}
    alConfirmar={(mandar) => distinto !== null && void sumar(distinto, true, mandar)}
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
    alConfirmar={(mandar) => void enviar(nombre.trim(), cambio.precio, cambio.costo, true, mandar, cambio.desglose)}
    alCancelar={() => (pendiente = null)}
    ocupado={trabajando}
  />
{/if}
{#if borrando}
  <Ventana titulo="Borrar grupo" onCerrar={() => (borrando = false)} testid="modal-borrar-grupo" cerrarDeshabilitado={trabajando}>
    <p class="m-0 font-bold">¿Borrar el grupo «{grupo?.nombre}»?</p>
    <p class="m-0 text-control text-tinta-suave">Está vacío: no se pierde ningún producto.</p>
    {#snippet pie()}
      <Boton tamano="codigo" data-foco-inicial onclick={() => (borrando = false)}>Cancelar</Boton>
      <Boton variante="peligro-lleno" tamano="codigo" disabled={trabajando} onclick={() => void borrar()}>Borrar grupo</Boton>
    {/snippet}
  </Ventana>
{/if}
