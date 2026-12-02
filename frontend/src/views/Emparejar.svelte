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

<section class="mx-auto mt-24 w-full max-w-md rounded-xl bg-white p-8 shadow">
  <h1 class="text-2xl font-bold">Emparejar esta pantalla</h1>
  <p class="mt-2 text-slate-600">Ingresá el PIN del Dueño para usar esta pantalla como caja.</p>
  <form class="mt-6 flex flex-col gap-4" onsubmit={enviar}>
    <label class="flex flex-col gap-1 text-lg font-medium">
      PIN
      <!-- svelte-ignore a11y_autofocus -->
      <input
        class="rounded-lg border border-slate-400 px-4 py-3 text-2xl tracking-widest"
        type="password"
        inputmode="numeric"
        autocomplete="off"
        autofocus
        bind:value={pin}
      />
    </label>
    {#if error}
      <p class="font-medium text-red-700" role="alert">{error}</p>
    {/if}
    <button
      type="submit"
      class="rounded-lg bg-slate-900 px-4 py-3 text-lg font-semibold text-white disabled:opacity-60"
      disabled={enviando}
    >
      Emparejar
    </button>
  </form>
</section>
