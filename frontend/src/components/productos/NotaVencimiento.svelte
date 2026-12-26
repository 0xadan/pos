<script lang="ts">
  // Nota de vencimiento de la ficha (RF-36; lienzo ProductoNota{Vacia,Escribiendo,"",Borrar,Error}): etiqueta con el
  // contador «n / 120», el campo y un botón que cambia según el estado («Guardar nota», «Borrar nota» o «✓ Guardada»).
  // Dueño: sin botón, la guarda el «Guardar» de la ficha (`guardarSiCambio`); Cajero: «Guardar nota» propio.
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
    /** «Guardar nota» propio: solo para el Cajero. El Dueño la guarda con el «Guardar» general de la ficha. */
    conBoton?: boolean
    /** Sin botón propio pero el Enter guarda igual (ficha del Cajero: el botón está en la cabecera). */
    guardaConEnter?: boolean
    /** En la ficha: sin el contador a la vista (sale solo si se pasa del límite). */
    panel?: boolean
  }
  let { productoId, nota, productosApi, alGuardar, conBoton = true, guardaConEnter = false, panel = false }: Props = $props()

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

  /** Lo que quedaría al guardar; null si se borra. */
  export function textoNuevo(): string | null {
    return normalizarNota(texto)
  }

  /** Hay algo escrito sin guardar (cuenta para «Cambios sin guardar»). */
  export function haCambiado(): boolean {
    return cambio
  }

  /** Lo llama el «Guardar» de la ficha (Dueño): guarda la nota si cambió. false si falló (el error queda en el campo). */
  export async function guardarSiCambio(): Promise<boolean> {
    if (!cambio) return true
    if (errorLocal !== null) return false
    await guardar()
    return errorServidor === null
  }

  function alTeclear(ev: KeyboardEvent): void {
    if (ev.key !== 'Enter') return
    ev.preventDefault()
    if (conBoton || guardaConEnter) void guardar()
  }
</script>

<div class="flex min-w-0 flex-col gap-0.75 text-texto" data-testid="nota-vencimiento">
  <span class="flex items-baseline justify-between gap-2">
    <label class="truncate text-minimo font-semibold text-tinta-suave" for="prod-nota-vencimiento">Nota de vencimiento</label>
    <span
      class="text-minimo {contarLetras(texto.trim()) > LIMITE_NOTA ? 'font-bold text-error' : panel ? 'sr-only' : 'text-tinta-suave'}"
      data-testid="nota-contador">{contadorNota(texto)}</span
    >
  </span>
  <div class="flex items-center gap-2">
    <input
      id="prod-nota-vencimiento"
      class="h-8.5 w-full min-w-0 rounded-control border bg-superficie px-2.5 text-texto font-medium {error !== null ? 'border-error' : 'border-borde-control'}"
      type="text"
      autocomplete="off"
      aria-invalid={error !== null ? 'true' : undefined}
      aria-describedby={error !== null ? 'prod-nota-vencimiento-error' : undefined}
      bind:value={texto}
      oninput={() => (errorServidor = null)}
      onkeydown={alTeclear}
    />
    {#if conBoton}<button
        type="button"
        class="h-8.5 shrink-0 cursor-pointer whitespace-nowrap rounded-control border px-3 text-control font-semibold disabled:cursor-default {accion === 'guardada'
          ? 'border-listo-borde bg-listo-fondo text-listo'
          : habilitado
            ? 'border-azul bg-azul text-white'
            : 'border-borde-control bg-superficie text-tinta-suave opacity-60'}"
        disabled={!habilitado}
        data-testid="nota-boton"
        data-estado={accion}
        onclick={() => void guardar()}
      >
        {accion === 'guardada' ? '✓ Guardada' : accion === 'borrar' ? 'Borrar nota' : 'Guardar nota'}
      </button>{/if}
  </div>
  {#if error !== null}
    <p id="prod-nota-vencimiento-error" class="m-0 text-minimo font-semibold text-error" role="alert">✕ {error}</p>
  {/if}
</div>
