<script lang="ts">
  // «Producto nuevo» (alta rápida desde la caja; CP-02, RF-01, RN-15; plan T-PC1-10). Desde T-DIS-04 (carril A)
  // es el lienzo ProductoRapido: marco común de 860×600, banda «Código leído», Nombre y Precio en una fila,
  // Categoría (como hoy: el rubro sale de la categoría) y la nota «El resto de la ficha se completa después en
  // Productos.»; Costo opcional junto a la Categoría (CP-13) y la Marca queda para la ficha. RN-15 (CP-38): es el modal «campo_codigo»: el código se ve
  // como la banda del lienzo pero es un campo editable y una lectura del lector lo reemplaza (vía bind:codigo
  // desde la caja), sin mover el foco ni confirmar. RF-12 (CP-13, ADR 0021): consulta el EAN al abrir y con cada
  // lectura; completa solo Nombre (y la Marca, que se guarda aunque no se vea) y, si encontró, pasa el foco a
  // Costo si el cajero sigue en Nombre; junto al dato completado indica de qué fuente vino (T-DIS-22).
  import { onMount, tick } from 'svelte'
  import {
    AVISO_EAN_EXISTE,
    AVISO_EAN_SIN_CONEXION,
    crearClienteEAN,
    puedeMoverFocoACosto,
    indicadoresFuente,
    rellenarDesdeEAN,
    type OrigenEAN,
  } from '../lib/ean'
  import { conComaDecimal, entradaDesdeTexto, formatearEntrada, sinComaFinal } from '../lib/montoEntrada'
  import { esDeRafaga } from '../teclado/lectorDom'
  import { api } from '../stores/sesion.svelte'
  import type { CategoriaActiva } from '../lib/ticket'
  import { formatearPantalla, parsearCentavos } from '../lib/dinero'
  import { crearClienteGruposPrecio, type GrupoConMuestra } from '../lib/gruposPrecioApi'
  import { entradaDeCentavos } from '../lib/modalesDinero'
  import { MENSAJE_PENDIENTE_BACKEND } from '../lib/pendienteBackend'
  import { margenPorcentaje, precioDesdeMargen } from '../lib/productoRapidoCuenta'
  import { crearClienteCostoImpuestos } from '../lib/costoImpuestos'
  import { alternarImpuesto, pbDeElegidos, rotuloImpuesto } from '../lib/impuestosCompra'
  import { impuestosCompra } from '../stores/impuestosCompra.svelte'
  import { enviarExtrasProductoRapido } from '../lib/productoRapidoExtrasApi'
  import MarcoModal from './marco/MarcoModal.svelte'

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
  let campoCosto: HTMLInputElement | undefined = $state()
  /** Precio en pesos como se escribe ("1850", "1850,5"); al padre le llega sin la coma final. */
  let entradaPrecio = $state(entradaDesdeTexto(precioTexto))
  let entradaCosto = $state(entradaDesdeTexto(costoTexto))

  const eanApi = crearClienteEAN(api)
  let consultaEAN = 0
  let avisoEAN = $state<string | null>(null)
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
    if (cod === '') return
    try {
      const r = await eanApi.consultar(cod)
      if (mia !== consultaEAN || codigo.trim() !== cod) return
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
        // CP-13: con el código encontrado el foco pasa a Costo (solo si el cajero sigue en Nombre).
        if (puedeMoverFocoACosto(document.activeElement, campoNombre)) campoCosto?.focus()
      }
    } catch {
      // Sin datos del código: se carga a mano, sin trabar la caja.
      if (mia === consultaEAN) avisoEAN = AVISO_EAN_SIN_CONEXION
    }
  }

  // Costo final con los impuestos de compra tildados (RF-92), ganancia y margen. Los impuestos los suma el backend
  // (POST /api/catalogo/costo-con-impuestos) y el producto se crea con el costo final. El grupo todavía no viaja
  // (PENDIENTE-BACKEND): crear con grupo avisa en ámbar y no manda nada.
  const costoApi = crearClienteCostoImpuestos(api)
  let elegidos = $state<number[]>([])
  let finalApi = $state<{ clave: string; centavos: number } | null>(null)
  const listaImpuestos = $derived(impuestosCompra.lista)
  const pbs = $derived(pbDeElegidos(listaImpuestos, elegidos))
  const conImpuestos = $derived(pbs.ivaPb > 0 || pbs.otrosPb > 0)
  let margenEscrito = $state<string | null>(null)
  let grupo = $state<{ id: number; nombre: string } | null>(null)
  let eligiendoGrupo = $state(false)
  let gruposLista = $state<GrupoConMuestra[]>([])
  let avisoPendiente = $state<string | null>(null)
  const gruposApi = crearClienteGruposPrecio(api)

  const precioC = $derived(parsearCentavos(sinComaFinal(entradaPrecio)) ?? 0)
  const costoC = $derived(parsearCentavos(sinComaFinal(entradaCosto)) ?? 0)
  const claveCosto = $derived(`${costoC}|${pbs.ivaPb}|${pbs.otrosPb}`)
  const costoFinal = $derived(!conImpuestos ? costoC : finalApi?.clave === claveCosto ? finalApi.centavos : 0)

  async function pedirCostoFinal(): Promise<number> {
    if (!conImpuestos || costoC <= 0) return costoC
    const clave = claveCosto
    if (finalApi?.clave === clave) return finalApi.centavos
    const r = await costoApi.calcular([{ netoCentavos: costoC, ivaPb: pbs.ivaPb, otrosImpuestosPb: pbs.otrosPb }])
    finalApi = { clave, centavos: r[0].finalCentavos }
    return r[0].finalCentavos
  }
  $effect(() => {
    if (!conCosto) return
    void impuestosCompra.cargar()
  })
  $effect(() => {
    if (!conImpuestos || costoC <= 0 || finalApi?.clave === claveCosto) return
    const t = setTimeout(() => void pedirCostoFinal().catch(() => undefined), 250)
    return () => clearTimeout(t)
  })
  const gananciaC = $derived(precioC - costoFinal)
  const margen = $derived(margenPorcentaje(precioC, costoFinal))
  const hayCosto = $derived(costoC > 0)

  function alEditarMargen(ev: Event): void {
    const el = ev.currentTarget as HTMLInputElement
    const digitos = el.value.replace(/\D/g, '').slice(0, 4)
    margenEscrito = digitos
    el.value = digitos === '' ? '' : `${digitos} %`
    if (digitos !== '' && costoFinal > 0) ponerPrecio(entradaDeCentavos(precioDesdeMargen(costoFinal, Number(digitos))))
  }

  async function abrirGrupos(): Promise<void> {
    eligiendoGrupo = !eligiendoGrupo
    if (!eligiendoGrupo || gruposLista.length > 0) return
    try {
      gruposLista = await gruposApi.listar()
    } catch {
      gruposLista = []
    }
  }

  let confirmando = false
  export async function confirmar(): Promise<void> {
    if (confirmando || enviando) return
    confirmando = true
    try {
      await confirmarInterno()
    } finally {
      confirmando = false
    }
  }

  async function confirmarInterno(): Promise<void> {
    avisoPendiente = null
    if (conCosto && conImpuestos && costoC > 0) {
      try {
        // El producto se crea con el costo final: lo que se escribió es el precio del proveedor sin esos impuestos.
        costoTexto = sinComaFinal(entradaDeCentavos(await pedirCostoFinal()))
      } catch (e) {
        avisoPendiente = e instanceof Error ? e.message : 'No se pudo calcular el costo con impuestos.'
        return
      }
    }
    if (grupo !== null) {
      try {
        await enviarExtrasProductoRapido({ ivaPb: 0, grupoId: grupo.id })
      } catch (e) {
        avisoPendiente = e instanceof Error ? e.message : MENSAJE_PENDIENTE_BACKEND
        return
      }
    }
    onConfirmar()
  }

  function ponerPrecio(e: string): void {
    avisoPendiente = null
    entradaPrecio = e
    precioTexto = sinComaFinal(e)
    onEditar()
  }

  function ponerCosto(e: string): void {
    entradaCosto = e
    costoTexto = sinComaFinal(e)
    onEditar()
  }

  function alEditarCosto(ev: Event): void {
    const el = ev.currentTarget as HTMLInputElement
    ponerCosto(entradaDesdeTexto(el.value))
    el.value = formatearEntrada(entradaCosto)
  }

  function alTeclearCosto(ev: KeyboardEvent): void {
    if (ev.key === '.' && !ev.ctrlKey && !ev.altKey && !ev.metaKey && !esDeRafaga(ev)) {
      ev.preventDefault()
      ponerCosto(conComaDecimal(entradaCosto))
    }
  }

  function alEditarPrecio(ev: Event): void {
    const el = ev.currentTarget as HTMLInputElement
    ponerPrecio(entradaDesdeTexto(el.value))
    el.value = formatearEntrada(entradaPrecio)
  }

  function alTeclearPrecio(ev: KeyboardEvent): void {
    // El punto del teclado numérico es la coma decimal; los puntos pegados son miles (lib/montoEntrada).
    if (ev.key === '.' && !ev.ctrlKey && !ev.altKey && !ev.metaKey && !esDeRafaga(ev)) {
      ev.preventDefault()
      ponerPrecio(conComaDecimal(entradaPrecio))
    }
  }

  onMount(() => {
    campoNombre?.focus()
    void consultarEAN(codigo)
  })
  const rubroDeCategoria = $derived(categorias.find((c) => c.id === categoriaId)?.rubroNombre ?? '')
</script>

<MarcoModal
  titulo="Producto nuevo"
  onCerrar={onCancelar}
  idTitulo="titulo-producto-rapido"
  tamano="h-[37.5em] max-w-[53.75em]"
  cerrarDeshabilitado={enviando}
  testid="modal-producto-rapido"
>
  <!-- Lienzo 64be (CajaProductoNuevo): el código es un campo grande arriba, con el ícono de barras y la fuente adentro. -->
  <div class="shrink-0">
    <label class="etiqueta-campo" for="rapido-codigo">Código de barras</label>
    <div class="relative">
      <svg class="pointer-events-none absolute top-[0.8em] left-[0.6em] size-[1.5em] text-marca" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M3 7V5a2 2 0 0 1 2-2h2M17 3h2a2 2 0 0 1 2 2v2M21 17v2a2 2 0 0 1-2 2h-2M7 21H5a2 2 0 0 1-2-2v-2M7 8v8M11 8v8M14 8v8M17 8v8"></path></svg>
      <input
        id="rapido-codigo"
        aria-label="Código leído"
        bind:value={codigo}
        oninput={onEditar}
        placeholder="Escaneá y Enter"
        class="box-border h-[2.5455em] w-full rounded-[0.5455em] border-2 border-marca bg-white pr-[10em] pl-[2.2em] text-[1.375em] font-bold tracking-[0.02em] tabular-nums text-tinta"
        type="text"
        inputmode="numeric"
        autocomplete="off"
        spellcheck="false"
      />
      {#if fuentesEAN.length > 0}
        <span class="pointer-events-none absolute top-[0.9em] right-[0.75em] flex items-center gap-[0.35em]" data-testid="ean-fuentes">
          {#each fuentesEAN as f (f.campo)}
            <span class="inline-flex h-[1.5em] items-center rounded-full border border-marca-borde-total/40 bg-marca-tinte px-[0.6em] text-[0.75em] font-bold text-marca" data-testid={`ean-fuente-${f.campo}`}>{f.etiqueta} · {f.fuente}</span>
          {/each}
        </span>
      {/if}
    </div>
    {#if avisoEAN || multiplicador > 1}
      <div class="mt-[0.35em] flex items-center gap-[0.75em] text-[0.875em] leading-[normal] text-tinta-2">
        {#if avisoEAN}<span role="status">{avisoEAN}</span>{/if}
        {#if multiplicador > 1}<span class="shrink-0 font-semibold">Se agrega ×{multiplicador}</span>{/if}
      </div>
    {/if}
  </div>

  <div class="flex items-end gap-[0.75em]">
    <div class="flex min-w-0 flex-1 flex-col">
      <label class="etiqueta-campo" for="rapido-nombre">Nombre</label>
      <input
        id="rapido-nombre"
        bind:this={campoNombre}
        bind:value={nombre}
        oninput={onEditar}
        class="campo-chico h-[2.8235em] text-[1.0625em]"
        type="text"
        autocomplete="off"
        spellcheck="false"
      />
    </div>
    <div class="flex w-[22em] flex-none flex-col">
      <label class="etiqueta-campo" for="rapido-categoria">Categoría</label>
      <div class="flex items-center gap-[0.6em]">
      <div class="relative min-w-0 flex-1">
      <select
        id="rapido-categoria"
        bind:value={categoriaId}
        onchange={onEditar}
        class="campo-chico h-[2.8235em] appearance-none pr-[2.5em] text-[1.0625em]"
        disabled={cargandoCategorias && categorias.length === 0}
      >
        {#if categorias.length === 0}
          <option value={null}>Cargando…</option>
        {:else}
          {#each categorias as cat (cat.id)}
            <option value={cat.id}>{cat.nombre}</option>
          {/each}
        {/if}
      </select>
        <svg class="pointer-events-none absolute top-1/2 right-[0.75em] -translate-y-1/2 text-tinta-2" width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="m6 9 6 6 6-6"></path></svg>
      </div>
      {#if rubroDeCategoria !== ''}
        <span class="flex-none text-[0.75em] font-bold tracking-[0.06em] text-tinta-2 uppercase" data-testid="rapido-rubro"><span class="text-marca" aria-hidden="true">■</span> {rubroDeCategoria}</span>
      {/if}
      </div>
    </div>
  </div>

  <div class="flex items-end gap-[0.75em] border-t border-superficie-2 pt-[0.75em]">
    <div class="flex w-[13.75em] flex-none flex-col">
      <label class="etiqueta-campo" for="rapido-precio">Precio de venta</label>
      <input
        id="rapido-precio"
        aria-label="Precio"
        value={formatearEntrada(entradaPrecio)}
        oninput={alEditarPrecio}
        onkeydown={alTeclearPrecio}
        class="h-[2em] w-full rounded-[0.4em] border-2 border-marca bg-white px-[0.45em] text-right text-[1.875em] font-extrabold tabular-nums text-tinta"
        type="text"
        inputmode="decimal"
        autocomplete="off"
        spellcheck="false"
      />
    </div>
    {#if conCosto}
      <div class="flex min-w-0 flex-1 flex-col">
        <span class="etiqueta-campo">Grupo de precio</span>
        <div class="relative flex h-[3.75em] items-center gap-[0.5em] rounded-[0.75em] border border-borde bg-white pr-[0.5em] pl-[0.875em]" data-testid="rapido-grupo">
          <span class="min-w-0 flex-1 truncate {grupo === null ? 'text-tinta-2' : 'font-semibold'}">{grupo === null ? 'Sin grupo' : grupo.nombre}</span>
          <button
            type="button"
            tabindex="-1"
            data-testid="rapido-sumar-grupo"
            class="h-[2.75em] min-h-[44px] rounded-[0.625em] border border-borde bg-white px-[0.875em] font-bold hover:bg-superficie-2"
            onmousedown={(ev) => ev.preventDefault()}
            onclick={() => (grupo === null ? void abrirGrupos() : ((grupo = null), (avisoPendiente = null)))}
          >{grupo === null ? 'Sumar a un grupo' : 'Sacar del grupo'}</button>
          {#if eligiendoGrupo && grupo === null}
            <ul class="absolute top-full right-0 left-0 z-10 mt-[0.25em] max-h-[11em] overflow-y-auto rounded-[0.75em] border border-borde bg-white p-[0.25em] shadow-[0_8px_24px_rgba(32,37,31,0.18)]" aria-label="Grupos de precio">
              {#each gruposLista as g (g.id)}
                <li>
                  <button
                    type="button"
                    tabindex="-1"
                    class="flex min-h-[44px] w-full items-center rounded-[0.5em] px-[0.75em] text-left hover:bg-suave"
                    onmousedown={(ev) => ev.preventDefault()}
                    onclick={() => {
                      grupo = { id: g.id, nombre: g.nombre }
                      eligiendoGrupo = false
                    }}>{g.nombre}</button
                  >
                </li>
              {:else}
                <li class="px-[0.75em] py-[0.6em] text-tinta-2">No hay grupos todavía.</li>
              {/each}
            </ul>
          {/if}
        </div>
      </div>
    {/if}
  </div>

  {#if conCosto}
    <div class="flex items-end gap-[0.5em]">
      <div class="flex w-[8.125em] flex-none flex-col">
        <label class="etiqueta-campo" for="rapido-costo">Costo</label>
        <input
          id="rapido-costo"
          aria-label="Costo (opcional)"
          bind:this={campoCosto}
          value={formatearEntrada(entradaCosto)}
          oninput={alEditarCosto}
          onkeydown={alTeclearCosto}
          class="campo-chico h-[2.8235em] text-[1.0625em] text-right tabular-nums"
          type="text"
          inputmode="decimal"
          autocomplete="off"
          spellcheck="false"
        />
      </div>
      <span aria-hidden="true" class="flex h-[3em] w-[0.875em] flex-none items-center justify-center font-bold text-tinta-2">+</span>
      <div class="flex min-w-0 flex-1 flex-col">
        <span class="etiqueta-campo" id="rapido-impuestos-titulo">Impuestos a sumar</span>
        <div role="group" aria-labelledby="rapido-impuestos-titulo" class="flex min-h-[3em] flex-wrap items-center gap-[0.375em]">
          {#each listaImpuestos as i (i.id)}
            {@const tildado = elegidos.includes(i.id)}
            <button
              type="button"
              tabindex="-1"
              aria-pressed={tildado}
              data-testid="rapido-impuesto-{i.id}"
              class="flex h-[3.4286em] items-center gap-[0.375em] rounded-[0.625em] border px-[0.625em] text-[0.875em] whitespace-nowrap {tildado ? 'border-marca bg-marca-claro font-bold text-tinta' : 'border-borde bg-superficie font-semibold text-tinta-suave'}"
              onmousedown={(ev) => ev.preventDefault()}
              onclick={() => {
                elegidos = alternarImpuesto(listaImpuestos, elegidos, i.id)
                avisoPendiente = null
                onEditar()
              }}
            >
              <span aria-hidden="true" class="flex size-[1.1429em] flex-none items-center justify-center rounded-[0.2857em] border {tildado ? 'border-marca bg-marca text-white' : 'border-borde bg-superficie'}">
                {#if tildado}<svg class="size-[0.8571em]" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="3.4" stroke-linecap="round" stroke-linejoin="round"><path d="m5 12 5 5 9-10" /></svg>{/if}
              </span>{rotuloImpuesto(i)}</button
            >
          {:else}
            <span class="text-[0.875em] text-tinta-2">Ya incluidos</span>
          {/each}
        </div>
      </div>
      <span aria-hidden="true" class="flex h-[3em] w-[0.875em] flex-none items-center justify-center font-bold text-tinta-2">+</span>
      <div class="flex w-[6.25em] flex-none flex-col">
        <label class="etiqueta-campo" for="rapido-margen">Margen</label>
        <input
          id="rapido-margen"
          value={margenEscrito !== null ? (margenEscrito === '' ? '' : `${margenEscrito} %`) : margen === null || !hayCosto ? '' : `${margen} %`}
          oninput={alEditarMargen}
          onblur={() => (margenEscrito = null)}
          class="campo-chico h-[2.8235em] text-[1.0625em] text-right tabular-nums"
          type="text"
          inputmode="numeric"
          autocomplete="off"
          spellcheck="false"
        />
      </div>
    </div>
    {#if hayCosto && precioC > 0 && costoFinal > 0}
      <p class="nota-modal tabular-nums" data-testid="rapido-cuenta">
        {conImpuestos ? 'Costo con impuestos' : 'Costo final'} <b class="text-tinta">{formatearPantalla(costoFinal)}</b> · Ganás <b class="text-tinta">{formatearPantalla(gananciaC)}</b>{#if margen !== null} ({margen} %){/if}
      </p>
    {/if}
  {/if}

  {#if error}
    <p class="font-semibold text-error" role="alert">{error}</p>
  {/if}
  {#if avisoPendiente}
    <p class="rounded-[0.5em] bg-aviso-fondo px-[0.75em] py-[0.5em] font-semibold text-aviso-texto" role="status" data-testid="rapido-aviso-pendiente">
      El IVA y el grupo de precio: {avisoPendiente} Creá el producto con IVA incluido y sin grupo.
    </p>
  {/if}

  <div class="flex-1"></div>

  {#snippet pie()}
    <button
      type="button"
      class="boton-primario"
      tabindex="-1"
      disabled={enviando || categorias.length === 0}
      onmousedown={(ev) => ev.preventDefault()}
      onclick={() => void confirmar()}>Crear y agregar al ticket</button
    >
  {/snippet}
</MarcoModal>
