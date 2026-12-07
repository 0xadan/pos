<script lang="ts">
  // Alta, baja y modificación de proveedores (RF-66). T-PC1-21.
  import { onMount } from 'svelte'
  import type { ClienteProveedoresABM, DatosProveedor, FichaProveedor } from '../../lib/proveedores'
  import { mensajeError } from './errores'

  interface Props {
    proveedoresApi: ClienteProveedoresABM
    alCambiar: () => void
  }
  let { proveedoresApi, alCambiar }: Props = $props()

  const CAMPOS: Array<{ clave: keyof DatosProveedor; texto: string; largo: number }> = [
    { clave: 'nombre', texto: 'Nombre', largo: 100 },
    { clave: 'cuit', texto: 'CUIT (opcional)', largo: 13 },
    { clave: 'telefono', texto: 'Teléfono (opcional)', largo: 40 },
    { clave: 'contacto', texto: 'Contacto (opcional)', largo: 100 },
    { clave: 'diasVisita', texto: 'Días de visita (opcional)', largo: 100 },
    { clave: 'notas', texto: 'Notas (opcional)', largo: 500 },
  ]
  const VACIO: DatosProveedor = { nombre: '', cuit: null, telefono: null, contacto: null, diasVisita: null, notas: null }

  let lista = $state<FichaProveedor[]>([])
  let mostrarBajas = $state(false)
  let editando = $state<{ id: number | null; datos: DatosProveedor } | null>(null)
  let ocupado = $state(false)
  let error = $state<string | null>(null)
  let consulta = 0

  async function cargar(): Promise<void> {
    const mia = ++consulta
    try {
      const r = await proveedoresApi.listarFichas(mostrarBajas)
      if (mia === consulta) lista = r
    } catch (e) {
      if (mia === consulta) error = mensajeError(e)
    }
  }

  async function ejecutar(accion: () => Promise<void>): Promise<void> {
    if (ocupado) return
    ocupado = true
    error = null
    try {
      await accion()
      await cargar()
      alCambiar()
    } catch (e) {
      error = mensajeError(e)
    } finally {
      ocupado = false
    }
  }

  function guardar(ev: SubmitEvent): void {
    ev.preventDefault()
    const f = editando
    if (f === null) return
    void ejecutar(async () => {
      await proveedoresApi.guardar(f.id, f.datos)
      editando = null
    })
  }

  onMount(() => void cargar())

  const claseBoton = 'rounded-lg border border-slate-300 px-3 py-1 text-sm font-semibold hover:bg-slate-50 disabled:opacity-50'
</script>

<div class="mt-5 rounded-xl border border-slate-300 bg-white p-6 shadow">
  <div class="flex items-center justify-between gap-4">
    <button type="button" class={claseBoton} onclick={() => (editando = { id: null, datos: { ...VACIO } })}>Nuevo proveedor</button>
    <label class="flex items-center gap-2 text-sm">
      <input type="checkbox" bind:checked={mostrarBajas} onchange={() => void cargar()} />Mostrar bajas
    </label>
  </div>

  {#if error}
    <p class="mt-3 rounded-lg bg-red-50 px-4 py-2 font-medium text-red-700" role="alert">{error}</p>
  {/if}

  {#if editando}
    <form class="mt-4 grid grid-cols-1 gap-3 rounded-lg border border-sky-300 bg-sky-50 p-4 sm:grid-cols-2" onsubmit={guardar}>
      {#each CAMPOS as c (c.clave)}
        <label class="block text-sm font-medium text-slate-700">
          {c.texto}
          <input
            class="mt-1 w-full rounded-lg border border-slate-400 bg-white px-3 py-2 text-base"
            type="text"
            autocomplete="off"
            maxlength={c.largo}
            value={editando.datos[c.clave] ?? ''}
            oninput={(ev) => {
              if (editando) editando.datos[c.clave] = ev.currentTarget.value
            }}
          />
        </label>
      {/each}
      <div class="flex gap-3 sm:col-span-2">
        <button type="submit" class="rounded-lg bg-slate-900 px-4 py-2 font-semibold text-white disabled:opacity-50" disabled={ocupado}>
          Guardar
        </button>
        <button type="button" class={claseBoton} onclick={() => (editando = null)}>Cancelar</button>
      </div>
    </form>
  {/if}

  <ul class="mt-4 divide-y divide-slate-200">
    {#each lista as p (p.id)}
      <li class="flex items-center justify-between gap-4 py-2" data-testid="proveedor-fila">
        <div>
          <p class="font-semibold">{p.nombre}{p.activo ? '' : ' (de baja)'}</p>
          <p class="text-sm text-slate-600">
            {[p.contacto, p.telefono, p.diasVisita, p.cuit, p.notas].filter(Boolean).join(' · ')}
          </p>
        </div>
        <div class="flex gap-2">
          <button type="button" class={claseBoton} onclick={() => (editando = { id: p.id, datos: { ...p } })}>Editar</button>
          <button
            type="button"
            class={claseBoton}
            disabled={ocupado}
            onclick={() => void ejecutar(() => (p.activo ? proveedoresApi.baja(p.id) : proveedoresApi.reactivar(p.id)))}
          >
            {p.activo ? 'Dar de baja' : 'Reactivar'}
          </button>
        </div>
      </li>
    {/each}
  </ul>
</div>
