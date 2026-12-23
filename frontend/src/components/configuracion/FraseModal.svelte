<script lang="ts">
  // Cargar o cambiar la frase del backup (T-PC6-14 tanda 1; RNF-04, RN-21, RN-15; dibujos FraseCargar*, FraseCambiar,
  // FrasePin, FrasePinCambiar): modal de 640. Dos campos y «Ver la contraseña»; «… · PIN» valida «vacía» y «distintas» acá y
  // recién después abre el PIN (siempre, aunque el Dueño esté verificado). La frase y el PIN viajan solo en el pedido:
  // no se guardan, no se registran y se vacían al cerrar. El lector se ignora con sonido de error (lo hace la pantalla).
  import Candado from './Candado.svelte'
  import { onDestroy, onMount } from 'svelte'
  import { ErrorApi } from '../../lib/api'
  import type { ClienteBackups } from '../../lib/backupsApi'
  import { MOTIVO_PIN_CAMBIAR_FRASE, MOTIVO_PIN_CARGAR_FRASE, NOTA_ANOTALA, NOTA_FRASE_ANTERIOR, errorDeFrase, validarFrase, type CampoFrase } from '../../lib/fraseBackup'
  import CampoGestion from '../gestion/CampoGestion.svelte'
  import MarcoModal from '../marco/MarcoModal.svelte'
  import { mensajeDe } from './comun'
  import { BOTON_PIE, recuperarFoco, teclaModal } from './foco'
  import ModalPIN from './ModalPIN.svelte'

  let {
    backups,
    cambiar,
    alGuardar,
    onCerrar,
    aviso = '',
  }: {
    backups: ClienteBackups
    /** true si ya hay una frase: «Cambiar frase» con el aviso de la anterior. */
    cambiar: boolean
    alGuardar: () => Promise<void>
    onCerrar: () => void
    aviso?: string
  } = $props()

  let dialogo: HTMLDivElement | undefined = $state()
  let frase = $state('')
  let repetida = $state('')
  let ver = $state(false)
  let pidiendoPin = $state(false)
  let error = $state<{ campo: CampoFrase; texto: string } | null>(null)
  let errorGeneral = $state('')

  const titulo = $derived(cambiar ? 'Cambiar contraseña' : 'Cargar contraseña')
  const boton = $derived(cambiar ? 'Cambiar contraseña' : 'Cargar contraseña')
  const motivo = $derived(cambiar ? MOTIVO_PIN_CAMBIAR_FRASE : MOTIVO_PIN_CARGAR_FRASE)
  const tipo = $derived(ver && !pidiendoPin ? 'text' : 'password')

  onMount(() => {
    dialogo?.querySelector<HTMLInputElement>('input')?.focus()
  })
  // La frase no queda en la memoria de la pantalla al cerrar.
  onDestroy(() => {
    frase = ''
    repetida = ''
  })

  function pedir(ev: SubmitEvent): void {
    ev.preventDefault()
    if (pidiendoPin) return
    errorGeneral = ''
    error = validarFrase(frase, repetida)
    if (error !== null) {
      dialogo?.querySelector<HTMLInputElement>(error.campo === 'frase' ? '#frase-backup-frase' : '#frase-backup-repetida')?.focus()
      return
    }
    pidiendoPin = true
  }

  async function guardar(pin: string): Promise<void> {
    await backups.cargarFrase({ pin, frase, confirmacion: repetida })
  }

  async function alTerminarPin(r: { hecho: boolean; error?: unknown }): Promise<void> {
    pidiendoPin = false
    if (r.hecho) {
      frase = ''
      repetida = ''
      await alGuardar()
      onCerrar()
      return
    }
    if (r.error !== undefined) {
      const e = errorDeFrase(r.error)
      if (e !== null) error = e
      else errorGeneral = r.error instanceof ErrorApi ? r.error.message : mensajeDe(r.error)
    }
    void recuperarFoco(dialogo)
  }
</script>

<div inert={pidiendoPin}>
  <MarcoModal
    {titulo}
    {onCerrar}
    bind:dialogo
    tamano={cambiar ? 'h-[36.25em] max-w-[40em]' : 'h-[33.75em] max-w-[40em]'}
    ariaCerrar="Cerrar"
    testid="frase-modal"
    onkeydown={(ev) => teclaModal(ev, dialogo, onCerrar, pidiendoPin)}
  >
    <form id="form-frase-backup" class="flex flex-col gap-[0.875em]" onsubmit={pedir} novalidate>
      {#if cambiar}
        <div
          class="flex min-h-[3.25em] shrink-0 items-center gap-[0.75em] rounded-[0.75em] border border-aviso-borde bg-aviso-fondo py-[0.1875em] pr-[0.5em] pl-[0.75em] text-aviso-texto"
          data-testid="frase-nota-anterior"
        >
          <span aria-hidden="true" class="flex size-[1.75em] shrink-0 items-center justify-center rounded-full bg-aviso font-black text-white">!</span>
          <b class="min-w-0 flex-1 text-[0.9375em] font-bold">{NOTA_FRASE_ANTERIOR}</b>
        </div>
      {/if}
      <CampoGestion etiqueta={cambiar ? 'Contraseña nueva' : 'Contraseña'} para="frase-backup-frase" error={error?.campo === 'frase' ? error.texto : ''}>
        <input
          id="frase-backup-frase"
          class="campo-gestion mt-[0.375em] h-[3.5em] px-[0.8235em] aria-[invalid=true]:[box-shadow:inset_0_0_0_1px_var(--color-error)]!"
          type={tipo}
          autocomplete="off"
          spellcheck="false"
          bind:value={frase}
          oninput={() => (error = null)}
          aria-invalid={error?.campo === 'frase' ? 'true' : undefined}
          aria-describedby={error?.campo === 'frase' ? 'frase-backup-frase-error' : undefined}
        />
      </CampoGestion>
      <CampoGestion etiqueta="Repetila" para="frase-backup-repetida" error={error?.campo === 'repetida' ? error.texto : ''}>
        <input
          id="frase-backup-repetida"
          class="campo-gestion mt-[0.375em] h-[3.5em] px-[0.8235em] aria-[invalid=true]:[box-shadow:inset_0_0_0_1px_var(--color-error)]!"
          type={tipo}
          autocomplete="off"
          spellcheck="false"
          bind:value={repetida}
          oninput={() => (error = null)}
          aria-invalid={error?.campo === 'repetida' ? 'true' : undefined}
          aria-describedby={error?.campo === 'repetida' ? 'frase-backup-repetida-error' : undefined}
        />
      </CampoGestion>
      <label class="flex min-h-[2.75em] items-center gap-[0.75em] text-[1em]">
        <input type="checkbox" class="m-0 size-[1.5em] flex-none accent-tinta" bind:checked={ver} />Ver la contraseña
      </label>
      <p class="m-0 rounded-[0.75em] bg-fondo px-[0.875em] py-[0.75em] text-[0.9375em] text-tinta-2" data-testid="frase-nota">{NOTA_ANOTALA}</p>
      {#if errorGeneral || (aviso && !pidiendoPin)}
        <p class="m-0 text-[0.875em] font-semibold text-error" role="alert">✕ {errorGeneral || aviso}</p>
      {/if}
    </form>
    {#snippet pie()}
      <button type="submit" form="form-frase-backup" class={BOTON_PIE} disabled={pidiendoPin} aria-label="{boton} · PIN"><Candado />{boton}</button>
    {/snippet}
  </MarcoModal>
</div>

{#if pidiendoPin}
  <ModalPIN accion={guardar} alTerminar={(r) => void alTerminarPin(r)} {aviso} {motivo} siempre />
{/if}
