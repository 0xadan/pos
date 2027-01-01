<script lang="ts">
  // «Copias de seguridad» (RF-25, RN-07, CP-19; láminas H-Copias-de-seguridad, H-Conectar-Drive y H-Recuperar-copia): a la
  // izquierda las últimas copias y «Hacer una copia ahora»; a la derecha Google Drive, la contraseña y «Recuperar una
  // copia». La primera vez (o si Google rechaza los datos) «Conectar» pide el ID y el secreto de cliente en una ventana:
  // no se enlazan al estado, se leen de los campos al enviar y se vacían (RNF-04).
  // La lista se vuelve a pedir cada 5 s (API local) solo mientras hay filas por subir o subiendo.
  import { onMount, untrack } from 'svelte'
  import {
    MOTIVO_PIN_CONECTAR,
    MOTIVO_PIN_DESCONECTAR,
    SONDEO_LISTA_MS,
    TEXTO_NO_CARGA,
    debeSondearLista,
    esErrorDeDatos,
    esErrorDeDisco,
    faltaContrasena,
    fechaHoraFila,
    motivoSubida,
    textoCopiaNoHecha,
    textoErrorConectar,
    textoYaNoEsta,
    varianteConectar,
    ventanaDeEspera,
  } from '../../lib/backupDrive'
  import type { Backup, ClienteBackups, ClienteOAuth, ConexionDrive, EstadoBackupDrive, EstadoFrase } from '../../lib/backupsApi'
  import { crearClienteSalud, type Aviso as AvisoSalud } from '../../lib/saludApi'
  import { AVISO_SIN_FRASE } from '../../lib/fraseBackup'
  import { operador } from '../../stores/operador.svelte'
  import { api } from '../../stores/sesion.svelte'
  import Aviso from '../base/Aviso.svelte'
  import Boton from '../base/Boton.svelte'
  import Estado, { type TonoEstado } from '../base/Estado.svelte'
  import EstadoVacio from '../base/EstadoVacio.svelte'
  import Panel from '../base/Panel.svelte'
  import Tabla from '../base/Tabla.svelte'
  import type { ColumnaTabla } from '../base/tabla'
  import Ventana from '../base/Ventana.svelte'
  import BackupEsperando from './BackupEsperando.svelte'
  import { mensajeDe, type PedirPin } from './comun'
  import FraseBackup from './FraseBackup.svelte'
  import RecuperarCopia from './RecuperarCopia.svelte'
  import Resultado from './Resultado.svelte'
  import SeccionConfig from './SeccionConfig.svelte'
  import { cuandoVisible } from '../../lib/fechaAR'

  // `frase` (T-PC6-14, solo Dueño): el estado y la ventana de la contraseña los lleva Configuración.
  let {
    backups,
    pedirPin,
    frase,
  }: {
    backups: ClienteBackups
    pedirPin: PedirPin
    frase?: { estado: EstadoFrase | null; noCarga: boolean; abrir: (origen: HTMLElement) => void; reintentar: () => void }
  } = $props()

  const salud = crearClienteSalud(api)

  let drive = $state<EstadoBackupDrive | null>(null)
  let lista = $state<Backup[]>([])
  let noCarga = $state(false)
  let ocupado = $state(false)
  let pidiendoDatos = $state(false)
  let aviso = $state('')
  let estado = $state('')
  let errorDatos = $state('')
  let esperando = $state<ConexionDrive | null>(null)
  let recuperar = $state<{ id: number; creadoEn: string } | null>(null)
  let sinProbar = $state<AvisoSalud | null>(null)
  let campoId = $state<HTMLInputElement>()
  let campoSecreto = $state<HTMLInputElement>()
  let vista = true
  // Sin contraseña hay un solo cartel, arriba, con el botón que lo arregla (propuesta 0160, punto 4).
  const faltaFrase = $derived(frase?.estado?.cargada === false)

  const sinSubir = $derived(lista.find((b) => b.subida?.estado === 'ERROR' && textoYaNoEsta(b) === null))
  const ultimaSubida = $derived(lista.flatMap((b) => (b.subida?.subidoEn ? [b.subida.subidoEn] : [])).sort().at(-1) ?? null)
  const dias = $derived(typeof sinProbar?.datos.dias === 'number' ? sinProbar.datos.dias : null)

  async function cargar(): Promise<void> {
    try {
      const [d, l] = await Promise.all([backups.estadoDrive(), backups.listar()])
      if (!vista) return
      drive = d
      lista = l
      noCarga = false
      if (d.estado !== 'DESCONECTADA') pidiendoDatos = false
    } catch {
      if (vista) noCarga = true
    }
  }

  // El código a medio autorizar se vuelve a mostrar solo al Dueño (F-036); el operador puede llegar después que Drive.
  $effect(() => {
    const c = ventanaDeEspera(drive?.conexion ?? null, operador.estado.rol === 'DUENO')
    if (c !== null)
      untrack(() => {
        if (esperando === null) esperando = c
      })
  })

  async function cargarAvisoPrueba(): Promise<void> {
    try {
      sinProbar = (await salud.avisos()).find((a) => a.codigo === 'RESTAURACION_SIN_PROBAR') ?? null
    } catch {
      sinProbar = null
    }
  }

  async function recargarLista(): Promise<void> {
    try {
      const l = await backups.listar()
      if (vista) lista = l
    } catch {
      // Se vuelve a probar en el próximo sondeo.
    }
  }

  /** Acción con PIN del Dueño y su resultado arriba. `alFallar` se queda con el error que resuelve de otra forma. */
  async function conPin(accion: (pin: string) => Promise<unknown>, mensaje: string, alFallar?: (e: unknown) => boolean): Promise<boolean> {
    if (ocupado) return false
    aviso = ''
    estado = ''
    ocupado = true
    try {
      if (!(await pedirPin(accion))) return false
      estado = mensaje
      await cargar()
      return true
    } catch (e) {
      if (!alFallar?.(e)) aviso = mensajeDe(e)
      return false
    } finally {
      ocupado = false
    }
  }

  /** Sin contraseña, el Dueño va directo a cargarla: el mensaje del servidor manda a esta misma pantalla. */
  async function copiarAhora(origen: HTMLElement): Promise<void> {
    await conPin(
      (pin) => backups.copiarAhora(pin),
      'Copia hecha.',
      (e) => {
        if (!faltaContrasena(e) || !frase?.estado) return false
        frase.abrir(origen)
        return true
      },
    )
  }

  async function yaLoProbe(): Promise<void> {
    if (await conPin((pin) => backups.registrarPrueba(pin), 'Prueba anotada.')) sinProbar = null
  }

  function datosCliente(): ClienteOAuth | undefined {
    if (!pidiendoDatos) return undefined
    const clientId = campoId?.value.trim() ?? ''
    const clientSecret = campoSecreto?.value.trim() ?? ''
    return clientId === '' && clientSecret === '' ? undefined : { clientId, clientSecret }
  }

  async function conectar(): Promise<void> {
    if (ocupado) return
    // Sin datos de Google guardados, primero se piden.
    if (drive?.estado === 'DESCONECTADA' && !drive.tieneCliente && !pidiendoDatos) {
      aviso = ''
      errorDatos = ''
      pidiendoDatos = true
      return
    }
    aviso = ''
    estado = ''
    errorDatos = ''
    const datos = datosCliente()
    const r: { conexion: ConexionDrive | null } = { conexion: null }
    ocupado = true
    try {
      const hecho = await pedirPin(async (pin) => {
        r.conexion = await backups.conectar(pin, datos)
      }, MOTIVO_PIN_CONECTAR)
      if (!hecho || r.conexion === null) return
      if (campoId) campoId.value = ''
      pidiendoDatos = false
      esperando = r.conexion
    } catch (e) {
      // Los datos rechazados se corrigen en su ventana, aunque estuvieran guardados.
      if (esErrorDeDatos(e)) {
        errorDatos = textoErrorConectar(e)
        pidiendoDatos = true
      } else {
        pidiendoDatos = false
        aviso = textoErrorConectar(e)
      }
    } finally {
      // El secreto no queda en la pantalla: se vacía siempre.
      if (campoSecreto) campoSecreto.value = ''
      ocupado = false
    }
  }

  function alTeclearDatos(ev: KeyboardEvent): void {
    if (ev.key !== 'Enter' || ev.isComposing) return
    ev.preventDefault()
    void conectar()
  }

  function cerrarDatos(): void {
    pidiendoDatos = false
    errorDatos = ''
    if (campoId) campoId.value = ''
    if (campoSecreto) campoSecreto.value = ''
  }

  async function desconectar(): Promise<void> {
    if (ocupado) return
    aviso = ''
    ocupado = true
    try {
      const confirmar = { titulo: '¿Desconectar Google Drive?', texto: 'Las copias dejan de subirse a Drive. Las que ya están subidas no se borran.', boton: 'Desconectar', peligro: true }
      if (await pedirPin((pin) => backups.desconectar(pin), MOTIVO_PIN_DESCONECTAR, confirmar)) await cargar()
    } catch (e) {
      aviso = mensajeDe(e)
    } finally {
      ocupado = false
    }
  }

  async function reintentar(id: number): Promise<void> {
    if (ocupado) return
    aviso = ''
    ocupado = true
    try {
      await backups.reintentar(id)
      await cargar()
    } catch (e) {
      aviso = mensajeDe(e)
    } finally {
      ocupado = false
    }
  }

  $effect(() => {
    if (noCarga || !debeSondearLista(lista)) return
    const id = setInterval(() => void recargarLista(), SONDEO_LISTA_MS)
    return () => clearInterval(id)
  })

  onMount(() => {
    void cargar()
    if (frase) void cargarAvisoPrueba()
    return () => {
      vista = false
    }
  })

  const COLUMNAS: ColumnaTabla[] = [
    { id: 'cuando', titulo: 'Cuándo', ancho: 115 },
    { id: 'porque', titulo: 'Por qué se hizo' },
    { id: 'tamano', titulo: 'Tamaño', ancho: 60, derecha: true },
    { id: 'estado', titulo: 'Estado', ancho: 195 },
    { id: 'accion', titulo: 'Acciones', tituloOculto: true, ancho: 125 },
  ]

  const cuando = (iso: string): string => cuandoVisible(new Date(iso))
  const tamano = (bytes: number): string => (bytes >= 10_485_760 ? `${Math.round(bytes / 1_048_576)} MB` : `${(bytes / 1_048_576).toFixed(1).replace('.', ',')} MB`)
  const gigas = (bytes: number): string => `${(bytes / 1_073_741_824).toFixed(1).replace('.', ',')} GB`

  function porQue(b: Backup): string {
    // Todavía no llega del sistema (BACKEND-PENDIENTE, «Fidelidad al lienzo: backend que falta»).
    if (b.origen === 'ACTUALIZACION') return 'Antes de actualizar el sistema'
    if (b.origen === 'MANUAL') return b.cajeroNombre ? `A mano · ${b.cajeroNombre}` : 'A mano'
    return b.cajeroNombre ? `Cierre del turno de ${b.cajeroNombre}` : `Cierre del turno ${b.turnoId}`
  }

  const esDeDisco = (b: Backup): boolean => esErrorDeDisco(b.error)

  function estadoDe(b: Backup): { tono: TonoEstado; texto: string; clase?: string } {
    if (b.estado === 'SIN_FRASE' || b.estado === 'FALLIDO') return { tono: 'error', texto: textoCopiaNoHecha(b.estado, b.error) }
    const yaNoEsta = textoYaNoEsta(b)
    if (yaNoEsta !== null) return { tono: 'apagado', texto: yaNoEsta }
    switch (b.subida?.estado) {
      case 'SUBIENDO':
        // En marcha, no es una advertencia: gris (lámina H-Copias-de-seguridad).
        return { tono: 'espera', clase: 'text-tinta-suave!', texto: `Subiendo…${b.subida.progresoPb == null ? '' : ` ${Math.floor(b.subida.progresoPb / 100)} %`}` }
      case 'PENDIENTE':
        return { tono: 'espera', texto: 'Esperando para subir' }
      case 'ERROR': {
        const motivo = motivoSubida(b.subida.ultimoError)
        return { tono: 'error', texto: motivo ? `No se subió: ${motivo.startsWith('Google') || motivo.startsWith('Drive') ? motivo : motivo.charAt(0).toLowerCase() + motivo.slice(1)}` : 'No se subió' }
      }
      case 'SUBIDO':
        return { tono: 'listo', texto: 'Subida a Google Drive' }
      default:
        return { tono: 'info', texto: 'Solo en esta PC' }
    }
  }
</script>

{#snippet celda(b: Backup, c: ColumnaTabla)}
  {#if c.id === 'cuando'}{cuando(b.creadoEn)}
  {:else if c.id === 'porque'}<span title={porQue(b)}>{porQue(b)}</span>
  {:else if c.id === 'tamano'}{b.estado === 'CREADO' ? tamano(b.tamanoBytes) : '—'}
  {:else if c.id === 'estado'}
    {@const e = estadoDe(b)}
    <!-- El motivo se lee entero: si no entra en un renglón, sigue en otro. -->
    <Estado tono={e.tono} texto={e.texto} testid="backup-insignia" class="leading-tight whitespace-normal! [&>span]:whitespace-normal! {e.clase ?? ''}" />
  {:else if textoYaNoEsta(b) !== null}
    <!-- Sin el archivo no hay nada para recuperar ni para volver a subir. -->
  {:else if b.subida?.estado === 'ERROR'}
    <Boton tamano="renglon" disabled={ocupado} onclick={() => void reintentar(b.id)}>Reintentar</Boton>
  {:else if b.estado === 'FALLIDO' && esDeDisco(b)}
    <Boton tamano="renglon" href="#/configuracion/diagnostico">Ver el disco</Boton>
  {:else if frase && b.estado === 'CREADO' && b.subida?.estado !== 'SUBIENDO'}
    <Boton tamano="renglon" onclick={() => (recuperar = { id: b.id, creadoEn: b.creadoEn })}>Recuperar</Boton>
  {/if}
{/snippet}

{#snippet vacio()}<EstadoVacio titulo="Todavía no hay copias." testid="backup-vacio" />{/snippet}

<SeccionConfig titulo="Copias de seguridad" testid="seccion-backup" claseCuerpo="flex gap-3 max-[1439px]:flex-col">
  {#snippet avisos()}
    <Resultado {estado} />
    {#if faltaFrase && frase}
      <Aviso tipo="error" titulo="Falta la contraseña de las copias." texto={AVISO_SIN_FRASE} rol="alert" testid="frase-aviso" class="shrink-0">
        {#snippet acciones()}
          <Boton variante="principal" icono="candado" data-testid="cargar-contrasena" onclick={(ev) => frase.abrir(ev.currentTarget as HTMLElement)}>Cargar contraseña</Boton>
        {/snippet}
      </Aviso>
    {/if}
    {#if noCarga}
      <Aviso tipo="error" titulo={TEXTO_NO_CARGA} rol="alert" testid="backup-no-carga" accion={{ texto: 'Reintentar', onclick: () => void cargar() }} />
    {:else if aviso}
      <Aviso tipo="error" titulo={aviso} rol="alert" testid="backup-aviso" onCerrar={() => (aviso = '')} />
    {/if}
  {/snippet}

  {#if drive && !noCarga}
    <Panel titulo="Últimas copias" class="min-w-0 flex-1 max-[1439px]:flex-none" claseCuerpo="flex flex-col gap-2.5 overflow-y-auto p-3">
      {#snippet acciones()}
        <Boton tamano="encabezado" disabled={ocupado} data-testid="backup-ahora" onclick={(ev) => void copiarAhora(ev.currentTarget as HTMLElement)}>Hacer una copia ahora</Boton>
      {/snippet}
      {#if sinSubir}
        <Aviso tipo="atencion" titulo="La copia del {fechaHoraFila(sinSubir.creadoEn).split(' ')[0]} no se subió." texto="Quedó guardada en la PC. Se puede reintentar ahora." />
      {/if}
      <Tabla altoFila={38} columnas={COLUMNAS} filas={lista} clave={(b) => b.id} {celda} etiqueta="Últimas copias" testid="backup-lista" testidFila={(b) => `backup-fila-${b.turnoId ?? `m${b.id}`}`} {vacio} class="shrink-0" />
      <p class="m-0 text-detalle text-tinta-suave">
        Se hace sola en cada cierre de turno. Las fotos de productos y de boletas no entran en la copia.{#if frase && !sinProbar} Antes de recuperar te muestra qué se pierde.{/if}
      </p>
    </Panel>

    <div class="flex min-h-0 w-92 shrink-0 flex-col gap-3 overflow-y-auto max-[1439px]:w-full max-[1439px]:overflow-visible">
      <Panel titulo="Google Drive" class="shrink-0" testid="backup-drive">
        <div class="flex flex-col gap-2.5" data-estado={drive.estado} data-testid="backup-drive-estado">
          {#if drive.estado === 'CONECTADA'}
            <Aviso tipo="listo" titulo="Conectado a Google Drive." texto="Las copias van a la carpeta «POS Backups»." />
            <dl class="m-0 rounded-control border border-linea text-control">
              <div class="flex h-7.5 items-center justify-between gap-2 border-b border-linea-renglon px-2.5"><dt>Última copia subida</dt><dd class="m-0 font-bold">{ultimaSubida ? cuando(ultimaSubida) : '—'}</dd></div>
              <div class="flex h-7.5 items-center justify-between gap-2 px-2.5"><dt>Espacio usado</dt><dd class="m-0 font-bold">{drive.espacioUsadoBytes == null ? '—' : gigas(drive.espacioUsadoBytes)}</dd></div>
            </dl>
            <div><Boton variante="peligro" disabled={ocupado} onclick={() => void desconectar()} aria-label="Desconectar · PIN">Desconectar</Boton></div>
          {:else}
            {#if drive.estado === 'REAUTORIZAR'}
              <Aviso tipo="atencion" titulo="Hay que volver a conectar con Google Drive." texto="Mientras tanto, las copias quedan solo en esta PC." />
            {:else}
              <Aviso tipo="error" titulo="Sin conectar a Google Drive." texto="Las copias quedan solo en esta PC: si se rompe, se pierde todo." />
            {/if}
            <div>
              <Boton variante={varianteConectar(frase?.estado)} disabled={ocupado} onclick={() => void conectar()} aria-label="Conectar con Google Drive · PIN">Conectar con Google Drive</Boton>
            </div>
          {/if}
        </div>
      </Panel>

      {#if frase?.estado?.cargada}
        <FraseBackup estado={frase.estado} abrir={frase.abrir} />
      {:else if frase?.noCarga}
        <Aviso tipo="error" titulo={TEXTO_NO_CARGA} rol="alert" testid="frase-no-carga" accion={{ texto: 'Reintentar', onclick: frase.reintentar }} />
      {/if}

      <!-- El panel aparece solo cuando toca probar una copia; el resto del tiempo alcanza la frase al pie de la tabla. -->
      {#if frase && sinProbar}
        <Panel titulo="Recuperar una copia" class="shrink-0 grow">
            <Aviso tipo="atencion" titulo={dias === null ? 'Todavía no se probó recuperar una copia.' : `Hace ${dias} días que no se prueba recuperar una copia.`} texto="Conviene probarlo una vez por mes, en otra PC." accion={{ texto: 'Ya lo probé', onclick: () => void yaLoProbe() }} />
          <p class="m-0 text-detalle text-tinta-suave">
            Antes de recuperar te muestra qué se pierde. «Ya lo probé» apaga el aviso por 30 días.
          </p>
        </Panel>
      {/if}
    </div>
  {/if}
</SeccionConfig>

{#if pidiendoDatos}
  <Ventana titulo="Datos de Google" testid="backup-datos" cerrarDeshabilitado={ocupado} onCerrar={cerrarDatos}>
    <p class="m-0 text-control text-tinta-suave">La primera vez hacen falta el ID y el secreto de cliente de Google. Los prepara quien te instala el sistema.</p>
    <div class="flex flex-col gap-2">
      <label class="flex flex-col gap-0.75 text-minimo font-semibold text-tinta-suave">
        ID de cliente de Google
        <input bind:this={campoId} data-foco-inicial id="backup-client-id" class="h-8.5 rounded-control border border-borde-control bg-superficie px-2.5 text-texto font-medium text-tinta aria-[invalid=true]:border-error" type="text" autocomplete="off" spellcheck="false" onkeydown={alTeclearDatos} aria-invalid={errorDatos ? 'true' : undefined} aria-describedby={errorDatos ? 'backup-datos-error' : undefined} />
      </label>
      <label class="flex flex-col gap-0.75 text-minimo font-semibold text-tinta-suave">
        Secreto de cliente
        <input bind:this={campoSecreto} id="backup-client-secret" class="h-8.5 rounded-control border border-borde-control bg-superficie px-2.5 text-texto font-medium text-tinta aria-[invalid=true]:border-error" type="password" autocomplete="off" onkeydown={alTeclearDatos} aria-invalid={errorDatos ? 'true' : undefined} aria-describedby={errorDatos ? 'backup-datos-error' : undefined} />
      </label>
      {#if errorDatos}<p id="backup-datos-error" class="m-0 text-detalle font-semibold text-error" role="alert">{errorDatos}</p>{/if}
    </div>
    {#snippet pie()}
      <Boton data-testid="backup-datos-cancelar" disabled={ocupado} onclick={cerrarDatos}>Volver</Boton>
      <Boton variante="principal" disabled={ocupado} onclick={() => void conectar()} aria-label="Conectar · PIN">Conectar</Boton>
    {/snippet}
  </Ventana>
{/if}

{#if esperando}
  <BackupEsperando
    {backups}
    conexion={esperando}
    {pedirPin}
    onConectada={() => {
      esperando = null
      void cargar()
    }}
    onCerrar={() => {
      esperando = null
      void cargar()
    }}
    onPedirNuevo={() => {
      esperando = null
      void conectar()
    }}
  />
{/if}

{#if recuperar}
  <RecuperarCopia {backups} copiaId={recuperar.id} creadoEn={recuperar.creadoEn} onCerrar={() => (recuperar = null)} />
{/if}
