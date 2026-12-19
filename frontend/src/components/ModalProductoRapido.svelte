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

  function ponerPrecio(e: string): void {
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
</script>

<MarcoModal
  titulo="Producto nuevo"
  onCerrar={onCancelar}
  idTitulo="titulo-producto-rapido"
  tamano="h-[37.5em] max-w-[53.75em]"
  cerrarDeshabilitado={enviando}
  testid="modal-producto-rapido"
>
  <div class="flex shrink-0 items-center gap-[0.75em] rounded-[0.75em] bg-fondo px-[1em] py-[0.75em]">
    <label class="shrink-0 text-[0.9375em] text-tinta-2" for="rapido-codigo">Código leído</label>
    <input
      id="rapido-codigo"
      bind:value={codigo}
      oninput={onEditar}
      class="min-w-0 flex-1 rounded-[0.3em] border-0 bg-transparent p-0 text-[1.25em] leading-[normal] font-bold tabular-nums text-tinta"
      type="text"
      inputmode="numeric"
      autocomplete="off"
      spellcheck="false"
    />
    {#if multiplicador > 1}
      <span class="shrink-0 text-[0.9375em] font-semibold text-tinta-2">Se agrega ×{multiplicador}</span>
    {/if}
  </div>

  <div class="grid grid-cols-[minmax(0,1fr)_16.25em] gap-[1em]">
    <div class="flex flex-col">
      <label class="etiqueta-campo" for="rapido-nombre">Nombre</label>
      <input
        id="rapido-nombre"
        bind:this={campoNombre}
        bind:value={nombre}
        oninput={onEditar}
        class="campo-chico"
        type="text"
        autocomplete="off"
        spellcheck="false"
      />
    </div>
    <div class="flex flex-col">
      <label class="etiqueta-campo" for="rapido-precio">Precio</label>
      <input
        id="rapido-precio"
        value={formatearEntrada(entradaPrecio)}
        oninput={alEditarPrecio}
        onkeydown={alTeclearPrecio}
        class="campo-chico text-right tabular-nums"
        type="text"
        inputmode="decimal"
        autocomplete="off"
        spellcheck="false"
      />
    </div>
    <div class="flex flex-col">
      <label class="etiqueta-campo" for="rapido-categoria">Categoría</label>
      <select
        id="rapido-categoria"
        bind:value={categoriaId}
        onchange={onEditar}
        class="campo-chico"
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
    </div>
    {#if conCosto}
    <div class="flex flex-col">
      <label class="etiqueta-campo" for="rapido-costo">Costo (opcional)</label>
      <input
        id="rapido-costo"
        bind:this={campoCosto}
        value={formatearEntrada(entradaCosto)}
        oninput={alEditarCosto}
        onkeydown={alTeclearCosto}
        class="campo-chico text-right tabular-nums"
        type="text"
        inputmode="decimal"
        autocomplete="off"
        spellcheck="false"
      />
    </div>
    {/if}
  </div>

  {#if avisoEAN || fuentesEAN.length > 0}
    <div class="flex flex-col gap-[0.25em]">
      {#if avisoEAN}<p class="nota-modal" role="status">{avisoEAN}</p>{/if}
      {#if fuentesEAN.length > 0}
        <p class="nota-modal flex flex-wrap items-center gap-[0.5em]" data-testid="ean-fuentes">
          {#each fuentesEAN as f (f.campo)}
            <span class="insignia insignia-info" data-testid={`ean-fuente-${f.campo}`}>{f.etiqueta} · {f.fuente}</span>
          {/each}
        </p>
      {/if}
    </div>
  {/if}


  {#if error}
    <p class="font-semibold text-error" role="alert">{error}</p>
  {/if}

  <div class="flex-1"></div>
  <p class="nota-modal">El resto de la ficha se completa después en Productos.</p>

  {#snippet pie()}
    <button
      type="button"
      class="boton-primario"
      tabindex="-1"
      disabled={enviando || categorias.length === 0}
      onmousedown={(ev) => ev.preventDefault()}
      onclick={onConfirmar}>Crear y agregar al ticket</button
    >
  {/snippet}
</MarcoModal>
