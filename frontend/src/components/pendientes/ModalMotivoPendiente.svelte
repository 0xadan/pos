<script lang="ts">
  // Pide el motivo (descartar, destrabar o liberar un número) antes del PIN. T-PC3-08, decisión 10.
  // Muestra el aviso de no escribir el documento del cliente. El lector se ignora (RN-15). El foco arranca en el campo
  // (un textarea: Enter hace un renglón nuevo, nunca envía); se envía solo con el botón. El error se va al escribir.
  // T-DIS-06 carril D: bocetos ModalDescartar y ModalDestrabar (640×460, MarcoModal; «Seguir · PIN» en el pie,
  // rojo lleno si no tiene vuelta atrás). El PIN y la auditoría siguen como antes (ADR 0045).
  import { onMount } from 'svelte'
  import { crearAudioWeb } from '../../lib/audio'
  import { AVISO_MOTIVO, MOTIVO_MAX, validarMotivo } from '../../lib/pendientes'
  import { esTeclaVolver } from '../../lib/volver'
  import Candado from '../configuracion/Candado.svelte'
  import MarcoModal from '../marco/MarcoModal.svelte'

  let {
    titulo,
    detalle = '',
    motivoInicial = '',
    textoBoton = 'Seguir',
    peligro = false,
    alSeguir,
    alCancelar,
  }: {
    titulo: string
    detalle?: string
    motivoInicial?: string
    textoBoton?: string
    /** Acción sin vuelta atrás (Descartar, Liberar el número): botón rojo lleno. */
    peligro?: boolean
    alSeguir: (motivo: string) => void
    alCancelar: () => void
  } = $props()

  const audio = crearAudioWeb()
  const ID_FORM = 'form-motivo-pendiente'
  let campo: HTMLTextAreaElement | undefined = $state()
  // svelte-ignore state_referenced_locally
  let motivo = $state(motivoInicial)
  let error = $state('')

  onMount(() => campo?.focus())

  function seguir(ev: SubmitEvent): void {
    ev.preventDefault()
    const r = validarMotivo(motivo)
    if (!r.valido) {
      audio.error()
      error = r.mensaje
      return
    }
    alSeguir(r.motivo)
  }

  function alTeclear(ev: KeyboardEvent): void {
    if (esTeclaVolver(ev)) {
      ev.preventDefault()
      alCancelar()
    }
  }
</script>

<svelte:window onkeydown={alTeclear} />

<MarcoModal {titulo} onCerrar={alCancelar} tamano="h-[28.75em] max-w-[40em]" ariaCerrar="Cerrar" idTitulo="titulo-motivo-pendiente">
  {#if detalle}<p class="m-0 text-tinta-suave">{detalle}</p>{/if}
  <form id={ID_FORM} class="flex flex-col gap-[0.375em]" onsubmit={seguir}>
    <label class="etiqueta-campo mb-0" for="campo-motivo-pendiente">Motivo</label>
    <textarea
      id="campo-motivo-pendiente"
      bind:this={campo}
      bind:value={motivo}
      class="h-[7.0588em] w-full resize-none rounded-[0.5882em] border border-borde-fuerte bg-superficie px-[0.8235em] py-[0.7059em] text-[1.0625em] text-tinta aria-[invalid=true]:border-error placeholder:text-[0.8824em] placeholder:text-tinta-3"
      placeholder="Escribí por qué"
      maxlength={MOTIVO_MAX + 50}
      oninput={() => (error = '')}
      aria-invalid={error ? 'true' : undefined}
      aria-describedby="aviso-motivo-pendiente"
      data-testid="campo-motivo"
    ></textarea>
    <p id="aviso-motivo-pendiente" class="m-0 text-[0.875em] text-tinta-2" data-testid="aviso-motivo">{AVISO_MOTIVO}</p>
    {#if error}<p class="m-0 text-[0.875em] font-semibold text-error" role="alert">{error}</p>{/if}
  </form>
  <!-- Boceto: el recuadro queda a 14 px del pie (su cuerpo desborda 6 px); acá se replica sin scroll. -->
  <p class="m-0 mt-auto -mb-[0.4em] rounded-[0.8em] bg-fondo px-[1.0667em] py-[0.8em] text-[0.9375em] text-tinta-suave">Queda registrado con el motivo.</p>
  {#snippet pie()}
    <button type="submit" form={ID_FORM} class="{peligro ? 'boton-peligro' : 'boton-primario boton-18'} inline-flex items-center justify-center gap-[0.5em]" aria-label="{textoBoton} · PIN" data-testid="motivo-seguir"><Candado />{textoBoton}</button>
  {/snippet}
</MarcoModal>
