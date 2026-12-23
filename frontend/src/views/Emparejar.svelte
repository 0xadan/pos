<script lang="ts">
  // Emparejar esta pantalla como «Caja PC» con el PIN del Dueño (RN-21,
  // RNF-04). El backend valida el PIN, audita y pone la cookie. Si el pedido
  // no llega al backend, avisa "Sin conexión con el sistema." (revisión
  // ronda 1, ítem 4). T-PC1-08 (a).
  import { ErrorApi, MENSAJE_GENERICO, MENSAJE_SIN_CONEXION } from '../lib/api'
  import { emparejar } from '../stores/sesion.svelte'

  let pin = $state('')
  let error = $state('')
  let enviando = $state(false)

  async function enviar(ev: SubmitEvent): Promise<void> {
    ev.preventDefault()
    if (enviando) return
    enviando = true
    error = ''
    try {
      await emparejar(pin)
    } catch (e) {
      if (!(e instanceof ErrorApi)) error = MENSAJE_GENERICO
      else if (e.codigo === 'sin_conexion') error = MENSAJE_SIN_CONEXION
      else error = e.message
      pin = ''
    } finally {
      enviando = false
    }
  }
</script>

<section class="mx-auto mt-[6em] w-full max-w-[28em] rounded-[1em] border border-borde bg-superficie p-[2em] leading-[normal] text-tinta">
  <h1 class="m-0 text-[1.5em] font-bold">Emparejar esta pantalla</h1>
  <p class="m-0 mt-[0.5em] text-tinta-2">Ingresá el PIN del Dueño para usar esta pantalla como caja.</p>
  <form class="mt-[1.5em] flex flex-col gap-[1em]" onsubmit={enviar}>
    <label class="flex flex-col gap-[0.25em] font-semibold">
      PIN
      <!-- svelte-ignore a11y_autofocus -->
      <input
        class="campo-gestion tracking-[0.3em]"
        type="password"
        inputmode="numeric"
        autocomplete="off"
        autofocus
        bind:value={pin}
      />
    </label>
    {#if error}
      <p class="m-0 font-semibold text-error" role="alert">{error}</p>
    {/if}
    <button type="submit" class="boton-gestion-primario" disabled={enviando}>Emparejar</button>
  </form>
</section>
