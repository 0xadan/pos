<script lang="ts">
  // Primeros pasos (H-Primeros-pasos, H-Primeros-pasos-productos; ADR 0087), sin menú: Tu local · Cobros · Usuarios ·
  // Productos (#/primer-uso/<paso>). Cada paso se puede saltar. Reutiliza la API y las ventanas de Configuración: lo
  // que se cambia se guarda con el PIN del Dueño (RN-21).
  import { onMount } from 'svelte'
  import { crearClienteConfiguracion, type Configuracion } from '../../lib/configuracionApi'
  import { crearAdminCuentas, crearClienteCuentas, type CuentaCobro, type CuitMonotributo } from '../../lib/cuentasApi'
  import { crearClienteMP } from '../../lib/cuentasMP'
  import { crearClienteOperador, type UsuarioLista } from '../../lib/operadorApi'
  import { crearClientePrimerUso, hrefPaso, pasoDe, pasosPrimerUso, type ClavePaso, type EstadoPrimerUso, type ResultadoLista } from '../../lib/primerUso'
  import { hrefGestion } from '../../lib/gestion'
  import { irA, ruta } from '../../stores/ruta.svelte'
  import { api } from '../../stores/sesion.svelte'
  import Aviso from '../base/Aviso.svelte'
  import Boton from '../base/Boton.svelte'
  import Campo from '../base/Campo.svelte'
  import Estado from '../base/Estado.svelte'
  import Icono from '../base/Icono.svelte'
  import Ventana from '../base/Ventana.svelte'
  import { mensajeDe, type PedirPin } from '../configuracion/comun'
  import ConexionMP from '../configuracion/ConexionMP.svelte'
  import CuentaEditar from '../configuracion/CuentaEditar.svelte'
  import ModalPIN from '../configuracion/ModalPIN.svelte'
  import UsuarioAlta from '../configuracion/UsuarioAlta.svelte'
  import { memoria } from '../productos/importador/memoria'
  import AvisoLector from '../AvisoLector.svelte'
  import { crearAudioWeb } from '../../lib/audio'
  import { teclado } from '../../stores/teclado.svelte'
  import { UMBRAL_POR_DEFECTO_MS } from '../../teclado/lector'
  import { instalarLector } from '../../teclado/lectorDom'
  import { miles } from '../../lib/dinero'

  const cliente = crearClienteConfiguracion(api)
  const primerUso = crearClientePrimerUso(api)
  const admin = crearAdminCuentas(api)
  const cuentasApi = crearClienteCuentas(api)
  const operadorApi = crearClienteOperador(api)
  const mp = crearClienteMP(api)

  const pasos = pasosPrimerUso()
  const paso = $derived(pasoDe(ruta.partes, pasos.length))
  const textos = $derived(pasos[paso - 1]!)
  const clave = $derived(textos.clave)
  const ultimo = $derived(paso === pasos.length)

  let config = $state<Configuracion | null>(null)
  let cuits = $state<CuitMonotributo[]>([])
  let cuentas = $state<CuentaCobro[]>([])
  let usuarios = $state<UsuarioLista[]>([])
  let impresora = $state<boolean | null>(null)
  let pruebaEnviada = $state(false)
  let starpos = $state<EstadoPrimerUso['starpos']>(null)
  let lista = $state<(ResultadoLista & { archivo: string }) | null>(null)
  let verErrores = $state(false)
  let subiendo = $state(false)
  let aviso = $state('')
  let ocupado = $state(false)
  let saltados = $state<ClavePaso[]>([])
  let local = $state({ nombre_fantasia: '', direccion: '', telefono: '' })
  let archivoLista = $state<HTMLInputElement>()

  let pedido = $state<{ accion: (pin: string) => Promise<unknown>; alTerminar: (r: { hecho: boolean; error?: unknown }) => void } | null>(null)
  let enCuenta = $state<{ conectarDespues: boolean } | null>(null)
  let enMP = $state<number | null>(null)
  let enCajero = $state(false)
  const cuentaMP = $derived(cuentas.find((c) => c.id === enMP))
  const hayModal = $derived(pedido !== null || enCuenta !== null || enMP !== null || enCajero || verErrores)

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

  const nombreLocal = $derived(String(config?.comercio.valores.nombre_fantasia ?? '').trim() || 'Mi local')
  const fiado = $derived(config?.flags.valores.fiado_enabled === true)
  const fiadoEditable = $derived(config?.flags.catalogo.some((f) => f.clave === 'fiado_enabled' && f.editable) === true)
  const activas = $derived(cuentas.filter((c) => c.activo))
  const conMP = $derived(activas.some((c) => c.tieneToken))
  const conTarjeta = $derived(activas.some((c) => c.admiteTarjetaManual ?? (c.admiteTarjeta && !c.tieneToken)))

  async function cargar(): Promise<void> {
    config = await cliente.obtener()
    const c = config.comercio.valores
    local = { nombre_fantasia: String(c.nombre_fantasia ?? ''), direccion: String(c.direccion ?? ''), telefono: String(c.telefono ?? '') }
  }

  async function cargarCuentas(): Promise<void> {
    try {
      ;[cuits, cuentas] = await Promise.all([admin.listarCuits(), cuentasApi.listar({ incluirBajas: true })])
    } catch {
      /* sin permiso o sin conexión: las filas quedan para conectar y el error sale al tocarlas */
    }
  }

  async function cargarUsuarios(): Promise<void> {
    try {
      usuarios = (await operadorApi.listarUsuarios()).filter((u) => u.rol !== 'DUENO')
    } catch {
      usuarios = []
    }
  }

  const audio = crearAudioWeb()
  let avisoLector = $state<{ texto: string; marca: number } | null>(null)
  let marcaAviso = 0

  onMount(() => {
    void cargar().catch((e: unknown) => (aviso = mensajeDe(e)))
    void cargarCuentas()
    void cargarUsuarios()
    void primerUso.estado().then(
      (e) => ([starpos, saltados] = [e.starpos, e.saltados]),
      () => {},
    )
    // El lector se ignora con sonido de error (RN-15; auditoría 2026-12-26, N-03): acá se pide el PIN del Dueño y una
    // lectura no se manda como PIN.
    if (teclado.estado.config === null) void teclado.cargar()
    return instalarLector<null>({
      umbralMs: () => teclado.estado.config?.lectorUmbralMs ?? UMBRAL_POR_DEFECTO_MS,
      contexto: () => null,
      alLeer: () => {
        audio.error()
        avisoLector = { texto: 'En esta pantalla no se puede escanear.', marca: ++marcaAviso }
      },
    })
  })

  // En «Cobros» se busca la impresora.
  $effect(() => {
    if (clave !== 'cobros') return
    impresora = null
    pruebaEnviada = false
    void primerUso.buscarImpresora().then(
      (hay) => (impresora = hay),
      () => (impresora = null),
    )
  })

  async function intentar(accion: () => Promise<void>): Promise<void> {
    if (ocupado) return
    aviso = ''
    ocupado = true
    try {
      await accion()
    } catch (e) {
      aviso = mensajeDe(e)
    } finally {
      ocupado = false
    }
  }

  async function guardar(nombre: 'comercio' | 'flags', cambios: Record<string, unknown>): Promise<boolean> {
    const actual = config![nombre]
    if (Object.entries(cambios).every(([k, v]) => JSON.stringify(v) === JSON.stringify(actual.valores[k]))) return true
    const hecho = await pedirPin(async (pin) => {
      await cliente.guardar(nombre, { huella: actual.huella, valores: { ...actual.valores, ...cambios }, pin })
    })
    if (hecho) await cargar()
    return hecho
  }

  async function terminar(destino = '#/'): Promise<void> {
    // Se espera a que quede anotado: la caja, al abrirse, vuelve a preguntar si la guía terminó.
    await primerUso.terminar($state.snapshot(saltados)).catch(() => {})
    irA(destino)
  }

  /** Vuelve al resumen de la importación, con lo que no entró y lo que hay que revisar. */
  function revisarStarPOS(): void {
    memoria.resumen = memoria.ultima
    void terminar(hrefGestion('productos', 'balanza'))
  }

  function avanzar(): Promise<void> {
    return intentar(async () => {
      if (clave === 'local' && config && !(await guardar('comercio', { ...local }))) return
      saltados = saltados.filter((c) => c !== clave)
      if (ultimo) await terminar()
      else irA(hrefPaso(paso + 1))
    })
  }

  function saltar(): void {
    saltados = [...saltados.filter((c) => c !== clave), clave]
    irA(hrefPaso(paso + 1))
  }

  function conectarMP(): void {
    const sinClave = activas.find((c) => c.admiteQr && !c.tieneToken)
    if (sinClave) enMP = sinClave.id
    else enCuenta = { conectarDespues: true }
  }

  let antes: number[] = []
  $effect(() => {
    if (enCuenta === null) antes = cuentas.map((c) => c.id)
  })
  function cerrarCuenta(): void {
    const conectar = enCuenta?.conectarDespues === true
    const nueva = cuentas.find((c) => !antes.includes(c.id))
    enCuenta = null
    if (conectar && nueva) enMP = nueva.id
  }

  function subir(ev: Event & { currentTarget: HTMLInputElement }): void {
    const f = ev.currentTarget.files?.[0]
    ev.currentTarget.value = ''
    if (!f) return
    aviso = ''
    lista = null
    subiendo = true
    void primerUso
      .subirLista(f)
      .then(
        (r) => (lista = { ...r, archivo: f.name }),
        (e: unknown) => (aviso = mensajeDe(e)),
      )
      .finally(() => (subiendo = false))
  }

  const FILA = 'flex items-center gap-3 rounded-bloque border border-linea px-3 py-2.5'
  const TARJETA = 'flex flex-col gap-2 rounded-bloque border border-linea p-3.5'
  const hecho = (n: number): boolean => n < paso && !saltados.includes(pasos[n - 1]!.clave)
</script>

{#snippet fila(titulo: string, detalle: string, testid: string, derecha: import('svelte').Snippet)}
  <div class={FILA} data-testid={testid}>
    <div class="min-w-0 flex-1">
      <div class="font-bold">{titulo}</div>
      {#if detalle}<div class="text-detalle text-tinta-suave">{detalle}</div>{/if}
    </div>
    {@render derecha()}
  </div>
{/snippet}

<div class="flex h-screen flex-col items-center overflow-y-auto bg-fondo p-4 text-tinta" inert={hayModal}>
  <div class="my-auto flex w-full max-w-190 flex-col items-center gap-4.5">
    <p class="m-0 text-titular font-black text-azul">{nombreLocal}</p>
    <ol aria-label="Pasos" class="m-0 flex w-full list-none items-center gap-2.5 p-0">
      {#each pasos as p, i (p.clave)}
        {@const n = i + 1}
        {#if i > 0}<li aria-hidden="true" class="h-0.5 flex-1 {hecho(n - 1) ? 'bg-listo' : 'bg-linea'}"></li>{/if}
        <li aria-current={n === paso ? 'step' : undefined} class="flex shrink-0 items-center gap-2 text-control {n === paso ? 'font-bold' : hecho(n) ? 'font-medium' : 'font-medium text-tinta-suave'}" data-testid="paso-{n}">
          <span
            aria-hidden="true"
            class="flex size-6.5 items-center justify-center rounded-full border-2 font-extrabold {hecho(n) ? 'border-listo bg-listo text-white' : n === paso ? 'border-azul bg-azul text-white' : 'border-borde-control bg-superficie text-tinta-suave'}"
          >{#if hecho(n)}<Icono nombre="listo" tamano={14} grosor={3} />{:else}{n}{/if}</span>
          {p.nombre}{hecho(n) ? ' · listo' : ''}
        </li>
      {/each}
    </ol>

    <section aria-labelledby="titulo-paso" class="flex w-full flex-col gap-3 rounded-bloque border border-linea bg-superficie p-5.5" data-testid="primer-uso" data-paso={paso}>
      <h1 id="titulo-paso" class="m-0 text-pantalla font-extrabold">{textos.titulo}</h1>
      <p class="m-0 text-control text-tinta-suave">{textos.bajada}</p>
      {#if aviso}<Aviso tipo="atencion" titulo={aviso} testid="primer-uso-aviso" onCerrar={() => (aviso = '')} />{/if}

      {#if clave === 'local'}
        <Campo rotulo="Nombre del local" placeholder="Ej.: Almacén La Esquina" data-testid="primer-nombre" bind:value={local.nombre_fantasia} />
        <div class="grid grid-cols-[1.6fr_1fr] gap-3">
          <Campo rotulo="Dirección" placeholder="Calle y número, localidad" data-testid="primer-direccion" bind:value={local.direccion} />
          <Campo rotulo="Teléfono" inputmode="tel" placeholder="11 1234-5678" data-testid="primer-telefono" bind:value={local.telefono} />
        </div>
      {:else if clave === 'cobros'}
        {#snippet efectivo()}<Estado tono="listo" texto="Listo" />{/snippet}
        {@render fila('Efectivo', 'No necesita nada.', 'primer-efectivo', efectivo)}
        {#snippet derechaFiado()}
          {#if fiado}<Estado tono="listo" texto="Prendido" />
          {:else if fiadoEditable}<Boton tamano="chico" class="h-8!" data-testid="primer-prender-fiado" onclick={() => void intentar(async () => void (await guardar('flags', { fiado_enabled: true })))}>Prender</Boton>
          {:else}<Estado tono="apagado" texto="Apagado" />{/if}
        {/snippet}
        {@render fila('Fiado', 'Cuenta corriente de clientes, con límite.', 'primer-fiado', derechaFiado)}
        {#snippet derechaMP()}
          {#if conMP}<Estado tono="listo" texto="Conectado" testid="primer-cuentas" />
          {:else}<Boton tamano="chico" class="h-8!" data-testid="primer-conectar-cuenta" onclick={conectarMP}>Conectar</Boton>{/if}
        {/snippet}
        {@render fila('Mercado Pago', 'QR, transferencias y tarjeta con Point.', 'primer-mercado-pago', derechaMP)}
        {#snippet derechaTarjeta()}
          {#if conTarjeta}<Estado tono="listo" texto="Agregada" />
          {:else}<Boton tamano="chico" class="h-8!" data-testid="primer-agregar-tarjeta" onclick={() => (enCuenta = { conectarDespues: false })}>Agregar</Boton>{/if}
        {/snippet}
        {@render fila('Tarjeta a mano', 'Cobrás en tu posnet y anotás el cupón.', 'primer-tarjeta', derechaTarjeta)}
        {#snippet derechaFacturar()}
          <Boton tamano="chico" class="h-8!" href="#/configuracion/facturacion" data-testid="primer-facturar">Configurar</Boton>
        {/snippet}
        {@render fila('Facturar desde el sistema', 'Necesita el certificado de ARCA.', 'primer-facturacion', derechaFacturar)}
        {#if impresora === true}
          <Aviso tipo="listo" titulo="Encontramos una impresora de tickets conectada." texto={pruebaEnviada ? 'Se mandó la prueba.' : undefined} testid="primer-impresora"
            accion={{ texto: 'Imprimir una prueba', testid: 'primer-imprimir-prueba', onclick: () => void intentar(async () => { pruebaEnviada = false; await primerUso.imprimirPrueba(); pruebaEnviada = true }) }} />
        {:else if impresora === false}
          <Aviso tipo="atencion" titulo="No encontramos la impresora." texto="Revisá que esté prendida y con el cable puesto." testid="primer-impresora" />
        {/if}
      {:else if clave === 'usuarios'}
        {#each usuarios as u (u.id)}
          {#snippet derechaCajero()}<Estado tono="listo" texto="Listo" />{/snippet}
          {@render fila(u.nombre, 'Cajero', 'primer-cajero', derechaCajero)}
        {/each}
        <Boton variante="punteado" class="self-start" icono="mas" data-testid="primer-agregar-cajero" onclick={() => (enCajero = true)}>Agregar un cajero</Boton>
      {:else}
        <div class="grid grid-cols-4 gap-3 max-[760px]:grid-cols-2">
          <div class={TARJETA}>
            <h2 class="m-0 text-panel font-extrabold">Traerlos de StarPOS</h2>
            <p class="m-0 flex-1 text-control text-tinta-suave">Subís el archivo que exporta StarPOS y revisás lo que trae antes de guardar.</p>
            <Boton data-testid="primer-starpos" onclick={() => void terminar(hrefGestion('productos', 'balanza'))}>Elegir el archivo</Boton>
          </div>
          <div class={TARJETA}>
            <h2 class="m-0 text-panel font-extrabold">Subir una lista</h2>
            <p class="m-0 flex-1 text-control text-tinta-suave">Una planilla guardada como CSV, con una columna «nombre» y otra «precio».</p>
            <input bind:this={archivoLista} type="file" accept=".csv,text/csv" class="hidden" tabindex="-1" aria-hidden="true" data-testid="primer-subir-lista" onchange={subir} />
            <Boton disabled={subiendo} onclick={() => archivoLista?.click()}>{subiendo ? 'Subiendo…' : 'Elegir la planilla'}</Boton>
          </div>
          <div class={TARJETA}>
            <h2 class="m-0 text-panel font-extrabold">Cargarlos al vender</h2>
            <p class="m-0 flex-1 text-control text-tinta-suave">Cuando escaneás algo que no está, lo cargás ahí mismo en 10 segundos.</p>
            <Boton data-testid="primer-escanear" onclick={() => void terminar()}>Empezar así</Boton>
          </div>
          <div class={TARJETA}>
            <h2 class="m-0 text-panel font-extrabold">Cargarlos a mano</h2>
            <p class="m-0 flex-1 text-control text-tinta-suave">Desde Productos, uno por uno o por lote.</p>
            <Boton data-testid="primer-productos" onclick={() => void terminar(hrefGestion('productos'))}>Ir a Productos</Boton>
          </div>
        </div>
        {#if starpos}
          <Aviso tipo="listo" titulo="Se trajeron {miles(starpos.importados)} productos de StarPOS." texto={starpos.paraRevisar > 0 ? `${starpos.paraRevisar} quedaron para revisar (no entraron o tienen un aviso).${memoria.ultima ? '' : ' Para verlos, elegí de nuevo el archivo: van primero en la lista.'}` : undefined} testid="primer-starpos-resultado"
            accion={starpos.paraRevisar > 0 && memoria.ultima ? { texto: `Revisar los ${starpos.paraRevisar}`, onclick: revisarStarPOS } : undefined} />
        {/if}
        {#if lista}
          <Aviso
            tipo={lista.conError > 0 ? 'atencion' : 'listo'}
            titulo="{lista.archivo}: {lista.productos} {lista.productos === 1 ? 'producto cargado' : 'productos cargados'}{lista.conError > 0 ? `, ${lista.conError} con error` : ''}."
            texto={lista.errores[0] ? `Fila ${lista.errores[0].fila}: ${lista.errores[0].mensaje} Subir el mismo archivo otra vez no duplica nada.` : 'Subir el mismo archivo otra vez no duplica nada.'}
            testid="primer-lista-resultado"
            accion={lista.errores.length > 0 ? { texto: lista.errores.length === 1 ? 'Ver el error' : 'Ver los errores', testid: 'primer-ver-errores', onclick: () => (verErrores = true) } : undefined}
          />
        {/if}
      {/if}

      <div class="flex items-center gap-2">
        {#if paso > 1}<Boton tamano="codigo" href={hrefPaso(paso - 1)} data-testid="primer-atras">Volver</Boton>{/if}
        <span class="flex-1"></span>
        {#if !ultimo}<Boton variante="fantasma" tamano="codigo" data-testid="primer-saltar" onclick={saltar}>Saltar por ahora</Boton>{/if}
        <Boton variante="principal" tamano="codigo" icono={ultimo ? 'listo' : undefined} disabled={ocupado || !config} data-testid="primer-seguir" onclick={() => void avanzar()}>{ultimo ? 'Terminar' : 'Seguir'}</Boton>
      </div>
    </section>
    <p class="m-0 text-control text-tinta-suave">
      Paso {paso} de {pasos.length}{ultimo ? '' : ' · Podés vender sin terminar estos pasos. Los que saltes quedan avisados en Hoy.'}
    </p>
  </div>
</div>

{#if verErrores && lista}
  <Ventana titulo="Filas con error" onCerrar={() => (verErrores = false)}>
    <ul class="m-0 flex list-none flex-col gap-1 p-0 text-control">
      {#each lista.errores as e, i (i)}<li><b>Fila {e.fila}:</b> {e.mensaje}</li>{/each}
    </ul>
    {#snippet pie()}<Boton variante="principal" onclick={() => (verErrores = false)}>Cerrar</Boton>{/snippet}
  </Ventana>
{/if}

{#if enCuenta}
  <div inert={pedido !== null}>
    <CuentaEditar {cuits} {admin} recargar={cargarCuentas} {pedirPin} onCerrar={cerrarCuenta} />
  </div>
{/if}

{#if cuentaMP}
  <div inert={pedido !== null}>
    <ConexionMP {mp} cuenta={cuentaMP} recargar={cargarCuentas} {pedirPin} onCerrar={() => (enMP = null)} />
  </div>
{/if}

{#if enCajero}
  <div inert={pedido !== null}>
    <UsuarioAlta cliente={operadorApi} {pedirPin} alCrear={cargarUsuarios} onCerrar={() => (enCajero = false)} />
  </div>
{/if}

{#if pedido}
  <ModalPIN accion={pedido.accion} alTerminar={pedido.alTerminar} />
{/if}

{#if avisoLector}
  {#key avisoLector.marca}
    <AvisoLector texto={avisoLector.texto} marca={avisoLector.marca} onCerrar={() => (avisoLector = null)} />
  {/key}
{/if}
