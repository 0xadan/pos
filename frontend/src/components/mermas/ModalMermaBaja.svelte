<script lang="ts">
  // «Dar de baja» (RF-51, CP-15, RN-15, T-PC5-07): formulario de una merma o consumo interno. Se abre desde el
  // listado (ModalMermas) y queda por encima; al registrar llama a `onHecha(baja)` y la caja vuelve al listado con
  // la fila nueva destacada. Buscador por nombre o código (consultor, que no exige turno); producto elegido con
  // «Cambiar»; «Merma | Consumo interno»; cantidad (unidades enteras) o gramos (pesables) con el teclado en pantalla
  // sin coma; motivo con cinco chips («Otro» abre un campo de hasta 120). Los errores del producto salen como aviso
  // rojo arriba; los de cantidad y motivo, bajo su campo.
  // Modo MODAL 'campo_codigo' (RN-15): una lectura llega por `elegirPorCodigo` (la caja la reparte) y elige o cambia
  // el producto; con una etiqueta de balanza carga los gramos, que quedan editables. Enter y Esc: `confirmar()` y
  // `volver()` (los reparte la caja). Diseño: docs/tareas/T-PC5-07/diseno.md.
  import { onMount, tick } from 'svelte'
  import { crearClienteBusqueda, mensajeConsultor, type FilaBusqueda } from '../../lib/busqueda'
  import { crearClienteMermas, type BajaMerma, type TipoMerma } from '../../lib/mermasApi'
  import {
    aplicarTeclaCantidad,
    cantidadMilesimas,
    crearBusquedaBaja,
    entradaCantidad,
    formatearCantidadEntrada,
    MAX_MOTIVO,
    MENSAJE_MOTIVO_VACIO,
    motivoElegido,
    MOTIVOS_RAPIDOS,
    puedeDarDeBaja,
    resultadosBaja,
    textoBotonBaja,
    TIPOS_BAJA,
    ubicarError,
    type IdMotivo,
  } from '../../lib/mermasVista'
  import type { TeclaNumerica } from '../../lib/tecladoNumerico'
  import { api } from '../../stores/sesion.svelte'
  import AvisoGestion from '../gestion/AvisoGestion.svelte'
  import CampoGrande from '../marco/CampoGrande.svelte'
  import MarcoModal from '../marco/MarcoModal.svelte'
  import Pildoras from '../marco/Pildoras.svelte'
  import Segmentado from '../marco/Segmentado.svelte'
  import TecladoNumerico from '../marco/TecladoNumerico.svelte'

  interface Props {
    /** Esc, ✕ o `volver()`: la caja vuelve al listado sin registrar nada. */
    onVolver: () => void
    /** Baja registrada (201): la caja vuelve al listado con `baja.id` destacado. */
    onHecha: (baja: BajaMerma) => void
    /** Clientes de la API; solo se inyectan en pruebas. */
    cliente?: ReturnType<typeof crearClienteMermas>
    busqueda?: ReturnType<typeof crearClienteBusqueda>
  }
  let { onVolver, onHecha, cliente = crearClienteMermas(api), busqueda = crearClienteBusqueda(api) }: Props = $props()

  interface Elegido {
    productoId: number
    nombre: string
    pesable: boolean
  }

  let dialogo: HTMLDivElement | undefined = $state()
  let campoBuscar: HTMLInputElement | undefined = $state()
  let campoCantidad: HTMLInputElement | undefined = $state()
  let campoOtro: HTMLInputElement | undefined = $state()

  let texto = $state('')
  let resultados = $state<FilaBusqueda[]>([])
  let activo = $state(0)
  let elegido = $state<Elegido | null>(null)
  let tipo = $state<TipoMerma>('MERMA')
  let entrada = $state('')
  let motivoId = $state<IdMotivo | null>(null)
  let otro = $state('')
  let aviso = $state<string | null>(null)
  let errorCantidad = $state<string | null>(null)
  let errorMotivo = $state<string | null>(null)
  let enviando = $state(false)

  const pesable = $derived(elegido?.pesable ?? false)
  const milesimas = $derived(cantidadMilesimas(entrada, pesable))
  const puede = $derived(puedeDarDeBaja({ productoId: elegido?.productoId ?? null, milesimas, motivoId }))
  const etiquetaBoton = $derived(textoBotonBaja(milesimas, pesable))
  const listaAbierta = $derived(elegido === null && resultados.length > 0)

  const buscador = crearBusquedaBaja<FilaBusqueda>({
    buscar: async (t) => resultadosBaja((await busqueda.consultarNombre(t)).resultados),
    alCambiar: (r) => {
      resultados = r
      activo = 0
    },
  })

  function elegir(e: Elegido): void {
    const cambia = elegido?.productoId !== e.productoId
    elegido = e
    texto = ''
    resultados = []
    aviso = null
    errorCantidad = null
    if (cambia) entrada = ''
    buscador.cancelar()
    void tick().then(() => campoCantidad?.focus())
  }

  function elegirFila(f: FilaBusqueda): void {
    elegir({ productoId: f.productoId, nombre: f.nombre, pesable: f.tipo === 'PESABLE' })
  }

  function cambiar(): void {
    elegido = null
    entrada = ''
    aviso = null
    errorCantidad = null
    void tick().then(() => campoBuscar?.focus())
  }

  function alBuscar(ev: Event): void {
    texto = (ev.currentTarget as HTMLInputElement).value
    aviso = null
    buscador.escribir(texto)
  }

  function alTeclearBusqueda(ev: KeyboardEvent): void {
    if (!listaAbierta) return
    if (ev.key === 'ArrowDown' || ev.key === 'ArrowUp') {
      ev.preventDefault()
      const n = resultados.length
      activo = (activo + (ev.key === 'ArrowDown' ? 1 : n - 1)) % n
    }
  }

  function ponerEntrada(nueva: string): void {
    entrada = nueva
    errorCantidad = null
    aviso = null
  }

  function alEditarCantidad(ev: Event): void {
    const el = ev.currentTarget as HTMLInputElement
    ponerEntrada(entradaCantidad(el.value, pesable))
    el.value = formatearCantidadEntrada(entrada, pesable)
  }

  function teclaNumerica(t: TeclaNumerica): void {
    if (enviando) return
    ponerEntrada(aplicarTeclaCantidad(entrada, t, pesable))
  }

  function elegirMotivo(id: IdMotivo): void {
    motivoId = id
    errorMotivo = null
    aviso = null
    if (id === 'otro') void tick().then(() => campoOtro?.focus())
  }

  function alEditarOtro(ev: Event): void {
    otro = (ev.currentTarget as HTMLInputElement).value.slice(0, MAX_MOTIVO)
    errorMotivo = null
  }

  /** Esc, ✕ o `volver()`: vuelve al listado (no mientras se registra). */
  export function volver(): void {
    if (enviando) return
    onVolver()
  }

  /**
   * Una lectura del lector (RN-15): elige o cambia el producto; si es una etiqueta de balanza, carga los gramos
   * (editables). `false` si el código no existe, es de precio libre o la etiqueta no vale: el aviso queda arriba y la
   * caja suena el error.
   */
  let lecturaN = 0
  export async function elegirPorCodigo(codigo: string): Promise<boolean> {
    if (enviando) return false
    // Dos lecturas seguidas: solo vale la última (la respuesta vieja no pisa el producto nuevo).
    const n = ++lecturaN
    try {
      const p = await cliente.consultarCodigo(codigo)
      if (n !== lecturaN) return true
      if (p.tipo === 'PRECIO_LIBRE') {
        aviso = 'Ese producto no se puede dar de baja: es de precio libre.'
        return false
      }
      elegir({ productoId: p.productoId, nombre: p.nombre, pesable: p.tipo === 'PESABLE' })
      if (p.tipo === 'PESABLE' && p.gramosEtiquetaMilesimas !== null) entrada = entradaCantidad(String(p.gramosEtiquetaMilesimas), true)
      return true
    } catch (e) {
      if (n !== lecturaN) return true
      aviso = mensajeConsultor(e)
      return false
    }
  }

  /** Enter (lo reparte la caja): elige el resultado marcado; con producto, registra la baja. */
  export async function confirmar(): Promise<void> {
    if (enviando) return
    if (elegido === null) {
      if (listaAbierta) elegirFila(resultados[activo])
      else aviso = 'Elegí un producto.'
      return
    }
    if (milesimas === null) {
      errorCantidad = pesable ? 'Ingresá un peso entero entre 1 g y 1.000.000 g.' : 'Ingresá una cantidad entera mayor a cero.'
      return
    }
    const motivo = motivoElegido(motivoId, otro)
    if (motivo === '') {
      errorMotivo = MENSAJE_MOTIVO_VACIO
      if (motivoId === 'otro') campoOtro?.focus()
      return
    }
    enviando = true
    aviso = null
    errorCantidad = null
    errorMotivo = null
    try {
      const baja = await cliente.darDeBaja({ productoId: elegido.productoId, tipo, cantidadMilesimas: milesimas, motivo })
      onHecha(baja)
    } catch (e) {
      const u = ubicarError(e)
      if (u.campo === 'cantidad') errorCantidad = u.mensaje
      else if (u.campo === 'motivo') errorMotivo = u.mensaje
      else aviso = u.mensaje
    } finally {
      enviando = false
    }
  }

  onMount(() => {
    const previo = document.activeElement instanceof HTMLElement ? document.activeElement : null
    campoBuscar?.focus()
    return () => {
      buscador.cancelar()
      if (previo?.isConnected && document.activeElement === document.body) previo.focus()
    }
  })

  const ETIQUETA = 'text-[0.8125em] font-bold tracking-[0.05em] text-tinta-2 uppercase'
</script>

<MarcoModal
  titulo="Dar de baja"
  idTitulo="titulo-merma-baja"
  testid="baja-modal"
  tamano="h-[40em] max-w-[53.75em]"
  bind:dialogo
  onCerrar={volver}
  cerrarDeshabilitado={enviando}
  claseCuerpo="flex flex-col gap-[0.875em] overflow-y-auto px-[1.5em] py-[1.25em]"
>
  {#if aviso}
    <AvisoGestion tono="error" texto={aviso} testid="baja-aviso" />
  {/if}
  <div class="flex min-h-0 flex-1 gap-[1em]">
    <div class="flex min-w-0 flex-1 flex-col gap-[0.75em]">
      {#if elegido === null}
        <div class="relative shrink-0">
          <label
            class="flex h-[4em] items-center gap-[0.75em] rounded-[0.75em] border-[2.5px] border-borde-fuerte bg-white px-[1em] focus-within:border-foco focus-within:shadow-[0_0_0_4px_var(--color-foco-halo)]"
          >
            <svg class="size-[1.25em] shrink-0 text-tinta-2" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"
              ><circle cx="11" cy="11" r="7"></circle><path d="m20 20-3.5-3.5"></path></svg
            >
            <input
              bind:this={campoBuscar}
              value={texto}
              oninput={alBuscar}
              onkeydown={alTeclearBusqueda}
              data-testid="baja-buscar"
              role="combobox"
              aria-expanded={listaAbierta}
              aria-controls="baja-resultados"
              aria-label="Producto"
              placeholder="Nombre o código"
              autocomplete="off"
              spellcheck="false"
              class="sin-aro min-w-0 flex-1 border-0 bg-transparent text-[1.25em] text-tinta outline-0"
            />
          </label>
          {#if listaAbierta}
            <div
              id="baja-resultados"
              role="listbox"
              aria-label="Resultados"
              class="absolute top-[4.5em] right-0 left-0 z-10 rounded-[0.75em] border border-borde bg-white p-[0.375em] shadow-[0_8px_24px_rgba(32,37,31,0.18)]"
            >
              {#each resultados as f, i (f.productoId)}
                <button
                  type="button"
                  role="option"
                  tabindex="-1"
                  aria-selected={i === activo}
                  data-testid="baja-resultado"
                  class="flex h-[2.8235em] w-full items-center justify-between gap-[0.75em] rounded-[0.5em] px-[0.75em] text-left text-[1.0625em] {i === activo ? 'bg-seleccion font-bold' : 'hover:bg-fondo'}"
                  onmousedown={(ev) => ev.preventDefault()}
                  onclick={() => elegirFila(f)}
                >
                  <span class="min-w-0 truncate">{f.nombre}</span>
                  {#if f.codigo}<span class="shrink-0 text-[0.8235em] font-semibold text-tinta-2 tabular-nums">{f.codigo}</span>{/if}
                </button>
              {/each}
            </div>
          {/if}
        </div>
      {:else}
        <div class="flex h-[4em] shrink-0 items-center gap-[0.75em] rounded-[0.75em] border-2 border-foco bg-seleccion pr-[0.5em] pl-[1em]" data-testid="baja-elegido">
          <span class="min-w-0 flex-1 truncate text-[1.125em] font-bold text-info-texto">{elegido.nombre}</span>
          <button
            type="button"
            tabindex="-1"
            class="h-[3.1429em] rounded-[0.5714em] border border-borde bg-white px-[1em] text-[0.875em] font-semibold text-tinta hover:bg-fondo"
            data-testid="baja-cambiar"
            disabled={enviando}
            onmousedown={(ev) => ev.preventDefault()}
            onclick={cambiar}>Cambiar</button
          >
        </div>
      {/if}

      <Segmentado opciones={TIPOS_BAJA} elegido={tipo} onElegir={(t) => (tipo = t)} etiqueta="Tipo de baja" testid="baja-tipo" deshabilitado={enviando} />

      <CampoGrande
        id="baja-cantidad"
        etiqueta={pesable ? 'Gramos' : 'Cantidad'}
        valor={formatearCantidadEntrada(entrada, pesable)}
        onInput={alEditarCantidad}
        unidad={pesable ? 'g' : undefined}
        inputmode="numeric"
        bind:campo={campoCantidad}
        testid="baja-cantidad"
        invalido={errorCantidad !== null}
        describedby="baja-cantidad-error"
        deshabilitado={enviando}
      />
      {#if errorCantidad}
        <span id="baja-cantidad-error" class="-mt-[0.375em] shrink-0 text-[0.875em] font-semibold text-error-texto" data-testid="baja-cantidad-error">✕ {errorCantidad}</span>
      {/if}

      <span class="shrink-0 {ETIQUETA}">Motivo</span>
      <div class="-mt-[0.375em] shrink-0">
        <Pildoras opciones={MOTIVOS_RAPIDOS} elegido={motivoId} onElegir={elegirMotivo} etiqueta="Motivo" testid="baja-motivo" deshabilitado={enviando} />
      </div>
      {#if motivoId === 'otro'}
        <span
          class="flex h-[3.5em] shrink-0 items-center rounded-[0.625em] border-2 px-[0.875em] {errorMotivo ? 'border-error' : 'border-borde-fuerte focus-within:border-foco'}"
        >
          <input
            bind:this={campoOtro}
            value={otro}
            oninput={alEditarOtro}
            data-testid="baja-motivo-texto"
            aria-label="Motivo"
            aria-invalid={errorMotivo ? 'true' : undefined}
            aria-describedby={errorMotivo ? 'baja-motivo-error' : undefined}
            placeholder="Escribí el motivo"
            maxlength={MAX_MOTIVO}
            autocomplete="off"
            disabled={enviando}
            class="sin-aro w-full border-0 bg-transparent text-[1.0625em] text-tinta outline-0"
          />
        </span>
      {/if}
      {#if errorMotivo}
        <span id="baja-motivo-error" class="-mt-[0.375em] shrink-0 text-[0.875em] font-semibold text-error" data-testid="baja-motivo-error">✕ {errorMotivo}</span>
      {/if}
    </div>
    <div class="w-[16.5em] shrink-0 [&>div]:h-full">
      <TecladoNumerico onTecla={teclaNumerica} deshabilitado={enviando} testid="baja-teclado" variante="cuenta" />
    </div>
  </div>

  {#snippet pie()}
    <button
      type="button"
      tabindex="-1"
      class="boton-primario disabled:bg-superficie-2 disabled:text-tinta-3 disabled:opacity-100"
      data-testid="baja-confirmar"
      disabled={!puede || enviando}
      onmousedown={(ev) => ev.preventDefault()}
      onclick={() => void confirmar()}>{etiquetaBoton}</button
    >
  {/snippet}
</MarcoModal>
