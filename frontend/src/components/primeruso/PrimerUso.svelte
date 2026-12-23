<script lang="ts">
  // Primer uso (lienzo 64be, PrimerUso/PrimerUsoCobros/PrimerUsoProductos): una sola pieza con hasta 5 pasos (hoy 4: el de la impresora está oculto, ver lib/pendientesGestion) (Tu local · Impresora
  // · Cobros · Usuarios · Productos) que aparece la primera vez que se abre el sistema (#/primer-uso/<paso>). Cada paso se
  // puede saltar; arriba se ve en cuál estás y cuáles ya hiciste. Reutiliza la API y los formularios de Configuración: lo que
  // se cambia se guarda con el PIN del Dueño (RN-21). Lo que el backend todavía no tiene avisa «Todavía no está disponible.».
  import { onMount, tick, untrack } from 'svelte'
  import { crearClienteConfiguracion, type Configuracion } from '../../lib/configuracionApi'
  import { crearClienteConfiguracionPaneles } from '../../lib/configuracionPanelesApi'
  import { crearClienteCobrosRecibidos } from '../../lib/cobrosRecibidos'
  import { crearClienteCobrosFacturacion } from '../../lib/cobrosFacturacion'
  import { crearAdminCuentas, crearClienteCuentas, type CuentaCobro, type CuitMonotributo } from '../../lib/cuentasApi'
  import { crearClienteMP } from '../../lib/cuentasMP'
  import { crearClienteOperador, type UsuarioLista } from '../../lib/operadorApi'
  import { crearClienteProductos } from '../../lib/productosApi'
  import { hrefGestion } from '../../lib/gestion'
  import { crearClientePrimerUso, hrefPaso, marcarPrimerUsoTerminado, mensajePendiente, pasoDe, pasosPrimerUso } from '../../lib/primerUso'
  import { PENDIENTE } from '../../lib/pendientesGestion'
  import { ruta, irA } from '../../stores/ruta.svelte'
  import { api } from '../../stores/sesion.svelte'
  import { mensajeDe, type PedirPin } from '../configuracion/comun'
  import ConexionMP from '../configuracion/ConexionMP.svelte'
  import CuentaEditar from '../configuracion/CuentaEditar.svelte'
  import Interruptor from '../configuracion/Interruptor.svelte'
  import ModalPIN from '../configuracion/ModalPIN.svelte'
  import UsuarioAlta from '../configuracion/UsuarioAlta.svelte'
  import AvisoGestion from '../gestion/AvisoGestion.svelte'

  const cliente = crearClienteConfiguracion(api)
  const paneles = crearClienteConfiguracionPaneles()
  const primerUso = crearClientePrimerUso()
  const admin = crearAdminCuentas(api)
  const cuentasApi = crearClienteCuentas(api)
  const productosApi = crearClienteProductos(api)
  const operadorApi = crearClienteOperador(api)
  const mp = crearClienteMP(api)
  const cobrosApi = crearClienteCobrosRecibidos(api)
  const facturacionApi = crearClienteCobrosFacturacion(api)

  // Los pasos sin backend no se ven y los demás se numeran sin huecos (lib/pendientesGestion).
  const pasos = pasosPrimerUso()
  const paso = $derived(pasoDe(ruta.partes, pasos.length))
  const textos = $derived(pasos[paso - 1])
  const clave = $derived(textos.clave)
  const ultimo = $derived(paso === pasos.length)

  let config = $state<Configuracion | null>(null)
  let cuits = $state<CuitMonotributo[]>([])
  let cuentas = $state<CuentaCobro[]>([])
  let usuarios = $state<UsuarioLista[]>([])
  let aviso = $state('')
  let pendiente = $state('')
  let ocupado = $state(false)

  // Lo que se edita (se guarda al seguir).
  let local = $state({ nombre_fantasia: '', direccion: '', telefono: '' })
  let impresion = $state<{ columnas: number; salioBien: boolean | null }>({ columnas: 48, salioBien: null })
  let medios = $state({ fiado: false, point: false })
  let impresoraEncontrada = $state<boolean | null>(null)
  let cargado = $state(false)

  let pedido = $state<{ accion: (pin: string) => Promise<unknown>; alTerminar: (r: { hecho: boolean; error?: unknown }) => void } | null>(null)
  let enCuenta = $state<{ origen: HTMLElement } | null>(null)
  let enMP = $state<{ id: number; origen: HTMLElement } | null>(null)
  let enCajero = $state<{ origen: HTMLElement } | null>(null)
  const cuentaMP = $derived(cuentas.find((c) => c.id === enMP?.id))
  const hayModal = $derived(pedido !== null || enCuenta !== null || enMP !== null || enCajero !== null)

  const pedirPin: PedirPin = (accion) =>
    new Promise((resolver, rechazar) => {
      pedido = {
        accion,
        alTerminar: (r) => {
          pedido = null
          if (r.error !== undefined) rechazar(r.error)
          else resolver(r.hecho)
        },
      }
    })

  const editables = $derived(new Set((config?.flags.catalogo ?? []).filter((f) => f.editable).map((f) => f.clave)))

  async function cargar(): Promise<void> {
    config = await cliente.obtener()
    const c = config.comercio.valores
    local = { nombre_fantasia: String(c.nombre_fantasia ?? ''), direccion: String(c.direccion ?? ''), telefono: String(c.telefono ?? '') }
    impresion.columnas = Number(config.impresora.valores.columnas ?? 48)
    const v = config.flags.valores
    medios = { fiado: v.fiado_enabled === true, point: Array.isArray(v.terminales) && (v.terminales as string[]).includes('mp_point') }
    cargado = true
  }

  async function cargarCuentas(): Promise<void> {
    if (!PENDIENTE.primerUsoConectarCuenta) return
    try {
      ;[cuits, cuentas] = await Promise.all([admin.listarCuits(), cuentasApi.listar({ incluirBajas: true })])
    } catch {
      /* sin permiso o sin conexión: el paso muestra «Conectar cuenta» igual y el error sale al tocarlo */
    }
  }

  async function cargarUsuarios(): Promise<void> {
    try {
      usuarios = (await operadorApi.listarUsuarios()).filter((u) => u.rol !== 'DUENO')
    } catch {
      usuarios = []
    }
  }

  onMount(() => {
    void (async () => {
      try {
        await cargar()
        await Promise.all([cargarCuentas(), cargarUsuarios()])
      } catch (e) {
        aviso = mensajeDe(e)
      }
    })()
  })

  // Al entrar al paso 2 se busca la impresora (todavía sin backend: se avisa y las pruebas siguen a mano).
  $effect(() => {
    if (clave !== 'impresora') return
    untrack(() => {
      impresoraEncontrada = null
      primerUso.buscarImpresora().then(
        (r) => (impresoraEncontrada = r.encontrada),
        () => (impresoraEncontrada = null),
      )
    })
  })

  async function guardar(nombre: 'comercio' | 'impresora' | 'flags', cambios: Record<string, unknown>): Promise<boolean> {
    const actual = config![nombre]
    const igual = Object.entries(cambios).every(([k, v]) => JSON.stringify(v) === JSON.stringify(actual.valores[k]))
    if (igual) return true
    const hecho = await pedirPin(async (pin) => {
      await cliente.guardar(nombre, { huella: actual.huella, valores: { ...actual.valores, ...cambios }, pin })
    })
    if (hecho) await cargar()
    return hecho
  }

  async function guardarPaso(): Promise<boolean> {
    if (!config) return true
    if (clave === 'local') return guardar('comercio', { ...local })
    if (clave === 'impresora' && impresion.salioBien === false) return guardar('impresora', { columnas: impresion.columnas })
    if (clave === 'cobros') {
      const v = config.flags.valores
      const base = Array.isArray(v.terminales) ? (v.terminales as string[]).filter((t) => t !== 'mp_point') : ['manual']
      if (base.length === 0) base.push('manual')
      const cambios: Record<string, unknown> = {}
      if (editables.has('fiado_enabled')) cambios.fiado_enabled = medios.fiado
      if (editables.has('terminales')) cambios.terminales = medios.point ? [...base, 'mp_point'] : base
      return guardar('flags', cambios)
    }
    return true
  }

  async function seguir(): Promise<void> {
    if (ocupado) return
    aviso = ''
    ocupado = true
    try {
      if (!(await guardarPaso())) return
      if (ultimo) await terminar()
      else irA(hrefPaso(paso + 1))
    } catch (e) {
      aviso = mensajeDe(e)
    } finally {
      ocupado = false
    }
  }

  async function terminar(): Promise<void> {
    marcarPrimerUsoTerminado()
    primerUso.terminar().catch(() => {})
    irA('#/')
  }

  function saltar(): void {
    if (ultimo) void terminar()
    else irA(hrefPaso(paso + 1))
  }

  async function pruebaPendiente(accion: () => Promise<unknown>): Promise<void> {
    pendiente = ''
    try {
      await accion()
    } catch (e) {
      pendiente = mensajePendiente(e)
    }
  }

  async function cerrar(set: () => void, origen?: HTMLElement): Promise<void> {
    set()
    await tick()
    origen?.focus()
  }

  const BOTON = 'boton-fila'
  const FILA = 'flex min-h-[3.875em] items-center gap-[1em] rounded-[0.75em] border border-borde bg-superficie px-[1em] py-[0.375em]'
  const OPCION = 'flex min-h-[4.75em] items-center gap-[0.875em] rounded-[0.75em] border bg-superficie px-[1em] py-[0.625em] text-left text-tinta no-underline'

  const estadoPasos = $derived(
    pasos.map((p, i) => ({ nombre: p.nombre, n: i + 1, hecho: i + 1 < paso, actual: i + 1 === paso })),
  )
</script>

<div class="flex h-screen min-h-0 flex-col bg-fondo text-tinta" inert={hayModal}>
  <header class="flex h-[3.75em] flex-none items-center gap-[0.75em] bg-marca px-[1.5em] text-white">
    <b class="text-[1.25em]">Primeros pasos</b>
  </header>
  <div class="flex min-h-0 flex-1 justify-center px-[1.5em] py-[1.75em]">
    <section aria-label={textos.titulo} class="flex w-[51.25em] max-w-full flex-col overflow-hidden rounded-[1.25em] border border-borde bg-superficie leading-[normal]" data-testid="primer-uso" data-paso={paso}>
      <ol aria-label="Pasos" class="m-0 flex flex-none list-none gap-[0.5em] border-b border-superficie-2 bg-suave px-[1.75em] py-[1em]">
        {#each estadoPasos as s (s.n)}
          <li aria-current={s.actual ? 'step' : undefined} class="flex min-w-0 flex-1 items-center gap-[0.5em]" data-testid="paso-{s.n}">
            <span
              aria-hidden="true"
              class="flex size-[2em] flex-none items-center justify-center rounded-full border-2 text-[0.875em] font-extrabold {s.hecho
                ? 'border-marca bg-marca text-white'
                : s.actual
                  ? 'border-marca bg-marca-tinte text-marca'
                  : 'border-borde-fuerte bg-superficie text-tinta-3'}">{s.hecho ? '✓' : s.n}</span
            >
            <span class="text-[0.875em] whitespace-nowrap {s.actual ? 'font-bold text-tinta' : 'font-medium text-tinta-2'}">{s.nombre}</span>
          </li>
        {/each}
      </ol>
      <div class="flex min-h-0 flex-1 flex-col gap-[1.125em] overflow-y-auto px-[1.75em] py-[1.5em]">
        <div>
          <h1 class="m-0 text-[1.625em] font-extrabold tracking-[-0.02em]">{textos.titulo}</h1>
          <p class="m-0 mt-[0.25em] text-tinta-2">{textos.bajada}</p>
        </div>
        {#if aviso}<AvisoGestion tono="aviso" texto={aviso} testid="primer-uso-aviso" onCerrar={() => (aviso = '')} />{/if}
        {#if pendiente}<AvisoGestion tono="aviso" texto={pendiente} testid="primer-uso-pendiente" onCerrar={() => (pendiente = '')} />{/if}

        {#if clave === 'local'}
          <div class="flex flex-col gap-[1em]">
            <label class="block min-w-0"
              ><span class="etiqueta-campo">Nombre del local</span>
              <input class="campo-gestion" placeholder="Ej.: Almacén La Esquina" data-testid="primer-nombre" bind:value={local.nombre_fantasia} /></label
            >
            <div class="grid grid-cols-[1.6fr_1fr] gap-[1em]">
              <label class="block min-w-0"
                ><span class="etiqueta-campo">Dirección</span>
                <input class="campo-gestion" placeholder="Calle y número, localidad" data-testid="primer-direccion" bind:value={local.direccion} /></label
              >
              <label class="block min-w-0"
                ><span class="etiqueta-campo">Teléfono</span>
                <input class="campo-gestion" inputmode="tel" placeholder="11 1234-5678" data-testid="primer-telefono" bind:value={local.telefono} /></label
              >
            </div>
          </div>
        {:else if clave === 'impresora'}
          <div class="flex flex-col gap-[0.625em]">
            {#if impresoraEncontrada}
              <div role="status" class="flex items-center gap-[0.75em] rounded-[0.75em] border border-exito bg-exito-fondo px-[1em] py-[0.875em] text-exito-texto">
                <span aria-hidden="true" class="flex size-[1.75em] flex-none items-center justify-center rounded-full bg-exito font-black text-white">✓</span>
                <b class="flex-1">Encontramos una impresora de tickets conectada.</b>
                <button type="button" class={BOTON} data-testid="primer-imprimir-prueba" onclick={() => void pruebaPendiente(() => paneles.imprimirPrueba())}>Imprimir prueba</button>
              </div>
            {:else}
              <div class={FILA}>
                <b class="flex-1">Ticket de prueba</b>
                <button type="button" class={BOTON} data-testid="primer-imprimir-prueba" onclick={() => void pruebaPendiente(() => paneles.imprimirPrueba())}>Imprimir prueba</button>
              </div>
            {/if}
            <div class={FILA}>
              <b class="flex-1">¿Salió bien el ticket de prueba?</b>
              <span class="flex gap-[0.5em]">
                <button
                  type="button"
                  class="{BOTON} {impresion.salioBien === true ? '!border-2 !border-marca !bg-marca-tinte !font-bold !text-marca' : ''}"
                  aria-pressed={impresion.salioBien === true}
                  onclick={() => (impresion.salioBien = true)}>✓ Sí</button
                >
                <button
                  type="button"
                  class="{BOTON} {impresion.salioBien === false ? '!border-2 !border-marca !bg-marca-tinte !font-bold !text-marca' : ''}"
                  aria-pressed={impresion.salioBien === false}
                  onclick={() => {
                    impresion.salioBien = false
                    impresion.columnas = 42
                  }}>Salió cortado</button
                >
              </span>
            </div>
            <div class={FILA}>
              <b class="flex-1">¿Tenés cajón de plata?</b>
              <button type="button" class={BOTON} data-testid="primer-abrir-cajon" onclick={() => void pruebaPendiente(() => pedirPin((pin) => paneles.abrirCajon(pin)))}>Abrir cajón</button>
            </div>
          </div>
        {:else if clave === 'cobros'}
          <div class="flex flex-col gap-[0.625em]">
            <div class={FILA}>
              <b class="flex-1">Efectivo</b>
              <Interruptor checked={true} disabled etiqueta="Efectivo" />
            </div>
            {#if PENDIENTE.primerUsoConectarCuenta}
              <div class={FILA}>
                <span class="min-w-0 flex-1">
                  <b class="block">Transferencia y QR</b>
                  {#if cuentas.filter((c) => c.activo).length > 0}<span class="text-[0.875em] text-tinta-2" data-testid="primer-cuentas">{cuentas.filter((c) => c.activo).length === 1 ? '1 cuenta conectada' : `${cuentas.filter((c) => c.activo).length} cuentas conectadas`}</span>{/if}
                </span>
                <button type="button" class="boton-gestion-primario !h-[2.75em]" data-testid="primer-conectar-cuenta" onclick={(ev) => (enCuenta = { origen: ev.currentTarget })}>Conectar cuenta</button>
              </div>
            {:else}
              <p class="m-0 text-[0.9375em] text-tinta-2" data-testid="primer-cuentas-despues">
                Las cuentas de cobro se cargan después en <a class="font-semibold text-marca" href="#/configuracion/cuentas-de-cobro" onclick={() => marcarPrimerUsoTerminado()}>Configuración › Cuentas de cobro</a>.
              </p>
            {/if}
            <div class={FILA}>
              <b class="flex-1">Tarjeta con Point</b>
              <Interruptor bind:checked={medios.point} disabled={!editables.has('terminales')} etiqueta="Tarjeta con Point" />
            </div>
            <div class={FILA}>
              <b class="flex-1">Fiado</b>
              <Interruptor bind:checked={medios.fiado} disabled={!editables.has('fiado_enabled')} etiqueta="Fiado" />
            </div>
          </div>
        {:else if clave === 'usuarios'}
          <div class="flex flex-col gap-[0.625em]">
            {#if PENDIENTE.primerUsoCrearPin}
              <div class={FILA}>
                <b class="flex-1">PIN del Dueño</b>
                <a class="boton-gestion-primario !h-[2.75em] no-underline" href="#/configuracion/pin" data-testid="primer-crear-pin">Crear PIN</a>
              </div>
            {/if}
            <span class="etiqueta-campo mt-[0.5em] mb-0">Cajeros</span>
            {#each usuarios as u (u.id)}
              <div class={FILA} data-testid="primer-cajero">
                <b class="flex-1">{u.nombre}</b>
                {#if PENDIENTE.usuariosPermisos}
                  <button type="button" class={BOTON} onclick={() => void pruebaPendiente(() => paneles.permisosCajero(u.id))}>Permisos</button>
                {/if}
              </div>
            {/each}
            <div class="flex">
              <button type="button" class="boton-gestion !h-[3.25em]" data-testid="primer-agregar-cajero" onclick={(ev) => (enCajero = { origen: ev.currentTarget })}>+ Agregar cajero</button>
            </div>
          </div>
        {:else}
          <div class="flex flex-col gap-[0.625em]">
            <a class="{OPCION} border-2 border-marca bg-marca-tinte" href={hrefGestion('productos')} data-testid="primer-escanear" onclick={() => marcarPrimerUsoTerminado()}>
              <b class="flex-1 text-[1.0625em]">Escanear los productos</b>
              <span class="rounded-full bg-marca px-[0.7em] py-[0.25em] text-[0.78em] font-bold whitespace-nowrap text-white">Lo más rápido</span>
              <span aria-hidden="true" class="text-[1.25em] text-tinta-2">›</span>
            </a>
            {#if PENDIENTE.primerUsoSubirLista}
              <label class="{OPCION} cursor-pointer border-borde">
                <b class="flex-1 text-[1.0625em]">Subir una lista o planilla</b>
                <span aria-hidden="true" class="text-[1.25em] text-tinta-2">›</span>
                <input
                  type="file"
                  class="sr-only"
                  data-testid="primer-subir-lista"
                  onchange={(ev) => {
                    const f = ev.currentTarget.files?.[0]
                    if (f) void pruebaPendiente(() => primerUso.subirLista(f))
                    ev.currentTarget.value = ''
                  }}
                />
              </label>
            {/if}
            <a class="{OPCION} border-borde" href={hrefGestion('compras', 'boleta')} data-testid="primer-boleta" onclick={() => marcarPrimerUsoTerminado()}>
              <b class="flex-1 text-[1.0625em]">Sacarle una foto a una boleta de compra</b>
              <span aria-hidden="true" class="text-[1.25em] text-tinta-2">›</span>
            </a>
          </div>
        {/if}
      </div>
      <footer class="flex h-[5.25em] flex-none items-center gap-[0.75em] border-t border-superficie-2 bg-suave px-[1.75em]">
        <button type="button" class="min-h-[2.75em] cursor-pointer border-0 bg-transparent text-[0.9375em] font-semibold text-tinta-2 underline underline-offset-4" data-testid="primer-saltar" onclick={saltar}
          >{ultimo ? 'Cargarlos después' : 'Saltar este paso'}</button
        >
        <span class="flex-1"></span>
        {#if paso > 1}
          <a class="boton-gestion !h-[3.5em] !text-[1.0625em] no-underline" href={hrefPaso(paso - 1)} data-testid="primer-atras">Atrás</a>
        {/if}
        <button type="button" class="boton-gestion-primario !h-[3.5em] min-w-[11.25em] !text-[1.1875em]" disabled={ocupado || !cargado} data-testid="primer-seguir" onclick={() => void seguir()}
          >{ultimo ? 'Abrir la caja' : 'Seguir'}</button
        >
      </footer>
    </section>
  </div>
</div>

{#if enCuenta}
  <div inert={pedido !== null}>
    <CuentaEditar
      cuenta={null}
      {cuits}
      {admin}
      recargar={cargarCuentas}
      {pedirPin}
      abrirMP={(id) => {
        const origen = enCuenta?.origen ?? (document.activeElement as HTMLElement)
        enCuenta = null
        enMP = { id, origen }
      }}
      {cobrosApi}
      {facturacionApi}
      rubros={() => productosApi.listarRubros(false)}
      onCerrar={() => void cerrar(() => (enCuenta = null), enCuenta?.origen)}
    />
  </div>
{/if}

{#if cuentaMP}
  <div inert={pedido !== null}>
    <ConexionMP {mp} cuenta={cuentaMP} recargar={cargarCuentas} {pedirPin} onCerrar={() => void cerrar(() => (enMP = null), enMP?.origen)} />
  </div>
{/if}

{#if enCajero}
  <div inert={pedido !== null}>
    <UsuarioAlta cliente={operadorApi} {pedirPin} alCrear={cargarUsuarios} onCerrar={() => void cerrar(() => (enCajero = null), enCajero?.origen)} />
  </div>
{/if}

{#if pedido}
  <ModalPIN accion={pedido.accion} alTerminar={pedido.alTerminar} />
{/if}
