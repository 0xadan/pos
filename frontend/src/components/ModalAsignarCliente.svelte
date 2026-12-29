<script lang="ts">
  // «Cliente de la venta» (W; RF-21, RF-71, RN-15; plan T-PC1-15), lienzo C-Cliente: buscador (nombre, DNI/CUIT o
  // teléfono: GET /api/clientes?q=), filas con límite de fiado y «Debe $X» / «Al día» (deudores primero, decisión 9),
  // el aviso de deuda vencida del elegido, el alta rápida «Cliente nuevo» con «Crear y asignar» y el pie «Vender sin
  // cliente» / «Asignar a <nombre>». El lector se ignora. ↑/↓ eligen, Enter o clic asignan, Esc / Alt+V cierran.
  import { onMount } from 'svelte'
  import { mensajeError } from '../lib/api'
  import { crearClienteClientesApi, type Cliente } from '../lib/clientesApi'
  import { filaInicial, textoAvisoVencido } from '../lib/clientesVista'
  import { formatearPantalla } from '../lib/dinero'
  import { exactoPrimero, insigniaCliente, ordenarDeudoresPrimero, ordenarPorNombre } from '../lib/iniciales'
  import { crearGuardaRafaga } from '../lib/rafaga'
  import { api } from '../stores/sesion.svelte'
  import Aviso from './base/Aviso.svelte'
  import { esDeRafaga } from '../teclado/lectorDom'
  import Boton from './base/Boton.svelte'
  import Buscador from './base/Buscador.svelte'
  import Campo from './base/Campo.svelte'
  import EstadoVacio from './base/EstadoVacio.svelte'
  import Icono from './base/Icono.svelte'
  import Ventana from './base/Ventana.svelte'
  import ErrorCarga from './base/ErrorCarga.svelte'
  import Cargando from './base/Cargando.svelte'

  let {
    clienteActualId = null,
    sinMarcar = false,
    enviando = false,
    error = null,
    onAsignar,
    onCerrar,
  }: {
    clienteActualId?: number | null
    /** Abierto desde el cobro con fiado: sin texto no trae ninguna fila marcada. */
    sinMarcar?: boolean
    enviando?: boolean
    error?: string | null
    onAsignar: (clienteId: number | null) => void
    onCerrar: () => void
  } = $props()

  const clientesApi = crearClienteClientesApi(api)

  let campoBuscar: HTMLInputElement | undefined = $state()
  let campoNuevoNombre: HTMLInputElement | undefined = $state()
  let lista: HTMLDivElement | undefined = $state()

  let texto = $state('')
  let clientes = $state<Cliente[]>([])
  let seleccion = $state(-1)
  let cargando = $state(false)
  let errorLocal = $state<string | null>(null)
  /** La lista no se pudo leer: va en su lugar, con «Reintentar». */
  let errorCarga = $state<string | null>(null)
  /** Falta el nombre del alta: se dice en su campo. */
  let errorNombre = $state<string | null>(null)
  /** El nombre del alta lo puso la búsqueda sin coincidencias, no el cajero. */
  let nombreSugerido = false
  let secuencia = 0
  let promesaVuelo: Promise<void> | null = null
  /** La ventana ya se cerró: un Enter que quedó esperando la búsqueda no asigna (N-11). */
  let cerrada = false

  // Alta de cliente dentro de la ventana.
  let formAlta: HTMLDivElement | undefined = $state()
  let nuevoNombre = $state('')
  let nuevoTelefono = $state('')
  let guardandoNuevo = $state(false)

  // RN-15: una ráfaga del lector en el alta (nombre o teléfono) se deshace, con el error que había.
  const guarda = crearGuardaRafaga<{ nombre: string; telefono: string; error: string | null; errorNombre: string | null }>({
    capturar: () => ({ nombre: nuevoNombre, telefono: nuevoTelefono, error: errorLocal, errorNombre }),
    aplicar: (p) => {
      nuevoNombre = p.nombre
      nuevoTelefono = p.telefono
      errorLocal = p.error
      errorNombre = p.errorNombre
    },
    esDeRafaga,
  })

  const errorVisible = $derived(errorLocal ?? error)
  const elegido = $derived(seleccion >= 0 && seleccion < clientes.length ? clientes[seleccion] : null)

  /** C-Cliente: arriba quien tiene deuda vencida; el resto conserva su orden. */
  function vencidosPrimero(lista: Cliente[]): Cliente[] {
    const vencido = (c: Cliente): boolean => textoAvisoVencido(c.antiguedad, c.saldoCentavos) !== null
    return [...lista.filter(vencido), ...lista.filter((c) => !vencido(c))]
  }

  /** «dd/MM» desde cuándo está vencida; «—» mientras el backend no lo mande. */
  function desdeVencido(c: Cliente): string {
    const d = c.antiguedad?.vencidoDesde
    return d ? `${d.slice(8, 10)}/${d.slice(5, 7)}` : '—'
  }

  function cargar(q: string, elegirId: number | null = null): Promise<void> {
    const mia = ++secuencia
    cargando = true
    errorLocal = null
    errorCarga = null
    const p = (async () => {
      try {
        const encontrados = await clientesApi.listar({ q: q.trim() || undefined })
        const res = exactoPrimero(vencidosPrimero(ordenarDeudoresPrimero(ordenarPorNombre(encontrados))), q)
        if (mia !== secuencia) return
        clientes = res
        const preferido = elegirId ?? (q.trim() === '' ? clienteActualId : null)
        const idx = preferido === null ? -1 : res.findIndex((c) => c.id === preferido)
        seleccion = filaInicial({ cantidad: res.length, preferida: idx, buscando: q.trim() !== '', sinMarcar })
        // Sin coincidencias, el nombre buscado ya queda en el alta (no un teléfono ni un DNI).
        const sugerencia = res.length === 0 && /\p{L}/u.test(q) ? q.trim() : ''
        if (nombreSugerido || (nuevoNombre === '' && sugerencia !== '')) {
          nuevoNombre = sugerencia
          nombreSugerido = sugerencia !== ''
        }
      } catch (e) {
        if (mia !== secuencia) return
        clientes = []
        seleccion = -1
        errorCarga = mensajeError(e)
      } finally {
        if (mia === secuencia) cargando = false
      }
    })()
    promesaVuelo = p
    void p.finally(() => {
      if (promesaVuelo === p) promesaVuelo = null
    })
    return p
  }

  onMount(() => {
    const previo = document.activeElement instanceof HTMLElement ? document.activeElement : null
    campoBuscar?.focus()
    void cargar('')
    return () => {
      cerrada = true
      if (previo?.isConnected && document.activeElement === document.body) previo.focus()
    }
  })

  const enAlta = (): boolean => formAlta?.contains(document.activeElement) === true

  $effect(() => {
    void error
    void errorLocal
    void enviando
    if (enAlta()) return
    if (document.activeElement !== campoBuscar) campoBuscar?.focus()
  })

  $effect(() => {
    if (seleccion < 0 || !lista) return
    const el = lista.querySelectorAll('[data-testid="cliente-opcion"]')[seleccion] as HTMLElement | undefined
    el?.scrollIntoView?.({ block: 'nearest' })
  })

  function retenerFoco(ev: Event): void {
    const t = ev.target
    if (!(t instanceof HTMLInputElement)) ev.preventDefault()
  }

  function alEscribir(ev: Event): void {
    const val = (ev.currentTarget as HTMLInputElement).value
    if (val === texto) return
    texto = val
    void cargar(val)
  }

  export function moverSeleccion(delta: -1 | 1): void {
    if (clientes.length === 0) {
      seleccion = -1
      return
    }
    if (seleccion < 0 || seleccion >= clientes.length) {
      seleccion = 0
      return
    }
    seleccion = Math.max(0, Math.min(clientes.length - 1, seleccion + delta))
  }

  /** Esc / Alt+V mientras guarda se ignora: el cliente se asigna al terminar. */
  export function volver(): boolean {
    return guardandoNuevo
  }

  async function guardarNuevo(): Promise<void> {
    if (guardandoNuevo || enviando) return
    const nombre = nuevoNombre.trim()
    if (nombre === '') {
      errorNombre = 'Escribí el nombre del cliente.'
      campoNuevoNombre?.focus()
      return
    }
    guardandoNuevo = true
    errorLocal = null
    errorNombre = null
    try {
      // Sin límite: el backend pone el de fiado por defecto (ADR 0087).
      const c = await clientesApi.crear({ nombre, telefono: nuevoTelefono.trim() || null })
      nuevoNombre = ''
      nuevoTelefono = ''
      texto = c.nombre
      await cargar(c.nombre, c.id)
      onAsignar(c.id)
    } catch (e) {
      errorLocal = mensajeError(e)
    } finally {
      guardandoNuevo = false
    }
  }

  export async function confirmar(): Promise<void> {
    if (enviando) return
    // Enter con el cursor en el alta crea el cliente.
    if (enAlta()) {
      await guardarNuevo()
      return
    }
    if (promesaVuelo !== null) await promesaVuelo
    // Mientras esperaba la búsqueda, la ventana se cerró (Esc, Volver): ya no se asigna a nadie (N-11).
    if (cerrada) return
    const c = seleccion >= 0 && seleccion < clientes.length ? clientes[seleccion] : null
    if (c === null) {
      errorLocal = 'Elegí un cliente de la lista.'
      return
    }
    errorLocal = null
    onAsignar(c.id)
  }

  const TONOS = {
    deuda: { clase: 'text-atencion', icono: 'atencion' },
    superado: { clase: 'text-error', icono: 'atencion' },
    al_dia: { clase: 'text-listo', icono: 'listo' },
  } as const

  const textoLimite = (centavos: number): string => (centavos > 0 ? `Límite ${formatearPantalla(centavos)}` : 'Fiado sin tope')

  function alEditarNuevo(ev: Event, campo: 'nombre' | 'telefono'): void {
    const v = (ev.currentTarget as HTMLInputElement).value
    if (guarda.restaurarSi(ev, (p) => v === p[campo])) return
    if (campo === 'nombre') {
      nuevoNombre = v
      nombreSugerido = false
      errorNombre = null
    } else nuevoTelefono = v
    errorLocal = null
  }
</script>

<Ventana
  titulo="Cliente de la venta"
  {onCerrar}
  idTitulo="titulo-asignar-cliente"
  tamano="max-w-150"
  cerrarDeshabilitado={enviando}
  testid="modal-cliente"
  alinearPie="libre"
  onkeydown={(ev) => guarda.alTeclear(ev)}
>
  <!-- svelte-ignore a11y_no_static_element_interactions -->
  <div class="flex min-h-0 flex-col gap-3" onmousedown={retenerFoco}>
    <Buscador
      id="campo-buscar-cliente"
      etiqueta="Buscar cliente"
      placeholder="Buscá por nombre o teléfono"
      class="h-9.5! shrink-0"
      value={texto}
      oninput={alEscribir}
      bind:elemento={campoBuscar}
    />

    {#if errorVisible}
      <Aviso tipo="error" rol="alert" titulo={errorVisible} />
    {/if}

    {#if errorCarga !== null}
      <ErrorCarga sinFoco mensaje={errorCarga} testid="clientes-error-carga" onReintentar={() => void cargar(texto)} />
    {:else if cargando && clientes.length === 0}
      <Cargando texto="Cargando clientes…" class="py-4 text-center text-control" />
    {:else if clientes.length === 0}
      <!-- Sin buscar nada, la lista vacía es «todavía no hay»; «no coinciden» solo con algo escrito. -->
      {#if texto.trim() === ''}
        <EstadoVacio titulo="Todavía no hay clientes." texto="Creá el primero con «Crear y asignar»." testid="clientes-vacio" />
      {:else}
        <EstadoVacio titulo="No hay clientes que coincidan." texto="Probá con otro nombre o teléfono." testid="clientes-sin-coincidencias" />
      {/if}
    {:else}
      <div bind:this={lista} class="max-h-55 min-h-11.5 overflow-y-auto rounded-control border border-linea" role="listbox" aria-label="Clientes disponibles">
        {#each clientes as c, i (c.id)}
          {@const marcada = i === seleccion}
          {@const ins = insigniaCliente(c)}
          {@const vencido = textoAvisoVencido(c.antiguedad, c.saldoCentavos)}
          {@const tono = vencido !== null ? TONOS.superado : TONOS[ins.tono]}
          <div
            data-testid="cliente-opcion"
            role="option"
            aria-selected={marcada}
            tabindex="-1"
            class="flex h-11.5 cursor-pointer items-center gap-2.5 border-b border-linea-renglon px-3 last:border-b-0 {marcada
              ? 'bg-azul-claro shadow-[inset_4px_0_0_var(--color-azul)]'
              : 'hover:bg-azul-muy-claro'}"
            onclick={() => {
              seleccion = i
              if (!enviando) onAsignar(c.id)
            }}
            onkeydown={() => {}}
          >
            <span class="flex min-w-0 flex-1 flex-col">
              <span class="truncate font-bold">{c.nombre}</span>
              <span class="truncate text-minimo text-tinta-suave tabular-nums">{textoLimite(c.limiteCentavos)}</span>
            </span>
            <span class="flex shrink-0 items-center gap-1 text-detalle font-bold tabular-nums {tono.clase}">
              <Icono nombre={tono.icono} tamano={14} />{ins.texto.replace('✓ ', '')}{#if vencido !== null && c.antiguedad !== null}<span data-testid="insignia-vencido">· {formatearPantalla(c.antiguedad.vencidoCentavos)} vencido</span>{/if}
            </span>
          </div>
        {/each}
      </div>
    {/if}

    {#if elegido?.antiguedad && textoAvisoVencido(elegido.antiguedad, elegido.saldoCentavos) !== null}
      <Aviso
        tipo="atencion"
        titulo="{elegido.nombre.split(' ')[0]} tiene {formatearPantalla(elegido.antiguedad.vencidoCentavos)} vencidos desde el {desdeVencido(elegido)}."
        texto="Podés venderle igual."
        testid="cliente-aviso-vencido"
      />
    {/if}

    <div bind:this={formAlta} class="flex items-end gap-2.5 rounded-control border border-dashed border-borde-control px-3 py-2.5" data-testid="cliente-alta">
      <Campo
        id="cliente-nuevo-nombre"
        rotulo="Cliente nuevo: nombre"
        class="flex-2"
        value={nuevoNombre}
        oninput={(ev) => alEditarNuevo(ev, 'nombre')}
        disabled={guardandoNuevo}
        error={errorNombre ?? undefined}
        bind:elemento={campoNuevoNombre}
      />
      <Campo
        id="cliente-nuevo-telefono"
        rotulo="Teléfono"
        class="flex-1"
        type="tel"
        inputmode="tel"
        value={nuevoTelefono}
        oninput={(ev) => alEditarNuevo(ev, 'telefono')}
        disabled={guardandoNuevo}
      />
      <Boton tamano="encabezado" sinFoco icono="mas" disabled={guardandoNuevo || enviando} onclick={() => void guardarNuevo()}
        >{guardandoNuevo ? 'Guardando…' : 'Crear y asignar'}</Boton
      >
    </div>
  </div>

  {#snippet pie()}
    <Boton variante="fantasma" sinFoco disabled={enviando} onclick={() => (clienteActualId === null ? onCerrar() : onAsignar(null))}>Vender sin cliente</Boton>
    <div class="flex-1"></div>
    <Boton sinFoco disabled={enviando} onclick={onCerrar}>Volver</Boton>
    <Boton variante="principal" sinFoco icono="listo" disabled={enviando || elegido === null} onclick={() => void confirmar()}
      >{enviando ? 'Asignando…' : elegido ? `Asignar a ${elegido.nombre}` : 'Asignar'}</Boton
    >
  {/snippet}
</Ventana>
