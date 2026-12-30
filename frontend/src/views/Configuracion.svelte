<script lang="ts">
  // Configuración (#/configuracion/<sección>, sin tecla): cada cambio pide el PIN del
  // Dueño y lo valida el backend (RN-21, RNF-10). El lector acá no hace nada
  // más que sonar el error (RN-15). T-PC1-24. T-DIS-06 tanda 0 (decisión 3): 17 secciones en cuatro grupos
  // (T-DIS-10, propuesta 0057: «Opciones» se repartió por tema), una por vez, con la sub-navegación a la izquierda; la sección vive en la ruta (lib/gestion).
  // T-PC4-02 tanda 4: «Usuarios» (solo con el Dueño verificado) y, con un Cajero, sin Usuarios, Facturación ni Tope anual.
  // Carril C: cada sección va en SeccionConfig; el alta de cuentas en CuentaEditar; la edición, en la ficha de «Cuentas de cobro».
  import { onMount, tick, untrack } from 'svelte'
  import Atajos from '../components/configuracion/Atajos.svelte'
  import BackupDrive from '../components/configuracion/BackupDrive.svelte'
  import FraseModal from '../components/configuracion/FraseModal.svelte'
  import ConfigCobrosRecibidos from '../components/configuracion/ConfigCobrosRecibidos.svelte'
  import CuentaEditar from '../components/configuracion/CuentaEditar.svelte'
  import ModalComisiones from '../components/configuracion/ModalComisiones.svelte'
  import CuentasCobro from '../components/configuracion/CuentasCobro.svelte'
  import DatosFiscalesCuit from '../components/configuracion/DatosFiscalesCuit.svelte'
  import Cuits from '../components/configuracion/Cuits.svelte'
  import AsistenteIA from '../components/configuracion/AsistenteIA.svelte'
  import Diagnostico from '../components/configuracion/Diagnostico.svelte'
  import Dispositivos from '../components/configuracion/Dispositivos.svelte'
  import LocalYEquipos from '../components/configuracion/LocalYEquipos.svelte'
  import FlagsCaja from '../components/configuracion/FlagsCaja.svelte'
  import ControlarLotes from '../components/configuracion/ControlarLotes.svelte'
  import FlagsCobros from '../components/configuracion/FlagsCobros.svelte'
  import PreciosStock from '../components/configuracion/PreciosStock.svelte'
  import RecargosCuotas from '../components/configuracion/RecargosCuotas.svelte'
  import ModalPIN from '../components/configuracion/ModalPIN.svelte'
  import PinDueno from '../components/configuracion/PinDueno.svelte'
  import UsuarioAlta from '../components/configuracion/UsuarioAlta.svelte'
  import UsuarioBaja from '../components/configuracion/UsuarioBaja.svelte'
  import UsuarioVistaSimple from '../components/configuracion/UsuarioVistaSimple.svelte'
  import UsuarioCambioPin from '../components/configuracion/UsuarioCambioPin.svelte'
  import Usuarios from '../components/configuracion/Usuarios.svelte'
  import { GUARDADO, GUARDADO_SIN_APLICAR, SIN_CAMBIOS, mensajeDe, type ConfirmarAccion, type GuardarSeccion, type GuardarVarias, type MotivoPin, type PedirPin } from '../components/configuracion/comun'
  import EncabezadoPantalla from '../components/base/EncabezadoPantalla.svelte'
  import Aviso from '../components/base/Aviso.svelte'
  import Boton from '../components/base/Boton.svelte'
  import Cargando from '../components/base/Cargando.svelte'
  import ErrorCarga from '../components/base/ErrorCarga.svelte'
  import Icono from '../components/base/Icono.svelte'
  import Panel from '../components/base/Panel.svelte'
  import SubNavegacion from '../components/gestion/SubNavegacion.svelte'
  import { cuentaDeComisiones, cuentaDeRuta, hrefGestion, hrefSeccionConfiguracion, seccionConfiguracionPermitida, seccionDelMenu, seccionesConfiguracionPara } from '../lib/gestion'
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
  import { crearClienteSalud, type Aviso as AvisoSalud } from '../lib/saludApi'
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
  const saludApi = crearClienteSalud(api)
  const audio = crearAudioWeb()

  let config = $state<Configuracion | null>(null)
  let cuits = $state<CuitMonotributo[]>([])
  let cuentas = $state<CuentaCobro[]>([])
  let fiscal = $state<ListaFiscal>({ entorno: '', cuits: [] })
  // Diálogo de datos fiscales: también fuera del fondo inerte.
  let enFiscal = $state<{ cuit: string; origen: HTMLElement } | null>(null)
  // Alta de una cuenta de cobro (la edición vive en la ficha, dentro de CuentasCobro).
  let enCuenta = $state<{ origen: HTMLElement } | null>(null)
  // Comisiones de una cuenta activa (RN-26, T-PC5-06 tanda 2).
  let enComisiones = $state<{ id: number; origen?: HTMLElement } | null>(null)
  let versionComisiones = $state(0)
  // El aviso de «Hoy» entra con las comisiones de esa cuenta abiertas (RN-26); el Cajero no las ve.
  const comisionesDeRuta = $derived(cuentaDeComisiones(ruta.partes))
  $effect(() => {
    if (comisionesDeRuta !== null && !esCajero && cuentas.some((c) => c.id === comisionesDeRuta)) enComisiones = { id: comisionesDeRuta }
  })
  const cuentaComisiones = $derived(cuentas.find((c) => c.id === enComisiones?.id))
  const cuitFiscal = $derived(fiscal.cuits.find((c) => c.cuit === enFiscal?.cuit))
  // Marcas de la lista: lo que hay para resolver en cada sección, según los avisos de salud.
  let avisosSalud = $state<AvisoSalud[]>([])
  const marcas = $derived.by(() => {
    const de = (s: (codigo: string) => boolean) => {
      const l = avisosSalud.filter((a) => s(a.codigo))
      return { cantidad: l.length, grave: l.some((a) => a.codigo === 'CERTIFICADO_VENCIDO' || a.codigo === 'CUENTA_MP_REVISAR') }
    }
    return {
      'cuentas-de-cobro': de((c) => c === 'CUENTA_MP_REVISAR'),
      facturacion: de((c) => c.startsWith('CERTIFICADO_')),
      backup: de((c) => c.startsWith('BACKUP_') || c === 'RESTAURACION_SIN_PROBAR'),
    }
  })
  let errorGeneral = $state('')
  let avisoLector = $state('')
  // Cambia para remontar las secciones con datos frescos (409).
  let version = $state(0)
  let pedido = $state<{
    accion: (pin: string) => Promise<unknown>
    alTerminar: (r: { hecho: boolean; error?: unknown }) => void
    motivo?: MotivoPin
    confirmar?: ConfirmarAccion
    siempre?: boolean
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
  let enUsuario = $state<{ tipo: 'alta' | 'pin' | 'baja' | 'vista'; usuario: UsuarioLista | null; origen: HTMLElement } | null>(null)
  // Frase del backup (T-PC6-14, solo Dueño): estado de la tarjeta y su modal (con su PIN), fuera del fondo inerte.
  let fraseEstado = $state<EstadoFrase | null>(null)
  let fraseNoCarga = $state(false)
  let enFrase = $state<{ origen: HTMLElement } | null>(null)
  const hayModal = $derived(pedido !== null || enFrase !== null || enFiscal !== null || enCuenta !== null || enComisiones !== null || enUsuario !== null)
  let editorAtajos = $state<ReturnType<typeof Atajos>>()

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
      usuarios = await operadorApi.listarUsuarios(true)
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

  function abrirUsuario(tipo: 'alta' | 'pin' | 'baja' | 'vista', usuario: UsuarioLista | null, origen: HTMLElement): void {
    avisoLector = ''
    enUsuario = { tipo, usuario, origen }
  }

  // Si el origen ya no está (la fila se fue con la baja), el foco vuelve a «Usuario nuevo».
  async function cerrarUsuario(): Promise<void> {
    const origen = enUsuario?.origen
    enUsuario = null
    await tick()
    if (origen?.isConnected) return origen.focus()
    document.querySelector<HTMLElement>('[data-testid="usuario-nuevo"]')?.focus()
  }

  const pedirPin: PedirPin = (accion, motivo, confirmar, siempre) =>
    new Promise((resolver, rechazar) => {
      errorGeneral = ''
      avisoLector = ''
      pedido = {
        accion,
        motivo,
        confirmar,
        siempre,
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

  function abrirFiscal(cuit: string, origen: HTMLElement): void {
    avisoLector = ''
    enFiscal = { cuit, origen }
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
    const previa = enComisiones
    enComisiones = null
    versionComisiones++
    // Se entró desde «Hoy»: la ruta queda en la sección, así no se vuelve a abrir.
    if (comisionesDeRuta !== null) location.replace(hrefSeccionConfiguracion('cuentas-de-cobro'))
    await tick()
    const origen = previa?.origen ?? document.querySelector<HTMLElement>(`[data-testid="cuenta-comisiones-${previa?.id}"]`)
    origen?.focus()
  }

  function abrirCuenta(_id: number | null, origen: HTMLElement): void {
    avisoLector = ''
    enCuenta = { origen }
  }

  async function cerrarCuenta(): Promise<void> {
    const origen = enCuenta?.origen
    enCuenta = null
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
    let sinAplicar = false
    const hecho = await pedirPin(async (pin) => {
      const r = await cliente.guardar(nombre, { huella: actual.huella, valores: { ...actual.valores, ...cambios }, pin })
      sinCambios = r.sinCambios
      sinAplicar = r.pendienteReinicio
    })
    if (!hecho) return ''
    await recargar()
    // Las teclas y el lector rigen al instante, también en esta pantalla.
    if (nombre === 'atajos' || nombre === 'flags') void teclado.cargar()
    return sinCambios ? SIN_CAMBIOS : sinAplicar ? GUARDADO_SIN_APLICAR : GUARDADO
  }

  // Varias partes con un solo PIN (T-DIS-19, «Local y equipos»): se mandan en orden; si una falla, las que siguen no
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

  // ADR 0133: al Dueño sin verificar se le pide el PIN acá mismo, como en el Asistente.
  async function ponerPin(): Promise<void> {
    errorGeneral = ''
    try {
      await pedirPin((pin) => operador.cambiar(operador.estado.usuarioId!, pin), { para: 'Para entrar', que: 'a Usuarios y PIN' }, undefined, true)
    } catch (e) {
      errorGeneral = mensajeDe(e)
    }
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

  // El aviso de retiro llega solo al Dueño verificado (RF-20): al entrar o salir se vuelve a leer la configuración.
  let quienVe = ''
  $effect(() => {
    const quien = `${operador.estado.usuarioId}:${operador.duenoVerificado}`
    if (quien === quienVe) return
    quienVe = quien
    // La primera lectura es la de onMount. Sin conexión no se avisa: al volver se lee de nuevo.
    untrack(() => {
      if (config !== null) void recargar().catch(() => undefined)
    })
  })

  // Al entrar a «Backup» el Dueño trae el estado de la frase (RNF-04).
  $effect(() => {
    if (seccion === 'backup' && operador.estado.rol === 'DUENO') untrack(() => void cargarFrase())
  })

  // Sin la configuración no hay nada que dibujar: se dice y se puede probar de nuevo.
  let noCargo = $state(false)
  async function cargar(): Promise<void> {
    noCargo = false
    errorGeneral = ''
    try {
      await Promise.all([recargar(), recargarCuentas()])
    } catch (e) {
      if (config === null) noCargo = true
      else errorGeneral = mensajeDe(e)
    }
  }

  onMount(() => {
    if (teclado.estado.config === null) void teclado.cargar()
    void (async () => {
      // El rol decide qué se pide: espera al operador si todavía no cargó.
      if (operador.estado.carga === 'cargando') await operador.cargar()
      operadorVisto = operador.estado.usuarioId
      void saludApi.avisos().then(
        (l) => (avisosSalud = l),
        () => {},
      )
      await cargar()
    })().catch((e: unknown) => (errorGeneral = mensajeDe(e)))
    return instalarLector<Record<string, string> | undefined>({
      umbralMs: () => teclado.estado.config?.lectorUmbralMs ?? UMBRAL_POR_DEFECTO_MS,
      contexto: () => editorAtajos?.instantanea(),
      alLeer: (codigo, previas) => {
        // «Diagnóstico» tiene un campo para probar el lector: ahí la lectura es bienvenida (RN-15).
        const prueba = document.activeElement
        if (!hayModal && prueba instanceof HTMLInputElement && prueba.dataset.pruebaLector !== undefined) {
          prueba.value = codigo
          prueba.dispatchEvent(new CustomEvent('lectura-prueba'))
          return
        }
        audio.error()
        // Las ventanas propias de cada sección también lo avisan.
        if (hayModal || document.querySelector('[role="dialog"]')) avisoLector = AVISO_MODAL
        if (previas) editorAtajos?.restaurarInstantanea(previas)
      },
    })
  })
</script>

<div class="relative flex min-h-0 flex-1 flex-col gap-3" inert={hayModal}>
  <EncabezadoPantalla titulo="Configuración" class="-mx-3 -mt-3" />
  {#if errorGeneral}
    <Aviso tipo="error" titulo={errorGeneral} rol="alert" class="shrink-0" />
  {/if}
  <div class="flex min-h-0 flex-1 gap-3">
    <SubNavegacion items={itemsSecciones} activa={seccionDelMenu(seccion)} {marcas} testid="secciones-configuracion" />
    <div class="flex min-h-0 min-w-0 flex-1 flex-col gap-3 overflow-y-auto" data-testid="seccion-configuracion" data-seccion={seccion}>
      {#if !config}
        {#if noCargo}
          <ErrorCarga mensaje="No se pudo cargar la configuración." testid="configuracion-no-carga" onReintentar={() => void cargar()} />
        {:else}
          <Cargando class="m-auto" role="status" />
        {/if}
      {:else}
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
                {pedirPin}
                {recargar}
              >
                {#snippet pie()}
                  {#if config}<FlagsCaja flags={config.flags} guardar={guardarSeccion} duenoVerificado={operador.duenoVerificado} />{/if}
                {/snippet}
              </Atajos>
            {/if}
          {:else if seccion === 'fiado'}
            <PreciosStock flags={config.flags} guardar={guardarSeccion} pedirPin={esCajero ? undefined : pedirPin} />
          {:else if (seccion === 'pin' || seccion === 'usuarios') && !operador.duenoVerificado}
            <!-- RN-21: la sección se ve en el menú; para entrar hace falta el PIN del Dueño. -->
            <Panel titulo="Usuarios y PIN" class="flex-1" claseCuerpo="flex flex-col items-center justify-center gap-2 p-3 text-center text-tinta-suave" testid="usuarios-falta-pin">
              <Icono nombre="candado" tamano={34} />
              <b class="text-panel text-tinta">Falta tu PIN</b>
              <span class="max-w-95 text-control">Poné tu PIN de Dueño para ver los usuarios y cambiar los PIN.</span>
              <Boton tamano="encabezado" data-testid="usuarios-poner-pin" onclick={() => void ponerPin()}>Poner el PIN</Boton>
            </Panel>
          {:else if seccion === 'pin'}
            <Boton class="w-fit" href="#/configuracion/usuarios" data-testid="volver-usuarios">← Usuarios y PIN</Boton>
            <PinDueno {cliente} />
          {:else if seccion === 'usuarios'}
            <Usuarios
              {usuarios}
              error={errorUsuarios}
              reintentar={() => void cargarUsuarios()}
              recargar={cargarUsuarios}
              {pedirPin}
              abrirAlta={(o) => abrirUsuario('alta', null, o)}
              abrirVistaSimple={(u, o) => abrirUsuario('vista', u, o)}
              abrirCambioPin={(u, o) => abrirUsuario('pin', u, o)}
              abrirBaja={(u, o) => abrirUsuario('baja', u, o)}
            />
          {:else if seccion === 'cuentas-de-cobro' || seccion === 'cobros-recibidos'}
            <CuentasCobro
              {admin}
              {cuentas}
              {cuits}
              recargar={recargarCuentas}
              {pedirPin}
              llaves={config.flags.valores}
              guardarLlaves={guardarSeccion}
              {mp}
              {cobrosApi}
              {facturacionApi}
              {comisionesApi}
              rubros={() => productosApi.listarRubros(false)}
              {abrirCuenta}
              {abrirComisiones}
              {versionComisiones}
              fiado={config.flags.valores.fiado_enabled === true}
              cuentaInicial={cuentaDeRuta(ruta.partes)}
              enOpciones={seccion === 'cobros-recibidos'}
              aviso={pedido === null ? avisoLector : ''}
            >
              {#snippet opciones()}
                {#if config}
                  <FlagsCobros flags={config.flags} guardar={guardarSeccion} />
                  <ControlarLotes flags={config.flags} guardar={guardarSeccion} />
                  {#if config.recargos_cuotas && !esCajero}
                    <RecargosCuotas seccion={config.recargos_cuotas} guardar={guardarSeccion} />
                  {/if}
                  {#if config.cobros_recibidos}
                    <ConfigCobrosRecibidos cobrosRecibidos={config.cobros_recibidos} guardar={guardarSeccion} />
                  {/if}
                {/if}
              {/snippet}
            </CuentasCobro>
          {:else if seccion === 'facturacion' || seccion === 'tope-anual'}
            <Cuits {admin} {cuits} recargar={recargarCuentas} {pedirPin} fiscal={fiscal.cuits} entorno={fiscal.entorno} abrirCertificado={abrirFiscal} />
          {:else if seccion === 'dispositivos'}
            <Dispositivos {pedirPin} avisoLector={pedido === null ? avisoLector : ''} alCambiarVentana={() => (avisoLector = '')} />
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

{#if enCuenta}
  <div inert={pedido !== null}>
    <CuentaEditar {cuits} {admin} recargar={recargarCuentas} {pedirPin} aviso={pedido === null ? avisoLector : ''} onCerrar={() => void cerrarCuenta()} />
  </div>
{/if}

{#if enComisiones && cuentaComisiones}
  <div inert={pedido !== null}>
    <ModalComisiones cuenta={cuentaComisiones} cliente={comisionesApi} {pedirPin} aviso={pedido === null ? avisoLector : ''} onCerrar={() => void cerrarComisiones()} />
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
    {:else if enUsuario.usuario && enUsuario.tipo === 'vista'}
      <UsuarioVistaSimple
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
  <ModalPIN accion={pedido.accion} alTerminar={pedido.alTerminar} aviso={avisoLector} motivo={pedido.motivo} confirmar={pedido.confirmar} siempre={pedido.siempre} />
{/if}
