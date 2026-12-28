<script lang="ts">
  // «Vence el» de la ficha (RF-36, propuesta 0143): una fecha y, si está cerca o pasó, el aviso al lado del rótulo.
  // En la ficha guarda por su cuenta (PUT …/vencimiento): la llama el «Guardar» de arriba (`guardarSiCambio`). La puede
  // cambiar el Cajero, sin PIN y sin tocar el resto. En el alta (`productoId` null) solo se escribe: la manda el alta.
  import { mensajeError } from '../../lib/api'
  import { hoyLocal } from '../../lib/fecha'
  import type { ClienteProductos, Producto } from '../../lib/productosApi'
  import { avisoVence, MENSAJE_FECHA_INCOMPLETA } from '../../lib/vencimiento'
  import CampoFecha from '../base/CampoFecha.svelte'

  interface Props {
    productoId: number | null
    /** Fecha guardada «AAAA-MM-DD»; null sin fecha. */
    venceEl: string | null
    productosApi: ClienteProductos
    /** El backend devolvió el producto con la fecha nueva. */
    alGuardar?: (p: Producto) => void
    /** Ficha del Cajero: Enter guarda la fecha (el Dueño guarda la ficha entera). */
    guardaConEnter?: boolean
    /** Controla stock y no queda nada: no hay qué fechar (propuesta 0149). */
    sinStock?: boolean
  }
  let { productoId, venceEl, productosApi, alGuardar, guardaConEnter = false, sinStock = false }: Props = $props()

  // svelte-ignore state_referenced_locally
  let valor = $state(venceEl ?? '')
  let guardando = $state(false)
  let error = $state<string | null>(null)
  let campo = $state<HTMLInputElement>()
  /** Hay algo escrito que no es una fecha: `valor` queda vacío, y guardarlo así borraría la que había. */
  let aMedias = $state(false)

  const cambio = $derived(!sinStock && (aMedias || (valor === '' ? null : valor) !== venceEl))
  const aviso = $derived(sinStock ? null : avisoVence(valor === '' ? null : valor, hoyLocal()))

  export function textoNuevo(): string | null {
    return sinStock || valor === '' ? null : valor
  }

  /** Hay algo escrito sin guardar (cuenta para «Cambios sin guardar»). */
  export function haCambiado(): boolean {
    return cambio
  }

  /** La fecha está entera (o vacía). Si no, lo dice en el campo. */
  export function completa(): boolean {
    if (sinStock) return true
    if (aMedias) {
      error = MENSAJE_FECHA_INCOMPLETA
      campo?.focus()
    }
    return !aMedias
  }

  /** false si falló o quedó a medias (el error queda en el campo). */
  export async function guardarSiCambio(): Promise<boolean> {
    if (guardando || !completa()) return false
    if (!cambio || productoId === null) return true
    guardando = true
    error = null
    try {
      const p = await productosApi.cambiarVencimiento(productoId, textoNuevo())
      valor = p.venceEl ?? ''
      alGuardar?.(p)
      return true
    } catch (e) {
      error = mensajeError(e)
      return false
    } finally {
      guardando = false
    }
  }

  function alTeclear(ev: KeyboardEvent): void {
    if (ev.key !== 'Enter' || !guardaConEnter) return
    ev.preventDefault()
    void guardarSiCambio()
  }
</script>

{#snippet junto()}
  {#if aviso}<span class="truncate text-minimo font-bold {aviso.vencido ? 'text-error' : 'text-atencion'}" data-testid="vence-aviso">{aviso.corto}</span>{/if}
{/snippet}

<CampoFecha
  rotulo="Vence el"
  id="prod-vence"
  bind:value={valor}
  bind:mal={aMedias}
  bind:elemento={campo}
  {error}
  data-testid="prod-vence"
  disabled={sinStock}
  title={sinStock ? 'Sin stock no hay nada que venza' : undefined}
  alCambiar={() => (error = null)}
  onkeydown={alTeclear}
  {junto}
/>
