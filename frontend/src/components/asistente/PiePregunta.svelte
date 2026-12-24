<script lang="ts">
  // Pie de la conversación (H-Asistente, H-Boleta): adjuntar la boleta (y decir de qué proveedor es), la pregunta y
  // «Preguntar». Mientras responde o sin cupo, todo apagado.
  import { tick } from 'svelte'
  import { MAX_LETRAS_CONSULTA } from '../../lib/asistente'
  import type { AdjuntoVista } from '../../lib/asistenteVista'
  import Boton from '../base/Boton.svelte'
  import Icono from '../base/Icono.svelte'

  interface Props {
    texto: string
    respondiendo: boolean
    /** Campo y botones apagados (cupo agotado, cargando). */
    apagado: boolean
    bordeRojo: boolean
    onTexto: (t: string) => void
    onEnviar: () => void
    campo?: HTMLInputElement
    adjunto?: AdjuntoVista | null
    proveedores?: Array<{ id: number; nombre: string }>
    onAdjuntar?: (f: File) => void
    onQuitar?: () => void
    onProveedor?: (id: number | null) => void
  }
  let { texto, respondiendo, apagado, bordeRojo, onTexto, onEnviar, campo = $bindable(), adjunto = null, proveedores = [], onAdjuntar, onQuitar, onProveedor }: Props = $props()

  // La lámina no dibuja cómo sacar la foto: queda como última opción de «Proveedor».
  const QUITAR = 'quitar'
  let archivo: HTMLInputElement | undefined = $state()
  const bloqueado = $derived(respondiendo || apagado)
  const APAGADO = 'disabled:border-dashed! disabled:bg-fondo! disabled:text-tinta-suave! disabled:opacity-100!'

  function alElegir(ev: Event & { currentTarget: HTMLInputElement }): void {
    const f = ev.currentTarget.files?.[0]
    ev.currentTarget.value = '' // elegir la misma foto otra vez tiene que volver a disparar el cambio
    if (f) onAdjuntar?.(f)
  }

  // Al apagarse el campo el navegador le saca el foco: cuando vuelve a quedar libre se lo devolvemos.
  let estabaApagado = false
  $effect(() => {
    const ahora = bloqueado
    if (estabaApagado && !ahora) void tick().then(() => campo?.focus())
    estabaApagado = ahora
  })
</script>

<footer class="flex shrink-0 flex-wrap items-center gap-2 border-t border-linea pt-3">
  <input bind:this={archivo} type="file" accept="image/jpeg,image/png" class="hidden" tabindex="-1" aria-hidden="true" data-testid="asistente-archivo" onchange={alElegir} />
  <Boton tamano="codigo" class={APAGADO} disabled={bloqueado} title={adjunto?.nombre} data-testid="asistente-adjuntar" onclick={() => archivo?.click()}>Adjuntar una boleta</Boton>
  {#if adjunto}
    <span class="flex min-w-0 items-center gap-2" data-testid="asistente-tira" data-error-foto={adjunto.error === 'foto' ? '' : undefined}>
      <label class="flex h-10 items-center gap-1.5 rounded-control border px-2.5 text-detalle whitespace-nowrap {adjunto.error === null ? 'border-borde-control' : 'border-error shadow-[inset_0_0_0_1px_var(--color-error)]'}">
        <span>Proveedor:</span>
        <select
          class="sin-aro field-sizing-content max-w-40 min-w-0 cursor-pointer appearance-none truncate border-0 bg-transparent font-bold outline-none"
          value={adjunto.proveedorId === null ? '' : String(adjunto.proveedorId)}
          aria-invalid={adjunto.error === 'proveedor' ? 'true' : undefined}
          disabled={bloqueado}
          data-testid="asistente-proveedor"
          onchange={(ev) => {
            const v = ev.currentTarget.value
            if (v === QUITAR) onQuitar?.()
            else onProveedor?.(v === '' ? null : Number(v))
          }}
        >
          <option value="">Elegir…</option>
          {#each proveedores as p (p.id)}<option value={String(p.id)}>{p.nombre}</option>{/each}
          <option value={QUITAR}>Quitar la foto</option>
        </select>
        <Icono nombre="abajo" tamano={14} />
      </label>
      <span class="sr-only" data-testid="asistente-adjunto-nombre">{adjunto.nombre}</span>
    </span>
  {/if}
  <!-- Mientras responde, la pregunta ya está en la conversación: el campo solo dice que espere. El texto se conserva
       para reintentar. -->
  <input
    bind:this={campo}
    type="text"
    aria-label="Consulta"
    placeholder={respondiendo ? 'Esperá a que termine de responder' : 'Preguntá algo sobre tu negocio'}
    maxlength={MAX_LETRAS_CONSULTA}
    autocomplete="off"
    disabled={bloqueado}
    value={respondiendo ? '' : texto}
    data-testid="asistente-campo"
    class="h-10 min-w-40 flex-1 rounded-control border bg-superficie px-3 text-control text-tinta placeholder:text-tinta-suave disabled:border-dashed disabled:border-borde-control disabled:bg-fondo {bordeRojo ? 'border-error shadow-[inset_0_0_0_1px_var(--color-error)]' : 'border-borde-control'}"
    oninput={(ev) => onTexto(ev.currentTarget.value)}
    onkeydown={(ev) => {
      if (ev.key === 'Enter' && !ev.repeat) {
        ev.preventDefault()
        onEnviar()
      }
    }}
  />
  <Boton tamano="codigo" variante={bloqueado ? 'secundario' : 'principal'} class={APAGADO} disabled={bloqueado} data-testid="asistente-enviar" onclick={onEnviar}>Preguntar</Boton>
</footer>
