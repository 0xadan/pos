<script lang="ts">
  // «Dar de baja mercadería» (I-Mermas; RF-51, CP-15, RN-15): el panel fijo de Informes › Mermas. Buscador por nombre o
  // código (consultor, que no exige turno); producto elegido con «Cambiar»; cantidad (unidades enteras) o gramos
  // (pesables); motivo («Otro» abre un campo de hasta 120). «Uso del local» se registra como consumo interno y los demás
  // como merma. Los errores del producto salen como aviso arriba; los de cantidad y motivo, bajo su campo. Al registrar
  // llama a `onHecha(baja)` y queda limpio.
  // Una lectura llega por `elegirPorCodigo` y elige o cambia el producto; con una etiqueta de balanza carga los gramos,
  // que quedan editables. Enter confirma y Esc limpia.
  import { onMount, tick } from 'svelte'
  import { esTeclaVolver, teclaUsada, usarTecla } from '../../teclado/volver'
  import { crearClienteBusqueda, mensajeConsultor, type FilaBusqueda } from '../../lib/busqueda'
  import { crearClienteMermas, type BajaMerma, type VistaPreviaBaja } from '../../lib/mermasApi'
  import {
    cantidadMilesimas,
    crearBajaSinRepetir,
    crearBusquedaBaja,
    entradaCantidad,
    kilosDeEtiqueta,
    MAX_MOTIVO,
    MENSAJE_MOTIVO_VACIO,
    motivoElegido,
    MOTIVOS_RAPIDOS,
    puedeDarDeBaja,
    textoCantidad,
    resultadosBaja,
    TEXTO_BOTON_BAJA,
    tipoDeMotivo,
    ubicarError,
    type IdMotivo,
  } from '../../lib/mermasVista'
  import { formatearPantalla } from '../../lib/dinero'
  import { api } from '../../stores/sesion.svelte'
  import Aviso from '../base/Aviso.svelte'
  import Boton from '../base/Boton.svelte'
  import Buscador from '../base/Buscador.svelte'
  import Campo from '../base/Campo.svelte'
  import Circulos from '../base/Circulos.svelte'
  import Panel from '../base/Panel.svelte'

  interface Props {
    /** Baja registrada (201): el listado se recarga con `baja.id` destacado. */
    onHecha: (baja: BajaMerma) => void
    /** El Cajero no ve lo que se pierde al costo (RN-24). */
    sinCostos?: boolean
    /** Clientes de la API; solo se inyectan en pruebas. */
    cliente?: ReturnType<typeof crearClienteMermas>
    busqueda?: ReturnType<typeof crearClienteBusqueda>
  }
  let { onHecha, sinCostos = false, cliente = crearClienteMermas(api), busqueda = crearClienteBusqueda(api) }: Props = $props()

  interface Elegido {
    productoId: number
    nombre: string
    pesable: boolean
  }

  let campoBuscar: HTMLInputElement | undefined = $state()
  let campoCantidad: HTMLInputElement | undefined = $state()
  let campoOtro: HTMLInputElement | undefined = $state()

  let texto = $state('')
  let resultados = $state<FilaBusqueda[]>([])
  let activo = $state(0)
  let elegido = $state<Elegido | null>(null)
  let entrada = $state('')
  let motivoId = $state<IdMotivo | null>(null)
  let otro = $state('')
  let aviso = $state<string | null>(null)
  let errorCantidad = $state<string | null>(null)
  let errorMotivo = $state<string | null>(null)
  let enviando = $state(false)
  /** Hay una lectura sin respuesta: hasta que llegue, lo elegido puede ser el producto anterior (RN-15). */
  let leyendo = $state(false)
  // svelte-ignore state_referenced_locally
  const darDeBaja = crearBajaSinRepetir(cliente)

  const pesable = $derived(elegido?.pesable ?? false)
  const milesimas = $derived(cantidadMilesimas(entrada, pesable))
  const puede = $derived(puedeDarDeBaja({ productoId: elegido?.productoId ?? null, milesimas, motivoId }))
  const listaAbierta = $derived(elegido === null && resultados.length > 0)

  // Stock y pérdida de lo elegido: lo calcula el backend; mientras no exista la ruta, quedan en «—».
  let previa = $state<VistaPreviaBaja | null>(null)
  let previaN = 0
  $effect(() => {
    const id = elegido?.productoId
    const m = milesimas
    const n = ++previaN
    previa = null
    if (id === undefined || cliente.vistaPrevia === undefined) return
    cliente.vistaPrevia(id, m).then(
      (r) => {
        if (n === previaN) previa = r
      },
      () => {},
    )
  })
  const enUnidad = (m: number | null | undefined): string => (m === null || m === undefined ? '—' : textoCantidad(m, pesable))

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

  function alBuscar(ev: Event): void {
    texto = (ev.currentTarget as HTMLInputElement).value
    aviso = null
    // Escribir sobre el elegido lo suelta y vuelve a buscar.
    if (elegido !== null) {
      elegido = null
      entrada = ''
      errorCantidad = null
    }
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
    el.value = entrada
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

  function limpiar(): void {
    buscador.cancelar()
    lecturaN++
    leyendo = false
    texto = ''
    resultados = []
    elegido = null
    entrada = ''
    motivoId = null
    otro = ''
    aviso = null
    errorCantidad = null
    errorMotivo = null
  }

  /** Esc: limpia el formulario (no mientras se registra). */
  export function volver(): void {
    if (enviando) return
    limpiar()
    void tick().then(() => campoBuscar?.focus())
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
    leyendo = true
    try {
      const p = await cliente.consultarCodigo(codigo)
      if (n !== lecturaN) return true
      if (p.tipo === 'PRECIO_LIBRE') {
        aviso = 'Ese producto no se puede dar de baja: es de precio libre.'
        return false
      }
      elegir({ productoId: p.productoId, nombre: p.nombre, pesable: p.tipo === 'PESABLE' })
      if (p.tipo === 'PESABLE' && p.gramosEtiquetaMilesimas !== null) entrada = kilosDeEtiqueta(p.gramosEtiquetaMilesimas)
      return true
    } catch (e) {
      if (n !== lecturaN) return true
      aviso = mensajeConsultor(e)
      return false
    } finally {
      if (n === lecturaN) leyendo = false
    }
  }

  /** Enter (lo reparte la caja): elige el resultado marcado; con producto, registra la baja. */
  export async function confirmar(): Promise<void> {
    if (enviando || leyendo) return
    if (elegido === null) {
      if (listaAbierta) elegirFila(resultados[activo])
      else aviso = 'Elegí un producto.'
      return
    }
    if (milesimas === null) {
      errorCantidad = pesable ? 'Ingresá un peso mayor a cero, como 1,250.' : 'Ingresá una cantidad entera mayor a cero.'
      return
    }
    const motivo = motivoElegido(motivoId, otro)
    if (motivo === '') {
      errorMotivo = MENSAJE_MOTIVO_VACIO
      if (motivoId === 'otro') campoOtro?.focus()
      return
    }
    const foco = document.activeElement
    enviando = true
    aviso = null
    errorCantidad = null
    errorMotivo = null
    try {
      const baja = await darDeBaja({ productoId: elegido.productoId, tipo: tipoDeMotivo(motivoId), cantidadMilesimas: milesimas, motivo })
      limpiar()
      onHecha(baja)
      void tick().then(() => campoBuscar?.focus())
    } catch (e) {
      const u = ubicarError(e)
      if (u.campo === 'cantidad') errorCantidad = u.mensaje
      else if (u.campo === 'motivo') errorMotivo = u.mensaje
      else aviso = u.mensaje
    } finally {
      enviando = false
      // El botón apagado suelta el foco: sin devolverlo, Esc dejaba la pantalla en vez de limpiar el formulario.
      await tick()
      if (document.activeElement === document.body) (foco instanceof HTMLElement && foco !== document.body && foco.isConnected ? foco : campoBuscar)?.focus()
    }
  }

  function alTeclear(ev: KeyboardEvent): void {
    if (esTeclaVolver(ev)) {
      // Con el formulario vacío, Esc es de la pantalla: vuelve a la caja.
      if (teclaUsada(ev) || (texto === '' && elegido === null && entrada === '' && motivoId === null)) return
      usarTecla(ev)
      volver()
    } else if (ev.key === 'Enter' && !ev.repeat) {
      ev.preventDefault()
      void confirmar()
    }
  }

  onMount(() => {
    campoBuscar?.focus()
    return () => buscador.cancelar()
  })
</script>

<Panel titulo="Dar de baja mercadería" testid="baja-modal" class="min-h-0" claseCuerpo="flex min-h-0 flex-col overflow-y-auto p-3.5">
  <!-- Enter y Esc son del formulario: el que escucha es cada campo que está adentro. -->
  <div class="flex min-h-full flex-col gap-3" onkeydown={alTeclear} role="presentation">
    {#if aviso}<Aviso tipo="error" rol="alert" texto={aviso} testid="baja-aviso" />{/if}
    <div class="relative shrink-0" data-testid={elegido ? 'baja-elegido' : undefined}>
      <Buscador
        bind:elemento={campoBuscar}
        value={elegido ? elegido.nombre : texto}
        oninput={alBuscar}
        onkeydown={alTeclearBusqueda}
        onfocus={(ev) => ev.currentTarget.select()}
        data-testid="baja-buscar"
        role="combobox"
        aria-expanded={listaAbierta}
        aria-controls="baja-resultados"
        etiqueta="Producto"
        placeholder="Nombre o código"
        disabled={enviando}
      />
      {#if listaAbierta}
        <div id="baja-resultados" role="listbox" aria-label="Resultados" class="absolute top-full right-0 left-0 z-10 mt-1 rounded-control border border-borde-control bg-superficie p-1">
          {#each resultados as f, i (f.productoId)}
            <button
              type="button"
              role="option"
              tabindex="-1"
              aria-selected={i === activo}
              data-testid="baja-resultado"
              class="flex h-8.5 w-full cursor-pointer items-center justify-between gap-2 rounded-control border-0 px-2 text-left {i === activo ? 'bg-azul-claro font-bold' : 'bg-transparent hover:bg-azul-muy-claro'}"
              onmousedown={(ev) => ev.preventDefault()}
              onclick={() => elegirFila(f)}
            >
              <span class="min-w-0 truncate">{f.nombre}</span>
              {#if f.codigo}<span class="shrink-0 text-detalle text-tinta-suave">{f.codigo}</span>{/if}
            </button>
          {/each}
        </div>
      {/if}
    </div>

    <Campo
      id="baja-cantidad"
      data-testid="baja-cantidad"
      rotulo="Cantidad"
      value={entrada}
      oninput={alEditarCantidad}
      unidad={pesable ? 'kg' : elegido ? 'u.' : undefined}
      inputmode={pesable ? 'decimal' : 'numeric'}
      bind:elemento={campoCantidad}
      invalido={errorCantidad !== null}
      aria-describedby={errorCantidad ? 'baja-cantidad-error' : undefined}
      disabled={enviando}
    />
    {#if errorCantidad}
      <span id="baja-cantidad-error" role="alert" class="-mt-2 flex items-center gap-1 text-minimo font-semibold text-error" data-testid="baja-cantidad-error">{errorCantidad}</span>
    {/if}

    <Circulos opciones={MOTIVOS_RAPIDOS} elegido={motivoId} onElegir={elegirMotivo} rotulo="Motivo" testid="baja-motivo" deshabilitado={enviando} />
    {#if motivoId === 'otro'}
      <Campo
        bind:elemento={campoOtro}
        rotulo="Escribí el motivo"
        value={otro}
        oninput={alEditarOtro}
        data-testid="baja-motivo-texto"
        maxlength={MAX_MOTIVO}
        invalido={errorMotivo !== null}
        aria-describedby={errorMotivo ? 'baja-motivo-error' : undefined}
        disabled={enviando}
      />
    {/if}
    {#if errorMotivo}
      <span id="baja-motivo-error" role="alert" class="-mt-2 text-minimo font-semibold text-error" data-testid="baja-motivo-error">{errorMotivo}</span>
    {/if}

    <!-- Solo los renglones que tienen un número: sin control de stock no hay «Stock ahora» ni «Queda». -->
    {#if elegido}
      {@const conStock = typeof previa?.stockMilesimas === 'number'}
      {@const perdida = sinCostos ? null : (previa?.perdidaCentavos ?? null)}
      {#if conStock || perdida !== null}
        <dl class="m-0 shrink-0 rounded-control border border-linea text-texto *:border-b *:border-linea-renglon *:last:border-b-0" data-testid="baja-previa">
          {#if conStock}
            <div class="flex h-7.5 items-center justify-between px-3"><dt>Stock ahora</dt><dd class="m-0 font-bold">{enUnidad(previa?.stockMilesimas)}</dd></div>
            <div class="flex h-7.5 items-center justify-between px-3"><dt>Queda</dt><dd class="m-0 font-bold">{enUnidad(previa?.quedaMilesimas)}</dd></div>
          {/if}
          {#if perdida !== null}
            <div class="flex h-7.5 items-center justify-between px-3 font-bold"><dt>Se pierde (al costo)</dt><dd class="m-0 font-black">{formatearPantalla(perdida)}</dd></div>
          {/if}
        </dl>
      {/if}
    {/if}

    <span class="flex-1"></span>
    <Boton variante="peligro-lleno" tamano="grande" class="w-full" data-testid="baja-confirmar" ocupado={enviando} disabled={!puede || leyendo} onclick={() => void confirmar()}>{TEXTO_BOTON_BAJA}</Boton>
  </div>
</Panel>
