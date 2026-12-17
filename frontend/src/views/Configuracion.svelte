<script lang="ts">
  // Configuración (#/configuracion/<sección>, sin tecla): cada cambio pide el PIN del
  // Dueño y lo valida el backend (RN-21, RNF-10). El lector acá no hace nada
  // más que sonar el error (RN-15). T-PC1-24. T-DIS-06 tanda 0 (decisión 3): 12 secciones (13 con «Backup», T-PC4-03),
  // una por vez, con la sub-navegación del lienzo; la sección vive en la ruta (lib/gestion).
  // Carril C: cada sección como su boceto (SeccionConfig); alta y edición de cuentas en el modal CuentaEditar.
  import { onMount, tick } from 'svelte'
  import Atajos from '../components/configuracion/Atajos.svelte'
  import BackupDrive from '../components/configuracion/BackupDrive.svelte'
  import Comercio from '../components/configuracion/Comercio.svelte'
  import ConexionMP from '../components/configuracion/ConexionMP.svelte'
  import ConfigCobrosRecibidos from '../components/configuracion/ConfigCobrosRecibidos.svelte'
  import CuentaEditar from '../components/configuracion/CuentaEditar.svelte'
  import CuentasCobro from '../components/configuracion/CuentasCobro.svelte'
  import RubrosCuit from '../components/configuracion/RubrosCuit.svelte'
  import DatosFiscalesCuit from '../components/configuracion/DatosFiscalesCuit.svelte'
  import Cuits from '../components/configuracion/Cuits.svelte'
  import Flags from '../components/configuracion/Flags.svelte'
  import Genericos from '../components/configuracion/Genericos.svelte'
  import Impresion from '../components/configuracion/Impresion.svelte'
  import Balanza from '../components/configuracion/Balanza.svelte'
  import Impresora from '../components/configuracion/Impresora.svelte'
  import ModalPIN from '../components/configuracion/ModalPIN.svelte'
  import PinDueno from '../components/configuracion/PinDueno.svelte'
  import TopeAnual from '../components/configuracion/TopeAnual.svelte'
  import { GUARDADO, SIN_CAMBIOS, mensajeDe, type GuardarSeccion, type MotivoPin, type PedirPin } from '../components/configuracion/comun'
  import CabeceraGestion from '../components/gestion/CabeceraGestion.svelte'
  import SubNavegacion from '../components/gestion/SubNavegacion.svelte'
  import { hrefSeccionConfiguracion, SECCIONES_CONFIGURACION, seccionConfiguracionDe } from '../lib/gestion'
  import { ErrorApi } from '../lib/api'
  import { crearAudioWeb } from '../lib/audio'
  import { crearClienteBackups } from '../lib/backupsApi'
  import { crearClienteCobrosRecibidos } from '../lib/cobrosRecibidos'
  import { crearClienteConfiguracion, type Configuracion } from '../lib/configuracionApi'
  import { crearAdminCuentas, crearClienteCuentas, type CuentaCobro, type CuitMonotributo } from '../lib/cuentasApi'
  import { crearClienteFiscal, type ListaFiscal } from '../lib/fiscalApi'
  import { crearClienteMP } from '../lib/cuentasMP'
  import { crearClienteCobrosFacturacion } from '../lib/cobrosFacturacion'
  import { crearClienteProductos } from '../lib/productosApi'
  import { ruta } from '../stores/ruta.svelte'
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
  const cobrosApi = crearClienteCobrosRecibidos(api)
  const facturacionApi = crearClienteCobrosFacturacion(api)
  const fiscalApi = crearClienteFiscal(api)
  const backupsApi = crearClienteBackups(api)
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
  const cuitFiscal = $derived(fiscal.cuits.find((c) => c.cuit === enFiscal?.cuit))
  let errorGeneral = $state('')
  let avisoLector = $state('')
  // Cambia para remontar las secciones con datos frescos (409).
  let version = $state(0)
  let pedido = $state<{
    accion: (pin: string) => Promise<unknown>
    alTerminar: (r: { hecho: boolean; error?: unknown }) => void
    motivo?: MotivoPin
  } | null>(null)
  const seccion = $derived(seccionConfiguracionDe(ruta.partes))
  const itemsSecciones = SECCIONES_CONFIGURACION.map((x) => ({ ...x, href: hrefSeccionConfiguracion(x.id) }))
  // Diálogo de Mercado Pago: va fuera del fondo para poder dejarlo inerte.
  let enMP = $state<{ id: number; origen: HTMLElement } | null>(null)
  const cuentaMP = $derived(cuentas.find((c) => c.id === enMP?.id))
  const hayModal = $derived(pedido !== null || enMP !== null || enFiscal !== null || enRubros !== null || enCuenta !== null)
  let editorAtajos = $state<ReturnType<typeof Atajos>>()

  async function recargar(): Promise<void> {
    config = await cliente.obtener()
  }

  async function recargarCuentas(): Promise<void> {
    ;[cuits, cuentas, fiscal] = await Promise.all([admin.listarCuits(), cuentasApi.listar({ incluirBajas: true }), fiscalApi.listar()])
  }

  const pedirPin: PedirPin = (accion, motivo) =>
    new Promise((resolver, rechazar) => {
      errorGeneral = ''
      avisoLector = ''
      pedido = {
        accion,
        motivo,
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
    const editar = [...(tarjeta?.querySelectorAll('button') ?? [])].find((b) => b.textContent?.trim() === 'Editar')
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

  function canonico(v: unknown): string {
    return JSON.stringify(v, (_, x: unknown) =>
      typeof x === 'object' && x !== null && !Array.isArray(x) ? Object.fromEntries(Object.entries(x).sort(([a], [b]) => a.localeCompare(b))) : x,
    )
  }

  onMount(() => {
    if (teclado.estado.config === null) void teclado.cargar()
    void Promise.all([recargar(), recargarCuentas()]).catch((e: unknown) => (errorGeneral = mensajeDe(e)))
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
    <SubNavegacion items={itemsSecciones} activa={seccion} testid="secciones-configuracion" />
    <div class="flex min-h-0 min-w-0 flex-1 flex-col gap-[0.75em] overflow-y-auto" data-testid="seccion-configuracion" data-seccion={seccion}>
      {#if config}
        {#key version}
          {#if seccion === 'comercio'}
            <Comercio comercio={config.comercio} guardar={guardarSeccion} />
          {:else if seccion === 'impresora'}
            <Impresora impresora={config.impresora} guardar={guardarSeccion} />
          {:else if seccion === 'impresion'}
            <Impresion flags={config.flags} guardar={guardarSeccion} />
          {:else if seccion === 'caja-y-teclas'}
            {#if teclado.estado.config}
              <Atajos
                bind:this={editorAtajos}
                atajos={config.atajos}
                config={teclado.estado.config}
                {cliente}
                guardar={guardarSeccion}
                {pedirPin}
                {recargar}
              />
            {/if}
          {:else if seccion === 'genericos'}
            <Genericos {cliente} categorias={() => productosApi.listarCategorias()} {pedirPin} />
          {:else if seccion === 'balanza'}
            {#if config.balanza}
              <Balanza balanza={config.balanza} flags={config.flags} guardar={guardarSeccion} />
            {/if}
          {:else if seccion === 'pin'}
            <PinDueno {cliente} />
          {:else if seccion === 'cuentas-de-cobro'}
            <CuentasCobro {admin} {cuentas} recargar={recargarCuentas} {pedirPin} {mp} {abrirCuenta} />
          {:else if seccion === 'cobros-recibidos'}
            {#if config.cobros_recibidos}
              <ConfigCobrosRecibidos cobrosRecibidos={config.cobros_recibidos} guardar={guardarSeccion} />
            {/if}
          {:else if seccion === 'facturacion'}
            <Cuits {admin} {cuits} recargar={recargarCuentas} {pedirPin} fiscal={fiscal.cuits} {abrirFiscal} {abrirRubros} />
          {:else if seccion === 'tope-anual'}
            <TopeAnual {pedirPin} />
          {:else if seccion === 'backup'}
            <BackupDrive backups={backupsApi} {pedirPin} />
          {:else}
            <Flags flags={config.flags} guardar={guardarSeccion} />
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

{#if enRubros}
  <div inert={pedido !== null}>
    <RubrosCuit
      fiscal={fiscalApi}
      cuit={enRubros.cuit}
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
      entorno={fiscal.entorno}
      recargar={recargarCuentas}
      {pedirPin}
      aviso={pedido === null ? avisoLector : ''}
      onCerrar={() => void cerrarFiscal()}
    />
  </div>
{/if}

{#if pedido}
  <ModalPIN accion={pedido.accion} alTerminar={pedido.alTerminar} aviso={avisoLector} motivo={pedido.motivo} />
{/if}
