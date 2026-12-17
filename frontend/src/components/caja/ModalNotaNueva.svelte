<script lang="ts">
  // «Nueva nota» (T-PC4-08; RF-91; dibujos NotaNueva, NotaNuevaTope y NotaNuevaError): 640×460 encima de «Notas».
  // Área de texto con foco y contador «n / 200» en caracteres (code points, como el backend). A los 200 no entra más y
  // un salto de línea pegado pasa a espacio (la banda es de una línea). «Dejar nota» apagado sin texto; Enter equivale a
  // «Dejar nota» (lo resuelve teclado/caja.ts con `confirmar`). Una ráfaga del lector no llega acá: el detector la corta
  // y devuelve el campo a como estaba (la bandera `notas` la ignora con error, RN-15). Si no se guarda, el texto queda.
  import { onMount, tick } from 'svelte'
  import { largoNota, puedeDejar, recortarAlTope, TOPE_NOTA, unaLinea } from '../../lib/notasTurno'
  import { notasTurno } from '../../stores/notasTurno.svelte'
  import MarcoModal from '../marco/MarcoModal.svelte'

  let { onListo, onCerrar }: { onListo: () => void; onCerrar: () => void } = $props()

  let texto = $state('')
  let campo: HTMLTextAreaElement | undefined = $state()
  const habilitado = $derived(puedeDejar(texto) && !notasTurno.estado.guardando)

  onMount(() => {
    notasTurno.limpiarErrorCrear()
    void tick().then(() => campo?.focus())
  })

  function alEscribir(ev: Event): void {
    const el = ev.currentTarget as HTMLTextAreaElement
    const nuevo = recortarAlTope(unaLinea(el.value))
    if (el.value !== nuevo) {
      const pos = Math.min(el.selectionStart ?? nuevo.length, nuevo.length)
      el.value = nuevo
      el.setSelectionRange(pos, pos)
    }
    texto = nuevo
  }

  function alTeclear(ev: KeyboardEvent): void {
    // Enter nunca escribe un salto: con la caja libre, teclado/caja.ts lo convierte en «Dejar nota».
    if (ev.key === 'Enter') ev.preventDefault()
  }

  /** Enter o «Dejar nota». */
  export async function confirmar(): Promise<void> {
    if (!habilitado) return
    if (await notasTurno.crear(texto.trim())) onListo()
    else {
      await tick()
      campo?.focus()
    }
  }

  /** Esc: mientras guarda no cierra. */
  export function ocupado(): boolean {
    return notasTurno.estado.guardando
  }
</script>

<MarcoModal
  titulo="Nueva nota"
  idTitulo="titulo-nota-nueva"
  testid="modal-nota-nueva"
  tamano="h-[28.75em] max-w-[40em]"
  ariaCerrar="Cerrar"
  capa="encima"
  cerrarDeshabilitado={notasTurno.estado.guardando}
  claseCuerpo="flex flex-col gap-[0.875em] px-[1.5em] py-[1.25em]"
  {onCerrar}
>
  {#if notasTurno.estado.errorCrear}
    <div
      class="flex h-[3.5em] flex-none items-center gap-[0.75em] rounded-[0.75em] border border-error-borde bg-error-fondo pr-[1em] pl-[0.75em] text-error-texto"
      role="alert"
    >
      <span class="flex size-[1.75em] flex-none items-center justify-center rounded-full bg-error font-black text-white" aria-hidden="true">✕</span>
      <span class="min-w-0 flex-1 text-[0.9375em] font-bold">{notasTurno.estado.errorCrear}</span>
    </div>
  {/if}
  <textarea
    bind:this={campo}
    aria-label="Nota"
    class="sin-aro min-h-0 w-full flex-1 resize-none rounded-[10px] border-[2.5px] border-foco bg-white px-[0.8235em] py-[0.7059em] text-[1.0625em] leading-[1.4] text-tinta shadow-[0_0_0_4px_var(--color-foco-halo)] outline-none wrap-anywhere"
    value={texto}
    spellcheck="false"
    autocomplete="off"
    oninput={alEscribir}
    onkeydown={alTeclear}
  ></textarea>
  <p class="flex-none text-right text-[0.875em] text-tinta-2 tabular-nums" data-testid="nota-contador">{largoNota(texto)} / {TOPE_NOTA}</p>
  {#snippet pie()}
    <button
      type="button"
      tabindex="-1"
      class="boton-primario disabled:bg-superficie-2 disabled:text-tinta-3 disabled:opacity-100"
      disabled={!habilitado}
      onmousedown={(ev) => ev.preventDefault()}
      onclick={() => void confirmar()}
    >
      Dejar nota
    </button>
  {/snippet}
</MarcoModal>
