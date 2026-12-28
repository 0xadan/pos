<script lang="ts">
  // «Producto nuevo» (alta rápida desde la caja; CP-02, CP-13, RF-01, RN-15), lienzos C-Producto-nuevo y
  // C-Producto-nuevo-Dueno. Cajero: código, categoría, nombre y precio. Dueño: además costo, IVA del costo (RF-92),
  // margen y grupo de precio (RF-93). Orden: Nombre, Precio, Costo y Margen (propuesta 0159-6). RN-15 (CP-38): es el modal «campo_codigo»: una lectura del lector reemplaza el
  // código (bind:codigo desde la caja), sin mover el foco ni confirmar. RF-12 (ADR 0021): consulta el EAN al abrir y
  // con cada lectura; completa lo vacío y, si encontró, pasa el foco a Precio si el cajero sigue en Nombre (CP-13).
  import { onDestroy, onMount, tick, untrack } from 'svelte'
  import {
    AVISO_EAN_EXISTE,
    AVISO_EAN_SIN_CONEXION,
    crearClienteEAN,
    puedeMoverFocoACosto,
    indicadoresFuente,
    rellenarDesdeEAN,
    type OrigenEAN,
  } from '../lib/ean'
  import { conComaDecimal, entradaDesdeTexto, esPuntoNumerico, formatearEntrada, marcaPuntoDecimal, sinComaFinal } from '../lib/montoEntrada'
  import { esDeRafaga } from '../teclado/lectorDom'
  import { api } from '../stores/sesion.svelte'
  import type { CategoriaActiva } from '../lib/ticket'
  import { formatearPantalla, parsearCentavos } from '../lib/dinero'
  import { gananciaVisible } from '../lib/precioProducto'
  import { crearClienteGruposPrecio, type GrupoConMuestra } from '../lib/gruposPrecioApi'
  import { entradaDeCentavos } from '../lib/modalesDinero'
  import { parsearMargenPb, pbAEntrada } from '../lib/formProducto'
  import {
    crearConfirmacion,
    crearCostoConIva,
    crearPrecioDesdeMargen,
    faltaParaGuardar,
    margenDesdeTexto,
    margenPb,
    precioSinCalcular,
  } from '../lib/productoRapidoCuenta'
  import { crearClienteProductos } from '../lib/productosApi'
  import { crearClienteCostoImpuestos } from '../lib/costoImpuestos'
  import { CODIGO_PRECIO_DISTINTO } from '../lib/gruposPrecioApi'
  import { productoRapidoExtras as extras } from '../stores/productoRapidoExtras.svelte'
  import { ticket } from '../stores/ticket.svelte'
  import AvisoPuntoDecimal from './AvisoPuntoDecimal.svelte'
  import Aviso from './base/Aviso.svelte'
  import Boton from './base/Boton.svelte'
  import Campo from './base/Campo.svelte'
  import FilaBotones from './base/FilaBotones.svelte'
  import ListaElegir from './base/ListaElegir.svelte'
  import Ventana from './base/Ventana.svelte'

  let {
    codigo = $bindable(''),
    nombre = $bindable(''),
    precioTexto = $bindable(''),
    categoriaId = $bindable<number | null>(null),
    marca = $bindable(''),
    costoTexto = $bindable(''),
    multiplicador = 1,
    conCosto = true,
    categorias,
    cargandoCategorias = false,
    error,
    enviando,
    onConfirmar,
    onCancelar,
    onEditar,
  }: {
    codigo: string
    nombre: string
    precioTexto: string
    categoriaId: number | null
    marca: string
    costoTexto: string
    /** false con un Cajero (RN-21): no se carga costo (viaja 0). */
    conCosto?: boolean
    multiplicador?: number
    categorias: ReadonlyArray<CategoriaActiva>
    cargandoCategorias?: boolean
    error: string | null
    enviando: boolean
    onConfirmar: () => void
    onCancelar: () => void
    onEditar: () => void
  } = $props()

  let campoNombre: HTMLInputElement | undefined = $state()
  let campoPrecio: HTMLInputElement | undefined = $state()
  /** Precio en pesos como se escribe ("1850", "1850,5"); al padre le llega sin la coma final. */
  let entradaPrecio = $state(entradaDesdeTexto(precioTexto))
  let entradaCosto = $state(entradaDesdeTexto(costoTexto))

  let marcaPrecio = $state<string | null>(null)
  let marcaCosto = $state<string | null>(null)

  const eanApi = crearClienteEAN(api)
  let consultaEAN = 0
  let avisoEAN = $state<string | null>(null)
  let buscandoEAN = $state(false)
  /** De qué fuente vino cada dato autocompletado (RF-12, T-DIS-22); se va si el cajero cambia el dato. */
  let origenEAN = $state<OrigenEAN>({})
  // La Marca se guarda pero no se ve en este modal: solo se indica la fuente del Nombre.
  const fuentesEAN = $derived(indicadoresFuente(origenEAN, { nombre, marca }).filter((f) => f.campo === 'nombre'))

  /** Consulta el EAN y completa lo vacío; una respuesta vieja (otro código) se descarta. */
  export async function consultarEAN(c: string): Promise<void> {
    const cod = c.trim()
    const mia = ++consultaEAN
    avisoEAN = null
    origenEAN = {}
    buscandoEAN = false
    if (cod === '') return
    buscandoEAN = true
    try {
      const r = await eanApi.consultar(cod)
      if (mia !== consultaEAN || codigo.trim() !== cod) return
      buscandoEAN = false
      const rel = rellenarDesdeEAN({ nombre, marca }, r)
      nombre = rel.campos.nombre
      marca = rel.campos.marca
      origenEAN = rel.origen
      avisoEAN =
        rel.aviso ??
        (r.estado === 'existe_producto'
          ? AVISO_EAN_EXISTE
          : r.estado === 'no_encontrado' && rel.rellenados.length === 0
            ? 'No encontramos datos de ese código. Cargalos a mano.'
            : null)
      if (r.estado === 'encontrado' && rel.foco === 'costo') {
        await tick()
        // CP-13: con el código encontrado el foco pasa a Precio (solo si el cajero sigue en Nombre).
        if (puedeMoverFocoACosto(document.activeElement, campoNombre)) campoPrecio?.focus()
      }
    } catch {
      // Sin datos del código: se carga a mano, sin trabar la caja.
      if (mia === consultaEAN) avisoEAN = AVISO_EAN_SIN_CONEXION
    } finally {
      if (mia === consultaEAN) buscandoEAN = false
    }
  }

  // Costo final con el IVA elegido (lo calcula el backend: POST /api/catalogo/costo-con-impuestos; al crear, el pedido
  // lleva el costo escrito y `iva_pb`), ganancia y margen.
  const OPCIONES_IVA = [
    { id: '2100', nombre: '21 %' },
    { id: '1050', nombre: '10,5 %' },
    { id: '0', nombre: 'Sin IVA' },
  ] as const
  const costoApi = crearClienteCostoImpuestos(api)
  let finalApi = $state<{ clave: string; centavos: number } | null>(null)
  let margenEscrito = $state<string | null>(null)
  /** Margen pedido en puntos básicos (12,5 % = 1.250). */
  let margenPedido = $state<number | null>(null)
  let grupos = $state<GrupoConMuestra[]>([])
  const gruposApi = crearClienteGruposPrecio(api)

  const precioC = $derived(parsearCentavos(sinComaFinal(entradaPrecio)) ?? 0)
  const costoC = $derived(parsearCentavos(sinComaFinal(entradaCosto)) ?? 0)
  const claveCosto = $derived(`${costoC}|${extras.ivaPb}`)
  const costoFinal = $derived(extras.ivaPb === 0 ? costoC : finalApi?.clave === claveCosto ? finalApi.centavos : 0)

  const costoConIva = crearCostoConIva({
    calcular: async (netoCentavos, ivaPb) => (await costoApi.calcular([{ netoCentavos, ivaPb, otrosImpuestosPb: 0 }]))[0].finalCentavos,
    poner: (clave, centavos) => (finalApi = { clave, centavos }),
    // Sin margen escrito el precio es el que se escribió a mano: no se toca.
    fallar: (m) => {
      if (margenPedido !== null) sinPrecio(m)
    },
  })
  $effect(() => {
    if (extras.ivaPb === 0 || costoC <= 0 || finalApi?.clave === claveCosto) return
    return costoConIva.programar(claveCosto, costoC, extras.ivaPb)
  })
  const gananciaC = $derived(precioC - costoFinal)
  // Se muestra en % entero; si el margen pedido lleva un decimal, también con un decimal.
  const margen = $derived(margenPb(precioC, costoFinal, margenPedido !== null && margenPedido % 100 !== 0 ? 10 : 100))
  const textoMargen = (pb: number): string => (pb < 0 ? '-' : '') + pbAEntrada(Math.abs(pb))
  const hayCuenta = $derived(costoFinal > 0 && precioC > 0)
  const grupo = $derived(grupos.find((g) => g.id === extras.grupoId) ?? null)
  const precioGrupo = $derived(grupo?.precioVentaCentavos ?? null)
  const otroPrecio = $derived(precioGrupo !== null && precioC > 0 && precioGrupo !== precioC && !extras.confirmarDiferencia)
  // El backend lo avisa también cuando solo difiere el costo.
  const pideConfirmar = $derived(error !== null && ticket.estado.codigoError === CODIGO_PRECIO_DISTINTO && !extras.confirmarDiferencia)

  function usarElDelGrupo(): void {
    desdeMargen.descartar()
    if (precioGrupo !== null) ponerPrecio(entradaDeCentavos(precioGrupo))
    extras.confirmarDiferencia = true
    onEditar()
  }

  $effect(() => {
    if (!conCosto) return
    gruposApi.listar().then(
      (g) => (grupos = g),
      () => (grupos = []),
    )
  })

  const productosApi = crearClienteProductos(api)
  let errorMargen = $state<string | null>(null)
  const desdeMargen = crearPrecioDesdeMargen({
    precioSugerido: (c, cat, pb) => productosApi.precioSugerido(c, cat, pb),
    poner: (c) => ponerPrecio(entradaDeCentavos(c)),
    // Sin precio para ese margen no queda el de uno anterior.
    fallar: sinPrecio,
  })
  function sinPrecio(mensaje: string): void {
    errorMargen = mensaje
    ponerPrecio('')
  }
  function calcularPrecio(): void {
    errorMargen = null
    if (precioSinCalcular(margenPedido, costoC, costoFinal)) ponerPrecio('')
    desdeMargen.calcular(costoFinal, margenPedido, categoriaId)
  }
  // Con el margen ya escrito, cambiar el costo o el IVA vuelve a sacar el precio.
  let ultimoCosto = ''
  $effect(() => {
    const c = `${claveCosto}|${costoFinal}`
    if (c === ultimoCosto) return
    ultimoCosto = c
    untrack(calcularPrecio)
  })

  function alEditarMargen(ev: Event): void {
    const el = ev.currentTarget as HTMLInputElement
    const escrito = margenDesdeTexto(el.value)
    margenEscrito = escrito
    el.value = escrito
    margenPedido = parsearMargenPb(sinComaFinal(escrito))
    calcularPrecio()
  }

  // El precio del margen (o el costo con impuestos) puede estar en camino: se guarda con ese, no con el anterior.
  const confirmacion = crearConfirmacion({
    falta: () => faltaParaGuardar(desdeMargen.terminar(), margenPedido, costoC, costoFinal, costoConIva),
    asentar: tick,
    confirmar: () => {
      if (!enviando) onConfirmar()
    },
  })

  /** Enter o «Crear y agregar al ticket». */
  export async function confirmar(): Promise<void> {
    await confirmacion.confirmar()
  }

  /** Cerrada la ventana, lo que esté en camino ya no guarda ni escribe nada. */
  function soltar(): void {
    confirmacion.cerrar()
    desdeMargen.descartar()
    costoConIva.descartar()
  }
  onDestroy(soltar)

  function cancelar(): void {
    soltar()
    onCancelar()
  }

  function ponerPrecio(e: string): void {
    extras.confirmarDiferencia = false
    entradaPrecio = e
    precioTexto = sinComaFinal(e)
    onEditar()
  }

  /** El signo va en la unidad del campo, como en el lienzo. */
  const sinSigno = (e: string): string => formatearEntrada(e).replace('$', '')

  function ponerCosto(e: string): void {
    entradaCosto = e
    costoTexto = sinComaFinal(e)
    onEditar()
  }

  function alEditarCosto(ev: Event): void {
    const el = ev.currentTarget as HTMLInputElement
    marcaCosto = marcaPuntoDecimal(el.value)
    ponerCosto(entradaDesdeTexto(el.value))
    el.value = sinSigno(entradaCosto)
  }

  function alTeclearCosto(ev: KeyboardEvent): void {
    if (esPuntoNumerico(ev) && !esDeRafaga(ev)) {
      ev.preventDefault()
      ponerCosto(conComaDecimal(entradaCosto))
    }
  }

  function alEditarPrecio(ev: Event): void {
    const el = ev.currentTarget as HTMLInputElement
    margenPedido = null
    errorMargen = null
    desdeMargen.descartar()
    marcaPrecio = marcaPuntoDecimal(el.value)
    ponerPrecio(entradaDesdeTexto(el.value))
    el.value = sinSigno(entradaPrecio)
  }

  function alTeclearPrecio(ev: KeyboardEvent): void {
    // El punto del teclado numérico es la coma decimal; los demás puntos son miles (lib/montoEntrada).
    if (esPuntoNumerico(ev) && !esDeRafaga(ev)) {
      ev.preventDefault()
      desdeMargen.descartar()
      ponerPrecio(conComaDecimal(entradaPrecio))
    }
  }

  onMount(() => {
    campoNombre?.focus()
    void consultarEAN(codigo)
  })
</script>

<Ventana
  titulo="Producto nuevo"
  onCerrar={cancelar}
  idTitulo="titulo-producto-rapido"
  tamano="max-w-140"
  cerrarDeshabilitado={enviando}
  testid="modal-producto-rapido"
  alinearPie="libre"
>
  {#if buscandoEAN}
    <Aviso tipo="info" titulo="Buscando datos del código…" />
  {:else if avisoEAN}
    <Aviso tipo="atencion" titulo={avisoEAN} testid="ean-aviso" />
  {:else if fuentesEAN.length > 0}
    <Aviso tipo="listo" titulo="Encontramos datos de este código." testid="ean-fuentes">
      <span class="text-tinta-suave">Revisalos antes de guardar. Fuente: <span data-testid="ean-fuente-nombre">{fuentesEAN[0].fuente}</span>.</span>
    </Aviso>
  {/if}

  <div class="flex gap-2.5">
    <Campo id="rapido-codigo" rotulo="Código" aria-label="Código leído" class="flex-1" inputmode="numeric" placeholder="Escaneá y Enter" bind:value={codigo} oninput={(ev) => ((codigo = ev.currentTarget.value), onEditar())} />
    <ListaElegir id="rapido-categoria" rotulo="Categoría" class="flex-1" bind:value={categoriaId} onchange={onEditar} disabled={cargandoCategorias && categorias.length === 0}>
      {#if categorias.length === 0}
        <option value={null}>Cargando…</option>
      {:else}
        {#each categorias as cat (cat.id)}<option value={cat.id}>{cat.nombre}</option>{/each}
      {/if}
    </ListaElegir>
  </div>
  <Campo id="rapido-nombre" rotulo="Nombre" bind:elemento={campoNombre} bind:value={nombre} oninput={(ev) => ((nombre = ev.currentTarget.value), onEditar())} />

  <div class="flex items-end gap-2.5">
    <Campo id="rapido-precio" rotulo="Precio de venta" aria-label="Precio" class="flex-1" inputmode="decimal" unidad="$" bind:elemento={campoPrecio} value={sinSigno(entradaPrecio)} oninput={alEditarPrecio} onkeydown={alTeclearPrecio} />
    {#if !conCosto}
      <span class="flex-[1.4] pb-2 text-detalle text-tinta-suave">Es el precio final, el que paga el cliente.</span>
    {:else}
      <div class="min-w-0 flex-[1.4] pb-1 text-control" data-testid="rapido-cuenta">
        {#if hayCuenta}
          <b class="tabular-nums">{gananciaVisible(gananciaC).verbo} {gananciaVisible(gananciaC).importe} por unidad</b>
        {/if}
        <p class="m-0 text-detalle text-tinta-suave">
          {#if hayCuenta && margenPedido !== null && margen !== null && margen !== margenPedido}Pediste {textoMargen(margenPedido)} %; queda {textoMargen(margen)} %. {/if}Costo, IVA y margen los
          ve solo el Dueño.
        </p>
      </div>
    {/if}
  </div>
  <AvisoPuntoDecimal marca={marcaPrecio} entrada={entradaPrecio} />
  {#if errorMargen}
    <Aviso tipo="error" titulo={errorMargen} rol="alert" testid="rapido-error-margen" />
  {/if}

  {#if !conCosto}
    <Aviso tipo="info" titulo="El costo y el margen los completa el Dueño." texto="El producto queda marcado para que lo revise." />
  {:else}
    <div class="flex items-end gap-2.5">
      <Campo
        id="rapido-costo"
        rotulo="Costo"
        class="flex-1"
        inputmode="decimal"
        value={sinSigno(entradaCosto)}
        unidad="$"
        oninput={alEditarCosto}
        onkeydown={alTeclearCosto}
      />
      <div class="flex flex-[1.5] flex-col gap-1">
        <span class="text-minimo font-semibold text-tinta-suave">IVA del costo</span>
        <FilaBotones opciones={OPCIONES_IVA} elegido={String(extras.ivaPb)} onElegir={(v) => ((extras.ivaPb = Number(v)), onEditar())} etiqueta="IVA del costo" testid="rapido-iva" estirar sinFoco />
      </div>
      <Campo
        id="rapido-margen"
        rotulo="Margen"
        class="flex-1"
        unidad="%"
        inputmode="decimal"
        value={margenEscrito ?? (margen === null ? '' : textoMargen(margen))}
        oninput={alEditarMargen}
        onblur={() => (margenEscrito = null)}
      />
    </div>
    <AvisoPuntoDecimal marca={marcaCosto} entrada={entradaCosto} />
    <ListaElegir
      id="rapido-grupo"
      rotulo="Grupo de precio (opcional)"
      value={extras.grupoId}
      onchange={(v) => ((extras.grupoId = v), onEditar())}
    >
      <option value={null}>Sin grupo</option>
      {#each grupos as g (g.id)}<option value={g.id}>{g.nombre}</option>{/each}
    </ListaElegir>
    {#if otroPrecio && precioGrupo !== null}
      <Aviso
        tipo="atencion"
        titulo="El grupo tiene otro precio: {formatearPantalla(precioGrupo)}."
        texto="¿Usar el del grupo?"
        accion={{ texto: `Usar ${formatearPantalla(precioGrupo)}`, onclick: usarElDelGrupo, testid: 'rapido-usar-grupo' }}
        testid="rapido-grupo-aviso"
      />
    {/if}
  {/if}

  {#if pideConfirmar && !otroPrecio}
    <Aviso tipo="atencion" titulo={error ?? ''} texto="¿Usar el precio y el costo del grupo?" accion={{ texto: 'Usar los del grupo', onclick: usarElDelGrupo, testid: 'rapido-usar-grupo' }} rol="alert" />
  {:else if error && !pideConfirmar}
    <Aviso tipo="error" titulo={error} rol="alert" />
  {/if}

  {#snippet pie()}
    <span class="min-w-0 flex-1 text-detalle text-tinta-suave">Se agrega {multiplicador} al ticket.</span>
    <Boton sinFoco disabled={enviando} onclick={cancelar}>Volver</Boton>
    <Boton variante="principal" sinFoco icono="listo" disabled={enviando || categorias.length === 0} onclick={() => void confirmar()}>Crear y agregar al ticket</Boton>
  {/snippet}
</Ventana>
