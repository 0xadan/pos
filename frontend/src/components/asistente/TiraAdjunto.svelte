<script lang="ts">
  // La boleta que se va a mandar con la pregunta (dibujos AsistenteAdjuntoLista y AsistenteAdjuntoError*): miniatura
  // de papel, nombre y peso, el proveedor y «Quitar». El borde rojo marca lo que falló (la foto o el proveedor). La
  // foto no se muestra: la miniatura es un ícono. Todo es texto, nunca HTML (el nombre del archivo lo elige otro).
  import { textoPeso } from '../../lib/asistente'
  import type { AdjuntoVista } from '../../lib/asistenteVista'
  import Desplegable from '../gestion/Desplegable.svelte'

  interface Props {
    adjunto: AdjuntoVista
    proveedores: Array<{ id: number; nombre: string }>
    onProveedor: (id: number | null) => void
    onQuitar: () => void
  }
  let { adjunto, proveedores, onProveedor, onQuitar }: Props = $props()

  const valor = $derived(adjunto.proveedorId === null ? '' : String(adjunto.proveedorId))
</script>

<div class="flex items-end gap-[0.75em]" data-testid="asistente-tira">
  <div class="flex min-w-0 flex-1 items-center gap-[0.75em]">
    <div
      class="flex size-[3.5em] shrink-0 items-center justify-center rounded-[0.625em] bg-fondo {adjunto.error === 'foto' ? 'border-2 border-error' : 'border border-borde'}"
      data-error-foto={adjunto.error === 'foto' ? '' : undefined}
      aria-hidden="true"
    >
      <svg width="28" height="28" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.75" stroke-linecap="round" stroke-linejoin="round" class="text-tinta-2"><path d="M14 3H7a2 2 0 0 0-2 2v14a2 2 0 0 0 2 2h10a2 2 0 0 0 2-2V8Z" /><path d="M14 3v5h5" /><path d="M9 13h6M9 17h6M9 9h2" /></svg>
    </div>
    <div class="flex min-w-0 flex-col">
      <span class="font-bold text-tinta">Foto de la boleta</span>
      <span class="truncate text-[0.875em] text-tinta-2" data-testid="asistente-adjunto-nombre">{adjunto.nombre} · {textoPeso(adjunto.bytes)}</span>
    </div>
  </div>
  <div class="flex w-[20em] shrink-0 flex-col">
    <label class="etiqueta-campo" for="asistente-proveedor">Proveedor</label>
    <div class="[&_select]:!h-[3.5em]">
      <Desplegable id="asistente-proveedor" {valor} invalido={adjunto.error === 'proveedor'} testid="asistente-proveedor" onchange={(v) => onProveedor(v === '' ? null : Number(v))}>
        <option value=""></option>
        {#each proveedores as p (p.id)}
          <option value={String(p.id)}>{p.nombre}</option>
        {/each}
      </Desplegable>
    </div>
  </div>
  <button
    type="button"
    class="h-[3.5em] shrink-0 rounded-[0.625em] border border-borde bg-white px-[1.25em] font-semibold text-tinta hover:bg-suave"
    data-testid="asistente-adjunto-quitar"
    onclick={onQuitar}>Quitar</button
  >
</div>
