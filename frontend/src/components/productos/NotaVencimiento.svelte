<script lang="ts">
  // Nota de vencimiento de la ficha (RF-36; lienzo ProductoNota{Vacia,Escribiendo,"",Borrar,Error}): etiqueta con el
  // contador «n / 120», el campo y un botón que cambia según el estado («Guardar nota», «Borrar nota» o «✓ Guardada»).
  // Sin `maxlength`: se deja escribir y el error sale en vivo (✕ …). Guarda por su cuenta (PUT …/nota-vencimiento) y la
  // puede usar el Cajero: no pide PIN ni toca el resto de la ficha. El Enter guarda la nota, no la ficha.
  import { ErrorApi, MENSAJE_GENERICO, MENSAJE_SIN_CONEXION } from '../../lib/api'
  import { contadorNota, contarLetras, errorNota, hayCambioNota, LIMITE_NOTA, normalizarNota } from '../../lib/notaVencimiento'
  import type { ClienteProductos, Producto } from '../../lib/productosApi'

  interface Props {
    productoId: number
    /** Nota guardada (null sin nota). */
    nota: string | null
    productosApi: ClienteProductos
    /** El backend devolvió el producto con la nota nueva. */
    alGuardar: (p: Producto) => void
  }
  let { productoId, nota, productosApi, alGuardar }: Props = $props()

  // svelte-ignore state_referenced_locally
  let texto = $state(nota ?? '')
  let guardando = $state(false)
  let errorServidor = $state<string | null>(null)

  const cambio = $derived(hayCambioNota(texto, nota))
  const errorLocal = $derived(errorNota(texto))
  const error = $derived(errorLocal ?? errorServidor)
  const accion = $derived(!cambio && nota !== null ? 'guardada' : cambio && normalizarNota(texto) === null ? 'borrar' : 'guardar')
  const habilitado = $derived(cambio && !guardando)

  async function guardar(): Promise<void> {
    if (!habilitado) return
    if (errorLocal !== null) return
    guardando = true
    errorServidor = null
    try {
      const p = await productosApi.cambiarNotaVencimiento(productoId, normalizarNota(texto))
      texto = p.notaVencimiento ?? ''
      alGuardar(p)
    } catch (e) {
      errorServidor = e instanceof ErrorApi ? (e.codigo === 'sin_conexion' ? MENSAJE_SIN_CONEXION : e.message) : MENSAJE_GENERICO
    } finally {
      guardando = false
    }
  }

  function alTeclear(ev: KeyboardEvent): void {
    if (ev.key !== 'Enter') return
    ev.preventDefault()
    void guardar()
  }
</script>

<div class="flex flex-col gap-[0.4615em] leading-[normal]" data-testid="nota-vencimiento">
  <div class="flex items-baseline justify-between gap-[0.75em]">
    <label class="etiqueta-campo m-0" for="prod-nota-vencimiento">Nota de vencimiento</label>
    <span
      class="num text-[0.8125em] {contarLetras(texto.trim()) > LIMITE_NOTA ? 'font-bold text-error' : 'text-tinta-2'}"
      data-testid="nota-contador">{contadorNota(texto)}</span
    >
  </div>
  <div class="grid grid-cols-[minmax(0,1fr)_auto] gap-[0.875em]">
    <input
      id="prod-nota-vencimiento"
      class="campo-gestion"
      type="text"
      autocomplete="off"
      aria-invalid={error !== null ? 'true' : undefined}
      aria-describedby={error !== null ? 'prod-nota-vencimiento-error' : undefined}
      bind:value={texto}
      oninput={() => (errorServidor = null)}
      onkeydown={alTeclear}
    />
    <button
      type="button"
      class="min-h-[2.75rem] shrink-0 whitespace-nowrap rounded-[0.6667em] px-[1.2em] text-[0.9375em] disabled:cursor-default {accion === 'guardada'
        ? 'border border-exito-borde bg-exito-fondo font-bold text-exito-texto'
        : habilitado
          ? 'boton-gestion'
          : 'border-0 bg-superficie-2 font-semibold text-tinta-3'}"
      disabled={!habilitado}
      data-testid="nota-boton"
      data-estado={accion}
      onclick={() => void guardar()}
    >
      {accion === 'guardada' ? '✓ Guardada' : accion === 'borrar' ? 'Borrar nota' : 'Guardar nota'}
    </button>
  </div>
  {#if error !== null}
    <p id="prod-nota-vencimiento-error" class="m-0 text-[0.875em] font-semibold text-error" role="alert">✕ {error}</p>
  {/if}
</div>
