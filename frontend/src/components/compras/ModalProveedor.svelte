<script lang="ts">
  // Alta y edición de proveedor en un modal (RF-66; T-DIS-06 carril B, boceto ProveedorEditar, 760×520; base lienzo
  // Proveedor). La ✕ y Esc hacen lo que hacía «Cancelar». El backend valida igual.
  import { onMount } from 'svelte'
  import type { ClienteProveedoresABM, DatosProveedor } from '../../lib/proveedores'
  import MarcoModal from '../marco/MarcoModal.svelte'
  import { mensajeError } from './errores'

  interface Props {
    /** null: alta. */
    id: number | null
    datos: DatosProveedor
    proveedoresApi: ClienteProveedoresABM
    alGuardar: () => void
    alCerrar: () => void
  }
  let { id, datos, proveedoresApi, alGuardar, alCerrar }: Props = $props()

  const CAMPOS: Array<{ clave: Exclude<keyof DatosProveedor, 'impuestos'>; texto: string; largo: number }> = [
    { clave: 'nombre', texto: 'Nombre', largo: 100 },
    { clave: 'cuit', texto: 'CUIT (opcional)', largo: 13 },
    { clave: 'telefono', texto: 'Teléfono (opcional)', largo: 40 },
    { clave: 'contacto', texto: 'Contacto (opcional)', largo: 100 },
    { clave: 'diasVisita', texto: 'Días de visita (opcional)', largo: 100 },
    { clave: 'notas', texto: 'Notas (opcional)', largo: 500 },
  ]

  // svelte-ignore state_referenced_locally
  let campos = $state<DatosProveedor>({ ...datos })
  let ocupado = $state(false)
  let error = $state<string | null>(null)
  let primero = $state<HTMLInputElement>()

  async function guardar(ev: SubmitEvent): Promise<void> {
    ev.preventDefault()
    if (ocupado) return
    ocupado = true
    error = null
    try {
      await proveedoresApi.guardar(id, campos)
      alGuardar()
    } catch (e) {
      error = mensajeError(e)
    } finally {
      ocupado = false
    }
  }

  function alTeclear(ev: KeyboardEvent): void {
    if (ev.key === 'Escape' && !ev.defaultPrevented) {
      ev.preventDefault()
      if (!ocupado) alCerrar()
    }
  }

  onMount(() => primero?.focus())
</script>

<!-- Esc en la ventana: el foco puede quedar fuera del diálogo (un botón que se deshabilita). -->
<svelte:window onkeydown={alTeclear} />

<MarcoModal
  titulo={id === null ? 'Nuevo proveedor' : 'Editar proveedor'}
  onCerrar={alCerrar}
  tamano="h-[32.5em] max-w-[47.5em]"
  ariaCerrar="Volver a Proveedores"
  testid="modal-proveedor"
  cerrarDeshabilitado={ocupado}
>
  <form id="form-proveedor" class="grid grid-cols-2 gap-[0.875em]" onsubmit={(ev) => void guardar(ev)}>
    {#each CAMPOS as c, i (c.clave)}
      <div class="flex min-w-0 flex-col">
        <label class="etiqueta-campo" for="prov-{c.clave}">{c.texto}</label>
        {#if i === 0}
          <input
            id="prov-{c.clave}"
            bind:this={primero}
            class="campo-chico h-[2.8em]"
            type="text"
            autocomplete="off"
            maxlength={c.largo}
            value={campos[c.clave] ?? ''}
            oninput={(ev) => (campos[c.clave] = ev.currentTarget.value)}
          />
        {:else}
          <input
            id="prov-{c.clave}"
            class="campo-chico h-[2.8em]"
            type="text"
            autocomplete="off"
            maxlength={c.largo}
            value={campos[c.clave] ?? ''}
            oninput={(ev) => (campos[c.clave] = ev.currentTarget.value)}
          />
        {/if}
      </div>
    {/each}
  </form>
  {#if error}
    <p class="text-[0.9375em] font-semibold text-error" role="alert">✕ {error}</p>
  {/if}

  {#snippet pie()}
    <button type="submit" form="form-proveedor" class="boton-primario" disabled={ocupado}>{ocupado ? 'Guardando…' : 'Guardar'}</button>
  {/snippet}
</MarcoModal>
