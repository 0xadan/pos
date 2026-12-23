<script lang="ts">
  // Configuración (#/configuracion/<sección>, sin tecla): cada cambio pide el PIN del
  // Dueño y lo valida el backend (RN-21, RNF-10). El lector acá no hace nada
  // más que sonar el error (RN-15). T-PC1-24. T-DIS-06 tanda 0 (decisión 3): 17 secciones en cuatro grupos
  // (T-DIS-10, propuesta 0057: «Opciones» se repartió por tema), una por vez, con la sub-navegación del lienzo; la sección vive en la ruta (lib/gestion).
  // T-PC4-02 tanda 4: «Usuarios» (solo con el Dueño verificado) y, con un Cajero, sin Usuarios, Facturación ni Tope anual.
  // Carril C: cada sección como su boceto (SeccionConfig); alta y edición de cuentas en el modal CuentaEditar.
  import { onMount, tick, untrack } from 'svelte'
  import Atajos from '../components/configuracion/Atajos.svelte'
  import BackupDrive from '../components/configuracion/BackupDrive.svelte'
  import FraseModal from '../components/configuracion/FraseModal.svelte'
  import ConexionMP from '../components/configuracion/ConexionMP.svelte'
  import ConfigCobrosRecibidos from '../components/configuracion/ConfigCobrosRecibidos.svelte'
  import CuentaEditar from '../components/configuracion/CuentaEditar.svelte'
  import ModalComisiones from '../components/configuracion/ModalComisiones.svelte'
  import CuentasCobro from '../components/configuracion/CuentasCobro.svelte'
  import RubrosCuit from '../components/configuracion/RubrosCuit.svelte'
  import DatosFiscalesCuit from '../components/configuracion/DatosFiscalesCuit.svelte'
  import Cuits from '../components/configuracion/Cuits.svelte'
  import AsistenteIA from '../components/configuracion/AsistenteIA.svelte'
  import Diagnostico from '../components/configuracion/Diagnostico.svelte'
  import LocalYEquipos from '../components/configuracion/LocalYEquipos.svelte'
  import Fiado from '../components/configuracion/Fiado.svelte'
  import FlagsCaja from '../components/configuracion/FlagsCaja.svelte'
  import FlagsCobros from '../components/configuracion/FlagsCobros.svelte'
  import PreciosStock from '../components/configuracion/PreciosStock.svelte'
  import ModalPIN from '../components/configuracion/ModalPIN.svelte'
  import PinDueno from '../components/configuracion/PinDueno.svelte'
  import UsuarioAlta from '../components/configuracion/UsuarioAlta.svelte'
  import UsuarioBaja from '../components/configuracion/UsuarioBaja.svelte'
  import UsuarioCambioPin from '../components/configuracion/UsuarioCambioPin.svelte'
  import Usuarios from '../components/configuracion/Usuarios.svelte'
  import { GUARDADO, SIN_CAMBIOS, mensajeDe, type ConfirmarAccion, type GuardarSeccion, type GuardarVarias, type MotivoPin, type PedirPin } from '../components/configuracion/comun'
  import CabeceraGestion from '../components/gestion/CabeceraGestion.svelte'
  import SubNavegacion from '../components/gestion/SubNavegacion.svelte'
  import { hrefGestion, hrefSeccionConfiguracion, seccionConfiguracionPermitida, seccionDelMenu, seccionesConfiguracionPara } from '../lib/gestion'
  import { ErrorApi } from '../lib/api'
  import { crearAudioWeb } from '../lib/audio'
  import { crearClienteBackups, type EstadoFrase } from '../lib/backupsApi'
  import { crearClienteCobrosRecibidos } from '../lib/cobrosRecibidos'
  import { crearClienteConfiguracion, type Configuracion } from '../lib/configuracionApi'
  import { crearAdminCuentas, crearClienteCuentas, type CuentaCobro, type CuitMonotributo } from '../lib/cuentasApi'
  import { crearClienteFiscal, type ListaFiscal } from '../lib/fiscalApi'
  import { crearClienteIA } from '../lib/iaApi'
  import { crearClienteComisiones } from '../lib/comisionesApi'
  import { crearClienteMP } from '../lib/cuentasMP'
  import { crearClienteCobrosFacturacion } from '../lib/cobrosFacturacion'
  import { crearClienteOperador, type UsuarioLista } from '../lib/operadorApi'
  import { crearClienteProductos } from '../lib/productosApi'
  import { operador } from '../stores/operador.svelte'
  import { irA, ruta } from '../stores/ruta.svelte'
  import { api } from '../stores/sesion.svelte'
  import { teclado } from '../stores/teclado.svelte'
  import { UMBRAL_POR_DEFECTO_MS } from '../teclado/lector'
  import { instalarLector } from '../teclado/lectorDom'
  import { AVISO_MODAL } from '../teclado/modos'

  const cliente = crearClienteConfiguracion(api)
  const admin = crearAdminCuentas(api)
  const cuentasApi = crearClienteCuentas(api)
  const productosApi = crearClienteProductos(api)
  const mp = crearClienteMP(api)
  const comisionesApi = crearClienteComisiones(api)
  const cobrosApi = crearClienteCobrosRecibidos(api)
  const facturacionApi = crearClienteCobrosFacturacion(api)
  const fiscalApi = crearClienteFiscal(api)
  const backupsApi = crearClienteBackups(api)
  const iaApi = crearClienteIA(api)
  const operadorApi = crearClienteOperador(api)
  const audio = crearAudioWeb()

  let config = $state<Configuracion | null>(null)
  let cuits = $state<CuitMonotributo[]>([])
  let cuentas = $state<CuentaCobro[]>([])
  let fiscal = $state<ListaFiscal>({ entorno: '', cuits: [] })
  // Diálogo de datos fiscales: también fuera del fondo inerte.
  let enFiscal = $state<{ cuit: string; origen: HTMLElement } | null>(null)
  let enRubros = $state<{ cuit: string; origen: HTMLElement } | null>(null)
  // Alta (id null) o edición de una cuenta de cobro (T-DIS-06, relevamiento 7.2 y 7.7).
  let enCuenta = $state<{ id: number | null; origen: HTMLElement } | null>(null)
  const cuentaEditada = $derived(enCuenta?.id == null ? null : (cuentas.find((c) => c.id === enCuenta?.id) ?? null))
  // Comisiones de una cuenta activa (RN-26, T-PC5-06 tanda 2).
  let enComisiones = $state<{ id: number; origen: HTMLElement } | null>(null)
  const cuentaComisiones = $derived(cuentas.find((c) => c.id === enComisiones?.id))
  const cuitFiscal = $derived(fiscal.cuits.find((c) => c.cuit === enFiscal?.cuit))
  let errorGeneral = $state('')
  let avisoLector = $state('')
  // Cambia para remontar las secciones con datos frescos (409).
  let version = $state(0)
  let pedido = $state<{
    accion: (pin: string) => Promise<unknown>
    alTerminar: (r: { hecho: boolean; error?: unknown }) => void
    motivo?: MotivoPin
    confirmar?: ConfirmarAccion
  } | null>(null)
  // RN-21: el Cajero no ve «Usuarios», «Facturación» ni «Tope anual»; «Usuarios» pide al Dueño verificado.
  const seccion = $derived(seccionConfiguracionPermitida(ruta.partes, operador.operador))
  // Los genéricos pasaron a Productos › Genéricos: el enlace viejo lleva ahí.
  $effect(() => {
    if (ruta.partes[0] === 'genericos') irA(hrefGestion('productos', 'genericos'))
  })
  const itemsSecciones = $derived(seccionesConfiguracionPara(operador.operador).map((x) => ({ ...x, href: hrefSeccionConfiguracion(x.id) })))
  const esCajero = $derived(operador.estado.rol === 'CAJERO')
  // Usuarios (T-PC4-02 tanda 4): la lista y los modales de alta, cambio de PIN y baja, fuera del fondo inerte.
  let usuarios = $state<UsuarioLista[] | null>(null)
  let errorUsuarios = $state(false)
  let enUsuario = $state<{ tipo: 'alta' | 'pin' | 'baja'; usuario: UsuarioLista | null; origen: HTMLElement } | null>(null)
  // Diálogo de Mercado Pago: va fuera del fondo para poder dejarlo inerte.
  let enMP = $state<{ id: number; origen: HTMLElement } | null>(null)
  const cuentaMP = $derived(cuentas.find((c) => c.id === enMP?.id))
  // Frase del backup (T-PC6-14, solo Dueño): estado de la tarjeta y su modal (con su PIN), fuera del fondo inerte.
  let fraseEstado = $state<EstadoFrase | null>(null)
  let fraseNoCarga = $state(false)
  let enFrase = $state<{ origen: HTMLElement } | null>(null)
  const hayModal = $derived(pedido !== null || enFrase !== null || enMP !== null || enFiscal !== null || enRubros !== null || enCuenta !== null || enComisiones !== null || enUsuario !== null)
  let editorAtajos = $state<ReturnType<typeof Atajos>>()
  let llavesCaja = $state<ReturnType<typeof FlagsCaja>>()

  async function recargar(): Promise<void> {
    config = await cliente.obtener()
  }

  // Con un Cajero, `GET /api/cuits` y `/api/fiscal/cuits` dan 403 y voltearían la pantalla: no se piden (RN-21).
  async function recargarCuentas(): Promise<void> {
    if (esCajero) {
      cuentas = await cuentasApi.listar({ incluirBajas: true })
      cuits = []
      fiscal = { entorno: '', cuits: [] }
      return
    }
    ;[cuits, cuentas, fiscal] = await Promise.all([admin.listarCuits(), cuentasApi.listar({ incluirBajas: true }), fiscalApi.listar()])
  }

  async function cargarUsuarios(): Promise<void> {
    errorUsuarios = false
    try {
      usuarios = await operadorApi.listarUsuarios()
    } catch {
      errorUsuarios = true
    }
  }

  async function cargarFrase(): Promise<void> {
    if (esCajero) return
    try {
      fraseEstado = await backupsApi.estadoFrase()
      fraseNoCarga = false
    } catch {
      fraseNoCarga = true
    }
  }

  function abrirFrase(origen: HTMLElement): void {
    avisoLector = ''
    enFrase = { origen }
  }

  async function cerrarFrase(): Promise<void> {
    const origen = enFrase?.origen
    enFrase = null
    await tick()
    origen?.focus()
  }

  function abrirUsuario(tipo: 'alta' | 'pin' | 'baja', usuario: UsuarioLista | null, origen: HTMLElement): void {
    avisoLector = ''
    enUsuario = { tipo, usuario, origen }
  }

  // Si el origen ya no está (la fila se fue con la baja), el foco vuelve a «+ Nuevo cajero».
  async function cerrarUsuario(): Promise<void> {
    const origen = enUsuario?.origen
    enUsuario = null
    await tick()
    if (origen?.isConnected) return origen.focus()
    ;[...document.querySelectorAll('button')].find((b) => b.textContent?.trim() === '+ Nuevo cajero')?.focus()
  }

  const pedirPin: PedirPin = (accion, motivo, confirmar) =>
    new Promise((resolver, rechazar) => {
      errorGeneral = ''
      avisoLector = ''
      pedido = {
        accion,
        motivo,
        confirmar,
        alTerminar: (r) => {
          pedido = null
          if (r.error instanceof ErrorApi && r.error.codigo === 'configuracion_cambiada') {
            const mensaje = r.error.message
            void recargar().then(() => {
              version++
              errorGeneral = mensaje
              resolver(false)
            }, rechazar)
          } else if (r.error !== undefined) rechazar(r.error)
          else resolver(r.hecho)
        },
      }
    })

  function abrirMP(id: number, origen: HTMLElement): void {
    avisoLector = ''
    enMP = { id, origen }
  }

  function abrirFiscal(cuit: string, origen: HTMLElement): void {
    avisoLector = ''
    enFiscal = { cuit, origen }
  }

  function abrirRubros(cuit: string, origen: HTMLElement): void {
    avisoLector = ''
    enRubros = { cuit, origen }
  }

  async function cerrarRubros(): Promise<void> {
    const origen = enRubros?.origen
    enRubros = null
    await tick()
    origen?.focus()
  }

  async function cerrarFiscal(): Promise<void> {
    const origen = enFiscal?.origen
    enFiscal = null
    await tick()
    origen?.focus()
  }

  function abrirComisiones(id: number, origen: HTMLElement): void {
    avisoLector = ''
    enComisiones = { id, origen }
  }

  async function cerrarComisiones(): Promise<void> {
    const origen = enComisiones?.origen
    enComisiones = null
    await tick()
    origen?.focus()
  }

  function abrirCuenta(id: number | null, origen: HTMLElement): void {
    avisoLector = ''
    enCuenta = { id, origen }
  }

  // Si el origen ya no está (la lista se redibujó tras «Dar de baja»), el foco va al «Editar» de esa cuenta o,
  // si no, a «+ Conectar cuenta».
  async function cerrarCuenta(): Promise<void> {
    const origen = enCuenta?.origen
    const id = enCuenta?.id ?? null
    enCuenta = null
    await tick()
    if (origen?.isConnected) return origen.focus()
    const tarjeta = id === null ? null : document.querySelector(`[data-testid="cuenta-cobro-${id}"]`)
    // Una cuenta dada de baja ya no tiene «Editar» a la vista (está en su «⋯», lienzo 00f4).
    const editar = [...(tarjeta?.querySelectorAll('button') ?? [])].find((b) => b.textContent?.trim() === 'Editar') ?? tarjeta?.querySelector<HTMLElement>('[data-testid^="cuenta-menu-"]')
    const alta = [...document.querySelectorAll('button')].find((b) => b.textContent?.trim() === '+ Conectar cuenta')
    ;(editar ?? alta)?.focus()
  }

  // Desde la edición de la cuenta: se cierra y abre el de Mercado Pago; al cerrar, el foco vuelve a «Editar».
  function abrirMPDeCuenta(id: number): void {
    const origen = enCuenta?.origen ?? (document.activeElement as HTMLElement)
    enCuenta = null
    abrirMP(id, origen)
  }

  async function cerrarMP(): Promise<void> {
    const origen = enMP?.origen
    enMP = null
    await tick()
    origen?.focus()
  }

  // Compara solo las claves de la parte que guarda; las demás viajan como están.
  const guardarSeccion: GuardarSeccion = async (nombre, cambios) => {
    const actual = config![nombre]
    if (!actual) return ''
    const igual = Object.entries(cambios).every(([k, v]) => canonico(v) === canonico(actual.valores[k]))
    if (igual) return SIN_CAMBIOS
    let sinCambios = false
    const hecho = await pedirPin(async (pin) => {
      const r = await cliente.guardar(nombre, { huella: actual.huella, valores: { ...actual.valores, ...cambios }, pin })
      sinCambios = r.sinCambios
    })
    if (!hecho) return ''
    await recargar()
    return sinCambios ? SIN_CAMBIOS : GUARDADO
  }

  // Varias partes con un solo PIN (T-DIS-19, «Caja y teclas»): se mandan en orden; si una falla, las que siguen no
  // se mandan y el error sale. Lo ya guardado no se repite si el PIN se vuelve a pedir. Al final se recarga siempre.
  const guardarVarias: GuardarVarias = async (partes) => {
    const cambiadas = partes.filter((p) => {
      const actual = config![p.nombre]
      return actual && !Object.entries(p.cambios).every(([k, v]) => canonico(v) === canonico(actual.valores[k]))
    })
    if (cambiadas.length === 0) return SIN_CAMBIOS
    const hechas: string[] = []
    let hayCambios = false
    try {
      const hecho = await pedirPin(async (pin) => {
        for (const p of cambiadas) {
          if (hechas.includes(p.nombre)) continue
          const actual = config![p.nombre]!
          const r = await cliente.guardar(p.nombre, { huella: actual.huella, valores: { ...actual.valores, ...p.cambios }, pin })
          hechas.push(p.nombre)
          hayCambios ||= !r.sinCambios
        }
      })
      if (!hecho) return ''
    } finally {
      if (hechas.length > 0) await recargar()
    }
    return hayCambios ? GUARDADO : SIN_CAMBIOS
  }

  function canonico(v: unknown): string {
    return JSON.stringify(v, (_, x: unknown) =>
      typeof x === 'object' && x !== null && !Array.isArray(x) ? Object.fromEntries(Object.entries(x).sort(([a], [b]) => a.localeCompare(b))) : x,
    )
  }

  // La lista de usuarios se pide al mostrar la sección con el Dueño verificado.
  $effect(() => {
    if (seccion === 'usuarios' && operador.duenoVerificado) untrack(() => void cargarUsuarios())
  })

  // Si cambia el operador con la pantalla abierta (U), las cuentas se piden otra vez según el rol nuevo.
  let operadorVisto = operador.estado.usuarioId
  $effect(() => {
    const id = operador.estado.usuarioId
    if (id === operadorVisto) return
    operadorVisto = id
    untrack(() => void recargarCuentas().catch((e: unknown) => (errorGeneral = mensajeDe(e))))
  })

  // Al entrar a «Backup» el Dueño trae el estado de la frase (RNF-04).
  $effect(() => {
    if (seccion === 'backup' && operador.estado.rol === 'DUENO') untrack(() => void cargarFrase())
  })

  onMount(() => {
    if (teclado.estado.config === null) void teclado.cargar()
    void (async () => {
      // El rol decide qué se pide: espera al operador si todavía no cargó.
      if (operador.estado.carga === 'cargando') await operador.cargar()
      operadorVisto = operador.estado.usuarioId
      await Promise.all([recargar(), recargarCuentas()])
    })().catch((e: unknown) => (errorGeneral = mensajeDe(e)))
    return instalarLector<Record<string, string> | undefined>({
      umbralMs: () => teclado.estado.config?.lectorUmbralMs ?? UMBRAL_POR_DEFECTO_MS,
      contexto: () => editorAtajos?.instantanea(),
      alLeer: (_, previas) => {
        audio.error()
        if (hayModal) avisoLector = AVISO_MODAL
        if (previas) editorAtajos?.restaurarInstantanea(previas)
      },
    })
  })
</script>

<div class="flex min-h-0 flex-1 flex-col gap-[1em]" inert={hayModal}>
  <CabeceraGestion titulo="Configuración" />
  {#if errorGeneral}
    <p class="shrink-0 rounded-[0.75em] border border-error-borde bg-error-fondo px-[1em] py-[0.75em] font-semibold text-error-texto" role="alert">{errorGeneral}</p>
  {/if}
  <div class="flex min-h-0 flex-1 gap-[1em]">
    <SubNavegacion items={itemsSecciones} activa={seccionDelMenu(seccion)} testid="secciones-configuracion" conGrupos />
    <div class="flex min-h-0 min-w-0 flex-1 flex-col gap-[0.75em] overflow-y-auto" data-testid="seccion-configuracion" data-seccion={seccion}>
      {#if config}
        {#key version}
          {#if seccion === 'comercio'}
            <LocalYEquipos {config} {guardarVarias} {pedirPin} />
          {:else if seccion === 'caja-y-teclas'}
            {#if teclado.estado.config}
              <Atajos
                bind:this={editorAtajos}
                atajos={config.atajos}
                config={teclado.estado.config}
                {cliente}
                guardar={guardarSeccion}
                {guardarVarias}
                acompanante={() => llavesCaja}
                {pedirPin}
                {recargar}
              >
                {#snippet pie()}
                  {#if config}<FlagsCaja bind:this={llavesCaja} flags={config.flags} />{/if}
                {/snippet}
              </Atajos>
            {/if}
          {:else if seccion === 'fiado'}
            <Fiado flags={config.flags} guardar={guardarSeccion} {pedirPin} />
          {:else if seccion === 'precios-y-stock'}
            <PreciosStock flags={config.flags} guardar={guardarSeccion} pedirPin={esCajero ? undefined : pedirPin} />
          {:else if seccion === 'pin'}
            <a class="boton-gestion w-fit no-underline" href="#/configuracion/usuarios" data-testid="volver-usuarios">← Usuarios y PIN</a>
            <PinDueno {cliente} />
          {:else if seccion === 'usuarios'}
            <Usuarios
              {usuarios}
              error={errorUsuarios}
              reintentar={() => void cargarUsuarios()}
              abrirAlta={(o) => abrirUsuario('alta', null, o)}
              abrirCambioPin={(u, o) => abrirUsuario('pin', u, o)}
              abrirBaja={(u, o) => abrirUsuario('baja', u, o)}
            />
          {:else if seccion === 'cuentas-de-cobro'}
            <!-- T-DIS-16: «Cuentas de cobro» arriba; «Cobro con Mercado Pago», debajo. -->
            <div class="flex min-h-0 flex-1 flex-col">
              <CuentasCobro {admin} {cuentas} recargar={recargarCuentas} {pedirPin} {mp} {abrirCuenta} {abrirComisiones}>
                {#snippet pie()}
                  {#if config}<FlagsCobros flags={config.flags} guardar={guardarSeccion} />{/if}
                  <a class="boton-gestion w-fit no-underline" href="#/configuracion/cobros-recibidos" data-testid="ir-cobros-recibidos">Cobros que llegan sin venta</a>
                {/snippet}
              </CuentasCobro>
            </div>
          {:else if seccion === 'cobros-recibidos'}
            <a class="boton-gestion w-fit no-underline" href="#/configuracion/cuentas-de-cobro" data-testid="volver-cuentas">← Cuentas de cobro</a>
            {#if config.cobros_recibidos}
              <ConfigCobrosRecibidos cobrosRecibidos={config.cobros_recibidos} guardar={guardarSeccion} />
            {/if}
          {:else if seccion === 'facturacion'}
            <Cuits {admin} {cuits} recargar={recargarCuentas} {pedirPin} fiscal={fiscal.cuits} {abrirRubros} entorno={fiscal.entorno} abrirCertificado={abrirFiscal} />
          {:else if seccion === 'tope-anual'}
            <Cuits {admin} {cuits} recargar={recargarCuentas} {pedirPin} fiscal={fiscal.cuits} {abrirRubros} entorno={fiscal.entorno} abrirCertificado={abrirFiscal} modoTopes />
          {:else if seccion === 'backup'}
            <BackupDrive
              backups={backupsApi}
              {pedirPin}
              frase={operador.estado.rol !== 'DUENO' ? undefined : { estado: fraseEstado, noCarga: fraseNoCarga, abrir: abrirFrase, reintentar: () => void cargarFrase() }}
            />
          {:else if seccion === 'asistente-e-ia'}
            <!-- T-DIS-16 (ADR 0079): la clave de la IA, solo con el Dueño (RN-21). -->
            <AsistenteIA flags={config.flags} guardar={guardarSeccion} clave={operador.estado.rol === 'DUENO' ? { ia: iaApi, pedirPin } : undefined} />
          {:else}
            <Diagnostico flags={config.flags} guardar={guardarSeccion} />
          {/if}
        {/key}
      {/if}
    </div>
  </div>
</div>

{#if cuentaMP}
  <div inert={pedido !== null}>
    <ConexionMP {mp} cuenta={cuentaMP} recargar={recargarCuentas} {pedirPin} aviso={pedido === null ? avisoLector : ''} onCerrar={() => void cerrarMP()} />
  </div>
{/if}

{#if enCuenta && (enCuenta.id === null || cuentaEditada)}
  <div inert={pedido !== null}>
    <CuentaEditar
      cuenta={cuentaEditada}
      {cuits}
      {admin}
      recargar={recargarCuentas}
      {pedirPin}
      abrirMP={abrirMPDeCuenta}
      {cobrosApi}
      {facturacionApi}
      rubros={() => productosApi.listarRubros(false)}
      aviso={pedido === null ? avisoLector : ''}
      onCerrar={() => void cerrarCuenta()}
    />
  </div>
{/if}

{#if enComisiones && cuentaComisiones}
  <div inert={pedido !== null}>
    <ModalComisiones cuenta={cuentaComisiones} cliente={comisionesApi} {pedirPin} aviso={pedido === null ? avisoLector : ''} onCerrar={() => void cerrarComisiones()} />
  </div>
{/if}

{#if enRubros}
  <div inert={pedido !== null}>
    <RubrosCuit
      fiscal={fiscalApi}
      cuit={enRubros.cuit}
      nombre={cuits.find((c) => c.cuit === enRubros?.cuit)?.razonSocial ?? ''}
      rubros={() => productosApi.listarRubros(false)}
      {pedirPin}
      aviso={pedido === null ? avisoLector : ''}
      onCerrar={() => void cerrarRubros()}
    />
  </div>
{/if}

{#if cuitFiscal}
  <div inert={pedido !== null}>
    <DatosFiscalesCuit
      fiscal={fiscalApi}
      cuit={cuitFiscal}
      recargar={recargarCuentas}
      {pedirPin}
      aviso={pedido === null ? avisoLector : ''}
      onCerrar={() => void cerrarFiscal()}
    />
  </div>
{/if}

{#if enUsuario}
  <div inert={pedido !== null}>
    {#if enUsuario.tipo === 'alta'}
      <UsuarioAlta cliente={operadorApi} {pedirPin} alCrear={cargarUsuarios} aviso={pedido === null ? avisoLector : ''} onCerrar={() => void cerrarUsuario()} />
    {:else if enUsuario.usuario && enUsuario.tipo === 'pin'}
      <UsuarioCambioPin
        cliente={operadorApi}
        usuario={enUsuario.usuario}
        {pedirPin}
        alGuardar={cargarUsuarios}
        aviso={pedido === null ? avisoLector : ''}
        onCerrar={() => void cerrarUsuario()}
      />
    {:else if enUsuario.usuario}
      <UsuarioBaja
        cliente={operadorApi}
        usuario={enUsuario.usuario}
        {pedirPin}
        alDarDeBaja={cargarUsuarios}
        aviso={pedido === null ? avisoLector : ''}
        onCerrar={() => void cerrarUsuario()}
      />
    {/if}
  </div>
{/if}

{#if enFrase && fraseEstado}
  <FraseModal backups={backupsApi} cambiar={fraseEstado.cargada} alGuardar={cargarFrase} aviso={avisoLector} onCerrar={() => void cerrarFrase()} />
{/if}

{#if pedido}
  <ModalPIN accion={pedido.accion} alTerminar={pedido.alTerminar} aviso={avisoLector} motivo={pedido.motivo} confirmar={pedido.confirmar} />
{/if}
