<script lang="ts">
  // Sección «Backup» de Configuración (T-PC4-03 parte b; RF-25, RN-07, CP-19; dibujos Backup* de Almacén y
  // docs/tareas/T-PC4-03/diseno.md). Tarjeta Google Drive (Desconectada sin y con datos, Conectada, Reautorizar),
  // errores al conectar con el texto del backend, «Últimos backups» (10), vacío y «No se pudo cargar el backup.».
  // Conectar y desconectar piden el PIN (RN-21, lo valida el backend). El ID y el secreto de cliente no se enlazan al
  // estado: se leen de los campos al enviar y se vacían al recibir el código. La lista se vuelve a pedir cada 5 s
  // (API local) solo mientras hay filas por subir o subiendo y la sección está a la vista.
  import { PENDIENTE } from '../../lib/pendientesGestion'
  import Candado from './Candado.svelte'
  import { onMount } from 'svelte'
  import {
    MOTIVO_PIN_CONECTAR,
    MOTIVO_PIN_DESCONECTAR,
    SONDEO_LISTA_MS,
    TEXTO_NO_CARGA,
    esErrorDeDatos,
    textoErrorConectar,
    debeSondearLista,
    fechaHoraFila,
    insigniaBackup,
    partirAviso,
    segundaLinea,
    tarjetaDrive,
  } from '../../lib/backupDrive'
  import type { Backup, ClienteBackups, ClienteOAuth, ConexionDrive, EstadoBackupDrive, EstadoFrase } from '../../lib/backupsApi'
  import { AVISO_SIN_FRASE } from '../../lib/fraseBackup'
  import AvisoGestion from '../gestion/AvisoGestion.svelte'
  import CampoGestion from '../gestion/CampoGestion.svelte'
  import { crearClienteConfiguracionPaneles, mensajePendiente } from '../../lib/configuracionPanelesApi'
  import Insignia from '../gestion/Insignia.svelte'
  import BackupEsperando from './BackupEsperando.svelte'
  import FraseBackup from './FraseBackup.svelte'
  import { CLASE_BOTON_SUAVE, mensajeDe, type PedirPin } from './comun'
  import SeccionConfig from './SeccionConfig.svelte'

  // `frase` (T-PC6-14, solo Dueño): la tarjeta «Frase del backup» va debajo de la de Drive; su estado y su modal los lleva Configuración.
  let {
    backups,
    pedirPin,
    frase,
  }: {
    backups: ClienteBackups
    pedirPin: PedirPin
    frase?: { estado: EstadoFrase | null; noCarga: boolean; abrir: (origen: HTMLElement) => void; reintentar: () => void }
  } = $props()

  const paneles = crearClienteConfiguracionPaneles()
  let avisoPendiente = $state('')

  /** «Recuperar una copia» y «Hacer copia ahora»: sin backend todavía, avisan en ámbar. */
  async function pendiente(accion: () => Promise<unknown>): Promise<void> {
    avisoPendiente = ''
    try {
      await accion()
    } catch (e) {
      avisoPendiente = mensajePendiente(e)
    }
  }

  let drive = $state<EstadoBackupDrive | null>(null)
  let lista = $state<Backup[]>([])
  let noCarga = $state(false)
  let ocupado = $state(false)
  let cambiarDatos = $state(false)
  let aviso = $state('')
  let errorDatos = $state('')
  let esperando = $state<ConexionDrive | null>(null)
  let ahora = $state(new Date())
  let campoId = $state<HTMLInputElement>()
  let campoSecreto = $state<HTMLInputElement>()
  let vista = true

  const SEPARADOR = ' · '
  // Dibujo BackupDatosRechazados: relleno 14 y el borde rojo por dentro (el campo sigue midiendo 52).
  const CLASE_CAMPO_GOOGLE = 'campo-gestion px-[0.8235em] aria-[invalid=true]:shadow-[inset_0_0_0_1px_var(--color-error)]'
  const conFormulario = $derived(drive?.estado === 'DESCONECTADA' && (!drive.tieneCliente || cambiarDatos))
  const tarjeta = $derived(drive ? tarjetaDrive(drive.estado) : null)
  const partes = $derived(partirAviso(aviso))

  async function cargar(): Promise<void> {
    try {
      const [d, l] = await Promise.all([backups.estadoDrive(), backups.listar()])
      if (!vista) return
      drive = d
      lista = l
      ahora = new Date()
      noCarga = false
      if (d.estado !== 'DESCONECTADA') cambiarDatos = false
      if (d.conexion !== null && esperando === null) esperando = d.conexion
    } catch {
      if (vista) noCarga = true
    }
  }

  async function recargarLista(): Promise<void> {
    try {
      const l = await backups.listar()
      if (!vista) return
      lista = l
      ahora = new Date()
    } catch {
      // Se vuelve a probar en el próximo sondeo.
    }
  }

  function datosCliente(): ClienteOAuth | undefined {
    if (!conFormulario) return undefined
    const clientId = campoId?.value.trim() ?? ''
    const clientSecret = campoSecreto?.value.trim() ?? ''
    return clientId === '' && clientSecret === '' ? undefined : { clientId, clientSecret }
  }

  async function conectar(): Promise<void> {
    if (ocupado) return
    aviso = ''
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
      esperando = r.conexion
    } catch (e) {
      if (conFormulario && esErrorDeDatos(e)) errorDatos = textoErrorConectar(e)
      else aviso = textoErrorConectar(e)
    } finally {
      // El secreto no queda en la pantalla: se vacía siempre (conectó, falló o se canceló el PIN).
      if (campoSecreto) campoSecreto.value = ''
      ocupado = false
    }
  }

  /** Enter en cualquiera de los dos campos conecta, como el botón de arriba. */
  function alTeclearDatos(ev: KeyboardEvent): void {
    if (ev.key !== 'Enter' || ev.isComposing) return
    ev.preventDefault()
    void conectar()
  }

  /** «Cambiar datos» se puede dejar: vuelve a la tarjeta de antes y no guarda nada. */
  function cancelarCambioDatos(): void {
    cambiarDatos = false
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

  async function reintentar(b: Backup): Promise<void> {
    if (ocupado) return
    aviso = ''
    ocupado = true
    try {
      await backups.reintentar(b.id)
      await cargar()
    } catch (e) {
      aviso = mensajeDe(e)
    } finally {
      ocupado = false
    }
  }

  async function alConectarse(): Promise<void> {
    esperando = null
    await cargar()
  }

  async function alCerrarEspera(): Promise<void> {
    esperando = null
    await cargar()
  }

  async function reintentarCarga(): Promise<void> {
    if (ocupado) return
    ocupado = true
    try {
      await cargar()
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
    return () => {
      vista = false
    }
  })
</script>

<SeccionConfig titulo="Copias de seguridad" testid="seccion-backup">
  {#snippet accion()}
    {#if drive && !noCarga && drive.estado !== 'CONECTADA'}
      <button type="button" class="boton-gestion-primario bg-marca hover:bg-marca-oscuro" disabled={ocupado} onclick={() => void conectar()} aria-label="Conectar Google Drive · PIN"><Candado />Conectar Google Drive</button>
    {:else if drive && !noCarga}
      <!-- Lienzo 00f4 (ConfBackupConectada): «Recuperar una copia» y «Hacer copia ahora»; el backend todavía no los tiene (PENDIENTE). -->
      {#if PENDIENTE.recuperarCopia}
        <button type="button" class="boton-gestion" data-testid="backup-recuperar" onclick={() => void pendiente(() => paneles.recuperarCopia())}>Recuperar una copia</button>
      {/if}
      {#if PENDIENTE.copiaAhora}
        <button type="button" class="boton-gestion-primario" data-testid="backup-ahora" onclick={() => void pendiente(() => paneles.hacerCopiaAhora())}>Hacer copia ahora</button>
      {/if}
    {/if}
  {/snippet}
  {#snippet avisos()}
    {#if avisoPendiente}<AvisoGestion tono="aviso" texto={avisoPendiente} testid="backup-pendiente" onCerrar={() => (avisoPendiente = '')} />{/if}
    {#if frase?.estado && !frase.estado.cargada && !noCarga}
      <div
        class="flex min-h-[3.25em] shrink-0 items-center gap-[0.75em] rounded-[0.75em] border border-error-borde bg-error-fondo py-[0.1875em] pr-[0.25em] pl-[0.75em] leading-[normal] text-error-texto"
        role="alert"
        data-testid="frase-aviso"
      >
        <span aria-hidden="true" class="flex size-[1.75em] shrink-0 items-center justify-center rounded-full bg-error font-black text-white">✕</span>
        <b class="min-w-0 flex-1 text-[0.9375em] font-bold">{AVISO_SIN_FRASE}</b>
      </div>
    {/if}
    {#if noCarga}
      <div
        class="flex min-h-[3.25em] shrink-0 items-center gap-[0.75em] rounded-[0.75em] border border-error-borde bg-error-fondo py-[0.1875em] pr-[0.25em] pl-[0.75em] leading-[normal] text-error-texto"
        role="alert"
        data-testid="backup-no-carga"
      >
        <span aria-hidden="true" class="flex size-[1.75em] shrink-0 items-center justify-center rounded-full bg-error font-black text-white">✕</span>
        <b class="min-w-0 flex-1 text-[0.9375em] font-bold">{TEXTO_NO_CARGA}</b>
        <button type="button" class="boton-fila border-current font-bold text-current" disabled={ocupado} onclick={() => void reintentarCarga()}>Reintentar</button>
      </div>
    {:else if aviso}
      <div
        class="flex min-h-[3.25em] shrink-0 items-center gap-[0.75em] rounded-[0.75em] border border-error-borde bg-error-fondo py-[0.1875em] pr-[0.25em] pl-[0.75em] leading-[normal] text-error-texto"
        role="alert"
        data-testid="backup-aviso"
      >
        <span aria-hidden="true" class="flex size-[1.75em] shrink-0 items-center justify-center rounded-full bg-error font-black text-white">✕</span>
        <span class="min-w-0 flex-1 text-[0.9375em]"><b>{partes.negrita}</b>{partes.resto ? ` ${partes.resto}` : ''}</span>
        <button
          type="button"
          aria-label="Cerrar aviso"
          class="flex size-[2.4444em] shrink-0 items-center justify-center rounded-[0.4444em] text-[1.125em] hover:bg-superficie/60"
          onclick={() => (aviso = '')}>✕</button
        >
      </div>
    {/if}
  {/snippet}

  {#if drive && !noCarga}
    {#if conFormulario}
      <div class="tarjeta-gestion shrink-0" data-testid="backup-datos">
        <div class="grid grid-cols-2 gap-[0.875em]">
          <CampoGestion etiqueta="ID de cliente de Google" para="backup-client-id">
            <input
              bind:this={campoId}
              id="backup-client-id"
              class="{CLASE_CAMPO_GOOGLE} text-ellipsis"
              type="text"
              autocomplete="off"
              spellcheck="false"
              onkeydown={alTeclearDatos}
              aria-invalid={errorDatos ? 'true' : undefined}
              aria-describedby={errorDatos ? 'backup-datos-error' : undefined}
            />
          </CampoGestion>
          <CampoGestion etiqueta="Secreto de cliente" para="backup-client-secret">
            <input
              bind:this={campoSecreto}
              id="backup-client-secret"
              class={CLASE_CAMPO_GOOGLE}
              type="password"
              autocomplete="off"
              onkeydown={alTeclearDatos}
              aria-invalid={errorDatos ? 'true' : undefined}
              aria-describedby={errorDatos ? 'backup-datos-error' : undefined}
            />
          </CampoGestion>
        </div>
        {#if cambiarDatos}
          <div class="flex justify-end">
            <button type="button" class={CLASE_BOTON_SUAVE} data-testid="backup-datos-cancelar" disabled={ocupado} onclick={cancelarCambioDatos}>Cancelar</button>
          </div>
        {/if}
        {#if errorDatos}
          <p id="backup-datos-error" class="m-0 text-[0.875em] leading-[normal] font-semibold text-error" role="alert">✕ {errorDatos}</p>
        {/if}
      </div>
    {:else if tarjeta}
      <div
        class="flex min-h-[4.875em] shrink-0 items-center gap-[1em] rounded-[0.75em] border border-borde bg-superficie px-[1.125em] py-[1em] leading-[normal]"
        data-testid="backup-drive"
        data-estado={drive.estado}
      >
        <div class="min-w-0 flex-1">
          <div class="text-[1.125em] font-bold">Google Drive</div>
          {#if tarjeta.subtitulo}<div class="text-[0.875em] text-tinta-2">{tarjeta.subtitulo}</div>{/if}
        </div>
        <Insignia tono={tarjeta.insignia.tono} texto={tarjeta.insignia.texto} testid="backup-drive-estado" />
        {#if drive.estado === 'CONECTADA'}
          <button type="button" class="boton-fila-peligro" disabled={ocupado} onclick={() => void desconectar()} aria-label="Desconectar · PIN"><Candado />Desconectar</button>
        {:else if drive.estado === 'DESCONECTADA'}
          <button type="button" class={CLASE_BOTON_SUAVE} onclick={() => (cambiarDatos = true)}>Cambiar datos</button>
        {/if}
      </div>
    {/if}

    {#if frase?.estado}
      <FraseBackup estado={frase.estado} abrir={frase.abrir} />
    {:else if frase?.noCarga}
      <div
        class="flex min-h-[3.25em] shrink-0 items-center gap-[0.75em] rounded-[0.75em] border border-error-borde bg-error-fondo py-[0.1875em] pr-[0.25em] pl-[0.75em] leading-[normal] text-error-texto"
        role="alert"
        data-testid="frase-no-carga"
      >
        <span aria-hidden="true" class="flex size-[1.75em] shrink-0 items-center justify-center rounded-full bg-error font-black text-white">✕</span>
        <b class="min-w-0 flex-1 text-[0.9375em] font-bold">{TEXTO_NO_CARGA}</b>
        <button type="button" class="boton-fila border-current font-bold text-current" onclick={frase.reintentar}>Reintentar</button>
      </div>
    {/if}

    <h3 class="m-0 mt-[0.3077em] shrink-0 text-[0.8125em] leading-[normal] font-bold tracking-[0.05em] text-tinta-2 uppercase">Últimas copias</h3>
    {#if lista.length === 0}
      <div
        class="flex min-h-[12em] flex-1 flex-col items-center justify-center gap-[0.625em] rounded-[0.75em] border border-borde bg-superficie text-center leading-[normal]"
        data-testid="backup-vacio"
      >
        <svg class="size-[1.75em] text-tinta-3" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"
          ><path d="M7 18a4.5 4.5 0 0 1-.6-8.96A6 6 0 0 1 18 10.5a3.75 3.75 0 0 1-.5 7.5"></path><path d="M12 20v-8M9 15l3-3 3 3"></path></svg
        >
        <p class="m-0 text-[1.125em] text-tinta-2">Todavía no hay copias.</p>
      </div>
    {:else}
      <ul class="m-0 flex shrink-0 list-none flex-col gap-[0.625em] p-0" data-testid="backup-lista">
        {#each lista as b (b.id)}
          {@const ins = insigniaBackup(b)}
          {@const linea = segundaLinea(b, ahora)}
          <li
            class="flex items-center gap-[1em] rounded-[0.75em] border border-borde bg-superficie px-[1.125em] py-[1em] leading-[normal]"
            data-testid="backup-fila-{b.turnoId}"
          >
            <div class="min-w-0 flex-1 tabular-nums">
              <div class="text-[1.125em] font-bold">{fechaHoraFila(b.creadoEn)}</div>
              <div class="truncate text-[0.875em] text-tinta-2" data-testid="backup-linea">
                {linea.texto}{#if linea.motivo}{SEPARADOR}<span class="font-semibold text-error-texto">{linea.motivo}</span>{/if}
              </div>
            </div>
            <Insignia tono={ins.tono} texto={ins.texto} testid="backup-insignia" />
            {#if b.subida?.estado === 'ERROR'}
              <button type="button" class={CLASE_BOTON_SUAVE} disabled={ocupado} onclick={() => void reintentar(b)}>Reintentar</button>
            {/if}
          </li>
        {/each}
      </ul>
    {/if}
  {/if}
</SeccionConfig>

{#if esperando}
  <BackupEsperando {backups} conexion={esperando} onConectada={() => void alConectarse()} onCerrar={() => void alCerrarEspera()} />
{/if}
