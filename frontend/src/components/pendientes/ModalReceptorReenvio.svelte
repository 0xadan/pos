<script lang="ts">
  // Formulario del reenvío de un comprobante rechazado: receptor precargado y editable (en la nota de crédito no
  // se edita: es el de la factura, ADR 0044). T-PC3-08, decisión 4. El lector se ignora (RN-15).
  // T-DIS-06 carril D: boceto ModalReenviar (640×460, MarcoModal; campos de 56; «Reenviar · PIN» en el pie).
  import { onMount } from 'svelte'
  import { crearAudioWeb } from '../../lib/audio'
  import { TIPOS_DOCUMENTO } from '../../lib/cobro'
  import { opcionesCondicion, validarReceptorReenvio } from '../../lib/pendientes'
  import type { ReceptorCompleto } from '../../lib/pendientesApi'
  import { esTeclaVolver } from '../../lib/volver'
  import Candado from '../configuracion/Candado.svelte'
  import CondicionIva from '../cobro/CondicionIva.svelte'
  import MarcoModal from '../marco/MarcoModal.svelte'
  import Segmentado from '../marco/Segmentado.svelte'

  let {
    inicial,
    editable,
    resumen = '',
    alSeguir,
    alCancelar,
  }: {
    inicial: ReceptorCompleto | null
    editable: boolean
    /** «Factura C · $8.300 · venta 79» (20/700 arriba del texto). */
    resumen?: string
    /** Receptor corregido, o null si no se edita (nota de crédito). */
    alSeguir: (receptor: ReceptorCompleto | null) => void
    alCancelar: () => void
  } = $props()

  const audio = crearAudioWeb()
  const ID_FORM = 'form-receptor-reenvio'
  let campo: HTMLInputElement | undefined = $state()
  // svelte-ignore state_referenced_locally
  let docTipo = $state(String(inicial?.docTipo ?? 96))
  // svelte-ignore state_referenced_locally
  let docNro = $state(inicial?.docNro ?? '')
  // svelte-ignore state_referenced_locally
  let condicion = $state(String(inicial?.condicionIva ?? 5))
  let error = $state('')

  onMount(() => campo?.focus())

  function seguir(ev: SubmitEvent): void {
    ev.preventDefault()
    if (!editable) {
      alSeguir(null)
      return
    }
    const r = validarReceptorReenvio(Number(docTipo) as 80 | 86 | 96, docNro, Number(condicion))
    if (!r.valido) {
      audio.error()
      error = r.mensaje
      return
    }
    alSeguir(r.receptor)
  }

  function alTeclear(ev: KeyboardEvent): void {
    if (esTeclaVolver(ev)) {
      ev.preventDefault()
      alCancelar()
    }
  }

  // Campo de 56 (lienzo): `.campo-gestion` con el alto del boceto.
  const OPCIONES_DOC = TIPOS_DOCUMENTO.map((t) => ({ id: String(t.tipo), nombre: t.nombre }))
  const CAMPO = 'campo-gestion h-[3.2941em]'
</script>

<svelte:window onkeydown={alTeclear} />

<MarcoModal titulo="Corregir y volver a mandar" onCerrar={alCancelar} tamano="h-[28.75em] max-w-[40em]" ariaCerrar="Cerrar" idTitulo="titulo-receptor-reenvio">
  {#if resumen}<p class="m-0 text-[1.25em] font-bold tabular-nums">{resumen}</p>{/if}
  {#if editable}
    <p class="m-0 text-[0.9375em] text-tinta-suave">Corregí el documento del cliente y la mandamos de nuevo a ARCA.</p>
  {:else}
    <p class="m-0 text-[0.9375em] text-tinta-suave" data-testid="aviso-receptor-nc">En una nota de crédito el cliente es el mismo de la factura y no se cambia.</p>
  {/if}
  <form id={ID_FORM} class="flex flex-col gap-[0.875em]" onsubmit={seguir}>
    <div class="grid grid-cols-[11.5em_minmax(0,1fr)] items-start gap-[0.75em]">
      <div class="min-w-0">
        <span class="etiqueta-campo">Documento</span>
        <Segmentado opciones={OPCIONES_DOC} elegido={docTipo} onElegir={(t) => {
          docTipo = t
          error = ''
        }} etiqueta="Tipo de documento" testid="reenvio-doc-tipo" deshabilitado={!editable} compacto />
      </div>
      <div class="min-w-0">
        <label class="etiqueta-campo" for="reenvio-doc-nro">Número</label>
        <input
          id="reenvio-doc-nro"
          bind:this={campo}
          bind:value={docNro}
          class="{CAMPO} tabular-nums"
          aria-label="Número de documento"
          inputmode="numeric"
          oninput={() => (error = '')}
          autocomplete="off"
          aria-invalid={error ? 'true' : undefined}
          disabled={!editable}
        />
      </div>
    </div>
    <div>
      <span class="etiqueta-campo">¿Cómo factura él?</span>
      <CondicionIva condiciones={opcionesCondicion(Number(condicion))} valor={condicion} onElegir={(c) => {
          condicion = c
          error = ''
        }} deshabilitado={!editable} />
    </div>
    {#if error}<p class="m-0 text-[0.875em] font-semibold text-error" role="alert">{error}</p>{/if}
  </form>
  {#snippet pie()}
    <button type="submit" form={ID_FORM} class="boton-primario boton-18 inline-flex items-center gap-[0.5em]" aria-label="Reenviar · PIN" data-testid="receptor-seguir"><Candado />Reenviar</button>
  {/snippet}
</MarcoModal>
